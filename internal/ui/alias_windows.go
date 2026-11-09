package ui

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"

	"tailsplit/internal/policy"
)

// ioReparseTagAppExecLink marks the execution aliases Store apps install in
// %LOCALAPPDATA%\Microsoft\WindowsApps, such as wt.exe for Windows Terminal.
const ioReparseTagAppExecLink = 0x8000001B

// aliasFor finds the execution alias that starts exe, a file inside a Store
// app's package. Windows refuses to start such files by their own path, but
// starting the alias works and keeps our environment and arguments. Aliases
// are matched by what they point to, since their names often differ from the
// exe's (wt.exe, claude-desktop.exe).
func aliasFor(exe string) string {
	family, rel, ok := policy.PackagedApp(exe)
	if !ok {
		return ""
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	// An alias for another exe in the same package will do when none points
	// at exe itself: Windows Terminal's wt.exe is a launcher that starts
	// WindowsTerminal.exe as its child, which inherits our settings.
	sibling := ""
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".exe") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		f, r, ok := policy.PackagedApp(aliasTarget(p))
		if !ok || !strings.EqualFold(f, family) {
			continue
		}
		if strings.EqualFold(r, rel) {
			return p
		}
		if sibling == "" {
			sibling = p
		}
	}
	return sibling
}

// aliasTarget returns the executable an execution alias starts, or "".
func aliasTarget(path string) string {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	h, err := windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE)
	var n uint32
	if err := windows.DeviceIoControl(h, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &buf[0], uint32(len(buf)), &n, nil); err != nil {
		return ""
	}
	return parseAppExecLink(buf[:n])
}

// parseAppExecLink reads an app execution link: a reparse header, a version,
// then NUL-terminated UTF-16 strings: package family, app ID, target path.
func parseAppExecLink(b []byte) string {
	if len(b) < 12 || binary.LittleEndian.Uint32(b) != ioReparseTagAppExecLink {
		return ""
	}
	b = b[12:] // tag, data length, reserved, version
	u := unsafe.Slice((*uint16)(unsafe.Pointer(unsafe.SliceData(b))), len(b)/2)
	var fields []string
	for len(fields) < 3 {
		i := 0
		for i < len(u) && u[i] != 0 {
			i++
		}
		if i == len(u) {
			return ""
		}
		fields = append(fields, string(utf16.Decode(u[:i])))
		u = u[i+1:]
	}
	return fields[2]
}
