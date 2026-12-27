# 보안

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · **한국어** · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

이 페이지에서는 두 가지를 다룹니다. 관리자 비밀번호를 정하는 방법과, url.vet이 위험한 링크로부터 서버를 지키는 방법입니다.

보안 문제를 찾으셨나요? [비공개로 신고해 주세요](security-policy.md).

## 관리자 인증

관리자 페이지(웹사이트의 `/admin`)에서는 최근 검사, 오류, 사용자 신고를 볼 수 있습니다. 직접 정한 비밀번호 하나로 보호됩니다.

url.vet은 비밀번호 자체를 저장하지 않습니다. 대신 *해시*를 저장합니다. 해시는 비밀번호를 알아볼 수 없게 변환한 값으로, 비밀번호가 맞는지 확인할 수는 있지만 원래 비밀번호로 되돌릴 수는 없습니다. 누군가 해시를 보더라도 비밀번호는 알 수 없습니다.

### 설정 방법

**1단계: 비밀번호를 해시로 바꾸기**

긴 비밀번호를 고르세요. 무작위 단어 네 개 이상을 이어 붙이면 좋습니다. 그런 다음 두 가지 방법 중 하나를 고르세요. 어느 쪽이든 같은 종류의 해시가 만들어집니다.

| | 이런 분께 좋습니다 |
|---|---|
| [방법 A: 웹사이트](#방법-a-웹사이트-사용하기) | 가장 쉬운 방법입니다. 명령어가 필요 없습니다 |
| [방법 B: 터미널](#방법-b-터미널-사용하기) | 가장 안전하게 비밀을 지키는 방법입니다. 비밀번호가 컴퓨터 밖으로 나가지 않습니다. Mac, Linux, WSL용입니다 |

#### 방법 A: 웹사이트 사용하기

> **다른 곳에서 쓰지 않는 새 비밀번호를 사용하세요.** url.vet이 운영하지 않는 웹사이트에 입력하는 것이기 때문입니다. 공개 서버에는 방법 B를 추천합니다.

1. [argon2.online](https://argon2.online)을 여세요.
2. 양식을 채우세요.

   | 항목 | 입력할 값 |
   |---|---|
   | Plain Text Input | 비밀번호 |
   | Salt | 무작위 영문자와 숫자 16자 정도. 외울 필요는 없습니다 |
   | Parallelism Factor | `4` |
   | Memory Cost | `65536` |
   | Iterations | `3` |
   | Hash Length | `32` |

3. 유형을 고를 수 있다면 **Argon2id**를 선택하세요.
4. 해시를 생성하고 **Encoded Form**을 복사하세요. 반드시 `$argon2id$`로 시작해야 합니다. `$argon2i$`나 `$argon2d$`로 시작한다면 유형을 Argon2id로 바꾸고 다시 시도하세요.

이제 2단계로 가세요.

#### 방법 B: 터미널 사용하기

다음 명령어를 하나씩 실행하세요.

```bash
read -rs PW
```

비밀번호를 입력하고 Enter 키를 누르세요. 입력하는 동안 화면에 아무것도 나타나지 않는데, 정상입니다.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

`$argon2id$`로 시작하는 긴 한 줄짜리 해시가 출력됩니다. 전체를 복사하세요. 그런 다음 터미널이 비밀번호를 잊게 하세요.

```bash
unset PW
```

**2단계: 해시 저장하기**

`server/.env`를 열고 `ADMIN_PASSWORD_HASH`를 찾아 작은따옴표 사이에 해시를 붙여넣으세요.

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

작은따옴표는 그대로 두세요. 없으면 해시의 일부가 사라져서 비밀번호가 작동하지 않습니다.

**3단계: 서명 시크릿이 있는지 확인하기**

같은 파일에서 `ADMIN_JWT_SECRET`에 값이 있어야 합니다. [설치 가이드](setup.md#3단계-시크릿-두-개-추가하기)를 따라 했다면 이미 들어 있습니다. 없다면 `openssl rand -hex 32`를 실행하고 결과를 `=` 뒤에 붙여넣으세요.

url.vet은 로그인한 뒤에 이 시크릿으로 사용자를 알아봅니다. 나중에 바꾸면 모든 사람이 로그아웃됩니다.

**4단계: 새 설정으로 다시 시작하기**

```bash
make start
```

Windows에서는 [Windows용 명령어](setup.md#windows에서-실행하기)를 사용하세요. 개발 버전에서는 `make dev-restart`를 사용하세요.

### 로그인

웹사이트에서 `/admin`을 열고 비밀번호를 입력하세요. 24시간이 지나거나 탭을 닫을 때까지 로그인 상태가 유지됩니다.

1분 안에 5번 시도하면 그 1분이 끝날 때까지 기다려야 합니다. 비밀번호를 추측하려는 사람을 늦출 수는 있지만 완전히 막지는 못하므로, 긴 비밀번호는 여전히 중요합니다.

## SSRF 방어

**위험.** url.vet은 모르는 사람이 보낸 링크를 엽니다. 누군가 공유기 설정 페이지처럼 내부 네트워크 *안쪽*을 가리키는 링크를 보내, url.vet이 비공개 정보를 보여 주게 하려 할 수 있습니다. 이런 수법을 *서버 측 요청 위조*(server-side request forgery), 줄여서 SSRF라고 합니다.

**방어.** url.vet은 공개 인터넷의 주소에만 연결합니다. 세 겹의 보호 장치가 있습니다.

1. **모든 연결을 확인합니다.** 백엔드는 어디든 연결하기 전에 주소를 조회하고, 사설 주소면 거부합니다. 그런 다음 확인한 바로 그 주소에 연결하므로 중간에 주소를 바꿔치기할 수 없습니다.
2. **Chrome도 확인합니다.** 페이지 미리보기는 실제 Chrome 브라우저가 찍는데, 페이지가 열린 뒤에 다른 주소를 불러오려 할 수 있습니다. Chrome의 모든 트래픽은 같은 규칙을 적용하는 백엔드의 필터를 거칩니다.
3. **Chrome은 갇혀 있습니다.** 전용 사설 Docker 네트워크에서 실행되며, 그 필터를 거치지 않고는 인터넷이나 캐시, 다른 서비스에 접속할 방법이 없습니다.

## 웹사이트 보호

웹사이트는 브라우저에 두 가지 규칙을 더 알려 줍니다.

- **다른 웹사이트는 자기 페이지 안에 url.vet을 표시할 수 없습니다.** 그러지 않으면 누군가 자기 페이지 밑에 관리자 페이지를 숨겨 두고 클릭하도록 속일 수 있습니다.
- **웹사이트 자체의 스크립트만 실행할 수 있습니다.** 누군가 페이지에 몰래 코드를 넣는 데 성공하더라도 브라우저가 실행을 거부합니다.

## 개발자용

- 이 확인은 `server/internal/service/checks/safedial.go`의 `SafeDialContext`가 합니다. 링크나 다른 서버의 응답에서 가져온 주소에 연결하는 새 코드는 반드시 `SafeDialContext`나 `NewSafeHTTPClient`를 사용해야 합니다.
- Chrome의 필터는 `server/internal/service/screenshot/proxy.go`에 있습니다. 비어 있는 포트를 골라 쓰고 Chrome의 연결만 받습니다.
- Chrome을 직접 실행한다면 `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`를 붙여 시작하세요. 한 종류의 트래픽(WebRTC)이 필터를 우회하지 못하게 막아 줍니다.
- `CHROME_URL`은 NAT나 로드 밸런서를 거치지 않고 Chrome을 직접 가리켜야 합니다. Chrome이 백엔드로 다시 연결할 수 있어야 하기 때문입니다. 연결할 수 없으면 미리보기가 실패합니다. 필터를 거치지 않는 연결로 대신하는 일은 절대 없습니다.
- 웹사이트의 보안 헤더는 `web/website/src/hooks.server.ts`에 있고, Docker용은 `docker/prod/Caddyfile`에 있습니다. 두 파일의 내용을 똑같이 유지하세요. 스크립트 규칙(CSP)은 `web/website/vite.config.ts`에 있습니다. 웹사이트에 다른 곳의 스크립트가 필요해지면 그 주소를 여기에 추가하세요.

<!-- translated from docs/security.md da409a38b55e -->
