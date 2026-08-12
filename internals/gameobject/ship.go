package gameobject

import (
	"math"

	config "github.com/faymn-dev/asteroids/internals"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const SHIP_SPEED float32 = 10
const MAX_SPEED float32 = 5

const ANGULAR_SHIP_SPEED float32 = 5

const RADIUS = 15

type Ship struct {
	pos      rl.Vector2
	vel      rl.Vector2
	angle    float32 // angle of 0 means facing the top
	isMoving bool
}

func NewShip(pos rl.Vector2) *Ship {
	return &Ship{
		pos: pos,
	}
}

func (s *Ship) getDirection() rl.Vector2 {
	angle := float64(s.angle) - 90.0
	x := float32(math.Cos(rl.Deg2rad * (angle)))
	y := float32(math.Sin(rl.Deg2rad * (angle)))
	return rl.NewVector2(x, y)
}

func (s *Ship) handleMovement() {
	s.isMoving = false

	// https://github.com/gen2brain/raylib-go/blob/master/examples/core/input_keys/main.go
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		s.angle += ANGULAR_SHIP_SPEED
	}

	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		s.angle -= ANGULAR_SHIP_SPEED
	}

	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		dt := rl.GetFrameTime()
		speed := rl.NewVector2(SHIP_SPEED, SHIP_SPEED).Multiply(rl.NewVector2(dt, dt))
		s.vel = s.vel.Add(s.getDirection().Multiply(speed))
		s.isMoving = true
	}
}

func (s *Ship) handleBoundaries() {
	if s.pos.X > config.SCREEN_WIDTH+RADIUS {
		s.pos.X = -RADIUS
	} else if s.pos.X < -RADIUS {
		s.pos.X = config.SCREEN_WIDTH + RADIUS
	}

	if s.pos.Y > config.SCREEN_HEIGHT+RADIUS {
		s.pos.Y = -RADIUS
	} else if s.pos.Y < -RADIUS {
		s.pos.Y = config.SCREEN_HEIGHT + RADIUS
	}
}

func (s *Ship) Update() {
	s.handleMovement()
	s.handleBoundaries()

	s.vel = s.vel.Multiply(rl.NewVector2(0.98, 0.98)).ClampValue(-MAX_SPEED, MAX_SPEED)
	s.pos = s.pos.Add(s.vel)
}

func (s *Ship) Draw() {
	rl.PushMatrix()
	rl.Translatef(s.pos.X, s.pos.Y, 0)
	rl.Rotatef(s.angle, 0, 0, 1)
	// rl.DrawCircle(0, 0, RADIUS, rl.Magenta)
	rl.DrawTriangle(
		rl.NewVector2(0, -15),
		rl.NewVector2(-10, 13),
		rl.NewVector2(10, 13),
		rl.RayWhite,
	)
	if s.isMoving { // draw thruster
		rl.DrawTriangle(
			rl.NewVector2(-10, 13),
			rl.NewVector2(0, 13+6),
			rl.NewVector2(10, 13),
			rl.Red,
		)
	}
	rl.PopMatrix()
}
