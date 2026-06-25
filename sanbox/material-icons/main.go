package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	screenWidth  = 1024
	screenHeight = 720
)

//go:embed assets/materialdesignicons-webfont.ttf
var iconFontBytes []byte

type iconSpec struct {
	Name  string
	Rune  rune
	Color color.RGBA
}

// Code points are copied from materialdesignicons.css.
var icons = []iconSpec{
	{Name: "home", Rune: '\U000F02DC', Color: color.RGBA{0x6E, 0xE7, 0xB7, 0xFF}},
	{Name: "heart", Rune: '\U000F02D1', Color: color.RGBA{0xFF, 0x5C, 0x8A, 0xFF}},
	{Name: "star", Rune: '\U000F04CE', Color: color.RGBA{0xFF, 0xD1, 0x66, 0xFF}},
	{Name: "github", Rune: '\U000F02A4', Color: color.RGBA{0xD5, 0xD7, 0xDE, 0xFF}},
	{Name: "gamepad", Rune: '\U000F0296', Color: color.RGBA{0x87, 0xA8, 0xFF, 0xFF}},
	{Name: "music", Rune: '\U000F075A', Color: color.RGBA{0xB7, 0x7D, 0xFF, 0xFF}},
	{Name: "palette", Rune: '\U000F03D8', Color: color.RGBA{0xFF, 0x9F, 0x43, 0xFF}},
	{Name: "rocket", Rune: '\U000F0463', Color: color.RGBA{0xFF, 0x73, 0x73, 0xFF}},
	{Name: "sunny", Rune: '\U000F0599', Color: color.RGBA{0xFF, 0xF0, 0x7A, 0xFF}},
	{Name: "account", Rune: '\U000F0009', Color: color.RGBA{0x56, 0xCC, 0xF2, 0xFF}},
}

var labelFace = text.NewGoXFace(basicfont.Face7x13)

type Game struct {
	iconFace48 text.Face
	iconFace72 text.Face
	iconFace96 text.Face
	mixedFace  text.Face
	iconImages map[string]*ebiten.Image
	tick       int
}

func main() {
	iconFont, err := loadIconFont()
	if err != nil {
		log.Fatal(err)
	}

	game, err := newGame(iconFont)
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ebitengine + Material Design Icons")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func loadIconFont() (*text.GoTextFaceSource, error) {
	f, err := text.NewGoTextFaceSource(bytes.NewReader(iconFontBytes))
	if err != nil {
		return nil, fmt.Errorf("parse embedded Material Design Icons font: %w", err)
	}
	return f, nil
}

func newGame(iconFont *text.GoTextFaceSource) (*Game, error) {
	face48 := newIconFace(iconFont, 48)
	face72 := newIconFace(iconFont, 72)
	face96 := newIconFace(iconFont, 96)
	mixedFace, err := newMixedFace(iconFont)
	if err != nil {
		return nil, err
	}
	g := &Game{
		iconFace48: face48,
		iconFace72: face72,
		iconFace96: face96,
		mixedFace:  mixedFace,
		iconImages: map[string]*ebiten.Image{},
	}

	for _, spec := range icons {
		g.iconImages[spec.Name] = renderIconImage(spec.Rune, face96, 128)
	}

	return g, nil
}

func newIconFace(iconFont *text.GoTextFaceSource, size float64) text.Face {
	return &text.GoTextFace{
		Source: iconFont,
		Size:   size,
	}
}

func newMixedFace(iconFont *text.GoTextFaceSource) (text.Face, error) {
	normalSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("parse Go regular font: %w", err)
	}

	normalFace := &text.GoTextFace{
		Source: normalSource,
		Size:   22,
	}
	iconFallbackFace := &text.GoTextFace{
		Source: iconFont,
		Size:   34,
	}

	f, err := text.NewMultiFace(normalFace, iconFallbackFace)
	if err != nil {
		return nil, fmt.Errorf("create mixed font face: %w", err)
	}
	return f, nil
}

func renderIconImage(r rune, face text.Face, size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	drawText(img, string(r), face, 16, 16, color.White)
	return img
}

func (g *Game) Update() error {
	g.tick++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	drawBackground(screen)
	drawLabel(screen, "Material Design Icons with Ebitengine", 36, 36, color.RGBA{0xEE, 0xF1, 0xFF, 0xFF})
	drawLabel(screen, "1) draw icon font as text", 42, 98, color.RGBA{0xA8, 0xAF, 0xCA, 0xFF})
	g.drawIconTextRow(screen)

	drawLabel(screen, "2) render font glyphs into ebiten.Image, then transform/tint", 42, 290, color.RGBA{0xA8, 0xAF, 0xCA, 0xFF})
	g.drawImageExperiments(screen)

	drawLabel(screen, "The TTF is enough for drawing. The CSS is the name -> codepoint map.", 42, 700, color.RGBA{0x9D, 0xA3, 0xB9, 0xFF})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawBackground(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x10, 0x12, 0x1E, 0xFF})
	for i := 0; i < 18; i++ {
		x := float64(40 + i*62)
		y := 52 + math.Sin(float64(i)*0.8)*20
		img := ebiten.NewImage(34, 34)
		img.Fill(color.RGBA{0x28, 0x2D, 0x45, 0x60})
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(x, y)
		screen.DrawImage(img, op)
	}
}

func (g *Game) drawIconTextRow(screen *ebiten.Image) {
	for i, spec := range icons {
		x := 52 + i*92
		y := 138

		drawCard(screen, float64(x-18), 126, 72, 96, color.RGBA{0x19, 0x1E, 0x33, 0xFF})
		drawText(screen, string(spec.Rune), g.iconFace48, x, y, spec.Color)
		drawLabel(screen, spec.Name, x-8, 210, color.RGBA{0xC3, 0xC8, 0xDD, 0xFF})
	}
}

func (g *Game) drawImageExperiments(screen *ebiten.Image) {
	t := float64(g.tick) / 60

	g.drawTintedIcon(screen, "rocket", 92, 385, 1.45+math.Sin(t*2)*0.08, t*0.8, color.RGBA{0xFF, 0x6B, 0x6B, 0xFF}, "rotate + pulse")
	g.drawTintedIcon(screen, "heart", 265, 390, 1.25, 0, color.RGBA{0xFF, 0x4D, 0x9D, 0xC8}, "alpha tint")
	g.drawTintedIcon(screen, "star", 438, 384, 1.05, -0.22, color.RGBA{0xFF, 0xE6, 0x6D, 0xFF}, "scaled image")
	g.drawTintedIcon(screen, "palette", 604, 388, 1.3, math.Sin(t)*0.18, color.RGBA{0x5F, 0xF0, 0xD1, 0xFF}, "recolored")

	for i, c := range []color.RGBA{
		{0xFF, 0x4D, 0x6D, 0xFF},
		{0xFF, 0xB8, 0x3D, 0xFF},
		{0x69, 0xDB, 0x7C, 0xFF},
		{0x4D, 0xAB, 0xF7, 0xFF},
		{0xDA, 0x77, 0xF2, 0xFF},
	} {
		scale := 0.58 + 0.08*math.Sin(t*3+float64(i))
		g.drawIconImage(screen, "gamepad", 788+float64(i)*42, 416+math.Sin(t*2+float64(i))*16, scale, 0, c)
	}
	drawLabel(screen, "same glyph image, many colors", 780, 515, color.RGBA{0xC3, 0xC8, 0xDD, 0xFF})

	g.drawEmbeddedCodepointDemo(screen)
}

func (g *Game) drawEmbeddedCodepointDemo(screen *ebiten.Image) {
	drawLabel(screen, `3) MultiFace fallback: normal font + icon font`, 42, 574, color.RGBA{0x9D, 0xA3, 0xB9, 0xFF})
	drawText(screen, "Home \U000F02DC  Heart \U000F02D1  Star \U000F04CE  Music \U000F075A", g.mixedFace, 68, 604, color.RGBA{0xEE, 0xF1, 0xFF, 0xFF})
	drawLabel(screen, `source string: "Home \U000F02DC  Heart \U000F02D1  Star \U000F04CE"`, 68, 654, color.RGBA{0xC3, 0xC8, 0xDD, 0xFF})
}

func (g *Game) drawTintedIcon(screen *ebiten.Image, name string, x, y, scale, rotation float64, tint color.RGBA, label string) {
	drawCard(screen, x-56, y-78, 140, 158, color.RGBA{0x19, 0x1E, 0x33, 0xFF})
	g.drawIconImage(screen, name, x, y, scale, rotation, tint)
	drawLabel(screen, label, int(x-36), int(y+86), color.RGBA{0xC3, 0xC8, 0xDD, 0xFF})
}

func (g *Game) drawIconImage(screen *ebiten.Image, name string, x, y, scale, rotation float64, tint color.RGBA) {
	img := g.iconImages[name]
	if img == nil {
		return
	}

	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(-w)/2, float64(-h)/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(rotation)
	op.GeoM.Translate(x, y)
	op.ColorM.Scale(float64(tint.R)/255, float64(tint.G)/255, float64(tint.B)/255, float64(tint.A)/255)
	screen.DrawImage(img, op)
}

func drawCard(screen *ebiten.Image, x, y, w, h float64, c color.Color) {
	img := ebiten.NewImage(int(w), int(h))
	img.Fill(c)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	screen.DrawImage(img, op)
}

func drawLabel(screen *ebiten.Image, s string, x, y int, c color.Color) {
	drawText(screen, s, labelFace, x, y-13, c)
}

func drawText(dst *ebiten.Image, s string, face text.Face, x, y int, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, face, op)
}
