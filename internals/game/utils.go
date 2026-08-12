package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func CheckBoundaries(pos rl.Vector2, radius float32) rl.Vector2 {
	result := rl.NewVector2(pos.X, pos.Y)

	if pos.X > SCREEN_WIDTH+radius {
		result.X = -radius
	} else if pos.X < -radius {
		result.X = SCREEN_WIDTH + radius
	}

	if pos.Y > SCREEN_HEIGHT+radius {
		result.Y = -radius
	} else if pos.Y < -radius {
		result.Y = SCREEN_HEIGHT + radius
	}

	return result
}

func IsOutOfBounds(pos rl.Vector2, radius float32) bool {
	return pos.X > SCREEN_WIDTH+radius || pos.X < -radius || pos.Y > SCREEN_HEIGHT+radius || pos.Y < -radius
}

func CollidesWith(objectA Object, objectB Object) bool {
	return objectA.pos.Distance(objectB.pos) <= objectA.radius+objectB.radius
}

const MAX_RANGE = 1_000_000

func GetRandomFloat() float32 {
	return float32(rl.GetRandomValue(0, MAX_RANGE)) / MAX_RANGE
}
