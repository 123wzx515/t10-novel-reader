## 改了什么

<!-- 简短说明这个 PR 的目的和主要改动。 -->

## 关联 Issue

<!-- 例如：Closes #12 / Related to #7 -->

## 验证情况

- [ ] `cd device && go test ./reader` 通过
- [ ] `cd device && go vet ./reader` 通过（如改了 Go）
- [ ] 交叉编译 `cmd/reader` 通过（如改了设备端代码）
- [ ] `python -m py_compile pc/core.py pc/reader_gui.py scripts/build_release.py` 通过（如改了 Python）
- [ ] 改了 UI：已用公版示例书生成预览图/截图，并贴在下面
- [ ] 改了触摸 / 书架 / 独立入口：已在 T10 上实测（固件：`______`）；未实测的部分已在下面说明

验证结果或截图（请使用公版示例文本，不要包含个人书籍正文、设备序列号或原厂二进制）：

<!-- 在这里粘贴命令输出、预览图或说明。 -->

## 自查清单

- [ ] 没有提交受版权保护的小说正文、设备序列号、本机绝对路径或原厂固件/二进制
- [ ] 没有提交构建产物（`device/build/`、`pc/runtime/reader`、`dist/`、`release/` 等）
- [ ] 新增/修改的逻辑有对应单元测试，或说明了无需测试的原因
- [ ] 如涉及版本号/发布流程，已同步更新 `README.md` 与 `pc/core.py` 的 `READER_VERSION`
- [ ] 我同意该贡献以本项目的 MIT License 授权（无需 CLA）
