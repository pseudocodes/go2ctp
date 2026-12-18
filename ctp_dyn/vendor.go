//go:build go2ctp_vendor

package ctp_dyn

// Only the headers are needed at build time. The caller supplies the libraries.
import (
	_ "github.com/pseudocodes/go2ctp/ctp/lib"
	_ "github.com/pseudocodes/go2ctp/internal/ctpabi"
)
