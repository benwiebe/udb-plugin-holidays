package newyear

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

type testClock struct{ t time.Time }

func (*testClock) GetName() string                             { return "clock" }
func (*testClock) GetType() string                             { return CurrentTimeType }
func (c *testClock) GetData() any                              { return c.t }
func (*testClock) Init(context.Context, json.RawMessage) error { return nil }
func (*testClock) Start(context.Context) error                 { return nil }
func (*testClock) Stop() error                                 { return nil }
func (*testClock) Ready() <-chan struct{}                      { c := make(chan struct{}); close(c); return c }
func (*testClock) DataChanged() <-chan struct{}                { return nil }
func TestPhases(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		at   string
		days int
		want phase
		year int
	}{
		{"2026-01-01 23:59:59", 1, celebration, 2026}, {"2026-01-02 00:00:00", 1, regular, 2027}, {"2026-12-30 23:59:59", 1, regular, 2027}, {"2026-12-31 00:00:00", 1, eve, 2027}, {"2026-12-31 22:59:59", 1, eve, 2027}, {"2026-12-31 23:00:00", 1, finalHour, 2027}, {"2026-12-31 23:59:50", 1, finalTen, 2027}, {"2027-01-01 00:00:00", 1, celebration, 2027}, {"2027-01-03 23:59:59", 3, celebration, 2027}, {"2027-01-04 00:00:00", 3, regular, 2028}}
	for _, tc := range cases {
		at, e := time.ParseInLocation("2006-01-02 15:04:05", tc.at, loc)
		if e != nil {
			t.Fatal(e)
		}
		p, target := state(at, tc.days)
		if p != tc.want || target.Year() != tc.year {
			t.Errorf("%s: got %v %d", tc.at, p, target.Year())
		}
	}
}
func TestRenderAndValidation(t *testing.T) {
	c := &testClock{time.Date(2026, 12, 31, 23, 59, 55, 0, time.UTC)}
	dims := types.BoardDimensions{Width: 64, Height: 32}
	for _, cfg := range []string{`{"celebrationDays":0}`, `{"timezone":"invalid"}`, `{"celebrationDays":32}`} {
		if err := new(Countdown).Init(context.Background(), json.RawMessage(cfg), c, dims); err == nil {
			t.Errorf("accepted %s", cfg)
		}
	}
	b := new(Countdown)
	if err := b.Init(context.Background(), json.RawMessage(`{"timezone":"UTC"}`), c, dims); err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{c.t, c.t.Add(5 * time.Second), c.t.AddDate(0, 0, 2)} {
		c.t = at
		f, err := b.Render(context.Background(), types.RenderContext{Now: at})
		if err != nil || f.Img == nil || f.Img.Bounds().Dx() != 64 || f.Duration <= 0 {
			t.Fatalf("bad frame: %v %v", f, err)
		}
	}
}

func TestFireworksOptions(t *testing.T) {
	custom := []string{"#FF0000", "#00FF80"}
	sat, brightness := 0.0, 0.5
	got, err := makePalette("", &custom, &sat, &brightness)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range got {
		if c.R != 128 || c.G != 128 || c.B != 128 {
			t.Fatalf("unexpected desaturated colour: %v", c)
		}
	}
	for _, tc := range []struct {
		name    string
		colours *[]string
		sat     float64
	}{{"missing", nil, 1}, {"classic", &[]string{}, 1}, {"classic", &[]string{"red"}, 1}, {"gold", &custom, 1}, {"classic", nil, 1.1}} {
		if _, err := makePalette(tc.name, tc.colours, &tc.sat, nil); err == nil {
			t.Errorf("accepted invalid options: %+v", tc)
		}
	}
	for _, name := range []string{"classic", "jewel", "gold"} {
		if palette, err := makePalette(name, nil, nil, nil); err != nil || len(palette) == 0 {
			t.Errorf("palette %s: %v", name, err)
		}
	}
}

func TestPhaseAnimation(t *testing.T) {
	c := &testClock{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)}
	b := new(Countdown)
	if err := b.Init(context.Background(), nil, c, types.BoardDimensions{Width: 64, Height: 32}); err != nil {
		t.Fatal(err)
	}
	render := func(elapsed time.Duration) []byte {
		frame, err := b.Render(context.Background(), types.RenderContext{Elapsed: elapsed})
		if err != nil {
			t.Fatal(err)
		}
		return frame.Img.(*image.RGBA).Pix
	}
	if !bytes.Equal(render(0), render(time.Second)) {
		t.Fatal("year-round display should not animate fireworks")
	}
	c.t = time.Date(2026, 12, 31, 23, 59, 55, 0, time.UTC)
	if bytes.Equal(render(0), render(250*time.Millisecond)) {
		t.Fatal("final countdown sparkles should animate")
	}
}

func TestPartyScenePhases(t *testing.T) {
	clock := &testClock{}
	board := new(Countdown)
	if err := board.Init(context.Background(), json.RawMessage(`{"timezone":"UTC"}`), clock, types.BoardDimensions{Width: 64, Height: 32}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		when      time.Time
		showScene bool
	}{
		{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC), true},
		{time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), true},
		{time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), true},
		{time.Date(2026, 12, 31, 23, 59, 55, 0, time.UTC), true},
		{time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), false},
	}
	for _, tc := range cases {
		clock.t = tc.when
		frame, err := board.Render(context.Background(), types.RenderContext{})
		if err != nil {
			t.Fatal(err)
		}
		got := frame.Img.At(2, 0)
		if (got == gold) != tc.showScene {
			t.Errorf("%s: streamer pixel = %v, scene expected %v", tc.when, got, tc.showScene)
		}
	}
}

func TestBackgroundColour(t *testing.T) {
	clock := &testClock{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)}
	dims := types.BoardDimensions{Width: 64, Height: 32}
	for _, tc := range []struct {
		config string
		want   color.RGBA
	}{
		{`{}`, color.RGBA{4, 10, 34, 255}},
		{`{"backgroundColour":"#123aBc"}`, color.RGBA{0x12, 0x3a, 0xbc, 255}},
	} {
		board := new(Countdown)
		if err := board.Init(context.Background(), json.RawMessage(tc.config), clock, dims); err != nil {
			t.Fatal(err)
		}
		for _, at := range []time.Time{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 23, 59, 55, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)} {
			clock.t = at
			frame, err := board.Render(context.Background(), types.RenderContext{})
			if err != nil {
				t.Fatal(err)
			}
			if got := frame.Img.At(0, 0); got != tc.want {
				t.Errorf("%s %s: got %v, want %v", tc.config, at, got, tc.want)
			}
		}
	}
	for _, cfg := range []string{`{"backgroundColour":""}`, `{"backgroundColour":"123456"}`, `{"backgroundColour":"#zzzzzz"}`, `{"backgroundColour":17}`} {
		if err := new(Countdown).Init(context.Background(), json.RawMessage(cfg), clock, dims); err == nil {
			t.Errorf("accepted %s", cfg)
		}
	}
}

func TestSceneScalesForLargeDisplay(t *testing.T) {
	small := image.NewRGBA(image.Rect(0, 0, 64, 32))
	large := image.NewRGBA(image.Rect(0, 0, 128, 64))
	partyScene(small)
	partyScene(large)
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					if got, want := large.At(x*2+dx, y*2+dy), small.At(x, y); got != want {
						t.Fatalf("decoration at (%d,%d): got %v, want %v", x, y, got, want)
					}
				}
			}
		}
	}
}

func TestRenderDisplaySizes(t *testing.T) {
	clock := &testClock{}
	for _, dims := range []types.BoardDimensions{{Width: 32, Height: 16}, {Width: 64, Height: 32}, {Width: 128, Height: 64}} {
		b := new(Countdown)
		if err := b.Init(context.Background(), json.RawMessage(`{"timezone":"UTC"}`), clock, dims); err != nil {
			t.Fatal(err)
		}
		for _, at := range []time.Time{time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), time.Date(2026, 12, 31, 23, 59, 55, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)} {
			clock.t = at
			f, err := b.Render(context.Background(), types.RenderContext{Now: at, Elapsed: 2 * time.Second})
			if err != nil {
				t.Fatal(err)
			}
			if f.Img.Bounds() != image.Rect(0, 0, dims.Width, dims.Height) || f.Duration <= 0 {
				t.Fatalf("%v at %v: invalid frame", dims, at)
			}
		}
	}
}
