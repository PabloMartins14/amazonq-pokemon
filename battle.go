package main

import (
	"fmt"
	"math/rand"
)

type Battle struct {
	PlayerPokemon *Pokemon
	WildPokemon   *Pokemon
}

func NewBattle(playerPokemon, wildPokemon *Pokemon) *Battle {
	fmt.Printf("A wild %s appeared!\n", wildPokemon.Name)
	return &Battle{
		PlayerPokemon: playerPokemon,
		WildPokemon:   wildPokemon,
	}
}

func (b *Battle) PlayerAttack(moveIndex int) {
	if moveIndex >= len(b.PlayerPokemon.Moves) || moveIndex < 0 {
		fmt.Println("Invalid move!")
		return
	}
	
	move := &b.PlayerPokemon.Moves[moveIndex]
	if move.PP <= 0 {
		fmt.Printf("%s has no PP left!\n", move.Name)
		return
	}
	
	move.PP--
	damage := b.calculateDamage(b.PlayerPokemon, b.WildPokemon, move)
	b.WildPokemon.TakeDamage(damage)
	
	fmt.Printf("%s used %s! Dealt %d damage!\n", b.PlayerPokemon.Name, move.Name, damage)
	fmt.Printf("%s HP: %d/%d\n", b.WildPokemon.Name, b.WildPokemon.HP, b.WildPokemon.MaxHP)
	
	if b.WildPokemon.IsAlive() {
		b.enemyAttack()
	}
}

func (b *Battle) enemyAttack() {
	moveIndex := rand.Intn(len(b.WildPokemon.Moves))
	move := &b.WildPokemon.Moves[moveIndex]
	
	if move.PP > 0 {
		move.PP--
		damage := b.calculateDamage(b.WildPokemon, b.PlayerPokemon, move)
		b.PlayerPokemon.TakeDamage(damage)
		
		fmt.Printf("%s used %s! Dealt %d damage!\n", b.WildPokemon.Name, move.Name, damage)
		fmt.Printf("%s HP: %d/%d\n", b.PlayerPokemon.Name, b.PlayerPokemon.HP, b.PlayerPokemon.MaxHP)
	}
}

func (b *Battle) calculateDamage(attacker, defender *Pokemon, move *Move) int {
	baseDamage := (attacker.Attack * move.Power) / (defender.Defense + 10)
	variation := rand.Intn(10) + 1
	damage := baseDamage + variation
	if damage < 1 {
		damage = 1
	}
	return damage
}