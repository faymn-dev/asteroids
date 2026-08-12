package gameobject

import (
	"math"

	"github.com/faymn-dev/asteroids/internals/config"
	"github.com/faymn-dev/asteroids/internals/utils"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const NUM_DISTANCES = 10

type Asteroid struct {
	radius    float32
	distances []float32
	pos       rl.Vector2
	vel       rl.Vector2
}

func NewAsteroid(minRadius float32, maxRadius float32) *Asteroid {
	// generate a random polygon
	distances := make([]float32, NUM_DISTANCES)
	var avgRadius float32
	for i := range NUM_DISTANCES {
		radius := utils.GetRandomFloat()*(maxRadius-minRadius) + minRadius
		distances[i] = radius
		avgRadius += radius
	}

	return &Asteroid{
		radius:    avgRadius / NUM_DISTANCES,
		distances: distances,
		pos:       rl.NewVector2(float32(rl.GetRandomValue(0, config.SCREEN_WIDTH)), float32(rl.GetRandomValue(0, config.SCREEN_HEIGHT))),
		vel:       rl.NewVector2(utils.GetRandomFloat()-0.5, utils.GetRandomFloat()-0.5).Scale(100),
	}
}

func (a *Asteroid) Update() {
	a.pos = a.pos.Add(a.vel.Scale(rl.GetFrameTime()))
	a.pos = utils.CheckBoundaries(a.pos, a.radius)
}

func (a *Asteroid) Draw() {
	rl.PushMatrix()
	rl.Translatef(a.pos.X, a.pos.Y, 0)

	rl.DrawCircle(0, 0, a.radius, rl.Maroon)
	for i := range len(a.distances) {
		rl.DrawTriangle(
			getPosition(a.distances[i], i),
			rl.NewVector2(0, 0),
			getPosition(a.distances[(i+1)%NUM_DISTANCES], i+1),
			rl.White,
		)
	}
	rl.PopMatrix()
}

func getPosition(r float32, i int) rl.Vector2 {
	angle := float64(i) / NUM_DISTANCES * math.Pi * 2
	x := float32(float64(r) * math.Cos(angle))
	y := float32(float64(r) * math.Sin(angle))
	return rl.NewVector2(x, y)
}
