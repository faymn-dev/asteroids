package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const ASTEROID_NUM_DISTANCES = 10

type Asteroid struct {
	Object
	distances []float32
}

func NewAsteroid(minRadius float32, maxRadius float32) *Asteroid {
	// generate a random polygon
	distances := make([]float32, ASTEROID_NUM_DISTANCES)
	var avgRadius float32
	for i := range ASTEROID_NUM_DISTANCES {
		radius := GetRandomFloat()*(maxRadius-minRadius) + minRadius
		distances[i] = radius
		avgRadius += radius
	}

	bufferFromCenter := float32(100)
	screenSize := float32(min(SCREEN_WIDTH, SCREEN_HEIGHT))
	randomR := GetRandomFloat()*(screenSize-bufferFromCenter) + bufferFromCenter
	randomTheta := GetRandomFloat() * 360

	return &Asteroid{
		distances: distances,
		Object: Object{
			radius: avgRadius / ASTEROID_NUM_DISTANCES,
			pos:    GetScreenCenter().Add(PolarToVector(randomR, randomTheta)),
			vel:    rl.NewVector2(GetRandomFloat()-0.5, GetRandomFloat()-0.5).Scale(100),
		},
	}
}

func (a *Asteroid) Update() {
	a.pos = a.pos.Add(a.vel.Scale(rl.GetFrameTime()))
	a.pos = CheckBoundaries(a.pos, a.radius)
}

func (a *Asteroid) Draw() {
	rl.PushMatrix()
	rl.Translatef(a.pos.X, a.pos.Y, 0)

	if DEBUG {
		rl.DrawCircle(0, 0, a.radius, rl.Maroon)
	}

	for i := range len(a.distances) {
		rl.DrawTriangle(
			getPosition(a.distances[i], i),
			rl.NewVector2(0, 0),
			getPosition(a.distances[(i+1)%ASTEROID_NUM_DISTANCES], i+1),
			rl.White,
		)
	}
	rl.PopMatrix()
}

func getPosition(r float32, i int) rl.Vector2 {
	angle := float64(i) / ASTEROID_NUM_DISTANCES * math.Pi * 2
	x := float32(float64(r) * math.Cos(angle))
	y := float32(float64(r) * math.Sin(angle))
	return rl.NewVector2(x, y)
}
