package utils

import (
	"github.com/faymn-dev/asteroids/internals/config"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func CheckBoundaries(pos rl.Vector2, radius float32) rl.Vector2 {
	result := rl.NewVector2(pos.X, pos.Y)

	if pos.X > config.SCREEN_WIDTH+radius {
		result.X = -radius
	} else if pos.X < -radius {
		result.X = config.SCREEN_WIDTH + radius
	}

	if pos.Y > config.SCREEN_HEIGHT+radius {
		result.Y = -radius
	} else if pos.Y < -radius {
		result.Y = config.SCREEN_HEIGHT + radius
	}

	return result
}

const MAX_RANGE = 100_000

func GetRandomFloat() float32 {
	return float32(rl.GetRandomValue(0, MAX_RANGE)) / MAX_RANGE
}
