package agent

import (
	"fmt"

	"gregal/internal/llm"
)

// seenImageBytes és quant poden ocupar (en base64) les imatges d'eina que el
// model ja ha vist: una desena de captures de pantalla.
const seenImageBytes = 1 << 20

// DropSeenToolImages treu de l'historial les imatges de respostes d'eina
// més velles quan les que el model ja ha vist passen de seenImageBytes, i hi
// deixa una nota. Les noves (encara sense resposta de l'assistent) i les que
// ha adjuntat l'usuari es queden sempre.
//
// Vist en viu el 2026-10-28: una pàgina de PDF de 847 KB reenviada a cada pas
// matava el torn amb un model local. Però treure-les totes de seguida deixava
// el model amb una sola captura a la vista: no podia comparar l'abans i el
// després ni l'escriptori i el mòbil, i cada captura nova canviava un missatge
// anterior i trencava la caché de prefix.
//
// En passar-se en treu fins a la meitat, no d'una en una: així el prefix només
// canvia de tant en tant. Repassa l'historial en ordre, de manera que amb més
// missatges al final pren les mateixes decisions sobre els d'abans.
//
// No modifica h: torna una còpia quan cal canviar algun missatge.
func DropSeenToolImages(h []llm.Message) []llm.Message {
	return dropSeenToolImages(h, 0)
}

// Local visual models also pay for the number of images, including tiny
// JPEGs. Use the same hysteresis as the byte budget to keep the prefix stable.
func dropSeenToolImages(h []llm.Message, maxImages int) []llm.Message {
	lastAssistant := -1
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role == "assistant" {
			lastAssistant = i
			break
		}
	}
	var kept []int
	total, count, out := 0, 0, h
	for i := 0; i < lastAssistant; i++ {
		if h[i].Role != "tool" || len(h[i].Images) == 0 {
			continue
		}
		kept = append(kept, i)
		count += len(h[i].Images)
		if total += imageBytes(h[i]); total <= seenImageBytes && (maxImages == 0 || count <= maxImages) {
			continue
		}
		bytesExceeded := total > seenImageBytes
		for len(kept) > 0 && (bytesExceeded && total > seenImageBytes/2 || maxImages > 0 && count > maxImages/2) {
			if &out[0] == &h[0] {
				out = append([]llm.Message{}, h...)
			}
			m := &out[kept[0]]
			total -= imageBytes(*m)
			count -= len(m.Images)
			m.Content += fmt.Sprintf("\n\n[%d imatge(s) d'aquesta eina ja vista(es) en un pas anterior: s'han tret de l'historial perquè no es tornin a enviar a cada pas. Si les tornes a necessitar, torna a cridar l'eina.]", len(m.Images))
			m.Images = nil
			kept = kept[1:]
		}
	}
	return out
}

func imageBytes(m llm.Message) (n int) {
	for _, img := range m.Images {
		n += len(img)
	}
	return n
}
