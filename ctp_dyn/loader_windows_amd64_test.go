//go:build cgo

package ctp_dyn

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsLibrary(t *testing.T) {
	const sdk = "../ctp/lib/v6.7.13_20260225_winApi/"
	for _, tc := range []struct{ path, want string }{
		{"", "DLL path"},
		{"bad\x00path.dll", "DLL path"},
		{filepath.Join(t.TempDir(), "missing.dll"), "LoadLibraryExW"},
		{sdk + "thosttraderapi_se.dll", "GetProcAddress"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			defer func() {
				if err := recover(); !strings.Contains(fmt.Sprint(err), tc.want) {
					t.Fatalf("got %v, want %q", err, tc.want)
				}
			}()
			CreateMdApi(MdDynamicLibPath(tc.path)).Release()
		})
	}

	// Each instance owns one reference to the same module.
	data, err := os.ReadFile(sdk + "thostmduserapi_se.dll")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "行情 SDK.DLL")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	open := func() *MdApi {
		flow := filepath.Join(t.TempDir(), "flow") + `\`
		api := CreateMdApi(MdDynamicLibPath(path), MdFlowPath(flow)).(*MdApi)
		t.Cleanup(api.Release)
		return api
	}
	a, b := open(), open()
	a.Release()
	a.Release()
	if a.handle != 0 || a.apiPtr != 0 || !strings.Contains(b.GetApiVersion(), "6.7.13") {
		t.Fatal("releasing one API affected the other instance or left a stale handle")
	}
}
