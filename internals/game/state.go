package game

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type State struct {
	Asteroids []*Asteroid
	Bullets   []*Bullet
	Particles []*Particle
	Ship      *Ship
	GameOver  bool
}

func NewState() *State {
	state := &State{}
	for range 10 {
		state.Asteroids = append(state.Asteroids, NewAsteroid(20, 40))
	}
	state.Ship = NewShip(GetScreenCenter())
	return state
}

func (s *State) spawnParticles(pos rl.Vector2, numParticles int) {
	for range numParticles {
		s.Particles = append(s.Particles, NewParticle(pos))
	}
}

func (s *State) Update() {
	if s.GameOver {
		rl.DrawText("Game Over\nPress Enter to Restart", 160, SCREEN_HEIGHT/2-20, 20, rl.LightGray)
		return
	}

	for _, asteroid := range s.Asteroids {
		asteroid.Update()
	}
	for _, bullet := range s.Bullets {
		bullet.Update()
	}
	for _, particle := range s.Particles {
		particle.Update()
	}

	for _, bullet := range s.Bullets {
		if IsOutOfBounds(bullet.pos, BULLET_RADIUS) {
			bullet.queueFree = true
			continue
		}

		for _, asteroid := range s.Asteroids {
			if CollidesWith(asteroid.Object, bullet.Object) {
				asteroid.queueFree = true
				bullet.queueFree = true

				contactPoint := asteroid.pos.Add(bullet.pos.Subtract(asteroid.pos).Normalize().Scale(asteroid.radius))
				s.spawnParticles(contactPoint, 6)

				// explode asteroid into 2 if it's big enough
				maxRadius := asteroid.radius * 0.8
				minRadius := maxRadius - 10
				if maxRadius < 15 {
					break
				}

				asteroidA := NewAsteroid(minRadius, maxRadius)
				asteroidA.pos = asteroid.pos
				s.Asteroids = append(s.Asteroids, asteroidA)

				asteroidB := NewAsteroid(minRadius, maxRadius)
				asteroidB.pos = asteroid.pos
				s.Asteroids = append(s.Asteroids, asteroidB)
				break
			}
		}
	}

	// delete invalid game objects
	for i, asteroid := range slices.Backward(s.Asteroids) {
		if asteroid.queueFree {
			s.Asteroids = slices.Delete(s.Asteroids, i, i+1)
		}
	}
	for i, bullet := range slices.Backward(s.Bullets) {
		if bullet.queueFree {
			s.Bullets = slices.Delete(s.Bullets, i, i+1)
		}
	}
	for i, particle := range slices.Backward(s.Particles) {
		if particle.queueFree {
			s.Particles = slices.Delete(s.Particles, i, i+1)
		}
	}

	for _, asteroid := range s.Asteroids {
		if CollidesWith(asteroid.Object, s.Ship.Object) {
			s.GameOver = true
		}
	}

	s.Ship.Update(s)
}

func (s *State) Draw() {
	for _, asteroid := range s.Asteroids {
		asteroid.Draw()
	}
	for _, bullet := range s.Bullets {
		bullet.Draw()
	}
	for _, particle := range s.Particles {
		particle.Draw()
	}
	s.Ship.Draw()
}
