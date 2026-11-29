package core

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// pressStartPath는 30_theme_fonts 픽스처의 테마가 실은 글꼴이다 (SIL OFL 1.1 — 고치지 않은 원본, fsType 0 ·
// 400 normal). 시험마다 사본의 OS/2 칸을 고쳐 다른 파일을 만든다.
const pressStartPath = "../testdata/fixtures/30_theme_fonts/themes/arcade/fonts/PressStart2P-Regular.ttf"

func pressStartBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(pressStartPath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// sfntPatch는 사본의 표 tag 안 off 자리에 16비트 값을 쓴다.
func sfntPatch(t *testing.T, data []byte, tag string, off uint32, v uint16) []byte {
	t.Helper()
	out := append([]byte(nil), data...)
	tables, err := sfntTables(out)
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := tables[tag]
	if !ok {
		t.Fatalf("표 %q가 없다", tag)
	}
	binary.BigEndian.PutUint16(out[tbl.off+off:], v)
	return out
}

// 원본은 받는다: 형식은 내용이 정하고, 굵기 · 기울기 · 가족 이름을 파일에서 읽는다.
func TestReadFontFileReadsFormatWeightAndFamily(t *testing.T) {
	data := pressStartBytes(t)
	info, err := readFontFile("fonts/PressStart2P-Regular.ttf", data)
	if err != nil {
		t.Fatal(err)
	}
	if info.format != soml.FontTrueType || info.weight != 400 || info.italic {
		t.Errorf("info = %+v, want truetype 400 normal", info)
	}
	if !info.matches("press start 2p") || info.matches("Press Start") {
		t.Errorf("가족 이름 = %v, want \"Press Start 2P\"만", info.families)
	}
	if err := info.checkEmbedding(); err != nil {
		t.Errorf("fsType 0은 설치 가능 임베딩이다: %v", err)
	}

	// 굵기와 기울기는 OS/2에서 온다 (usWeightClass · fsSelection ITALIC).
	bold := sfntPatch(t, sfntPatch(t, data, "OS/2", 4, 700), "OS/2", 62, 0x0001)
	info, err = readFontFile("fonts/x.otf", bold)
	if err != nil {
		t.Fatal(err)
	}
	if info.weight != 700 || !info.italic {
		t.Errorf("info = %+v, want 700 italic", info)
	}
}

// 라이선스 비트: 제한된 임베딩(비트 1)과 비트맵 전용(비트 9)은 에러이고 어느 비트인지 말한다. 제한 비트와
// 함께 미리보기 · 편집 비트를 켠 옛 글꼴은 가장 너그러운 허용을 따른다 (명세의 규칙).
func TestFontEmbeddingPermission(t *testing.T) {
	data := pressStartBytes(t)
	for _, tc := range []struct {
		fsType uint16
		want   string
	}{
		{0x0000, ""},
		{0x0002, "OS/2 fsType is 0x0002 (bit 1, restricted license embedding)"},
		{0x0006, ""},
		{0x000A, ""},
		{0x0004, ""},
		{0x0008, ""},
		{0x0100, ""},
		{0x0208, "OS/2 fsType is 0x0208 (bit 9, bitmap embedding only)"},
	} {
		info, err := readFontFile("a.ttf", sfntPatch(t, data, "OS/2", 8, tc.fsType))
		if err != nil {
			t.Fatal(err)
		}
		err = info.checkEmbedding()
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("fsType 0x%04X: %v, want nil", tc.fsType, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("fsType 0x%04X: %v, want %q", tc.fsType, err, tc.want)
		case tc.want != "" && !strings.Contains(err.Error(), "redistribution and embedding"):
			t.Errorf("fsType 0x%04X: 메시지가 고칠 길을 말하지 않는다: %v", tc.fsType, err)
		}
	}
}

// 형식이 틀린 파일: 받지 않는 확장자 · 모음 파일 · WOFF · 잘린 파일 · 글꼴이 아닌 바이트 · 가변 글꼴은
// 저마다 고칠 길을 말하는 에러다.
func TestReadFontFileRejectsWrongFormats(t *testing.T) {
	data := pressStartBytes(t)
	variable := append([]byte(nil), data...)
	// 표 디렉토리의 첫 항목(DSIG)을 fvar로 바꾼다 — 가변 글꼴의 표지는 fvar 표의 존재다.
	copy(variable[12:16], "fvar")
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"a.woff2", []byte("wOF2...."), "WOFF2 file"},
		{"a.ttc", []byte("ttcf...."), "font collection"},
		{"a.svg", data, `extension ".svg"`},
		{"a.ttf", []byte("ttcf\x00\x02\x00\x00\x00\x00\x00\x00"), "font collection"},
		{"a.otf", []byte("wOFF\x00\x00\x00\x00\x00\x00\x00\x00"), "WOFF file"},
		{"a.ttf", []byte("hello, world"), "not a TrueType or OpenType font"},
		{"a.ttf", []byte("OTTO"), "too short"},
		{"a.ttf", data[:200], "truncated"},
		{"a.ttf", variable, "variable font"},
	} {
		_, err := readFontFile(tc.name, tc.data)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
}
