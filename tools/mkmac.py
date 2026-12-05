#!/usr/bin/env python3
# Packs the two Mac builds into Gamblr.app (universal binary) and zips it.
#   python3 tools/mkmac.py <version>
import io, struct, sys, zipfile
from PIL import Image

ver = sys.argv[1]
ALIGN = 14

def fat(parts):
    # parts: [(cputype, cpusubtype, bytes)]
    out = bytearray(struct.pack(">II", 0xCAFEBABE, len(parts)))
    off = 1 << ALIGN
    heads, blobs = b"", []
    for cpu, sub, data in parts:
        heads += struct.pack(">IIIII", cpu, sub, off, len(data), ALIGN)
        blobs.append((off, data))
        off = (off + len(data) + (1 << ALIGN) - 1) >> ALIGN << ALIGN
    out += heads
    for o, data in blobs:
        out += b"\0" * (o - len(out))
        out += data
    return bytes(out)

def icns():
    body = b""
    src = Image.open("assets/icon512.png").convert("RGBA")
    for tag, size in ((b"ic07", 128), (b"ic08", 256), (b"ic09", 512)):
        buf = io.BytesIO()
        src.resize((size, size), Image.LANCZOS).save(buf, "PNG")
        body += tag + struct.pack(">I", len(buf.getvalue()) + 8) + buf.getvalue()
    return b"icns" + struct.pack(">I", len(body) + 8) + body

plist = f"""<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Gamblr</string>
<key>CFBundleDisplayName</key><string>Gamblr</string>
<key>CFBundleIdentifier</key><string>com.binjin.gamblr</string>
<key>CFBundleExecutable</key><string>gamblr</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>{ver}</string>
<key>CFBundleVersion</key><string>{ver}</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
"""

uni = fat([(0x01000007, 3, open("gamblr-mac-intel", "rb").read()),
           (0x0100000C, 0, open("gamblr-mac-arm64", "rb").read())])

with zipfile.ZipFile("Gamblr-mac.zip", "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
    def add(name, data, mode):
        zi = zipfile.ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0))
        zi.external_attr = (0o100000 | mode) << 16
        zi.compress_type = zipfile.ZIP_DEFLATED
        zi.create_system = 3
        z.writestr(zi, data)
    add("Gamblr.app/Contents/Info.plist", plist, 0o644)
    add("Gamblr.app/Contents/PkgInfo", "APPL????", 0o644)
    add("Gamblr.app/Contents/Resources/icon.icns", icns(), 0o644)
    add("Gamblr.app/Contents/MacOS/gamblr", uni, 0o755)
print("Gamblr-mac.zip", len(uni) >> 20, "MB binary")
