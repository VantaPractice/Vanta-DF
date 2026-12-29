
package rank

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Rank struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Prefix      string   `json:"prefix"`
	Color       string   `json:"color"`
	Weight      int      `json:"weight"`
	Permissions []string `json:"permissions"`
}

type PlayerRank struct {
	RankID string `json:"rank"`
}

type Manager struct {
	mu      sync.RWMutex
	ranks   map[string]Rank
	players map[string]PlayerRank
	path    string
	ops     map[string]bool
}

func NewManager(path string, operatorXUIDs ...string) (*Manager, error) {
	m := &Manager{
		ranks:   defaultRanks(),
		players: make(map[string]PlayerRank),
		path:    path,
		ops:     make(map[string]bool),
	}

	for _, id := range operatorXUIDs {
		m.ops[id] = true
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &m.players); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	return m, nil
}

func defaultRanks() map[string]Rank {
	list := []Rank{
		{"owner", "Owner", "OWNER", "§c", 100, []string{"*"}},
		{"admin", "Admin", "ADMIN", "§c", 90, []string{"rank.manage", "player.fly", "player.nick", "player.vanish", "staff.kick", "staff.ban", "staff.mute"}},
		{"moderator", "Moderator", "MOD", "§2", 80, []string{"player.fly", "staff.kick", "staff.mute"}},
		{"helper", "Helper", "HELPER", "§a", 70, []string{"staff.mute"}},
		{"partner", "Partner", "PARTNER", "§d", 65, []string{"player.fly", "player.nick", "partner.perks"}},
		{"contributor", "Contributor", "CONTRIBUTOR", "§b", 60, []string{"contributor.perks"}},
		{"mvp", "MVP", "MVP", "§b", 50, []string{"player.fly", "cosmetic.perks"}},
		{"vip", "VIP", "VIP", "§6", 40, []string{"cosmetic.perks"}},
		{"player", "Player", "PLAYER", "§7", 0, []string{}},
	}

	result := make(map[string]Rank)
	for _, r := range list {
		result[r.ID] = r
	}
	return result
}

func (m *Manager) GetRank(name string) Rank {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := strings.ToLower(name)
	data, exists := m.players[key]

	if !exists {
		data = PlayerRank{RankID: "player"}
		m.players[key] = data
		_ = m.saveLocked()
	}

	r, exists := m.ranks[data.RankID]
	if !exists {
		return m.ranks["player"]
	}
	return r
}

func (m *Manager) SetRank(name, rankID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rankID = strings.ToLower(rankID)
	if _, exists := m.ranks[rankID]; !exists {
		return fmt.Errorf("rank %q does not exist", rankID)
	}

	m.players[strings.ToLower(name)] = PlayerRank{RankID: rankID}
	return m.saveLocked()
}

func (m *Manager) HasPermission(name, permission string) bool {
	r := m.GetRank(name)

	for _, perm := range r.Permissions {
		if perm == "*" || perm == permission {
			return true
		}
	}
	return false
}

func (m *Manager) IsOperator(xuid string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ops[xuid]
}

func (m *Manager) saveLocked() error {
	data, err := json.MarshalIndent(m.players, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.path, data, 0644)
}
