package entities

import "math/rand"

type Battle struct {
	PlayerPokemon *Pokemon
	WildPokemon   *Pokemon
	CanCapture    bool
}

func NewBattle(playerPokemon, wildPokemon *Pokemon) *Battle {
	return &Battle{
		PlayerPokemon: playerPokemon,
		WildPokemon:   wildPokemon,
		CanCapture:    true,
	}
}



func (b *Battle) ExecutePlayerAttack(moveIndex int, damageCalculator func(*Pokemon, *Pokemon, *Move) int) {
	move := &b.PlayerPokemon.Moves[moveIndex]
	if move.PP <= 0 {
		return
	}
	
	move.PP--
	damage := damageCalculator(b.PlayerPokemon, b.WildPokemon, move)
	b.WildPokemon.TakeDamage(damage)
}

func (b *Battle) ExecuteEnemyAttack(damageCalculator func(*Pokemon, *Pokemon, *Move) int) {
	moveIndex := rand.Intn(len(b.WildPokemon.Moves))
	move := &b.WildPokemon.Moves[moveIndex]
	
	if move.PP > 0 {
		move.PP--
		damage := damageCalculator(b.WildPokemon, b.PlayerPokemon, move)
		b.PlayerPokemon.TakeDamage(damage)
	}
}