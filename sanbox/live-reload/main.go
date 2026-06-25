package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 960
	screenHeight = 540
)

var (
	accentColor = color.RGBA{0x62, 0xD2, 0xFF, 0xFF}
	moodText    = "Edit accentColor or moodText, then watch air restart the app."
	bgColor     = color.RGBA{0x0B, 0x10, 0x1C, 0xFF}
)

type Game struct {
	tick      int
	startedAt string
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ebitengine + air live reload sandbox")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := &Game{startedAt: time.Now().Format("15:04:05")}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}
	g.tick++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	drawGrid(screen, g.tick)
	drawHero(screen, g.tick)
	drawReloadCard(screen, g.startedAt)
	drawOrbit(screen, g.tick)
	drawFooter(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawHero(screen *ebiten.Image, tick int) {
	t := float64(tick) / 60
	drawLabel(screen, "Ebitengine live reload sandbox", 52, 64, color.RGBA{0xF3, 0xF7, 0xFF, 0xFF})
	drawLabel(screen, moodText, 52, 92, color.RGBA{0xAF, 0xBB, 0xD8, 0xFF})

	for i := 0; i < 7; i++ {
		x := 56 + float64(i)*74
		y := 142 + math.Sin(t*2+float64(i)*0.65)*18
		size := 36 + math.Sin(t*3+float64(i))*8
		c := mixColor(accentColor, color.RGBA{0xFF, 0x8A, 0xD2, 0xFF}, float64(i)/6)
		drawRect(screen, x, y, size, size, c)
	}
}

func drawReloadCard(screen *ebiten.Image, startedAt string) {
	drawRect(screen, 52, 245, 410, 166, color.RGBA{0x14, 0x1C, 0x2E, 0xFF})
	drawRect(screen, 52, 245, 410, 5, accentColor)
	drawLabel(screen, "air watches: sanbox/live-reload/*.go", 78, 292, color.RGBA{0xE8, 0xEC, 0xF8, 0xFF})
	drawLabel(screen, "Try changing moodText or accentColor in main.go.", 78, 324, color.RGBA{0xAF, 0xBB, 0xD8, 0xFF})
	drawLabel(screen, fmt.Sprintf("process started at: %s", startedAt), 78, 356, accentColor)
	drawLabel(screen, "Esc / Q: quit", 78, 388, color.RGBA{0x7E, 0x8A, 0xA8, 0xFF})
}

func drawOrbit(screen *ebiten.Image, tick int) {
	t := float64(tick) / 60
	cx, cy := 700.0, 286.0
	drawRect(screen, cx-122, cy-122, 244, 244, color.RGBA{0x12, 0x18, 0x29, 0xFF})
	drawLabel(screen, "restart-friendly animation", int(cx-92), int(cy+156), color.RGBA{0xAF, 0xBB, 0xD8, 0xFF})

	for i := 0; i < 12; i++ {
		angle := t*1.6 + float64(i)*math.Pi/6
		radius := 56 + 28*math.Sin(t+float64(i)*0.45)
		x := cx + math.Cos(angle)*radius
		y := cy + math.Sin(angle)*radius
		size := 16 + 6*math.Sin(t*2+float64(i))
		c := mixColor(accentColor, color.RGBA{0xFF, 0xD1, 0x66, 0xFF}, float64(i)/11)
		drawRect(screen, x-size/2, y-size/2, size, size, c)
	}

	drawRect(screen, cx-28, cy-28, 56, 56, accentColor)
}

func drawGrid(screen *ebiten.Image, tick int) {
	offset := float64(tick%48) / 2
	lineColor := color.RGBA{0x20, 0x2A, 0x42, 0x88}
	for x := -48.0 + offset; x < screenWidth; x += 48 {
		drawRect(screen, x, 0, 1, screenHeight, lineColor)
	}
	for y := -48.0 + offset; y < screenHeight; y += 48 {
		drawRect(screen, 0, y, screenWidth, 1, lineColor)
	}
}

func drawFooter(screen *ebiten.Image) {
	drawLabel(screen, "Run: air -c .air.toml", 52, 490, color.RGBA{0x7E, 0x8A, 0xA8, 0xFF})
	drawLabel(screen, "Without air: go run ./sanbox/live-reload", 52, 512, color.RGBA{0x7E, 0x8A, 0xA8, 0xFF})
}

func drawRect(screen *ebiten.Image, x, y, w, h float64, c color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), c, false)
}

func drawLabel(screen *ebiten.Image, s string, x, y int, c color.Color) {
	text.Draw(screen, s, basicfont.Face7x13, x, y, c)
}

func mixColor(a, b color.RGBA, amount float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R)*(1-amount) + float64(b.R)*amount),
		G: uint8(float64(a.G)*(1-amount) + float64(b.G)*amount),
		B: uint8(float64(a.B)*(1-amount) + float64(b.B)*amount),
		A: 0xFF,
	}
}
