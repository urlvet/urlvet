# Chrome용 url.vet

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · **한국어** · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

이 확장 프로그램은 브라우저에 url.vet을 추가합니다. 웹을 둘러보는 동안 위험한 페이지를 경고해 주고, 페이지를 벗어나지 않고 어떤 링크든 검사할 수 있게 해 줍니다.

## 하는 일

- **위험한 페이지를 경고합니다.** 페이지를 열면 확장 프로그램이 검사하고, 판정이 위험(Risky)이면 경고를 표시합니다. 의심(Suspicious) 페이지도 경고받도록 선택할 수 있습니다.
- **다시 들어가는 것을 막습니다.** 위험(Risky) 판정을 받은 페이지를 1시간 안에 다시 열면 페이지 대신 경고가 나옵니다.
- **비밀번호를 지킵니다.** 안전(Safe)하지 않은 페이지에서 비밀번호를 입력하기 시작하면 먼저 경고합니다.
- **링크를 검사해 줍니다.** 확장 프로그램 아이콘을 눌러 지금 페이지를 검사하거나, 링크나 메시지 전체를 붙여넣으세요. 링크나 선택한 글자를 마우스 오른쪽 버튼으로 눌러 *Check this link with url.vet*(이 링크를 url.vet으로 검사)을 선택할 수도 있습니다.
- **아이콘에 색깔 점을 표시합니다.** 초록, 노랑, 빨강입니다. 노랑과 빨강에는 **!** 또는 **?** 표시도 있어 색을 구분하지 않아도 됩니다. 회색은 페이지를 검사할 수 없었다는 뜻입니다.
- **신뢰하는 사이트를 기억합니다.** 경고에서 *Trust this site*(이 사이트 신뢰하기)를 누르거나 설정에서 사이트를 추가하면 다시 검사하지 않습니다.

결과가 틀렸다면 같은 창에서 신고할 수 있습니다.

### 개인정보 보호

페이지를 검사하기 위해 확장 프로그램은 페이지의 주소를 url.vet에 보내며, 페이지의 다른 내용은 보내지 않습니다. 가장 유명한 웹사이트 10,000개는 둘러볼 때 전송하지 않습니다. 다만 Google Sites처럼 그 안에서 누구나 게시할 수 있는 곳은 예외입니다.

설치할 때 Chrome은 이 확장 프로그램이 "모든 웹사이트의 데이터를 읽고 변경"할 수 있다고 알립니다. 여는 페이지를 검사하고 경고를 표시하려면 이 권한이 필요합니다. 페이지 경고와 비밀번호 보호는 설정에서 끌 수 있습니다.

## 설치하기

내 컴퓨터에서 확장 프로그램을 빌드한 다음 Chrome에 추가합니다. [Node.js](https://nodejs.org) 24가 필요합니다.

**1. 빌드합니다.** 맨 위 `urlvet` 폴더에서 실행하세요.

```bash
cd web/chrome-extension
npm install
npm run build
```

`dist`라는 폴더가 만들어집니다.

**2. Chrome에 추가합니다.**

1. 주소창에 `chrome://extensions`를 입력하고 Enter 키를 누르세요.
2. 오른쪽 위의 **Developer mode**(개발자 모드)를 켜세요.
3. **Load unpacked**(압축해제된 확장 프로그램 로드)를 누르고 `web/chrome-extension/dist` 폴더를 선택하세요.

이제 Chrome에 확장 프로그램이 나타납니다. 아이콘이 보이지 않으면 주소창 옆의 퍼즐 조각을 눌러 고정하세요.

### 직접 운영하는 서버 사용하기

확장 프로그램은 url.vet의 공개 서버를 사용합니다. 직접 운영하는 서버를 쓰려면 아이콘을 누르고 설정을 연 다음 주소를 입력하세요. url.vet이 내 컴퓨터에서 실행 중이면 **Use localhost**(localhost 사용)만 누르면 됩니다.

---

## 개발자용

`npm run watch`를 실행하면 코드를 수정할 때마다 다시 빌드합니다. 빌드할 때마다 `chrome://extensions`에서 확장 프로그램 카드의 새로고침 화살표를 누르고, 열려 있는 탭을 새로고침하세요.

오류 메시지를 보는 방법입니다.

- **작은 창:** 아이콘을 마우스 오른쪽 버튼으로 누르고 **Inspect popup**(팝업 검사)을 선택하세요.
- **백그라운드:** 확장 프로그램 카드에서 **service worker**를 누르세요.

### 테스트

```bash
npm test             # 빠른 테스트
npm run test:e2e     # 실제 브라우저에서 모든 기능 시험
```

두 번째 명령어는 내 컴퓨터에서 url.vet이 실행 중이어야 하고(`make dev-up`), 완전한 Chrome이나 Chromium이 필요합니다. Playwright의 것이 설치되어 있으면 그것을 사용하고, 아니면 `CHROME_PATH`를 내 브라우저 경로로 설정하세요. 사진은 `e2e/shots/`에 저장됩니다.

맨 위 폴더에서는 `make test-extension`과 `make test-extension-e2e`도 사용할 수 있습니다.

### 파일 위치

| 파일 또는 폴더 | 하는 일 |
|---|---|
| `src/background.js` | 페이지를 검사하고, 결과를 1시간 동안(또는 Chrome을 닫을 때까지) 기억하고, 위험한 페이지를 차단하고, 점과 오른쪽 클릭 메뉴를 제어합니다 |
| `src/lists.js` | 어떤 사이트가 유명한지, 그중 어디에서 누구나 페이지를 게시할 수 있는지 압니다 |
| `src/popup.js` | 아이콘을 누르면 열리는 작은 창 |
| `src/blocked.js` | 위험한 페이지 대신 보여 주는 페이지 |
| `src/content/` | 페이지에 표시하는 경고와 비밀번호 보호. 페이지 자체의 코드와 분리되어 있어 페이지가 바꾸거나 막을 수 없습니다 |
| `src/render.js` | 판정, 점수, 이유를 표시합니다. 모든 것을 일반 텍스트로 추가하므로 해로운 페이지가 코드를 몰래 넣을 수 없습니다 |
| `src/shared.js` | 설정과 웹사이트와 함께 쓰는 문구 |
| `public/` | Chrome에 제공하는 확장 프로그램 설명, 페이지, 아이콘, 글꼴(Geist, Geist Mono, Instrument Serif, OFL 라이선스) |

유명한 사이트 목록은 서버의 `/api/v1/lists/known-sites`에서 가져옵니다.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
