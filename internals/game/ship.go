package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const SHIP_SPEED float32 = 400
const SHIP_MAX_SPEED float32 = 1500
const SHIP_ANGULAR_SPEED float32 = 200
const SHIP_RADIUS = 15
const SHIP_FIRE_COOLDOWN float32 = 0.5 // in seconds

type Ship struct {
	Object
	angle    float32 // angle of 0 means facing the top
	isMoving bool
	cooldown float32
}

func NewShip(pos rl.Vector2) *Ship {
	return &Ship{
		Object: Object{
			pos:    pos,
			radius: SHIP_RADIUS,
		},
	}
}

func (s *Ship) getDirection() rl.Vector2 {
	angle := float64(s.angle) - 90.0
	x := float32(math.Cos(rl.Deg2rad * (angle)))
	y := float32(math.Sin(rl.Deg2rad * (angle)))
	return rl.NewVector2(x, y)
}

func (s *Ship) handleMovement() {
	dt := rl.GetFrameTime()

	s.isMoving = false

	// https://github.com/gen2brain/raylib-go/blob/master/examples/core/input_keys/main.go
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		s.angle += SHIP_ANGULAR_SPEED * dt
	}

	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		s.angle -= SHIP_ANGULAR_SPEED * dt
	}

	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		s.vel = s.vel.Add(s.getDirection().Scale(SHIP_SPEED * dt))
		s.isMoving = true
	}
}

func (s *Ship) handleFire(state *State) {
	s.cooldown += rl.GetFrameTime()

	if rl.IsKeyDown(rl.KeySpace) && s.cooldown > SHIP_FIRE_COOLDOWN {
		s.cooldown = 0
		state.Bullets = append(state.Bullets, NewBullet(s.pos, s.getDirection()))
	}
}

func (s *Ship) Update(state *State) {
	s.handleMovement()
	s.handleFire(state)

	s.vel = s.vel.Multiply(rl.NewVector2(0.98, 0.98)).ClampValue(-SHIP_MAX_SPEED, SHIP_MAX_SPEED)
	s.pos = s.pos.Add(s.vel.Scale(rl.GetFrameTime()))

	s.pos = CheckBoundaries(s.pos, SHIP_RADIUS)
}

func (s *Ship) Draw() {
	rl.PushMatrix()
	rl.Translatef(s.pos.X, s.pos.Y, 0)
	rl.Rotatef(s.angle, 0, 0, 1)

	if DEBUG {
		rl.DrawCircle(0, 0, SHIP_RADIUS, rl.Maroon)
	}

	rl.DrawTriangle(
		rl.NewVector2(0, -15),
		rl.NewVector2(-10, 13),
		rl.NewVector2(10, 13),
		rl.RayWhite,
	)
	if s.isMoving { // draw thruster
		rl.DrawTriangle(
			rl.NewVector2(-7, 13),
			rl.NewVector2(0, 13+6),
			rl.NewVector2(7, 13),
			rl.Red,
		)
	}
	rl.PopMatrix()
}
