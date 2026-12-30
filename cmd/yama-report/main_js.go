// Command yama-report runs the local dashboard reader in WebAssembly.
package main

import (
	"errors"
	"strconv"
	"syscall/js"

	"github.com/bazaruzero/yama/internal/web/server"
)

func main() {
	window := js.Global()
	data := window.Get("yamaReportData")
	raw := make([]byte, data.Get("length").Int())
	js.CopyBytesToGo(raw, data)
	window.Delete("yamaReportData")
	reader, err := server.OpenReportBlocks(raw, func(id int) ([]byte, error) {
		block := window.Call("yamaReportBlock", id)
		if !block.Truthy() {
			return nil, errors.New("unavailable report block")
		}
		data := make([]byte, block.Get("length").Int())
		js.CopyBytesToGo(data, block)
		return data, nil
	})
	if err != nil {
		return
	}
	state := window.Get("JSON").Call("parse", reader.State())
	compare := state.Get("compare").Truthy()
	window.Set("yamaReportPanel", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 4 {
			return nil
		}
		name, from, to, query := args[0].String(), args[1].String(), args[2].String(), args[3].String()
		if compare {
			a, b := reader.PanelPair(name, from, to, query)
			if a == "" || b == "" {
				return nil
			}
			return []any{a, b}
		}
		body := reader.Panel(name, from, to, query)
		if body == "" {
			return nil
		}
		return body
	}))
	window.Set("yamaReportHistory", js.FuncOf(func(_ js.Value, args []js.Value) any {
		history := reader.History
		if len(args) == 6 && args[5].Type() == js.TypeString && args[5].String() == "B" {
			history = reader.HistoryB
		} else if len(args) != 5 {
			return nil
		}
		page, err := strconv.Atoi(window.Get("String").Invoke(args[4]).String())
		if err != nil {
			return nil
		}
		body := history(args[0].String(), args[1].String(), args[2].String(), args[3].String(), page)
		if body == "" {
			return nil
		}
		return body
	}))
	window.Call("startYamaReport", state)
	select {}
}
