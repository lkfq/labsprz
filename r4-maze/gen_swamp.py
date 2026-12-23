#!/usr/bin/env python3
"""
Добавляет болото к лабиринту: часть проходов (код 2) заменяется на 3.
Для режима --dijkstra (стоимость входа в болото задаётся флагом --swamp-cost).

    python3 gen_swamp.py вход.txt выход.txt [--p 0.3] [--seed 1]
"""
import argparse
import random


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("src")
    ap.add_argument("dst")
    ap.add_argument("--p", type=float, default=0.3, help="доля проходов, ставших болотом")
    ap.add_argument("--seed", type=int, default=1)
    a = ap.parse_args()
    rng = random.Random(a.seed)
    out = []
    with open(a.src, encoding="utf-8") as f:
        for line in f:
            t = line.split()
            if t and t[0] != "ORDER":
                t = ["3" if x == "2" and rng.random() < a.p else x for x in t]
                line = " ".join(t) + "\n"
            out.append(line)
    with open(a.dst, "w", encoding="utf-8") as f:
        f.writelines(out)


if __name__ == "__main__":
    main()
