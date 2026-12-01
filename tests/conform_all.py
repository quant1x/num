#!/usr/bin/env python3
"""跨语言对拍入口：五门语言读同一批 fixture，逐语言判是否通过。

用法：
    python tests/conform_all.py              # 全部跑一遍
    python tests/conform_all.py --only go    # 只跑一门（可重复 / 逗号分隔）
    python tests/conform_all.py --list       # 列出各语言的命令

每门语言的期望值都来自 `tests/fixtures/`（Python 生成），因此「各自与 Golden 对齐」
等价于「语言之间互相对齐」。缺少工具链的语言记为 SKIP，不算通过。
"""

from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PY = sys.executable


def suites():
    return {
        "python": {
            "tool": "python",
            "args": [PY, "-m", "unittest", "discover", "-s", "tests/python", "-p", "test_conform.py"],
        },
        "go": {
            "tool": "go",
            "args": ["go", "test", "./tests/fixtures/conform/", "-count=1"],
        },
        "cpp": {
            "tool": "ctest",
            "args": ["ctest", "--preset", "release-static", "-R", "fixtures_conform_cpp"],
        },
        "rust": {
            "tool": "cargo",
            "args": ["cargo", "test", "--test", "conform"],
        },
        "zig": {
            "tool": "zig",
            "args": ["zig", "test", "num_fixture_test.zig"],
        },
    }


def run(name, spec):
    if shutil.which(spec["tool"]) is None:
        return "SKIP", 0.0, f"missing toolchain: {spec['tool']}"
    started = time.monotonic()
    proc = subprocess.run(
        spec["args"],
        cwd=ROOT,
        check=False,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    elapsed = time.monotonic() - started
    if proc.returncode == 0:
        return "PASS", elapsed, ""
    detail = (proc.stdout + proc.stderr).strip().splitlines()
    return "FAIL", elapsed, detail[-1] if detail else f"退出码 {proc.returncode}"


def main():
    parser = argparse.ArgumentParser(description="跨语言 fixture 对拍")
    parser.add_argument("--only", action="append", default=[], help="只跑指定语言")
    parser.add_argument("--list", action="store_true", help="列出各语言的命令")
    args = parser.parse_args()

    table = suites()
    if args.list:
        for name, spec in table.items():
            print(f"{name:7s} {' '.join(spec['args'])}")
        return 0

    wanted = [item for chunk in args.only for item in chunk.split(",") if item]
    unknown = [name for name in wanted if name not in table]
    if unknown:
        print(f"unknown language: {', '.join(unknown)}", file=sys.stderr)
        return 2
    selected = wanted or list(table)

    results = []
    for name in selected:
        status, elapsed, detail = run(name, table[name])
        results.append((name, status, elapsed, detail))
        line = f"{name:7s} {status:4s} {elapsed:6.2f}s"
        print(line + (f"  {detail}" if detail else ""))

    failed = [name for name, status, _, _ in results if status == "FAIL"]
    skipped = [name for name, status, _, _ in results if status == "SKIP"]
    summary = f"{len(results)} suites: {len(results) - len(failed) - len(skipped)} passed, "
    summary += f"{len(failed)} failed, {len(skipped)} skipped"
    print(f"\n{summary}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
