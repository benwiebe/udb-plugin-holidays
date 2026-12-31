# UDB Holidays

A holiday-themed plugin for [UDB (Universal Display Board)](https://github.com/benwiebe/udb-core). It is intended to provide fun holiday boards, including countdowns and decorative scenes.

This repository is a scaffold: no boards or datasources are available yet. Future countdown boards may use the `current-time` datasource from [UDB Temporal](https://github.com/benwiebe/udb-plugin-temporal); decorative boards may not need a datasource.

## Development

The plugin registers itself as `udb-plugin-holidays` when imported into a UDB build. It depends on the shared [plugin library](https://github.com/benwiebe/udb-plugin-library), not UDB Core. Follow Core's plugin authoring guide when adding boards. For coordinated development against local checkouts, use a Go workspace containing this repository and the plugin library.

Run `make check` to build, test, and vet the plugin. `make race` runs the tests with the race detector.
