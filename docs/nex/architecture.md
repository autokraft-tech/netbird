# 架构与流量边界

Windows 上 HMI 本地 ADS 和远端工程师曾共用 192.168.1.2。目标是在 PLC 侧观察到两个源地址。HMI 保留 .2，网关只在经过授权的资源连接上选择 SkipAsSource 的 .250。工程师与 PLC 均不改协议。出站绑定不能决定 PLC 对新入站连接的投递，也不能分辨共用 .250 的多个工程师。

## 实际调用链

1. client/internal/engine.go 调用 firewall.NewFirewall。Windows 走 client/firewall/create.go 的 userspace bind 和 uspfilter.Create，allower_windows.go 负责接口放行。routemanager/server 调用 EnableRouting，再经 determineRouting、initForwarder 创建 gVisor 转发器。如果禁用用户态路由，或 DisableServerRoutes 要求原生转发，定制版关闭资源路由，避免走绕过拨号的 nativeRouter。Linux 内核路由不在适用范围。
2. FilterInbound 经 filterInboundDecoded 区分本机和路由流量。handleRoutedTraffic 检查开关、routeACLsPass，再登记规则 ID、InjectIncomingPacket。拒绝流量不会建立新套接字。路由分片仍受上游拒绝路径约束。原 peer 地址在 RemoteAddress，目标在 LocalAddress，端口同理。流量审计使用原始元组。
3. forwarder.New 在 Windows 定制版经 client/internal/nex 同步调用 binding.New，再注册 TCP 和 UDP 处理器。determineDialAddr 在 netstack 模式将本机覆盖网地址映射至回环。注册的 netstack 服务由 shouldForward 分流，内部 DNS、管理、信令、中继、隧道连接及普通 Windows 应用没有接入本模块。真正经资源路由访问外部 DNS 服务器的流量仍按目标和协议匹配。
4. handleTCP 的 egressesOverlay 用临时 UDP 端口 9 路由查询，不发负载。通过后 gateway.Dial，再创建端点并交给 netrelay.Relay。包装器转发 CloseWrite，保持半关闭。handleUDP 先用 TransportEndpointID 查缓存，未命中才拨号。原有 isOverlayAddr 在首包写入前检查本地端点，保留并发二次查重、空闲回收和结束事件。任一方向退出时定制转发器唤醒另一方向，移除时比对对象以防删除同元组的新会话。
5. ICMP 由 InjectIncomingPacket 直接分流至原生套接字或 Ping 路径。ICMP、IPv6 未绑定，可能使用主地址。暂停时只阻断资源 IPv4 TCP 和 UDP，完全隔离需要撤销管理端路由。回环和操作系统本机地址仍走原逻辑。

## 独立模块

- client/internal/nex 通过 windows 与 nexbird 构建条件区分定制客户端和普通构建。Linux 代理镜像只复制部分源码，普通构建不导入根目录 nex 包。nex/config 校验版本 1、GUID、IPv4、严格模式和按协议的最长前缀。单地址按 /32。未匹配协议或目标使用默认拨号器。没有合法启用配置时，不允许资源 IPv4 TCP/UDP 拨号。
- nex/binding 按最终地址决策。匹配后只拨一次，net.Dialer.LocalAddr 端口为零，保留调用方上下文，Winsock IP_UNICAST_IF 绑定当前索引，核对实际源地址、端口与路由。索引按 [Microsoft 套接字选项](https://learn.microsoft.com/en-us/windows/win32/winsock/ipproto-ip-socket-options) 使用网络字节序。错误返回给上游，无默认地址重试。
- nex/network 用 IP Helper 确认 GUID、地址、Preferred、SkipAsSource、前缀、接口状态和最佳路由，管理员操作才调用固定系统脚本。参见 [地址事务](network-design.md)。
- nex/settings 使用 WinForms 和系统 PowerShell，独立启动、只读诊断。通过管理员令牌、独占文件锁和服务控制管理器串行变更。无需开放端口、添加 RPC 或守护进程。安装采用同版本迁移，依赖原版托盘和驱动。

## 生命周期和故障保护

每个转发器只持有一代规则。正式修改必须通过设置程序停服，因而也中断不相关的 VPN 会话。保存时先备份上个有效启用版本，再对摘要和 JSON 分别用同目录临时文件、同步和重命名发布。跨文件没有整体原子性。中途断电导致不一致时拒绝启用，需人工恢复。暂停写入持久禁用配置。直接删除文件也不能恢复默认转发。

对每个已匹配套接字在锁内注册，检查与关闭在锁外进行。地址、路由与接口通知合并后重验，另每 15 秒复核配置和连接。网络故障仅关闭校验失败的受管套接字，恢复后逐次重新校验新连接。未通过设置程序直接改文件时，在检测前仍按内存原规则转发；检测到异常即锁定资源拨号并关闭受管连接，需停服重载。网络通知异步到达，保护还依赖显式源地址与出口约束，瞬态须实机抓包。

默认暂停不会创建地址。Healthy 仅说明近期检查，不能替代抓包或 ADS 验收。上游重连、注销和网络切换仍由官方服务负责。
