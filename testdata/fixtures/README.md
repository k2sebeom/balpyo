# 픽스처

픽스처 하나(`<NN>_<이름>/`)는 **완전한 balpyo 프로젝트**다. 그래서 사람이 그 디렉토리를
`balpyo build --project testdata/fixtures/00_empty --target html,pptx`로 직접 빌드해
결과를 볼 수 있다.

```
00_empty/
├── balpyo.json          # 덱 설정 (없으면 기본값)
├── slides/*.slide       # 입력
├── assets/*             # 입력 (그림 — 05_image부터)
├── themes/<이름>/       # 입력 (프로젝트 로컬 테마 — 15_local_theme부터)
├── components/*.slide   # 입력 (프로젝트 컴포넌트 정의 — 24_components부터)
└── golden/              # 구조 기록 (사람이 커밋한다) — 이 두 종뿐이다
    ├── layout.txt       #   컴포넌트 트리 (rect 없이 — 폰트가 달라도 움직이지 않는다)
    └── diagnostics.txt  #   경고가 있을 때만
```

규칙:

- 접두 숫자는 스위트 실행 순서다.
- `_`로 시작하는 디렉토리는 수집되지 않는다 (작업 중 픽스처).
- 골든은 손으로 쓰지 않고 `make golden`으로 갱신한다. 골든 변경은 구현 변경과 같은
  커밋에 담아 "무엇이 왜 움직였는지"를 기록에 남긴다.
- 산출물은 임시 디렉토리에 쓰인다 — 픽스처 디렉토리는 입력과 골든만 담는다.
- 골든 밖의 판정은 규칙이다: 웹 트리 == PPTX 트리(동일성), ECMA-376 스키마 · 패키지 · 파트 사이
  검사, 두 빌드의 같은 바이트. 그림 바이트가 입력과 같은지도 규칙이 본다 — 골든에 그림을 두지 않는다.
- **에셋은 작게 만든다.** 05_image의 네 장이 합쳐 6.3KB인 것이 그 기준이다: 2색 그림을 8비트
  팔레트 PNG(1200×600 = 460B)와 JPEG로 저장했다.

자세한 규칙은 [`contributing/internals/testing.md`](../../contributing/internals/testing.md)에 있다.
