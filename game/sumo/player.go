package sumo

import "github.com/df-mc/dragonfly/server/world"

type SumoPlayer struct {
	Handle *world.EntityHandle
	Stats  Stats
}

func NewSumoPlayer(handle *world.EntityHandle) *SumoPlayer {
	return &SumoPlayer{
		Handle: handle,
		Stats:  Stats{},
	}
}