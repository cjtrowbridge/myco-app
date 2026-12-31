package ui

import (
	"fmt"
	"github.com/cjtrowbridge/myco-app/internal/session"
	"os"
	"path/filepath"
)

func (g *Game) SetDraftDir(dir string) { g.store = session.DraftStore(dir) }

func (g *Game) draftStore() session.DraftStore {
	if g.store == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			g.SetDraftDir(filepath.Join(dir, "myco", "drafts"))
		}
	}
	return g.store
}

func (g *Game) saveText(remove bool) bool {
	if g.composer.Mode != "write" {
		return true
	}
	value := g.composer.Text
	if remove {
		value = ""
	}
	if err := g.draftStore().SaveText(g.draftID, value); err != nil {
		g.speechError = "Draft storage unavailable"
		g.dirty = true
		return false
	}
	return true
}

func (g *Game) closeComposer(cancel bool) bool {
	if !g.saveText(cancel) {
		return false
	}
	if g.Voice != nil {
		if cancel {
			g.Voice("cancel")
		} else {
			g.Voice("leave")
		}
	}
	g.composer = session.Composer{}
	g.draftID = ""
	g.saved = nil
	return true
}

func (g *Game) openComposer(d session.Saved) {
	g.refresh = session.Refresh{}
	g.draftID = d.ID
	g.composer = session.Composer{Mode: d.Mode, Text: d.Text}
	g.speechError = ""
	if d.Mode == "write" {
		g.Field = "post-text"
	} else if !d.Updated.IsZero() {
		g.composer.Memo = "draft-" + d.ID + "-0.wav"
		g.composer.Status = "Ready"
	}
	if g.Voice != nil {
		g.Voice("open:" + d.ID)
	}
}

func (g *Game) loadDrafts() {
	g.composer = session.Composer{Mode: "drafts"}
	var err error
	g.saved, err = g.draftStore().List()
	if err != nil {
		g.composer.Status = "Could not open drafts"
	}
	g.dirty = true
}

func (c canvas) drafts(x, w int) {
	c.label("Drafts", x, 158, -25, w-80, white)
	c.label("Close", x+w-55, 155, -16, 55, mint)
	c.button("back", "Close drafts", x+w-74, 118, 74, 56)
	if len(c.saved) == 0 {
		text := "No saved drafts"
		if c.composer.Status != "" {
			text = c.composer.Status
		}
		c.label(text, x, 220, 17, w, muted)
		return
	}
	rows := max(1, (c.h-266)/84)
	c.draftPage = min(c.draftPage, (len(c.saved)-1)/rows)
	start := c.draftPage * rows
	for i, d := range c.saved[start:min(start+rows, len(c.saved))] {
		y := 184 + i*84
		kind := "Text post"
		if d.Mode == "voice" {
			kind = "Voice memo"
		}
		caption := kind + "  ·  " + d.Updated.Format("Jan 2, 15:04")
		c.box(x, y, w, 76, panel)
		c.label(caption, x+14, y+27, -14, w-28, mint)
		c.label(d.Text, x+14, y+56, 16, w-28, white)
		c.button("resume:"+d.ID, caption+" "+d.Text, x, y, w, 76)
	}
	if len(c.saved) > rows {
		c.label(fmt.Sprintf("%d / %d", c.draftPage+1, (len(c.saved)+rows-1)/rows), x+w/2-22, c.h-40, 15, 65, muted)
		if start > 0 {
			c.label("Newer", x, c.h-40, -16, 90, mint)
			c.button("newer", "Newer drafts", x, c.h-75, 92, 55)
		}
		if start+rows < len(c.saved) {
			c.label("Older", x+w-58, c.h-40, -16, 58, mint)
			c.button("older", "Older drafts", x+w-90, c.h-75, 90, 55)
		}
	}
}
