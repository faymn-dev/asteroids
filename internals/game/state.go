package game

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const NUM_STARTING_ASTEROIDS = 6
const MAX_ASTEROID_RADIUS = 60
const MIN_ASTEROID_RADIUS = 35

type State struct {
	Asteroids []*Asteroid
	Bullets   []*Bullet
	Particles []*Particle
	Ship      *Ship
	GameOver  bool
	GameWin   bool
}

func NewState() *State {
	state := &State{}
	state.reset()
	return state
}

func (s *State) reset() {
	s.Asteroids = make([]*Asteroid, NUM_STARTING_ASTEROIDS)
	for i := range NUM_STARTING_ASTEROIDS {
		s.Asteroids[i] = NewAsteroid(MIN_ASTEROID_RADIUS, MAX_ASTEROID_RADIUS)
	}
	s.Bullets = []*Bullet{}
	s.Particles = []*Particle{}
	s.Ship = NewShip(GetScreenCenter())
	s.GameOver = false
	s.GameWin = false
}

func (s *State) spawnParticles(pos rl.Vector2, numParticles int) {
	for range numParticles {
		s.Particles = append(s.Particles, NewParticle(pos))
	}
}

func (s *State) Update() {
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
				ratio := MIN_ASTEROID_RADIUS / float32(MAX_ASTEROID_RADIUS)
				maxRadius := asteroid.radius * 0.9
				minRadius := maxRadius * ratio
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

	s.GameWin = len(s.Asteroids) == 0

	if s.GameOver {
		if rl.IsKeyDown(rl.KeyEnter) {
			s.reset()
		}
		return
	}

	for _, asteroid := range s.Asteroids {
		if CollidesWith(asteroid.Object, s.Ship.Object) && !s.GameOver {
			s.spawnParticles(s.Ship.pos, 20)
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

	if s.GameOver {
		rl.DrawText("Game Over\nPress Enter to Restart", 160, SCREEN_HEIGHT/2-20, 20, rl.LightGray)
		return
	}

	if s.GameWin {
		rl.DrawText("You Win!\nPress Enter to Restart", 160, SCREEN_HEIGHT/2-20, 20, rl.LightGray)
	}

	s.Ship.Draw()
}
