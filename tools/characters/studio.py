"""Blender 5.3 -b -P tools/characters/studio.py -- --out output/cast --frames 8"""
import os
import sys
from math import sin, cos, pi
from mathutils import Vector

sys.path.insert(0, os.path.dirname(__file__))
os.environ["FELT_LIBRARY"] = "1"
from felt import arg, ball, felt, fuzz, reset, rounded_box, tube, shoot

colors = dict(gregal="ff9212", tramuntana="c478fb", mestral="48baff", xaloc="ffcc12",
              ponent="68e397", marinada="22d7d1", migjorn="ff5251", llevant="ff88c8")
out = arg("--out", "output/cast")
os.makedirs(out, exist_ok=True)


def paint(rgb, rough=.42):
    mat = felt(rgb, rgb, 0, rough, 0)
    node = mat.node_tree.nodes["Principled BSDF"]
    for socket in list(node.inputs["Normal"].links):
        mat.node_tree.links.remove(socket)
    return mat


def line(points, radius, mat):
    return tube("line", points, [radius]*len(points), mat)


def arc(x, y, z, w, h, start, end, r, mat):
    angles = [start+(end-start)*i/32 for i in range(33)]
    return line([(x+w*cos(a), y, z+h*sin(a)) for a in angles], r, mat)


def model(name, color, t):
    scene = reset(.99, 2.65)
    scene.cycles.max_bounces = 4
    scene.view_settings.view_transform = "Standard"
    scene.view_settings.look = "None"
    scene.view_settings.exposure = -.65
    body = felt("coat", color, .18, .8, .12)
    ink, white, steel = paint("171421", .21), paint("ffffff"), paint("495063")
    gold, teal = paint("ffae23"), paint("008581")
    wave, lift = sin(t), (1-cos(t))/2
    z = 1 + .045*lift

    def fluff(loc, scale):
        obj = ball("plush", loc, scale, body)
        fuzz(obj, color, 12500 if scale[0] > .5 else 900, .075 if scale[0] > .5 else .042)

    fluff((0,0,z), (.94,.815,.9))
    for k in (-1,1):
        fluff((k*.42,-.39,.215), (.255,.29,.16))
        x = .325*k
        if name in ("xaloc","marinada","tramuntana") or abs(t-pi)<.05:
            arc(x,-.815,z+.17,.128,.082,pi,2*pi,.032,ink)
        else:
            ball("eye",(x,-.785,z+.16),(.141,.094,.185),ink)
            ball("shine",(x-.042,-.869,z+.232),(.036,.015,.04),white)
        if name == "mestral":
            arc(x,-.899,z+.16,.266,.259,0,2*pi,.025,ink)
        if name == "xaloc":
            for offset,mat in ((.93,ink),(1.044,steel)):
                ball("ear",(k*offset,-.13,z+.09+.045*wave*k),(.13,.33,.32),mat)
    arc(0,-.887,z-.045,.095,.075+.025*lift,pi,2*pi,.024,ink)
    hands = [(-.68,-.58,.56),(.68,-.58,.56)]
    if name == "gregal":
        hands[1] = (.946+.075*wave,-.32,.93+.17*lift)
    elif name == "mestral":
        arc(0,-.9,z+.14,.077,.05,0,pi,.024,ink)
        for k in (-1,1):
            for y,mat in ((-.906,white),(-.95,teal)):
                book = rounded_box("book",(k*.285,y,.465 if mat == teal else .506),(.29,.027,.31),mat,.026)
                book.rotation_euler.y = -k*(.19+.08*lift)
        hands = [(k*.55,-1,.42) for k in (-1,1)]
    elif name == "xaloc":
        arc(0,0,z+.04,.99,.984,0,pi,.057,ink)
        hands = [(k*.47,-.707,.39+.09*wave*k) for k in (-1,1)]
    elif name == "ponent":
        rounded_box("base",(0,-.92,.166),(.64,.31,.04),steel,.035)
        lid = rounded_box("lid",(0,-1.216,.538),(.59,.04,.28),steel,.038)
        lid.rotation_euler.x = .15
        for k in (-1,1):
            line([(.117*k,-1.34,.56),(.24*k,-1.34,.48),(.117*k,-1.34,.4)],.018,white)
        line([(-.04,-1.34,.36),(.04,-1.34,.6)],.017,white)
        hands = [(k*.59,-.84,.5+.125*wave*k) for k in (-1,1)]
    elif name == "tramuntana":
        bulb = paint("ffcf35")
        p = bulb.node_tree.nodes["Principled BSDF"]
        p.inputs["Emission Color"].default_value = (1,.56,.05,1)
        p.inputs["Emission Strength"].default_value = .18+1.6*lift
        ball("light",(0,-.98,.602),(.261,)*3,bulb)
        for i in range(4):
            ball("base",(0,-.98,.22+i*.056),(.124,.124,.05),steel)
        hands = [(k*.248,-1,.355) for k in (-1,1)]
    elif name == "marinada":
        x = .32+.08*wave
        line([(-.15,-.94,.19),(x,-.94,.745)],.029,teal)
        for i in range(9):
            a = 2*pi*i/9
            petal_origin = Vector((x+.158*sin(a),-.96,.745+.158*cos(a)))
            petal = ball("petal",(0,0,0),(.066,.06,.133),white)
            petal.location = petal_origin
            petal.rotation_euler.y = a
        ball("center",(x,-1.024,.745),(.113,.06,.113),gold)
        hands = [(-.128,-.97,.384),(.218,-.956,.318)]
    elif name == "migjorn":
        rounded_box("board",(0,-.92,.46),(.535,.04,.337),gold,.033)
        rounded_box("paper",(0,-.962,.46),(.495,.012,.297),white,.012)
        for i,m in enumerate((teal,gold,paint("f44839"))):
            h = (.058+.051*i)*(.75+.45*lift)
            rounded_box("bar",((i-1)*.243,-.99,.243+h),(.078,.02,h),m,.016)
        hands = [(k*.55,-.968,.44) for k in (-1,1)]
    else:
        wood = paint("ca813b")
        ball("palette",(.47,-.96,.417),(.396,.063,.234),wood)
        blue = paint("2760ee")
        for i,m in enumerate((blue,gold,teal)):
            ball("dab",(.28+i*.19,-1.02,.475),(.064,.035,.057),m)
        x = -.74+.15*wave
        line([(-.36,-.95,.19),(x,-.95,.827)],.043,wood)
        ball("brush",(x,-.95,.913),(.085,.074,.154),blue)
        hands = [((x-.36)/2,-1,.5),(.707,-.84,.32)]
    for pos in hands:
        fluff(pos,(.163,.155,.171))
    return scene


frames = int(arg("--frames","1"))
for i in range(frames):
    for name,color in colors.items():
        if arg("--only","") in ("",name):
            shoot(model(name,color,2*pi*i/frames),os.path.abspath(os.path.join(out,f"{name}_{i}.png")))
