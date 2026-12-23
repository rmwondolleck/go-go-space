package game

func worldOrigin() (float64, float64) {
return ScreenWidth / 2, 90
}

func WorldToScreen(x, y float64) (float64, float64) {
ox, oy := worldOrigin()
return (x-y)*(TileWidth/2) + ox, (x+y)*(TileHeight/2) + oy
}

func ScreenToWorld(sx, sy float64) (float64, float64) {
ox, oy := worldOrigin()
a := (sx - ox) / (TileWidth / 2)
b := (sy - oy) / (TileHeight / 2)
return (a + b) / 2, (b - a) / 2
}

func ScreenInputToWorld(ix, iy float64) Vec2 {
v := Vec2{X: ix + iy, Y: iy - ix}
if v.Len() == 0 {
return v
}
return v.Normalize()
}
