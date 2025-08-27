package entities

type PokemonBox struct {
	StoredPokemon []*Pokemon
}

func NewPokemonBox() *PokemonBox {
	return &PokemonBox{
		StoredPokemon: make([]*Pokemon, 0),
	}
}

func (pb *PokemonBox) StorePokemon(pokemon *Pokemon) {
	pb.StoredPokemon = append(pb.StoredPokemon, pokemon)
}

func (pb *PokemonBox) RemovePokemon(index int) *Pokemon {
	if index < 0 || index >= len(pb.StoredPokemon) {
		return nil
	}
	
	pokemon := pb.StoredPokemon[index]
	pb.StoredPokemon = append(pb.StoredPokemon[:index], pb.StoredPokemon[index+1:]...)
	return pokemon
}

func (pb *PokemonBox) GetPokemon(index int) *Pokemon {
	if index < 0 || index >= len(pb.StoredPokemon) {
		return nil
	}
	return pb.StoredPokemon[index]
}

func (pb *PokemonBox) Count() int {
	return len(pb.StoredPokemon)
}