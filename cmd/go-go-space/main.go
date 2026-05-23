package main

import (
"log"

"github.com/hajimehoshi/ebiten/v2"
"github.com/rmwondolleck/go-go-space/internal/game"
)

func main() {
ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
ebiten.SetWindowTitle("Go Go Space - Isometric Prototype")

if err := ebiten.RunGame(game.NewGame()); err != nil {
log.Fatal(err)
}
}
