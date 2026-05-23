package game

import (
"math"
"math/rand"
"os"
"time"
)

type GameState int

const (
StateRunning GameState = iota
StateGameOver
)

type Vec2 struct {
X float64
Y float64
}

func (v Vec2) Len() float64 {
return math.Hypot(v.X, v.Y)
}

func (v Vec2) Normalize() Vec2 {
l := v.Len()
if l == 0 {
return Vec2{}
}
return Vec2{X: v.X / l, Y: v.Y / l}
}

type Player struct {
Pos            Vec2
Facing         Vec2
HP             float64
MaxHP          float64
Damage         float64
Speed          float64
LightCooldown  float64
HeavyCooldown  float64
RangedCooldown float64
Level          int
XP             int
Credits        int
}

type Enemy struct {
Pos            Vec2
HP             float64
Damage         float64
AttackCooldown float64
}

type Projectile struct {
Pos    Vec2
Vel    Vec2
Damage float64
Life   float64
}

type PickupKind int

const (
PickupEnergy PickupKind = iota
PickupCredits
PickupShard
)

type Pickup struct {
Pos   Vec2
Kind  PickupKind
Value int
}

type InputState struct {
MoveX   float64
MoveY   float64
Light   bool
Heavy   bool
Ranged  bool
Restart bool
}

type Game struct {
state GameState

player      Player
enemies     []Enemy
projectiles []Projectile
pickups     []Pickup

rng *rand.Rand

enemySpawnTimer  float64
pickupSpawnTimer float64
score            int

tickCount int

screenshotPath string
shouldExit     bool
}

func NewGame() *Game {
seed := time.Now().UnixNano()
g := &Game{
rng:            rand.New(rand.NewSource(seed)),
screenshotPath: os.Getenv("GO_GO_SPACE_SCREENSHOT"),
}
g.reset()
return g
}

func (g *Game) reset() {
g.state = StateRunning
g.player = Player{
Pos:     Vec2{},
Facing:  Vec2{X: 1, Y: -1}.Normalize(),
HP:      100,
MaxHP:   100,
Damage:  11,
Speed:   PlayerBaseSpeed,
Level:   1,
Credits: 0,
}
g.enemies = []Enemy{{Pos: Vec2{X: 5, Y: 3}, HP: 40, Damage: 8}}
g.projectiles = nil
g.pickups = []Pickup{{Pos: Vec2{X: -3, Y: 4}, Kind: PickupCredits, Value: 5}}
g.enemySpawnTimer = 1.6
g.pickupSpawnTimer = 2.2
g.score = 0
g.tickCount = 0
g.shouldExit = false
}
