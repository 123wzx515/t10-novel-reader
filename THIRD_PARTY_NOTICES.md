# Third-party notices / 第三方组件声明

本项目（T10 小说阅读器）使用或随发布包分发以下第三方组件。各组件的版权和许可证归其各自作者所有。

## 1. Noto Sans SC（字体）

- 文件：`device/reader/assets/NotoSansSC-VF.ttf`、`pc/runtime/NotoSansSC-OFL.txt`
- 版权：Copyright 2014-2021 Adobe (http://www.adobe.com/), with Reserved Font Name 'Source'
- 许可证：**SIL Open Font License 1.1**
- 原文见 `device/reader/assets/NotoSansSC-OFL.txt` 与 `pc/runtime/NotoSansSC-OFL.txt`。
- 项目仅将字体嵌入阅读器用于正文显示，未修改字体文件本身。

## 2. golang.org/x/image

- 用途：Go 阅读器中的字体渲染（`golang.org/x/image/font`、`opentype`）
- 版权：Copyright (c) 2009 The Go Authors. All rights reserved.
- 许可证：**BSD-3-Clause**
- 许可全文：

```text
Copyright (c) 2009 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## 3. Android SDK Platform-Tools（ADB）

- 文件：`pc/adb/`（`adb.exe`、`AdbWinApi.dll`、`AdbWinUsbApi.dll`、`NOTICE.txt`、`source.properties`）
- 许可证：**Apache License 2.0**
- 随包保留原版 `pc/adb/NOTICE.txt`；项目未修改 ADB 二进制。
- 来源：Google Android SDK Platform-Tools（https://developer.android.com/tools/releases/platform-tools）

## 4. 示例文本

- `samples/《前赤壁赋》作者：苏轼.txt`、`device/preview_data/books/*.txt` 及 `docs/screenshots/` 中展示的正文均为中国古代公版文学作品（苏轼《前赤壁赋》、陶渊明《桃花源记》、范仲淹《岳阳楼记》、刘禹锡《陋室铭》、周敦颐《爱莲说》、佚名《木兰诗》、诸葛亮《出师表》），不包含受版权保护的现代小说。
- 本项目不提供书源，也不分发任何受版权保护的小说；用户导入的 TXT 由用户自行负责版权合规。

## 5. 商标与关联声明

“阿尔法蛋”“Alpha Egg”“科大讯飞”等名称和商标归其权利人所有。本项目是非官方的个人/社区项目，与科大讯飞股份有限公司及阿尔法蛋品牌没有任何关联、赞助或背书关系。
