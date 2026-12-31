package session

import (
	"embed"
	"errors"
	"strings"
	"time"
)

//go:embed pages/*.tsv
var pages embed.FS

type Conversation struct {
	ID, Title, When, Initial string
	History                  []string
}

type Post struct {
	Author, When, Title, Line1, Line2 string
	Kind                              int
	Memo                              string
}

// Session edits are separate from the reloadable records.
type Content struct {
	Chats         []Conversation
	Feed, Profile []Post
}

func (c *Content) Reload(tab Tab) error {
	if tab < Chats || tab > Profile {
		return errors.New("no content for tab")
	}
	path := [...]string{"pages/chats.tsv", "pages/feed.tsv", "pages/profile.tsv"}[tab]
	data, err := pages.ReadFile(path)
	if err != nil {
		return err
	}
	return c.replace(tab, string(data))
}

// Validate the entire page before replacing any visible records.
func (c *Content) replace(tab Tab, data string) error {
	var chats []Conversation
	var posts []Post
	for line := range strings.SplitSeq(strings.TrimSpace(data), "\n") {
		f := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		if len(f) < 5 || f[0] == "" || f[1] == "" {
			return errors.New("incomplete record")
		}
		if tab == Chats {
			chats = append(chats, Conversation{f[0], f[1], f[2], f[3], f[4:]})
		} else {
			if len(f) != 6 || (f[5] != "1" && f[5] != "2") {
				return errors.New("invalid post")
			}
			posts = append(posts, Post{f[0], f[1], f[2], f[3], f[4], int(f[5][0] - '0'), ""})
		}
	}
	switch tab {
	case Chats:
		if len(chats) != 2 || chats[0].ID != "fern" || chats[1].ID != "club" {
			return errors.New("missing conversation")
		}
		c.Chats = chats
	case Feed:
		c.Feed = posts
	case Profile:
		c.Profile = posts
	}
	return nil
}

const Reveal = 48

type Refresh struct {
	Height  int
	Started time.Time
	Failed  bool
}

func (s *State) AtTop(limit int) bool {
	switch s.Tab {
	case Chats:
		return s.Selected == "" || s.Drafts[s.Selected].Offset(limit) == 0
	case Feed, Profile:
		return s.Lists[s.Tab].Scroll == 0
	}
	return false
}

func (r *Refresh) Pull(distance int) {
	if !r.Started.IsZero() {
		return
	}
	r.Failed = false
	r.Height = min(Reveal, max(0, distance/2))
}

func (r *Refresh) Release(now time.Time, tab Tab, reload func(Tab) error) {
	if !r.Started.IsZero() {
		return
	}
	if tab == Settings || r.Height < Reveal {
		*r = Refresh{}
		return
	}
	r.Started = now
	r.Failed = reload(tab) != nil
}

// Keep fast local reads visible for one turn, without delaying the data.
func (r *Refresh) Tick(now time.Time) bool {
	if r.Started.IsZero() {
		return false
	}
	if now.Sub(r.Started) < 650*time.Millisecond {
		return true
	}
	r.Started = time.Time{}
	if !r.Failed {
		r.Height = 0
	}
	return false
}
