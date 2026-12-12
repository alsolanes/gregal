import struct
from pathlib import Path

for name in ["scene.py", "lamp.blend", "lamp.glb", "preview.png"]:
    assert Path(name).stat().st_size > 200, name
assert Path("lamp.glb").read_bytes()[:4] == b"glTF"
assert struct.unpack(">II", Path("preview.png").read_bytes()[16:24]) == (640, 480)
print("OK")
