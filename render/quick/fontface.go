package quick

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
)

// 이 파일은 **문서가 실은 글꼴**이다 — 웹 산출물의 `@font-face`(데이터 URI)를 읽어 셰이퍼의 글꼴 목록에 더한다.
//
// 브라우저가 그 면으로 재므로 내장 엔진도 그 면으로 재야 한다: 시스템 글꼴만 보면 실린 글꼴이 설치되지 않은
// 기계에서 두 엔진의 줄 폭이 갈린다. 굵기 · 기울기 서술자는 읽지 않는다 — 웹 렌더러가 그 값을 파일의
// OS/2에서 적었고, 셰이퍼는 같은 파일에서 같은 값을 읽는다.

// webFace는 `@font-face` 규칙 하나다 — 가족 이름과 데이터 URI가 담은 파일.
type webFace struct {
	family string
	data   []byte
}

// parseFontFaces는 스타일시트에서 `@font-face`를 모은다 (문서 순서). 데이터 URI가 아닌 `src`(바깥 파일)는
// 건너뛴다 — 산출물은 자기완결이고, 미리보기가 네트워크나 디스크를 읽지 않는다.
func parseFontFaces(sheets []string) []webFace {
	var out []webFace
	for _, src := range sheets {
		src = stripComments(src)
		for {
			i := strings.Index(src, "@font-face")
			if i < 0 {
				break
			}
			open := strings.IndexByte(src[i:], '{')
			if open < 0 {
				break
			}
			open += i
			close := matchBrace(src, open)
			if face, ok := parseFontFace(src[open+1 : close]); ok {
				out = append(out, face)
			}
			src = src[close+1:]
		}
	}
	return out
}

func parseFontFace(body string) (webFace, bool) {
	var face webFace
	for _, d := range parseDecls(body) {
		switch d.name {
		case "font-family":
			face.family = strings.Trim(d.value, `"'`)
		case "src":
			face.data = dataURIBytes(d.value)
		}
	}
	return face, face.family != "" && face.data != nil
}

// dataURIBytes는 `url("data:…;base64,…")`의 바이트다 (데이터 URI가 아니면 nil).
func dataURIBytes(src string) []byte {
	i := strings.Index(src, "url(")
	if i < 0 {
		return nil
	}
	rest := src[i+len("url("):]
	end := strings.IndexByte(rest, ')')
	if end < 0 {
		return nil
	}
	uri := strings.Trim(strings.TrimSpace(rest[:end]), `"'`)
	head, payload, ok := strings.Cut(uri, ",")
	if !ok || !strings.HasPrefix(head, "data:") || !strings.HasSuffix(head, ";base64") {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil
	}
	return data
}

var (
	faceKitsMu sync.Mutex
	// faceKits는 실린 글꼴 한 벌마다의 글꼴 목록이다 — 같은 글꼴을 실은 문서(같은 덱을 다시 그리는 감시 ·
	// 테스트)는 목록을 다시 짓지 않는다.
	faceKits = map[string]*fontKit{}
)

// fontsFor는 문서가 쓸 글꼴 목록이다. 실린 글꼴이 없으면 프로세스가 공유하는 시스템 목록이다.
//
// 실린 글꼴이 있으면 **그 문서 전용** 목록을 짓는다 (시스템 글꼴 + 실린 면): 공유 목록에 더하면 다른 덱이 같은
// 이름의 다른 파일을 실었을 때 앞선 문서의 면이 남고, 실린 면이 다른 문서의 대체 글꼴 후보가 된다.
func fontsFor(faces []webFace) (*fontKit, error) {
	if len(faces) == 0 {
		return sharedFonts()
	}
	h := sha256.New()
	for _, f := range faces {
		fmt.Fprintf(h, "%s\x00%d\x00", f.family, len(f.data))
		h.Write(f.data)
	}
	key := hex.EncodeToString(h.Sum(nil))
	faceKitsMu.Lock()
	defer faceKitsMu.Unlock()
	if k, ok := faceKits[key]; ok {
		return k, nil
	}
	k, err := newFontKit()
	if err != nil {
		return nil, err
	}
	for i, f := range faces {
		// 가족 이름은 `@font-face`의 이름이다 (파일 안의 이름이 아니다) — 문서의 font-family가 그 이름으로 찾는다.
		if err := k.fm.AddFont(bytes.NewReader(f.data), fmt.Sprintf("font-face-%d", i), f.family); err != nil {
			return nil, fmt.Errorf("cannot load the linked font %q: %w", f.family, err)
		}
	}
	faceKits[key] = k
	return k, nil
}
