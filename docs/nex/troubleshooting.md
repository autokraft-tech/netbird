# 诊断和恢复

出现 PLC 路由被覆盖或 HMI 通信异常时先撤销工程站资源授权，保留 HMI 和 PLC 原有配置。使用本地控制台核对安装哈希、当前版本、服务状态、路由表和两侧抓包。勿用反复重建 ADS Route 代替排障。

|现象|核实与处置|
|---|---|
|Disabled|新装或已暂停。选择准确的 GUID 和目标，在隔离条件下检查并应用。|
|Initializing|确认 VPN 已上线并分配资源，转发器按需创建。检查官方服务日志和状态文件时间。|
|ConfigurationError|核对客户端哈希、策略版本、所有者、ACL、摘要。通过窗口恢复上次配置或重新应用。不能删除配置以求放行。|
|Blocked 或 Degraded|查看地址状态、前缀、SkipAsSource、GUID、路由出口及接口状态。Duplicate 时先查 IP 分配，禁止强行使用。恢复后新连接重试。|
|安装或回滚停止|保持资源撤销，检查服务路径、签名、权限、文件锁和归属时间。无法确认归属时不得删除地址。参阅 rollback.md。|
|PLC 能 Ping 但 ADS 失败|Ping 不经过绑定。确认双方 AMS ID、ACL、单播目标、TCP/UDP 抓包和 PLC 主动请求方向。|
|官方更新或文件漂移|立即撤销资源并停服，比对原始包和部署记录，在维护窗口恢复可信版本。|

日志位于 C:\ProgramData\NexBird\logs\gateway.log，JSON 行格式，debug / info / error 分级。同一状态、规则名和协议通常每 5 秒记录一次，约 4 MiB 轮转并保留一个历史文件。没有逐包审计。status.json 是最近状态和本进程最近错误，文件权限故障时也可能无法写日志。时间过期时结合只读诊断及官方日志判断。

## 双网卡断网

不要根据禁用 LAN 后恢复就认定故障来源。请在 VM 控制台分别记录正常、故障和服务恢复后的结果，优先在断网时取证。下述命令不修改配置。

```powershell
Get-NetIPConfiguration
Get-NetRoute -AddressFamily IPv4 |
  Where-Object DestinationPrefix -in '0.0.0.0/0','0.0.0.0/1','128.0.0.0/1' |
  Format-Table InterfaceAlias,DestinationPrefix,NextHop,RouteMetric,InterfaceMetric
Find-NetRoute -RemoteIPAddress 1.1.1.1
Find-NetRoute -RemoteIPAddress 208.67.222.222
Find-NetRoute -RemoteIPAddress 192.168.1.1
Get-DnsClientServerAddress -AddressFamily IPv4
netbird status
```

[Find-NetRoute](https://learn.microsoft.com/en-us/powershell/module/nettcpip/find-netroute) 查询给定目的地的本地源地址和路径，不会向目的地址发送探测包。公网两个样本预期由 Ethernet1 NAT 出口处理，PLC 目标预期为 Ethernet0 和 .2。若公网走 Ethernet0，检查该口的意外默认网关、静态路由和虚拟交换机连接。若走 wt0，核对管理端出口节点、默认资源、两个 /1 和本机选路。若出口正确，在允许出网的环境分别核实 NAT 租约、网关连通性、已知公网服务的 IP 访问和域名解析。不要盲改 Metric 或删除路由。

程序无法追溯以往故障。新增检查只在应用配置和刷新诊断时生效。网关服务重启、DHCP 租约变化或 VPN 重新下发策略后仍可能改变实际出口。不要将表中存在路由等同于实际可上网。
