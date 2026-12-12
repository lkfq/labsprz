#!/usr/bin/env python3
"""
Сравнение соседей при разных расстояниях и весах (повышенный уровень Р3).

    python3 compare.py вход.txt                 # все настройки, все запросы
    python3 compare.py вход.txt --only-diff     # только запросы, где метки разошлись
    python3 compare.py вход.txt --texts         # печатать тексты соседей
    python3 compare.py вход.txt --exe solution.exe --method heap
    python3 compare.py my.in --texts --only-diff 

Запускает solution с настройками из CONFIGS и для каждого запроса печатает метку
и k ближайших соседей («строка:расстояние», при --texts — ещё метку и текст).
Запросы, где настройки дали разные метки, помечены «<< РАЗНОГЛАСИЕ»: именно
в них ищется письмо, которое базовое расстояние классифицирует неверно, а другое —
верно (нужна ваша ручная разметка запроса).
"""
import argparse
import os
import subprocess
import sys
import tempfile

CONFIGS = [
    ("base", []),
    ("jaccard", ["--distance", "jaccard"]),
    ("cosine", ["--distance", "cosine"]),
    ("cosine+tfidf", ["--distance", "cosine", "--tfidf"]),
    ("cosine+tfidf+стоп", ["--distance", "cosine", "--tfidf", "--stop", "--stop-df", "0.3"]),
    ("base+стоп", ["--stop", "--stop-df", "0.3"]),
]


def read_input(path):
    """Возвращает (train: {номер строки: (метка, текст)}, queries: [текст])."""
    train, queries, state = {}, [], "head"
    with open(path, "rb") as f:
        raw = f.read().decode("utf-8", errors="replace").split("\n")
    for n, line in enumerate(raw, 1):
        s = line.strip(" \t\r")
        if not s:
            continue
        if state == "head":
            state = "k" if s.startswith("K") else "bad"
        elif state == "k":
            state = "train" if s == "TRAIN" else "bad"
        elif state == "train":
            if s == "QUERY":
                state = "query"
            elif "||" in s:
                label, text = s.split("||", 1)
                train[n] = (label.strip(), text.strip())
        elif state == "query":
            queries.append(s)
    return train, queries


def run(exe, method, path, extra):
    with tempfile.TemporaryDirectory() as d:
        out = os.path.join(d, "out.txt")
        subprocess.run([exe, "--method", method, *extra, path, out], check=True, capture_output=True)
        res = {}
        with open(out, encoding="utf-8") as f:
            for line in f:
                p = line.split()
                if p and p[0] == "Q":
                    res[int(p[1])] = (p[2], p[3:])
        return res


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    ap = argparse.ArgumentParser()
    ap.add_argument("input")
    ap.add_argument("--exe", default=os.path.join(os.path.dirname(os.path.abspath(__file__)), "solution.exe"))
    ap.add_argument("--method", default="heap", choices=["sort", "heap", "select"])
    ap.add_argument("--only-diff", action="store_true")
    ap.add_argument("--texts", action="store_true")
    a = ap.parse_args()

    train, queries = read_input(a.input)
    results = {name: run(a.exe, a.method, a.input, extra) for name, extra in CONFIGS}
    diff_count = 0
    for qi, text in enumerate(queries, 1):
        labels = {name: results[name].get(qi, ("-", []))[0] for name, _ in CONFIGS}
        differ = len(set(labels.values())) > 1
        diff_count += differ
        if a.only_diff and not differ:
            continue
        print(f"\nЗапрос {qi}: {text[:100]}" + ("   << РАЗНОГЛАСИЕ" if differ else ""))
        for name, _ in CONFIGS:
            label, neigh = results[name].get(qi, ("-", []))
            print(f"  {name:20} {label:8} " + " ".join(neigh))
            if a.texts:
                for nb in neigh:
                    ln = int(nb.split(":")[0])
                    lab, tx = train.get(ln, ("?", ""))
                    print(f"      {nb:>14} [{lab}] {tx[:90]}")
    print(f"\nзапросов {len(queries)}, с разногласием меток: {diff_count}")


if __name__ == "__main__":
    main()
