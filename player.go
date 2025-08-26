package main

type Player struct {
	Name string
	X, Y int
	Team []*Pokemon
}

func NewPlayer(name string, x, y int) *Player {
	starter := NewPokemon(1, "Charmander", TypeFire, 5)
	return &Player{
		Name: name,
		X:    x,
		Y:    y,
		Team: []*Pokemon{starter},
	}
}

func (p *Player) AddPokemon(pokemon *Pokemon) {
	if len(p.Team) < 6 {
		p.Team = append(p.Team, pokemon)
	}
}