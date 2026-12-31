package ui

import (
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
)

func (c canvas) field(id, value, hint string, x, y, w int) {
	c.box(x, y, w, 56, panel)
	if c.Sync == nil {
		col := white
		if value == "" {
			value = hint
			col = muted
		}
		c.label(value, x+12, y+35, 16, w-24, col)
		if c.Field == "draft:"+c.Selected && id == "edit" || c.Field == id {
			c.box(x, y+54, w, 2, mint)
		}
	}
	if c.Sync != nil && id == "edit" {
		id = "draft:" + c.Selected
	}
	if c.Sync != nil && id == "query" {
		id = "query:" + session.Names[c.Tab]
	}
	c.button(id, value, x, y, w, 56)
}

func (c canvas) heading(title string, x, w int) int {
	l := c.Lists[c.Tab]
	c.label(title, x, 158, -28, w-112, white)
	for i, id := range []string{"search", "options"} {
		left := x + w - 108 + i*56
		active := l.Searching
		label := "Search " + title
		if i == 1 {
			active = l.Options || l.Filter != 0 || l.Reverse
			label = "Sort and filter " + title
		}
		fill := panel
		if active {
			fill = blue
		}
		c.box(left, 122, 52, 52, fill)
		c.button(id, label, left, 122, 52, 52)
		if c.Sync == nil {
			mid := left + 26
			if i == 0 {
				vector.StrokeCircle(c.dst, float32(2*mid-5), 290, 17, 5, white, true)
				vector.StrokeLine(c.dst, float32(2*mid+7), 302, float32(2*mid+22), 317, 6, white, true)
			} else {
				for j := 0; j < 2; j++ {
					c.box(mid-10, 136+j*13, 20, 11, white)
					c.box(mid-4, 139+j*13, 8, 2, blue)
				}
			}
		}
	}
	top := 184
	if l.Searching {
		c.field("query", l.Query, "Search "+title, x, top, w)
		top += 64
	}
	if l.Options {
		order := "Newest first"
		if l.Reverse {
			order = "Oldest first"
		}
		filters := []string{"All chats", "Direct", "Groups"}
		if c.Tab == session.Feed {
			filters = []string{"All posts", "Field notes", "Events"}
		}
		for i, label := range []string{order, filters[l.Filter]} {
			left := x + i*(w/2+4)
			c.box(left, top, w/2-4, 48, panel)
			c.label(label, left+10, top+30, -15, w/2-16, mint)
			c.button([]string{"sort", "filter"}[i], []string{"Change order, ", "Change filter, "}[i]+label, left, top, w/2-4, 48)
		}
		top += 56
	}
	return top
}

var posts = [...]struct {
	author, when, title, line1, line2 string
	kind                              int
}{
	{"Fern Rivera", "Today", "After the rain", "The red caps are back under the birches.", "Follow the north trail to the stream.", 1},
	{"Mika Chen", "Today", "Saturday spore prints", "Bring a basket and a sheet of black paper.", "Meet at the field station at ten.", 2},
	{"Jules Park", "Yesterday", "A log full of lanterns", "Tiny orange cups lit up the old oak.", "I counted thirty before I lost track.", 1},
	{"Fern Rivera", "Monday", "Trail cleanup", "We’ll start at the footbridge at noon.", "I have spare gloves and bags.", 2},
	{"Mika Chen", "Sunday", "Under the magnifier", "A drop of pond water, a little sunlight,", "and a whole world comes into focus.", 1},
	{"Jules Park", "Saturday", "First chanterelles", "A little gold beside the mossy steps.", "I left them for the next walker.", 1},
}

func (c canvas) feed(x, w int) {
	top := c.heading("Feed", x, w)
	l := &c.Lists[session.Feed]
	var found [len(posts)]int
	count := 0
	for i := range posts {
		if l.Reverse {
			i = len(posts) - 1 - i
		}
		p := posts[i]
		if l.Matches(p.kind, p.author+" "+p.title+" "+p.line1+" "+p.line2) {
			found[count] = i
			count++
		}
	}
	c.scrollLimit = max(0, top+count*194-c.h)
	l.Scroll = min(l.Scroll, c.scrollLimit)
	if count == 0 {
		c.label("No matching posts", x, top+34, 16, w, muted)
		return
	}
	v := canvas{c.Game, c.dst.SubImage(image.Rect(x*2, top*2, (x+w)*2, c.h*2)).(*ebiten.Image)}
	for n, i := range found[:count] {
		y := top + n*194 - l.Scroll
		if y+182 < top || y >= c.h {
			continue
		}
		p := posts[i]
		tint, kind := mint, "Field notes"
		if p.kind == 2 {
			tint, kind = peach, "Event"
		}
		v.box(x, y, w, 182, panel)
		v.dot(x+34, y+34, 19, tint)
		v.label(p.author[:1], x+29, y+40, -16, 30, bg)
		v.label(p.author, x+64, y+30, -17, w-76, white)
		v.label(kind+"  ·  "+p.when, x+64, y+51, 13, w-76, muted)
		v.label(p.title, x+16, y+94, -21, w-30, white)
		v.label(p.line1, x+16, y+127, 15, w-30, white)
		v.label(p.line2, x+16, y+153, 15, w-30, white)
	}
}
