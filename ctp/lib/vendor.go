//go:build go2ctp_vendor

// Package lib keeps the SDK headers used by both cgo bindings in go mod vendor.
package lib

import "embed"

//go:embed */*.h
var _ embed.FS
