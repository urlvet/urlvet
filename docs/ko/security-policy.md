# 보안 정책

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · **한국어** · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

보안 문제란 누군가 해를 끼치는 데 쓸 수 있는 url.vet의 결함입니다. 예를 들어 비공개 정보를 읽거나 서버를 장악하는 것입니다. 이런 문제를 발견해 알려 주신다면 감사합니다.

## 취약점 신고

**비공개로 알려 주세요. 공개 이슈나 풀 리퀘스트를 열지 마세요.** 고치기 전에 다른 사람이 그 문제를 악용할 수 있습니다.

- **가장 좋은 방법:** [GitHub에서 신고하기](https://github.com/urlvet/urlvet/security/advisories/new). url.vet을 관리하는 사람만 볼 수 있습니다.
- **또는 이메일:** 제목에 "Security"를 넣어 [hi@url.vet](mailto:hi@url.vet)으로 보내세요. 3일 안에 답이 없으면 스팸함을 확인한 뒤, 다시 보내거나 GitHub를 이용하세요.

다음 내용을 알려 주세요.

- 어떤 문제이며, 누군가 그것으로 무엇을 할 수 있는지
- 문제를 재현하는 방법(단계별로, 가능하면 예시와 함께)
- 테스트한 버전과 실행 환경(Docker 사용, Cloudflare 뒤 등)

## 이후 진행

1. **3일 안에** 접수했다는 답장을 드립니다.
2. 직접 시험해 보고 확인 결과를 알려 드립니다.
3. 문제를 고치고 진행 상황을 계속 알려 드립니다. 문제를 확인한 날부터 30일 안에 수정 버전을 내는 것을 목표로 합니다.
4. 문제를 설명하는 공개 안내문인 [보안 권고](https://github.com/urlvet/urlvet/security/advisories)를 게시하고, 심각한 문제라면 공식 번호(CVE)를 요청합니다. 원하지 않으시는 경우가 아니면 이름을 밝혀 감사를 표합니다.

권고가 나오기 전까지는 세부 내용을 공개하지 말아 주세요. 그 뒤에는 자유롭게 글을 쓰셔도 됩니다.

## 대상 범위

**해당됨:** 이 저장소의 백엔드, 웹사이트, Chrome 확장 프로그램, Docker 파일.

**해당되지 않음:**

- `/_app/env.js`의 `PUBLIC_*` 값처럼 웹사이트가 의도적으로 보여 주는 설정
- url.vet을 잘못 설정했을 때만 생기는 문제(단, 우리 문서가 그렇게 하라고 안내한 경우는 예외입니다)
- 트래픽을 대량으로 보내 사이트를 마비시키는 것
- 실제로 작동하는 예시가 없는 자동 검사 도구의 보고

## 직접 운영하는 경우

- [최신 상태로 유지](deployment.md#6-업데이트)하세요. `main` 브랜치의 최신 버전을 사용하세요.
- 앞에 Caddy 같은 프록시를 두고, `8080`, `3000`, `6379`, `9222` 포트를 인터넷에 열지 마세요. 방법은 [배포](deployment.md)에 나와 있습니다.
- Cloudflare나 다른 서비스가 백엔드에 직접 연결한다면 [설정이 하나 더](configuration.md#클라이언트-ip와-요청-제한) 필요합니다.
- `TRUSTED_PLATFORM`을 사용한다면 그 플랫폼만 백엔드에 접속할 수 있게 하세요. 예를 들어 방화벽에서 그 플랫폼의 IP 대역만 허용하세요.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
