#!/usr/bin/env python3
# Builds assets/gamblr.ico and rsrc_windows_amd64.syso (exe icon) from assets/icon512.png.
import struct, io, sys
from PIL import Image

src = Image.open("assets/icon512.png").convert("RGBA")
sizes = [16, 24, 32, 48, 64, 256]
blobs = []
for n in sizes:
    im = src.resize((n, n), Image.LANCZOS)
    if n == 256:
        b = io.BytesIO(); im.save(b, "PNG"); blobs.append(b.getvalue()); continue
    hdr = struct.pack("<IiiHHIIiiII", 40, n, n * 2, 1, 32, 0, 0, 0, 0, 0, 0)
    px = b"".join(bytes((b_, g, r, a)) for y in range(n - 1, -1, -1) for (r, g, b_, a) in [im.getpixel((x, y)) for x in range(n)])
    mask = bytes(((n + 31) // 32 * 4) * n)
    blobs.append(hdr + px + mask)

# .ico
ico = struct.pack("<HHH", 0, 1, len(sizes)); off = 6 + 16 * len(sizes)
for n, b in zip(sizes, blobs):
    ico += struct.pack("<BBBBHHII", n & 255, n & 255, 0, 0, 1, 32, len(b), off); off += len(b)
open("assets/gamblr.ico", "wb").write(ico + b"".join(blobs))

# group icon resource
grp = struct.pack("<HHH", 0, 1, len(sizes))
for i, (n, b) in enumerate(zip(sizes, blobs)):
    grp += struct.pack("<BBBBHHIH", n & 255, n & 255, 0, 0, 1, 32, len(b), i + 1)
datas = blobs + [grp]
n = len(sizes)

def d(named, ids): return struct.pack("<IIHHHH", 0, 0, 0, 0, named, ids)
SUB = 0x80000000
o_root = 0
o_icon = 32
o_icon_lang = o_icon + 16 + n * 8
o_grp = o_icon_lang + n * 24
o_grp_lang = o_grp + 24
o_entries = o_grp_lang + 24
o_data = o_entries + (n + 1) * 16
offs = []; p = o_data
for b in datas:
    offs.append(p); p += (len(b) + 7) & ~7
sec = d(0, 2) + struct.pack("<II", 3, SUB | o_icon) + struct.pack("<II", 14, SUB | o_grp)
sec += d(0, n) + b"".join(struct.pack("<II", i + 1, SUB | (o_icon_lang + i * 24)) for i in range(n))
for i in range(n):
    sec += d(0, 1) + struct.pack("<II", 0x409, o_entries + i * 16)
sec += d(0, 1) + struct.pack("<II", 1, SUB | o_grp_lang)
sec += d(0, 1) + struct.pack("<II", 0x409, o_entries + n * 16)
relocs = b""
for i, b in enumerate(datas):
    relocs += struct.pack("<IIH", o_entries + i * 16, 0, 3)
    sec += struct.pack("<IIII", offs[i], len(b), 0, 0)
for b in datas:
    sec += b + bytes(-len(b) % 8)
assert len(sec) == p
raw = 20 + 40
rel = raw + len(sec)
sym = rel + len(relocs)
out = struct.pack("<HHIIIHH", 0x8664, 1, 0, sym, 1, 0, 0)
out += b".rsrc\0\0\0" + struct.pack("<IIIIIIHHI", 0, 0, len(sec), raw, rel, 0, len(datas), 0, 0x40000040)
out += sec + relocs
out += b".rsrc\0\0\0" + struct.pack("<IhHBB", 0, 1, 0, 3, 0) + struct.pack("<I", 4)
open("rsrc_windows_amd64.syso", "wb").write(out)
print("ok", len(out))
