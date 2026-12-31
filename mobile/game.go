// Mobile bridge. Commands cross to the game loop in order.
package mobilegame

import (
	"github.com/cjtrowbridge/myco-app/internal/session"
	"github.com/cjtrowbridge/myco-app/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/mobile"
	"strings"
)

type Host interface {
	DraftDir() string
	Voice(command string)
	PullOffset(height int)
	PullEnabled(enabled bool)
	SwipeDrawn()
	Check(reason string)
	Reset(width, height int, field string)
	Button(id, label string, x, y, w, h int)
}

var game *ui.Game

func Start(host Host) {
	game = ui.NewGame()
	game.SetDraftDir(host.DraftDir())
	game.Sync = func(list []ui.Control, w, h int) {
		field := ""
		for _, b := range list {
			if b.ID == "post-text" || strings.HasPrefix(b.ID, "query:") || strings.HasPrefix(b.ID, "draft:") {
				field += "|" + b.ID + "|"
			}
		}
		host.Reset(w, h, field)
		for _, b := range list {
			r := b.Bounds
			host.Button(b.ID, b.Name, r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		}
	}
	game.PullOffset = host.PullOffset
	game.PullEnabled = host.PullEnabled
	game.SwipeDrawn = host.SwipeDrawn
	game.Check = host.Check
	game.Voice = host.Voice
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	mobile.SetGame(game)
}
func Action(id, text string) {
	if game != nil {
		game.Actions <- ui.Action{ID: id, Text: text}
		ebiten.ScheduleFrame()
	}
}

func RequestFrame() { ebiten.ScheduleFrame() }

// SaveDraft runs before suspension without accessing the game loop.
func SaveDraft(dir, id, text string) error {
	return session.DraftStore(dir).SaveText(id, text)
}
