package game

import (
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
