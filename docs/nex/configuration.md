# 网关配置

双击 NexBird Settings。首次安装结束后程序会自动打开。普通用户可只读查看状态，点“以管理员身份打开”后通过 UAC 编辑。窗口采用上游的深灰背景和橙色主操作，关闭窗口不影响服务。

1. 确认本地控制台可用、资源授权已撤销。检查 IPv4 出口。双网卡 HMI 应看到 WAN 网卡。如有 PLC 默认出口告警，先看 troubleshooting.md。
2. 新规则默认选 TCP、UDP、自动管理及不可取消的严格保护。只有唯一的在线静态网卡匹配实验主地址 192.168.1.2/24，且不承担默认或半网出口时，才预选该网卡。该实验预设的目标为 192.168.1.1/32，辅助地址为 192.168.1.250，前缀继承主地址的 24。其他现场选择自己的静态网卡并填写两个地址。确认地址已单独预留，DAD 无法发现关机设备。
3. 点击“启用网关”并确认。程序先预检，停止服务后复查网卡、出口、主地址和 DAD，应用策略并按原状态重启服务。所有 VPN 连接会短暂中断。已存在且符合条件的辅助地址会被复用，不接管所有权。
4. 点击刷新核对服务和 VPN。转发器按资源授权创建，未分配路由时可能处于正在检查状态。在授权实验条件下恢复对应资源并抓包。只对配置范围生效，未匹配流量沿用官方行为。
5. 右上角更多菜单提供预检、网卡与出口、日志、版本、恢复和暂停。刷新会丢弃未提交编辑。暂停保留地址和有效规则，阻断资源 IPv4 TCP/UDP。完全隔离仍须撤销资源。删减保护范围、改协议、恢复旧策略前都必须先撤销相关授权。

## 命令行高级配置

GUI 仅编辑单条启用规则。多条规则、特殊前缀、停用单条规则等通过完整策略提交。策略以 UTF-8 无 BOM 保存至管理员工作区，不手改 ProgramData 正式文件。示例使用 PowerShell 5.1 的 UTF-8 管道。先运行第一段，核实 GUID、地址和所有规则。

```powershell
$tool = 'C:\Program Files\NetBird\NexBird.Settings.exe'
$OutputEncoding = [Text.UTF8Encoding]::new($false)
$diag = & $tool --diagnose | Out-String | ConvertFrom-Json
$diag.InternetRoutes
$diag.Adapters | Select-Object Name,ID,Index
$policy = $diag.Config
$policy.rules | Format-List
```

若已有一条实验规则，下面的命令仅在内存中复制一份，并预检增加第二个目标。将示例目标换成实际经批准的地址。每个协议按最长前缀匹配，拒绝等长歧义。接口身份使用 GUID。

```powershell
$next = $policy.rules[0].PSObject.Copy()
$next.name = 'PLC-B'
$next.destination = '192.168.1.10/32'
$policy.rules = @($policy.rules) + $next
$policy.enabled = $true
$json = $policy | ConvertTo-Json -Depth 8 -Compress
$json | & $tool --check | Out-Host
if ($LASTEXITCODE) { throw '预检失败' }
```

仅在停机窗口和管理员控制台执行下方命令。CLI 不会弹出 GUI 的二次确认。提交整份策略后需要重新核对服务状态、授权及抓包。

```powershell
$json | & $tool --apply | Out-Host
if ($LASTEXITCODE) { throw '应用失败，请检查服务与配置' }
```

其他操作为 --pause 和 --restore。--diagnose 为只读，显示的路由样本无法证明完整网段的连通性。报告含内网地址和硬件信息，外发前脱敏。
