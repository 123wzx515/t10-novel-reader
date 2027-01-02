# 维护说明 / Maintaining

这是一个**低维护**的个人业余项目。这份文档记录“没有太多时间时怎么维护”，也方便以后接手的人快速了解。

低维护不等于关闭：Issue 和 PR 仍然欢迎，只是**不承诺即时回复和固定更新节奏**。

## 维护者每周/每两周的 10 分钟清单

有时间时按顺序做，做不完就停下，不必有负罪感：

1. 打开 [Issues](https://github.com/123wzx515/t10-novel-reader/issues) 和 [Pull Requests](https://github.com/123wzx515/t10-novel-reader/pulls)，先看有没有安全/隐私问题或明显的回归。
2. 给新 Issue 分类：`bug` / `enhancement` / `documentation` / `help wanted` / `good first issue`；信息不足的，用下面的模板问关键信息。
3. 看 CI 是否通过；PR 如果只是文档/测试且 CI 绿，可以优先合并。
4. 硬件/独立入口相关改动：没有 T10 实测就不要直接合并；在 PR 下请求有设备的贡献者帮忙验证，或先放着等测试。
5. 有新版本才发布；没有就不发。Release Notes 里感谢贡献者。
6. 如果有长期无法维护的迹象，提前在 README/Issue 里说明；MIT 许可证允许任何人 fork 继续做。

## 回复模板（可直接复制修改）

**新 Issue 信息不足：**

> 感谢反馈！为了便于定位，麻烦补充一下：
> - 词典笔型号、界面/固件版本；
> - 阅读器版本（`/mnt/app/novel/reader --version` 或传书工具状态栏）；
> - 电脑系统与 Python 版本；
> - 是电脑端启动还是开机独立入口，以及复现步骤。
> 另请注意不要贴个人书籍正文、设备序列号或原厂固件/二进制，谢谢！

**Bug 已复现/接受：**

> 感谢反馈，我这边能复现/已经定位到原因。最近时间比较有限，修复可能会慢一些；如果你想尝试提 PR，我可以在这里给出修改范围和测试建议。

**功能建议（暂不实现）：**

> 谢谢建议！这个功能实现起来涉及的范围比较大，我目前时间有限，暂时不打算亲自做；先保留在 Issue 里，欢迎有时间的贡献者认领/讨论。也欢迎先提一个最小实现或设计草案。

**欢迎认领 / PR：**

> 欢迎认领！改动范围建议控制在……，可以加一个单元测试（参考 `device/reader/*_test.go` 或 `pc/test_core.py`）。不需要词典笔的部分可以先在本地/预览图验证；涉及硬件的部分在 PR 里注明是否实测、固件版本即可。不用着急，按你的时间安排来。

**PR 合并：**

> 感谢贡献！CI 已通过，文档/测试部分我先合并；硬件相关部分如果还没有 T10 实测，我会在 Release Notes 里注明，或等有设备的同学确认后再发布。

**旧 Issue 长期没动：**

> 这个 Issue 暂时没有进展，先保持打开，欢迎任何人接手或提供新信息；如果问题已经解决/不再需要，也可以回复我关闭。谢谢！

## 标签约定

- `bug`：可复现的问题或回归。
- `enhancement`：功能/改进。
- `documentation`：文档、翻译、示例。
- `good first issue`：范围明确、不需要 T10 或只需要很少硬件步骤，适合新贡献者。
- `help wanted`：欢迎别人接手；维护者不保证自己实现。
- `question`：需要更多信息或讨论。
- 硬件相关 Issue 优先使用“硬件/固件测试报告”模板。

## 合并与安全底线

- **main 上的 CI 必须通过**；建议在 GitHub 仓库设置里启用分支保护（Require status checks、禁止 force push）。
- 不接受：受版权保护的小说正文/书源、设备序列号、个人路径、原厂固件/原厂程序、绕过授权的内容。
- 涉及 `/mnt/app/robot/tools/daemond`、`boot_hook.sh`、`reader --stop` 恢复逻辑的改动，合并前确认：
  - `daemond.stock` 能恢复原版；
  - 取消勾选独立入口后重启回到原系统；
  - `boot_hook.sh` 在 Git 中仍是 LF 换行（`.gitattributes` 已约束）。
- 不轻易把仓库写权限交给网上的陌生人；如果找人共同维护，优先信任的老师、长辈、熟悉的朋友或长期有贡献记录的开发者。

## 发布清单

1. 更新 `README.md` 的“当前版本”，必要时更新 `pc/core.py` 的 `READER_VERSION` 和 `device/cmd/reader/main.go` 的 `version`（两者一致）。
2. 本地测试：`go test ./reader`、`go vet ./reader`、`python -m py_compile ...`。
3. 在 T10 上回归关键路径：推送/打开、翻页、菜单、书架继续阅读/退出、独立入口（如果改了相关代码）。
4. （可选）本地 `python scripts/build_release.py` 预检查生成的 zip 和文件列表；不要提交构建产物。
5. 推送 `main`，打 tag `vX.Y.Z`（与 `README.md` 的版本一致）；等 **Build release ZIP** 工作流跑完，从该次运行的 artifact 下载 `t10-novel-reader-release`，解压后把里面的 `t10-novel-reader_vX.Y.Z.zip` 上传到该 tag 的 GitHub Release，写更新内容、校验值和风险提示。也可以在 Actions 页手动运行工作流预验证。
6. 有空再更新 `docs/compatibility.md` 的测试记录。

## 如果很久都没时间

- 可以在仓库首页/README 里更新维护状态，或者把 Issue 保持在开放状态，不必强行关闭。
- 也可以把仓库标记为只读/Archive（Settings → Archive this repository），等以后有时间再恢复；MIT 允许任何人 fork 继续维护。
- 不要因为“怕别人等”而牺牲学业、睡眠或家庭关系；这个项目可以等。
