// Package ui presents a strictly local, in-memory sample. No node is started.
package ui

import (
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font"
	"image"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Control struct {
	ID, Name string
	Bounds   image.Rectangle
}
type Action struct{ ID, Text string }

type Game struct {
	PullOffset         func(int)
	PullEnabled        func(bool)
	canPull, touchPull bool
	refresh            session.Refresh
	content            session.Content
	SwipeDrawn         func()
	swipePending       bool
	Check              func(string)
	updateStatus       string
	session.State
	Controls []Control
	// The Android host mirrors the current controls and supplies a native draft editor.
	Sync           func([]Control, int, int)
	Field          string
	composer       session.Composer
	store          session.DraftStore
	draftID        string
	saved          []session.Saved
	draftPage      int
	levels         [48]int
	speechError    string
	Voice          func(string)
	playing        string
	mine           []session.Post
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

func NewGame() *Game {
	g := &Game{Actions: make(chan Action, 16), dirty: true, focus: -1}
	for tab := session.Chats; tab <= session.Profile; tab++ {
		if g.content.Reload(tab) != nil && tab == g.Tab {
			g.refresh = session.Refresh{Height: session.Reveal, Failed: true}
		}
	}
	return g
}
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
	switch a.ID {
	case "pull", "release", "cancel-pull", "refresh":
		if g.composer.Mode != "" || !g.refresh.Started.IsZero() || g.Tab == session.Settings {
			return
		}
		if a.ID == "cancel-pull" {
			g.refresh = session.Refresh{}
			g.dirty = true
			return
		}
		if !g.AtTop(g.scrollLimit) && a.ID != "refresh" {
			return
		}
		distance, _ := strconv.Atoi(a.Text)
		if a.ID == "refresh" {
			distance = session.Reveal * 2
		}
		before := g.refresh.Height
		g.refresh.Pull(distance)
		if a.ID == "pull" && before != g.refresh.Height && g.PullOffset != nil {
			g.PullOffset(g.refresh.Height)
		}
		if a.ID != "pull" {
			g.refresh.Release(time.Now(), g.Tab, g.content.Reload)
			g.dirty = true
		}
		return
	}
	switch a.ID {
	case "level":
		if g.composer.Mode != "" {
			copy(g.levels[:], g.levels[1:])
			g.levels[len(g.levels)-1], _ = strconv.Atoi(a.Text)
		}
		return
	case "transcript":
		if g.composer.Mode == "voice" {
			g.composer.Text = a.Text
		}
		return
	case "drafts-changed":
		if g.composer.Mode == "drafts" {
			g.loadDrafts()
		}
		return
	case "speech-error":
		g.speechError = a.Text
		return
	case "voice-status", "voice-ready":
		if g.composer.Mode == "voice" || g.composer.Mode == "write" {
			if a.ID == "voice-ready" {
				if a.Text != "draft-"+g.draftID+"-0.wav" {
					return
				}
				g.composer.Memo = a.Text
				g.composer.Status = "Ready"
			} else {
				g.composer.Status = a.Text
			}
			g.dirty = true
		}
		return
	}
	if a.ID == "playing" {
		g.playing = a.Text
		g.dirty = true
		return
	}
	if a.ID == "post-text" && g.composer.Mode == "write" {
		g.composer.Text = a.Text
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
	g.touchPull = false
	if a.ID == "write" || a.ID == "back" || a.ID == "remove" || a.ID == "fern" || a.ID == "club" {
		g.refresh = session.Refresh{}
	}
	for i, name := range session.Names {
		if name == a.ID {
			if !g.closeComposer(false) {
				return
			}
			if session.Tab(i) == session.Settings && g.Tab != session.Settings && g.Check != nil {
				g.Check("settings")
			}
			if g.Tab != session.Tab(i) {
				g.refresh = session.Refresh{}
			}
			g.Switch(session.Tab(i))
			return
		}
	}
	switch a.ID {
	case "write", "voice":
		g.openComposer(session.Saved{ID: session.DraftID(), Mode: a.ID})
	case "drafts":
		g.refresh = session.Refresh{}
		g.draftPage = 0
		g.loadDrafts()
	case "older":
		g.draftPage++
	case "newer":
		g.draftPage = max(0, g.draftPage-1)
	case "cancel":
		g.closeComposer(true)
	case "post-text-focus":
		g.Field = "post-text"
	case "record", "stop-record", "preview", "discard", "read", "dictate", "stop-dictation":
		if g.Voice != nil && (g.composer.Mode == "voice" || g.composer.Mode == "write") {
			if a.ID == "discard" {
				g.composer = session.Composer{Mode: "voice"}
			}
			if a.ID == "record" || a.ID == "dictate" {
				if g.busy() {
					return
				}
				g.speechError = ""
				g.levels = [48]int{}
			}
			if a.ID == "stop-dictation" {
				a.ID = "stop-record"
			}
			g.Voice(a.ID)
		}
	case "publish":
		if g.busy() {
			return
		}
		if g.composer.Mode == "write" && strings.TrimSpace(g.composer.Text) != "" && !g.saveText(true) {
			return
		}
		if p, ok := g.composer.Publish(); ok {
			if g.Voice != nil {
				if p.Memo != "" {
					g.Voice("keep")
				} else {
					g.Voice("leave")
				}
			}
			g.composer = session.Composer{}
			g.mine = append(g.mine, p)
			g.Switch(session.Profile)
			g.Lists[session.Profile].Scroll = 0
		}
	case "camera", "video":
		g.cameraNotice = true
	case "back":
		if g.composer.Mode != "" {
			g.closeComposer(false)
			return
		}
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

		if strings.HasPrefix(a.ID, "resume:") {
			for _, d := range g.saved {
				if a.ID == "resume:"+d.ID {
					g.openComposer(d)
					break
				}
			}
			return
		}
		if strings.HasPrefix(a.ID, "play:") && g.Voice != nil {
			g.Voice(a.ID)
			return
		}
		if a.ID == "edit" {
			g.Field = "draft:" + g.Selected
			return
		}
		for _, c := range g.content.Chats {
			if a.ID == c.ID && c.ID != g.hidden {
				g.Open(c.ID)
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
	if g.composer.Status == "Finishing…" {
		ebiten.ScheduleFrame()
	}
	if !g.refresh.Started.IsZero() {
		if g.refresh.Tick(time.Now()) {
			ebiten.ScheduleFrame()
		} else {
			g.dirty = true
		}
	}
	if g.Tab != session.Settings && inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		g.activate(Action{ID: "refresh"})
	}
	if g.width != g.w || g.height != g.h {
		g.dirty = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.Tab == session.Chats && g.Selected != "" && g.Field == "" {
		if g.composer.Mode != "" || g.Tab == session.Chats && g.Selected != "" {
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
		g.touchPull = g.composer.Mode == "" && g.Sync == nil && g.AtTop(g.scrollLimit) && g.startY >= 114 && g.startY < g.h-80
	}
	if g.dragging {
		if inpututil.IsTouchJustReleased(g.dragID) {
			x, y = inpututil.TouchPositionInPreviousTick(g.dragID)
			g.dragging = false
			dx, dy := x/2-g.startX, y/2-g.startY
			if g.touchPull && g.refresh.Height > 0 && g.refresh.Started.IsZero() && !g.refresh.Failed {
				g.activate(Action{ID: "release", Text: strconv.Itoa(dy)})
			} else if g.Sync == nil && max(dx, -dx) > max(55, 2*max(dy, -dy)) {
				if dx < 0 {
					g.activate(Action{ID: "next"})
				} else {
					g.activate(Action{ID: "previous"})
				}
			} else if max(dx, -dx) < 10 && max(dy, -dy) < 10 {
				tap = true
			}
		} else {
			px, pos := ebiten.TouchPosition(g.dragID)
			dx, dy := px/2-g.startX, pos/2-g.startY
			if g.touchPull && dy > max(8, max(dx, -dx)) {
				g.refresh.Pull(dy)
			} else if g.touchPull && !g.refresh.Failed && g.refresh.Started.IsZero() {
				g.refresh.Pull(0)
				if dy < -8 {
					g.touchPull = false
				}
			}
			if (!g.touchPull || g.refresh.Height == 0) && (g.startY >= 172 || g.Tab == session.Profile && g.startY >= 114) && g.startY < g.h-80 {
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
			value = &g.composer.Text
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
			limit := 140
			if g.Field == "post-text" {
				limit = 4096
				if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && utf8.RuneCountInString(*value) < limit {
					*value += "\n"
				}
			}
			for _, r := range ebiten.AppendInputChars(nil) {
				if utf8.RuneCountInString(*value) < limit {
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
	if g.composer.Mode != "" {
		return
	}
	if g.Tab == session.Profile && delta != 0 && len(g.mine) > 0 {
		g.dirty = true
	}
	if g.Tab == session.Feed || g.Tab == session.Profile {
		l := &g.Lists[g.Tab]
		l.Scroll = min(g.scrollLimit, max(0, l.Scroll+delta))
	} else if g.Tab == session.Chats && g.Selected != "" {
		g.Drafts[g.Selected].Move(delta, g.scrollLimit)
	}
}
