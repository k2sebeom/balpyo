package core

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **테마 패키지 포맷**의 로더다. **엔진에는 어떤 외관 값도 없다** — 값의 유일한
// 출처는 테마 패키지이고, 그 대가로 로더가 완전성을 요구한다 (theme_require.go).
//
// 포맷은 **데이터 전용**이다 (JSON + CSS + 에셋, JS 없음): `balpyo theme install`로
// 받은 원격 테마가 임의 코드 실행 경로가 되어서는 안 된다. 로더는 fs.FS 위에서 도므로 내장
// 테마(go:embed)와 프로젝트 로컬 테마(os.DirFS)가 같은 코드를 지난다.
//
// tokens.json·components.json이 객체가 아니라 **순서 있는 배열**을 쓰는 이유는 결정성이다
// (JSON 객체 키 순서에 기대지 않는다): 모르는 variant 경고가 나열하는 목록과 PPTX clrScheme의
// 슬롯 순서가 실행마다 같아야 한다. 값·순서를 파일에 못 박는 앵커는
// TestLoadBuiltinMinimal·TestLoadBuiltinComponents다
// (기대값이 테스트에 리터럴로 적혀 있어 tokens.json이 실수로 움직이면 골든보다 먼저 잡힌다).

// builtinThemes는 바이너리에 내장된 공식 테마다 — `balpyo init` 직후 네트워크·설치
// 없이 예쁜 결과가 나오는 것이 첫인상을 지배하므로 기본 경로에서 네트워크를 제거한다.
// 셋 다 같은 계약을 받고(11 레이아웃·모든 슬롯·팔레트 규칙·권장 variant 어휘) 그중 minimal이
// 기본값이다 — **폴백 기준은 아니다** (테마를 섞지 않는다).
//
//go:embed themes
var builtinThemes embed.FS

// themeDir는 테마 패키지들이 사는 디렉토리 이름이다 — 임베드 FS와 **프로젝트 루트에서 같다**:
// 구조가 같아야 외부 테마의 설명이 "이 디렉토리를 프로젝트로 옮긴다"로 끝나고,
// 로더가 두 출처에서 같은 코드를 지난다. (`//go:embed`는 리터럴만 받으므로 위 지시문은 이
// 상수를 쓸 수 없다 — 둘이 갈리면 BuiltinThemes가 즉시 panic한다.)
const themeDir = "themes"

// BuiltinThemes는 내장 테마 이름 목록이다 (알파벳 정렬: editorial·ink·minimal).
//
// 공개하는 이유는 **어휘의 단일 출처**다: `balpyo init --theme`이 받을 수 있는
// 이름이 곧 이 목록이어야 하고, 목록을 CLI에 적어 두면 내장 테마를 늘릴 때 두 곳이
// 갈라져 사용자가 값 층이 읽지 않는 이름을 `balpyo.json`에 갖게 된다.
func BuiltinThemes() []string {
	entries, err := fs.ReadDir(builtinThemes, themeDir)
	if err != nil {
		// 내장 파일은 빌드 시점에 고정이다 — 읽히지 않으면 프로그래머 오류다
		// (loadBuiltinTheme의 panic과 같은 자리).
		panic(fmt.Sprintf("cannot read the built-in theme list: %v", err))
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// IsBuiltinTheme는 이름이 내장 테마인지다.
func IsBuiltinTheme(name string) bool {
	for _, n := range BuiltinThemes() {
		if n == name {
			return true
		}
	}
	return false
}

// themeManifest는 theme.json의 파싱 결과다.
type themeManifest struct {
	Name string `json:"name"`
	// Extends는 상속할 테마 이름이다 — 내장 테마에서는 비어 있다.
	// 이름은 **프로젝트의 어휘**(내장 ∪ `themes/<이름>/`)에서 풀리므로 그 어휘를 모르는 loadTheme은
	// 비지 않은 값을 진단한다: 상속을 푸는 자리는 loadThemeNamed 하나다.
	Extends string `json:"extends"`
	// Layouts는 이 테마가 구현하는 표준 레이아웃 이름 목록이다. 테마는 표준 카탈로그 11종을
	// **전부** 선언해야 한다 — 빠뜨린 레이아웃을 다른 테마로 폴백하면 한 덱에 두 테마가 섞이고,
	// 그 계약은 TestBuiltinThemesImplementEveryStandardLayout이 지킨다. 테마 자체
	// 레이아웃은 **없다**: `<slide layout>`의 어휘는 soml.SlideLayouts() 11종으로 닫혀 있어
	// (resolver.slideLayout) 목록에 더한 이름은 어떤 슬라이드도 요청할 수 없다.
	Layouts []string `json:"layouts"`
	// Chrome은 덱 크롬(페이지 번호·푸터) 선언이다.
	//
	// 테마가 소유하는 것은 **자리·정렬·역할·제외 규칙**이고, 내용과 켜짐은 `balpyo.json`의
	// footer·pageNumber다. 테마가 어떤 kind를 선언하지 않으면 그 크롬은 값 층에서 경고와
	// 함께 미탑재된다 (슬롯 규칙 그대로) — "테마가 받아야 뜻이 있다".
	Chrome []chromeDeclFile `json:"chrome"`
	// Backgrounds는 레이아웃별 슬라이드 배경이다 (theme_assets.go). 비면 모든 슬라이드가 `bg` 색이다.
	Backgrounds []backgroundFile `json:"backgrounds"`
}

// chromeDeclFile은 theme.json의 크롬 선언 하나다 (원문 문자열). 값 어휘 검사는 loadChrome이
// 하고, 그 뒤로는 타입이 붙은 chromeDecl만 돈다 — 렌더러도 값 층도 원문 문자열을 다시 읽지
// 않는다 (컴포넌트 표가 값 문법을 미리 눕혀 담는 것과 같은 태도).
type chromeDeclFile struct {
	Kind        string   `json:"kind"`
	Align       string   `json:"align"`
	Role        string   `json:"role"`
	SkipLayouts []string `json:"skipLayouts"`
	// Image · Height · Alt는 그림 크롬(logo)의 자리다 — 글자 크롬에는 쓸 수 없다.
	Image  string  `json:"image"`
	Height float64 `json:"height"`
	Alt    string  `json:"alt"`
	// Format은 쪽번호의 모양이다 — `{n}`(번호) 하나와 `{total}`(전체 쪽수)을 담는 글 (pageNumber 전용).
	Format string `json:"format"`
}

// chromeDecl은 검사가 끝난 크롬 선언 하나다.
type chromeDecl struct {
	kind  soml.ChromeKind
	align soml.TextAlign
	role  soml.TextRole
	// skip은 이 크롬을 싣지 않을 레이아웃 집합이다 (표지·섹션 구분 등). 값 층이 슬라이드마다
	// 이 집합을 보고 확정 모델에서 뺀다 — 렌더러는 규칙을 모른다.
	skip map[soml.SlideLayout]bool
	// image · height · alt는 그림 크롬의 판정된 값이다 (image는 에셋 키).
	image  string
	height float64
	alt    string
	// format은 쪽번호의 모양이다 (빈 값은 `{n}`).
	format string
}

// themePackage는 로드된 테마 하나다 — 토큰 표(soml.Theme)와 매니페스트를 함께 담는다.
// 컴포넌트 외관(components.json)과 레이아웃 CSS(layouts/*.css)는 뒤 하위 단계가 이 구조체에
// 필드를 더한다.
type themePackage struct {
	manifest themeManifest
	// backgrounds는 레이아웃별 슬라이드 배경이다 (theme.json의 backgrounds).
	backgrounds backgroundDecls
	tokens      soml.Theme
	// components는 로드·변환된 컴포넌트 외관 표다 (components.json). tokens와 달리 값 문법을
	// 캐스케이드 내부 타입으로 이미 눕혀 담는다 — resolveText/Shape/Image가 재변환 없이 읽는다.
	components components
	// layouts는 레이아웃 이름→배치 CSS 원문 맵이다 (layouts/*.css). 값은 아직 컴파일하지 않은
	// 원문이다. 로더는 이 맵의 키 집합이
	// theme.json의 layouts 선언과 정확히 일치함을 대조한다.
	layouts map[string]string
	// slotLayouts는 레이아웃 이름→**슬롯 영역** CSS 원문 맵이다 (layouts/*.slots.css).
	// layouts와 나란히 두지만 파일이 다르다 (`title.slots.css`): 흐름 배치(layouts)와 슬롯 영역은
	// 겨누는 선택자가 달라 한 선언 블록에 섞을 수 없다. 슬롯 영역 파일은 **선택**이라(슬롯이
	// 없는 canvas는 파일이 없다) 로더는 키가 선언된 레이아웃의 부분집합임만 확인한다.
	slotLayouts map[string]string
	// chrome은 검사가 끝난 크롬 선언들이다 (theme.json의 chrome — 선언 순서 그대로).
	// 선언 순서가 곧 슬라이드에 실리는 순서이므로(웹 DOM · PPTX 도형 순서) 맵이 아니라
	// 목록이다: 맵으로 두면 두 타깃의 산출물 순서가 실행마다 달라진다.
	chrome []chromeDecl
	// assets는 상속 체인 전체를 병합한 `assets/` 색인과, 지금까지 쓴 그림의 표다. 테마 선언(배경 · 로고)이
	// 로딩에서 먼저 쓰고, 슬라이드의 `theme:` 그림이 값 층에서 이어 쓴다.
	assets *assetResolver
	// chain은 상속 체인의 테마 이름이다 — **잎부터** (`corp-dark`, `corp`, `minimal`). `theme:` 그림을
	// 찾지 못한 진단이 어느 테마들을 보았는지 말한다.
	chain []string
	// lint는 로컬 테마의 레이아웃 CSS 진단이다 (theme_lint.go). 로드를 멈추는 에러와 달리 경고가
	// 섞이므로 error가 아니라 진단 목록으로 나르고, 값 층(Resolve)이 덱 진단의 맨 앞에 싣는다.
	lint soml.Diagnostics
}

// chromeDecls는 이 테마의 크롬 선언이다 (선언 순서).
func (p themePackage) chromeDecls() []chromeDecl { return p.chrome }

// chromeDecl은 kind로 선언 하나를 찾는다.
func (p themePackage) chromeDeclFor(kind soml.ChromeKind) (chromeDecl, bool) {
	for _, decl := range p.chrome {
		if decl.kind == kind {
			return decl, true
		}
	}
	return chromeDecl{}, false
}

// layoutStyles는 레이아웃 이름 → **정규화된 배치 선언**이다 (soml.Theme.Layouts로 실린다).
// 원문(주석·공백)을 눕히고, 배치 CSS가 없는 레이아웃(주석만 있는 content·canvas 스텁)은
// 제외한다 — 맵에 없다는 것이 곧 "스테이지에 레이아웃 클래스를 붙이지 않는다"는 신호다
// (render/web writeStage). 배치·외관 경계 검사는 lintLayouts의 몫이고, 여기서는 문법이
// 온전한 선언만 정규화해 싣는다 (normalizeDeclarations).
func (p themePackage) layoutStyles() map[string]string {
	out := make(map[string]string, len(p.layouts))
	for name, raw := range p.layouts {
		if decls := normalizeDeclarations(raw); decls != "" {
			out[name] = decls
		}
	}
	return out
}

// slotLayoutStyles는 레이아웃 이름 → **정규화된 슬롯 영역 선언**이다 (soml.Theme.SlotLayouts로
// 실린다). layoutStyles와 같은 태도다 — 원문을 눕히고, 영역이 없는(주석만 있는) 파일은
// 제외한다. 맵에 없다는 것이 곧 "슬롯 모디파이어 CSS를 내지 않는다"는 신호다 (render/web).
func (p themePackage) slotLayoutStyles() map[string]string {
	out := make(map[string]string, len(p.slotLayouts))
	for name, raw := range p.slotLayouts {
		if decls := normalizeDeclarations(raw); decls != "" {
			out[name] = decls
		}
	}
	return out
}

// ── tokens.json 스키마 ──────────────────────────────────────────────────────
// 필드는 소문자 JSON 키에 태그로 붙는다. 배열이라 순서가 파일 그대로 유지된다.

type tokensFile struct {
	Color  []colorTok  `json:"color"`
	Font   []fontTok   `json:"font"`
	Space  []spaceTok  `json:"space"`
	Radius []radiusTok `json:"radius"`
	Shadow []shadowTok `json:"shadow"`
	// Motion은 등장의 박자(ms)다 — 선택 절이다 (정하지 않은 테마에서 `enter`를 쓰면 에러).
	Motion *motionTok `json:"motion"`
}

// motionTok은 등장 박자 절이다.
type motionTok struct {
	Comment  string `json:"$comment"`
	Duration int    `json:"duration"`
	Stagger  int    `json:"stagger"`
	Delay    int    `json:"delay"`
	// Transition은 덱의 기본 슬라이드 전환이고 TransitionDuration은 그 길이(ms — 0이면 Duration)다.
	Transition         string `json:"transition"`
	TransitionDuration int    `json:"transitionDuration"`
}

type colorTok struct {
	Name string `json:"name"`
	RGB  string `json:"rgb"`
	Slot string `json:"slot"`
	Ref  string `json:"ref"`
}

type fontTok struct {
	Name    string `json:"name"`
	Latin   string `json:"latin"`
	EA      string `json:"ea"`
	Generic string `json:"generic"`
	Scheme  string `json:"scheme"`
	// Files는 두 슬롯의 이름에 잇는 테마의 글꼴 파일이다 (theme_fonts.go). 선택이다.
	Files *fontFilesTok `json:"files"`
}

type spaceTok struct {
	Name string  `json:"name"`
	Px   float64 `json:"px"`
}

type radiusTok struct {
	Name string  `json:"name"`
	Px   float64 `json:"px"`
}

type shadowTok struct {
	Name  string  `json:"name"`
	Dist  float64 `json:"dist"`
	Dir   float64 `json:"dir"`
	Blur  float64 `json:"blur"`
	Color string  `json:"color"`
	Alpha float64 `json:"alpha"`
}

// ── components.json 스키마 (원본 JSON) ──────────────────────────────────────
// 배열이라 순서가 파일 그대로 유지된다 (tokens.json과 같은 이유). optional 필드는 포인터라
// "정하지 않음"(nil)과 0값을 구별한다 — 부분 패치가 아래 단을 지우지 않게 한다.

type componentsFile struct {
	// Comment는 문서용 $comment 자리다 — 키 검사(decodeThemeJSON)는 `$comment`로 시작하는 키를
	// 어디서나 통과시키므로, 이 필드는 병합이 원문 주석을 나르기 위한 것이다.
	Comment string              `json:"$comment"`
	Text    textComponentsFile  `json:"text"`
	Shape   shapeComponentsFile `json:"shape"`
	Image   imageComponentsFile `json:"image"`
	Table   tableComponentsFile `json:"table"`
	Code    codeComponentsFile  `json:"code"`
	// Connector는 연결선의 기본값 · variant다 (connector.go) — 선택 절이다.
	Connector connectorComponentsFile `json:"connector"`
}

// codeComponentsFile은 코드 블록의 테마 절이다. 표가 **종류 → 색 토큰**이고,
// `tabSize`는 값 층이 탭을 펼 때 쓰는 칼럼 간격이다 — 둘 다 테마의 것이다: 코드의 색은
// 팔레트의 일부이고, 탭 폭은 코드 슬라이드의 리듬이다.
type codeComponentsFile struct {
	// Comment는 문서용 $comment 자리다 (componentsFile.Comment와 같은 이유).
	Comment string          `json:"$comment"`
	TabSize int             `json:"tabSize"`
	Tokens  []codeTokenFile `json:"tokens"`
}

// codeTokenFile은 종류 하나의 색이다. 색은 **토큰 이름**만 받는다 (리터럴 hex는 에러 —
// 참조가 끊기면 PowerPoint의 테마 색 편집이 코드 블록만 두고 간다).
type codeTokenFile struct {
	Class string `json:"class"`
	Color string `json:"color"`
}

type textComponentsFile struct {
	// Comment는 문서용 $comment 자리다 (componentsFile.Comment와 같은 이유) — 범주마다 여는
	// 이유는 값의 근거가 값 옆에 있어야 한다는 것이다: 역할 표의 수치를 고른 근거를 파일 맨
	// 위 한 덩어리에 몰아 두면 테마를 고치는 사람이 그 문장을 다시 찾지 않는다.
	Comment           string                     `json:"$comment"`
	Roles             []textRoleFile             `json:"roles"`
	ComponentDefaults []textComponentDefaultFile `json:"componentDefaults"`
	Variants          []textVariantFile          `json:"variants"`
	// Mark는 `<mark>`의 형광펜이다 — 선택 절이다 (정하지 않은 테마의 덱이 `<mark>`를 쓰면
	// 값 층의 에러다: 어느 색으로도 조용히 칠하지 않는다).
	Mark *textMarkFile `json:"mark"`
}

// textMarkFile은 형광펜 절이다. 색은 **단색** 토큰 참조다 (변형 포함) — PPTX `a:highlight`가
// 색 하나(`CT_Color`)만 담으므로 그라디언트는 에러다.
//
// Variants는 이름 붙은 형광펜이다 (`<mark variant="callout">`) — 문장 속 낱말 하나를 색 면에
// 넣는 강조가 그 자리다. 한 벌이 정하는 것은 면 색(highlight)과 글자색(color) 둘뿐이다: 둘 다
// 런의 성질이라 웹의 인라인 배경 · 글자색과 PPTX 런의 `a:highlight` · `a:solidFill`이 같은 그림을
// 그린다. 여백 · 둥근 모서리는 받지 않는다 — PPTX 런 하이라이트는 글자 칸 그대로의 사각형이라
// 그 값은 웹에서만 보이고, 한 타깃만 그리는 외관은 두 산출물의 외관을 갈라 놓는다.
type textMarkFile struct {
	Comment   string            `json:"$comment"`
	Highlight string            `json:"highlight"`
	Variants  []markVariantFile `json:"variants"`
}

// markVariantFile은 이름 붙은 형광펜 한 벌이다. 정하지 않은 필드는 아래 단의 값이 남는다 — 면은
// text.mark.highlight, 글자색은 감싼 텍스트의 색이다.
type markVariantFile struct {
	Name      string  `json:"name"`
	Highlight string  `json:"highlight"`
	Color     *string `json:"color"`
}

type textRoleFile struct {
	Name       string  `json:"name"`
	Font       string  `json:"font"`
	Size       float64 `json:"size"`
	Weight     int     `json:"weight"`
	LineHeight float64 `json:"lineHeight"`
	Color      string  `json:"color"`
	Align      string  `json:"align"`
	// Tracking·Case는 역할에서도 선택이다 — 정하지 않으면 자간 0 · 원문 대소문자다 (역할이
	// "완전한 바닥"이어야 하는 필드는 크기·줄높이·색·정렬·폰트이고, 이 둘은 0이 곧 뜻이다).
	Tracking *float64 `json:"tracking"`
	Case     *string  `json:"case"`
}

// textComponentDefaultFile은 컴포넌트 기본값 한 줄이다 — 주인은 **태그**(`tag`)이거나 레이아웃의
// **슬롯**(`layout` + `slot`)이다. 둘 중 하나만 쓴다.
//
// 슬롯이 주인이 될 수 있는 이유: 크기를 정하는 것이 역할이 아니라 자리인 경우가 있다. 인용
// 레이아웃의 `quote` 슬롯은 한 문장을 크게 세우는 자리이지만, 흐름 속 `<blockquote>`는 문단 사이의
// 인용이라 본문 크기여야 한다 — 태그 기본값으로는 둘을 가를 수 없다. 키에 레이아웃이 들어가는
// 이유는 슬롯 이름이 레이아웃마다 겹치기 때문이다 (`body`는 content · image-text · stat에 있다).
type textComponentDefaultFile struct {
	Tag      string   `json:"tag"`
	Layout   string   `json:"layout"`
	Slot     string   `json:"slot"`
	Size     *float64 `json:"size"`
	Weight   *int     `json:"weight"`
	Color    *string  `json:"color"`
	Tracking *float64 `json:"tracking"`
	Case     *string  `json:"case"`
	// Font·LineHeight는 variant와 같다 (textVariantFile) — 자리가 서체를 정하는 경우가 있다: 통계
	// 레이아웃의 수치를 제목 서체로 세우는 것은 그 자리의 성질이지, 슬라이드마다 저자가 고를 일이 아니다.
	Font       *string  `json:"font"`
	LineHeight *float64 `json:"lineHeight"`
}

// key는 기본값 한 줄의 주인 이름이다 — 상속 병합과 로드가 같은 열쇠를 쓴다.
func (d textComponentDefaultFile) key() string {
	if d.Slot != "" || d.Layout != "" {
		return slotDefaultKey(soml.SlideLayout(d.Layout), d.Slot)
	}
	return d.Tag
}

// slotDefaultKey는 슬롯 기본값 표의 열쇠다.
func slotDefaultKey(layout soml.SlideLayout, slot string) string {
	return string(layout) + "/" + slot
}

type textVariantFile struct {
	Name     string   `json:"name"`
	Size     *float64 `json:"size"`
	Weight   *int     `json:"weight"`
	Color    *string  `json:"color"`
	Tracking *float64 `json:"tracking"`
	Case     *string  `json:"case"`
	// Font는 이 테마의 글꼴 토큰 이름이다 (heading · body · mono …). 역할은 바꾸지 않는다 — 고정폭
	// 키커는 여전히 자기 역할의 크기 · 굵기 규칙 위에 얹힌다. 이름이라 PPTX에서도 그 토큰의 typeface
	// 경로(fontScheme 참조 또는 리터럴)를 그대로 지난다.
	Font *string `json:"font"`
	// LineHeight는 역할과 같은 글자 크기의 배수다.
	LineHeight *float64 `json:"lineHeight"`
}

type shapeComponentsFile struct {
	Comment  string             `json:"$comment"`
	Default  shapeStyleFile     `json:"default"`
	Variants []shapeVariantFile `json:"variants"`
}

type shapeStyleFile struct {
	Fill   string `json:"fill"`
	Border string `json:"border"`
	Radius string `json:"radius"`
}

type shapeVariantFile struct {
	Name   string  `json:"name"`
	Fill   *string `json:"fill"`
	Border *string `json:"border"`
	Radius *string `json:"radius"`
	Shadow *string `json:"shadow"`
}

type imageComponentsFile struct {
	Comment  string             `json:"$comment"`
	Default  imageStyleFile     `json:"default"`
	Variants []imageVariantFile `json:"variants"`
}

type imageStyleFile struct{}

type imageVariantFile struct {
	Name   string  `json:"name"`
	Border *string `json:"border"`
	Radius *string `json:"radius"`
	Shadow *string `json:"shadow"`
	// Tint는 그림을 칠하는 색 토큰이다 — `<image tint>`와 같은 값 문법(imageTint)을 지난다. 로고 벽처럼 덱
	// 저자가 `variant` 하나로 테마를 따라가는 그림을 쓰게 하는 자리다.
	Tint *string `json:"tint"`
}

// tableComponentsFile은 표 셀 외관 원본 스키마다. shape/image와 달리 `variants`
// 배열이 없다: 표의 유일한 변형(줄무늬)은 프레임 `<table variant="striped">`가 켜는 셀
// 채움이고(stripe), 셀 단위 variant는 v1에 없다 (soml/table.go의 근거). 그래서 표는 세 자리만
// 갖는다 — 모든 셀의 기본값(cell), `<th>`에 얹는 델타(header), 줄무늬 채움(stripe).
type tableComponentsFile struct {
	Comment string        `json:"$comment"`
	Cell    cellStyleFile `json:"cell"`
	Header  cellStyleFile `json:"header"`
	// Stripe는 줄무늬 행의 셀 채움 토큰이다 (`none` 또는 색 토큰). 빈 문자열이면 줄무늬가
	// 없는 테마다 — variant="striped"가 아무 채움도 얹지 않는다 (모르는 variant가 폴백하는
	// 것과 같은 태도).
	Stripe string `json:"stripe"`
}

// cellStyleFile은 셀 외관 한 벌의 원본이다 — 박스(fill·border)와 텍스트(color·weight)를 함께
// 담는다 (soml.CellStyle과 같은 모양). 빈 문자열/nil이 "정하지 않음"이다 (shapeStyleFile과
// 같은 계약). align·anchor를 열지 않는 이유: 테마가 정하는 것은 헤더/본문의 **성질**(강조색·
// 굵기)이고, 정렬은 저자가 셀마다 `<td align>`으로 말하는 배치 결정이다.
type cellStyleFile struct {
	Fill   string `json:"fill"`
	Border string `json:"border"`
	Color  string `json:"color"`
	Weight *int   `json:"weight"`
}

// ── 변환된 컴포넌트 표 (캐스케이드 내부 타입) ───────────────────────────────
// 캐스케이드가 이미 쓰는 타입 그대로 담는다 — 그래야 resolveText/Shape/Image가 재변환 없이
// 읽는다 (값 문법을 렌더 때마다 다시 읽는 자리가 생기지 않는다).

// textVariant·shapeVariant·imageVariant는 테마가 이름 붙인 외관 번들 하나다 (요소 종류별로
// 표가 셋이다 — 같은 이름이 세 표에 있어도 무관하고, 요소가 어느 표를 볼지 정한다:
// resolver.textVariantPatch · shapeVariantPatch · imageVariantPatch).
type textVariant struct {
	name  string
	patch textPatch
}

type shapeVariant struct {
	name  string
	patch shapePatch
}

type imageVariant struct {
	name  string
	patch imagePatch
}

// markVariant는 이름 붙은 형광펜 하나다 (text.mark.variants). nil 필드는 정하지 않은 것이다.
type markVariant struct {
	name      string
	highlight *soml.Color
	color     *soml.Color
}

type components struct {
	textRoles             map[soml.TextRole]soml.TextStyle
	textComponentDefaults map[string]textPatch
	// textSlotDefaults는 레이아웃 슬롯의 기본값이다 (열쇠 slotDefaultKey) — 태그 기본값 위,
	// variant 아래 단이다.
	textSlotDefaults map[string]textPatch
	textVariants     []textVariant
	shapeDefault     shapePatch
	shapeVariants    []shapeVariant
	imageDefault     imagePatch
	imageVariants    []imageVariant
	table            tableComponents
	code             codeComponents
	// markHighlight는 `<mark>`의 형광펜 색이다 (text.mark.highlight). 테마가 정하지 않으면 nil이다.
	markHighlight *soml.Color
	// markVariants는 이름 붙은 형광펜이다 (text.mark.variants) — 선언 순서 그대로다 (모르는
	// variant 경고가 나열하는 순서).
	markVariants []markVariant
	// connectorDefault · connectorVariants는 연결선 캐스케이드의 테마 단이다 (connector.go).
	connectorDefault  connectorPatch
	connectorVariants []connectorVariant
}

// tableComponents는 변환된 표 셀 외관 표다 (캐스케이드 내부 타입). shape/image의 default·
// variant와 나란한 자리이고, 담는 것이 cellPatch인 이유는 셀 캐스케이드가 그 패치를 병합하기
// 때문이다 (resolveCell → mergeCell). variant 목록이 없는 이유는 tableComponentsFile과 같다:
// 표의 변형은 프레임이 켜는 stripe 하나뿐이다.
type tableComponents struct {
	// cell은 모든 셀의 기본 외관 패치다 (테두리 등). header는 `<th>`에 얹는 델타(강조색·굵기).
	cell   cellPatch
	header cellPatch
	// stripe는 줄무늬 행 셀의 채움이다 — variant="striped"의 홀수 본문 행에만 얹힌다. 테마가
	// 줄무늬를 정하지 않으면 nil이다 (resolveTable이 nil을 건너뛴다).
	stripe *soml.Fill
}

// rawTheme는 테마 하나의 **원문 선언**이다 — 변환도 검사도 하기 전 상태다. 상속 병합이 이
// 층에서 일어나기 때문에 있는 타입이다: 파일 스키마의 모양(이름 붙은 배열
// 몇 개와 싱글톤 절 몇 개) 그대로 병합하면 규칙이 한 문장이고, 변환·완전성 검사는 병합
// **결과**에 한 번만 돈다 — 부모를 따로 완전하게 만들지 않아도 되고 자식의 부분 파일이 홀로
// requireTokens를 통과해야 하는 이상한 계약이 생기지 않는다.
type rawTheme struct {
	manifest   themeManifest
	tokens     tokensFile
	components componentsFile
	// layouts·slotLayouts는 레이아웃 이름 → CSS 원문이다 (파일 단위 병합의 단위). 파싱하지
	// 않고 문자열로 나르는 이유는 병합이 파일을 통째로 갈아 끼우기 때문이다.
	layouts     map[string]string
	slotLayouts map[string]string
	// assets는 `assets/` 아래 파일의 색인이다 (테마 루트 기준 경로 → 자리 · 주인). 파일 단위로 병합된다.
	assets map[string]rawAsset
	// fonts는 `fonts/` 아래 파일의 색인이다 — assets와 같은 모양 · 같은 병합(파일 단위)이다.
	fonts map[string]rawAsset
	// defines는 `components/` 아래 구조 컴포넌트 정의 파일의 원문이다 (파일 이름순). 병합하지 않고
	// 테마마다 따로 둔다 — 컴포넌트는 파일이 아니라 정의의 이름 단위로 대체되므로 파싱한 뒤에야
	// 병합할 수 있다 (theme_components.go).
	defines []rawDefine
	// origin은 이 선언을 읽은 자리다 (내장 · 로컬 · 설치) — 병합에는 쓰이지 않는다.
	origin themeOrigin
	// dir · sources는 읽은 디렉토리와 JSON 파일 원문(파일 이름 → 바이트)이다 — 병합에는 쓰이지
	// 않는다. 병합 결과를 검사하다 난 에러를 그 선언을 적은 파일의 줄:칸으로 되돌리는 데 쓴다.
	dir     string
	sources map[string][]byte
}

// loadTheme는 fsys의 dir/ 아래 테마 패키지를 **상속 없이** 읽는다. dir은 fs 경로다 (내장은
// "themes/minimal", 로컬은 프로젝트 상대 경로). 이름은 매니페스트가 소유한다.
//
// 상속을 여기서 풀지 않는 이유는 부모를 찾을 **이름 어휘**가 이 함수에 없다는 것이다 (어휘는
// 내장 ∪ 프로젝트 로컬이고 그것을 아는 자리는 loadThemeNamed다).
func loadTheme(fsys fs.FS, dir string) (themePackage, error) {
	raw, err := readRawTheme(fsys, dir)
	if err != nil {
		return themePackage{}, err
	}
	if raw.manifest.Extends != "" {
		return themePackage{}, fmt.Errorf(
			"theme.json extends (%q) is resolved only where theme names are known", raw.manifest.Extends)
	}
	return buildThemePackage(raw)
}

// readRawTheme는 dir/ 아래 파일을 **그대로** 읽는다 — 변환도 검사도 하지 않는다.
//
// 상속하는 테마의 파일은 **부분 파일**이어도 되고 아예 없어도 된다 (부모가 바닥을 깐다).
// 상속하지 않는 테마에서는 tokens.json·components.json·layouts/가 모두 있어야 한다 — 내장
// 테마가 받는 조건 그대로이고, 없는 파일을 빈 선언으로 읽으면 진단이 "fg 토큰이 없다"로
// 멀어진다.
func readRawTheme(fsys fs.FS, dir string) (rawTheme, error) {
	var raw rawTheme

	manifestBytes, err := fs.ReadFile(fsys, path.Join(dir, "theme.json"))
	if err != nil {
		return raw, fmt.Errorf("cannot read theme.json: %w", err)
	}
	if err := decodeThemeJSON(manifestBytes, path.Join(dir, "theme.json"), &raw.manifest); err != nil {
		return raw, err
	}
	if raw.manifest.Name == "" {
		return raw, fmt.Errorf("theme.json has no name")
	}
	optional := raw.manifest.Extends != ""

	if raw.tokens, err = readTokensFile(fsys, dir, optional); err != nil {
		return raw, err
	}
	if raw.components, err = readComponentsFile(fsys, dir, optional); err != nil {
		return raw, err
	}
	if raw.layouts, raw.slotLayouts, err = readLayoutCSS(fsys, dir, optional); err != nil {
		return raw, err
	}
	if raw.assets, err = readThemeAssets(fsys, dir, raw.manifest.Name); err != nil {
		return raw, err
	}
	if raw.fonts, err = readThemeFiles(fsys, dir, themeFontDir, raw.manifest.Name); err != nil {
		return raw, err
	}
	if raw.defines, err = readDefines(fsys, path.Join(dir, componentDir)); err != nil {
		return raw, err
	}
	raw.dir = dir
	raw.sources = map[string][]byte{"theme.json": manifestBytes}
	for _, name := range []string{"tokens.json", "components.json"} {
		if data, err := fs.ReadFile(fsys, path.Join(dir, name)); err == nil {
			raw.sources[name] = data
		}
	}
	return raw, nil
}

// buildThemePackage는 원문 선언 한 벌을 **변환·검사**해 패키지로 만든다 (상속 병합이 끝난
// 뒤의 한 번).
func buildThemePackage(raw rawTheme) (themePackage, error) {
	var pkg themePackage
	pkg.manifest = raw.manifest

	// 크롬 선언은 토큰·컴포넌트보다 **먼저** 검사한다 — 선언만으로 판정할 수 있는 값 어휘이고,
	// 먼저 멈추면 "테마의 오타"와 "토큰 표의 문제"가 한 메시지에 섞이지 않는다.
	assets := &assetResolver{files: raw.assets}
	chrome, err := loadChrome(pkg.manifest, assets)
	if err != nil {
		return pkg, declIn("theme.json", err)
	}
	pkg.chrome = chrome

	tokens := tokensFromFile(raw.tokens, pkg.manifest.Name)
	// 완전성 검사는 변환 **직후**다: 폴백 테마가 없으므로 빠진 토큰은
	// 산출물에서 영 값으로 나타난다 — 근거는 theme_require.go의 패키지 주석에 있다. 컴포넌트
	// 표보다 먼저 보는 이유는 역할 검사가 이 표를 참조로 쓴다는 것이다.
	if err := requireTokens(tokens); err != nil {
		return pkg, declIn("tokens.json", err)
	}
	// 색 토큰의 clrScheme 자리도 여기서 본다 — 필수 이름이 다 있는지 다음에 보는
	// 이유는 순서가 진단의 품질이라는 것이다: 슬롯 상한("남은 자리가 없다")보다 빠진 이름이
	// 먼저 읽혀야 테마 제작자가 표를 두 번 고치지 않는다.
	if err := requireColorSlots(tokens); err != nil {
		return pkg, declIn("tokens.json", err)
	}
	if err := requireTokenWiring(tokens); err != nil {
		return pkg, declIn("tokens.json", err)
	}
	// 글꼴 파일은 완전성 검사 **뒤**다 — 파일을 이을 토큰의 이름이 먼저 맞아야 한다.
	faces, err := loadThemeFonts(raw.tokens.Font, raw.fonts)
	if err != nil {
		return pkg, declIn("tokens.json", err)
	}
	tokens.FontFaces = faces
	pkg.tokens = tokens

	comps, err := componentsFromFile(raw.components, tokens)
	if err != nil {
		return pkg, declIn("components.json", err)
	}
	if err := requireComponents(tokens, comps); err != nil {
		return pkg, declIn("components.json", err)
	}
	if err := requireComponentColors(tokens, comps); err != nil {
		return pkg, declIn("components.json", err)
	}
	pkg.components = comps

	if err := checkLayoutFiles(pkg.manifest, raw.layouts, raw.slotLayouts); err != nil {
		return pkg, declIn("theme.json", declAt(err, atKey("layouts")))
	}
	pkg.layouts = raw.layouts
	pkg.slotLayouts = raw.slotLayouts

	// 배경은 토큰 표 **뒤**다 — 채움이 색 토큰을 가리킨다.
	backgrounds, err := loadBackgrounds(pkg.manifest, tokens, assets)
	if err != nil {
		return pkg, declIn("theme.json", declAt(err, atKey("backgrounds")))
	}
	pkg.backgrounds = backgrounds
	// 선언이 가리킨 그림만 싣는다 (가리킨 순서) — `assets/` 안의 쓰지 않는 파일은 산출물에 나가지 않는다.
	pkg.tokens.Assets = assets.used
	pkg.assets = assets
	pkg.chain = []string{pkg.manifest.Name}
	return pkg, nil
}

// loadChrome은 매니페스트의 크롬 선언을 검사해 타입 붙은 목록으로 만든다.
//
// 값 어휘가 어긋나면 **로드를 멈춘다** (경고가 아니다): 테마의 오타를 조용히 무시하면 저자는
// "표지에 번호가 왜 찍히는가"를 자기 슬라이드에서 찾게 되고, 테마는 저자가 고칠 수 없는
// 자리다. 같은 이유로 skipLayouts의 이름은 **이 테마가 구현하는 레이아웃**이어야 한다 —
// 오타 하나가 제외 규칙을 조용히 무효로 만든다.
func loadChrome(manifest themeManifest, assets *assetResolver) ([]chromeDecl, error) {
	if len(manifest.Chrome) == 0 {
		return nil, nil
	}
	layouts := make(map[string]bool, len(manifest.Layouts))
	for _, name := range manifest.Layouts {
		layouts[name] = true
	}
	seen := map[soml.ChromeKind]bool{}
	decls := make([]chromeDecl, 0, len(manifest.Chrome))
	for i, raw := range manifest.Chrome {
		decl, err := chromeDeclOf(raw, layouts, assets)
		if err != nil {
			return nil, declAt(fmt.Errorf("theme.json chrome[%d]: %w", i, err), atKey("chrome"), atEntry("kind", raw.Kind))
		}
		if seen[decl.kind] {
			return nil, declAt(fmt.Errorf("theme.json chrome[%d]: kind %s is declared twice", i, decl.kind),
				atKey("chrome"), atEntry("kind", raw.Kind))
		}
		seen[decl.kind] = true
		decls = append(decls, decl)
	}
	return decls, nil
}

// chromeDeclOf는 선언 하나의 값 어휘를 검사한다. align·role은 **생략할 수 없다** — 테마가
// 자리와 타이포그래피를 소유하므로 기본값을 엔진에 두면 그 소유가 반으로
// 쪼개진다.
func chromeDeclOf(raw chromeDeclFile, layouts map[string]bool, assets *assetResolver) (chromeDecl, error) {
	var decl chromeDecl
	kinds := make([]string, 0, len(soml.ChromeKinds()))
	for _, kind := range soml.ChromeKinds() {
		kinds = append(kinds, string(kind))
		if string(kind) == raw.Kind {
			decl.kind = kind
		}
	}
	if decl.kind == "" {
		return decl, declAt(fmt.Errorf("unknown kind %q (available kinds: %s)", raw.Kind, strings.Join(kinds, ", ")), atKey("kind"))
	}

	aligns := make([]string, 0, len(soml.ChromeAligns()))
	for _, align := range soml.ChromeAligns() {
		aligns = append(aligns, string(align))
		if string(align) == raw.Align {
			decl.align = align
		}
	}
	if decl.align == "" {
		if raw.Align == "" {
			return decl, declAt(fmt.Errorf("missing align (available aligns: %s)", strings.Join(aligns, ", ")), atKey("align"))
		}
		return decl, declAt(fmt.Errorf("unknown align %q (available aligns: %s)", raw.Align, strings.Join(aligns, ", ")), atKey("align"))
	}

	if decl.kind == soml.ChromeLogo {
		// 그림 크롬은 역할이 아니라 그림과 높이를 갖는다 — 글자 외관이 없으므로 role은 뜻이 없다.
		if raw.Role != "" {
			return decl, declAt(fmt.Errorf("logo cannot have a role (%q) — picture chrome has no text appearance; height sets its size", raw.Role), atKey("role"))
		}
		if raw.Image == "" {
			return decl, declAt(fmt.Errorf("logo has no image — point it at a picture in the theme package (e.g. %s/logo.png)", themeAssetDir), atKey("image"))
		}
		if raw.Height <= 0 {
			return decl, declAt(fmt.Errorf("logo height is missing or not positive (%g) — give a height in logical px; the picture's aspect ratio sets the width", raw.Height), atKey("height"))
		}
		key, err := assets.resolve("logo image", raw.Image)
		if err != nil {
			return decl, declAt(err, atKey("image"))
		}
		decl.image, decl.height, decl.alt = key, raw.Height, raw.Alt
		return decl, declAt(chromeSkips(&decl, raw, layouts), atKey("skipLayouts"))
	}
	if raw.Image != "" || raw.Height != 0 || raw.Alt != "" {
		return decl, fmt.Errorf("%s cannot have image · height · alt — those belong to picture chrome (logo)", decl.kind)
	}
	if raw.Format != "" {
		if decl.kind != soml.ChromePageNumber {
			return decl, declAt(fmt.Errorf("%s cannot have a format — only pageNumber has one", decl.kind), atKey("format"))
		}
		rest := strings.ReplaceAll(strings.Replace(raw.Format, "{n}", "", 1), "{total}", "")
		if strings.Count(raw.Format, "{n}") != 1 || strings.ContainsAny(rest, "{}") {
			return decl, declAt(fmt.Errorf("pageNumber format %q needs {n} exactly once and may use {total} — e.g. \"{n} / {total}\"", raw.Format), atKey("format"))
		}
		decl.format = raw.Format
	}

	roles := make([]string, 0, len(soml.TextRoles()))
	for _, role := range soml.TextRoles() {
		roles = append(roles, string(role))
		if string(role) == raw.Role {
			decl.role = role
		}
	}
	if decl.role == "" {
		if raw.Role == "" {
			return decl, declAt(fmt.Errorf("missing role (available roles: %s)", strings.Join(roles, ", ")), atKey("role"))
		}
		return decl, declAt(fmt.Errorf("unknown role %q (available roles: %s)", raw.Role, strings.Join(roles, ", ")), atKey("role"))
	}
	return decl, declAt(chromeSkips(&decl, raw, layouts), atKey("skipLayouts"))
}

// chromeSkips는 제외 레이아웃 목록을 검사해 선언에 싣는다 — 이 테마의 레이아웃 이름만 받는다.
func chromeSkips(decl *chromeDecl, raw chromeDeclFile, layouts map[string]bool) error {
	if len(raw.SkipLayouts) == 0 {
		return nil
	}
	decl.skip = make(map[soml.SlideLayout]bool, len(raw.SkipLayouts))
	for _, name := range raw.SkipLayouts {
		if !layouts[name] {
			return fmt.Errorf("skipLayouts: %q is not a layout of this theme (layouts in this theme: %s)",
				name, strings.Join(sortedKeys(layouts), ", "))
		}
		decl.skip[soml.SlideLayout(name)] = true
	}
	return nil
}

// sortedKeys는 진단 문구가 실행마다 같도록 이름 집합을 정렬해 돌려준다.
func sortedKeys(set map[string]bool) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// readTokensFile은 tokens.json을 원문 선언으로 읽는다. 모르는 키는 components.json과 같이 에러다
// (`$comment*`만 예외). optional이면 파일이 없어도 된다
// (상속하는 테마 — 부모의 표가 바닥이다).
func readTokensFile(fsys fs.FS, dir string, optional bool) (tokensFile, error) {
	var file tokensFile
	raw, err := fs.ReadFile(fsys, path.Join(dir, "tokens.json"))
	if err != nil {
		if optional && errors.Is(err, fs.ErrNotExist) {
			return file, nil
		}
		return file, fmt.Errorf("cannot read tokens.json: %w", err)
	}
	if err := decodeThemeJSON(raw, path.Join(dir, "tokens.json"), &file); err != nil {
		return file, err
	}
	return file, nil
}

// tokensFromFile은 원문 토큰 선언을 soml.Theme로 눕힌다. 배열 순서를 그대로 옮겨 byte
// 동일성을 지킨다.
func tokensFromFile(file tokensFile, name string) soml.Theme {
	var theme soml.Theme
	theme.Name = name
	for _, c := range file.Color {
		theme.Colors = append(theme.Colors, soml.ColorToken{Name: c.Name, RGB: c.RGB, Slot: c.Slot, Ref: c.Ref})
	}
	for _, f := range file.Font {
		theme.Fonts = append(theme.Fonts, soml.FontToken{
			Name: soml.FontRole(f.Name), Latin: f.Latin, EastAsian: f.EA, Generic: f.Generic, Scheme: f.Scheme,
		})
	}
	for _, s := range file.Space {
		theme.Spaces = append(theme.Spaces, soml.SpaceToken{Name: s.Name, Px: s.Px})
	}
	for _, r := range file.Radius {
		theme.Radii = append(theme.Radii, soml.RadiusToken{Name: r.Name, Px: r.Px})
	}
	for _, s := range file.Shadow {
		// color는 토큰 참조다 (표가 리터럴을 쓰면 PPTX에서 schemeClr 참조가 끊긴다 —
		// 제품 핵심 계약). soml.TokenColor로 감싼다.
		theme.Shadows = append(theme.Shadows, soml.ShadowToken{
			Name: s.Name, Dist: s.Dist, Dir: s.Dir, Blur: s.Blur,
			Color: soml.TokenColor(s.Color), Alpha: s.Alpha,
		})
	}
	if m := file.Motion; m != nil {
		theme.Motion = &soml.MotionTokens{Duration: m.Duration, Stagger: m.Stagger, Delay: m.Delay,
			Transition: soml.SlideTransition(m.Transition), TransitionDuration: m.TransitionDuration}
		if theme.Motion.TransitionDuration == 0 {
			theme.Motion.TransitionDuration = m.Duration
		}
		if theme.Motion.Transition == soml.TransitionNone {
			theme.Motion.Transition = ""
		}
	}
	return theme
}

// readComponentsFile은 components.json을 원문 선언으로 읽는다. 미지원 키는 decodeThemeJSON이
// 경로와 함께 진단한다 (닫힌 어휘 — tokens.json과 같은 규칙). optional이면 파일이 없어도 된다 (readTokensFile과 같은 계약).
func readComponentsFile(fsys fs.FS, dir string, optional bool) (componentsFile, error) {
	var file componentsFile
	raw, err := fs.ReadFile(fsys, path.Join(dir, "components.json"))
	if err != nil {
		if optional && errors.Is(err, fs.ErrNotExist) {
			return file, nil
		}
		return file, fmt.Errorf("cannot read components.json: %w", err)
	}
	if err := decodeThemeJSON(raw, path.Join(dir, "components.json"), &file); err != nil {
		return file, err
	}
	return file, nil
}

// componentsFromFile은 원문 컴포넌트 선언을 캐스케이드 내부 표로 눕힌다. theme는 radius·shadow
// 토큰을 해석하려고 받는다 (tokensFromFile이 먼저 채운 표).
func componentsFromFile(file componentsFile, theme soml.Theme) (components, error) {
	var comps components
	comps.textRoles = map[soml.TextRole]soml.TextStyle{}
	for _, r := range file.Text.Roles {
		style := soml.TextStyle{
			Role: soml.TextRole(r.Name), Font: soml.FontRole(r.Font), Size: r.Size,
			Weight: r.Weight, LineHeight: r.LineHeight,
			Color: soml.TokenColor(r.Color), Align: soml.TextAlign(r.Align),
		}
		if err := checkWeight(fmt.Sprintf("text role %q", r.Name), r.Weight); err != nil {
			return comps, declAt(err, atKey("text"), atKey("roles"), atEntry("name", r.Name), atKey("weight"))
		}
		var typo textPatch
		if err := typographyPatch(&typo, fmt.Sprintf("text role %q", r.Name), r.Tracking, r.Case); err != nil {
			return comps, declAt(err, atKey("text"), atKey("roles"), atEntry("name", r.Name))
		}
		mergeText(&style, typo)
		comps.textRoles[soml.TextRole(r.Name)] = style
	}

	comps.textComponentDefaults = map[string]textPatch{}
	comps.textSlotDefaults = map[string]textPatch{}
	for _, d := range file.Text.ComponentDefaults {
		// 항목은 주인(tag 또는 layout + slot)으로 고른다 — 비어 있는 필드는 "없음"과 같다.
		entry := []declStep{atKey("text"), atKey("componentDefaults"), atEntry("tag", d.Tag, "layout", d.Layout, "slot", d.Slot)}
		var patch textPatch
		if d.Size != nil {
			patch.size = d.Size
		}
		if d.Weight != nil {
			if err := checkWeight(fmt.Sprintf("text.componentDefaults %q", d.key()), *d.Weight); err != nil {
				return comps, declAt(err, append(entry, atKey("weight"))...)
			}
			patch.weight = d.Weight
		}
		if err := typographyPatch(&patch, fmt.Sprintf("text.componentDefaults %q", d.key()), d.Tracking, d.Case); err != nil {
			return comps, declAt(err, entry...)
		}
		if err := fontPatch(&patch, theme, fmt.Sprintf("text.componentDefaults %q", d.key()), d.Font, d.LineHeight); err != nil {
			return comps, declAt(err, entry...)
		}
		if d.Color != nil {
			c, err := themeColor(theme, fmt.Sprintf("text.componentDefaults %q color", d.key()), *d.Color)
			if err != nil {
				return comps, declAt(err, append(entry, atKey("color"))...)
			}
			patch.color = &c
		}
		switch {
		case d.Slot == "" && d.Layout == "":
			if d.Tag == "" {
				return comps, declAt(fmt.Errorf("a text.componentDefaults entry has no owner — use tag, or layout + slot"), entry...)
			}
			comps.textComponentDefaults[d.Tag] = patch
		case d.Tag != "":
			return comps, declAt(fmt.Errorf("text.componentDefaults: tag %q cannot be combined with slot — an entry has one owner", d.Tag), entry...)
		default:
			layout := soml.SlideLayout(d.Layout)
			if _, ok := soml.LayoutSlot(layout, d.Slot); !ok {
				return comps, declAt(fmt.Errorf("text.componentDefaults: slot %q/%q is not in the layout vocabulary (slots of layout %q: %s)",
					d.Layout, d.Slot, d.Layout, strings.Join(soml.SlotNames(layout), ", ")), append(entry, atKey("slot"))...)
			}
			comps.textSlotDefaults[d.key()] = patch
		}
	}

	if m := file.Text.Mark; m != nil && m.Highlight != "" {
		c, err := themeColor(theme, "text.mark highlight", m.Highlight)
		if c.IsGradient() {
			err = fmt.Errorf("text.mark highlight %q cannot be a gradient — a highlight is one color (PPTX a:highlight holds a single color)", m.Highlight)
		}
		if err != nil {
			return comps, declAt(err, atKey("text"), atKey("mark"), atKey("highlight"))
		}
		comps.markHighlight = &c
	}
	if m := file.Text.Mark; m != nil {
		for _, v := range m.Variants {
			entry := []declStep{atKey("text"), atKey("mark"), atKey("variants"), atEntry("name", v.Name)}
			where := fmt.Sprintf("text.mark variant %q", v.Name)
			variant := markVariant{name: v.Name}
			if v.Highlight != "" {
				c, err := themeColor(theme, where+" highlight", v.Highlight)
				if c.IsGradient() {
					err = fmt.Errorf("%s highlight %q cannot be a gradient — a highlight is one color (PPTX a:highlight holds a single color)", where, v.Highlight)
				}
				if err != nil {
					return comps, declAt(err, append(entry, atKey("highlight"))...)
				}
				variant.highlight = &c
			}
			if v.Color != nil {
				c, err := themeColor(theme, where+" color", *v.Color)
				if err != nil {
					return comps, declAt(err, append(entry, atKey("color"))...)
				}
				variant.color = &c
			}
			comps.markVariants = append(comps.markVariants, variant)
		}
	}

	for _, v := range file.Text.Variants {
		var patch textPatch
		if v.Size != nil {
			patch.size = v.Size
		}
		entry := []declStep{atKey("text"), atKey("variants"), atEntry("name", v.Name)}
		if v.Weight != nil {
			if err := checkWeight(fmt.Sprintf("text variant %q", v.Name), *v.Weight); err != nil {
				return comps, declAt(err, append(entry, atKey("weight"))...)
			}
			patch.weight = v.Weight
		}
		if err := typographyPatch(&patch, fmt.Sprintf("text variant %q", v.Name), v.Tracking, v.Case); err != nil {
			return comps, declAt(err, entry...)
		}
		if err := fontPatch(&patch, theme, fmt.Sprintf("text variant %q", v.Name), v.Font, v.LineHeight); err != nil {
			return comps, declAt(err, entry...)
		}
		if v.Color != nil {
			c, err := themeColor(theme, fmt.Sprintf("text variant %q color", v.Name), *v.Color)
			if err != nil {
				return comps, declAt(err, append(entry, atKey("color"))...)
			}
			patch.color = &c
		}
		comps.textVariants = append(comps.textVariants, textVariant{name: v.Name, patch: patch})
	}

	shapeDefault, err := shapePatchFromFile(theme, file.Shape.Default.Fill,
		file.Shape.Default.Border, file.Shape.Default.Radius, "")
	if err != nil {
		return comps, declAt(fmt.Errorf("shape.default: %w", err), atKey("shape"), atKey("default"))
	}
	comps.shapeDefault = shapeDefault
	for _, v := range file.Shape.Variants {
		patch, err := shapeVariantPatchFromFile(theme, v)
		if err != nil {
			return comps, declAt(fmt.Errorf("shape variant %q: %w", v.Name, err), atKey("shape"), atKey("variants"), atEntry("name", v.Name))
		}
		comps.shapeVariants = append(comps.shapeVariants, shapeVariant{name: v.Name, patch: patch})
	}

	for _, v := range file.Image.Variants {
		patch, err := imageVariantPatchFromFile(theme, v)
		if err != nil {
			return comps, declAt(fmt.Errorf("image variant %q: %w", v.Name, err), atKey("image"), atKey("variants"), atEntry("name", v.Name))
		}
		comps.imageVariants = append(comps.imageVariants, imageVariant{name: v.Name, patch: patch})
	}

	cd := file.Connector.Default
	if comps.connectorDefault, err = connectorPatchFromFile(theme, "connector.default", cd.Line, cd.Start, cd.End); err != nil {
		return comps, declAt(err, atKey("connector"), atKey("default"))
	}
	for _, v := range file.Connector.Variants {
		patch, err := connectorPatchFromFile(theme, fmt.Sprintf("connector variant %q", v.Name), v.Line, v.Start, v.End)
		if err != nil {
			return comps, declAt(err, atKey("connector"), atKey("variants"), atEntry("name", v.Name))
		}
		comps.connectorVariants = append(comps.connectorVariants, connectorVariant{name: v.Name, patch: patch})
	}

	table, err := tableComponentsFromFile(file.Table)
	if err != nil {
		return comps, declAt(fmt.Errorf("table: %w", err), atKey("table"))
	}
	comps.table = table

	code, err := codeComponentsFromFile(file.Code, theme)
	if err != nil {
		return comps, declAt(fmt.Errorf("code: %w", err), atKey("code"))
	}
	comps.code = code

	return comps, nil
}

// tableComponentsFromFile은 표 셀 외관 원본을 캐스케이드 내부 표로 눕힌다. cell·header는
// cellPatch로(셀 캐스케이드가 병합할 형태), stripe는 *soml.Fill로 변환한다. 색·테두리 문법은
// shape default과 같은 헬퍼(fillFromString·borderFromString)를 지나 자리마다 다르게 읽히지
// 않는다.
func tableComponentsFromFile(file tableComponentsFile) (tableComponents, error) {
	var table tableComponents
	cell, err := cellPatchFromFile(file.Cell)
	if err != nil {
		return table, declAt(fmt.Errorf("cell: %w", err), atKey("cell"))
	}
	table.cell = cell
	header, err := cellPatchFromFile(file.Header)
	if err != nil {
		return table, declAt(fmt.Errorf("header: %w", err), atKey("header"))
	}
	table.header = header
	if file.Stripe != "" {
		fill, err := fillFromString(file.Stripe)
		if err != nil {
			return table, declAt(fmt.Errorf("stripe: %w", err), atKey("stripe"))
		}
		table.stripe = fill
	}
	return table, nil
}

// cellPatchFromFile은 셀 외관 원본 한 벌을 cellPatch로 눕힌다 — shapePatchFromFile의 셀 판이고
// 규약이 같다: 빈 문자열/nil은 "정하지 않음". color는 토큰 참조로 남긴다 (RGB로 눕히면
// schemeClr 참조가 끊긴다 — soml.Color의 계약). align·anchor는 원본이 열지 않으므로 여기 없다.
func cellPatchFromFile(file cellStyleFile) (cellPatch, error) {
	var patch cellPatch
	if file.Fill != "" {
		fill, err := fillFromString(file.Fill)
		if err != nil {
			return patch, declAt(err, atKey("fill"))
		}
		patch.fill = fill
	}
	if file.Border != "" {
		border, err := borderFromString(file.Border)
		if err != nil {
			return patch, declAt(err, atKey("border"))
		}
		patch.border = border
	}
	if file.Color != "" {
		c := soml.TokenColor(file.Color)
		patch.color = &c
	}
	if file.Weight != nil {
		if err := checkWeight("cell", *file.Weight); err != nil {
			return patch, declAt(err, atKey("weight"))
		}
		patch.weight = file.Weight
	}
	return patch, nil
}

// ── 값 헬퍼 (토큰 참조를 한 줄로 적는 도구) ─────────────────────────────────
//
// 토큰 이름을 받는 이유는 테마의 색·반경·그림자가 전부 토큰 참조여야 하기 때문이다 — 테마가
// 리터럴을 쓰면 PPTX에서 `schemeClr` 참조가 끊겨 그 도형만 테마 색 편집을 따라가지 못한다
// (제품 핵심 계약). 하드코딩 표(옛 theme.go)가 쓰던 도구였고, 그 표가 데이터로 나간 뒤에는
// **파일의 문자열을 패치로 눕히는** 아래 변환기들이 쓴다.
func colorFill(token string) *soml.Fill { return ptr(soml.ColorFill(soml.TokenColor(token))) }

func solidBorder(width float64, token string) *soml.Border {
	return &soml.Border{Width: width, Style: soml.BorderSolid, Color: soml.TokenColor(token)}
}

// radiusToken·shadowToken은 컴포넌트가 가리킨 반경·그림자 이름을 이 테마의 토큰 표에서 찾는다.
// 표에 없는 이름은 에러다 — 같은 이름을 슬라이드에 인라인으로 쓰면 에러인데, 테마에서는 그 필드를
// 비우고 지나가면 반경은 아래 단의 값으로 떨어지고 그림자는 사라져 두 자리의 판정이 갈린다.
func radiusToken(theme soml.Theme, name string) (*soml.Radius, error) {
	token, ok := theme.Radius(name)
	if !ok {
		return nil, fmt.Errorf("unknown radius token %q (available tokens: %s)",
			name, strings.Join(theme.RadiusNames(), ", "))
	}
	return ptr(soml.TokenRadius(name, token.Px)), nil
}

func shadowToken(theme soml.Theme, name string) (*soml.ShadowToken, error) {
	token, ok := theme.Shadow(name)
	if !ok {
		return nil, fmt.Errorf("unknown shadow token %q (available tokens: %s)",
			name, strings.Join(theme.ShadowNames(), ", "))
	}
	return &token, nil
}

// checkWeight는 테마가 적은 굵기가 CSS font-weight의 범위(1~1000)인지 본다. 범위 밖 수치는 웹이
// 선언을 버려 보통 굵기로 그리는데 PPTX는 임계값으로 굵게 켜므로, 두 타깃이 다른 글자를 낸다.
func checkWeight(where string, weight int) error {
	if weight < 1 || weight > 1000 {
		return fmt.Errorf("%s weight %d is out of range — weight is a CSS font-weight from 1 to 1000", where, weight)
	}
	return nil
}

// shapePatchFromFile은 shape default의 문자열 필드를 shapePatch로 눕힌다. 빈 문자열은 "정하지
// 않음"이다. fill/border 색·radius/shadow 토큰 해석은 위 헬퍼(colorFill·solidBorder·
// radiusToken·shadowToken)를 지난다.
func shapePatchFromFile(theme soml.Theme, fill, border, radius, shadow string) (shapePatch, error) {
	var patch shapePatch
	if fill != "" {
		f, err := themeShapeFill(theme, fill)
		if err != nil {
			return patch, declAt(err, atKey("fill"))
		}
		patch.fill = f
	}
	if border != "" {
		b, err := themeBorder(theme, border)
		if err != nil {
			return patch, declAt(err, atKey("border"))
		}
		patch.border = b
	}
	var err error
	if radius != "" {
		if patch.radius, err = radiusToken(theme, radius); err != nil {
			return patch, declAt(err, atKey("radius"))
		}
	}
	if shadow != "" {
		if patch.shadow, err = shadowToken(theme, shadow); err != nil {
			return patch, declAt(err, atKey("shadow"))
		}
	}
	return patch, nil
}

func shapeVariantPatchFromFile(theme soml.Theme, v shapeVariantFile) (shapePatch, error) {
	fill, border, radius, shadow := "", "", "", ""
	if v.Fill != nil {
		fill = *v.Fill
	}
	if v.Border != nil {
		border = *v.Border
	}
	if v.Radius != nil {
		radius = *v.Radius
	}
	if v.Shadow != nil {
		shadow = *v.Shadow
	}
	return shapePatchFromFile(theme, fill, border, radius, shadow)
}

func imageVariantPatchFromFile(theme soml.Theme, v imageVariantFile) (imagePatch, error) {
	var patch imagePatch
	if v.Border != nil {
		b, err := themeBorder(theme, *v.Border)
		if err != nil {
			return patch, declAt(err, atKey("border"))
		}
		patch.border = b
	}
	var err error
	if v.Radius != nil {
		if patch.radius, err = radiusToken(theme, *v.Radius); err != nil {
			return patch, declAt(err, atKey("radius"))
		}
	}
	if v.Shadow != nil {
		if patch.shadow, err = shadowToken(theme, *v.Shadow); err != nil {
			return patch, declAt(err, atKey("shadow"))
		}
	}
	if v.Tint != nil {
		if patch.tint, err = themeTint(theme, *v.Tint); err != nil {
			return patch, declAt(err, atKey("tint"))
		}
	}
	return patch, nil
}

// themeTint는 테마 파일의 `tint`다 — 슬라이드의 `<image tint>`와 같은 함수(imageTint)를 지난다.
func themeTint(theme soml.Theme, raw string) (*soml.Color, error) {
	r := &resolver{theme: theme, tokensOnly: true}
	c, ok := r.imageTint("tint", raw, soml.Span{})
	if err := themeValueErr(r, ok); err != nil {
		return nil, err
	}
	return &c, nil
}

// themeFill · themeBorder · themeColor는 테마 파일의 외관 문자열을 **저자의 값 문법 그대로** 읽는다 —
// 인라인 `fill`·`border`·`color`를 해석하는 같은 함수(resolver)를 지난다.
//
// 같은 함수인 이유: 테마가 `gradient(accent1 accent6)`·`shade(accent1, 20%)`·`4 gradient(accent1 muted)`를
// 쓰려면 그 문법이 테마에서도 같은 뜻이어야 한다. 테마용 축약 파서를 따로 두면 그 파서가 아는 것만
// 테마에 열리고(그라디언트가 그렇게 막혀 있었다), 같은 값이 자리에 따라 다르게 읽힌다. 진단은 파일
// 위치가 없으므로 메시지만 에러로 올린다 — 위치는 호출자가 감싸는 자리 이름이 말한다. 토큰 참조만
// 쓰는지(리터럴 금지)는 이 문법의 몫이 아니라 requireComponentColors의 몫이다.
func themeFill(theme soml.Theme, raw string) (*soml.Fill, error) {
	r := &resolver{theme: theme, tokensOnly: true}
	f, ok := r.fill(soml.Attr{Name: "fill", Value: raw, HasValue: true})
	if err := themeValueErr(r, ok); err != nil {
		return nil, err
	}
	return &f, nil
}

// themeShapeFill은 테마의 도형 채움이다 — 도형 자리라 무늬를 받는다 (shapeFill).
func themeShapeFill(theme soml.Theme, raw string) (*soml.Fill, error) {
	r := &resolver{theme: theme, tokensOnly: true}
	f, ok := r.shapeFill(soml.Attr{Name: "fill", Value: raw, HasValue: true})
	if err := themeValueErr(r, ok); err != nil {
		return nil, err
	}
	return &f, nil
}

func themeBorder(theme soml.Theme, raw string) (*soml.Border, error) {
	r := &resolver{theme: theme, tokensOnly: true}
	b, ok := r.border(soml.Attr{Name: "border", Value: raw, HasValue: true})
	if err := themeValueErr(r, ok); err != nil {
		return nil, err
	}
	return &b, nil
}

func themeColor(theme soml.Theme, where, raw string) (soml.Color, error) {
	r := &resolver{theme: theme, tokensOnly: true}
	c, ok := r.colorValue(where, raw, soml.Span{})
	if err := themeValueErr(r, ok); err != nil {
		return soml.Color{}, err
	}
	return c, nil
}

// themeValueErr는 테마 값 하나를 읽은 resolver의 진단을 에러 하나로 모은다.
func themeValueErr(r *resolver, ok bool) error {
	if len(r.diags) == 0 && ok {
		return nil
	}
	msgs := make([]string, 0, len(r.diags))
	for _, d := range r.diags {
		msgs = append(msgs, d.Message)
	}
	if len(msgs) == 0 {
		msgs = append(msgs, "cannot interpret the value")
	}
	return errors.New(strings.Join(msgs, "; "))
}

// fillFromString은 `none` 또는 색 토큰명을 *soml.Fill로 눕힌다 (colorFill/soml.NoFill과 같은
// 결과). 테마 데이터는 색 **토큰만** 쓴다 (리터럴 금지 — colorFill의 근거).
func fillFromString(s string) (*soml.Fill, error) {
	if s == noneValue {
		return ptr(soml.NoFill()), nil
	}
	return colorFill(s), nil
}

// borderFromString은 `none` 또는 `<굵기> <스타일> <색>` 축약을 *soml.Border로 눕힌다 —
// resolver.border의 값 문법과 같고, `1 solid muted`는 solidBorder(1, "muted")와 같다.
func borderFromString(s string) (*soml.Border, error) {
	if s == noneValue {
		return ptr(soml.NoBorder()), nil
	}
	fields := strings.Fields(s)
	if len(fields) != borderParts {
		return nil, fmt.Errorf("border is %q or three parts `<width> <style> <color>` (%q)", noneValue, s)
	}
	width, ok := parseNumber(fields[0])
	if !ok {
		return nil, fmt.Errorf("border width is not a number (%q)", fields[0])
	}
	style := soml.BorderStyle(fields[1])
	ok = false
	for _, s := range soml.BorderStyles() {
		if s == style {
			ok = true
		}
	}
	if !ok {
		return nil, fmt.Errorf("unknown border style %q", fields[1])
	}
	return &soml.Border{Width: width, Style: style, Color: soml.TokenColor(fields[2])}, nil
}

// readLayoutCSS는 dir/layouts/ 아래 CSS를 두 맵으로 읽는다 — 흐름 배치(`<이름>.css`)와 슬롯
// 영역(`<이름>.slots.css`). 키는 접미를 뗀 레이아웃 이름이다.
//
// 두 맵을 한 번에 읽는 이유는 디렉토리를 한 번만 훑기 때문이고, 파일 내용을 문자열로 나르는
// 이유는 병합의 단위가 **파일**이라는 것이다. 선언과의 대조는 병합 뒤에
// 도는 checkLayoutFiles의 몫이다 — 자식의 `layouts/`만으로는 대조가 성립하지 않는다.
// optional이면 `layouts/`가 없어도 된다 (상속하는 테마 — 부모의 파일이 바닥이다).
func readLayoutCSS(fsys fs.FS, dir string, optional bool) (layouts, slots map[string]string, err error) {
	entries, err := fs.ReadDir(fsys, path.Join(dir, "layouts"))
	if err != nil {
		if optional && errors.Is(err, fs.ErrNotExist) {
			return map[string]string{}, map[string]string{}, nil
		}
		return nil, nil, fmt.Errorf("cannot read layouts/: %w", err)
	}
	layouts, slots = map[string]string{}, map[string]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".css") {
			continue
		}
		raw, err := fs.ReadFile(fsys, path.Join(dir, "layouts", e.Name()))
		if err != nil {
			return nil, nil, fmt.Errorf("cannot read layouts/%s: %w", e.Name(), err)
		}
		// 슬롯 영역 파일을 먼저 가른다 — 흐름 맵에 실으면 `title.slots`라는 존재하지 않는
		// 레이아웃으로 오인해 "선언에 없다" 에러가 난다.
		// BOM은 `<style>`에 인라인되면 첫 선택자의 일부가 되어 첫 규칙을 깨뜨린다.
		raw = trimBOM(raw)
		if name, ok := strings.CutSuffix(e.Name(), ".slots.css"); ok {
			slots[name] = string(raw)
			continue
		}
		layouts[strings.TrimSuffix(e.Name(), ".css")] = string(raw)
	}
	return layouts, slots, nil
}

// checkLayoutFiles는 CSS 파일 집합이 manifest.Layouts 선언과 맞는지 대조한다. 선언과 파일이
// 어긋나면 저자가 오버라이드/구현이 먹었다고 착각하므로 조용히 넘기지 않고 에러다 (닫힌 어휘,
// components.json과 같은 태도). CSS 내용은 여기서 보지 않는다 — 배치·외관 경계 검사는
// theme_lint.go의 몫이고, 빈(주석만) CSS는 허용한다.
//
// 흐름 배치는 **양방향** 대조다 (선언에 있으면 파일이 있어야 하고, 파일이 있으면 선언에
// 있어야 한다). 슬롯 영역은 **단방향**이다 — 슬롯 영역 파일은 선택이므로(슬롯이 없는 canvas는
// 파일이 없어도 된다) "선언됐는데 파일이 없다"는 에러가 아니다. 반대로 선언되지 않은
// 레이아웃의 슬롯 파일(`corp-hero.slots.css`인데 layouts에 corp-hero가 없음)은 오타이므로
// 에러다.
func checkLayoutFiles(manifest themeManifest, layouts, slots map[string]string) error {
	// 선언 → 파일: manifest.Layouts는 순서 있는 슬라이스라 순회가 이미 결정적이다.
	declared := map[string]bool{}
	for _, name := range manifest.Layouts {
		declared[name] = true
		if _, ok := layouts[name]; !ok {
			return fmt.Errorf("theme.json layouts lists %q but layouts/%s.css is missing", name, name)
		}
	}
	// 파일 → 선언: 맵은 순서가 없으므로 정렬해 진단이 결정적이게 한다.
	var undeclared []string
	for name := range layouts {
		if !declared[name] {
			undeclared = append(undeclared, name)
		}
	}
	sort.Strings(undeclared)
	if len(undeclared) > 0 {
		return fmt.Errorf("layouts/%s.css exists but is not declared in theme.json layouts", undeclared[0])
	}
	undeclared = nil
	for name := range slots {
		if !declared[name] {
			undeclared = append(undeclared, name)
		}
	}
	sort.Strings(undeclared)
	if len(undeclared) > 0 {
		return fmt.Errorf("layouts/%s.slots.css exists but theme.json layouts does not declare %q",
			undeclared[0], undeclared[0])
	}
	return nil
}

// loadBuiltinTheme는 내장 테마를 이름으로 읽는다. 내장 파일은 빌드 시점에 고정되므로 로드
// 실패는 프로그래머 오류다 (regexp.MustCompile과 같은 자리) — 호출자가 에러를 다룰 자리가 없고,
// TestBuiltinThemesAreLoadable이 이 불변을 전 테마에서 못 박는다. **이름이 어휘 안인지는
// 호출자가 먼저 본다** (IsBuiltinTheme): 저자가 쓴 이름은 진단이 되어야 하고 panic이 되면 안 된다.
func loadBuiltinTheme(name string) themePackage {
	pkg, err := loadTheme(builtinThemes, path.Join(themeDir, name))
	if err != nil {
		panic(fmt.Sprintf("cannot load built-in theme %q: %v", name, err))
	}
	return pkg
}

// 자간의 범위다 (em). 음수 쪽은 큰 제목을 조이는 자리(−0.02em 안팎)를 넉넉히 덮고, 양수 쪽은
// 키커·라벨의 벌린 글자(0.1~0.2em)를 덮는다. 그 밖은 글자가 겹치거나 단어가 흩어져 읽히지 않는다.
const (
	minTracking = -0.1
	maxTracking = 0.5
)

// typographyPatch는 테마 파일의 `tracking`·`case`를 패치에 얹는다 — 역할·컴포넌트 기본값·
// variant가 같은 함수를 지나 진단이 한 벌이다. owner는 진단의 주어다.
func typographyPatch(patch *textPatch, owner string, tracking *float64, textCase *string) error {
	if tracking != nil {
		if *tracking < minTracking || *tracking > maxTracking {
			return fmt.Errorf("%s tracking %g is out of range — tracking is a multiple of the font size (em) between %g and %g",
				owner, *tracking, minTracking, maxTracking)
		}
		patch.tracking = ptr(*tracking)
	}
	if textCase != nil {
		switch *textCase {
		case string(soml.CaseUpper):
			patch.textCase = ptr(soml.CaseUpper)
		case "none":
			// "none"은 아래 단의 upper를 끈다 — 확정 값으로는 원문 그대로(빈 값)다.
			patch.textCase = ptr(soml.TextCase(""))
		default:
			return fmt.Errorf("%s case %q is unknown (available values: upper, none)", owner, *textCase)
		}
	}
	return nil
}

// fontPatch는 컴포넌트 기본값 · variant의 글꼴과 줄높이를 패치에 싣는다.
//
// 글꼴은 **이 테마의 토큰 이름**만 받는다 (패밀리 문자열은 에러): 이름으로 남아야 웹은 그 토큰의 CSS
// 변수를, PPTX는 그 토큰의 fontScheme 참조를 낸다 — 패밀리를 직접 적으면 테마 글꼴 편집을 따라가지
// 못하는 글이 생긴다. 토큰 표는 extends 병합이 끝난 것이라 자식이 더한 글꼴도 찾는다. 로드 시점에
// 판정하는 이유는 색과 같다: 그 variant를 쓴 슬라이드가 없어도 틀린 이름이 테마 파일의 자리에서 멈춘다.
//
// 줄높이는 역할과 같은 규칙이다 (0 이하이면 글줄이 보이지 않는다).
func fontPatch(patch *textPatch, theme soml.Theme, owner string, font *string, lineHeight *float64) error {
	if font != nil {
		role := soml.FontRole(*font)
		if _, ok := theme.Font(role); !ok {
			return declAt(fmt.Errorf("%s font %q is not a font token of this theme (this theme: %s)",
				owner, *font, fontRoleList(themeFontNames(theme))), atKey("font"))
		}
		patch.font = &role
	}
	if lineHeight != nil {
		if *lineHeight <= 0 {
			return declAt(fmt.Errorf("%s lineHeight %g must be greater than 0 — lineHeight is a multiple of the font size",
				owner, *lineHeight), atKey("lineHeight"))
		}
		patch.lineHeight = ptr(*lineHeight)
	}
	return nil
}
