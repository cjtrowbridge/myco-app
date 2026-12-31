package ui

import (
	"image"
	"math"
	"time"

	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (c canvas) indicator() {
	r := c.refresh
	if r.Height == 0 || c.Tab == session.Settings {
		return
	}
	if r.Failed && r.Started.IsZero() {
		msg := "Cannot read bundled " + session.Names[c.Tab] + " data. Tap to retry."
		for i, line := range c.lines(msg, c.w-32, 14) {
			c.label(line, 16, 132+i*20, 14, c.w-32, peach)
		}
		c.button("refresh", msg, 0, 114, c.w, session.Reveal)
		return
	}
	// Clip the arrow at the tab strip until the complete disc is exposed.
	dst := c.dst.SubImage(image.Rect(0, 228, 2*c.w, 228+2*r.Height)).(*ebiten.Image)
	x, y := float32(c.w), float32(228+2*r.Height-session.Reveal)
	angle := float64(r.Height-session.Reveal) * math.Pi / session.Reveal
	col := muted
	if r.Height == session.Reveal {
		col = mint
	}
	if !r.Started.IsZero() {
		angle = time.Since(r.Started).Seconds() * 2 * math.Pi / 0.65
		c.button("refresh", "Refreshing", c.w/2-24, 114, 48, 48)
	}
	vector.FillCircle(dst, x, y, session.Reveal, panel, true)
	point := func(a, rad float64) (float32, float32) {
		return x + float32(math.Cos(a)*rad), y + float32(math.Sin(a)*rad)
	}
	var arc vector.Path
	arc.Arc(x, y, 22, float32(angle+0.8-2*math.Pi), float32(angle), vector.Clockwise)
	ax, ay := point(angle, 22)
	for _, radius := range []float64{13, 32} {
		arc.MoveTo(ax, ay)
		arc.LineTo(point(angle-0.42, radius))
	}
	var opt vector.DrawPathOptions
	opt.ColorScale.ScaleWithColor(col)
	opt.AntiAlias = true
	vector.StrokePath(dst, &arc, &vector.StrokeOptions{Width: 6, LineCap: vector.LineCapRound}, &opt)
}
