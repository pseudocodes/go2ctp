# Windows amd64 下的 CTP 双模式封装设计与验证

> **评审稿 · 2026-12-18**　基线 `1c4a8b3`　官方 SDK `v6.7.13_20260225_winApi`
>
> 以下“当前分支”记录集成后的构建方式。第 1 至 11 节保留原型设计及其验证记录，涉及原型目录和链接参数时以当前分支为准。

## 当前分支

官方 Windows x64 SDK 位于 `ctp/lib/v6.7.13_20260225_winApi`。直接编译应用不需要运行生成器。重新生成 `ctp_purego` 时，`go generate ./ctp_purego` 从 `ctp/lib` 一次读取三个平台的 SDK。

在仓库根目录打开 PowerShell，设置 `$env:CGO_ENABLED = "1"`。以下两套工具链均在 Go 1.27.5、Windows amd64 下完成了验证。

| 工具链 | 终端环境 | CC 和 CXX |
| --- | --- | --- |
| MinGW-w64 GCC 16.2 | 将完整的 MSYS2 UCRT64 `bin` 目录放在 PATH 前面 | `$env:CC = "gcc"` 和 `$env:CXX = "g++"` |
| LLVM Clang 23.1 | 使用 x64 Visual Studio 开发者环境和 LLVM，确认 `clang -dumpmachine` 为 `x86_64-pc-windows-msvc` | `$env:CC = "clang"` 和 `$env:CXX = "clang++"` |

```powershell
go build ./ctp ./ctp_dyn
go test -count=1 ./ctp_dyn

# 链接期绑定在进程启动时就需要两份 DLL。
$sdk = (Resolve-Path ./ctp/lib/v6.7.13_20260225_winApi).Path
$env:PATH = "$sdk;$env:PATH"
go test -count=1 -tags ctp_integration ./ctp
```

`ctp` 使用 SDK 的导入库。部署时将两份官方 DLL 放在 EXE 旁，或将可信的 SDK 目录加入进程 PATH。只导入 `ctp_dyn` 的程序可用 `MdDynamicLibPath` 和 `TraderDynamicLibPath` 分别指定 DLL，支持相对路径、空格和中文目录。两个 `sample/simple_*` 示例同时引用两个包，需要满足 `ctp` 的启动条件。

Windows 默认传入 `-static`，让 MinGW 构建的程序无需另行部署 GCC、C++ 和 winpthread 运行库。该标志会影响整个程序中其他 cgo 库的链接选择。如果应用需要共享运行库，可用 `-tags ctp_shared_runtime` 取消该标志并自行部署相应依赖。官方 CTP DLL 始终由运行时加载。

实例由所有者 goroutine 在其他 API 调用结束后释放，可顺序重复调用 `Release`。Windows 动态包装对象在注销 SPI、释放 API 后归还本实例的 DLL 引用。Unix 仍沿用原有的动态库驻留策略。

## 1. 建议与评审重点

**保留 `ctp` 的链接期依赖和 `ctp_dyn` 的运行时选库能力。** 两个包继续使用现有 Go API、C 包装函数和 C++ SPI。Windows 只需解决四个静态方法的符号绑定，以及动态库的加载和释放。首期范围限定为 `windows/amd64`、`CGO_ENABLED=1` 和本次验证的官方 CTP 6.7.13。

| 评审问题 | 建议 | 主要依据 |
| --- | --- | --- |
| 是否需要额外发布一个 MSVC 桥接 DLL | 首期不引入 | 两个包均通过官方 DLL 回环和 MSVC 测试库验证 |
| 怎样复用已有代码 | 保持两个包的业务调用和回调路径，集中维护四个 Windows 符号 | 平台差异集中在工厂和版本函数，业务方法已有虚函数转发 |
| 如何保护 Linux 和 macOS | 将公共修复与 Windows 适配分开评审，分开回归 | 公共释放路径会改变 Unix 上的实际卸载时机 |
| 是否可以发布 | 等待 Unix 原生回归、Windows 干净环境验证和分发方式确认 | 当前 Windows 本机验证通过，跨平台仅做了静态检查 |

**建议优先审阅** [平台隔离](#6-平台隔离与回归边界)、[资源所有权](#7-资源所有权与错误处理) 和 [合入计划](#11-合入计划与待决项)。其中风险最高的是公共 `Release` 修改后，原本未执行的 `dlclose` 可能开始执行。

## 2. 使用方式与兼容范围

两个包维持现有导入路径、构造函数、Option 和 `thost` 返回接口。以下片段分别演示两种程序的构造方式。业务代码仍在 `Init` 前注册 SPI 和前置地址。

**链接期绑定**

```go
md := ctp.CreateMdApi(ctp.MdFlowPath("./flow/md/"))
defer md.Release()

td := ctp.CreateTraderApi(ctp.TraderFlowPath("./flow/td/"))
defer td.Release()
```

**运行时选库**

```go
md := ctp_dyn.CreateMdApi(
    ctp_dyn.MdDynamicLibPath("./sdk/thostmduserapi_se.dll"),
    ctp_dyn.MdFlowPath("./flow/md/"),
)
defer md.Release()

td := ctp_dyn.CreateTraderApi(
    ctp_dyn.TraderDynamicLibPath("./sdk/thosttraderapi_se.dll"),
    ctp_dyn.TraderFlowPath("./flow/td/"),
)
defer td.Release()
```

| 行为 | `ctp` | `ctp_dyn` |
| --- | --- | --- |
| 编译输入 | Windows 头文件、官方导入库 `.lib` | Windows 头文件 |
| DLL 选择 | Windows 加载器按 PE 导入表解析 | 每个实例按 Option 指定路径 |
| DLL 缺失 | 可能在进入 Go `main` 前启动失败 | 构造对应实例时失败，可在 Go 层报告 |
| 部署 | 建议两个官方 DLL 与 EXE 同目录 | 放在应用指定的受信目录，可按需加载 |
| 版本切换 | 部署匹配的 DLL 并重启 | 可指定兼容文件路径，不保证同进程热替换 |

`.lib` 在这里是导入库。可执行文件仍需官方 DLL。一个程序若同时引入两种实现且保留了 `ctp` 的链接依赖，仍可能在启动时要求官方 DLL。需要独立验证动态加载时，应使用只依赖 `ctp_dyn` 的测试程序。

首期不承诺 Windows 386、ARM64、其他 CTP 版本或 Windows 版 TTS、OpenCTP、LocalCTP 的 ABI 兼容性。现有 `ctp_purego` 继续独立提供无 cgo 路径，其 Windows 符号和测试资产可用于交叉核对。

## 3. 复用边界与调用链

现有 [ctp/lib.go](../ctp/lib.go) 管理平台编译配置和 Option。[ctp_dyn/lib.go](../ctp_dyn/lib.go) 与 [ctp_dyn/lib_tts.go](../ctp_dyn/lib_tts.go) 按构建标签选择配置。两包都有自己的 C 包装函数名、Go 导出回调和 C++ 派生类，已经共同使用 [thost/mdapi.go](../thost/mdapi.go) 和 [thost/traderapi.go](../thost/traderapi.go)。

```text
Go 构造函数
  ├─ ctp      → 官方 .lib → PE 导入表 ────────────┐
  └─ ctp_dyn  → LoadLibraryExW → GetProcAddress ──┤
                                                  ▼
                                       SDK 工厂创建 API 对象
                                                  │
Go 业务调用 → cgo → 现有 C 包装函数 → C++ API 虚方法 ─┘

SDK 工作线程 → SPI 虚方法 → QCTP*Spi / TTSCTP*Spi
           → extern "C" → Go //export → cgo.Handle → 用户 SPI
```

保留以下代码边界。

- **Go 层**沿用 `CreateMdApi`、`CreateTraderApi`、全部 Option、`BaseMdSpi`、`BaseTraderSpi` 和 `thost` 接口。继续通过 `runtime/cgo.Handle` 的整数标识查找接收者。
- **C++ 层**沿用 [ctp 行情包装](../ctp/mdapi_wrap.cxx)、[ctp 交易包装](../ctp/traderapi_wrap.cxx)、[ctp_dyn 行情包装](../ctp_dyn/mdapi_wrap.cxx) 和 [ctp_dyn 交易包装](../ctp_dyn/traderapi_wrap.cxx) 的业务方法与回调。Windows 不再维护第二份虚表索引。
- **平台层**只有工厂和版本查询需要按名称解析。后续请求由 SDK 对象的虚表分派。保留两包当前的 C 符号前缀，降低同时导入时的符号冲突风险。
- **测试层**复用 [行情替身](../ctp_purego/testdata/md_fixture.cpp)、[交易替身](../ctp_purego/testdata/trader_fixture.cpp) 和 [回环测试思路](../ctp_purego/loopback_test.go)。正式实现建议提取共享测试辅助函数，让同一组断言通过不同构造函数运行。

本次不合并两套历史包装代码，也不把 `ctp` 转发给 `ctp_dyn`。这能保留两种依赖语义，并把大规模去重与平台适配分开。若后续统一生成代码，可以从两个包的 C 函数声明和回调签名校验开始。

## 4. Windows 适配文件

```text
internal/ctpabi/
└── symbols.h                       两个 cgo 包共用的 Windows 导出名
ctp/
├── lib/v6.7.13_20260225_winApi/    头文件和导入库，分发策略待定
├── lib_windows_amd64.go            头文件路径、链接参数
└── import_windows_amd64.cxx        四个静态方法的 MinGW 符号适配
ctp_dyn/
├── lib_windows_amd64.go            只引用 SDK 头文件和编译器运行库
├── loader_windows_amd64.cxx        Windows 构造、析构和版本查询
├── mdapi_wrap.cxx                  仅隔离现有 POSIX 专有段
└── traderapi_wrap.cxx              同上
```

以上是独立 Windows 适配层的文件范围。公共修复另涉及两包的 `*_impl.go`、`*_wrap.cxx` 和 `ctp_dyn` 的两个包装头文件，见第 7、8 节。

### 4.1 四个导出符号

以下值取自本次官方 DLL 的 PE 导出表，与 [ctp_purego/symbols_windows.go](../ctp_purego/symbols_windows.go) 一致。两个 cgo 包共享同一头文件，避免各自维护字符串。

```cpp
#pragma once
#define CTP_MD_CREATE      "?CreateFtdcMdApi@CThostFtdcMdApi@@SAPEAV1@PEBD_N1_N@Z"
#define CTP_MD_VERSION     "?GetApiVersion@CThostFtdcMdApi@@SAPEBDXZ"
#define CTP_TRADER_CREATE  "?CreateFtdcTraderApi@CThostFtdcTraderApi@@SAPEAV1@PEBD_N@Z"
#define CTP_TRADER_VERSION "?GetApiVersion@CThostFtdcTraderApi@@SAPEBDXZ"
```

名称编码了类名和函数签名。升级 SDK 时先对照 PE 导出与头文件，尤其是工厂的生产模式参数。建议新增一致性测试同步核对 `ctp_purego` 的四个常量，不给无 cgo 包引入 C 头文件依赖。

### 4.2 ctp 的链接期绑定

MSVC 与 MinGW 对同一 C++ 静态方法生成的链接符号不同。原型用 GCC 的汇编标签显式指定导出名，再定义 MinGW 所需的类静态方法。现有 `CThostFtdcMdApi::CreateFtdcMdApi(...)` 调用点保持原状。

```cpp
#include "../internal/ctpabi/symbols.h"
#include "ThostFtdcMdApi.h"
#include "ThostFtdcTraderApi.h"

extern "C" decltype(CThostFtdcMdApi::CreateFtdcMdApi)
    mdFactory __asm__("\"" CTP_MD_CREATE "\"");
extern "C" const char* mdVersion() __asm__("\"" CTP_MD_VERSION "\"");

CThostFtdcMdApi* CThostFtdcMdApi::CreateFtdcMdApi(
    const char* path, bool udp, bool multicast, bool production) {
    return mdFactory(path, udp, multicast, production);
}

const char* CThostFtdcMdApi::GetApiVersion() {
    return mdVersion();
}
```

交易侧按相同方式绑定 `CreateFtdcTraderApi(const char*, bool)` 和 `GetApiVersion()`。这里只在 Windows amd64 上编译这四个定义。原型没有定义 SDK 的 `ISLIB` 或导出宏。

### 4.3 ctp_dyn 的运行时绑定

Windows 专属文件实现两个带库路径的构造函数、析构函数和版本查询方法。现有 `_wrap_tts_*_Create*3` 继续负责创建 C++ 包装对象、检查有效性和注册 SPI。

1. 接受 UTF-8 DLL 路径。原型通过 `MultiByteToWideChar` 转为 UTF-16，用 `GetFullPathNameW` 得到绝对路径。相对路径相对于进程当前工作目录。
2. 使用 `LoadLibraryExW` 和 `LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS` 加载。模块引用属于当前 API 实例。
3. 用 `GetProcAddress` 检查工厂和版本函数。用 `decltype` 从头文件推导工厂指针签名。
4. 工厂成功后注册 SPI。任一步失败均回收已取得的资源，避免半初始化对象进入 Go 业务代码。

```cpp
using Factory = decltype(&CThostFtdcMdApi::CreateFtdcMdApi);
auto create = reinterpret_cast<Factory>(
    GetProcAddress(module, CTP_MD_CREATE));
if (!create || !GetProcAddress(module, CTP_MD_VERSION)) return;
pUserApi = create(flowPath, udp, multicast, production);
```

原型在查询版本时再次解析版本函数。正式实现可在构造期缓存函数指针或复制版本字符串。符号存在仅证明能解析入口，不能证明完整虚表兼容。建议在调用工厂前核对官方 SDK 版本，并为第三方兼容库单独设计验证规则。

DLL 路径与 `flowPath` 是两条独立路径。宽字符加载只覆盖 DLL，SDK 工厂仍接收 `const char*`。应分别验证中文、空格、反斜杠和目录尾分隔符，且在 `C.CString` 前拒绝嵌入 NUL 的路径。

## 5. 构建与部署

Windows SDK 输入为四个官方头文件 `ThostFtdcMdApi.h`、`ThostFtdcTraderApi.h`、`ThostFtdcUserApiDataType.h`、`ThostFtdcUserApiStruct.h`，以及同版本的行情和交易导入库。运行时 DLL 与头文件、导入库应配套。原型从本机相邻的 `ctp2rs` 仓库读取 SDK，正式构建不应依赖该仓库的路径。

原型实际通过的 `ctp/lib_windows_amd64.go` 配置如下。

```go
package ctp

/*
#cgo CPPFLAGS: -I${SRCDIR}/lib/v6.7.13_20260225_winApi
#cgo CXXFLAGS: -std=c++11
#cgo LDFLAGS: -L${SRCDIR}/lib/v6.7.13_20260225_winApi -lthostmduserapi_se -lthosttraderapi_se
#cgo LDFLAGS: -static-libgcc -Wl,-Bstatic -lstdc++ -lwinpthread -Wl,-Bdynamic
*/
import "C"
```

`ctp_dyn/lib_windows_amd64.go` 只复用头文件和运行库设置。

```go
package ctp_dyn

/*
#cgo CPPFLAGS: -I${SRCDIR}/../ctp/lib/v6.7.13_20260225_winApi
#cgo CXXFLAGS: -std=c++11
#cgo LDFLAGS: -static-libgcc -Wl,-Bstatic -lstdc++ -lwinpthread -Wl,-Bdynamic
*/
import "C"
```

几个影响实现选择的实测结果如下。

- Go 1.27.5 拒绝了 `-l:thostmduserapi_se.lib`。改用普通 `-lthostmduserapi_se` 和 `-lthosttraderapi_se` 后，MinGW 能在仅有头文件和 `.lib` 的 SDK 编译目录中完成链接。
- 只指定 `-static-libgcc -static-libstdc++` 时，测试程序仍直接依赖 `libwinpthread-1.dll`。局部静态链接上述运行库后，两份测试 EXE 的 PE 导入表都没有 MinGW 运行库 DLL。最后恢复 `-Bdynamic`，避免后续库沿用静态搜索方式。
- 最终 `ctp` 测试 EXE 直接导入两个官方 DLL 的四个入口。`ctp_dyn` 测试 EXE 没有官方 CTP DLL 导入项。两者都仍使用 Windows 系统运行库。
- 编译器本身仍需要完整的 MinGW 环境。此前的 `libgmp-10.dll` 由 `cc1plus.exe` 直接依赖，在两个官方 DLL 的直接导入表中均未出现。本机正常编译环境可构建，首次受限环境中的具体加载失败原因未完全定位。

静态链接运行库的参数会参与最终应用的链接。合入前应检查同时使用其他 cgo 包的应用，并在未安装 MSYS2 的机器上验证部署。不能仅凭测试 EXE 的直接导入表推断所有下游程序的传递依赖。

## 6. 平台隔离与回归边界

### 6.1 三个比较基线

| 基线 | 内容 | 用途 |
| --- | --- | --- |
| A | 仓库 `1c4a8b3` | 现有行为 |
| B | A 加公共修复 | 单独审查 ABI、释放、空切片和失败回收 |
| C | B 加 Windows 适配 | 评估 Windows 新文件与条件编译的影响 |

Go 构建系统按 `_windows_amd64.go` 和 `_windows_amd64.cxx` 后缀选择文件。Windows 专用链接参数只出现在这两份 Go 配置文件中。保留原有 Linux 和 macOS 的 SDK 搜索路径、rpath、framework、`-ldl` 以及 `tts`、`openctp` 标签选择。

在 `ctp_dyn` 的两个公共 C++ 源文件中，原型以 `#ifndef _WIN32` 包住以下五处 POSIX 内容。

1. `<dlfcn.h>` 引用。
2. Unix C++ 修饰符号常量。
3. 带动态库路径的构造函数。
4. 管理 `dlclose` 的析构函数。
5. 用 `dlsym` 获取版本的成员函数。

其他请求、回调和 SPI 注册逻辑继续共享。Windows 平台实现由 `loader_windows_amd64.cxx` 提供。建议对其他 Windows 架构给出明确的未支持提示，避免只有链接期未定义符号。

### 6.2 已执行的静态回归

| 目标 | 默认标签 | `tts` | `openctp` | 原生运行 |
| --- | --- | --- | --- | --- |
| Linux amd64 | 相同 | 相同 | 相同 | 未执行 |
| macOS amd64 | 相同 | 相同 | 相同 | 未执行 |
| macOS arm64 | 相同 | 相同 | 相同 | 未执行 |

“相同”表示 A、B、C 三份源码在 `CGO_ENABLED=1` 下，通过 `go list` 得到的 Go、cgo、C++、包内测试文件选择和四类编译链接参数，在归一化项目根路径后相同。共 9 组配置，每组检查两个包。这个检查能发现平台文件误选和参数污染，不能发现共享源码内部行为变化。

另外对 **B 与 C** 做了以下检查。

- 现有 Go 源文件、包装头文件和 `ctp` 的公共 C++ 文件内容一致。
- 使用 Clang 的三个目标平台及各自的真实 SDK 头文件，对 `ctp_dyn` 的行情、交易 C++ 源码预处理。因缺少目标系统 sysroot，移除了系统头文件引用。忽略空白后，六组输出一致。

**A 与 B 存在行为差异。** 特别是 `Release` 现在可能触发 `dlclose`，以及返回负数时 Go 结果发生变化。以上静态检查不覆盖这些风险。Linux 和两种 macOS 架构均需原生编译、链接、运行测试。

## 7. 资源所有权与错误处理

### 7.1 生命周期

| 资源 | 所有者 | 释放位置 |
| --- | --- | --- |
| SDK API 对象 | 官方 SDK 创建，包装层持有使用权 | 调用 API 的虚方法 `Release()` 一次 |
| C++ SPI 包装对象 | MinGW 包装层创建 | 由同一包装层使用具体派生类指针 `delete` |
| `cgo.Handle` | Go API 实例 | SDK 停止回调、原生释放返回后删除 |
| 动态库引用 | 每个 `ctp_dyn` 实例 | 原生 API 释放后，按成功加载次数归还引用 |
| 回调参数指针 | SDK | 使用者在回调内读取，跨回调保留时先复制 |

避免跨编译器释放对方分配的对象。边界维持原有指针、基础类型与 C 结构体，避免让 STL 对象、C++ 异常和内存分配器跨模块传递。

正常释放有两条路径。每条路径都必须让 SDK 的 `Release()` 恰好执行一次。

```text
ctp
  Go 检查 apiPtr → 注销 SPI → 原生 Release → delete 包装对象
                → 清空 apiPtr → 删除 cgo.Handle

ctp_dyn
  Go 检查 apiPtr → delete 包装对象
                → 析构函数内注销 SPI → 原生 Release → 归还库引用
                → 返回 Go → 清空 apiPtr → 删除 cgo.Handle
```

现有动态包装类的析构函数已经负责释放 SDK 对象。若先调用原生 `Release()` 再直接 `delete` 而未转移所有权，会有双重释放风险。原型让 `ctp_dyn` 的 C 释放入口只销毁包装对象，由析构函数负责清理。

原型通过顺序重复 `Release()` 测试。判空只能处理顺序调用，不能解决并发释放。建议由所有者 goroutine 在其他 API 调用结束后释放，回调中通过 channel 通知所有者。回调线程内释放、释放与请求并发、回调尚未退出时删除 handle 均未验证。正式实现需明确线程契约，并覆盖最后一次回调与释放竞态。

### 7.2 构造失败

原型先应用 Option 和准备流文件目录，再分配 `cgo.Handle`。动态包装对象的 API 指针和库句柄初始为 `nullptr`。工厂或符号解析失败时销毁已创建的包装对象，释放已经取得的库引用。Go 收到空指针后删除 handle 并触发可恢复的 panic。

| 故障 | 当前证据与建议 |
| --- | --- |
| DLL 路径不存在、行情误传交易 DLL | Windows 动态原型已验证失败可回到 Go，进程可以继续运行 |
| 工厂返回空指针 | 行情测试库已覆盖，禁止继续调用 `RegisterSpi` |
| `ctp` 直接依赖的 DLL 缺失 | 属于进程加载故障，Go 构造函数可能没有执行机会 |
| Unix `dlopen` 或 `dlsym` 失败 | 原有分支仍有 `exit(-1)`。建议另行迁移，单独测试调用方行为变化 |
| SDK 版本不兼容 | 原型只检查所需入口。正式实现应在调用工厂前给出明确诊断 |

现有构造函数只返回 `thost.MdApi` 或 `thost.TraderApi`。建议首期保持签名，补足错误阶段、DLL 路径、缺失符号及 Windows 错误码。原型的通用 `CTP SDK creation failed` 信息不足。若需要无 panic 的接口，可另行评审返回 `error` 的构造函数。

### 7.3 官方交易 DLL 的卸载行为

独立 C 程序直接调用 `LoadLibraryEx`、`FreeLibrary` 和 `GetModuleHandle`，没有经过 Go 或包装层。两次 `FreeLibrary` 各自返回成功。行情 DLL 随即不再映射，交易 DLL 在 500 ms 后仍可查询到模块句柄。

这说明“归还本实例持有的引用”和“模块从进程中消失”需要分别验证。当前没有证据能确定交易 DLL 留驻的具体原因。禁止为了强制卸载而循环调用 `FreeLibrary`。需要可靠切换不兼容 SDK 时，建议采用独立进程或重启。

## 8. 公共代码缺陷与修复范围

### 8.1 行情返回值宽度

[ctp_dyn/mdapi_impl.go](../ctp_dyn/mdapi_impl.go) 中的 `Join`、四个订阅与退订方法、`ReqUserLogin`、`ReqUserLogout`、`ReqQryMulticastInstrument` 共 8 个 cgo 声明使用 `int64_t`，对应的 [C++ 实现](../ctp_dyn/mdapi_wrap.cxx) 返回 `int`。原型将这些声明改为 C `int`，保持 Go 公开方法的 `int` 签名。

| 测试库返回 | 修复前 Go 读取 | 修复后 Go 读取 |
| ---: | ---: | ---: |
| -1 | 4294967295 | -1 |
| -12 | 4294967284 | -12 |
| -13 | 4294967283 | -13 |
| -14 | 4294967282 | -14 |

这些错误值是 Windows x64 本次复现结果。其他平台上声明不一致同样需要修正，具体错误表现可能不同。建议将 C 声明和定义的签名一致性加入持续测试。

### 8.2 空订阅列表

两包的四个行情订阅/退订方法均应避免 `&cinlist[0]` 在零长度切片上越界。原型使用 `var cinlist []*C.char` 和 Go 1.20 的 `unsafe.SliceData(cinlist)`，无合约时向 C++ 传递 `nullptr, 0`。必须保留 nil 切片语义，非 nil 的空切片不保证得到空指针。

测试替身已验证 `UnSubscribeForQuoteRsp()` 收到空指针和零长度。正式回归要将四个方法全部纳入测试。真实柜台对零合约的业务语义尚未确认，调用方仍应检查 SDK 返回码。

## 9. ABI 验证与适用边界

### 9.1 虚函数与数据布局

将 Windows、Linux 和 macOS 三套 6.7.13 头文件按声明顺序提取后，346 个虚方法的名称与顺序一致。它们分别来自 15 个行情 API 方法、13 个行情 SPI 回调、140 个交易 API 方法和 178 个交易 SPI 回调。名称和顺序相同不代表已逐项证明全部二进制签名一致。

在 Windows amd64 上，分别用 MSVC 与 MinGW 编译布局探针，输出每个结构体的 `sizeof`、`alignof`，以及每个字段的 `offsetof` 和大小。Go 侧用反射获取对应信息。比较时忽略字段名大小写以适配 Go 导出字段。

| 检查项 | 结果 |
| --- | --- |
| 三端官方头文件 | 各 519 个结构体，提取的字段声明一致 |
| Windows MSVC 与 MinGW | 519 条结构体记录、5666 条字段记录，合计 6185 条全部一致 |
| 当前 [thost/ctp_struct.go](../thost/ctp_struct.go) | 516 个结构体 |
| 行情、交易 API/SPI 头文件直接引用的类型 | 238 个全部存在，Windows 下对齐、大小、字段偏移及字段大小均匹配 |

其他类型发现三处结构体定义不完整，尺寸单位为字节。

| Go 类型 | Go 大小 | SDK 大小 | 缺失字段及影响 |
| --- | ---: | ---: | --- |
| `CThostFtdcReqUserLoginSMField` | 436 | 452 | 缺 `SMSCode`，后续 `BrokerName`、`AuthCode`、`AppID`、`PIN` 的偏移均相差 17 字节 |
| `CThostFtdcIpAddrParamField` | 516 | 580 | 缺 `SysName` |
| `CThostFtdcTGIpAddrParamField` | 532 | 596 | 缺 `SysName` |

另有三个 SDK 类型未在 Go 中定义。

- `CThostFtdcAppAuthenticationCodeField`
- `CThostFtdcUserDRIBypassField`
- `CThostFtdcNotifyQueryFutureAccountBySecField`

上述六个类型都未被本版 API/SPI 头文件直接引用。建议继续共享一份 `thost`，单独补齐缺失定义并评估对外部结构体字面量、序列化格式和已有数据的影响。不要为 Windows 复制整套结构体。

### 9.2 结论的适用范围

本次验证支持 MinGW 生成的包装类与指定 Windows x64 SDK 通过现有虚函数接口双向调用。结论限定于该 SDK、接口形态、编译器组合和测试覆盖的行为。编译器升级、SDK 变更、虚析构函数、新增基类、按值传递复杂 C++ 类型或调用约定变化，都需要重新核对。

若新版本出现无法通过现有 ABI 测试的接口，可评估用 MSVC 编译一个窄 C 接口桥接层。届时需要增加桥接 DLL 的构建、版本管理和部署，首期没有这项依赖。

## 10. 测试证据与复现方法

### 10.1 环境与输入

| 项目 | 本次环境 |
| --- | --- |
| 操作系统与架构 | Windows amd64 |
| Go | 1.27.5，项目 [go.mod](../go.mod) 声明 Go 1.20 |
| cgo 工具链 | MSYS2 UCRT64，MinGW-w64 GCC 16.2.0 |
| 测试替身 | Visual Studio Build Tools，MSVC x64 `cl.exe` |
| 官方 SDK | `v6.7.13_20260225_winApi` |
| 交易 API 返回版本 | `v6.7.13_20260225 14:16:30.12079` |

原始 DLL 的 SHA-256 用于复核测试输入。

```text
12440F65E58D1204B0C1B294658F676765A91A13D2BC9255471DD8D4A747BAE3  thostmduserapi_se.dll
ABCFF74F93A5A017179180A7C4353D42283F633FFBC8947023FF625533AFDEBE  thosttraderapi_se.dll
```

### 10.2 按证据来源区分结果

| 测试来源 | 检查内容 | `ctp` | `ctp_dyn` |
| --- | --- | --- | --- |
| 官方 DLL | 本机回环，行情与交易分别 3 轮 | 6 次断线回调 | 6 次断线回调 |
| MSVC 行情替身 | 两实例、13 个回调的顺序与参数、负数返回值和重复释放 | 通过 | 公共修复后通过 |
| MSVC 交易替身 | 两实例分别核对 128 个固定签名请求，登录和 Join 单独检查 | 通过 | 通过 |
| MSVC 交易替身 | 原生线程逐项触发 178 个 SPI 回调 | 通过 | 通过 |
| 动态加载故障注入 | 文件缺失、错误模块、空工厂、行情双实例释放顺序 | 不适用 | 通过 |
| PE 导入表 | 官方 DLL 直接依赖数 | 2 | 0 |
| PE 导入表 | MinGW 运行库 DLL 直接依赖数 | 0 | 0 |
| SimNow | 认证、登录、订阅和只读查询 | 未执行 | 未执行 |

**官方回环。** Go 在 `127.0.0.1` 监听临时端口。SDK 发起连接后，服务端读取握手字节并关闭写方向。原生线程通过现有 C++ SPI、Go 导出函数和 `cgo.Handle` 将断线事件送回用户 SPI。测试只等待前置事件，本次实际记录均为断线。该测试无需账号，未进行协议登录。

**MSVC 替身。** 使用官方头文件编译与生产库同名的独立测试 DLL，由其原生线程调用 MinGW 派生的 SPI。交易请求根据 C++ 方法名生成可识别的负返回值，检查 Go 调用是否落到预期槽位。178 个回调的遍历校验顺序、空指针及适用的整数和布尔参数。另用代表性的非空响应、订单、行情等对象验证字段内容。没有为每个回调构造完整业务报文。

**多实例。** 测试用不同请求编号、生产模式和私有流序号区分实例。动态行情先释放一个实例后，另一个实例仍能调用 `GetTradingDay()`。这不等同于验证并发销毁或不同版本 SDK 共存。

### 10.3 在已准备的原型目录复跑

以下 PowerShell 示例要求当前目录为带有原型测试的模块根目录。原型 `ctp/lib/v6.7.13_20260225_winApi` 已放置头文件和导入库，`$sdk` 指向独立的官方 DLL 目录，`$fixtures` 指向已编译的 MSVC 替身目录。两个目录均包含同名的两个 DLL。原始仓库基线没有这些测试。正式合入时应同时提交测试源码和替身构建脚本。

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "gcc"
$env:CXX = "g++"
$toolPath = $env:Path
$sdk = (Resolve-Path "../sdk").Path         # 改为官方 DLL 目录
$fixtures = (Resolve-Path "../fixtures").Path

go test -c -o ctp.test.exe ./ctp
go test -c -o ctp_dyn.test.exe ./ctp_dyn
llvm-readobj --coff-imports ./ctp.test.exe ./ctp_dyn.test.exe
llvm-readobj --coff-exports "$sdk/thostmduserapi_se.dll" "$sdk/thosttraderapi_se.dll"
```

先运行官方回环。验证每个包均有 3 次行情和 3 次交易事件，确认测试没有因环境变量缺失而跳过。

```powershell
$env:FIXTURE = ""
$env:Path = "$sdk;$toolPath"
$env:CTP_MD_LIBRARY = "$sdk/thostmduserapi_se.dll"
$env:CTP_TRADER_LIBRARY = "$sdk/thosttraderapi_se.dll"
foreach ($pkg in "ctp", "ctp_dyn") {
    & "./$pkg.test.exe" "-test.v" "-test.run=Loopback|TestUnload" "-test.count=3" "-test.timeout=35s"
    if ($LASTEXITCODE -ne 0) { throw "$pkg loopback failed" }
}
```

再用独立进程运行测试替身。**EXE 所在目录不得放置同名官方 DLL**，否则 `ctp` 可能优先加载它。替身测试在批量调用请求前检查版本字符串。任何版本不匹配都应立即中止。全量请求探针仅用于测试替身。

```powershell
$env:FIXTURE = "1"
$env:Path = "$fixtures;$toolPath"
$env:CTP_MD_LIBRARY = "$fixtures/thostmduserapi_se.dll"
$env:CTP_TRADER_LIBRARY = "$fixtures/thosttraderapi_se.dll"
foreach ($pkg in "ctp", "ctp_dyn") {
    & "./$pkg.test.exe" "-test.v" "-test.run=TestNative|TestTraderBindings|TestAllSPI|TestUnload" "-test.timeout=25s"
    if ($LASTEXITCODE -ne 0) { throw "$pkg fixture failed" }
}
$env:Path = $toolPath
```

建议在独立终端运行，退出后不保留测试环境变量。替身扩展了仓库现有测试材料，需根据 Windows 头文件生成交易默认实现和 178 个回调触发代码。仅编译基线的 `ctp_purego/testdata` 无法复现扩展覆盖率。

## 11. 合入计划与待决项

### 建议拆分

| 顺序 | 变更 | 验收条件 |
| --- | --- | --- |
| 1 | 共享测试与 ABI 基线 | 两包可独立运行替身测试，负值错误可复现，布局报告列出已知差异 |
| 2 | 返回值宽度、空列表 | Unix 和 Windows 的请求状态、零长度参数回归通过 |
| 3 | 资源所有权、构造失败与释放 | 原生多实例、重复释放、失败路径、最后一次回调与卸载时机均有覆盖 |
| 4 | Windows 构建配置、四个符号、平台加载文件 | 官方回环、替身、导入表和干净环境验证通过，Unix 编译参数与预处理结果不变 |
| 5 | 独立维护 `thost` 差异 | 补齐缺失类型与字段，评估下游兼容性后单独发布 |

Windows 原型基于公共修复构建。尤其是空工厂处理和 `ctp_dyn` 析构路径，不能只复制 Windows 新文件就认为资源管理已经完整。若公共释放修改暂时无法通过 Unix 回归，应先保留原有 Unix 生命周期，再单独评审 Windows 的所有权边界。

### 合入前检查清单

- [ ] 确定官方头文件、导入库和 DLL 的分发方式，核对再分发条件。构建脚本不依赖开发者机器的绝对路径。
- [ ] 在 Linux amd64、macOS amd64/arm64 原生环境跑默认、`tts`、`openctp` 编译和适用的回环、替身测试。重点检查释放后残留线程和 `dlclose`。
- [ ] 在 Windows 干净环境运行两份 EXE，验证仅部署官方 DLL 即可启动。另验证 `ctp_dyn` 只加载行情或交易一侧时，另一侧 DLL 可以缺失。
- [ ] 验证两个包同时导入、与其他 cgo 依赖同时链接、含中文和空格的 DLL 路径及流目录。
- [ ] 补齐 Windows 失败诊断和版本策略，覆盖缺少依赖、错误架构、缺符号、版本不匹配及空工厂。
- [ ] 完成连续创建释放及并发边界测试，明确回调线程、业务 goroutine 和 `Release` 的使用约束。
- [ ] 用获授权的 SimNow 测试环境完成认证、登录、行情订阅、只读查询与断线重连。默认不发单，不在源码或日志中记录凭证。

### 需要评审者决定

1. **版本范围**。建议首版只声明已验证的官方 6.7.13 Windows amd64，第三方库逐个建立兼容性记录。
2. **SDK 分发**。建议沿用版本化目录布局。头文件、导入库和运行时 DLL 是否随仓库分发，分别确认。
3. **链接参数**。建议优先采用实测可消除 MinGW 运行库直接依赖的局部静态链接方案，并以混合 cgo 应用测试作为默认启用条件。
4. **错误接口**。建议先维持构造签名，保留可诊断的失败信息。返回 `error` 的新接口可单独设计。
5. **公共释放的合入顺序**。建议将生命周期修改独立提交并完成 Unix 原生回归，允许单独回退。保持 Windows 功能与结构体补全分别评审。
