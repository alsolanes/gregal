"""Independent Blender round trip. Run with auto-execution disabled."""

import os

import bpy


def model():
    meshes = [
        o
        for o in bpy.context.scene.objects
        if o.type == "MESH" and len(o.data.polygons)
    ]
    assert len(meshes) >= 3
    assert len({m.name for o in meshes for m in o.data.materials if m}) >= 3


bpy.ops.wm.open_mainfile(
    filepath=os.path.abspath("lamp.blend"), load_ui=False, use_scripts=False
)
model()
assert bpy.context.scene.camera
assert any(o.type == "LIGHT" for o in bpy.context.scene.objects)
image = bpy.data.images.load(os.path.abspath("preview.png"))
values = list(image.pixels)[::164]
assert max(values) - min(values) > 0.12
bpy.ops.wm.read_factory_settings(use_empty=True)
bpy.ops.import_scene.gltf(filepath=os.path.abspath("lamp.glb"))
model()
print("OK")
