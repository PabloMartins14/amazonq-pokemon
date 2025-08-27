package entities

type Item struct {
	Name     string
	Quantity int
}

type Player struct {
	Name      string
	X, Y      int
	Team      []*Pokemon
	Box       *PokemonBox
	Inventory []Item
	Badges    []string
}

func NewPlayer(name string, x, y int) *Player {
	starter := NewPokemon(1, "Charmander", TypeFire, 5)
	return &Player{
		Name: name,
		X:    x,
		Y:    y,
		Team: []*Pokemon{starter},
		Box:  NewPokemonBox(),
		Inventory: []Item{
			{Name: "Pokeball", Quantity: 10},
			{Name: "Potion", Quantity: 5},
		},
		Badges: []string{},
	}
}

func (p *Player) AddPokemon(pokemon *Pokemon) error {
	if len(p.Team) < MaxTeamSize {
		p.Team = append(p.Team, pokemon)
	} else {
		p.Box.StorePokemon(pokemon)
	}
	return nil
}

func (p *Player) SwapTeamWithBox(teamIndex, boxIndex int) error {
	if teamIndex < 0 || teamIndex >= len(p.Team) {
		return ErrInvalidPosition
	}
	
	boxPokemon := p.Box.RemovePokemon(boxIndex)
	if boxPokemon == nil {
		return ErrPokemonNotFound
	}
	
	teamPokemon := p.Team[teamIndex]
	p.Team[teamIndex] = boxPokemon
	p.Box.StorePokemon(teamPokemon)
	return nil
}

func (p *Player) MoveToBox(teamIndex int) error {
	if teamIndex < 0 || teamIndex >= len(p.Team) || len(p.Team) <= 1 {
		return ErrInvalidPosition
	}
	
	pokemon := p.Team[teamIndex]
	p.Team = append(p.Team[:teamIndex], p.Team[teamIndex+1:]...)
	p.Box.StorePokemon(pokemon)
	return nil
}

func (p *Player) MoveToTeam(boxIndex int) error {
	if len(p.Team) >= MaxTeamSize {
		return ErrTeamFull
	}
	
	pokemon := p.Box.RemovePokemon(boxIndex)
	if pokemon == nil {
		return ErrPokemonNotFound
	}
	
	p.Team = append(p.Team, pokemon)
	return nil
}

func (p *Player) UseItem(itemName string) bool {
	for i, item := range p.Inventory {
		if item.Name == itemName && item.Quantity > 0 {
			p.Inventory[i].Quantity--
			return true
		}
	}
	return false
}

func (p *Player) GetItemQuantity(itemName string) int {
	for _, item := range p.Inventory {
		if item.Name == itemName {
			return item.Quantity
		}
	}
	return 0
}