# 0.86.1-nex.1 实验包交付记录

**结论：完成本地开发、编译和定向验证，未授权部署。真实 ADS 结果未知，禁止生产放行。**

上游 [v0.86.1](https://github.com/netbirdio/netbird/releases/tag/v0.86.1) 提交 dbbf6a730b75af45b6b62b0805b5ed6b14f14048。未获 HMI 实际版本，假设采用同版本标准官方安装。分支 feature/windows-source-binding，干净构建提交 474d8fb719f87b945b507ca91545265b67553d97。后续报告提交不进入二进制。复核命令为 git diff --stat --diff-filter=M v0.86.1 HEAD，5 个原文件新增 26 行、删除 10 行。[接入清单](upstream-touchpoints.md) 逐项列出职责、耦合和测试。

Windows 的 NewFirewall 选择 uspfilter，路由 ACL 通过后交给 gVisor，handleTCP 和 handleUDP 在实际套接字出口调用 gateway.Dial。nex/config 保管策略，nex/network 核实网卡与辅助地址，nex/binding 执行接口约束、源地址绑定、重验和日志，nex/settings 提供配置与诊断，nex/version 控制定制构建。详见 [调用链](architecture.md)。未变更服务器、模块路径、官方身份、配置和协议。无新增驱动、依赖或托盘菜单，使用开始菜单和原版托盘。

## 实际产物

均相对仓库 artifacts/nex，已在本地排除出 Git。安装介质是包含安装与卸载脚本的 ZIP，仅供授权实验，依赖已安装的同版官方 GUI 和 Wintun。没有正式签名和独立 MSI。

|文件|SHA256|
|---|---|
|NexBird-0.86.1-nex.1-windows-amd64-UNSIGNED.zip|5378549c6e6ee650f3ac152db76434b1d718837da4d6875043d1322cba62acb6|
|windows-amd64/netbird.exe|d9fc1a51b2e055b194266bb5141e55ddd0849a395abeefc08aecedd8a080866d|
|windows-amd64/NexBird.Settings.exe|559f8d0ba073d1df585df5a7311439c5ad1e45d9d591df644f4e8251e3ee7717|

## 验证证据

|范围|执行与结论|
|---|---|
|原版|CGO_ENABLED=0 构建及 go test -tags devcert ./client/firewall/uspfilter/forwarder 通过，见 baseline.md|
|定制 Windows|scripts/nex/test.ps1 通过。nex 各测试包、forwarder、updater 和选定 ACL、分片、原生路由保护用例通过，相关 go vet 通过|
|实际套接字|Windows 回环 TCP 和 UDP 接收端看到 127.0.0.2，非匹配 TCP 恢复普通地址，UDP 复用端口。另用 Winsock IP_UNICAST_IF 绑定回环接口成功。验证不可绑定地址、接口钩子错误、取消、过期、无默认重试、并发停止和 gVisor UDP 缓存回收|
|模拟与离屏|网卡、DAD、静态与 DHCP、归属及事务测试使用注入的系统边界。服务操作顺序采用模拟服务。Windows Forms 用模拟数据离屏测试。未对开发机执行网卡事务|
|跨平台|Linux amd64 相关转发器及更新器交叉构建通过。未跑全部操作系统、全仓及特权套件|
|上游维护|check-upstream.ps1 检测官方稳定版 v0.86.1。verify-upstream-integration.ps1 在 b91df085 对当前基线核对 7 处注册和网络调用、建立临时工作树、执行 test.ps1 与 build.ps1 通过并清理。其后仅补文档。未验证未来版本|
|打包|package.ps1、verify.ps1 通过，12 文件清单及其自身共 13 个 ZIP 条目流式逐个校验通过。netbird.exe version 输出 0.86.1。设置程序 --diagnose 返回定制版本和构建 SHA，未安装的开发机返回 ConfigurationError|
|工具限制|go test -race 设置 CGO_ENABLED=1 后因缺少 gcc 编译失败。make 和 golangci-lint 不在 PATH。未声明竞态或全量 lint 通过|
|实际部署|未安装、未启动 VPN、未接触实验或生产 PLC。T01–T25 全部 Pending。只读验包、文件替换测试不能证明安装与回滚成功|

## 现场门槛和维护

1. 仅在获得授权的 VM 上按 [安装](windows-installation.md) 先撤销实验资源并冻结更新，再使用 Install.ps1 和 [设置程序](configuration.md)。应用会中断全机 NetBird 连接。未匹配协议及目标保留普通行为。ICMP、IPv6 不绑定。
2. 按 [T01–T25](lab-validation.md) 留存路由表、抓包、身份、长连接和重启记录。尤其关注主动回连 .250 是否被 HMI 的通配监听误收。单地址不能区分多个远程工程师。外部创建的 IP 都按非自有保留，跨重启归属证据失效会阻止自动清理。
3. 异常时撤销资源，使用 [卸载与回滚](rollback.md) 恢复原版。恢复原版后无绑定保护。外部 MSI、管理员重装或分发平台仍能覆盖定制版。依 [升级策略](upgrade.md) 与 [上游验证](upstream-maintenance.md) 先审查固定 SHA，再在临时工作树验证、重建、重验和签名。
4. 下一版优先补齐带 GCC 的 Windows race 与 lint 环境、真实双机抓包、断电回滚、重启后归属确认、正式签名及多 DPI 验证。根据 T23、T24 结果决定是否需单独立项处理反向通信。
