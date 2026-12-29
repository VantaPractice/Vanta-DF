package player

import (
	"fmt"
	"sync"

	"github.com/altbinary/vanta/game/sumo"
	dfplayer "github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

var (
	sumoMu   sync.RWMutex
	sumoGame *sumo.Sumo
)

func SetSumoGame(g *sumo.Sumo) {
	sumoMu.Lock()
	defer sumoMu.Unlock()

	sumoGame = g
}

func TeleportToSumo(tx *world.Tx, p *dfplayer.Player) error {
	sumoMu.RLock()
	g := sumoGame
	sumoMu.RUnlock()

	if g == nil {
		return fmt.Errorf("sumo is unavailable")
	}

	return g.Teleport(tx, p)
}