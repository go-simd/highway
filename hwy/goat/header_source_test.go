package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The generated-file header must not embed the absolute path of the machine
// that ran the generator: it would make every regeneration differ.
func TestHeaderSourcePathIsModuleRelative(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "examples", "gelu", "asm")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(nested, "gelu.c")

	got := headerSourcePath(src)
	if want := "examples/gelu/asm/gelu.c"; got != want {
		t.Fatalf("headerSourcePath(%q) = %q, want %q", src, got, want)
	}
	if strings.HasPrefix(got, "/") || strings.Contains(got, root) {
		t.Fatalf("absolute path leaked into header: %q", got)
	}
}

func TestHeaderSourcePathWithoutModuleKeepsBaseName(t *testing.T) {
	src := filepath.Join(t.TempDir(), "sub", "k.c")
	if got := headerSourcePath(src); got != "k.c" {
		t.Fatalf("headerSourcePath(%q) = %q, want k.c", src, got)
	}
}

func TestHeaderSourcePathKeepsRelative(t *testing.T) {
	// A directory with no go.mod above it, so that only the "already
	// relative" rule can keep the directory part.
	t.Chdir(t.TempDir())
	if got := headerSourcePath("src/neon.c"); got != "src/neon.c" {
		t.Fatalf("got %q, want src/neon.c", got)
	}
}

// fakeObjdump installs a stand-in program on PATH that answers --version
// with "fake 9.9" and anything else with "FORCED".
func fakeObjdump(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stand-in")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo 'fake 9.9'; else echo FORCED; fi\n"
	if err := os.WriteFile(filepath.Join(dir, "fakeobjdump"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOAT_OBJDUMP", "fakeobjdump")
}

func TestForcedObjdumpRunsThatProgram(t *testing.T) {
	fakeObjdump(t)
	out, err := runObjdump("-d", "x.o")
	if err != nil || strings.TrimSpace(out) != "FORCED" {
		t.Fatalf("runObjdump = %q, %v; want FORCED", out, err)
	}
}

func TestVersionFromOutput(t *testing.T) {
	cases := []struct {
		name, in, want string
		ok             bool
	}{
		{"clang", "clang version 22.1.1 (https://x)\nTarget: y\n", "22.1.1 (https://x)", true},
		{"upstream llvm-objdump", "LLVM (http://llvm.org/):\n  LLVM version 22.1.1\n  Optimized build.\n", "22.1.1", true},
		{"no digit", "LLVM (http://llvm.org/):\n", "", false},
		{"empty", "", "", false},
	}
	for _, c := range cases {
		got, ok := versionFromOutput(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: versionFromOutput = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestForcedObjdumpVersionIsInTheHeader(t *testing.T) {
	fakeObjdump(t)
	if got := fetchObjdumpVersion(); got != "fakeobjdump 9.9" {
		t.Fatalf("fetchObjdumpVersion = %q, want %q", got, "fakeobjdump 9.9")
	}
}

// GOAT_OBJDUMP pins the disassembler on every host.
func TestForcedObjdumpIsReportedAndUsed(t *testing.T) {
	t.Setenv("GOAT_OBJDUMP", "definitely-not-an-objdump")
	if _, err := runObjdump("-d", "x.o"); err == nil {
		t.Fatal("forced objdump that does not exist must fail, not fall back")
	}
}
