# GameToSteam 门户

在此目录运行 `pnpm install`、`pnpm dev`。生产构建使用 `pnpm build`，输出到 `dist/`。

在 Windows 上运行 `pnpm build:release` 生成视频并构建站点。渲染使用仓库要求的 Go、已缓存的 Go 模块和 PATH 中的 FFmpeg。

`node video/render.js` 只生成视频，成功后直接更新 `public/media/gametosteam-overview.mp4`。成片由 Git 忽略，实录素材 `video/flotsam-launch.mp4` 需随源码提交。添加 `--preview` 可在 `video/` 生成分镜。
