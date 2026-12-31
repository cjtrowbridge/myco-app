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
	f := c.face(sz)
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
func (c canvas) face(sz int) font.Face {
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
	return f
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

func (g *Game) Draw(dst *ebiten.Image) {
	c := canvas{g, dst}
	dst.Fill(bg)
	g.Controls = g.Controls[:0]
	w := min(980, g.w)
	x := (g.w - w) / 2
	c.mark(x+12, 8, 44)
	c.label("Myco", x+60, 39, -23, 110, white)
	tw := (w - 32) / 4
	for i, name := range session.Names {
		xx := x + 10 + i*(tw+4)
		active := g.composer.Mode == "" && session.Tab(i) == g.Tab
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
	if g.composer.Mode != "" {
		c.compose(x, w)
	} else {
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
			c.feed(x, w)
		case session.Profile:
			c.profile(x, w)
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
			c.label("Text size resets when you close Myco.", x, 286, 14, w, muted)
			if g.Check != nil {
				lines := c.lines(g.updateStatus, w-32, 14)
				height := 50 + len(lines)*21
				top := min(342, g.h-80-height)
				if top >= 332 {
					c.label("APP UPDATES", x, top-12, -12, w, mint)
				}
				c.box(x, top, w, height, panel)
				c.label("Check for updates", x+16, top+27, -16, w-24, white)
				for i, line := range lines {
					c.label(line, x+16, top+50+i*21, 14, w-32, muted)
				}
				c.button("check", "Check for updates. Build "+g.updateStatus, x, top, w, height)
			}
		}
		c.indicator()
		c.toolbar()
	}
	ready := g.composer.Mode == "" && g.AtTop(g.scrollLimit) && g.refresh.Started.IsZero()
	if ready != g.canPull && g.PullEnabled != nil {
		g.canPull = ready
		g.PullEnabled(ready)
	}
	if g.dirty || g.width != g.w || g.height != g.h {
		g.width, g.height = g.w, g.h
		g.dirty = false
		if g.Sync != nil {
			g.Sync(g.Controls, g.w, g.h)
			if g.swipePending && g.SwipeDrawn != nil {
				g.swipePending = false
				g.SwipeDrawn()
			}
		}
	}
}
func (c canvas) list(x, w int) {
	top := c.heading("Chats", x, w)
	l := c.Lists[session.Chats]
	i := 0
	for n := range c.content.Chats {
		j := n
		if l.Reverse {
			j = len(c.content.Chats) - 1 - n
		}
		a := c.content.Chats[j]
		tint := mint
		if j == 1 {
			tint = peach
		}
		s := a.History[len(a.History)-1]
		if sent := c.Sent[a.ID]; len(sent) > 0 {
			s = "You: " + sent[len(sent)-1]
		}
		if d := c.Drafts[a.ID]; d != nil && d.Text != "" {
			s = "Draft: " + d.Text
		}
		if !l.Matches(j+1, a.Title+" "+s) {
			continue
		}
		if c.hidden == a.ID {
			continue
		}
		y := top + i*94
		i++
		fill := panel
		if c.Selected == a.ID {
			fill = blue
		}
		c.box(x, y, w, 84, fill)
		c.box(x, y, 3, 84, tint)
		c.dot(x+38, y+42, 22, tint)
		c.label(a.Initial, x+38-5*len(a.Initial), y+48, -16, 35, bg)
		c.label(a.Title, x+73, y+34, -17, w-133, white)
		c.label(a.When, x+w-56, y+33, 13, 55, muted)
		c.label(s, x+73, y+60, 14, w-83, muted)
		c.button(a.ID, a.Title+", "+s, x, y, w, 84)
	}
	if i == 0 && !c.Missing {
		c.label("No matching chats", x, top+35, 16, w, muted)
	}
	if c.Missing {
		y := top + i*94
		c.label("Chat hidden.", x, y+25, 15, w, peach)
		c.label("Restore chat", x, y+68, -15, w, mint)
		c.button("restore", "Restore chat", x, y+38, w, 48)
	}
}
func (c canvas) detail(x, w int) {
	var a session.Conversation
	for _, item := range c.content.Chats {
		if item.ID == c.Selected {
			a = item
			break
		}
	}
	if a.ID == "" {
		return
	}
	d := c.Drafts[a.ID]
	shift := c.refresh.Height
	c.label("‹ Back", x, 153+shift, -16, 79, mint)
	c.button("back", "Back to chats", x, 119+shift, 78, 50)
	c.label(a.Title, x+74, 154+shift, -18, w-135, white)
	if c.hidden == "" {
		c.label("Hide", x+w-49, 153+shift, 14, 48, muted)
		c.button("remove", "Hide chat", x+w-57, 119+shift, 57, 50)
	}
	c.box(x, 171+shift, w, 1, line)
	history := a.History
	sampleCount := len(history)
	history = append(history, c.Sent[a.ID]...)
	bottom := c.h - 152
	c.scrollLimit = max(0, len(history)*68-(bottom-180))
	if bottom > 180 {
		view := canvas{c.Game, c.dst.SubImage(image.Rect(x*2, 360+2*shift, (x+w)*2, bottom*2)).(*ebiten.Image)}
		for i, s := range history {
			y := 180 + shift + i*68 - d.Offset(c.scrollLimit)
			bx := x
			fill := panel
			bw := min(310, w-14)
			if i >= sampleCount || i%2 == 1 {
				bx = x + w - bw
				fill = blue
			}
			view.box(bx, y, bw, 54, fill)
			view.label(s, bx+12, y+33, 15, bw-20, white)
		}
	}
	y := c.h - 140
	c.field("edit", d.Text, "Message", x, y, w-82)
	c.box(x+w-74, y, 74, 56, blue)
	c.label("Send", x+w-58, y+35, -16, 56, white)
	c.button("send", "Send message", x+w-74, y, 74, 56)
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

// Reserve one common strip above the host's safe bottom edge.
func (c canvas) toolbar() {
	slot := min(128, (c.w-48)/5)
	x, y := (c.w-slot*5)/2, c.h-70
	for _, layer := range []struct {
		offset int
		color  ink
	}{{3, line}, {0, blue}} {
		cy := y + 28 + layer.offset
		c.dot(x+28, cy, 28, layer.color)
		c.dot(x+5*slot-28, cy, 28, layer.color)
		c.box(x+28, cy-28, 5*slot-56, 56, layer.color)
	}
	for i, id := range []string{"write", "voice", "camera", "video", "drafts"} {
		left := x + slot*i
		label := []string{"Write a post", "Create voice memo", "Open photo camera", "Open video camera", "Drafts"}[i]
		if c.Sync == nil {
			c.label([]string{"Write", "Voice", "Photo", "Video", "Drafts"}[i], left+slot/2-21, y+34, -15, slot-4, white)
		}
		if i > 0 {
			c.box(left, y+13, 1, 30, muted)
		}
		c.button(id, label, left, y, slot, 56)
	}
	if c.cameraNotice {
		c.box(x, y-38, slot*5, 34, panel)
		c.label("Camera available on Android", x+12, y-15, 15, slot*5-18, white)
	}
}
