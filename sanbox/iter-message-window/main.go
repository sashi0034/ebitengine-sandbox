package main

import (
	"fmt"
	"image/color"
	"iter"
	"log"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 960
	screenHeight = 540
	targetTPS    = 60

	dialogX = 56
	dialogY = 330
	dialogW = 848
	dialogH = 154
)

type messageFrame struct {
	Speaker string
	Line    string
	Shown   int
	Waiting bool
	Mood    string
	Beat    string
}

type Game struct {
	next           func() (struct{}, bool)
	stop           func()
	current        messageFrame
	done           bool
	auto           bool
	autoTimer      int
	tick           int
	pendingRestart bool
}

func main() {
	game := newGame()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("iter coroutine message window")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func newGame() *Game {
	return &Game{pendingRestart: true}
}

func (g *Game) restart() {
	if g.stop != nil {
		g.stop()
	}
	g.current = messageFrame{}
	g.next, g.stop = iter.Pull(messageScript(&g.current))
	g.done = false
	g.autoTimer = 0
	g.advanceOne()
}

func (g *Game) Update() error {
	g.tick++

	if g.pendingRestart {
		g.pendingRestart = false
		g.restart()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.pendingRestart = true
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyA) {
		g.auto = !g.auto
		g.autoTimer = 0
	}

	advancePressed := inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	if advancePressed {
		if g.current.Waiting {
			g.advanceOne()
		} else {
			g.skipToWait()
		}
		return nil
	}

	if g.auto && g.current.Waiting && !g.done {
		g.autoTimer++
		if g.autoTimer > 72 {
			g.autoTimer = 0
			g.advanceOne()
		}
		return nil
	}

	g.autoTimer = 0
	if !g.current.Waiting && !g.done {
		g.advanceOne()
	}
	return nil
}

func (g *Game) advanceOne() {
	if g.next == nil || g.done {
		return
	}
	_, ok := g.next()
	if !ok {
		g.done = true
		g.current.Waiting = true
		g.current.Beat = "The iter.Seq has returned. Press R to replay."
		return
	}
}

func (g *Game) skipToWait() {
	for !g.current.Waiting && !g.done {
		g.advanceOne()
	}
}

func messageScript(state *messageFrame) iter.Seq[struct{}] {
	return func(yield func(struct{}) bool) {
		if !pause(yield, state, 24, messageFrame{Beat: "booting coroutine script..."}) {
			return
		}
		if !say(yield, state, "Guide", "This message window is driven by a return-value-free iter coroutine.", "bright", "iter.Pull gives Update a next() function.") {
			return
		}
		if !say(yield, state, "Guide", "The coroutine mutates Game.current, then yields an empty struct to hand control back.", "talk", "Space skips the typewriter frames.") {
			return
		}
		if !say(yield, state, "Player", "So next() just means: run until the next yield, and I can ignore its value?", "ask", "No goroutine is needed for this demo.") {
			return
		}
		if !say(yield, state, "Guide", "Exactly. The script still owns timing, typing, waits, and little dramatic beats.", "bright", "The window waits by setting Waiting=true.") {
			return
		}
		if !pause(yield, state, 18, messageFrame{Speaker: "Guide", Line: "Watch this tiny pause happen inside the sequence.", Shown: 48, Mood: "talk", Beat: "yielding empty beats..."}) {
			return
		}
		if !say(yield, state, "Narrator", "A chest opens. The party found: one clean control flow and three fewer state flags.", "item", "Treasure obtained!") {
			return
		}
		if !say(yield, state, "Player", "Nice. This feels like a visual novel script without building a whole engine.", "happy", "Press R to restart after the final line.") {
			return
		}
	}
}

func say(yield func(struct{}) bool, state *messageFrame, speaker, line, mood, beat string) bool {
	const framesPerRune = 2
	runes := []rune(line)

	for shown := 0; shown <= len(runes); shown++ {
		*state = messageFrame{
			Speaker: speaker,
			Line:    line,
			Shown:   shown,
			Waiting: false,
			Mood:    mood,
			Beat:    beat,
		}
		for i := 0; i < framesPerRune; i++ {
			if !yield(struct{}{}) {
				return false
			}
		}
	}

	*state = messageFrame{
		Speaker: speaker,
		Line:    line,
		Shown:   len(runes),
		Waiting: true,
		Mood:    mood,
		Beat:    beat,
	}
	return yield(struct{}{})
}

func pause(yield func(struct{}) bool, state *messageFrame, frames int, frame messageFrame) bool {
	for i := 0; i < frames; i++ {
		*state = frame
		if !yield(struct{}{}) {
			return false
		}
	}
	return true
}

func (g *Game) Draw(screen *ebiten.Image) {
	drawScene(screen, g.tick)
	g.drawMessageWindow(screen)
	g.drawHUD(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func drawScene(screen *ebiten.Image, tick int) {
	screen.Fill(color.RGBA{0x12, 0x18, 0x23, 0xFF})

	for y := 0; y < screenHeight; y += 36 {
		shade := uint8(0x17 + y/36*2)
		vector.DrawFilledRect(screen, 0, float32(y), screenWidth, 36, color.RGBA{shade, shade + 0x09, shade + 0x17, 0xFF}, false)
	}

	drawMoon(screen, 774, 86, tick)
	drawStars(screen, tick)
	drawMountains(screen)
	drawTown(screen, tick)
	drawCharacter(screen, 178, 232, tick, color.RGBA{0x66, 0xD9, 0xEF, 0xFF})
	drawCharacter(screen, 742, 238, tick+34, color.RGBA{0xFF, 0xD1, 0x66, 0xFF})
}

func drawMoon(screen *ebiten.Image, x, y, tick int) {
	pulse := 1 + 0.03*math.Sin(float64(tick)/42)
	vector.DrawFilledCircle(screen, float32(x), float32(y), float32(34*pulse), color.RGBA{0xF3, 0xE7, 0xBE, 0xFF}, false)
	vector.DrawFilledCircle(screen, float32(x+13), float32(y-9), 30, color.RGBA{0x12, 0x18, 0x23, 0xFF}, false)
}

func drawStars(screen *ebiten.Image, tick int) {
	for i := 0; i < 42; i++ {
		x := float32((i*83 + 37) % screenWidth)
		y := float32(22 + (i*47)%190)
		alpha := uint8(0x70 + 0x50*(0.5+0.5*math.Sin(float64(tick+i*19)/38)))
		vector.DrawFilledRect(screen, x, y, 2, 2, color.RGBA{0xE8, 0xF1, 0xFF, alpha}, false)
	}
}

func drawMountains(screen *ebiten.Image) {
	for i := 0; i < 7; i++ {
		x := -80 + i*170
		peak := 140 + (i%3)*24
		drawFilledTriangleByStrips(screen, x, 300, x+105, peak, x+230, 300, color.RGBA{0x21, 0x2E, 0x3B, 0xFF})
	}
}

func drawFilledTriangleByStrips(screen *ebiten.Image, x0, y0, x1, y1, x2, y2 int, c color.Color) {
	minX := min(x0, min(x1, x2))
	maxX := max(x0, max(x1, x2))

	for x := minX; x <= maxX; x += 3 {
		t := float64(x-minX) / float64(maxX-minX)
		var top float64
		if t < 0.5 {
			top = lerp(float64(y0), float64(y1), t*2)
		} else {
			top = lerp(float64(y1), float64(y2), (t-0.5)*2)
		}
		height := float32(float64(y0) - top)
		if height > 0 {
			vector.DrawFilledRect(screen, float32(x), float32(top), 3, height, c, false)
		}
	}
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func drawTown(screen *ebiten.Image, tick int) {
	vector.DrawFilledRect(screen, 0, 288, screenWidth, 80, color.RGBA{0x19, 0x24, 0x2D, 0xFF}, false)
	for i := 0; i < 14; i++ {
		x := float32(18 + i*72)
		h := float32(48 + (i%4)*15)
		y := float32(292) - h
		vector.DrawFilledRect(screen, x, y, 52, h, color.RGBA{0x26, 0x35, 0x42, 0xFF}, false)
		for w := 0; w < 3; w++ {
			lit := uint8(0x72)
			if (tick/34+i+w)%3 == 0 {
				lit = 0xE8
			}
			vector.DrawFilledRect(screen, x+8+float32(w*14), y+12, 7, 9, color.RGBA{lit, 0xB8, 0x6A, 0xFF}, false)
		}
	}
	vector.DrawFilledRect(screen, 0, 300, screenWidth, 240, color.RGBA{0x1C, 0x2B, 0x2D, 0xFF}, false)
	for i := 0; i < 18; i++ {
		y := float32(314 + i*14)
		vector.DrawFilledRect(screen, 0, y, screenWidth, 1, color.RGBA{0x29, 0x3B, 0x39, 0xB0}, false)
	}
}

func drawCharacter(screen *ebiten.Image, x, y, tick int, accent color.RGBA) {
	bob := float32(math.Sin(float64(tick)/24) * 3)
	vector.DrawFilledCircle(screen, float32(x), float32(y)+bob, 38, color.RGBA{0xF1, 0xC7, 0xA4, 0xFF}, false)
	vector.DrawFilledCircle(screen, float32(x)-14, float32(y)-8+bob, 5, color.RGBA{0x1B, 0x1D, 0x28, 0xFF}, false)
	vector.DrawFilledCircle(screen, float32(x)+14, float32(y)-8+bob, 5, color.RGBA{0x1B, 0x1D, 0x28, 0xFF}, false)
	vector.DrawFilledRect(screen, float32(x)-15, float32(y)+14+bob, 30, 3, color.RGBA{0x8E, 0x47, 0x4D, 0xFF}, false)
	vector.DrawFilledRect(screen, float32(x)-44, float32(y)+38+bob, 88, 70, accent, false)
	vector.DrawFilledRect(screen, float32(x)-54, float32(y)+52+bob, 108, 16, color.RGBA{0x11, 0x18, 0x24, 0x88}, false)
}

func (g *Game) drawMessageWindow(screen *ebiten.Image) {
	outer := color.RGBA{0xF0, 0xF6, 0xFF, 0xFF}
	inner := color.RGBA{0x0D, 0x13, 0x22, 0xF4}
	shadow := color.RGBA{0x00, 0x00, 0x00, 0x70}

	drawPanel(screen, dialogX+7, dialogY+8, dialogW, dialogH, shadow)
	drawPanel(screen, dialogX, dialogY, dialogW, dialogH, outer)
	drawPanel(screen, dialogX+4, dialogY+4, dialogW-8, dialogH-8, inner)
	drawCornerTicks(screen, dialogX, dialogY, dialogW, dialogH)

	if g.current.Speaker != "" {
		nameW := 150
		drawPanel(screen, dialogX+22, dialogY-28, nameW, 34, outer)
		drawPanel(screen, dialogX+26, dialogY-24, nameW-8, 26, color.RGBA{0x1C, 0x2B, 0x3A, 0xFF})
		drawText(screen, g.current.Speaker, dialogX+42, dialogY-7, color.RGBA{0xFF, 0xD1, 0x66, 0xFF})
	}

	visible := clampRunes(g.current.Line, g.current.Shown)
	drawWrappedText(screen, visible, dialogX+34, dialogY+38, 72, color.RGBA{0xF3, 0xF7, 0xFF, 0xFF})

	if g.current.Waiting && (g.tick/18)%2 == 0 {
		drawText(screen, "v", dialogX+dialogW-48, dialogY+dialogH-28, color.RGBA{0xFF, 0xD1, 0x66, 0xFF})
	}

	if g.current.Beat != "" {
		drawText(screen, g.current.Beat, dialogX+34, dialogY+dialogH-24, color.RGBA{0x92, 0xA4, 0xBF, 0xFF})
	}
	drawMoodBadge(screen, g.current.Mood)
}

func drawPanel(screen *ebiten.Image, x, y, w, h int, c color.Color) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), c, false)
}

func drawCornerTicks(screen *ebiten.Image, x, y, w, h int) {
	c := color.RGBA{0x61, 0xE2, 0xC7, 0xFF}
	vector.DrawFilledRect(screen, float32(x+16), float32(y+14), 42, 3, c, false)
	vector.DrawFilledRect(screen, float32(x+16), float32(y+14), 3, 28, c, false)
	vector.DrawFilledRect(screen, float32(x+w-58), float32(y+h-17), 42, 3, c, false)
	vector.DrawFilledRect(screen, float32(x+w-19), float32(y+h-42), 3, 28, c, false)
}

func drawMoodBadge(screen *ebiten.Image, mood string) {
	if mood == "" {
		return
	}
	x := dialogX + dialogW - 176
	y := dialogY + 18
	drawPanel(screen, x, y, 128, 26, color.RGBA{0x23, 0x34, 0x48, 0xFF})
	drawText(screen, "mood: "+mood, x+12, y+18, color.RGBA{0xA7, 0xF3, 0xD0, 0xFF})
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	status := "Space/Enter: advance or skip   A: auto   R: replay   Esc/Q: quit"
	if g.auto {
		status += "   auto:on"
	} else {
		status += "   auto:off"
	}
	drawPanel(screen, 24, 22, 640, 32, color.RGBA{0x0A, 0x0F, 0x18, 0xC8})
	drawText(screen, status, 38, 43, color.RGBA{0xCA, 0xD6, 0xEA, 0xFF})

	drawPanel(screen, 706, 22, 222, 32, color.RGBA{0x0A, 0x0F, 0x18, 0xC8})
	drawText(screen, fmt.Sprintf("iter.Pull frame %04d", g.tick), 724, 43, color.RGBA{0x61, 0xE2, 0xC7, 0xFF})
}

func drawWrappedText(screen *ebiten.Image, s string, x, y, maxChars int, c color.Color) {
	lineY := y
	for _, line := range wrapText(s, maxChars) {
		drawText(screen, line, x, lineY, c)
		lineY += 22
	}
}

func wrapText(s string, maxChars int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	lines := []string{}
	current := words[0]
	for _, word := range words[1:] {
		if len([]rune(current))+1+len([]rune(word)) > maxChars {
			lines = append(lines, current)
			current = word
			continue
		}
		current += " " + word
	}
	lines = append(lines, current)
	return lines
}

func clampRunes(s string, count int) string {
	runes := []rune(s)
	if count <= 0 {
		return ""
	}
	if count >= len(runes) {
		return s
	}
	return string(runes[:count])
}

func drawText(screen *ebiten.Image, s string, x, y int, c color.Color) {
	text.Draw(screen, s, basicfont.Face7x13, x, y, c)
}
