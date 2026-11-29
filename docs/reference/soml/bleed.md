# `bleed` — 스테이지 끝까지 닿는 도형과 그림

콘텐츠는 스테이지 여백 안에 놓인다. 그런데 디자인에는 **여백 밖, 슬라이드 끝까지 닿는 요소**가 정해진 구성으로
나온다 — 단계 타일 뒤에서 슬라이드 왼쪽 끝부터 오른쪽 끝까지 가는 띠, 글은 여백 안에 두고 오른쪽 끝에 붙인 사진,
오른쪽 기둥에서 위 · 오른쪽 끝까지 가는 회색 패널.

`bleed`는 [`<shape>`](shape.md)와 [`<image>`](image.md)의 속성이다. 요소의 **배치 상자**(흐름이 정한 자리 — 옆 ·
아래 형제가 놓이는 기준)는 그대로 두고, **그리는 상자**만 고른 방향의 스테이지 끝까지 늘린다.

```html
<shape type="rect" fill="accent1" w="fill" h="72" bleed="x"/>
<image src="assets/photo.jpg" w="fill" h="fill" bleed="y right" alt="Team"/>
```

## 값

방향 낱말을 공백으로 잇는다. 낱말은 여섯이다:

| 낱말 | 늘리는 변 |
|---|---|
| `x` | 왼쪽 · 오른쪽 |
| `y` | 위 · 아래 |
| `left` | 왼쪽 |
| `right` | 오른쪽 |
| `top` | 위 |
| `bottom` | 아래 |

`bleed="top right"`는 위 · 오른쪽, `bleed="y right"`는 위 · 아래 · 오른쪽이다. 같은 변을 두 번 말해도 한 번이다
(`x left`는 `x`).

## 그리는 상자

고른 변은 스테이지의 같은 변으로 가고, 고르지 않은 변은 배치 상자의 변 그대로다. 스테이지 밖으로 이미 넘친 변은
줄이지 않는다 — 블리드는 상자를 키우기만 한다.

```
배치 상자 (856, 64, 360×544)  + bleed="top right"  →  그리는 상자 (856, 0, 424×608)
```

늘린 상자는 **측정이 끝난 뒤** 잰 배치 상자와 스테이지 크기로 계산한다. 그래서 요소가 슬라이드 어디에 놓였든 —
중첩된 `<col>` 안, [`<stack>`](stack.md) 안, [구조 컴포넌트](component.md)의 본문 안 — 같은 뜻이다. 컴포넌트
정의에 `bleed`를 적으면 그 컴포넌트가 어느 레이아웃 · 어느 칸에 쓰이든 띠가 끝까지 닿는다:

```html
<define name="steps" description="Step tiles over a band that runs edge to edge">
  <stack w="fill">
    <shape type="rect" fill="accent1" border="none" w="fill" h="72" at="center" bleed="x"/>
    <row gap="lg" justify="center"><slot/></row>
  </stack>
</define>
```

두 타깃이 **같은 상자**에 그린다:

| | 배치 상자 | 그리는 상자 |
|---|---|---|
| 웹 | 요소의 박스가 흐름에 그대로 있다 | 도형은 그림 `<svg>`가, 그림은 `<img>`가 늘린 상자로 나온다 (배치 상자 기준의 음수 오프셋) |
| PPTX | — | 도형 · 그림의 `xfrm`이 늘린 상자다 |

같은 덱의 HTML만 빌드해도 측정한다 — 늘린 상자가 잰 배치 상자에서 나오기 때문이다 (브라우저가 필요하다).

## 도형 안의 글

도형이 담은 글은 **배치 상자에 남는다**. 패널을 끝까지 늘려도 그 안의 제목과 본문은 콘텐츠 여백 안에 있다. 웹은 글이
배치 상자의 박스 안에 그대로 있고, PPTX는 늘어난 몫만큼 본문 인셋(`bodyPr`의 `lIns` · `tIns` · `rIns` · `bIns`)을
더한다 — `pad="lg"`에 위로 64px 늘린 패널의 위 인셋은 `pad` + 64px다.

```html
<row gap="xl" grow="1">
  <col gap="md" grow="1"><h2>Customer story</h2><p>…</p></col>
  <shape type="rect" fill="surface" basis="360" pad="lg" bleed="top right">
    <text role="heading">Acme Corp</text>
    <text>Moved every deck to SOML.</text>
  </shape>
</row>
```

텍스트 영역이 박스의 백분율인 프리셋(`ellipse` · `diamond` …)은 PPTX에서 그 영역을 늘린 상자의 비율로 잡는다 —
사각형 계열(`rect` · `rounded-rect`)에서 글의 자리가 정확히 배치 상자다.

## 그림 — 늘린 상자를 채운다

블리드한 그림은 늘린 상자를 **`cover`로 채운다** (넘치는 쪽을 가운데 기준으로 자른다). `fit`을 적지 않으면 `cover`로
확정되고, `fit="contain"`을 적으면 에러다 — contain은 그림을 상자 안에 맞추고 남는 자리를 비우므로 끝까지 닿아야 할
변에 빈 띠가 남는다. PPTX는 늘린 상자의 비율로 크롭(`a:srcRect`)을 다시 계산한다.

```html
<row gap="xl" h="fill">
  <col gap="md" basis="480" justify="center">
    <h2>Photo to the edge</h2>
    <p>The text stays inside the content margins.</p>
  </col>
  <col grow="1">
    <image src="assets/photo.jpg" w="fill" h="fill" bleed="y right" alt="Photo"/>
  </col>
</row>
```

## 크롬과의 관계

아래로 늘린 도형 · 그림 위에 **크롬(꼬리글 · 쪽 번호)이 그려진다**. 두 타깃 모두 크롬은 콘텐츠 뒤에 오는 객체라
(웹은 스테이지 다음 형제, PPTX는 도형 목록의 끝) 블리드는 크롬 띠를 피하지 않고 그 아래에 깔린다. 끝까지 닿은 사진
위에 꼬리글이 겹치면 대비는 저자가 고른다 — 사진을 위로만 늘리거나(`bleed="top right"`) 크롬을 끈다.

## 배치 검사

`--check-layout`의 판정은 **배치 상자**로 한다. 블리드한 요소는 스테이지 끝에 닿지만 스테이지 밖으로 나가는 것이
아니고, 그 자리는 흐름이 정한 배치 상자 그대로이므로:

- 스테이지 이탈 · 콘텐츠 박스 이탈 경고가 나지 않는다 (배치 상자가 여백 안에 있으면).
- 겹침 경고도 배치 상자끼리 묻는다 — 늘어난 몫이 이웃 요소 위로 지나가도 겹침이 아니다.

## 연결선

[연결선](connector.md)은 **배치 상자**에 붙는다. 끝점은 저자가 흐름으로 놓은 자리에서 나온다.

## 렌더 결과

웹 — 도형의 박스 div는 배치 상자 그대로이고, 그림 svg만 인라인 오프셋으로 늘어난다:

```html
<div class="balpyo-shape" data-balpyo-id="s0.1.1.0.0" …>
  <svg class="balpyo-shape-ink" aria-hidden="true" style="fill: var(--balpyo-color-accent1); stroke: none; left: -292px; top: 0px; width: 1280px; height: 72px">…</svg>
</div>
```

그림은 `<img>`가 늘린 상자 크기를 갖고, 음수 `margin`이 그 margin 상자를 배치 상자와 같게 둔다 — 저자 박스가 보는
항목 크기는 그대로다. 이 틀이 `fit`의 선언을 대신한다:

```html
<img class="balpyo-image-ink" … style="flex: none; width: 849.5313px; height: 720px; max-width: none; max-height: none; margin: -64px -64px -64px 0px; object-fit: cover">
```

PPTX — 도형 · 그림의 `a:xfrm`이 늘린 상자다. PowerPoint에서 열면 띠 · 사진이 슬라이드 끝까지 닿는 평범한 도형 ·
그림이다.

## 빌드 에러가 나는 조건

| 조건 | 진단 메시지 |
|---|---|
| 도형 · 그림 밖에 썼다 | `unknown attribute bleed on <text> (available attributes: …)` |
| 모르는 방향 | `unknown bleed direction "rigth" — did you mean "right"? (available values: x, y, left, right, top, bottom — combine them with spaces, e.g. bleed="top right")` |
| 값이 없다 | `the bleed attribute needs a value (bleed="x")` |
| 값이 비었다 | `the bleed attribute is empty (remove it to use the default)` |
| 공백뿐이다 | `bleed needs a direction (available values: x, y, left, right, top, bottom)` |
| `rotate`와 함께 썼다 | `bleed cannot be combined with rotate — a rotated box would not meet the stage edge (remove one of them)` |
| 그림에 `fit="contain"`을 함께 썼다 | `a bleeding image always covers its box — fit="contain" would leave a gap at the stage edge (remove fit)` |
