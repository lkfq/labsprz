#!/usr/bin/env python3
"""
Бенчмарк ДЗ1 по протоколу С2: 3 реализации × 3 нагрузки × размеры 10^3..10^5.

    python3 bench/bench.py                       # из каталога hw1-dict
    python3 bench/bench.py --reps 7 --warmup 3
    python3 bench/bench.py --sizes 1000 3000 10000 30000 100000 --out bench/results

Нагрузки:  A — случайные ключи (keygen.py random), Б — те же по возрастанию
(keygen.py sorted), В — подобранные коллизии (attack/gen_collisions.py).
Сид фиксирован (--seed, по умолчанию 1). Замер внутри программы bench (Go):
прогрев, повторы, медиана, мин-макс, межквартильный размах. Если один прогон
дольше --timeout, точка помечается как прерванная и на графике отмечается крестом.

Результаты: <out>/results.csv и (если установлен matplotlib) <out>/plot_3x3.png.
"""
import argparse
import csv
import json
import os
import subprocess
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, ROOT)
sys.path.insert(0, os.path.join(ROOT, "attack"))
import keygen  # noqa: E402
from gen_collisions import collisions  # noqa: E402

WORKLOADS = {"A": "случайные", "B": "отсортированные", "C": "коллизии"}
IMPLS = ["hash", "bst", "tree"]


def make_keys(workload, n, seed):
    if workload == "A":
        return keygen.keys(n, seed)
    if workload == "B":
        return sorted(keygen.keys(n, seed), key=lambda s: s.encode())
    return list(collisions(n))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--sizes", type=int, nargs="+", default=[1000, 3000, 10000, 30000, 100000])
    ap.add_argument("--reps", type=int, default=7)
    ap.add_argument("--warmup", type=int, default=3)
    ap.add_argument("--seed", type=int, default=1)
    ap.add_argument("--timeout", type=float, default=10.0)
    ap.add_argument("--out", default=os.path.join(ROOT, "bench", "results"))
    a = ap.parse_args()

    os.makedirs(a.out, exist_ok=True)
    exe = os.path.join(a.out, "bench.exe" if os.name == "nt" else "bench")
    subprocess.run(["go", "build", "-o", exe, "./bench"], cwd=ROOT, check=True)

    rows = []
    dead = set()  # (impl, workload): после прерывания большие размеры не гоняем
    with tempfile.TemporaryDirectory() as tmp:
        for w in WORKLOADS:
            for n in a.sizes:
                path = os.path.join(tmp, f"{w}_{n}.txt")
                with open(path, "w") as f:
                    f.write("\n".join(make_keys(w, n, a.seed)) + "\n")
                for impl in IMPLS:
                    if (impl, w) in dead:
                        rows.append(dict(workload=w, impl=impl, n=n, status="skipped"))
                        continue
                    cmd = [exe, "-impl", impl, "-keys", path,
                           "-warmup", str(a.warmup), "-reps", str(a.reps), "-timeout", f"{a.timeout}s"]
                    out = subprocess.run(cmd, capture_output=True, text=True, encoding="utf-8").stdout
                    r = json.loads(out)
                    r["workload"] = w
                    rows.append(r)
                    if r["status"] == "timeout":
                        dead.add((impl, w))
                    print(f"{w} {impl:5} n={n:>7}  {r['status']}  "
                          + (f"{r['median_ms']:.3f} мс [{r['min_ms']:.3f}..{r['max_ms']:.3f}]"
                             if r["status"] == "ok" else r.get("note", "")), flush=True)

    fields = ["workload", "impl", "n", "status", "median_ms", "min_ms", "max_ms", "q1_ms", "q3_ms", "height", "checksum", "note"]
    with open(os.path.join(a.out, "results.csv"), "w", newline="", encoding="utf-8") as f:
        wr = csv.DictWriter(f, fieldnames=fields, extrasaction="ignore")
        wr.writeheader()
        wr.writerows(rows)

    try:
        import matplotlib
        matplotlib.use("Agg")
        import matplotlib.pyplot as plt
    except ImportError:
        print("matplotlib не установлен — графики не построены, данные в results.csv")
        return
    fig, axes = plt.subplots(3, 3, figsize=(15, 12))
    names = {"hash": "хеш-таблица (цепочки)", "bst": "BST", "tree": "АВЛ"}
    for ri, impl in enumerate(IMPLS):
        for ci, w in enumerate(WORKLOADS):
            ax = axes[ri][ci]
            pts = [r for r in rows if r["impl"] == impl and r["workload"] == w and r["status"] == "ok"]
            ax.errorbar([r["n"] for r in pts], [r["median_ms"] for r in pts],
                        yerr=[[r["median_ms"] - r["q1_ms"] for r in pts], [r["q3_ms"] - r["median_ms"] for r in pts]],
                        marker="o", capsize=3)
            for r in rows:
                if r["impl"] == impl and r["workload"] == w and r["status"] == "timeout":
                    ax.axvline(r["n"], color="red", ls="--")
                    ax.annotate(f"прервано: > {a.timeout:g} с", (r["n"], ax.get_ylim()[1] * 0.5), color="red", rotation=90, va="center")
            ax.set_xscale("log"); ax.set_yscale("log")
            ax.set_title(f"{names[impl]}, {WORKLOADS[w]}")
            ax.set_xlabel("n, ключей"); ax.set_ylabel("вставка + поиск, мс")
            ax.grid(True, which="both", alpha=.3)
    fig.suptitle(f"ДЗ1: время цикла «вставка n ключей + поиск n ключей» (медиана, IQR; прогрев {a.warmup}, повторов {a.reps})")
    fig.tight_layout()
    fig.savefig(os.path.join(a.out, "plot_3x3.png"), dpi=120)
    print("график:", os.path.join(a.out, "plot_3x3.png"))


if __name__ == "__main__":
    main()
