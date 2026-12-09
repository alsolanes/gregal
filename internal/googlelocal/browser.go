package googlelocal

import (
	"os/exec"
	"runtime"
)

// OpenBrowser obre l'adreça al navegador de l'ordinador (el millor que es
// pot: si no hi ha escriptori, l'adreça ja s'ha escrit perquè la copiïn). A
// Windows passa per url.dll i no per «cmd /c start», que talla els & de l'URL.
func OpenBrowser(u string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
