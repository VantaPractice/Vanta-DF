package game

import "github.com/df-mc/dragonfly/server/player"

type Game interface {
	Name() string
	Mode() Mode

	Join(p *player.Player) error
	Leave(p *player.Player)

	Start() error
	Stop() error

	State() State
	PlayerCount() int
}