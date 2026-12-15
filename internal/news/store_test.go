package news

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRSSAttributionDatesAndPrivacy(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	body := `<rss xmlns:media="http://search.yahoo.com/mrss/" xmlns:News="urn:test"><channel>
    <item><title><![CDATA[El temps a Girona]]></title><media:title>Foto d'una plaça</media:title>
    <pubDate>Wed, 09 Dec 2026 15:10:00 +0100</pubDate><link>https://www.ara.cat/temps</link>
    <media:content type="image/jpeg" url="https://static1.ara.cat/clip/photo.jpg"/>
    <description><![CDATA[<img src="local"><b>Plourà</b> demà.<script>run()</script>]]></description></item>
    <item><title>Girona, fa setmanes</title><link>https://example.org/1</link><pubDate>Tue, 03 Nov 2026 07:10:00 GMT</pubDate></item>
    <item><title>Girona, demà</title><link>https://example.org/2</link><pubDate>Fri, 11 Dec 2026 07:10:00 GMT</pubDate></item>
    <item><title>Girona, sense data</title><link>https://example.org/3</link></item>
    <item><title>Girona, sense font</title><link>javascript:demo()</link><pubDate>Wed, 09 Dec 2026 15:10:00 GMT</pubDate></item>
    <item><title>Un altre tema</title><link>https://example.org/4</link><pubDate>Wed, 09 Dec 2026 15:10:00 GMT</pubDate></item>
    </channel></rss>`
	a, err := parseFeed([]byte(body), "ARA", "Girona", now)
	if err != nil || len(a) != 1 || a[0].Title != "El temps a Girona" || a[0].Image == "" || a[0].Description != "Plourà demà." || a[0].Published.Hour() != 14 {
		t.Fatalf("%+v %v", a, err)
	}
	for _, f := range feeds(Section{Edition: "local", Term: "private"}) {
		if strings.Contains(f.url, "private") {
			t.Fatal("local topic leaked")
		}
	}
	for _, u := range []string{"file:///secret", "http://127.0.0.1/", "http://metadata.local/", "https://user:pw@example.com", "https://2130706433/", "https://x.example:8070/", "javascript:bad()"} {
		if storyLink(u) != "" {
			t.Error("allowed", u)
		}
	}
	if photo("https://other.example/clip/test") != "" {
		t.Fatal("unknown photo host")
	}
	if _, err := parseFeed([]byte("<html></html>"), "ARA", "Girona", now); err == nil {
		t.Error("error page looked like a valid empty issue")
	}
}

func TestMergeAndSources(t *testing.T) {
	now := time.Now()
	a := Article{ID: "a", Title: "A", Source: "One", Via: "Google News", URL: "https://news.google.com/rss/one", Published: now, Read: true}
	b := a
	b.Read = false
	b.Via = "Bing News"
	b.URL = "https://example.org/story"
	got := merge([]Article{b}, []Article{a}, now)
	if len(got) != 1 || !got[0].Read || got[0].URL != b.URL {
		t.Fatal(got)
	}
	if got := merge(nil, got, now.Add(maxAge+time.Second)); len(got) != 0 {
		t.Fatal("expired article")
	}
}

func awaitDesk(t *testing.T, svc *Service, dir string) Desk {
	t.Helper()
	for until := time.Now().Add(2 * time.Second); time.Now().Before(until); {
		d, err := svc.Read(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Sections) > 0 && !d.Sections[0].Busy && d.Sections[0].Checked > 0 {
			return d
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatal("no refresh")
	return Desk{}
}

func TestSectionScheduleBookmarkPauseAndOffline(t *testing.T) {
	calls := atomic.Int32{}
	timeNow := atomic.Int64{}
	timeNow.Store(time.Now().Unix())
	root := t.TempDir()
	svc := New(func(ctx context.Context, s Section, now time.Time) ([]Article, []string) {
		n := calls.Add(1)
		if n == 2 {
			return nil, []string{"Google News", "Bing News"}
		}
		return []Article{{ID: fmt.Sprint(n), Title: s.Term, Published: now, Source: "Publisher", URL: fmt.Sprintf("https://example.org/%d", n)}}, nil
	})
	svc.clock = func() time.Time { return time.Unix(timeNow.Load(), 0) }
	save := func(c Command) Desk {
		d, e := svc.Change(root, c)
		if e != nil {
			t.Fatalf("action %+v: %v", c, e)
		}
		return d
	}
	c := Command{Action: "add", Term: "llengua catalana", Edition: "ca", Minutes: 15, Style: "culture"}
	save(c)
	one := awaitDesk(t, svc, root)
	if _, e := svc.Change(root, c); e != ErrDuplicate {
		t.Fatal(e)
	}
	id := one.Sections[0].ID
	save(Command{Action: "save", ID: id, Article: "1"})
	save(Command{Action: "read", ID: id, Article: "1"})
	if _, e := svc.Change(root, Command{Action: "remove", ID: id, Revision: one.Revision}); e != ErrConflict {
		t.Fatal("stale delete")
	}
	if _, e := svc.Change(root, Command{Action: "refresh", ID: id}); e != ErrCooling {
		t.Fatal(e)
	}
	svc.Due(t.Context(), root)
	if calls.Load() != 1 {
		t.Fatal("too soon")
	}
	timeNow.Add(901)
	svc.Due(t.Context(), root)
	two := awaitDesk(t, svc, root)
	v := two.Sections[0]
	if v.Checked == v.Updated || len(v.Unavailable) != 2 || len(v.Articles) != 1 || !v.Articles[0].Read {
		t.Fatal("lost cache", two)
	}
	save(Command{Action: "pause", ID: id})
	timeNow.Add(901)
	svc.Due(t.Context(), root)
	if calls.Load() != 2 {
		t.Fatal("ran paused task")
	}
	save(Command{Action: "resume", ID: id})
	third := awaitDesk(t, svc, root)
	if len(third.Sections[0].Articles) != 2 || third.Sections[0].Articles[0].ID != "3" {
		t.Fatal(third)
	}
	got := save(Command{Action: "remove", ID: id, Revision: third.Revision})
	if len(got.Sections) != 0 || len(got.Saved) != 1 {
		t.Fatal(got)
	}
	independent, e := New(nil).Read(root)
	if e != nil || len(independent.Saved) != 1 {
		t.Fatal("bookmark lost after restart")
	}
	if _, e := os.Stat(filepath.Join(root, "news.json")); e != nil {
		t.Fatal(e)
	}
}

func TestRemoveWhileFetching(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})
	svc := New(func(ctx context.Context, s Section, now time.Time) ([]Article, []string) {
		close(started)
		<-ctx.Done()
		close(finished)
		return nil, nil
	})
	dir := t.TempDir()
	d, e := svc.Change(dir, Command{Action: "add", Term: "Girona", Edition: "ca", Minutes: 30, Style: "city"})
	if e != nil {
		t.Fatal(e)
	}
	<-started
	id := d.Sections[0].ID
	svc.Due(t.Context(), dir)
	_, e = svc.Change(dir, Command{Action: "remove", ID: id, Revision: d.Revision})
	if e != nil {
		t.Fatal(e)
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("not cancelled")
	}
	if d, _ := svc.Read(dir); len(d.Sections) != 0 {
		t.Fatal("resurrection")
	}
}

func TestReaderStateFollowsSharedHeadlines(t *testing.T) {
	root := t.TempDir()
	svc := New(func(ctx context.Context, s Section, now time.Time) ([]Article, []string) {
		return []Article{{ID: "common", Title: "Girona i la música", Published: now, URL: "https://example.org/cultura"}}, nil
	})
	save := func(c Command) Desk {
		d, e := svc.Change(root, c)
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	add := func(term string) Section {
		d := save(Command{Action: "add", Term: term, Edition: "local", Style: "auto", Minutes: 60})
		id := d.Sections[len(d.Sections)-1].ID
		if d.ETag() == (Desk{Revision: d.Revision}).ETag() {
			t.Fatal("busy state not in validator")
		}
		for until := time.Now().Add(2 * time.Second); time.Now().Before(until); {
			d, e := svc.Read(root)
			if e != nil {
				t.Fatal(e)
			}
			v := d.Sections[position(d, id)]
			if !v.Busy && len(v.Articles) > 0 {
				return v
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("no refresh")
		return Section{}
	}
	one := add("Girona")
	save(Command{Action: "save", ID: one.ID, Article: "common"})
	d := save(Command{Action: "read", ID: one.ID, Article: "common"})
	if !d.Saved[0].Read {
		t.Fatal("stale bookmark")
	}
	two := add("Música")
	if !two.Articles[0].Read {
		t.Fatal("fresh copy lost status")
	}
	d = save(Command{Action: "unread", ID: two.ID, Article: "common"})
	if d.Saved[0].Read || d.Sections[0].Articles[0].Read {
		t.Fatal("read state diverged")
	}
	d = save(Command{Action: "read_all", ID: one.ID})
	if !d.Saved[0].Read || !d.Sections[1].Articles[0].Read {
		t.Fatal("bulk read")
	}
	for _, s := range d.Sections {
		d = save(Command{Action: "remove", ID: s.ID, Revision: d.Revision})
	}
	d = save(Command{Action: "unread", Article: "common"})
	if d.Saved[0].Read || len(d.Sections) != 0 {
		t.Fatal("orphaned bookmark")
	}
	if _, e := svc.Change(root, Command{Action: "save", Article: "common"}); e != ErrMissing {
		t.Fatal(e)
	}
}
