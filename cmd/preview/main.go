// Command preview serves a browser preview of the New Year board with a simulated clock.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"time"

	"github.com/benwiebe/udb-plugin-holidays/boards/newyear"
	"github.com/benwiebe/udb-plugin-library/types"
)

type clock struct{ now time.Time }

func (*clock) GetName() string                             { return "Preview clock" }
func (*clock) GetType() string                             { return newyear.CurrentTimeType }
func (c *clock) GetData() any                              { return c.now }
func (*clock) Init(context.Context, json.RawMessage) error { return nil }
func (*clock) Start(context.Context) error                 { return nil }
func (*clock) Stop() error                                 { return nil }
func (*clock) Ready() <-chan struct{}                      { c := make(chan struct{}); close(c); return c }
func (*clock) DataChanged() <-chan struct{}                { return nil }
func main() {
	addr := flag.String("listen", "127.0.0.1:8099", "HTTP listen address")
	flag.Parse()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	http.HandleFunc("/frame", frameHandler)
	log.Printf("Preview: http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func frameHandler(w http.ResponseWriter, r *http.Request) {
	t, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("time"))
	if err != nil {
		http.Error(w, "invalid time", 400)
		return
	}
	elapsed, err := time.ParseDuration(r.URL.Query().Get("elapsed"))
	if err != nil || elapsed < 0 {
		http.Error(w, "invalid elapsed", 400)
		return
	}
	source := &clock{t}
	board := &newyear.Countdown{}
	config := r.URL.Query().Get("config")
	if config == "" {
		config = `{}`
	}
	dimensions := types.BoardDimensions{Width: 64, Height: 32}
	switch r.URL.Query().Get("size") {
	case "", "64x32":
	case "128x64":
		dimensions = types.BoardDimensions{Width: 128, Height: 64}
	default:
		http.Error(w, "invalid display size", 400)
		return
	}
	if err = board.Init(r.Context(), json.RawMessage(config), source, dimensions); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	frame, err := board.Render(r.Context(), types.RenderContext{Now: t, Elapsed: elapsed})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_ = png.Encode(w, frame.Img)
}

const page = `<!doctype html><html><head><meta charset="utf-8"><title>New Year board preview</title><style>body{font:16px system-ui;background:#222;color:#eee;max-width:700px;margin:2rem auto}img{width:640px;height:320px;image-rendering:pixelated;background:black;max-width:100%;object-fit:contain}button,input{font:inherit;margin:4px}</style></head><body><h1>New Year board preview</h1><p>Simulated UTC time, advancing at normal speed. Select a phase or enter a date and time.</p><div id="buttons"></div><input id="time" type="datetime-local" step="1"><button id="go">Start</button><p><label>Display size <select id="size"><option value="64x32">64×32</option><option value="128x64">128×64</option></select></label></p><p><label>Background <input id="background" type="color" value="#040a22"></label></p><p>Fireworks: <select id="palette"><option>classic</option><option>jewel</option><option>gold</option><option>custom</option></select> <label>Colours <input id="colours" value="#FFAA32, #40BFFF, #FF478F" size="27"></label></p><p><label>Saturation <input id="saturation" type="number" min="0" max="1" step="0.1" value="1"></label> <label>Brightness <input id="brightness" type="number" min="0" max="1" step="0.1" value="1"></label></p><p id="error" role="status"></p><p id="label"></p><img id="screen" alt="Board preview"><script>
const year=new Date().getUTCFullYear(); const presets=[['Year-round',year+'-06-15T12:00:00'],['New Year’s Eve',year+'-12-31T12:34:00'],['Final hour',year+'-12-31T23:45:00'],['Final countdown',year+'-12-31T23:59:48'],['Celebration',(year+1)+'-01-01T00:00:00']]; let base=0,started=0, busy=false;
function start(v){let t=Date.parse(v+'Z'); if(!Number.isFinite(t))return; base=t; started=Date.now(); document.getElementById('time').value=v; update()}
for(const [name,v] of presets){let b=document.createElement('button');b.textContent=name;b.onclick=()=>start(v);document.getElementById('buttons').appendChild(b)}
document.getElementById('go').onclick=()=>start(document.getElementById('time').value);
async function update(){if(busy)return; busy=true;let elapsed=Date.now()-started;let t=new Date(base+elapsed).toISOString();document.getElementById('label').textContent=t;try{let palette=document.getElementById('palette').value;let fireworks={saturation:Number(document.getElementById('saturation').value),brightness:Number(document.getElementById('brightness').value)};if(palette==='custom'){fireworks.colours=document.getElementById('colours').value.split(',').map(s=>s.trim())}else{fireworks.palette=palette}let config=JSON.stringify({timezone:'UTC',backgroundColour:document.getElementById('background').value,fireworks});let r=await fetch('/frame?time='+encodeURIComponent(t)+'&elapsed='+elapsed+'ms&size='+encodeURIComponent(document.getElementById('size').value)+'&config='+encodeURIComponent(config));document.getElementById('error').textContent=r.ok?'':await r.text();if(r.ok){let blob=await r.blob();let img=document.getElementById('screen');let old=img.src;img.src=URL.createObjectURL(blob);if(old.startsWith('blob:'))URL.revokeObjectURL(old)}}finally{busy=false}}
start(presets[3][1]);setInterval(update,100);
</script></body></html>`
