# 외관 속성

외관은 **스키마에서 양 타깃으로 순방향 컴파일된다**. 저자가 쓴 속성은
`core.Resolve`가 한 번만 해석해 확정하고, 웹과 PPTX 렌더러는 그 확정 값만 읽는다 —
computed style 역추론은 없다. 이 문서는 지금 구현된 외관 속성의 살아 있는 매핑 표다.

**속성과 어휘는 엔진의 것이고, 값은 테마의 것이다.** 아래 표에 적힌 수치·색은 기본 테마
`minimal`의 값이다 — 다른 내장 테마(`editorial`·`ink`)는 같은 어휘에 다른 값을 담는다
([테마 고르기·만들기](../guides/theming.md)).

## 배치는 외관이 아니다

SOML에는 선언 채널이 **둘**이다: 이 페이지가 담는 **외관 채널**(색·폰트·크기·
정렬)과 [레이아웃 태그](soml/layout.md)가 담는 **배치 채널**(흐름·간격·크기·자리). 한
요소가 두 채널을 함께 쓰는 것은 정상이다 — `<p grow="1" size="30">`은 배치와 외관을 동시에
적은 것이고, 두 채널이 서로를 모르는 것이 이 언어의 경계다.

경계가 지켜지는 자리 세 곳:

- **`variant`는 배치를 담지 않는다.** variant는 외관 번들이므로 그 안에 `gap`이나 `grow`가
  들어오지 않는다 — 테마가 배치를 소유하는 자리는 1층 레이아웃(표준 레이아웃 카탈로그)이다. 그래서 배치 속성에는 **캐스케이드가 없다**: 저자가 요소에 적은 값이
  곧 확정 값이다.
- **`style` 탈출구는 배치 전용이다.** 외관 선언(색·테두리)을 쓰면 웹 전용이 되고 경고가
  붙는다 ([레이아웃 태그](soml/layout.md)의 `style` 절).
- **배치는 좌표로 구워지고 외관은 참조로 남는다.** 색·폰트 토큰은 PPTX 테마 파트를 참조해
  편집을 따라가지만, 배치는 지오메트리 패스가 잰 절대 좌표가 되어 산출물에 남는다 (아래
  공간 토큰 절).

## 캐스케이드 — 해석 순서

외관은 4단 캐스케이드로 확정된다:

```
인라인 속성 > [리스트 컨테이너의 외관] > variant > 컴포넌트 기본값 > 역할 기본값 · 테마 토큰
```

대괄호 단은 `<li>`에만 있다 — 아래 "리스트 컨테이너의 외관" 절.

- **역할 기본값**이 완전한 외관을 바닥에 깔고, 위 세 단은 **부분 패치**로 낮은 단부터
  얹힌다 — 단이 정하지 않은 필드는 아래 단의 값이 남는다. `<text role="caption"
  size="20">`은 caption의 기본값(18px, muted, …) 위에 인라인 `size="20"`만 덮어쓴 것이다.
- **컴포넌트 기본값 단은 태그별**이다: `<h3>`은 크기 28, `<blockquote>`는 색 `muted`,
  나머지 태그와 `<text>`는 빈 패치다 — 그래서 `<p>` ≡ `<text role="body">` 등가가 깊은
  비교로 성립한다 ([텍스트 서브셋](soml/text-subset.md)의 등가 표).
- **슬롯에 놓인 요소는 그 자리의 기본값을 하나 더 받는다** — 같은 단 안에서 태그 기본값 위다.
  크기를 정하는 것이 역할이 아니라 자리인 경우다: 인용 레이아웃의 `quote` 슬롯에 놓인
  `<blockquote>`는 인용 크기(minimal 40px · `fg`)이고, 흐름 슬라이드의 `<blockquote>`는 본문 크기
  그대로다. 내장 테마 셋이 같은 세 자리를 정한다:

  | 레이아웃 / 슬롯 | 기본값 (minimal) | 계약 (세 테마 공통) |
  |---|---|---|
  | `quote` / `quote` | 40px · `fg` | lead(32px) 이상 |
  | `stat` / `value` | 96px · 700 · `accent1` | 제목보다 크다 |
  | `stat` / `label` | 28px · 700 | 본문(24px) 이상 — 숫자를 설명하는 줄이 아래 산문보다 작지 않다 |

  `variant`와 인라인 속성은 자리를 이긴다 (`<blockquote slot="quote" size="48">`).
- **병합은 파싱·해석 시점에 `core.Resolve`에서 한 번 일어나고 타깃 무관이다** — 웹과
  PPTX 렌더러는 확정 값만 읽으므로 캐스케이드 규칙이 렌더러마다 갈라질 수 없다. 인라인
  태그(strong/em …)의 런 스타일은 이 캐스케이드의 재적용이 아니라 블록 확정 스타일의
  상속-복사다.

### 리스트 컨테이너의 외관 — 트리를 한 칸 내려가는 유일한 단

`<ul>`/`<ol>`이 받은 외관 4종(`size`·`color`·`align`·`anchor`)은 **그 목록의 `<li>` 전부가
함께 받는 패치**가 된다.
컨테이너 자신은 확정 텍스트 외관을 갖지 않는다 — 텍스트를 담지 않으므로 소비자가 없다.

```html
<ul size="20" color="muted">   <!-- 컨테이너: 확정 값 없음, 패치의 출처 -->
  <li>하나</li>                 <!-- body 기본값 위에 20px + muted -->
  <li>둘</li>                   <!-- 같은 값 -->
</ul>
```

- **`variant`는 이 단에 들어오지 않는다** — 목록 컨테이너는 `variant`를 받지 않는다. 번들은
  역할을 바꾸는 일이고, 목록의 위계는 등가 표(`<li>` ≡ body)가 정한다.
- **도형 variant가 상속하지 않는 것과 어긋나지 않는다** (아래 절): 여기서 상속이 건너는
  관계는 **닫힌 부모-자식 한 쌍**이다 — `<ul>`의 자식은 `<li>`뿐이고 `<li>`의 부모는
  `<ul>`/`<ol>`뿐이며, 둘은 한 도형·한 텍스트 흐름을 이룬다. 도형 → 자식 텍스트는 그렇지
  않다: 자식이 블록 6종 중 무엇이든 될 수 있고 각자 다른 역할을 가진다.
- 패치는 컨테이너에서 **한 번** 읽힌다 — 항목이 열 개여도 잘못 쓴 색 토큰의 진단은 하나다.

### `variant` — 테마가 이름 붙인 외관 번들

`variant` 속성은 `<text>`와 블록 태그(`h1`~`h3`, `p`, `blockquote`, `pre`), 그리고
[`<shape>`](soml/shape.md)·[`<image>`](soml/image.md)가 받는다. **어휘는 테마 소유이고
표준화하지 않는다**.

**어휘가 세 벌이다** — 텍스트·도형·이미지 variant는 이름 공간이 다르고 서로를 모른다. 표를
합치면 `<image variant="card">`가 도형 번들을 받아 `fill`을 정하려 들고(이미지에 없는 채널이다)
그 값이 조용히 버려진다. 내장 `minimal` 테마:

| 요소 | variant | 담는 것 |
|---|---|---|
| 텍스트 | `kicker` | 크기 18 + 굵기 700 + `accent1` + 자간 0.1em + 대문자 |
| 텍스트 | `lead` | 크기 32 |
| 도형 | `card` | `fill: bg` · `radius: lg` |
| 도형 | `card-header` | `border: none` · `radius: sm` (채움은 정하지 않는 **부분 패치**) |
| 도형 | `card-body` | `fill: bg` |
| 도형 | `card-backdrop` | `fill: none` · `border: 3 solid accent1` · `radius: lg` |
| 도형 | `stat-card` | `border: none` · `shadow: soft` · `radius: lg` |
| 도형 | `badge` | `border: 1 solid accent1` · `radius: lg` |
| 이미지 | `framed` | `border: 1 solid muted` · `radius: md` · `shadow: soft` |

**이미지 어휘에 이름이 하나뿐인 것은 액자가 속성이 아니라 번들이기 때문이다.** `frame` 속성은
없다 — 액자가 뜻하는 세 조각을 **함께** 정하는 것이 번들의 뜻이다 — 저자가 `border`만 쓰면 액자가 아니라 선 하나다.

**도형 variant는 자식 텍스트의 외관을 담지 않는다.** `variant="card-header"`가 그 안의
글자를 굵게 만들지 않는다 — 담게 하면 캐스케이드가 트리를 타고 내려가는 **상속**이 되고,
상속은 한 요소 안에서 끝나는 지금의 병합과 다른 두 번째 메커니즘이다. 카드 제목의 타이포그래피는
자식에 직접 적는다 (`<h3>` 또는 `<text role="heading">`).

**테마에 없는 variant는 에러가 아니라 경고 + 기본 외관 폴백이다** — variant
어휘는 테마의 사유물이라, 다른 테마로 만든 콘텐츠가 이 테마에서 빌드되지 않으면 콘텐츠의
테마 간 이식성이 깨진다. 엄격함이 필요한 곳(CI 등)은 `--strict`가 경고를 에러로 승격한다
([CLI](cli.md)):

```
slides/006_variant.slide:6:16: warning: variant "hero" is not in the theme — continuing with the default appearance (variants in this theme: kicker, lead)
```

문구는 텍스트와 도형이 **같고 나열된 목록만 다르다** — 어느 어휘인지는 목록이 말한다.

`testdata/fixtures/02_text_subset/slides/006_variant.slide`:

```html
<slide id="variant">
  <h2 variant="hero">모르는 variant는 기본 외관으로 폴백한다</h2>
  <text role="body" variant="kicker">KICKER — 작고 굵은 강조색</text>
  <p variant="lead">lead — 본문보다 큰 도입 문단이다.</p>
</slide>
```

값이 없거나 빈 `variant`(`<p variant>`·`variant=""`)는 다른 외관 속성과 같이 에러다 —
"값 없음"은 폴백할 뜻조차 정할 수 없는 형태다.

### 컴포넌트 기본값 — 도형 캐스케이드의 바닥

텍스트는 `role`이 캐스케이드의 바닥을 깔지만 **도형에는 역할이 없다.** 그 자리를 테마의
컴포넌트 기본값이 대신한다:

| 요소 | 기본값 |
|---|---|
| `<shape>` | `fill: surface` · `border: 1 solid muted` · `radius: md` |
| `<image>` | **없음** (빈 패치) |

그래서 `<shape type="rect"/>`만 써도 채움과 테두리가 확정된다. 값이 비어 남으면 채우는 판단이
렌더러로 내려가고, 두 타깃이 서로 다른 값을 채우는 순간 웹과 PPTX가 갈라진다.

- **기본값의 `radius: md`는 `rounded-rect`가 아닌 프리셋에서 조용히 버려진다.** 저자가 인라인
  으로 적은 `radius`는 에러이지만(고칠 수 있으므로 진단이 고칠 방법을 말한다) 테마 기본값에
  같은 진단을 내면 `<shape type="rect"/>`가 무조건 에러가 된다. **그 제약은 도형의 것이다** —
  그림에서 `radius`는 언제나 유효하다 (그림은 프리셋이 아니라 자기 클립을 갖는다, 아래 이미지
  외관 표).
- **이미지 행이 비어 있는 것은 도형과 정면으로 갈라지는 결정이다.** "값이 비면 렌더러가 채우는
  판단을 한다"는 위의 근거가 그림에는 걸리지 않는다 — 채움 없는 도형은 보이지 않지만 그림은
  자기 픽셀을 갖고, 두 타깃의 암묵 기본값도 갈라지지 않는다 (웹 `<img>`와 PPTX `pic`은 둘 다
  장식 없이 그린다). 기본으로 테두리를 두르면 스크린샷·도표에 이중 경계가 생기고 저자가 모든
  그림에 `border="none"`을 적어야 한다. 액자는 `variant="framed"`가 소유한다.
- **`fit`은 이 단에 없다.** 기본값 `contain`은 **언어**가 갖는다 (`soml.DefaultImageFit`) —
  `fit`은 외관 번들이 아니라 그림의 의미이고, 테마를 바꿨을 때 얼굴이 잘리기 시작하면 안 된다.
  `<p>` ≡ `<text role="body">` 등가가 테마가 아니라 언어에 있는 것과 같은 자리의 결정이다.

## 텍스트 역할 5종

역할은 캐스케이드의 바닥이다 — 크기·굵기·줄높이·색·폰트 기본값의 묶음. 값의 출처는 테마
패키지의 `components.json`이고, **아래 값은 `minimal`의 것**이다
([테마 패키지](theme.md) · [테마 고르기·만들기](../guides/theming.md)):

| 역할 | 크기(px) | 굵기 | 줄높이 | 색 | 폰트 토큰 | 대응 블록 태그 |
|---|---|---|---|---|---|---|
| `title` | 56 | 700 | 1.2 | `fg` | `heading` | `<h1>` |
| `heading` | 36 | 700 | 1.3 | `fg` | `heading` | `<h2>` `<h3>` |
| `body` | 24 | 400 | 1.5 | `fg` | `body` | `<p>` `<blockquote>` `<li>` |
| `caption` | 18 | 400 | 1.4 | `muted` | `body` | 없음 — `<text role="caption">`만 |
| `code` | 20 | 400 | 1.5 | `fg` | `mono` | `<pre>` |

수치의 근거는 수직 리듬이다: 본문 24px × 줄높이 1.5 = 36px이고, 스테이지 높이 720px은
정확히 본문 20줄이다.

**역할 5종의 이름은 모든 테마가 갖고**(로더가 요구한다) **본문 값은 세 테마에서 같다**
(24px · 1.5 — 위 리듬이 제품의 사실이기 때문이다). 테마가 가르는 것은 제목 위계와 폰트다:

| 역할 | `minimal` | `editorial` | `ink` |
|---|---|---|---|
| `title` | 56px / 700 / 산세리프 | 60px / 400 / **세리프** | 52px / 600 / 산세리프 |
| `heading` | 36px / 700 | 32px / 700 / **세리프** | 34px / 600 |
| `body`·`caption`·`code` | 24 · 18 · 20px | 같다 | 같다 |

### 자간과 대소문자 — 테마의 타이포그래피

`components.json`의 역할 · 컴포넌트 기본값 · variant는 크기 · 굵기 · 색과 함께 두 필드를 더 받는다.
**저자 속성은 없다** — 덱의 모든 키커가 같은 자간 · 같은 대소문자여야 키커로 읽히므로, 원고에는
`variant` 이름만 남는다.

| 필드 | 값 | 뜻 |
|---|---|---|
| `tracking` | −0.1 ~ 0.5 (글자 크기의 배수, em) | 자간 — 정하지 않으면 0 |
| `case` | `upper` · `none` | 표시 대소문자 — `none`은 아래 단의 `upper`를 끈다 |

```json
{ "name": "kicker", "size": 18, "weight": 700, "color": "accent1", "tracking": 0.1, "case": "upper" }
```

- **대문자는 표시 속성이다.** 두 산출물의 글자 데이터는 저자가 쓴 대소문자 그대로이고, 대문자는
  웹의 `text-transform`과 PPTX의 `cap="all"`이 보여 준다. 그래서 PowerPoint에서 글을 고치면 원문
  대소문자로 편집되고, `case`가 없는 테마로 갈면 대문자가 사라진다.
- 범위 밖의 자간과 모르는 대소문자는 테마 로드 에러다:
  `text variant "kicker" tracking 0.8 is out of range — tracking is a multiple of the font size (em) between -0.1 and 0.5` ·
  `text variant "kicker" case "lower" is unknown (available values: upper, none)`.

### 글꼴과 줄높이 — 역할을 바꾸지 않고 서체를 바꾼다

역할이 정하는 글꼴(`font`)과 줄높이(`lineHeight`)는 `components.json`의 **variant와 컴포넌트 기본값**(태그
기본값 · 슬롯 기본값)도 정할 수 있다. 역할은 그대로다 — 고정폭 키커는 여전히 자기 역할의 크기 · 굵기
규칙 위에 있고, 테마가 정하지 않은 필드는 아래 단의 값이 남는다. 저자 속성은 없다.

| 필드 | 값 | 뜻 |
|---|---|---|
| `font` | 이 테마의 폰트 토큰 이름 (`heading` · `body` · `mono` · 테마가 더한 이름) | 서체 — 패밀리 문자열이 아니라 토큰 이름이다 |
| `lineHeight` | 0보다 큰 수 (글자 크기의 배수) | 줄높이 — 역할의 줄높이를 덮는다 |

```json
"componentDefaults": [
  { "layout": "stat", "slot": "value", "font": "heading", "size": 96, "weight": 700, "color": "accent1", "lineHeight": 1.0 }
],
"variants": [
  { "name": "kicker", "font": "mono", "size": 18, "weight": 700, "color": "accent1", "tracking": 0.1, "case": "upper" },
  { "name": "dense",  "lineHeight": 1.1 }
]
```

- **글꼴은 참조로 남는다.** 웹은 그 토큰의 CSS 변수(`var(--balpyo-font-mono)`)를 받고, PPTX는 역할의
  글꼴과 같은 길을 지난다 — `major`/`minor` 자리가 있는 토큰은 테마 글꼴 참조(`+mj-lt` · `+mn-lt`),
  자리가 없는 토큰(`mono`)은 그 토큰의 `latin` · `ea` typeface다. 어느 쪽이든 편집 가능한 글자다.
- **줄높이도 역할과 같다.** 웹은 `line-height` 배수, PPTX는 크기 × 배수의 절대 줄간격(`a:spcPts`)이다.
- 우선순위는 위 캐스케이드 그대로다: 역할 < 태그 기본값 < 슬롯 기본값 < variant. 인라인 글꼴 · 줄높이
  속성은 없으므로 variant가 가장 높은 단이다.
- 없는 폰트 이름과 0 이하의 줄높이는 테마 로드 에러다 (그 variant를 쓴 슬라이드가 없어도):
  `text variant "kicker" font "display" is not a font token of this theme (this theme: heading, body, mono)` ·
  `text variant "tight" lineHeight 0 must be greater than 0 — lineHeight is a multiple of the font size`.

### 형광펜과 mark variant

같은 `text` 절의 `mark`는 [`<mark>`](soml/text-subset.md)의 형광펜이다. `highlight`는 기본 형광펜 색 하나(토큰 ·
변형, 그라디언트는 에러다: PPTX `a:highlight`가 색 하나만 담는다)이고, `variants`는 **이름 붙은 형광펜**이다 —
원고는 `<mark variant="callout">`으로 고른다.

| 필드 | 값 | 뜻 |
|---|---|---|
| `name` | 이름 | `<mark variant="…">`가 고르는 이름 |
| `highlight` | 단색 토큰 참조 (변형 포함) | 면 색 — 정하지 않으면 `text.mark.highlight` |
| `color` | 토큰 참조 | 면 위의 글자색 — 정하지 않으면 감싼 텍스트의 색 |

```json
"text": {
  "mark": {
    "highlight": "tint(accent4, 75%)",
    "variants": [
      { "name": "callout",  "highlight": "accent1", "color": "bg" },
      { "name": "critical", "highlight": "accent5", "color": "bg" }
    ]
  },
  "roles": [ … ]
}
```

```xml
<h1>Emphasis <mark variant="callout">callout</mark></h1>
```

- **면과 글자색은 런의 성질이다.** 웹은 `<mark>` 자신의 `background-color` · `color`, PPTX는 런마다
  `a:highlight` · `a:solidFill`이고 둘 다 토큰 참조(`var(--balpyo-color-accent1)` / `a:schemeClr`)로 남는다 —
  테마를 바꾸면 색이 따라 바뀐다. 안의 런(`<strong>` …)은 같은 면 · 글자색을 물려받고, 문장이 두 줄로
  접히면 면도 글자와 함께 흐른다.
- **여백 · 둥근 모서리는 없다.** PPTX 런 형광펜은 글자 칸 그대로의 사각형이라, 그 값은 웹에서만 보인다.
  한 벌에 `pad` 같은 키를 적으면 모르는 키 에러다. 면을 낱말에서 띄우려면 원고가 면 안 양 끝에 `&#160;`을
  적는다 — 글자이므로 두 타깃 모두 면 안에 그린다.
- 내장 테마 셋(minimal · editorial · ink)은 `callout`(면 `accent1`, 글자 `bg`)을 정한다.
- 모르는 이름은 다른 `variant`처럼 **경고 + 기본 형광펜으로 계속**이다 (형광펜 variant 표를 나열한다):
  `variant "calout" is not in the theme (did you mean "callout"?) — continuing with the default appearance (variants in this theme: callout, critical)`.
- 틀린 색은 테마 로드 에러이고 `components.json` 안의 자리를 가리킨다:
  `text.mark variant "c" highlight "gradient(accent1 accent2)" cannot be a gradient — a highlight is one color (PPTX a:highlight holds a single color)` ·
  `text.mark variant "c" highlight: color token "acent1" is not in the theme — did you mean "accent1"?`.

## 토큰 색은 참조로 남는다 — 제품의 핵심 계약

`color="accent1"`·`fill="surface"` 같은 토큰 색은 해석 후에도 **토큰 이름으로** 남고,
렌더러가 RGB로 눕히지 않는다:

- **웹**: 요소는 `color: var(--balpyo-color-accent1)`을 받고, 토큰의 실제 RGB는 테마 층
  (`@layer balpyo.theme`)의 `:root` 선언 **한 곳**에만 나온다. 변수 하나를 바꾸면 그
  토큰을 쓴 모든 요소가 따라온다.
- **PPTX**: 도형은 `<a:schemeClr val="accent1"/>` 참조를 받고, 실제 RGB는 테마 파트
  (`ppt/theme/theme1.xml`의 clrScheme) 한 곳에만 나온다. 그래서 **내보낸 파일이
  PowerPoint의 테마 색 편집을 따라간다** — 사용자가 PowerPoint에서 강조색을 바꾸면
  덱의 모든 강조색 글자가 함께 바뀐다.

**리터럴 색은 반대다.** `fill="#0F65F9"`는 산출 PPTX에서 `<a:srgbClr val="0F65F9"/>`가 되고,
그것이 **정상이다** — 리터럴은 테마 참조가 아니라는 사실이 값의 형태에 그대로 보여야 한다.
차이가 나타나는 자리는 하나뿐이다: **PowerPoint에서 디자인 탭의 테마 색을 바꾸면 토큰으로
칠한 도형만 따라오고 리터럴로 칠한 도형은 그대로 남는다.** 같은 RGB를 토큰으로 쓴 도형과
리터럴로 쓴 도형이 그 순간 갈라지는 것이 **이 제품이 토큰을 권하는 공식적인 이유**다.

토큰을 어느 지점에서든 리터럴 RGB로 눕히면 이 참조를 복원할 방법이 없다. 그래서 해석된
색은 토큰 참조와 리터럴 두 상태를 구분해 담고, 토큰으로 쓴 색은 PPTX에서 끝까지
`schemeClr` 참조로 나간다 (`srgbClr`로 나가는 것은 저자가 적은 리터럴뿐이다). 폰트 토큰도 같은
구조다 — `heading`/`body`는 fontScheme의 major/minor 참조(`+mj-lt`/`+mn-lt`)로 나가 테마 폰트
변경을 따라가고, `mono`만 fontScheme에 세 번째 자리가 없어 리터럴 typeface로 나간다.

자동 검사가 볼 수 있는 것은 "XML에 참조가 남았다"까지다. **실제로 따라오는지는 사람이
PowerPoint에서 확인한다**.

## 매핑 표

텍스트 외관 속성의 확정 값 기준 대응:

| 속성 | 확정 값 | 웹 (CSS) | PPTX (OOXML) |
|---|---|---|---|
| `role` | 역할 이름 | 별도 출력 없음 — 기본값이 아래 값들에 녹는다 | 별도 출력 없음 (동일) |
| `variant` | 테마 패치 | 별도 출력 없음 — 패치가 확정 값에 녹는다 | 별도 출력 없음 (동일) |
| `size` | 논리 px 수치 | `font-size: <px>px` | `a:rPr@sz` = px × 0.75 × 100 (1/100 pt) |
| (역할에서) 굵기 | CSS font-weight 수치 | `font-weight: <n>` | `a:rPr@b` — 600 이상이면 `1` |
| (역할에서) 줄높이 | 폰트 크기 배수 | `line-height: <배수>` | `a:lnSpc/a:spcPts@val` = 배수 × px × 0.75 × 100 — 배수(`spcPct`)는 폰트 메트릭을 타서 CSS `line-height`와 다르게 풀리므로 절대값으로 낸다 |
| (역할에서) 폰트 | 폰트 토큰 이름 | `font-family: var(--balpyo-font-<토큰>)` | `a:latin`/`a:ea` 테마 참조 (`+mj-lt`·`+mj-ea` / `+mn-lt`·`+mn-ea`), mono는 리터럴 typeface |
| (테마에서) 자간 | 글자 크기 배수 (em) | `letter-spacing: <배수>em` | `a:rPr@spc` = 배수 × px × 0.75 × 100 (1/100 pt — 런의 크기 기준) |
| (테마에서) 대소문자 | `upper` | `text-transform: uppercase` | `a:rPr@cap="all"` — 원문은 그대로 |
| `color` (토큰) | 토큰 이름 | `color: var(--balpyo-color-<토큰>)` | `a:solidFill/a:schemeClr@val` = 토큰의 Ref |
| `color` (리터럴) | 대문자 6자리 hex | `color: #RRGGBB` | `a:solidFill/a:srgbClr@val="RRGGBB"` |
| `color` (변형) | 밑색 + shade/tint/alpha | `color: hsl(from …)` · alpha는 `color-mix(…)` (밑색 var()/#hex 유지) | `a:solidFill/…Clr` + `a:lumMod`/`a:lumOff`/`a:alpha` |
| `color` (그라디언트) | 스톱 목록 + 각도 | `background-image: linear-gradient(…)` + `background-clip: text` + `color: transparent` | `a:rPr/a:gradFill` (스톱마다 `a:gs`) |
| `align` | 논리 이름 | `text-align: start\|center\|end\|justify` | `a:pPr@algn` = `l`\|`ctr`\|`r`\|`just` |
| `anchor` | `top` `center` `bottom` | (부모 도형의) `justify-content: start\|center\|end` | (부모 도형의) `a:bodyPr@anchor` = `t`\|`ctr`\|`b` |

- OOXML `algn`의 `l`/`r`은 물리 이름처럼 보이지만 문단 방향(RTL)에 따라 뜻이 뒤집히는
  **논리 값**이다 — SOML이 `start`/`end`를 쓰는 이유와 정확히 짝이 맞는다. `anchor`가
  반대로 **물리 이름**(`top`/`bottom`)인 것도 같은 기준이다: 세로축은 문단 방향으로 뒤집히지
  않으므로 논리 이름을 쓸 근거가 없다.
- **`anchor`는 뜻이 보이는 자리가 [도형 안](soml/shape.md)뿐이다.** 확정 값은 텍스트가 갖지만
  선언이 나가는 자리는 **부모 도형**이다 (웹은 도형 div의 flex 정렬, PPTX는 도형 `bodyPr`) —
  둘 다 박스에 하나뿐이라 도형의 앵커는 **첫 자식이 정한다.** 슬라이드 직속 텍스트 박스에서는
  선언이 아예 나가지 않는다: 잰 rect가 곧 내용 크기라 세로로 움직일 여백이 없다.
- 확정 값은 요소의 인라인 `style` 속성으로 나간다 — cascade layer 위에 있으므로 저자
  CSS가 외관을 덮지 못한다.

### 도형 외관 (단색)

[`<shape>`](soml/shape.md)의 외관 8종이다. **정하지 않은 속성은 선언을 하나도 내지 않는다** —
`shadow`·`opacity`·`rotate`·`flip`의 미지정은 두 타깃의 암묵 기본값이 같아 렌더러가 채울
판단이 없다.

| 속성 | 확정 값 | 웹 (생성 CSS) | PPTX (OOXML) |
|---|---|---|---|
| `fill` (토큰) | 토큰 이름 | 그림 svg의 `fill: var(--balpyo-color-<토큰>)` | `a:solidFill/a:schemeClr@val` |
| `fill` (리터럴) | hex | `fill: #RRGGBB` | `a:solidFill/a:srgbClr@val` |
| `fill` (변형) | 밑색 + shade/tint/alpha | `fill: hsl(from …)` · alpha는 `color-mix(…)` | `a:solidFill/…Clr` + `a:lumMod`/`a:lumOff`/`a:alpha` |
| `fill` (그라디언트) | 스톱 목록 + 각도 | 그림 svg의 `<defs><linearGradient>` + `fill: url(#…)` | `a:gradFill/a:gsLst` (스톱마다 `a:gs pos`) + `a:lin@ang` |
| `fill="none"` | `none` 상태 | `fill: none` | `a:noFill` |
| `border` (굵기) | 논리 px | `stroke-width: <px>px` | `a:ln@w` = px × 9525 (EMU) |
| `border` (색) | 색 | `stroke: var(…)` 또는 `#RRGGBB` | `a:ln/a:solidFill/…Clr` |
| `border` (스타일) | `solid` `dashed` `dotted` | `stroke-dasharray` — 4:3 / 1:3 (굵기 배수) | `a:prstDash@val` = `solid`·**`dash`**·**`dot`** |
| `border` (그라디언트) | `<굵기> gradient(…)` 2조각 | 그림 svg의 `<linearGradient>` + `stroke: url(#…)` | `a:ln/a:gradFill` (+ `a:prstDash="solid"`) |
| `border="none"` | `none` 상태 | `stroke: none` | `a:ln/a:noFill` |
| `radius` | 토큰 이름 + px | SVG `<rect rx="<px>">` (기하 속성) | `prstGeom/avLst`의 `adj` = 100000 × radius ÷ min(w,h) |
| `shadow` | 토큰 항목 그대로 | `filter: drop-shadow(var(--balpyo-shadow-<토큰>))` | `a:effectLst/a:outerShdw` (dist·dir·blurRad + 색 + `rotWithShape="1"`) |
| `opacity` | 0~1 실수 | 그림 svg의 `opacity` | 채움·선·그림자 **색 안의** `a:alpha@val` (100000분율) |
| `rotate` | 각도 | 박스 div의 `transform: rotate(<deg>deg)` | `a:xfrm@rot` = 각도 × 60000 (한 바퀴로 정규화) |
| `flip` | `h` `v` `hv` | 그림 svg의 `transform: scaleX(-1)` 등 | `a:xfrm@flipH`/`@flipV` |

- **선언이 박스(div)와 그림(svg)으로 갈라지는 기준은 OOXML의 자리다**: `rotate`는
  `xfrm@rot`이 텍스트까지 함께 돌리므로 박스, `flip`은 `flipH`가 글자를 뒤집지 않으므로
  그림, `opacity`는 알파가 `solidFill` 안에 있으므로 그림이다.
- **`border` 스타일 이름은 CSS 쪽이고 파선 수치가 두 타깃을 잇는다.** 어휘가
  `dashed`/`dotted`인 것은 축약 자체가 CSS `border`의 표기이기 때문이고, OOXML로는
  `dash`/`dot`으로 간다 — CSS `border-style: dashed`의 패턴은 UA가 정하므로 이름을 옮길 수
  없고 **수치(`prstDash`의 비율 4:3·1:3)를 웹이 `stroke-dasharray`로 내는 것**이 두 타깃이
  같은 간격을 갖는 유일한 길이다. 어휘를 셋으로 닫은 기준은 `prstDash`에 대응이 있는 것만이다
  (`double`/`groove`는 PPTX에서 조용히 실선이 된다).
- **`radius`는 웹에서도 확정 수치로 나간다** (토큰 변수 참조가 아니다). SVG 기하 속성(`rx`)은
  커스텀 프로퍼티를 이식성 있게 참조할 수 없고, 무엇보다 **OOXML에도 반경 테마 개념이 없어**
  두 타깃이 같은 방식으로 값을 굽는다 (아래 토큰 표).
- **`shadow`의 색만 참조로 남는다**: 웹은
  `color-mix(in srgb, var(--balpyo-color-fg) 15%, transparent)`, PPTX는 `outerShdw` 안의
  `schemeClr` + `alpha`다. rgba로 눕히면 그 도형의 그림자만 옛 색으로 남는다.
- **`opacity`는 합성 불투명도가 아니다.** 반투명 도형 안의 글자는 또렷하다 — 웹은 선언이 그림
  svg에 걸려 자식 텍스트를 건드리지 않고, PPTX는 알파를 색 안에만 싣는다. 그림자 알파는 도형
  불투명도와 **곱한다** (웹에서 그림자가 그 svg의 필터 결과이므로 함께 흐려진다).

### 그라디언트와 색 변형

그라디언트 3종과 토큰 색 변형의 매핑은 실물 덱의 "디자인된 느낌"의 정체다.
문법은 아래 "값 문법" 절에 있고, 여기서는 두 타깃의 매핑과 그 경계를 적는다.

**그라디언트** — 채움·테두리·텍스트 색이 같은 `gradient(색… [, 각도deg])`와 `radial(색… [, at X% Y%])`를 받는다.

- **각도**: CSS(0deg = 아래→위, 시계방향)를 각 타깃으로 옮긴다. PPTX는
  `a:lin@ang = (css − 90) mod 360 × 60000` (0=왼→오)이라 기본 180deg는 `5400000`(위→아래)이
  된다. 대각 각도는 정사각형이 아닌 박스에서 두 가지 뜻을 가질 수 있어, PPTX의 `a:lin@scaled`가
  웹이 그 그라디언트를 그리는 방식을 따른다:
  - **배경·덮개·텍스트 색**은 웹 CSS `linear-gradient`라 각도가 박스 위의 참 각도이고, PPTX도
    `scaled="0"`(참 각도)이다. 16:9 슬라이드의 `210deg` 띠는 두 타깃에서 같은 방향으로 기운다.
  - **도형 채움·테두리**는 웹 SVG `objectBoundingBox`의 시작·끝 점 벡터라 정사각형에서 잡은 각이
    박스 비율로 늘어나고, PPTX도 `scaled="1"`(같은 상대 좌표)이다. 두 타깃은 서로 일치하지만,
    정사각형이 아닌 도형에서는 같은 각도의 CSS `linear-gradient`보다 기울기가 얕다.

  세로·가로(0/90/180/270deg)는 종횡비와 무관해 두 뜻이 같다.
- **스톱**: 균등 배치다 (n개 → 0, 1/(n−1), …, 1). 토큰 스톱은 PPTX `a:gs/a:schemeClr`,
  웹 `stop-color: var(…)`로 참조를 유지한다.
- **텍스트 색 그라디언트**는 웹에서 `background-clip: text`(배경 그라디언트를 글자 실루엣으로
  자르고 채움을 투명하게), PPTX에서 `a:rPr/a:gradFill`이다.
- **테두리 그라디언트**는 웹에서 SVG `stroke`가 gradient def를 가리키고(CSS `border-image`는
  `border-radius`와 조합되지 않아 엔진이 SVG를 소유한다), PPTX에서 `a:ln` 안의 `a:gradFill`이다.
  축약은 `<굵기> gradient(…)` **2조각**이다 — 그라디언트가 스타일(실선)과 색을 함께 대신한다.
- **스톱의 불투명도**: 스톱은 `색/퍼센트`로 불투명도를 받는다 — `gradient(fg fg/0, 90deg)`는 왼쪽의 `fg`에서 오른쪽의
  투명으로 사라지는 덮개다. 퍼센트는 0~100이고 `%`를 붙이지 않는다 (`fg/40`). 리터럴도 같다 (`#000000/50`).
  확정 값은 `alpha()` 변형과 같다 — PPTX 스톱의 `a:alpha`, 웹 CSS의 `color-mix(…, transparent)`, SVG의
  `stop-opacity`다 (SVG는 미리 곱하지 않은 색으로 보간해 투명을 색에 섞으면 가운데가 회색으로 탁해진다).
  어휘 밖이면 `a gradient stop opacity is a percentage from 0 to 100 without % ("fg/140") — e.g. bg/0 or fg/40`이다.
- **방사형**: `radial(색… [, at X% Y%])` — 첫 색이 중심, 마지막 색이 가장 먼 변이다. 중심은 박스의 비율이고
  생략하면 가운데다. 웹은 `radial-gradient(ellipse farthest-side at X% Y%, …)` · SVG `<radialGradient>`(박스로
  늘어나는 원), PPTX는 `a:path path="circle"` + `a:fillToRect`(중심의 사각형)다. 번짐의 크기는 엔진마다 조금
  다르다. 모서리 광채(`radial(accent4/30 bg/0, at 0% 100%)`)가 흔한 쓰임이다.
- **다중 스톱의 뷰어 소관**: 3색 이상 그라디언트의 OOXML은 스펙대로 `a:gs`를 스톱 수만큼
  내지만, LibreOffice는 다중 스톱 `gradFill`을 근사해 그려 웹과 갈라진다. PowerPoint/Keynote는
  모든 스톱을 그대로 그린다 — 이 갈라짐은 산출물 결함이 아니라 뷰어 소관이다. 그림은
  PowerPoint로 확인한다.

**무늬 채움** — 도형의 `fill`은 `pattern(<무늬> <앞색> <뒷색>)`도 받는다. 빗금 · 격자 · 점 같은 질감을 칠하는 채움이다.
앞색이 선 · 점, 뒷색이 바탕이다. 두 색은 그라디언트 스톱과 같은 문법이라 `/퍼센트`로 불투명도를 받는다.
`pattern(wide-diagonal-up accent5/60 bg/0)`은 바탕이 비치는 붉은 빗금이다.

| 무늬 | 모양 | PPTX `a:pattFill@prst` |
|---|---|---|
| `horizontal` | 가는 가로줄 | `horz` |
| `vertical` | 가는 세로줄 | `vert` |
| `diagonal-up` | 가는 사선 (`/`) | `upDiag` |
| `diagonal-down` | 가는 사선 (`\`) | `dnDiag` |
| `wide-diagonal-up` | 굵은 사선 (`/`) | `wdUpDiag` |
| `wide-diagonal-down` | 굵은 사선 (`\`) | `wdDnDiag` |
| `cross` | 가로세로 격자 | `cross` |
| `diagonal-cross` | 사선 격자 | `diagCross` |
| `dots` | 점 | `pct20` |

- 웹은 SVG `<pattern>`(8×8 px 타일)이고, PPTX는 `a:pattFill`이다. 토큰 색은 `fgClr` · `bgClr`의 `schemeClr`로 남는다.
  PowerPoint의 "패턴 채우기"에서 그대로 고칠 수 있다.
- 도형 `opacity`는 두 색에 함께 걸린다.
- **도형 채움에만 쓴다.** 도형의 `fill`, 테마의 도형 기본값 · variant에 쓸 수 있다. 글자 색 · 테두리 · 연결선 · 표 칸 · 배경에
  쓰면 `color cannot be a pattern ("pattern(dots fg bg)") — pattern(…) is only a shape fill`처럼 그 자리의 이름으로
  진단이 난다.
- 모르는 무늬는 `unknown pattern "zigzag" (available values: horizontal, vertical, diagonal-up, diagonal-down, wide-diagonal-up, wide-diagonal-down, cross, diagonal-cross, dots)`다.
- 무늬의 촘촘함은 엔진마다 다르다. 웹 타일은 무대와 함께 커지고, PowerPoint는 무늬를 화면 픽셀로 그린다.

**색 변형** — `shade`/`tint`/`alpha`는 밑색 하나에 얹혀 참조를 보존한다.

| 변형 | 웹 (CSS) | PPTX (색 요소 자식) |
|---|---|---|
| `shade(색, p%)` 어둡게 | `hsl(from <밑색> h s calc(l * (100−p)/100))` | `a:lumMod val="(100−p)×1000"` |
| `tint(색, p%)` 밝게 | `hsl(from <밑색> h s calc(l * (100−p)/100 + p))` | `a:lumMod val="(100−p)×1000"` + `a:lumOff val="p×1000"` |
| `alpha(색, a)` 투명 | `color-mix(in srgb, transparent, <밑색> (a×100)%)` | `a:alpha val="a×100000"` |

- shade/tint는 두 타깃에서 **같은 식**이다: HSL의 광도 L에 (100−p)%를 곱하고, tint는 p를 더한다.
  PPTX의 `lumMod`/`lumOff`가 그 연산이고(PowerPoint 테마 색의 "어둡게/밝게 p%"), 웹은 같은 식을 CSS 상대
  색 문법으로 쓴다. 색상(H)과 채도(S)는 그대로라 tint는 흰색과 섞은 색보다 선명하다 — `tint(#15803D, 40%)`은
  밝은 초록 `#45E07F`이지 회녹색이 아니다. 두 표기 모두 색을 눕히지 않으므로 **`schemeClr` 참조가 살아
  테마 색 편집을 따라간다.**
- **도형 불투명도(`opacity`)와 변형 `alpha()`가 함께 있으면 곱한다** — 웹은 svg `opacity` ×
  색 알파, PPTX는 그 곱을 색 안의 `a:alpha` 하나로 낸다.

### 이미지 외관

[`<image>`](soml/image.md)의 외관 8종이다. **값 문법은 도형과 같은 함수가 해석하고 갈라지는 것은
값을 싣는 자리뿐이다** — 도형은 SVG 프로퍼티(`stroke`·`rx`)에, 그림은 CSS
(`border-*`·`border-radius`)에 건다. 그림에는 `fill`이 없다 (아래).

| 속성 | 확정 값 | 웹 (`<img>`의 CSS) | PPTX (`p:pic`) |
|---|---|---|---|
| `fit="cover"` | `cover` | `width: 100%` · `height: 100%` · `object-fit: cover` | `a:blipFill/a:srcRect` 크롭 (넘치는 축을 양쪽 절반씩) |
| `fit="contain"` | `contain` | `max-width: 100%` · `max-height: 100%` | 크롭 없음 — 잰 rect가 이미 맞춰진 그림이다 |
| `alt` | 문자열 (생략 ≡ `""`) | `alt` 속성 — **언제나 낸다** | `p:cNvPr@descr` — **값이 있을 때만** 낸다 |
| `border` (굵기) | 논리 px | `border-width: <px>px` | `a:ln@w` = px × 9525 (EMU) |
| `border` (색) | 색 | `border-color: var(…)` 또는 `#RRGGBB` | `a:ln/a:solidFill/…Clr` |
| `border` (스타일) | `solid` `dashed` `dotted` | `border-style: <이름>` — **간격은 UA가 정한다** | `a:prstDash@val` = `solid`·`dash`·`dot` |
| `border="none"` · 미지정 | `none` 상태 · nil | 선언 없음 | `a:ln/a:noFill` (둘이 같은 산출이다) |
| `radius` | 토큰 이름 + px | `border-radius: <px>px` | `prstGeom prst="roundRect"` + `avLst`의 `adj` (도형과 **같은 명세**) |
| `shadow` | 토큰 항목 그대로 | `filter: drop-shadow(var(--balpyo-shadow-<토큰>))` | `a:effectLst/a:outerShdw` |
| `opacity` | 0~1 실수 | `opacity` | **`a:blip/a:alphaModFix@amt`** + 선·그림자 색의 `a:alpha` |
| `rotate` | 각도 | 박스가 아니라 `<img>`의 `transform: rotate(…)` | `a:xfrm@rot` = 각도 × 60000 |
| `flip` | `h` `v` `hv` | 같은 `transform`의 `scale(…)` | `a:xfrm@flipH`/`@flipV` |
| `tint` | 색 토큰 (리터럴 · 함수 불가) | `background-color: var(--balpyo-color-<토큰>)` + 그림 자신의 `mask-image` | `a:blip/a:duotone` — 두 색이 같은 `a:schemeClr` |

- **`tint`는 그림의 알파를 모양으로 남기고 보이는 픽셀을 전부 토큰 색으로 칠한다.** 색이 토큰
  참조로 남으므로 테마를 바꾸거나 장을 뒤집으면(`<slide invert>`) 따라간다 — 단색 로고 · 아이콘이 밝은
  바탕과 어두운 바탕을 오가도 읽히게 하는 속성이다. 자세한 규칙(알파 없는 그림의 경고, 칠한 SVG가 PPTX에서
  대체 PNG를 쓰는 이유)은 [`<image>`](soml/image.md)의 `tint` 절이 소유한다.
- **`alt`의 규칙은 그림만의 것이 아니다.** 빈 값이 여기서만 허용되는 이유와 도형·표에서 이름이
  붙는 자리는 아래 접근성 절이 소유한다.
- **`opacity`가 그림에서는 `alphaModFix`다.** 도형에서 그 효과를 버린 근거는 그것이 도형 안
  **글자까지** 흐리게 한다는 것이었고, 그림에는 담을 글자가 없다 — 그래서 여기서는 CSS
  `opacity`와 정확한 대응이고, 도형의 "색 알파" 규칙이 색 없는 그림에서 가는 자리가 이것이다. 테두리·그림자 색에도 같은 알파가
  실린다 (CSS `opacity`는 테두리를 포함한 요소 전체를 흐리게 하고 `drop-shadow`의 결과도 함께
  흐려진다). 그림자 알파는 도형과 같이 토큰 알파와 **곱한다**.
- **`radius`에는 프리셋 제약이 없다** (도형과 갈라지는 자리다 — 위 컴포넌트 기본값 절). 값
  문법과 조정값 명세는 도형의 `rounded-rect`와 같은 곳에서 나온다: 같은 `radius="md"`가 도형과
  그림에서 다른 모서리로 그려지면 저자는 그 차이를 둘을 나란히 놓고서야 본다.
- **테두리의 위치가 두 타깃에서 다르다.** CSS 테두리는 박스 안쪽(`box-sizing: border-box`),
  OOXML `a:ln`은 경계 중앙이라 PPTX의 그림이 굵기만큼 크게 그려진다 — 보정하지 않는 이유는 잰
  rect가 그대로 `xfrm`이 된다는 계약이고, 1px에서 그 대가는 그림 면적의 4.9%다. 도형에는 이 문제가 없었다 (SVG `stroke`도 경로
  중앙이라 양쪽이 같은 규약이었다).
- **미지정 테두리와 `border="none"`이 같은 산출인 것도 도형과 다르다.** 도형은 컴포넌트
  기본값이 테두리를 채우므로 "해석되지 않았다"가 버그이지만, 이미지 기본값은 비어 있어 nil이
  정상 상태다 — 둘 다 "선 없음"이라는 같은 그림이므로 산출도 같아야 한다.
- **`fill`은 없다.** `fill`의 적용 대상에는 처음부터 image가 없었고, 그림 뒤의 칠이 보이는 자리는
  `contain`의 여백뿐인데 그 여백은 PPTX에서 `pic`의 박스 밖이다 — 받아 놓고 한 타깃에서만 그리는
  속성이 된다.
- **회전과 대칭이 하나의 `transform`을 나눠 쓴다** (도형은 회전을 박스에, 대칭을 그림 svg에
  걸어 선언이 둘이다). 그림은 요소가 하나뿐이라 `transform`의 마지막 선언만 남으므로 커스텀
  프로퍼티 둘로 합성한다: `rotate(…) scale(…)` — 오른쪽이 먼저 적용되므로 "대칭 후 회전"이고
  OOXML `xfrm`(뒤집힌 기하를 `rot`으로 돌린다)과 같은 순서다.

### 인라인 서식 (텍스트 런)

인라인 태그의 확정 런 스타일은 블록 스타일의 상속-복사에 태그별 델타를 얹은 것이다. 웹은 런의 CSS를 **완전
명시**하고 (italic이 아니어도 `font-style: normal`), PPTX 인라인 런의 `a:rPr`도
`i`/`u`까지 전부 명시한다 — 양쪽 다 뷰어/UA 기본값에 기대는 값을 남기지 않는다.

| 태그 | 델타 | 웹 (CSS/태그) | PPTX (OOXML) |
|---|---|---|---|
| `strong` | 굵기 max(부모, 700) | `font-weight: 700` | `a:rPr@b="1"` |
| `em` | 이탤릭 | `font-style: italic` | `a:rPr@i="1"` |
| `code` | mono 폰트 (크기는 부모) | `font-family: var(--balpyo-font-mono)` | `a:latin`/`a:ea` 리터럴 typeface (mono는 fontScheme 슬롯이 없다) |
| `a` | 밑줄 + `accent1` 색 + 링크 | `text-decoration: underline; color: var(--balpyo-color-accent1)` + `<a href>` | `a:rPr@u="sng"` + `schemeClr accent1` + `a:hlinkClick r:id` + 슬라이드 rels의 External 관계 (`#…` 덱 안 링크는 `action="ppaction://hlinksldjump"` + 대상 슬라이드로 가는 내부 관계) |
| `span` | 자기 `color`/`weight`/`size`만 (`size`는 감싼 텍스트 이하) | 해당 선언 | 해당 rPr 속성/채움 |
| `mark` | 형광펜 = 테마의 `text.mark.highlight`, `variant`면 그 한 벌의 면 · 글자색 (안의 런도 물려받는다) | `<mark>` 자신의 `background-color` (+ `color`) (안의 런은 다시 칠하지 않는다 — 알파 있는 색이 겹친다) | 런마다 `a:rPr/a:highlight` + `schemeClr` (+ 변형), 글자색은 `a:solidFill` |
| `br` | 없음 (void) | `<br>` | `a:br` — 문단을 쪼개지 않는다 |

링크 색은 전용 토큰이 아니라 `accent1`이다 — 런의 `schemeClr` 참조와 테마
파트의 `hlink` 슬롯이 같은 토큰 표의 같은 값에서 나온다.

### 코드 하이라이팅 (합성 런)

`<pre lang="…">`의 강조는 저자가 쓴 서식이 아니라 **값 층이 만든 합성 인라인 런**이다
(어휘와 동작은 [텍스트 서브셋](soml/text-subset.md)의 코드 블록 절). 그래서 매핑에 새 줄이 없다 —
위 인라인 서식 표의 `span` 행과 **같은 경로**로 나간다: 웹은 `<span style="color: var(…)">`,
PPTX는 `a:r` + `a:rPr/a:solidFill/a:schemeClr`다.

코드 토큰 종류는 **닫힌 7종**이고, 종류 → 색 토큰 표는 테마의 `components.json` `code` 절이
소유한다. 표는 **부분 패치**다 — 적지 않은 종류는 색이 없어 `<pre>`의 확정 색(역할 `code` →
`fg`)을 그대로 물려받는다.

| 종류 | 무엇 | `minimal`의 색 |
|---|---|---|
| `keyword` | 키워드 (`func`·`return`·`if`) | `accent6` |
| `name` | 이름 — 함수·타입·태그 | `accent1` |
| `attr` | 속성 이름 (XML·JSON의 키) | `accent2` |
| `string` | 문자열 리터럴 | `accent3` |
| `number` | 수치 리터럴 | `accent4` |
| `comment` | 주석 | `muted` |
| `punct` | 구두점 (`{`·`,`·`;`) | **적지 않았다** — `fg`를 물려받는다 |

- 종류가 일곱인 것은 **우리 쪽 경계**다. 토크나이저(Chroma)의 종류는 수백 가지인데 그대로
  열면 테마마다 적을 표가 그만큼 늘고, 적지 않은 테마의 코드가 종류마다 다르게 죽는다.
- 대응은 번호 순서가 아니라 눈으로 고른 것이다 (accent 번호는 위계가 아니다): 주석은
  `muted`로 물러나고, 이름·속성·문자열·숫자가 색상환에서 서로 떨어진 넷을 갖는다.
- **색은 색 토큰 이름만 받는다.** 리터럴 hex나 색 함수를 적으면 테마 로딩이 멈춘다 — 리터럴은
  `schemeClr` 참조를 끊어 PowerPoint의 테마 색 편집이 **코드 블록만 두고 가게** 만든다
  (위 "토큰 색은 참조로 남는다" 절이 코드에도 걸린다는 뜻이다).
- `plain`은 표에 적을 수 **없는** 이름이다 — 색이 없는 자리이므로 테마가 정할 것이 없다
  (공백·연산자·평범한 식별자).
- 같은 절의 `tabSize`(`minimal`은 2)는 값 층이 탭을 펼 때의 칼럼 간격이다. 색이 아니라
  **글자**의 값이므로 `lang`이 없는 `<pre>`에도 걸린다.

**`mono` 토큰의 `ea`는 고정폭 CJK 면이어야 한다.** 고정폭 라틴에 비례폭 CJK를 짝지으면 코드
블록의 한글 주석이 두 엔진에서 다른 폭으로 그려진다 — 측정과 원인은
[계약 밖의 차이](../guides/known-differences.md)의 코드 블록 절에 있다.

### 리스트

들여쓰기·마커 값은 **웹 리스트 CSS 상수(`render/web`)와 한 곳에서 나온다** — PPTX의
`marL`/`indent`가 같은 상수의 EMU 환산(1px = 9525 EMU)이라 두 타깃의 들여쓰기가 갈라질
수 없다. 값 36px은 PowerPoint 1수준 기본(342900 EMU)과 같다.

| 항목 | 값 | 웹 (CSS) | PPTX (OOXML) |
|---|---|---|---|
| 텍스트 들여쓰기 | 36px (`web.ListTextIndent`) | `li { padding-left: 36px }` | `a:pPr@marL="342900"` |
| 마커 내밈 (행잉 인덴트) | 36px (`web.ListMarkerHang`) | `li::before { left: 0 }` | `a:pPr@indent="-342900"` |
| 항목 사이 간격 | 0 (`web.ListItemGap`) | `li { margin: 0 }` — 수직 리듬은 줄높이 소유 | `spcBef`/`spcAft` 없음 |
| `ul` 마커 | `•` 글리프 (`web.ListBulletChar`) | `li::before { content: "•" }` | `a:buChar char="•"` |
| `ol` 마커 | `1.` 형식 | `counter(balpyo-item) "."` (엔진 카운터) | `a:buAutoNum type="arabicPeriod"` |
| 마커 폰트 | li의 확정 폰트 토큰 | `::before`가 li 폰트를 상속 | `a:buFont` = li의 latin typeface (body는 `+mn-lt` 테마 참조) |

마커를 UA `::marker`가 아니라 엔진이 그리는 이유: OOXML은 마커를 `marL+indent` 위치에
왼쪽 정렬로 그리고 뷰어가 그리는 방식이라 바꿀 수 없다 — CSS `::before`가 OOXML 모델을
표현할 수 있으므로 맞추는 쪽은 웹이다. 마커 글리프도 UA의 disc 도형이 아니라 폰트
글리프다 — PPTX `buChar`가 텍스트 폰트로 그리는 것과 같은 곳에서 나와야 마커 모양이
갈라지지 않는다.

## 접근성 — 이름과 읽기 순서

접근성은 외관과 **같은 자리에서** 결정된다: 두 타깃의 그림을 맞추는 일이 산출물 하나를
비교할 수 없는 채널(접근성 트리)로 밀어내기 때문이다. 그림 없이 뜻이 남는 방법이 둘 있다 —
요소의 **이름**(`alt`)과 요소의 **순서**다.

### `alt`은 그림에 이름을 더한다 — 안의 글을 대체하지 않는다

`alt`을 받는 태그는 셋이다 ([`<image>`](soml/image.md)·[`<shape>`](soml/shape.md)·
[`<table>`](soml/table.md)). 같은 속성이지만 **붙는 자리가 셋 다 다르다** — 이름이 붙을 수 있는
요소가 타깃마다 다르기 때문이다.

| 태그 | 이름이 붙는 자리 (웹) | 이름이 붙는 자리 (PPTX) | 안의 내용 |
|---|---|---|---|
| `<image>` | `<img alt="…">` — **언제나 낸다** (빈 값 포함) | `p:pic`의 `p:cNvPr@descr` — 값이 있을 때만 | (없다) |
| `<shape>` | 잉크 `<svg role="img" aria-label="…">` | `p:sp`의 `p:cNvPr@descr` | `<text>`·`<p>`가 **읽히는 글로 남는다** |
| `<table>` | `<table aria-label="…">` | `p:graphicFrame`의 `p:cNvPr@descr` | 셀이 **표로 항해된다** |

- **도형의 이름은 잉크 `<svg>`에 붙고 박스 `<div>`에 붙지 않는다.** 박스의 역할은 `generic`이고
  ARIA는 그 역할에 이름을 금지한다 — 거기에 `aria-label`을 적으면 저자가 쓴 접근성 텍스트가
  스크린 리더에서 **조용히 사라진다**. 이름을 받을 수 있는 요소는 `role="img"`을 가진 그림,
  즉 프리셋 기하를 그리는 svg다.
- **이름 없는 도형의 그림은 장식이다**: 잉크 svg는 `aria-hidden="true"`로 나간다 (프리셋 기하는
  글이 아니므로 읽어 줄 것이 없다). `alt`은 그 판단의 **예외 선언**이고, 두 상태는 배타적이다 —
  `aria-hidden`과 이름이 한 요소에 함께 있으면 어느 쪽이 이기는지가 도구마다 갈린다.
- **표는 `role="img"`도 `<caption>`도 쓰지 않는다.** 앞쪽은 격자를 그림으로 바꿔 셀 항해를
  지우고, 뒤쪽은 **보이는 줄**을 웹에만 더해 두 타깃의 그림을 갈라 놓는다. `aria-label`은
  표를 표로 남긴 채 이름만 얹는 유일한 표기다.
- **`alt`은 캐스케이드 밖이다** (`id`·박스 크기와 같다 — 위 캐스케이드 절). 이름은 이 요소가 이
  덱에서 무엇인가라 테마나 `variant`가 물려줄 수 있는 값이 아니다.
- **빈 값의 뜻이 그림에서만 열려 있다.** `<image alt="">`는 "장식 이미지"라는 뜻이고 그 정의는
  HTML `<img>`의 것이다 (우리가 만든 표기가 아니다). 도형·표에는 그런 표기가 없으므로
  `alt=""`과 값 없는 `alt`은 **에러**이고 진단이 "remove the attribute"라고 말한다 — 이름 없음이 이미
  기본값이라 `alt=""`은 기본값을 어렵게 적는 방법이다 (`wrap="false"`를 막은 것과 같은 기준).

### 읽기 순서는 문서 순서다

스크린 리더와 PowerPoint가 요소를 읽는 순서는 **SOML 파일에 쓴 순서**다. 웹에서는 DOM 순서이고,
PPTX에서는 `spTree`의 도형 순서 — 조립기가 문서를 순회하며 도형을 쌓으므로 둘이 같은 순서다.

**그 순서를 바꾸는 문법은 없다.** [`order`](soml/layout.md)·`at`/`x`/`y`·[`<stack>`](soml/stack.md)은
**시각** 순서와 자리를 바꾸는 채널이고 읽기 순서를 건드리지 않는다. 그래서 `order="2"`를 쓴 카드는
화면에서 오른쪽에 있으면서 먼저 읽힌다.

- **시각 순서와 읽기 순서가 갈라져도 진단을 내지 않는다.** 그 갈라짐이 `order`의 존재 이유이기
  때문이다 — 경고로 두면 `order`를 의도대로 쓴 덱이 `--strict`에서 멈춘다. 시각 순서가 읽는 순서와 같아야 하는 덱에서는
  **문서 순서를 고쳐 쓴다** (그러면 두 순서가 한 곳에서 나온다).
- **`p:sp`의 순서는 z-순서이기도 하다.** 겹침([`<stack>`](soml/stack.md))에서 나중에 쓴 요소가
  위에 그려지는 것과 나중에 읽히는 것이 같은 사실이라, 겹침 순서를 뒤집는 최적화는 읽기 순서를
  함께 뒤집는다 — 그림은 그대로이므로 사람의 눈은 그것을 잡지 못한다. balpyo는
  겹침 순서를 문서 순서 그대로 둔다.

## 내장 테마 `minimal`의 토큰

이 절은 **`minimal`의 값**이다. 이 표가 어느 파일에서 오고 새 테마가 무엇을 채워야 하는지는
[테마 패키지](theme.md)에 있다 (`tokens.json` — 표준 토큰 어휘).

색 토큰 (`--balpyo-color-*` ↔ clrScheme 슬롯):

| 토큰 | RGB | clrScheme 슬롯 | schemeClr 참조 | 흰 바탕 대비 |
|---|---|---|---|---|
| `fg` | `1A1A1A` | `dk1` | `tx1` | 17.4:1 |
| `bg` | `FFFFFF` | `lt1` | `bg1` | — |
| `muted` | `6B7280` | `dk2` | `tx2` | 4.83:1 |
| `surface` | `F3F4F6` | `lt2` | `bg2` | — (면색) |
| `accent1` | `0F65F9` | `accent1` | `accent1` | 4.94:1 |
| `accent2` | `0E8174` | `accent2` | `accent2` | 4.76:1 |
| `accent3` | `15803D` | `accent3` | `accent3` | 5.02:1 |
| `accent4` | `B45309` | `accent4` | `accent4` | 5.02:1 |
| `accent5` | `DC2626` | `accent5` | `accent5` | 4.83:1 |
| `accent6` | `9333EA` | `accent6` | `accent6` | 5.38:1 |

강조색 여섯의 **번호는 위계가 아니다** — 색상환의 이웃 순서이고(파랑 → 청록 → 초록 → 호박 →
빨강 → 보라), 여섯이 한 휘도 띠에 있어 서로 강약이 없다. 위계는 덱이 정한다: 색을 둘이나 셋만
쓰고 각 색에 뜻을 하나씩 준다 (`examples/decks/incident-postmortem`의 표지 주석이 그 예다 —
`accent5`=피해, `accent4`=우리가 늦은 곳, `accent3`=대응). 고른 규칙은
[테마 패키지](theme.md)의 "강조색 여섯의 규칙"에 있다.

`surface`(`F3F4F6`) 위에서는 같은 여섯의 대비가 4.33~4.89로 내려가고 `accent1`은 4.49로
4.5:1을 아주 조금 밑돈다 — 카드 위의 **작은** 글자를 강조색으로 쓸 때 알고 써야 하는 수치다
(큰 제목은 3:1이 기준이므로 여유가 있다).

슬라이드 바탕도 `bg` 토큰에서 나온다 (웹은 `.balpyo-slide { background: var(--balpyo-color-bg) }`,
PPTX는 마스터 배경의 `bg1` 참조).

폰트 토큰 (`--balpyo-font-*` ↔ fontScheme):

| 토큰 | 스택 | fontScheme 슬롯 |
|---|---|---|
| `heading` | Noto Sans, Noto Sans CJK KR, sans-serif | major |
| `body` | Noto Sans, Noto Sans CJK KR, sans-serif | minor |
| `mono` | Noto Sans Mono, Noto Sans Mono CJK KR, monospace | 없음 (리터럴) |

공간 토큰 (`--balpyo-space-*`) — [레이아웃 태그](soml/layout.md)의 `gap`/`pad` 값 어휘다.
값은 **수직 리듬**에서 나온다: 본문 24px, 줄박스 36px을 기준
삼아 6px(리듬의 최소 눈금) 배수로 벌린 사다리다.

| 토큰 | 값(px) | 리듬에서의 자리 | PPTX 슬롯 |
|---|---|---|---|
| `xs` | 6 | ¼ md | **없음** |
| `sm` | 12 | ½ md | **없음** |
| `md` | 24 | 본문 한 글자 (= 웹 기본 스택 간격) | **없음** |
| `lg` | 36 | 본문 줄박스 한 줄 (24 × 1.5) | **없음** |
| `xl` | 48 | 2 md | **없음** |
| `2xl` | 72 | 줄박스 두 줄 | **없음** |

**공간 토큰은 PPTX 테마 파트에 대응 개념이 없는 유일한 토큰이다.** 색 토큰은 clrScheme
슬롯, 폰트 토큰은 fontScheme 슬롯을 갖는데(위 두 표) OOXML 테마에는 공간이 없고, 무엇보다
배치는 지오메트리 패스가 잰 **좌표로 구워져** 산출물에 남는다 — PowerPoint에서 `gap`을
고친다는 것은 도형을 옮긴다는 뜻이므로 참조로 남길 대상이 없다.

웹에서는 색·폰트와 같은 규칙으로 참조가 남는다: `gap="md"`는
`gap: var(--balpyo-space-md)`, `gap="24"`는 `gap: 24px`다 — 같은 24px이지만 테마 참조인지
저자의 리터럴인지가 값에 남는다. 공간 변수는 그것을 참조하는 덱에만 선언된다 — 레이아웃
태그·도형·그림(`gap`/`pad`)이 있거나, 덱이 쓰는 레이아웃의 테마 배치 CSS
(`layouts/*.css`·`*.slots.css`)가 `var(--balpyo-space-*)`를 쓸 때다.

4·8·16·32 같은 2의 거듭제곱 사다리를 쓰지 않은 이유는 36px 줄박스의 약수·배수가 아니어서
여백이 글줄 격자에서 매번 미끄러지기 때문이다. 스테이지 여백(64px)은 아직 이 표 밖에 있다 —
처음 설계에 있던 `slidePadding` 같은 여백 토큰이 생기면 합칠 자리다.

반경 토큰 (`radius` 값 어휘) — 공간 사다리의 최소 눈금(6px)에 얹혀 있다. 카드가 안쪽 여백과
모서리를 나란히 보이므로 두 값이 같은 눈금이어야 한다:

| 토큰 | 값(px) | 공간 사다리에서의 자리 | PPTX 슬롯 |
|---|---|---|---|
| `sm` | 6 | = `xs` | **없음** — OOXML 테마에 반경 개념이 아예 없다 |
| `md` | 12 | = `sm` | **없음** (동일) |
| `lg` | 24 | = `md` | **없음** (동일) |

그림자 토큰 (`shadow` 값 어휘) — 오프셋을 **극좌표**(거리·방향)로 담는 이유는 OOXML이
극좌표이고 방향이 60000분의 1도 정수라, 직교 → 극 변환을 산출 경계에 두면 반올림 손실이
그쪽에 생기기 때문이다 (변환하는 쪽이 웹이다):

| 토큰 | 거리 | 방향 | 번짐 | 색 | PPTX 슬롯 |
|---|---|---|---|---|---|
| `soft` | 4px | 90° (아래) | 16px | `fg` × 알파 0.15 | **v1은 쓰지 않는다** (아래) |

- **반경 토큰에는 PPTX 슬롯이 없다** — 공간 토큰과 같은 처지이지만 이유가 다르다. 공간은
  배치가 좌표로 구워져서 참조할 대상이 없는 것이고, 반경은 **OOXML 테마 파트에 반경이라는
  개념 자체가 없다**: `prstGeom/avLst`의 조정값은 도형마다 구워진다. 그래서 웹도 반경을
  변수 참조가 아니라 확정 수치로 낸다 (두 타깃이 같은 방식으로 굽는다).
- **그림자에는 슬롯이 있지만 v1은 쓰지 않는다.** `fmtScheme/effectStyleLst`가 그 자리인데
  스타일이 **셋뿐**이고 도형이 `style/effectRef`로 하나를 고르는 구조라, 토큰이 셋을 넘는
  순간 "어떤 도형의 그림자가 다른 토큰의 값으로 그려진다"로 무너진다. 그래서 도형마다
  `effectLst/outerShdw`를 직접 낸다 — **그림자의 색만은 참조로 남는다**.
- 그림자를 **수치로 쓸 수 없는** 이유도 여기 있다: CSS `box-shadow`의 4수치와 `outerShdw`의
  파라미터가 1:1이 아니라(번짐 정의가 다르고 `spread`에 대응이 없다) 같은 수치가 두 타깃에서
  다른 그림이 된다. 토큰은 웹에서 변수 참조로, PPTX에서 구운 파라미터로 각자 나간다.

## 값 문법

- 수치는 **단위 없는 논리 스테이지 px** 하나다. `px`·`pt`·`em` 접미사는 에러다.
  외관 수치(`size`)에는 `%`도 에러다 — PPTX 폰트 크기가 절대값이라 상대 크기를 번역할 곳이
  없다. 배치 길이(`gap`·`pad`·`w`/`h`·`basis` …)는 `%`를 받는다: CSS 백분율이 그대로
  브라우저에서 풀리고 그 결과를 지오메트리 패스가 픽셀로 잰다
  ([레이아웃 태그](soml/layout.md)).
- 색은 토큰 이름 또는 `#RRGGBB`/`#RGB` 리터럴이거나, **색 함수** 넷 중 하나다.
  `#RGB`는 CSS 규칙대로 자리를 두 배로 늘려 정규화한다.
  - `gradient(색1 색2 [색3 …] [, <각도>deg])` — 색은 공백 구분·**균등 스톱**이고 인자는
    토큰명/리터럴 단색만 받는다. 각도는 CSS `linear-gradient` 시맨틱(0deg = 아래→위,
    시계방향)이며 생략 시 `180deg`(위→아래)다. 색이 둘 미만이거나 각도가 `<수치>deg`가
    아니면 에러다.
  - `shade(색, <백분율>%)` 어둡게 · `tint(색, <백분율>%)` 밝게 — 백분율은 0 초과 100 이하다.
  - `alpha(색, <0~1>)` 투명도 — 백분율이 아니라 0~1 실수다 (`alpha(fg, 0.6)`).
  - **중첩은 없다** (v1): 함수 인자는 토큰명·리터럴 단색뿐이라 `shade(gradient(…), …)`나
    `gradient(shade(…) …)`는 "color functions cannot be nested" 에러다. 알 수 없는 함수 이름은
    "unknown color function"이다.
- **색 함수도 토큰 참조를 보존한다**: 변형된 토큰 색은 PPTX에서 `schemeClr` + `lumMod`/
  `lumOff`/`alpha`로, 웹에서 `color-mix()`로 나가 밑색의 참조가 살아남는다. 그라디언트
  스톱도 토큰이면 스톱마다 `schemeClr`/`var()`를 유지한다 (아래 매핑 표).

속성별 에러 조건과 진단 메시지는 [`<text>`](soml/text.md)와
[텍스트 서브셋](soml/text-subset.md), 배치 속성은
[레이아웃 태그](soml/layout.md)의 "빌드 에러가 나는 조건"에 있다.
