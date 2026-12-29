package sumo

import (
	"fmt"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/scoreboard"
)

func UpdateScoreboard(p *player.Player, stats *Stats) {
	if stats == nil {
		return
	}

	board := scoreboard.New("§e§lVANTA | SUMO")

	lines := []string{
		"§7----------------",
		"§fMode: §eSumo",
		fmt.Sprintf("§fKills: §a%d", stats.Kills),
		fmt.Sprintf("§fDeaths: §c%d", stats.Deaths),
		fmt.Sprintf("§fCombo: §b%d", stats.Combo),
		fmt.Sprintf("§fBest Combo: §d%d", stats.BestCombo),
		"§7----------------",
		"§esumo.vantamc.club",
	}

	for i, line := range lines {
		board.Set(i, line)
	}

	p.SendScoreboard(board)
}