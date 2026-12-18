//go:build go2ctp_vendor

package ctp

import (
	"embed"

	_ "github.com/pseudocodes/go2ctp/ctp/lib"
	_ "github.com/pseudocodes/go2ctp/internal/ctpabi"
)

// go mod vendor considers all build tags except ignore. Keep the SDK available
// to the linker and loader without embedding it in normal builds.
//
//go:embed lib/*/*.so lib/*/*.framework lib/*/*.lib lib/*/*.dll
var _ embed.FS
