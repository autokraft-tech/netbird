# 版本与更新控制

基线 0.86.1，定制版本 0.86.1-nex.2。官方 CLI、服务和托盘保持同版本协议。设置程序与 BUILD-INFO.json 展示定制身份。禁止伪报更高版本。每次安全修复需要同步评估、重建并重新验收。

官方链路由 Engine.handleAutoUpdateVersion 接收管理策略，updater.Manager.SetVersion 可以在 AlwaysUpdate 下主动启动更新，不依赖托盘。GUI 也能触发 TriggerUpdate。Windows installer 会停服并启动官方 MSI 或 EXE。仅隐藏通知或关闭设置项无法阻止强制更新。定制构建须通过 isAutoUpdateSupported 返回 false 拒绝两条安装路径。管理端应将该组排除在自动更新和强制更新之外，审查服务日志的 auto-update not supported 警告。官方托盘仍可能提示下载，禁止在 HMI 点击安装官方更新。

官方 client/netbird.wxs 使用 UpgradeCode 6456ec4e-3ad6-4b9b-a2be-98e81cb21ccf，ProductCode 由 WiX 生成，允许同版本升级。client/installer.nsis 也会停服并重装。实验脚本不会注册第二个产品，无法阻止外部管理员、软件分发或 MSI 自修复覆盖客户端。将其纳入变更冻结，定期比对 ProgramData 下 client.sha256、实际程序和可信包清单，检查设置程序的哈希告警。一旦偏离马上撤销资源并停服，重验抓包前禁止恢复。

首版 nex.1 原始二进制组合可按 windows-installation.md 原位升级至 nex.2。其他升级采用维护窗口。先撤销资源、确认无连接、保留快照和全部规则参数，按 rollback.md 恢复官方版，再离线切换到新定制包所需的同版官方安装，期间严禁恢复 PLC 路由。按 windows-installation.md 重新安装配置，核对原 Peer、辅助 IP、ACL、TCP/UDP 抓包与断网保护。禁止直接套用旧归属文件。通过完整验收后分批放行。
