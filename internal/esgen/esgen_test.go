package esgen_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tetratelabs/wazero/sys"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/uthereal/protoc-gen-es-wasm/internal/esgen"
)

func TestGenerator_Generate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		opts         []esgen.Option
		fds          *descriptorpb.FileDescriptorSet
		targets      []string
		wantFileName string
		wantSnippets []string
	}{
		{
			name:         "default ts output",
			fds:          sampleDescriptorSet(),
			targets:      []string{"greet/greet.proto"},
			wantFileName: "greet/greet_pb.ts",
			wantSnippets: []string{
				"export type HelloRequest",
				"export const HelloRequestSchema",
				"export const GreetService",
				"sayHello:",
			},
		},
		{
			name:         "custom js parameter",
			opts:         []esgen.Option{esgen.WithParameter("target=js")},
			fds:          sampleDescriptorSet(),
			targets:      []string{"greet/greet.proto"},
			wantFileName: "greet/greet_pb.js",
			wantSnippets: []string{
				"export const HelloRequestSchema",
				"export const GreetService",
			},
		},
	}

	errTests := []struct {
		name    string
		opts    []esgen.Option
		fds     *descriptorpb.FileDescriptorSet
		targets []string
		wantErr error
	}{
		{
			name:    "nil descriptor set",
			fds:     nil,
			targets: []string{"greet/greet.proto"},
			wantErr: esgen.ErrNilDescriptorSet,
		},
		{
			name:    "empty target list",
			fds:     sampleDescriptorSet(),
			targets: nil,
			wantErr: esgen.ErrNoTargetFiles,
		},
		{
			name:    "invalid plugin parameter",
			opts:    []esgen.Option{esgen.WithParameter("invalid_opt=boom")},
			fds:     sampleDescriptorSet(),
			targets: []string{"greet/greet.proto"},
			wantErr: esgen.ErrGenerationFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gen := esgen.New(tt.opts...)
			files, err := gen.Generate(t.Context(), tt.fds, tt.targets)

			require.NoError(t, err)
			require.Len(t, files, 1)
			assert.Equal(t, tt.wantFileName, files[0].Name)
			for _, snippet := range tt.wantSnippets {
				assert.Contains(t, files[0].Content, snippet)
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gen := esgen.New(tt.opts...)
			files, err := gen.Generate(t.Context(), tt.fds, tt.targets)

			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, files)
		})
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		param        string
		wantFileName string
	}{
		{
			name:         "pipes CodeGeneratorRequest to CodeGeneratorResponse",
			param:        "target=ts,import_extension=none",
			wantFileName: "greet/greet_pb.ts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := &pluginpb.CodeGeneratorRequest{
				FileToGenerate: []string{"greet/greet.proto"},
				ProtoFile:      sampleDescriptorSet().GetFile(),
				Parameter:      new(tt.param),
			}
			reqBytes, err := proto.Marshal(req)
			require.NoError(t, err)

			var outBuf bytes.Buffer
			var errBuf bytes.Buffer
			err = esgen.Run(
				t.Context(), bytes.NewReader(reqBytes), &outBuf, &errBuf,
			)
			require.NoError(t, err)
			assert.Empty(t, errBuf.String())

			resp := &pluginpb.CodeGeneratorResponse{}
			require.NoError(t, proto.Unmarshal(outBuf.Bytes(), resp))
			assert.Empty(t, resp.GetError())
			require.Len(t, resp.GetFile(), 1)
			assert.Equal(t, tt.wantFileName, resp.GetFile()[0].GetName())
		})
	}

	errTests := []struct {
		name      string
		stdin     []byte
		cancelCtx bool
		checkErr  func(t *testing.T, err error)
	}{
		{
			name:      "cancelled context aborts execution",
			cancelCtx: true,
			checkErr: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, context.Canceled)
			},
		},
		{
			name:  "malformed protobuf stdin returns non-zero exit error",
			stdin: []byte("not-valid-protobuf-wire-bytes"),
			checkErr: func(t *testing.T, err error) {
				exitErr, ok := errors.AsType[*sys.ExitError](err)
				require.True(t, ok)
				assert.NotZero(t, exitErr.ExitCode())
			},
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			if tt.cancelCtx {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			var outBuf bytes.Buffer
			var errBuf bytes.Buffer
			err := esgen.Run(
				ctx, bytes.NewReader(tt.stdin), &outBuf, &errBuf,
			)
			require.Error(t, err)
			tt.checkErr(t, err)
		})
	}
}
