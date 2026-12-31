// Command app runs the local Myco shell.
package main

import (
	"github.com/cjtrowbridge/myco-app/internal/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"log"
)

func main() {
	ebiten.SetFPSMode(ebiten.FPSModeVsyncOffMinimum)
	ebiten.SetWindowTitle("Myco")
	ebiten.SetWindowSizeLimits(340, 440, -1, -1)
	ebiten.SetWindowSize(940, 700)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowIcon([]image.Image{ui.Icon()})
	if err := ebiten.RunGame(ui.NewGame()); err != nil {
		log.Fatal(err)
	}
}
