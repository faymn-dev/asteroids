package main

import (
	config "github.com/faymn-dev/asteroids/internals"
	"github.com/faymn-dev/asteroids/internals/gameobject"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(config.SCREEN_WIDTH, config.SCREEN_HEIGHT, "asteroids")
	defer rl.CloseWindow()

	center := rl.NewVector2(config.SCREEN_WIDTH/2.0, config.SCREEN_HEIGHT/2.0)
	ship := gameobject.NewShip(center)

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		ship.Update()

		ship.Draw()

		// rl.DrawText("Congrats! You created your first window!", 190, 200, 20, rl.LightGray)
		rl.EndDrawing()
	}
}
