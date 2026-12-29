<div align="center">

# Arona DAO

[![Global Version](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Farisu-archive%2Farona-dao%2Fmaster%2Fversion.txt&query=%24&prefix=v&style=for-the-badge&logo=nexon&label=Global&color=0099ff)](version.txt) [![Latest Release](https://img.shields.io/github/v/release/arisu-archive/arona-dao?style=for-the-badge&logo=github&label=Release)](https://github.com/arisu-archive/arona-dao/releases)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://pkg.go.dev/github.com/arisu-archive/arona-dao) [![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)

**Generated Go `battle` and `stage` DAO models for the Global Blue Archive client.**

[Features](#features) • [Installation](#installation) • [Quick start](#quick-start) • [Data model](#data-model) • [Updating generated sources](#updating-generated-sources) • [Release prerequisites](#release-prerequisites) • [Documentation](#documentation) • [Testing](#testing) • [Related projects](#related-projects) • [License](#license)

</div>

---

## Features

- Typed Go MemoryPack v2 models for Global `battle` (`LogicEffectDAO`, `SkillLogicDAO`, `SkillVisualDAO`) and `stage` (`StageSaveData`) payloads.
- Root decoders (`battle.DecodeLogicEffect`, `battle.DecodeSkillLogic`, `battle.DecodeSkillVisual`, and `stage.DecodeStageSaveData`) that reject trailing unread bytes and non-finite floats.
- Polymorphic union decoding into Go interfaces and typed Go enum constants with numeric JSON serialization.
- FlatBuffers-backed enum references through [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers).
- Automated two-package regeneration with atomic rollback as new game client versions are published.

## Installation

Install the package path(s) you need with Go modules so Go also records the required `go.sum` entries for transitive dependencies (`memorypack-go/v2` and `arona-flatbuffers`):

```bash
go get github.com/arisu-archive/arona-dao/battle@latest
# Requires a release that includes the stage package:
go get github.com/arisu-archive/arona-dao/stage@latest
```

Then import the generated packages in your code (or add the imports first and run `go mod tidy` to fetch the packages and their transitive checksums):

```go
import (
	"github.com/arisu-archive/arona-dao/battle"
	"github.com/arisu-archive/arona-dao/stage"
)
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

Decode a MemoryPack-encoded stage save data payload with the `stage` package:

```go
stageData, err := stage.DecodeStageSaveData(rawStageBytes)
if err != nil {
	panic(err)
}

payload, err := json.Marshal(stageData)
if err != nil {
	panic(err)
}

fmt.Println(string(payload))
```

This module supplies generated data models and MemoryPack decoders rather than SQLCipher decryption, asset extraction, or client transport.

## Data model

Each package is generated from the transitive type closure of its C# roots in the decompiled `com.nexon.bluearchive` client:

| Package | C# Root Type | Go Decoder | Representation |
| --- | --- | --- | --- |
| `battle` | `MX.GameData.DAO.Battle.LogicEffectDAO` | `battle.DecodeLogicEffect` | Polymorphic MemoryPack union interface |
| `battle` | `MX.GameData.DAO.Battle.SkillLogicDAO` | `battle.DecodeSkillLogic` | Polymorphic MemoryPack union interface |
| `battle` | `MX.AppData.DAO.Battle.SkillVisualDAO` | `battle.DecodeSkillVisual` | Concrete MemoryPack struct (`*battle.SkillVisualDAO`) |
| `stage` | `MX.Logic.Battles.StageSaveData.StageSaveData` | `stage.DecodeStageSaveData` | Concrete MemoryPack struct (`*stage.StageSaveData`) |

All generated enums remain typed Go integer constants and marshal as numeric IDs under `encoding/json`. Shared FlatBuffers enums are imported from `github.com/arisu-archive/arona-flatbuffers/go/flatdata`.

### Decoding behavior and limits

- **Opaque `[]stage.Shape` collections**: The abstract `Shape` type has no registered MemoryPack formatter or `[MemoryPackUnion]` in the game client, so `stage.Shape` is emitted as an opaque marker interface. Decoding `null` produces `nil`, an empty collection produces a non-nil empty slice, and any non-empty `[]stage.Shape` list (such as `MovingArea.WalkableMovingAreaList`) returns an error.
- **Independent types across packages**: Types that share a name in `battle` and `stage` (such as `ShapeType`) are generated as separate Go types in each package and are not directly interchangeable without conversion.
- **MemoryPack `null` root (`0xFF`)**: Passing a single `0xFF` byte (the MemoryPack `null` marker) to root decoders returns `(nil, nil)` per the generated decoder contract. Empty or truncated payloads, trailing unread bytes, unknown union tags, and non-finite (`NaN`, `+Inf`, `-Inf`) floats return errors.
- **Wire-order-verified archives required**: Regenerating models requires a `decompiled.zip` whose C# member declarations have been restored to verified MemoryPack wire order by `bluearchive-workflow`. Unrestored archives produce misordered fields and fail the `stage` smoke tests.

## Updating generated sources

The [generation workflow](.github/workflows/generate.yml) downloads the wire-order-verified `decompiled.zip` for `com.nexon.bluearchive`, extracts `DiffableCs/BlueArchive` once, converts both the `battle` and `stage` roots with [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) (`--target go-memorypack`), removes obsolete generated `.go` files while preserving tests and fixtures, and updates [`version.txt`](version.txt).

Maintainers can run regeneration locally with Bash, `curl`, `unzip`, Go, `golangci-lint`, and a C compiler (CGO is required when building `ba-togo@latest` locally without `BA_TOGO_BIN`). Replace `VERSION` with the target Global client version (for example `1.96.484093`):

```bash
./scripts/generate.sh VERSION
```

You can also pass the package name explicitly (defaults to `com.nexon.bluearchive` when omitted):

```bash
./scripts/generate.sh com.nexon.bluearchive VERSION
```

For offline verification against a locally built `ba-togo` binary and local wire-order-verified `decompiled.zip` archive, supply environment overrides without modifying tracked files:

```bash
BA_TOGO_BIN=/path/to/ba-togo \
DECOMPILED_ZIP=/path/to/decompiled.zip \
./scripts/generate.sh com.nexon.bluearchive VERSION
```

| Environment Variable | Purpose |
| --- | --- |
| `BA_TOGO_BIN` | Path to a locally built executable `ba-togo` binary (skips temporary `go install ...@latest` and CGO build). |
| `DECOMPILED_ZIP` | Path to a local wire-order-verified `decompiled.zip` archive (skips network download). |
| `SKIP_LINT` | Set to `1` or `true` to skip `golangci-lint run --fix ./...` during generation. |

`scripts/generate.sh` prepares candidate `battle/`, `stage/`, and `version.txt` outputs inside a hidden same-filesystem transaction directory (`.generate-tx.*`) in the repository root, preserves handwritten `*_test.go` files, `testdata/`, fixtures, and symlinks, and rejects non-directory root paths or filename collisions with preserved entries before touching the live tree. It then installs `battle`, `stage`, runs lint (unless skipped), and installs `version.txt`. If any step fails, `version.txt`, `stage/`, and `battle/` are rolled back in reverse order (completely removing `stage/` if it did not exist beforehand) without dereferencing external symlinks or leaving stray `.generate-tx.*` directories. If rollback itself fails, the script preserves the `.generate-tx.*` backup directory, prints its path and error details, and exits with the original failing status code.

Complete the workflow by tidying dependencies when upstream releases are published:

```bash
go mod tidy
golangci-lint run --fix ./...
```

Generated APIs track the game client and can change between module releases. Pin a module version when reproducible builds matter.

## Release prerequisites

### Tagged dependency pins

`go.mod` pins both upstream modules to tagged stable releases with committed authentic checksums in `go.sum`, so remote `go build -mod=readonly`, `go mod tidy`, and GitHub Actions CI resolve without a `GOWORK` overlay:

- [`memorypack-go/v2`](https://github.com/arisu-archive/memorypack-go) pinned at `v2.1.0` (providing the `/v2` module path, `Unmanaged` struct support, and flattened embedded struct decoding).
- [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers) pinned at `v0.15.0` (including the Global battle `FlatData.StatType` enum definitions: `AttackPower=2`, `DefensePower=3`, `HealPower=4`, `MoveSpeed=13`).

Because `go.sum` contains checksums for both pinned releases, the `verify` CI job skips `go mod tidy` when checksums are already present and runs directly against `-mod=readonly`.

### Generator baseline

- Automated model regeneration in [`generate.yml`](.github/workflows/generate.yml) and [`scripts/generate.sh`](scripts/generate.sh) resolves `github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest` once into a temporary `GOBIN` via `go install` and reuses that binary for both `battle` and `stage` (`--target go-memorypack`). Because `ba-togo` builds CGO dependencies, local runs without `BA_TOGO_BIN` require a C compiler.
- The `go-memorypack` generator baseline requires [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) `v1.10.0` or later (adding unmanaged struct private-field layout such as `EntityId` and opaque abstract collection markers such as `List<Shape>`) together with wire-order-restored `decompiled.zip` archives from `bluearchive-workflow`. For offline or custom local runs, use the `BA_TOGO_BIN` and `DECOMPILED_ZIP` overrides shown above.

## Documentation

Browse the module reference on [pkg.go.dev](https://pkg.go.dev/github.com/arisu-archive/arona-dao) for the `battle` and `stage` packages. The generated API reference is the source of truth for available DAO structs, union interfaces, and enum constants.

## Testing

Compile, vet, and test the module (including the `battle` and `stage` smoke tests and the `scripts/generate.sh` transaction/rollback suite) with:

```bash
go build -mod=readonly ./...
go vet ./...
go test -race ./...
```

Run the configured lint suite with:

```bash
golangci-lint run --timeout 5m ./...
```

## Related projects

- [`arona-flatbuffers`](https://github.com/arisu-archive/arona-flatbuffers) contains the generated Global FlatBuffers models referenced by this module.
- [`arona-protos`](https://github.com/arisu-archive/arona-protos) contains the generated Global network protocol models.
- [`memorypack-go`](https://github.com/arisu-archive/memorypack-go) provides the Go MemoryPack v2 binary decoder runtime.
- [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) converts decompiled Blue Archive C# models into Go.

## License

Arona DAO is available under the [MIT License](LICENSE).
