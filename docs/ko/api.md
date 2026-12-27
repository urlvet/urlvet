# API 레퍼런스

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · **한국어** · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

*API*는 한 프로그램이 다른 프로그램을 사용할 수 있게 해 줍니다. url.vet의 API를 사용하면 직접 만든 프로그램에서 링크를 검사하고 웹사이트와 똑같은 결과를 받을 수 있습니다.

웹 주소로 요청을 보내면 JSON 형식의 답이 옵니다. JSON은 프로그램이 읽기 쉬운 텍스트 형식입니다. 계정이나 키는 필요 없습니다.

이 페이지는 코드를 작성하는 분을 위한 문서입니다. API가 무엇을 돌려주는지만 보고 싶다면 [브라우저에서 직접 해 보세요](#대화형-문서-swagger-ui).

**어떤 주소를 쓰나요:**

- **직접 운영하는 서버:** `http://localhost:8080` 또는 서버의 주소입니다. 시험 삼아 써 보는 것 이상이라면 [직접 설치하세요](setup.md).
- **공개 서버:** `https://api.url.vet`. 시험용이며, 이것을 기반으로 서비스를 만들기 위한 곳은 아닙니다. 방문자 한 명당 1분에 20번 요청할 수 있습니다.

아래 예시는 `localhost:8080`을 사용합니다.

## 대화형 문서 (Swagger UI)

Swagger는 API의 모든 주소를 보여 주는 웹 페이지로, 주소마다 **Try it out**(직접 해 보기) 버튼이 있습니다.

| | 내 서버 | 공개 서버 |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| 기계가 읽는 설명 파일 | `http://localhost:8080/swagger/doc.json` | |

**url.vet 개발자용:** 설명 파일은 `server/internal/docs/swagger.yaml`에도 있습니다. 핸들러 위의 주석을 바꾼 뒤에는 다시 생성하세요.

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

도구는 `go install github.com/swaggo/swag/cmd/swag@v1.16.4`로 한 번만 설치하면 됩니다.

---

## URL 분석하기

```
GET /api/v1/analyze?url=<url>
```

링크에 대한 모든 검사를 실행하고 보고서 하나를 돌려줍니다. 웹사이트도 이 주소를 사용하며, 대부분의 프로그램에는 이 주소 하나면 충분합니다.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**보내는 것**

| 이름 | 필수 | 설명 |
|---|---|---|
| `url` | 예 | `https://example.com/page`나 그냥 `example.com` 같은 링크입니다. 최대 2,048자입니다. 링크에 `?`, `&`, `#`이 있으면 먼저 [인코딩](https://developer.mozilla.org/docs/Glossary/Percent-encoding)하세요 |

**받는 것**

| 상태 코드 | 일어난 일 | 응답 |
|---|---|---|
| `200` | 링크를 검사했습니다 | 아래의 보고서 |
| `400` | 링크가 없거나 올바르지 않습니다 | `{"error": "url query param is required"}` 또는 `{"status": "ERROR", "error": "invalid url"}` |
| `422` | 링크 형식은 맞지만 검사할 웹사이트가 없습니다 | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | 요청이 너무 많습니다. 1분 기다리세요 | `{"error": "too many requests", ...}` |

**걸리는 시간:** 최대 15초입니다. 그때까지 끝나지 않은 검사는 빠지며, 보고서가 [어떤 검사인지 알려 줍니다](#완료되지-않은-검사). 링크가 다른 웹사이트로 이어지면 사이트마다 최대 12초가 더 걸리며, 최대 두 곳까지입니다. 프로그램의 제한 시간은 최소 45초로 설정하세요.

**페이지 사진**은 보고서에 들어 있지 않습니다. [`/api/v1/screenshot`](#유틸리티)에 따로 요청하세요.

### 결과 읽기

대부분의 프로그램에는 `result`라는 부분만 있으면 됩니다.

| 필드 | 의미 |
|---|---|
| `result.verdict` | `Safe`, `Suspicious`, `Risky` 중 하나(안전, 의심, 위험) |
| `result.final_score` | 0~100이며 높을수록 안전합니다. 30 미만은 `Risky`, 65 미만은 `Suspicious`, 65 이상은 `Safe`입니다 |
| `result.risk_score` / `result.trust_score` | 점수의 두 측면이며 각각 0~100입니다. [점수 계산 방식](architecture.md#점수-계산-방식)을 참고하세요 |
| `result.reasons.bad_reasons` | 경고 신호이며 쉬운 영어 문장입니다. 없으면 `null`입니다 |
| `result.reasons.good_reasons` | 좋은 신호입니다. 없으면 `null`입니다 |
| `result.reasons.neutral_reasons` | 그 밖에 알아 두면 좋은 사실입니다. 없으면 `null`입니다 |

보고서의 나머지 부분에는 그 이유들의 세부 정보가 담겨 있습니다. 이를 보여 주거나 직접 판단하려는 것이 아니라면 무시해도 됩니다.

| 필드 | 담긴 내용 |
|---|---|
| `url`, `domain` | 검사한 정규화된 URL과 그 등록 가능 도메인입니다. 단축 링크라면 링크가 이어지는 곳입니다(`short_link` 참고) |
| `redirected_from`, `origin` | 제출한 링크가 방문자를 다른 사이트로 보낸 경우에만 있습니다. `redirected_from`에는 `url`(제출한 그대로), `chain`, `target`이 있고, 보고서의 나머지는 `target`을 설명합니다. `origin`은 제출한 링크와 중간 경유지가 결과에 더하는 것(`bad_reasons`, `risk`, `confirmed`)을 나열합니다. 이 값들은 이미 `result`에 반영되어 있습니다 |
| `short_link` | 제출한 링크가 단축 링크 서비스에 있는 경우에만 있습니다. `url`(제출한 그대로), `chain`(따라간 모든 링크), `target`, `resolved`가 있습니다. `resolved`가 `true`이면 보고서의 나머지는 `target`을 설명하고, `false`이면 도착지를 찾지 못한 것이며 판정은 `Suspicious`보다 좋아지지 않습니다 |
| `features` | 인기 순위, TLD 정보, URL 구조(단축 링크, IP 주소 직접 사용, 퓨니코드, 길이, 깊이, 하위 도메인, 키워드, 비슷하게 생긴 문자) |
| `infrastructure` | 조회된 IP, 네임서버, 메일 서버 |
| `domain_info` | RDAP이나 WHOIS의 등록 정보: 등록 대행사, 생성일/만료일, 나이, DNSSEC. 조회에 실패했거나 사이트가 호스팅 플랫폼(`someone.github.io`)에 있으면 `null`입니다. 일부 레지스트리(.de, .eu)는 생성일을 공개하지 않습니다. 이때 `age_known`은 `false`, `age_days`는 `null`이고, `created`는 빈 날짜인 `0001-01-01T00:00:00Z`입니다 |
| `analysis` | 리디렉션 체인(`chain`, `final_url`, `has_domain_jump`), HTTP 상태, HSTS |
| `ssl_info`, `tls_info` | 인증서 발급자, 유효성, 나이, 인증서 투명성, 호스트 이름 일치 여부 |
| `content_data` | 페이지에 담긴 것: 입력 양식(로그인, 결제, 개인정보), 양식이 전송되는 곳, 숨겨진 iframe, 추적기, 그리고 이 도메인의 주인이 아닌 브랜드를 사칭하는지 여부(`brand_check`). 해당되는 경우 `script_redirect`(페이지가 스크립트나 meta refresh로 방문자를 다른 곳으로 보냄), `provider_block`(Cloudflare의 피싱 경고 화면처럼 호스팅 업체나 CDN의 경고 또는 차단 페이지), 그리고 다운로드처럼 웹 페이지가 아닌 응답의 `content_type`/`file_name`도 있습니다. 페이지를 가져오지 못했으면 `null`입니다 |
| `domain_randomness` | 도메인 이름이 기계가 만든 것처럼 보이는 정도 |
| `typosquat_result` | 도메인이 유명한 도메인을 흉내 내는지 여부(`matched_domain`, `distance`) |
| `threat_feeds` | 서버가 보관하는 피싱 및 악성코드 목록(기본은 PhishTank, 켜면 URLhaus와 OpenPhish)과 대조한 결과: `listed`, `match`(이 링크 그대로면 `url`, 소유자가 하나인 같은 호스트의 다른 페이지면 `host`), `sources`, `checked`(불러온 목록) |
| `safe_browsing`, `web_risk` | 해당 서비스를 설정한 경우 Google의 판정: `listed`와 `threat_types`(`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). 설정하지 않으면 생략됩니다. Google의 판정을 보여 준다면 약관에 따라 "Advisory provided by Google"이라는 출처 표시를 해야 합니다 |
| `phishing` | PhishTank의 실시간 API입니다. PhishTank 목록이 불러와지지 않았을 때만 호출하므로 보통 `null`이며, PhishTank 결과는 `threat_feeds`에 담깁니다 |
| `performance` | 전체 시간과 검사별 소요 시간 |

### 완료되지 않은 검사

일부 검사는 웹사이트 자체 같은 다른 서버에 의존하는데, 그 서버가 느리거나 응답하지 않을 수 있습니다. 그래도 결과는 받으며, 아래 필드가 무엇이 빠졌는지 알려 줍니다.

| 필드 | 의미 |
|---|---|
| `incomplete` | 빠진 검사 때문에 판정이 달라질 수 있으면 `true`입니다. 판정을 주의해서 받아들이고 나중에 다시 검사하세요 |
| `incomplete_checks` | 끝나지 않은 검사의 이름입니다(예: `["whois_lookup"]`). 모두 실행되었으면 생략됩니다. `incomplete`가 `false`인데도 비어 있지 않을 수 있습니다. PhishTank나 Google의 요청 제한은 여기에 표시되지만 결과를 불완전하게 만들지는 않습니다 |
| `errors` | 디버깅용 원본 오류 메시지입니다. 오류가 없었으면 `null`입니다 |

### 캐싱

url.vet은 완료된 결과를 24시간 동안 기억하므로, 같은 링크를 다시 검사하면 바로 같은 답이 나옵니다. `incomplete`가 `true`인 결과는 기억하지 않으므로 바로 다시 시도할 수 있습니다.

### 응답 예시

로컬 서버에서 검사한 `https://example.com`의 결과입니다. `domain_info.raw`와 `performance.timings`는 여기에서 줄였습니다.

<details>
<summary>전체 응답 보기</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## 그 밖의 엔드포인트

대부분은 검사 하나만 실행하며 주로 테스트에 유용합니다. 각 주소가 정확히 무엇을 돌려주는지는 [Swagger](#대화형-문서-swagger-ui)에서 볼 수 있습니다.

설명에 따로 적혀 있지 않으면, 위와 같이 링크를 `?url=`로 붙이세요.

### 분석

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/api/v1/analyze` | 모든 검사를 실행하고 전체 보고서를 돌려줍니다 |
| `POST` | `/api/v1/report` | 잘못된 결과를 신고합니다. JSON 본문: `url`(필수), `verdict`, `score`, `expected_verdict`(`Safe`/`Suspicious`/`Risky`), `comment`(최대 1000자). `REPORTS_FILE`(기본값 `data/reports.jsonl`)에 JSON 한 줄로 추가됩니다 |

### 링크 자체

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/api/v1/length` | 링크가 유난히 긴가요? |
| `GET` | `/api/v1/depth` | 링크의 단계가 유난히 많은가요? |
| `GET` | `/api/v1/punycode` | 가짜 이름을 숨길 수 있는 퓨니코드를 쓰나요? |
| `GET` | `/api/v1/ip/check` | 이름 대신 숫자(IP 주소)를 쓰나요? |
| `GET` | `/api/v1/url-shortener` | 단축 링크인가요? |
| `GET` | `/api/v1/trusted-tld` | `.gov`처럼 신뢰받는 끝부분인가요? |
| `GET` | `/api/v1/risky-tld` | 사기꾼이 많이 쓰는 끝부분인가요? |

### 도메인

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | 도메인이 어떤 IP 주소로 연결되나요? |
| `GET` | `/api/v1/rank` | 웹사이트가 얼마나 인기 있나요? |
| `GET` | `/api/v1/domain-info` | 도메인이 언제, 어느 회사를 통해 등록되었나요? |

### 연결

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/api/v1/hsts` | 사이트가 보안 연결(HSTS)을 고집하나요? |
| `GET` | `/api/v1/redirects` | 링크가 단계별로 어디로 이어지나요? |
| `GET` | `/api/v1/status-code` | 페이지가 열리나요, 아니면 오류가 나오나요? |

### 유틸리티

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/health` | url.vet이 실행 중인가요? |
| `GET` | `/api/v1/health` | 위와 같으며 버전이 붙은 주소입니다 |
| `GET` | `/api/v1/screenshot` | 페이지 사진을 PNG 파일로 돌려줍니다. 사설 주소로 이어지면 `400`, 진행 중인 작업이 너무 많으면 `503`입니다 |
| `GET` | `/metrics` | [모니터링](performance.md#prometheus-지표)용 수치입니다. 클라이언트가 이 호스트나 사설 네트워크에 있지 않으면 `404`입니다 |
| `GET` | `/swagger/*` | Swagger 페이지 |

### 관리자

관리자 비밀번호가 필요합니다. 먼저 [비밀번호를 정하세요](security.md#설정-방법).

로그인하면 *토큰*을 받습니다. 24시간 동안 유효한 임시 출입증입니다.

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

그런 다음 모든 요청에 헤더로 토큰을 보내세요: `Authorization: Bearer <token>`. 토큰이 없으면 `401`이 돌아옵니다.

| 메서드 | 경로 | 설명 |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON 본문: `password`. `token`을 돌려줍니다. 비밀번호가 틀리면 `401`, 비밀번호가 설정되지 않았으면 `503`입니다. IP당 1분에 5번까지 시도할 수 있습니다 |
| `GET` | `/api/v1/admin/stats` | 최근 검사 100건의 건수, 캐시 적중률, 평균 소요 시간, 상위 도메인과 판정 |
| `GET` | `/api/v1/admin/recent` | 최근 검사 100건(`scans`), 최신순 |
| `GET` | `/api/v1/admin/errors` | 최근 검사 오류 50건(`errors`), 최신순 |
| `GET` | `/api/v1/admin/reports` | 사용자의 "잘못된 결과" 신고(`reports`), 최신순 |
| `DELETE` | `/api/v1/admin/reports/{id}` | 신고 하나 삭제 |
| `GET` | `/api/v1/admin/cache` | 모든 캐시 항목(`keys`)과 각 항목의 `prefix`, `ttl_seconds`, `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | 캐시 항목 하나 삭제 |
| `DELETE` | `/api/v1/admin/cache` | 모든 캐시 항목 삭제 |

통계, 최근 검사, 오류는 메모리에 보관하므로 다시 시작하면 비워집니다.

### 목록 (브라우저 확장 프로그램용)

프로그램이 이 목록들을 내려받으면 링크를 어디에도 보내지 않고 직접 조회할 수 있습니다. [Chrome 확장 프로그램](chrome-extension.md)은 알려진 사이트 목록을 사용해 검사할 필요가 없는 사이트를 건너뜁니다.

두 목록 모두 `ETag`를 지원합니다. 받은 값을 `If-None-Match`로 다시 보내면, 목록이 바뀌지 않은 경우 짧은 `304 Not Modified` 응답을 받습니다.

| 메서드 | 경로 | 설명 |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | 알려진 피싱 및 악성코드 링크(PhishTank, URLhaus. OpenPhish는 약관에서 재배포를 금지하므로 절대 포함하지 않습니다)를 정렬된 8바이트 SHA-256 접두어로 만들어 `prefixes`에 base64로 담습니다. 각 링크는 정규화한 형태로 해시합니다. 스킴을 빼고, 호스트는 `www.` 없이 소문자로 하며, 끝의 슬래시 하나와 프래그먼트를 제거하고, 쿼리는 유지합니다. 클라이언트는 같은 방식으로 링크를 해시해 로컬에서 조회하므로 아무것도 전송되지 않습니다 |
| `GET` | `/api/v1/lists/known-sites` | 가장 인기 있는 사이트 10,000개(`sites`)와, 그중 누구나 게시할 수 있는 호스트(`user_content`: Google 문서와 Sites, GitHub Pages, 클라우드 저장소 등). 클라이언트는 이 호스트들은 계속 검사해야 합니다 |

---

## 요청 제한

방문자(IP 주소) 한 명은 API 전체를 통틀어 1분에 20번 요청할 수 있습니다. 모든 응답은 남은 횟수를 알려 줍니다.

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix 타임스탬프>
```

`Reset`은 Unix 타임스탬프, 즉 1970년부터 지난 초 수입니다.

제한을 넘으면 상태 코드 `429`를 받으며, `retry_after`가 몇 초 기다려야 하는지 알려 줍니다. 이 헤더가 없다면 캐시가 실행 중이 아닌 것이며, 요청 제한도 없습니다.

직접 운영하는 서버에서는 제한을 바꿀 수 있습니다. [performance.md](performance.md#조정-항목)를 참고하세요.

---

## 오류

문제가 생기면 상태 코드가 400 이상이며, 응답이 문제를 설명합니다. 일부 응답에는 `"status": "ERROR"`도 있습니다.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
