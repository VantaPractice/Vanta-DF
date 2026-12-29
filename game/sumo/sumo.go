package sumo

import (
	"fmt"
	"sync"

	"github.com/altbinary/vanta/game"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

type Sumo struct {
	mu      sync.RWMutex
	players map[string]*SumoPlayer
	state   game.State
	arena   *Arena
}

func New() *Sumo {
	return &Sumo{
		players: make(map[string]*SumoPlayer),
		state:   game.StateWaiting,
	}
}

func (s *Sumo) Name() string {
	return "Sumo"
}

func (s *Sumo) Mode() game.Mode {
	return game.ModeSumo
}

func (s *Sumo) SetArena(arena *Arena) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.arena = arena
}

func (s *Sumo) Arena() *Arena {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.arena
}

func (s *Sumo) Join(p *player.Player) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.arena == nil {
		return fmt.Errorf("sumo arena is not loaded")
	}

	if s.state != game.StateWaiting && s.state != game.StateRunning {
		return fmt.Errorf("sumo is not accepting players")
	}

	if _, exists := s.players[p.XUID()]; exists {
		return fmt.Errorf("player already joined sumo")
	}

	s.players[p.XUID()] = NewSumoPlayer(p.H())
	return nil
}

func (s *Sumo) Teleport(tx *world.Tx, p *player.Player) error {
	if err := s.Join(p); err != nil {
		return err
	}

	arena := s.Arena()
	if arena == nil {
		s.Leave(p)
		return fmt.Errorf("sumo arena is not loaded")
	}

	if err := arena.Teleport(tx, p); err != nil {
		s.Leave(p)
		return err
	}

	s.mu.RLock()
	sp := s.players[p.XUID()]
	s.mu.RUnlock()

	if sp != nil {
		stats := sp.Stats
		sp.Handle.Do(func(tx *world.Tx, e world.Entity) {
			if player, ok := e.(*player.Player); ok {
				UpdateScoreboard(player, &stats)
			}
		})
	}

	return nil
}

func (s *Sumo) Leave(p *player.Player) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.players, p.XUID())
}

func (s *Sumo) GetPlayer(xuid string) (*SumoPlayer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sp, ok := s.players[xuid]
	return sp, ok
}

func (s *Sumo) AddKill(xuid string) {
	s.mu.Lock()

	sp, ok := s.players[xuid]
	if !ok {
		s.mu.Unlock()
		return
	}

	sp.Stats.AddKill()
	stats := sp.Stats
	handle := sp.Handle

	s.mu.Unlock()

	handle.Do(func(tx *world.Tx, e world.Entity) {
		if p, ok := e.(*player.Player); ok {
			UpdateScoreboard(p, &stats)
		}
	})
}

func (s *Sumo) AddDeath(xuid string) {
	s.mu.Lock()

	sp, ok := s.players[xuid]
	if !ok {
		s.mu.Unlock()
		return
	}

	sp.Stats.AddDeath()
	stats := sp.Stats
	handle := sp.Handle

	s.mu.Unlock()

	handle.Do(func(tx *world.Tx, e world.Entity) {
		if p, ok := e.(*player.Player); ok {
			UpdateScoreboard(p, &stats)
		}
	})
}

func (s *Sumo) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.arena == nil {
		return fmt.Errorf("sumo arena is not loaded")
	}

	if s.state == game.StateRunning {
		return fmt.Errorf("sumo is already running")
	}

	s.state = game.StateRunning
	return nil
}

func (s *Sumo) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = game.StateEnding
	s.players = make(map[string]*SumoPlayer)
	s.state = game.StateWaiting

	return nil
}

func (s *Sumo) State() game.State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.state
}

func (s *Sumo) PlayerCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.players)
}