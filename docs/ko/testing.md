# 테스트

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · **한국어** · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

테스트는 누군가 코드를 바꾼 뒤에도 url.vet이 여전히 작동하는지 확인하는 작은 프로그램입니다. 이 페이지는 코드를 수정하는 분을 위한 것으로, 테스트를 실행하는 방법과 직접 추가하는 방법을 설명합니다.

## 전체 테스트 실행하기

먼저 웹사이트와 확장 프로그램 테스트에 필요한 것을 설치하세요. 한 번만 하면 됩니다.

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

그런 다음 맨 위 `urlvet` 폴더에서 실행하세요.

```bash
make ci
```

코드 서식을 정리하고, 흔한 실수를 찾고, 테스트를 실행합니다. 1분 정도 걸립니다. 문제가 있으면 멈추고 출력 끝부분에 그 문제를 보여 줍니다.

커밋할 때마다 같은 명령어가 자동으로 실행되므로 문제를 일찍 발견할 수 있습니다.

## 일부 테스트만 실행하기

| 명령어 | 테스트하는 것 |
|---|---|
| `make test` | 백엔드 |
| `make test-frontend` | 웹사이트 |
| `make test-extension` | Chrome 확장 프로그램 |
| `make test-extension-e2e` | 실제 브라우저에서의 확장 프로그램. 먼저 `make dev-up`을 실행하세요 |
| `make check-docs` | 문서의 링크와, 모든 언어가 빠짐없이 있는지 |

백엔드는 범위를 더 좁힐 수 있습니다.

```bash
cd server

go test ./internal/analyzer/                               # 폴더 하나
go test ./internal/analyzer/ -run TestGenerateResult -v    # 이 이름의 테스트
go test -race ./...                                        # 타이밍 버그도 찾기
```

테스트가 코드의 어느 줄까지 실행하는지 보려면 다음을 실행하세요.

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 탐지 규칙에 테스트 추가하기

새 규칙에는 모두 테스트가 필요합니다. 그래야 나중의 변경이 규칙을 조용히 망가뜨리지 않습니다.

1. **실제 예시를 사용하세요.** 그 규칙이 필요하게 만든 링크나 패턴을 적으세요.
2. **정직한 사이트도 추가하세요.** 비슷해 보이지만 표시되면 *안 되는* 사이트를 고르세요. 진짜 사이트를 위험하다고 하는 것은 수상한 사이트를 놓치는 것보다 나쁩니다.
3. **알맞은 파일에 넣으세요.**
   - 규칙이 판정을 바꾼다면 `server/internal/analyzer/feed_fixes_test.go` 또는 `reports_test.go`
   - 페이지나 링크에서 무언가를 찾아내는 규칙이라면 `server/internal/service/checks/feed_fixes_test.go`

이 파일들에 이미 있는 테스트가 따라 하기 좋은 예시입니다.

## 다른 테스트 추가하기

| 바꾼 것 | 테스트를 넣을 곳 |
|---|---|
| 점수 | `server/internal/analyzer/result_test.go`의 `TestGenerateResult_Verdict`에 새 사례 추가. [점수 계산 방식](architecture.md#점수-공식)을 참고하세요 |
| API 주소 | `server/internal/handler/handler_test.go` |
| 웹사이트 | 코드 옆의 `.test.ts`로 끝나는 파일 |
| 확장 프로그램 | `web/chrome-extension/test/` |

의외일 수 있는 점 두 가지가 있습니다.

- url.vet은 `https://` 없는 `example.com`도 받아들여 붙여 줍니다. 뒤에 아무것도 없는 `http://`처럼 말이 안 되는 링크만 거부합니다.
- 링크에서 `#` 뒤의 부분은 유지합니다. 거기에 도착지를 숨기는 링크가 있기 때문입니다.

## 테스트가 다루는 것

**백엔드**(`server/internal/` 안)

| 폴더 | 테스트 내용 |
|---|---|
| `analyzer` | 점수, 판정, 오탐, 리디렉션, 시간 제한, 실제 링크에서 발견한 문제 |
| `handler` | 각 API 주소, 방문자의 IP 주소, 신고, 지표를 볼 수 있는 대상 |
| `handler/middleware`, `logger` | IP 주소와 링크의 비공개 부분이 로그에 남지 않는지 |
| `service/checks` | 링크와 페이지 읽기, 단축 링크, 브랜드 이름, 사설 주소 거부 |
| `service/screenshot` | Chrome이 사설 주소에 접속할 수 없는지, 오래된 사진이 삭제되는지 |
| `service/threatfeeds` | 악성 링크 목록을 읽고 대조하기 |
| `service/typosquat` | 비슷하게 생긴 이름 |
| `service/domaininfo`, `service/rank` | 도메인 나이와 인기 |

**웹사이트**(`web/website/src/` 안): 붙여넣은 메시지에서 링크 찾기, 결과와 함께 보여 주는 안내 문구, FAQ, 보안 헤더.

**확장 프로그램**(`web/chrome-extension/` 안): 유명한 사이트 목록, 결과 표시 방식, 실제 브라우저에서의 전체 실행.

## 실제 피싱 링크로 검사기 시험하기

url.vet 자체 규칙이 얼마나 잘 작동하는지 알아보려면 알려진 악성 링크 목록을 끄세요. 그러지 않으면 목록이 답을 알려 줍니다. `server/.env`에 다음을 설정한 뒤 `make dev-restart`를 실행하세요.

```
THREAT_LOOKUPS=0
```

끝나면 이 줄을 지우고 다시 시작하세요. 그러지 않으면 url.vet이 계속 목록을 무시합니다.

<!-- translated from docs/testing.md 8daedca90062 -->
