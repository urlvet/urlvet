# 설치

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · **한국어** · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

이 페이지에서는 내 컴퓨터에서 url.vet을 직접 실행하는 방법을 알려 드립니다. 프로그래머가 아니어도 괜찮습니다. 명령어를 하나씩 복사해 터미널에 붙여넣고 Enter 키를 누르면 됩니다.

10분 정도 걸리며, 대부분은 다운로드를 기다리는 시간입니다.

> **링크만 검사하고 싶으신가요?** 이 과정은 필요 없습니다. [url.vet](https://url.vet)으로 가세요.
>
> **다른 사람이 인터넷으로 접속해 사용하게 하고 싶으신가요?** 이 페이지 대신 [배포](deployment.md)를 따라 하세요.

## 시작하기 전에

다음이 필요합니다.

- **터미널:** 명령어를 입력하는 창입니다. Mac에서는 *Terminal*(터미널) 앱을 여세요. Linux에서는 *Terminal*이나 *Console*을 찾아보세요.
- **Docker:** url.vet과 여기에 필요한 모든 것을 실행해 주는 무료 프로그램입니다. 덕분에 각 부분을 따로 설치하지 않아도 됩니다. [Docker Desktop](https://docs.docker.com/get-started/get-docker/)을 설치하고 한 번 실행하세요.
- **git**, **make**, **openssl:** 작은 도구 세 가지입니다. Mac에서는 처음 사용할 때 설치할지 물어봅니다. Linux나 WSL에서는 `sudo apt install git make openssl`을 실행하세요.
- **약 1GB의 여유 메모리.**

**Windows에서는** Docker Desktop과 [git](https://git-scm.com/downloads/win)만 있으면 됩니다. 아래 단계 대신 [Windows에서 실행하기](#windows에서-실행하기)를 따라 하세요.

Docker가 준비되었는지 확인하려면 다음을 실행하세요.

```bash
docker compose version
```

`v2` 이상으로 시작하는 버전 번호가 나와야 합니다. 오류가 나오면 Docker Desktop을 열고 다시 시도하세요.

## 실행하기

### 1단계: url.vet 내려받기

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

첫 번째 줄은 url.vet을 `urlvet`이라는 폴더에 내려받습니다. 두 번째 줄은 그 폴더로 들어갑니다. 나머지 명령어는 모두 여기에서 실행하세요.

### 2단계: 설정 파일 만들기

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

`.env`라는 파일에는 설정과 비밀번호가 들어 있습니다. 이 명령어는 예시 파일을 복사해 내 설정 파일을 만듭니다. 이 단계를 건너뛰면 다음 단계가 실패합니다.

### 3단계: 시크릿 두 개 추가하기

url.vet에는 *시크릿*, 즉 길고 무작위인 비밀번호 두 개가 필요합니다. 외우거나 직접 입력할 일은 없습니다. 다음 명령어가 하나를 만들어 줍니다.

```bash
openssl rand -hex 32
```

`9f2c1e…` 같은 값이 출력됩니다. 두 번 실행해 서로 다른 값 두 개를 만들고 다음 위치에 넣으세요.

| 열 파일 | 찾을 줄 | 보호하는 것 |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | 관리자 페이지 로그인 |
| `docker/prod/.env` | `CACHE_PASSWORD=` | url.vet이 최근 결과를 보관하는 캐시 |

각각 `=` 바로 뒤에 공백 없이 붙여넣으세요.

```
ADMIN_JWT_SECRET=9f2c1e…
```

어떤 텍스트 편집기를 써도 됩니다. 터미널에서 하려면 `nano server/.env`를 실행해 내용을 고친 다음, `Ctrl+O`와 `Enter`를 눌러 저장하고 `Ctrl+X`를 눌러 닫으세요.

`server/.env`에도 `CACHE_PASSWORD=`라는 줄이 있습니다. 그 줄은 비워 두세요. 다른 것은 바꿀 필요가 없습니다.

### 4단계: 시작하기

```bash
make start
```

처음에는 몇 분 걸립니다. `Production started`가 보이면 실행 중인 것입니다.

### 5단계: 작동 확인하기

브라우저에서 **[localhost:3000](http://localhost:3000)** 주소를 열고 링크를 검사해 보세요. `localhost`는 "이 컴퓨터"라는 뜻이므로, 이 주소는 지금 쓰는 컴퓨터에서만 열 수 있습니다.

페이지가 열리지 않거나 검사가 실패하면 [문제 해결](troubleshooting.md)을 보세요.

## Windows에서 실행하기

Docker Desktop을 열고 실행될 때까지 기다리세요. 그런 다음 시작 메뉴에서 **PowerShell**을 열고 다음 명령어를 실행하세요.

**1. url.vet을 내려받고 설정 파일을 만듭니다.**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. 시크릿 두 개를 만듭니다.** 다음을 두 번 실행하세요. 실행할 때마다 길고 무작위인 비밀번호가 출력됩니다.

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. 시크릿을 저장합니다.** 각 파일을 메모장으로 열어 `=` 바로 뒤에 시크릿을 하나씩 붙여넣고 저장하세요.

```powershell
notepad server/.env
notepad docker/prod/.env
```

첫 번째 파일에서는 `ADMIN_JWT_SECRET=` 줄이고, 두 번째 파일에서는 `CACHE_PASSWORD=` 줄입니다.

**4. url.vet을 시작합니다.** 처음에는 몇 분 걸립니다.

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. 브라우저에서 [localhost:3000](http://localhost:3000)을 열고** 링크를 검사해 보세요.

Windows에는 이 문서에서 사용하는 `make` 명령어가 없습니다. 대신 `urlvet` 폴더에서 다음 명령어를 사용하세요.

| 이 명령어 대신 | 이것을 실행하세요 |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

코드를 수정할 계획이라면 [WSL](https://learn.microsoft.com/windows/wsl/install)을 설치하세요. 이 문서의 모든 명령어가 작동하는 Linux 터미널을 쓸 수 있습니다.

## 일상적인 사용

| 하려는 일 | 실행할 명령어 |
|---|---|
| url.vet 중지하기(데이터는 유지됩니다) | `make down` |
| 다시 시작하기 | `make up` |
| 무엇을 하고 있는지 보기 | `make logs`(나가려면 `Ctrl+C`) |
| 설정 파일의 변경 내용 적용하기 | `make start` |
| 최신 버전 받기 | `git pull` 다음에 `make start` |

> **`make clean`을 쓸 때는 조심하세요.** 사용자들이 보낸 신고를 포함해 url.vet의 데이터를 삭제합니다. *다른* Docker 프로젝트에서 쓰지 않는 항목까지 함께 정리합니다. url.vet을 중지하려면 `make down`을 사용하세요.

### 관리자 페이지 켜기(선택 사항)

관리자 페이지에서는 최근 검사와 사용자들이 보낸 신고를 볼 수 있습니다. 사용하려면 [관리자 비밀번호를 정한](security.md#설정-방법) 다음 [localhost:3000/admin](http://localhost:3000/admin)을 여세요.

---

## 개발자용

여기부터는 url.vet의 코드를 수정하려는 분을 위한 내용입니다.

### 개발하기

개발 버전은 코드를 수정하면 자동으로 업데이트됩니다. 캐시 비밀번호를 담는 설정 파일은 따로 있습니다.

```bash
cp docker/dev/.env.sample docker/dev/.env      # 그런 다음 파일 안의 CACHE_PASSWORD를 설정하세요
make dev-start
```

[2단계](#2단계-설정-파일-만들기)에서 만든 `server/.env`도 사용하며, `ADMIN_JWT_SECRET`도 필요합니다.

| | 주소 |
|---|---|
| 웹사이트 | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| API 테스트 페이지(Swagger) | http://localhost:8080/swagger/index.html |

개발 버전과 일반 버전은 모두 8080 포트를 사용하므로, 하나를 시작하기 전에 다른 하나를 중지하세요. `server/.env`를 바꾼 뒤에는 `make dev-restart`를 실행하세요.

### Docker 없이 실행하기

[Go](https://go.dev/dl/)(`server/go.mod`에 적힌 버전), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24가 필요하고, 컴퓨터에서 Redis나 Valkey가 실행 중이어야 합니다.

백엔드는 Docker 안에서만 설정 파일을 읽습니다. Docker 밖에서는 먼저 터미널에 설정을 불러오세요.

한 터미널에서 백엔드를 시작합니다.

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

두 번째 터미널에서 웹사이트를 시작합니다.

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

페이지 미리보기에는 컴퓨터에 설치된 Chrome이나 Chromium을 사용합니다. Redis나 Valkey가 실행 중이 아니어도 검사는 작동하지만, 결과가 저장되지 않고 요청 제한도 없습니다.

### 전체 명령어

`make help`를 실행하면 모든 명령어를 볼 수 있습니다. 주요 명령어는 다음과 같습니다.

| 명령어 | 하는 일 |
|---|---|
| `make start` / `make dev-start` | 빌드하고 시작 |
| `make up` / `make dev-up` | 빌드하지 않고 시작 |
| `make down` / `make dev-down` | 중지 |
| `make logs` / `make dev-logs` | 로그 보기 |
| `make start-b` | 웹사이트를 제외한 모든 것을 빌드하고 시작 |
| `make dev-restart` | 개발 버전 다시 시작 |
| `make ps` | 개발용 컨테이너 목록 보기 |
| `make sh-backend` | 개발용 백엔드 안에서 터미널 열기 |
| `make doctor` | Docker와 Go가 설치되어 있는지 확인 |
| `make ci` | 모든 검사와 테스트 실행. [테스트](testing.md) 참고 |

### make 없이 사용하기

`make`를 설치할 수 없다면 대신 다음을 사용하세요.

```bash
# 일반 버전: 시작, 로그 보기, 중지
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# 개발 버전: 시작, 로그 보기, 중지
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome 확장 프로그램

[확장 프로그램 가이드](chrome-extension.md)를 보세요.

<!-- translated from docs/setup.md ca901f71b7a0 -->
