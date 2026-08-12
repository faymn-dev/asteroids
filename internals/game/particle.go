package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Particle struct {
	Object
	opacity float32
}

func NewParticle(pos rl.Vector2) *Particle {
	return &Particle{
		Object: Object{
			pos:    pos,
			vel:    rl.NewVector2(GetRandomFloat()-0.5, GetRandomFloat()-0.5).Scale(300),
			radius: 1,
		},
		opacity: 1.0,
	}
}

func (p *Particle) Update() {
	dt := rl.GetFrameTime()
	p.pos = p.pos.Add(p.vel.Scale(dt))
	p.opacity = max(p.opacity-dt, 0)
	if p.opacity <= 0 {
		p.queueFree = true
	}
}

func (p *Particle) Draw() {
	rl.DrawCircleV(p.pos, p.radius, rl.Fade(rl.RayWhite, p.opacity))
}
