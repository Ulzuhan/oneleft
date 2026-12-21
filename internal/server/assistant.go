package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
)

// Direct execution is an owner-only opt-in, independent of private read grants.
type assistAccess struct {
	Notes    bool `json:"notes"`
	Money    bool `json:"money"`
	Listings bool `json:"listings"`
	Copies   bool `json:"copies"`
	IGDB     bool `json:"igdb"`
	Direct   bool `json:"direct"`
}

const accessFields = `coalesce(a.notes,0),coalesce(a.money,0),coalesce(a.listings,0),coalesce(a.copies,0),coalesce(a.igdb,0),EXISTS(SELECT 1 FROM assistant_direct WHERE connection=c.id)`

func access(ctx context.Context, db rower, c grant) (assistAccess, error) {
	var a assistAccess
	q := `SELECT ` + accessFields + ` FROM connections c LEFT JOIN assistant_access a ON c.id=a.connection WHERE c.owner=? AND c.id=? AND c.scope=? AND c.digest=? AND c.deadline>? AND c.expires>?`
	e := db.QueryRowContext(ctx, q, c.owner, c.id, c.scope, c.digest, now(), now()).Scan(&a.Notes, &a.Money, &a.Listings, &a.Copies, &a.IGDB, &a.Direct)
	return a, e
}

func (s *Server) assistRoutes() {
	s.private("POST /api/v1/connections/{id}/access", s.setAccess)
	s.private("GET /api/v1/tasks/{id}", s.inspectTask)
	s.private("GET /api/v1/tasks/{id}/status", s.decisionStatus)
	s.private("POST /api/v1/tasks/{id}", s.decideTask)
	s.private("POST /api/v1/tasks/{id}/upload", s.uploadCandidate)
	s.private("GET /api/v1/tasks/{id}/image/{game}", s.reviewImage)
	s.private("POST /api/v1/connections/{id}/files", s.attachFile)
	s.private("DELETE /api/v1/connections/{id}/files/{ref}", s.detachFile)
	s.private("POST /api/v1/catalogue/review", s.catalogReview)
}

func (s *Server) setAccess(w http.ResponseWriter, r *http.Request, u user) error {
	var request struct {
		assistAccess
		Expected      assistAccess `json:"expected"`
		ConfirmDirect bool         `json:"confirmDirect"`
	}
	if parse(r, &request) != nil || request.IGDB && !s.igdbEnabled() {
		return invalid
	}
	a := request.assistAccess
	id := r.PathValue("id")
	e := s.transaction(r.Context(), func(tx *sql.Tx) error {
		var label, scope, client string
		var current assistAccess
		if e := tx.QueryRow(`SELECT c.label,c.scope,c.client,`+accessFields+` FROM connections c LEFT JOIN assistant_access a ON c.id=a.connection WHERE c.owner=? AND c.id=? AND c.deadline>?`, u.owner, id, now()).Scan(&label, &scope, &client, &current.Notes, &current.Money, &current.Listings, &current.Copies, &current.IGDB, &current.Direct); e != nil {
			return e
		}
		// Preserve newer permission decisions from a different tab. A lost reply
		// must not cancel new requests on an identical retry.
		if a == current {
			return nil
		}
		if request.Expected != current {
			return conflict
		}
		if a.Direct != current.Direct {
			event, stmt := "direct_off", "DELETE FROM assistant_direct WHERE connection=?"
			if a.Direct {
				if !request.ConfirmDirect || scope != writeScope || client == browserClient {
					return errForbidden
				}
				event, stmt = "direct_on", "INSERT INTO assistant_direct(connection) VALUES(?)"
			}
			if _, e := tx.Exec(stmt, id); e != nil {
				return e
			}
			if e := logEvent(tx, u.owner, label, event); e != nil {
				return e
			}
			// Changing mode alone never decides or discards earlier proposals.
			current.Direct = a.Direct
			if current == a {
				return nil
			}
		}
		if _, e := tx.Exec(`INSERT INTO assistant_access VALUES(?,?,?,?,?,?) ON CONFLICT(connection) DO UPDATE SET notes=excluded.notes,money=excluded.money,listings=excluded.listings,copies=excluded.copies,igdb=excluded.igdb`, id, a.Notes, a.Money, a.Listings, a.Copies, a.IGDB); e != nil {
			return e
		}
		// A decision made against old permissions is never carried over.
		for _, q := range []string{`UPDATE assistant_tasks SET status='cancelled',payload=NULL WHERE status='pending' AND connection=?`, `DELETE FROM assistant_images WHERE connection=?`, `DELETE FROM assistant_files WHERE connection=?`} {
			if _, e := tx.Exec(q, id); e != nil {
				return e
			}
		}
		return logEvent(tx, u.owner, label, "assist_access")
	})
	if e != nil {
		return e
	}
	respond(w, 200, a)
	return nil
}

func (s *Server) assistQueue(ctx context.Context, owner string, out m) error {
	rows, e := s.db.QueryContext(ctx, `SELECT c.id,`+accessFields+` FROM connections c LEFT JOIN assistant_access a ON c.id=a.connection WHERE c.owner=? AND c.deadline>?`, owner, now())
	if e != nil {
		return e
	}
	all := map[string]assistAccess{}
	for rows.Next() {
		var id string
		var a assistAccess
		if e = rows.Scan(&id, &a.Notes, &a.Money, &a.Listings, &a.Copies, &a.IGDB, &a.Direct); e != nil {
			rows.Close()
			return e
		}
		all[id] = a
	}
	rows.Close()
	if rows.Err() != nil {
		return rows.Err()
	}
	rows, e = s.db.QueryContext(ctx, `SELECT t.id,c.label,c.id,t.kind,t.expires,t.payload FROM assistant_tasks t JOIN connections c ON c.id=t.connection WHERE t.owner=? AND c.owner=t.owner AND c.scope=? AND c.deadline>? AND t.expires>? AND t.status='pending' ORDER BY t.rowid DESC`, owner, writeScope, now(), now())
	if e != nil {
		return e
	}
	defer rows.Close()
	items := []m{}
	for rows.Next() {
		var id, label, client, kind string
		var until int64
		var input []byte
		if e = rows.Scan(&id, &label, &client, &kind, &until, &input); e != nil {
			return e
		}
		var op struct {
			Operation string `json:"operation"`
			Kind      string `json:"kind"`
		}
		if json.Unmarshal(input, &op) != nil {
			continue
		}
		if kind == "import" {
			op.Operation = op.Kind
		}
		if kind == "covers" {
			op.Operation = kind
		}
		items = append(items, m{"id": id, "name": label, "connection": client, "kind": kind, "operation": op.Operation, "expires": until})
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	files := []m{}
	rows, e = s.db.QueryContext(ctx, `SELECT f.id,c.id,c.label,f.kind,f.expires FROM assistant_files f JOIN connections c ON c.id=f.connection JOIN owners o ON o.owner=c.owner WHERE f.owner=? AND c.owner=f.owner AND c.deadline>? AND f.expires>? AND
    ((f.kind='steam' AND EXISTS(SELECT 1 FROM imports i WHERE i.owner=f.owner AND i.id=f.source AND i.version=o.version)) OR (f.kind='restore' AND EXISTS(SELECT 1 FROM restore_plans p WHERE p.owner=f.owner AND p.id=f.source AND p.version=o.version)))`, owner, now(), now())
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var id, client, label, kind string
		var until int64
		if e = rows.Scan(&id, &client, &label, &kind, &until); e != nil {
			return e
		}
		files = append(files, m{"id": id, "name": label, "connection": client, "kind": kind, "expires": until})
	}
	out["access"], out["tasks"], out["igdb"], out["files"] = all, items, s.igdbEnabled(), files
	return rows.Err()
}

func (s *Server) capabilities(ctx context.Context, c grant, _ struct{}) (m, error) {
	a, e := access(ctx, s.db, c)
	if e != nil {
		return nil, e
	}
	var direct bool
	if e = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM finding_grants WHERE connection=?)", c.id).Scan(&direct); e != nil {
		return nil, e
	}
	write := c.scope == writeScope
	root := s.cfg.Origin + "/?page="
	review := []string{"publication", "withdrawal", "changes", "LinkUp", "covers", "gifts", "import", "restore", "undo"}
	if write && a.Direct {
		review = []string{"LinkUp", "owner_upload", "unsure", "duplicate", "missing_requestId"}
	}
	return m{"scope": c.scope, "canPropose": write, "directWrites": write && a.Direct, "grants": a, "canSearchIGDB": s.igdbEnabled() && a.IGDB, "canSavePrivateFindings": direct && write,
		"requiresOwnerReview": review,
		"instructions":        "Use one requestId per intent. Repeat it only for an identical retry. With directWrites, supported writes take effect immediately. Only approved means committed. For pending requests show review_url and poll proposal_status. Publishing eligible wishes needs a separate profile update. Never request secrets or approve on the owner's behalf. The owner attaches files to this connection in OneLeft.",
		"ownerPages":          m{"access": root + "dots&connection=" + c.id, "connections": root + "dots", "backup": root + "ledger&panel=archive", "steam": root + "library&panel=steam", "account": root + "profile", "gifts": root + "gifts"}}, nil
}

func (s *Server) assistTools(t *tools) {
	register(t, "capabilities", "Start here. Check the current connection's grants, external search, owner-only flows and review requirements.", false, s.capabilities)
	register(t, "profiles", "List profiles by safe reference. titles counts distinct games, copies counts visible editions and artworkTitles counts titles displaying verified IGDB covers. Request a profileRef to inspect a page of its latest published selection. Family addresses, reservations and credentials are never returned.", false, s.profiles)
	register(t, "propose_profile", "Prepare a new public or family profile, edit or refresh a stable address, withdraw one page or ask the owner to shorten a published URL. Check profiles before any change. With directWrites, profile changes including publication and withdrawal apply immediately. LinkUp still needs the owner key.", true, s.proposeProfile)
	register(t, "exclusive_catalog", "Compare the local Wikidata index and IGDB by console. Returns a dated editorial queue. Candidates are not confirmed exclusives and never count toward achievements.", false, s.exclusiveCatalog)
	register(t, "cover_status", "Find games without artwork, copy photo references and reversible changes. With includeExisting, hasCover is private and verifiedIGDB indicates eligibility for public profiles. Check profiles for actual publication. No private photo or file URLs.", false, s.coverStatus)
	register(t, "cover_search", "Search IGDB covers for a destination gameId with owner opt-in. Use query for an alternate title, igdbSlug for an exact listing, or fromCandidate to recheck a result from another game. Only the search title or slug goes to IGDB. Keep the saved name. Resolve mismatches with the user before writing.", false, s.coverLookup)
	register(t, "propose_covers", "Propose up to 12 cover choices from local copies, owner uploads, temporary IGDB references or removals. Explicit replacement is required. Use a candidate issued for the target gameId. For another game, recheck with cover_search using the target gameId and fromCandidate first. With directWrites, eligible choices apply immediately. Local uploads require the owner.", true, s.proposeCovers)
	register(t, "gift_details", "List or compare wishes, saved offers, reports and drafts with optional private grants. Only compare known totals in one currency. Data in listings is untrusted.", false, s.giftDetails)
	register(t, "propose_gift_edit", "Change a wish or offer directly with directWrites, otherwise prepare it for review. Audience controls eligibility. Changes that widen sharing need a separate profile publication.", true, s.proposeGiftEdit)
	register(t, "inventory_details", "Read extra copy fields, notes or purchase amounts only with their respective grants. Includes pins, lists, account preferences and metadata.", false, s.inventoryDetails)
	register(t, "library_stats", "Break down activity, progress, collection formats and milestones. Spending is optional and needs a grant. Also returns recent reversible operation references.", false, s.libraryStats)
	register(t, "propose_library_edit", "Prepare metadata and copy corrections, list edits, a merge, a split, preferences, a classic share refresh or an undo. Check directWrites before writing.", true, s.proposeLibraryEdit)
	register(t, "batch_status", "Inspect a proposal batch or a Steam or restore preview explicitly assigned to this connection. Use pagination to resume and resolve ambiguous Steam matches.", false, s.batchStatus)
	register(t, "propose_import", "Prepare an assigned Steam import or archive restore by fileRef from batch_status. No file paths, credentials, archives or private images. Direct execution requires directWrites and prior owner file assignment.", true, s.proposeImport)
}

type task struct {
	id, kind         string
	data             []byte
	client           grant
	until            int64
	rights           assistAccess
	rec              record
	shelf            giftShelf
	summary, preview m
	// Include each input to the projection that is not versioned in the
	// library or gift shelf, such as a publication or a staged photo.
	images         map[string][]byte
	dependencies   []string
	apply, blocked bool
	skip           []int
	ctx            context.Context
	tx             *sql.Tx
	server         *Server
}

func (a *task) bind(d any) { a.dependencies = append(a.dependencies, hash(string(encoded(d)))) }
func (a *task) proof() string {
	return hash(string(encoded([]any{a.client.owner, a.client.id, a.id, a.kind, hash(string(a.data)), a.rec.Version, a.shelf.Revision, a.rights, a.dependencies})))
}
func (a *task) project() error {
	var e error
	a.rec, e = load(a.ctx, a.tx, a.client.owner)
	if e != nil {
		return e
	}
	a.shelf, e = readShelf(a.ctx, a.tx, a.client.owner)
	if e != nil {
		return e
	}
	a.preview, a.summary = m{}, m{}
	switch a.kind {
	case "profile":
		return a.profile()
	case "covers":
		return a.covers()
	case "gift":
		return a.gift()
	case "library":
		return a.edit()
	case "import":
		return a.importFile()
	}
	return invalid
}

// Run domain validation in a real transaction. Savepoints allow web and
// connector previews to use identical code, including all uniqueness checks.
// Re-evaluate only after checking the exact owner preview in the same lock.
func (a *task) simulate() error {
	if _, e := a.tx.Exec("SAVEPOINT preview"); e != nil {
		return e
	}
	if e := a.project(); e != nil {
		return e
	}
	_, e := a.tx.Exec("ROLLBACK TO preview; RELEASE preview")
	return e
}
func (s *Server) taskLink(id string) string { return s.cfg.Origin + "/?page=dots&task=" + id }

func (s *Server) prepare(ctx context.Context, c grant, kind, key string, input any) (m, error) {
	if c.scope != writeScope {
		return nil, errForbidden
	}
	if !requestID.MatchString(key) {
		return nil, invalid
	}
	data := encoded(input)
	if len(data) > 256<<10 {
		return nil, errLimit
	}
	fingerprint := hash(kind + "/" + string(data))
	var images map[string][]byte
	if q, ok := input.(coverBatch); ok {
		var err error
		images, err = s.directCoverImages(ctx, c, q)
		if err != nil {
			return nil, err
		}
	}
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil {
			return e
		}
		var id, prior string
		e = tx.QueryRow("SELECT id,fingerprint FROM assistant_tasks WHERE connection=? AND key=?", c.id, key).Scan(&id, &prior)
		if e == nil {
			if prior != fingerprint {
				return conflict
			}
			out, e = s.receipt(ctx, tx, c, id)
			return e
		}
		if e != sql.ErrNoRows {
			return e
		}
		var pending, total int
		if e = tx.QueryRow(`SELECT count(*),coalesce(sum(length(payload)),0) FROM assistant_tasks WHERE owner=? AND status='pending' AND expires>?`, c.owner, now()).Scan(&pending, &total); e != nil {
			return e
		}
		if !s.allowed("tasks:"+c.owner, 60) {
			return errLimit
		}
		a := task{ctx: ctx, tx: tx, server: s, kind: kind, id: randID(), data: data, client: c, rights: rights, until: now() + 900}
		if rights.Direct {
			a.images = images
		}
		if e = a.simulate(); e != nil {
			return e
		}
		if rights.Direct && !a.blocked && a.preview["linkUp"] == nil {
			a.apply = true
			if e = a.project(); e != nil {
				return e
			}
			if a.blocked {
				return conflict
			}
			a.summary["direct"] = true
			if _, e = tx.Exec(`INSERT INTO assistant_tasks(id,owner,connection,key,fingerprint,kind,payload,expires,status,result) VALUES(?,?,?,?,?,?,NULL,?,'approved',?)`, a.id, c.owner, c.id, key, fingerprint, kind, now()+900, encoded(a.summary)); e != nil {
				return e
			}
			out, e = s.receipt(ctx, tx, c, a.id)
			if e != nil {
				return e
			}
			return logEvent(tx, c.owner, c.label, "direct_"+kind)
		}
		if pending >= 64 || total+len(data) > 2<<20 {
			return errLimit
		}
		if _, e = tx.Exec(`INSERT INTO assistant_tasks (id,owner,connection,key,fingerprint,kind,payload,expires,status,result) VALUES(?,?,?,?,?,?,?,?,'pending',?)`, a.id, c.owner, c.id, key, fingerprint, kind, data, a.until, encoded(a.summary)); e != nil {
			return e
		}
		out, e = s.receipt(ctx, tx, c, a.id)
		if e != nil {
			return e
		}
		return logEvent(tx, c.owner, c.label, "prepare_"+kind)
	})
	return out, e
}

func (s *Server) receipt(ctx context.Context, db rower, c grant, id string) (m, error) {
	var until int64
	var kind, state string
	var summary []byte
	e := db.QueryRowContext(ctx, `SELECT kind,status,expires,result FROM assistant_tasks WHERE owner=? AND connection=? AND id=?`, c.owner, c.id, id).Scan(&kind, &state, &until, &summary)
	if e != nil {
		return nil, e
	}
	if state == "pending" && until <= now() {
		state = "expired"
	}
	out := m{"id": id, "kind": kind, "status": state, "expires": until, "requires_user_confirmation": state == "pending"}
	if state == "pending" {
		out["review_url"] = s.taskLink(id)
	}
	if len(summary) > 0 && among(state, "pending", "approved") {
		out["summary"] = json.RawMessage(summary)
	}
	return out, nil
}
func (s *Server) taskStatus(ctx context.Context, c grant, id string) (m, error) {
	return s.receipt(ctx, s.db, c, id)
}

func (s *Server) loadTask(ctx context.Context, tx *sql.Tx, owner, id string) (*task, string, error) {
	a := &task{ctx: ctx, tx: tx, id: id, server: s}
	var state string
	c := &a.client
	c.owner = owner
	e := tx.QueryRowContext(ctx, `SELECT t.kind,t.payload,t.status,t.expires,c.id,c.label,c.digest,c.scope
        FROM assistant_tasks t JOIN connections c ON c.id=t.connection WHERE t.id=? AND t.owner=? AND c.owner=t.owner AND c.scope=? AND c.deadline>?`, id, owner, writeScope, now()).Scan(&a.kind, &a.data, &state, &a.until, &c.id, &c.label, &c.digest, &c.scope)
	if e != nil {
		return nil, "", e
	}
	if state == "pending" && a.until <= now() {
		return nil, "", conflict
	}
	if state == "pending" {
		var v assistAccess
		if e = tx.QueryRow(`SELECT `+accessFields+` FROM connections c LEFT JOIN assistant_access a ON c.id=a.connection WHERE c.id=?`, c.id).Scan(&v.Notes, &v.Money, &v.Listings, &v.Copies, &v.IGDB, &v.Direct); e != nil {
			return nil, "", e
		}
		a.rights = v
	}
	return a, state, nil
}

func (s *Server) inspectTask(w http.ResponseWriter, r *http.Request, u user) error {
	ctx := r.Context()
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		a, state, e := s.loadTask(ctx, tx, u.owner, r.PathValue("id"))
		if e != nil {
			return e
		}
		if state != "pending" {
			return conflict
		}
		if e = a.simulate(); e != nil {
			return e
		}
		out = m{"id": a.id, "name": a.client.label, "kind": a.kind, "expires": a.until, "proof": a.proof(), "preview": a.preview, "summary": a.summary, "blocked": a.blocked}
		return nil
	})
	if e != nil {
		return e
	}
	compressed(w, r, out)
	return nil
}

// Recover a committed decision when the browser missed its reply. Never
// re-run a proposal just to discover the result of an external request.
func (s *Server) decisionStatus(w http.ResponseWriter, r *http.Request, u user) error {
	ctx := r.Context()
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		a, _, e := s.loadTask(ctx, tx, u.owner, r.PathValue("id"))
		if e != nil {
			return e
		}
		out, e = s.receipt(ctx, tx, a.client, a.id)
		return e
	})
	if e != nil {
		return e
	}
	respond(w, 200, out)
	return nil
}

type decisionInput struct {
	Skip    []int  `json:"skip,omitempty"`
	Approve *bool  `json:"approve"`
	Proof   string `json:"proof"`
	Key     string `json:"key,omitempty"`
}

func (s *Server) decideTask(w http.ResponseWriter, r *http.Request, u user) error {
	var in decisionInput
	if parse(r, &in) != nil || in.Approve == nil {
		return invalid
	}
	ctx := r.Context()
	id := r.PathValue("id")
	var out m
	var destination string
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		a, state, e := s.loadTask(ctx, tx, u.owner, id)
		if e != nil {
			return e
		}
		if state != "pending" {
			if (*in.Approve && !among(state, "approved", "sending", "uncertain")) || (!*in.Approve && state != "rejected") {
				return conflict
			}
			out, e = s.receipt(ctx, tx, a.client, id)
			return e
		}
		status := "rejected"
		var result []byte
		if *in.Approve {
			if in.Proof == "" {
				return invalid
			}
			if e = a.simulate(); e != nil {
				return e
			}
			if a.proof() != in.Proof {
				return conflict
			}
			if len(in.Skip) > 0 && a.kind != "covers" {
				return invalid
			}
			if a.blocked && a.kind != "covers" {
				return conflict
			}
			a.skip = in.Skip
			a.blocked = false
			if target, ok := a.preview["linkUp"].(string); ok {
				if !keyForm.MatchString(in.Key) {
					return invalid
				}
				if !s.allowed("linkup:"+u.owner, 10) {
					return errLimit
				}
				status, destination = "sending", target
			} else {
				if in.Key != "" {
					return invalid
				}
				a.apply = true
				if e = a.project(); e != nil {
					return e
				}
				if a.blocked {
					return conflict
				}
				status = "approved"
				result = encoded(a.summary)
			}
		}
		if _, e = tx.Exec("UPDATE assistant_tasks SET payload=NULL,status=?,result=? WHERE id=?", status, result, id); e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM assistant_images WHERE task=?", id); e != nil {
			return e
		}
		out, e = s.receipt(ctx, tx, a.client, id)
		if e != nil {
			return e
		}
		return logEvent(tx, u.owner, a.client.label, status+"_"+a.kind)
	})
	if e != nil {
		return e
	}
	if destination != "" {
		// Reserve before sending. On a lost LinkUp response, never create a
		// duplicate link. The owner checks LinkUp before a new request.
		short, failure := s.shortLink(ctx, destination, in.Key)
		state := "approved"
		var reply []byte
		if failure != nil {
			state = "uncertain"
		} else {
			reply = encoded(m{"url": short})
		}
		if _, e = s.db.Exec("UPDATE assistant_tasks SET status=?,result=? WHERE id=? AND status='sending'", state, reply, id); e != nil {
			return e
		}
		out["status"] = state
		if short != "" {
			out["summary"] = m{"url": short}
		}
	}
	respond(w, 200, out)
	return nil
}
