package core

import (
	"fmt"
	"path"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **테마가 실은 글꼴**이다 — 테마 패키지의 `fonts/` 아래 파일과, 그것을 폰트 토큰의 이름에
// 잇는 `files` 선언이다.
//
//	{ "name": "body", "latin": "Acme Sans", "ea": "Noto Sans CJK KR",
//	  "files": { "latin": ["fonts/AcmeSans-Regular.otf", "fonts/AcmeSans-Bold.otf"] } }
//
// 토큰이 파일을 **가리키는** 이유: 테마의 글꼴은 테마의 정체이고, 선언이 있으면 없는 파일 · 틀린 형식이
// `tokens.json`의 그 자리를 가리키는 진단이 된다. 가족 이름은 토큰의 이름이다 (파일 안의 이름이 아니다) —
// 웹의 `@font-face`, 측정, PPTX의 typeface가 한 이름을 쓴다. 굵기 · 기울기는 적지 않고 파일에서 읽는다:
// 적은 값이 파일과 어긋나면 브라우저는 적은 값을 믿고 셰이퍼는 파일을 믿어 두 엔진이 다른 면을 고른다.
//
// 상속에서 `fonts/`는 `assets/`와 같은 규칙이다: 파일 단위로 병합되고 자식은 부모의 파일을 가리킬 수 있다.

// themeFontDir는 테마 패키지에서 글꼴 파일이 사는 디렉토리다.
const themeFontDir = "fonts"

// fontFilesTok은 폰트 토큰의 `files` 절이다 — 슬롯마다 그 이름에 잇는 파일 목록 (테마 루트 기준 경로).
type fontFilesTok struct {
	Latin []string `json:"latin"`
	EA    []string `json:"ea"`
}

// loadThemeFonts는 토큰의 `files`를 판정해 글꼴 표를 만든다 (토큰 순서, latin → ea, 적은 순서).
//
// 한 가족은 한 번만 잇는다: 두 토큰이 같은 이름을 적는 것은 흔하지만(heading · body가 같은 가족), 그
// 이름에 다른 파일 목록을 이으면 어느 쪽이 그 이름을 그리는지 정할 수 없다. 같은 목록이면 한 번으로 친다.
func loadThemeFonts(tokens []fontTok, files map[string]rawAsset) (soml.FontFaces, error) {
	var faces soml.FontFaces
	linked := map[string]string{} // 가족(소문자) → 처음 이은 자리 + 목록
	for _, tok := range tokens {
		if tok.Files == nil {
			continue
		}
		for _, slot := range []struct {
			key, family string
			files       []string
		}{{"latin", tok.Latin, tok.Files.Latin}, {"ea", tok.EA, tok.Files.EA}} {
			if len(slot.files) == 0 {
				continue
			}
			where := fmt.Sprintf("font token %q files.%s", tok.Name, slot.key)
			at := func(err error) error {
				return declAt(err, atKey("font"), atEntry("name", tok.Name), atKey("files"), atKey(slot.key))
			}
			if slot.family == "" {
				return nil, at(fmt.Errorf("%s links files, but the token has no %s font name — the files draw that name", where, slot.key))
			}
			sig := strings.Join(slot.files, "\n")
			if prev, ok := linked[strings.ToLower(slot.family)]; ok {
				prevWhere, prevSig, _ := strings.Cut(prev, "\x00")
				if prevSig == sig {
					continue
				}
				return nil, at(fmt.Errorf("%s links font %q again with different files (%s already links it) — link a family's files once; other tokens that name the family use them",
					where, slot.family, prevWhere))
			}
			linked[strings.ToLower(slot.family)] = where + "\x00" + sig
			var family []soml.FontFace
			for _, rel := range slot.files {
				face, err := themeFontFace(where, slot.family, rel, files)
				if err != nil {
					return nil, at(err)
				}
				family = append(family, face)
			}
			if err := checkFaceClash(family); err != nil {
				return nil, at(err)
			}
			faces = append(faces, family...)
		}
	}
	return faces, nil
}

// themeFontFace는 선언의 경로 하나를 읽고 판정한다.
func themeFontFace(where, family, rel string, files map[string]rawAsset) (soml.FontFace, error) {
	if path.Clean(rel) != rel || !strings.HasPrefix(rel, themeFontDir+"/") {
		return soml.FontFace{}, fmt.Errorf("%s %q must be a path under the theme's %s/ (e.g. %s/Sans-Regular.ttf)", where, rel, themeFontDir, themeFontDir)
	}
	file, ok := files[rel]
	if !ok {
		return soml.FontFace{}, fmt.Errorf("%s points to %q, which is not in the theme package", where, rel)
	}
	key := themeAssetKey(file.owner, rel)
	data, err := file.read()
	if err != nil {
		return soml.FontFace{}, fmt.Errorf("cannot read %s: %v", key, err)
	}
	info, err := readFontFile(rel, data)
	if err == nil {
		err = info.checkEmbedding()
	}
	if err != nil {
		return soml.FontFace{}, fmt.Errorf("%s: %s %w", where, key, err)
	}
	return fontFace(family, key, info, data), nil
}
