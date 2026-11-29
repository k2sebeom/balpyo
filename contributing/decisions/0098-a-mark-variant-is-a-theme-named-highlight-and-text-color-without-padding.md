# 0098 — mark variant는 테마가 이름 붙인 면 색 · 글자색이고, 여백은 받지 않는다

- 상태: 확정
- 날짜: 2026-11-29
- 관련: [ADR 0079](0079-tracking-and-case-are-theme-typography-and-a-run-can-shrink-or-be-marked.md)(`<mark>` 형광펜),
  [ADR 0064](0064-the-contract-is-component-and-layout-parity-not-pixel-parity.md)(두 타깃의 계약), 이슈 #146

## 맥락

`<mark>`는 테마가 정한 형광펜 색 하나(`text.mark.highlight`)만 칠했다. 디자인 시스템의 "강조 문장"은 큰
문장 속 낱말 하나를 **색 상자**에 넣는다 (`Emphasis [callout]`, `[Critical] uptime for …`) — 면 색이 낱말마다
다르고, 색 면 위의 글자는 `bg`여야 읽힌다. 상자는 글자 줄 안에 있어서 문장이 두 줄이 되면 다음 줄이 상자
아래(문장의 왼쪽 끝)에서 이어진다.

지금은 `<row>`에 상자(`<shape>`)와 나머지 `<text>`를 나란히 두는 수밖에 없다. 한 줄일 때는 같지만 나머지가
줄을 바꾸면 둘째 줄이 나머지 글의 왼쪽 끝에서 시작하고, 상자는 문장 맨 앞에만 놓을 수 있다.

PPTX 런은 면 색을 `a:rPr/a:highlight`(색 하나)로, 글자색을 `a:solidFill`로 지닌다. 런 하이라이트는 글자 칸
그대로의 사각형이다 — 여백 · 둥근 모서리 자리가 없다.

## 선택지

1. **인라인 태그가 색 값을 받는다** — `<mark fill="accent3">`, `<span fill="…">`(글자색은 `color`).
2. **테마가 이름 붙인 mark variant** — `text.mark.variants: [{ "name": "callout", "highlight": "accent1", "color": "bg" }]`,
   원고는 `<mark variant="callout">`.
3. 2에 **가로 여백**(`pad`)을 더하고 웹에서만 그린다.

## 결정

2를 택한다.

- `components.json`의 `text.mark`가 `variants`(이름 붙은 한 벌의 순서 있는 배열)를 받는다. 한 벌의 필드는
  `name` · `highlight`(면 — 단색 토큰 참조, 그라디언트는 에러) · `color`(글자 — 토큰 참조) 셋이다. 정하지 않은
  필드는 아래 단이 남는다: 면은 `text.mark.highlight`, 글자는 감싼 텍스트의 색이다.
- `<mark>`가 여는 속성은 `variant` 하나다. 안의 런은 상속-복사로 같은 면 · 글자색을 받는다.
- 모르는 이름은 텍스트 · 도형 variant와 같은 규칙이다 — 값 자리를 가리키는 **경고**(`--strict`면 에러)이고
  형광펜 variant 표를 나열하며, 기본 형광펜으로 계속한다. 면이 어디서도 오지 않으면(기본도 variant도 없다)
  기존의 "`<mark>` needs a highlight color" 에러다.
- 틀린 토큰 · 리터럴 · 그라디언트 면은 테마 로드 에러이고 `components.json` 안의 자리를 가리킨다.
- `extends`: `text.mark`는 필드 단위(`highlight`)로, 그 안의 `variants`는 이름 단위 한 벌로 병합된다.
- 내장 테마 셋(minimal · editorial · ink)이 `callout`(면 `accent1`, 글자 `bg`)을 정한다.
- 여백 · 둥근 모서리는 받지 않는다 — 스키마에 없는 키라 모르는 키 에러다. 면을 낱말에서 띄우고 싶으면 저자가
  면 안 양 끝에 `&#160;`을 적는다: 두 타깃 모두 면 안의 글자로 그린다.

## 근거

- **강조색은 팔레트다.** 1은 낱말마다 저자가 색을 고르게 하고, 덱이 팔레트를 잃는다 — 기본 `<mark>`가 처음부터
  색 속성을 열지 않은 이유와 같다. 2는 이름만 원고에 남아 테마를 바꾸면 면 · 글자색이 함께 바뀐다. 이름은
  "면 + 글자" 한 쌍을 묶는다: `accent` 면 위의 글자색은 면과 따로 고를 값이 아니다 (대비가 그 쌍의 성질이다).
- **두 필드 다 런의 성질이다.** 웹은 `<mark>` 자신의 `background-color` · `color`, PPTX는 런마다
  `a:highlight` · `a:solidFill`이고 둘 다 토큰 참조(`var(--balpyo-color-*)` / `a:schemeClr`)로 남는다. 렌더러는
  이미 확정 외관의 `Highlight` · `Color`만 읽으므로 고칠 것이 없다 — 값 층 한 곳의 변경이다. 줄을 바꿔도 면은
  글자와 함께 흐른다: 둘 다 런 하이라이트이기 때문이다.
- **여백은 한 타깃만 그린다** (3을 버린 이유). PPTX 런 하이라이트에 여백이 없으므로 `pad`는 웹에서만 보이는
  외관이 되고, 두 타깃이 같은 확정 외관을 그린다는 계약을 깬다. `&#160;`은 외관이 아니라 글자라 두 타깃이 같은
  런으로 그린다.
- **필드 이름이 `highlight`인 이유**: 같은 절의 기본값이 이미 `highlight`이고, 다른 표의 variant도 기본값과 같은
  키를 쓴다 (`shape.default`와 `shape.variants`의 `fill`). 같은 뜻에 이름이 둘이면 저자가 어느 쪽이 먹는지 묻는다.
- **모르는 이름이 경고인 이유**는 텍스트 variant와 같다 — variant 어휘는 테마의 사유물이라, 다른 테마로 만든
  원고가 이 테마에서 멈추면 원고의 이식성이 깨진다.

## 결과

- `textMarkFile`에 `variants`가 생기고, 확정 컴포넌트 표에 `markVariants`가 는다. 파서가 `<mark variant>`를 연다.
- 테마 레퍼런스(`docs/reference/appearance.md` · `theme.md`), 텍스트 서브셋 레퍼런스, deck · theme 스킬이 이 절을 적는다.
- 픽스처 `26_mark_variant`가 문장 끝 · 문장 맨 앞(두 줄로 접힌다)의 상자, 상속된 `callout`과 로컬 테마의 variant,
  글자색만 바꾸는 variant, 모르는 이름 경고를 고정한다.
- 둥근 모서리 · 여백이 필요한 디자인은 계속 `<shape>`를 쓴다 — 그때 상자는 글자 흐름 밖에 있다.
