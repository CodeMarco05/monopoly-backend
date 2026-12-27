// Package boardtest provides a small map for tests.
package boardtest

import (
	"encoding/json"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// Crossing returns a valid map with a crossing at "fork":
//
//	start -> fork -(north)-> shop  -> start
//	              -(south)-> police -> start
//
// "jail" lies between police and start.
func Crossing() board.Map {
	settings := board.DefaultSettings()
	settings.DiceCount = 1
	settings.AutoRoutes = false   // tests choose the way themselves
	settings.LoansEnabled = false // tests that need loans turn them on

	field := func(id, typ, props string) board.Field {
		return board.Field{
			ID: id, Type: typ, Name: id, Props: json.RawMessage(props),
			Shape: []board.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}},
		}
	}
	return board.Map{
		Start: "start",
		Fields: []board.Field{
			field("start", board.TypePlain, `{}`),
			field("fork", board.TypePlain, `{}`),
			field("shop", board.TypeProperty, `{"price":100,"rent":10}`),
			field("police", board.TypeGoToPrison, `{}`),
			field("jail", board.TypePrison, `{}`),
		},
		Connections: []board.Connection{
			{From: "start", To: "fork"},
			{From: "fork", To: "shop", Direction: "north"},
			{From: "fork", To: "police", Direction: "south"},
			{From: "shop", To: "start"},
			{From: "police", To: "jail"},
			{From: "jail", To: "start"},
		},
		Settings: settings,
	}
}
