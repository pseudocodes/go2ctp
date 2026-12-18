//go:build (amd64 && (windows || linux || darwin)) || (arm64 && darwin)

// Package ctp_purego binds the CTP 6.7.13 market data and trader SDKs without cgo.
// Windows amd64 also supports per-instance syscall bindings via MdBackend and TraderBackend.
package ctp_purego

//go:generate python3 generate.py
