//go:build amd64 && (windows || linux)

// Package ctp 通过 cgo 在链接时绑定 CTP 行情和交易库。
// 如需在运行时指定库路径，可使用 github.com/pseudocodes/go2ctp/ctp_dyn。
//
// # Windows amd64 工具链选择
//
// 本包通过 cgo 编译 C 和 C++ 代码。CC 指定 C 编译器，CXX 指定 C++ 编译器。
// 只设置 CC 不会改变 CXX。以下 PowerShell 命令仅影响当前终端及其子进程。
//
// MinGW-w64 是默认选择。将同一套 64 位工具链的 bin 目录加入 PATH，
// 例如 C:\msys64\ucrt64\bin。未自定义 Go 配置时，Windows 本机编译
// 默认查找 gcc 和 g++，找到 gcc 后会自动启用 cgo。即使 LLVM 在 PATH
// 中排得更靠前，Go 仍会查找 gcc。要显式选择 MinGW-w64，可执行
//
//	$env:CGO_ENABLED = "1"
//	$env:CC = "gcc"
//	$env:CXX = "g++"
//
// 使用 LLVM Clang 时，将 LLVM 的 bin 目录加入 PATH，并在已配置
// MSVC 和 Windows SDK 的 Visual Studio x64 开发者 PowerShell 中执行
//
//	$env:CGO_ENABLED = "1"
//	$env:CC = "clang"
//	$env:CXX = "clang++"
//
// # Windows 编译环境检查
//
// 运行 go env CGO_ENABLED CC CXX 查看生效的配置。仅安装 Clang 时，
// 如果未指定 CC 且找不到 gcc，Go 默认关闭 cgo，不会自动切换到 Clang。
// 若编译时提示缺少 libgmp-10.dll 等文件，请检查 MinGW-w64 安装是否完整，
// 并用 Get-Command gcc,g++ -All 确认 PATH 中的工具链顺序。
//
// 无需 cgo 时可使用 github.com/pseudocodes/go2ctp/ctp_purego。
//
// # Windows 运行时依赖
//
// 启动程序前，将 thostmduserapi_se.dll 和 thosttraderapi_se.dll 放在
// 可执行文件所在目录，或确保 Windows 能在 DLL 搜索路径中找到它们。
package ctp
