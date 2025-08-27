package entities

type Pokedex struct {
	Caught map[int]bool
	Seen   map[int]bool
}

func NewPokedex() *Pokedex {
	return &Pokedex{
		Caught: make(map[int]bool),
		Seen:   make(map[int]bool),
	}
}

func (p *Pokedex) SeePokemon(id int) {
	p.Seen[id] = true
}

func (p *Pokedex) CatchPokemon(id int) {
	p.Caught[id] = true
	p.Seen[id] = true
}

func (p *Pokedex) GetCaughtCount() int {
	return len(p.Caught)
}

func (p *Pokedex) GetSeenCount() int {
	return len(p.Seen)
}