<div align="center">

# url.vet

**수상한 링크? url.vet에 물어보세요**

**웹사이트: [url.vet](https://url.vet)**


링크가 안전한지 잘 모르겠나요? url.vet에 붙여넣어 보세요. url.vet이 대신 페이지를 방문해 사기의 흔적을 찾고, 점수와 명확한 판정, 페이지 스크린샷을 보여 줍니다. 모든 이유는 쉬운 영어로 설명합니다.

**무료 오픈 소스 · 가입 불필요 · 웹사이트, Chrome 확장 프로그램, API · Docker로 직접 운영 가능**

> 직접 운영할 수 있는 VirusTotal, CheckPhish, URLScan.io의 오픈 소스 대안


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · **한국어** · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ 빠른 시작](#빠른-시작) · [⚙️ 작동 방식](#작동-방식) · [🏛 구성 요소](#구성-요소) · [📚 문서](#문서) · [🤝 기여하기](#기여하기)

<sub>URLvet이라고도 씁니다 · 이전 이름은 SafeSurf입니다</sub>

</div>

---

## 직접 살펴보기

![피싱 탐지 데모](../../assets/demo.gif)

**[url.vet](https://url.vet)** 에서 사용해 보세요. 무료이고 계정도 필요 없습니다.


## 빠른 시작

**링크만 검사하고 싶으신가요?** [url.vet](https://url.vet)으로 가세요. 설치할 것은 없습니다.

**직접 운영하고 싶으신가요?** url.vet과 여기에 필요한 모든 것을 실행해 주는 무료 프로그램인 [Docker](https://docs.docker.com/get-started/get-docker/)가 필요합니다. 준비되면 터미널을 열고 다음 단계를 따라 하세요.

**1. url.vet을 내려받고 설정 파일을 만듭니다.**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. 시크릿 두 개를 추가합니다.** `openssl rand -hex 32`를 두 번 실행해 무작위 비밀번호 두 개를 만드세요. 하나는 `server/.env` 파일의 `ADMIN_JWT_SECRET=` 뒤에, 다른 하나는 `docker/prod/.env` 파일의 `CACHE_PASSWORD=` 뒤에 넣으세요.

**3. 시작합니다.** 처음에는 몇 분 걸립니다.

```bash
make start
```

**4. 브라우저에서 [localhost:3000](http://localhost:3000)을 열고** 링크를 검사해 보세요.

이런 작업이 처음이라면 [설치 가이드](../ko/setup.md)를 보세요. Windows를 포함해 모든 단계를 설명합니다. 문제가 생기면 [문제 해결](../ko/troubleshooting.md)을 참고하세요. 다른 사람이 인터넷으로 접속해 사용하게 하려면 [배포](../ko/deployment.md)를 보세요.


## 제공하는 기능

- **명확한 답:** 안전(Safe), 의심(Suspicious), 위험(Risky) 중 하나의 판정과 0~100점의 점수
- **이유:** url.vet이 찾아낸 모든 내용을 쉬운 영어로 설명
- **페이지 스크린샷:** 페이지를 직접 열어 볼 필요가 없습니다
- **실시간 검사:** 예전 신고 기록만 보지 않고 페이지의 지금 모습을 확인합니다
- **개인정보 보호:** 계정도, 쿠키도, 추적기도 없습니다


## 다른 도구와 비교

도구마다 잘하는 일이 다릅니다.

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **가장 알맞은 용도** | 링크가 안전한지와 그 이유 알아보기 | 여러 보안 회사의 의견 확인하기 | 웹을 이용하는 동안 자동으로 경고받기 | 페이지가 하는 일을 자세히 살펴보기 |
| **판정 방법** | 누구나 읽을 수 있는 규칙과 위협 목록 | 70개가 넘는 검사 엔진과 차단 목록 | Google의 자체 목록 | AI를 포함한 자체 검사와 연구 |
| **얻는 정보** | 판정과 쉬운 말로 설명한 이유 | 각 검사 엔진의 판정과 기술적인 세부 정보 | 링크가 목록에 있으면 위협의 종류 | 자세한 기술 보고서 |
| **페이지 스크린샷** | ✅ | ❌ | ❌ | ✅ |
| **검사 내용의 개인정보 보호** | 공개하지 않습니다. 저장된 결과는 24시간 후 삭제됩니다 | 보고서가 커뮤니티 및 파트너와 공유됩니다 | 앱이 전체 링크를 Google에 보내지 않고 검사할 수 있습니다 | 선택한 공개 범위에 따라 다릅니다 |
| **브라우저 보호** | Chrome 확장 프로그램이 위험한 페이지를 경고합니다¹ | 요청하면 확장 프로그램이 링크를 검사합니다 | Chrome과 다른 브라우저에 내장되어 있습니다 | Chrome 및 Firefox용 확장 프로그램 |
| **파일도 검사** | ❌ | ✅ | ❌ | ❌ |
| **오픈 소스이며 직접 운영 가능** | ✅ | ❌ | ❌ | ❌ |

¹ 현재는 [이 저장소에서 설치](../ko/chrome-extension.md)합니다.

**다른 도구가 더 나은 경우:** 파일을 검사하거나 여러 검사 엔진의 의견을 보려면 VirusTotal을, 페이지를 깊이 조사하려면 urlscan.io를 선택하세요. 무엇을 쓰든 브라우저에 내장된 보호 기능은 켜 두세요. 정말 중요한 링크라면 두 가지 이상의 도구로 확인하세요.

<sub>2026년 12월에 [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference), [urlscan.io](https://urlscan.io/about/)의 문서를 기준으로 확인했습니다. 틀리거나 오래된 내용이 있으면 [알려 주세요](https://github.com/urlvet/urlvet/issues).</sub>

## 이런 분께 추천합니다

- 메시지나 이메일로 이상한 링크를 받은 **모든 분**
- **개인정보를 중요하게 생각하는 분.** url.vet의 로그에는 IP 주소와 검사한 링크 전체가 남지 않습니다. 검사 대상 웹사이트에는 url.vet 서버만 보일 뿐, 검사한 사람은 드러나지 않습니다
- 직접 만든 프로그램에서 링크를 검사하고 싶은 **개발자**
- **보안팀과 연구자**


## Vetty

Vetty는 웹사이트 구석에 있는 종이 클립입니다. 사이트를 안내하고 검사 결과를 이해하도록 도와줍니다. 옛날 오피스 프로그램에 있던 종이 클립 도우미 Clippy에서 영감을 받았습니다.


## 내 프로그램에서 사용하기

url.vet에는 다른 프로그램이 링크를 검사할 수 있게 해 주는 API가 있습니다. 링크를 보내 보세요.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

그러면 `result` 안에 판정과 이유가 담겨 돌아옵니다. 다음은 줄인 예시입니다.

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

반환되는 모든 내용은 [API 레퍼런스](../ko/api.md)에서 볼 수 있습니다.


## 작동 방식

url.vet은 21가지 검사를 동시에 실행해 좋은 신호와 나쁜 신호를 합쳐 39가지를 찾습니다. 각 신호가 신뢰나 위험을 더하고, 이를 모두 합쳐 점수를 냅니다.

| 점수 | 판정 | 의미 |
|---|---|---|
| 65~100 | **안전** (Safe) | 걱정할 만한 점이 없고 좋은 신호가 있습니다 |
| 30~64 | **의심** (Suspicious) | 조심하세요. 이상한 점이 있거나 알려진 정보가 너무 적습니다 |
| 0~29 | **위험** (Risky) | 강한 경고 신호가 있습니다. 어떤 정보도 입력하지 마세요 |

url.vet이 아무것도 모르는 링크는 중간인 50점에서 시작합니다. `bit.ly/abc` 같은 단축 링크는 먼저 따라가서, 연결되는 페이지를 검사합니다.

다음과 같은 것을 살펴봅니다.

| 분류 | 예시 |
|---|---|
| **링크 자체** | 이름 대신 숫자를 쓴 주소, 평범해 보이지만 다른 문자, `login`이나 `verify` 같은 단어 |
| **연결** | 다른 웹사이트로 보내는지, 보안 연결을 쓰는지 |
| **주소 기록(DNS)** | 도메인이 제대로 설정되어 있는지 |
| **보안 인증서** | 유효한지, 이 웹사이트의 것이 맞는지 |
| **도메인** | 얼마나 오래되고 인기 있는지, 이름이 500개가 넘는 브랜드 중 하나를 흉내 내는지(`paypal-login.com`) |
| **페이지** | 비밀번호나 카드 정보를 요구하는 양식, 주소와 맞지 않는 브랜드 이름, 숨겨진 요소, 프로그램 다운로드 |
| **알려진 악성 링크 목록** | PhishTank, 그리고 켜져 있다면 URLhaus, OpenPhish, Google |

AI가 판정하지 않습니다. 모든 점수는 사람이 읽을 수 있는 규칙에서 나오므로 url.vet은 언제나 이유를 말해 줄 수 있습니다. [전체 검사 목록](../ko/architecture.md#urlvet이-확인하는-것)에서 39가지 신호를 모두 설명합니다.

![url.vet 검사 과정](../../assets/ko/pipeline.png)


## 한계

- **틀릴 수 있습니다.** 새로 생긴 정상 웹사이트가 의심스러워 보일 수 있고, 아주 교묘한 가짜가 멀쩡해 보일 수도 있습니다.
- **"안전(Safe)" 판정이 안전을 보장하지는 않습니다.** url.vet이 걱정할 만한 점을 찾지 못했다는 뜻입니다. 메시지가 서두르라고 재촉하거나 돈이나 비밀번호를 요구한다면 판정과 상관없이 조심하세요.


## 구성 요소

url.vet은 Docker에서 함께 실행되는 네 개의 프로그램으로 이루어져 있습니다.

![url.vet 구조](../../assets/ko/architecture.png)

| 구성 요소 | 하는 일 |
|---|---|
| **웹사이트** (`urlvet-web`) | 눈에 보이는 페이지입니다. SvelteKit으로 만들었습니다 |
| **백엔드** (`urlvet-backend`) | 검사를 실행하고 점수를 계산합니다. Go로 작성했습니다 |
| **Chrome** (`urlvet-chrome`) | 페이지 스크린샷을 찍습니다. 스스로는 인터넷에 접속할 수 없고, 불러오는 모든 것이 백엔드의 안전 필터를 거칩니다 |
| **캐시** (`urlvet-valkey`) | 결과를 24시간 동안 기억합니다. 그래서 같은 링크를 다시 검사하면 바로 결과가 나옵니다 |

더 자세한 내용은 [url.vet의 작동 방식](../ko/architecture.md)에서 다룹니다.


## 문서

| 하고 싶은 일 | 읽을 문서 |
|---|---|
| 내 컴퓨터에서 실행하기 | [설치](../ko/setup.md) |
| 다른 사람도 쓸 수 있게 서버에 올리기 | [배포](../ko/deployment.md) |
| 문제 해결하기 | [문제 해결](../ko/troubleshooting.md) |
| 설정 바꾸기 | [설정](../ko/configuration.md) |
| 관리자 비밀번호 정하기 | [보안](../ko/security.md) |
| 백업하기, 로그 보기 | [유지 관리](../ko/maintenance.md) |
| 어떻게 판정하는지 이해하기 | [작동 방식](../ko/architecture.md) |
| 용어 찾아보기 | [용어집](../ko/glossary.md) |
| 내 프로그램에서 사용하기 | [API 레퍼런스](../ko/api.md) |
| Chrome에 추가하기 | [Chrome 확장 프로그램](../ko/chrome-extension.md) |
| 속도나 설계 이유 알아보기 | [성능](../ko/performance.md) · [설계 결정](../ko/design-decisions.md) |
| 테스트 실행하기 | [테스트](../ko/testing.md) |

브라우저에서 API를 사용해 보세요: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## 인용

학술 활동이나 연구에 이 프로젝트를 사용했다면 인용해 주세요. 방법은 [CITATION.cff](../../CITATION.cff)에 있습니다.

## 라이선스

Copyright (C) 2021–2026 Abhishek K P

두 가지 라이선스 중에서 선택할 수 있습니다.

- **무료:** [GNU Affero General Public License v3.0](../../LICENSE)(AGPL-3.0). url.vet을 무료로 사용하고, 수정하고, 호스팅할 수 있습니다. 수정한 버전을 인터넷으로 다른 사람에게 제공한다면 그 사람들에게 소스 코드를 공개해야 합니다.
- **상업용:** 수정 내용을 공개할 수 없는 회사를 위한 유료 [라이선스](../../COMMERCIAL.md)입니다.

쉬운 한국어 설명은 [라이선스 안내](../ko/licensing.md)에 있습니다.


## 기여하기

- 버그를 찾으셨나요? → [이슈 열기](https://github.com/urlvet/urlvet/issues)
- 질문이나 아이디어가 있으신가요? → [토론 시작하기](https://github.com/urlvet/urlvet/discussions)
- 돕고 싶으신가요? → [기여 가이드](../ko/contributing.md). 프로그래머가 아니어도 괜찮습니다

이 프로젝트가 도움이 되었다면 GitHub에서 별(star)을 눌러 주세요.

<!-- translated from README.md 1b8341de958e -->
