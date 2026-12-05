// Package esgen runs @bufbuild/protoc-gen-es v2 in-process using an embedded
// WASI binary executed by wazero.
//
// Pass standard input, output, and error streams directly to [Run] when acting
// as a protoc or Buf CLI plugin. When you already have a compiled
// [*descriptorpb.FileDescriptorSet], create a [Generator] with [New] and call
// [Generator.Generate]:
//
//	gen := esgen.New(esgen.WithParameter("target=ts,import_extension=none"))
//	files, err := gen.Generate(ctx, fds, []string{"greet/greet.proto"})
//
// The embedded WASI binary is decompressed and compiled once on first use.
// Each call instantiates an isolated anonymous module with no host filesystem
// access, so concurrent invocations are safe.
package esgen

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// defaultParameter is the default protoc-gen-es parameter string.
const defaultParameter = "target=ts,import_extension=none"

// protocGenESWasmGZ holds the gzip-compressed protoc-gen-es WASI binary.
//
//go:embed protoc-gen-es.wasm.gz
var protocGenESWasmGZ []byte

// loadCompiledWasm decompresses and compiles the embedded protoc-gen-es WASI
// module once so concurrent callers share a single compiled module and runtime.
var loadCompiledWasm = sync.OnceValues(func() (*compiledWasm, error) {
	gr, err := gzip.NewReader(bytes.NewReader(protocGenESWasmGZ))
	if err != nil {
		return nil, fmt.Errorf("failed to open embedded wasm gzip -> %w", err)
	}
	defer func() { _ = gr.Close() }()

	wasmBytes, err := io.ReadAll(gr)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress embedded wasm -> %w", err)
	}

	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, newRuntimeConfig())
	_, err = wasi_snapshot_preview1.Instantiate(ctx, rt)
	if err != nil {
		_ = rt.Close(ctx)
		return nil, fmt.Errorf("failed to instantiate wasi -> %w", err)
	}

	mod, err := rt.CompileModule(ctx, wasmBytes)
	if err != nil {
		_ = rt.Close(ctx)
		return nil, fmt.Errorf("failed to compile embedded wasm -> %w", err)
	}

	return &compiledWasm{rt: rt, mod: mod}, nil
})

// newRuntimeConfig builds the wazero RuntimeConfig with context cancellation
// enabled and an on-disk compilation cache when available.
func newRuntimeConfig() wazero.RuntimeConfig {
	cfg := wazero.NewRuntimeConfig().WithCloseOnContextDone(true)
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return cfg
	}

	cache, err := wazero.NewCompilationCacheWithDir(
		filepath.Join(cacheDir, "protoc-gen-es-wasm"),
	)
	if err != nil {
		return cfg
	}
	return cfg.WithCompilationCache(cache)
}

// New constructs a Generator backed by the embedded protoc-gen-es WASI module.
func New(opts ...Option) Generator {
	g := &defaultGenerator{
		parameter: defaultParameter,
	}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

// Generate runs the embedded protoc-gen-es plugin on fds for targetFiles.
func (g *defaultGenerator) Generate(
	ctx context.Context,
	fds *descriptorpb.FileDescriptorSet,
	targetFiles []string,
) ([]GeneratedFile, error) {
	switch {
	case fds == nil:
		return nil, ErrNilDescriptorSet
	case len(targetFiles) == 0:
		return nil, ErrNoTargetFiles
	}

	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: slices.Clone(targetFiles),
		ProtoFile:      fds.GetFile(),
	}
	if g.parameter != "" {
		req.Parameter = new(g.parameter)
	}

	reqBytes, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to marshal code generator request -> %w", err,
		)
	}

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	err = Run(ctx, bytes.NewReader(reqBytes), &outBuf, &errBuf)
	if err != nil {
		detail := errBuf.String()
		if detail != "" {
			return nil, fmt.Errorf(
				"failed to run protoc-gen-es (%s) -> %w",
				detail, errors.Join(ErrGenerationFailed, err),
			)
		}
		return nil, fmt.Errorf(
			"failed to run protoc-gen-es -> %w",
			errors.Join(ErrGenerationFailed, err),
		)
	}

	resp := &pluginpb.CodeGeneratorResponse{}
	err = proto.Unmarshal(outBuf.Bytes(), resp)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to unmarshal code generator response -> %w",
			errors.Join(ErrGenerationFailed, err),
		)
	}
	if resp.GetError() != "" {
		return nil, fmt.Errorf(
			"protoc-gen-es reported error (%s) -> %w",
			resp.GetError(), ErrGenerationFailed,
		)
	}

	rawFiles := resp.GetFile()
	files := make([]GeneratedFile, len(rawFiles))
	for i := range rawFiles {
		files[i] = GeneratedFile{
			Name:    rawFiles[i].GetName(),
			Content: rawFiles[i].GetContent(),
		}
	}
	return files, nil
}

// Run executes the embedded protoc-gen-es WASI plugin piping stdin to stdout.
func Run(
	ctx context.Context, stdin io.Reader, stdout io.Writer, stderr io.Writer,
) error {
	compiled, err := loadCompiledWasm()
	if err != nil {
		return err
	}

	cfg := wazero.NewModuleConfig().
		WithName("").
		WithSysNanosleep().
		WithSysNanotime().
		WithSysWalltime().
		WithStdin(stdin).
		WithStdout(stdout).
		WithStderr(stderr).
		WithRandSource(rand.Reader).
		WithArgs("protoc-gen-es")

	inst, err := compiled.rt.InstantiateModule(ctx, compiled.mod, cfg)
	if inst != nil {
		defer func() { _ = inst.Close(context.WithoutCancel(ctx)) }()
	}
	if err != nil {
		exitErr, isExit := errors.AsType[*sys.ExitError](err)
		if !isExit || exitErr.ExitCode() != 0 {
			return err
		}
	}
	return nil
}
