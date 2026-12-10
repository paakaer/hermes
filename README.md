# Hermes

La lista di casa. A small web app for the family to say what is running low,
what is out, and what has been bought, installable on the phone's home screen.

One Go binary serves everything: server-rendered pages (`html/template` +
[htmx](https://htmx.org)), SQLite (pure Go, no cgo), and Google sign-in. It
idles at about 15 MB of memory.

## What it does (roadmap step 1)

- **Family-only sign-in.** Google sign-in, and only emails listed in
  `HERMES_ALLOWED_EMAILS` get in. The list is checked on every request, so
  removing someone locks them out at once.
- **Three states.** *Sta finendo* (running low), *Finito* (out), *Comprato*
  (bought). Out items are listed first. Bought items stay visible for a week so
  they can be put back on the list in one tap.
- **"Added by"** on every item. Putting a bought item back on the list credits
  whoever noticed it this time.
- **Purchase log.** Every "Comprato" writes a row to `purchases` (what, who,
  when). Nothing shows it yet; later steps (run-out predictions, history) use it.
- Works without JavaScript too: every button is a plain form post.

## Run it locally

```sh
cp .env.example .env   # fill in HERMES_SESSION_SECRET and HERMES_ALLOWED_EMAILS
set -a; . ./.env; set +a
go run ./cmd/hermes
```

Without Google credentials, set `HERMES_DEV_LOGIN=1` to get a test sign-in
form that takes any allowlisted email with no password. It is refused when
`HERMES_BASE_URL` is https.

## Google sign-in setup

1. In Google Cloud Console, create an OAuth client of type *Web application*.
2. Add `<HERMES_BASE_URL>/auth/google/callback` as an authorized redirect URI.
3. Put the client ID and secret in `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.

Google requires https for any redirect URI other than localhost, so the hosted
app needs a real domain.

## Tests

```sh
go test ./...
```

## Layout

```
cmd/hermes          main: config from env, starts the server
internal/store      SQLite: items, purchases, embedded migrations
internal/auth       allowlist, signed session cookie, Google OAuth (PKCE)
internal/web        handlers, templates, static files (htmx, CSS, icons)
```
