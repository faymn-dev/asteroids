package game

import (
	"math"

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

func GetScreenCenter() rl.Vector2 {
	return rl.NewVector2(SCREEN_WIDTH/2.0, SCREEN_HEIGHT/2.0)
}

// angle in degrees
func PolarToVector(r float32, angle float32) rl.Vector2 {
	x := r * float32(math.Cos(rl.Deg2rad*float64(angle)))
	y := r * float32(math.Sin(rl.Deg2rad*float64(angle)))
	return rl.NewVector2(x, y)
}

const MAX_RANGE = 100_000

func GetRandomFloat() float32 {
	return float32(rl.GetRandomValue(0, MAX_RANGE)) / float32(MAX_RANGE)
}
