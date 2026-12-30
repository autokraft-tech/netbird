# 跟踪官方 NetBird

本地 PowerShell 7 工作流不创建发布、不推送、不启用仓库继承的工作流。每周检查一次，安全公告发布时立即检查。执行前在专用分支提交待验证改动，脚本只验证当前 HEAD 中的内容。使用装有 Git 2.49 或兼容版本的 Windows amd64 构建机。

开始前按 [同步操作指南](upstream/AGENTS.md) 分开处理镜像同步与发行版集成。

## 分支约定

开发和 PR 默认基于 origin/nexbird/stable。main 只同步 upstream/main。核实远程 URL 后获取两端对象，用 git merge-base --is-ancestor origin/main upstream/main 核对可快进性。获得同步授权后才快进镜像；分叉时停止。不要从镜像自动合入定制主线。升级另开分支，单独核对发行版和上游源码差异。

## 查询与预审

```powershell
$release = ./scripts/nex/check-upstream.ps1 -Fetch
$release
./scripts/nex/verify-upstream-integration.ps1 -CandidateCommit $release.CandidateCommit
```

查询 [官方正式发布](https://github.com/netbirdio/netbird/releases/latest)，交叉核验官方 Git 标签及已知基线 v0.86.1，解析 annotated tag 对应的提交。省略 -Fetch 时仅远程查询，带此参数也只取对象，不更新当前分支或本地 tag。GitHub API 限流、网络故障、找不到正式标签或记录基线被更改时停止。若长期保留对象，请在审查通过后另建本地跟踪分支。

第一遍报告记录两端 SHA、变动文件、接入点差异、合并冲突、预测合并树与套接字清单。使用 git merge-tree，不检出、不运行新版本。发现冲突或检查异常即失败。用 git diff 和官方发布记录人工复查整个候选版本，特别是依赖、构建脚本、测试、更新策略和所有新网络路径。确认提交来源，避免将不可信构建代码放在有现场凭据的主机上执行。

## 固定审查过的 SHA

仅在完成上述审查之后运行第二遍。这里展示当前基线的离线自检。升级时将变量改为人工核对的候选提交，禁止把在线查询结果自动传给 ReviewedCommit。

```powershell
$approved = 'dbbf6a730b75af45b6b62b0805b5ed6b14f14048'
./scripts/nex/verify-upstream-integration.ps1 -CandidateCommit $approved -ReviewedCommit $approved |
  Tee-Object -FilePath "$env:TEMP\nex-compatibility.txt"
```

脚本在唯一的临时 detached worktree 写入预合并树，核对树标识后执行 test.ps1、build.ps1，并清理该临时目录。保留标准错误和终端日志。仅将这些可执行文件视作编译证明，临时版本号仍沿用定制分支，禁止用于部署。当前检查覆盖转发器创建、TCP/UDP 注册、目标转换、绑定出口、过滤器内可识别的其他拨号、监听、更新控制与关键回归测试。文本匹配不能识别所有间接分派、跨包封装、外部驱动或语义变化，必须结合人工审查与抓包。

## 集成与放行

1. 在独立升级分支处理冲突，避免改动稳定分支。检查 [接入清单](upstream-touchpoints.md)，从收到 overlay 包起追踪到真实 Windows 套接字。确认 ACL、回环防护、会话回收、DNS 和升级保护。新出口需要接入绑定或证明其不承载资源流量，并建立负面测试后才可修订检查清单。
2. 核对依赖变化并取得授权，更新两份维护脚本中的基线提交、标签，以及构建脚本、版本模块、安装兼容性约束与基线文档。重新提交并执行本地自检和打包验证。
3. 将候选 SHA、定制 HEAD、差异分析、测试日志、SHA256、抓包、未解决问题和审批人记录到升级报告。按 [实验验收](lab-validation.md) 复测 T01–T25，特别关注地址丢失、暂停、双向连接与官方回滚。未通过不得升级稳定分支。
4. 若将来启用 CI，只运行独立受审工作流并授予 contents 只读权限。在线检查与运行候选代码分开，不注入现场凭据、签名密钥或可写令牌，不自动部署。
