<p align="center"><img src=".github/social-preview.png" width="420" alt="protoc-gen-es-wasm"></p>

## Introduction

`protoc-gen-es-wasm` packages [`@bufbuild/protoc-gen-es`](https://github.com/bufbuild/protobuf-es) v2 as a standalone Go binary powered by [`wazero`](https://wazero.io/). It embeds the compressed WASI build from [`wasilibs/go-protoc-gen-es/v2`](https://github.com/wasilibs/go-protoc-gen-es) (`v2.17.0`), so you can generate TypeScript and JavaScript from your Protobuf schemas without installing Node.js, npm, or CGO on your machine or in CI.

Each invocation runs inside an isolated WASI runtime with no host filesystem access. Standard input receives the `CodeGeneratorRequest` from `buf` or `protoc`, and standard output returns the generated files.

## Installation

Install the `protoc-gen-es` binary into your Go bin directory with `go install` (requires Go 1.27 or later):

```bash
go install github.com/uthereal/protoc-gen-es-wasm/cmd/protoc-gen-es@latest
```

You can also download a prebuilt binary for Linux, macOS, or Windows from [GitHub Releases](https://github.com/uthereal/protoc-gen-es-wasm/releases).

## Using with Buf

Once `protoc-gen-es` is on your `PATH`, add it as a local plugin in `buf.gen.yaml`:

```yaml
version: v2
plugins:
  - local: protoc-gen-es
    out: ../genproto/ts
    opt: [target=ts, import_extension=none]
```

Run `buf generate` as usual. Buf invokes `protoc-gen-es` like any other local plugin, and the embedded WASI binary produces the same output as the upstream npm package.

## Verifying releases

Every binary published to GitHub Releases includes a [SLSA build provenance attestation](https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations). You can verify a downloaded binary with the GitHub CLI:

```bash
gh attestation verify protoc-gen-es-darwin-arm64 --repo uthereal/protoc-gen-es-wasm
```

## Updating the embedded binary

To move to a newer upstream `protoc-gen-es` release, update `wasilibsVersion` in `internal/esgen/gen_wasm.go`, regenerate the deterministic archive, and run the checks:

```bash
task generate
task fmt
task vet
task test
```

## Security

If you discover a security vulnerability, report it privately through [GitHub's private vulnerability reporting](https://github.com/uthereal/protoc-gen-es-wasm/security/advisories/new).

## License

`protoc-gen-es-wasm` is open-sourced software licensed under the [MIT license](LICENSE). The embedded `protoc-gen-es` WASI binary bundles `@bufbuild/protoc-gen-es` (Apache-2.0) and `wasilibs/go-protoc-gen-es` (MIT); see [THIRD_PARTY_LICENSE](THIRD_PARTY_LICENSE) for full third-party license notices.
