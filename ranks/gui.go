
package rank

import (
	"strings"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/form"
 "github.com/df-mc/dragonfly/server/world"

)

var rankIDs = []string{
	"owner",
	"admin",
	"moderator",
	"helper",
	"partner",
	"contributor",
	"mvp",
	"vip",
	"player",
}

var rankOptions = []string{
	"Owner",
	"Admin",
	"Moderator",
	"Helper",
	"Partner",
	"Contributor",
	"MVP",
	"VIP",
	"Player",
}

type rankForm struct {
	Target form.Input
	Rank   form.Dropdown

	manager *Manager
}

func (m *Manager) OpenRankGUI(p *player.Player) {
	if !m.IsOperator(p.XUID()) {
		p.SendPopup("§cYou cannot use this command!")
		return
	}

	f := &rankForm{
		Target: form.NewInput(
			"Player username",
			"",
			"Enter Minecraft username",
		),
		Rank: form.NewDropdown(
			"Select rank",
			rankOptions,
			0,
		),
		manager: m,
	}

	p.SendForm(form.New(f, "§eVanta Practice - Rank Manager"))
}

func (f *rankForm) Submit(submitter form.Submitter, tx *world.Tx) {
	p, ok := submitter.(*player.Player)
	if !ok {
		return
	}

	// Check operator authorization again.
	if !f.manager.IsOperator(p.XUID()) {
		p.SendPopup("§cAccess denied!")
		return
	}

	target := strings.TrimSpace(f.Target.Value())
	selected := f.Rank.Value()

	if target == "" {
		p.SendPopup("§cEnter a player username!")
		return
	}

	if selected < 0 || selected >= len(rankIDs) {
		p.SendPopup("§cInvalid rank selected!")
		return
	}

	rankID := rankIDs[selected]

	if err := f.manager.SetRank(target, rankID); err != nil {
		p.SendPopup("§cFailed to set rank!")
		return
	}

	p.SendPopup("§aSuccessfully updated "+target+"'s rank to "+rankOptions[selected]+"!")
}
