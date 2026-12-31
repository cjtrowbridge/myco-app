package ui

import (
	"golang.org/x/image/font"
	"math"
	"strings"
)

func (c canvas) lines(value string, width, size int) []string {
	face := c.face(size)
	var lines []string
	for part := range strings.SplitSeq(value, "\n") {
		start, space, used := 0, -1, 0
		for i, r := range part {
			advance, _ := face.GlyphAdvance(r)
			if used+advance.Ceil() > 2*width && i > start {
				end := i
				if space > start {
					end = space + 1
				}
				lines = append(lines, part[start:end])
				start = end
				used = font.MeasureString(face, part[start:i]).Ceil()
			}
			if r == ' ' {
				space = i
			}
			used += advance.Ceil()
		}
		lines = append(lines, part[start:])
	}
	return lines
}

func (g *Game) busy() bool {
	s := g.composer.Status
	return s == "Recording…" || s == "Listening…" || s == "Finishing…"
}

func (c canvas) wave(x, y, w int) {
	c.box(x, y, w, 34, panel)
	for i, peak := range c.levels {
		half := max(1, int(16*math.Sqrt(float64(peak)/32768)))
		c.box(x+i*w/len(c.levels), y+17-half, max(2, w/len(c.levels)-2), 2*half, mint)
	}
}

func (c canvas) compose(x, w int) {
	if c.composer.Mode == "drafts" {
		c.drafts(x, w)
		return
	}
	red := rgb(0xb7253b)
	action := func(id, label string, left, y, width int, fill ink) {
		c.box(left, y, width, 54, fill)
		if id != "dictate" && id != "stop-dictation" {
			c.label(label, left+12, y+34, -16, width-18, white)
		}
		c.button(id, label, left, y, width, 54)
	}
	status := c.composer.Status
	if c.speechError != "" {
		status = c.speechError
	}
	if c.composer.Mode == "write" {
		c.label("New post", x, 158, -25, w-118, white)
		if c.Voice != nil && !c.busy() {
			c.label("Read / Stop", x+w-104, 153, -15, 104, mint)
			c.button("read", "Read post aloud or stop", x+w-112, 119, 112, 54)
		}
		y := c.h - 72
		h := y - 196
		if c.busy() {
			h -= 40
			c.wave(x, 184+h+5, w)
		}
		if status != "" {
			lines := c.lines(status, w, 14)
			h -= 6 + len(lines)*20
			for i, line := range lines {
				c.label(line, x, 184+h+18+i*20, 14, w, peach)
			}
		}
		c.box(x, 184, w, h, panel)
		if c.Sync != nil {
			c.button("post-text", c.composer.Text, x, 184, w, h)
		} else {
			lines := c.lines(c.composer.Text, w-30, 17)
			if c.composer.Text == "" {
				lines = []string{"Write a post…"}
			}
			for i, line := range lines[max(0, len(lines)-(h-16)/25):] {
				c.label(line, x+14, 212+i*25, 17, w-28, white)
			}
			c.button("post-text-focus", "Write a post", x, 184, w, h)
		}
		right := x + w
		if c.Voice != nil {
			if c.composer.Status == "Listening…" {
				action("stop-dictation", "Stop dictation", right-56, y, 56, blue)
			} else {
				action("dictate", "Dictate post", right-56, y, 56, blue)
			}
			right -= 64
		}
		action("cancel", "Cancel", right-96, y, 96, red)
		if !c.busy() {
			action("publish", "Post", x, y, right-x-104, blue)
		} else {
			c.box(x, y, right-x-104, 54, panel)
			c.label("Post", x+12, y+34, -16, w, muted)
		}
		return
	}
	c.label("Voice memo", x, 158, -24, w-106, white)
	action("cancel", "Cancel", x+w-96, 121, 96, red)
	if c.Voice == nil {
		c.label("Recording is available on Android.", x, 232, 16, w, muted)
		return
	}
	if status == "" {
		status = "For My Profile  ·  Up to 2 minutes"
	}
	rows := c.lines(status, w, 14)
	for i, line := range rows {
		c.label(line, x, 193+i*20, 14, w, muted)
	}
	shift := max(0, len(rows)-2) * 20
	if c.composer.Status == "Recording…" {
		action("stop-record", "Stop recording", x, 230+shift, w, blue)
	} else if c.composer.Memo != "" {
		label := "Play preview"
		if c.playing == c.composer.Memo {
			label = "Stop playback"
		}
		action("preview", label, x, 230+shift, w-114, blue)
		action("discard", "Discard", x+w-106, 230+shift, 106, panel)
		action("publish", "Post", x, c.h-72, w, blue)
	} else if !c.busy() {
		action("record", "Record", x, 230+shift, w, blue)
	}
	if c.busy() {
		c.wave(x, 300+shift, w)
	}
	lines := c.lines(c.composer.Text, w, 16)
	for i, line := range lines[max(0, len(lines)-max(1, (c.h-433)/24)):] {
		c.label(line, x, 360+shift+i*24, 16, w, white)
	}
}
