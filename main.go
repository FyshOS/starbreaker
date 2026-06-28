// Starbreaker — a neon vector take on the arcade classic Asteroids, built with
// Fyne. Drift through a glowing nebula, blast the rocks into ever-smaller pieces,
// dodge the hunting saucer, and clear wave after escalating wave.
//
// The ship, rocks, saucer and shots are drawn with the canvas.ArbitraryPolygon
// vector primitive; the animated backdrop is a GLSL canvas.Shader.
//
// Controls:
//
//	← →  / A D     rotate
//	↑    / W       thrust
//	Space          fire · start · play again
//	H / ↓          hyperspace (random jump)
//	P              pause / resume
//	R              restart
//	M              mute / unmute (remembered between runs)
//
// Play also pauses automatically whenever the app leaves the foreground.
package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

const targetFPS = 60

func main() {
	a := app.NewWithID("com.fyshos.starbreaker")
	a.Settings().SetTheme(newGameTheme())
	w := a.NewWindow("Starbreaker")
	w.SetPadded(false)

	game := NewGame()
	sound := newSoundPlayer()
	// Restore the saved mute preference, then expose toggling it (persisting the
	// new value) and querying it to the board for the M key and HUD indicator.
	sound.SetMuted(a.Preferences().Bool("sound.mute"))
	game.onSound = sound.Play

	board := NewBoard(game)
	board.muted = sound.IsMuted
	board.toggleMute = func() bool {
		m := sound.ToggleMuted()
		a.Preferences().SetBool("sound.mute", m)
		return m
	}
	w.SetContent(container.NewStack(board))
	w.Resize(fyne.NewSize(560, 560))

	// Give the board keyboard focus so held keys reach it immediately.
	w.Canvas().Focus(board)

	a.Lifecycle().SetOnExitedForeground(func() {
		game.Pause()
		board.Refresh()
	})

	startLoop(game, board)
	w.ShowAndRun()
}

// startLoop drives the simulation on a fixed-rate ticker. All state changes and
// the canvas refresh are marshalled onto the UI goroutine via fyne.Do, so the
// model is only ever touched from one thread and needs no locking.
func startLoop(game *Game, board *Board) {
	go func() {
		ticker := time.NewTicker(time.Second / targetFPS)
		defer ticker.Stop()
		last := time.Now()
		for now := range ticker.C {
			dt := float32(now.Sub(last).Seconds())
			last = now
			if dt > 0.05 { // clamp after a stall so nothing teleports across the field
				dt = 0.05
			}
			fyne.Do(func() {
				if game.Tick(dt) {
					board.Refresh()
				}
			})
		}
	}()
}
