#!/usr/bin/env python3
"""
Генератор входов для замеров Р2 (сортировка вставками).

    python3 gen_input.py N MODE OUTDIR [--group 8] [--seed 12345]
    python3 gen_input.py 40000 worst inworst

Создаёт OUTDIR/shuffled.bmp и OUTDIR/keys.txt, где N — число пикселей.
Устройство как у выданных файлов: ключ = номер группы из GROUP подряд идущих
пикселей исходной картинки, внутри группы порядок сохранён.

MODE — порядок групп в файле:
  random  группы перемешаны случайно (обычный вход, как в задании);
  worst   группы идут по убыванию ключа — ХУДШИЙ случай для вставками:
          каждый элемент проходит мимо всех предыдущих, кроме своей группы;
  best    группы уже по возрастанию — лучший случай, O(n).

Только стандартная библиотека. Сид фиксирован: повтор даёт те же файлы.
"""
import argparse
import os
import random
import struct


def factor(n):
    """w*h == n, w как можно ближе к sqrt(n)."""
    w = int(n ** 0.5)
    while n % w:
        w -= 1
    return n // w, w  # w >= h


def picture(w, h):
    """Исходная картинка: диагональный градиент + круг (чтобы было видно)."""
    cx, cy, r2 = w / 2, h / 2, (min(w, h) / 3) ** 2
    px = []
    for y in range(h):
        for x in range(w):
            if (x - cx) ** 2 + (y - cy) ** 2 < r2:
                px.append((40, 60, 230))
            else:
                px.append((255 * x // w, 255 * y // h, 128))
    return px


def write_bmp(path, w, h, px):
    row = (w * 3 + 3) // 4 * 4
    pad = b"\0" * (row - w * 3)
    body = bytearray()
    for y in range(h):
        for (b, g, r) in px[y * w:(y + 1) * w]:
            body += bytes((b, g, r))
        body += pad
    hdr = b"BM" + struct.pack("<IHHI", 54 + len(body), 0, 0, 54)
    hdr += struct.pack("<IiiHHIIiiII", 40, w, h, 1, 24, 0, len(body), 2835, 2835, 0, 0)
    with open(path, "wb") as f:
        f.write(hdr + body)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("n", type=int)
    ap.add_argument("mode", choices=["random", "worst", "best"])
    ap.add_argument("outdir")
    ap.add_argument("--group", type=int, default=8)
    ap.add_argument("--seed", type=int, default=12345)
    a = ap.parse_args()

    n = a.n - a.n % a.group  # n должно делиться на размер группы
    w, h = factor(n)
    orig = picture(w, h)  # orig[i] — пиксель с номером i; его ключ = i // group
    groups = n // a.group
    order = list(range(groups))
    if a.mode == "random":
        random.Random(a.seed).shuffle(order)
    elif a.mode == "worst":
        order.reverse()

    px, keys = [], []
    for g in order:
        for i in range(g * a.group, (g + 1) * a.group):
            px.append(orig[i])
            keys.append(g)

    os.makedirs(a.outdir, exist_ok=True)
    write_bmp(os.path.join(a.outdir, "shuffled.bmp"), w, h, px)
    with open(os.path.join(a.outdir, "keys.txt"), "w") as f:
        f.write(f"{n}\n" + "\n".join(map(str, keys)) + "\n")
    print(f"{a.mode}: n={n} ({w}x{h}) -> {a.outdir}")


if __name__ == "__main__":
    main()
