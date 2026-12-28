"""Cala, la família d'interfície de Gregal. Genera TTF de prova i WOFF2 locals."""
import argparse
from pathlib import Path
import unicodedata

import pathops
from fontTools.feaLib.builder import addOpenTypeFeaturesFromString
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.cu2quPen import Cu2QuPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.svgLib.path import parse_path

from skeleton import draw, name

ROOT = Path(__file__).resolve().parents[2]
FAMILY = 'Gregal Sans Cala'
WEIGHTS = {400: ('Regular', 82), 500: ('Medium', 91), 600: ('SemiBold', 101), 700: ('Bold', 113)}
TARGETS = ('internal/web/app/fonts', 'desktop')
ACCENTS = 'àáâäãåèéêëìíîïòóôöõùúûüçñýÿšžčřňěśźń'
MARKS = {
    '\u0300': 'm31 0l-91 74', '\u0301': 'm-31 0l91 74',
    '\u0308': 'm-87 24v4m174 -4v4', '\u0303': 'm-117 10q45 62 117 14t117 13',
    '\u0327': 'l-46 -80q135 -68 -28 -115', '\u0302': 'm-101 0l101 78 101 -78',
    '\u030c': 'm-101 78l101 -78 101 78', '\u030a': 'm-62 41a62 62 0 1 1 124 0a62 62 0 1 1 -124 0',
}


def skeletons():
    paths = draw()
    bowl = 'M435 262C435 389 354 479 243 479S50 389 50 262S131 44 243 44S435 134 435 262Z'
    paths.update(
        a=bowl+' M435 473V51', b=bowl+' M50 51V688', d=bowl+' M435 51V688',
        o=bowl, p=bowl+' M50 473V-143', q=bowl+' M435 473V-143',
        g=bowl+' M435 473V41C435 -148 251 -213 101 -112',
        e='M54 231L423 276C421 395 348 479 240 479C127 479 49 387 49 258C49 56 239 -14 385 111',
        c='M390 409C253 561 49 449 49 260S258 -37 394 118',
        r='M50 51V473 M50 248C50 374 130 473 254 473',
        t='M111 606V187Q111 8 288 66 M25 449L270 465',
        u='M50 473V219C50 -27 398 -7 398 238 M398 51V473',
        h='M50 51V688 M50 263C50 529 409 563 409 288V51',
        n='M50 51V473 M50 263C50 529 409 563 409 288V51',
        m='M50 51V473 M50 277C50 512 334 563 334 312V51 M334 277C334 512 618 563 618 312V51',
        l='M52 688V155Q52 32 148 54',
        i='M57 51V473', j='M57 473V-6Q57 -145 -80 -145',
        f='M109 51V519Q109 714 287 672 M34 455H251',
        G='M506 548C360 766 46 647 46 344C46 92 289 -46 514 123V332L312 309',
        R='M55 50V655H284C561 655 561 282 284 282H55 M284 282L492 50',
        I='M162 655V50 M53 655H271 M53 50H271',
        B='M50 50V655H284C514 655 514 370 284 370H50 M284 370C560 370 560 50 284 50H50',
        S='M443 569C342 707 56 680 56 499S461 393 461 205C461 15 163 -11 43 143',
        s='M351 408C277 514 47 498 47 353C47 225 366 304 366 168C366 22 136 5 41 117',
        y='M47 473L229 64 M417 473L210 -8Q151 -164 47 -134',
    )
    paths.update({
        '1':'M49 518L218 655V50 M64 50H377',
        '0':'M453 353C453 760 49 760 49 353S453 -59 453 353Z',
        'Ŀ':paths['L']+' M343 355v5', 'ŀ':paths['l']+' M279 262v5',
        '±':'M50 351H477 M263 565V137 M50 4H477',
        '÷':'M50 270H477 M263 469v4 M263 68v4',
        '†':'M186 662V-44 M38 463H334', '‹':'M209 449L46 260L209 71',
        '›':'M50 449L213 260L50 71', '‚':paths[','], '„':paths[',']+' M251 60L208 -35',
        'º':'M250 570C250 712 40 712 40 570S250 428 250 570Z M37 338H252',
        'ª':'M250 570C250 712 40 712 40 570S250 428 250 570Z M250 660V467 M37 338H252',
        'ß':'M50 51V470C50 789 457 717 332 487Q286 413 225 392C518 367 466 24 226 49',
        'ø':bowl+' M67 9L419 516', 'Ø':paths['O']+' M74 18L496 686',
        'ı':paths['i'], 'Ł':paths['L']+' M-26 250L235 401',
        'ł':paths['l']+' M-45 271L170 391', ' ':'',' ':'', ' ':'',
    })
    return paths


def trace(script, width):
    p = pathops.Path()
    parse_path(script, p.getPen())
    if width:
        p.stroke(width, pathops.LineCap.ROUND_CAP, pathops.LineJoin.ROUND_JOIN, 4)
    p.convertConicsToQuads(.25)
    p.simplify(clockwise=True)
    return p


def outline(base, mark, script, stroke):
    width = stroke
    if base in '.,:;·…':
        width += 22
    if base in '()[]$@#%”“{}«»‹›*':
        width *= .83
    if base == '•':
        width = 145
    p = trace(script, width)
    left, _, right, _ = p.bounds
    # El punt de la i i la j és una gota, amb la punta a sobrevent.
    if base in 'ij' and not mark:
        size = (stroke+26)/110
        drop = trace('M-54 -8C-54 25 -17 47 43 64C65 2 48 -54 0 -54Q-54 -54 -54 -8Z', 0)
        p.addPath(drop.transform(size, 0, 0, size, 57, 663))
    if mark:
        x = round((left+right)/2)
        y = 805 if base.isupper() else 620
        if mark == '\u0327':
            y = 39
        scale = {'\u030a': .53, '\u0308': .92}.get(mark, .74)
        p.addPath(trace(f'M{x} {y}'+MARKS[mark], width*scale))
    p.simplify(clockwise=True)
    return p, left, right


def metrics(base, left, right, weight):
    # La caixa de la j es mesura des del pal, sense comptar la cua.
    if base == 'j':
        left = 57 - WEIGHTS[weight][1]/2
    sx = 1.055
    gap = 49 if base in 'abcdegoqsuCGOQS' else 59
    if base in 'ijtflIı':
        gap = 66
    if base in 'vwyxkzAVWXTY':
        gap = 36
    if base == '·':
        gap = 25
    if base in '0123456789 ':
        return sx, 588, (588-(right+left)*sx)/2
    if base.isspace():
        return sx, 170 if base in '  ' else 253, 0
    gap -= 4 + (weight-400)/26
    return sx, round((right-left)*sx+2*gap), gap-left*sx


def kern(fb):
    pairs = {}
    groups = [
        ('A','VWY',-40), ('A','T',-34), ('VW','aoe',-30), ('VY','A',-37),
        ('Y','aoe',-43), ('T','aego',-41), ('T','rnuys',-22),
        ('L','TVYW',-38), ('F','aoeA',-19), ('P','A',-30), ('R','T',-13),
        ('r','.,',-21), ('r','eoc',-9), ('f','eoa',-9), ('vwy','.,',-21),
        ('A','vwy',-12), ('AVTY','àáèéòó',-18), ('l','·',-15), ('·','l',-8),
        ('G','r',-8), ('t','aeo',-9), ('r','t',7), ('f','t',9), ('t','t',8),
        ('l','l',-12), ('o','r',-6), ('B','o',-6), ('V','èé',-24),
    ]
    for first, second, adjustment in groups:
        for a in first:
            for b in second:
                pairs[a,b] = adjustment
    rules = ''.join(f'pos {name(a)} {name(b)} {v};' for (a,b),v in pairs.items())
    addOpenTypeFeaturesFromString(fb.font, 'feature kern { '+rules+' } kern;')


def build(weight):
    style, stroke = WEIGHTS[weight]
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font['head'].created = fb.font['head'].modified = 3850000000
    glyphs, widths, cmap = {}, {}, {}
    paths = skeletons()
    for ch in [*paths, *ACCENTS, *ACCENTS.upper()]:
        base, mark = (ch, None) if ch in paths else unicodedata.normalize('NFD',ch)
        p, left, right = outline(base, mark, paths[base], stroke)
        sx, advance, shift = metrics(base, left, right, weight)
        pen = TTGlyphPen(None)
        p.draw(TransformPen(Cu2QuPen(pen,.6),(sx,0,0,1.025,shift,-48)))
        glyph = pen.glyph()
        gid = name(ch)
        if len(ch) == 1:
            cmap[ord(ch)] = gid
        glyphs[gid] = glyph
        glyph.recalcBounds(glyphs)
        widths[gid] = (advance, glyph.xMin)
        assert not glyph.numberOfContours or -315 <= glyph.yMin < glyph.yMax <= 1010, ch
    fb.setupGlyphOrder(['.notdef'] + list(cmap.values()))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics(widths)
    fb.setupHorizontalHeader(ascent=970, descent=-295, lineGap=0)
    slug = 'GregalSans-Cala-'+style
    fb.setupNameTable(dict(
        familyName=FAMILY+(' '+style if weight in (500,600) else ''),
        styleName='Regular' if weight in (500,600) else style,
        typographicFamily=FAMILY, typographicSubfamily=style,
        psName=slug, fullName=FAMILY+' '+style,
        uniqueFontIdentifier=slug+' 1.1', version='Version 1.100'))
    fb.setupOS2(usWeightClass=weight, sTypoAscender=970, sTypoDescender=-295,
                usWinAscent=1010, usWinDescent=315, sxHeight=485, sCapHeight=663,
                fsSelection=32 if weight==700 else 64 if weight==400 else 0)
    fb.font['head'].macStyle = 1 if weight==700 else 0
    fb.setupPost()
    kern(fb)
    return fb.font


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    parser.add_argument('--desktop', action='store_true', help="Actualitza també les fonts de l’aplicació")
    parser.add_argument('--android', action='store_true', help="Actualitza els TTF de Compose")
    args = parser.parse_args()
    args.folder.mkdir(exist_ok=True, parents=True)
    for weight, (style, _) in WEIGHTS.items():
        font = build(weight)
        font.save(args.folder / f'GregalSans-Cala-{style}.ttf')
        if args.android:
            font.save(ROOT / 'android/app/src/main/res/font' / f'cala_{weight}.ttf')
        font.flavor = 'woff2'
        web = args.folder / f'cala-{weight}.woff2'
        font.save(web)
        if args.desktop:
            for target in TARGETS:
                (ROOT/target/web.name).write_bytes(web.read_bytes())


if __name__ == '__main__':
    main()
