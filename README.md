# OneLeft

A private video game library for people who collect across consoles. Track a physical edition and a digital copy of the same game separately, find the last title in a console challenge and share just the games you choose.

[Open OneLeft](https://oneleft.kaicorplabs.com/) · [API and MCP guide (ES)](docs/API.md) · [Game data and challenge criteria (ES)](docs/DATOS.md)

## Using OneLeft

- Sign in with KaiCorp Account. A new account starts with an empty inventory.
- Add games manually or import Steam app manifests (`.acf`) and owned-games JSON. The browser extracts game metadata from each file. Never upload passwords, authentication cookies or API keys.
- Search platforms by name, maker or abbreviation. Nintendo Switch and Switch 2 have separate inventories. Use a single game record for copies across systems.
- Track editions, platforms, progress and physical condition. Console challenges reflect a curated, versioned selection. Coverage is incomplete.
- Create a snapshot for a specific account, anyone with the link, or the public directory. Review the selection first. Revoking a snapshot stops future access through OneLeft. Copies already saved by recipients remain outside your control.
- Enable a personal token or authorise a compatible client with OAuth. The MCP endpoint is `/mcp`. Start with read access. Write access permits **proposals** that still require your approval in the browser. The built-in client can test this independently of any external assistant.

The web interface supports English, Spanish, French and German, light and dark themes, and phone and desktop layouts.

Connected assistants can call `platform_search` to resolve a platform, `library_search` with `set=discover` to find a game, and `check_copy` before proposing an addition. When working from photos, the assistant identifies the packaging. OneLeft receives the proposed metadata. Independent proposals can be reviewed in any order, and the owner confirms each one. See [duplicate handling and retries](docs/API.md#propuestas-y-reintentos).

## Build and test

Use Go 1.27.5 and Node.js 26. The search index is bundled, so searching does not depend on an external metadata service.

```sh
npm ci
npm test
npm run build
go test -race ./...
python3 -m unittest discover -s scripts/tests
docker build --build-arg VERSION="$(cat VERSION)" -t oneleft .
```

Use `npm run test:reviews` to exercise the approval screen with a locally installed Playwright Chromium browser. You can also specify `npm run test:reviews -- webkit` or `npm run test:reviews -- firefox` with the matching browser installed. The test intercepts every request and uses fictional proposals.

## Hosting

The image uses an unprivileged process on port 3477. Run **one instance** behind an HTTPS reverse proxy that preserves the public Host header. Bind the published port to loopback. Mount a persistent volume at `/data` writable by UID 10001. Do not expose that directory as web content.

OneLeft expects a KaiCorp Account compatible identity provider. Register a confidential client with `client_secret_post`, authorisation code and refresh grants, and the exact redirect `https://your-library.example/auth/callback`. Discovery, JWKS, userinfo and token endpoints must be under the issuer. The signed access token must have the same subject as the ID token, audience `authenticated`, the client ID in `client_id` and the required group in `groups`. The server requests OpenID with PKCE S256.

Set these values through a private environment file outside the repository, readable by the deployment account only.

| Variable | Value |
| --- | --- |
| `ONELEFT_ORIGIN` | Public HTTPS origin without a trailing slash |
| `ONELEFT_ACCOUNT` | HTTPS origin for the account portal |
| `ONELEFT_ISSUER` | HTTPS issuer URL including its path |
| `ONELEFT_GROUP` | Required membership, e.g. `oneleft` |
| `ONELEFT_CLIENT_ID` and `ONELEFT_CLIENT_SECRET` | Confidential client credentials |
| `ONELEFT_KEY` | A fresh 32-byte random secret in hex, kept stable across restarts |

```sh
docker run --name oneleft --read-only --cap-drop ALL --security-opt no-new-privileges \
  --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m --env-file /secure/oneleft.env \
  -p 127.0.0.1:3477:3477 -v oneleft-data:/data oneleft
```

Check `/healthz` with the configured Host header and verify the full sign-in separately. Back up `/data/oneleft.db` with the SQLite backup API or while the service is stopped. Protect your backups and deployment secrets. The application key protects stored refresh credentials. Library contents and photos depend on host and backup confidentiality. Never log authorisation headers, cookies, query strings or request bodies at the proxy.

## Licensing

OneLeft code is released under the [MIT licence](LICENSE). Third-party code, fonts and icons retain their own terms in [licenses](licenses/) and [public/kc](public/kc/). The bundled search index contains CC0 structured [Wikidata facts](internal/catalog/release.json), sourced from [FocalNull](https://github.com/focalnull/focalnull-data/tree/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details). Game names and platform marks belong to their respective owners.
