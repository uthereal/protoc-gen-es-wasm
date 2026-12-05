// Command protoc-gen-es runs @bufbuild/protoc-gen-es v2 as a standalone Go
// binary backed by WebAssembly, without requiring Node.js, npm, or CGO.
//
// Install the binary with go install and reference it as a local plugin in
// buf.gen.yaml or pass it to protoc:
//
//	go install github.com/uthereal/protoc-gen-es-wasm/cmd/protoc-gen-es@latest
//
// The command reads a binary pluginpb.CodeGeneratorRequest from standard input
// and writes the encoded pluginpb.CodeGeneratorResponse to standard output.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/uthereal/protoc-gen-es-wasm/internal/esgen"
)

// main executes the embedded protoc-gen-es WASI plugin as a protoc CLI plugin.
func main() {
	err := esgen.Run(context.Background(), os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "protoc-gen-es: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}
