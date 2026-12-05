//go:build ignore

// Command gen_wasm downloads the pinned wasilibs/go-protoc-gen-es WASI module
// and writes a deterministic gzip archive alongside its upstream MIT license.
//
// Run it through go generate from the module root whenever you bump
// wasilibsVersion:
//
//	go generate ./...
//
// The gzip header timestamp is zeroed so repeated runs produce byte-identical
// output in CI.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// wasilibsModule is the upstream WASI protoc-gen-es module path.
const wasilibsModule = "github.com/wasilibs/go-protoc-gen-es/v2"

// wasilibsVersion is the pinned upstream protoc-gen-es WASI release.
const wasilibsVersion = "v2.17.0"

// modDownloadInfo matches the relevant field of `go mod download -json`.
type modDownloadInfo struct {
	Dir string `json:"Dir"`
}

// main downloads the pinned protoc-gen-es WASI module and writes a
// deterministic gzip-compressed binary alongside its MIT license.
func main() {
	err := run()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "esgen generate: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// run fetches the WASI binary and compresses it without a timestamp header.
func run() error {
	target := wasilibsModule + "@" + wasilibsVersion
	out, err := exec.Command("go", "mod", "download", "-json", target).Output()
	if err != nil {
		return fmt.Errorf("failed to download %s -> %w", target, err)
	}

	var info modDownloadInfo
	err = json.Unmarshal(out, &info)
	if err != nil {
		return fmt.Errorf("failed to parse go mod download json -> %w", err)
	}

	wasmPath := filepath.Join(
		info.Dir, "internal", "wasm", "protoc-gen-es.wasm",
	)
	rawWasm, err := os.ReadFile(wasmPath)
	if err != nil {
		return fmt.Errorf("failed to read %s -> %w", wasmPath, err)
	}

	var compressed bytes.Buffer
	gw, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("failed to create gzip writer -> %w", err)
	}
	gw.ModTime = time.Time{}

	_, err = gw.Write(rawWasm)
	if err != nil {
		return fmt.Errorf("failed to compress wasm -> %w", err)
	}
	err = gw.Close()
	if err != nil {
		return fmt.Errorf("failed to finalize gzip stream -> %w", err)
	}

	err = os.WriteFile("protoc-gen-es.wasm.gz", compressed.Bytes(), 0o644)
	if err != nil {
		return fmt.Errorf("failed to write protoc-gen-es.wasm.gz -> %w", err)
	}

	licensePath := filepath.Join(info.Dir, "LICENSE")
	licenseData, err := os.ReadFile(licensePath)
	if err != nil {
		return fmt.Errorf("failed to read %s -> %w", licensePath, err)
	}

	var notices bytes.Buffer
	notices.WriteString("Third-Party Licenses\n")
	notices.WriteString("====================\n\n")
	notices.WriteString("This repository embeds a prebuilt WASI binary from ")
	notices.WriteString(wasilibsModule + " (" + wasilibsVersion + "),\n")
	notices.WriteString("which bundles the following upstream components:\n\n")
	notices.WriteString("- @bufbuild/protoc-gen-es (bufbuild/protobuf-es): ")
	notices.WriteString("Apache License 2.0\n")
	notices.WriteString(
		"  https://github.com/bufbuild/protobuf-es/blob/main/LICENSE\n",
	)
	notices.WriteString("- QuickJS WASI runtime (bundled in the WASI binary): ")
	notices.WriteString("MIT License\n")
	notices.WriteString("- wasilibs/go-protoc-gen-es wrapper: MIT License ")
	notices.WriteString("(full text below)\n\n")
	notices.WriteString("---\n\n")
	notices.Write(licenseData)

	err = os.WriteFile(
		filepath.Join("..", "..", "THIRD_PARTY_LICENSE"),
		notices.Bytes(),
		0o644,
	)
	if err != nil {
		return fmt.Errorf("failed to write THIRD_PARTY_LICENSE -> %w", err)
	}
	return nil
}
