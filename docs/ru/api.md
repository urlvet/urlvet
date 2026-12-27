# Справочник по API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · **Русский** · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

*API* позволяет одной программе пользоваться другой. Через API url.vet ваша программа может проверить ссылку и получить тот же результат, что и сайт.

Вы отправляете запрос на веб-адрес и получаете ответ в JSON — текстовом формате, который программам легко читать. Ни учётная запись, ни ключ не нужны.

Эта страница написана для тех, кто пишет код. Если вы просто хотите посмотреть, что возвращает API, [попробуйте его в браузере](#интерактивная-документация-swagger-ui).

**Какой адрес использовать:**

- **Ваша собственная копия:** `http://localhost:8080` или адрес вашего сервера. [Установите её](setup.md), если вам нужно что-то большее, чем просто попробовать.
- **Общедоступный:** `https://api.url.vet`. Он нужен, чтобы попробовать API, а не чтобы строить на нём свои программы. Каждый посетитель может сделать 20 запросов в минуту.

В примерах ниже используется `localhost:8080`.

## Интерактивная документация (Swagger UI)

Swagger — это веб-страница, на которой перечислены все адреса API и у каждого есть кнопка **Try it out** («Попробовать»).

| | Ваш сервер | Общедоступный сервер |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Машиночитаемое описание | `http://localhost:8080/swagger/doc.json` | |

**Для разработчиков url.vet:** это описание есть и в `server/internal/docs/swagger.yaml`. Когда вы меняете комментарии над обработчиком, создайте его заново:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Сам инструмент устанавливается один раз командой `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Проверка ссылки

```
GET /api/v1/analyze?url=<url>
```

Выполняет все проверки ссылки и возвращает один отчёт. Сайт пользуется тем же адресом, и большинству программ другие не нужны.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Что вы отправляете**

| Имя | Обязательно | Примечания |
|---|---|---|
| `url` | Да | Ссылка, например `https://example.com/page` или просто `example.com`. Не больше 2048 символов. Если в ссылке есть `?`, `&` или `#`, сначала [закодируйте её](https://developer.mozilla.org/docs/Glossary/Percent-encoding) |

**Что вы получаете**

| Код | Что произошло | Ответ |
|---|---|---|
| `200` | Ссылка проверена | Отчёт, описанный ниже |
| `400` | Ссылки нет или она неправильная | `{"error": "url query param is required"}` или `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Ссылка записана правильно, но сайта, который можно проверить, у неё нет | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Слишком много запросов. Подождите минуту | `{"error": "too many requests", ...}` |

**Сколько это длится:** до 15 секунд. Проверки, которые к этому времени не закончились, в отчёт не попадают, и в нём [указано, какие именно](#неполные-проверки). Если ссылка ведёт на другой сайт, прибавьте до 12 секунд на каждый из них, но их не больше двух. Задайте в своей программе время ожидания не меньше 45 секунд.

**Снимка страницы** в отчёте нет. Запросите его отдельно по адресу [`/api/v1/screenshot`](#служебные).

### Как читать результат

Большинству программ нужна только часть `result`:

| Поле | Значение |
|---|---|
| `result.verdict` | `Safe` (безопасно), `Suspicious` (подозрительно) или `Risky` (опасно) |
| `result.final_score` | От 0 до 100, чем выше, тем безопаснее. Ниже 30 — `Risky`, ниже 65 — `Suspicious`, 65 и выше — `Safe` |
| `result.risk_score` / `result.trust_score` | Две составляющие оценки, риск и доверие, каждая от 0 до 100. См. [как считается оценка](architecture.md#как-считается-оценка) |
| `result.reasons.bad_reasons` | Тревожные признаки простыми словами (на английском). `null`, если их нет |
| `result.reasons.good_reasons` | Хорошие признаки. `null`, если их нет |
| `result.reasons.neutral_reasons` | Другие полезные сведения. `null`, если их нет |

В остальной части отчёта — подробности, на которых основаны эти причины. Её можно не читать, если вы не собираетесь показывать их или принимать решение самостоятельно:

| Поле | Что в нём |
|---|---|
| `url`, `domain` | Нормализованный адрес, который был проверен, и его регистрируемый домен. Для короткой ссылки это адрес, на который она ведёт (см. `short_link`) |
| `redirected_from`, `origin` | Есть, только если отправленная ссылка перенаправила посетителей на другой сайт. В `redirected_from` есть `url` (как его отправили), `chain` и `target`; остальная часть отчёта описывает `target`. В `origin` перечислено, что добавляют к результату сама ссылка и промежуточные переходы (`bad_reasons`, `risk`, `confirmed`); всё это уже учтено в `result` |
| `short_link` | Есть, только если отправленная ссылка вела на сервис коротких ссылок: `url` (как его отправили), `chain` (все пройденные ссылки), `target` и `resolved`. Если `resolved` равно `true`, остальная часть отчёта описывает `target`; если `false`, конечный адрес найти не удалось и вердикт не может быть лучше `Suspicious` |
| `features` | Место в рейтинге популярности, сведения о TLD и строение адреса (сервис коротких ссылок, IP-адрес вместо имени, punycode, длина, вложенность, поддомены, ключевые слова, похожие символы) |
| `infrastructure` | Найденные IP-адреса, серверы имён, почтовые серверы |
| `domain_info` | Регистрационные данные из RDAP или WHOIS: регистратор, даты создания и окончания, возраст, DNSSEC. `null`, если запрос не удался или сайт находится на хостинг-платформе (`someone.github.io`). Некоторые реестры (.de, .eu) не публикуют дату создания: тогда `age_known` равно `false`, `age_days` равно `null`, а в `created` стоит нулевая дата `0001-01-01T00:00:00Z` |
| `analysis` | Цепочка перенаправлений (`chain`, `final_url`, `has_domain_jump`), код состояния HTTP, HSTS |
| `ssl_info`, `tls_info` | Издатель сертификата, срок действия, возраст, Certificate Transparency, совпадение с именем сайта |
| `content_data` | Что есть на странице: формы (вход, оплата, личные данные), куда они отправляют данные, скрытые iframe, трекеры и выдаёт ли страница себя за бренд, которому этот домен не принадлежит (`brand_check`). Кроме того, если есть: `script_redirect` (страница отправляет посетителей дальше скриптом или через meta refresh), `provider_block` (страница хостинга или CDN с предупреждением или сообщением о блокировке, например предупреждение Cloudflare о фишинге), а также `content_type`/`file_name` для ответов, которые не являются веб-страницами, например для загружаемых файлов. `null`, если страницу не удалось получить |
| `domain_randomness` | Насколько имя домена похоже на созданное компьютером |
| `typosquat_result` | Подражает ли домен известному (`matched_domain`, `distance`) |
| `threat_feeds` | Совпадения со списками фишинга и вредоносных программ, которые хранит сервер (по умолчанию PhishTank; URLhaus и OpenPhish, если включены): `listed`, `match` (`url` — именно эта ссылка, `host` — другая страница на том же сайте с одним владельцем), `sources` и `checked` (загруженные списки) |
| `safe_browsing`, `web_risk` | Вердикт Google, если этот сервис настроен: `listed` и `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Если не настроен, поля нет. Если вы показываете вердикт Google, его условия требуют подписи «Advisory provided by Google» |
| `phishing` | Живой API PhishTank. К нему обращаются, только пока список PhishTank не загружен, поэтому обычно здесь `null`; результат PhishTank находится в `threat_feeds` |
| `performance` | Общее время и время каждой проверки |

### Неполные проверки

Некоторые проверки зависят от других серверов, например от самого сайта, а те могут отвечать медленно или не отвечать вовсе. Результат вы всё равно получите, а эти поля подскажут, чего не хватает.

| Поле | Значение |
|---|---|
| `incomplete` | `true`, если недостающая проверка могла бы изменить вердикт. Относитесь к вердикту с осторожностью и проверьте ссылку позже ещё раз |
| `incomplete_checks` | Имена проверок, которые не завершились, например `["whois_lookup"]`. Если выполнено всё, поля нет. Может быть непустым, даже когда `incomplete` равно `false`: превышение лимита PhishTank или Google попадает в список, но не делает результат неполным |
| `errors` | Исходные сообщения об ошибках, для отладки. `null`, если ошибок не было |

### Кеширование

url.vet помнит готовый результат 24 часа, поэтому повторная проверка той же ссылки мгновенна и даёт тот же ответ. Результаты, у которых `incomplete` равно `true`, не запоминаются, так что их можно сразу запросить снова.

### Пример ответа

`https://example.com`, проверенный на локальном сервере. Поля `domain_info.raw` и `performance.timings` здесь сокращены.

<details>
<summary>Показать ответ целиком</summary>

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

## Другие адреса

Большинство из них выполняет одну проверку и полезно в основном для тестирования. Что именно возвращает каждый, показано в [Swagger](#интерактивная-документация-swagger-ui).

Если в описании не сказано иначе, добавляйте ссылку как `?url=`, как показано выше.

### Анализ

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/v1/analyze` | Выполняет все проверки и возвращает полный отчёт |
| `POST` | `/api/v1/report` | Сообщить о неверном результате. Тело JSON: `url` (обязательно), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (не больше 1000 символов). Дописывается одной строкой JSON в `REPORTS_FILE` (по умолчанию `data/reports.jsonl`) |

### Сама ссылка

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/v1/length` | Ссылка необычно длинная? |
| `GET` | `/api/v1/depth` | В ней необычно много частей? |
| `GET` | `/api/v1/punycode` | Используется ли в ней punycode, за которым может прятаться поддельное имя? |
| `GET` | `/api/v1/ip/check` | Используется ли в ней номер (IP-адрес) вместо имени? |
| `GET` | `/api/v1/url-shortener` | Это короткая ссылка? |
| `GET` | `/api/v1/trusted-tld` | Заканчивается ли домен на окончание, которому доверяют, например `.gov`? |
| `GET` | `/api/v1/risky-tld` | Заканчивается ли домен на окончание, которое часто используют мошенники? |

### Домен

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | На какие IP-адреса ведёт домен? |
| `GET` | `/api/v1/rank` | Насколько популярен сайт? |
| `GET` | `/api/v1/domain-info` | Когда и через какую компанию зарегистрирован домен? |

### Соединение

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/v1/hsts` | Требует ли сайт защищённого соединения (HSTS)? |
| `GET` | `/api/v1/redirects` | Куда ведёт ссылка, шаг за шагом? |
| `GET` | `/api/v1/status-code` | Страница загружается или показывает ошибку? |

### Служебные

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/health` | Работает ли url.vet? |
| `GET` | `/api/v1/health` | То же самое, но с версией в адресе |
| `GET` | `/api/v1/screenshot` | Снимок страницы в виде файла PNG. `400`, если ссылка ведёт на частный адрес, `503`, если одновременно делается слишком много снимков |
| `GET` | `/metrics` | Показатели для [наблюдения за работой](performance.md#метрики-prometheus). `404`, если клиент не на этом же компьютере и не в частной сети |
| `GET` | `/swagger/*` | Страница Swagger |

### Администратор

Для этих адресов нужен пароль администратора. Сначала [задайте его](security.md#настройка).

Войдите, чтобы получить *токен* — временный пропуск, который действует 24 часа:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Затем отправляйте токен с каждым запросом, в заголовке: `Authorization: Bearer <токен>`. Без него вы получите `401`.

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Тело JSON: `password`. Возвращает `token`. `401` при неверном пароле, `503`, если пароль не задан. Не больше 5 попыток в минуту с одного IP-адреса |
| `GET` | `/api/v1/admin/stats` | Количество проверок, доля попаданий в кеш, средняя длительность, самые частые домены и вердикты за последние 100 проверок |
| `GET` | `/api/v1/admin/recent` | Последние 100 проверок (`scans`), сначала новые |
| `GET` | `/api/v1/admin/errors` | Последние 50 ошибок проверок (`errors`), сначала новые |
| `GET` | `/api/v1/admin/reports` | Сообщения пользователей о неверных результатах (`reports`), сначала новые |
| `DELETE` | `/api/v1/admin/reports/{id}` | Удалить сообщение |
| `GET` | `/api/v1/admin/cache` | Все записи кеша (`keys`) с их `prefix`, `ttl_seconds` и `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Удалить одну запись кеша |
| `DELETE` | `/api/v1/admin/cache` | Удалить все записи кеша |

Статистика, недавние проверки и ошибки хранятся в оперативной памяти, поэтому после перезапуска они пусты.

### Списки (для расширения браузера)

Программа может скачать их и искать ссылки сама, никуда их не отправляя. [Расширение для Chrome](chrome-extension.md) использует список известных сайтов, чтобы пропускать те, которые проверять не нужно.

Оба адреса поддерживают `ETag`: отправьте его значение обратно в `If-None-Match`, и вы получите короткий ответ `304 Not Modified`, если список не изменился.

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Известные ссылки на фишинг и вредоносные программы (PhishTank, URLhaus; никогда OpenPhish, условия которого запрещают передавать список дальше) в виде отсортированных 8-байтовых префиксов SHA-256, в base64, в поле `prefixes`. Каждая ссылка хешируется в нормализованной форме: без схемы, имя сайта строчными буквами без `www.`, удалены одна косая черта в конце и фрагмент, строка запроса сохранена. Клиенты хешируют ссылку точно так же и ищут её у себя, поэтому ничего не отправляется |
| `GET` | `/api/v1/lists/known-sites` | 10 000 самых популярных сайтов (`sites`) и адреса на них, где публиковать может кто угодно (`user_content`: Google Docs и Sites, GitHub Pages, облачные хранилища…); их клиентам всё равно следует проверять |

---

## Лимит запросов

Каждый посетитель (IP-адрес) может сделать 20 запросов в минуту ко всему API. В каждом ответе указано, сколько осталось:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <время Unix>
```

`Reset` — это время Unix, то есть число секунд с начала 1970 года.

Когда лимит исчерпан, вы получаете код `429`, а `retry_after` говорит, сколько секунд подождать. Если этих заголовков нет, значит, кеш не работает, и лимита тоже нет.

На своём сервере лимит можно изменить: смотрите [«Производительность»](performance.md#что-можно-настроить).

---

## Ошибки

Если что-то пошло не так, код состояния будет 400 или больше, а в ответе — объяснение. В некоторых ответах есть ещё и `"status": "ERROR"`.

```json
{ "error": "описание проблемы" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
