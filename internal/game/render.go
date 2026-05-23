package game

import (
"fmt"
"image"
"image/color"
"image/png"
"os"
"path/filepath"

"github.com/hajimehoshi/ebiten/v2"
"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (g *Game) Draw(screen *ebiten.Image) {
screen.Fill(color.RGBA{R: 8, G: 12, B: 24, A: 255})
g.drawGrid(screen)
g.drawPickups(screen)
g.drawEnemies(screen)
g.drawProjectiles(screen)
g.drawPlayer(screen)
g.drawUI(screen)

if g.screenshotPath != "" && !g.shouldExit {
if err := savePNGFromScreen(screen, g.screenshotPath); err == nil {
g.shouldExit = true
}
}
}

func (g *Game) drawGrid(screen *ebiten.Image) {
for wx := -12; wx <= 12; wx++ {
for wy := -12; wy <= 12; wy++ {
sx, sy := WorldToScreen(float64(wx), float64(wy))
w := TileWidth / 2
h := TileHeight / 2
c := color.RGBA{R: 28, G: 38, B: 57, A: 255}
if (wx+wy)%2 == 0 {
c = color.RGBA{R: 34, G: 46, B: 68, A: 255}
}
ebitenutil.DrawLine(screen, sx, sy-h, sx+w, sy, c)
ebitenutil.DrawLine(screen, sx+w, sy, sx, sy+h, c)
ebitenutil.DrawLine(screen, sx, sy+h, sx-w, sy, c)
ebitenutil.DrawLine(screen, sx-w, sy, sx, sy-h, c)
}
}

for i := -4; i <= 4; i += 2 {
sx, sy := WorldToScreen(float64(i), -8)
ebitenutil.DrawRect(screen, sx-8, sy-22, 16, 22, color.RGBA{R: 90, G: 95, B: 110, A: 255})
}
}

func (g *Game) drawPlayer(screen *ebiten.Image) {
sx, sy := WorldToScreen(g.player.Pos.X, g.player.Pos.Y)
ebitenutil.DrawRect(screen, sx-8, sy-24, 16, 24, color.RGBA{R: 90, G: 210, B: 255, A: 255})
}

func (g *Game) drawEnemies(screen *ebiten.Image) {
for _, enemy := range g.enemies {
sx, sy := WorldToScreen(enemy.Pos.X, enemy.Pos.Y)
ebitenutil.DrawRect(screen, sx-8, sy-20, 16, 20, color.RGBA{R: 214, G: 85, B: 114, A: 255})
}
}

func (g *Game) drawProjectiles(screen *ebiten.Image) {
for _, p := range g.projectiles {
sx, sy := WorldToScreen(p.Pos.X, p.Pos.Y)
ebitenutil.DrawRect(screen, sx-3, sy-7, 6, 6, color.RGBA{R: 255, G: 240, B: 110, A: 255})
}
}

func (g *Game) drawPickups(screen *ebiten.Image) {
for _, p := range g.pickups {
sx, sy := WorldToScreen(p.Pos.X, p.Pos.Y)
c := color.RGBA{R: 120, G: 240, B: 180, A: 255}
switch p.Kind {
case PickupCredits:
c = color.RGBA{R: 255, G: 220, B: 120, A: 255}
case PickupShard:
c = color.RGBA{R: 180, G: 140, B: 255, A: 255}
}
ebitenutil.DrawRect(screen, sx-5, sy-10, 10, 10, c)
}
}

func (g *Game) drawUI(screen *ebiten.Image) {
msg := fmt.Sprintf("HP %.0f/%.0f  Level %d  XP %d/%d  Credits %d  Score %d\nMove: WASD/Arrows  Light:J  Heavy:K  Ranged:L",
g.player.HP, g.player.MaxHP, g.player.Level, g.player.XP, g.player.Level*5, g.player.Credits, g.score)
if g.state == StateGameOver {
msg += "\nGAME OVER - Press R to restart"
}
ebitenutil.DebugPrintAt(screen, msg, 12, 12)
}

func savePNGFromScreen(screen *ebiten.Image, path string) error {
w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
pix := make([]byte, 4*w*h)
screen.ReadPixels(pix)
img := image.NewRGBA(image.Rect(0, 0, w, h))
copy(img.Pix, pix)
if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
return err
}
f, err := os.Create(path)
if err != nil {
return err
}
defer f.Close()
return png.Encode(f, img)
}
