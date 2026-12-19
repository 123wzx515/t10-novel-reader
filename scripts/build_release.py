#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Assemble a clean release zip from this repository.

Usage (from the repository root):
    python scripts/build_release.py

Requires Go (for the ARM reader) and Python 3.10+. Windows only for the
packaged ADB / .bat launchers. Output:
    release/<bundle>_v<package version>.zip
"""
from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BUNDLE = "词典笔小说阅读器"


def read_versions() -> tuple[str, str]:
    readme = (ROOT / "README.md").read_text(encoding="utf-8")
    m = re.search(r"(?:发布包版本|当前版本)：\*\*([^*]+)\*\*", readme)
    if not m:
        raise SystemExit("README.md 里找不到“当前版本”")
    version = m.group(1).strip()
    core_text = (ROOT / "pc" / "core.py").read_text(encoding="utf-8")
    m2 = re.search(r'READER_VERSION\s*=\s*"([^"]+)"', core_text)
    if not m2:
        raise SystemExit("pc/core.py 里找不到 READER_VERSION")
    return version, m2.group(1).strip()


def build_reader() -> Path:
    go = shutil.which("go")
    if not go:
        raise SystemExit("找不到 go 命令，请先安装 Go 1.22+ 并加入 PATH")
    out = ROOT / "device" / "build" / "reader"
    out.parent.mkdir(parents=True, exist_ok=True)
    env = os.environ.copy()
    env.update({"GOOS": "linux", "GOARCH": "arm", "GOARM": "7", "CGO_ENABLED": "0"})
    print("正在交叉编译 ARM 阅读器…")
    subprocess.run(
        [go, "build", "-trimpath", "-ldflags", "-s -w", "-o", str(out), "./cmd/reader"],
        cwd=ROOT / "device",
        env=env,
        check=True,
    )
    print(f"  {out} ({out.stat().st_size:,} bytes)")
    return out


def copy_file(src: Path, dst: Path) -> None:
    dst.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(src, dst)


def main() -> int:
    version, reader_version = read_versions()
    reader = build_reader()

    stage_root = ROOT / "dist"
    stage = stage_root / BUNDLE
    if stage.exists():
        shutil.rmtree(stage)
    stage.mkdir(parents=True)

    # Top-level docs and launchers.
    for name in ("README.md", "LICENSE", "THIRD_PARTY_NOTICES.md",
                 "启动传书工具.bat", "停止阅读器并恢复原系统.bat"):
        copy_file(ROOT / name, stage / name)
    shutil.copytree(ROOT / "samples", stage / "samples")

    # PC tool.
    pc_stage = stage / "pc"
    pc_stage.mkdir()
    for name in ("core.py", "reader_gui.py"):
        copy_file(ROOT / "pc" / name, pc_stage / name)
    shutil.copytree(ROOT / "pc" / "data.example", pc_stage / "data")
    shutil.copytree(ROOT / "pc" / "adb", pc_stage / "adb")
    shutil.copytree(
        ROOT / "pc" / "runtime",
        pc_stage / "runtime",
        ignore=shutil.ignore_patterns("reader", "__pycache__", "*.pyc"),
    )
    copy_file(reader, pc_stage / "runtime" / "reader")

    release_dir = ROOT / "release"
    release_dir.mkdir(exist_ok=True)
    zip_path = release_dir / f"t10-novel-reader_v{version}.zip"
    if zip_path.exists():
        zip_path.unlink()
    with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as zf:
        for path in sorted(stage_root.rglob("*")):
            if path.is_file():
                zf.write(path, path.relative_to(stage_root))

    with zipfile.ZipFile(zip_path) as zf:
        names = zf.namelist()
    print(f"打包完成：{zip_path} ({zip_path.stat().st_size:,} bytes)")
    print(f"  发布包版本 {version}，阅读器 {reader_version}，{len(names)} 个文件")
    for required in ("pc/runtime/reader", "pc/runtime/boot_hook.sh", "pc/data/library.json"):
        if f"{BUNDLE}/{required}" not in names:
            raise SystemExit(f"发布包缺少 {required}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
