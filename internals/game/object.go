package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Object struct {
	pos    rl.Vector2
	vel    rl.Vector2
	radius float32

	queueFree bool
}
