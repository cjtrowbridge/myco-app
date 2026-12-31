package ui

import (
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"strings"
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
	if c.Sync == nil && id == "post-text" {
		id = "post-text-focus"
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
	shift := c.refresh.Height
	c.label(title, x, 158+shift, -28, w-112, white)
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
		c.box(left, 122+shift, 52, 52, fill)
		c.button(id, label, left, 122+shift, 52, 52)
		if c.Sync == nil {
			mid := left + 26
			if i == 0 {
				vector.StrokeCircle(c.dst, float32(2*mid-5), float32(290+2*shift), 17, 5, white, true)
				vector.StrokeLine(c.dst, float32(2*mid+7), float32(302+2*shift), float32(2*mid+22), float32(317+2*shift), 6, white, true)
			} else {
				for j := 0; j < 2; j++ {
					c.box(mid-10, 136+shift+j*13, 20, 11, white)
					c.box(mid-4, 139+shift+j*13, 8, 2, blue)
				}
			}
		}
	}
	top := 184 + shift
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

func (c canvas) profile(x, w int) {
	bottom := c.h - 80
	c.stream(x, w, 114+c.refresh.Height, bottom, c.content.Profile, c.mine)
}

func (c canvas) feed(x, w int) {
	c.stream(x, w, c.heading("Feed", x, w), c.h-80, c.content.Feed, nil)
}

func (c canvas) stream(x, w, top, bottom int, samples, own []session.Post) {
	l := &c.Lists[c.Tab]
	v := canvas{c.Game, c.dst.SubImage(image.Rect(x*2, top*2, (x+w)*2, bottom*2)).(*ebiten.Image)}
	first := top
	if c.Tab == session.Profile {
		first += 148
		// Clamp before painting when the keyboard closes or the window grows.
		if len(own) == 0 {
			l.Scroll = min(l.Scroll, max(0, first+len(samples)*194-bottom))
		}
		y := top - l.Scroll
		if y+148 > top {
			v.label("My Profile", x, y+44, -28, w, white)
			v.mark(x, y+64, 68)
			v.label("Rowan", x+82, y+91, -21, w-82, white)
			v.label("Collector of small forest stories.", x+82, y+117, 14, w-82, muted)
		}
	}
	y := first - l.Scroll
	count := 0
	for i := 0; i < len(samples)+len(own); i++ {
		var p session.Post
		if i < len(own) {
			p = own[len(own)-1-i]
		} else {
			idx := i - len(own)
			if l.Reverse {
				idx = len(samples) - 1 - idx
			}
			p = samples[idx]
		}
		if (l.Query != "" || l.Filter != 0) && !l.Matches(p.Kind, p.Author+" "+p.Title+" "+p.Line1+" "+p.Line2) {
			continue
		}
		count++
		height := 182
		var lines []string
		if p.Memo != "" {
			if transcript := strings.TrimSpace(p.Line1); transcript != "" {
				lines = c.lines("“"+transcript+"”", w-32, 16)
			}
			height = 134 + len(lines)*25
		} else if p.Title == "" {
			lines = c.lines(p.Line1, w-32, 16)
			height = 90 + len(lines)*25
		}
		if y+height < top || y >= bottom {
			y += height + 12
			continue
		}
		tint, kind := mint, "Field notes"
		if p.Kind == 2 {
			tint, kind = peach, "Event"
		}
		v.box(x, y, w, height, panel)
		v.dot(x+34, y+34, 19, tint)
		v.label(p.Author[:1], x+29, y+40, -16, 30, bg)
		v.label(p.Author, x+64, y+30, -17, w-76, white)
		v.label(kind+"  ·  "+p.When, x+64, y+51, 13, w-76, muted)
		if p.Memo != "" || lines != nil {
			baseline := y + 91
			if p.Memo != "" {
				baseline += 44
				action := "Play"
				if c.playing == p.Memo {
					action = "Stop"
				}
				v.label("Voice Memo", x+54, y+99, -17, w-154, mint)
				v.box(x+w-88, y+68, 72, 48, blue)
				v.label(action, x+w-69, y+98, -16, 52, white)
				start, end := max(top, y+66), min(bottom, y+118)
				if end-start >= 48 {
					v.button("play:"+p.Memo, action+" voice memo", x+16, start, w-32, end-start)
				}
			}
			for j, line := range lines {
				row := baseline + j*25
				if row >= top && row < bottom+22 {
					v.label(line, x+16, row, 16, w-30, white)
				}
			}
		} else {
			v.label(p.Title, x+16, y+94, -21, w-30, white)
			v.label(p.Line1, x+16, y+127, 15, w-30, white)
			v.label(p.Line2, x+16, y+153, 15, w-30, white)
		}
		y += height + 12
	}
	c.scrollLimit = max(0, y+l.Scroll-bottom)
	l.Scroll = min(l.Scroll, c.scrollLimit)
	if count == 0 {
		c.label("No matching posts", x, top+34, 16, w, muted)
	}
}
