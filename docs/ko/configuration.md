# 설정

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · **한국어** · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

이 페이지에는 바꿀 수 있는 모든 설정이 있습니다. 대부분은 그중 몇 개만 필요합니다. [가장 중요한 설정](#가장-중요한-설정)부터 보고 나머지는 그대로 두세요.

## 설정 방식

설정은 `.env`라는 작은 텍스트 파일에 들어 있습니다. 각 줄은 이름, 등호, 값으로 되어 있고 `=` 앞뒤에는 공백이 없습니다.

```
PORT=8080
```

파일은 세 개입니다.

| 파일 | 용도 | 복사해서 만들 원본 |
|---|---|---|
| `server/.env` | 검사를 담당하는 백엔드 | `server/.env.example` |
| `docker/prod/.env` | 캐시 비밀번호 | `docker/prod/.env.sample` |
| `web/website/.env` | 웹사이트 | `web/website/.env.sample` |

개발 버전은 `docker/prod/.env` 대신 `docker/dev/.env`를 사용합니다.

**설정을 바꾼 뒤에는 `make start`를 실행하세요.** 설정은 url.vet을 빌드할 때 복사되므로 다시 시작하는 것만으로는 부족합니다. 개발 버전에서는 `make dev-restart`를 실행하세요.

이 파일들에는 시크릿이 들어 있습니다. 다른 사람과 공유하거나 어디에도 올리지 마세요.

## 가장 중요한 설정

| 설정 | 파일 | 필요한 때 |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | 항상. 없으면 백엔드가 시작되지 않습니다 |
| `CACHE_PASSWORD` | `docker/prod/.env` | 항상 |
| `ADMIN_PASSWORD_HASH` | `server/.env` | 관리자 페이지를 쓸 때 |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | 다른 사람이 인터넷으로 접속해 쓸 때 |
| `PUBLIC_BASE_URL` | `web/website/.env` | 다른 사람이 인터넷으로 접속해 쓸 때 |

무작위 시크릿을 만들려면 `openssl rand -hex 32`를 실행하세요.

## 백엔드 (`server/.env`)

### 일반

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `ENV` | 일반 모드로 실행 | `DEV`는 더 자세한 로그를 색상과 함께 보여 주고 개발자용 테스트 페이지를 추가합니다. 실제 서버에서는 `PROD`를 사용하세요 |
| `PORT` | `8080` | 백엔드가 연결을 기다리는 포트. Docker가 대신 설정합니다 |
| `CORS_ALLOWED_ORIGINS` | 모든 웹사이트 허용 | 내 백엔드를 사용할 수 있는 웹사이트. `https://yourdomain.com`처럼 웹사이트의 전체 주소를 쓰고 끝에 `/`는 붙이지 마세요. 여러 개는 쉼표로 구분합니다. 내 웹사이트가 목록에 없으면 그곳의 검사가 실패합니다 |
| `CHROME_URL` | 같은 컴퓨터의 Chrome 사용 | 페이지 미리보기를 찍는 Chrome의 위치. Docker가 대신 설정합니다 |
| `REPORTS_FILE` | `data/reports.jsonl` | 사용자가 보내는 "이 결과가 틀렸습니다" 신고를 저장할 곳 |

### 관리자 페이지

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `ADMIN_JWT_SECRET` | **백엔드가 시작되지 않습니다** | 관리자의 로그인 상태를 안전하게 유지하는 무작위 시크릿 |
| `ADMIN_PASSWORD_HASH` | 아무도 로그인할 수 없습니다 | 관리자 비밀번호를 알아볼 수 없게 변환한 값. [만드는 방법](security.md#설정-방법)을 보세요. 둘러싼 작은따옴표는 그대로 두세요 |

### 로그

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `LOG_DIR` | 로그 파일을 저장하지 않음 | 로그 파일을 둘 폴더. 하루에 파일 하나씩 만듭니다. 서버에서는 `data/logs`를 사용하세요. 다른 곳에 둔 파일은 다음 업데이트 때 사라집니다 |
| `LOG_TIMEZONE` | `UTC` | 로그 시각에 쓸 시간대. 예: `Asia/Kolkata`, `America/New_York` |

### 캐시

캐시는 최근 결과를 기억합니다. 그래서 같은 링크를 다시 검사하면 바로 결과가 나옵니다. Redis와 똑같이 작동하는 Valkey라는 프로그램에서 실행됩니다.

Docker를 쓴다면 이 설정은 무시해도 됩니다. 처음 두 개는 Docker가 `docker/prod/.env`의 비밀번호를 사용해 직접 설정합니다.

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | 캐시의 위치. Docker 없이 쓴다면 `localhost:6379`를 사용하세요 |
| `CACHE_PASSWORD` | 비밀번호 없음 | 캐시의 비밀번호 |
| `CACHE_DB` | `0` | 사용할 데이터베이스 번호 |
| `CACHE_POOL_SIZE` | `50` | 캐시에 동시에 열 수 있는 연결 수 |
| `CACHE_MIN_IDLE_CONNS` | `10` | 미리 준비해 둘 연결 수 |

### 클라이언트 IP와 요청 제한

남용을 막기 위해 방문자마다 1분에 20번까지 요청할 수 있습니다. url.vet은 인터넷에서 연결을 식별하는 숫자인 IP 주소로 방문자를 구분합니다.

**대부분은 여기서 아무것도 바꿀 필요가 없습니다.** 내 상황을 찾아보세요.

| 내 상황 | 할 일 |
|---|---|
| 내 컴퓨터에서만 url.vet을 사용 | 없음 |
| 같은 서버에 Caddy, nginx, Traefik이 있음 | 없음. nginx라면 [배포](deployment.md#4-대안-nginx)의 설정을 복사하세요 |
| Caddy나 nginx 앞에 Cloudflare가 있음 | 여기서는 없지만, [프록시의 설정을 바꾸세요](deployment.md#cloudflare를-사용하는-경우) |
| 다른 컴퓨터에 프록시가 있음 | 사설 주소라면 없음. 아니라면 `TRUSTED_PROXIES=<프록시 주소>` |
| Cloudflare가 백엔드에 직접 연결 | `TRUSTED_PLATFORM=cloudflare`로 설정하고 [방화벽을 설정하세요](deployment.md#5-방화벽) |
| Fly.io 또는 Google App Engine | `TRUSTED_PLATFORM=flyio` 또는 `TRUSTED_PLATFORM=google-app-engine` |
| 프록시가 전혀 없음 | 없음. 엄격하게 하려면 `TRUSTED_PROXIES=none` |

**프록시가 무엇인가요?** Caddy나 nginx처럼 url.vet 앞에 서서 방문자를 url.vet으로 넘겨주는 프로그램입니다.

**이 설정이 있는 이유.** 프록시 뒤에서는 모든 방문자가 프록시의 주소에서 온 것처럼 보입니다. 그래서 프록시는 요청마다 방문자의 실제 주소를 적은 쪽지(`X-Forwarded-For` 또는 `X-Real-IP`라는 헤더)를 붙입니다. 하지만 누구나 가짜 쪽지를 써서 매번 새로운 방문자인 척할 수 있습니다. 그래서 url.vet은 신뢰하는 프록시가 붙인 쪽지만 믿습니다.

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `TRUSTED_PROXIES` | 이 컴퓨터와 사설 네트워크를 신뢰 | 믿을 프록시. IP 주소나 대역을 쉼표로 구분해 적습니다. `none`은 아무도 믿지 않습니다. `all`은 모두를 믿으므로 누구나 제한을 피할 수 있게 됩니다 |
| `TRUSTED_PLATFORM` | 사용 안 함 | Cloudflare처럼 백엔드에 *직접* 연결하는 서비스용: `cloudflare`, `flyio`, `google-app-engine` 또는 헤더 이름 |

알아 두면 좋은 점:

- **모든 사람이 동시에 제한에 걸린다면** 백엔드가 방문자의 주소 대신 프록시의 주소를 보고 있는 것입니다. 로그에도 경고가 남습니다. 프록시를 `TRUSTED_PROXIES`에 추가하세요.
- **`TRUSTED_PROXIES`는 기본 목록에 더해지는 것이 아니라 기본 목록을 대체합니다.** 사용하는 모든 프록시를 넣으세요.
- **`TRUSTED_PLATFORM`을 사용한다면 그 플랫폼만 백엔드에 접속할 수 있게 하세요.** 예를 들어 해당 플랫폼의 IP 대역만 허용하는 방화벽을 두면 됩니다. 그러지 않으면 직접 접속하는 사람이 누구든 자기 주소를 속일 수 있습니다. 빌린 서버에서는 [호스팅 업체의 방화벽](deployment.md#5-방화벽)을 사용하세요. Docker는 Linux에 내장된 방화벽(UFW)을 우회하기 때문입니다.
- **플랫폼과 url.vet 사이에 내 서버의 프록시가 있다면** `TRUSTED_PLATFORM`을 사용하지 마세요. 대신 프록시의 설정을 바꾸세요.
- **사설 네트워크에는 집이나 사무실 네트워크도 포함됩니다.** 그 안에 있는 사람이 자기 주소를 속일 수 있습니다. 걱정된다면 `TRUSTED_PROXIES`를 프록시의 주소로만 설정하세요.

<details>
<summary>기술적인 세부 내용</summary>

기본으로 신뢰하는 주소는 `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`입니다. Docker 호스트에서 실행되는 프록시는 Docker 게이트웨이(`172.17.0.1` 등)에서 연결하므로 여기에 포함됩니다.

`X-Forwarded-For`는 오른쪽에서 왼쪽으로 읽습니다. 백엔드는 신뢰하는 주소를 건너뛰고 신뢰하지 않는 첫 번째 주소를 사용하므로, 방문자가 앞쪽에 무엇을 추가하든 거기까지 읽지 않습니다. 백엔드는 시작할 때 어떤 주소를 신뢰하는지 로그에 남깁니다.

</details>

### 위협 피드 (`server/.env`)

이 설정도 `server/.env`에 있습니다. 위협 피드는 이미 피싱이나 악성코드로 신고된 링크의 목록입니다. url.vet은 이 목록을 내려받아 모든 링크와 비교합니다. Google에 물어볼 수도 있습니다.

PhishTank는 따로 설정하지 않아도 작동합니다. 나머지는 선택 사항이며, **누가 사용할 수 있는지에 대한 규칙이 저마다 다르므로** 그 칸을 먼저 확인하세요.

| 출처 | 설정 | 비용 | 사용할 수 있는 사람 |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. 이미 켜져 있으며, `0`으로 설정하면 꺼집니다 | 무료, 계정 불필요 | 기업을 포함한 누구나 |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. 키를 추가하면 켜집니다 | 무료 키, 카드 불필요 | 비영리 용도. 기업은 Spamhaus 구독이 필요합니다 |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. 키를 추가하면 켜집니다 | 무료, 카드 불필요 | 비상업적 용도만 |
| Google Web Risk | `WEBRISK_API_KEY`. 키를 추가하면 켜집니다 | 결제 계정 필요. 한 달에 100,000회까지 무료, 이후 1,000회당 $0.50 | 기업을 포함한 누구나 |
| OpenPhish | `FEED_OPENPHISH`. `1`로 설정하면 켜집니다 | 무료 | 개인 연구나 학술 연구만. 고객 보호에 사용하려면 OpenPhish의 서면 허가가 필요합니다 |

**개인정보는 어떻게 되나요?** PhishTank, URLhaus, OpenPhish의 목록은 내려받아 사용하므로 어떤 링크를 검사하는지 아무에게도 알려지지 않습니다. Safe Browsing에는 각 링크를 알아볼 수 없게 변환한 값의 짧은 일부만 전달되며, 이것만으로는 어떤 링크인지 알 수 없습니다. **Web Risk에는 링크 전체가 전달됩니다.** PhishTank에 링크를 직접 물어보는 것은 목록을 아직 불러오지 못했을 때뿐입니다.

그 밖의 설정:

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `PHISHTANK_API_KEY` | 목록을 6시간마다 업데이트 | 목록을 1시간마다 업데이트합니다. PhishTank는 현재 새 계정을 받지 않습니다 |
| `PHISHTANK_USER_AGENT` | 일반적인 이름 사용 | url.vet이 자신을 소개하는 이름. PhishTank는 `phishtank/<사용자 이름>` 형식을 요청합니다 |
| `FEEDS_DIR` | `data/feeds` | 내려받은 목록을 저장할 곳 |
| `THREAT_LOOKUPS` | 위의 모든 것이 정상 작동 | `0`으로 설정하면 모든 목록과 Google 조회를 끕니다. url.vet 자체의 탐지 능력을 시험할 때 사용합니다 |

상업용 라이선스로 url.vet을 사용하더라도 각 출처의 규칙은 따로 지켜야 합니다.

## Docker Compose (`docker/prod/.env`)

| 설정 | 하는 일 |
|---|---|
| `CACHE_PASSWORD` | 캐시의 비밀번호. Docker가 캐시와 백엔드 모두에 전달하므로 여기에서만 설정하면 됩니다 |

개발 버전은 같은 설정을 `docker/dev/.env`에서 읽습니다.

## 웹사이트 (`web/website/.env`)

| 설정 | 비워 두면 | 하는 일 |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | 백엔드의 주소. `https://api.yourdomain.com/api/v1`처럼 `/api/v1`로 끝나야 합니다. 방문자의 브라우저가 사용하는 주소이므로 인터넷에서 접속할 수 있어야 합니다 |

`PUBLIC_`으로 시작하는 설정은 모든 방문자가 볼 수 있으므로 여기에 시크릿을 넣지 마세요.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
