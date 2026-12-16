<div align="center">

# Arona DAO

[![Global Version](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Farisu-archive%2Farona-dao%2Fmaster%2Fversion.txt&query=%24&prefix=v&style=for-the-badge&logo=nexon&label=Global&color=0099ff)](version.txt) [![Latest Release](https://img.shields.io/github/v/release/arisu-archive/arona-dao?style=for-the-badge&logo=github&label=Release)](https://github.com/arisu-archive/arona-dao/releases)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://pkg.go.dev/github.com/arisu-archive/arona-dao/battle) [![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)

**Generated Go battle DAO models for the Global Blue Archive client.**

[Features](#features) • [Installation](#installation) • [Quick start](#quick-start) • [Data model](#data-model) • [Updating generated sources](#updating-generated-sources) • [Release prerequisites](#release-prerequisites) • [Documentation](#documentation) • [Testing](#testing) • [Related projects](#related-projects) • [License](#license)

</div>

---

## Features

- Typed Go MemoryPack v2 models for Global battle `LogicEffectDAO`, `SkillLogicDAO`, and `SkillVisualDAO` payloads.
- Polymorphic union decoding via `battle.DecodeLogicEffect`, `battle.DecodeSkillLogic`, and `battle.DecodeSkillVisual`.
- Typed Go enum constants with numeric JSON serialization.
- FlatBuffers-backed enum and schema references through [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers).
- Automated regeneration as new game client versions are published.

## Installation

Install the latest release with Go modules:

```bash
go get github.com/arisu-archive/arona-dao@latest
```

Then import the generated package:

```go
import "github.com/arisu-archive/arona-dao/battle"
```

## Quick start

Decode a MemoryPack-encoded battle DAO payload and serialize it as JSON:

```go
effect, err := battle.DecodeLogicEffect(rawLogicEffectBytes)
if err != nil {
	panic(err)
}

payload, err := json.Marshal(effect)
if err != nil {
	panic(err)
}

fmt.Println(string(payload))
```

`battle.DecodeSkillLogic` and `battle.DecodeSkillVisual` follow the same pattern for skill logic and skill visual rows.

The package supplies data models and MemoryPack decoders rather than SQLCipher decryption or asset extraction.

## Data model

The `battle` package is generated transitively from three C# root types:

- `MX.GameData.DAO.Battle.LogicEffectDAO` (polymorphic MemoryPack union interface)
- `MX.GameData.DAO.Battle.SkillLogicDAO` (polymorphic MemoryPack union interface)
- `MX.AppData.DAO.Battle.SkillVisualDAO` (concrete MemoryPack struct)

All generated enums remain typed Go integer constants and marshal as numeric IDs under `encoding/json`. Shared FlatBuffers enums are imported from `github.com/arisu-archive/arona-flatbuffers/go/flatdata`.

## Updating generated sources

The [generation workflow](.github/workflows/generate.yml) downloads the decompiled `com.nexon.bluearchive` client, converts the battle DAO roots with [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) (`--target go-memorypack`), removes obsolete generated files while preserving tests, and updates [`version.txt`](version.txt).

Maintainers can run regeneration locally with Bash, `curl`, `unzip`, Go, and `golangci-lint` installed:

```bash
./scripts/generate.sh com.nexon.bluearchive <client-version>
```

For offline verification against a locally built `ba-togo` binary and local `decompiled.zip` archive, supply environment overrides without modifying tracked files:

```bash
BA_TOGO_BIN=/path/to/ba-togo \
DECOMPILED_ZIP=/path/to/decompiled.zip \
./scripts/generate.sh com.nexon.bluearchive <client-version>
```

Set `SKIP_LINT=1` if you want to run `golangci-lint` separately. Complete the workflow by tidying dependencies when upstream releases are published:

```bash
go mod tidy
golangci-lint run --fix ./...
```

Generated APIs track the game client and can change between module releases. Pin a module version when reproducible builds matter.

## Release prerequisites

### Current prerelease pins

`go.mod` currently pins genuine upstream commit prerelease pseudo-versions with committed authentic checksums in `go.sum`, so remote `go build -mod=readonly`, `go mod tidy`, and GitHub Actions CI resolve without a `GOWORK` overlay:

- [`memorypack-go/v2`](https://github.com/arisu-archive/memorypack-go) pinned at `v2.0.1-0.20261215223231-49d3fb79fb81` (introducing the `/v2` module path, `Unmanaged` struct support, and flattened embedded struct decoding).
- [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers) pinned at `v0.14.1-0.20261216040704-8bec45cc53d2` (including the corrected Global battle `FlatData.StatType` enum definitions: `AttackPower=2`, `DefensePower=3`, `HealPower=4`, `MoveSpeed=13`).

Because `go.sum` contains checksums for both pinned versions, the `verify` CI job skips `go mod tidy` and runs directly against `-mod=readonly`.

### Before tagging a stable release

Before switching off the prerelease pseudo-version pins and tagging a stable `arona-dao` release:

1. [`memorypack-go/v2`](https://github.com/arisu-archive/memorypack-go) should tag and publish its stable release (planned `v2.1.0`).
2. [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers) should tag and publish its stable release (planned `v0.15.0`).
3. [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) should merge and publish the `go-memorypack` pure DiffableCs ordering support so `generate.yml` can invoke `ba-togo@latest`.
4. Once `memorypack-go/v2` and `arona-flatbuffers` tags are published, update `go.mod` to those tagged releases, run `go mod tidy`, and commit the resulting authentic `go.sum` entries before tagging a release.

## Documentation

Browse the package reference on [pkg.go.dev](https://pkg.go.dev/github.com/arisu-archive/arona-dao/battle). The generated API reference is the source of truth for available battle DAO structs, union interfaces, and enum constants.

## Testing

Compile, vet, and test the module with:

```bash
go build ./...
go vet ./...
go test -race ./...
```

Run the configured lint suite with:

```bash
golangci-lint run ./...
```

## Related projects

- [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers) contains the generated Global FlatBuffers models referenced by this module.
- [`arona-protos`](https://github.com/arisu-archive/arona-protos) contains the generated Global network protocol models.
- [`memorypack-go`](https://github.com/arisu-archive/memorypack-go) provides the Go MemoryPack v2 binary decoder runtime.
- [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) converts decompiled Blue Archive C# models into Go.

## License

Arona DAO is available under the [MIT License](LICENSE).
