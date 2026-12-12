#!/usr/bin/env python3
"""
Видео/GIF анимации сортировки вставками для Р2 — БЕЗ запуска сортировки по шагам.
Кадр k соответствует моменту «после k·K сдвигов» ровно как в anim.go (animate): это состояние можно получить
сразу, не симулируя 10^10 сдвигов: после полной обработки i элементов массив = устойчиво отсортированный префикс
+ нетронутый хвост, а текущий вставляемый элемент уже проехал m сдвигов и стоит в «дырке» на позиции i-m.

    python3 make_video.py --bmp shuffled.bmp --keys keys.txt --out anim --frames 200 [--fps 20] [--gif-width 480]
    python3 make_video.py --bmp shuffled.bmp --keys keys.txt --out anim --frames 200 --fps 20 --gif-width 480
    python3 make_video.py --bmp shuffled.bmp --keys keys.txt --out anim --frames 200 --fps 60 --gif-width 480
Нужны: numpy, Pillow, ffmpeg (для mp4). Эталон подсчёта сдвигов — дерево Фенвика (как tools/shift_counts.py).
"""
import argparse, struct, subprocess, sys
import numpy as np
from PIL import Image

def load(bmp, keys):
    d = open(bmp, "rb").read()
    off = struct.unpack_from("<I", d, 10)[0]; w, h = struct.unpack_from("<ii", d, 18)
    ah = abs(h); row = (w * 3 + 3) // 4 * 4
    raw = np.frombuffer(d, dtype=np.uint8, count=row * ah, offset=off).reshape(ah, row)[:, : w * 3]
    px = raw.reshape(ah * w, 3).copy()                      # B,G,R в порядке хранения
    k = np.array(open(keys).read().split()[1:], dtype=np.int64)
    return px, k, w, ah, h < 0

def cum_inversions(k):
    """C[i] = число сдвигов после полной обработки первых i элементов (инверсии внутри префикса)."""
    vals = np.unique(k); rank = np.searchsorted(vals, k) + 1; m = len(vals)
    bit = [0] * (m + 1); C = [0] * (len(k) + 1); inv = 0
    for i, r in enumerate(rank.tolist()):
        s = 0; j = r
        while j > 0: s += bit[j]; j -= j & -j
        inv += i - s; C[i + 1] = inv
        j = r
        while j <= m: bit[j] += 1; j += j & -j
    return np.array(C, dtype=np.int64)

def frame_state(px, k, C, s):
    """массив пикселей в кадре после s сдвигов (как tmp в animate): префикс + пиксель в дырке + хвост"""
    n = len(k)
    i = int(np.searchsorted(C, s, side="right")) - 1        # C[i] <= s < C[i+1]
    if i >= n: i = n
    if i >= n:                                              # всё отсортировано
        return px[np.argsort(k, kind="stable")]
    m = s - int(C[i])
    sp = px[:i][np.argsort(k[:i], kind="stable")]
    return np.concatenate([sp[: i - m], px[i : i + 1], sp[i - m : i], px[i + 1 :]])

def to_rgb(state, w, h, topdown):
    a = state.reshape(h, w, 3)
    if not topdown: a = a[::-1]
    return np.ascontiguousarray(a[..., ::-1])               # BGR -> RGB

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--bmp", required=True); ap.add_argument("--keys", required=True)
    ap.add_argument("--out", default="anim"); ap.add_argument("--frames", type=int, default=200)
    ap.add_argument("--fps", type=int, default=20); ap.add_argument("--gif-width", type=int, default=480)
    ap.add_argument("--gif-step", type=int, default=2, help="брать каждый N-й кадр в GIF")
    a = ap.parse_args()
    px, k, w, h, topdown = load(a.bmp, a.keys)
    C = cum_inversions(k); total = int(C[-1]); K = max(1, (total + a.frames - 1) // a.frames)
    print(f"n={len(k)} ({w}x{h}), всего сдвигов {total}, K={K}", file=sys.stderr)
    shifts = [0] + [t * K for t in range(1, total // K + 1)] + [total]   # начальный, промежуточные, финальный
    try:
        ff = subprocess.Popen(["ffmpeg", "-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", f"{w}x{h}",
                               "-r", str(a.fps), "-i", "-", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "20", a.out + ".mp4"],
                              stdin=subprocess.PIPE)
    except FileNotFoundError:
        ff = None
        print("ffmpeg не найден — MP4 пропущен, будет только GIF (установка: winget install ffmpeg)", file=sys.stderr)
    gif = []; last = None
    for n_, s in enumerate(shifts):
        img = to_rgb(frame_state(px, k, C, s), w, h, topdown); last = img
        if ff: ff.stdin.write(img.tobytes())
        if n_ % a.gif_step == 0 or n_ == len(shifts) - 1:
            im = Image.fromarray(img)
            if a.gif_width and a.gif_width < w: im = im.resize((a.gif_width, round(h * a.gif_width / w)), Image.LANCZOS)
            gif.append(im.quantize(128, dither=Image.Dither.NONE))
    if ff:
        for _ in range(a.fps * 2): ff.stdin.write(last.tobytes())     # пауза 2 с на готовой картинке
        ff.stdin.close(); ff.wait()
    dur = [int(1000 / a.fps * a.gif_step)] * len(gif); dur[-1] = 2500
    gif[0].save(a.out + ".gif", save_all=True, append_images=gif[1:], duration=dur, loop=0, optimize=True, disposal=1)
    print(f"кадров: {len(shifts)}; готово: " + (a.out + ".mp4, " if ff else "") + a.out + ".gif", file=sys.stderr)

if __name__ == "__main__":
    main()
