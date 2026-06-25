package main

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	screenWidth  = 960
	screenHeight = 540
	targetTPS    = 60
)

type Config struct {
	Player PlayerConfig `toml:"player"`
	Bullet BulletConfig `toml:"bullet"`
	Enemy  EnemyConfig  `toml:"enemy"`
	World  WorldConfig  `toml:"world"`
}

type PlayerConfig struct {
	Speed  float64 `toml:"speed"`
	Radius float64 `toml:"radius"`
	Color  string  `toml:"color"`
}

type BulletConfig struct {
	Speed      float64 `toml:"speed"`
	CooldownMS int     `toml:"cooldown_ms"`
	Radius     float64 `toml:"radius"`
	Color      string  `toml:"color"`
}

type EnemyConfig struct {
	Count  int     `toml:"count"`
	Speed  float64 `toml:"speed"`
	Radius float64 `toml:"radius"`
	Color  string  `toml:"color"`
}

type WorldConfig struct {
	Background string `toml:"background"`
	GridColor  string `toml:"grid_color"`
}

type RuntimeConfig struct {
	Config
	PlayerColor color.RGBA
	BulletColor color.RGBA
	EnemyColor  color.RGBA
	BGColor     color.RGBA
	GridColor   color.RGBA
}

type configWatcher struct {
	path       string
	lastMod    time.Time
	lastSize   int64
	lastCheck  time.Time
	lastError  string
	reloadedAt time.Time
}

type Game struct {
	config  RuntimeConfig
	watcher configWatcher

	player  vec2
	bullets []bullet
	enemies []enemy
	tick    int
	hits    int
	danger  int
}

type vec2 struct {
	x float64
	y float64
}

type bullet struct {
	pos vec2
	vel vec2
	age int
}

type enemy struct {
	pos   vec2
	seed  float64
	phase float64
}

func main() {
	configPath := findConfigPath()
	cfg, err := loadRuntimeConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	info, err := os.Stat(configPath)
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		config: cfg,
		watcher: configWatcher{
			path:       configPath,
			lastMod:    info.ModTime(),
			lastSize:   info.Size(),
			reloadedAt: time.Now(),
		},
		player: vec2{x: screenWidth / 2, y: screenHeight / 2},
	}
	game.syncEnemies(cfg.Enemy.Count)

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ebitengine TOML hot reload sandbox")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

func findConfigPath() string {
	candidates := []string{
		filepath.Join("sanbox", "toml-hot-reload", "game.toml"),
		"game.toml",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return candidates[0]
}

func defaultConfig() Config {
	return Config{
		Player: PlayerConfig{
			Speed:  240,
			Radius: 18,
			Color:  "#62D2FF",
		},
		Bullet: BulletConfig{
			Speed:      520,
			CooldownMS: 180,
			Radius:     5,
			Color:      "#FFD166",
		},
		Enemy: EnemyConfig{
			Count:  12,
			Speed:  82,
			Radius: 14,
			Color:  "#FF6B8A",
		},
		World: WorldConfig{
			Background: "#0B1020",
			GridColor:  "#22304D",
		},
	}
}

func loadRuntimeConfig(path string) (RuntimeConfig, error) {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return RuntimeConfig{}, fmt.Errorf("read %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return RuntimeConfig{}, fmt.Errorf("parse TOML: %w", err)
	}
	return validateConfig(cfg)
}

func validateConfig(cfg Config) (RuntimeConfig, error) {
	var problems []string
	checkRange := func(name string, value, minValue, maxValue float64) {
		if value < minValue || value > maxValue {
			problems = append(problems, fmt.Sprintf("%s must be %.0f..%.0f", name, minValue, maxValue))
		}
	}
	checkIntRange := func(name string, value, minValue, maxValue int) {
		if value < minValue || value > maxValue {
			problems = append(problems, fmt.Sprintf("%s must be %d..%d", name, minValue, maxValue))
		}
	}

	checkRange("player.speed", cfg.Player.Speed, 20, 600)
	checkRange("player.radius", cfg.Player.Radius, 6, 48)
	checkRange("bullet.speed", cfg.Bullet.Speed, 40, 1000)
	checkIntRange("bullet.cooldown_ms", cfg.Bullet.CooldownMS, 30, 2000)
	checkRange("bullet.radius", cfg.Bullet.Radius, 2, 18)
	checkIntRange("enemy.count", cfg.Enemy.Count, 0, 80)
	checkRange("enemy.speed", cfg.Enemy.Speed, 0, 300)
	checkRange("enemy.radius", cfg.Enemy.Radius, 4, 40)

	playerColor, err := parseHexColor(cfg.Player.Color)
	if err != nil {
		problems = append(problems, "player.color "+err.Error())
	}
	bulletColor, err := parseHexColor(cfg.Bullet.Color)
	if err != nil {
		problems = append(problems, "bullet.color "+err.Error())
	}
	enemyColor, err := parseHexColor(cfg.Enemy.Color)
	if err != nil {
		problems = append(problems, "enemy.color "+err.Error())
	}
	bgColor, err := parseHexColor(cfg.World.Background)
	if err != nil {
		problems = append(problems, "world.background "+err.Error())
	}
	gridColor, err := parseHexColor(cfg.World.GridColor)
	if err != nil {
		problems = append(problems, "world.grid_color "+err.Error())
	}

	if len(problems) > 0 {
		return RuntimeConfig{}, errors.New(strings.Join(problems, "; "))
	}

	return RuntimeConfig{
		Config:      cfg,
		PlayerColor: playerColor,
		BulletColor: bulletColor,
		EnemyColor:  enemyColor,
		BGColor:     bgColor,
		GridColor:   gridColor,
	}, nil
}

func parseHexColor(s string) (color.RGBA, error) {
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{}, fmt.Errorf("must be #RRGGBB")
	}
	r, err := strconv.ParseUint(s[1:3], 16, 8)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("has invalid red channel")
	}
	g, err := strconv.ParseUint(s[3:5], 16, 8)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("has invalid green channel")
	}
	b, err := strconv.ParseUint(s[5:7], 16, 8)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("has invalid blue channel")
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 0xFF}, nil
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}

	g.tick++
	g.reloadConfigIfChanged()
	g.updatePlayer()
	g.updateEnemies()
	g.updateBullets()
	g.autoFire()
	return nil
}

func (g *Game) reloadConfigIfChanged() {
	now := time.Now()
	if now.Sub(g.watcher.lastCheck) < 150*time.Millisecond {
		return
	}
	g.watcher.lastCheck = now

	info, err := os.Stat(g.watcher.path)
	if err != nil {
		g.watcher.lastError = err.Error()
		return
	}
	if info.ModTime().Equal(g.watcher.lastMod) && info.Size() == g.watcher.lastSize {
		return
	}

	cfg, err := loadRuntimeConfig(g.watcher.path)
	if err != nil {
		g.watcher.lastMod = info.ModTime()
		g.watcher.lastSize = info.Size()
		g.watcher.lastError = err.Error()
		return
	}

	g.config = cfg
	g.watcher.lastMod = info.ModTime()
	g.watcher.lastSize = info.Size()
	g.watcher.lastError = ""
	g.watcher.reloadedAt = now
	g.syncEnemies(cfg.Enemy.Count)
	g.clampPlayer()
}

func (g *Game) updatePlayer() {
	dir := vec2{}
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		dir.x--
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		dir.x++
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		dir.y--
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		dir.y++
	}
	dir = normalize(dir)
	g.player.x += dir.x * g.config.Player.Speed / targetTPS
	g.player.y += dir.y * g.config.Player.Speed / targetTPS
	g.clampPlayer()
}

func (g *Game) updateEnemies() {
	for i := range g.enemies {
		e := &g.enemies[i]
		toPlayer := normalize(vec2{x: g.player.x - e.pos.x, y: g.player.y - e.pos.y})
		wobble := vec2{
			x: math.Cos(float64(g.tick)/38 + e.phase),
			y: math.Sin(float64(g.tick)/41 + e.phase),
		}
		e.pos.x += (toPlayer.x*0.86 + wobble.x*0.14) * g.config.Enemy.Speed / targetTPS
		e.pos.y += (toPlayer.y*0.86 + wobble.y*0.14) * g.config.Enemy.Speed / targetTPS

		if distance(e.pos, g.player) < g.config.Enemy.Radius+g.config.Player.Radius {
			g.danger++
			g.respawnEnemy(i)
		}
	}
}

func (g *Game) updateBullets() {
	next := g.bullets[:0]
	for _, b := range g.bullets {
		b.pos.x += b.vel.x
		b.pos.y += b.vel.y
		b.age++

		hit := false
		for i := range g.enemies {
			if distance(b.pos, g.enemies[i].pos) < g.config.Bullet.Radius+g.config.Enemy.Radius {
				g.hits++
				g.respawnEnemy(i)
				hit = true
				break
			}
		}

		if hit || b.age > 180 || b.pos.x < -40 || b.pos.x > screenWidth+40 || b.pos.y < -40 || b.pos.y > screenHeight+40 {
			continue
		}
		next = append(next, b)
	}
	g.bullets = next
}

func (g *Game) autoFire() {
	if g.config.Enemy.Count == 0 || len(g.enemies) == 0 {
		return
	}
	cooldownFrames := int(math.Round(float64(g.config.Bullet.CooldownMS) * targetTPS / 1000))
	if cooldownFrames < 1 {
		cooldownFrames = 1
	}
	if g.tick%cooldownFrames != 0 {
		return
	}

	target := g.nearestEnemy()
	if target == nil {
		return
	}
	dir := normalize(vec2{x: target.pos.x - g.player.x, y: target.pos.y - g.player.y})
	g.bullets = append(g.bullets, bullet{
		pos: g.player,
		vel: vec2{
			x: dir.x * g.config.Bullet.Speed / targetTPS,
			y: dir.y * g.config.Bullet.Speed / targetTPS,
		},
	})
}

func (g *Game) nearestEnemy() *enemy {
	if len(g.enemies) == 0 {
		return nil
	}
	nearest := &g.enemies[0]
	best := distance(g.player, nearest.pos)
	for i := 1; i < len(g.enemies); i++ {
		d := distance(g.player, g.enemies[i].pos)
		if d < best {
			best = d
			nearest = &g.enemies[i]
		}
	}
	return nearest
}

func (g *Game) syncEnemies(count int) {
	for len(g.enemies) < count {
		idx := len(g.enemies)
		g.enemies = append(g.enemies, enemy{
			seed:  float64(idx)*0.61803398875 + 0.17,
			phase: float64(idx) * 1.37,
		})
		g.respawnEnemy(idx)
	}
	if len(g.enemies) > count {
		g.enemies = g.enemies[:count]
	}
}

func (g *Game) respawnEnemy(index int) {
	if index < 0 || index >= len(g.enemies) {
		return
	}
	angle := math.Mod(g.enemies[index].seed*math.Pi*2+float64(g.tick)*0.017, math.Pi*2)
	margin := 36.0
	cx := screenWidth / 2.0
	cy := screenHeight / 2.0
	rx := screenWidth/2.0 + margin
	ry := screenHeight/2.0 + margin
	pos := vec2{
		x: cx + math.Cos(angle)*rx,
		y: cy + math.Sin(angle)*ry,
	}
	pos.x = clamp(pos.x, margin, screenWidth-margin)
	pos.y = clamp(pos.y, margin, screenHeight-margin)

	if math.Abs(pos.x-g.player.x) < 120 && math.Abs(pos.y-g.player.y) < 120 {
		pos.x = screenWidth - pos.x
		pos.y = screenHeight - pos.y
	}
	g.enemies[index].pos = pos
	g.enemies[index].seed += 0.271
}

func (g *Game) clampPlayer() {
	r := g.config.Player.Radius
	g.player.x = clamp(g.player.x, r, screenWidth-r)
	g.player.y = clamp(g.player.y, r, screenHeight-r)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(g.config.BGColor)
	g.drawGrid(screen)
	g.drawArena(screen)
	g.drawHUD(screen)
}

func (g *Game) drawGrid(screen *ebiten.Image) {
	cell := 40.0
	offset := math.Mod(float64(g.tick)*0.25, cell)
	for x := -cell + offset; x < screenWidth; x += cell {
		drawRect(screen, x, 0, 1, screenHeight, withAlpha(g.config.GridColor, 0x8A))
	}
	for y := -cell + offset; y < screenHeight; y += cell {
		drawRect(screen, 0, y, screenWidth, 1, withAlpha(g.config.GridColor, 0x8A))
	}
}

func (g *Game) drawArena(screen *ebiten.Image) {
	for _, b := range g.bullets {
		vector.DrawFilledCircle(screen, float32(b.pos.x), float32(b.pos.y), float32(g.config.Bullet.Radius), g.config.BulletColor, false)
	}
	for _, e := range g.enemies {
		vector.DrawFilledCircle(screen, float32(e.pos.x), float32(e.pos.y), float32(g.config.Enemy.Radius), g.config.EnemyColor, false)
		vector.StrokeCircle(screen, float32(e.pos.x), float32(e.pos.y), float32(g.config.Enemy.Radius+4), 1, withAlpha(g.config.EnemyColor, 0x68), false)
	}
	vector.DrawFilledCircle(screen, float32(g.player.x), float32(g.player.y), float32(g.config.Player.Radius), g.config.PlayerColor, false)
	vector.StrokeCircle(screen, float32(g.player.x), float32(g.player.y), float32(g.config.Player.Radius+6), 2, withAlpha(g.config.PlayerColor, 0x78), false)
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	panel := color.RGBA{0x10, 0x16, 0x27, 0xE8}
	drawRect(screen, 24, 22, 912, 82, panel)
	drawText(screen, "TOML Hot Reload Arena", 42, 48, color.RGBA{0xF2, 0xF6, 0xFF, 0xFF})
	drawText(screen, fmt.Sprintf("WASD / Arrow: move   Esc/Q: quit   config: %s", g.watcher.path), 42, 72, color.RGBA{0xB8, 0xC4, 0xDD, 0xFF})

	status := fmt.Sprintf("player %.0fpx/s  bullet %.0fpx/s every %dms  enemies %d at %.0fpx/s  hits %d  danger %d",
		g.config.Player.Speed,
		g.config.Bullet.Speed,
		g.config.Bullet.CooldownMS,
		g.config.Enemy.Count,
		g.config.Enemy.Speed,
		g.hits,
		g.danger,
	)
	drawText(screen, status, 42, 94, color.RGBA{0xD8, 0xE0, 0xF2, 0xFF})

	drawRect(screen, 24, 452, 912, 60, panel)
	if g.watcher.lastError != "" {
		drawText(screen, "TOML error: "+shorten(g.watcher.lastError, 118), 42, 482, color.RGBA{0xFF, 0xA0, 0xA8, 0xFF})
		drawText(screen, "The previous valid config is still running.", 42, 502, color.RGBA{0xD8, 0xB6, 0xBD, 0xFF})
		return
	}
	drawText(screen, "Edit game.toml while this window is running; valid changes apply on the next frames.", 42, 482, color.RGBA{0xB8, 0xC4, 0xDD, 0xFF})
	drawText(screen, "Last valid reload: "+g.watcher.reloadedAt.Format("15:04:05"), 42, 502, g.config.PlayerColor)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func normalize(v vec2) vec2 {
	length := math.Hypot(v.x, v.y)
	if length == 0 {
		return vec2{}
	}
	return vec2{x: v.x / length, y: v.y / length}
}

func distance(a, b vec2) float64 {
	return math.Hypot(a.x-b.x, a.y-b.y)
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

func shorten(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func drawRect(screen *ebiten.Image, x, y, w, h float64, c color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), c, false)
}

func drawText(screen *ebiten.Image, s string, x, y int, c color.Color) {
	text.Draw(screen, s, basicfont.Face7x13, x, y, c)
}
