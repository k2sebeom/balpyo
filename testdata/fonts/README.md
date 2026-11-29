# 테스트 글꼴

테스트가 재는 글꼴이다. 측정하는 패키지의 `TestMain`이 `testfonts.Use()`로 빌드에 이 디렉토리를 붙이므로
(`BALPYO_FONT_DIR`), 내장 · 예제 · 픽스처 테마가 이름으로 적은 Noto가 이 파일로 실린다. 내장 렌더러의 엔진 테스트는 같은 파일을
`@font-face`로 싣는다 (`render/quick/testfonts_test.go`) — 기계에 설치된 글꼴과
무관하게 같은 면으로 잰다.

| 파일 | 가족 | 원본 |
|---|---|---|
| `NotoSans-{Regular,Bold,Italic,BoldItalic}.ttf` | Noto Sans | `fonts-noto-core` 20201225 |
| `NotoSerif-{…}.ttf` | Noto Serif | `fonts-noto-core` 20201225 |
| `NotoSansDisplay-{…}.ttf` | Noto Sans Display | `fonts-noto-core` 20201225 |
| `NotoSansMono-{Regular,Bold}.ttf` | Noto Sans Mono | `fonts-noto-mono` 20201225 |
| `NotoSansCJKkr-{Regular,Bold}.otf` | Noto Sans CJK KR | `fonts-noto-cjk` 20240730의 `NotoSansCJK-*.ttc`에서 KR 면 |
| `NotoSansMonoCJKkr-{Regular,Bold}.otf` | Noto Sans Mono CJK KR | 같은 `.ttc`의 Mono KR 면 |
| `NotoSerifCJKkr-{Regular,Bold}.otf` | Noto Serif CJK KR | `NotoSerifCJK-*.ttc`에서 KR 면 |
| `NotoSansCJKjp-Regular.otf` | Noto Sans CJK JP | `NotoSansCJK-Regular.ttc`의 JP 면 — 테마가 아니라 내장 렌더러의 엔진 테스트(일본어 줄바꿈 · 커닝)가 쓴다 |

원본은 Ubuntu 24.04 패키지 — CI가 글꼴을 apt로 깔던 때 재던 바로 그 파일이다. 저장소의 글에 나오는 글자
(`charset.txt`)만 남긴 **서브셋**이고, 남긴 글리프의 메트릭(폭 · 줄 높이 · 힌팅 · 레이아웃 표)은 원본과 같다.

- 다시 만들기: `pip install fonttools && python3 testdata/fonts/regenerate.py` (원본의 sha256이 고정값과 다르면 멈춘다).
- 새 글자를 쓴 테스트를 더하면 `TestSubsetCoversRepositoryText`가 실패한다 — 다시 만든다.
- 라이선스: SIL Open Font License 1.1 — `OFL-noto-fonts.txt`(라틴) · `OFL-noto-cjk.txt`(CJK). 서브셋은 OFL의
  고친 판이다. Noto 이름은 예약 글꼴 이름이 아니므로(CJK의 예약 이름은 "Source") 이름을 그대로 둔다.
