# 项目记忆

## 应用约定

- GameToSteam 是 Windows amd64 应用，使用 Go 和 MyGo。只扫描本机已安装的 Epic 游戏，只为最近使用的 Steam 账号管理快捷方式。应用范围与写入约束见 [应用架构](../docs/architecture.md)。
- Epic 页负责扫描和导入。Steam 快捷方式页负责启动参数和封面，勾选与查看相互独立。外部快捷方式可查看及删除，只有导入或接管的 Epic 游戏可编辑。
- 接管保留 AppID、已有启动命令和封面。重新生成桥接命令只更新草稿，显式保存时才写入。保存前检查原命令快照，避免覆盖外部编辑。
- 自动补图只补缺失的竖版、横版及详情背景。优先唯一同名搜索结果，无同名项时尝试首项，多个同名项由用户选择。手动选图在保存时下载原图，本地图和保存图片限静态 PNG/JPEG。
- 启动配置和封面配置位于同一详情页。启动草稿按 AppID 保存，切换条目和页签不会丢失。后台任务使用快照和请求编号，防止过期结果更新当前页面。

## 数据与兼容性

- 新 AppID 使用 CRC32(Exe+AppName) 并设置最高位，已有 ID 保持不变。Steam 账号识别支持缺少 MostRecent 时按唯一最新 timestamp 选择，歧义时拒绝写入。
- 受管理游戏删除后保留 AppID 和累计 Playtime，重导入取最大累计值，不恢复 Playtime2wks。备份包含事务涉及的 Steam 文件。
- 客户端与桥接共用 `%AppData%\GameToSteam`，不自动迁移旧目录。网络支持直连、系统代理、自定义代理，系统代理使用 WinHTTP。
- Epic 客户端新版将清单迁至 `%LOCALAPPDATA%\com.epicgames.eglv2\import-scan\v1-items`，启动器位于 `%LOCALAPPDATA%\Epic Games\Launcher`，旧注册表项和 ProgramData 清单目录已移除；`.item` 清单字段仍兼容。清单目录探测优先新客户端并回退旧路径，状态和旧快捷方式里的旧默认清单路径在启动时重定向到新目录。
- 新版客户端新装游戏不再生成 `.item`，安装状态写在 `com.epicgames.eglv2\installations.jsonl`（按 installationId 追加，末条有效），显示名在 `cache\prod\account\*\library-cache.json`，安装目录 `.egstore\<安装ID>.manifest` 为二进制新格式。扫描合并 `.item` 与 installations 记录，重复 ID 以旧 `.item` 为准；新客户端游戏默认 RequiresAuth 走 Epic URL 启动，缺少缓存名时回退到可执行文件名。

## 桥接与发布

- 新导入和启动配置生成统一使用独立认证桥接。开发与发布构建（mise.toml、mygo.json）均需保留 `-H=windowsgui`，避免 Steam 启动桥接时创建控制台。桥接已通过实机验证，覆盖从 Steam 直启、Steam Input、Overlay、退出状态及所有权令牌。验证范围见 [Epic 桥接](../docs/bridge-experiment.md)。
- Go 版本以 go.mod 为准，直接使用 PATH 中的 go。mise 和发布工作流使用 MyGo 打包，NSIS 安装包及便携版均包含主程序和桥接。发布产物包含安装包、便携 ZIP 和 SHA256SUMS.txt。
- 端内更新使用 MyGo 原生 updater，自动检查与自动安装偏好由插件即时保存，设置页通过 OnChange 同步，源为 GitHub Releases。Windows 发布另上传含主程序和桥接的签名归档，最后上传更新清单。发布配置见 [应用架构](../docs/architecture.md)。
- 门户位于 website，使用 Vite、Solid 和 pnpm 12。产品视频由 website/video 下的源码生成，成片由 Git 忽略，实录素材 `website/video/flotsam-launch.mp4` 需随源码提交。Windows 发布构建使用 pnpm build:release，需要预缓存 Go 模块及带 libx264 的 FFmpeg。
