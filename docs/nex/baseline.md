# 开发基线
原始工作区 D:\Will\Documents\source\repos\netbird，origin 为 autokraft-tech/netbird，main ec38902f659c5df0e843a35a758c8ff021e228a4，干净且无标签。新增 upstream 指向 https://github.com/netbirdio/netbird.git。按官方稳定标签 v0.86.1（提交 dbbf6a730b75af45b6b62b0805b5ed6b14f14048）建立 feature/windows-source-binding。main 与标签独有提交分别为 26 和 3，差异 224 文件。未假设现场版本相同，迁移前须核对。
Windows amd64 Go 1.27.1，CGO_ENABLED=0。沿用官方模块和依赖，客户端遵守根 LICENSE 的 BSD 条款。发布工作流使用 GoReleaser 注入 version.version 和 WiX 打包。

原版验证顺序为 go build -o "$env:TEMP\nex-baseline-0861.exe" ./client，随后 go test -tags devcert ./client/firewall/uspfilter/forwarder。两者通过，前者 SHA256 为 E307A6610B52476514BB13EFBFFDD5A8241F46F653F01FFB82741E57F2F5AC7C。最初的 TestDetermineDialAddr 过滤没有选中测试，因此重跑整个包。未运行原版服务。工具链声明 go 1.26.0、toolchain go1.26.10，实际使用更高的本机版本。依赖按 go.sum 下载，包括现有 x/sys/windows、winipcfg、gVisor 和 testify。未增删依赖，未改 go.mod 和 go.sum。官方发布还包含版本资源、签名、托盘与 Wintun，实验构建条件见 windows-build.md。
