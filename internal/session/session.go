// Package session owns local sample navigation. Nothing is sent or persisted.
package session

type Tab int

const (
	Chats Tab = iota
	Feed
	Profile
	Settings
)

var Names = [...]string{"Chats", "Feed", "My Profile", "Settings"}

type Draft struct {
	Text    string
	Scroll  int
	Editing bool
}
type State struct {
	Tab      Tab
	Selected string
	Drafts   map[string]*Draft
	Missing  bool
}

func (s *State) Switch(t Tab) { s.Tab = t }
func (s *State) Open(id string) {
	if s.Drafts == nil {
		s.Drafts = make(map[string]*Draft)
	}
	if s.Drafts[id] == nil {
		s.Drafts[id] = &Draft{Scroll: -1}
	}
	s.Selected = id
	s.Missing = false
}
func (s *State) Back() { s.Selected = ""; s.Missing = false }
func (s *State) Remove(id string) {
	if s.Selected == id {
		s.Back()
		s.Missing = true
	}
}

// Offset keeps an explicit reading position relative to the top of history.
// A negative anchor tracks the latest message until the reader scrolls away.
func (d *Draft) Offset(limit int) int {
	if d.Scroll < 0 {
		return limit
	}
	return min(limit, d.Scroll)
}
func (d *Draft) Move(delta, limit int) {
	if limit == 0 {
		return
	}
	d.Scroll = max(0, d.Offset(limit)+delta)
	if d.Scroll >= limit {
		d.Scroll = -1
	}
}
