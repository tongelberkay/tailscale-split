package ui

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestParseAppExecLink(t *testing.T) {
	target := `C:\Program Files\WindowsApps\Microsoft.WindowsTerminal_1.24.12741.0_x64__8wekyb3d8bbwe\wt.exe`
	var data []uint16
	for _, s := range []string{"Microsoft.WindowsTerminal_8wekyb3d8bbwe", "Microsoft.WindowsTerminal_8wekyb3d8bbwe!App", target, "0"} {
		data = append(append(data, utf16.Encode([]rune(s))...), 0)
	}
	b := binary.LittleEndian.AppendUint32(nil, ioReparseTagAppExecLink)
	b = binary.LittleEndian.AppendUint16(b, uint16(4+2*len(data)))
	b = binary.LittleEndian.AppendUint16(b, 0)
	b = binary.LittleEndian.AppendUint32(b, 3) // version
	for _, u := range data {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	if got := parseAppExecLink(b); got != target {
		t.Fatalf("got %q", got)
	}
	if got := parseAppExecLink(b[:20]); got != "" {
		t.Fatalf("truncated link parsed as %q", got)
	}
	b[0] = 0 // another reparse tag
	if got := parseAppExecLink(b); got != "" {
		t.Fatalf("other tag parsed as %q", got)
	}
}
