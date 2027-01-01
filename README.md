# UDB Holidays

Holiday-themed boards for [UDB (Universal Display Board)](https://github.com/benwiebe/udb-core).

See the [roadmap](ROADMAP.md) for proposed upcoming holidays and regional coverage.

## New Year countdown

The `new-year-countdown` board counts down to local midnight on January 1. It shows days during the year, hours/minutes/seconds on New Year's Eve, minutes/seconds in the final hour, and large individual numbers for the last ten seconds. At 64×32 and larger, the countdown appears in a party scene with streamers, a hat, a party blower, and confetti. Smaller displays keep the simpler text layout. The display gains edge sparkles on New Year’s Eve, and adds a pulsing digit and brighter sparkles for the last ten seconds. At midnight it switches to an animated fireworks celebration. It celebrates the arriving year for all of January 1 by default, then starts counting down to the following year.

Set `backgroundColour` to a `#RRGGBB` value to change the background across all phases; it defaults to dark navy (`#040A22`). The preview includes a background colour picker.

Fireworks can be customized with the optional `fireworks` object:

- `palette`: `classic` (default), `jewel`, or `gold`.
- `colours`: an array of 1–32 `#RRGGBB` values for a custom palette. Omit `palette` when using custom colours.
- `saturation` and `brightness`: multipliers from 0 to 1, both defaulting to 1. Saturation 0 makes the palette greyscale; brightness 0 makes fireworks black. These affect fireworks only.

For example: `"fireworks": { "colours": ["#FF6A00", "#26BFFF"], "saturation": 0.8, "brightness": 0.7 }`.

The board requires the `current-time` datasource from [UDB Temporal](https://github.com/benwiebe/udb-plugin-temporal). Set `timezone` to an IANA timezone; if omitted, the system's local timezone is used. `celebrationDays` is the number of local calendar days beginning January 1 (1–31, default 1). The minimum board size is 32×16; 64×32 or larger is recommended.

Example entries for a UDB configuration:

```json
{
  "datasources": [
    { "id": "clock", "plugin": "udb-plugin-temporal", "datasourceId": "current-time" }
  ],
  "boards": [
    { "id": "new-year", "plugin": "udb-plugin-holidays", "boardId": "new-year-countdown", "datasource": "clock", "durationSeconds": 30, "config": { "timezone": "America/Toronto", "celebrationDays": 1 } }
  ]
}
```

UDB controls when boards are shown: a playlist must include the board at midnight for the transition to be visible.

## Development and preview

This development branch targets the v1 plugin interface in the neighboring Core and plugin-library development checkouts. The library version in `go.mod` is the current published dependency, which predates that interface; use a Go workspace with the local checkouts until the coordinated v1 release. For example:

```sh
go work init . ../udb-plugin-library
make check
go run ./cmd/preview
```

Open <http://127.0.0.1:8099> for a browser preview with a 64×32 or 128×64 display selector. Choose a phase or enter a simulated UTC time, and use the fireworks controls to try a preset or custom palette; the clock advances in real time, so the final countdown preset runs through midnight into the celebration. This preview uses a simulated datasource and the actual board renderer; it does not change the system clock or the UDB configuration. Stop it with Ctrl+C. Use `-listen` to change the address.

For a UDB build, include this plugin and Temporal as blank imports, and configure the datasource and board as above. See Core's plugin authoring guide for workspace and build details. `make race` runs the tests with the race detector.
