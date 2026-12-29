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
function Color($hex) { [Drawing.ColorTranslator]::FromHtml($hex) }
$ink = Color '#F3F4F6'
$muted = Color '#A8AFBA'
$surface = Color '#25282D'
$accent = Color '#F68330'
$border = Color '#383E47'
$window = [Windows.Forms.Form]::new()
$window.Text = 'NexBird   /   ' + $labels['zh-CN']
$window.Font = [Drawing.Font]::new('Microsoft YaHei UI',10)
$window.ForeColor = $ink
$window.BackColor = Color '#181A1D'
$window.StartPosition = 'CenterScreen'
$window.FormBorderStyle = 'FixedSingle'
$window.MaximizeBox = $false
$window.ClientSize = [Drawing.Size]::new(552,566)
$window.AutoScroll = $true
$window.AutoScaleMode = 'None'
$window.SuspendLayout()

function New-Control($type,$text,$x,$y,$width,$height=30) {
    $item = New-Object "Windows.Forms.$type"
    $item.SetBounds($x,$y,$width,$height)
    $item.ForeColor = $ink
    $item.Text = $text
    switch ($type) {
        'Label' {
            $item.TextAlign = 'MiddleLeft'
            $item.UseMnemonic = $false
            $item.AutoEllipsis = $true
            $item.ForeColor = $muted
        }
        'Button' {
            $item.FlatStyle = 'Flat'
            $item.FlatAppearance.BorderColor = $border
            $item.BackColor = $surface
            $item.Cursor = 'Hand'
        }
        'ComboBox' {
            $item.DropDownStyle = 'DropDownList'
            $item.FlatStyle = 'Flat'
            $item.BackColor = $surface
        }
        'TextBox' {
            $item.BorderStyle = 'None'
            $item.BackColor = $surface
        }
    }
    $window.Controls.Add($item)
    return $item
}
function New-Input($x,$width) {
    $box = New-Control Panel '' $x 301 $width 40
    $box.BackColor = $surface
    $field = New-Control TextBox '' ($x+12) 311 ($width-24)
    $field.Parent = $box
    $field.Location = [Drawing.Point]::new(12,10)
    return $field
}
function Show-Info($text) {
    [void][Windows.Forms.MessageBox]::Show($window,$text,'NexBird','OK','Information')
}
function Confirm-Change($text) {
    return [Windows.Forms.MessageBox]::Show($window,$text,'NexBird','YesNo','Warning','Button2') -eq 'Yes'
}
$brand = New-Control Label 'NexBird' 26 14 99 34
$brand.Font = [Drawing.Font]::new('Segoe UI',16,[Drawing.FontStyle]::Bold)
$brand.ForeColor = $accent
[void](New-Control Label '工业网关' 130 17 160)
$refresh = New-Control Button '刷新' 396 16 66
$more = New-Control Button '•••' 470 16 54
$menu = [Windows.Forms.ContextMenuStrip]::new()
$check = $menu.Items.Add('检查配置')
$routes = $menu.Items.Add('网卡与出口路由')
$logs = $menu.Items.Add('查看日志')
$restore = $menu.Items.Add('恢复上次配置')
$pause = $menu.Items.Add('暂停网关')
$about = $menu.Items.Add('版本信息')
$more.Add_Click({ $menu.Show($more,0,$more.Height) })
$status = New-Control Label '' 26 58 495 46
$status.Font = [Drawing.Font]::new('Microsoft YaHei UI',18,[Drawing.FontStyle]::Bold)
$connection = New-Control Label '' 28 106 496
foreach ($y in 150,410) { (New-Control Panel '' 28 $y 496 1).BackColor = $border }
[void](New-Control Label 'PLC 网卡' 28 162 144)
$adapter = New-Control ComboBox '' 28 196 496
$addresses = New-Control Label '' 28 227 496 32
[void](New-Control Label 'PLC 地址或网段' 28 268 230)
[void](New-Control Label '辅助 IPv4' 284 268 155)
$prefix = New-Control Label '/ —' 452 268 72
$prefix.TextAlign = 'MiddleRight'
$dst = New-Input 28 240
$src = New-Input 284 240
$tcp = New-Control CheckBox 'TCP' 28 358 74
$udp = New-Control CheckBox 'UDP' 108 358 74
$manage = New-Control CheckBox '自动管理辅助 IP' 190 358 178
$strict = New-Control CheckBox '' 402 358 18
(New-Control Label '严格保护' 422 358 102).ForeColor = $ink
$strict.Checked = $true
$strict.Enabled = $false
$hint = New-Control Label '' 28 419 496 52
$apply = New-Control Button '启用网关' 28 478 496 46
$apply.Font = [Drawing.Font]::new('Microsoft YaHei UI',11,[Drawing.FontStyle]::Bold)
$apply.BackColor = $accent
$apply.ForeColor = Color '#181A1D'
$apply.FlatAppearance.BorderSize = 0
$elevate = New-Control Button '以管理员身份打开' 28 478 496 46
$footer = New-Control Label '应用将短暂中断本机 NetBird 连接' 28 528 496
$footer.TextAlign = 'MiddleCenter'
$window.ResumeLayout()
$graphics = $window.CreateGraphics()
$scale = $graphics.DpiX / 96
$graphics.Dispose()
if ($scale -ne 1) { $window.Scale([Drawing.SizeF]::new($scale,$scale)) }
$work = [Windows.Forms.Screen]::FromControl($window).WorkingArea
$window.MaximumSize = $work.Size

function Show-Address {
    $addresses.Text = '请选择 PLC 连接的静态网卡'
    $prefix.Text = '/ —'
    if ($adapter.SelectedIndex -lt 0) { return }
    $nic = $script:diag.Adapters[$adapter.SelectedIndex]
    $rows = foreach ($a in $nic.Addresses) {
        $role = if ($a.SkipAsSource) { '辅助' } else { '本机' }
        $mask = [Net.IPAddress]::new([byte[]]@(0,8,16,24 | ForEach-Object {
            256 - [math]::Pow(2,8-[math]::Min(8,[math]::Max(0,$a.PrefixLength-$_)))
        }))
        "$role  $($a.IP)  $mask"
    }
    $addresses.Text = $rows -join '    '
    $primary = @($nic.Addresses | Where-Object { !$_.SkipAsSource -and $_.State -eq 'Preferred' })
    if ($primary.Count -eq 1) { $prefix.Text = "/ $($primary[0].PrefixLength)" }
    if ($script:newRule -and $primary.Count -ne 1) { $dst.Clear(); $src.Clear() }
    if ($script:newRule -and $primary.Count -eq 1) {
        $script:rule.prefix_length = $primary[0].PrefixLength
        if ($primary[0].IP -eq '192.168.1.2' -and $primary[0].PrefixLength -eq 24) {
            $dst.Text = '192.168.1.1/32'
            $src.Text = '192.168.1.250'
        } else {
            $dst.Clear()
            $src.Clear()
        }
    }
}
function Get-Draft {
    if ($adapter.SelectedIndex -lt 0) { throw '请选择 PLC 网卡' }
    if ($script:diag.Config.rules.Count -gt 1) { throw '请用命令行提交完整规则集' }
    $r = $script:rule.PSObject.Copy()
    $r.interface_id = $script:diag.Adapters[$adapter.SelectedIndex].ID
    $r.destination = $dst.Text.Trim()
    $r.source_ip = $src.Text.Trim()
    $r.manage_address = $manage.Checked
    $r.protocols = @(if ($tcp.Checked) { 'tcp' }; if ($udp.Checked) { 'udp' })
    return @{schema_version=1;enabled=$true;rules=@($r)}
}
function Read-Status {
    $script:diag = Invoke-Gateway '--diagnose'
    $d = $script:diag
    $states = @{Healthy='网关已启用'; Disabled='网关已暂停'; Initializing='正在检查网关'; Blocked='已阻止转发'; ConfigurationError='配置异常'; Degraded='部分连接异常'}
    $status.Text = $states[$d.State]
    if ($d.RouteWarning) { $status.Text = '请检查网络出口' }
    $status.ForeColor = switch ($d.State) {
        'Healthy' { Color '#31C48D' }
        'Disabled' { $ink }
        default { $accent }
    }
    $vpn = if ($d.VPN -eq 'Connected') { '已连接' } else { $d.VPN }
    $wan = @($d.Adapters | Where-Object { $_.Index -in $d.InternetRoutes.Index } | ForEach-Object { $_.Name })
    $connection.Text = "服务 $($d.Service)     ·     VPN $vpn     ·     IPv4 出口  " + ($wan -join ', ')
    $script:newRule = !$d.Config.rules.Count
    $script:rule = if ($script:newRule) {
        [pscustomobject]@{name='PLC-LAN';enabled=$true;destination='';source_ip='';prefix_length=24;protocols=@('tcp','udp');interface_id='';manage_address=$true;strict=$true}
    } else { $d.Config.rules[0] }
    $r = $script:rule
    $complex = $d.Config.rules.Count -gt 1 -or !$r.enabled
    $editable = $d.Admin -and !$complex -and $d.State -ne 'ConfigurationError'
    $apply.Visible = $d.Admin
    $apply.Enabled = $editable
    $apply.Text = if ($d.Config.enabled) { '应用更改' } else { '启用网关' }
    $elevate.Visible = !$d.Admin
    $pause.Enabled = $d.Admin -and $d.Config.enabled
    $restore.Enabled = $d.Admin
    $check.Enabled = !$complex
    foreach ($control in $adapter,$dst,$src,$tcp,$udp,$manage) { $control.Enabled = $editable }
    $hint.ForeColor = $muted
    $hint.Text = '仅对匹配的远程连接使用辅助 IP。本机仍使用原地址。'
    if ($complex) { $hint.Text = "已配置 $($d.Config.rules.Count) 条规则。此处只读显示第一条，请用命令行管理完整策略。" }
    if ($d.Error -or $d.RouteWarning) {
        $hint.ForeColor = $accent
        $hint.Text = @($d.RouteWarning,$d.Error) -join ' '
    }
    if ($d.RouteWarning) { $status.ForeColor = $accent }
    $adapter.Items.Clear()
    $candidates = @()
    $selected = -1
    foreach ($nic in $d.Adapters) {
        $method = if ($nic.DHCP) { 'DHCP' } else { '静态' }
        $link = if ($nic.Up) { '已连接' } else { '断开' }
        $i = $adapter.Items.Add("$($nic.Name)    ·    $method    ·    $link")
        if ($nic.ID.Trim('{}') -eq $r.interface_id.Trim('{}')) { $selected = $i }
        if ($nic.Up -and !$nic.DHCP -and $nic.Index -notin $d.InternetRoutes.Index -and
            @($nic.Addresses | Where-Object { $_.Manual -and !$_.SkipAsSource -and $_.State -eq 'Preferred' -and $_.IP -eq '192.168.1.2' -and $_.PrefixLength -eq 24 }).Count -eq 1) { $candidates += $i }
    }
    if ($script:newRule -and $candidates.Count -eq 1) { $selected = $candidates[0] }
    $dst.Text = $r.destination
    $src.Text = $r.source_ip
    $manage.Checked = $r.manage_address
    $tcp.Checked = $r.protocols -contains 'tcp'
    $udp.Checked = $r.protocols -contains 'udp'
    $adapter.SelectedIndex = $selected
    Show-Address
}
function Invoke-Change($action) {
    try {
        $policy = $null
        if ($action -in '--check','--apply') {
            $policy = Get-Draft
            Invoke-Gateway '--check' $policy
            if ($action -eq '--check') { Show-Info '配置预检通过，仍需核实辅助地址未被占用。'; return }
        }
        $description = switch ($action) {
            '--pause' { '暂停资源转发，保留辅助地址。' }
            '--restore' { '恢复上次有效配置，替换全部规则。' }
            '--apply' { "将 $($dst.Text) 的已选协议绑定到 $($src.Text)。请确认此地址已预留且无冲突。" }
        }
        if (!(Confirm-Change "$description 将中断本机所有 NetBird 连接。请确认已核实管理端授权，删减规则可能恢复普通转发。继续？")) { return }
        $window.UseWaitCursor = $true
        Invoke-Gateway $action $policy
        Read-Status
    } catch { Show-Info $_.Exception.Message } finally { $window.UseWaitCursor = $false }
}
$adapter.Add_SelectedIndexChanged({ Show-Address })
$refresh.Add_Click({ Read-Status })
$check.Add_Click({ Invoke-Change '--check' })
$apply.Add_Click({ Invoke-Change '--apply' })
$pause.Add_Click({ Invoke-Change '--pause' })
$restore.Add_Click({ Invoke-Change '--restore' })
$routes.Add_Click({
    Show-Info (($script:diag | Select-Object Adapters,InternetRoutes,RouteWarning,Matches | ConvertTo-Json -Depth 6))
})
$about.Add_Click({ Show-Info "NexBird $($script:diag.Version)    /    NetBird 0.86.1" })
$logs.Add_Click({
    try {
        $log = 'C:\ProgramData\NexBird\logs\gateway.log'
        Show-Info ((Get-Content -LiteralPath $log -Encoding UTF8 -Tail 8) -join [Environment]::NewLine)
    } catch { Show-Info $_.Exception.Message }
})
$elevate.Add_Click({
    try {
        Start-Process -FilePath $env:NEX_SETTINGS -Verb RunAs
        $window.Close()
    } catch { Show-Info $_.Exception.Message }
})
Read-Status
[void]$window.ShowDialog()
$window.Dispose()
