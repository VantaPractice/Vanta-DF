
package sumo

type Stats struct {
	Kills     int
	Deaths    int
	Combo     int
	BestCombo int
}

func (s *Stats) AddKill() {
	s.Kills++
	s.Combo++

	if s.Combo > s.BestCombo {
		s.BestCombo = s.Combo
	}
}

func (s *Stats) AddDeath() {
	s.Deaths++
	s.Combo = 0
}
