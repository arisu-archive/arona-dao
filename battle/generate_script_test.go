package battle_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type scriptFixture struct {
	repoDir  string
	binDir   string
	zipPath  string
	lintMark string
}

func writeExecFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatalf("write executable %s: %v", path, err)
	}
}

func snapshotDirGoFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	out := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
		if readErr != nil {
			t.Fatalf("read %s: %v", entry.Name(), readErr)
		}
		out[entry.Name()] = data
	}
	return out
}

func assertSnapshotsEqual(t *testing.T, want, got map[string][]byte) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("file count mismatch: got %d, want %d", len(got), len(want))
	}
	for name, wantBytes := range want {
		gotBytes, ok := got[name]
		if !ok {
			t.Fatalf("missing expected file %s", name)
		}
		if !bytes.Equal(wantBytes, gotBytes) {
			t.Fatalf("file %s content changed unexpectedly", name)
		}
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

func newScriptFixture(t *testing.T) scriptFixture {
	t.Helper()

	root := t.TempDir()
	repoDir := filepath.Join(root, "repo")
	binDir := filepath.Join(root, "bin")
	for _, dir := range []string{filepath.Join(repoDir, "scripts"), filepath.Join(repoDir, "battle"), binDir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	scriptBytes, err := os.ReadFile(filepath.Join("..", "scripts", "generate.sh"))
	if err != nil {
		t.Fatalf("read real scripts/generate.sh: %v", err)
	}
	writeExecFile(t, filepath.Join(repoDir, "scripts", "generate.sh"), string(scriptBytes))

	initialFiles := map[string]string{
		"decode.go":         "package battle\n// prior-decode\n",
		"LogicEffectDAO.go": "package battle\n",
		"SkillLogicDAO.go":  "package battle\n",
		"SkillVisualDAO.go": "package battle\n",
		"ObsoleteDAO.go":    "package battle\ntype ObsoleteDAO struct{}\n",
		"smoke_test.go":     "package battle_test\n// preserved-handwritten-test\n",
	}
	for name, body := range initialFiles {
		if writeErr := os.WriteFile(filepath.Join(repoDir, "battle", name), []byte(body), 0o600); writeErr != nil {
			t.Fatalf("write initial %s: %v", name, writeErr)
		}
	}
	if writeErr := os.WriteFile(filepath.Join(repoDir, "version.txt"), []byte("1.96.484092"), 0o600); writeErr != nil {
		t.Fatalf("write initial version.txt: %v", writeErr)
	}

	zipPath := filepath.Join(root, "decompiled.zip")
	writeFixtureZip(t, zipPath)

	writeExecFile(t, filepath.Join(binDir, "ba-togo"), `#!/usr/bin/env bash
set -euo pipefail
while [ "$1" != "-o" ]; do shift; done
out="$2"
mkdir -p "$out"
printf 'package battle\n// regenerated-decode\n' > "$out/decode.go"
printf 'package battle\n' > "$out/LogicEffectDAO.go"
printf 'package battle\n' > "$out/SkillLogicDAO.go"
printf 'package battle\n' > "$out/SkillVisualDAO.go"
if [ "${FAIL_CONVERTER:-0}" = "1" ]; then
	exit 22
fi
`)

	lintMark := filepath.Join(root, "lint.called")
	writeExecFile(t, filepath.Join(binDir, "golangci-lint"), `#!/usr/bin/env bash
set -euo pipefail
printf 'called\n' > "$LINT_MARK"
if [ "${FAIL_LINT:-0}" = "1" ]; then
	exit 23
fi
`)

	return scriptFixture{
		repoDir:  repoDir,
		binDir:   binDir,
		zipPath:  zipPath,
		lintMark: lintMark,
	}
}

func (f scriptFixture) run(t *testing.T, extraEnv []string) (int, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), filepath.Join(f.repoDir, "scripts", "generate.sh"), "com.nexon.bluearchive", "1.96.484093")
	cmd.Dir = f.repoDir
	env := append([]string{}, os.Environ()...)
	env = append(env,
		"PATH="+f.binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"BA_TOGO_BIN="+filepath.Join(f.binDir, "ba-togo"),
		"DECOMPILED_ZIP="+f.zipPath,
		"LINT_MARK="+f.lintMark,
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

func TestGenerateScriptConverterFailurePreservesState(t *testing.T) {
	t.Parallel()

	fx := newScriptFixture(t)
	beforeFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
	beforeVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read before version: %v", err)
	}

	code, out := fx.run(t, []string{"FAIL_CONVERTER=1", "SKIP_LINT=0"})
	if code != 22 {
		t.Fatalf("exit code = %d, want 22 (output=%s)", code, out)
	}
	if _, statErr := os.Stat(fx.lintMark); !os.IsNotExist(statErr) {
		t.Fatal("golangci-lint was invoked despite converter failure")
	}

	afterFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
	afterVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read after version: %v", err)
	}
	assertSnapshotsEqual(t, beforeFiles, afterFiles)
	if !bytes.Equal(beforeVer, afterVer) {
		t.Fatalf("version.txt = %q, want %q", afterVer, beforeVer)
	}
}

func TestGenerateScriptLintFailureRestoresState(t *testing.T) {
	t.Parallel()

	fx := newScriptFixture(t)
	beforeFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
	beforeVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read before version: %v", err)
	}

	code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
	if code != 23 {
		t.Fatalf("exit code = %d, want 23 (output=%s)", code, out)
	}
	if _, statErr := os.Stat(fx.lintMark); statErr != nil {
		t.Fatalf("expected golangci-lint to be invoked: %v", statErr)
	}

	afterFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
	afterVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read after version: %v", err)
	}
	assertSnapshotsEqual(t, beforeFiles, afterFiles)
	if !bytes.Equal(beforeVer, afterVer) {
		t.Fatalf("version.txt = %q, want %q", afterVer, beforeVer)
	}
}

func TestGenerateScriptInstallFailuresRestoreState(t *testing.T) {
	t.Parallel()

	realMV, err := exec.LookPath("mv")
	if err != nil {
		t.Fatalf("locate mv: %v", err)
	}

	for _, failTarget := range []string{"battle", "version.txt"} {
		t.Run(failTarget, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			beforeFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
			beforeVer, readErr := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
			if readErr != nil {
				t.Fatalf("read before version: %v", readErr)
			}

			writeExecFile(t, filepath.Join(fx.binDir, "mv"), `#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -ge 2 ] && [ "${!#}" = "$FAIL_MV_TARGET" ] && [ "${1##*/}" != "battle.backup" ]; then
	exit 24
fi
exec "`+realMV+`" "$@"
`)

			code, out := fx.run(t, []string{"FAIL_MV_TARGET=" + failTarget, "SKIP_LINT=0"})
			if code != 24 {
				t.Fatalf("exit code = %d, want 24 (output=%s)", code, out)
			}

			afterFiles := snapshotDirGoFiles(t, filepath.Join(fx.repoDir, "battle"))
			afterVer, afterErr := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
			if afterErr != nil {
				t.Fatalf("read after version: %v", afterErr)
			}
			assertSnapshotsEqual(t, beforeFiles, afterFiles)
			if !bytes.Equal(beforeVer, afterVer) {
				t.Fatalf("version.txt = %q, want %q", afterVer, beforeVer)
			}
		})
	}
}

func assertSuccessfulRegen(t *testing.T, fx scriptFixture, beforeSmoke []byte) {
	t.Helper()
	if _, staleErr := os.Stat(filepath.Join(fx.repoDir, "battle", "ObsoleteDAO.go")); !os.IsNotExist(staleErr) {
		t.Fatal("ObsoleteDAO.go was not removed")
	}
	afterSmoke, smokeErr := os.ReadFile(filepath.Join(fx.repoDir, "battle", "smoke_test.go"))
	if smokeErr != nil {
		t.Fatalf("read after smoke_test.go: %v", smokeErr)
	}
	if !bytes.Equal(beforeSmoke, afterSmoke) {
		t.Fatal("smoke_test.go bytes changed across regeneration")
	}
	afterDecode, decodeErr := os.ReadFile(filepath.Join(fx.repoDir, "battle", "decode.go"))
	if decodeErr != nil {
		t.Fatalf("read after decode.go: %v", decodeErr)
	}
	if !bytes.Contains(afterDecode, []byte("regenerated-decode")) {
		t.Fatalf("decode.go was not updated: %q", afterDecode)
	}
	afterVer, verErr := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if verErr != nil {
		t.Fatalf("read after version.txt: %v", verErr)
	}
	if string(afterVer) != "1.96.484093" {
		t.Fatalf("version.txt = %q, want 1.96.484093", afterVer)
	}
}

func TestGenerateScriptSuccessAndSkipLint(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		skipLint string
		wantLint bool
	}{
		{name: "DefaultLint", skipLint: "0", wantLint: true},
		{name: "SkipLintCI", skipLint: "1", wantLint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			beforeSmoke, readErr := os.ReadFile(filepath.Join(fx.repoDir, "battle", "smoke_test.go"))
			if readErr != nil {
				t.Fatalf("read before smoke_test.go: %v", readErr)
			}

			code, out := fx.run(t, []string{"SKIP_LINT=" + tc.skipLint})
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (output=%s)", code, out)
			}

			_, lintErr := os.Stat(fx.lintMark)
			if tc.wantLint && lintErr != nil {
				t.Fatalf("expected lint invocation, got err: %v", lintErr)
			}
			if !tc.wantLint && !os.IsNotExist(lintErr) {
				t.Fatal("lint was invoked despite SKIP_LINT=1")
			}

			assertSuccessfulRegen(t, fx, beforeSmoke)
		})
	}
}
