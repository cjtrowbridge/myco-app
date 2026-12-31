// Package ui presents a strictly local, in-memory sample. No node is started.
package ui

import (
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font"
	"image"
	"strings"
	"unicode/utf8"
)

type Control struct {
	ID, Name string
	Bounds   image.Rectangle
}
type Action struct{ ID, Text string }

type Game struct {
	Check        func(string)
	updateStatus string
	session.State
	Controls []Control
	// The Android host mirrors the current controls and supplies a native draft editor.
	Sync          func([]Control, int, int)
	Edit          func(string, string)
	Actions       chan Action
	w, h, focus   int
	dragID        ebiten.TouchID
	dragging      bool
	dragY         int
	scrollLimit   int
	hidden        string
	large         bool
	width, height int
	dirty         bool
	logo          *ebiten.Image
	faces         map[int]font.Face
}

func NewGame() *Game { return &Game{Actions: make(chan Action, 16), dirty: true, focus: -1} }
func (g *Game) Layout(w, h int) (int, int) {
	// Render at double logical resolution to keep text sharp on phone displays.
	if w < 1 || h < 1 {
		return 2, 2
	}
	if h < 440 {
		w = w * 440 / h
		h = 440
	}
	g.w, g.h = w, h
	return w * 2, h * 2
}
func (g *Game) activate(a Action) {
	g.dirty = true
	if a.ID == "update-status" {
		g.updateStatus = a.Text
		return
	}
	if a.ID == "check" && g.Check != nil {
		g.Check("manual")
		return
	}
	g.focus = -1
	g.dragging = false
	for i, name := range session.Names {
		if name == a.ID {
			if session.Tab(i) == session.Settings && g.Tab != session.Settings && g.Check != nil {
				g.Check("settings")
			}
			g.Switch(session.Tab(i))
			return
		}
	}
	switch a.ID {
	case "back":
		g.Back()
		g.Missing = g.hidden != ""
	case "large":
		g.large = !g.large
	case "edit":
		if d := g.Drafts[g.Selected]; d != nil {
			d.Editing = true
			if g.Edit != nil {
				g.Edit(g.Selected, d.Text)
			}
		}
	case "remove":
		if g.Selected == "" {
			return
		}
		g.hidden = g.Selected
		g.Remove(g.Selected)
	case "restore":
		g.hidden = ""
		g.Missing = false
	default:
		if strings.HasPrefix(a.ID, "draft:") {
			id := strings.TrimPrefix(a.ID, "draft:")
			if d := g.Drafts[id]; d != nil && utf8.RuneCountInString(a.Text) <= 140 {
				d.Text = a.Text
			}
			return
		}
		for _, c := range chats {
			if a.ID == c.id && c.id != g.hidden {
				g.Open(c.id)
				g.Missing = g.hidden != ""
			}
		}
	}
}
func (g *Game) Update() error {
	for {
		select {
		case a := <-g.Actions:
			g.activate(a)
		default:
			goto done
		}
	}
done:
	if g.width != g.w || g.height != g.h {
		g.dirty = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.Tab == session.Chats && g.Selected != "" && !g.Drafts[g.Selected].Editing {
		if g.Tab == session.Chats && g.Selected != "" {
			g.activate(Action{ID: "back"})
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) && len(g.Controls) > 0 {
		g.focus = (g.focus + 1) % len(g.Controls)
		g.dirty = true
	}
	if g.focus >= 0 && g.focus < len(g.Controls) && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.activate(Action{ID: g.Controls[g.focus].ID})
	}
	x, y := ebiten.CursorPosition()
	tap := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y = ebiten.TouchPosition(ids[0])
		tap = true
	}
	if tap && g.Sync == nil {
		for _, b := range g.Controls {
			if image.Pt(x/2, y/2).In(b.Bounds) {
				g.activate(Action{ID: b.ID})
				break
			}
		}
	}
	if g.Tab == session.Chats && g.Selected != "" {
		d := g.Drafts[g.Selected]
		if g.dragging {
			if inpututil.IsTouchJustReleased(g.dragID) {
				g.dragging = false
			} else {
				_, pos := ebiten.TouchPosition(g.dragID)
				d.Move(g.dragY-pos/2, g.scrollLimit)
				g.dragY = pos / 2
			}
		} else if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 && y/2 >= 180 && y/2 < g.h-116 {
			g.dragID = ids[0]
			g.dragY = y / 2
			g.dragging = true
		}
		_, dy := ebiten.Wheel()
		if dy != 0 {
			d.Move(-int(dy*32), g.scrollLimit)
			g.dirty = true
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
			d.Move(-68, g.scrollLimit)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
			d.Move(68, g.scrollLimit)
		}
		if d.Editing && g.Edit == nil && g.focus < 0 {
			before := d.Text
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(before) > 0 {
				_, n := utf8.DecodeLastRuneInString(before)
				d.Text = before[:len(before)-n]
			}
			for _, r := range ebiten.AppendInputChars(nil) {
				if utf8.RuneCountInString(d.Text) < 140 {
					d.Text += string(r)
				}
			}
			if before != d.Text {
				g.dirty = true
			}
		}
	}
	return nil
}
