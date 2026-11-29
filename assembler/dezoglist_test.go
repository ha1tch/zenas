// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package assembler

import (
	"strings"
	"testing"
)

// WriteDezogList emits an address-sorted EQU block of the program's LABELS only -- constants
// (EQU/command-line values, including the synthetic ZENAS_TAGS) are left out, because DeZog's list
// is an address map.
func TestWriteDezogList(t *testing.T) {
	result := &AssemblyResult{
		Symbols: map[string]uint16{
			"main":       0x8000,
			"loop":       0x8010,
			"MAX":        0x00FF, // a constant, not an address
			"ZENAS_TAGS": 0x0000, // synthetic constant
		},
		SymbolKinds: map[string]SymbolKind{
			"main":       SymbolLabel,
			"loop":       SymbolLabel,
			"MAX":        SymbolConstant,
			"ZENAS_TAGS": SymbolConstant,
		},
	}
	var b strings.Builder
	if err := WriteDezogList(&b, result); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	t.Logf("\n%s", out)

	if !strings.Contains(out, "main: EQU 0x8000") {
		t.Errorf("missing main:\n%s", out)
	}
	if !strings.Contains(out, "loop: EQU 0x8010") {
		t.Errorf("missing loop:\n%s", out)
	}
	if strings.Contains(out, "MAX") || strings.Contains(out, "ZENAS_TAGS") {
		t.Errorf("constants must not appear in a DeZog list:\n%s", out)
	}
	// address order: main (8000) before loop (8010)
	if strings.Index(out, "main:") > strings.Index(out, "loop:") {
		t.Errorf("labels not in address order:\n%s", out)
	}
}
