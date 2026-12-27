# Setup

<!-- languages -->

**English** · [中文](zh/setup.md) · [Español](es/setup.md) · [Português (Brasil)](pt-BR/setup.md) · [日本語](ja/setup.md) · [Français](fr/setup.md) · [Русский](ru/setup.md) · [Deutsch](de/setup.md) · [한국어](ko/setup.md) · [Bahasa Indonesia](id/setup.md) · [Türkçe](tr/setup.md) · [Tiếng Việt](vi/setup.md)

<!-- /languages -->

This page shows you how to run your own copy of url.vet on your computer. You don't need to be a programmer: copy each command, paste it into a terminal and press Enter.

It takes about 10 minutes, most of it waiting for downloads.

> **Just want to check a link?** You don't need any of this. Go to [url.vet](https://url.vet).
>
> **Want other people to use your copy over the internet?** Follow [Deployment](deployment.md) instead.

## Before you start

You need:

- **A terminal**, the window where you type commands. On a Mac, open the app called *Terminal*. On Linux, look for *Terminal* or *Console*.
- **Docker**, a free program that runs url.vet and everything it needs, so you don't have to install each part yourself. Get [Docker Desktop](https://docs.docker.com/get-started/get-docker/) and open it once.
- **git**, **make** and **openssl**, three small tools. Macs offer to install them the first time you use one. On Linux or WSL, run `sudo apt install git make openssl`.
- **About 1 GB of free memory.**

**On Windows**, you need only Docker Desktop and [git](https://git-scm.com/downloads/win). Follow [Run it on Windows](#run-it-on-windows) instead of the steps below.

To check Docker is ready, run:

```bash
docker compose version
```

You should see a version number starting with `v2` or higher. If you see an error, open Docker Desktop and try again.

## Run it

### Step 1: Download url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

The first line downloads url.vet into a folder called `urlvet`. The second line goes into that folder. Run all the other commands from there.

### Step 2: Create your settings files

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Files called `.env` hold your settings and passwords. These commands make your own copies from the examples. If you skip this step, the next ones will fail.

### Step 3: Add two secrets

url.vet needs two long random passwords. You never have to remember or type them. This command makes one:

```bash
openssl rand -hex 32
```

It prints something like `9f2c1e…`. Run it twice, so you have two different ones, and put them here:

| Open this file | Find this line | What it protects |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Sign-ins to the admin page |
| `docker/prod/.env` | `CACHE_PASSWORD=` | The cache, where url.vet keeps recent results |

Paste each one straight after the `=`, with no spaces:

```
ADMIN_JWT_SECRET=9f2c1e…
```

You can use any text editor. To do it in the terminal, run `nano server/.env`, make the change, then press `Ctrl+O` and `Enter` to save and `Ctrl+X` to close.

`server/.env` also has a line called `CACHE_PASSWORD=`. Leave that one empty. You don't need to change anything else.

### Step 4: Start it

```bash
make start
```

The first time takes a few minutes. When you see `Production started`, it's running.

### Step 5: Check that it works

Open **[localhost:3000](http://localhost:3000)** in your browser and check a link. `localhost` means "this computer", so only you can open that address.

If the page doesn't open or checks fail, see [Troubleshooting](troubleshooting.md).

## Run it on Windows

Open Docker Desktop and wait until it's running. Then open **PowerShell** from the Start menu and run these commands.

**1. Download url.vet and create your settings files:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Make two secrets.** Run this twice. Each time, it prints a long random password:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Save the secrets.** Open each file in Notepad, paste one secret straight after the `=`, and save:

```powershell
notepad server/.env
notepad docker/prod/.env
```

In the first file, the line is `ADMIN_JWT_SECRET=`. In the second, it's `CACHE_PASSWORD=`.

**4. Start url.vet.** The first time takes a few minutes:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Open [localhost:3000](http://localhost:3000)** in your browser and check a link.

Windows doesn't have the `make` command that these pages use. Use these instead, from the `urlvet` folder:

| Instead of | Run this |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

If you plan to change the code, install [WSL](https://learn.microsoft.com/windows/wsl/install). It gives you a Linux terminal, where every command in these pages works.

## Everyday use

| To do this | Run this |
|---|---|
| Stop url.vet (your data is kept) | `make down` |
| Start it again | `make up` |
| See what it's doing | `make logs` (press `Ctrl+C` to leave) |
| Apply a change to a settings file | `make start` |
| Get the latest version | `git pull`, then `make start` |

> **Be careful with `make clean`.** It deletes url.vet's data, including any reports people sent you. It also clears out unused items from your *other* Docker projects. To stop url.vet, use `make down`.

### Turn on the admin page (optional)

The admin page shows recent checks and reports from users. To use it, [set an admin password](security.md#setup), then open [localhost:3000/admin](http://localhost:3000/admin).

---

## For developers

The rest of this page is for people who want to change url.vet's code.

### Develop

The development version updates by itself when you edit the code. It has its own settings file for the cache password:

```bash
cp docker/dev/.env.sample docker/dev/.env      # then set CACHE_PASSWORD in it
make dev-start
```

It also uses `server/.env` from [Step 2](#step-2-create-your-settings-files), including `ADMIN_JWT_SECRET`.

| | Address |
|---|---|
| Website | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| API test page (Swagger) | http://localhost:8080/swagger/index.html |

The development and normal versions both use port 8080, so stop one before you start the other. After you change `server/.env`, run `make dev-restart`.

### Without Docker

You need [Go](https://go.dev/dl/) (the version named in `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24, and Redis or Valkey running on your computer.

The backend reads its settings file only inside Docker. Outside Docker, load the settings into your terminal first.

In one terminal, start the backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

In a second terminal, start the website:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Page previews use the Chrome or Chromium on your computer. If Redis or Valkey isn't running, checks still work, but results aren't saved and there's no limit on requests.

### All commands

Run `make help` to see every command. The main ones:

| Command | What it does |
|---|---|
| `make start` / `make dev-start` | Build and start |
| `make up` / `make dev-up` | Start without building |
| `make down` / `make dev-down` | Stop |
| `make logs` / `make dev-logs` | Show the logs |
| `make start-b` | Build and start everything except the website |
| `make dev-restart` | Restart the development version |
| `make ps` | List the development containers |
| `make sh-backend` | Open a terminal inside the development backend |
| `make doctor` | Check that Docker and Go are installed |
| `make ci` | Run every check and test. See [Testing](testing.md) |

### Without make

If you can't install `make`, use these instead:

```bash
# Normal version: start, show logs, stop
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Development version: start, show logs, stop
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome extension

See the [extension's own guide](../web/chrome-extension/README.md).
