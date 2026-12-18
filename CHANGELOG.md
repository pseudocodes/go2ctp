# Changelog

## [6.7.16] - 2026-12-18

- Windows amd64 和 Linux amd64 升级到官方 CTP `v6.7.16_20261103`。头文件、错误码和升级说明统一为 UTF-8。行情仅支持 TCP。
- `thost`、`ctp`、`ctp_dyn` 和 `ctp_purego` 增加 `ReqQryMaxOrderVolumeWithPrice`、`ReqQryInstrTradeLimit` 及对应响应，增加 `OnRtnParkedOrder` 和 `OnRtnParkedOrderAction`。直接实现交易接口的代码需同步更新。
- 增加交易所报撤频率限制参数、合约交易限制结构体、预埋单发送失败状态及错误码 166。
- 补齐原有结构体中遗漏的字段，包括 `CThostFtdcReqUserLoginSMField.SMSCode` 以及 `CThostFtdcIpAddrParamField` 和 `CThostFtdcTGIpAddrParamField` 的 `SysName`。使用这三个结构体的代码请按字段名初始化。
- 交易虚表顺序发生变化。Windows 和 Linux 需配套 6.7.16 动态库。本分支暂停 macOS 支持，旧版 framework 不参与构建和 vendoring。

## [Unreleased] - 2026-12-18

### Added

- 新增 Windows amd64 官方 CTP 6.7.13 SDK。`ctp` 和 `ctp_dyn` 均支持使用 MinGW-w64 或 LLVM Clang 编译。前者通过导入库链接，启动时需要行情和交易 DLL，后者在创建实例时按路径加载 DLL。
- 新增 `ctp_purego` 行情和交易接口，支持在 Windows amd64、Linux amd64 和 macOS amd64/arm64 上使用 `CGO_ENABLED=0` 构建。运行时通过 `MdDynamicLibPath` 和 `TraderDynamicLibPath` 指定对应的 SDK 动态库。
- Windows 下的 `ctp_purego` 默认使用 purego，可通过 `MdBackend` 和 `TraderBackend` 为单个实例选择 `BackendSyscall`，也可使用 `-tags ctp_syscall` 仅编译 syscall 后端。
- 新增 SimNow 行情订阅和交易查询示例，补充 SDK 回环、原生线程回调及多实例测试。

### Changed

- Windows 下的 cgo 封装默认静态链接 MinGW 运行库，需要共享运行库时可使用 `-tags ctp_shared_runtime`。CTP DLL 仍需单独部署。
- Windows amd64 关闭 cgo 时，导入 `ctp` 或 `ctp_dyn` 会触发编译期提示。仅复用 SPI 基类的无 cgo 项目可改用 `ctp_purego.BaseMdSpi` 和 `ctp_purego.BaseTraderSpi`。
- 移除官方 6.7.13 SDK 未声明的 `thost.TraderSpi.OnRtnSMSVerifyInfoFromSec`，同步移除 `ctp` 和 `ctp_dyn` 的 `BaseTraderSpi` 对应方法及 `OnRtnSMSVerifyInfoFromSecCallback` 字段。使用该字段初始化 SPI 的代码需删除对应赋值。

### Fixed

- 修正 `ctp_dyn` 行情接口的 cgo 返回值声明，保留 C `int` 返回的负数。
- 修复下游项目执行 `go mod vendor` 后缺少 SDK 文件和共享头文件的问题。`ctp_dyn` 仅收集编译所需的头文件，`ctp` 额外收集链接和运行所需的库，`ctp_purego` 不引入 SDK 文件。

## [Unreleased] - 2026-08-08

### Added

- 新增 MacOS 平台 CTP SDK v6.7.13_MacOS_20260529 (`ctp/lib/v6.7.13_MacOS_20260529`)，framework 为 x86_64 + arm64 universal
- `ctp` package 恢复 `#cgo darwin` 静态链接配置，通过 `-F` / `-framework` / `-rpath` 绑定新版 framework
- `ctp_dyn` package 补充 `#cgo darwin` 头文件路径，默认与 `tts`/`openctp` 两种构建均可在 MacOS 下编译
- 新增 `.clang-format` 固定 wrap 代码风格 (等价 WebKit 预设)，并在 `ctp/lib/` 下以 `DisableFormat` 排除官方 SDK 头文件，避免编辑器 format-on-save 产生大规模无关重排

### Changed

- MacOS 版本 SDK 的 `ReqUserLogin` 自 v6.7.13 起已与 Linux 统一为两参数接口，移除 `ctp` / `ctp_dyn` 中 `#ifdef __APPLE__` 及 `runtime.GOOS == "darwin"` 的平台分支
  - wrap 层 `ReqUserLoginMac` 与 `TraderSystemInfo` 选项仅为兼容旧调用保留，`length` / `systemInfo` 不再传递给登录接口，穿透式信息请使用 `RegisterUserSystemInfo` / `SubmitUserSystemInfo`
- 修正 `ctp_dyn/lib_tts.go` 中仍指向已删除的 v6.7.11 目录的 linux 头文件路径
- 修正 `ctp_dyn` 动态库路径校验：扩展名比较缺少前导点，且 MacOS framework 二进制不带扩展名
- 更新 sample 中 MacOS 动态库路径至新版 framework
- 更新 README：版本号、平台库目录对照表、FAQ A.06 / A.07 / A.08

## [Unreleased] - 2026-04-03

### Changed

- 新增分支 6.7.13 对应官方 CTP 库版本 v6.7.13_20260225
- 同步更新 ctp 和 ctp_dyn 封装代码
- master 分支对应最新 CTP 版本

### Added

- 新增 TraderSpi 回调接口: OnRtnPrivateSeqNo, OnRspGenSMSCode, 套利确认系列 (OnRspSpdApply 等), 套保确认系列 (OnRspHedgeCfm 等)
- 新增 TraderApi 请求方法: ReqGenSMSCode, 套利确认系列 (ReqSpdApply 等), 套保确认系列 (ReqHedgeCfm 等)
- SubscribePrivateTopic 接口新增可选参数 nSeqNo，支持从指定序号开始重传私有流
- 新增枚举值 THOST_TERT_RESUME_FROM_SEQ_NO
- 新增数据类型: DeviceTagType, SMSCodeType, SMSContentType, SMSPhoneType, ApplyStatusType, CmbTypeType


## [Unreleased] - 2026-01-25
- 更新分支 6.7.11 更新封装代码
- master 分支对应最新 CTP 版本
- 更新 README 文档


## [Unreleased] - 2025-08-13
- 更新分支 6.7.11 对应官方 CTP 库版本
- 更新封装代码
- master 分支对应最新 CTP 版本
- 更新 README 文档


## [Unreleased] - 2024-09-13

### Changed

- 更新分支 6.7.7 对应官方 CTP 库版本
- 更新封装代码
- master 分支对应最新 CTP 版本
- 更新 README 文档

### comment
- 采用 libclang 重写了封装代码生成脚本
- 取消 ctp-mini golang 封装计划


## [Unreleased] - 2024-07-07

### Changed

- 更新分支 6.7.2 对应官方 CTP 版本
- 删除 ctp_cp 评测 package 目录，评测接入采用 ctp_dyn
- ctp_tts 更名为 ctp_dyn 
- master 分支对应最新 CTP 版本
- 更新 README 文档

### comment
- 为精简项目，除 CTP 头文件，非必要不再提供对应版本的库文件
- openctp 以及 CTP_CP 评测库请自行下载
- 推荐使用 ctp_dyn，不强制依赖库文件以及库文件路径，动态库可配置
- openctp 编译需添加参数，详见 FAQ


## [Unreleased] - 2024-04-05

### Changed

- Release 接口增加清空 RegisterSpi 操作
- 更新 README 文档


## [Unreleased] - 2024-03-11

### Changed

- 更新 README 文档，添加同类项目对比说明

## [Unreleased] - 2024-02-26

### Changed

- 修复某些 Linux 环境下 `uintptr_t` 在编译中无法识别的问题
- 调整 `linguist-language`


## [Unreleased] - 2024-01-29

### Changed

- TdApi 与 MdApi 接口定义文件移入 thost 目录, 各子目录对外接口统一
- 调整 Sample 样例代码

