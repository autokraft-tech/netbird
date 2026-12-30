# 构建与检查

Windows amd64，PowerShell 7，按 go.mod 设置 Go 工具链，首次需要访问 Go 模块源。仓库根目录执行。

```powershell
pwsh -NoProfile -File scripts/nex/test.ps1
pwsh -NoProfile -File scripts/nex/package.ps1
pwsh -NoProfile -File scripts/nex/verify.ps1
```

可选 test.ps1 -Race 需要支持 Go race 的 MinGW-w64。测试脚本对定制 Windows 包、转发器和更新器运行 go test 与 go vet。仅在显式传入 -CrossPlatform 时交叉编译 Linux 并检查代理依赖边界。单独 build.ps1 构建客户端、设置程序、安装及卸载四个 amd64 文件，CGO_ENABLED=0，显式使用 nexbird 标签，CLI 注入上游版本。没有该标签的客户端不提供工业保护。

package.ps1 会重新构建，输出 artifacts/nex/windows-amd64 和同级 NexBird-0.86.1-nex.2-windows-amd64-UNSIGNED.zip。检查 BUILD-INFO.json 的提交、dirty 标志、UTC 时间和工具链。dirty 为真时提交号无法唯一还原源码。THIRD-PARTY.txt 根据实际链接的 Go 模块与标准库收集许可条款。官方托盘和 Wintun 由原版安装提供，无需在实验包再分发。verify.ps1 可指定 -Directory 检查解压目录的 SHA256、构建标签、架构、默认暂停配置和脚本语法。不要执行来历不明的构建脚本。

正式发布前须在干净受审分支建立可复现构建，审计依赖许可、漏洞和供应链，签署程序与脚本并加可信时间戳，重新生成清单及独立签名，完成隔离验收后由运维批准发布。当前流程只产生未签名实验包。
