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

type post struct {
	author, when, title, line1, line2 string
	kind                              int
}

var posts = []post{
	{"Fern Rivera", "Today", "After the rain", "The red caps are back under the birches.", "Follow the north trail to the stream.", 1},
	{"Mika Chen", "Today", "Saturday spore prints", "Bring a basket and a sheet of black paper.", "Meet at the field station at ten.", 2},
	{"Jules Park", "Yesterday", "A log full of lanterns", "Tiny orange cups lit up the old oak.", "I counted thirty before I lost track.", 1},
	{"Fern Rivera", "Monday", "Trail cleanup", "We’ll start at the footbridge at noon.", "I have spare gloves and bags.", 2},
	{"Mika Chen", "Sunday", "Under the magnifier", "A drop of pond water, a little sunlight,", "and a whole world comes into focus.", 1},
	{"Jules Park", "Saturday", "First chanterelles", "A little gold beside the mossy steps.", "I left them for the next walker.", 1},
	{"Fern Rivera", "Friday", "A garden in a jar", "Our moss terrarium has a new resident.", "A fern unfurled beside the glass.", 1},
	{"Jules Park", "Thursday", "Sketch walk", "Pack a pencil and a small notebook.", "We’ll draw the trees along the ridge.", 2},
	{"Mika Chen", "Wednesday", "The tide line", "A ribbon of kelp along the beach", "marks how high the tide rose last night.", 1},
	{"Fern Rivera", "Tuesday", "Seed swap", "Bring seeds to the library courtyard.", "There’s room for cuttings too.", 2},
}

var profileSamples = []post{
	{"Rowan", "Today", "Creekside sketch", "A pair of red caps under a birch.", "I drew them before the rain came back.", 1},
	{"Rowan", "Yesterday", "The quiet hour", "A wren was singing by the gate.", "I sat with my tea and listened.", 1},
	{"Rowan", "Monday", "A map of small things", "I’m marking every stump on the trail.", "Each one has a tiny forest of its own.", 1},
	{"Rowan", "Sunday", "A walk at dusk", "Meet at the park entrance at six.", "Bring a light for the walk home.", 2},
}

func (c canvas) profile(x, w int) {
	bottom := c.h - 80
	if c.writing {
		y := bottom - 60
		c.field("post-text", c.postDraft, "Write a post", x, y, w-82)
		c.box(x+w-74, y, 74, 56, blue)
		c.label("Post", x+w-54, y+35, -16, 51, white)
		c.button("publish", "Post to profile", x+w-74, y, 74, 56)
		bottom -= 68
	}
	c.stream(x, w, 114, bottom, profileSamples, c.mine)
}

func (c canvas) feed(x, w int) {
	c.stream(x, w, c.heading("Feed", x, w), c.h-80, posts, nil)
}

func (c canvas) stream(x, w, top, bottom int, samples, own []post) {
	l := &c.Lists[c.Tab]
	v := canvas{c.Game, c.dst.SubImage(image.Rect(x*2, top*2, (x+w)*2, bottom*2)).(*ebiten.Image)}
	first := top
	if c.Tab == session.Profile {
		first += 148
		// Clamp before painting when the keyboard closes or the window grows.
		l.Scroll = min(l.Scroll, max(0, first+(len(samples)+len(own))*194-bottom))
		y := top - l.Scroll
		if y+148 > top {
			v.label("My Profile", x, y+44, -28, w, white)
			v.mark(x, y+64, 68)
			v.label("Rowan", x+82, y+91, -21, w-82, white)
			v.label("Collector of small forest stories.", x+82, y+117, 14, w-82, muted)
		}
	}
	count := 0
	for i := 0; i < len(samples)+len(own); i++ {
		var p post
		if i < len(own) {
			p = own[len(own)-1-i]
		} else {
			idx := i - len(own)
			if l.Reverse {
				idx = len(samples) - 1 - idx
			}
			p = samples[idx]
		}
		if (l.Query != "" || l.Filter != 0) && !l.Matches(p.kind, p.author+" "+p.title+" "+p.line1+" "+p.line2) {
			continue
		}
		y := first + count*194 - l.Scroll
		count++
		if y+182 < top || y >= bottom {
			continue
		}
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
	c.scrollLimit = max(0, first+count*194-bottom)
	l.Scroll = min(l.Scroll, c.scrollLimit)
	if count == 0 {
		c.label("No matching posts", x, top+34, 16, w, muted)
	}
}
