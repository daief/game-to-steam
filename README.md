# GameToSteam

将本机已安装的 Epic 游戏导入 Steam，直接从游戏库启动，也可管理快捷方式、启动参数和封面。

[下载 Windows 64 位版](https://github.com/daief/game-to-steam/releases/latest) · [官网与演示视频](https://daief.tech/game-to-steam/) · [使用说明](https://daief.tech/game-to-steam/#guide)

## 使用须知

- 首次使用需登录 Epic。游戏安装和更新仍由 Epic 客户端管理，GameToSteam 不提供云存档同步。
- 默认操作最近使用的 Steam 账号。保存更改前请退出 Steam。
- 使用便携版时，请将 `GameToSteam.exe` 和 `epic-bridge.exe` 放在同一目录。
- 写入 Steam 文件前会自动备份。设置、游戏关联和备份保存在 `%AppData%\GameToSteam`。

## 开发文档

[应用架构](docs/architecture.md) · [Epic 认证桥接](docs/bridge-experiment.md) · [官网构建](website/README.md)
