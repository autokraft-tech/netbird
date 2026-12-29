$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$labels = @{
    'zh-CN' = '工业网关设置'
    'en-US' = 'Industrial Gateway Settings'
}
function Invoke-Gateway([string]$Action, $Policy) {
    $p = [Diagnostics.Process]::new()
    $info = $p.StartInfo
    $info.FileName = $env:NEX_SETTINGS
    $info.Arguments = $Action
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.RedirectStandardInput = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $info.StandardOutputEncoding = $info.StandardErrorEncoding = [Text.Encoding]::UTF8
    try {
        [void]$p.Start()
        $errors = $p.StandardError.ReadToEndAsync()
        if ($Policy) {
            $data = [Text.Encoding]::UTF8.GetBytes(($Policy | ConvertTo-Json -Depth 8 -Compress))
            $p.StandardInput.BaseStream.Write($data,0,$data.Length)
        }
        $p.StandardInput.Close()
        $result = $p.StandardOutput.ReadToEnd()
        $p.WaitForExit()
        if ($p.ExitCode -ne 0) { throw $errors.Result }
        if ($result) { $result | ConvertFrom-Json }
    } finally { $p.Dispose() }
}
function New-Control($type, $label, $x, $y, $w, $h=32) {
    $item = New-Object "Windows.Forms.$type"
    $item.SetBounds($x,$y,$w,$h)
    $item.Text = $label
    if ($type -eq 'Label') { $item.TextAlign = 'MiddleLeft'; $item.UseMnemonic = $false }
    if ($type -eq 'ComboBox') { $item.DropDownStyle = 'DropDownList' }
    if ($type -eq 'Button') { $item.UseVisualStyleBackColor = $true }
    $window.Controls.Add($item)
    return $item
}
function Show-Info($text) {
    [void][Windows.Forms.MessageBox]::Show($window,$text,'NexBird','OK','Information')
}
function Confirm-Change($text) {
    return [Windows.Forms.MessageBox]::Show($window,$text,'NexBird','YesNo','Warning','Button2') -eq 'Yes'
}
$window = [Windows.Forms.Form]::new()
$window.Text = "NexBird   /   " + $labels['zh-CN']
$window.Font = [Drawing.Font]::new('Microsoft YaHei UI',10)
$window.ForeColor = [Drawing.ColorTranslator]::FromHtml('#123047')
$window.BackColor = [Drawing.Color]::White
$window.StartPosition = 'CenterScreen'
$window.ClientSize = [Drawing.Size]::new(780,628)
$window.AutoScroll = $true
$window.AutoScaleDimensions = [Drawing.SizeF]::new(96,96)
$window.AutoScaleMode = 'Dpi'
$window.SuspendLayout()
$title = New-Control Label '工业网关设置' 24 12 242 40
$title.Font = [Drawing.Font]::new('Microsoft YaHei UI',16,[Drawing.FontStyle]::Bold)
$version = New-Control Label '' 274 18 335
$refresh = New-Control Button '刷新网卡与状态' 612 16 144
$status = New-Control Label '' 24 62 732 40
$details = New-Control TextBox '' 24 108 732 46
$details.Multiline = $details.ReadOnly = $true
$details.ScrollBars = 'Vertical'
$details.BackColor = $window.BackColor
[void](New-Control Label '规则列表' 24 166 100)
$list = New-Control ComboBox '' 124 168 388
$new = New-Control Button '新增规则' 526 166 108
$delete = New-Control Button '删除规则' 646 166 110
[void](New-Control Label '规则名称' 24 210 100)
$name = New-Control TextBox '' 124 212 236
$enabled = New-Control CheckBox '启用此规则' 384 210 126
$strict = New-Control CheckBox '严格保护（始终开启）' 534 210 222
$strict.Checked = $true
$strict.Enabled = $false
[void](New-Control Label 'PLC 网卡' 24 254 100)
$adapter = New-Control ComboBox '' 124 256 632
$addresses = New-Control TextBox '' 124 294 632 76
$addresses.Multiline = $addresses.ReadOnly = $true
$addresses.ScrollBars = 'Vertical'
[void](New-Control Label '目标网络' 24 388 100)
$dst = New-Control TextBox '' 124 390 194
[void](New-Control Label '辅助 IPv4' 340 388 94)
$src = New-Control TextBox '' 434 390 178
[void](New-Control Label '前缀' 628 388 54)
$prefix = New-Control NumericUpDown '' 682 390 74
$prefix.Minimum = 1
$prefix.Maximum = 32
$tcp = New-Control CheckBox 'TCP' 124 432 76
$udp = New-Control CheckBox 'UDP' 210 432 76
$manage = New-Control CheckBox '自动管理辅助 IP（仅静态网卡）' 340 432 350
$hint = New-Control Label '' 24 478 732 50
$hint.ForeColor = [Drawing.ColorTranslator]::FromHtml('#8D4700')
$check = New-Control Button '检查配置' 24 544 116 42
$logs = New-Control Button '查看日志' 150 544 116 42
$restore = New-Control Button '恢复上次配置' 276 544 146 42
$pause = New-Control Button '暂停网关转发' 432 544 146 42
$apply = New-Control Button '应用并启用' 588 544 168 42
$apply.UseVisualStyleBackColor = $false
$apply.BackColor = [Drawing.ColorTranslator]::FromHtml('#006A70')
$apply.ForeColor = [Drawing.Color]::White
[void](New-Control Label '应用、恢复或暂停将中断这台 HMI 的全部 NetBird 连接。关闭窗口不会影响后台服务。' 24 590 732)
$window.ResumeLayout()
function Show-Address {
    $addresses.Clear()
    if ($adapter.SelectedIndex -lt 0) { return }
    $nic = $script:diag.Adapters[$adapter.SelectedIndex]
    $rows = foreach ($a in $nic.Addresses) {
        $role = if ($a.SkipAsSource) { '辅助' } else { '常规' }
        $mask = [Net.IPAddress]::new([byte[]]@(0,8,16,24 | ForEach-Object {
            256 - [math]::Pow(2,8-[math]::Min(8,[math]::Max(0,$a.PrefixLength-$_)))
        }))
        "$role  $($a.IP)/$($a.PrefixLength)   $mask   $($a.State)   SkipAsSource=$($a.SkipAsSource)"
    }
    $addresses.Lines = @("MAC $($nic.MAC)    GUID $($nic.ID)") + @($rows)
}
function Save-Editor {
    if ($script:index -lt 0) { return }
    $r = $script:rules[$script:index]
    $r.name = $name.Text.Trim()
    $r.enabled = $enabled.Checked
    $r.destination = $dst.Text.Trim()
    $r.source_ip = $src.Text.Trim()
    $r.prefix_length = [int]$prefix.Value
    $r.manage_address = $manage.Checked
    $r.protocols = @(if ($tcp.Checked) { 'tcp' }; if ($udp.Checked) { 'udp' })
    if ($adapter.SelectedIndex -ge 0) { $r.interface_id = $script:diag.Adapters[$adapter.SelectedIndex].ID }
}
function Select-Rule {
    if ($list.SelectedIndex -lt 0) { return }
    Save-Editor
    $script:index = $list.SelectedIndex
    $r = $script:rules[$script:index]
    $name.Text = $r.name
    $enabled.Checked = $r.enabled
    $dst.Text = $r.destination
    $src.Text = $r.source_ip
    $prefix.Value = $r.prefix_length
    $manage.Checked = $r.manage_address
    $tcp.Checked = $r.protocols -contains 'tcp'
    $udp.Checked = $r.protocols -contains 'udp'
    $adapter.SelectedIndex = -1
    for ($i=0; $i -lt $script:diag.Adapters.Count; $i++) {
        if ($script:diag.Adapters[$i].ID.Trim('{}') -eq $r.interface_id.Trim('{}')) { $adapter.SelectedIndex = $i }
    }
}
function Set-Rules($selected) {
    $script:index = -1
    $list.Items.Clear()
    if (!$script:rules.Count) {
        [void]$script:rules.Add([pscustomobject]@{name='PLC-LAN'; enabled=$true; destination=''; source_ip=''; prefix_length=24; protocols=@('tcp','udp'); interface_id=''; manage_address=$false; strict=$true})
    }
    foreach ($r in $script:rules) { [void]$list.Items.Add("$($r.name)    $($r.destination)") }
    $list.SelectedIndex = $selected
}
function Read-Status {
    $script:diag = Invoke-Gateway '--diagnose'
    $d = $script:diag
    $version.Text = "NetBird 0.86.1     /     NexBird $($d.Version)"
    $status.Text = "  服务  $($d.Service)        VPN  $($d.VPN)        网关  $($d.State)"
    $status.BackColor = switch ($d.State) {
        'Healthy' { [Drawing.Color]::Honeydew }
        'Disabled' { [Drawing.Color]::AliceBlue }
        'Initializing' { [Drawing.Color]::LightYellow }
        default { [Drawing.Color]::MistyRose }
    }
    $details.Text = @($d.Error,$d.LastError | Where-Object { $_ }) -join [Environment]::NewLine
    if (!$details.Text) { $details.Text = '暂无错误记录。状态为上次检查结果，刷新可重新读取。' }
    $apply.Enabled = $pause.Enabled = $restore.Enabled = $d.Admin
    $hint.Text = if ($d.Admin) { '仅保护启用规则匹配的协议及目标。删减规则前，务必先撤销对应的资源授权。' }
        else { '只读模式。需要修改时，请右键单击开始菜单中的设置程序，选择“以管理员身份运行”。' }
    $adapter.Items.Clear()
    foreach ($nic in $d.Adapters) {
        $method = if ($nic.DHCP) { 'DHCP' } else { '静态' }
        $link = if ($nic.Up) { '已连接' } else { '断开' }
        [void]$adapter.Items.Add("$($nic.Name)    #$($nic.Index)    $method    $link")
    }
    $script:rules = [Collections.ArrayList]::new()
    foreach ($r in $d.Config.rules) { [void]$script:rules.Add($r) }
    Set-Rules 0
}
function Invoke-Change($action) {
    try {
        $policy = $null
        if ($action -in '--check','--apply') {
            Save-Editor
            $policy = @{schema_version=1;enabled=$true;rules=$script:rules.ToArray()}
            Invoke-Gateway '--check' $policy
            if ($action -eq '--check') { Show-Info '配置预检通过。地址冲突和实际路由仍需在应用时验证。'; return }
        }
        $description = switch ($action) {
            '--pause' { '暂停资源转发，保留辅助地址。' }
            '--restore' { '恢复上次有效配置，将替换全部规则。' }
            '--apply' { '启用当前配置，将替换全部规则。' }
        }
        if (!(Confirm-Change "$description 将中断全部 NetBird 连接。删减保护范围可能导致 PLC 误用主地址。确认已检查管理端授权并继续？")) { return }
        $window.UseWaitCursor = $true
        Invoke-Gateway $action $policy
        Read-Status
        Show-Info '操作已完成，请检查服务和网关状态。'
    } catch { Show-Info $_.Exception.Message } finally { $window.UseWaitCursor = $false }
}
$list.Add_SelectedIndexChanged({ Select-Rule })
$adapter.Add_SelectedIndexChanged({ Show-Address })
$new.Add_Click({
    Save-Editor
    [void]$script:rules.Add([pscustomobject]@{name="PLC-$($script:rules.Count+1)"; enabled=$true; destination=''; source_ip=''; prefix_length=24; protocols=@('tcp','udp'); interface_id=''; manage_address=$false; strict=$true})
    Set-Rules ($script:rules.Count-1)
})
$delete.Add_Click({
    if (Confirm-Change '从草稿删除本规则？应用后，原目标可能恢复普通转发。') {
        $script:rules.RemoveAt($script:index)
        Set-Rules 0
    }
})
$refresh.Add_Click({ if (Confirm-Change '刷新会丢弃所有未应用的修改，是否继续？') { Read-Status } })
$check.Add_Click({ Invoke-Change '--check' })
$apply.Add_Click({ Invoke-Change '--apply' })
$pause.Add_Click({ Invoke-Change '--pause' })
$restore.Add_Click({ Invoke-Change '--restore' })
$logs.Add_Click({
    try {
        $log = 'C:\ProgramData\NexBird\logs\gateway.log'
        $details.Text = (Get-Content -LiteralPath $log -Encoding UTF8 -Tail 30) -join [Environment]::NewLine
        $details.Select($details.TextLength,0)
        $details.ScrollToCaret()
    } catch { Show-Info $_.Exception.Message }
})
Read-Status
[void]$window.ShowDialog()
$window.Dispose()
