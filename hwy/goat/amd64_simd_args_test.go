// Copyright 2025 goat Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestAMD64SIMDArgsUseWholeVectorMoves checks that vector arguments and
// results are moved as a whole under the argument's base name. go vet's
// asmdecl rejects MOVQ of the per-element names (v_0+0(FP)) of a byte-array
// argument ("byte is 1-byte value"), so the emitter must not produce them.
func TestAMD64SIMDArgsUseWholeVectorMoves(t *testing.T) {
	tests := []struct {
		typ   string
		size  int
		load  string
		store string
	}{
		{"__m128", 16, "VMOVDQU v+0(FP), X0", "VMOVDQU X0, result+16(FP)"},
		{"__m256", 32, "VMOVDQU v+0(FP), Y0", "VMOVDQU Y0, result+32(FP)"},
		{"__m512", 64, "VMOVDQU64 v+0(FP), Z0", "VMOVDQU64 Z0, result+64(FP)"},
	}
	for _, tt := range tests {
		t.Run(tt.typ, func(t *testing.T) {
			if got := X86SIMDTypeSize(tt.typ); got != tt.size {
				t.Fatalf("X86SIMDTypeSize(%q) = %d, want %d", tt.typ, got, tt.size)
			}
			out := filepath.Join(t.TempDir(), "f.s")
			unit := &TranslateUnit{GoAssembly: out, Package: "p", Target: "amd64"}
			fns := []Function{{
				Name:       "f",
				Type:       tt.typ,
				Parameters: []Parameter{{Name: "v", ParameterType: ParameterType{Type: tt.typ}}},
			}}
			asm := map[string][]*amd64Line{"f": {{Assembly: "retq"}}}
			p := &AMD64Parser{}
			if err := p.generateGoAssembly(unit, fns, asm, map[string]*ConstPool{}); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			text := string(b)
			for _, want := range []string{tt.load, tt.store} {
				if !strings.Contains(text, want) {
					t.Errorf("output lacks %q:\n%s", want, text)
				}
			}
			if bad := regexp.MustCompile(`(v|result)_\d+\+\d+\(FP\)`).FindString(text); bad != "" {
				t.Errorf("per-element name %q still emitted:\n%s", bad, text)
			}
		})
	}
}
