package session

import (
	"errors"
	"testing"
	"time"
)

func TestRefreshThreshold(t *testing.T) {
	now := time.Now()
	calls := 0
	reload := func(Tab) error { calls++; return nil }
	for _, tab := range []Tab{Chats, Feed, Profile, Settings} {
		var r Refresh
		r.Pull(200)
		r.Pull(2*Reveal - 1)
		r.Release(now, tab, reload)
		if calls != 0 || r.Height != 0 {
			t.Fatal("retracted pull refreshed")
		}
		r.Pull(2 * Reveal)
		r.Release(now, tab, reload)
		r.Release(now, tab, reload)
		if tab == Settings {
			if calls != 0 || r.Height != 0 {
				t.Fatal("settings refreshed")
			}
			continue
		}
		if calls != 1 || !r.Tick(now.Add(100*time.Millisecond)) || r.Tick(now.Add(time.Second)) || r.Height != 0 {
			t.Fatal("refresh lifecycle", tab)
		}
		calls = 0
	}
}

func TestRefreshContentAndRetry(t *testing.T) {
	var c Content
	for _, tab := range []Tab{Chats, Feed, Profile} {
		if err := c.Reload(tab); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.Chats) != 2 || len(c.Feed) != 10 || len(c.Profile) != 4 {
		t.Fatal("incomplete pages")
	}
	first := c.Feed[0]
	if c.replace(Feed, "bad") == nil || c.Feed[0] != first {
		t.Fatal("invalid replacement")
	}
	var r Refresh
	now := time.Now()
	r.Pull(200)
	r.Release(now, Feed, func(Tab) error { return errors.New("read error") })
	r.Tick(now.Add(time.Second))
	if !r.Failed || r.Height == 0 {
		t.Fatal("failure hidden")
	}
	c.Feed[0].Title = "old"
	r.Pull(200)
	r.Release(now, Feed, c.Reload)
	r.Tick(now.Add(time.Second))
	if r.Failed || r.Height != 0 || c.Feed[0] != first {
		t.Fatal("retry")
	}
}

func TestRefreshAtTop(t *testing.T) {
	var s State
	s.Open("club")
	if s.AtTop(320) {
		t.Fatal("chat at bottom")
	}
	s.Drafts["club"].Move(-320, 320)
	if !s.AtTop(320) {
		t.Fatal("chat at top")
	}
	for _, tab := range []Tab{Feed, Profile} {
		s.Switch(tab)
		if !s.AtTop(100) {
			t.Fatal("top")
		}
		s.Lists[tab].Scroll = 1
		if s.AtTop(100) {
			t.Fatal("scrolled")
		}
	}
	s.Switch(Settings)
	if s.AtTop(0) {
		t.Fatal("settings")
	}
}
