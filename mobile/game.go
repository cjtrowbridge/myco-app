// Mobile bridge. Commands cross to the game loop in order.
package mobilegame

import (
	"github.com/cjtrowbridge/myco-app/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/mobile"
)

type Host interface {
	Check(reason string)
	Reset(width, height int)
	Button(id, label string, x, y, w, h int)
	Edit(id, text string)
}

var game *ui.Game

func Start(host Host) {
	game = ui.NewGame()
	game.Sync = func(list []ui.Control, w, h int) {
		host.Reset(w, h)
		for _, b := range list {
			r := b.Bounds
			host.Button(b.ID, b.Name, r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		}
	}
	game.Edit = host.Edit
	game.Check = host.Check
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	mobile.SetGame(game)
}
func Action(id, text string) {
	if game != nil {
		game.Actions <- ui.Action{ID: id, Text: text}
		ebiten.ScheduleFrame()
	}
}
