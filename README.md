# go-go-space

A playable top-down isometric action RPG prototype in Go + Ebitengine.

## File structure

- `cmd/go-go-space/main.go` - game bootstrap and window setup.
- `internal/game/config.go` - world, camera, and gameplay constants.
- `internal/game/types.go` - core game/entity structs and initialization/reset.
- `internal/game/iso.go` - world/screen isometric coordinate conversion.
- `internal/game/input.go` - keyboard input mapping.
- `internal/game/collision.go` - collision helpers (distance/clamp).
- `internal/game/update.go` - deterministic game simulation (movement, AI, combat, spawns, progression).
- `internal/game/render.go` - isometric drawing, HUD, and optional screenshot export.
- `internal/game/game_test.go` - focused tests for iso math and combat/progression/game-over logic.

## Run

```bash
go mod tidy
go run ./cmd/go-go-space
```

Controls:

- Move: `WASD` or arrow keys (8-direction movement mapped for isometric camera)
- Light attack: `J`
- Heavy attack: `K`
- Ranged energy blast: `L`
- Restart after game over: `R`

## Placeholder art replacement

This prototype intentionally uses simple rectangles and line-drawn isometric floor tiles.
Replace visuals later by swapping rendering code in `internal/game/render.go`:

- replace `drawPlayer`, `drawEnemies`, `drawPickups`, `drawProjectiles` with sprite draw calls,
- keep world positions in game logic,
- continue using `WorldToScreen` for isometric placement.

## Optional screenshot capture (for CI/headless checks)

Set `GO_GO_SPACE_SCREENSHOT` to save one rendered frame to a PNG and auto-exit:

```bash
GO_GO_SPACE_SCREENSHOT=/tmp/go-go-space/screen.png go run ./cmd/go-go-space
```

## Screenshot

![Prototype screenshot](docs/prototype-screenshot.png)
