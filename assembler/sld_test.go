// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package assembler

import (
	"strings"
	"testing"
)

// The SLD output matches real sjasmplus (v1.24.1) field-for-field for a NOSLOT64K program: header,
// K keywords, Z device (with slots.count:1), L label records (page 0, real source line), and T
// trace records (one per instruction, page 0).
func TestWriteSLD(t *testing.T) {
	src := "        ORG 0x8000\n" + // line 1
		"main:   LD A,1\n" + // line 2 -> 0x8000
		"loop:   INC A\n" + // line 3 -> 0x8002
		"        JR loop\n" // line 4 -> 0x8003
	res, err := New().AssembleString(src)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := WriteSLD(&b, res, "nested.asm"); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	t.Logf("\n%s", out)

	want := []string{
		"|SLD.data.version|1",
		"||K|KEYWORDS|WPMEM,LOGPOINT,ASSERTION",
		"nested.asm|1||0|-1|-1|Z|pages.size:65536,pages.count:32,slots.count:1,slots.adr:0",
		"nested.asm|2||0|0|32768|L|,main,",       // label main: page 0, its source line 2
		"nested.asm|3||0|0|32770|L|,loop,,+used", // label loop: line 3, 0x8002
		"nested.asm|2||0|0|32768|T|",             // trace: line 2 -> 0x8000
		"nested.asm|3||0|0|32770|T|",             // trace: line 3 -> 0x8002
		"nested.asm|4||0|0|32771|T|",             // trace: line 4 -> 0x8003
	}
	for _, c := range want {
		if !strings.Contains(out, c) {
			t.Errorf("missing SLD line %q in:\n%s", c, out)
		}
	}
}
