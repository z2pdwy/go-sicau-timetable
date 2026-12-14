// Build the parser and package the runtime from the same Go toolchain.
package main

import (
	"compress/gzip"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	const dir = "web/generated"
	check(os.MkdirAll(dir, 0755))
	out := filepath.Join(dir, "parser.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, "./cmd/parserwasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	wasm, err := os.ReadFile(out)
	check(err)
	file, err := os.Create(out + ".gz")
	check(err)
	gz := gzip.NewWriter(file)
	_, err = gz.Write(wasm)
	check(err)
	check(gz.Close())
	check(file.Close())
	script, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js"))
	check(err)
	license, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "LICENSE"))
	check(err)
	runtimeJS := fmt.Sprintf("%s\n/*\n%s\n*/\n", script, license)
	check(os.WriteFile(filepath.Join(dir, "wasm_exec.js"), []byte(runtimeJS), 0644))
}
