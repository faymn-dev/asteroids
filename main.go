package main

import (
	"github.com/faymn-dev/asteroids/internals/config"
	"github.com/faymn-dev/asteroids/internals/gameobject"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(config.SCREEN_WIDTH, config.SCREEN_HEIGHT, "asteroids")
	defer rl.CloseWindow()

	center := rl.NewVector2(config.SCREEN_WIDTH/2.0, config.SCREEN_HEIGHT/2.0)

	asteroids := []gameobject.Asteroid{}
	for range 10 {
		asteroids = append(asteroids, *gameobject.NewAsteroid(20, 40))
	}
	ship := gameobject.NewShip(center)

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		for i := range len(asteroids) {
			asteroids[i].Update()
		}
		ship.Update()

		for i := range len(asteroids) {
			asteroids[i].Draw()
		}
		ship.Draw()

		// rl.DrawText("Congrats! You created your first window!", 190, 200, 20, rl.LightGray)
		rl.EndDrawing()
	}
}
