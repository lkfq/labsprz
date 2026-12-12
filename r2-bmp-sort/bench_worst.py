#!/usr/bin/env python3
"""
Замер худшего случая сортировки вставками по протоколу курса:
прогрев 3, повторов 7, медиана и разброс, размеры растут удвоением.

    python3 bench_worst.py                     # размеры 10000..320000
    python3 bench_worst.py --sizes 10000 20000 40000 80000 160000 320000
    python3 bench_worst.py --exe ./restore.exe --reps 7
    python bench_worst.py --sizes 5000 10000 20000 40000 80000 160000
    python bench_worst.py --best

Печатает таблицу «обычный вход против худшего» и t(n)/n^2 для проверки
гипотезы O(n^2). Входы создаёт gen_input.py (сид фиксирован).
Замеры берутся из самой программы (--bench), то есть только сортировка,
без чтения и записи файлов.
"""
import argparse
import os
import re
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))


def measure(exe, d, reps, warmup):
    out = subprocess.run(
        [exe, "--bmp", os.path.join(d, "shuffled.bmp"), "--keys", os.path.join(d, "keys.txt"),
         "--out", os.path.join(d, "restored.bmp"), "--bench", str(reps), "--warmup", str(warmup)],
        capture_output=True, text=True, encoding="utf-8", errors="replace", check=True).stdout
    med = float(re.search(r"медиана из \d+\): ([\d.]+) мс", out).group(1))
    lo, hi = map(float, re.search(r"мин ([\d.]+) мс, макс ([\d.]+) мс", out).groups())
    if "отсортировано: true" not in out:
        sys.exit("результат не отсортирован!")
    return med, lo, hi


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", default=os.path.join(HERE, "restore.exe"))
    ap.add_argument("--sizes", type=int, nargs="+",
                    default=[10000, 20000, 40000, 80000, 160000, 320000])
    ap.add_argument("--reps", type=int, default=7)
    ap.add_argument("--warmup", type=int, default=3)
    ap.add_argument("--best", action="store_true", help="добавить лучший случай (отсортированный вход)")
    a = ap.parse_args()

    modes = ["random", "worst"] + (["best"] if a.best else [])
    rows = {m: [] for m in modes}
    with tempfile.TemporaryDirectory() as tmp:
        for n in a.sizes:
            for m in modes:
                d = os.path.join(tmp, f"{m}_{n}")
                subprocess.run([sys.executable, os.path.join(HERE, "gen_input.py"),
                                str(n), m, d], check=True, capture_output=True)
                rows[m].append((n, *measure(a.exe, d, a.reps, a.warmup)))
                print(f"  готово: {m} n={n}", file=sys.stderr, flush=True)

    print(f"\nпрогрев {a.warmup}, повторов {a.reps}, медиана [мин..макс], мс\n")
    print(f"{'n':>8} | {'обычный':>26} | {'худший':>26} | {'отнош.':>6} | {'t/n² обыч., нс':>14} | {'t/n² худш., нс':>14}")
    for i, n in enumerate(a.sizes):
        r, w = rows["random"][i], rows["worst"][i]
        print(f"{r[0]:>8} | {r[1]:>10.2f} [{r[2]:>.2f}..{r[3]:>.2f}]".ljust(39)
              + f" | {w[1]:>10.2f} [{w[2]:>.2f}..{w[3]:>.2f}]".ljust(29)
              + f" | {w[1] / r[1]:>6.2f} | {r[1] * 1e6 / r[0] ** 2:>14.4f} | {w[1] * 1e6 / w[0] ** 2:>14.4f}")
    if a.best:
        print("\nлучший случай (уже отсортирован):")
        for n, med, lo, hi in rows["best"]:
            print(f"{n:>8} | {med:>10.3f} [{lo:.3f}..{hi:.3f}] | t/n = {med * 1e6 / n:.3f} нс")


if __name__ == "__main__":
    main()
