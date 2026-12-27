# Changes in OneLeft

## 2.1.6 · 2026-12-27

- Use the shared application menu, keyboard shortcuts and display preferences while keeping the library controls and shared profile URLs separate.

## 2.1.5 · 2026-12-23

- Finish the entire private archive before starting the download. Editing a cover during transfer keeps the original collection and photo together.
- Return HTTP 503 when another export is running or a photo is unavailable. Report storage errors before starting the download.

## 2.1.4 · 2026-12-21

- Add Games to the app switcher in all four languages.

## 2.1.3 · 2026-12-21

- Add OneLeft to the app switcher in all four languages.

## 2.1.2 · 2026-12-21

- Link wishes and offers to the same game cover. Only verified IGDB artwork is eligible for public wishes. Show unpublished wishes and offer a shortcut to review each profile.
- Add optional direct writes per external write connection. Keep manual review by default, validate each change, preserve retry receipts and log delegated writes. Private data permissions remain independent.

## 2.1.1 · 2026-12-21

- Open the public directory without signing in. Link owners to their live collections separately from the picks preview. Count titles, copies and visible covers independently. Serve verified IGDB artwork on public pages while keeping personal uploads private. Add an opt-in check for legacy covers.

- Review 219 Switch and Switch 2 matches, add 166 releases with sources and preserve earlier milestones. Distinguish physical media from download codes and accessories, and Picross S from Picross S+.

- Look up IGDB covers by alternate title or game slug without renaming a game. Recheck an existing candidate for another destination on the same MCP connection. The owner sees the destination and any mismatches before approval.

## 2.1.0 · 2026-12-21

- Added 14 MCP and REST tools for connection capabilities, public and family profiles, cover matching, inventory editing, lists, gifts, imports, statistics, history and recovery. Existing connections retain their scopes and additional permissions default to off.
- Added owner previews, per-connection file assignments and receipts for retried requests. Protected publication against conflicting tabs. LinkUp accepts only public profile destinations and requires an owner decision.
- Added opt-in IGDB search with release checks, private previews and reversible batches. Private artwork stays out of published profiles.
- Extended the reviewed collection to 168 releases with 105 for Switch and 25 for Switch 2. Preserved previous goals and linked pre-existing records. Added a [separate review queue](docs/EXCLUSIVOS.md) across 95 systems, with 93 IGDB mappings.
- Added English, Spanish, French and German workflows for phones and desktop, plus upgrade and rollback guidance.

## 2.0.0

- Publish a reviewed, searchable profile or a time-limited family page alongside existing snapshots. Guests can look up editions by name, platform, format or an explicitly shared barcode. Share a public profile or one wish by QR code or through an optional LinkUp integration.
- Keep edition wishes independent of copies and record private priorities and price limits. Visitors see only the preferences, highlights and optional price bands you choose.
- Review marketplace findings, compare complete costs, keep a price history, and handle reports and unavailable listings. Coordinate gifts with anonymous, expiring reservations on family pages.
- Connect assistants over Streamable HTTP or the optional stdio adapter. Add `gift_ideas`, `propose_gifts` and `save_findings` to MCP and REST. Authorise direct private findings separately for each connection. Support Claude's registered callback and loopback OAuth clients with PKCE.
- Add 41 reviewed Switch titles including 12 Pokémon releases. Keep existing records and milestones, with edition sources and a repeatable [audit](docs/DATOS.md#mantenimiento).
- Extend private archives with wishes and offers. Review [upgrade and rollback notes](README.md#upgrading-from-100) before changing the image.

## 1.0.0

- Separate purchase and entry dates. Keep missing price and condition unknown. Preserve old records and offer an optional review with undo.
- Select and approve clear matches from several photos in one step. Correct platform, format or edition before deciding. Resume review drafts for 24 hours with fresh confirmation. Keep uncertain matches, duplicates and sensitive actions separate.
- Find regional titles by alias and year, pin your preferred challenge and work with searchable console and edition filters on mobile. Choose private covers individually or match files by name.
- Record collector details, correct copies individually or in bulk, and combine or split records. Review recent corrections and undo only what is still unchanged.
- Expand the verified selection from 41 to 70 exclusives across ten consoles. Track physical availability, sources, past completions and current progress separately.
- Export and restore games, editions, photos, lists, private notes and ratings. Compare shared snapshots and publish to the same audience and URL after review.
- Keep Steam ACF and JSON imports. Steam Web API and IGDB cover lookup are optional, disabled by default.
- The supported rollback target is 0.2.0. Read [the upgrade notes](README.md#upgrading-from-020) before changing the image.

## 0.2.0

- Search 95 platforms by name, manufacturer or abbreviation. Nintendo Switch 2 has a separate collection and its own selection of challenges.
- Keep editions and formats on the same title and confirm possible duplicate copies. MCP clients can use `platform_search` and `check_copy` before proposing a change.
- Review independent proposals in any order. The browser checks the recorded decision if it loses a response and keeps other cards available if one cannot load.
- If you had OneLeft open before updating, reload the page to review new platforms or confirm a duplicate. These proposals stay pending until reviewed or expired.
- The supported rollback target after adding a new platform is 0.1.1. Keep the live database when reverting.

## 0.1.1

- Read existing copies, display platform names and retain earned badges when recovering from a later catalogue version.
- Keep the current eight platforms available for new libraries. Defer proposals that require a newer review screen.

## 0.1.0

- First public release with private libraries, Steam file imports, physical and digital copies, console challenges, shared profiles and MCP access with owner approval.
