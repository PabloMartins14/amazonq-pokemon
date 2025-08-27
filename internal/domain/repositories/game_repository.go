package repositories

import "pokemon-game/internal/domain/entities"

type GameRepository interface {
	SaveGame(player *entities.Player, pokedex *entities.Pokedex) error
	LoadGame() (*entities.Player, *entities.Pokedex, error)
}

type PokemonRepository interface {
	GetPokemonData() []entities.PokemonData
	GetRandomWildPokemon() *entities.Pokemon
}