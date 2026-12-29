package game

type Mode string

type State string

const (
	ModeSumo    Mode = "sumo"
	ModeSkyWars Mode = "skywars"
	ModeDuels   Mode = "duels"
	ModeBedWars Mode = "bedwars"
)

const (
	StateWaiting  State = "waiting"
	StateStarting State = "starting"
	StateRunning  State = "running"
	StateEnding   State = "ending"
)