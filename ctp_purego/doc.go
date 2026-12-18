//go:build amd64 && (windows || linux)

// Package ctp_purego binds the CTP market data and trader SDKs without cgo.
// Supported platforms are Windows and Linux amd64 with CTP 6.7.16.
// Windows amd64 also supports per-instance syscall bindings via MdBackend and TraderBackend.
package ctp_purego

//go:generate python3 generate.py
