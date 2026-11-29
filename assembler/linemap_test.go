// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package assembler

import "testing"

// Pass 2 records one LineMap entry per emitted instruction: its load address and source line.
func TestLineMapRecordsAddressAndLine(t *testing.T) {
	src := "        ORG 0x8000\n" + // line 1
		"main:   LD A,1\n" + // line 2 -> 0x8000 (2 bytes)
		"        INC A\n" + // line 3 -> 0x8002 (1 byte)
		"        RET\n" // line 4 -> 0x8003 (1 byte)
	res, err := New().AssembleString(src)
	if err != nil {
		t.Fatal(err)
	}
	want := []LineEntry{
		{Address: 0x8000, Line: 2},
		{Address: 0x8002, Line: 3},
		{Address: 0x8003, Line: 4},
	}
	if len(res.LineMap) != len(want) {
		t.Fatalf("LineMap has %d entries, want %d: %+v", len(res.LineMap), len(want), res.LineMap)
	}
	for i, w := range want {
		if res.LineMap[i] != w {
			t.Errorf("LineMap[%d] = %+v, want %+v", i, res.LineMap[i], w)
		}
	}
}
