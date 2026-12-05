package esgen

import "errors"

// ErrNilDescriptorSet indicates that a nil FileDescriptorSet was provided.
var ErrNilDescriptorSet = errors.New("file descriptor set cannot be nil")

// ErrNoTargetFiles indicates that no target proto files were specified.
var ErrNoTargetFiles = errors.New("target proto file list cannot be empty")

// ErrGenerationFailed indicates that protoc-gen-es returned an error.
var ErrGenerationFailed = errors.New("protoc-gen-es code generation failed")
