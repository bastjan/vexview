package main

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	must(os.RemoveAll("embed"))
	must(os.Mkdir("embed", 0755))

	cmd := exec.Command("go", "build", "-o", "embed/main.wasm", "./wasmmodule")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	must(cmd.Run())
	cmd = exec.Command("zstd", "-fo", "embed/main.wasm.zst", "embed/main.wasm")
	must(cmd.Run())
	must(os.Remove("embed/main.wasm"))

	sum, err := shaFingerprint("embed/main.wasm.zst")
	if err != nil {
		panic(err)
	}
	mainModuleName := fmt.Sprintf("main.%x.wasm", sum[:8])
	must(os.Rename("embed/main.wasm.zst", filepath.Join("embed", mainModuleName+".zst")))

	wasmjsSha, err := shaFingerprint(filepath.Join(os.Getenv("GOROOT"), "lib/wasm/wasm_exec.js"))
	if err != nil {
		panic(err)
	}
	wasmjs := fmt.Sprintf("wasm_exec.%x.js", wasmjsSha[:8])
	must(exec.Command("cp", filepath.Join(os.Getenv("GOROOT"), "lib/wasm/wasm_exec.js"), "embed/"+wasmjs).Run())

	{
		indexFile, err := os.ReadFile("public/index.html.tmpl")
		if err != nil {
			panic(err)
		}
		tmpl, err := template.New("pack").Parse(string(indexFile))
		if err != nil {
			panic(err)
		}
		f, err := os.OpenFile("embed/index.html", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		must(tmpl.Execute(f, map[string]string{
			"Wasm":   mainModuleName,
			"WasmJS": wasmjs,
		}))
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func shaFingerprint(filePath string) ([]byte, error) {
	sha := sha256.New()
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := io.Copy(sha, f); err != nil {
		return nil, err
	}
	return sha.Sum(nil), nil
}
