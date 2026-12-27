package tools

import (
	"strings"
	"sync"
)

// Pages the agent has just built and Gregal itself serves for testing: static
// files, at a random loopback address that is closed afterwards and starts
// with no saved data. Deleting a sample there deletes nothing of the user's,
// so a button called "Delete" needs no approval. The exact address counts:
// other local programs keep asking.
var ownPreviews sync.Map // base URL -> struct{}

// AllowOwnPreview registers such an address until the returned call.
func AllowOwnPreview(base string) (forget func()) {
	ownPreviews.Store(base, struct{}{})
	return func() { ownPreviews.Delete(base) }
}

func ownPreview(url string) (own bool) {
	ownPreviews.Range(func(base, _ any) bool {
		own = strings.HasPrefix(url, base.(string))
		return !own
	})
	return own
}

// onOwnPreview needs every address known for the current page to agree.
func (b *Browser) onOwnPreview() bool {
	if b == nil || b.mode == BrowserModeChrome || b.want == BrowserModeChrome {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ax != nil && b.ax.url != "" && !ownPreview(b.ax.url) {
		return false
	}
	return ownPreview(b.lastURL)
}

// lastingEffect is the approval a single click or dialog needs by itself.
func lastingEffect(b *Browser, action string, a browserArgs) string {
	switch action {
	case "click":
		if label := irreversibleClick(b, a.target()); label != "" {
			return "browser: irreversible action «" + axClip(label, 60) + "» — confirm it"
		}
	case "dialog":
		if a.boolean("accept") || a.str("text") != "" {
			return "browser: accept a page dialog (usually «are you sure?») — confirm it"
		}
	}
	return ""
}
