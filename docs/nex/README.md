# NexBird 工业网关 0.86.1-nex.2

Windows amd64 未签名实验构建。仅替换 HMI 上官方 0.86.1 的后台客户端并新增独立设置程序。禁止在开发机或生产现场安装。工程站继续使用官方客户端。目标是使 HMI 保持 .2，授权的远程 IPv4 TCP/UDP 资源连接使用 .250。首版已观察到双路由共存，新版仍需双虚拟机复验。

- [本版状态](delivery.md) · [首版验收报告](acceptance-report.md) · [阶段记录](PROGRESS.md) · [实验步骤](lab-validation.md)
- [设计](architecture.md) · [网络与地址管理](network-design.md) · [安全边界](security-considerations.md)
- [构建](windows-build.md) · [安装](windows-installation.md) · [配置](configuration.md) · [排障](troubleshooting.md) · [回滚](rollback.md)
- [基线](baseline.md) · [计划](development-plan.md) · [更新策略](upgrade.md) · [上游维护](upstream-maintenance.md) · [接入清单](upstream-touchpoints.md)

默认暂停。首次启用、恢复旧策略、升级和卸载前先撤销资源授权，并保留带外控制台。所有设置操作以窗口提示为准。
