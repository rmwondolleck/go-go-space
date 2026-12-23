//go:build ebitest
// +build ebitest

package game

import (
"math"
"testing"
)

func TestWorldScreenRoundTrip(t *testing.T) {
cases := []Vec2{{0, 0}, {3.2, -5.8}, {-8.5, 4.25}}
for _, c := range cases {
sx, sy := WorldToScreen(c.X, c.Y)
wx, wy := ScreenToWorld(sx, sy)
if math.Abs(wx-c.X) > 0.0001 || math.Abs(wy-c.Y) > 0.0001 {
t.Fatalf("round trip mismatch: in=%+v out=(%.4f,%.4f)", c, wx, wy)
}
}
}

func TestLightAttackDefeatsEnemyAndLevelsUp(t *testing.T) {
g := NewGame()
g.enemySpawnTimer = 999
g.pickupSpawnTimer = 999
g.player.Pos = Vec2{}
g.player.XP = 4
g.enemies = []Enemy{{Pos: Vec2{X: 0.6, Y: 0.2}, HP: 5, Damage: 1}}

if err := g.Step(InputState{Light: true}, 1.0/60.0); err != nil {
t.Fatalf("step failed: %v", err)
}
if len(g.enemies) != 0 {
t.Fatalf("expected enemy to be defeated, got %d enemies", len(g.enemies))
}
if g.player.Level != 2 {
t.Fatalf("expected level up to 2, got %d", g.player.Level)
}
if g.score < 10 {
t.Fatalf("expected score gain, got %d", g.score)
}
}

func TestGameOverAndRestart(t *testing.T) {
g := NewGame()
g.enemySpawnTimer = 999
g.pickupSpawnTimer = 999
g.player.HP = 1
g.enemies = []Enemy{{Pos: g.player.Pos, HP: 100, Damage: 2}}

if err := g.Step(InputState{}, 1.0/60.0); err != nil {
t.Fatalf("step failed: %v", err)
}
if g.state != StateGameOver {
t.Fatalf("expected game over state, got %v", g.state)
}

if err := g.Step(InputState{Restart: true}, 1.0/60.0); err != nil {
t.Fatalf("restart step failed: %v", err)
}
if g.state != StateRunning {
t.Fatalf("expected running state after restart, got %v", g.state)
}
if g.player.HP != g.player.MaxHP {
t.Fatalf("expected full HP after reset, got %.1f/%.1f", g.player.HP, g.player.MaxHP)
}
}
