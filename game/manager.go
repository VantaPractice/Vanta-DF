package game

import (
	"fmt"
	"sync"

	"github.com/df-mc/dragonfly/server/player"
)

type Manager struct {
	mu    sync.RWMutex
	games map[Mode]Game
}

func NewManager() *Manager {
	return &Manager{
		games: make(map[Mode]Game),
	}
}

func (m *Manager) Register(g Game) error {
	if g == nil {
		return fmt.Errorf("cannot register a nil game")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.games[g.Mode()]; exists {
		return fmt.Errorf("gamemode %s is already registered", g.Mode())
	}

	m.games[g.Mode()] = g
	return nil
}

func (m *Manager) Get(mode Mode) (Game, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	g, ok := m.games[mode]
	return g, ok
}

func (m *Manager) Join(mode Mode, p *player.Player) error {
	g, ok := m.Get(mode)
	if !ok {
		return fmt.Errorf("gamemode %s not found", mode)
	}

	return g.Join(p)
}

func (m *Manager) Leave(mode Mode, p *player.Player) {
	g, ok := m.Get(mode)
	if ok {
		g.Leave(p)
	}
}

func (m *Manager) All() []Game {
	m.mu.RLock()
	defer m.mu.RUnlock()

	games := make([]Game, 0, len(m.games))

	for _, g := range m.games {
		games = append(games, g)
	}

	return games
}