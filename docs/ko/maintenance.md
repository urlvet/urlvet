# 유지 관리

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · **한국어** · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

이 페이지에서는 직접 운영하는 url.vet을 건강하게 유지하기 위한 작업, 즉 백업, 업데이트, 로그, 오래된 결과 지우기를 다룹니다.

url.vet은 대부분 스스로 관리합니다. 이 페이지에서 한 가지만 한다면 [백업](#백업과-복원)을 하세요.

| 작업 | 주기 |
|---|---|
| [백업하기](#백업과-복원) | 매주, 그리고 큰 업데이트 전 |
| [url.vet 업데이트하기](#업데이트) | 새 버전이 나올 때 |
| [오래된 로그 삭제하기](#오래된-로그-삭제하기) | 한 번 설정해 두면 끝 |
| [인기 사이트 목록 갱신하기](#도메인-순위-목록) | 몇 달에 한 번 |

명령어는 서버의 `urlvet` 폴더에서 실행하세요.

---

## 백업과 복원

### 백업할 것

| 대상 | 위치 | 백업해야 하나요? |
|---|---|---|
| 내 설정 | `server/.env`, `docker/prod/.env`, `web/website/.env` | **예.** 비밀번호가 들어 있으므로 사본을 공개하지 마세요 |
| 사용자 신고, 로그, 위협 목록 | `prod_backend_data`라는 Docker 볼륨 | **예.** 신고는 잃어버리면 복구할 수 없습니다 |
| 저장된 결과 | `prod_valkey_data`라는 Docker 볼륨 | 아니요. 사람들이 링크를 검사하면 다시 쌓입니다 |

*Docker 볼륨*은 Docker가 대신 관리해 주는 저장 공간입니다.

### 백업 만들기

먼저 볼륨의 이름을 확인하세요.

```bash
docker volume ls
```

`prod_backend_data`를 찾으세요. 이름이 다르다면 아래 명령어에 그 이름을 사용하세요. 이 확인은 중요합니다. 이름이 틀려도 Docker는 오류를 표시하지 않고, 조용히 빈 볼륨을 만들어 그것을 백업합니다.

그런 다음 모든 것을 파일 하나에 저장하세요.

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

현재 폴더에 `urlvet-data-20260131.tar.gz` 같은 파일이 만들어집니다. 비어 있지 않은지 확인하세요.

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

`./feeds/` 같은 이름이 보여야 하고, 신고를 받은 적이 있다면 `./reports.jsonl`도 보여야 합니다. 이 파일을 다른 컴퓨터로 복사하세요. 서버가 고장 나면 같은 서버에 있는 백업은 도움이 되지 않습니다.

### 백업 복원하기

현재 파일이 백업에 있는 파일로 바뀝니다. `YYYYMMDD`를 백업 날짜로 바꾸세요.

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## 업데이트

```bash
git pull
make start
```

확인할 사항은 먼저 [배포: 업데이트](deployment.md#6-업데이트)를 읽어 보세요.

페이지 미리보기를 찍는 Chrome 브라우저는 따로 업데이트합니다. 새 버전에서 보안 문제가 고쳐지므로 가끔 업데이트하세요.

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## 캐시 관리

*캐시*는 url.vet이 최근 결과를 기억해 두는 곳입니다. 그래서 같은 링크를 두 번째로 검사하면 바로 결과가 나옵니다. 시간이 지나면 저절로 비워집니다. url.vet의 탐지 방식을 바꾸고 그 차이를 바로 보고 싶을 때는 직접 지우세요.

### 쉬운 방법

웹사이트에서 `/admin`을 열고 로그인한 다음 **Cache**(캐시) 탭으로 가세요. 결과를 하나만 지우거나 전부 지울 수 있습니다. 지워도 안전합니다. url.vet이 링크를 다시 검사할 뿐입니다.

### 명령줄 사용하기

`jq`라는 작은 도구가 필요합니다(`sudo apt install jq`). 먼저 내 관리자 비밀번호로 로그인하세요.

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

`your-password` 자리에 내 비밀번호를 넣으면 됩니다. 그런 다음 전부 지우려면 다음을 실행하세요.

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

링크 하나의 결과만 지우려면 다음을 실행하세요.

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### 기억하는 기간

| 대상 | 기간 | 캐시에서의 이름 |
|---|---|---|
| 완료된 결과 | 24시간 | `analyze_result:` |
| 도메인 등록 정보(나이, 등록 업체) | 24시간 | `whois_lookup:` |
| 보안 인증서 | 24시간 | `tls_combined:` |
| 인기 순위 | 24시간 | `domain_rank:` |
| 페이지 콘텐츠 | 3시간 | `content_check:` |
| 리디렉션과 페이지 상태 | 3시간 | `http_combined:` |
| DNS 레코드 | 3시간 | `dns_validity:` |
| IP 주소 | 3시간 | `ip_resolution:` |
| PhishTank의 응답(목록을 불러오지 못한 동안에만 물어봄) | 3시간 | `phishtank:` |
| Google Safe Browsing | 1시간 | `safe_browsing:` |
| Google Web Risk | 1시간 | `webrisk:` |

개발자는 `server/internal/constants/ttls.go`에서 이 시간을 바꿀 수 있습니다.

### 캐시 안을 들여다보기

개발자를 위한 내용입니다. 다음은 캐시 자체의 명령줄을 엽니다.

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      저장된 결과 찾기
TTL "analyze_result:https://example.com"     잊을 때까지 남은 시간(초)
DEL "analyze_result:https://example.com"     삭제하기
INFO memory                                  사용 중인 메모리 양
```

---

## 로그 관리

로그는 url.vet이 실행되면서 남기는 메시지입니다. 무엇이 잘못되었는지 찾는 데 도움이 됩니다. 사람들의 개인정보를 보호하기 위해 IP 주소와 링크 전체는 기록하지 않습니다.

### 로그 보기

```bash
make logs          # 나가려면 Ctrl+C
```

### 로그 파일

`server/.env`에 `LOG_DIR=data/logs`가 설정되어 있으면 url.vet은 하루에 하나씩 로그 파일도 저장합니다. 오늘 파일을 읽으려면 다음을 실행하세요.

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

모든 파일을 현재 폴더로 복사하려면 다음을 실행하세요.

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

서버에서는 정확히 `data/logs`를 사용하세요. 다른 곳에 저장한 파일은 다음 업데이트 때 사라집니다. 개발 버전에서는 `LOG_DIR=logs`를 쓸 수 있으며, 이 경우 `server/logs/`에 저장됩니다.

### 오래된 로그 삭제하기

url.vet은 로그 파일을 절대 지우지 않으므로 디스크가 서서히 찹니다. 다음은 30일이 넘은 파일을 삭제합니다.

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

매일 새벽 3시에 실행하려면 `crontab -e`를 실행하고 맨 끝에 다음 줄을 추가하세요.

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker도 메시지의 사본을 따로 보관하며, 이것도 계속 커집니다. [Docker의 로그 설정](https://docs.docker.com/engine/logging/configure/)으로 크기를 제한할 수 있습니다.

---

## 모두 잘 작동하나요?

```bash
# 백엔드가 응답하나요? {"status":"ok"}가 나와야 합니다
curl http://localhost:8080/health

# 네 부분이 모두 실행 중인가요?
docker compose -f docker/prod/docker-compose.prod.yml ps

# 메모리와 프로세서를 얼마나 쓰고 있나요?
docker stats --no-stream
```

---

## 데이터 파일 업데이트하기

url.vet은 링크를 여러 목록과 비교하는 것도 판정에 활용합니다.

### 위협 목록

알려진 피싱 및 악성코드 링크의 목록입니다. **저절로 업데이트되므로** 아무것도 할 필요가 없습니다. 마지막으로 언제 업데이트되었는지 보려면 다음을 실행하세요.

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

다운로드에 실패하면 url.vet은 마지막 사본을 계속 사용하고 30분 뒤에 다시 시도합니다. 강제로 새로 내려받으려면 목록 파일을 지우고 다시 시작하세요. URLhaus의 예는 다음과 같습니다.

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

PhishTank에는 이 작업을 반복하지 마세요. 키가 없으면 하루에 몇 번만 내려받을 수 있습니다.

### 도메인 순위 목록

[Tranco](https://tranco-list.eu)에서 가져온, 가장 인기 있는 웹사이트 100만 개의 목록입니다. 인기 있는 사이트는 피싱일 가능성이 낮습니다. 최신 목록을 받으려면 다음을 실행하세요.

```bash
make update-ranks
make start-b
```

첫 번째 명령어는 목록을 내려받아 확인합니다. 두 번째 명령어는 그 목록으로 백엔드를 다시 빌드합니다. 예전 순위는 최대 하루 동안 캐시에 남아 있을 수 있습니다.

### 브랜드 목록

이 부분과 다음 부분은 개발자를 위한 내용입니다.

브랜드 목록은 url.vet이 유명 회사인 척하는 페이지를 알아채도록 도와줍니다. 500개가 넘는 브랜드가 있으며 `server/internal/constants/brands.go`에 들어 있습니다. 목록을 바꾼 뒤에는 `make start-b`로 다시 빌드하세요. 개발 버전은 저절로 다시 불러옵니다.

브랜드마다 다음을 지정할 수 있습니다.

- `TitleKeywords`: 어디에 나오든 페이지가 그 브랜드라고 주장한다는 뜻이 되는 문구("paypal", "banco santander", "vodafone login")
- `Names`: 평범한 사이트에서도 쓰는 짧은 이름("vodafone", "amazon"). 로그인이나 결제를 요구하는 페이지, 또는 무료 호스팅에서만 계산합니다. 브랜드 이름이 일상적인 단어, 지명, 제품 종류이기도 하다면 `TitleKeywords`가 아니라 여기에 넣으세요
- `OfficialDomains`: 국가별 도메인을 포함한 브랜드의 주요 도메인. 빠진 것이 있으면 진짜 사이트가 가짜처럼 보입니다. url.vet은 다른 도메인 안에서도 이 이름을 찾으므로, 이름 *자체가* 브랜드인 도메인만 넣으세요
- `AlsoOfficial`: Google의 `research.google`처럼 브랜드가 가진 그 밖의 도메인. 브랜드의 것으로 인정하지만, 다른 곳에서 그 이름을 찾지는 않습니다. "research"처럼 이름이 평범한 단어인 도메인은 여기에 넣으세요
- `Platforms`: Google의 `blogspot.com`처럼 브랜드가 누구나 글을 올릴 수 있게 한 곳. 그곳의 페이지는 브랜드의 것으로 보지 않습니다
- `ExactTitles`: 브랜드의 로그인 페이지에서 쓰지만, 더 긴 제목의 일부로 찾기에는 너무 일반적인 전체 페이지 제목("Sign in to your account"는 Microsoft의 것입니다)
- `TitlePatterns`: 모양이 뚜렷한 제목을 위한 정규 표현식("<이름> :: Steam Profile")
- `OwnNames`: `sparkasse-hannover.de`처럼 회원사마다 자체 도메인이 있는 그룹에 사용

브랜드 변경은 이미 저장된 페이지 콘텐츠에도 적용되지만, 완료된 결과는 지우지 않으면 최대 24시간 동안 그대로입니다.

철자가 틀린 이름(타이포스쿼팅)을 찾을 때는 이 목록 대신 순위 목록에서 가장 인기 있는 사이트 5,000개를 사용합니다.

### 호스팅, 단축 링크, 업로드 호스트 목록

이 목록들도 `server/internal/constants/`에 있습니다.

- `trusted_hosting_platforms.go`와 `customer_site_hosts.go` — 하위 도메인이 고객의 것인 서비스. 고객 사이트는 제공업체의 순위나 나이를 물려받지 않습니다. 제공업체가 Public Suffix List에 없으면 여기에 추가하세요. `ProviderSubdomains`는 제공업체 자신의 하위 도메인(`account.squarespace.com`)을 제공업체의 것으로 유지합니다. `IPHostnameServices`(역시 `customer_site_hosts.go`에 있음)는 IP 주소를 나타내는 이름(`1-2-3-4.sslip.io`, cPanel의 `cprapid.com`)으로, IP 주소를 그대로 쓴 것과 똑같이 점수를 매깁니다
- `provider_service_hosts.go` — 그런 접미사에 있는 제공업체 자신의 엔드포인트
- `user_upload_hosts.go` — 누구나 파일을 올릴 수 있는 곳
- `url_shorteners.go` — 단축 링크 서비스. `ShortLinkPaths`는 일부 경로만 리디렉션하는 사이트용(이메일 클릭 추적, Flowcode QR 코드)이고, `UserPageHosts`는 사용자마다 경로 아래에 페이지를 주는 서비스용(`linktr.ee/someone`)입니다. 이런 페이지는 서비스의 순위를 물려받지 않습니다

이 목록에 빠진 제공업체를 찾으려면 피싱 피드를 상위 100만 순위 목록과 대조한 다음, 순위에 있는 도메인 가운데 피드에 서로 다른 하위 도메인이 많거나 짧고 무작위인 경로가 많은 것을 찾아보세요.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
