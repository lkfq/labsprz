#!/usr/bin/env python3
"""
Замеры Р4: прогоняет все лабиринты из bench/ через solution --bench 7
(прогрев 3, медиана, разброс; время обходов отдельно от чтения файла),
печатает таблицу, пишет bench_results.csv и, если есть matplotlib, bench_plot.png
(время от числа клеток V, оси логарифмические, пунктир — линейный рост O(V)).

    python3 bench_run.py                  # из каталога r4-maze
    python3 bench_run.py --exe solution.exe --reps 7 --dijkstra
"""
import argparse
import csv
import glob
import os
import re
import subprocess

HERE = os.path.dirname(os.path.abspath(__file__))


def run(exe, path, reps, warmup, dij):
    cmd = [exe, "--bench", str(reps), "--warmup", str(warmup)] + (["--dijkstra"] if dij else []) + [path, os.devnull]
    out = subprocess.run(cmd, capture_output=True, text=True, encoding="utf-8", check=True).stdout
    row = {}
    m = re.search(r"V = (\d+), рёбер E = (\d+)", out)
    row["V"], row["E"] = int(m.group(1)), int(m.group(2))
    for name, key in (("DFS (явный стек)", "dfs_iter"), ("DFS (рекурсия)", "dfs_rec"), ("BFS", "bfs"), ("Дейкстра", "dijkstra")):
        m = re.search(re.escape(name) + r"\s+медиана ([\d.]+) мс \[мин ([\d.]+), макс ([\d.]+)\], просмотрено (\d+)", out)
        if m:
            row[key], row[key + "_min"], row[key + "_max"], row[key + "_viewed"] = float(m[1]), float(m[2]), float(m[3]), int(m[4])
    return row


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", default=os.path.join(HERE, "solution.exe"))
    ap.add_argument("--dir", default=os.path.join(HERE, "bench"))
    ap.add_argument("--reps", type=int, default=7)
    ap.add_argument("--warmup", type=int, default=3)
    ap.add_argument("--dijkstra", action="store_true", help="добавить Дейкстру (во входе не должно быть болота — код 3 допустим)")
    a = ap.parse_args()

    files = sorted(glob.glob(os.path.join(a.dir, "maze_*.txt")), key=lambda p: int(re.search(r"(\d+)", os.path.basename(p)).group(1)))
    rows = []
    print(f"{'файл':14} {'V':>8} {'E':>8} {'DFS итер., мс':>14} {'DFS рек., мс':>13} {'BFS, мс':>9}" + (f" {'Дейкстра, мс':>13}" if a.dijkstra else ""))
    for p in files:
        r = run(a.exe, p, a.reps, a.warmup, a.dijkstra)
        r["file"] = os.path.basename(p)
        rows.append(r)
        print(f"{r['file']:14} {r['V']:>8} {r['E']:>8} {r['dfs_iter']:>14.3f} {r['dfs_rec']:>13.3f} {r['bfs']:>9.3f}"
              + (f" {r['dijkstra']:>13.3f}" if a.dijkstra else ""))
    with open(os.path.join(HERE, "bench_results.csv"), "w", newline="", encoding="utf-8") as f:
        wr = csv.DictWriter(f, fieldnames=sorted({k for r in rows for k in r}))
        wr.writeheader()
        wr.writerows(rows)
    try:
        import matplotlib
        matplotlib.use("Agg")
        import matplotlib.pyplot as plt
    except ImportError:
        print("matplotlib не установлен: график не построен, данные в bench_results.csv")
        return
    fig, ax = plt.subplots(figsize=(8, 5))
    vs = [r["V"] for r in rows]
    for key, label in (("dfs_iter", "DFS (стек)"), ("dfs_rec", "DFS (рекурсия)"), ("bfs", "BFS"), ("dijkstra", "Дейкстра")):
        if key in rows[0]:
            ax.errorbar(vs, [r[key] for r in rows], yerr=[[r[key] - r[key + "_min"] for r in rows], [r[key + "_max"] - r[key] for r in rows]],
                        marker="o", capsize=3, label=label)
    ref = rows[-1]["bfs"]
    ax.plot(vs, [ref * v / vs[-1] for v in vs], "k--", lw=1, label="~ V (линейный рост)")
    ax.set_xscale("log")
    ax.set_yscale("log")
    ax.set_xlabel("число свободных клеток V")
    ax.set_ylabel("время обхода, мс (медиана, мин–макс)")
    ax.grid(True, which="both", alpha=.3)
    ax.legend()
    fig.tight_layout()
    fig.savefig(os.path.join(HERE, "bench_plot.png"), dpi=130)
    print("график: bench_plot.png")


if __name__ == "__main__":
    main()
