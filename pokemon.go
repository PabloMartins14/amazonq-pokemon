package main

import "math/rand"

type PokemonType int

const (
	TypeFire PokemonType = iota
	TypeWater
	TypeGrass
	TypeElectric
	TypeNormal
)

type Move struct {
	Name   string
	Power  int
	PP     int
	MaxPP  int
}

type Pokemon struct {
	ID       int
	Name     string
	Type     PokemonType
	Level    int
	HP       int
	MaxHP    int
	Attack   int
	Defense  int
	Exp      int
	Moves    []Move
}

func NewPokemon(id int, name string, pokemonType PokemonType, level int) *Pokemon {
	baseHP := 50 + level*5
	return &Pokemon{
		ID:      id,
		Name:    name,
		Type:    pokemonType,
		Level:   level,
		HP:      baseHP,
		MaxHP:   baseHP,
		Attack:  30 + level*2,
		Defense: 25 + level*2,
		Exp:     0,
		Moves: []Move{
			{Name: "Tackle", Power: 20, PP: 20, MaxPP: 20},
			{Name: "Scratch", Power: 15, PP: 25, MaxPP: 25},
		},
	}
}

func (p *Pokemon) TakeDamage(damage int) {
	p.HP -= damage
	if p.HP < 0 {
		p.HP = 0
	}
}

func (p *Pokemon) IsAlive() bool {
	return p.HP > 0
}

func (p *Pokemon) GainExp(exp int) {
	p.Exp += exp
	if p.Exp >= p.Level*100 {
		p.LevelUp()
	}
}

func (p *Pokemon) LevelUp() {
	p.Level++
	p.Exp = 0
	oldMaxHP := p.MaxHP
	p.MaxHP = 50 + p.Level*5
	p.HP += p.MaxHP - oldMaxHP
	p.Attack = 30 + p.Level*2
	p.Defense = 25 + p.Level*2
}

var PokemonData = []struct {
	ID   int
	Name string
	Type PokemonType
}{
	{1, "Charmander", TypeFire},
	{2, "Squirtle", TypeWater},
	{3, "Bulbasaur", TypeGrass},
	{4, "Pikachu", TypeElectric},
	{5, "Rattata", TypeNormal},
}

func GetRandomWildPokemon() *Pokemon {
	data := PokemonData[rand.Intn(len(PokemonData))]
	level := rand.Intn(5) + 1
	return NewPokemon(data.ID, data.Name, data.Type, level)
}