package main

import (
	"context"
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 960
	screenHeight = 640

	maxTasksOnScreen = 12
)

type taskStatus int

const (
	statusQueued taskStatus = iota
	statusRunning
	statusCanceling
	statusDone
	statusCanceled
)

type eventKind int

const (
	eventProgress eventKind = iota
	eventDone
	eventCanceled
)

type task struct {
	id       int
	label    string
	status   taskStatus
	progress float64
	message  string
	cancel   context.CancelFunc
}

type taskEvent struct {
	generation int
	id         int
	kind       eventKind
	progress   float64
	message    string
}

type Game struct {
	tasks         []*task
	nextID        int
	maxConcurrent int
	generation    int
	events        chan taskEvent
	pixel         *ebiten.Image
	tick          int
}

var taskLabels = []string{
	"path finding",
	"asset decode",
	"world bake",
	"save upload",
	"npc planning",
	"replay encode",
	"map analysis",
	"loot rollout",
}

func main() {
	game := newGame()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ebitengine Goroutine Task Control")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func newGame() *Game {
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)

	g := &Game{
		nextID:        1,
		maxConcurrent: 3,
		events:        make(chan taskEvent, 256),
		pixel:         pixel,
	}
	for i := 0; i < 7; i++ {
		g.addTask()
	}
	return g
}

func (g *Game) Update() error {
	g.tick++
	g.handleInput()
	g.collectEvents()
	g.startQueuedTasks()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	drawBackground(screen, g.pixel, g.tick)
	drawText(screen, "Goroutine Task Control", 36, 42, color.RGBA{0xF4, 0xF7, 0xFF, 0xFF})
	drawText(screen, "Ebitengine Update receives task events without blocking the frame loop.", 36, 66, color.RGBA{0xA8, 0xB2, 0xD0, 0xFF})

	drawStats(screen, g)
	g.drawTaskList(screen)
	g.drawControls(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) handleInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.addTask()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		for i := 0; i < 4; i++ {
			g.addTask()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		g.cancelNewestRunningTask()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.reset()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) && g.maxConcurrent < 8 {
		g.maxConcurrent++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) && g.maxConcurrent > 1 {
		g.maxConcurrent--
	}
}

func (g *Game) addTask() {
	label := taskLabels[(g.nextID-1)%len(taskLabels)]
	g.tasks = append(g.tasks, &task{
		id:      g.nextID,
		label:   label,
		status:  statusQueued,
		message: "waiting for a goroutine slot",
	})
	g.nextID++
}

func (g *Game) collectEvents() {
	for {
		select {
		case ev := <-g.events:
			if ev.generation != g.generation {
				continue
			}
			t := g.findTask(ev.id)
			if t == nil {
				continue
			}
			switch ev.kind {
			case eventProgress:
				if t.status == statusRunning || t.status == statusCanceling {
					t.progress = ev.progress
					t.message = ev.message
				}
			case eventDone:
				t.status = statusDone
				t.progress = 1
				t.message = ev.message
				t.cancel = nil
			case eventCanceled:
				t.status = statusCanceled
				t.message = ev.message
				t.cancel = nil
			}
		default:
			return
		}
	}
}

func (g *Game) startQueuedTasks() {
	running := g.activeTaskCount()
	for running < g.maxConcurrent {
		t := g.firstQueuedTask()
		if t == nil {
			return
		}

		ctx, cancel := context.WithCancel(context.Background())
		t.status = statusRunning
		t.message = "running on a goroutine"
		t.cancel = cancel
		go runTask(ctx, g.generation, t.id, t.label, g.events)
		running++
	}
}

func (g *Game) cancelNewestRunningTask() {
	for i := len(g.tasks) - 1; i >= 0; i-- {
		t := g.tasks[i]
		if t.status != statusRunning || t.cancel == nil {
			continue
		}
		t.status = statusCanceling
		t.message = "cancel requested"
		t.cancel()
		return
	}
}

func (g *Game) reset() {
	g.cancelAllActiveTasks()
	g.generation++
	g.tasks = nil
	g.nextID = 1
	for i := 0; i < 7; i++ {
		g.addTask()
	}
}

func (g *Game) cancelAllActiveTasks() {
	for _, t := range g.tasks {
		if t.cancel != nil {
			t.cancel()
		}
	}
}

func (g *Game) activeTaskCount() int {
	count := 0
	for _, t := range g.tasks {
		if t.status == statusRunning || t.status == statusCanceling {
			count++
		}
	}
	return count
}

func (g *Game) firstQueuedTask() *task {
	for _, t := range g.tasks {
		if t.status == statusQueued {
			return t
		}
	}
	return nil
}

func (g *Game) findTask(id int) *task {
	for _, t := range g.tasks {
		if t.id == id {
			return t
		}
	}
	return nil
}

func runTask(ctx context.Context, generation, id int, label string, events chan<- taskEvent) {
	steps := 100
	interval := time.Duration(34+id%5*10) * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for step := 1; step <= steps; step++ {
		select {
		case <-ctx.Done():
			postTaskEvent(events, taskEvent{
				generation: generation,
				id:         id,
				kind:       eventCanceled,
				message:    "goroutine stopped by context cancel",
			})
			return
		case <-ticker.C:
			checksum := fakeWork(id, step)
			progress := float64(step) / float64(steps)
			select {
			case events <- taskEvent{
				generation: generation,
				id:         id,
				kind:       eventProgress,
				progress:   progress,
				message:    fmt.Sprintf("%s chunk %03d checksum %04d", label, step, checksum%10000),
			}:
			case <-ctx.Done():
				postTaskEvent(events, taskEvent{
					generation: generation,
					id:         id,
					kind:       eventCanceled,
					message:    "goroutine stopped by context cancel",
				})
				return
			}
		}
	}

	postTaskEvent(events, taskEvent{
		generation: generation,
		id:         id,
		kind:       eventDone,
		message:    "completed and reported through channel",
	})
}

func fakeWork(id, step int) int {
	checksum := 0
	for i := 0; i < 9000; i++ {
		checksum += (i*id + step*31) % 97
	}
	return checksum
}

func postTaskEvent(events chan<- taskEvent, ev taskEvent) {
	select {
	case events <- ev:
	default:
	}
}

func drawStats(screen *ebiten.Image, g *Game) {
	queued, running, done, canceled := g.taskCounts()
	x := 36.0
	y := 98.0
	cardW := 206.0
	labels := []struct {
		name  string
		value int
		c     color.RGBA
	}{
		{"Queued", queued, color.RGBA{0x8B, 0xA4, 0xFF, 0xFF}},
		{"Running", running, color.RGBA{0x5F, 0xE8, 0xC1, 0xFF}},
		{"Done", done, color.RGBA{0xA7, 0xF3, 0x66, 0xFF}},
		{"Canceled", canceled, color.RGBA{0xFF, 0x8A, 0xA2, 0xFF}},
	}

	for i, item := range labels {
		xi := x + float64(i)*(cardW+14)
		drawRect(screen, g.pixel, xi, y, cardW, 78, color.RGBA{0x17, 0x1D, 0x32, 0xEC})
		drawRect(screen, g.pixel, xi, y, 5, 78, item.c)
		drawText(screen, item.name, int(xi+18), int(y+28), color.RGBA{0xB8, 0xC2, 0xDD, 0xFF})
		drawText(screen, fmt.Sprintf("%02d", item.value), int(xi+18), int(y+58), item.c)
	}

	drawText(screen, fmt.Sprintf("goroutine slots: %d  (Up/Down changes the limit)", g.maxConcurrent), 36, 205, color.RGBA{0xD4, 0xDC, 0xF4, 0xFF})
}

func (g *Game) taskCounts() (queued, running, done, canceled int) {
	for _, t := range g.tasks {
		switch t.status {
		case statusQueued:
			queued++
		case statusRunning, statusCanceling:
			running++
		case statusDone:
			done++
		case statusCanceled:
			canceled++
		}
	}
	return queued, running, done, canceled
}

func (g *Game) drawTaskList(screen *ebiten.Image) {
	startY := 236.0
	visible := len(g.tasks)
	if visible > maxTasksOnScreen {
		visible = maxTasksOnScreen
	}
	first := len(g.tasks) - visible
	if first < 0 {
		first = 0
	}

	for i := first; i < len(g.tasks); i++ {
		t := g.tasks[i]
		y := startY + float64(i-first)*30
		g.drawTaskRow(screen, t, 36, y, 888, 24)
	}
}

func (g *Game) drawTaskRow(screen *ebiten.Image, t *task, x, y, w, h float64) {
	statusColor := t.statusColor()
	drawRect(screen, g.pixel, x, y, w, h, color.RGBA{0x12, 0x17, 0x28, 0xE8})
	drawRect(screen, g.pixel, x, y, 4, h, statusColor)
	drawRect(screen, g.pixel, x+150, y+7, 300, 10, color.RGBA{0x2A, 0x32, 0x4C, 0xFF})
	drawRect(screen, g.pixel, x+150, y+7, 300*t.progress, 10, statusColor)

	drawText(screen, fmt.Sprintf("#%02d %-12s", t.id, t.label), int(x+14), int(y+17), color.RGBA{0xEA, 0xEE, 0xFF, 0xFF})
	drawText(screen, fmt.Sprintf("%3.0f%%", t.progress*100), int(x+466), int(y+17), color.RGBA{0xC2, 0xCB, 0xE6, 0xFF})
	drawText(screen, t.statusText(), int(x+520), int(y+17), statusColor)
	drawText(screen, t.message, int(x+632), int(y+17), color.RGBA{0x8E, 0x9A, 0xBC, 0xFF})
}

func (g *Game) drawControls(screen *ebiten.Image) {
	drawRect(screen, g.pixel, 36, 586, 888, 32, color.RGBA{0x17, 0x1D, 0x32, 0xF2})
	drawText(screen, "Space: add task   Enter: add 4 tasks   C: cancel newest running   R: reset   Up/Down: concurrency", 52, 607, color.RGBA{0xC9, 0xD2, 0xEA, 0xFF})
}

func (t *task) statusText() string {
	switch t.status {
	case statusQueued:
		return "QUEUED"
	case statusRunning:
		return "RUNNING"
	case statusCanceling:
		return "CANCELING"
	case statusDone:
		return "DONE"
	case statusCanceled:
		return "CANCELED"
	default:
		return "UNKNOWN"
	}
}

func (t *task) statusColor() color.RGBA {
	switch t.status {
	case statusQueued:
		return color.RGBA{0x8B, 0xA4, 0xFF, 0xFF}
	case statusRunning:
		return color.RGBA{0x5F, 0xE8, 0xC1, 0xFF}
	case statusCanceling:
		return color.RGBA{0xFF, 0xD1, 0x66, 0xFF}
	case statusDone:
		return color.RGBA{0xA7, 0xF3, 0x66, 0xFF}
	case statusCanceled:
		return color.RGBA{0xFF, 0x8A, 0xA2, 0xFF}
	default:
		return color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	}
}

func drawBackground(screen *ebiten.Image, pixel *ebiten.Image, tick int) {
	screen.Fill(color.RGBA{0x0A, 0x0E, 0x18, 0xFF})
	for i := 0; i < 18; i++ {
		x := 18 + float64(i)*55
		y := 28 + math.Sin(float64(tick)/42+float64(i)*0.7)*10
		drawRect(screen, pixel, x, y, 36, 3, color.RGBA{0x24, 0x32, 0x5C, 0x9A})
	}
	drawRect(screen, pixel, 0, 0, screenWidth, 92, color.RGBA{0x10, 0x17, 0x2A, 0xCA})
}

func drawRect(screen *ebiten.Image, pixel *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorM.Scale(float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255)
	screen.DrawImage(pixel, op)
}

func drawText(screen *ebiten.Image, s string, x, y int, c color.Color) {
	text.Draw(screen, s, basicfont.Face7x13, x, y, c)
}
