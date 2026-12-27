# Развёртывание

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · **Русский** · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

На этой странице показано, как разместить url.vet на сервере, чтобы другие люди могли пользоваться им по вашему собственному адресу с защищённым соединением `https://`.

Это займёт около часа. Вам придётся вводить команды на сервере, но все их можно скопировать отсюда. Если url.vet нужен только на вашем компьютере, следуйте странице [«Установка»](setup.md).

## Что понадобится

- **Сервер.** Это компьютер, который всегда включён; его арендуют у компаний вроде DigitalOcean или Hetzner. Выберите сервер с Ubuntu 22.04 (или Debian 12) или новее и не менее чем 2 ГБ памяти.
- **Доменное имя**, например `yourdomain.com`.
- **Docker** на сервере, версии 24 или новее. Следуйте [инструкции Docker](https://docs.docker.com/engine/install/).
- **git**, **make** и **openssl**: `sudo apt install -y git make openssl`

### Направьте домен на сервер

Нужны два адреса: один для сайта, другой для бэкенда, который выполняет проверки:

| Адрес | Для чего |
|---|---|
| `yourdomain.com` | Сайт |
| `api.yourdomain.com` | Бэкенд (API) |

Там, где вы управляете доменом, откройте настройки DNS и добавьте **запись A** для каждого адреса, указав в качестве значения IP-адрес вашего сервера. Изменения вступят в силу через несколько минут, иногда через час.

Везде на этой странице заменяйте `yourdomain.com` своим доменом.

---

## 1. Скачивание и настройка

Подключитесь к серверу через `ssh` и скачайте url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Создайте файл настроек бэкенда:**

```bash
cp server/.env.example server/.env
```

Откройте его командой `nano server/.env` и измените эти пять строк. Остальные не трогайте. Чтобы сохранить, нажмите `Ctrl+O`, затем `Enter`. Чтобы закрыть, нажмите `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<хеш вашего пароля>'
ADMIN_JWT_SECRET=<случайный секретный ключ>
LOG_DIR=data/logs
```

| Настройка | Что указать |
|---|---|
| `ENV` | `PROD` — для настоящего сервера |
| `CORS_ALLOWED_ORIGINS` | Адрес вашего сайта, с `https://` и без `/` в конце |
| `ADMIN_PASSWORD_HASH` | Хеш вашего пароля администратора: «перемешанный» вариант, из которого сам пароль не восстановить. Смотрите, [как его получить](security.md#настройка) |
| `ADMIN_JWT_SECRET` | То, что вывела команда `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, чтобы журналы сохранялись при обновлении |

**Создайте пароль для кеша.** Эта команда создаёт случайный пароль и сохраняет его:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Укажите сайту, где находится бэкенд:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Не пропускайте этот шаг. Без него сайт откроется, но ни одна проверка не сработает.

**Добавьте другие списки угроз (по желанию).** url.vet уже использует список известных фишинговых ссылок PhishTank. С бесплатными ключами можно добавить и другие. Смотрите [«Списки угроз»](configuration.md#списки-угроз-тоже-в-serverenv) и проверьте, кому правила каждого списка разрешают им пользоваться.

> **Никому не показывайте свои секретные ключи.** При сборке url.vet ваши настройки копируются в образы Docker. Не загружайте образ бэкенда в открытые места вроде Docker Hub.

---

## 2. Запуск

```bash
make start
```

В первый раз это займёт несколько минут. Команда запускает четыре части, которые называются контейнерами: сайт, бэкенд, кеш и браузер Chrome, который делает снимки страниц.

Проверьте, что работают все четыре:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Вы должны увидеть `urlvet-web`, `urlvet-backend`, `urlvet-valkey` и `urlvet-chrome`. Затем проверьте, что бэкенд отвечает:

```bash
curl http://localhost:8080/health
```

Вы должны увидеть `{"status":"ok"}`. Если нет, смотрите [«Устранение неполадок»](troubleshooting.md).

---

## 3. Обратный прокси (Caddy)

url.vet уже работает, но только внутри вашего сервера. *Обратный прокси* — это парадная дверь: он принимает посетителей по вашему адресу, устанавливает защищённое соединение `https://` и передаёт их url.vet.

Мы советуем [Caddy](https://caddyserver.com), потому что он сам получает и продлевает сертификаты безопасности.

**Установите Caddy** на сам сервер, а не в Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Укажите ему два своих адреса.** Откройте его настройки командой `sudo nano /etc/caddy/Caddyfile`, удалите всё, что там есть, и вставьте это, подставив свой домен:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Загрузите новые настройки:**

```bash
sudo systemctl reload caddy
```

Теперь откройте `https://yourdomain.com` и проверьте какую-нибудь ссылку. Первое открытие может занять несколько секунд, пока Caddy получает сертификат.

Теперь [настройте брандмауэр](#5-брандмауэр). Следующую часть пропустите, если не пользуетесь Cloudflare.

### За Cloudflare

Это нужно, только если вы пользуетесь Cloudflare с включённым оранжевым облаком.

**Зачем:** в этом случае посетители попадают на ваш сервер через Cloudflare, и Caddy видит адреса Cloudflare, а не посетителей. url.vet ограничивает число запросов с каждого адреса, поэтому у незнакомых людей был бы один общий лимит и они мешали бы друг другу. Эти настройки передают дальше настоящий адрес каждого посетителя.

Пусть это будет всё содержимое вашего Caddyfile. Нужен Caddy 2.7 или новее:

```
{
    servers {
        # Диапазоны Cloudflare со страницы https://www.cloudflare.com/ips/ (они
        # редко меняются; сверяйтесь с этой страницей при обновлении).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} — это CF-Connecting-IP для запросов от Cloudflare
        # и адрес подключения для всех остальных, поэтому запрос, отправленный
        # прямо на сервер, не может выдать себя за другой IP-адрес.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Затем выполните `sudo systemctl reload caddy`. В самом url.vet ничего менять не нужно.

- **Не задавайте `TRUSTED_PLATFORM=cloudflare`** при такой схеме. Иначе любой, кто подключится прямо к вашему серверу, сможет подделать свой адрес.
- Список адресов Cloudflare меняется редко, но при обновлении сверяйте его с [их страницей](https://www.cloudflare.com/ips/). Если собрать Caddy с модулем [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), то `trusted_proxies cloudflare` будет обновлять список сам.

---

## 4. Вариант с nginx

Пропустите этот раздел, если используете Caddy. Если у вас уже есть nginx, возьмите эти настройки:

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
        # Обязательно: без этой строки nginx передаст тот X-Forwarded-For,
        # который прислал клиент, а бэкенд читает его первым.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Получите сертификаты с помощью бесплатной программы [Certbot](https://certbot.eff.org):

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Если вы пользуетесь Cloudflare**, nginx тоже должен узнавать настоящий адрес каждого посетителя. Используйте его [модуль realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html): добавьте по одной строке `set_real_ip_from` для каждого [диапазона Cloudflare](https://www.cloudflare.com/ips/), а затем `real_ip_header CF-Connecting-IP;`.

---

## 5. Брандмауэр

Брандмауэр решает, какие *порты*, то есть двери вашего сервера, открыты в интернет. Посетителям нужны только два: **80** и **443**. Ещё вам нужен порт **22**, чтобы самим подключаться к серверу. Всё остальное должно быть закрыто.

**Используйте брандмауэр в панели управления вашего хостинга.** Разрешите входящий трафик на порты 22, 80 и 443, а остальной заблокируйте. Исходящий трафик оставьте открытым, потому что url.vet должен открывать проверяемые сайты.

> **Собственного брандмауэра Linux (UFW) здесь недостаточно.** Docker обходит его, поэтому порты 8080 и 3000 остаются открытыми, даже если UFW утверждает, что они закрыты.

Если у вашего хостинга нет брандмауэра, закройте эти два порта в `docker/prod/docker-compose.prod.yml`. Замените `"8080:8080"` на `"127.0.0.1:8080:8080"`, а `"3000:80"` на `"127.0.0.1:3000:80"`, затем выполните `make start`. Caddy и nginx по-прежнему смогут к ним обращаться, потому что работают на том же сервере. Если потом `git pull` пожалуется на этот файл, выполните `git stash`, `git pull` и `git stash pop`, чтобы обновиться и сохранить своё изменение.

Для всего, что работает вне Docker, можно включить и UFW. Сначала разрешите порт 22, иначе вы закроете доступ самим себе:

```bash
sudo ufw allow 22/tcp    # ваше собственное подключение к серверу
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Если вы используете `TRUSTED_PLATFORM`, убедитесь, что к бэкенду может обратиться только эта платформа, — например, с помощью брандмауэра, который пропускает лишь её диапазоны IP-адресов.** Большинству эта настройка не нужна. Она для случая, когда сервис вроде Cloudflare подключается прямо к бэкенду, а Caddy или nginx на вашем сервере нет. Для Cloudflare разрешите порты 80 и 443 только с [адресов Cloudflare](https://www.cloudflare.com/ips/). Иначе любой, кто узнает IP-адрес вашего сервера, сможет подделать свой и обойти лимит запросов.

---

## 6. Обновления

1. Посмотрите в [списке изменений](../../CHANGELOG.md) (на английском), что нового.
2. Если меняется средняя цифра версии, например `0.4` на `0.5`, сначала [сделайте резервную копию](maintenance.md#резервное-копирование-и-восстановление). В таких версиях может понадобиться изменить какую-нибудь настройку.
3. Обновитесь:

```bash
git pull
make start
```

Пока url.vet перезапускается, сайт недолго будет недоступен.

Чтобы обновить только бэкенд:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Наблюдение за работой

Чтобы увидеть, что url.vet делает прямо сейчас, выполните эту команду; чтобы выйти, нажмите `Ctrl+C`:

```bash
make logs
```

Если вы строите графики работы своих серверов в [Prometheus](https://prometheus.io), он может брать показатели url.vet по адресу `http://localhost:8080/metrics`. Этот адрес работает только с самого сервера или из частной сети; все остальные увидят страницу «не найдено». Показатели перечислены на странице [«Производительность»](performance.md#метрики-prometheus).

## Что дальше?

- [Обслуживание](maintenance.md): резервные копии, журналы и удаление сохранённых результатов
- [Устранение неполадок](troubleshooting.md): когда что-то не работает

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
