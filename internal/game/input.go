package game

import "github.com/hajimehoshi/ebiten/v2"

func readInput() InputState {
in := InputState{}
if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
in.MoveY -= 1
}
if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
in.MoveY += 1
}
if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
in.MoveX -= 1
}
if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
in.MoveX += 1
}

in.Light = ebiten.IsKeyPressed(ebiten.KeyJ)
in.Heavy = ebiten.IsKeyPressed(ebiten.KeyK)
in.Ranged = ebiten.IsKeyPressed(ebiten.KeyL)
in.Restart = ebiten.IsKeyPressed(ebiten.KeyR)
return in
}
