#!/usr/bin/env python3
"""테스트가 재는 글꼴(testdata/fonts/)을 다시 만든다.

원본은 Ubuntu 24.04의 Noto 패키지다 — CI 리눅스 러너가 지금까지 apt로 깔던 바로 그 파일이라, 골든과
TestDrift가 재던 면과 같다:

    fonts-noto-core 20201225-2build1 · fonts-noto-mono 20201225-2build1 · fonts-noto-cjk 1:20240730+repack1-1build1

원본의 sha256을 아래 SOURCES에 고정한다 — 다른 판이 깔린 기계에서는 이 스크립트가 멈춘다.

하는 일:

1. 저장소의 글(cmd · core · internal · render · soml · testdata · examples 아래 글 파일)에 나오는 모든 글자와
   고정 범위(ASCII · Latin-1 · 일반 구두점 · 화살표 · 도형 · CJK 구두점 · 전각)를 모아 charset.txt에 쓴다.
   internal/testfonts의 테스트가 같은 규칙으로 글자를 모아 이 목록에 없는 글자를 찾으면 실패한다 —
   새 글자를 쓴 테스트를 더했으면 이 스크립트를 다시 돈다.
2. 원본마다 그 글자만 남긴 사본을 만든다. CJK는 모음 파일(.ttc)에서 KR 면 하나를 꺼내 .otf로 쓴다.
   메트릭은 그대로다: hmtx · hhea · OS/2의 수치와 힌팅, 레이아웃 표(GSUB · GPOS)와 이름 표를 모두 남긴다 —
   남긴 글리프의 폭과 줄 높이가 원본과 같다. 출력은 결정적이다 (타임스탬프를 고치지 않는다).

쓰는 법 (fontTools가 필요하다 — `pip install fonttools`):

    python3 testdata/fonts/regenerate.py
"""

import hashlib
import io
import os
import sys

from fontTools import subset
from fontTools.ttLib import TTCollection, TTFont

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
SYS = "/usr/share/fonts"

# (출력 파일, 원본, 모음 파일에서 고를 가족 이름 또는 None, 원본 sha256)
SOURCES = [
    ("NotoSans-Regular.ttf", "truetype/noto/NotoSans-Regular.ttf", None, "89c3c497f618fdaa0b2d1e98fef93582f28c71debd2c4a8cdf41f190ced2909d"),
    ("NotoSans-Bold.ttf", "truetype/noto/NotoSans-Bold.ttf", None, "e83493c945848ecd4a9ad0f6d19164541a0d3e23a9c952304a00a46e00272ac5"),
    ("NotoSans-Italic.ttf", "truetype/noto/NotoSans-Italic.ttf", None, "5d7618dda819443fd07301c84adcee9fe8960c873ea5e5e1f0f59db384b78082"),
    ("NotoSans-BoldItalic.ttf", "truetype/noto/NotoSans-BoldItalic.ttf", None, "4315b26e5afb62f70f5ffe0edaa3363e57765ff2af2beda12b6fef197e3e5f5a"),
    ("NotoSerif-Regular.ttf", "truetype/noto/NotoSerif-Regular.ttf", None, "9d7583b7dc9e812afd32a14280c5cac3160012efe50c8d08938f4fea266ff67f"),
    ("NotoSerif-Bold.ttf", "truetype/noto/NotoSerif-Bold.ttf", None, "0af0ff2be8f84910fb21ec5fe1b6b7395e3073250502a334baf6ca2f860c88fe"),
    ("NotoSerif-Italic.ttf", "truetype/noto/NotoSerif-Italic.ttf", None, "bc25600aa27cd409e1e5b3d86340df3a329bb860fcfbe57a03a95070b229e1b0"),
    ("NotoSerif-BoldItalic.ttf", "truetype/noto/NotoSerif-BoldItalic.ttf", None, "78a6d685e5690b7dcda0f336b689193afc03b6bab5cf18fc1a9ecc3aa0600059"),
    ("NotoSansDisplay-Regular.ttf", "truetype/noto/NotoSansDisplay-Regular.ttf", None, "3dd456595e9226472ab8adaf9408400c671b97dbba241d883d05e2ab70ceadac"),
    ("NotoSansDisplay-Bold.ttf", "truetype/noto/NotoSansDisplay-Bold.ttf", None, "1640ba8acb852d9e00406e166d1fc0cedd62a4c20342fd92f1f6dbc7baa61de2"),
    ("NotoSansDisplay-Italic.ttf", "truetype/noto/NotoSansDisplay-Italic.ttf", None, "4562c3241e077cd612b2d5f0bf1717767545cfeff79dcb704e78114a083aecb0"),
    ("NotoSansDisplay-BoldItalic.ttf", "truetype/noto/NotoSansDisplay-BoldItalic.ttf", None, "8f0fd329ff81a2469b95b95ee3b3c2b069e7cdec633f41b77174bf23a144ac81"),
    ("NotoSansMono-Regular.ttf", "truetype/noto/NotoSansMono-Regular.ttf", None, "6b692c4b6d15ccf59f1c1fe8d11cb8a92f51960f3e9f1f523781755a3af7e29f"),
    ("NotoSansMono-Bold.ttf", "truetype/noto/NotoSansMono-Bold.ttf", None, "b22563d5f03b345a62115e78d8789c9ed99c2cfa8059fad6e7a5c4ced288e21e"),
    ("NotoSansCJKkr-Regular.otf", "opentype/noto/NotoSansCJK-Regular.ttc", "Noto Sans CJK KR", "b76b0433203017ca80401b2ee0dd69350349871c4b19d504c34dbdd80541690a"),
    ("NotoSansCJKkr-Bold.otf", "opentype/noto/NotoSansCJK-Bold.ttc", "Noto Sans CJK KR", "faa5f3656a78b2e2d450d27fe8382c778bc2b6bb5ea29c986664a6a435056ceb"),
    ("NotoSansMonoCJKkr-Regular.otf", "opentype/noto/NotoSansCJK-Regular.ttc", "Noto Sans Mono CJK KR", "b76b0433203017ca80401b2ee0dd69350349871c4b19d504c34dbdd80541690a"),
    ("NotoSansMonoCJKkr-Bold.otf", "opentype/noto/NotoSansCJK-Bold.ttc", "Noto Sans Mono CJK KR", "faa5f3656a78b2e2d450d27fe8382c778bc2b6bb5ea29c986664a6a435056ceb"),
    # JP 면은 테마가 아니라 내장 렌더러의 엔진 테스트가 쓴다 (일본어 줄바꿈 · 커닝의 기댓값이 이 면의 것이다).
    ("NotoSansCJKjp-Regular.otf", "opentype/noto/NotoSansCJK-Regular.ttc", "Noto Sans CJK JP", "b76b0433203017ca80401b2ee0dd69350349871c4b19d504c34dbdd80541690a"),
    ("NotoSerifCJKkr-Regular.otf", "opentype/noto/NotoSerifCJK-Regular.ttc", "Noto Serif CJK KR", "5d9c31a059600193c9d7968a998bde886ccdc77e934006ad243b41794c496a7d"),
    ("NotoSerifCJKkr-Bold.otf", "opentype/noto/NotoSerifCJK-Bold.ttc", "Noto Serif CJK KR", "1505ee3b9c0890fae6302ee0e9c6fd74d690f4a55a6ace1d9944f3f6352d622d"),
]

# 글자를 모으는 규칙 — internal/testfonts/charset_test.go와 같아야 한다 (그쪽이 이 목록의 부분집합을 요구한다).
TEXT_ROOTS = ["cmd", "core", "internal", "render", "soml", "testdata", "examples"]
TEXT_EXTS = {".go", ".slide", ".json", ".css", ".html", ".md", ".txt", ".svg", ".js"}
SKIP_DIRS = {os.path.join("testdata", "fonts")}

# 저장소의 글에 없어도 산출물이 내는 글자다 (목록 표지 ◦ ▪, 쪽번호 · 수치, 구두점, 전각 기호).
FIXED_RANGES = [
    (0x0020, 0x007E), (0x00A0, 0x00FF), (0x2000, 0x206F), (0x2190, 0x21FF),
    (0x2200, 0x22FF), (0x25A0, 0x25FF), (0x3000, 0x303F), (0x3130, 0x318F), (0xFF00, 0xFFEF),
]


def collect_chars():
    chars = set()
    for root in TEXT_ROOTS:
        for dirpath, dirnames, filenames in os.walk(os.path.join(REPO, root)):
            rel = os.path.relpath(dirpath, REPO)
            dirnames[:] = sorted(d for d in dirnames
                                 if not d.startswith(".") and os.path.join(rel, d) not in SKIP_DIRS)
            for name in filenames:
                if os.path.splitext(name)[1].lower() not in TEXT_EXTS:
                    continue
                with open(os.path.join(dirpath, name), encoding="utf-8", errors="ignore") as f:
                    chars |= {ord(c) for c in f.read()}
    for lo, hi in FIXED_RANGES:
        chars |= set(range(lo, hi + 1))
    # 제어 문자는 글리프가 아니다.
    return sorted(c for c in chars if c >= 0x20 and not (0x7F <= c < 0xA0))


def load(src, family):
    path = os.path.join(SYS, src)
    if family is None:
        return TTFont(path, recalcTimestamp=False)
    for font in TTCollection(path, recalcTimestamp=False).fonts:
        names = {str(n) for n in font["name"].names if n.nameID in (1, 16)}
        if family in names:
            # 모음 파일의 면을 홀로 선 파일로 옮긴다 — 표를 그대로 다시 쓴다.
            buf = io.BytesIO()
            font.save(buf)
            buf.seek(0)
            return TTFont(buf, recalcTimestamp=False)
    sys.exit(f"{src}: no face named {family!r}")


def main():
    for out, src, _, want in SOURCES:
        with open(os.path.join(SYS, src), "rb") as f:
            got = hashlib.sha256(f.read()).hexdigest()
        if got != want:
            sys.exit(f"{src}: sha256 {got} differs from the pinned {want} — install the package versions in this script's docstring")
    chars = collect_chars()
    with open(os.path.join(HERE, "charset.txt"), "w", encoding="utf-8") as f:
        f.write("# Code points kept in the subset test fonts — generated by regenerate.py, do not edit.\n")
        for c in chars:
            f.write(f"U+{c:04X}\n")

    options = subset.Options()
    options.layout_features = ["*"]
    options.name_IDs = ["*"]
    options.name_languages = ["*"]
    options.name_legacy = True
    options.legacy_kern = True
    options.notdef_outline = True
    options.glyph_names = True
    options.hinting = True
    options.prune_unicode_ranges = False
    options.recalc_bounds = False
    options.recalc_timestamp = False
    options.drop_tables = []
    for out, src, family, _ in SOURCES:
        font = load(src, family)
        sub = subset.Subsetter(options)
        sub.populate(unicodes=chars)
        sub.subset(font)
        font.save(os.path.join(HERE, out))
        print(f"{out}: {os.path.getsize(os.path.join(HERE, out))} bytes")


if __name__ == "__main__":
    main()
