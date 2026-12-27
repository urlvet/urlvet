# 문제 해결

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · **한국어** · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

아래에서 겪고 있는 문제를 찾아 단계를 따라 하세요. 각 제목은 화면에 보이는 내용입니다.

**무엇이 문제인지 모르겠나요?** url.vet이 실행되면서 남기는 메시지인 로그를 보세요. 보통 마지막 몇 줄에 문제가 나와 있습니다.

```bash
make logs        # 나가려면 Ctrl+C
```

개발 버전에서는 `make dev-logs`를 사용하세요.

## url.vet이 시작되지 않습니다

### `"/app/.env": not found`

**원인:** 설정 파일이 없습니다.

**해결:** 파일을 만든 다음 [설치 3단계](setup.md#3단계-시크릿-두-개-추가하기)의 설명대로 시크릿을 추가하세요.

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**원인:** 꼭 필요한 시크릿이 비어 있어서 백엔드가 멈췄다가 다시 시도하기를 반복합니다.

**해결:** `openssl rand -hex 32`를 실행하고, 결과를 `server/.env`의 `ADMIN_JWT_SECRET=` 뒤에 붙여넣은 다음 `make start`를 실행하세요.

### Docker에 연결할 때 `permission denied`

**원인:** Linux에서는 특정 사용자만 Docker를 쓸 수 있습니다.

**해결:** 자신의 계정을 해당 그룹에 추가한 다음 로그아웃했다가 다시 로그인하세요. 컴퓨터를 완전히 제어할 수 있는 권한이므로 믿을 수 있는 사람에게만 주세요.

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**원인:** Docker가 실행 중이 아닙니다.

**해결:** Docker Desktop을 열고 실행 중이라고 나올 때까지 기다리세요. Linux 서버에서는 `sudo systemctl start docker`를 실행하세요.

### `port is already allocated`

**원인:** 다른 프로그램이 같은 포트를 쓰고 있습니다. 포트는 문 번호와 같아서 하나를 한 프로그램만 쓸 수 있습니다. url.vet에는 8080과 3000이 필요합니다.

**해결:** url.vet의 다른 버전이 켜져 있는 경우가 많습니다. `make down`과 `make dev-down`으로 둘 다 중지한 다음 다시 시도하세요. 그래도 안 되면 `docker ps`를 실행하고 목록에서 `8080`이나 `3000`을 찾아보세요.

### 설정을 바꿨는데 아무 변화가 없습니다

**원인:** 설정은 url.vet을 빌드할 때 복사되므로 다시 시작하는 것만으로는 부족합니다.

**해결:** `make start`를 실행하세요. 다시 빌드합니다.

## 웹사이트는 열리지만 검사가 실패합니다

먼저 백엔드가 실행 중인지 확인하세요.

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}`가 나오지 않으면 로그를 보세요. 나온다면 웹사이트가 백엔드에 연결하지 못하는 것입니다. 이유를 알아보려면 웹사이트를 열고 `F12`를 누른 다음 **Network**(네트워크) 탭을 선택하고 링크를 검사해 보세요. 실패한 요청이 빨간색으로 표시됩니다.

### 사이트는 인터넷에 있는데 빨간색 요청이 `localhost`로 갑니다

**원인:** 웹사이트에 API 주소를 알려 주지 않아서, 방문자 각자의 컴퓨터에서 API를 찾고 있습니다.

**해결:** `web/website/.env`에 주소를 넣은 다음 `make start`를 실행하세요. [배포](deployment.md#1-내려받기와-설정)를 참고하세요.

### `CORS`나 `403`이 표시됩니다

**원인:** 백엔드는 목록에 있는 웹사이트의 요청만 받는데, 내 웹사이트가 목록에 없습니다.

**해결:** `server/.env`에서 `CORS_ALLOWED_ORIGINS`를 `https://yourdomain.com`처럼 내 웹사이트 주소로 설정하세요. `https://`는 포함하고 맨 끝의 `/`는 빼세요. 그런 다음 `make start`를 실행하세요.

### `mixed content`가 표시됩니다

**원인:** 웹사이트는 `https://`를 쓰는데, `http://`로 시작하는 API 주소가 설정되어 있습니다. 브라우저는 이런 요청을 차단합니다.

**해결:** `web/website/.env`에 `https://` 주소를 넣은 다음 `make start`를 실행하세요.

## 결과

### 페이지 미리보기가 없습니다

미리보기는 따로 만들기 때문에 판정은 여전히 맞습니다. 일부 웹사이트는 자동 방문을 차단하므로 미리보기가 가끔 없는 것은 정상입니다.

미리보기가 *하나도* 나오지 않는다면 `docker ps`를 실행하고 목록에 `urlvet-chrome`이 있는지 확인하세요. 없다면 `make up`을 실행하세요.

### 일부 검사가 끝나지 않았다고 나옵니다

웹사이트나 서비스가 응답하는 데 너무 오래 걸렸습니다. 링크를 다시 검사하세요. 끝나지 않은 결과는 저장되지 않으므로 새로운 결과를 받게 됩니다.

모든 링크에서 이런 일이 생긴다면 서버의 방화벽이 나가는 트래픽을 막고 있을 수 있습니다. url.vet에는 나가는 방향의 53, 80, 443, 43 포트가 필요합니다.

### 탐지 규칙을 바꿨는데 결과가 그대로입니다

결과는 24시간 동안 저장됩니다. [저장된 결과를 지우고](maintenance.md#캐시-관리) 다시 검사하세요.

### 판정이 틀렸습니다

죄송합니다. 결과 페이지의 신고 버튼을 사용하거나, 링크를 포함해 [GitHub에 알려 주세요](https://github.com/urlvet/urlvet/issues).

## 제한

### 모든 사람에게 동시에 "too many requests"가 나옵니다

"요청이 너무 많다"는 뜻의 메시지입니다.

**원인:** 백엔드가 모든 방문자를 한 사람으로 여기고 있습니다. 보통 방문자의 주소 대신 프록시의 주소를 보고 있기 때문입니다.

**해결:** [클라이언트 IP와 요청 제한](configuration.md#클라이언트-ip와-요청-제한)을 보세요.

### 로그에 `rate limiting disabled`가 나옵니다

**원인:** 백엔드가 시작할 때 캐시에 연결하지 못해서 요청을 제한하지 않고 있습니다.

**해결:** `docker ps`를 실행하고 `urlvet-valkey`가 `healthy`로 표시되는지 확인하세요. 그런 다음 백엔드를 다시 시작하세요.

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## 관리자 페이지

### `admin access not configured`

아직 비밀번호를 정하지 않았습니다. [보안](security.md#설정-방법)을 보세요.

### 비밀번호가 맞는데 거부됩니다

`server/.env`를 열고 해시가 작은따옴표로 둘러싸여 있는지 확인하세요.

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

필요하면 고친 다음 `make start`를 실행하세요.

## 아직 해결되지 않았나요?

[토론(Discussions)](https://github.com/urlvet/urlvet/discussions)에 질문하세요. 무엇을 했는지, 무엇을 기대했고 실제로 어떻게 되었는지 알려 주시고, 로그의 마지막 몇 줄도 함께 올려 주세요. **비밀번호와 시크릿은 먼저 지우세요.**

보안 문제를 찾았다고 생각되면 대신 [비공개로 신고해 주세요](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
