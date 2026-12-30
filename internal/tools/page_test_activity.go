package tools

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var pageTestName = regexp.MustCompile(`(?i)(^|[_.-])(tests?|spec|qa|smoke|e2e)([_.-]|$)`)
var pageTestPending = regexp.MustCompile(`(?i)^(provant|probando|testing|running (the )?(tests?|checks?)|loading tests?)\b`)

// IsPageTest recognizes a local HTML test harness by file name. Do not
// classify a product as a test because of a folder name or URL query.
func IsPageTest(target string) bool {
	u, err := url.Parse(target)
	return err == nil && pageTestName.MatchString(path.Base(u.Path))
}

// Passive diagnostics on local test pages, in the disposable profile only.
// Count controls, not their labels, values, keys or contents. A page can
// manipulate its own counters. No claim of success or permission uses them.
const pageTestCounters = `(() => {
 try {
  const name = Symbol.for('gregal.pageTestCounts');
  if (top === window) Object.defineProperty(window,name,{value:{controls:0, clicks:0, scripted:0, inputs:0}});
  const report = top[name];
  if (!report) return;
  const seen = new WeakSet();
  addEventListener('click', event => {
    const control = event.target?.closest?.('button,a,input,select,canvas,[role="button"],[role="tab"]');
    if (!control) return;
    if (!seen.has(control)) { seen.add(control); report.controls++; }
    report.clicks++;
    if (!event.isTrusted) report.scripted++;
  }, true);
  addEventListener('input', () => { report.inputs++; }, true);
 } catch {}
})()`

var failedPageTest = regexp.MustCompile(`(?i)^(fail(?:ed)?|error|fallada|fallo)\b`)

func (b *Browser) pageTestReport(title string) string {
	note := "\n- Self-test page. A PASS covers only its assertions. Check the real entry point, controls, visible results and missing assets before delivery."
	if pageTestPending.MatchString(title) || failedPageTest.MatchString(title) {
		note += "\n- Self-test unfinished or failed. Check the final outcome before delivery."
	}
	raw, err := b.evalString(`JSON.stringify(window[Symbol.for('gregal.pageTestCounts')])`)
	var c struct{ Controls, Clicks, Scripted, Inputs int }
	if err != nil || json.Unmarshal([]byte(raw), &c) != nil {
		return note
	}
	return fmt.Sprintf("%s\n- Distinct controls clicked: %d, clicks: %d (%d scripted), input events: %d. This does not prove a touch playthrough.", note, c.Controls, c.Clicks, c.Scripted, c.Inputs)
}

// Only report the kinds of missing same-origin assets and status codes.
// The game can run in a frame, catch the error, and still claim PASS. Do
// not copy URLs, credentials, field values or frame log text into the report.
const pageResourceProbe = `(() => {
  const queue = [window], failed = new Set();
  let warnings = 0, errors = 0;
  for (const w of queue) {
    try {
      const base = w.document.baseURI, g = w.__gregal;
      for (let i=0; i<w.frames.length && queue.length<16; i++) queue.push(w.frames[i]);
      if (w !== window) for (const l of g?.log?.slice(-60) || []) {
        if (l.lv === 'warn') warnings++;
        if (l.lv === 'error') errors++;
      }
      const check = (url, status) => {
        if (status !== 0 && !(status >= 400 && status < 600)) return;
        try {
          const u = new URL(url,base);
          if (u.origin !== location.origin) return;
          const ext = /\.(glb|gltf|bin|obj|fbx|wasm|js|mjs|css|webp|png|jpe?g|svg|avif|woff2?|mp3|wav|ogg)$/i.exec(u.pathname);
          if (ext) failed.add(ext[1].toUpperCase()+' '+(status || 'failed'));
        } catch {}
      };
      for (const r of g?.net || []) check(r.u,r.s);
      for (const r of w.performance.getEntriesByType('resource')) {
        if (r.responseStatus >= 400) check(r.name,r.responseStatus);
      }
    } catch {}
  }
  return JSON.stringify({failed:[...failed].slice(0,8),warnings,errors});
})()`

// PageAssetFailure identifies an observed failure, even on a passing test page.
const PageAssetFailure = "Failed local assets: "

func (b *Browser) pageResourceReport() string {
	raw, err := b.evalString(pageResourceProbe)
	var p struct {
		Failed           []string
		Warnings, Errors int
	}
	if err != nil || json.Unmarshal([]byte(raw), &p) != nil {
		return ""
	}
	note := ""
	if len(p.Failed) > 0 {
		note = "\n- " + PageAssetFailure + strings.Join(p.Failed, ", ") + ". Check for a fallback before delivery."
	}
	if p.Errors+p.Warnings > 0 {
		note += fmt.Sprintf("\n- Same-origin frame console: errors %d, warnings %d. Inspect the framed page directly.", p.Errors, p.Warnings)
	}
	return note
}
