package esgen

import (
	"context"

	"github.com/tetratelabs/wazero"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Generator compiles a FileDescriptorSet into ES/TS files via protoc-gen-es.
type Generator interface {
	// Generate runs protoc-gen-es in-process and returns generated files.
	Generate(
		ctx context.Context,
		fds *descriptorpb.FileDescriptorSet,
		targetFiles []string,
	) ([]GeneratedFile, error)
}

// GeneratedFile represents a single TypeScript or JavaScript output file.
type GeneratedFile struct {
	Name    string
	Content string
}

// defaultGenerator implements Generator using an embedded WASI binary.
type defaultGenerator struct {
	parameter string
}

// compiledWasm caches the shared wazero runtime and compiled WASI module.
type compiledWasm struct {
	rt  wazero.Runtime
	mod wazero.CompiledModule
}
