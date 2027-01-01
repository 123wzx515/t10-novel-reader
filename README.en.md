# T10 Novel Reader for the Alpha Egg T10 Dictionary Pen

[简体中文](README.md)

Release **1.3.1** · On-device reader **1.2.2**

An unofficial local TXT reader for the **Alpha Egg AI Dictionary Pen T10**. The project includes a Go reader for the 960×240 landscape display, a Windows book-transfer tool, and an optional startup launcher.

The reader runs under `/mnt/app` through ADB and restores the original interface on exit. It does not flash firmware or modify the system partition. Use TXT files you have permission to read, and see the [disclaimer](#safety-and-disclaimer) before setup.

![Daytime bookshelf](docs/screenshots/shelf-day.png)

| Daytime reading | Nighttime reading |
|---|---|
| ![Daytime reader](docs/screenshots/reading-day.png) | ![Nighttime reader](docs/screenshots/reading-night.png) |

| Daytime menu | Nighttime menu |
|---|---|
| ![Daytime menu](docs/screenshots/menu-day.png) | ![Nighttime menu](docs/screenshots/menu-night.png) |

## Features

- Automatic detection of TXT encodings such as UTF-8, GBK, Big5, and UTF-16. Recognized Chinese chapter headings are centered.
- A bookshelf with three books per page, reading progress, and an option to remove a book from the pen.
- Tap or swipe to turn pages. The reader remembers your position in each book.
- Font size from 14 to 30 px (default 24), extra line spacing from 0 to 12 px (default 1), and regular, medium, or bold text (default bold). Font size and spacing reflow the book while preserving the reading position.
- A saved dark theme for reading, the shelf, menus, and the exit dialog.
- A Windows tool for adding and editing books, sending them to the pen, and viewing device-side progress.

## Requirements

- An Alpha Egg AI Dictionary Pen T10 with ADB debugging already enabled. The tested firmware displayed `V1.0.1163_T`. The T10 runs Tina/OpenWrt Linux on ARMv7, and the reader rotates its display to landscape. See [known devices and firmware](docs/compatibility.md).
- A Windows PC with Python 3.10 or later and Tkinter. The release includes Windows ADB.

Only configure a pen you own. ADB debugging provides root access on this device, and factory reset erases the device's data.

## Download and start reading

1. Download the newest `t10-novel-reader_vX.Y.Z.zip` from [Releases](https://github.com/123wzx515/t10-novel-reader/releases) and unzip it.
2. Connect the pen to the PC by USB.
3. In the extracted directory, double-click `启动传书工具.bat` (Start Transfer Tool).
4. After the tool shows the pen is connected, select **添加 TXT** (Add TXT) and pick a book.
5. Select the book in the PC shelf and click **推送并开始阅读** (Send and Start Reading).

The bundled sample is the public-domain work *First Ode on the Red Cliffs*. You can remove it from the bookshelf.

## Using the reader

Tap the left or right third of the screen to turn pages, or swipe horizontally. Tap the middle third to open the menu. The menu controls font size, line spacing, weight, theme, bookshelf, and exit. The bookshelf opens a selected book and lets you resume the most recent one. Swipe vertically or use the shelf controls to change pages.

The reader saves your position when you turn pages, adjust layout, or exit. Both the menu and the shelf ask for confirmation before exiting.

## Launching the reader at startup

In the Windows tool, use the switch at the bottom of the pen bookshelf to enable **开机自动进入阅读器** (Start the reader at boot). Restart the pen to apply the setting. Once the stock system and USB services start, the reader opens the most recent book, or the shelf if there is no saved position.

To return to the original system, choose **退出** (Exit) in the reader and confirm. Start the reader again from the Windows tool or restart the pen. To disable startup launch, turn the switch off and restart. Firmware updates may overwrite the launcher, so check this setting after updating.

## Windows transfer tool

| Area | What you can do |
|---|---|
| Books on this PC | Add one or more TXT files, edit titles and authors, remove local entries, and check transfer status. |
| Pen bookshelf | See books and progress, open a book, remove it from the pen, or change the startup setting. |
| Bottom controls | Exit the reader, open the device shelf, send a book, or send and start reading. |

**Refresh** finds the pen again, checks the reader version, and syncs the shelf. Closing the Windows tool leaves an active reader running on the pen.

## Exit and recovery

To exit normally, use the reader menu, the shelf, or **退出阅读器** (Exit Reader) in the Windows tool. If the screen freezes, double-click the bundled `停止阅读器并恢复原系统.bat` (Stop Reader and Restore Original System).

The reader pauses the stock program while active and resumes it on exit. It returns to the interface that was present before launch. On the test pen, that was the factory-mode screen.

## Build from source

You need **Go 1.22+** to build the device reader, and **Python 3.10+** with Tkinter to run the Windows tool.

### Cross-compile the reader in PowerShell

```powershell
cd device
$env:GOOS = "linux"
$env:GOARCH = "arm"
$env:GOARM = "7"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o build\reader .\cmd\reader
Copy-Item build\reader ..\pc\runtime\reader
```

The reader binary is a build output. After building, run the Windows tool from the repository root:

```powershell
$env:PYTHONIOENCODING = "utf-8"
python pc\reader_gui.py
```

The root-level `启动传书工具.bat` also starts the tool. On first run, it creates your library under `pc/data/`. Copy `pc/data.example/` to that location if you want the sample library.

### Test and generate screenshots

Run these on the host in a fresh shell with the standard Go target settings. Preview generation uses the included public-domain sample and does not require a pen.

```powershell
cd device
go test ./reader
go vet ./reader
go run ./cmd/preview -dir preview_data -out ..\previews
```

### Build a release ZIP

From the repository root, with Go on your PATH:

```powershell
python scripts\build_release.py
```

The script builds the ARM reader and bundles the transfer tool, Windows ADB, launch scripts, and sample library as `release/t10-novel-reader_v<version>.zip`.

## Project layout

| Path | Contents |
|---|---|
| `device/` | Go reader, device entry point, layout code, bundled font, and PNG preview tool. |
| `pc/` | Python/Tkinter transfer tool, Windows ADB, launcher scripts, and sample library. |
| `samples/` | Public-domain sample text. |
| `docs/screenshots/` | Reader previews. |
| [`scripts/build_release.py`](scripts/build_release.py) | Release builder. |

## Known limitations

- Local TXT only. EPUB, MOBI, PDF, online catalogs, bookmarks, in-book chapter navigation, and automatic page turning are outside the current feature set.
- Resizing text or changing line spacing reflows the whole book. Very long books can take several seconds.
- Text weight is simulated by redrawing glyphs and does not change line breaks.
- Startup launches take effect after a restart. The desktop tool currently requires Windows.
- Other pen models and firmware versions are unverified. Check the [compatibility table](docs/compatibility.md).

## Safety and disclaimer

This is an unofficial hobby project with no affiliation with Alpha Egg or iFlytek. It ships no stock firmware or factory programs. Device-side files and the optional launcher live on the writable `/mnt/app` partition. Firmware updates or a reset can remove them, and failures can cause data loss. Back up TXT books and `.pos` progress files before updating. Use the software at your own risk.

Use books you own or are authorized to read. The repository's sample text and screenshot text are public-domain classical works.

## Contribute

See the [contribution guide](CONTRIBUTING.md) and [maintenance notes](MAINTAINING.md). Hardware compatibility reports, improvements to these docs, and layout feedback are welcome. Responses may take several days. Use the [issue templates](https://github.com/123wzx515/t10-novel-reader/issues/new/choose) or [Discussions](https://github.com/123wzx515/t10-novel-reader/discussions). Leave personal book text, serial numbers, local paths, and factory files out of reports.

Project code is under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for Noto Sans SC, `golang.org/x/image`, and Android SDK Platform-Tools.
