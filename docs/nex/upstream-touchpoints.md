# 官方文件接入清单

基线 v0.86.1。用 git diff --stat --diff-filter=M v0.86.1 HEAD 复核。5 个上游实现文件共 +26 / -10，另有 AGENTS.md 的分支、验证和同步约定。新增测试独立存放，未修改模块、协议、鉴权、官方配置或 GUI。

|文件（相对 client）|增删|必要性和复核|验证|上游可能性|
|---|---|---|---|---|
|firewall/uspfilter/filter.go|+2 −1|determineRouting 拒绝原生旁路，审查每个 nativeRouter 写入|TestNexBirdRejectsNativeBypass、RouteACL|定制策略保留本地|
|firewall/uspfilter/forwarder/forwarder.go|+3|New 在注册处理器前加载，核对 Stop 取消上下文|临时合并检查、T18|可讨论拨号注入|
|firewall/uspfilter/forwarder/tcp.go|+3 −3|handleTCP 最终目标经唯一出口，检查回环判定顺序|TestTCPSource、TestEgressesOverlay、T08|可讨论拨号注入|
|firewall/uspfilter/forwarder/udp.go|+15 −5|handleUDP 与 proxyUDP，核对先查缓存、发送前回环检查和双向退出，回收只删原对象|TestNexBirdUDPReuseAndEviction、TestUDPSourceAndRevocation、T09|同元组清理保护可独立讨论|
|internal/updater/supported_windows.go|+3 −1|拒绝官方安装，审查 SetVersion、Install、所有 RunInstallation 调用|TestNexBirdRejectsOfficialInstaller、T18|定制策略保留本地|

地址、配置、日志和界面都不依赖 client/internal。耦合点集中在转发器构造、Cancel 生命周期、缓存所有权、路由选择和更新器能力判断。新增出口即使编译通过也需重新审查。

## nex.2 维护记录

- 基线为 dbbf6a730b75af45b6b62b0805b5ed6b14f14048。新增 client/internal/nex 的两个构建入口隔离普通拨号和 Windows 定制引擎。代理镜像不复制根目录 nex，普通转发器直接导入定制包会导致代理构建失败。修复后代理端到端测试已通过。
- nex/config、binding、network、settings 分别管理策略、套接字、地址归属及出口检查、设置与诊断。设置默认开启协议、地址管理与严格保护。首次安装保持暂停。配置变更需管理员确认。
- packaging/nex 与 scripts/nex 负责构建、校验、更新和恢复。独立安装器与卸载器只对隐式 Restricted 的子进程指定 RemoteSigned。卸载只删除已确认归属的地址和已登记文件。
- Windows 用户桌面通过 IsWindowVisible 检查普通窗口和模态窗口。系统服务会话 0 没有用户桌面，验证实际启动参数和离屏像素。两种环境均检查隐藏窗口回归。常规验证保留 Windows 原版和定制两种构建，跨平台检查改为 -CrossPlatform 显式触发。
- .github/workflows 新增 nexbird-windows.yml 运行定制测试及安装包自检。golangci-lint.yml 对定制主线仅选择 Windows Go 检查，保留拼写检查。golang-test-linux、golang-test-darwin、golang-test-freebsd、mobile-build-validation、wasm-build-validation、reverse-proxy-e2e、release、release-scripts-test、install-script-test 和 test-homebrew-cask 仅排除目标为 nexbird/stable 的 PR。保留其他目标、推送和标签触发规则。
- 用户授权按 Windows 工业客户端范围配置 fork。未修订官方仓库、分支保护或签名配置。升级前按 [同步指南](upstream/AGENTS.md) 逐项复核。真实 VM 的升级、出口切换、ADS 通知和重启后卸载仍待验证。
