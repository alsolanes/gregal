"""Pack the rendered «Gregal at work» frames (logo_work.py):

    python tools/characters/logo_work_pack.py output/logo-work [size]

writes the looping animated WebP to internal/web/app/brand/gregal-working.webp
(web and desktop) and android/app/src/main/res/raw/gregal_working.webp.
"""
import glob
import os
import shutil
import sys

from PIL import Image

src = sys.argv[1] if len(sys.argv) > 1 else "output/logo-work"
size = int(sys.argv[2]) if len(sys.argv) > 2 else 96
root = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")
frames = [Image.open(f).convert("RGBA") for f in sorted(glob.glob(os.path.join(src, "*.png")))]
if not frames:
    sys.exit("no frames in " + src)
# Trim the empty margin all frames share, then square it again around the centre.
box = None
for f in frames:
    b = f.getbbox()
    box = b if box is None else (min(box[0], b[0]), min(box[1], b[1]), max(box[2], b[2]), max(box[3], b[3]))
cx, cy = (box[0] + box[2]) / 2, (box[1] + box[3]) / 2
half = max(box[2] - box[0], box[3] - box[1]) / 2 + 2
crop = (int(cx - half), int(cy - half), int(cx + half), int(cy + half))
frames = [f.crop(crop).resize((size, size), Image.LANCZOS) for f in frames]
web = os.path.join(root, "internal", "web", "app", "brand", "gregal-working.webp")
os.makedirs(os.path.dirname(web), exist_ok=True)
frames[0].save(web, save_all=True, append_images=frames[1:], duration=42, loop=0, quality=80, method=6, lossless=False)
raw = os.path.join(root, "android", "app", "src", "main", "res", "raw", "gregal_working.webp")
shutil.copyfile(web, raw)
print(web, os.path.getsize(web) // 1024, "KB,", len(frames), "frames at", size, "px")
