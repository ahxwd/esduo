# EsDuo 项目约束

## 发布与推送流程

- 只有用户明确要求时才执行 `git push` 和发布新版本；普通代码修改只做本地提交。
- 发布新版本时同步更新：`mygo.json`、`state/update.go` 的 `DefaultAppVersion`、`CHANGELOG.md`（同步复制到 `ui/changelog.md`）、`README*.md` 版本徽章，以及 `website/public/` 版本号、更新日志、CSP 哈希和由 `scripts/build-site-docs.py` 生成的文档页。
- 发布提交后创建附注标签（如 `git tag -a vX.Y.Z -m "EsDuo vX.Y.Z"`），推送 `main` 与标签即可触发 GitHub Actions 的 Build and Release 工作流。
- **推送完成后立即结束，不要等待、轮询或反复查询 GitHub Actions 构建与发布进度**；只需告知用户已推送的提交、标签和触发的工作流/Release 地址。构建失败等后续状态由用户或 GitHub 通知决定是否处理。
