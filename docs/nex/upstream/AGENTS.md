# NexBird 上游同步操作指南

适用 autokraft-tech/netbird。执行镜像同步、上游集成或回移补丁前先读根目录 [AGENTS.md](../../../AGENTS.md)、[上游维护手册](../upstream-maintenance.md) 和 [接入清单](../upstream-touchpoints.md)。Windows amd64 工业通信是唯一交付目标。

## 1. 同步镜像

在仓库根目录检查工作区和远程。origin 应指向 autokraft-tech/netbird，upstream 应指向 netbirdio/netbird。工作区有未保存修改、地址不符或历史分叉时停下核实。禁止推送 upstream、强推或将定制提交带进 main。

```powershell
git status --short --branch
git remote -v
git fetch --no-tags origin main nexbird/stable
if ($LASTEXITCODE) { throw 'origin fetch failed' }
git fetch --no-tags upstream main
if ($LASTEXITCODE) { throw 'upstream fetch failed' }
git merge-base --is-ancestor origin/main upstream/main
if ($LASTEXITCODE) { throw 'main diverged' }
git log --oneline origin/main..upstream/main
```

核对差异并取得该次镜像推送授权后，执行 `git push origin refs/remotes/upstream/main:refs/heads/main`。用 `git ls-remote --heads origin main` 复核 SHA。本地 main 如需更新，只允许 `git merge --ff-only origin/main`，须先切换到 main。结束后回到 nexbird/stable。镜像同步至此结束。

## 2. 单独升级定制主线

1. 从最新 origin/nexbird/stable 单独建升级分支。运行 `$release = ./scripts/nex/check-upstream.ps1 -Fetch`，用 `$sha = $release.CandidateCommit` 固定官方稳定版本。不要自动合并 main。
2. 运行 `./scripts/nex/verify-upstream-integration.ps1 -CandidateCommit $sha` 预审。核对提交、依赖、签名、安装器、脚本和冲突。审查前不执行候选代码。高风险变化先取得设计授权。
3. 逐一核对转发器创建、TCP/UDP 出口、ACL、原生旁路、缓存回收、更新入口与失败回滚。普通构建不得依赖 Windows 定制包。上游新增拨号点需要实际流量分析。保留定制目录，尽量缩小上游文件差异。
4. 经人工审查后把完整 SHA 同时传给 -CandidateCommit 和 -ReviewedCommit，在隔离工作树构建验证。遇到冲突时在升级分支解决，重新审查最终树。仅在确有共享构建风险时显式传 -CrossPlatform。
5. 合入已核实的候选提交到升级分支，更新基线、版本、官方签名与兼容性判断、回滚材料及接入清单。复核新引入的工作流。面向 nexbird/stable 的 PR 保留 Windows 单元测试、静态检查、网关打包和通用仓库检查。不要带入 Linux、macOS 或发布矩阵。保留其他分支原有行为。
6. 执行 `go fmt` 覆盖修改过的 Go 文件，运行 `go build -o NUL ./client`、`./scripts/nex/test.ps1`、`./scripts/nex/package.ps1`、`git diff --check`。并发变更另跑 -Race。记录 SHA、实际差异、失败与未验证项。一次提交同一组已验证变更，向 autokraft-tech/netbird 的 nexbird/stable 提交单个 PR。
7. 真实验收按 [双 VM 清单](../lab-validation.md) 检查本地与远程 ADS、断网保护、重启、卸载和回退。代码合并与生产放行分别审批。获准合并后核对树和分支包含关系，仅清理已合并的临时分支。
