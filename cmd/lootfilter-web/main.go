//go:build js && wasm

// Command lootfilter-web runs the filter maker inside a web page.
package main

import (
	"syscall/js"

	snapshots "github.com/Sebdevar/poe2-loot-filter/data"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/maker"
)

func main() {
	data, err := gamedata.Load(snapshots.Files)
	if err != nil {
		panic(err)
	}
	m := maker.New(data)
	js.Global().Set("lootfilterCall", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return m.Call(args[0].String(), args[1].String())
	}))
	select {} // keep answering
}
