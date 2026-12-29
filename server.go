
package main

import (
	"fmt"
	"log/slog"
	"os"

	vanta "github.com/altbinary/vanta/player"
	vantarank "github.com/altbinary/vanta/ranks"

	"github.com/altbinary/vanta/game"
	"github.com/altbinary/vanta/game/sumo"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/pelletier/go-toml"
	"github.com/df-mc/dragonfly/server/player"
)

var (
	Ranks *vantarank.Manager
	Games *game.Manager
)

func main() {
	log := slog.Default()

	chat.Global.Subscribe(chat.StdoutSubscriber{})

	// Initialize rank manager.
	var err error

	Ranks, err = vantarank.NewManager(
		"playerdata/ranks.json",
		"YOUR_OPERATOR_XUID",
	)
	if err != nil {
		log.Error("Failed to initialize rank manager", "err", err)
		os.Exit(1)
	}

	log.Info("Rank system initialized")

	// Initialize gamemode manager.
	Games = game.NewManager()

	// Initialize Sumo.
	sumoGame := sumo.New()

	sumoArena, err := sumo.LoadArena(
		"game/sumo/world",
		mgl64.Vec3{0, 65, 0},
	)
	if err != nil {
		log.Error("Failed to load Sumo world", "err", err)
		os.Exit(1)
	}

	sumoGame.SetArena(sumoArena)

	// Register Sumo.
	if err := Games.Register(sumoGame); err != nil {
		log.Error("Failed to register Sumo", "err", err)
		_ = sumoArena.Close()
		os.Exit(1)
	}

	// Connect Sumo to player menus.
	vanta.SetSumoGame(sumoGame)

	log.Info("Sumo gamemode registered")

	// Load configuration.
	conf, err := readConfig(log)
	if err != nil {
		log.Error("Failed to load config", "err", err)
		_ = sumoArena.Close()
		os.Exit(1)
	}

	// Create server.
	srv := conf.New()
	srv.CloseOnProgramEnd()

	log.Info("Vanta Practice is starting...")

	srv.Listen()

	// Accept players.
	for p := range srv.Accept() {
		// Attach custom player handler.
		p.Handle(vanta.NewVantaPlayer(p.XUID()))

		// Give lobby items.
		giveLobbyItems(p)

		log.Info(
			"Player joined Vanta Practice",
			"player", p.Name(),
		)
	}

	// Save and close Sumo world after server shutdown.
	if err := sumoArena.Close(); err != nil {
		log.Error("Failed to close Sumo arena", "err", err)
	}

	log.Info("Vanta Practice stopped")
}

// giveLobbyItems gives players their lobby items.
func giveLobbyItems(p *player.Player) {
	selector := item.NewStack(item.Compass{}, 1).
		WithCustomName(vanta.GamemodeSelectorName)

	settings := item.NewStack(item.Clock{}, 1).
		WithCustomName(vanta.SettingsItemName)

	if err := p.Inventory().SetItem(0, selector); err != nil {
		slog.Error("Failed to give Gamemode Selector",
			"player", p.Name(),
			"err", err,
		)
	}

	if err := p.Inventory().SetItem(1, settings); err != nil {
		slog.Error("Failed to give Settings",
			"player", p.Name(),
			"err", err,
		)
	}
}

// readConfig loads config.toml or creates it with default settings.
func readConfig(log *slog.Logger) (server.Config, error) {
	c := server.DefaultConfig()

	data, err := os.ReadFile("config.toml")

	if os.IsNotExist(err) {
		data, err = toml.Marshal(c)
		if err != nil {
			return server.Config{}, fmt.Errorf(
				"encode default config: %w", err,
			)
		}

		if err := os.WriteFile("config.toml", data, 0644); err != nil {
			return server.Config{}, fmt.Errorf(
				"write config: %w", err,
			)
		}

		return c.Config(log)
	}

	if err != nil {
		return server.Config{}, fmt.Errorf(
			"read config: %w", err,
		)
	}

	if err := toml.Unmarshal(data, &c); err != nil {
		return server.Config{}, fmt.Errorf(
			"decode config: %w", err,
		)
	}

	return c.Config(log)
}
