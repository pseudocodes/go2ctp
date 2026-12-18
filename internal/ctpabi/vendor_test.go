//go:build ctp_integration

package ctpabi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Run go mod vendor as a consumer. Vendoring go2ctp itself would only test
// third-party dependencies and miss the SDK files referenced by cgo.
func TestVendor(t *testing.T) {
	const (
		module = "github.com/pseudocodes/go2ctp"
		win    = "ctp/lib/v6.7.13_20260225_winApi/"
		linux  = "ctp/lib/v6.7.13_20260225_api_traderapi_se_linux64/"
		mac    = "ctp/lib/v6.7.13_MacOS_20260529/"
	)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range []string{"ctp", "ctp_dyn", "ctp_purego"} {
		t.Run(pkg, func(t *testing.T) {
			dir := t.TempDir()
			run := func(args ...string) {
				cmd := exec.Command("go", args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %v: %v\n%s", args, err, out)
				}
			}
			run("mod", "init", "example.com/consumer")
			run("mod", "edit", "-replace", module+"="+root)
			src := fmt.Sprintf("package consumer\nimport _ %q\n", module+"/"+pkg)
			if err := os.WriteFile(filepath.Join(dir, "consumer.go"), []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0600); err != nil {
				t.Fatal(err)
			}
			run("mod", "tidy")
			run("mod", "vendor")

			check := func(path string, want bool) {
				t.Helper()
				_, err := os.Stat(filepath.Join(dir, "vendor", module, path))
				if (want && err != nil) || (!want && !os.IsNotExist(err)) {
					t.Errorf("%s: want present=%t, stat error=%v", path, want, err)
				}
			}
			check("internal/ctpabi/symbols.h", pkg != "ctp_purego")
			for _, sdk := range []string{win, linux, mac} {
				for _, header := range []string{"MdApi", "TraderApi", "UserApiDataType", "UserApiStruct"} {
					check(sdk+"ThostFtdc"+header+".h", pkg != "ctp_purego")
				}
			}
			for _, name := range []string{"thostmduserapi_se", "thosttraderapi_se"} {
				check(win+name+".lib", pkg == "ctp")
				check(win+name+".dll", pkg == "ctp")
				check(linux+name+".so", pkg == "ctp")
				framework := mac + name + ".framework/"
				check(framework+name, pkg == "ctp")
				check(framework+"Versions/A/"+name, pkg == "ctp")
			}
		})
	}
}
