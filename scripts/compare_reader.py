"""Compare this checkout with a trusted, local pre-change reader (Go 1.22+).

From the PR root, using the same Go version for both builds:
    git worktree add --detach ../reader-old 1e9f5b6
    python scripts/compare_reader.py ../reader-old
    git worktree remove ../reader-old

Only temporary copies of the reference preview data are used for rendering.
"""

import argparse
import shutil
import subprocess
import tempfile
from pathlib import Path

DEVICE = Path(__file__).resolve().parents[1] / "device"
DRIVER = DEVICE / "reader" / "testdata" / "layout.go"


def run(device: Path, samples: Path, work: Path) -> tuple[list[bytes], Path]:
    rows = subprocess.check_output(["go", "run", str(DRIVER)], cwd=device).splitlines()
    if len(rows) != 2000:
        raise SystemExit(f"{device}: expected 2000 layout results, got {len(rows)}")
    data, images = work / "data", work / "images"
    shutil.copytree(samples, data, ignore=shutil.ignore_patterns("*.pos"))
    subprocess.run(
        ["go", "run", "./cmd/preview", "-dir", str(data), "-out", str(images)],
        cwd=device, check=True,
    )
    return rows, images


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("reference", type=Path, help="root of the original checkout")
    old = parser.parse_args().reference.resolve() / "device"
    if not (old / "go.mod").is_file() or old == DEVICE:
        parser.error("pass a separate reference checkout containing device/go.mod")

    with tempfile.TemporaryDirectory() as tmp:
        samples = old / "preview_data"
        before, images = run(old, samples, Path(tmp) / "old")
        after, updated = run(DEVICE, samples, Path(tmp) / "new")
        for left, right in zip(before, after, strict=True):
            if left != right:
                raise SystemExit(f"Layout mismatch:\n{left.decode()}\n{right.decode()}")
        names = {p.name for p in images.glob("*.png")}
        if len(names) != 16 or names != {p.name for p in updated.glob("*.png")}:
            raise SystemExit("Expected the same 16 preview filenames in both builds")
        for name in sorted(names):
            if (images / name).read_bytes() != (updated / name).read_bytes():
                raise SystemExit(f"Preview mismatch: {name}")
        print("2000 identical layout results, 16 identical PNG files")


if __name__ == "__main__":
    main()
