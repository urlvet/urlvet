# Установка

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · **Русский** · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

На этой странице показано, как запустить свою копию url.vet на своём компьютере. Быть программистом не нужно: копируйте каждую команду, вставляйте её в терминал и нажимайте Enter.

Это займёт около 10 минут, и большую часть времени вы будете ждать, пока всё скачается.

> **Нужно просто проверить ссылку?** Всё это вам не понадобится. Откройте [url.vet](https://url.vet).
>
> **Хотите, чтобы вашей копией пользовались другие через интернет?** Тогда вместо этой страницы следуйте инструкции [«Развёртывание»](deployment.md).

## Прежде чем начать

Вам понадобятся:

- **Терминал** — окно, в котором набирают команды. На Mac откройте приложение *Terminal* («Терминал»). В Linux поищите *Terminal* («Терминал») или *Console* («Консоль»).
- **Docker** — бесплатная программа, которая запускает url.vet и всё, что ему нужно, так что вам не придётся устанавливать каждую часть отдельно. Скачайте [Docker Desktop](https://docs.docker.com/get-started/get-docker/) и один раз откройте его.
- **git**, **make** и **openssl** — три небольших инструмента. Mac предложит установить их, когда вы впервые запустите один из них. В Linux или WSL выполните `sudo apt install git make openssl`.
- **Около 1 ГБ свободной оперативной памяти.**

**В Windows** нужны только Docker Desktop и [git](https://git-scm.com/downloads/win). Вместо шагов ниже следуйте разделу [«Запуск на Windows»](#запуск-на-windows).

Чтобы проверить, готов ли Docker, выполните:

```bash
docker compose version
```

Вы должны увидеть номер версии, который начинается с `v2` или больше. Если видите ошибку, откройте Docker Desktop и попробуйте снова.

## Запуск

### Шаг 1. Скачайте url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

Первая строка скачивает url.vet в папку `urlvet`. Вторая переходит в эту папку. Все остальные команды запускайте из неё.

### Шаг 2. Создайте файлы настроек

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

В файлах с именем `.env` хранятся ваши настройки и пароли. Эти команды делают ваши собственные копии из примеров. Если пропустить этот шаг, следующие не сработают.

### Шаг 3. Добавьте два секретных ключа

url.vet нужны два длинных случайных пароля. Запоминать их или вводить вручную не придётся. Эта команда создаёт один:

```bash
openssl rand -hex 32
```

Она выведет что-то вроде `9f2c1e…`. Выполните её дважды, чтобы получить два разных ключа, и вставьте их сюда:

| Откройте этот файл | Найдите эту строку | Что она защищает |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Вход на страницу администратора |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Кеш, где url.vet хранит недавние результаты |

Вставляйте каждый ключ сразу после `=`, без пробелов:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Подойдёт любой текстовый редактор. Чтобы сделать это в терминале, выполните `nano server/.env`, внесите изменение, нажмите `Ctrl+O` и `Enter`, чтобы сохранить, и `Ctrl+X`, чтобы закрыть.

В `server/.env` тоже есть строка `CACHE_PASSWORD=`. Её оставьте пустой. Больше ничего менять не нужно.

### Шаг 4. Запустите

```bash
make start
```

В первый раз это займёт несколько минут. Когда появится `Production started`, url.vet работает.

### Шаг 5. Убедитесь, что всё работает

Откройте **[localhost:3000](http://localhost:3000)** в браузере и проверьте какую-нибудь ссылку. `localhost` означает «этот компьютер», поэтому открыть этот адрес можете только вы.

Если страница не открывается или проверки не удаются, смотрите [«Устранение неполадок»](troubleshooting.md).

## Запуск на Windows

Откройте Docker Desktop и подождите, пока он запустится. Затем откройте **PowerShell** из меню «Пуск» и выполните эти команды.

**1. Скачайте url.vet и создайте файлы настроек:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Создайте два секретных ключа.** Выполните эту команду дважды. Каждый раз она выводит длинный случайный пароль:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Сохраните ключи.** Откройте каждый файл в Блокноте, вставьте по одному ключу сразу после `=` и сохраните:

```powershell
notepad server/.env
notepad docker/prod/.env
```

В первом файле это строка `ADMIN_JWT_SECRET=`. Во втором — `CACHE_PASSWORD=`.

**4. Запустите url.vet.** В первый раз это займёт несколько минут:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Откройте [localhost:3000](http://localhost:3000)** в браузере и проверьте какую-нибудь ссылку.

В Windows нет команды `make`, которая используется на этих страницах. Вместо неё выполняйте в папке `urlvet` эти команды:

| Вместо | Выполните |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Если вы собираетесь менять код, установите [WSL](https://learn.microsoft.com/windows/wsl/install). Вы получите терминал Linux, в котором работают все команды с этих страниц.

## Повседневное использование

| Что нужно сделать | Команда |
|---|---|
| Остановить url.vet (данные сохранятся) | `make down` |
| Снова запустить | `make up` |
| Посмотреть, что он делает | `make logs` (чтобы выйти, нажмите `Ctrl+C`) |
| Применить изменение в файле настроек | `make start` |
| Получить последнюю версию | `git pull`, затем `make start` |

> **Осторожно с `make clean`.** Эта команда удаляет данные url.vet, в том числе все сообщения, которые вам прислали пользователи. Она также удаляет неиспользуемые объекты *других* ваших проектов Docker. Чтобы остановить url.vet, используйте `make down`.

### Включите страницу администратора (по желанию)

На странице администратора видны недавние проверки и сообщения пользователей. Чтобы пользоваться ею, [задайте пароль администратора](security.md#настройка), затем откройте [localhost:3000/admin](http://localhost:3000/admin).

---

## Для разработчиков

Остальная часть страницы — для тех, кто хочет менять код url.vet.

### Разработка

Версия для разработки сама обновляется, когда вы правите код. Для пароля кеша у неё отдельный файл настроек:

```bash
cp docker/dev/.env.sample docker/dev/.env      # затем задайте в нём CACHE_PASSWORD
make dev-start
```

Она также использует `server/.env` из [шага 2](#шаг-2-создайте-файлы-настроек), включая `ADMIN_JWT_SECRET`.

| | Адрес |
|---|---|
| Сайт | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Страница для проверки API (Swagger) | http://localhost:8080/swagger/index.html |

Обычная версия и версия для разработки обе используют порт 8080, поэтому остановите одну, прежде чем запускать другую. После изменения `server/.env` выполните `make dev-restart`.

### Без Docker

Понадобятся [Go](https://go.dev/dl/) (версия указана в `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24, а также запущенный на вашем компьютере Redis или Valkey.

Бэкенд сам читает свой файл настроек только внутри Docker. Без Docker сначала загрузите настройки в терминал.

В одном терминале запустите бэкенд:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Во втором терминале запустите сайт:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Для снимков страниц используется Chrome или Chromium на вашем компьютере. Если Redis или Valkey не запущен, проверки всё равно работают, но результаты не сохраняются, а число запросов не ограничивается.

### Все команды

Чтобы увидеть все команды, выполните `make help`. Основные:

| Команда | Что делает |
|---|---|
| `make start` / `make dev-start` | Собрать и запустить |
| `make up` / `make dev-up` | Запустить без сборки |
| `make down` / `make dev-down` | Остановить |
| `make logs` / `make dev-logs` | Показать журналы |
| `make start-b` | Собрать и запустить всё, кроме сайта |
| `make dev-restart` | Перезапустить версию для разработки |
| `make ps` | Показать контейнеры версии для разработки |
| `make sh-backend` | Открыть терминал внутри бэкенда версии для разработки |
| `make doctor` | Проверить, установлены ли Docker и Go |
| `make ci` | Запустить все проверки и тесты. См. [«Тестирование»](testing.md) |

### Без make

Если вы не можете установить `make`, используйте эти команды:

```bash
# Обычная версия: запуск, журналы, остановка
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Версия для разработки: запуск, журналы, остановка
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Расширение для Chrome

Смотрите [отдельное руководство по расширению](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
