package sumo

import (
	"github.com/df-mc/dragonfly/server/player"
	"github.com/go-gl/mathgl/mgl64"
)

const (
	KnockbackForce  = 0.45
	KnockbackHeight = 0.35
)

func ApplyKnockback(p *player.Player, source mgl64.Vec3) {
	p.KnockBack(source, KnockbackForce, KnockbackHeight)
}