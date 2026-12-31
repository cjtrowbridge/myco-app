package ui

import (
	"bytes"
	_ "embed"
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"image"
	"image/color"
	"image/png"
	"strings"
)

//go:embed logo.png
var art []byte

func Icon() image.Image {
	m, err := png.Decode(bytes.NewReader(art))
	if err != nil {
		panic(err)
	}
	return m
}

type ink = color.RGBA

func rgb(v uint32) ink { return ink{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255} }

var (
	bg         = rgb(0x0f121c)
	panel      = rgb(0x191e2e)
	blue       = rgb(0x365990)
	line       = rgb(0x30394f)
	white      = rgb(0xf4f6ff)
	muted      = rgb(0xb2bed6)
	mint       = rgb(0x80e1c1)
	peach      = rgb(0xffaa8c)
	regular, _ = opentype.Parse(goregular.TTF)
	bold, _    = opentype.Parse(gobold.TTF)
)

type canvas struct {
	*Game
	dst *ebiten.Image
}

func (c canvas) box(x, y, w, h int, col ink) {
	if w > 0 && h > 0 {
		vector.FillRect(c.dst, float32(2*x), float32(2*y), float32(2*w), float32(2*h), col, false)
	}
}
func (c canvas) dot(x, y, r int, col ink) {
	vector.FillCircle(c.dst, float32(2*x), float32(2*y), float32(2*r), col, true)
}
func (c canvas) label(s string, x, y, sz, limit int, col ink) {
	if limit <= 0 {
		return
	}
	if c.faces == nil {
		c.faces = map[int]font.Face{}
	}
	key := sz
	if c.large {
		key += 100
	}
	f := c.faces[key]
	if f == nil {
		face := regular
		size := sz
		if sz < 0 {
			face = bold
			size = -sz
		}
		if c.large {
			size += 2
		}
		f, _ = opentype.NewFace(face, &opentype.FaceOptions{Size: float64(2 * size), DPI: 72})
		c.faces[key] = f
	}
	s = strings.ReplaceAll(s, "\n", " ")
	if font.MeasureString(f, s).Ceil() > 2*limit {
		r := []rune(s)
		for len(r) > 0 && font.MeasureString(f, string(r)+"…").Ceil() > 2*limit {
			r = r[:len(r)-1]
		}
		s = string(r) + "…"
	}
	text.Draw(c.dst, s, f, x*2, y*2, col)
}
func (c canvas) mark(x, y, size int) {
	if c.logo == nil {
		c.logo = ebiten.NewImageFromImage(Icon())
	}
	var opt ebiten.DrawImageOptions
	opt.GeoM.Scale(float64(size)/96, float64(size)/96)
	opt.GeoM.Translate(float64(2*x), float64(2*y))
	opt.Filter = ebiten.FilterLinear
	c.dst.DrawImage(c.logo, &opt)
}
func (c canvas) button(id, name string, x, y, w, h int) {
	r := image.Rect(x, y, x+w, y+h)
	if c.focus == len(c.Controls) {
		vector.StrokeRect(c.dst, float32(x*2+2), float32(y*2+2), float32(2*w-4), float32(2*h-4), 4, mint, true)
	}
	c.Controls = append(c.Controls, Control{id, name, r})
}

type chat struct {
	id, title, preview, when, initial string
	tint                              ink
}

var chats = []chat{
	{"fern", "Fern Rivera", "Those little red caps are back!", "10:42", "F", mint},
	{"club", "Field Notes", "Mika: Meet at the north trail?", "09:18", "FN", peach},
}

func (g *Game) Draw(dst *ebiten.Image) {
	c := canvas{g, dst}
	dst.Fill(bg)
	g.Controls = g.Controls[:0]
	w := min(980, g.w)
	x := (g.w - w) / 2
	c.mark(x+12, 8, 44)
	c.label("Myco", x+60, 39, -23, 110, white)
	c.label("LOCAL SAMPLE", x+w-127, 35, -12, 125, mint)
	tw := (w - 32) / 4
	for i, name := range session.Names {
		xx := x + 10 + i*(tw+4)
		active := session.Tab(i) == g.Tab
		fill := panel
		desc := name
		if active {
			fill = blue
			desc += ", selected"
		}
		c.box(xx, 62, tw, 52, fill)
		if active {
			c.box(xx, 111, tw, 3, mint)
		}
		c.tabIcon(i, xx+tw/2, 77)
		off := []int{17, 15, 29, 25}[i]
		if c.large {
			off += 3
		}
		c.label(name, xx+tw/2-off, 104, -13, tw/2+off-1, white)
		c.button(name, desc, xx, 62, tw, 52)
	}
	x += 16
	w -= 32
	switch g.Tab {
	case session.Chats:
		if g.Selected == "" || w >= 720 {
			cw := w
			if w >= 720 {
				cw = 277
			}
			c.list(x, cw)
			x += cw + 18
			w -= cw + 18
		}
		if w > 0 {
			if g.Selected != "" {
				c.detail(x, w)
			} else {
				c.mark(x+w/2-52, 166, 104)
				c.label("Choose a conversation", x+w/2-95, 305, 18, w, muted)
			}
		}
	case session.Feed:
		c.label("Feed", x, 158, -28, w, white)
		c.box(x, 183, w, 208, panel)
		c.dot(x+35, 218, 19, mint)
		c.label("F", x+30, 224, -16, 30, bg)
		c.label("Fern Rivera", x+66, 216, -17, w-80, white)
		c.label("Field journal  /  Today", x+66, 236, 13, w-80, muted)
		c.label("After the rain", x+18, 280, -23, w-28, white)
		c.label("The amanitas are back under the birches.", x+18, 313, 15, w-30, white)
		c.label("Follow the north trail to the stream.", x+18, 339, 15, w-30, white)
	case session.Profile:
		c.label("My Profile", x, 158, -28, w, white)
		c.mark(x, 183, 108)
		c.label("Rowan", x+120, 232, -23, w-120, white)
		c.label("Sample profile", x+120, 259, 15, w-120, mint)
		c.label("Collector of small forest stories.", x, 328, 17, w, muted)
	case session.Settings:
		c.label("Settings", x, 158, -28, w, white)
		c.box(x, 184, w, 68, panel)
		c.label("Larger text", x+16, 225, -17, w-85, white)
		value := "Off"
		if g.large {
			value = "On"
		}
		c.label(value, x+w-54, 225, -16, 46, mint)
		c.button("large", "Larger text, "+value, x, 184, w, 68)
		c.label("Changes last until you close this demo.", x, 286, 14, w, muted)
		if g.Check != nil {
			c.label("GITHUB UPDATES · DEVELOPMENT", x, 328, -12, w, mint)
			c.box(x, 342, w, 78, panel)
			c.label("Check for updates", x+16, 372, -16, w-24, white)
			c.label(g.updateStatus, x+16, 401, 13, w-22, muted)
			c.button("check", "Check for updates. Build "+g.updateStatus, x, 342, w, 78)
		}
	}
	if g.dirty || g.width != g.w || g.height != g.h {
		g.width, g.height = g.w, g.h
		g.dirty = false
		if g.Sync != nil {
			g.Sync(g.Controls, g.w, g.h)
		}
	}
}
func (c canvas) list(x, w int) {
	c.label("Chats", x, 158, -28, w, white)
	c.label("CONVERSATIONS", x, 199, -12, w, mint)
	i := 0
	for _, a := range chats {
		if c.hidden == a.id {
			continue
		}
		y := 214 + i*94
		i++
		fill := panel
		if c.Selected == a.id {
			fill = blue
		}
		c.box(x, y, w, 84, fill)
		c.box(x, y, 3, 84, a.tint)
		c.dot(x+38, y+42, 22, a.tint)
		c.label(a.initial, x+38-5*len(a.initial), y+48, -16, 35, bg)
		c.label(a.title, x+73, y+34, -17, w-133, white)
		c.label(a.when, x+w-56, y+33, 13, 55, muted)
		s := a.preview
		if d := c.Drafts[a.id]; d != nil && d.Text != "" {
			s = "Draft: " + d.Text
		}
		c.label(s, x+73, y+60, 14, w-83, muted)
		c.button(a.id, a.title+", "+s, x, y, w, 84)
	}
	if c.Missing {
		c.label("Chat unavailable.", x, 348, 15, w, peach)
		c.label("Restore sample", x, 390, -15, w, mint)
		c.button("restore", "Restore sample chat", x, 360, w, 48)
	}
}
func (c canvas) detail(x, w int) {
	a := chats[0]
	if c.Selected == chats[1].id {
		a = chats[1]
	}
	d := c.Drafts[a.id]
	c.label("‹ Back", x, 153, -16, 79, mint)
	c.button("back", "Back to chats", x, 119, 78, 50)
	c.label(a.title, x+74, 154, -18, w-135, white)
	if c.hidden == "" {
		c.label("Hide", x+w-49, 153, 14, 48, muted)
		c.button("remove", "Hide sample chat", x+w-57, 119, 57, 50)
	}
	c.box(x, 171, w, 1, line)
	history := []string{"Look what I found by the creek.", "The little mushrooms?", "Yes! Right under the birches.", "I’ll bring my camera.", "Those little red caps are back!"}
	if a.id == "club" {
		history = []string{"Mika: Good morning, everyone!", "Morning!", "Fern: The creek is running.", "Did you see the little bridge?", "Mika: Yes, just past the pines.", "Mika: Walk this morning?", "Count me in.", "Fern: I can bring a field guide.", "Great! Where should we meet?", "Mika: Meet at the north trail?"}
	}
	bottom := c.h - 116
	c.scrollLimit = max(0, len(history)*68-(bottom-180))
	if bottom > 180 {
		view := canvas{c.Game, c.dst.SubImage(image.Rect(x*2, 360, (x+w)*2, bottom*2)).(*ebiten.Image)}
		for i, s := range history {
			y := 180 + i*68 - d.Offset(c.scrollLimit)
			bx := x
			fill := panel
			bw := min(310, w-14)
			if i%2 == 1 {
				bx = x + w - bw
				fill = blue
			}
			view.box(bx, y, bw, 54, fill)
			view.label(s, bx+12, y+33, 15, bw-20, white)
		}
	}
	y := c.h - 96
	c.box(x, y, w, 56, panel)
	s := d.Text
	col := white
	if s == "" {
		s = "Write a local draft…"
		col = muted
	}
	if d.Editing {
		c.box(x, y+54, w, 2, mint)
	}
	c.label(s, x+14, y+35, 16, w-30, col)
	c.button("edit", "Edit draft for "+a.title+", "+s, x, y, w, 56)
	c.label("Sample only  ·  No messages sent", x, c.h-14, 13, w, muted)
}

// Small, resolution-independent tab marks. Labels remain visible.
func (c canvas) tabIcon(i, x, y int) {
	switch session.Tab(i) {
	case session.Chats:
		c.box(x-9, y-7, 18, 12, white)
		c.box(x-6, y+4, 4, 4, white)
		for j := -5; j <= 5; j += 5 {
			c.dot(x+j, y-1, 1, bg)
		}
	case session.Feed:
		for j := -6; j <= 6; j += 6 {
			c.box(x-9, y+j, 3, 2, white)
			c.box(x-4, y+j, 13, 2, white)
		}
	case session.Profile:
		c.mark(x-12, y-12, 24)
	case session.Settings:
		for _, p := range []image.Point{{-5, -5}, {5, 5}, {-5, 5}, {5, -5}, {0, -7}, {0, 7}, {-7, 0}, {7, 0}} {
			c.dot(x+p.X, y+p.Y, 2, white)
		}
		c.dot(x, y, 7, white)
		c.dot(x, y, 3, blue)
	}
}
