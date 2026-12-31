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
	SwipeDrawn   func()
	swipePending bool
	Check        func(string)
	updateStatus string
	session.State
	Controls []Control
	// The Android host mirrors the current controls and supplies a native draft editor.
	Sync           func([]Control, int, int)
	Field          string
	writing        bool
	postDraft      string
	mine           []post
	cameraNotice   bool
	startX, startY int
	Actions        chan Action
	w, h, focus    int
	dragID         ebiten.TouchID
	dragging       bool
	dragY          int
	scrollLimit    int
	hidden         string
	large          bool
	width, height  int
	dirty          bool
	logo           *ebiten.Image
	faces          map[int]font.Face
}

func NewGame() *Game { return &Game{Actions: make(chan Action, 16), dirty: true, focus: -1} }
func (g *Game) Layout(w, h int) (int, int) {
	// Render at double logical resolution to keep text sharp on phone displays.
	if w < 1 || h < 1 {
		return 2, 2
	}
	if h < 510 {
		w = w * 510 / h
		h = 510
	}
	g.w, g.h = w, h
	return w * 2, h * 2
}
func (g *Game) activate(a Action) {
	if a.ID == "post-text" {
		g.postDraft = a.Text
		return
	}
	if strings.HasPrefix(a.ID, "draft:") {
		id := strings.TrimPrefix(a.ID, "draft:")
		if d := g.Drafts[id]; d != nil && utf8.RuneCountInString(a.Text) <= 140 {
			d.Text = a.Text
		}
		return
	}
	g.dirty = true
	if strings.HasPrefix(a.ID, "query:") {
		if a.ID == "query:"+session.Names[g.Tab] {
			a.ID = "find"
		} else {
			return
		}
	}
	if a.ID == "next" || a.ID == "previous" {
		g.swipePending = true
		step := 1
		if a.ID == "previous" {
			step = -1
		}
		a.ID = session.Names[g.Adjacent(step)]
	}
	if a.ID == "update-status" {
		g.updateStatus = a.Text
		return
	}
	if a.ID == "check" && g.Check != nil {
		g.Check("manual")
		return
	}
	g.focus = -1
	g.Field = ""
	g.cameraNotice = false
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
	case "write":
		g.writing = g.Tab != session.Profile || !g.writing
		g.Switch(session.Profile)
		if g.writing {
			g.Field = "post-text"
		}
	case "post-text-focus":
		g.Field = "post-text"
	case "publish":
		if g.Tab == session.Profile && g.writing && strings.TrimSpace(g.postDraft) != "" {
			g.mine = append(g.mine, post{"Rowan", "Just now", "", g.postDraft, "", 1})
			g.postDraft = ""
			g.writing = false
			g.Lists[session.Profile].Scroll = 0
		}
	case "camera", "video":
		g.cameraNotice = true
	case "back":
		g.Back()
		g.Missing = g.hidden != ""
	case "large":
		g.large = !g.large
	case "send":
		if g.Send() {
			g.Field = "draft:" + g.Selected
		}
	case "search", "options", "sort", "filter", "query", "find":
		if g.Tab > session.Feed {
			return
		}
		l := &g.Lists[g.Tab]
		l.Scroll = 0
		switch a.ID {
		case "search":
			l.Searching = !l.Searching
			if !l.Searching {
				l.Query = ""
			} else {
				g.Field = "query"
			}
		case "options":
			l.Options = !l.Options
		case "sort":
			l.Reverse = !l.Reverse
		case "filter":
			l.Filter = (l.Filter + 1) % 3
		case "query":
			g.Field = "query"
		case "find":
			l.Query = a.Text
			g.Field = "query"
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

		if a.ID == "edit" {
			g.Field = "draft:" + g.Selected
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
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.Tab == session.Chats && g.Selected != "" && g.Field == "" {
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
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 && !g.dragging {
		g.dragID = ids[0]
		x, y = ebiten.TouchPosition(g.dragID)
		g.startX, g.startY, g.dragY = x/2, y/2, y/2
		g.dragging = true
	}
	if g.dragging {
		if inpututil.IsTouchJustReleased(g.dragID) {
			x, y = inpututil.TouchPositionInPreviousTick(g.dragID)
			g.dragging = false
			dx, dy := x/2-g.startX, y/2-g.startY
			if g.Sync == nil && max(dx, -dx) > max(55, 2*max(dy, -dy)) {
				if dx < 0 {
					g.activate(Action{ID: "next"})
				} else {
					g.activate(Action{ID: "previous"})
				}
			} else if max(dx, -dx) < 10 && max(dy, -dy) < 10 {
				tap = true
			}
		} else {
			_, pos := ebiten.TouchPosition(g.dragID)
			if (g.startY >= 172 || g.Tab == session.Profile && g.startY >= 114) && g.startY < g.h-80 {
				g.scroll(g.dragY - pos/2)
			}
			g.dragY = pos / 2
		}
	}
	if tap && g.Sync == nil {
		for _, b := range g.Controls {
			if image.Pt(x/2, y/2).In(b.Bounds) {
				g.activate(Action{ID: b.ID})
				break
			}
		}
	}
	_, dy := ebiten.Wheel()
	if dy != 0 {
		g.scroll(-int(dy * 32))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		g.scroll(-68)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		g.scroll(68)
	}
	if g.Sync == nil && g.Field != "" && g.focus < 0 {
		var value *string
		if g.Field == "post-text" {
			value = &g.postDraft
		} else if g.Field == "query" {
			value = &g.Lists[g.Tab].Query
		} else if d := g.Drafts[g.Selected]; d != nil {
			value = &d.Text
		}
		if value != nil {
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(*value) > 0 {
				_, n := utf8.DecodeLastRuneInString(*value)
				*value = (*value)[:len(*value)-n]
			}
			for _, r := range ebiten.AppendInputChars(nil) {
				if utf8.RuneCountInString(*value) < 140 {
					*value += string(r)
				}
			}
			if g.Field == "query" && (inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || len(ebiten.AppendInputChars(nil)) > 0) {
				g.Lists[g.Tab].Scroll = 0
			}
		}
	}
	return nil
}

func (g *Game) scroll(delta int) {
	if g.Tab == session.Feed || g.Tab == session.Profile {
		l := &g.Lists[g.Tab]
		l.Scroll = min(g.scrollLimit, max(0, l.Scroll+delta))
	} else if g.Tab == session.Chats && g.Selected != "" {
		g.Drafts[g.Selected].Move(delta, g.scrollLimit)
	}
}
