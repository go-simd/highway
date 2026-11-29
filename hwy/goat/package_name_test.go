package main

import (
	"go/token"
	"testing"
)

func TestPackageName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"asm", "asm"},
		{"crossout-rv64", "crossout_rv64"},
		{"a.b c", "a_b_c"},
		{"9lives", "_9lives"},
		{"café", "café"},
		{"-", "_"},
		{"", "_"},
	}
	for _, c := range cases {
		got := packageName(c.in)
		if got != c.want {
			t.Fatalf("packageName(%q) = %q, want %q", c.in, got, c.want)
		}
		if !token.IsIdentifier(got) {
			t.Fatalf("packageName(%q) = %q is not a Go identifier", c.in, got)
		}
	}
}

func TestNewTranslateUnitPackageIsIdentifier(t *testing.T) {
	tu, err := NewTranslateUnit("x.c", "/tmp/crossout-rv64", "arm64", "linux", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if tu.Package != "crossout_rv64" {
		t.Errorf("Package = %q, want crossout_rv64", tu.Package)
	}
}
