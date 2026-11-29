# `<define>` — 구조 컴포넌트

**구조 컴포넌트**는 테마(또는 프로젝트)가 정의하는 **새 태그**다. "아이콘 타일 + 라벨 + 설명"처럼
여러 도형과 글을 늘 같은 규칙으로 묶은 단위에 이름을 붙이면, 슬라이드는 그 이름과 인자만 적는다:

```html
<steps>
  <step n="1" label="Write">Author slides in <strong>SOML</strong></step>
  <step n="2" label="Measure">The browser lays every box out</step>
  <step n="3" label="Bake" tone="accent3">PPTX gets the measured rects</step>
</steps>
```

빌드는 이 태그를 **측정 전에** 정의된 기존 어휘(`<col>`·`<shape>`·`<text>` …)로 펼친다. 펼친
결과는 저자가 같은 마크업을 직접 쓴 것과 같아서, 두 타깃 · 지오메트리 패스 · 배치 검사가 컴포넌트를
모른다. PPTX에는 평범한 도형과 텍스트 박스가 남고, 하나하나 PowerPoint에서 따로 선택 · 편집된다.

어휘는 여전히 **닫혀 있다**. 컴포넌트 이름은 이 덱이 쓰는 테마(와 프로젝트)가 **선언한 어휘**가
될 뿐이고, 정의되지 않은 태그 · 정의에 없는 인자 · 빠진 필수 인자는 다른 태그와 같이 `line:col`을
가진 에러다. 테마를 바꾸면 원고는 그대로 두고 구조까지 갈린다 — 2027년 디자인이 타일을 왼쪽에
두기로 하면 정의 파일 하나를 고친다.

## 정의 파일

정의는 `components/` 디렉토리의 `.slide` 파일 하나에 하나씩 둔다. 루트 요소가 `<slide>`가 아니라
`<define>`인 것이 슬라이드와 다른 점이다 (파일의 역할은 확장자가 아니라 루트 요소가 정한다).

```text
themes/acme/
├── theme.json
├── components.json       # 컴포넌트가 쓰는 variant (icon-tile · step-label …)
├── components/
│   ├── step.slide        # <define name="step" …>
│   └── steps.slide       # <define name="steps">
└── assets/icons/…        # 컴포넌트가 theme:으로 쓰는 그림
```

`components/` 바로 아래의 `.slide` 파일만 읽는다. `_`로 시작하는 파일과 하위 디렉토리는 무시한다
(만들다 만 정의를 치워 둘 자리다). 파일 이름은 뜻이 없다 — 컴포넌트는 `name`으로 불린다.

```html
<!-- components/step.slide -->
<define name="step" params="icon label note? tone?"
        description="One step of a process: icon tile, label and the description written inside">
  <col gap="sm" grow="1">
    <stack w="84" h="84">
      <shape type="rounded-rect" variant="icon-tile" w="84" h="84"/>
      <image src="theme:icons/{icon}.png" w="48" at="center" alt="{label}"/>
    </stack>
    <text variant="step-label" color="{tone}">{label}</text>
    <text color="muted"><slot/></text>
    <text role="caption">{note}</text>
  </col>
</define>
```

| 조각 | 규칙 |
|---|---|
| `<define name>` | 덱이 쓰는 태그 이름. 소문자 · 숫자 · 낱개 하이픈이고 글자로 시작한다 (`step`, `icon-tile`). 내장 태그 이름(`row`, `text` …)은 쓸 수 없다. 파일 하나에 정의 하나, 테마 하나에 이름 하나 |
| `description` | 이 컴포넌트가 **무엇에 쓰이는지** 한 줄 (선택). 렌더되지 않고 [`balpyo theme info`](../cli.md#balpyo-theme)가 컴포넌트 줄 아래에 보인다. 테마의 컴포넌트에는 달아 둔다 — 테마를 설치할 때 없으면 경고한다. 빈 값(`description=""`)은 에러 |
| `params` | 공백으로 나눈 인자 이름. 문법은 이름과 같다. 끝에 `?`를 붙이면 **선택 인자**다. 배치 속성과 같은 이름(`grow`, `slot`, `enter` …)은 쓸 수 없다. 인자가 없으면 속성을 아예 생략한다 (`params=""`는 에러) |
| 몸체 | **요소 정확히 하나**. 슬라이드가 담을 수 있는 요소면 무엇이든 되지만 `<note>`와 `<connector>`는 안 된다. 여럿을 묶으려면 `<col>`이나 `<row>`로 감싼다. 몸체는 슬라이드와 **같은 닫힌 어휘**로 검사한다 — 틀린 몸체는 그것을 쓰는 덱마다가 아니라 정의 파일에서 한 번 에러다 |
| `{name}` | 인자를 속성 값이나 글자 안 어디에든 넣는다. 선언하지 않은 `{name}`은 에러이고(선언된 인자를 나열한다), 선언했지만 몸체에 한 번도 쓰지 않은 인자는 경고다. 치환은 **한 번**이다 — 사용처가 넘긴 값 안의 `{…}`는 글자 그대로 남는다. 인자 이름의 문법에 맞지 않는 중괄호(`{ }`, `{Name}`)도 글자 그대로다 |
| 생략한 선택 인자 | 빈 문자열로 치환한다. 단 속성 값 **전체**가 생략한 인자 하나이면 그 속성이 **빠진다** — `color="{tone}"`에서 `tone`을 생략하면 빈 색이 아니라 색을 정하지 않은 것이라, `step-label` variant의 색이 남는다. 글자 안에서는 그냥 비어 있다 (`note`가 없으면 캡션의 글이 없다) |
| `<slot/>` | 많아야 하나. 사용처의 자식이 들어갈 자리다. 아래 [자식](#자식-slot이-정한다) 절 |
| 배치 속성 | 사용처의 배치 속성은 몸체의 뿌리로 간다. 아래 [배치 속성](#배치-속성-놓이는-자리가-정한다) 절 |

### 몸체가 지키는 것

- **컴포넌트 안에서 다른 컴포넌트를 쓸 수 없다.** 펼침은 한 겹이라 순환이 없다. `<steps>`와
  `<step>`은 서로를 모르는 두 정의이고 사용처에서 만난다 (`<steps>`의 `<slot/>`에 `<step>`들이
  들어간다). 정의 안에 적은 컴포넌트 이름은 모르는 태그다.
- **`<image>`는 `<shape>` 안에 들 수 없다** — 슬라이드에서와 같은 규칙이다. 타일 위의 아이콘은
  `<stack>`에 도형과 그림을 겹친다 (위의 예). 테마의 그림은 `theme:<assets/ 아래 경로>`로 쓰므로
  컴포넌트가 자기 아이콘을 함께 실을 수 있다 ([테마 패키지](../theme.md#덱이-쓰는-그림-theme)).
- **색 · 크기는 토큰과 variant로 쓴다.** 정의도 마크업이라, `#RRGGBB` 리터럴은 슬라이드에서처럼
  그 도형을 디자인 시스템 밖으로 뺀다. 부품마다 `variant`(`icon-tile`, `step-label`, `marker`)를 주고
  그 variant를 같은 테마의 `components.json`에 정의한다 — 자식 테마가 정의를 다시 쓰지 않고 색만
  바꿀 수 있다. 인자로 색을 받는다면 토큰 이름(`tone="accent2"`)을 받는다.
- **반복 · 조건은 없다.** 정의는 데이터다 — 치환과 자식 끼우기가 전부다. 반복은 사용처가 자식을
  여러 개 적는 것이고, 변형은 인자를 variant 이름에 넣는 것이다: 위 · 아래로 번갈아 놓는 타임라인은
  `<shape variant="milestone-{side}" …>`에 사용처가 `side="above"` · `side="below"`를 적고, 테마가
  `milestone-above` · `milestone-below`를 정의한다.

## 사용처

사용처는 컴포넌트 이름을 태그로, 인자를 속성으로 적는다.

| 속성 | 규칙 |
|---|---|
| 필수 인자 | 빠지면 에러 — 무엇을 적어야 하는지와 정의의 자리를 말한다 |
| 선택 인자 (`?`) | 생략할 수 있다 (위의 치환 규칙) |
| 값 없는 인자 (`<step label>`) | 에러 — 인자는 값을 받는다 |
| 정의에 없는 속성 | 에러 — 받는 속성(인자 다음에 배치 속성)을 나열하고 오타면 후보를 말한다 |
| 배치 속성 | 몸체의 뿌리로 간다 (아래) |

### 배치 속성 — 놓이는 자리가 정한다

컴포넌트가 **어디에** 놓이는지는 사용처가 정한다. 사용처에 적은 배치 속성 —
`grow` `shrink` `basis` `span` `self` `order` `at` `x` `y` `style` `slot` `enter` 가운데 **몸체의 뿌리
요소가 받는 것** — 이 뿌리로 옮겨 가고, 뿌리에 같은 속성이 있으면 사용처의 값이 이긴다.

```html
<row>
  <step icon="check" label="Write" grow="2">…</step>   <!-- 뿌리 <col>의 grow="1"을 덮는다 -->
</row>
<slide layout="title">
  <badge slot="kicker" text="NEW"/>                    <!-- 슬롯 배정도 사용처가 한다 -->
</slide>
```

그래서 인자에 배치 속성의 이름을 붙일 수 없다 — `params="grow"`는 에러다.

### 자식 — `<slot/>`이 정한다

- **`<slot/>`이 있으면** 사용처가 자식을 받고, 그 자식은 **`<slot/>`을 담은 요소의 문법**을 따른다.
  `<text><slot/></text>`이면 글과 인라인 태그(`<strong>` …)를 받고, `<row><slot/></row>`이면 요소와
  다른 컴포넌트를 받는다 (`<steps><step/>…</steps>`). 자식을 적지 않으면 slot은 사라진다.
- **`<slot/>`이 없으면** 사용처는 빈 태그다 — `<marker …/>`. 내용을 적으면 에러다.
- `<slot/>`은 몸체 자체가 될 수 없고(뿌리 요소 안에 둔다), 글자만 받는 요소(`<pre>` 등) 안에도 둘 수
  없다. 두 개면 에러다 — 사용처의 자식은 한곳으로 간다.
- 컴포넌트는 자기가 놓이는 자리에서 **펼친 뿌리로** 판정받는다: 뿌리가 `<col>`인 `<step>`은 `<col>`이
  올 수 있는 자리(슬라이드, `<row>`, `<grid>` …)에 쓸 수 있다. 진단이 나열하는 "그 자리에 쓸 수 있는
  태그"에도 그렇게 들어간다.

## 어휘는 어디서 오는가

| 출처 | 자리 | 규칙 |
|---|---|---|
| 테마 | `themes/<이름>/components/*.slide` (설치한 테마도 같다) | 덱이 쓰는 테마의 컴포넌트가 어휘다. 내장 테마 셋(`minimal`·`editorial`·`ink`)은 컴포넌트가 없다 |
| 상속 | `extends` 체인 | 자식 테마는 부모의 컴포넌트를 **전부 물려받고**, 같은 `name`을 다시 정의하면 부모의 정의를 **통째로** 대체한다 (파일 이름과 무관). 지우는 문법은 없다 |
| 프로젝트 | 프로젝트 루트의 `components/*.slide` | 테마와 무관한 덱 한 벌의 컴포넌트. 테마의 컴포넌트와 이름이 겹치면 **에러**다 — 테마의 것을 바꾸려면 테마를 상속한다 |

대체의 단위가 정의 **이름**인 이유는 사용처가 이름으로 부르기 때문이다. 대체할 때는 인자를 같게
둔다 — 인자가 바뀌면 부모 테마로 쓴 덱이 자식 테마에서 깨진다. 같은 이유로 컴포넌트의 이름과 인자는
테마의 **공개 API**다: 정의마다 `description`을 달고, 테마의 `README.md`에 컴포넌트마다 인자 · 쓰임새 ·
사용 예를 적는다.

테마가 제공하는 컴포넌트는 [`balpyo theme info <이름>`](../cli.md#balpyo-theme)이 물려받은 것까지 한
줄씩 나열한다:

```text
component step params=icon,label,note?,tone? slot=yes from=acme file=components/step.slide
  One step of a process: icon tile, label and the description written inside
```

틀린 정의는 그 테마를 쓰는 빌드를 **멈춘다**. 프로젝트 안의 테마(`themes/<이름>/`)와 프로젝트의
`components/`는 그 정의 파일의 줄:칸을 가리킨다. 설치한 테마의 정의 파일은 프로젝트 밖에 있으므로
`balpyo.json`을 가리키고 메시지 앞에 테마 이름과 그 테마 안의 파일 · 줄:칸을 적는다 (경고는 내지
않는다 — 덱 저자가 고칠 수 없는 파일이다). `balpyo theme install`은 설치하는 테마의 정의 진단을 경고까지
출력한다.

## 폴백은 없다

`<step>`을 쓴 덱은 `step`을 정의하는 테마로만 빌드된다. 다른 테마로 빌드하면 경고가 아니라 **에러**로
멈추고, 무엇이 없는지와 어느 테마가 그것을 정의하는지를 말한다 (이 프로젝트의 테마 · 설치한 테마
가운데):

```text
slides/001_steps.slide:4:6: error: <step> is a component that theme "minimal" does not define (defined by: acme)
```

"모르는 태그"가 아닌 것은 고칠 것이 오타가 아니라 **테마의 선택**이기 때문이다. `--theme`으로 고른
테마에도 같은 규칙이다. 다른 테마의 정의를 대신 쓰지 않는다 — 조용히 다른 테마의 구조로 그리면 이 덱이
그 테마에서 어떻게 보일지 아무도 모른다.

## 진단 — 정의와 사용처를 함께 가리킨다

진단은 **고칠 자리**를 가리킨다. 사용처의 실수는 슬라이드 파일을, 정의의 실수는 정의 파일을
가리키고, 펼친 결과 안에서 난 진단은 다른 한쪽 자리를 문구 끝에 함께 적는다.

사용처의 실수 — 슬라이드 파일의 줄:칸:

```text
slides/001_steps.slide:4:17: error: unknown attribute labl on <step> — did you mean label? (available attributes: n, label, tone, grow, shrink, basis, span, self, order, at, x, y, style, slot, enter)
slides/001_steps.slide:5:6: error: <step> is missing parameter n (write n="…"; defined at themes/harbor/components/step.slide:4:15)
slides/001_steps.slide:6:6: error: unknown tag <stpe> — did you mean <step>? (tags available inside <row>: …, <step>, <steps>, <timeline>)
slides/001_steps.slide:3:32: error: only character data and inline tags are allowed inside <step> (<row> is not allowed)
slides/001_steps.slide:4:6: error: void tag <dot> cannot have content (write <dot/>)
```

정의의 실수 — 덱을 보기 전에, 정의 파일의 줄:칸:

```text
themes/harbor/components/step.slide:9:47: error: unknown parameter {lable} — did you mean {label}? (params: n, label, tone)
components/callout.slide:1:38: warning: parameter icon is never used in the body of <callout> (write {icon} where it goes)
components/steps.slide:1:15: error: component <steps> is already defined by theme "harbor" (components/steps.slide) — a project component cannot replace a theme component; choose another name
```

펼친 결과 안의 진단 — 모르는 `variant`, 틀린 색이나 `src`처럼 값 층 · 배치 검사가 펼친 노드에서 낸
진단은 두 모양이다.

- **정의 몸체에서 온 값**이면 정의 파일의 자리를 가리키고 `(in <이름> used at 사용처)`를 붙인다.
  사용처마다 한 건이다 — 같은 정의를 세 번 쓰면 세 건이 각자의 사용처를 말한다.
- **사용처가 넘긴 인자 값**이 그 값 전체이면 슬라이드 파일의 그 인자 값을 가리키고
  `(argument <인자> of <이름>, substituted at 정의 안의 자리)`를 붙인다 — 고칠 값은 사용처에 있다.

```text
themes/harbor/components/milestone.slide:6:38: warning: variant "makrer" is not in the theme (did you mean "marker"?) — continuing with the default appearance (…) (in <milestone> used at slides/002_timeline.slide:4:6)
slides/001_steps.slide:8:18: error: fill: color token "nope" is not in the theme (available tokens: …) (argument tone of <callout>, substituted at components/callout.slide:2:16)
```

## 빌드가 멈추거나 경고하는 조건

| 상황 | 결과 | 문구(요지) |
|---|---|---|
| 덱이 쓴 컴포넌트를 테마가 정의하지 않는다 | **에러** | `<step> is a component that theme "minimal" does not define (defined by: acme)` |
| 필수 인자가 빠졌다 | **에러** | `<step> is missing parameter label (write label="…"; defined at …)` |
| 인자에 값이 없다 | **에러** | `parameter label on <step> needs a value (label="…")` |
| 정의에 없는 속성 | **에러** | `unknown attribute labl on <step> — did you mean label? (available attributes: …)` |
| `<slot/>`이 없는 컴포넌트에 내용을 적었다 | **에러** | `void tag <dot> cannot have content (write <dot/>)` |
| 루트가 `<define>`인데 `name`이 없거나 문법에 맞지 않는다 | **에러** | `<define> needs a name (name="step")` · `component name "Step" must be lowercase letters, digits and single hyphens, starting with a letter (name="step")` |
| 이름이 내장 태그다 | **에러** | `component name "row" is a built-in tag (choose another name)` |
| `description=""` (빈 설명) | **에러** | `the description attribute is empty (say in one line what the component is for, or remove it)` |
| 테마 컴포넌트에 `description`이 없다 (테마를 설치할 때만) | **경고** | `component <step> has no description (add description="…" to <define> — balpyo theme info shows it to deck authors)` |
| `params=""` | **에러** | `the params attribute is empty (remove it for a component without parameters)` |
| 인자 이름이 문법에 맞지 않거나 두 번 나온다 | **에러** | `parameter "Icon" must be lowercase letters, digits and single hyphens, starting with a letter (end it with ? to make it optional)` · `duplicate parameter icon` |
| 인자 이름이 배치 속성과 같다 | **에러** | `parameter grow collides with the placement attribute of the same name (a component passes grow to its root element)` |
| 몸체가 없거나 둘 이상이다 | **에러** | `<define> needs one element as its body (<define name="…"><col>…</col></define>)` · `a component has exactly one root element (wrap <col> and <row> in <col> or <row>)` |
| 몸체가 `<note>`·`<connector>`다 · 몸체 안에 컴포넌트를 썼다 · `<shape>` 안에 `<image>`를 썼다 | **에러** | 슬라이드와 같은 어휘 진단 — `<define> cannot contain <note> (…)` · `unknown tag <step> …` · `<shape> cannot contain <image> (…)` |
| `<slot/>`이 둘이다 · 몸체 자체다 · 글자만 받는 요소 안이다 | **에러** | `a component has at most one <slot/> (the use site's children go to one place)` · `<slot/> cannot be the body of a component (put it inside the body's root element)` · `<slot/> cannot be inside <pre> (it takes only character data)` |
| 선언하지 않은 `{name}` | **에러** | `unknown parameter {lable} — did you mean {label}? (params: icon, label)` — 인자가 없는 정의면 `(this component declares no params — add params="lable" to <define>)` |
| 선언한 인자를 몸체에 쓰지 않았다 | **경고** | `parameter icon is never used in the body of <callout> (write {icon} where it goes)` |
| 한 테마(또는 프로젝트) 안에서 같은 이름을 두 파일이 정의한다 | **에러** | `component <step> is already defined at …` |
| 프로젝트 컴포넌트가 테마 컴포넌트의 이름을 쓴다 | **에러** | `component <steps> is already defined by theme "harbor" (components/steps.slide) — a project component cannot replace a theme component; choose another name` |

경고는 [`--strict`](../cli.md#balpyo-build)로 에러로 승격할 수 있다. 펼친 결과의 배치 경고
(`--check-layout`)도 다른 요소와 같이 나온다.

## 렌더 결과

컴포넌트는 두 타깃에 **흔적을 남기지 않는다**. 펼친 트리가 곧 슬라이드의 트리다.

- **웹** — 펼친 요소가 직접 쓴 마크업과 같은 HTML · CSS로 나온다.
- **PPTX** — 펼친 도형 · 그림 · 텍스트 박스가 잰 자리에 하나씩 놓인다. 컴포넌트 하나가 그룹 하나로
  묶이지 않으므로 PowerPoint에서 도형 하나를 골라 고칠 수 있다. 색은 variant가 준 테마 색 참조
  (`schemeClr`)를 그대로 지닌다.
- **노트 · 등장** — 사용처의 `enter`는 뿌리로 가서 펼친 묶음 전체가 한 번에 등장한다. 슬라이드의
  `<note>`는 컴포넌트와 무관하게 그대로다.
