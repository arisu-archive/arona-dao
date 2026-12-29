#!/usr/bin/env bash
set -euo pipefail

usage() {
	echo "Usage: $0 [package_name] <version>" >&2
	echo "Environment overrides for offline verification:" >&2
	echo "  BA_TOGO_BIN    Path to a locally built ba-togo binary" >&2
	echo "  DECOMPILED_ZIP Path to a local decompiled.zip archive" >&2
	echo "  SKIP_LINT      Set to 1 or true to skip golangci-lint fmt/run" >&2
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

if [ -z "$package_name" ]; then
	echo "Invalid package name: empty" >&2
	exit 1
fi

if [[ ! "$version" =~ ^[0-9]+(\.[0-9]+)+$ ]]; then
	echo "Invalid client version: $version" >&2
	exit 1
fi

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"

validate_live_root() {
	local pkg=$1
	if [ -L "$pkg" ] || { [ -e "$pkg" ] && [ ! -d "$pkg" ]; }; then
		echo "Refusing to replace non-directory root: $pkg" >&2
		exit 1
	fi
}

validate_live_version() {
	if [ -L version.txt ] || { [ -e version.txt ] && [ ! -f version.txt ]; }; then
		echo "Refusing to replace non-file path: version.txt" >&2
		exit 1
	fi
}

validate_live_root battle
validate_live_root stage
validate_live_version

if [ -n "${DECOMPILED_ZIP:-}" ] && [ ! -f "$DECOMPILED_ZIP" ]; then
	echo "DECOMPILED_ZIP not found: $DECOMPILED_ZIP" >&2
	exit 1
fi

if [ -n "${BA_TOGO_BIN:-}" ] && [ ! -x "$BA_TOGO_BIN" ]; then
	echo "BA_TOGO_BIN is not executable: $BA_TOGO_BIN" >&2
	exit 1
fi

work_dir=""
tx_dir=""
candidate_dir=""
backup_dir=""
committed=0
swap_started=0

force_remove_tree() {
	local target=$1
	if [ -L "$target" ]; then
		rm -f "$target" || return 1
		return 0
	fi
	if [ -d "$target" ]; then
		chmod u+rwx "$target" 2>/dev/null || true
		find "$target" -type d -exec chmod u+rwx {} + 2>/dev/null || true
	fi
	if [ -e "$target" ] || [ -L "$target" ]; then
		rm -rf "$target" || return 1
	fi
	return 0
}

restore_entry() {
	local name=$1
	if [ -e "$backup_dir/$name" ] || [ -L "$backup_dir/$name" ]; then
		if [ -e "$name" ] || [ -L "$name" ]; then
			force_remove_tree "$name" || return 1
		fi
		mv "$backup_dir/$name" "$name" || return 1
	elif [ ! -e "$candidate_dir/$name" ] && [ ! -L "$candidate_dir/$name" ]; then
		if [ -e "$name" ] || [ -L "$name" ]; then
			force_remove_tree "$name" || return 1
		fi
	fi
	return 0
}

cleanup() {
	local status=$?
	local restore_failed=0
	set +e
	cd "$repo_root" 2>/dev/null || true
	if [ "$committed" -eq 0 ] && [ "$swap_started" -eq 1 ]; then
		local entry
		for entry in version.txt stage battle; do
			if ! restore_entry "$entry"; then
				echo "Failed to restore $entry; transaction backup preserved at: $tx_dir" >&2
				restore_failed=1
			fi
		done
	fi
	if [ -n "$work_dir" ] && { [ -e "$work_dir" ] || [ -L "$work_dir" ]; }; then
		if ! force_remove_tree "$work_dir"; then
			echo "Failed to remove work directory: $work_dir" >&2
			if [ "$status" -eq 0 ]; then
				status=1
			fi
		fi
	fi
	if [ "$restore_failed" -eq 1 ]; then
		echo "Rollback failed; preserved transaction directory: $tx_dir" >&2
		if [ "$status" -eq 0 ]; then
			status=1
		fi
	elif [ -n "$tx_dir" ] && { [ -e "$tx_dir" ] || [ -L "$tx_dir" ]; }; then
		if ! force_remove_tree "$tx_dir"; then
			echo "Failed to remove transaction directory: $tx_dir" >&2
			if [ "$status" -eq 0 ]; then
				status=1
			fi
		fi
	fi
	exit "$status"
}
trap 'exit 130' INT
trap 'exit 143' TERM
trap cleanup EXIT

work_dir=$(mktemp -d "${TMPDIR:-/tmp}/arona-dao-gen.XXXXXX")
tx_dir=$(mktemp -d "$repo_root/.generate-tx.XXXXXX")
candidate_dir="$tx_dir/candidate"
backup_dir="$tx_dir/backup"
mkdir -p "$candidate_dir" "$backup_dir"

should_lint() {
	[ "${SKIP_LINT:-0}" != "1" ] && [ "${SKIP_LINT:-0}" != "true" ]
}

if [ -n "${DECOMPILED_ZIP:-}" ]; then
	zip_path="$DECOMPILED_ZIP"
else
	zip_path="$work_dir/decompiled.zip"
	curl -sfL --retry 3 "https://ba.pokeguy.dev/${package_name}/${version}/decompiled.zip" -o "$zip_path"
fi

unzip_dir="$work_dir/unzip"
mkdir -p "$unzip_dir"
unzip -oq "$zip_path" -d "$unzip_dir" "DiffableCs/BlueArchive/**"

if [ ! -d "$unzip_dir/DiffableCs/BlueArchive" ]; then
	echo "Extracted archive does not contain DiffableCs/BlueArchive" >&2
	exit 1
fi

if [ -n "${BA_TOGO_BIN:-}" ]; then
	togo_bin="$BA_TOGO_BIN"
else
	bin_dir="$work_dir/bin"
	mkdir -p "$bin_dir"
	GOBIN="$bin_dir" go install github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest
	togo_bin="$bin_dir/ba-togo"
	if [ ! -x "$togo_bin" ]; then
		echo "Installed ba-togo binary is missing or not executable: $togo_bin" >&2
		exit 1
	fi
fi

convert_package() {
	local pkg=$1
	local roots=$2
	shift 2
	local out_dir="$candidate_dir/$pkg"
	mkdir -p "$out_dir"

	"$togo_bin" convert \
		-i "$unzip_dir/DiffableCs/BlueArchive" \
		-o "$out_dir" \
		--roots "$roots" \
		--map "FlatData=github.com/arisu-archive/arona-flatbuffers/go/flatdata" \
		--target go-memorypack \
		-m "github.com/arisu-archive/arona-dao"

	local required
	for required in "$@"; do
		if [ ! -f "$out_dir/$required" ] || [ -L "$out_dir/$required" ] || [ ! -s "$out_dir/$required" ]; then
			echo "Expected generated file missing or empty: $pkg/$required" >&2
			exit 1
		fi
	done

	local generated_list="$work_dir/${pkg}.generated"
	find "$out_dir" -mindepth 1 -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' -print0 > "$generated_list"
	if [ ! -s "$generated_list" ]; then
		echo "No generated Go files produced for package: $pkg" >&2
		exit 1
	fi

	gofmt -w "$out_dir"
}

preserve_package() {
	local pkg=$1
	local out_dir="$candidate_dir/$pkg"
	if [ ! -d "$pkg" ]; then
		return 0
	fi
	local list_file="$work_dir/${pkg}.entries"
	find "$pkg" -mindepth 1 -maxdepth 1 -print0 > "$list_file"
	local entry
	while IFS= read -r -d '' entry; do
		local name=${entry#"$pkg/"}
		if [ -f "$entry" ] && [ ! -L "$entry" ] && [[ "$name" == *.go ]] && [[ "$name" != *_test.go ]]; then
			continue
		fi
		if [ -e "$out_dir/$name" ] || [ -L "$out_dir/$name" ]; then
			echo "Preserved entry conflicts with generated output: $pkg/$name" >&2
			exit 1
		fi
		cp -RpP -- "$entry" "$out_dir/$name"
	done < "$list_file"
}

convert_package \
	battle \
	"MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO" \
	decode.go LogicEffectDAO.go SkillLogicDAO.go SkillVisualDAO.go

convert_package \
	stage \
	"MX.Logic.Battles.StageSaveData.StageSaveData" \
	decode.go StageSaveData.go

if should_lint; then
	golangci-lint fmt "$candidate_dir/battle" "$candidate_dir/stage"
fi

preserve_package battle
preserve_package stage

printf '%s' "$version" > "$candidate_dir/version.txt"

install_entry() {
	local name=$1
	if [ -e "$name" ] || [ -L "$name" ]; then
		mv "$name" "$backup_dir/$name"
	fi
	mv "$candidate_dir/$name" "$name"
}

swap_started=1
install_entry battle
install_entry stage

if should_lint; then
	golangci-lint run ./...
fi

install_entry version.txt
committed=1
