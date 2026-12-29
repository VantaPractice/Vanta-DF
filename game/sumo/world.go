package sumo

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/mcdb"
	"github.com/go-gl/mathgl/mgl64"
)

type Arena struct {
	mu       sync.RWMutex
	world    *world.World
	provider *mcdb.DB
	spawn    mgl64.Vec3
}

func LoadArena(path string, spawn mgl64.Vec3) (*Arena, error) {
	provider, err := mcdb.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open sumo world: %w", err)
	}

	w := (world.Config{
		Log:      slog.Default().With("world", "sumo"),
		Provider: provider,
	}).New()

	w.StopTime()
	w.StopWeatherCycle()

	return &Arena{
		world:    w,
		provider: provider,
		spawn:    spawn,
	}, nil
}

func (a *Arena) World() *world.World {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.world
}

func (a *Arena) Spawn() mgl64.Vec3 {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.spawn
}

func (a *Arena) Teleport(tx *world.Tx, p *player.Player) error {
	a.mu.RLock()
	targetWorld := a.world
	spawn := a.spawn
	a.mu.RUnlock()

	if targetWorld == nil {
		return fmt.Errorf("sumo world is not loaded")
	}

	handle := tx.RemoveEntity(p)

	targetWorld.Do(func(targetTx *world.Tx) {
		targetTx.AddEntityAt(handle, spawn)
	})

	return nil
}

func (a *Arena) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	var worldErr error
	var providerErr error

	if a.world != nil {
		worldErr = a.world.Close()
		a.world = nil
	}

	if a.provider != nil {
		providerErr = a.provider.Close()
		a.provider = nil
	}

	if worldErr != nil {
		return worldErr
	}

	return providerErr
}