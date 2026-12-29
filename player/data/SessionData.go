package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

// Stats is saved to disk. Field names must be capitalised to be saved.
type Stats struct {
	Deaths, Kills, Wins int
	Friends             []string // friends' XUIDs
	LoginStreak         int
	LastLogin           string
}

type DataHandler struct {
	player.NopHandler
	Stats

	// Reset on every join.
	Party         bool
	GameSession   bool
	GameID        string
	LoginVerified bool

	path string // empty means don't save
}

func NewDataHandler(xuid string) *DataHandler {
	m := &DataHandler{}
	if xuid != "" { // only set for Xbox Live logins
		m.LoginVerified = true
		m.path = filepath.Join("stats", xuid+".json")
		m.load()
	}
	m.login()
	return m
}

func (m *DataHandler) load() {
	b, err := os.ReadFile(m.path)
	if os.IsNotExist(err) {
		return // new player
	}
	if err == nil {
		err = json.Unmarshal(b, &m.Stats)
	}
	if err != nil {
		fmt.Println("load stats:", err)
		m.path = "" // don't overwrite a file we couldn't read
	}
}

func (m *DataHandler) save() {
	if m.path == "" {
		return
	}
	b, err := json.Marshal(m.Stats)
	if err == nil {
		err = os.MkdirAll("stats", 0755)
	}
	if err == nil {
		err = os.WriteFile(m.path, b, 0644)
	}
	if err != nil {
		fmt.Println("save stats:", err)
	}
}

func (m *DataHandler) login() {
	now := time.Now()
	today := now.Format(time.DateOnly)
	switch m.LastLogin {
	case today: // already counted
	case now.AddDate(0, 0, -1).Format(time.DateOnly):
		m.LoginStreak++
	default:
		m.LoginStreak = 1
	}
	m.LastLogin = today
}

func (m *DataHandler) AddKill()     { m.Kills++ }
func (m *DataHandler) ToggleParty() { m.Party = !m.Party }

func (m *DataHandler) AddFriend(xuid string) {
	if !slices.Contains(m.Friends, xuid) {
		m.Friends = append(m.Friends, xuid)
	}
}

func (m *DataHandler) StartGame(id string) {
	m.GameSession, m.GameID = true, id
}

func (m *DataHandler) EndGame(won bool) {
	if m.GameSession && won {
		m.Wins++
	}
	m.GameSession, m.GameID = false, ""
}

func (m *DataHandler) HandleDeath(p *player.Player, src world.DamageSource, keepInv *bool) {
	m.Deaths++
	if attack, ok := src.(entity.AttackDamageSource); ok {
		if killer, ok := attack.Attacker.(*player.Player); ok {
			if h, ok := killer.Handler().(interface{ AddKill() }); ok {
				h.AddKill()
			}
		}
	}
}

func (m *DataHandler) HandleQuit(p *player.Player) {
	m.save()
}