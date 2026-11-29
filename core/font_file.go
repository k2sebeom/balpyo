package core

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"path"
	"strings"
	"unicode/utf16"

	"github.com/go-text/typesetting/font"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **글꼴 파일 한 벌의 판정**이다 — 형식 · 라이선스 비트 · 굵기 · 기울기 · 가족 이름을 sfnt의 표에서
// 읽는다. 테마가 실은 파일(theme_fonts.go)과 프로젝트가 이은 파일(font_link.go)이 같은 판정을 지난다.
//
// 판정을 빌드에 두는 이유: 브라우저는 읽지 못한 `@font-face`를 조용히 건너뛰고 다음 글꼴로 그린다. 형식이
// 틀린 파일 · 임베딩이 금지된 파일이 빌드를 통과하면 "글꼴을 실었는데 다른 글꼴로 재졌다"가 산출물을 본
// 뒤에야 드러난다.

// fontExts는 받는 확장자다 (진단 · 문서 순서). 형식은 확장자가 아니라 내용이 정한다 — `.otf`에 TrueType
// 윤곽을 담아 파는 글꼴이 흔하고, 브라우저도 내용을 본다.
var fontExts = []string{".ttf", ".otf"}

// isFontExt는 받는 확장자인지다 (대소문자 무시).
func isFontExt(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	for _, e := range fontExts {
		if e == ext {
			return true
		}
	}
	return false
}

// unsupportedFontExts는 글꼴이지만 아직 받지 않는 확장자와 그 이유다. 프로젝트의 `fonts/`에 놓인 이런
// 파일은 조용히 무시하지 않고 진단한다 — 저자는 그 파일이 쓰인다고 믿는다.
var unsupportedFontExts = map[string]string{
	".ttc":   "is a font collection — extract the one face you need into a .ttf or .otf (@font-face loads a single face)",
	".otc":   "is a font collection — extract the one face you need into a .ttf or .otf (@font-face loads a single face)",
	".woff":  "is a WOFF file — link the .ttf or .otf it was made from",
	".woff2": "is a WOFF2 file — link the .ttf or .otf it was made from",
}

// OS/2 fsType의 비트다 (OpenType 명세 — 임베딩 허용).
const (
	// fsTypeRestricted(비트 1)는 "제한된 라이선스 임베딩" — 허락 없이 묻어 내보낼 수 없다.
	fsTypeRestricted = 0x0002
	// fsTypePreview(비트 2) · fsTypeEditable(비트 3)은 묻어 내보낼 수 있는 단계다.
	fsTypePreview  = 0x0004
	fsTypeEditable = 0x0008
	// fsTypeBitmapOnly(비트 9)는 비트맵만 묻을 수 있다 — 윤곽을 싣는 이 경로는 쓸 수 없다.
	fsTypeBitmapOnly = 0x0200
)

// fontFileInfo는 판정이 끝난 파일의 사실이다.
type fontFileInfo struct {
	format soml.FontFormat
	weight int
	italic bool
	// families는 파일이 스스로 부르는 가족 이름이다 (name 표의 ID 16 · ID 1, 모든 언어). 프로젝트의
	// `fonts/`가 파일을 토큰에 잇는 열쇠다 — 테마의 링크는 토큰이 파일을 가리키므로 쓰지 않는다.
	families []string
	// fsType은 OS/2의 임베딩 허용 비트다 — 판정은 파일이 실제로 쓰일 때 한다 (checkEmbedding).
	fsType uint16
}

// checkEmbedding은 파일의 라이선스 비트가 산출물에 묻는 것을 허락하는지 본다.
//
// 실리는 파일만 본다: 프로젝트의 `fonts/`에 놓였지만 어떤 토큰도 부르지 않는 파일은 산출물에 들어가지 않는다.
func (i fontFileInfo) checkEmbedding() error {
	// 비트 0~3은 하나만 켜는 것이 명세지만, 여럿 켠 옛 글꼴에서는 가장 너그러운 허용이 이긴다 (명세의 규칙).
	if i.fsType&fsTypeRestricted != 0 && i.fsType&(fsTypePreview|fsTypeEditable) == 0 {
		return fmt.Errorf("forbids embedding: OS/2 fsType is 0x%04X (bit 1, restricted license embedding) — ship only fonts whose license allows redistribution and embedding", i.fsType)
	}
	if i.fsType&fsTypeBitmapOnly != 0 {
		return fmt.Errorf("forbids embedding its outlines: OS/2 fsType is 0x%04X (bit 9, bitmap embedding only) — ship only fonts whose license allows redistribution and embedding", i.fsType)
	}
	return nil
}

// matches는 파일이 family라는 이름으로 불리는지다 (대소문자 무시 — CSS의 가족 이름 비교).
func (i fontFileInfo) matches(family string) bool {
	for _, f := range i.families {
		if strings.EqualFold(f, family) {
			return true
		}
	}
	return false
}

// sfntTable은 sfnt 표 디렉토리의 항목 하나다.
type sfntTable struct{ off, length uint32 }

// readFontFile은 name(진단에 쓰는 자리)의 바이트 data를 판정한다. 에러 메시지는 자리를 담지 않는다 —
// 부르는 쪽이 파일 · 선언의 자리를 안다.
func readFontFile(name string, data []byte) (fontFileInfo, error) {
	var info fontFileInfo
	ext := strings.ToLower(path.Ext(name))
	if why, ok := unsupportedFontExts[ext]; ok {
		return info, fmt.Errorf("%s", why)
	}
	if !isFontExt(name) {
		return info, fmt.Errorf("has the extension %q — a linked font is one of %s", ext, strings.Join(fontExts, ", "))
	}
	if len(data) < 12 {
		return info, fmt.Errorf("is not a font file (too short for an sfnt header)")
	}
	switch string(data[:4]) {
	case "\x00\x01\x00\x00", "true":
		info.format = soml.FontTrueType
	case "OTTO":
		info.format = soml.FontOpenType
	case "ttcf":
		return info, fmt.Errorf("%s", unsupportedFontExts[".ttc"])
	case "wOFF":
		return info, fmt.Errorf("%s", unsupportedFontExts[".woff"])
	case "wOF2":
		return info, fmt.Errorf("%s", unsupportedFontExts[".woff2"])
	default:
		return info, fmt.Errorf("is not a TrueType or OpenType font (the file does not start with an sfnt header)")
	}
	tables, err := sfntTables(data)
	if err != nil {
		return info, err
	}
	if _, ok := tables["fvar"]; ok {
		// 가변 글꼴은 @font-face 한 줄이 굵기 범위를 받고, 내장 렌더러의 셰이퍼는 축을 움직이지 않는다 —
		// 두 엔진이 같은 굵기를 그린다고 말할 수 없다.
		return info, fmt.Errorf("is a variable font — link its static instances (one file per weight and style)")
	}
	os2, ok := tables["OS/2"]
	if !ok || os2.length < 64 {
		return info, fmt.Errorf("has no OS/2 table — its embedding permission (fsType) cannot be read")
	}
	at := func(t sfntTable, off uint32) uint16 { return binary.BigEndian.Uint16(data[t.off+off:]) }
	info.fsType = at(os2, 8)
	info.weight = int(at(os2, 4))
	if info.weight < 1 || info.weight > 1000 {
		// 0 · 범위 밖은 옛 글꼴의 빈 칸이다 — CSS의 기본 굵기로 읽는다.
		info.weight = 400
	}
	fsSelection := at(os2, 62)
	info.italic = fsSelection&0x0001 != 0 || fsSelection&0x0200 != 0
	if head, ok := tables["head"]; ok && head.length >= 46 {
		info.italic = info.italic || at(head, 44)&0x0002 != 0
	}
	if nameTable, ok := tables["name"]; ok {
		info.families = sfntFamilies(data[nameTable.off : nameTable.off+nameTable.length])
	}
	// 마지막으로 셰이퍼가 실제로 읽을 수 있는지 본다 — 내장 렌더러가 같은 파서로 이 파일을 연다.
	if _, err := font.ParseTTF(bytes.NewReader(data)); err != nil {
		return info, fmt.Errorf("cannot be read as a font: %v", err)
	}
	return info, nil
}

// sfntTables는 표 디렉토리를 읽는다 — 표의 자리가 파일 밖이면 에러다 (잘린 파일).
func sfntTables(data []byte) (map[string]sfntTable, error) {
	n := int(binary.BigEndian.Uint16(data[4:]))
	if len(data) < 12+16*n {
		return nil, fmt.Errorf("is truncated (its table directory runs past the end of the file)")
	}
	tables := make(map[string]sfntTable, n)
	for i := 0; i < n; i++ {
		rec := data[12+16*i:]
		t := sfntTable{off: binary.BigEndian.Uint32(rec[8:]), length: binary.BigEndian.Uint32(rec[12:])}
		if uint64(t.off)+uint64(t.length) > uint64(len(data)) {
			return nil, fmt.Errorf("is truncated (table %q runs past the end of the file)", string(rec[:4]))
		}
		tables[string(rec[:4])] = t
	}
	return tables, nil
}

// sfntFamilies는 name 표에서 가족 이름(ID 16 타이포그래픽 가족 · ID 1 가족)을 모은다 — 언어마다
// 하나씩, 처음 나온 순서, 중복 없음. 읽지 못하는 인코딩의 항목은 건너뛴다.
func sfntFamilies(name []byte) []string {
	if len(name) < 6 {
		return nil
	}
	count := int(binary.BigEndian.Uint16(name[2:]))
	strOff := int(binary.BigEndian.Uint16(name[4:]))
	var out []string
	seen := map[string]bool{}
	for i := 0; i < count; i++ {
		rec := 6 + 12*i
		if rec+12 > len(name) {
			break
		}
		platform := binary.BigEndian.Uint16(name[rec:])
		encoding := binary.BigEndian.Uint16(name[rec+2:])
		id := binary.BigEndian.Uint16(name[rec+6:])
		length := int(binary.BigEndian.Uint16(name[rec+8:]))
		off := strOff + int(binary.BigEndian.Uint16(name[rec+10:]))
		if (id != 1 && id != 16) || off+length > len(name) {
			continue
		}
		raw := name[off : off+length]
		var s string
		switch {
		case platform == 0 || platform == 3:
			units := make([]uint16, len(raw)/2)
			for j := range units {
				units[j] = binary.BigEndian.Uint16(raw[2*j:])
			}
			s = string(utf16.Decode(units))
		case platform == 1 && encoding == 0:
			// Mac Roman은 ASCII 범위만 읽는다 — 가족 이름이 그 밖의 글자를 쓰면 Windows 항목이 같은 이름을 담는다.
			if !isASCII(raw) {
				continue
			}
			s = string(raw)
		default:
			continue
		}
		s = strings.TrimSpace(s)
		if s != "" && !seen[strings.ToLower(s)] {
			seen[strings.ToLower(s)] = true
			out = append(out, s)
		}
	}
	return out
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

// fontFace는 판정된 파일을 표의 항목으로 만든다.
func fontFace(family, source string, info fontFileInfo, data []byte) soml.FontFace {
	return soml.FontFace{Family: family, Weight: info.weight, Italic: info.italic, Format: info.format, Source: source, Bytes: data}
}

// faceStyle은 진단이 적는 면의 모양이다 (`400 normal` · `700 italic`).
func faceStyle(f soml.FontFace) string {
	style := "normal"
	if f.Italic {
		style = "italic"
	}
	return fmt.Sprintf("%d %s", f.Weight, style)
}

// checkFaceClash는 한 가족에서 굵기 · 기울기가 같은 두 파일을 찾는다 — 어느 파일이 그 면을 그릴지 브라우저와
// 내장 렌더러가 다르게 고를 수 있다.
func checkFaceClash(faces []soml.FontFace) error {
	for i, a := range faces {
		for _, b := range faces[:i] {
			if strings.EqualFold(a.Family, b.Family) && a.Weight == b.Weight && a.Italic == b.Italic {
				return fmt.Errorf("font %q has two files for %s (%s and %s) — a family has one file per weight and style",
					a.Family, faceStyle(a), b.Source, a.Source)
			}
		}
	}
	return nil
}
