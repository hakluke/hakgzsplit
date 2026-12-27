package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitFilesReproduceInputLines(t *testing.T) {
	bin := buildHakgzsplit(t)

	t.Run("remainder chunk", func(t *testing.T) {
		dir := t.TempDir()
		prefix := filepath.Join(dir, "split")
		runHakgzsplit(t, bin, dir, "a\nb\nc\n", "-b", "2", "-f", prefix)

		assertGzipLines(t, prefix+"1.gz", "a\nb\n")
		assertGzipLines(t, prefix+"2.gz", "c\n")
		assertMissing(t, prefix+"3.gz")
	})

	t.Run("exact multiple omits empty final file", func(t *testing.T) {
		dir := t.TempDir()
		prefix := filepath.Join(dir, "split")
		runHakgzsplit(t, bin, dir, "a\nb\n", "-b", "2", "-f", prefix)

		assertGzipLines(t, prefix+"1.gz", "a\nb\n")
		assertMissing(t, prefix+"2.gz")
	})

	t.Run("empty stdin writes no files", func(t *testing.T) {
		dir := t.TempDir()
		prefix := filepath.Join(dir, "split")
		runHakgzsplit(t, bin, dir, "", "-b", "2", "-f", prefix)

		assertMissing(t, prefix+"1.gz")
	})

	t.Run("default flags still write split1.gz", func(t *testing.T) {
		dir := t.TempDir()
		runHakgzsplit(t, bin, dir, "host.example\n")

		assertGzipLines(t, filepath.Join(dir, "split1.gz"), "host.example\n")
		assertMissing(t, filepath.Join(dir, "split2.gz"))
	})
}

func buildHakgzsplit(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "hakgzsplit")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func runHakgzsplit(t *testing.T, bin, dir, stdin string, args ...string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("hakgzsplit failed: %v\n%s", err, out)
	}
}

func assertGzipLines(t *testing.T, path, want string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader %s: %v", path, err)
	}
	defer gr.Close()

	got, err := io.ReadAll(gr)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !bytes.Equal(got, []byte(want)) {
		t.Fatalf("%s contents = %q, want %q", path, got, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("unexpected file %s", path)
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", path, err)
	}
}
