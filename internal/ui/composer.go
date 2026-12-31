package ui

import (
	"golang.org/x/image/font"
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

func (c canvas) compose(x, w int) {
	title := "New post"
	if c.composer.Mode == "voice" {
		title = "Voice memo"
	}
	c.label(title, x, 158, -25, w-90, white)
	c.label("Cancel", x+w-65, 154, -16, 65, mint)
	c.button("back", "Cancel", x+w-80, 120, 80, 54)
	action := func(id, label string, y int) {
		c.box(x, y, w, 54, blue)
		c.label(label, x+18, y+34, -17, w-28, white)
		c.button(id, label, x, y, w, 54)
	}
	if c.composer.Mode == "write" {
		h := c.h - 270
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
		action("publish", "Post", c.h-72)
		return
	}
	c.label("For My Profile", x, 205, -17, w, white)
	if c.Voice == nil {
		c.label("Recording is available on Android.", x, 248, 16, w, muted)
		return
	}
	status := c.composer.Status
	if status == "" {
		status = "Up to 2 minutes"
	}
	c.label(status, x, 244, 16, w, muted)
	switch {
	case status == "Recording…":
		action("stop-record", "Stop recording", 270)
	case c.composer.Memo != "":
		label := "Play preview"
		if c.playing == c.composer.Memo {
			label = "Stop playback"
		}
		action("preview", label, 270)
		action("discard", "Discard recording", 336)
		action("publish", "Post", c.h-72)
	default:
		action("record", "Record", 270)
	}
}
