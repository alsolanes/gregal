package web

import (
	"embed"
	"encoding/base64"
	"strings"
	"sync"
)

// Les pàgines de vinculació i invitació no tenen accés als recursos de /app/.
// Incrustem només els pesos de text i negreta, sense obrir rutes al servidor LAN.
//
//go:embed app/fonts/cala-400.woff2 app/fonts/cala-700.woff2
var calaFiles embed.FS

var calaStyles = sync.OnceValue(func() string {
	var css strings.Builder
	for _, weight := range []string{"400", "700"} {
		data, err := calaFiles.ReadFile("app/fonts/cala-" + weight + ".woff2")
		if err != nil {
			panic(err)
		}
		css.WriteString(`@font-face{font-family:"Gregal Sans Cala";font-weight:` + weight + `;src:url(data:font/woff2;base64,` + base64.StdEncoding.EncodeToString(data) + ")}")
	}
	return css.String()
})

func calaPage(html string) []byte {
	return []byte(strings.Replace(html, "<style>", "<style>"+calaStyles(), 1))
}
