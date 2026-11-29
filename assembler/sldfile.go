// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package assembler

import (
	"fmt"
	"io"
	"sort"
)

// WriteSLD writes the program's source-level debug information as an sjasmplus SLD file
// (version 1), the format DeZog loads under its "sjasmplus" label parser. This gives symbol parity
// with CSpect: labels in the disassembly and Call Stack, and source-level stepping and breakpoints
// in the .asm file. The format and field values here are matched against real sjasmplus v1.24.1
// output for the same program (DEVICE NOSLOT64K), field by field.
//
// The DZRP wire protocol carries only runtime state (registers, memory, breakpoints); it does not
// carry symbols or source lines. Those come from this file, read client-side by DeZog, exactly as
// they would for CSpect. ZenZX needs no protocol change for parity -- only the assembler emits it.
//
// srcFile is the source file name DeZog shows and resolves against its srcDirs. result.LineMap
// supplies the address<->line map (one T record per instruction); result.Symbols/SymbolKinds
// supply the labels (one L record each). The file targets a flat 64K address space (sjasmplus's
// NOSLOT64K device): one slot, 32 pages of 2K, which DeZog recognises as the all-RAM memory model
// and maps onto a 48K/Next remote's 64K view.
//
// SLD record layout (eight pipe-delimited fields): source-file | src-line | def-file | def-line |
// page | value | type | data.
func WriteSLD(w io.Writer, result *AssemblyResult, srcFile string) error {
	p := func(format string, args ...any) error {
		_, err := fmt.Fprintf(w, format, args...)
		return err
	}
	// Header line DeZog checks for.
	if err := p("|SLD.data.version|1\n"); err != nil {
		return err
	}
	// Keywords (K) record enables WPMEM/ASSERTION/LOGPOINT in comments. sjasmplus emits this before
	// the device record.
	if err := p("||K|KEYWORDS|WPMEM,LOGPOINT,ASSERTION\n"); err != nil {
		return err
	}
	// Device (Z) record: the NOSLOT64K memory model, matched to sjasmplus's output -- the source
	// file in field 1, page and value both -1, and the full page/slot description including
	// slots.count (which DeZog needs together with slots.adr to size the single flat slot).
	if err := p("%s|1||0|-1|-1|Z|pages.size:65536,pages.count:32,slots.count:1,slots.adr:0\n", srcFile); err != nil {
		return err
	}

	// A label's source line is the line of the instruction at its address (a label precedes the
	// instruction it names). Built from the line map so label records carry a real line, as
	// sjasmplus's do.
	lineAt := make(map[uint16]int, len(result.LineMap))
	for _, e := range result.LineMap {
		if _, seen := lineAt[e.Address]; !seen {
			lineAt[e.Address] = e.Line
		}
	}

	// Label (L) records: one per label (constants are not addresses and are left out). Page is 0 in
	// the single-slot flat model (not -1); field 6 is the 16-bit address; field 8 is
	// "module,label,local" -- a bare top-level label is ",<name>,".
	type lbl struct {
		name string
		addr uint16
	}
	labels := make([]lbl, 0, len(result.Symbols))
	for name, addr := range result.Symbols {
		if result.SymbolKinds[name] != SymbolLabel {
			continue
		}
		labels = append(labels, lbl{name, addr})
	}
	sort.Slice(labels, func(i, j int) bool {
		if labels[i].addr != labels[j].addr {
			return labels[i].addr < labels[j].addr
		}
		return labels[i].name < labels[j].name
	})
	for _, l := range labels {
		// Data field is "module,label,local[,traits]". sjasmplus appends +used to a label an
		// expression referenced; we match that so the SLD is identical to its output.
		data := ",%s,"
		if result.UsedLabels[l.name] {
			data = ",%s,,+used"
		}
		// source-file | src-line | def-file | def-line | page | value | type | data
		if err := p("%s|%d||0|0|%d|L|"+fmt.Sprintf(data, l.name)+"\n", srcFile, lineAt[l.addr], l.addr); err != nil {
			return err
		}
	}

	// Trace (T) records: one per emitted instruction, mapping its source line to its address, so
	// DeZog steps in the .asm and breaks on source lines. Page 0, empty data, matching sjasmplus.
	for _, e := range result.LineMap {
		if err := p("%s|%d||0|0|%d|T|\n", srcFile, e.Line, e.Address); err != nil {
			return err
		}
	}
	return nil
}
