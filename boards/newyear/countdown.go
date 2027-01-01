// Package newyear provides New Year's boards.
package newyear

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/benwiebe/udb-plugin-library/fonts"
	"github.com/benwiebe/udb-plugin-library/render"
	"github.com/benwiebe/udb-plugin-library/types"
	"golang.org/x/image/font"
)

const ID = "new-year-countdown"

// CurrentTimeType is the contract exposed by Temporal's current-time datasource.
const CurrentTimeType = "benwiebe/udb-plugin-temporal/current-time"

type Countdown struct {
	source           types.Datasource
	dimensions       types.BoardDimensions
	location         *time.Location
	celebrationDays  int
	fireworksPalette []color.RGBA
	backgroundColour color.RGBA
}

var _ types.DynamicBoard = (*Countdown)(nil)

func (*Countdown) GetName() string           { return "New Year Countdown" }
func (*Countdown) GetDatasourceType() string { return CurrentTimeType }
func (*Countdown) Sizing() types.BoardSizing { return types.BoardSizing{} }

func (b *Countdown) Init(_ context.Context, raw json.RawMessage, source types.Datasource, dimensions types.BoardDimensions) error {
	if source == nil || source.GetType() != CurrentTimeType {
		return fmt.Errorf("new-year-countdown: expected a current-time datasource")
	}
	if dimensions.Width < 32 || dimensions.Height < 16 {
		return fmt.Errorf("new-year-countdown: minimum dimensions are 32x16")
	}
	cfg := struct {
		Timezone         string  `json:"timezone"`
		BackgroundColour *string `json:"backgroundColour"`
		CelebrationDays  *int    `json:"celebrationDays"`
		Fireworks        struct {
			Palette    string    `json:"palette"`
			Colours    *[]string `json:"colours"`
			Saturation *float64  `json:"saturation"`
			Brightness *float64  `json:"brightness"`
		} `json:"fireworks"`
	}{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return fmt.Errorf("new-year-countdown: %w", err)
		}
	}
	loc := time.Local
	if cfg.Timezone != "" {
		var err error
		loc, err = time.LoadLocation(cfg.Timezone)
		if err != nil {
			return fmt.Errorf("new-year-countdown: timezone: %w", err)
		}
	}
	days := 1
	if cfg.CelebrationDays != nil {
		days = *cfg.CelebrationDays
	}
	if days < 1 || days > 31 {
		return fmt.Errorf("new-year-countdown: celebrationDays must be between 1 and 31")
	}
	if _, ok := source.GetData().(time.Time); !ok {
		return fmt.Errorf("new-year-countdown: current-time datasource must provide time.Time")
	}
	palette, err := makePalette(cfg.Fireworks.Palette, cfg.Fireworks.Colours, cfg.Fireworks.Saturation, cfg.Fireworks.Brightness)
	if err != nil {
		return fmt.Errorf("new-year-countdown: fireworks: %w", err)
	}
	background := partyBackground
	if cfg.BackgroundColour != nil {
		background, err = parseColour(*cfg.BackgroundColour)
		if err != nil {
			return fmt.Errorf("new-year-countdown: backgroundColour: %w", err)
		}
	}
	b.source, b.dimensions, b.location, b.celebrationDays, b.fireworksPalette, b.backgroundColour = source, dimensions, loc, days, palette, background
	return nil
}

type phase int

const (
	regular phase = iota
	eve
	finalHour
	finalTen
	celebration
)

func state(now time.Time, days int) (phase, time.Time) {
	year := now.Year()
	loc := now.Location()
	start := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
	if now.Before(start.AddDate(0, 0, days)) {
		return celebration, start
	}
	target := time.Date(year+1, 1, 1, 0, 0, 0, 0, loc)
	left := target.Sub(now)
	if left <= 10*time.Second {
		return finalTen, target
	}
	if left <= time.Hour {
		return finalHour, target
	}
	if now.Month() == time.December && now.Day() == 31 {
		return eve, target
	}
	return regular, target
}

var gold = color.RGBA{255, 195, 45, 255}
var white = color.RGBA{255, 255, 255, 255}
var partyBackground = color.RGBA{4, 10, 34, 255}
var coral = color.RGBA{255, 100, 83, 255}
var teal = color.RGBA{26, 189, 188, 255}

func (b *Countdown) Render(_ context.Context, timing types.RenderContext) (types.AnimationFrame, error) {
	now, ok := b.source.GetData().(time.Time)
	if !ok {
		return types.AnimationFrame{}, fmt.Errorf("new-year-countdown: invalid current-time data")
	}
	now = now.In(b.location)
	p, target := state(now, b.celebrationDays)
	img := image.NewRGBA(image.Rect(0, 0, b.dimensions.Width, b.dimensions.Height))
	draw.Draw(img, img.Bounds(), image.NewUniform(b.backgroundColour), image.Point{}, draw.Src)
	w, h := b.dimensions.Width, b.dimensions.Height
	// Leave room for text on compact displays; larger displays get the full party scene.
	fullScene := w >= 64 && h >= 32
	if fullScene && p != celebration {
		partyScene(img)
	}
	// Time-based particles make animation independent of render frequency and visits.
	if p == celebration {
		fireworks(img, timing.Elapsed, b.fireworksPalette)
	} else if p != regular {
		sparkles(img, timing.Elapsed, p)
	}
	switch p {
	case celebration:
		line(img, "HAPPY", image.Rect(1, 0, w-1, h/3), gold, fonts.PixelFontDotMatrix)
		greeting := "NEW YEAR!"
		if w < 40 {
			greeting = "NEW YEAR"
		}
		greetingStyle := fonts.PixelFontCondensed
		if w >= 128 && h >= 64 {
			greetingStyle = fonts.PixelFontDotMatrix
		}
		line(img, greeting, image.Rect(1, h/3, w-1, 2*h/3), white, greetingStyle)
		line(img, fmt.Sprint(target.Year()), image.Rect(1, 2*h/3, w-1, h), gold, fonts.PixelFontDotMatrix)
	case finalTen:
		seconds := int(math.Ceil(target.Sub(now).Seconds()))
		// Pulse in the first half of each second, independent of visit start.
		digitColour := gold
		if now.Nanosecond() < 350_000_000 {
			digitColour = white
		}
		line(img, fmt.Sprint(seconds), img.Bounds(), digitColour, fonts.PixelFontScoreboard)
	default:
		title := fmt.Sprintf("NEW YEAR %d", target.Year())
		if w < 52 || fullScene {
			title = fmt.Sprint(target.Year())
		}
		left := target.Sub(now)
		var value string
		switch p {
		case regular:
			value = fmt.Sprintf("%d DAYS", int(time.Date(target.Year(), target.Month(), target.Day(), 0, 0, 0, 0, time.UTC).Sub(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)).Hours()/24))
		case eve:
			s := int(math.Ceil(left.Seconds()))
			value = fmt.Sprintf("%02d:%02d:%02d", s/3600, (s/60)%60, s%60)
		case finalHour:
			s := int(math.Ceil(left.Seconds()))
			value = fmt.Sprintf("%02d:%02d", s/60, s%60)
		}
		if fullScene {
			scale := sceneScale(w, h)
			line(img, title, image.Rect(9*scale, 1, w-9*scale, h/2-1), gold, fonts.PixelFontDotMatrix)
			line(img, value, image.Rect(8*scale, h/2-1, w-8*scale, h-8*scale), white, fonts.PixelFontCondensed)
		} else {
			line(img, title, image.Rect(1, 1, w-1, h/3), gold, fonts.PixelFontCondensed)
			line(img, value, image.Rect(1, h/3, w-1, h-1), white, fonts.PixelFontAuto)
		}
	}
	delay := 250 * time.Millisecond
	if p == regular {
		delay = time.Second
	}
	return types.AnimationFrame{Img: img, Duration: delay}, nil
}
func line(img *image.RGBA, text string, rect image.Rectangle, c color.Color, style fonts.PixelFontStyle) {
	face := fonts.GetUdbFonts().FitPixelFace(text, rect.Dx(), rect.Dy(), style)
	if font.MeasureString(face, text).Ceil() > rect.Dx() {
		face = fonts.BitmapFace(fonts.PixelFaceOptions{Style: fonts.PixelFontCondensed, Scale: 1, LetterSpacing: 0})
	}
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face}
	d.Dot = render.LineOrigin(rect, font.MeasureString(face, text), face.Metrics(), render.AlignCenter, render.AlignMiddle)
	d.DrawString(text)
}

// sceneScale scales the scene in whole pixels for larger displays.
func sceneScale(w, h int) int { return max(1, min(w/64, h/32)) }

// scenePixel draws one pixel in the scene's logical coordinate system.
func scenePixel(img *image.RGBA, scale, x, y int, c color.Color) {
	rect := image.Rect(x*scale, y*scale, (x+1)*scale, (y+1)*scale)
	draw.Draw(img, rect, image.NewUniform(c), image.Point{}, draw.Src)
}

// partyScene uses small geometric decorations around a clear central text area.
func partyScene(img *image.RGBA) {
	scale := sceneScale(img.Bounds().Dx(), img.Bounds().Dy())
	w, h := img.Bounds().Dx()/scale, img.Bounds().Dy()/scale
	for _, p := range [][2]int{{2, 0}, {2, 1}, {3, 2}, {4, 3}, {4, 4}, {3, 5}, {2, 6}, {2, 7}, {3, 8}} {
		scenePixel(img, scale, p[0], p[1], gold)
		scenePixel(img, scale, w-1-p[0], p[1], gold)
	}
	// Striped party hat in the lower left, with a gold pom-pom.
	for y := 0; y < 7; y++ {
		for x := 0; x <= y; x++ {
			c := coral
			if (x+y)%4 < 2 {
				c = teal
			}
			scenePixel(img, scale, 2+x, h-7+y, c)
		}
	}
	scenePixel(img, scale, 2, h-8, gold)
	scenePixel(img, scale, 3, h-8, gold)
	// Party blower in the lower right.
	for x := w - 11; x <= w-4; x++ {
		c := white
		if (x-(w-11))%3 == 0 {
			c = teal
		}
		scenePixel(img, scale, x, h-3, c)
		scenePixel(img, scale, x, h-2, c)
	}
	for _, p := range [][2]int{{-4, -4}, {-3, -5}, {-2, -5}, {-1, -4}, {-1, -3}, {-2, -2}, {-3, -2}, {-3, -3}} {
		scenePixel(img, scale, w+p[0], h+p[1], coral)
	}
	for i, p := range [][2]int{{13, -6}, {21, -3}, {29, -6}, {37, -2}, {44, -5}, {50, -1}} {
		x := p[0] * w / 64
		c := gold
		if i%3 == 1 {
			c = coral
		}
		if i%3 == 2 {
			c = teal
		}
		scenePixel(img, scale, x, h+p[1], c)
	}
}

func fireworks(img *image.RGBA, elapsed time.Duration, palette []color.RGBA) {
	scale := sceneScale(img.Bounds().Dx(), img.Bounds().Dy())
	w, h := img.Bounds().Dx()/scale, img.Bounds().Dy()/scale
	n := 4
	for i := 0; i < n; i++ {
		tick := int(elapsed/(100*time.Millisecond)) + i*13
		cycle := tick / 30
		step := tick % 30
		x := 2 + (cycle*17+i*23)%(max(1, w-4))
		y := 2 + (cycle*7+i*11)%(max(1, h/2))
		c := palette[(cycle+i)%len(palette)]
		if step < 10 {
			launchY := h - 1 - step*(h-1-y)/10
			if scale > 1 && step > 0 {
				trail := color.RGBA{c.R / 3, c.G / 3, c.B / 3, 255}
				scenePixel(img, scale, x, min(h-1, launchY+1), trail)
				scenePixel(img, scale, x, min(h-1, launchY+2), trail)
			}
			scenePixel(img, scale, x, launchY, c)
			continue
		}
		radius := (step-10)/3 + 1
		if step > 23 {
			continue
		}
		for k := 0; k < 8; k++ {
			a := float64(k) * math.Pi / 4
			scenePixel(img, scale, x+int(math.Round(math.Cos(a)*float64(radius))), y+int(math.Round(math.Sin(a)*float64(radius))), c)
		}
	}
}

// sparkles stay near the edges, leaving the countdown clear.
func sparkles(img *image.RGBA, elapsed time.Duration, p phase) {
	scale := sceneScale(img.Bounds().Dx(), img.Bounds().Dy())
	w, h := img.Bounds().Dx()/scale, img.Bounds().Dy()/scale
	tick := int(elapsed / (250 * time.Millisecond))
	count := 2
	if p == finalHour {
		count = 4
	}
	if p == finalTen {
		count = 6
	}
	for i := 0; i < count; i++ {
		cycle := (tick + i*3) / 4
		x := 1 + (cycle*7+i*11)%max(1, w/5)
		if i%2 == 1 {
			x = w - 1 - x
		}
		y := 2 + (cycle*5+i*7)%max(1, h-4)
		c := gold
		if (tick+i)%4 < 2 {
			c = white
		}
		scenePixel(img, scale, x, y, c)
		if p == finalTen && (tick+i)%4 < 2 {
			scenePixel(img, scale, x-1, y, c)
			scenePixel(img, scale, x+1, y, c)
			scenePixel(img, scale, x, y-1, c)
			scenePixel(img, scale, x, y+1, c)
		}
	}
}

func makePalette(name string, custom *[]string, saturation, brightness *float64) ([]color.RGBA, error) {
	palettes := map[string][]string{
		"classic": {"#FFAA32", "#FFE35A", "#40BFFF", "#FF478F"},
		"jewel":   {"#E83A75", "#9C56FF", "#26C9E8", "#32DD88"},
		"gold":    {"#FFD34E", "#FF9C32", "#FFF2AD", "#F5BF73"},
	}
	if name == "" {
		name = "classic"
	}
	values, ok := palettes[name]
	if !ok {
		return nil, fmt.Errorf("unknown palette %q", name)
	}
	if custom != nil {
		if name != "classic" {
			return nil, fmt.Errorf("choose either a palette or custom colours")
		}
		values = *custom
		if len(values) == 0 || len(values) > 32 {
			return nil, fmt.Errorf("colours must contain between 1 and 32 hex colours")
		}
	}
	sat, bright := 1.0, 1.0
	if saturation != nil {
		sat = *saturation
	}
	if brightness != nil {
		bright = *brightness
	}
	if sat < 0 || sat > 1 || bright < 0 || bright > 1 {
		return nil, fmt.Errorf("saturation and brightness must be between 0 and 1")
	}
	out := make([]color.RGBA, 0, len(values))
	for _, value := range values {
		colour, err := parseColour(value)
		if err != nil {
			return nil, err
		}
		r, g, b := float64(colour.R), float64(colour.G), float64(colour.B)
		// Reduce HSV saturation by moving each channel towards the maximum, then scale value.
		high := math.Max(r, math.Max(g, b))
		out = append(out, color.RGBA{uint8(math.Round((high + (r-high)*sat) * bright)), uint8(math.Round((high + (g-high)*sat) * bright)), uint8(math.Round((high + (b-high)*sat) * bright)), 255})
	}
	return out, nil
}

func parseColour(value string) (color.RGBA, error) {
	if len(value) != 7 || !strings.HasPrefix(value, "#") {
		return color.RGBA{}, fmt.Errorf("invalid colour %q: expected #RRGGBB", value)
	}
	rgb, err := strconv.ParseUint(value[1:], 16, 24)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid colour %q: expected #RRGGBB", value)
	}
	return color.RGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}, nil
}
