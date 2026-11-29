package web

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// fontFaceCSS는 덱에 이어진 글꼴 파일을 `@font-face`로 인라인한다 — 파일마다 규칙 하나, 표의 순서.
//
// 데이터 URI로 싣는 이유: 산출물은 파일 하나로 열리는 자기완결 HTML이고, 측정 브라우저가 재는 문서가 곧
// 사용자가 받는 문서다. 가족 이름은 토큰의 이름 그대로라 `var(--balpyo-font-*)` 스택이 이 면을 먼저 찾는다 —
// 같은 이름의 글꼴이 기계에 설치되어 있어도 `@font-face`가 이긴다 (CSS 글꼴 매칭 규칙). 그래서 측정이
// 기계의 글꼴 목록과 무관해진다.
//
// 굵기 · 기울기는 파일에서 읽은 값이다 (core) — 내장 렌더러가 같은 파일의 OS/2를 읽고 같은 면을 고른다.
// `font-display: block`은 적재 전의 대체 글꼴을 그리지 않게 한다: 데이터 URI라 적재가 곧 끝나고, 잠깐
// 대체 글꼴로 그렸다 바뀌는 깜빡임이 발표 화면에서 더 거슬린다.
//
// 테마 층 밖(최상위)에 두는 이유: `@font-face`는 캐스케이드에 참여하지 않아 층이 뜻이 없고, 최상위가 모든
// 소비자(내장 렌더러의 CSS 해석 포함)가 읽는 자리다.
func fontFaceCSS(faces soml.FontFaces) string {
	if len(faces) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n/* Font files linked to the theme's font tokens — inlined so every machine measures and draws the same faces. */\n")
	for _, face := range faces {
		style := "normal"
		if face.Italic {
			style = "italic"
		}
		fmt.Fprintf(&b, "@font-face { font-family: %s; font-weight: %d; font-style: %s; font-display: block; src: url(\"data:%s;base64,%s\") format(%q); }\n",
			cssFamily(face.Family), face.Weight, style, face.Format.MIME(),
			base64.StdEncoding.EncodeToString(face.Bytes), string(face.Format))
	}
	return b.String()
}

// cssFamily는 가족 이름을 CSS 문자열로 감싼다 — 감싸지 않으면 `serif` 같은 이름이 제네릭으로 읽히고
// 숫자로 시작하는 이름(`Press Start 2P`의 낱말)은 식별자가 되지 못한다.
func cssFamily(name string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name) + `"`
}
