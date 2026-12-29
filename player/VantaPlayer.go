package player

import (
	"fmt"

	"github.com/altbinary/vanta/player/data"
	dfplayer "github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/form"
	"github.com/df-mc/dragonfly/server/world"
	"https://github.com"
)

const (
	GamemodeSelectorName = "§aGamemode Selector"
	SettingsItemName     = "§bSettings"
)

type PlayerSettings struct {
	HidePlayers      bool
	DisableParticles bool
	DisableMusic     bool
	DisableChat      bool
}

type VantaPlayer struct {
	dfplayer.NopHandler
	*data.DataHandler

	Settings PlayerSettings
}

func NewVantaPlayer(xuid string) *VantaPlayer {
	return &VantaPlayer{
		DataHandler: data.NewDataHandler(xuid),
		Settings:    PlayerSettings{},
	}
}

// SpawnParticle sends a particle only to nearby players who have not disabled particles.
func SpawnParticle(tx *world.Tx, pos mgl64.Vec3, p world.Particle) {
	for e := range tx.Entities() {
		target, ok := e.(*dfplayer.Player)
		if !ok {
			continue
		}
		if target.Position().Sub(pos).Len() > 64 {
			continue
		}
		if vp, ok := target.Handler().(*VantaPlayer); ok && vp.Settings.DisableParticles {
			continue
		}
		target.ShowParticle(pos, p)
	}
}

// Explicitly resolve the HandleDeath method ambiguity
// between NopHandler and DataHandler.
func (m *VantaPlayer) HandleDeath(
	ctx *dfplayer.Context,
	src world.DamageSource,
	keepInv *bool,
) {
	m.DataHandler.HandleDeath(ctx.Player(), src, keepInv)
}

func (m *VantaPlayer) HandleChat(ctx *dfplayer.Context, message *string) {
	p := ctx.Player()

	switch *message {
	case "!start":
		ctx.Cancel()
		m.StartGame("test")
		p.Message("§aGame started")

	case "!win":
		ctx.Cancel()
		m.EndGame(true)
		p.Message("§aWins: ", m.Wins)

	default:
		if m.Settings.DisableChat {
			ctx.Cancel()
			return
		}
		fmt.Println("Player", p.Name(), "said:", *message)
	}
}

func (m *VantaPlayer) HandleItemUse(ctx *dfplayer.Context) {
	p := ctx.Player()
	mainHand, _ := p.HeldItems()

	switch mainHand.CustomName() {
	case GamemodeSelectorName:
		ctx.Cancel()
		m.OpenGamemodeSelector(p)

	case SettingsItemName:
		ctx.Cancel()
		m.OpenSettings(p)
	}
}

func (m *VantaPlayer) OpenGamemodeSelector(p *dfplayer.Player) {
	f := gamemodeForm{
		Sumo:    form.NewButton("§eSumo", ""),
		SkyWars: form.NewButton("§bSkyWars", ""),
		Duels:   form.NewButton("§cDuels", ""),
		BedWars: form.NewButton("§aBedWars", ""),
	}

	menu := form.NewMenu(f, "§eVanta Practice").
		WithBody("Select a gamemode.")

	p.SendForm(menu)
}

func (m *VantaPlayer) OpenSettings(p *dfplayer.Player) {
	f := settingsForm{
		HidePlayers:      form.NewToggle("Hide Players", m.Settings.HidePlayers),
		DisableParticles: form.NewToggle("Disable Particles", m.Settings.DisableParticles),
		DisableMusic:     form.NewToggle("Disable Lobby Music", m.Settings.DisableMusic),
		DisableChat:      form.NewToggle("Disable Chat", m.Settings.DisableChat),
	}

	p.SendForm(form.New(f, "§bPlayer Settings"))
}

type gamemodeForm struct {
	Sumo    form.Button
	SkyWars form.Button
	Duels   form.Button
	BedWars form.Button
}

func (f gamemodeForm) Submit(
	submitter form.Submitter,
	pressed form.Button,
	tx *world.Tx,
) {
	p, ok := submitter.(*dfplayer.Player)
	if !ok {
		return
	}

	switch pressed {
	case f.Sumo:
		if err := TeleportToSumo(tx, p); err != nil {
			p.Message("§cCould not join Sumo: ", err)
			return
		}
		p.Message("§aTeleporting to Sumo!")

	case f.SkyWars:
		p.Message("§bSkyWars is coming soon!")

	case f.Duels:
		p.Message("§cDuels are coming soon!")

	case f.BedWars:
		p.Message("§aBedWars is coming soon!")
	}
}

type settingsForm struct {
	HidePlayers      form.Toggle
	DisableParticles form.Toggle
	DisableMusic     form.Toggle
	DisableChat      form.Toggle
}

func (f settingsForm) Submit(
	submitter form.Submitter,
	tx *world.Tx,
) {
	p, ok := submitter.(*dfplayer.Player)
	if !ok {
		return
	}

	handler, ok := p.Handler().(*VantaPlayer)
	if !ok {
		return
	}

	handler.Settings.HidePlayers = f.HidePlayers.Value()
	handler.Settings.DisableParticles = f.DisableParticles.Value()
	handler.Settings.DisableMusic = f.DisableMusic.Value()
	handler.Settings.DisableChat = f.DisableChat.Value()

	p.Message("§aYour settings have been updated!")
}
