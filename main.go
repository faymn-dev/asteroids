package main

import (
	"github.com/faymn-dev/asteroids/internals/game"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(game.SCREEN_WIDTH, game.SCREEN_HEIGHT, "asteroids")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	state := game.NewState()

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		state.Update()
		state.Draw()

		rl.EndDrawing()
	}
}
