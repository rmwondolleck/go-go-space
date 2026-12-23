package game

import (
"errors"
"math"

"github.com/hajimehoshi/ebiten/v2"
)

var errRequestedExit = errors.New("requested exit after screenshot")

func (g *Game) Layout(_, _ int) (int, int) {
return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {
if g.shouldExit {
return ebiten.Termination
}
if err := g.Step(readInput(), 1.0/60.0); err != nil {
if errors.Is(err, errRequestedExit) {
return ebiten.Termination
}
return err
}
return nil
}

func (g *Game) Step(input InputState, dt float64) error {
if g.state == StateGameOver {
if input.Restart {
g.reset()
}
return nil
}

g.tickCooldowns(dt)
g.movePlayer(input, dt)
g.handleAttacks(input)
g.updateProjectiles(dt)
g.updateEnemies(dt)
g.collectPickups()
g.spawnEntities(dt)
g.levelProgression()

if g.player.HP <= 0 {
g.player.HP = 0
g.state = StateGameOver
}

g.tickCount++
if g.shouldExit {
return errRequestedExit
}
return nil
}

func (g *Game) tickCooldowns(dt float64) {
g.player.LightCooldown = math.Max(0, g.player.LightCooldown-dt)
g.player.HeavyCooldown = math.Max(0, g.player.HeavyCooldown-dt)
g.player.RangedCooldown = math.Max(0, g.player.RangedCooldown-dt)
}

func (g *Game) movePlayer(input InputState, dt float64) {
move := ScreenInputToWorld(input.MoveX, input.MoveY)
if move.Len() == 0 {
return
}
g.player.Facing = move
g.player.Pos.X += move.X * g.player.Speed * dt
g.player.Pos.Y += move.Y * g.player.Speed * dt
g.player.Pos.X = clamp(g.player.Pos.X, WorldMin, WorldMax)
g.player.Pos.Y = clamp(g.player.Pos.Y, WorldMin, WorldMax)
}

func (g *Game) handleAttacks(input InputState) {
if input.Light && g.player.LightCooldown == 0 {
g.applyMeleeAttack(PlayerAttackRange, g.player.Damage)
g.player.LightCooldown = 0.24
}
if input.Heavy && g.player.HeavyCooldown == 0 {
g.applyMeleeAttack(PlayerAttackRange+0.7, g.player.Damage*1.9)
g.player.HeavyCooldown = 0.7
}
if input.Ranged && g.player.RangedCooldown == 0 {
dir := g.player.Facing
if dir.Len() == 0 {
dir = Vec2{X: 1, Y: -1}.Normalize()
}
g.projectiles = append(g.projectiles, Projectile{
Pos:    g.player.Pos,
Vel:    Vec2{X: dir.X * 14, Y: dir.Y * 14},
Damage: g.player.Damage * 1.2,
Life:   0.8,
})
g.player.RangedCooldown = 0.34
}
}

func (g *Game) applyMeleeAttack(rng, damage float64) {
remaining := g.enemies[:0]
for _, enemy := range g.enemies {
if distance(enemy.Pos, g.player.Pos) <= rng {
enemy.HP -= damage
}
if enemy.HP > 0 {
remaining = append(remaining, enemy)
continue
}
g.score += 10
g.player.XP += 2
g.player.Credits += 1
if g.rng.Float64() < 0.45 {
g.pickups = append(g.pickups, Pickup{Pos: enemy.Pos, Kind: PickupEnergy, Value: 12})
}
}
g.enemies = remaining
}

func (g *Game) updateProjectiles(dt float64) {
keep := g.projectiles[:0]
for _, p := range g.projectiles {
p.Life -= dt
if p.Life <= 0 {
continue
}
p.Pos.X += p.Vel.X * dt
p.Pos.Y += p.Vel.Y * dt
if p.Pos.X < WorldMin || p.Pos.X > WorldMax || p.Pos.Y < WorldMin || p.Pos.Y > WorldMax {
continue
}

hit := false
for i := range g.enemies {
if distance(p.Pos, g.enemies[i].Pos) <= 0.8 {
g.enemies[i].HP -= p.Damage
hit = true
if g.enemies[i].HP <= 0 {
g.score += 12
g.player.XP += 2
g.player.Credits += 2
}
break
}
}
if !hit {
keep = append(keep, p)
}
}
g.projectiles = keep

remaining := g.enemies[:0]
for _, enemy := range g.enemies {
if enemy.HP > 0 {
remaining = append(remaining, enemy)
}
}
g.enemies = remaining
}

func (g *Game) updateEnemies(dt float64) {
for i := range g.enemies {
enemy := &g.enemies[i]
enemy.AttackCooldown = math.Max(0, enemy.AttackCooldown-dt)
toPlayer := Vec2{X: g.player.Pos.X - enemy.Pos.X, Y: g.player.Pos.Y - enemy.Pos.Y}
dist := toPlayer.Len()
if dist > EnemyAttackRange {
dir := toPlayer.Normalize()
enemy.Pos.X += dir.X * EnemySpeed * dt
enemy.Pos.Y += dir.Y * EnemySpeed * dt
enemy.Pos.X = clamp(enemy.Pos.X, WorldMin, WorldMax)
enemy.Pos.Y = clamp(enemy.Pos.Y, WorldMin, WorldMax)
continue
}
if enemy.AttackCooldown == 0 {
g.player.HP -= enemy.Damage
enemy.AttackCooldown = 0.9
}
}
}

func (g *Game) collectPickups() {
keep := g.pickups[:0]
for _, pickup := range g.pickups {
if distance(pickup.Pos, g.player.Pos) > 0.9 {
keep = append(keep, pickup)
continue
}
switch pickup.Kind {
case PickupEnergy:
g.player.HP = math.Min(g.player.MaxHP, g.player.HP+float64(pickup.Value))
case PickupCredits:
g.player.Credits += pickup.Value
g.score += pickup.Value
case PickupShard:
g.player.XP += pickup.Value
g.score += pickup.Value * 2
}
}
g.pickups = keep
}

func (g *Game) spawnEntities(dt float64) {
g.enemySpawnTimer -= dt
if g.enemySpawnTimer <= 0 {
g.enemySpawnTimer = 1.8 + g.rng.Float64()*1.5
g.enemies = append(g.enemies, Enemy{
Pos: Vec2{X: g.spawnEdgePos(), Y: g.spawnEdgePos()},
HP:  28 + float64(g.player.Level*6),
Damage: 6 + float64(g.player.Level),
})
}

g.pickupSpawnTimer -= dt
if g.pickupSpawnTimer <= 0 {
g.pickupSpawnTimer = 3.2 + g.rng.Float64()*2.0
kind := PickupKind(g.rng.Intn(3))
value := 4 + g.rng.Intn(6)
if kind == PickupShard {
value = 1 + g.rng.Intn(2)
}
g.pickups = append(g.pickups, Pickup{
Pos:   Vec2{X: (g.rng.Float64()*2 - 1) * 16, Y: (g.rng.Float64()*2 - 1) * 16},
Kind:  kind,
Value: value,
})
}
}

func (g *Game) spawnEdgePos() float64 {
switch g.rng.Intn(4) {
case 0:
return WorldMin + 1
case 1:
return WorldMax - 1
default:
return (g.rng.Float64()*2 - 1) * 18
}
}

func (g *Game) levelProgression() {
for {
next := g.player.Level * 5
if g.player.XP < next {
return
}
g.player.XP -= next
g.player.Level++
g.player.Damage += 2.5
g.player.MaxHP += 8
g.player.HP = math.Min(g.player.MaxHP, g.player.HP+12)
g.player.Speed += 0.18
}
}
