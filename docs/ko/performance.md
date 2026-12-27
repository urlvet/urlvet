# 성능

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · **한국어** · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

이 페이지에서는 url.vet이 얼마나 빠른지, 서버에 무엇이 필요한지, 무엇을 바꿀 수 있는지 설명합니다.

## 검사에 걸리는 시간

| 상황 | 보통 걸리는 시간 |
|---|---|
| 지난 24시간 안에 누군가 그 링크를 검사함 | 즉시 |
| 일반적인 웹사이트 | 1초 미만에서 몇 초 |
| 느린 웹사이트나 느린 등록 정보 조회 | 최대 15초 |
| 단축 링크 | 어디로 이어지는지 찾느라 몇 초 더 |
| 다른 웹사이트로 보내는 링크 | 사이트마다 최대 12초 더, 최대 두 곳 |

21가지 검사는 모두 동시에 실행되므로 전체 시간은 가장 느린 검사의 시간과 비슷합니다. 보통 도메인 등록 정보를 조회하거나 페이지를 불러오는 검사가 가장 느립니다.

15초가 지나면 url.vet은 더 기다리지 않습니다. 그래도 결과는 받으며, 어떤 검사가 빠졌는지 알려 줍니다.

페이지 사진은 따로 만들기 때문에 판정을 늦추지 않습니다.

## 서버에 필요한 것

| 부분 | 보통 사용하는 메모리 |
|---|---|
| Chrome(페이지 미리보기) | 300~600 MB |
| 백엔드 | 60~170 MB |
| 캐시 | 10~512 MB. 사람들이 링크를 검사할수록 늘다가 멈춥니다 |
| 웹사이트 | 20~50 MB |

메모리 2 GB인 서버면 넉넉합니다. 아무도 링크를 검사하지 않을 때 url.vet은 프로세서를 거의 쓰지 않습니다.

**메모리가 부족한가요?** Chrome이 가장 많이 쓰는데, 페이지 미리보기에만 사용합니다. 미리보기 없이 지낼 수 있다면 중지하세요.

```bash
docker stop urlvet-chrome
```

검사는 전과 같이 작동하지만 사진은 나오지 않습니다. 다음에 `make start`를 실행하면 다시 켜집니다.

## 캐시가 주는 도움

url.vet은 완료된 결과를 24시간 동안 기억합니다. 피싱 공격이 유행할 때는 많은 사람이 같은 링크를 검사하는데, 첫 번째 사람만 기다리면 됩니다.

캐시는 최대 512 MB를 사용할 수 있습니다. 가득 차면 최근에 아무도 요청하지 않은 결과부터 지웁니다.

## 요청 제한

방문자 한 명은 1분에 20번 요청할 수 있습니다. 그 이상은 "too many requests"(요청이 너무 많음) 메시지를 받고 기다려야 합니다. 웹사이트에서 한 번 검사하면 요청을 두 번 사용합니다. 결과에 한 번, 사진에 한 번입니다.

모든 사람이 동시에 제한에 걸린다면 [클라이언트 IP와 요청 제한](configuration.md#클라이언트-ip와-요청-제한)을 보세요.

---

## 개발자용

### 조정 항목

| 바꾸려는 것 | 수정할 곳 |
|---|---|
| 1분당 요청 수 | `server/internal/handler/router.go`의 `RateLimiter(20, time.Minute)` |
| 결과를 기억하는 시간 | `server/internal/constants/ttls.go` |
| 캐시의 메모리 한도 | `docker/prod/valkey.conf`의 `maxmemory` |
| 캐시 연결 수 | `server/.env`의 `CACHE_POOL_SIZE`와 `CACHE_MIN_IDLE_CONNS`. 매우 바쁜 서버라면 늘리세요 |

그런 다음 `make start`를 실행하세요.

### Prometheus 지표

[Prometheus](https://prometheus.io)는 프로그램에서 수치를 모아 그래프로 그릴 수 있게 해 줍니다. url.vet의 지표는 `http://localhost:8080/metrics`에 있으며, 같은 서버나 사설 네트워크에서만 열립니다.

| 지표 | 분류 기준 | 세는 것 |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | 각 검사에 걸리는 시간 |
| `urlvet_task_errors_total` | `task` | 각 검사의 오류 |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | 캐시에 답이 있었던 횟수와 없었던 횟수 |
| `urlvet_http_requests_total` | `method`, `path`, `status` | 요청 |
| `urlvet_http_request_duration_seconds` | `method`, `path` | 요청에 걸리는 시간 |
| `urlvet_risk_score`, `urlvet_trust_score` | | 점수의 분포 |

### 느린 코드 찾기

Go에는 프로그램이 어디에서 시간을 쓰는지 보여 주는 도구가 내장되어 있습니다. 개발 환경에서만 `server/cmd/urlvet/urlvet.go`에 다음을 추가하세요.

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

그런 다음 다른 터미널에서 실행하세요.

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # 프로세서 시간
go tool pprof http://localhost:6060/debug/pprof/heap                  # 메모리
```

Docker 버전에서는 6060 포트가 열려 있지 않으므로, 이 작업에는 백엔드를 [Docker 없이](setup.md#docker-없이-실행하기) 실행하세요. 끝나면 추가한 코드를 지우세요.

<!-- translated from docs/performance.md 0e05372798a1 -->
