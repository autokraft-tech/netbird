# Windows 隔离实验安装

仅限已授权、可回滚的 Windows 10/11 x64 实验虚拟机。此 ZIP 未签名，不允许在生产现场部署。先对 HMI 和 PLC 虚拟机做快照。退出托盘和设置程序，安排维护窗口。停止服务会断开该主机全部 VPN 连接，必须有本地控制台。

1. 使用官方 0.86.1 的标准安装。要求签名有效的 netbird.exe、netbird-ui.exe 和已核验来源的同包 wintun.dll 位于 C:\Program Files\NetBird。托盘沿用官方 WebView2 和快捷方式。安装脚本仅支持同版本迁移，不提供首次注册。确认 NetBird 服务由 LocalSystem 自动启动且正在运行，状态根为 C:\ProgramData\NetBird，不支持 NB_STATE_DIR、自定义路径或便携安装。记录 Peer ID、管理地址、账号及网卡基线，避免复制凭据。
2. 在管理端撤销本机的 PLC 路由和资源分配，确认远端不可达。关闭该组官方自动和强制更新，暂停 Intune、包管理器、MSI 修复及计划分发，见 upgrade.md。脚本参数是运维人员确认，无法代替管理端核查。
3. 通过受信通道核对 ZIP 的 SHA256，解压至仅管理员可写的新目录。包内 SHA256SUMS 只检查损坏，攻击者可同时替换脚本和清单。检查系统策略允许执行已核验的脚本，不要绕过执行策略。使用 64 位管理员 Windows PowerShell 5.1，进入解压目录执行以下命令。

```powershell
.\Install.ps1 -RoutesWithdrawn -ExternalUpdatesFrozen
```

4. 脚本检查签名、版本、服务路径和包内容，拒绝已有 NexBird 目录、同名设置程序或快捷方式。新建 C:\ProgramData\NexBird（SYSTEM 与 Administrators 完全控制，Users 只读），将原客户端与官方目录 JSON 快照存入其中仅管理员及 SYSTEM 可读的 backup。停服后原位替换客户端，原服务、账号、配置、托盘、驱动保持原有路径。Windows 防火墙仍由上游 uspfilter 的 WindowsInterfaceAllower 管理，安装脚本不额外放行端口。请在启停前后比对现场防火墙规则和安全产品对未签名程序的策略。
5. 从开始菜单打开 NexBird Settings。确认已暂停，核对原 Peer 身份、VPN 和版本，选择 PLC 网卡、辅助地址和全部需保护的目标，检查后应用。确认状态与抓包，再逐条恢复实验路由。若存在签名、身份、地址或版本偏差，停止恢复路由，参阅 rollback.md。

