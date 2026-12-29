package battle_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	wantBattleRoots = "MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO"
	wantStageRoots  = "MX.Logic.Battles.StageSaveData.StageSaveData"
)

type treeEntry struct {
	kind   string
	data   []byte
	target string
}

type scriptFixture struct {
	repoDir     string
	binDir      string
	zipPath     string
	lintMark    string
	lintFmtMark string
	togoLog     string
}

func writeExecFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatalf("write executable %s: %v", path, err)
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}

func snapshotTree(t *testing.T, root string) map[string]treeEntry {
	t.Helper()
	out := make(map[string]treeEntry)
	walkSnapshot(t, root, "", out)
	return out
}

func walkSnapshot(t *testing.T, root, rel string, out map[string]treeEntry) {
	t.Helper()
	dir := root
	if rel != "" {
		dir = filepath.Join(root, filepath.FromSlash(rel))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	for _, entry := range entries {
		childRel := entry.Name()
		if rel != "" {
			childRel = rel + "/" + entry.Name()
		}
		recordTreeEntry(t, root, childRel, out)
	}
}

func recordTreeEntry(t *testing.T, root, childRel string, out map[string]treeEntry) {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(childRel))
	info, err := os.Lstat(fullPath)
	if err != nil {
		t.Fatalf("lstat %s: %v", fullPath, err)
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, linkErr := os.Readlink(fullPath)
		if linkErr != nil {
			t.Fatalf("readlink %s: %v", fullPath, linkErr)
		}
		out[childRel] = treeEntry{kind: "symlink", target: target}
	case info.IsDir():
		out[childRel] = treeEntry{kind: "dir"}
		walkSnapshot(t, root, childRel, out)
	default:
		data, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			t.Fatalf("read %s: %v", fullPath, readErr)
		}
		out[childRel] = treeEntry{kind: "file", data: data}
	}
}

func assertTreesEqual(t *testing.T, want, got map[string]treeEntry) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("tree entry count mismatch: got %d, want %d\nwant=%v\ngot=%v", len(got), len(want), sortedKeys(want), sortedKeys(got))
	}
	for path, wantEntry := range want {
		gotEntry, ok := got[path]
		if !ok {
			t.Fatalf("missing expected entry %s", path)
		}
		if wantEntry.kind != gotEntry.kind {
			t.Fatalf("entry %s kind = %q, want %q", path, gotEntry.kind, wantEntry.kind)
		}
		if wantEntry.kind == "symlink" && wantEntry.target != gotEntry.target {
			t.Fatalf("symlink %s target = %q, want %q", path, gotEntry.target, wantEntry.target)
		}
		if wantEntry.kind == "file" && !bytes.Equal(wantEntry.data, gotEntry.data) {
			t.Fatalf("file %s content changed unexpectedly: got %q, want %q", path, gotEntry.data, wantEntry.data)
		}
	}
}

func sortedKeys(m map[string]treeEntry) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func findEntriesWithPrefix(t *testing.T, dir, prefix string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	var matched []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			matched = append(matched, entry.Name())
		}
	}
	return matched
}

func assertNoTxDirs(t *testing.T, repoDir string) {
	t.Helper()
	if dirs := findEntriesWithPrefix(t, repoDir, ".generate-tx."); len(dirs) != 0 {
		t.Fatalf("leftover transaction directories in repo root: %v", dirs)
	}
}

func writeFixtureZip(t *testing.T, zipPath string) {
	t.Helper()
	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(zipFile)
	entry, err := zw.Create("DiffableCs/BlueArchive/MX/Fixture.cs")
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, writeErr := entry.Write([]byte("// fixture\n")); writeErr != nil {
		t.Fatalf("write zip entry: %v", writeErr)
	}
	if closeErr := zw.Close(); closeErr != nil {
		t.Fatalf("close zip writer: %v", closeErr)
	}
	if closeErr := zipFile.Close(); closeErr != nil {
		t.Fatalf("close zip file: %v", closeErr)
	}
}

func stubBaTogoScript() string {
	return `#!/usr/bin/env bash
set -euo pipefail
in_dir=""
out_dir=""
roots=""
while [ "$#" -gt 0 ]; do
	case "$1" in
		-i) in_dir="$2"; shift 2 ;;
		-o) out_dir="$2"; shift 2 ;;
		--roots) roots="$2"; shift 2 ;;
		*) shift ;;
	esac
done
if [ ! -f "$in_dir/MX/Fixture.cs" ]; then
	echo "missing extracted fixture in $in_dir" >&2
	exit 21
fi
pkg=$(basename "$out_dir")
if [ -n "${TOGO_LOG:-}" ]; then
	printf '%s|%s|%s\n' "$pkg" "$roots" "$in_dir" >> "$TOGO_LOG"
fi
mkdir -p "$out_dir"
if [ "$pkg" = "battle" ]; then
	if [ "${FAIL_CONVERTER:-0}" = "1" ] || [ "${FAIL_BATTLE_CONVERTER:-0}" = "1" ]; then
		exit 22
	fi
	if [ "${EMPTY_BATTLE_OUTPUT:-0}" = "1" ]; then
		exit 0
	fi
	printf 'package   battle\n// regenerated-battle-decode\n' > "$out_dir/decode.go"
	printf 'package   battle\n' > "$out_dir/LogicEffectDAO.go"
	printf 'package   battle\n' > "$out_dir/SkillLogicDAO.go"
	if [ "${OMIT_BATTLE_REQUIRED:-0}" != "1" ]; then
		if [ "${ZERO_BATTLE_REQUIRED:-0}" = "1" ]; then
			: > "$out_dir/SkillVisualDAO.go"
		else
			printf 'package   battle\n' > "$out_dir/SkillVisualDAO.go"
		fi
	fi
elif [ "$pkg" = "stage" ]; then
	if [ "${FAIL_STAGE_CONVERTER:-0}" = "1" ]; then
		exit 25
	fi
	if [ "${EMPTY_STAGE_OUTPUT:-0}" = "1" ]; then
		exit 0
	fi
	printf 'package   stage\n// regenerated-stage-decode\n' > "$out_dir/decode.go"
	if [ "${OMIT_STAGE_REQUIRED:-0}" != "1" ]; then
		if [ "${ZERO_STAGE_REQUIRED:-0}" = "1" ]; then
			: > "$out_dir/StageSaveData.go"
		else
			printf 'package   stage\n' > "$out_dir/StageSaveData.go"
		fi
	fi
else
	echo "unexpected output package: $pkg" >&2
	exit 26
fi
`
}

func stubGolangciLintScript() string {
	return `#!/usr/bin/env bash
set -euo pipefail
subcmd="${1:-}"
shift || true
for arg in "$@"; do
	if [ "$arg" = "--fix" ]; then
		echo "forbidden --fix flag passed to golangci-lint $subcmd" >&2
		exit 39
	fi
done
case "$subcmd" in
	fmt)
		if [ "$#" -lt 2 ]; then
			echo "expected battle and stage dirs for golangci-lint fmt, got $#" >&2
			exit 40
		fi
		if ! grep -Fq "prior-battle-decode" battle/decode.go; then
			echo "live battle was modified before golangci-lint fmt" >&2
			exit 41
		fi
		if [ -f stage/decode.go ] && ! grep -Fq "prior-stage-decode" stage/decode.go; then
			echo "live stage was modified before golangci-lint fmt" >&2
			exit 42
		fi
		if [ "$(cat version.txt)" != "1.96.484092" ]; then
			echo "live version.txt was modified before golangci-lint fmt" >&2
			exit 43
		fi
		for dir in "$@"; do
			if [ ! -d "$dir" ] || [ -L "$dir" ]; then
				echo "fmt target is not a real directory: $dir" >&2
				exit 44
			fi
			while IFS= read -r -d '' item; do
				base=$(basename "$item")
				if [ -L "$item" ] || [ ! -f "$item" ] || [[ "$base" != *.go ]] || [[ "$base" == *_test.go ]]; then
					echo "non-generated or preserved entry exposed to fmt: $item" >&2
					exit 45
				fi
			done < <(find "$dir" -mindepth 1 -print0)
		done
		printf 'fmt\n' > "$LINT_FMT_MARK"
		if [ "${FAIL_LINT_FMT:-0}" = "1" ]; then
			exit 28
		fi
		;;
	run)
		if ! grep -Fq "regenerated-battle-decode" battle/decode.go; then
			echo "expected new battle to be live during golangci-lint run" >&2
			exit 46
		fi
		if ! grep -Fq "regenerated-stage-decode" stage/decode.go; then
			echo "expected new stage to be live during golangci-lint run" >&2
			exit 47
		fi
		if [ "$(cat version.txt)" != "1.96.484092" ]; then
			echo "expected old version.txt to be live during golangci-lint run" >&2
			exit 48
		fi
		printf 'run\n' > "$LINT_MARK"
		if [ "${FAIL_LINT:-0}" = "1" ]; then
			exit 23
		fi
		;;
	*)
		echo "unexpected golangci-lint subcommand: $subcmd" >&2
		exit 38
		;;
esac
`
}

func newScriptFixture(t *testing.T) scriptFixture {
	t.Helper()

	root := t.TempDir()
	repoDir := filepath.Join(root, "repo")
	binDir := filepath.Join(root, "bin")
	for _, dir := range []string{
		filepath.Join(repoDir, "scripts"),
		filepath.Join(repoDir, "battle"),
		filepath.Join(repoDir, "stage"),
		binDir,
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	scriptBytes, err := os.ReadFile(filepath.Join("..", "scripts", "generate.sh"))
	if err != nil {
		t.Fatalf("read real scripts/generate.sh: %v", err)
	}
	writeExecFile(t, filepath.Join(repoDir, "scripts", "generate.sh"), string(scriptBytes))

	battleFiles := map[string]string{
		"decode.go":         "package battle\n// prior-battle-decode\n",
		"LogicEffectDAO.go": "package battle\n",
		"SkillLogicDAO.go":  "package battle\n",
		"SkillVisualDAO.go": "package battle\n",
		"ObsoleteDAO.go":    "package battle\ntype ObsoleteDAO struct{}\n",
		"smoke_test.go":     "package battle_test\n// preserved-battle-test\n",
	}
	for name, body := range battleFiles {
		writeFile(t, filepath.Join(repoDir, "battle", name), []byte(body))
	}

	stageFiles := map[string]string{
		"decode.go":           "package stage\n// prior-stage-decode\n",
		"StageSaveData.go":    "package stage\n",
		"ObsoleteStageDAO.go": "package stage\ntype ObsoleteStageDAO struct{}\n",
		"smoke_test.go":       "package stage_test\n// preserved-stage-test\n",
	}
	for name, body := range stageFiles {
		writeFile(t, filepath.Join(repoDir, "stage", name), []byte(body))
	}

	writeFile(t, filepath.Join(repoDir, "version.txt"), []byte("1.96.484092"))

	zipPath := filepath.Join(root, "decompiled.zip")
	writeFixtureZip(t, zipPath)

	writeExecFile(t, filepath.Join(binDir, "ba-togo"), stubBaTogoScript())
	writeExecFile(t, filepath.Join(binDir, "golangci-lint"), stubGolangciLintScript())

	return scriptFixture{
		repoDir:     repoDir,
		binDir:      binDir,
		zipPath:     zipPath,
		lintMark:    filepath.Join(root, "lint.run.called"),
		lintFmtMark: filepath.Join(root, "lint.fmt.called"),
		togoLog:     filepath.Join(root, "togo.log"),
	}
}

func filteredBaseEnv() []string {
	raw := os.Environ()
	out := make([]string, 0, len(raw))
	for _, entry := range raw {
		if strings.HasPrefix(entry, "BA_TOGO_BIN=") ||
			strings.HasPrefix(entry, "DECOMPILED_ZIP=") ||
			strings.HasPrefix(entry, "SKIP_LINT=") {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func (f scriptFixture) runArgs(t *testing.T, args, extraEnv []string) (int, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), filepath.Join(f.repoDir, "scripts", "generate.sh"), args...)
	cmd.Dir = f.repoDir
	env := filteredBaseEnv()
	env = append(env,
		"PATH="+f.binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"BA_TOGO_BIN="+filepath.Join(f.binDir, "ba-togo"),
		"DECOMPILED_ZIP="+f.zipPath,
		"LINT_MARK="+f.lintMark,
		"LINT_FMT_MARK="+f.lintFmtMark,
		"TOGO_LOG="+f.togoLog,
	)
	env = append(env, extraEnv...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(out)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), string(out)
	}
	t.Fatalf("unexpected exec error: %v (%s)", err, string(out))
	return -1, string(out)
}

func (f scriptFixture) run(t *testing.T, extraEnv []string) (int, string) {
	t.Helper()
	return f.runArgs(t, []string{"com.nexon.bluearchive", "1.96.484093"}, extraEnv)
}

func assertTogoInvocations(t *testing.T, logPath string) {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read togo log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("ba-togo invocation count = %d, want 2 (log=%q)", len(lines), string(data))
	}
	battleParts := strings.Split(lines[0], "|")
	stageParts := strings.Split(lines[1], "|")
	if len(battleParts) != 3 || len(stageParts) != 3 {
		t.Fatalf("unexpected togo log format: %q", string(data))
	}
	if battleParts[0] != "battle" || battleParts[1] != wantBattleRoots {
		t.Fatalf("battle invocation = %q, want pkg=battle roots=%q", lines[0], wantBattleRoots)
	}
	if stageParts[0] != "stage" || stageParts[1] != wantStageRoots {
		t.Fatalf("stage invocation = %q, want pkg=stage roots=%q", lines[1], wantStageRoots)
	}
	if battleParts[2] == "" || battleParts[2] != stageParts[2] {
		t.Fatalf("expected single extraction dir shared by battle (%q) and stage (%q)", battleParts[2], stageParts[2])
	}
}

func assertSuccessfulRegen(t *testing.T, fx scriptFixture, beforeBattleSmoke, beforeStageSmoke []byte) {
	t.Helper()
	for _, obsolete := range []string{
		filepath.Join(fx.repoDir, "battle", "ObsoleteDAO.go"),
		filepath.Join(fx.repoDir, "stage", "ObsoleteStageDAO.go"),
	} {
		if _, staleErr := os.Stat(obsolete); !os.IsNotExist(staleErr) {
			t.Fatalf("obsolete file was not removed: %s", obsolete)
		}
	}

	assertPreservedBytes(t, filepath.Join(fx.repoDir, "battle", "smoke_test.go"), beforeBattleSmoke)
	if beforeStageSmoke != nil {
		assertPreservedBytes(t, filepath.Join(fx.repoDir, "stage", "smoke_test.go"), beforeStageSmoke)
	}

	assertFileContains(t, filepath.Join(fx.repoDir, "battle", "decode.go"), "package battle\n\n// regenerated-battle-decode")
	assertFileContains(t, filepath.Join(fx.repoDir, "stage", "decode.go"), "package stage\n\n// regenerated-stage-decode")
	assertFileContains(t, filepath.Join(fx.repoDir, "stage", "StageSaveData.go"), "package stage")

	afterVer, verErr := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if verErr != nil {
		t.Fatalf("read after version.txt: %v", verErr)
	}
	if string(afterVer) != "1.96.484093" {
		t.Fatalf("version.txt = %q, want 1.96.484093", afterVer)
	}

	assertTogoInvocations(t, fx.togoLog)
	assertNoTxDirs(t, fx.repoDir)
}

func assertPreservedBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("file %s bytes changed across regeneration", path)
	}
}

func assertFileContains(t *testing.T, path, substr string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !bytes.Contains(data, []byte(substr)) {
		t.Fatalf("file %s = %q, want substring %q", path, data, substr)
	}
}

func assertLintInvoked(t *testing.T, fx scriptFixture, wantLint bool) {
	t.Helper()
	_, fmtErr := os.Stat(fx.lintFmtMark)
	_, runErr := os.Stat(fx.lintMark)
	if wantLint {
		if fmtErr != nil {
			t.Fatalf("expected golangci-lint fmt invocation, got err: %v", fmtErr)
		}
		if runErr != nil {
			t.Fatalf("expected golangci-lint run invocation, got err: %v", runErr)
		}
		return
	}
	if !os.IsNotExist(fmtErr) {
		t.Fatal("golangci-lint fmt was invoked unexpectedly")
	}
	if !os.IsNotExist(runErr) {
		t.Fatal("golangci-lint run was invoked unexpectedly")
	}
}

func TestGenerateScriptConverterFailurePreservesState(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		env      string
		wantCode int
	}{
		{name: "BattleFail", env: "FAIL_CONVERTER=1", wantCode: 22},
		{name: "StageFail", env: "FAIL_STAGE_CONVERTER=1", wantCode: 25},
		{name: "EmptyBattleOutput", env: "EMPTY_BATTLE_OUTPUT=1", wantCode: 1},
		{name: "EmptyStageOutput", env: "EMPTY_STAGE_OUTPUT=1", wantCode: 1},
		{name: "MissingBattleRequired", env: "OMIT_BATTLE_REQUIRED=1", wantCode: 1},
		{name: "MissingStageRequired", env: "OMIT_STAGE_REQUIRED=1", wantCode: 1},
		{name: "ZeroByteBattleRequired", env: "ZERO_BATTLE_REQUIRED=1", wantCode: 1},
		{name: "ZeroByteStageRequired", env: "ZERO_STAGE_REQUIRED=1", wantCode: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			before := snapshotTree(t, fx.repoDir)

			code, out := fx.run(t, []string{tc.env, "SKIP_LINT=0"})
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (output=%s)", code, tc.wantCode, out)
			}
			assertLintInvoked(t, fx, false)

			after := snapshotTree(t, fx.repoDir)
			assertTreesEqual(t, before, after)
		})
	}
}

func TestGenerateScriptLintFailureRestoresState(t *testing.T) {
	t.Parallel()

	for _, removeStage := range []bool{false, true} {
		name := "ExistingStage"
		if removeStage {
			name = "MissingStage"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			if removeStage {
				if err := os.RemoveAll(filepath.Join(fx.repoDir, "stage")); err != nil {
					t.Fatalf("remove initial stage: %v", err)
				}
			}
			before := snapshotTree(t, fx.repoDir)

			code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
			if code != 23 {
				t.Fatalf("exit code = %d, want 23 (output=%s)", code, out)
			}
			assertLintInvoked(t, fx, true)

			after := snapshotTree(t, fx.repoDir)
			assertTreesEqual(t, before, after)
		})
	}
}

func writeInstallFailMVShim(t *testing.T, realMV, binDir, failSrcGlob string) {
	t.Helper()
	writeExecFile(t, filepath.Join(binDir, "mv"), `#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -eq 2 ]; then
	case "$1" in
		`+failSrcGlob+`)
			case "$2" in
				$FAIL_MV_DST)
					if [ -n "${MV_OBSERVED:-}" ]; then
						if ! grep -Fq "regenerated-battle-decode" battle/decode.go; then
							echo "expected new battle live before stage install failure" >&2
							exit 45
						fi
						if [ "$(cat version.txt)" != "1.96.484092" ]; then
							echo "expected old version.txt live before stage install failure" >&2
							exit 45
						fi
						printf 'new_battle+old_version\n' > "$MV_OBSERVED"
					fi
					exit 24
					;;
			esac
			;;
	esac
fi
exec "`+realMV+`" "$@"
`)
}

func TestGenerateScriptInstallFailuresRestoreState(t *testing.T) {
	t.Parallel()

	realMV, err := exec.LookPath("mv")
	if err != nil {
		t.Fatalf("locate mv: %v", err)
	}

	cases := []struct {
		name           string
		removeStage    bool
		failSrcGlob    string
		failDst        string
		verifyLiveStep bool
	}{
		{name: "battle", failSrcGlob: "*/candidate/battle", failDst: "battle"},
		{name: "stage_backup", failSrcGlob: "stage", failDst: "*/backup/stage", verifyLiveStep: true},
		{name: "stage", failSrcGlob: "*/candidate/stage", failDst: "stage", verifyLiveStep: true},
		{name: "stage_missing", removeStage: true, failSrcGlob: "*/candidate/stage", failDst: "stage", verifyLiveStep: true},
		{name: "version.txt", failSrcGlob: "*/candidate/version.txt", failDst: "version.txt"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			if tc.removeStage {
				if rmErr := os.RemoveAll(filepath.Join(fx.repoDir, "stage")); rmErr != nil {
					t.Fatalf("remove initial stage: %v", rmErr)
				}
			}
			before := snapshotTree(t, fx.repoDir)
			writeInstallFailMVShim(t, realMV, fx.binDir, tc.failSrcGlob)

			env := []string{"SKIP_LINT=0", "FAIL_MV_DST=" + tc.failDst}
			observedPath := ""
			if tc.verifyLiveStep {
				observedPath = filepath.Join(t.TempDir(), "mv.observed")
				env = append(env, "MV_OBSERVED="+observedPath)
			}

			code, out := fx.run(t, env)
			if code != 24 {
				t.Fatalf("exit code = %d, want 24 (output=%s)", code, out)
			}
			if observedPath != "" {
				assertFileContains(t, observedPath, "new_battle+old_version")
			}

			after := snapshotTree(t, fx.repoDir)
			assertTreesEqual(t, before, after)
		})
	}
}

func prepareStageSmoke(t *testing.T, repoDir string, removeStage bool) []byte {
	t.Helper()
	if removeStage {
		if err := os.RemoveAll(filepath.Join(repoDir, "stage")); err != nil {
			t.Fatalf("remove initial stage: %v", err)
		}
		return nil
	}
	data, err := os.ReadFile(filepath.Join(repoDir, "stage", "smoke_test.go"))
	if err != nil {
		t.Fatalf("read before stage/smoke_test.go: %v", err)
	}
	return data
}

func TestGenerateScriptSuccessAndSkipLint(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		args        []string
		skipLint    string
		wantLint    bool
		removeStage bool
	}{
		{name: "DefaultLint", args: []string{"com.nexon.bluearchive", "1.96.484093"}, skipLint: "0", wantLint: true},
		{name: "SkipLintCI", args: []string{"com.nexon.bluearchive", "1.96.484093"}, skipLint: "1", wantLint: false},
		{name: "SkipLintTrue", args: []string{"com.nexon.bluearchive", "1.96.484093"}, skipLint: "true", wantLint: false},
		{name: "OneArgDefaultPackage", args: []string{"1.96.484093"}, skipLint: "1", wantLint: false},
		{name: "MissingStageCreatesStage", args: []string{"com.nexon.bluearchive", "1.96.484093"}, skipLint: "0", wantLint: true, removeStage: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			beforeBattleSmoke, readErr := os.ReadFile(filepath.Join(fx.repoDir, "battle", "smoke_test.go"))
			if readErr != nil {
				t.Fatalf("read before battle/smoke_test.go: %v", readErr)
			}
			beforeStageSmoke := prepareStageSmoke(t, fx.repoDir, tc.removeStage)

			code, out := fx.runArgs(t, tc.args, []string{"SKIP_LINT=" + tc.skipLint})
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (output=%s)", code, out)
			}

			assertLintInvoked(t, fx, tc.wantLint)
			assertSuccessfulRegen(t, fx, beforeBattleSmoke, beforeStageSmoke)
		})
	}
}

func writeFixtureInputs(t *testing.T, pkgDir, externalDir string) map[string][]byte {
	t.Helper()
	fixtures := map[string][]byte{
		"testdata/attack.json":             []byte("2\n"),
		"testdata/extra samples/nested.go": []byte("package fixture\n"),
		"golden.txt":                       []byte("test\x00bytes"),
		".fixture":                         []byte("preserve me"),
	}
	for rel, data := range fixtures {
		dst := filepath.Join(pkgDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatalf("mkdir fixture %s: %v", rel, err)
		}
		writeFile(t, dst, data)
	}
	if err := os.MkdirAll(filepath.Join(pkgDir, "testdata", "empty_dir"), 0o750); err != nil {
		t.Fatalf("mkdir empty_dir: %v", err)
	}
	if err := os.Symlink(externalDir, filepath.Join(pkgDir, "testdata", "ext_link")); err != nil {
		t.Fatalf("create fixture symlink: %v", err)
	}
	return fixtures
}

func assertFixtureInputsPreserved(t *testing.T, pkgDir, externalDir string, fixtures map[string][]byte) {
	t.Helper()
	for rel, want := range fixtures {
		got, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read preserved fixture %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("fixture %s = %q, want %q", rel, got, want)
		}
	}
	emptyInfo, err := os.Stat(filepath.Join(pkgDir, "testdata", "empty_dir"))
	if err != nil || !emptyInfo.IsDir() {
		t.Fatalf("empty_dir not preserved in %s: err=%v", pkgDir, err)
	}
	linkPath := filepath.Join(pkgDir, "testdata", "ext_link")
	info, err := os.Lstat(linkPath)
	if err != nil {
		t.Fatalf("lstat symlink %s: %v", linkPath, err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s was dereferenced instead of preserved as a symlink", linkPath)
	}
	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("readlink %s: %v", linkPath, err)
	}
	if target != externalDir {
		t.Fatalf("symlink target = %q, want %q", target, externalDir)
	}
}

func TestGenerateScriptPreservesFixturesAndSymlinks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		skipLint string
		wantLint bool
	}{
		{name: "Normal", skipLint: "0", wantLint: true},
		{name: "SkipLint", skipLint: "1", wantLint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			battleDir := filepath.Join(fx.repoDir, "battle")
			stageDir := filepath.Join(fx.repoDir, "stage")
			externalDir := t.TempDir()
			writeFile(t, filepath.Join(externalDir, "secret.txt"), []byte("external\n"))

			battleFixtures := writeFixtureInputs(t, battleDir, externalDir)
			stageFixtures := writeFixtureInputs(t, stageDir, externalDir)
			beforeBattleSmoke, err := os.ReadFile(filepath.Join(battleDir, "smoke_test.go"))
			if err != nil {
				t.Fatalf("read before battle/smoke_test.go: %v", err)
			}
			beforeStageSmoke, err := os.ReadFile(filepath.Join(stageDir, "smoke_test.go"))
			if err != nil {
				t.Fatalf("read before stage/smoke_test.go: %v", err)
			}

			code, out := fx.run(t, []string{"SKIP_LINT=" + tc.skipLint})
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (output=%s)", code, out)
			}
			assertLintInvoked(t, fx, tc.wantLint)

			assertSuccessfulRegen(t, fx, beforeBattleSmoke, beforeStageSmoke)
			assertFixtureInputsPreserved(t, battleDir, externalDir, battleFixtures)
			assertFixtureInputsPreserved(t, stageDir, externalDir, stageFixtures)
			assertPreservedBytes(t, filepath.Join(externalDir, "secret.txt"), []byte("external\n"))
		})
	}
}

func TestGenerateScriptLintFailurePreservesFixtures(t *testing.T) {
	t.Parallel()

	fx := newScriptFixture(t)
	battleDir := filepath.Join(fx.repoDir, "battle")
	stageDir := filepath.Join(fx.repoDir, "stage")
	externalDir := t.TempDir()
	writeFile(t, filepath.Join(externalDir, "secret.txt"), []byte("external\n"))
	writeFixtureInputs(t, battleDir, externalDir)
	writeFixtureInputs(t, stageDir, externalDir)

	before := snapshotTree(t, fx.repoDir)

	code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
	if code != 23 {
		t.Fatalf("exit code = %d, want 23 (output=%s)", code, out)
	}

	after := snapshotTree(t, fx.repoDir)
	assertTreesEqual(t, before, after)
	assertPreservedBytes(t, filepath.Join(externalDir, "secret.txt"), []byte("external\n"))
}

func installConflictEntry(t *testing.T, kind, conflictPath, externalFile string) {
	t.Helper()
	if err := os.Remove(conflictPath); err != nil {
		t.Fatalf("remove initial %s: %v", conflictPath, err)
	}
	writeFile(t, externalFile, []byte("external-secret\n"))
	if kind == "symlink" {
		if err := os.Symlink(externalFile, conflictPath); err != nil {
			t.Fatalf("create conflicting symlink: %v", err)
		}
		return
	}
	if err := os.MkdirAll(conflictPath, 0o750); err != nil {
		t.Fatalf("create conflicting dir: %v", err)
	}
	writeFile(t, filepath.Join(conflictPath, "keep.txt"), []byte("keep\n"))
}

func TestGenerateScriptConflictWithGeneratedModelFailsCleanly(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		pkg  string
		file string
		kind string
	}{
		{name: "battle_symlink", pkg: "battle", file: "LogicEffectDAO.go", kind: "symlink"},
		{name: "battle_directory", pkg: "battle", file: "LogicEffectDAO.go", kind: "directory"},
		{name: "stage_symlink", pkg: "stage", file: "StageSaveData.go", kind: "symlink"},
		{name: "stage_directory", pkg: "stage", file: "StageSaveData.go", kind: "directory"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			conflictPath := filepath.Join(fx.repoDir, tc.pkg, tc.file)
			externalFile := filepath.Join(t.TempDir(), "external.txt")
			installConflictEntry(t, tc.kind, conflictPath, externalFile)

			before := snapshotTree(t, fx.repoDir)

			code, out := fx.run(t, []string{"SKIP_LINT=1"})
			if code == 0 {
				t.Fatalf("expected non-zero exit on %s conflict, got 0 (output=%s)", tc.name, out)
			}
			if !strings.Contains(out, "conflicts with generated output") {
				t.Fatalf("expected conflict diagnostic in output, got: %s", out)
			}

			after := snapshotTree(t, fx.repoDir)
			assertTreesEqual(t, before, after)
			assertPreservedBytes(t, externalFile, []byte("external-secret\n"))
		})
	}
}

func replaceRootWithBadKind(t *testing.T, rootPath, kind, externalDir string) {
	t.Helper()
	if err := os.RemoveAll(rootPath); err != nil {
		t.Fatalf("remove %s: %v", rootPath, err)
	}
	switch kind {
	case "file":
		writeFile(t, rootPath, []byte("not-a-dir\n"))
	case "symlink":
		if err := os.Symlink(externalDir, rootPath); err != nil {
			t.Fatalf("symlink %s: %v", rootPath, err)
		}
	case "broken_symlink":
		if err := os.Symlink(filepath.Join(externalDir, "missing"), rootPath); err != nil {
			t.Fatalf("broken symlink %s: %v", rootPath, err)
		}
	default:
		t.Fatalf("unknown bad root kind: %s", kind)
	}
}

func TestGenerateScriptNonDirectoryRootRejected(t *testing.T) {
	t.Parallel()

	cases := []struct {
		pkg  string
		kind string
	}{
		{pkg: "battle", kind: "file"},
		{pkg: "battle", kind: "symlink"},
		{pkg: "battle", kind: "broken_symlink"},
		{pkg: "stage", kind: "file"},
		{pkg: "stage", kind: "symlink"},
		{pkg: "stage", kind: "broken_symlink"},
	}

	for _, tc := range cases {
		t.Run(tc.pkg+"_"+tc.kind, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			externalDir := t.TempDir()
			writeFile(t, filepath.Join(externalDir, "secret.txt"), []byte("keep-external\n"))
			replaceRootWithBadKind(t, filepath.Join(fx.repoDir, tc.pkg), tc.kind, externalDir)

			before := snapshotTree(t, fx.repoDir)

			code, out := fx.run(t, []string{"SKIP_LINT=1"})
			if code == 0 {
				t.Fatalf("expected non-zero exit for non-directory root %s (%s), got 0 (output=%s)", tc.pkg, tc.kind, out)
			}
			if !strings.Contains(out, "Refusing to replace non-directory root") {
				t.Fatalf("expected non-directory root diagnostic, got: %s", out)
			}

			after := snapshotTree(t, fx.repoDir)
			assertTreesEqual(t, before, after)
			assertPreservedBytes(t, filepath.Join(externalDir, "secret.txt"), []byte("keep-external\n"))
		})
	}
}

func TestGenerateScriptRestoreFailurePreservesBackup(t *testing.T) {
	t.Parallel()

	realMV, err := exec.LookPath("mv")
	if err != nil {
		t.Fatalf("locate mv: %v", err)
	}

	fx := newScriptFixture(t)
	beforeBattle := snapshotTree(t, filepath.Join(fx.repoDir, "battle"))
	beforeStage := snapshotTree(t, filepath.Join(fx.repoDir, "stage"))
	beforeVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read before version.txt: %v", err)
	}

	writeExecFile(t, filepath.Join(fx.binDir, "mv"), `#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -eq 2 ] && [ "$2" = "battle" ]; then
	case "$1" in
		*/backup/battle) exit 29 ;;
	esac
fi
exec "`+realMV+`" "$@"
`)

	code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
	if code != 23 {
		t.Fatalf("exit code = %d, want original failure code 23 (output=%s)", code, out)
	}

	txDirs := findEntriesWithPrefix(t, fx.repoDir, ".generate-tx.")
	if len(txDirs) != 1 {
		t.Fatalf("expected exactly 1 preserved transaction dir, got %v (output=%s)", txDirs, out)
	}
	txPath := filepath.Join(fx.repoDir, txDirs[0])
	if !strings.Contains(out, txDirs[0]) {
		t.Fatalf("expected preserved transaction dir %q in stderr output: %s", txDirs[0], out)
	}

	preservedBattle := snapshotTree(t, filepath.Join(txPath, "backup", "battle"))
	assertTreesEqual(t, beforeBattle, preservedBattle)

	afterStage := snapshotTree(t, filepath.Join(fx.repoDir, "stage"))
	assertTreesEqual(t, beforeStage, afterStage)
	assertPreservedBytes(t, filepath.Join(fx.repoDir, "version.txt"), beforeVer)
}

func TestGenerateScriptSingleGoInstallWhenUnset(t *testing.T) {
	t.Parallel()

	fx := newScriptFixture(t)
	beforeBattleSmoke, err := os.ReadFile(filepath.Join(fx.repoDir, "battle", "smoke_test.go"))
	if err != nil {
		t.Fatalf("read before battle/smoke_test.go: %v", err)
	}
	beforeStageSmoke, err := os.ReadFile(filepath.Join(fx.repoDir, "stage", "smoke_test.go"))
	if err != nil {
		t.Fatalf("read before stage/smoke_test.go: %v", err)
	}

	goInstallLog := filepath.Join(t.TempDir(), "go-install.log")
	realTogoStub := filepath.Join(fx.binDir, "ba-togo")
	writeExecFile(t, filepath.Join(fx.binDir, "go"), `#!/usr/bin/env bash
set -euo pipefail
if [ "${1:-}" != "install" ] || [ "${2:-}" != "github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest" ]; then
	echo "unexpected go invocation: $*" >&2
	exit 31
fi
if [ -z "${GOBIN:-}" ]; then
	echo "expected GOBIN to be set" >&2
	exit 32
fi
printf '%s\n' "$*" >> "$GO_INSTALL_LOG"
cp "`+realTogoStub+`" "$GOBIN/ba-togo"
chmod +x "$GOBIN/ba-togo"
`)

	code, out := fx.run(t, []string{
		"BA_TOGO_BIN=",
		"SKIP_LINT=1",
		"GO_INSTALL_LOG=" + goInstallLog,
	})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (output=%s)", code, out)
	}

	installLogBytes, err := os.ReadFile(goInstallLog)
	if err != nil {
		t.Fatalf("read go install log: %v", err)
	}
	installLines := strings.Split(strings.TrimSpace(string(installLogBytes)), "\n")
	if len(installLines) != 1 {
		t.Fatalf("go install invocation count = %d, want 1 (log=%q)", len(installLines), string(installLogBytes))
	}

	assertSuccessfulRegen(t, fx, beforeBattleSmoke, beforeStageSmoke)
}

func TestGenerateScriptUnreadablePackageFailsCleanly(t *testing.T) {
	t.Parallel()

	t.Run("UnreadableStageDir", func(t *testing.T) {
		t.Parallel()

		fx := newScriptFixture(t)
		stageDir := filepath.Join(fx.repoDir, "stage")
		writeFile(t, filepath.Join(stageDir, "keep.txt"), []byte("keep-stage\n"))
		before := snapshotTree(t, fx.repoDir)

		t.Cleanup(func() {
			_ = os.Chmod(stageDir, 0o750)
		})
		if err := os.Chmod(stageDir, 0o300); err != nil {
			t.Fatalf("chmod 0300 stage: %v", err)
		}
		if _, readErr := os.ReadDir(stageDir); readErr == nil {
			t.Skip("user bypasses directory read permissions")
		}

		code, out := fx.run(t, []string{"SKIP_LINT=0"})
		if chmodErr := os.Chmod(stageDir, 0o750); chmodErr != nil {
			t.Fatalf("restore stage mode: %v", chmodErr)
		}
		if code == 0 {
			t.Fatalf("expected non-zero exit on unreadable stage dir, got 0 (output=%s)", out)
		}
		if _, runErr := os.Stat(fx.lintMark); !os.IsNotExist(runErr) {
			t.Fatal("golangci-lint run was invoked despite stage listing failure")
		}

		after := snapshotTree(t, fx.repoDir)
		assertTreesEqual(t, before, after)
	})

	t.Run("FindIOError", func(t *testing.T) {
		t.Parallel()

		realFind, err := exec.LookPath("find")
		if err != nil {
			t.Fatalf("locate find: %v", err)
		}

		fx := newScriptFixture(t)
		writeFile(t, filepath.Join(fx.repoDir, "stage", "keep.txt"), []byte("keep-stage\n"))
		before := snapshotTree(t, fx.repoDir)

		writeExecFile(t, filepath.Join(fx.binDir, "find"), `#!/usr/bin/env bash
set -euo pipefail
if [ "${1:-}" = "stage" ]; then
	printf 'stage/smoke_test.go\0'
	echo "simulated find I/O error" >&2
	exit 19
fi
exec "`+realFind+`" "$@"
`)

		code, out := fx.run(t, []string{"SKIP_LINT=0"})
		if code != 19 {
			t.Fatalf("exit code = %d, want 19 (output=%s)", code, out)
		}
		if _, runErr := os.Stat(fx.lintMark); !os.IsNotExist(runErr) {
			t.Fatal("golangci-lint run was invoked despite find I/O error")
		}

		after := snapshotTree(t, fx.repoDir)
		assertTreesEqual(t, before, after)
	})
}

func assertSymlinkedTestOutcome(t *testing.T, fx scriptFixture, failVersion bool, before map[string]treeEntry) {
	t.Helper()
	if failVersion {
		assertTreesEqual(t, before, snapshotTree(t, fx.repoDir))
		return
	}
	assertNoTxDirs(t, fx.repoDir)
}

func runSymlinkedTestCase(t *testing.T, realMV string, failVersion bool) {
	t.Helper()

	unformatted := []byte("package stage_test\nimport(\n\"strings\"\n\"fmt\"\n)\nvar _ = fmt.Sprintf(strings.TrimSpace(\"a\"))\n")
	fx := newScriptFixture(t)
	externalFile := filepath.Join(t.TempDir(), "external_test.go")
	writeFile(t, externalFile, unformatted)
	linkPath := filepath.Join(fx.repoDir, "stage", "example_test.go")
	if linkErr := os.Symlink(externalFile, linkPath); linkErr != nil {
		t.Fatalf("create symlink %s: %v", linkPath, linkErr)
	}

	before := snapshotTree(t, fx.repoDir)
	env := []string{"SKIP_LINT=0"}
	wantCode := 0
	if failVersion {
		writeInstallFailMVShim(t, realMV, fx.binDir, "*/candidate/version.txt")
		env = append(env, "FAIL_MV_DST=version.txt")
		wantCode = 24
	}

	code, out := fx.run(t, env)
	if code != wantCode {
		t.Fatalf("exit code = %d, want %d (output=%s)", code, wantCode, out)
	}
	assertLintInvoked(t, fx, true)
	assertPreservedBytes(t, externalFile, unformatted)
	target, readLinkErr := os.Readlink(linkPath)
	if readLinkErr != nil || target != externalFile {
		t.Fatalf("symlink %s target = %q (err=%v), want %q", linkPath, target, readLinkErr, externalFile)
	}
	assertSymlinkedTestOutcome(t, fx, failVersion, before)
}

func TestGenerateScriptSymlinkedTestFileUntouchedByLint(t *testing.T) {
	t.Parallel()

	realMV, err := exec.LookPath("mv")
	if err != nil {
		t.Fatalf("locate mv: %v", err)
	}

	for _, tc := range []struct {
		name        string
		failVersion bool
	}{
		{name: "Success", failVersion: false},
		{name: "RollbackAfterVersionInstallFailure", failVersion: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runSymlinkedTestCase(t, realMV, tc.failVersion)
		})
	}
}

func TestGenerateScriptSetupFailureCleansTempDirs(t *testing.T) {
	t.Parallel()

	realMkdir, err := exec.LookPath("mkdir")
	if err != nil {
		t.Fatalf("locate mkdir: %v", err)
	}

	fx := newScriptFixture(t)
	customTmp := t.TempDir()
	before := snapshotTree(t, fx.repoDir)

	writeExecFile(t, filepath.Join(fx.binDir, "mkdir"), `#!/usr/bin/env bash
set -euo pipefail
for arg in "$@"; do
	case "$arg" in
		*/.generate-tx.*/candidate) exit 38 ;;
	esac
done
exec "`+realMkdir+`" "$@"
`)

	code, out := fx.run(t, []string{"TMPDIR=" + customTmp, "SKIP_LINT=1"})
	if code != 38 {
		t.Fatalf("exit code = %d, want 38 (output=%s)", code, out)
	}

	assertTreesEqual(t, before, snapshotTree(t, fx.repoDir))
	if leaked := findEntriesWithPrefix(t, customTmp, "arona-dao-gen."); len(leaked) != 0 {
		t.Fatalf("leaked work_dir in TMPDIR after setup failure: %v", leaked)
	}
}

func setupReadOnlyFixtureDir(t *testing.T, stageDir, externalRODir string) string {
	t.Helper()
	roDir := filepath.Join(stageDir, "testdata", "ro_dir")
	if err := os.MkdirAll(roDir, 0o750); err != nil {
		t.Fatalf("mkdir ro_dir: %v", err)
	}
	writeFile(t, filepath.Join(roDir, "readonly.txt"), []byte("immutable-fixture\n"))
	if err := os.Symlink(externalRODir, filepath.Join(stageDir, "testdata", "ext_ro_link")); err != nil {
		t.Fatalf("symlink ext_ro_link: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(roDir, 0o750)
		_ = os.Chmod(externalRODir, 0o750)
	})
	if err := os.Chmod(roDir, 0o555); err != nil {
		t.Fatalf("chmod 0555 ro_dir: %v", err)
	}
	if err := os.Chmod(externalRODir, 0o555); err != nil {
		t.Fatalf("chmod 0555 externalRODir: %v", err)
	}
	return roDir
}

func assertReadOnlyDirPerm(t *testing.T, dir string) {
	t.Helper()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat %s: %v", dir, err)
	}
	if info.Mode().Perm() != 0o555 {
		t.Fatalf("dir %s perm = %#o, want %#o", dir, info.Mode().Perm(), 0o555)
	}
}

func TestGenerateScriptReadOnlyFixtureDir(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		fx := newScriptFixture(t)
		externalRODir := t.TempDir()
		roDir := setupReadOnlyFixtureDir(t, filepath.Join(fx.repoDir, "stage"), externalRODir)

		code, out := fx.run(t, []string{"SKIP_LINT=0"})
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (output=%s)", code, out)
		}
		assertNoTxDirs(t, fx.repoDir)
		assertPreservedBytes(t, filepath.Join(roDir, "readonly.txt"), []byte("immutable-fixture\n"))
		assertReadOnlyDirPerm(t, roDir)
		assertReadOnlyDirPerm(t, externalRODir)
	})

	t.Run("LintFailureRollback", func(t *testing.T) {
		t.Parallel()

		fx := newScriptFixture(t)
		externalRODir := t.TempDir()
		roDir := setupReadOnlyFixtureDir(t, filepath.Join(fx.repoDir, "stage"), externalRODir)
		before := snapshotTree(t, fx.repoDir)

		code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
		if code != 23 {
			t.Fatalf("exit code = %d, want 23 (output=%s)", code, out)
		}
		assertNoTxDirs(t, fx.repoDir)
		assertTreesEqual(t, before, snapshotTree(t, fx.repoDir))
		assertReadOnlyDirPerm(t, roDir)
		assertReadOnlyDirPerm(t, externalRODir)
	})

	t.Run("CleanupTxDirFailureExitsNonZero", func(t *testing.T) {
		t.Parallel()

		realRM, err := exec.LookPath("rm")
		if err != nil {
			t.Fatalf("locate rm: %v", err)
		}

		fx := newScriptFixture(t)
		writeExecFile(t, filepath.Join(fx.binDir, "rm"), `#!/usr/bin/env bash
set -euo pipefail
for arg in "$@"; do
	case "$arg" in
		*/.generate-tx.*) exit 41 ;;
	esac
done
exec "`+realRM+`" "$@"
`)

		code, out := fx.run(t, []string{"SKIP_LINT=1"})
		if code == 0 {
			t.Fatalf("expected non-zero exit when deleting tx_dir fails, got 0 (output=%s)", out)
		}
		if !strings.Contains(out, "Failed to remove transaction directory") {
			t.Fatalf("expected tx_dir cleanup diagnostic, got: %s", out)
		}
	})
}

func TestGenerateScriptPreservationCopyFailurePreservesState(t *testing.T) {
	t.Parallel()

	realCP, err := exec.LookPath("cp")
	if err != nil {
		t.Fatalf("locate cp: %v", err)
	}

	fx := newScriptFixture(t)
	writeFile(t, filepath.Join(fx.repoDir, "stage", "keep.txt"), []byte("keep-me\n"))
	before := snapshotTree(t, fx.repoDir)

	writeExecFile(t, filepath.Join(fx.binDir, "cp"), `#!/usr/bin/env bash
set -euo pipefail
for arg in "$@"; do
	if [ "$arg" = "stage/keep.txt" ]; then
		echo "simulated cp failure on stage fixture" >&2
		exit 27
	fi
done
exec "`+realCP+`" "$@"
`)

	code, out := fx.run(t, []string{"SKIP_LINT=0"})
	if code != 27 {
		t.Fatalf("exit code = %d, want 27 (output=%s)", code, out)
	}
	if _, runErr := os.Stat(fx.lintMark); !os.IsNotExist(runErr) {
		t.Fatal("golangci-lint run was invoked despite preservation cp failure")
	}

	assertTreesEqual(t, before, snapshotTree(t, fx.repoDir))
}
