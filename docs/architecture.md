# 应用架构

GameToSteam 是 Windows amd64 桌面应用，使用 Go 和 MyGo。它扫描本机已安装的 Epic 游戏，在最近使用的 Steam 账号下创建非 Steam 快捷方式，并管理快捷方式的启动配置和封面。

| 模块 | 职责 |
| --- | --- |
| `internal/ui` | Epic 导入、Steam 快捷方式、封面和设置 |
| `internal/app` | 导入、接管、编辑、删除及补图流程 |
| `internal/epic`、`internal/steam` | Epic 安装清单、Steam 账号、VDF 和图片路径 |
| `internal/artwork` | SteamGridDB 搜索及图片处理 |
| `internal/storage`、`internal/system` | 状态、备份和 Windows 系统接口 |
| `cmd/epic-bridge`、`internal/bridge`、`internal/epicauth` | [Epic 独立认证与启动](bridge-experiment.md) |

## 数据与写入

- 状态、封面缓存和备份位于 `%AppData%/GameToSteam`。SteamGridDB API Key 保存在 Windows 凭据管理器。
- 修改 Steam 数据前检查 Steam 已退出、目标账号和文件快照，再备份目标文件并替换。普通失败尝试恢复。异常中断后按备份清单恢复。
- 快捷方式写入保留未知字段及未操作条目。无法解析的文件拒绝覆盖。接管保留原 AppID、启动设置和封面。
- 删除受管理的 Epic 快捷方式时记录 AppID 和累计时长，重导入时按账号和游戏恢复。可选图片清理只匹配该 AppID 的 Steam 图片。
- UI 状态通过 `Window.Update` 回到主线程。前台和后台写入共用服务锁。补图请求可取消，写入前再次检查目标账号、管理关联和取消状态。

## 发布与端内更新

首次配置时运行 `go tool mygo keygen -o <仓库外的安全目录>`。将 `mygo-update.pub` 的内容配置为 GitHub Actions 仓库变量 `MYGO_UPDATER_PUBLIC_KEY`，将 `mygo-update.key` 的内容配置为仓库 Secret `MYGO_UPDATER_PRIVATE_KEY`。安全备份私钥，后续版本沿用同一对密钥。

用 `v1.2.3` 形式的标签发布正式版。Windows 发布工作流将安装包和便携 ZIP 上传到该 Release，再上传签名归档和 `update-windows-amd64.json`。客户端从 GitHub 标记为 Latest 的正式版检查更新，验证签名后替换主程序和桥接。首个支持端内更新的版本需手动安装一次。
