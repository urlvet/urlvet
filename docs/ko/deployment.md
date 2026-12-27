# 배포

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · **한국어** · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

이 페이지에서는 url.vet을 서버에 올려, 다른 사람들이 안전한 `https://` 연결로 내 웹 주소에서 사용할 수 있게 하는 방법을 알려 드립니다.

한 시간 정도 걸립니다. 서버에 명령어를 입력해야 하지만, 모두 여기에서 복사하면 됩니다. 내 컴퓨터에서만 url.vet을 쓰고 싶다면 이 페이지 대신 [설치](setup.md)를 따라 하세요.

## 필요한 것

- **서버.** 항상 켜져 있는 컴퓨터로, DigitalOcean이나 Hetzner 같은 회사에서 빌립니다. Ubuntu 22.04(또는 Debian 12) 이상, 메모리 2GB 이상인 것을 고르세요.
- **도메인 이름.** 예를 들면 `yourdomain.com`입니다.
- 서버에 설치된 **Docker** 24 버전 이상. [Docker의 안내](https://docs.docker.com/engine/install/)를 따라 설치하세요.
- **git**, **make**, **openssl:** `sudo apt install -y git make openssl`

### 도메인을 서버에 연결하기

주소가 두 개 필요합니다. 하나는 웹사이트용이고, 다른 하나는 검사를 하는 백엔드용입니다.

| 주소 | 용도 |
|---|---|
| `yourdomain.com` | 웹사이트 |
| `api.yourdomain.com` | 백엔드(API) |

도메인을 관리하는 곳에서 DNS 설정을 열고, 각 주소에 **A 레코드**를 추가하세요. 값에는 서버의 IP 주소를 넣습니다. 적용되기까지 몇 분에서 한 시간 정도 걸릴 수 있습니다.

이 페이지에 나오는 `yourdomain.com`은 모두 내 도메인으로 바꾸세요.

---

## 1. 내려받기와 설정

`ssh`로 서버에 접속한 다음 url.vet을 내려받으세요.

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**백엔드의 설정 파일을 만듭니다.**

```bash
cp server/.env.example server/.env
```

`nano server/.env`로 파일을 열고 다음 다섯 줄을 바꾸세요. 나머지는 그대로 두세요. 저장하려면 `Ctrl+O`를 누른 다음 `Enter`를 누르고, 닫으려면 `Ctrl+X`를 누르세요.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<비밀번호 해시>'
ADMIN_JWT_SECRET=<무작위 시크릿>
LOG_DIR=data/logs
```

| 설정 | 넣을 값 |
|---|---|
| `ENV` | 실제 서버에서는 `PROD` |
| `CORS_ALLOWED_ORIGINS` | 웹사이트 주소. `https://`를 포함하고 끝에 `/`는 붙이지 않습니다 |
| `ADMIN_PASSWORD_HASH` | 관리자 비밀번호를 알아볼 수 없게 변환한 값. [만드는 방법](security.md#설정-방법)을 보세요 |
| `ADMIN_JWT_SECRET` | `openssl rand -hex 32`의 출력 |
| `LOG_DIR` | `data/logs`. 업데이트해도 로그가 유지됩니다 |

**캐시 비밀번호를 만듭니다.** 다음 명령어가 무작위 비밀번호를 만들어 저장합니다.

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**웹사이트에 백엔드의 위치를 알려 줍니다.**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

이 단계는 건너뛰지 마세요. 빠뜨리면 웹사이트는 열리지만 모든 검사가 실패합니다.

**위협 목록을 더 추가합니다(선택 사항).** url.vet은 이미 PhishTank의 알려진 피싱 링크 목록을 사용합니다. 무료 키로 다른 목록을 추가할 수 있습니다. [위협 피드](configuration.md#위협-피드-serverenv)를 보고, 목록마다 누가 사용할 수 있는지 규칙을 확인하세요.

> **시크릿은 공개하지 마세요.** url.vet을 빌드할 때 설정이 Docker 이미지 안으로 복사됩니다. 백엔드 이미지를 Docker Hub 같은 공개된 곳에 올리지 마세요.

---

## 2. 스택 시작하기

```bash
make start
```

처음에는 몇 분 걸립니다. 컨테이너라고 부르는 네 부분, 즉 웹사이트, 백엔드, 캐시, 그리고 페이지 미리보기를 찍는 Chrome 브라우저를 시작합니다.

네 개가 모두 실행 중인지 확인하세요.

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

`urlvet-web`, `urlvet-backend`, `urlvet-valkey`, `urlvet-chrome`이 보여야 합니다. 그런 다음 백엔드가 응답하는지 확인하세요.

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}`가 나와야 합니다. 나오지 않으면 [문제 해결](troubleshooting.md)을 보세요.

---

## 3. 리버스 프록시(Caddy)

이제 url.vet이 실행되고 있지만, 아직은 서버 안에서만 쓸 수 있습니다. *리버스 프록시*는 정문과 같습니다. 웹 주소로 들어오는 방문자를 맞이하고, 안전한 `https://` 연결을 만들어 url.vet으로 넘겨줍니다.

[Caddy](https://caddyserver.com)를 추천합니다. 보안 인증서를 알아서 받고 갱신해 주기 때문입니다.

**Caddy를 설치합니다.** Docker가 아니라 서버 자체에 설치하세요.

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**두 주소를 알려 줍니다.** `sudo nano /etc/caddy/Caddyfile`로 Caddy의 설정을 열고, 있던 내용을 지운 다음 아래 내용을 붙여넣으세요. 도메인은 내 것으로 바꾸세요.

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**새 설정을 불러옵니다.**

```bash
sudo systemctl reload caddy
```

이제 `https://yourdomain.com`을 열고 링크를 검사해 보세요. 처음 접속할 때는 Caddy가 인증서를 받는 동안 몇 초 걸릴 수 있습니다.

이어서 [방화벽을 설정](#5-방화벽)하세요. Cloudflare를 사용하지 않는다면 다음 부분은 건너뛰세요.

### Cloudflare를 사용하는 경우

주황색 구름을 켠 상태로 Cloudflare를 사용할 때만 필요합니다.

**이유:** 이때 방문자는 Cloudflare를 거쳐 서버에 도착하므로, Caddy에는 방문자의 주소 대신 Cloudflare의 주소가 보입니다. url.vet은 주소마다 요청 수를 제한하기 때문에, 서로 모르는 사람들이 한도 하나를 나눠 쓰면서 서로를 막게 됩니다. 아래 설정은 방문자의 실제 주소를 전달해 줍니다.

Caddyfile 전체를 다음 내용으로 바꾸세요. Caddy 2.7 이상이 필요합니다.

```
{
    servers {
        # https://www.cloudflare.com/ips/ 에 있는 Cloudflare의 IP 대역입니다
        # (거의 바뀌지 않지만, 업그레이드할 때 그 페이지를 확인하세요).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip}는 Cloudflare에서 온 요청이면 CF-Connecting-IP이고,
        # 그 밖의 요청이면 접속한 주소입니다. 그래서 서버로 직접 보낸
        # 요청이 다른 IP인 척할 수 없습니다.
        header_up X-Forwarded-For {client_ip}
    }
}
```

그런 다음 `sudo systemctl reload caddy`를 실행하세요. url.vet에서는 아무것도 바꿀 필요가 없습니다.

- 이 구성에서는 **`TRUSTED_PLATFORM=cloudflare`를 설정하지 마세요.** 서버에 직접 접속하는 사람이 누구든 자기 주소를 속일 수 있게 됩니다.
- Cloudflare의 주소 목록은 거의 바뀌지 않지만, 업데이트할 때 [Cloudflare 페이지](https://www.cloudflare.com/ips/)와 비교해 보세요. [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) 모듈을 넣어 Caddy를 빌드하면 `trusted_proxies cloudflare`가 목록을 최신 상태로 유지해 줍니다.

---

## 4. 대안: Nginx

Caddy를 사용한다면 건너뛰세요. 이미 nginx를 쓰고 있다면 대신 다음 설정을 사용하세요.

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # 필수입니다. 이 줄이 없으면 nginx는 클라이언트가 보낸 X-Forwarded-For를
        # 그대로 전달하고, 백엔드는 그 값을 가장 먼저 읽습니다.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

인증서는 무료 도구인 [Certbot](https://certbot.eff.org)으로 받으세요.

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Cloudflare를 사용한다면** nginx에도 방문자의 실제 주소를 알려 줘야 합니다. nginx의 [realip 모듈](https://nginx.org/en/docs/http/ngx_http_realip_module.html)을 사용하세요. [Cloudflare의 IP 대역](https://www.cloudflare.com/ips/)마다 `set_real_ip_from` 줄을 하나씩 추가한 다음 `real_ip_header CF-Connecting-IP;`를 추가하면 됩니다.

---

## 5. 방화벽

방화벽은 서버의 어떤 *포트*, 즉 문을 인터넷에 열어 둘지 정합니다. 방문자에게는 **80**과 **443** 두 개만 필요합니다. 직접 서버에 접속하려면 **22**도 필요합니다. 나머지는 모두 닫아야 합니다.

**호스팅 회사의 관리 화면에 있는 방화벽을 사용하세요.** 22, 80, 443 포트로 들어오는 트래픽을 허용하고 나머지는 차단하세요. 나가는 트래픽은 열어 두세요. url.vet이 검사할 사이트를 방문해야 하기 때문입니다.

> **여기서는 Linux 자체 방화벽(UFW)만으로는 부족합니다.** Docker는 UFW를 우회하므로, UFW에서 닫혀 있다고 나와도 8080과 3000 포트는 열려 있습니다.

호스팅 회사에 방화벽이 없다면 `docker/prod/docker-compose.prod.yml`에서 두 포트를 닫으세요. `"8080:8080"`을 `"127.0.0.1:8080:8080"`으로, `"3000:80"`을 `"127.0.0.1:3000:80"`으로 바꾼 다음 `make start`를 실행하세요. Caddy와 nginx는 같은 서버에 있으므로 계속 접속할 수 있습니다. 나중에 `git pull`을 할 때 이 파일 때문에 오류가 나면 `git stash`, `git pull`, `git stash pop`을 차례로 실행해 변경 내용을 유지하면서 업데이트하세요.

Docker 밖의 모든 것에는 UFW도 함께 사용할 수 있습니다. 22 포트를 먼저 허용하세요. 그러지 않으면 서버에 접속할 수 없게 됩니다.

```bash
sudo ufw allow 22/tcp    # 내가 서버에 접속할 때 사용
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**`TRUSTED_PLATFORM`을 사용한다면, 예를 들어 해당 플랫폼의 IP 대역만 허용하는 방화벽을 두어 그 플랫폼만 백엔드에 접속할 수 있게 하세요.** 대부분은 이 설정을 쓰지 않습니다. 서버에 Caddy나 nginx 없이 Cloudflare 같은 서비스가 백엔드에 직접 연결할 때 쓰는 설정입니다. Cloudflare라면 [Cloudflare의 주소](https://www.cloudflare.com/ips/)에서 오는 80과 443 포트 접속만 허용하세요. 그러지 않으면 서버의 IP 주소를 알아낸 사람이 누구든 자기 주소를 속여 요청 제한을 피할 수 있습니다.

---

## 6. 업데이트

1. [변경 이력](../../CHANGELOG.md)(영어)을 읽고 무엇이 달라졌는지 확인하세요.
2. `0.4`에서 `0.5`처럼 버전의 가운데 숫자가 바뀌면 먼저 [백업을 만드세요](maintenance.md#백업과-복원). 이런 버전에서는 설정을 바꿔야 할 수도 있습니다.
3. 업데이트하세요.

```bash
git pull
make start
```

다시 시작하는 동안 사이트를 잠시 사용할 수 없습니다.

백엔드만 업데이트하려면 다음을 실행하세요.

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. 모니터링

url.vet이 지금 무엇을 하고 있는지 보려면 다음을 실행하세요. 나가려면 `Ctrl+C`를 누르세요.

```bash
make logs
```

서버 상태를 그래프로 보려고 [Prometheus](https://prometheus.io)를 사용한다면 `http://localhost:8080/metrics`에서 url.vet의 수치를 읽을 수 있습니다. 이 주소는 서버 자체나 사설 네트워크에서만 열리며, 그 밖의 사람에게는 "찾을 수 없음" 페이지가 나옵니다. 수치 목록은 [성능 페이지](performance.md#prometheus-지표)에 있습니다.

## 다음 단계

- [유지 관리](maintenance.md): 백업, 로그, 저장된 결과 지우기
- [문제 해결](troubleshooting.md): 무언가 작동하지 않을 때

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
