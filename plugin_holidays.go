// Package udb_plugin_holidays registers the UDB Holidays plugin.
package udb_plugin_holidays

import (
	"github.com/benwiebe/udb-plugin-holidays/boards/newyear"
	udb_plugin_library "github.com/benwiebe/udb-plugin-library"
	"github.com/benwiebe/udb-plugin-library/types"
)

// UdbPluginHolidays registers holiday boards with UDB.
type UdbPluginHolidays struct{}

var _ udb_plugin_library.UdbBoardPlugin = (*UdbPluginHolidays)(nil)

func init() {
	udb_plugin_library.Register(&UdbPluginHolidays{})
}

func (u UdbPluginHolidays) GetId() string   { return "udb-plugin-holidays" }
func (u UdbPluginHolidays) GetName() string { return "UDB Holidays" }

// Configure accepts the plugin's empty top-level configuration.
func (u UdbPluginHolidays) Configure(_ types.PluginConfig) error { return nil }

// GetBoardMap returns the board factories provided by the plugin.
func (u UdbPluginHolidays) GetBoardMap() map[string]types.BoardFactory {
	return map[string]types.BoardFactory{newyear.ID: func() types.Board { return &newyear.Countdown{} }}
}
