# Windows 实验安装与更新

适用 Windows 10/11 amd64 隔离实验 HMI，未签名。不要在开发机或生产网络上安装。保留两台 VM 快照、控制台、原版哈希、服务状态、Peer ID、网络和防火墙基线。记录 PLC 网卡、NAT 网卡的 IP、DNS、Metric、默认路由和两条半网路由。

1. 首次安装需要标准路径 C:\Program Files\NetBird 下已签名的官方 0.86.1 客户端和 GUI、同包 Wintun 以及 C:\ProgramData\NetBird。要求唯一 NetBird 自动服务使用 LocalSystem 且运行中。自定义目录与全新注册不在此包范围。原 nex.1 实验安装支持原位更新，前提是安装目录中仍为首版原始客户端和设置程序，Fix1 为单独运行的副本。
2. 撤销 HMI 的 PLC 资源和路由授权，确认远端已无法访问，冻结官方自动及强制更新、Intune、软件分发和 MSI 修复。退出系统托盘和所有设置窗口。不要停止后台服务。
3. 从可信渠道核对 NexBird.Install.exe 与 NexBird.Uninstall.exe 的 SHA256，放到管理员控制的目录。双击 NexBird.Install.exe，核对 UAC 和确认框。安装时使用内嵌安装文件，不依赖 ZIP 里其他文件。服务会中断。程序使用系统 Windows PowerShell 5.1 并遵循执行策略。若脚本受限，由管理员按照组织规定处理，切勿关闭安全检查。
4. 首装先备份原版及官方配置 JSON，保留原账户与 GUI，替换单一服务程序，默认暂停。升级会校验 v1 哈希、保留原官方备份和已有配置，已启用的策略仍然启用。安装后打开设置程序。保持原身份和主地址，核实出口和规则，再逐条恢复实验授权，见 configuration.md 和 lab-validation.md。
5. 日后用开始菜单 NexBird Settings 打开。安装包目录无需常驻，请另外保管卸载器。卸载见 rollback.md。

受信脚本工作流仍可从完整解压目录执行 `.\Install.ps1 -RoutesWithdrawn -ExternalUpdatesFrozen`。参数代表操作员已完成相应检查。安装器不持久修改系统执行策略、原版服务名称、驱动、防火墙、DNS 或默认网关。

当且仅当五个执行策略作用域均为 Undefined，且实际策略为 Restricted 时，两个 EXE 在校验内嵌文件和落盘内容后，仅为本次安装或卸载脚本子进程指定 RemoteSigned。显式策略原样继承，不改注册表、用户或计算机策略。签名要求或组策略阻止执行时请联系管理员。
