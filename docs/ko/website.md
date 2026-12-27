# url.vet 웹사이트

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · **한국어** · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

이 폴더에는 [url.vet](https://url.vet)에서 보는 웹사이트의 코드가 있습니다. 링크를 붙여넣으면 웹사이트가 판정, 이유, 페이지 사진을 보여 줍니다.

**웹사이트를 수정하려는 경우에만 이 페이지가 필요합니다.** url.vet을 실행하려면 [설치](setup.md)를 보세요.

웹사이트는 링크를 직접 검사하지 않습니다. 링크를 백엔드에 보내고 답을 보여 줍니다. SvelteKit 3, Svelte 5, Tailwind CSS 4, TypeScript로 만들었습니다.

## 시작하기

가장 쉬운 방법은 전체를 함께 실행하는 것입니다. 맨 위 `urlvet` 폴더에서 실행하세요.

```bash
make dev-start
```

먼저 필요한 설정은 [설치: 개발하기](setup.md#개발하기)에 설명되어 있습니다. 그런 다음 [localhost:5173](http://localhost:5173)을 여세요. 코드를 수정하면 페이지가 자동으로 업데이트됩니다.

백엔드가 이미 실행 중이면 웹사이트만 시작할 수 있습니다. [Node.js](https://nodejs.org) 24가 필요합니다.

```bash
cd web/website
npm install
npm run dev
```

## 설정

설정은 이 폴더의 `.env` 파일에 있는 하나뿐입니다. `.env.sample`을 복사해 만드세요.

| 설정 | 비워 두면 | 하는 일 |
| ----------------- | ------------------------------ | ------------------------------------------ |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | `/api/v1`로 끝나는 백엔드 주소 |

방문자의 브라우저가 이 주소를 직접 사용하므로, 공개 웹사이트에서는 인터넷에서 접속할 수 있는 주소여야 합니다. Docker에서는 바꾼 뒤 `make start`를 실행하세요.

`PUBLIC_`으로 시작하는 설정은 모든 방문자가 볼 수 있으므로, 시크릿을 절대 넣지 마세요.

## 명령어

| 명령어 | 하는 일 |
| ----------------- | -------------------------------------------- |
| `npm run dev` | 개발용으로 웹사이트 시작 |
| `npm run check` | 코드의 실수 찾기 |
| `npm test` | 테스트 실행 |
| `npm run test:ui` | 테스트를 실행하고 브라우저에 표시 |
| `npm run format` | 서식 정리 |
| `npm run build` | 완성된 웹사이트 빌드 |
| `npm run preview` | 완성된 웹사이트를 내 컴퓨터에서 보기 |

## 파일 위치

```
src/
├── env.ts                 위의 설정
├── hooks.server.ts        모든 페이지와 함께 보내는 보안 헤더
├── routes/                페이지마다 폴더 하나
│   ├── +page.svelte       홈 페이지와 결과
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             관리자 페이지
│   └── og/                누군가 링크를 공유할 때 보이는 사진
└── lib/
    ├── api.ts             백엔드와 통신
    ├── types.ts           백엔드가 보내는 데이터의 형태
    ├── components/        페이지를 이루는 구성 요소
    │   ├── home/          검색창과 홈 페이지의 나머지 부분
    │   ├── results/       판정과 신고 양식
    │   ├── sections/      판정 아래의 세부 정보
    │   ├── guide/         클립 모양의 Vetty와 둘러보기
    │   └── admin/         관리자 페이지의 탭
    ├── results/           결과와 함께 보여 줄 안내 문구 계산
    ├── data/              FAQ, 검사 설명, 예시, 태그라인
    ├── admin/             관리자 페이지를 위한 백엔드 통신
    ├── server/og/         공유용 사진 그리기
    └── ui/                공통 색상, 아이콘, 글자 스타일
```

[API](api.md)의 다음 주소를 사용합니다.

- 결과에는 `/analyze`
- 페이지 사진에는 `/screenshot`
- 누군가 잘못된 결과를 신고하면 `/report`
- 관리자 페이지에는 `/admin/…`

## 결과에 새 항목 표시하기

1. 백엔드가 그 값을 보낸다는 것을 코드가 알 수 있게 `src/lib/types.ts`에 추가하세요.
2. `src/lib/components/sections/`의 알맞은 파일에서 표시하세요.
3. 먼저 계산해야 할 것이 있으면 `src/lib/results/`에서 처리하고, 그 옆에 `.test.ts`로 끝나는 테스트 파일을 추가하세요.

## 스타일

- **쉽게 쓰세요.** 기술에 익숙한 사람뿐 아니라 누구나 이해할 수 있어야 합니다.
- **다크 모드를 생각하세요.** 밝은 색을 먼저 쓴 다음, 각 요소에 `dark:` 버전을 추가하세요.
- **스크립트는 웹사이트 자체에서만 불러오세요.** 브라우저는 그 밖의 스크립트를 차단합니다. [보안](security.md#개발자용)을 참고하세요.

## 두 가지 빌드 방식

- **Docker를 사용하면** 웹사이트는 완성된 파일 폴더가 되고, Caddy라는 작은 프로그램이 제공합니다. 공유용 사진은 실행 중인 서버가 필요하므로 이 버전에서는 작동하지 않습니다.
- **url.vet에서는** Vercel이라는 호스팅 서비스에서 실행되며, 공유용 사진이 작동합니다.

변경 내용을 보내고 싶으신가요? [기여하기](contributing.md)를 보세요.

<!-- translated from web/website/README.md 3d3fc0b6097a -->
