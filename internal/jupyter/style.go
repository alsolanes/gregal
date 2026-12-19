package jupyter

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
)

// houseStyle és l'estil de matplotlib que el Gregal dona als kernels que
// engega: figures 16:9 que es llegeixen en un deck, marc i graella discrets i
// una paleta categòrica en un ordre que es distingeix amb daltonisme.
//
//go:embed gregal.mplstyle
var houseStyle []byte

// styleEnv torna MATPLOTLIBRC apuntant a l'estil de la casa, o res si la
// persona ja té el seu (la variable o un matplotlibrc a la carpeta de
// configuració de matplotlib): no se li trepitja. Un matplotlibrc a la
// carpeta del notebook continua guanyant, com sempre a matplotlib.
func styleEnv() []string {
	if os.Getenv("MATPLOTLIBRC") != "" || hasUserMatplotlibrc() {
		return nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	dir = filepath.Join(dir, "gregal", "jupyter")
	if os.MkdirAll(dir, 0o700) != nil {
		return nil
	}
	p := filepath.Join(dir, "matplotlibrc")
	if os.WriteFile(p, bytes.ReplaceAll(houseStyle, []byte("\r\n"), []byte("\n")), 0o644) != nil {
		return nil
	}
	return []string{"MATPLOTLIBRC=" + p}
}

// hasUserMatplotlibrc mira la carpeta de configuració de matplotlib tal com
// la troba matplotlib.get_configdir().
func hasUserMatplotlibrc() bool {
	dir := os.Getenv("MPLCONFIGDIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		dir = filepath.Join(home, ".matplotlib")
		if runtime.GOOS == "linux" || runtime.GOOS == "freebsd" {
			dir = filepath.Join(home, ".config", "matplotlib")
			if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
				dir = filepath.Join(x, "matplotlib")
			}
		}
	}
	_, err := os.Stat(filepath.Join(dir, "matplotlibrc"))
	return err == nil
}
