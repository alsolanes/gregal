"""The Gregal mark at work: the felt mark flies in place on a gust, with puffs
of wind rushing past, a flap of its swoosh and a blink. A 2 s loop shown next
to «Treballant» while the Code mode works (web, desktop and Android).

    blender -b -P tools/characters/logo_work.py -- --out output/logo-work [--size 192] [--samples 24] [--frames 1-48]

Transparent PNG frames; tools/characters/logo_work_pack.py packs them into the
animated WebP the apps play (internal/web/app/brand/gregal-working.webp and
android res/raw/gregal_working.webp).
"""
import math
import os
import sys

import bpy

HERE = os.path.dirname(os.path.abspath(__file__))
os.environ["INTRO_LIBRARY"] = "1"
intro = {"__file__": os.path.join(HERE, "intro.py")}
exec(compile(open(os.path.join(HERE, "intro.py"), encoding="utf-8").read(), os.path.join(HERE, "intro.py"), "exec"), intro)
felt, key = intro["felt"], intro["key"]

ARGS = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []


def arg(name, default):
    return ARGS[ARGS.index(name) + 1] if name in ARGS else default


OUT = arg("--out", "output/logo-work")
SIZE = int(arg("--size", "192"))
SAMPLES = int(arg("--samples", "24"))
FPS, N = 24, 48
FIRST, LAST = (int(x) for x in arg("--frames", f"1-{N}").split("-"))


def puff(name, hex_):
    """A wisp of wind: a long soft felt bean, a touch of fur."""
    m = felt["felt"](name, hex_, sheen=0.6)
    b = felt["ball"](name, (0, 0, 0), (0.34, 0.06, 0.05), m, seg=32)
    felt["fuzz"](b, hex_, count=1800, length=0.02)
    return b


def build():
    sc = felt["reset"](1.0, 3.7)
    sc.cycles.samples = SAMPLES
    sc.render.resolution_x = sc.render.resolution_y = SIZE
    sc.render.fps = FPS
    sc.frame_start, sc.frame_end = 1, N
    sc.render.use_persistent_data = True
    logo, eyes = intro["mark"]()
    # One rig above the mark so squash and stretch happen in screen space.
    rig = felt["link"](bpy.data.objects.new("rig", None))
    logo.parent = rig
    s = 0.82
    logo.scale = tuple(v * s for v in logo.scale)
    rig.location = (0, 0, 1.0)
    # Three puffs rushing right to left at their own heights and speeds, behind and in front.
    puffs = [(puff("puff", "#9fb0ff"), 0.28, -0.45, 0.0, 1.0), (puff("puff", "#dfe5ff"), 1.42, 0.5, 0.45, 0.8),
             (puff("puff", "#8c9cf0"), 0.95, 0.6, 0.72, 1.0)]
    # ball() bakes the transform into the mesh, so each eye's origin is the
    # mark's centre: a blink (scale) would slide the eyes off the face. Put
    # each origin back in the middle of its eye first.
    for e in eyes:
        for o in bpy.context.selected_objects:
            o.select_set(False)
        bpy.context.view_layer.objects.active = e
        e.select_set(True)
        bpy.ops.object.origin_set(type="ORIGIN_GEOMETRY", center="BOUNDS")
    eye_base = [tuple(e.scale) for e in eyes]
    eye_loc = [tuple(e.location) for e in eyes]
    gap = abs(eye_loc[1][0] - eye_loc[0][0])  # the distance between the eyes, in the mark's own units
    for f in range(1, N + 1):
        t = (f - 1) / N  # 0..1, the loop
        w = 2 * math.pi * t
        # Hover on the gust: up and down once, a little roll, two flaps of the swoosh.
        flap = math.sin(2 * w)
        key(rig, f, loc=(0.04 * math.sin(w), 0, 0.95 + 0.12 * math.sin(w)),
            rot=(0, math.radians(8 * math.sin(w + 0.6)), 0),
            scale=(1 + 0.06 * flap, 1, 1 - 0.07 * flap))
        for b, z, y, phase, size in puffs:
            u = (t * 2 + phase) % 1.0  # twice per loop
            x = 1.9 - 3.8 * u
            grow = math.sin(math.pi * u) ** 0.6 * size
            key(b, f, loc=(x, y, z + 0.04 * math.sin(2 * math.pi * u * 2)), scale=(1.5 * grow, 1.9 * grow, 1.9 * grow))  # over the 0.34 x 0.06 bean
        # Eyes: a glance to the left (where the wind goes), then a blink.
        glance = 0.0
        if 0.15 < t < 0.45:
            glance = math.sin(math.pi * (t - 0.15) / 0.30)
        for e, base, loc in zip(eyes, eye_base, eye_loc):
            key(e, f, loc=(loc[0] - 0.09 * gap * glance, loc[1], loc[2]))
            blink = 0.12 if 0.70 <= t <= 0.74 else (0.5 if t in (0.6875, 0.75) else 1.0)
            key(e, f, scale=(base[0], base[1] * blink, base[2]))
    for ob in bpy.data.objects:
        if ob.animation_data and ob.animation_data.action:
            for fc in ob.animation_data.action.fcurves if hasattr(ob.animation_data.action, "fcurves") else []:
                for kp in fc.keyframe_points:
                    kp.interpolation = "LINEAR"
    return sc


sc = build()
os.makedirs(OUT, exist_ok=True)
for f in range(FIRST, LAST + 1):
    sc.frame_set(f)
    sc.render.filepath = os.path.abspath(os.path.join(OUT, f"{f:04d}.png"))
    bpy.ops.render.render(write_still=True)
    print("frame", f, flush=True)
