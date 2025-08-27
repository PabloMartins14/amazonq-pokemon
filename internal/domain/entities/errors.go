package entities

import "errors"

var (
	ErrPokemonNotFound    = errors.New("pokemon not found")
	ErrInvalidMove        = errors.New("invalid move")
	ErrNoBattleActive     = errors.New("no battle active")
	ErrInsufficientItems  = errors.New("insufficient items")
	ErrTeamFull          = errors.New("team is full")
	ErrInvalidPosition   = errors.New("invalid position")
)