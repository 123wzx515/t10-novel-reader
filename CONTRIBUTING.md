# 参与贡献 / Contributing

欢迎参与 T10 小说阅读器！这是一个非官方的小项目，但非常需要两类帮助：**在真机上测试/反馈**，以及**把使用门槛降低的代码与文档改进**。

参与前请先阅读 [README](README.md)、[行为准则](CODE_OF_CONDUCT.md) 和 [第三方声明](THIRD_PARTY_NOTICES.md)。

> **维护节奏：低维护。** Issue/PR 会看，但回复可能需要几天，不保证固定更新频率；维护者的时间清单和回复模板见 [MAINTAINING.md](MAINTAINING.md)。欢迎认领任务或直接提 PR，不需要等维护者先回复。

## 可以怎么参与

不需要会写 Go 也能帮上忙：

- **硬件测试**：在阿尔法蛋 T10 的不同固件上测试阅读、触摸方向、书架、夜间模式、独立入口，并用“硬件/固件测试报告”Issue 模板反馈结果。
- **问题反馈**：用 [Bug 模板](https://github.com/123wzx515/t10-novel-reader/issues/new/choose) 报告问题时，附上型号、固件、阅读器版本和可复现步骤。
- **文档**：修正错别字、补充 FAQ、写英文 README、整理已知问题。
- **新功能 / 修 Bug**：从 [Issues](https://github.com/123wzx515/t10-novel-reader/issues) 里选一个，尤其是标签为 `good first issue`、`help wanted` 的；也可以先开 Issue 讨论再动手。
- **设计 / 截图 / 排版**：960×240 小屏的排版、配色、菜单布局都欢迎提建议（请使用公版示例书截图）。
- **宣传**：把项目分享给拥有 T10、愿意折腾的笔友，是最直接的帮助。

## 沟通渠道

- **Bug / 功能请求**：GitHub Issues（请使用模板）。
- **使用问题、想法、展示**：GitHub Discussions（见 [Discussions](https://github.com/123wzx515/t10-novel-reader/discussions)）。
- **安全/隐私问题**：不要公开贴设备序列号、个人书籍、完整固件或利用细节；请通过 GitHub 的私密漏洞报告（Security Advisories）或直接联系维护者 [@123wzx515](https://github.com/123wzx515)。

## 开发环境

通用要求：

- **Go 1.22+**（只开发/测试阅读器时需要）。
- **Python 3.10+**（Windows 传书工具；标准安装自带 tkinter 即可）。
- 一台已开启 ADB 调试的阿尔法蛋 T10（**只有做真机测试/传感器/开机钩子时才需要**；单元测试、预览图、传书工具逻辑可用模拟数据完成）。
- 仓库不包含原厂固件、原厂程序或受版权保护的小说；请勿把它们提交到仓库或 Issue 里。

### 首次搭建

```bash
git clone https://github.com/123wzx515/t10-novel-reader.git
cd t10-novel-reader
```

### 阅读器（Go）

```bash
cd device
go test ./reader
go vet ./reader
```

交叉编译 ARM 阅读器（Windows PowerShell）：

```powershell
cd device
$env:GOOS = "linux"
$env:GOARCH = "arm"
$env:GOARM = "7"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o build\reader .\cmd\reader
Copy-Item build\reader ..\pc\runtime\reader
```

生成排版预览图（不需要词典笔）：

```powershell
go run ./cmd/preview -dir preview_data -out ..\previews
```

预览图的示例书都是公版古代文本；改 UI 时请用这些示例书或自己的合法文本，不要把有版权的现代小说提交到 `docs/screenshots/`。

### 传书工具（Python）

```powershell
$env:PYTHONIOENCODING = "utf-8"
python -m py_compile pc\core.py pc\reader_gui.py scripts\build_release.py
python pc\reader_gui.py
```

没有词典笔时，可以：
- 看 `pc/core.py` 里的本地书库/导入逻辑；
- 在 Issue/PR 里说明你用模拟数据或单元测试验证了哪些部分；
- 请有 T10 的贡献者帮忙做真机回归，并在 PR 里请求 `hardware-test`。

### 构建发布包

```powershell
python scripts\build_release.py
```

需要 `go` 在 PATH 中，生成 `release\t10-novel-reader_v<版本>.zip`。发布流程见下文。

## 代码约定

- **Go**：保持 `gofmt` 格式；新增/修改逻辑尽量配单元测试（`device/reader/*_test.go`），并确保 `go test ./reader`、`go vet ./reader` 通过。
- **Python**：兼容 Python 3.10+；不引入额外第三方依赖（标准库 + tkinter）；改动 `pc/core.py` 时注意 Windows 上 ADB 私有端口/临时目录的逻辑，不要退回默认 `5037` 端口。
- **阅读器 UI**：屏幕逻辑尺寸 960×240；改动菜单/按钮时同步更新 `ui.go` 里的绘制矩形与 `app.go` 里的命中矩形，并加对应触控单元测试（参考 `shelf_test.go`、`weight_test.go`）。
- **位置保持**：字号/行距调整会整本重排，必须保持阅读位置锚点（`anchor`）逻辑；粗细/夜间模式只重绘、不重排。
- **字体/资源**：不要随意更换内嵌字体；`NotoSansSC-VF.ttf` 是 SIL OFL 1.1，修改/替换字体需同步更新 `THIRD_PARTY_NOTICES.md` 并检查许可证。
- **隐私与版权**：PR、Issue、测试数据、截图中不要包含个人书籍正文、设备序列号、本机绝对路径、原厂固件/二进制或未授权的书源。

## 提交 Issue

- 先搜索是否已有相同 Issue。
- 选对模板（Bug / 功能建议 / 硬件固件测试报告）。
- Bug 请写清楚：**型号/固件、阅读器版本、电脑环境、复现步骤、期望结果、实际结果**；可附 `reader.log` / `boot.log` 的相关片段，但先删掉隐私信息。
- 硬件/独立入口问题请说明是“电脑端启动”还是“开机独立入口”，以及是否已尝试“退出回原系统/取消勾选独立入口”。

## 提交 Pull Request

1. 先在 Issue 里说一声（尤其是较大的功能/改动），避免重复劳动；也可以直接认领带 `good first issue` / `help wanted` 的 Issue。
2. 从 `main` 切分支，分支名建议 `fix/...`、`feat/...`、`docs/...`：`git checkout -b feat/your-change`。
3. 小步提交，提交信息说清“改了什么、为什么、怎么验证”。
4. 提交前运行相关检查并在 PR 中贴出结果：
   - `cd device && go test ./reader && go vet ./reader`
   - 交叉编译 `cmd/reader`（如果改了设备端代码）
   - `python -m py_compile pc/core.py pc/reader_gui.py scripts/build_release.py`（如果改了 Python）
   - 改了 UI：贴一张用公版示例书生成的预览图（`previews/` 或 `docs/screenshots/`）
   - 改了设备端触摸/独立入口/ADB：说明是否在 T10 上实测，以及固件版本；未实测的部分请明确写“未真机测试”
5. PR 请保持聚焦，一个 PR 做一件事；描述里写 `Closes #123` 关联 Issue。
6. 提交即表示你同意你的贡献以 [MIT License](LICENSE) 授权（无需签署 CLA）。
7. 维护者会尽量在几天内回复；如果 CI 失败，请先看日志并更新分支。评审意见修改后不需要开新 PR，直接在同一分支追加提交即可。

### 硬件测试贡献清单

如果你愿意帮忙测试，请尽量覆盖：

- 开机/退出（原系统是否恢复，屏幕/触摸是否正常）；
- 翻页与左右滑动、菜单 10 个按钮（含字号、行距、粗细、夜间、书架、退出）；
- 书架：打开书、继续阅读、退出确认、前后翻页；
- 夜间模式 → 退出重启后是否保持；
- 独立入口：电脑端勾选/取消勾选、重启后的进入/退出行为；
- 出现问题时的 `reader.log`、`boot.log` 片段（去隐私）。

## 发布流程（维护者）

1. 更新 `README.md` 中的“当前版本”，如有需要更新 `pc/core.py` 的 `READER_VERSION`（设备端 `device/cmd/reader/main.go` 的 `version` 要与其一致）。
2. 运行测试和 `python scripts/build_release.py`，在 T10 上做一次关键路径回归（推送/打开、翻页、退出、独立入口）。
3. 提交并推送到 `main`，再推送标签 `vX.Y.Z`。在 GitHub Actions 的 **Build release ZIP** 运行页面下载 `t10-novel-reader-release` artifact，解压后把内部的 `t10-novel-reader_vX.Y.Z.zip` 上传到该标签的 GitHub Release，写清更新内容、校验值和风险提示。也可以在 Actions 页面手动运行工作流，验证生成的 ZIP。
4. 如涉及独立入口或 `daemond` 包装脚本：确认取消勾选能恢复原版 `daemond`，且 `boot_hook.sh` 仍是 LF 换行。
5. 在 Issue/PR 里感谢贡献者；较大的贡献可以在 Release Notes 中点名。

## 行为准则

请保持友善、就事论事，尊重不同背景和经验的贡献者。完整约定见 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。

再次感谢！哪怕只是报告一个“在我这台 T10 上能用/不能用”，对项目都很有价值。
