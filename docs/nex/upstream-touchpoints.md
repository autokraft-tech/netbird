# 官方文件接入清单

基线 v0.86.1。用 git diff --stat --diff-filter=M v0.86.1 HEAD 复核。5 个上游实现文件共 +26 / -10，另有 AGENTS.md 增加 19 行分支约定。新增测试独立存放，未修改模块、协议、鉴权、官方配置或 GUI。

|文件（相对 client）|增删|必要性和复核|验证|上游可能性|
|---|---|---|---|---|
|firewall/uspfilter/filter.go|+2 −1|determineRouting 拒绝原生旁路，审查每个 nativeRouter 写入|TestNexBirdRejectsNativeBypass、RouteACL|定制策略保留本地|
|firewall/uspfilter/forwarder/forwarder.go|+3|New 在注册处理器前加载，核对 Stop 取消上下文|临时合并检查、T18|可讨论拨号注入|
|firewall/uspfilter/forwarder/tcp.go|+3 −3|handleTCP 最终目标经唯一出口，检查回环判定顺序|TestTCPSource、TestEgressesOverlay、T08|可讨论拨号注入|
|firewall/uspfilter/forwarder/udp.go|+15 −5|handleUDP 与 proxyUDP，核对先查缓存、发送前回环检查和双向退出，回收只删原对象|TestNexBirdUDPReuseAndEviction、TestUDPSourceAndRevocation、T09|同元组清理保护可独立讨论|
|internal/updater/supported_windows.go|+3 −1|拒绝官方安装，审查 SetVersion、Install、所有 RunInstallation 调用|TestNexBirdRejectsOfficialInstaller、T18|定制策略保留本地|

地址、配置、日志和界面都不依赖 client/internal。耦合点集中在转发器构造、Cancel 生命周期、缓存所有权、路由选择和更新器能力判断。新增出口即使编译通过也需重新审查。
