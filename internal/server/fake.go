package server

type Faker interface{}
type Fake struct{}

// just for injecting the dependent chain.
func NewFakeServer(_ *DJ) Faker {
	return &Fake{}
}
