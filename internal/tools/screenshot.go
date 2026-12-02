package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
)

// Captures fora del navegador: la pantalla, una finestra (una app
// d'escriptori, un terminal amb un TUI) o l'emulador Android. El navegador
// té el seu propi screenshot; aquesta eina és per a la resta, perquè l'agent
// pugui mirar el que ha canviat quan millora una interfície.

// ScreenshotArgs és el que demana el model.
type ScreenshotArgs struct {
	// Target: "screen" (tota la pantalla), "window" (la primera finestra
	// el títol de la qual conté Window) o "android" (adb).
	Target string `json:"target"`
	Window string `json:"window"`
	// Device tria el dispositiu d'adb quan n'hi ha més d'un.
	Device string `json:"device"`
}

// ScreenshotMaxWidth: més amplada només són tokens; el text d'una interfície
// es continua llegint.
const ScreenshotMaxWidth = 1600

// Screenshot fa la captura, la desa en un PNG fora del projecte (perquè no
// surti al diff) i en torna el camí.
func Screenshot(ctx context.Context, a ScreenshotArgs) (string, error) {
	dir := filepath.Join(os.TempDir(), "gregal-captures")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	out := filepath.Join(dir, "captura-"+time.Now().Format("20060102-150405.000")+".png")
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var err error
	switch a.Target {
	case "android":
		err = screenshotAndroid(ctx, a.Device, out)
	case "window":
		if strings.TrimSpace(a.Window) == "" {
			return "", errors.New("window: digues part del títol de la finestra")
		}
		err = screenshotDesktop(ctx, strings.TrimSpace(a.Window), out)
	case "screen", "":
		err = screenshotDesktop(ctx, "", out)
	default:
		return "", fmt.Errorf("target desconegut %q (screen, window o android)", a.Target)
	}
	if err != nil {
		return "", err
	}
	if err := shrinkPNG(out, ScreenshotMaxWidth); err != nil {
		return "", err
	}
	return out, nil
}

func screenshotAndroid(ctx context.Context, device, out string) error {
	if _, err := exec.LookPath("adb"); err != nil {
		return errors.New("android: no trobo adb (Android SDK platform-tools)")
	}
	args := []string{"exec-out", "screencap", "-p"}
	if device != "" {
		args = append([]string{"-s", device}, args...)
	}
	var stdout, stderr bytes.Buffer
	c := exec.CommandContext(ctx, "adb", args...)
	c.Stdout, c.Stderr = &stdout, &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("adb: %v %s", err, strings.TrimSpace(stderr.String()))
	}
	if !bytes.HasPrefix(stdout.Bytes(), []byte("\x89PNG")) {
		return fmt.Errorf("adb no ha tornat cap PNG: %s", strings.TrimSpace(stderr.String()+" "+capStr(stdout.String(), 200)))
	}
	return os.WriteFile(out, stdout.Bytes(), 0o600)
}

// screenshotDesktop captura la pantalla (window == "") o una finestra.
func screenshotDesktop(ctx context.Context, window, out string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// El títol i el camí van per l'entorn: mai dins del script.
		c = exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", windowsShotScript)
		c.Env = append(os.Environ(), "GREGAL_SHOT_TITLE="+window, "GREGAL_SHOT_OUT="+out)
	case "darwin":
		if window != "" {
			return errors.New("window: a macOS només es pot capturar la pantalla sencera (target screen)")
		}
		c = exec.CommandContext(ctx, "screencapture", "-x", out)
	default:
		var err error
		if c, err = linuxShotCmd(ctx, window, out); err != nil {
			return err
		}
	}
	msg, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("captura: %v %s", err, strings.TrimSpace(string(msg)))
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		return fmt.Errorf("captura buida: %s", strings.TrimSpace(string(msg)))
	}
	return nil
}

func linuxShotCmd(ctx context.Context, window, out string) (*exec.Cmd, error) {
	has := func(n string) bool { _, err := exec.LookPath(n); return err == nil }
	if window != "" {
		if !has("xdotool") || !has("import") {
			return nil, errors.New("window: cal xdotool i ImageMagick (import), sota X11")
		}
		id, err := exec.CommandContext(ctx, "xdotool", "search", "--onlyvisible", "--name", window).Output()
		ids := strings.Fields(string(id))
		if err != nil || len(ids) == 0 {
			return nil, fmt.Errorf("window: cap finestra visible amb %q al títol", window)
		}
		return exec.CommandContext(ctx, "import", "-window", ids[0], out), nil
	}
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "" && has("grim"):
		return exec.CommandContext(ctx, "grim", out), nil
	case has("gnome-screenshot"):
		return exec.CommandContext(ctx, "gnome-screenshot", "-f", out), nil
	case has("import"):
		return exec.CommandContext(ctx, "import", "-window", "root", out), nil
	case has("scrot"):
		return exec.CommandContext(ctx, "scrot", "-o", out), nil
	}
	return nil, errors.New("screen: cal grim, gnome-screenshot, ImageMagick (import) o scrot")
}

// windowsShotScript: tota la pantalla virtual, o la finestra amb PrintWindow
// (PW_RENDERFULLCONTENT: també Chrome/Electron, encara que la tapi una altra).
const windowsShotScript = `$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Drawing, System.Windows.Forms
Add-Type @'
using System; using System.Runtime.InteropServices;
public class GregalShot {
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h, IntPtr hdc, uint f);
  [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
  public struct RECT { public int L, T, R, B; }
}
'@
[GregalShot]::SetProcessDPIAware() | Out-Null
$title = $env:GREGAL_SHOT_TITLE
if ([string]::IsNullOrEmpty($title)) {
  $b = [System.Windows.Forms.SystemInformation]::VirtualScreen
  $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen($b.X, $b.Y, 0, 0, $bmp.Size)
} else {
  $p = Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $_.MainWindowTitle -like ('*' + $title + '*') } | Select-Object -First 1
  if (-not $p) {
    $t = (Get-Process | Where-Object { $_.MainWindowHandle -ne 0 -and $_.MainWindowTitle } | ForEach-Object { $_.MainWindowTitle }) -join ' | '
    throw "cap finestra amb '$title' al títol. Finestres obertes: $t"
  }
  $h = $p.MainWindowHandle
  if ([GregalShot]::IsIconic($h)) { throw "la finestra '$($p.MainWindowTitle)' està minimitzada" }
  $r = New-Object GregalShot+RECT
  [GregalShot]::GetWindowRect($h, [ref]$r) | Out-Null
  $bmp = New-Object System.Drawing.Bitmap ($r.R - $r.L), ($r.B - $r.T)
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $dc = $g.GetHdc()
  [GregalShot]::PrintWindow($h, $dc, 2) | Out-Null
  $g.ReleaseHdc($dc)
}
$bmp.Save($env:GREGAL_SHOT_OUT, [System.Drawing.Imaging.ImageFormat]::Png)
$g.Dispose(); $bmp.Dispose()
`

// shrinkPNG redueix la imatge a maxW d'amplada si és més ampla.
func shrinkPNG(path string, maxW int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	_ = f.Close()
	if err != nil {
		return fmt.Errorf("captura il·legible: %w", err)
	}
	b := src.Bounds()
	if b.Dx() <= maxW {
		return nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, maxW, b.Dy()*maxW/b.Dx()))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o600)
}

func capStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
