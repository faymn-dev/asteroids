package game

import rl "github.com/gen2brain/raylib-go/raylib"

const BULLET_RADIUS = 2
const BULLET_SPEED = 300

type Bullet struct {
	pos rl.Vector2
	vel rl.Vector2
}

// direction - ship's getDirection method
func NewBullet(pos rl.Vector2, direction rl.Vector2) *Bullet {
	return &Bullet{
		pos: pos,
		vel: direction.Scale(BULLET_SPEED),
	}
}

func (b *Bullet) Update() {
	b.pos = b.pos.Add(b.vel.Scale(rl.GetFrameTime()))
}

func (b *Bullet) Draw() {
	rl.DrawCircleV(b.pos, BULLET_RADIUS, rl.RayWhite)
}
