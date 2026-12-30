# 阶段进度

在 feature/windows-source-binding 继续。每阶段的证据和下一步如下，最终哈希见 acceptance-report.md。

|阶段|已完成和主要文件|自检结果|遗留和下一步|
|---|---|---|---|
|1 基线|baseline.md、development-plan.md|原版 Windows 构建及转发器测试通过|核对 HMI 版本|
|2 路径|architecture.md、upstream-touchpoints.md|核对 7 个注册、拨号和监听点|升级重新清点|
|3 配置|nex/config|格式、摘要、ACL、恢复测试通过|实机 ACL、断电测试|
|4 拨号|nex/binding、client/firewall/uspfilter|回环、Winsock、撤销及 UDP 回收通过|T08、T09、T14|
|5 地址|nex/network、network-design.md|模拟 IP Helper 和事务测试通过|T05、T06、T19、T22|
|6 设置|nex/settings、configuration.md|离屏 WinForms 与服务顺序测试通过|T04、中文系统多 DPI|
|7 生命周期|gateway_windows.go、service_windows.go|停服写入顺序和并发关闭通过|T15–T20|
|8 诊断|log_windows.go、main_windows.go|编译通过|实机日志轮转、权限和告警|
|9 回归|各包测试与 test.ps1|Windows 定向测试、vet 和 Linux 交叉编译通过|需 GCC 跑 race，需 lint 工具|
|10 安装|packaging/nex、scripts/nex|脚本解析、临时文件替换、构建与验包通过|签名、迁移和失败回滚|
|11 更新|supported_windows.go、upgrade.md|安装入口拒绝测试通过|管理端指令及外部软件分发实测|
|12 维护|check-upstream.ps1、verify-upstream-integration.ps1|当前基线临时工作树验证通过|下一正式版重跑|
|13 实验|lab-validation.md|25 项均 Pending|授权后按手册执行，尤其反向请求和通知|
|14 交付|README.md、acceptance-report.md|本地源码和实验构建|验收证据未齐，禁止发布|

## nex.2

首版 VM 报告见 delivery.md。新版完成简化设置、默认选项、地址事务期间的 /0 和 /1 检查、独立安装与卸载程序。分支角色见 AGENTS.md。真实 VM 升级、卸载、断网复现及完整验收仍待执行。
