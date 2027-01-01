# T10 小说阅读器（阿尔法蛋 T10 词典笔）

[English](README.en.md)

当前版本：**1.3.1** · 阅读器：**1.2.2**

[![CI](https://github.com/123wzx515/t10-novel-reader/actions/workflows/ci.yml/badge.svg)](https://github.com/123wzx515/t10-novel-reader/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

为 **阿尔法蛋 AI 词典笔 T10** 做的本地 TXT 小说阅读器：一个用 Go 写的嵌入式阅读器（960×240 横屏）、一个 Windows 传书工具，以及一个可选的“开机自动进入阅读器”独立入口。

> **非官方项目**，与科大讯飞 / 阿尔法蛋没有任何关联或背书。  
> 本项目**不刷机、不改系统分区、不包含原厂固件或原厂程序**；通过 ADB 在 `/mnt/app` 下运行，退出时恢复原系统。使用风险自负。  
> 只用于阅读你有权使用的本地 TXT 文件；仓库不提供书源，不包含受版权保护的现代小说。

> **维护状态：低维护（个人业余项目）。** Issue 和 PR 会看，但回复可能需要几天、不保证固定更新频率，也不提供即时技术支持。欢迎认领 Issue、直接提 PR，或 fork/接手维护；硬件测试尤其需要 T10 用户帮忙。维护方式见 [MAINTAINING.md](MAINTAINING.md)。

![书架（日间）](docs/screenshots/shelf-day.png)

| 日间阅读 | 夜间阅读 |
|---|---|
| ![日间阅读](docs/screenshots/reading-day.png) | ![夜间阅读](docs/screenshots/reading-night.png) |

| 菜单（日间） | 菜单（夜间） |
|---|---|
| ![日间菜单](docs/screenshots/menu-day.png) | ![夜间菜单](docs/screenshots/menu-night.png) |

## 功能

- **本地 TXT 阅读**：自动识别 UTF-8 / GBK / Big5 / UTF-16 等编码；整理段落，识别“第X章/回”等章节标题并居中显示。
- **书架**：多本书管理，每页 3 本；支持搜索不到、按书架分页；显示阅读进度；支持从笔上删除。
- **翻页与进度**：点左/右侧翻页，或左右滑动；自动记住每本书的阅读位置，重新打开从上次位置继续。
- **字号 / 行距 / 粗细**：字号 14–30px（默认 24）；行距额外 0–12px（默认 1）；粗细三档：常规 / 中粗 / 加粗（默认加粗）。字号和行距会重排并保持阅读位置，粗细不重排、不跳页。
- **夜间模式**：阅读、书架、菜单、退出确认框整套深色配色，设置自动保存。
- **独立入口（开机自动进入阅读器）**：开启后重启词典笔会自动进入阅读器并续读最近读的书；退出后回到原系统。可在电脑端一键开启/关闭。
- **Windows 传书工具**：添加/编辑/移除本地 TXT、查看笔上书架与进度、推送、打开阅读、从笔上删除、启动/退出阅读器。

## 适用设备

- **阿尔法蛋 AI 词典笔 T10**（全志 V833 / sun8iw19，ARMv7，Tina-OpenWrt Linux 4.9，非 Android）。
- 屏幕 240×960，阅读时横过来使用（逻辑 960×240 横屏）；framebuffer 为 480×960、32bpp。
- 需要设备已开启 **ADB 调试（root shell）**；T10 的开启方法见下一节。本项目只在 T10 上验证过（测试固件界面显示 `V1.0.1163_T`），不保证其他型号/固件。已知测试结果和兼容性表格见 [docs/compatibility.md](docs/compatibility.md)，欢迎用“硬件/固件测试报告”模板补充。
- 电脑端需要 **Windows + Python 3.10 或更高版本**（标准安装自带的 tkinter 即可）。发布包已附带 Windows 版 ADB。

## 开启 ADB 调试（T10）

> 以下方法来自 T10 用户反馈，在测试固件 `V1.0.1163_T` 上确认可用；其他固件/型号的界面与步骤可能不同，固件升级后也可能失效。请只在自己的设备上操作，开启 ADB 会降低设备安全性。
>
> **注意：第 3 步只是进入“恢复出厂设置”界面，不要点里面的“恢复出厂设置/确认重置”**，否则会清空词典笔上的数据！

1. 打开词典笔的 **设置**，进入 **关于**（或“关于本机”）。
2. 找到并进入 **恢复出厂设置** 界面（只进入这个页面，不要执行恢复）。
3. 在这个界面 **连续点击右上角**，直到弹出密码输入界面。
4. 输入密码 `11191996`，点击 **确定**。ADB 调试即被打开。
5. 用 USB 线连接电脑；在传书工具里点“刷新”，或运行 `pc\adb\adb.exe devices`，应能看到设备。首次连接可能需要在笔上确认 USB 调试授权。

如果仍然连不上：确认 USB 线/接口正常、密码后点了确定、并且是在“恢复出厂设置”界面的右上角连续点击。不要在不确定的界面里执行恢复出厂操作。

## 下载与快速开始

1. 到 [Releases](https://github.com/123wzx515/t10-novel-reader/releases) 下载最新的 `t10-novel-reader_vX.Y.Z.zip` 并解压。
2. 用 USB 线把词典笔连接到电脑；如果还没开启 ADB 调试，先按上一节的方法开启。
3. 双击解压目录里的 `启动传书工具.bat`。
4. 右上角显示“● 已连接 · 序列号”后，点 **添加 TXT** 选择你的小说。
5. 在“电脑上的书”里选中一本，点右下角 **推送并开始阅读**。稍等片刻，词典笔会显示正文。

> 发布包里的示例书《前赤壁赋》为公版文本；不需要时在工具里删除即可。

## 阅读器操作

- **翻页**：点屏幕左侧 1/3 上一页，点右侧 1/3 下一页；左右滑动也可以翻页。
- **菜单**：点屏幕中间 1/3。
- **菜单按钮**：继续 / 字号 − / 字号 + / 行距 − / 行距 + / 粗细 − / 粗细 + / 夜间（或白天）/ 书架 / 退出。
- **书架**：点书打开；顶部 **继续阅读** 回到刚才那本书；**退出阅读器** 需要二次确认。每页 3 本，底部可翻页或上下滑动。
- **退出**：菜单“退出”和书架“退出阅读器”都会弹出确认框；确认后阅读器保存进度、恢复原系统画面并让 `robot_run` 继续运行。
- 阅读进度会在翻页、调整排版、退出时保存；再次打开从上次位置继续。

## 独立入口（开机自动进入阅读器）

连上电脑后，在“词典笔书架”卡片底部勾选 **开机自动进入阅读器（重启生效，续读上次的书）**，然后重启词典笔：

- **开机**：先启动原系统，等 USB/ADB 相关服务就绪后，自动进入阅读器并打开最近读的书（没有进度时进入书架）。
- **退出**：在阅读器里点“退出”并确认，回到原系统（当前设备为工厂模式界面）。
- **再次进入**：重启词典笔，或从电脑端点“推送并开始阅读”/“打开书架”。
- **关闭**：在电脑端取消勾选，再重启，就会直接进入原系统。

原理与安全边界：

- 只把 `/mnt/app/robot/tools/daemond` 换成一个很小的包装脚本：先启动开机钩子，再 `exec` 原版 `daemond`（原文件备份为同目录 `daemond.stock`）。**不修改 `robot_run`，不改 rootfs/固件。**
- 开机钩子是 `/mnt/app/novel/boot_hook.sh`，仅当 `/mnt/app/novel/autostart` 存在时生效；日志写入 `/mnt/app/novel/boot.log`。
- 取消勾选会恢复原版 `daemond`，并删除 `autostart` 标记。
- 如果读者程序启动失败，开机钩子不会阻塞原系统启动。
- 系统 OTA 升级可能覆盖 `daemond`，升级后请在电脑端重新勾选一次独立入口。
- 独立入口只在**重启后**生效；在阅读器里退出回原系统后，要再次进入需要重启（或从电脑端启动）。

## 电脑端工具

- **电脑上的书（左）**：添加 TXT（可多选）；编辑书名/作者；移除（只删电脑端）；状态显示“已推送 / 未推送 / 需更新”。
- **词典笔书架（右）**：查看笔上的书和阅读进度；打开阅读；从笔上删除（同时删除进度）；底部可开关“开机自动进入阅读器”。
- **底部按钮**：退出阅读器 / 打开书架 / 仅推送 / 推送并开始阅读。
- **刷新**：重新检测词典笔、检查阅读器版本并同步书架；独立入口开启时会同时把最新的开机钩子同步到笔上。
- 电脑端关闭后，词典笔上正在运行的阅读器**不会退出**；要退出请用笔上菜单，或重新打开工具点“退出阅读器”。

## 退出与异常恢复

- 正常退出：笔上菜单 → 退出 → 确认；或书架 → 退出阅读器 → 确认；或电脑端点“退出阅读器”。
- 如果阅读器异常、屏幕卡住，**双击 `停止阅读器并恢复原系统.bat`**（使用独立 ADB 端口 15037 和私有临时目录，不受其他 ADB 程序影响）。
- 也可以手动执行（已配置好 ADB 环境时）：
  ```bash
  pc\adb\adb.exe shell /mnt/app/novel/reader --stop
  ```
- 阅读器启动时会暂停 `robot_run`，退出时恢复；不会替换或删除原系统主程序。
- 退出后恢复的是“启动阅读器之前”的原系统画面。测试设备处于**工厂模式**界面，所以退出后回到工厂模式；如需恢复成正常词典界面需要另外处理。

## 从源码构建

依赖：

- **Go 1.22+**（`device/go.mod` 使用 `golang.org/x/image v0.18.0`）
- **Python 3.10+**（Windows 端工具；标准库 tkinter）
- Windows 版 ADB 已放在 `pc/adb/`（来自 Android SDK Platform-Tools）

### 构建阅读器（Windows PowerShell）

```powershell
cd device
$env:GOOS = "linux"
$env:GOARCH = "arm"
$env:GOARM = "7"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o build\reader .\cmd\reader
Copy-Item build\reader ..\pc\runtime\reader
```

`pc/runtime/reader` 是构建产物，不提交到 Git。没有它时，电脑端会提示“电脑端缺少阅读器程序”。

运行源码版传书工具（先按上面构建好 reader）：

```powershell
$env:PYTHONIOENCODING = "utf-8"
python pc\reader_gui.py
```

或者直接双击仓库根目录的 `启动传书工具.bat`。首次运行会在 `pc/data/` 生成个人书库；想要示例书，可以把 `pc/data.example/` 复制为 `pc/data/`。

### 测试与预览图

```powershell
cd device
go test ./reader          # 11 项单元测试
go vet ./reader

# 用公版示例书生成预览图到 ..\previews
go run ./cmd/preview -dir preview_data -out ..\previews
```

### 打包发布 zip

```powershell
python scripts\build_release.py
```

脚本会交叉编译 ARM 阅读器，把 `pc/`、ADB、示例书、启动脚本、`README.md`、`LICENSE` 和示例书库装配到 `dist\词典笔小说阅读器\`，并生成 `release\t10-novel-reader_v<版本>.zip`。需要 `go` 在 PATH 中。版本号从 `README.md` 的“当前版本”和 `pc/core.py` 的 `READER_VERSION` 读取。

## 目录结构

```text
device/                  Go 阅读器与预览工具
  cmd/reader/            设备端入口、framebuffer、触摸、supervisor
  cmd/preview/           主机端 PNG 预览生成器
  reader/                排版、设置、界面、状态机
  reader/assets/         内嵌 Noto Sans SC 字体及 OFL 许可
  preview_data/          公版示例书（预览用）
pc/                      Windows 传书工具（Python + Tkinter）
  core.py                TXT 导入、本地书库、ADB 设备操作、独立入口安装
  reader_gui.py          图形界面
  runtime/               开机钩子、daemond 包装脚本、list_state.sh、字体许可
  adb/                   Windows 版 ADB（Apache-2.0）
  data.example/          示例书库（公版《前赤壁赋》）
samples/                 公版示例 TXT
docs/screenshots/        公版示例书预览截图
docs/compatibility.md    已知固件/型号测试记录
scripts/build_release.py 发布包构建脚本
MAINTAINING.md           低维护节奏、回复模板、合并与发布清单
CONTRIBUTING.md          贡献指南
.github/                 CI、Issue 模板、PR 模板、自动回复工作流
```

## 已知限制

- 只支持本地 **TXT**；不支持 EPUB / MOBI / PDF、在线书源、搜索（书架内）、书签、自动翻页。
- 没有书内目录/章节跳转；能识别章节标题并居中，但不提供目录列表。
- 字号/行距调整会整本书重新排版；在几十万字的长篇上可能需要几秒，期间触摸会排队。
- 粗细通过字体二次绘制模拟，不改变字形的字宽和排版；效果是近似加粗，不是独立的字体字重文件。
- 独立入口需要重启生效；退出回原系统后再次进入需要重启（或从电脑端启动）。
- 只在阿尔法蛋 T10 上验证；不保证其他型号或固件版本。
- 电脑端目前仅支持 Windows（Tkinter + 随包 Windows ADB）。

## 安全、法律与免责声明

- 本项目**不包含、不分发、不修改原厂固件、rootfs 或原厂主程序 `robot_run`**；运行依赖设备自带的 ADB root 能力。
- 阅读器启动时会暂停 `robot_run` 并接管 framebuffer/touch；独立入口会替换 `/mnt/app/robot/tools/daemond` 为包装脚本（原文件保留为 `daemond.stock`，可一键恢复）。这些操作都在可写的 `/mnt/app` 分区内，不会写入系统分区；但仍存在设备异常、数据丢失、系统升级后失效等风险，**使用风险由使用者自行承担，本项目不提供任何明示或默示担保**。
- 系统 OTA 升级、恢复出厂设置可能覆盖/删除 `/mnt/app/novel` 与独立入口；升级前建议备份书架 TXT 与 `.pos` 进度。
- 请只导入你拥有合法权利或已获授权的 TXT 文件；不要用本项目传播盗版内容。仓库内所有示例文本和截图中的正文均为公版古代文学作品。
- “阿尔法蛋”“Alpha Egg”“科大讯飞”等名称与商标归其权利人所有；本项目是非官方项目，与其无关联、未获其赞助或背书。

## 参与贡献

> 维护时间有限：Issue/PR 会看，但回复可能较慢，不保证固定更新频率。欢迎认领任务或直接提 PR；详见 [MAINTAINING.md](MAINTAINING.md)。不需要会 Go 也能帮上忙：

- **真机测试**：在 T10 的不同固件上测试阅读、触摸、书架、夜间模式和独立入口，用 [硬件/固件测试报告](https://github.com/123wzx515/t10-novel-reader/issues/new?template=hardware_report.yml) 模板反馈结果。
- **报告问题 / 提建议**：请使用 [Issue 模板](https://github.com/123wzx515/t10-novel-reader/issues/new/choose)，附上型号/固件、阅读器版本和复现步骤；**不要**贴个人书籍正文、设备序列号、本机路径或原厂固件/二进制。
- **写代码 / 文档**：先看 [CONTRIBUTING.md](CONTRIBUTING.md)；可以从 [`good first issue`](https://github.com/123wzx515/t10-novel-reader/labels/good%20first%20issue) 或 [`help wanted`](https://github.com/123wzx515/t10-novel-reader/labels/help%20wanted) 开始。文档、英文翻译、预览图、排版建议同样有价值。
- **交流 / 展示**：使用问题、想法或想展示自己的书架，欢迎来 [Discussions](https://github.com/123wzx515/t10-novel-reader/discussions)。
- **行为准则**：参与即表示同意遵守 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。
- 提交 PR 即表示同意你的贡献以 [MIT License](LICENSE) 授权，无需签署 CLA。

## 许可证

项目代码采用 [MIT License](LICENSE)。第三方组件（Noto Sans SC 字体、`golang.org/x/image`、Android SDK Platform-Tools）的许可证与声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

欢迎 Issue / PR 反馈；提交日志时请勿包含个人书籍正文、设备序列号或其他隐私信息。
