# 0096 — text variant와 컴포넌트 기본값은 글꼴 토큰과 줄높이를 받는다

- 상태: 확정
- 날짜: 2026-11-29
- 관련: [ADR 0072](0072-text-component-defaults-can-belong-to-a-layout-slot.md)(슬롯 기본값),
  [ADR 0079](0079-tracking-and-case-are-theme-typography-and-a-run-can-shrink-or-be-marked.md)(자간 · 대소문자),
  이슈 #144

## 맥락

글꼴과 줄높이는 역할(`text.roles`)만 정할 수 있었다. 디자인 시스템의 아이브로우 · 라벨이 고정폭이면
`kicker` · `label` variant를 고정폭으로 만들 길이 없고, stat · quote 슬롯을 제목 서체로 세우려면 저자가
슬라이드마다 `role="heading"`을 적는다 — 역할을 바꾸면 크기 · 굵기까지 따라 바뀌므로 그마저 원하는 모양이
아니다. 캐스케이드의 패치(`textPatch`)는 이미 `font` · `lineHeight` 자리를 가졌고, 막혀 있던 것은
`components.json`의 스키마였다.

## 선택지

1. **역할을 바꾸는 variant** — variant가 `role`을 정한다.
2. **글꼴 토큰 이름과 줄높이를 variant · 컴포넌트 기본값의 필드로** — 역할은 그대로다.
3. **글꼴 패밀리 문자열을 직접** — `"font": "JetBrains Mono"`.

## 결정

2를 택한다.

- `text.variants`와 `text.componentDefaults`(태그 기본값과 슬롯 기본값 둘 다)가 `font`(이 테마의 글꼴 토큰
  이름)와 `lineHeight`(글자 크기의 배수)를 받는다. 저자 속성은 없다.
- 없는 글꼴 이름은 테마 로드 에러이고, 그 값의 자리(파일 · 줄:칸)를 가리키며 이 테마의 글꼴 이름을
  나열한다. 이름은 `extends` 병합이 끝난 토큰 표에서 찾는다. `lineHeight`가 0 이하이면 에러다.
- 캐스케이드는 그대로다: 역할 < 태그 기본값 < 슬롯 기본값 < variant < (리스트 컨테이너) < 인라인. 인라인에는
  글꼴 · 줄높이 속성이 없으므로 이 두 필드의 가장 높은 단은 variant다.
- `extends`는 기존 규칙을 따른다: variant · 기본값 항목은 이름(주인) 단위 한 벌이다.
- 표 셀(`table.cell` · `header`)은 이 결정의 범위 밖이다.

## 근거

- **역할은 캐스케이드의 바닥을 고르는 축이다.** variant가 역할을 바꾸면 "무엇 위에 얹는가"가 병합 도중에
  바뀐다 (1을 버린 이유). 고정폭 키커가 원하는 것은 본문 역할의 크기 규칙 위의 다른 서체다.
- **토큰 이름이어야 두 타깃이 참조로 남는다.** 웹은 `var(--balpyo-font-<이름>)`, PPTX는 그 토큰의 typeface
  경로(fontScheme 자리가 있으면 `+mj-lt`/`+mn-lt`, 없는 mono는 리터럴 typeface)를 그대로 지난다. 패밀리
  문자열은 테마 글꼴 편집을 끊고 브라우저 · PowerPoint의 폴백 스택을 따로 정해야 한다 (3을 버린 이유).
- 렌더러는 이미 확정 외관의 `Font` · `LineHeight`만 읽으므로 고칠 것이 없다 — 값 층 한 곳의 변경이다.

## 결과

- `textVariantFile` · `textComponentDefaultFile`에 두 필드가 생기고, 로드 시점의 판정이 하나 는다.
- 테마 레퍼런스(`docs/reference/theme.md` · `appearance.md`)와 theme 스킬이 두 필드를 적는다.
- 픽스처 `25_variant_font`가 mono 키커 · 라벨, 줄높이만 바꾼 variant, 제목 서체 · 고정폭 슬롯 기본값을 고정한다.
