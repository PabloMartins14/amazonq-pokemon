package entities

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
	Type   PokemonType
	Power  int
	PP     int
	MaxPP  int
}

type Pokemon struct {
	ID          int
	Name        string
	Type        PokemonType
	Level       int
	HP          int
	MaxHP       int
	Attack      int
	Defense     int
	Speed       int
	Exp         int
	Moves       []Move
	CaptureRate int
}

func NewPokemon(id int, name string, pokemonType PokemonType, level int) *Pokemon {
	baseHP := BaseHP + level*5
	return &Pokemon{
		ID:          id,
		Name:        name,
		Type:        pokemonType,
		Level:       level,
		HP:          baseHP,
		MaxHP:       baseHP,
		Attack:      BaseAttack + level*2,
		Defense:     BaseDefense + level*2,
		Speed:       BaseSpeed + level*3,
		Exp:         0,
		CaptureRate: 100,
		Moves: []Move{
			{Name: "Tackle", Type: TypeNormal, Power: 20, PP: 20, MaxPP: 20},
			{Name: "Scratch", Type: TypeNormal, Power: 15, PP: 25, MaxPP: 25},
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
	p.Speed = 20 + p.Level*3
}

func (p *Pokemon) CanBeCaptured(ballType string) bool {
	hpRatio := float64(p.HP) / float64(p.MaxHP)
	baseRate := float64(p.CaptureRate) / 255.0
	
	ballMultiplier := 1.0
	if ballType == "Greatball" {
		ballMultiplier = 1.5
	}
	
	captureChance := baseRate * ballMultiplier * (1.0 - hpRatio*0.5)
	return rand.Float64() < captureChance
}