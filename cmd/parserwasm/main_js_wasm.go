package main

import (
	"encoding/json"
	"syscall/js"
	"tcb/internal/jiaowu"
)

// One invocation per worker. Only bytes and the parsed result cross the JS boundary.
func main() {
	input := js.Global().Get("timetableBytes")
	raw := make([]byte, input.Length())
	js.CopyBytesToGo(raw, input)
	result := jiaowu.ImportFromHTML(jiaowu.DecodeHTMLBytes(raw, ""))
	data, err := json.Marshal(result)
	if err != nil {
		panic(err)
	}
	js.Global().Set("timetableResult", string(data))
}
