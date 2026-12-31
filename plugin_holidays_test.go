package udb_plugin_holidays

import (
	"testing"

	udb_plugin_library "github.com/benwiebe/udb-plugin-library"
)

func TestRegistration(t *testing.T) {
	for _, plugin := range udb_plugin_library.Registered() {
		if plugin.GetId() == "udb-plugin-holidays" {
			if plugin.GetName() != "UDB Holidays" {
				t.Fatalf("unexpected plugin name: %q", plugin.GetName())
			}
			boards, ok := plugin.(udb_plugin_library.UdbBoardPlugin)
			if !ok || boards.GetBoardMap()["new-year-countdown"] == nil {
				t.Fatal("expected the new year countdown board")
			}
			if err := plugin.Configure(nil); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("holiday plugin was not registered")
}
