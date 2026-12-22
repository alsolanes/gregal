"""Gregal Brisa, original display alphabet. Run with Python + fonttools + skia-pathops."""
from pathlib import Path
import unicodedata
import pathops
from fontTools.fontBuilder import FontBuilder
from fontTools.svgLib.path import parse_path
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.pens.cu2quPen import Cu2QuPen
from fontTools.pens.transformPen import TransformPen

# Optical centre lines on a 1000 unit grid. Baseline 50, shoulder 475.
oval = "M410 260 Q410 475 230 475 Q50 475 50 260 Q50 45 230 45 Q410 45 410 260Z"
cap = "M525 350 Q525 655 287 655 Q50 655 50 350 Q50 45 287 45 Q525 45 525 350Z"
arch = "M50 50V470 M50 285 Q60 475 231 475 Q390 475 390 298V50"
curve = "M480 572 Q415 655 284 655 Q50 655 50 350 Q50 45 284 45 Q416 45 490 134"
stem = "M50 50V650"
dots = " M50 650v10"
s = "M357 420 C270 510 58 492 58 363 C58 232 370 300 370 155 C370 28 142 6 50 109"
paths = {
    'a': oval+' M410 470V50', 'b': oval+' '+stem,
    'c': 'M372 416 Q320 475 229 475 Q50 475 50 260 Q50 45 229 45 Q320 45 380 110',
    'd': oval+' M410 50V650',
    'e': 'M55 252L403 275 Q403 475 233 475 Q50 475 50 260 Q50 45 249 45 Q336 45 390 97',
    'f': 'M115 50V512 Q115 685 282 650 M45 440H260',
    'g': oval+' M410 470V22 Q410 -230 95 -126',
    'h': arch+' M50 460V650', 'i': 'M50 50V470'+dots,
    'j': 'M145 470V-48 Q145 -167 40 -165 M145 650v10',
    'k': stem+' M54 217L360 470 M201 339L390 50',
    'l': 'M50 650V145 Q50 45 138 50',
    'm': 'M50 50V470 M50 305 Q50 475 194 475 Q335 475 335 310V50 M335 310 Q335 475 482 475 Q619 475 619 310V50',
    'n': arch, 'o': oval, 'p': oval+' M50 470V-160', 'q': oval+' M410 470V-160',
    'r': 'M50 50V470 M50 248 Q50 475 264 475', 's': s,
    't': 'M119 606V187 Q119 10 280 56 M46 445H266',
    'u': 'M50 470V219 Q50 45 205 45 Q390 45 390 245 M390 470V50',
    'v': 'M45 470L215 50H235L402 470',
    'w': 'M42 470L166 50L309 404L450 50L580 470',
    'x': 'M50 470L386 50 M50 50L386 470',
    'y': 'M45 470L217 58 M400 470L193 -40 Q142 -174 48 -159',
    'z': 'M55 470H375L50 50H388',
    'A': 'M40 50L266 650H292L520 50 M111 230H450',
    'B': stem+' H283 Q472 650 472 504 Q472 366 295 366H50 M296 366 Q505 366 505 208 Q505 50 298 50H50',
    'C': curve, 'D': stem+' H209 Q516 650 516 350 Q516 50 209 50H50',
    'E': 'M450 650H50V50H459 M50 358H376', 'F': stem+' H445 M50 353H370',
    'G': curve+' V315H314', 'H': stem+' M502 50V650 M50 363H502',
    'I': stem, 'J': 'M365 650V242 Q365 45 185 45 Q96 45 48 116',
    'K': stem+' M50 226L466 650 M240 419L498 50',
    'L': 'M50 650V50H429', 'M': 'M50 50V650L316 223L580 650V50',
    'N': 'M50 50V650L510 50V650', 'O': cap,
    'P': stem+' H268 Q480 650 480 458 Q480 264 268 264H50',
    'Q': cap+' M352 189L535 8',
    'R': stem+' H268 Q480 650 480 467 Q480 285 268 285H50 M303 285L493 50',
    'S': 'M441 575 C347 705 60 678 60 500 C60 311 461 392 461 206 C461 19 146 -7 50 144',
    'T': 'M42 650H500 M271 650V50', 'U': 'M50 650V285 Q50 45 269 45 Q490 45 490 285V650',
    'V': 'M40 650L267 50H283L511 650', 'W': 'M40 650L197 50L374 540L551 50L708 650',
    'X': 'M50 650L484 50 M50 50L484 650', 'Y': 'M42 650L263 324L484 650 M263 324V50',
    'Z': 'M53 650H480L50 50H494',
    '.':'M50 50v9', ',':'M88 60L45 -35', '·':'M50 262v8', ':':'M50 50v9 M50 418v9',
    '?':'M50 552 C129 718 432 679 404 488 C383 348 221 389 221 231 M221 50v9',
    '!':'M50 650V224 M50 50v9', '’':'M92 650L50 539', '-':'M50 260H256',
    '0':'M472 350 Q472 655 261 655 Q50 655 50 350 Q50 45 261 45 Q472 45 472 350Z',
    '1':'M50 520L226 650V50 M80 50H372',
    '2':'M50 548 C150 725 455 679 436 475 Q429 373 303 264L55 50H455',
    '3':'M62 650H423L201 389 C503 421 540 45 244 45 Q117 45 48 129',
    '4':'M365 50V650L45 227H465',
    '5':'M420 650H99L66 362 C510 537 562 45 240 45 Q123 45 50 123',
    '6':'M396 617 C155 765 6 412 60 196 C116 -42 456 17 450 227 C444 461 91 468 55 232',
    '7':'M45 650H446L153 50',
    '8':'M251 370 C490 370 488 655 251 655 C14 655 12 370 251 370 C519 370 519 45 251 45 C-17 45 -17 370 251 370Z',
    '9':'M105 83 C346 -65 495 288 441 504 C385 742 45 683 51 473 C57 239 410 232 446 468',
    ' ':'', '.notdef':'M50 50V650H440V50Z',
}
for char in 'àáèéíïòóúüçñÀÁÈÉÍÏÒÓÚÜÇÑ':
    base, mark = unicodedata.normalize('NFD', char)
    x = 50 if base.lower() == 'i' else 258 if base.isupper() else 220
    y = 814 if base.isupper() else 638
    accent = {'\u0300':'l-88 74', '\u0301':'l88 74', '\u0308':'m-94 15v5m188 -5v5',
              '\u0303':'m-103 10q45 60 103 12t103 12', '\u0327':'l-46 -79q130 -82 -19 -112'}[mark]
    paths[char] = paths[base].replace(dots, '') + f' M{x} {43 if base.lower()=="c" else y}'+accent

font = FontBuilder(1000, isTTF=True)
font.font.recalcTimestamp = False
font.font['head'].created = font.font['head'].modified = 3800000000
glyphs, metrics, cmap = {}, {}, {}
for char, script in paths.items():
    name = '.notdef'
    if len(char) == 1:
        name = cmap[ord(char)] = 'uni%04X' % ord(char)
    path = pathops.Path()
    parse_path(script, path.getPen())
    path.stroke(100, pathops.LineCap.ROUND_CAP, pathops.LineJoin.ROUND_JOIN, 4)
    path.convertConicsToQuads(.4)
    path.simplify(clockwise=True)
    left, _, right, _ = path.bounds
    pen = TTGlyphPen(None)
    margin = 44 if char not in 'ilIjt' else 57
    path.draw(TransformPen(Cu2QuPen(pen, .75), (1, 0, 0, 1, margin-left, 0)))
    glyphs[name] = pen.glyph()
    metrics[name] = (round(right-left)+2*margin, margin) if script else (260, 0)
font.setupGlyphOrder(['.notdef'] + list(cmap.values()))
font.setupCharacterMap(cmap)
font.setupGlyf(glyphs)
font.setupHorizontalMetrics(metrics)
font.setupHorizontalHeader(ascent=950, descent=-250)
font.setupNameTable(dict(familyName='Gregal Brisa', styleName='SemiBold', psName='GregalBrisa-SemiBold',
                         fullName='Gregal Brisa SemiBold', uniqueFontIdentifier='Gregal Brisa 1.0'))
font.setupOS2(usWeightClass=600, sTypoAscender=950, sTypoDescender=-250, usWinAscent=960, usWinDescent=250)
font.setupPost()
dest = Path(__file__).resolve().parent / 'app/src/main/res/font/gregal_brisa.ttf'
dest.parent.mkdir(exist_ok=True)
font.save(dest)
