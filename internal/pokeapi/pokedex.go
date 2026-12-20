package pokeapi

type Pokedex struct {
	pokedex map[string]Pokemon
}

func NewPokedex() Pokedex {
	return Pokedex{pokedex: make(map[string]Pokemon)}
}

func (p *Pokedex) Add(key string, val Pokemon) {
	p.pokedex[key] = val
}

func (p *Pokedex) Get(key string) (Pokemon, bool) {
	val, ok := p.pokedex[key]
	return val, ok
}
