PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;
PRAGMA synchronous = FULL;

CREATE TABLE IF NOT EXISTS owners (
    owner TEXT PRIMARY KEY,
    version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
    collection BLOB NOT NULL,
    authorization BLOB NOT NULL,
    checked INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
    digest TEXT PRIMARY KEY,
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS logins (
    state TEXT PRIMARY KEY,
    browser TEXT NOT NULL,
    verifier TEXT NOT NULL,
    nonce TEXT NOT NULL,
    target TEXT NOT NULL,
    expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS photos (
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    id TEXT NOT NULL, jpeg BLOB NOT NULL,
    PRIMARY KEY (owner,id)
);
CREATE TABLE IF NOT EXISTS shares (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    audience TEXT NOT NULL CHECK(audience IN ('public','link','invite')),
    invite TEXT NOT NULL, scope TEXT NOT NULL, label TEXT NOT NULL,
    snapshot BLOB NOT NULL, created INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS shares_owner ON shares(owner);
CREATE TABLE IF NOT EXISTS imports (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    version INTEGER NOT NULL, items BLOB NOT NULL, expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS clients (
    id TEXT PRIMARY KEY, label TEXT NOT NULL, redirect TEXT NOT NULL,
    expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS consent (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    client TEXT NOT NULL, redirect TEXT NOT NULL, scope TEXT NOT NULL, resource TEXT NOT NULL,
    state TEXT NOT NULL, challenge TEXT NOT NULL, expires INTEGER NOT NULL,
    code TEXT UNIQUE, session TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS connections (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    label TEXT NOT NULL, kind TEXT NOT NULL, client TEXT NOT NULL, scope TEXT NOT NULL,
    digest TEXT UNIQUE NOT NULL, refresh TEXT UNIQUE, created INTEGER NOT NULL,
    used INTEGER NOT NULL DEFAULT 0, expires INTEGER NOT NULL, deadline INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS connections_owner ON connections(owner);
CREATE TABLE IF NOT EXISTS proposals (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    version INTEGER NOT NULL, action BLOB NOT NULL, expires INTEGER NOT NULL,
    stamp INTEGER NOT NULL, status TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS proposals_owner ON proposals(owner);
CREATE TABLE IF NOT EXISTS activity (
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE, label TEXT NOT NULL,
    event TEXT NOT NULL, stamp INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS activity_owner ON activity(owner,stamp);
CREATE TABLE IF NOT EXISTS proposal_receipts (
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    key TEXT NOT NULL, fingerprint TEXT NOT NULL,
    proposal TEXT NOT NULL REFERENCES proposals(id) ON DELETE CASCADE,
    PRIMARY KEY(connection,key)
);
CREATE INDEX IF NOT EXISTS receipts_proposal ON proposal_receipts(proposal);
-- Optional data, isolated from the v2 document so downgrades can still write it.
CREATE TABLE IF NOT EXISTS collection_extension (
    owner TEXT PRIMARY KEY REFERENCES owners(owner) ON DELETE CASCADE, details BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS shelf_drafts (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE, payload BLOB NOT NULL,
    expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS drafts_owner ON shelf_drafts(owner);
CREATE TABLE IF NOT EXISTS shelf_history (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    kind TEXT NOT NULL, payload BLOB NOT NULL, stamp INTEGER NOT NULL, expires INTEGER NOT NULL,
    titles INTEGER NOT NULL DEFAULT 0, decisions INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS history_owner ON shelf_history(owner,stamp);
CREATE TABLE IF NOT EXISTS restore_plans (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL UNIQUE REFERENCES owners(owner) ON DELETE CASCADE,
    version INTEGER NOT NULL, collection BLOB NOT NULL, expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS restore_files (
    plan TEXT NOT NULL REFERENCES restore_plans(id) ON DELETE CASCADE,
    id TEXT NOT NULL, jpeg BLOB, PRIMARY KEY(plan,id)
);
-- Additive extension. Keep v1 collection and privilege formats intact.
CREATE TABLE IF NOT EXISTS gift_shelves (
    owner TEXT PRIMARY KEY REFERENCES owners(owner) ON DELETE CASCADE,
    revision INTEGER NOT NULL, shelf BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS showcases (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    audience TEXT NOT NULL CHECK(audience IN ('public','family')),
    alias TEXT UNIQUE, config BLOB NOT NULL, snapshot BLOB NOT NULL,
    revision TEXT NOT NULL, stamp INTEGER NOT NULL, expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS showcases_owner ON showcases(owner);
-- Do not reassign a retired alias. Old QR codes and shortened URLs must
-- never take the visitor to a different person's profile.
CREATE TABLE IF NOT EXISTS showcase_names (
    digest TEXT PRIMARY KEY
);
-- Single-use publication confirmations. Store no private snapshot or plan.
CREATE TABLE IF NOT EXISTS showcase_previews (
    digest TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    request TEXT NOT NULL, expected TEXT NOT NULL, issued TEXT NOT NULL DEFAULT '',
    expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS preview_expiry ON showcase_previews(expires);
CREATE TABLE IF NOT EXISTS gift_holds (
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE, wish TEXT NOT NULL,
    board TEXT NOT NULL REFERENCES showcases(id) ON DELETE CASCADE,
    digest TEXT NOT NULL, browser TEXT NOT NULL, purchased INTEGER NOT NULL,
    expires INTEGER NOT NULL, PRIMARY KEY(owner,wish)
);
CREATE INDEX IF NOT EXISTS holds_board ON gift_holds(board);
CREATE TABLE IF NOT EXISTS gift_reports (
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    offer TEXT NOT NULL, stamp INTEGER NOT NULL, PRIMARY KEY(owner,offer)
);
CREATE TABLE IF NOT EXISTS finding_grants (
    connection TEXT PRIMARY KEY REFERENCES connections(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS gift_receipts (
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    key TEXT NOT NULL, fingerprint TEXT NOT NULL, response BLOB NOT NULL,
    expires INTEGER NOT NULL, PRIMARY KEY(connection,key)
);
CREATE TABLE IF NOT EXISTS restore_gifts (
    plan TEXT PRIMARY KEY REFERENCES restore_plans(id) ON DELETE CASCADE, shelf BLOB NOT NULL
);
-- 2.1 is additive. Existing tokens keep their original scopes and no extras.
CREATE TABLE IF NOT EXISTS assistant_access (
    connection TEXT PRIMARY KEY REFERENCES connections(id) ON DELETE CASCADE,
    notes INTEGER NOT NULL, money INTEGER NOT NULL, listings INTEGER NOT NULL,
    copies INTEGER NOT NULL, igdb INTEGER NOT NULL
);
-- Independent opt-in per connection. Older releases ignore this table.
CREATE TABLE IF NOT EXISTS assistant_direct (
    connection TEXT PRIMARY KEY REFERENCES connections(id) ON DELETE CASCADE
);
-- Pending input is removed on decision or expiry. Keep only a retry receipt.
CREATE TABLE IF NOT EXISTS assistant_tasks (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    key TEXT NOT NULL, fingerprint TEXT NOT NULL, kind TEXT NOT NULL,
    payload BLOB, expires INTEGER NOT NULL, status TEXT NOT NULL,
    result BLOB, UNIQUE(connection, key)
);
CREATE INDEX IF NOT EXISTS assistant_pending ON assistant_tasks(owner,status,expires);
CREATE TABLE IF NOT EXISTS assistant_images (
    id TEXT PRIMARY KEY, connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    game INTEGER NOT NULL, details BLOB NOT NULL, expires INTEGER NOT NULL,
    jpeg BLOB, task TEXT REFERENCES assistant_tasks(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS assistant_pictures ON assistant_images(connection,expires);
-- v2.0 clients require known translation keys. Keep new operations
-- separate so reopening the database with the previous release stays safe.
CREATE TABLE IF NOT EXISTS assistant_activity (
    owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE, label TEXT NOT NULL,
    event TEXT NOT NULL, stamp INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS assistant_activity_owner ON assistant_activity(owner,stamp);
CREATE TABLE IF NOT EXISTS assistant_history (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    kind TEXT NOT NULL, payload BLOB NOT NULL, stamp INTEGER NOT NULL, expires INTEGER NOT NULL,
    titles INTEGER NOT NULL DEFAULT 0, decisions INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS assistant_history_owner ON assistant_history(owner,stamp);
CREATE VIEW IF NOT EXISTS review_history AS
    SELECT rowid AS seq, id, owner, kind, payload, stamp, expires, titles, decisions FROM shelf_history
    UNION ALL
    SELECT rowid, id, owner, kind, payload, stamp, expires, titles, decisions FROM assistant_history;
CREATE TABLE IF NOT EXISTS cover_history (
    history TEXT NOT NULL REFERENCES assistant_history(id) ON DELETE CASCADE,
    photo TEXT NOT NULL, jpeg BLOB NOT NULL, PRIMARY KEY(history,photo)
);
CREATE TABLE IF NOT EXISTS assistant_files (
    id TEXT PRIMARY KEY, owner TEXT NOT NULL REFERENCES owners(owner) ON DELETE CASCADE,
    connection TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    kind TEXT NOT NULL, source TEXT NOT NULL, expires INTEGER NOT NULL,
    UNIQUE(connection,kind,source)
);
PRAGMA user_version = 2;
-- Only re-encoded provider JPEGs may enter this table. An upload or an
-- archive restore has no means to supply a provider association.
CREATE TABLE IF NOT EXISTS igdb_art (
  owner TEXT NOT NULL, photo TEXT NOT NULL, image TEXT NOT NULL,
  token TEXT NOT NULL UNIQUE, jpeg BLOB NOT NULL,
  PRIMARY KEY(owner,photo),
  FOREIGN KEY(owner) REFERENCES owners(owner) ON DELETE CASCADE
);
