# hermes

A shared house list for the family, written in Go. It answers one question: what does
the house need? Anyone can mark something as running low or out, and whoever goes
shopping marks it bought.

It is one small program that serves a web page. It installs on a phone's home screen,
and the screens are in Italian. About 15 MB of memory in a local test.

## What it does

- **Family-only sign-in.** Sign in with Google. Only the email addresses you list get
  in; everybody else is turned away, even with a valid Google account.
- **Three states.** Each item is *Sta finendo* (running low), *Finito* (out) or
  *Comprato* (bought).
  - Items that are out come first, then those running low.
  - Bought items stay on the page for a week, so putting one back on the list is a
    single tap.
  - Adding something that is already on the list moves it to the new state instead of
    making a second copy.
- **Added by.** Every item says who added it and when. Putting a bought item back on
  the list makes whoever did it the new "added by".
- **Purchase log.** Every time something is marked bought, Hermes records what, who and
  when. The **Storico** page shows it, day by day, and the planned run-out predictions
  will use it too.
- **Shopping view.** **Vista spesa** shows only what has to be bought, with big rows to
  tick off in the cart as you go. **Fine spesa** marks the ticked items as bought.
- **Big buttons, no fuss.** Made for reading on a phone. Everything but the shopping
  view also works with JavaScript turned off.

More is planned; see [Roadmap](#roadmap).

## Contents

1. [Install](#install)
2. [Quick start](#quick-start)
3. [Connect it to Google](#connect-it-to-google)
4. [Using the list](#using-the-list)
5. [Put it on the phone](#put-it-on-the-phone)
6. [Run it on a server](#run-it-on-a-server)
7. [Settings](#settings)
8. [Where things are kept](#where-things-are-kept)
9. [If something fails](#if-something-fails)
10. [Roadmap](#roadmap)
11. [Development](#development)

## Install

### Download a release

The [releases page](https://github.com/paakaer/hermes/releases) has ready-made
programs for Linux. Pick the file for your machine:

| Machine | File |
|---|---|
| ARM, 64-bit (many cloud servers, Raspberry Pi 4 and newer) | `hermes-linux-arm64.tar.gz` |
| Intel or AMD, 64-bit | `hermes-linux-x86_64.tar.gz` |

They need nothing else installed: no Go, no C libraries, no database server. They run
on any 64-bit Linux. There are no downloads for macOS or Windows; there,
[build it yourself](#or-build-it-yourself).

To install the latest one on an ARM server:

```bash
curl -LO https://github.com/paakaer/hermes/releases/latest/download/hermes-linux-arm64.tar.gz
```

```bash
curl -LO https://github.com/paakaer/hermes/releases/latest/download/hermes-linux-arm64.tar.gz.sha256
```

Check the download, unpack it and put the program where the service file in
[Run it on a server](#run-it-on-a-server) expects it:

```bash
sha256sum -c hermes-linux-arm64.tar.gz.sha256
```

```bash
tar -xzf hermes-linux-arm64.tar.gz
```

```bash
sudo install hermes /usr/local/bin/
```

```bash
hermes --version
```

If the repository is private, `curl` gets "Not Found" because the download has to be
signed in to GitHub. Use the [GitHub command line](https://cli.github.com) instead:
sign in once with `gh auth login`, then
`gh release download --repo paakaer/hermes --pattern 'hermes-linux-arm64.tar.gz*'`
fetches both files.

You can also pick the file by hand on the releases page and copy it to the server with
`scp`.

### Or build it yourself

You need [Go](https://go.dev/dl/) 1.26 or newer. No C compiler is needed, because the
database driver is written in Go. Building is tested on Linux only.

```bash
git clone https://github.com/paakaer/hermes.git
```

```bash
cd hermes && go install ./cmd/hermes
```

This puts `hermes` in `~/go/bin`. The page templates, styles, icons and database
migrations are inside the program, so that one file is all there is to copy to a
server.

Inside a checkout you can also run it without installing: `go run ./cmd/hermes` does
the same as `hermes`.

To build for a server of another kind from your own computer, for example an ARM
server from an Intel laptop, name the target. This works on any system, with no extra
tools:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o hermes ./cmd/hermes
```

(`GOARCH=amd64` is the Intel and AMD one.)

### Update

Download the newest release the same way as above, then replace the program and restart
Hermes:

```bash
curl -LO https://github.com/paakaer/hermes/releases/latest/download/hermes-linux-arm64.tar.gz
```

```bash
curl -LO https://github.com/paakaer/hermes/releases/latest/download/hermes-linux-arm64.tar.gz.sha256
```

```bash
sha256sum -c hermes-linux-arm64.tar.gz.sha256 && tar -xzf hermes-linux-arm64.tar.gz && sudo install hermes /usr/local/bin/
```

```bash
sudo systemctl restart hermes
```

If you built Hermes yourself, run `cd hermes && git pull && go install ./cmd/hermes`
instead of the download.

Database changes are applied by Hermes itself when it starts and only ever go forward,
so copy `hermes.db` somewhere safe before updating; see
[Where things are kept](#where-things-are-kept). Your settings and data are kept apart
from the program, so an update leaves them alone.

`hermes --version` shows which version you have. The
[releases page](https://github.com/paakaer/hermes/releases) says what changed.

### Uninstall

1. Stop Hermes, and remove it from your server's services if you added it.
2. Remove the program: `sudo rm /usr/local/bin/hermes` for a downloaded release, or
   `rm ~/go/bin/hermes` if you built it.
3. Remove the database files, which hold the list and the purchase log. Copy
   `hermes.db` first if you want to keep it.
4. Optionally, delete the OAuth client in the
   [Google Cloud console](https://console.cloud.google.com/apis/credentials).

## Quick start

This runs Hermes on your own computer, without Google, using the test sign-in.

```bash
cp .env.example .env
```

Open `.env` and fill in two things:

- `HERMES_SESSION_SECRET`: a long random text, at least 32 characters. Make one with
  `openssl rand -base64 33`.
- `HERMES_ALLOWED_EMAILS`: the family's email addresses, separated by commas.

Add `HERMES_DEV_LOGIN=1` on a line of its own. Then:

```bash
set -a; . ./.env; set +a
```

```bash
hermes
```

Open <http://localhost:8080>. The test sign-in asks for an email: type one from your
list, with no password. An address that is not on the list is refused.

The test sign-in is only for trying Hermes out. Anyone who can reach the program can
sign in as any listed email, so it refuses to start when `HERMES_BASE_URL` is an
`https` address. For real use, set up Google in the next section.

Hermes does not read `.env` by itself; the `set -a` line above hands its contents to
the program. A server does this its own way, see
[Run it on a server](#run-it-on-a-server).

## Connect it to Google

Everyone signs in with their Google account. Hermes asks Google for the email address
and basic profile, and keeps only the verified email address and the first name.

### 1. Create an OAuth client

In the [Google Cloud console](https://console.cloud.google.com/apis/credentials),
create a project if you have none, then:

- Set up the **OAuth consent screen** if the console asks. Choose **External**. While
  the app is in *Testing*, add the family's Google accounts as test users; Google
  turns away everyone else before Hermes is asked.
- Create an **OAuth client ID** of type **Web application**, with this
  **Authorized redirect URI**:

  `<your address>/auth/google/callback`

  For a run on your own computer that is `http://localhost:8080/auth/google/callback`.
  Google accepts `http` only for `localhost`; a real server needs `https`. Type the
  address exactly, because Google compares it letter by letter.

The console then shows the **Client ID** and the **Client secret**. The names of the
menus change now and then; what you need is those two values and the redirect URI.

### 2. Tell Hermes about the client

Put the two values in `.env`, together with the address the app is reached at:

```text
GOOGLE_CLIENT_ID=your-client-id
GOOGLE_CLIENT_SECRET=your-client-secret
HERMES_BASE_URL=http://localhost:8080
```

`HERMES_BASE_URL` has to be the same address as in the redirect URI, without the
`/auth/google/callback` end. Remove `HERMES_DEV_LOGIN` now if you set it.

### 3. Sign in

Start Hermes again, open the address and press **Accedi con Google**. Choose your
account. If it is on `HERMES_ALLOWED_EMAILS` you land on the list; if not, the page
says *Questo account non è nella lista della famiglia*.

A sign-in lasts 90 days. After that Google is asked again, which usually takes a tap.

The list of allowed emails is read when Hermes starts, so after changing it, restart
Hermes. Hermes checks the list on every request, so someone you remove is locked out
at once, without waiting for their sign-in to run out.

## Using the list

| You want to | Do this |
|---|---|
| Say something is running low | Type its name and press **Sta finendo**. |
| Say something is out | Type its name and press **Finito**. |
| Change running low to out, or back | Press **È finito** or **Sta finendo** on the item. |
| Say you bought it | Press **Comprato**. It moves to *Comprati di recente*. |
| Do the shopping | Press **Vista spesa**, tap each item as it goes in the cart, then press **Fine spesa**. The cart is kept on that phone only; what is in it is marked bought when you finish. It needs JavaScript. |
| See who bought what | Press **Storico**. Times are Italian time. |
| Use the other buttons of an item | Press the arrow next to **Comprato** to show **Sta finendo** or **È finito**, and **Elimina**. |
| Put a bought item back | Press **Sta finendo** or **Finito** under *Comprati di recente*. |
| Remove an item | Press **Elimina**. With JavaScript on, it asks first. |

Notes:

- **Names.** Extra spaces are removed and names are cut at 80 characters. Capital
  letters A to Z do not matter: *Latte* and *latte* are the same item. Accented
  capitals do count, so *Caffè* and *CAFFÈ* are two items.
- **Everyone sees the same list.** There is no live update: the page refreshes after
  your own actions, so reload it to see what others changed.
- **Purchases are kept.** Deleting an item does not delete the record of its
  purchases.

## Put it on the phone

Hermes has a web app manifest and icons, so a phone can put it on the home screen,
where it opens full-screen like an app.

- **iPhone (Safari):** Share, then *Add to Home Screen*.
- **Android (Chrome):** the menu, then *Add to Home screen* or *Install app*.

There is no offline mode: Hermes needs a connection. It has not been tried on real
phones yet.

## Run it on a server

Hermes is a single file that keeps running and serves the page. It needs no container,
no separate database server and no C libraries; it saves everything in one SQLite
file.

Google only accepts `https` addresses, so on a server Hermes sits behind something that
provides them. With [Caddy](https://caddyserver.com), which gets the certificate by
itself, this is the whole configuration:

```text
hermes.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

On Linux, `systemd` can keep Hermes running. This is the shape of the service file, in
`/etc/systemd/system/hermes.service`:

```ini
[Unit]
Description=Hermes
After=network.target

[Service]
User=hermes
WorkingDirectory=/var/lib/hermes
EnvironmentFile=/etc/hermes.env
ExecStart=/usr/local/bin/hermes
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Put the settings from [Settings](#settings) in `/etc/hermes.env`, one `NAME=value` per
line, readable only by the service. These steps have not been tried on a real server
yet, and where Hermes will be hosted is not decided.

Things to know:

- **https.** Set `HERMES_BASE_URL` to the `https` address. That also marks the
  sign-in cookie as secure.
- **No test sign-in.** Leave `HERMES_DEV_LOGIN` out. Hermes refuses to start with it
  on an `https` address.
- **Keep the Host.** Hermes refuses form posts that come from another site. When the
  browser does not say where a post came from, Hermes compares the page's address
  with the `Host` header, so the proxy must pass `Host` on unchanged, as Caddy does.
- **One copy.** Run one Hermes per database file.
- **Restart after changes.** Settings and the list of allowed emails are read at
  start.
- **Signing everyone out.** Changing `HERMES_SESSION_SECRET` ends every sign-in at
  once. Do it if a phone is lost.
- **Health check.** `/healthz` answers `ok` without signing in.
- **Plain logs.** Hermes writes its log to standard error, one line per event, which
  `journalctl -u hermes` shows. A refused sign-in is logged with the email that was
  turned away.

## Settings

Hermes has no commands to type and no settings file. Everything is set with
environment variables; [`.env.example`](.env.example) lists them with comments.

| Environment variable | What it does |
|---|---|
| `HERMES_SESSION_SECRET` | Required. Signs the sign-in cookie. At least 32 characters. Treat it like a password. |
| `HERMES_ALLOWED_EMAILS` | Who may sign in, separated by commas, semicolons or spaces. Capital letters do not matter. Empty means nobody. |
| `HERMES_BASE_URL` | The address people use to reach Hermes, without a trailing slash. Default `http://localhost:8080`. |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | The OAuth client from [Connect it to Google](#connect-it-to-google). Without them there is no Google button. |
| `HERMES_ADDR` | Where Hermes listens. Default `:8080`. Use `127.0.0.1:8080` behind a proxy on the same machine. |
| `HERMES_DB` | The database file. Default `data/hermes.db`, in the folder Hermes is started from. |
| `HERMES_DEV_LOGIN` | Set to `1` for the test sign-in. For trying it out only; see [Quick start](#quick-start). |

The pages Hermes serves:

| Address | What it is | Needs sign-in |
|---|---|---|
| `/` | The list. | Yes |
| `/login` | The sign-in page. | No |
| `/healthz` | Answers `ok`. | No |
| `/manifest.webmanifest` | What a phone reads to install the app. | No |

## Where things are kept

Hermes keeps its data in one SQLite file, set by `HERMES_DB`. The default is
`data/hermes.db` inside the folder Hermes is started from, which is not always the
folder you expect; on a server, give an absolute path.

| File | What it is | Who writes it |
|---|---|---|
| `hermes.db` | The list and the purchase log. | Hermes |
| `hermes.db-wal`, `hermes.db-shm` | Recent changes not yet folded into `hermes.db`. They come and go. | Hermes |

To back it up, stop Hermes and copy all of them; a copy of `hermes.db` alone can be
missing the latest changes. The settings, the Google secret and the session secret are
not in the database; keep your `.env` or `/etc/hermes.env` somewhere safe.

## If something fails

| Message | What to do |
|---|---|
| `HERMES_SESSION_SECRET must be at least 32 characters` | Set it; `openssl rand -base64 33` makes a good one. |
| `HERMES_DEV_LOGIN is for local testing only and cannot be used with an https HERMES_BASE_URL` | Remove `HERMES_DEV_LOGIN`. |
| The log says `HERMES_ALLOWED_EMAILS is empty: nobody can sign in` | List the family's emails in `HERMES_ALLOWED_EMAILS` and restart. |
| The log says `Google sign-in is off` and there is no Google button | Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, then restart. |
| *Questo account non è nella lista della famiglia* | The email is not on `HERMES_ALLOWED_EMAILS`, or was typed differently. Add it and restart. The log shows which email was refused. |
| *Accesso non riuscito. Riprova.* | Google's answer was refused. The log line `google sign-in failed` says why; the usual cause is a wrong client secret. |
| Google shows `Error 400: redirect_uri_mismatch` | The redirect URI in the Google console and `HERMES_BASE_URL` plus `/auth/google/callback` must be identical. |
| Google shows `Error 403: access_denied` | While the Google app is in *Testing*, add the account as a test user on the consent screen. |
| Everybody was signed out after an update | `HERMES_SESSION_SECRET` changed or is missing from the new setup. Sign in again. |
| `open database: ...` | The folder of `HERMES_DB` does not exist or the user running Hermes cannot write to it. |

## Roadmap

Ideas, not promises:

- **A real home on the internet**: a fixed `https` address for Hermes, so Google
  sign-in works from every phone, and the app installed on everyone's phone.
- **Easier adding**: type or say something messy, such as "finito il latte, servono le
  pile", and have it become clean items on the list.
- **A message when something is low or out**, so nobody has to open the app to find
  out.
- **Recurring items**: Hermes learns what is bought regularly and says "probably low
  on coffee" before anyone notices.
- **"I'll get it"**, so two people do not buy the same thing.
- **Medicine refills**, which are recurring items that run out.
- **Receipts**: a photo of a receipt marks items bought and records the prices.
- **Prices and spending**: price history, monthly totals, then budgets.
- **WhatsApp**: add items and read the list by message, if people turn out not to open
  the app.
- **Beyond shopping**: bills and appointments, which are reminders for a date rather
  than things that run out.

## Development

| Folder | What it is |
|---|---|
| `cmd/hermes` | The `hermes` program: reads the settings and starts the server. |
| `VERSION` | The version number, one line. The Release workflow raises it; see [Making a release](#making-a-release). |
| `internal/store` | The SQLite database: items, the purchase log and the migrations. |
| `internal/auth` | The email allowlist, the signed sign-in cookie and Google sign-in. |
| `internal/web` | The pages, their templates, and the bundled files: htmx, styles and icons. |

```bash
go build ./...
```

```bash
go test ./...
```

```bash
go vet ./...
```

```bash
gofmt -l .
```

The last command lists files that need formatting and prints nothing when all is well.

`go test` needs neither network nor credentials: Google is replaced by a local fake.
GitHub runs the format check, `go vet`, the tests with the race detector and a build
without a C compiler on every pull request, except one that only changes
documentation. It does not run again on `master` after a merge.

Pages are rendered on the server from templates in `internal/web/templates`.
[htmx](https://htmx.org) makes the buttons update the list without reloading the
page; every button is also a plain form, so the page works without it. Database
changes are new numbered files in `internal/store/migrations`, applied in order when
Hermes starts.

The default branch is `master`. Changes arrive as pull requests from plainly named
branches, for example `item-history`.

### Making a release

Nothing. Releases make themselves, version number included.

When a pull request that changes the program is merged into `master`, the **Release**
workflow raises the number in the `VERSION` file, commits that to `master` as
"Release 0.1.1" (for example), builds the Linux programs for ARM and Intel, and publishes
them on the releases page under the version with a `v` in front, each with a `.sha256`
file.

How far the version goes up is set by a label on the pull request:

| Label | Example | When |
|---|---|---|
| `release: major` | 1.4.2 to 2.0.0 | Something breaks for people who already use Hermes. |
| `release: minor` | 1.4.2 to 1.5.0 | A new feature. |
| (no label) | 1.4.2 to 1.4.3 | A fix or a small change. |
| `release: none` | no release | A change that should wait for the next release. |

When several pull requests were merged since the last release, the biggest label wins.
Pull requests that only change the README, `.env.example`, the `Dockerfile` or the
workflows make no release. Raising `VERSION` by hand in a pull request also works: that
number is released as it is.

If a release fails part-way, open **Actions** on GitHub, choose **Release** and press
**Run workflow** on `master`. It makes the same check again. The rules are in
`.github/scripts/release-plan.sh`.

Both programs are built on one ordinary Linux machine, because the database driver is
pure Go and needs no C compiler. The workflow also runs on pull requests that change
itself, its scripts or `go.mod` / `go.sum`, so a build that breaks is found before a
release.

## Credits

The page is made lively with [htmx](https://htmx.org), which is bundled in
`internal/web/static`, so nothing is loaded from another site.
