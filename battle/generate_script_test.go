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

func writeFixtureInputs(t *testing.T, battleDir, externalDir string) map[string][]byte {
	t.Helper()
	fixtures := map[string][]byte{
		"testdata/attack.json":             []byte("2\n"),
		"testdata/extra samples/nested.go": []byte("package fixture\n"),
		"golden.txt":                       []byte("test\x00bytes"),
		".fixture":                         []byte("preserve me"),
	}
	for rel, data := range fixtures {
		dst := filepath.Join(battleDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatalf("mkdir fixture %s: %v", rel, err)
		}
		if err := os.WriteFile(dst, data, 0o600); err != nil {
			t.Fatalf("write fixture %s: %v", rel, err)
		}
	}
	if err := os.Symlink(externalDir, filepath.Join(battleDir, "testdata", "ext_link")); err != nil {
		t.Fatalf("create fixture symlink: %v", err)
	}
	return fixtures
}

func assertFixtureInputsPreserved(t *testing.T, battleDir, externalDir string, fixtures map[string][]byte) {
	t.Helper()
	for rel, want := range fixtures {
		got, err := os.ReadFile(filepath.Join(battleDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read preserved fixture %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("fixture %s = %q, want %q", rel, got, want)
		}
	}
	linkPath := filepath.Join(battleDir, "testdata", "ext_link")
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
			externalDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(externalDir, "secret.txt"), []byte("external\n"), 0o600); err != nil {
				t.Fatalf("write external file: %v", err)
			}

			fixtures := writeFixtureInputs(t, battleDir, externalDir)
			beforeSmoke, err := os.ReadFile(filepath.Join(battleDir, "smoke_test.go"))
			if err != nil {
				t.Fatalf("read before smoke_test.go: %v", err)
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
			assertFixtureInputsPreserved(t, battleDir, externalDir, fixtures)
		})
	}
}

func TestGenerateScriptLintFailurePreservesFixtures(t *testing.T) {
	t.Parallel()

	fx := newScriptFixture(t)
	battleDir := filepath.Join(fx.repoDir, "battle")
	externalDir := t.TempDir()
	fixtures := writeFixtureInputs(t, battleDir, externalDir)
	beforeVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read before version: %v", err)
	}

	code, out := fx.run(t, []string{"FAIL_LINT=1", "SKIP_LINT=0"})
	if code != 23 {
		t.Fatalf("exit code = %d, want 23 (output=%s)", code, out)
	}

	assertFixtureInputsPreserved(t, battleDir, externalDir, fixtures)
	if _, statErr := os.Stat(filepath.Join(battleDir, "ObsoleteDAO.go")); statErr != nil {
		t.Fatalf("expected ObsoleteDAO.go preserved on lint failure: %v", statErr)
	}
	afterVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
	if err != nil {
		t.Fatalf("read after version: %v", err)
	}
	if !bytes.Equal(beforeVer, afterVer) {
		t.Fatalf("version.txt = %q, want %q", afterVer, beforeVer)
	}
}

func installConflictEntry(t *testing.T, kind, conflictPath, externalFile string) {
	t.Helper()
	if err := os.Remove(conflictPath); err != nil {
		t.Fatalf("remove initial LogicEffectDAO.go: %v", err)
	}
	if err := os.WriteFile(externalFile, []byte("external-secret\n"), 0o600); err != nil {
		t.Fatalf("write external file: %v", err)
	}
	if kind == "symlink" {
		if err := os.Symlink(externalFile, conflictPath); err != nil {
			t.Fatalf("create conflicting symlink: %v", err)
		}
		return
	}
	if err := os.MkdirAll(conflictPath, 0o750); err != nil {
		t.Fatalf("create conflicting dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(conflictPath, "keep.txt"), []byte("keep\n"), 0o600); err != nil {
		t.Fatalf("write dir keep.txt: %v", err)
	}
}

func assertConflictEntryIntact(t *testing.T, kind, conflictPath, externalFile string) {
	t.Helper()
	if kind == "symlink" {
		target, err := os.Readlink(conflictPath)
		if err != nil || target != externalFile {
			t.Fatalf("conflicting symlink changed: target=%q err=%v", target, err)
		}
		return
	}
	kept, err := os.ReadFile(filepath.Join(conflictPath, "keep.txt"))
	if err != nil || string(kept) != "keep\n" {
		t.Fatalf("conflicting dir keep.txt changed: %q err=%v", kept, err)
	}
}

func TestGenerateScriptConflictWithGeneratedModelFailsCleanly(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"symlink", "directory"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			fx := newScriptFixture(t)
			battleDir := filepath.Join(fx.repoDir, "battle")
			conflictPath := filepath.Join(battleDir, "LogicEffectDAO.go")
			externalFile := filepath.Join(t.TempDir(), "external.txt")
			installConflictEntry(t, kind, conflictPath, externalFile)

			beforeVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
			if err != nil {
				t.Fatalf("read before version: %v", err)
			}

			code, out := fx.run(t, []string{"SKIP_LINT=1"})
			if code == 0 {
				t.Fatalf("expected non-zero exit on %s conflict, got 0 (output=%s)", kind, out)
			}
			if !strings.Contains(out, "conflicts with generated output") {
				t.Fatalf("expected conflict diagnostic in output, got: %s", out)
			}
			afterVer, err := os.ReadFile(filepath.Join(fx.repoDir, "version.txt"))
			if err != nil {
				t.Fatalf("read after version: %v", err)
			}
			if !bytes.Equal(beforeVer, afterVer) {
				t.Fatalf("version.txt = %q, want %q", afterVer, beforeVer)
			}
			if _, statErr := os.Stat(filepath.Join(battleDir, "ObsoleteDAO.go")); statErr != nil {
				t.Fatalf("expected ObsoleteDAO.go preserved on conflict: %v", statErr)
			}
			assertConflictEntryIntact(t, kind, conflictPath, externalFile)
		})
	}
}
