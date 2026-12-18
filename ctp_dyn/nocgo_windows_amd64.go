//go:build !cgo

package ctp_dyn

import "errors"

// errors.New 不能用于常量声明，让编译器在导入时显示提示。
const _ = errors.New("ctp_dyn 需要 cgo，请设置 CGO_ENABLED=1 并配置 MinGW-w64 或 LLVM Clang，或改用 github.com/pseudocodes/go2ctp/ctp_purego")
