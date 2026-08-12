package game

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type State struct {
	Asteroids []*Asteroid
	Bullets   []*Bullet
	Ship      *Ship
	GameOver  bool
}

func NewState() *State {
	center := rl.NewVector2(SCREEN_WIDTH/2.0, SCREEN_HEIGHT/2.0)
	state := &State{}
	for range 10 {
		state.Asteroids = append(state.Asteroids, NewAsteroid(20, 40))
	}
	state.Ship = NewShip(center)
	return state
}

func (s *State) Update() {
	for _, asteroid := range s.Asteroids {
		asteroid.Update()
	}
	for _, bullet := range s.Bullets {
		bullet.Update()
	}

	for _, bullet := range s.Bullets {
		if IsOutOfBounds(bullet.pos, BULLET_RADIUS) {
			bullet.queueFree = true
			continue
		}

		for _, asteroid := range s.Asteroids {
			if CollidesWith(asteroid.Object, bullet.Object) {
				bullet.queueFree = true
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

	s.Ship.Update(s)
}

func (s *State) Draw() {
	for _, asteroid := range s.Asteroids {
		asteroid.Draw()
	}
	for _, bullet := range s.Bullets {
		bullet.Draw()
	}
	s.Ship.Draw()
}
