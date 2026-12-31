package session

import "strings"

type Composer struct {
	Mode   string
	Text   string
	Memo   string
	Status string
}

func (c *Composer) Close() {
	// The draft store owns saved entries independently of this editor.
	*c = Composer{Text: c.Text}
}

func (c *Composer) Publish() (Post, bool) {
	p := Post{Author: "Rowan", When: "Just now", Kind: 1}
	switch c.Mode {
	case "write":
		if strings.TrimSpace(c.Text) == "" {
			return Post{}, false
		}
		p.Line1 = c.Text
		c.Text = ""
	case "voice":
		if c.Memo == "" {
			return Post{}, false
		}
		p.Memo = c.Memo
		p.Title = "Voice memo"
		p.Line1 = c.Text
	default:
		return Post{}, false
	}
	c.Close()
	return p, true
}
