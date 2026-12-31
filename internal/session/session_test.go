package session

import "testing"

func TestNAV001Restore(t *testing.T) {
	var s State
	people := []struct{ id, name string }{{"a", "Rae"}, {"b", "Rae"}}
	for _, p := range people {
		s.Open(p.id)
	}
	want := Draft{"Meet at six", 42, true}
	*s.Drafts["b"] = want
	for _, tab := range []Tab{Feed, Profile, Settings, Chats} {
		s.Switch(tab)
	}
	if s.Selected != "b" || *s.Drafts[s.Selected] != want || s.Drafts["a"].Text != "" {
		t.Fatal("lost chat context", s)
	}
	s.Remove("b")
	if !s.Missing || s.Selected != "" || s.Drafts["b"].Text != want.Text {
		t.Fatal("missing selection fallback", s)
	}
}

func TestNAV001Rotation(t *testing.T) {
	d := Draft{Scroll: -1}
	if d.Offset(200) != 200 {
		t.Fatal("expected newest")
	}
	d.Move(-130, 200)
	for _, test := range []struct{ limit, want int }{{510, 70}, {0, 0}, {200, 70}} {
		if got := d.Offset(test.limit); got != test.want {
			t.Fatalf("limit %d: got %d, want %d", test.limit, got, test.want)
		}
	}
	d.Move(300, 200)
	if d.Offset(510) != 510 {
		t.Fatal("did not return to newest")
	}
}

func TestLocalSend(t *testing.T) {
	var s State
	s.Open("a")
	d := s.Drafts["a"]
	d.Text = "  "
	if s.Send() {
		t.Fatal("blank send")
	}
	d.Text = "First"
	s.Switch(Feed)
	if s.Send() {
		t.Fatal("sent from another tab")
	}
	s.Switch(Chats)
	if !s.Send() || s.Send() || d.Text != "" || d.Scroll != -1 {
		t.Fatal("send or retry")
	}
	s.Open("b")
	if len(s.Sent["b"]) != 0 || len(s.Sent["a"]) != 1 || s.Sent["a"][0] != "First" {
		t.Fatal("crossed conversations")
	}
}
func TestListsAndSwipes(t *testing.T) {
	var s State
	s.Lists[Chats] = List{Query: " fERN ", Filter: 1}
	if !s.Lists[Chats].Matches(1, "Fern Rivera") || s.Lists[Chats].Matches(2, "Fern") || s.Lists[Chats].Matches(1, "Mika") || !s.Lists[Feed].Matches(2, "Mika") {
		t.Fatal("search and filter")
	}
	for _, want := range []Tab{Feed, Profile, Settings, Settings} {
		s.Switch(s.Adjacent(1))
		if s.Tab != want {
			t.Fatal(s.Tab)
		}
	}
	for _, want := range []Tab{Profile, Feed, Chats, Chats} {
		s.Switch(s.Adjacent(-1))
		if s.Tab != want {
			t.Fatal(s.Tab)
		}
	}
}
