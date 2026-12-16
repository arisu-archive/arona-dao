#!/usr/bin/env bash
set -euo pipefail

usage() {
	echo "Usage: $0 [package_name] <version>" >&2
	echo "Environment overrides for offline verification:" >&2
	echo "  BA_TOGO_BIN    Path to a locally built ba-togo binary" >&2
	echo "  DECOMPILED_ZIP Path to a local decompiled.zip archive" >&2
	echo "  SKIP_LINT      Set to 1 to skip golangci-lint --fix" >&2
}

if [ "$#" -eq 1 ]; then
	package_name="com.nexon.bluearchive"
	version="$1"
elif [ "$#" -eq 2 ]; then
	package_name="$1"
	version="$2"
else
	usage
	exit 1
fi

if [[ ! "$version" =~ ^[0-9]+(\.[0-9]+)+$ ]]; then
	echo "Invalid client version: $version" >&2
	exit 1
fi

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/arona-dao-gen.XXXXXX")
committed=0
swapped=0
had_battle=0
had_version=0

cleanup() {
	local status=$?
	if [ "$committed" -eq 0 ] && [ "$swapped" -eq 1 ]; then
		rm -rf battle
		if [ "$had_battle" -eq 1 ] && [ -d "$tmp_dir/battle.backup" ]; then
			mv "$tmp_dir/battle.backup" battle 2>/dev/null || cp -RpP "$tmp_dir/battle.backup" battle || true
		fi
		if [ "$had_version" -eq 1 ] && [ -f "$tmp_dir/version.backup" ]; then
			cp -p "$tmp_dir/version.backup" version.txt 2>/dev/null || true
		else
			rm -f version.txt
		fi
	fi
	rm -rf "$tmp_dir"
	exit "$status"
}
trap cleanup EXIT

if [ -n "${DECOMPILED_ZIP:-}" ]; then
	if [ ! -f "$DECOMPILED_ZIP" ]; then
		echo "DECOMPILED_ZIP not found: $DECOMPILED_ZIP" >&2
		exit 1
	fi
	zip_path="$DECOMPILED_ZIP"
else
	zip_path="$tmp_dir/decompiled.zip"
	curl -sfL --retry 3 "https://ba.pokeguy.dev/${package_name}/${version}/decompiled.zip" -o "$zip_path"
fi

unzip_dir="$tmp_dir/unzip"
stage_dir="$tmp_dir/battle"
mkdir -p "$unzip_dir" "$stage_dir"

unzip -oq "$zip_path" -d "$unzip_dir" "DiffableCs/BlueArchive/**"

if [ ! -d "$unzip_dir/DiffableCs/BlueArchive" ]; then
	echo "Extracted archive does not contain DiffableCs/BlueArchive" >&2
	exit 1
fi

togo_args=(
	convert
	-i "$unzip_dir/DiffableCs/BlueArchive"
	-o "$stage_dir"
	--roots "MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO"
	--map "FlatData=github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	--target go-memorypack
	-m "github.com/arisu-archive/arona-dao"
)

if [ -n "${BA_TOGO_BIN:-}" ]; then
	if [ ! -x "$BA_TOGO_BIN" ]; then
		echo "BA_TOGO_BIN is not executable: $BA_TOGO_BIN" >&2
		exit 1
	fi
	"$BA_TOGO_BIN" "${togo_args[@]}"
else
	go run github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest "${togo_args[@]}"
fi

for required in decode.go LogicEffectDAO.go SkillLogicDAO.go SkillVisualDAO.go; do
	if [ ! -s "$stage_dir/$required" ]; then
		echo "Expected generated file missing or empty: $required" >&2
		exit 1
	fi
done

gofmt -w "$stage_dir"

if [ -d battle ]; then
	while IFS= read -r -d '' entry; do
		name=${entry#battle/}
		if [ ! -d "$entry" ] && [ ! -L "$entry" ] && [[ "$name" == *.go ]] && [[ "$name" != *_test.go ]]; then
			continue
		fi
		if [ -e "$stage_dir/$name" ] || [ -L "$stage_dir/$name" ]; then
			echo "Preserved entry conflicts with generated output: battle/$name" >&2
			exit 1
		fi
		cp -RpP -- "$entry" "$stage_dir/$name"
	done < <(find battle -mindepth 1 -maxdepth 1 -print0)
	cp -RpP battle "$tmp_dir/battle.backup"
	had_battle=1
fi

if [ -f version.txt ]; then
	cp -p version.txt "$tmp_dir/version.backup"
	had_version=1
fi

printf '%s' "$version" > "$tmp_dir/version.new"

swapped=1
rm -rf battle
mv "$stage_dir" battle

if [ "${SKIP_LINT:-0}" != "1" ] && [ "${SKIP_LINT:-0}" != "true" ]; then
	golangci-lint run --fix ./...
fi

mv "$tmp_dir/version.new" version.txt
committed=1
