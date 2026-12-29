package scoreboard

import (
	"fmt"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
)

func sendScoreboard(p *player.Player) {
	s := scoreboard.New("§eVanta Practice")

	s.Set(0, p.Name())
	s.Set(1, "Lobby: Main")
	s.Set(2, fmt.Sprintf("Ping: %dms", p.Latency().Milliseconds()))
	s.Set(3, "")
	s.Set(4, "play.vantamc.club")
}