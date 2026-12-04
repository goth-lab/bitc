// Copyright (c) 2026 Vladimir Borisenko (Goth) & AI Gemini.
// Licensed under the MIT License. See LICENSE file in the project root.
//
// File: compiler_test.go
// Description: Go unit and end-to-end compiler tests for lexer, parser, sema, and C codegen.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func compileAndExecSrc(t *testing.T, src string, isTest bool) string {
	t.Helper()
	tmpDir := t.TempDir()
	bcPath := filepath.Join(tmpDir, "prog.bc")
	if err := os.WriteFile(bcPath, []byte(src), 0644); err != nil {
		t.Fatalf("write bc: %v", err)
	}
	prog, err := LoadProgramWithImports(bcPath)
	if err != nil {
		t.Fatalf("LoadProgramWithImports failed: %v", err)
	}
	ctx, err := AnalyzeProgram(prog, isTest)
	if err != nil {
		t.Fatalf("AnalyzeProgram failed: %v", err)
	}
	cCode := GenerateCCode(ctx)
	if isTest {
		cCode += buildTestHarnessMain(ctx.TestFuncs)
	}
	cPath := filepath.Join(tmpDir, "prog.c")
	binPath := filepath.Join(tmpDir, "prog")
	if err := os.WriteFile(cPath, []byte(cCode), 0644); err != nil {
		t.Fatalf("write c: %v", err)
	}
	if out, err := exec.Command("clang", "-O2", cPath, "-o", binPath).CombinedOutput(); err != nil {
		t.Fatalf("clang failed: %v\n%s\nGenerated C:\n%s", err, string(out), cCode)
	}
	out, err := exec.Command(binPath).CombinedOutput()
	if err != nil {
		t.Fatalf("execution failed: %v\n%s", err, string(out))
	}
	return string(out)
}

func TestBinaryLiteralsAndElseIf(t *testing.T) {
	src := `
fn classify(x: int) -> int {
    if x < 0 {
        return -1;
    } else if x == 0 {
        return 0;
    } else {
        return 1;
    }
}

fn main() {
    m: bvec<8> = 0b10101100;
    print count(m);
    print classify(-5);
    print classify(0);
    print classify(9);
}
`
	out := compileAndExecSrc(t, src, false)
	if !strings.Contains(out, "dec: 4") ||
		!strings.Contains(out, "dec: -1") ||
		!strings.Contains(out, "dec: 0") ||
		!strings.Contains(out, "dec: 1") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestWideAndNonMultipleBvecOps(t *testing.T) {
	src := `
fn main() {
    a: bvec<256> = 0;
    a[0] = 1;
    a[63] = 1;
    b: bvec<256> = a << 2;
    if b[2] == 1 {
        if b[65] == 1 {
            print 101;
        }
    }
    c: bvec<256> = b >> 2;
    if c == a {
        print 102;
    }
    if c != b {
        print 103;
    }

    // Small bvec<4> complement & popcount masking
    s: bvec<4> = 0b0011;
    ns: bvec<4> = ~s;
    print count(ns);

    // Non-64-multiple wide bvec<100>
    w1: bvec<100> = 0;
    w1[99] = 1;
    w2: bvec<100> = 0;
    w2[99] = 1;
    print count(match(w1, w2));
    print w1;
}
`
	out := compileAndExecSrc(t, src, false)
	for _, want := range []string{"dec: 101", "dec: 102", "dec: 103", "dec: 2", "dec: 100", "(bvec<100>)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestNonGenericStructOrderAndNestedGenericCall(t *testing.T) {
	src := `
struct Inner<N> {
    bits: bvec<N>;
}

struct Wrapper<T> {
    val: T;
}

struct Outer {
    inner: Inner<128>;
    wrapped: Wrapper<bvec<64>>;
    tag: int;
}

fn pop<T>(v: T) -> int {
    return count(v);
}

fn main() {
    o: Outer;
    o.inner.bits = 0b1111;
    o.wrapped.val = 0x03;
    o.tag = 7;
    v: bvec<64> = 0x0F;
    print pop<bvec<64>>(v);
    print count(o.inner.bits);
    print count(o.wrapped.val);
}
`
	out := compileAndExecSrc(t, src, false)
	if !strings.Contains(out, "dec: 4") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestSemanticErrorsAndSyntaxRecovery(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Syntax error should return error cleanly without panicking
	badSyntax := filepath.Join(tmpDir, "bad_syntax.bc")
	_ = os.WriteFile(badSyntax, []byte("fn main( { }"), 0644)
	if _, err := LoadProgramWithImports(badSyntax); err == nil {
		t.Fatal("expected syntax error, got nil")
	}

	// 2. Missing struct field should fail semantic check
	badField := `
struct Foo { x: int; }
fn main() {
    f: Foo;
    y: int = f.missing;
}
`
	prog, err := parseProgramSafe("bad_field.bc", badField)
	if err != nil {
		t.Fatalf("unexpected parse err: %v", err)
	}
	if _, err := AnalyzeProgram(prog, false); err == nil || !strings.Contains(err.Error(), "has no field 'missing'") {
		t.Fatalf("expected missing field error, got: %v", err)
	}

	// 3. Wrong arg count should fail semantic check
	badArgs := `
fn add(a: int, b: int) -> int { return a + b; }
fn main() {
    x: int = add(1);
}
`
	prog, err = parseProgramSafe("bad_args.bc", badArgs)
	if err != nil {
		t.Fatalf("unexpected parse err: %v", err)
	}
	if _, err := AnalyzeProgram(prog, false); err == nil || !strings.Contains(err.Error(), "expects 2 arg(s), got 1") {
		t.Fatalf("expected arg count error, got: %v", err)
	}

	// 4. Inner block scope should not leak to outer block
	badScope := `
fn main() {
    if 1 == 1 {
        inner: int = 5;
    }
    print inner;
}
`
	prog, err = parseProgramSafe("bad_scope.bc", badScope)
	if err != nil {
		t.Fatalf("unexpected parse err: %v", err)
	}
	if _, err := AnalyzeProgram(prog, false); err == nil || !strings.Contains(err.Error(), "undefined identifier 'inner'") {
		t.Fatalf("expected undefined identifier error, got: %v", err)
	}
}
