package persistence

import (
	"math/rand"
	"pokemon-game/internal/domain/entities"
	"pokemon-game/internal/domain/repositories"
)

type pokemonRepository struct {
	pokemonData []entities.PokemonData
}

func NewPokemonRepository() repositories.PokemonRepository {
	return &pokemonRepository{
		pokemonData: []entities.PokemonData{
			{1, "Charmander", entities.TypeFire},
			{2, "Squirtle", entities.TypeWater},
			{3, "Bulbasaur", entities.TypeGrass},
			{4, "Pikachu", entities.TypeElectric},
			{5, "Rattata", entities.TypeNormal},
		},
	}
}

func (r *pokemonRepository) GetPokemonData() []entities.PokemonData {
	return r.pokemonData
}

func (r *pokemonRepository) GetRandomWildPokemon() *entities.Pokemon {
	data := r.pokemonData[rand.Intn(len(r.pokemonData))]
	level := rand.Intn(5) + 1
	return entities.NewPokemon(data.ID, data.Name, data.Type, level)
}