# OneLeft

A private video game library for people who collect across consoles. Track a physical edition and a digital copy of the same game separately, find the last title in a console challenge and share just the games you choose.

[Open OneLeft](https://oneleft.kaicorplabs.com/) · [Collector guide (ES)](docs/GUIA.md) · [API (ES)](docs/API.md) · [Connect an assistant (ES)](docs/MCP.md) · [Game data and challenge criteria (ES)](docs/DATOS.md)

## Using OneLeft

- Sign in with KaiCorp Account. A new account starts with an empty inventory.
- Add games manually or import Steam app manifests (`.acf`) and owned-games JSON. The browser extracts game metadata from each file. Never upload passwords, authentication cookies or API keys.
- Search platforms by name, maker or abbreviation. Nintendo Switch and Switch 2 have separate inventories. Use a single game record for copies across systems.
- The date you add a copy is separate from the purchase date. Leave any unknown price, date or condition blank. Record a confirmed gift as €0. Add the region, language, barcode, media and packaging or digital access type when known.
- Pin a console challenge, find missing games and track completed milestones. The [2026.12-6 selection](docs/EXCLUSIVOS.md) covers 334 releases on ten platforms, including 269 on Nintendo Switch and 27 on Switch 2. A separate offline comparison of Wikidata and IGDB shows unconfirmed candidates. Counts represent the reviewed selection only.
- Correct copies in the inventory, undo eligible changes and export a full private TAR archive including original stored images. Use the preview to restore an empty library or select additions to your existing library. Keep the archive somewhere private.
- Open `/?page=directory` without signing in to search listed pages by name, alias or label. Visit `/?show=@alias` directly or open a published collection from My profile. Public collections can display verified IGDB covers. Uploaded photos remain private.
- Create a snapshot for a specific account, anyone with the link, or the public directory. Review the selection first. Update a snapshot after reviewing the differences to keep the same URL and audience. Revoking a snapshot stops future access through OneLeft. Copies already saved by recipients remain outside your control.
- Keep [edition wishes](https://oneleft.kaicorplabs.com/?page=gifts) separate from copies. Wish for a Switch cartridge even if you own a Steam licence. Mark favourites privately, choose whether to show a star, and compare optional budget ranges and complete observed costs in the same currency.
- Build a searchable public profile or an expiring family link. Guests can find games without signing in. An edition, a barcode, a Steam label and an offer each have their own sharing controls. Review the exact page before publishing. Private budgets, notes, purchase prices and photos stay out of the page. Only family links support anonymous gift reservations.
- Keep several listings per wish. Record a price, fees, shipping and availability. A report requests another review. A sold or withdrawn listing disappears from recommendations. OneLeft never fetches marketplace pages. Review external links and avoid including private information in titles, listing paths or edition fields.
- Share a public page or a single public wish as a QR code or a short URL. The optional LinkUp action sends the public OneLeft URL to `link.kaicorplabs.com` using your LinkUp API key for that request only. The key is not retained by OneLeft. You can also copy the URL and paste it into LinkUp yourself.
- Connect Dots or another compatible client with OAuth or a personal token. The [MCP guide](docs/MCP.md) includes Claude, Hermes and a local stdio adapter. Start with `capabilities`. Read access provides 16 tools. With proposals there are 25. Prepare public or family profiles, edition wishes, cover selections, lists, advanced edits, imports and recovery. Browser review is the default. Under Extra permissions, the owner can opt an individual writable connection into direct writes, including deletions and publication. Only enable this for trusted clients. Notes, amounts, copy details, listing data and external IGDB search each have a separate opt-in per connection. Saving observations directly in the private inbox requires a separate grant.

The web interface supports English, Spanish, French and German, light and dark themes, and phone and desktop layouts.

Connected assistants can call `platform_search` to resolve a platform, `library_search` with `set=discover` to find a game, and `check_copy` before proposing an addition. When working from photos, the assistant identifies the packaging. OneLeft receives the proposed metadata. Use a common `batch` label and a distinct `position` per box. Review selected matches together. Uncertain additions and explicit duplicate copies still need individual review. Check `capabilities.directWrites` before sending a change. See [duplicate handling and retries](docs/API.md#propuestas-y-reintentos).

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

Private archives are assembled from a single collection snapshot on the
database volume. Allow scratch space for the largest library and its JPEGs.
The server handles one export at a time. If another export is running or a
referenced photo is missing, the request returns HTTP 503 before download.
An unavailable scratch volume returns HTTP 507. The download declares the
complete TAR length and releases the database before streaming.

Check `/healthz` with the configured Host header and verify the full sign-in separately. Back up `/data/oneleft.db` with the SQLite backup API or while the service is stopped. Protect your backups and deployment secrets. The application key protects stored refresh credentials. Library contents and photos depend on host and backup confidentiality. Never log authorisation headers, cookies, query strings or request bodies at the proxy.

### Optional integrations

Leave these variables unset to keep all catalogue browsing, personal covers and Steam file imports local to your installation. Provider requests run on the server after an explicit action. Never put provider credentials in the browser or send them to an assistant.

- `ONELEFT_STEAM_WEB_KEY` enables a one-off preview of a visible library using a SteamID64 and [GetOwnedGames](https://partner.steamgames.com/doc/webapi/iplayerservice?language=english). OneLeft sends the supplied Steam ID to Valve. Review the [API authentication guide](https://partner.steamgames.com/doc/webapi_overview/auth). Imports do not remove games missing from the response.
- `ONELEFT_IGDB_CLIENT_ID` and `ONELEFT_IGDB_CLIENT_SECRET` enable an optional cover picker. Review the [provider documentation and terms](https://api-docs.igdb.com/) and confirm permission for your use of the artwork before enabling this feature. The picker sends a search title or a public IGDB game slug to IGDB and requests artwork by image ID. You can enter an alternate title or paste an IGDB game link without renaming your entry. No cover is applied until you choose and save it.

#### IGDB setup

Register a confidential application in the [Twitch developer console](https://dev.twitch.tv/console/apps) with two-factor authentication enabled. Follow the [IGDB setup guide](https://api-docs.igdb.com/) for a server application with `http://localhost` as the registered redirect. Under **Manage**, generate an initial secret. Store both values in your service's private environment, never in the web bundle, a chat or source control. Use a dedicated app. Generating a replacement secret can break existing integrations.

OneLeft requests app access tokens on the server. Only explicit searches and the operator check below send game titles or slugs to IGDB. Rechecking a temporary result for another entry uses its release data locally. An optional development configuration requires `ONELEFT_LOCAL_IGDB=1` as well as both variables when using `-config`. Review the [IGDB terms](https://api-docs.igdb.com/) for your use case before enabling it, particularly for commercial use. Private images never become part of a published profile. The bundled comparison runs without credentials. Operators can run `/oneleft check-igdb` inside the configured container. It checks Twitch access, one fixed title (Super Mario Odyssey) and the JPEG response. It never opens the collection or stores artwork. The normal health check stays independent of IGDB.

Older snapshots lack artwork provenance. With the owner's permission, run `/oneleft -verify-public-art @alias` for one active, listed profile. This checks already published titles against IGDB and reports counts. It never sends private images or hashes. Review the match count before repeating with `-apply-art`. Only exact matches after JPEG conversion receive a provider image. A concurrent library or publication change cancels the write. The profile URL, selection, audience and library remain intact. Unresolved covers require choosing a verified result and refreshing the profile.

Run `npm run test:public` with Playwright Chromium installed to test signed-out browsing, artwork fallback and the owner's shortcuts against fixtures. After building, use `node tests/public.mjs webkit` or `node tests/public.mjs firefox` for the other engines.

### Upgrading from 2.1.1

Keep the current key and volume and make a consistent SQLite backup. The new connection grant table starts empty. Only the signed-in owner can enable direct writes. Recheck trusted clients after a rollback, since 2.1.1 ignores these grants. Existing wish snapshots can be refreshed after review or checked with `-verify-public-art`. This links only existing verified IGDB art to matching published wishes. It never submits wish titles to IGDB.

### Upgrading from 2.1.0

Keep the same volume, key and account configuration. Take a consistent SQLite backup before the change. Start 2.1.1 with the current database to add provider artwork storage. Published pages retain their existing selection. Review older covers separately using the procedure above. For rollback, stop the new writer and run 2.1.0 with the same volume. The older build omits public covers and the additional challenge entries. Avoid edits until 2.1.1 is restored.

### Upgrading from 2.0.0

Keep the volume and `ONELEFT_KEY`. Make a consistent private database backup, stop the old writer and start 2.1.0. New tables and a view live alongside the v2.0 documents. Reload all tabs, refresh the connector tool list and review permissions. Additional grants are off by default. Each existing profile retains its audience and URL.

For rollback stop 2.1.0 and use 2.0.0 with the same volume and key. The old version cannot display new tasks or grants. Avoid edits until 2.1.0 is restored, particularly publication of profiles with the new filters. Do not replace the current volume with a stale backup.

### Upgrading from 1.0.0

Keep the existing volume and `ONELEFT_KEY`, take a consistent backup and stop the old writer before starting 2.0.0. The migration adds tables to the same database. Starting the app preserves the existing collection documents, details, links and grants. The new selection is reconciled by source ID at read time. A larger goal changes current progress while earlier completions remain in the milestone history.

Reload open tabs and refresh the tool list in connected MCP clients. A token does not acquire permission to publish or save listings directly on upgrade. A private archive with edition wishes or offers uses `oneleft/2`. 2.0 also imports `oneleft/1`. Archives exclude live pages, pending requests, reservation secrets and credentials.

For an image rollback, stop 2.0.0 and run **1.0.0** against the same volume. New profiles, gift reservations, listings and challenge entries will not be available in the old UI. Minimise edits and return to 2.0.0 to resume these features. Restoring a pre-upgrade database would discard more recent writes.

### Upgrading from 0.2.0

Take a consistent private database backup, retain the existing volume and key, and run exactly one writer. Reload any open tabs after upgrading. The previous collection document stays readable and 1.0 adds tables for supplementary fields, review drafts, undo and temporary imports. Starting the server does not rewrite existing collections. If you need to revert the image, use 0.2.0 on the same volume. New fields and actions are unavailable there and an unknown condition may appear as “good”. Avoid editing copies during a rollback. Return to 1.0 to recover the full view.

## Licensing

OneLeft code is released under the [MIT licence](LICENSE). Third-party code, fonts and icons retain their own terms in [licenses](licenses/) and [public/kc](public/kc/). The bundled search index contains CC0 structured [Wikidata facts](internal/catalog/release.json), sourced from [FocalNull](https://github.com/focalnull/focalnull-data/tree/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details). Game names and platform marks belong to their respective owners.
