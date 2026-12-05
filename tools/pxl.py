#!/usr/bin/env python3
"""EVERWOVEN pixel-art asset tool.

Sprites live in assets/*.pxl as hand-placed pixel grids. Each letter is a
palette *class* (skin, hair shade, cloth highlight...), not a colour: the game
recolours every class per character, the way handheld games swap palettes.

  python3 tools/pxl.py check  assets/chars.pxl
  python3 tools/pxl.py sheet  assets/chars.pxl out/chars_sheet.png [scale]
  python3 tools/pxl.py import in.png NAME            (PNG painted with the preview palette -> grid text)

Edit the .pxl in a text editor, or export a sheet, paint over it in Aseprite /
LibreSprite / Piskel with the preview palette, and import the frames back.
"""
import sys
from PIL import Image

# preview palette: one representative colour per class
PREVIEW = {
    '.': None,
    'k': (40, 28, 36),
    's': (246, 206, 164), 'S': (222, 168, 128), 'q': (255, 230, 200), 'r': (214, 110, 104),
    'h': (196, 104, 52), 'H': (150, 70, 36), 'j': (232, 156, 92), 'J': (110, 48, 28),
    'e': (44, 40, 64), 'w': (250, 250, 250), 'g': (255, 255, 255), 'i': (70, 110, 190),
    'c': (60, 110, 184), 'C': (42, 78, 140), 'x': (110, 160, 224), 'X': (30, 52, 96),
    'a': (232, 224, 204), 'A': (190, 180, 160),
    't': (122, 82, 50), 'T': (88, 56, 34), 'm': (232, 192, 80),
    'p': (90, 74, 58), 'P': (64, 52, 40),
    'b': (70, 48, 36), 'B': (46, 32, 24),
    'f': (110, 90, 70),
    '1': (46, 80, 48), '2': (68, 116, 58), '3': (98, 152, 62), '4': (146, 192, 88),
    'n': (60, 60, 64),
    'F': (90, 58, 36), 'G': (140, 196, 232), 'd': (58, 106, 154), 'I': (110, 110, 122), 'M': (168, 138, 48),
    'u': (200, 200, 200), 'U': (150, 150, 150),
    '5': (190, 104, 85), '6': (158, 70, 53), 'W': (212, 216, 220), 'u': (196, 204, 216), 'f': (240, 240, 232),
}


def parse(path):
    sprites = {}
    name = None
    rows = []
    for raw in open(path, encoding='utf-8'):
        line = raw.rstrip('\n')
        if line.startswith('#') or (not line.strip() and name is None):
            continue
        if line.startswith('@'):
            if name:
                sprites[name] = rows
            parts = line[1:].split()
            name, rows = parts[0], []
            continue
        if not line.strip():
            if name:
                sprites[name] = rows
                name, rows = None, []
            continue
        rows.append(line.strip())
    if name:
        sprites[name] = rows
    return sprites


def check(sprites):
    ok = True
    for n, rows in sprites.items():
        w = len(rows[0])
        for i, r in enumerate(rows):
            if len(r) != w:
                print(f'{n}: row {i} is {len(r)} wide, expected {w}: {r!r}')
                ok = False
            for ch in r:
                if ch not in PREVIEW:
                    print(f'{n}: row {i}: unknown class {ch!r}')
                    ok = False
    return ok


def render(rows, scale=1):
    w, h = len(rows[0]), len(rows)
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    for y, r in enumerate(rows):
        for x, ch in enumerate(r):
            c = PREVIEW.get(ch)
            if c:
                im.putpixel((x, y), c + (255,))
    if scale > 1:
        im = im.resize((w * scale, h * scale), Image.NEAREST)
    return im


def sheet(sprites, out, scale=6):
    names = list(sprites)
    cols = 6
    cw = max(len(r[0]) for r in sprites.values()) * scale + 12
    ch = max(len(r) for r in sprites.values()) * scale + 12
    W = cw * cols
    H = ch * ((len(names) + cols - 1) // cols)
    im = Image.new('RGBA', (W, H), (104, 170, 96, 255))
    for i, n in enumerate(names):
        tile = render(sprites[n], scale)
        im.alpha_composite(tile, ((i % cols) * cw + 6, (i // cols) * ch + 6))
    im.save(out)


def import_png(path, name):
    im = Image.open(path).convert('RGBA')
    inv = {v: k for k, v in PREVIEW.items() if v}
    print('@' + name)
    for y in range(im.height):
        row = ''
        for x in range(im.width):
            r, g, b, a = im.getpixel((x, y))
            row += '.' if a < 128 else inv.get((r, g, b), 'k')
        print(row)


if __name__ == '__main__':
    cmd = sys.argv[1]
    if cmd == 'check':
        sys.exit(0 if check(parse(sys.argv[2])) else 1)
    if cmd == 'sheet':
        sp = parse(sys.argv[2])
        if not check(sp):
            sys.exit(1)
        sheet(sp, sys.argv[3], int(sys.argv[4]) if len(sys.argv) > 4 else 6)
    if cmd == 'import':
        import_png(sys.argv[2], sys.argv[3])


def compose(sprites, head, body, scale=6):
    """Preview whole characters: head at (7,3) over body at (7,17) in 32x32."""
    frames = []
    for d in ('down', 'up', 'left'):
        for f in ('0', '1', '0', '2'):
            fr = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
            fr.alpha_composite(render(sprites[f'body_{body}_{d}_{f}']), (7, 17))
            fr.alpha_composite(render(sprites[f'head_{head}_{d}']), (7, 3))
            frames.append(fr)
    W = 34 * len(frames)
    im = Image.new('RGBA', (W, 34), (104, 170, 96, 255))
    for i, fr in enumerate(frames):
        im.alpha_composite(fr, (i * 34 + 1, 1))
    return im.resize((W * scale, 34 * scale), Image.NEAREST)


if __name__ == '__main__' and sys.argv[1] == 'compose':
    sp = parse(sys.argv[2])
    rows = []
    for pair in sys.argv[4:]:
        h, b = pair.split('+')
        rows.append(compose(sp, h, b, 4))
    im = Image.new('RGBA', (rows[0].width, sum(r.height for r in rows)))
    y = 0
    for r in rows:
        im.alpha_composite(r, (0, y))
        y += r.height
    im.save(sys.argv[3])
