package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

type action struct {
	Batch          string     `json:"batch,omitempty" jsonschema:"Optional short batch label for add_copy proposals from the same set of photos."`
	Position       string     `json:"position,omitempty" jsonschema:"For add_copy use a photo and position label, for example 2/06. Do not send image links or images."`
	Unsure         bool       `json:"unsure,omitempty" jsonschema:"Flag an uncertain add_copy for individual review. Never guess the platform."`
	Date           *string    `json:"purchaseDate,omitempty" jsonschema:"Optional add_copy or edit_copy. YYYY-MM-DD only if the owner stated it. Empty clears the purchase date."`
	Price          *string    `json:"priceEUR,omitempty" jsonschema:"Optional add_copy or edit_copy. Only supply a known EUR price with decimal point. Empty clears it."`
	Region         string     `json:"region,omitempty" jsonschema:"Optional release region, e.g. PAL or Japan."`
	Language       string     `json:"boxLanguage,omitempty" jsonschema:"Physical copy packaging language if legible."`
	Barcode        string     `json:"barcode,omitempty" jsonschema:"Physical release EAN or UPC digits. Never a redemption key."`
	Medium         string     `json:"medium,omitempty" jsonschema:"Physical medium if known. disc, cartridge, keyCard, code or other."`
	Access         string     `json:"access,omitempty" jsonschema:"Digital copy only. owned or subscription if known."`
	Seal           string     `json:"seal,omitempty" jsonschema:"Physical only. sealed or opened if confirmed."`
	Box            string     `json:"box,omitempty" jsonschema:"Physical only. yes, no or na."`
	Manual         string     `json:"manual,omitempty" jsonschema:"Physical only. yes, no or na."`
	AllowDuplicate bool       `json:"allowDuplicate,omitempty" jsonschema:"Only for a second matching add_copy after explicit confirmation. Use the existing gameId. Still requires separate web approval."`
	Source         string     `json:"wikidata,omitempty" jsonschema:"For add_copy only. A new title returned by library_search with set=discover. Omit gameId and title."`
	Request        string     `json:"requestId,omitempty" jsonschema:"Use a unique 8 to 96 character identifier per intent. Reuse it for retries of this exact change."`
	Steam          []steamRow `json:"steam,omitempty" jsonschema:"import_steam only. Up to 50 Steam titles per review. Include an explicit target ID for matching existing games or 0 for new entries."`
	IDs            []int      `json:"ids,omitempty" jsonschema:"share_titles only. Choose 1 to 100 owned game IDs on the specified system. Creates a link with alias and titles after approval."`
	Share          string     `json:"shareRef,omitempty" jsonschema:"revoke_share only. Use shareRef from library_summary."`
	Condition      string     `json:"condition,omitempty" jsonschema:"add_copy or edit_copy. Physical condition new, mint, good, wear or unknown. Omit if not confirmed."`
	Op             string     `json:"op" jsonschema:"add_copy, edit_copy, remove_copy, progress, favorite, wishlist, create_list, add_to_list, remove_from_list, import_steam, share_titles or revoke_share"`
	GameID         int        `json:"gameId,omitempty" jsonschema:"Existing game ID for actions on a single title. Omit to create a new title."`
	Title          string     `json:"title,omitempty" jsonschema:"Title for a new game or list only."`
	System         string     `json:"system,omitempty" jsonschema:"add_copy, edit_copy or share_titles: use an ID from platform_search. Nintendo Switch 2 = sw2, Nintendo Switch = sw. Do not substitute a different generation."`
	Kind           string     `json:"kind,omitempty" jsonschema:"add_copy only: digital or physical"`
	Store          string     `json:"store,omitempty" jsonschema:"Optional store when adding or editing a copy"`
	Edition        string     `json:"edition,omitempty" jsonschema:"Optional edition when adding or editing a copy"`
	CopyID         string     `json:"copyId,omitempty" jsonschema:"edit_copy or remove_copy only"`
	State          string     `json:"state,omitempty" jsonschema:"progress only: playing, pending, completed, paused, mastered or dropped"`
	Hours          *float64   `json:"hours,omitempty" jsonschema:"progress only: hours played"`
	Rating         *int       `json:"rating,omitempty" jsonschema:"progress only: 0 to 10"`
	Enabled        *bool      `json:"enabled,omitempty" jsonschema:"Required for favorite and wishlist"`
	ListID         string     `json:"listId,omitempty" jsonschema:"Required to add to or remove from a custom list"`
}

// Never silently approve a later writer's payload with new consent fields.
func reviewable(raw []byte, a *action) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return json.Valid(raw) && dec.Decode(a) == nil && a.Op != "" && (a.System == "" || platform.Known(a.System))
}

type proposalStatus struct {
	ID string `json:"id"`
}

func changeIDs(ids []int, id int, want bool) ([]int, error) {
	if slices.Contains(ids, id) == want {
		return ids, conflict
	}
	if want {
		return append(ids, id), nil
	}
	return slices.DeleteFunc(ids, func(x int) bool { return x == id }), nil
}
func applyAction(l *library.Library, a action) error {
	if (a.AllowDuplicate && a.Op != "add_copy") || a.Request != "" || len(a.IDs) != 0 || len(a.Steam) != 0 || a.Share != "" {
		return invalid
	}
	if a.Source != "" && (a.Op != "add_copy" || a.GameID != 0 || a.Title != "") {
		return invalid
	}
	g := l.Find(a.GameID)
	if a.Op != "create_list" && !(a.Op == "add_copy" && a.GameID == 0) && g == nil {
		return errNotFound
	}
	if g != nil && len(g.Copies) == 0 && a.Op != "add_copy" && a.Op != "wishlist" {
		return invalid
	}
	if a.Op != "add_copy" && (a.Batch != "" || a.Position != "" || a.Unsure || a.Kind != "") ||
		!library.Bounded(a.Batch, 64) || !library.Bounded(a.Position, 40) ||
		a.Op != "add_copy" && a.Op != "edit_copy" && a.rich() ||
		a.Op != "add_copy" && a.Op != "edit_copy" && a.System != "" ||
		a.Op != "add_copy" && a.Op != "edit_copy" && (a.Store != "" || a.Edition != "" || a.Condition != "") ||
		a.Op != "progress" && (a.State != "" || a.Hours != nil || a.Rating != nil) ||
		a.Op != "remove_copy" && a.Op != "edit_copy" && a.CopyID != "" || a.Op != "favorite" && a.Op != "wishlist" && a.Enabled != nil ||
		a.Op != "add_to_list" && a.Op != "remove_from_list" && a.ListID != "" ||
		a.Op != "create_list" && !(a.Op == "add_copy" && a.GameID == 0) && a.Title != "" {
		return invalid
	}
	switch a.Op {
	case "add_copy":
		match, _, err := identifyCopy(l, &a)
		if err != nil {
			return err
		}
		if match == "review_title" || duplicate(match) && !a.AllowDuplicate {
			return conflict
		}
		if match == "platform_mismatch" || match == "format_mismatch" || a.AllowDuplicate && !duplicate(match) {
			return invalid
		}
		g = l.Find(a.GameID)
		if a.Source != "" {
			entry, ok := catalog.ByRef(a.Source)
			if !ok {
				return invalid
			}
			if l.FindSource(a.Source) != nil {
				return conflict
			}
			l.Games = append(l.Games, library.FromSource(entry, l.Next()))
			g = &l.Games[len(l.Games)-1]
		}
		if g == nil {
			if !library.Title(a.Title, 200) {
				return invalid
			}
			l.Games = append(l.Games, library.Game{ID: l.Next(), Name: strings.TrimSpace(a.Title), Art: 7, Genre: "unknown", Platforms: []string{a.System}, State: "pending", Copies: []library.Copy{}})
			g = &l.Games[len(l.Games)-1]
		}
		if !slices.Contains(g.Platforms, a.System) {
			if g.Verified {
				return invalid
			}
			g.Platforms = append(g.Platforms, a.System)
		}
		added := library.Copy{ID: randID(), Kind: a.Kind, Sys: a.System, Details: library.Details{Added: now()}}
		if err := a.updateCopy(&added); err != nil {
			return err
		}
		g.Copies = append(g.Copies, added)
		l.Wish = slices.DeleteFunc(l.Wish, func(i int) bool { return i == g.ID })
	case "edit_copy":
		j := slices.IndexFunc(g.Copies, func(c library.Copy) bool { return c.ID == a.CopyID })
		if j < 0 {
			return errNotFound
		}
		dst := &g.Copies[j]
		old := *dst
		if e := a.updateCopy(dst); e != nil {
			return e
		}
		if dst.Sys != old.Sys || dst.Edition != old.Edition || dst.Store != old.Store {
			if !slices.Contains(g.Platforms, dst.Sys) {
				if g.Verified || g.Source != "" {
					return invalid
				}
				g.Platforms = append(g.Platforms, dst.Sys)
			}
			for k, other := range g.Copies {
				if k != j && duplicate(library.CopyMatch(*dst, other)) {
					return conflict
				}
			}
		}
		if *dst == old {
			return conflict
		}
	case "remove_copy":
		if e := l.RemoveCopy(a.GameID, a.CopyID); e != nil {
			return e
		}
	case "progress":
		if a.State == "" && a.Hours == nil && a.Rating == nil {
			return invalid
		}
		if a.State != "" {
			g.State = a.State
		}
		if a.Hours != nil {
			g.Hrs = *a.Hours
		}
		if a.Rating != nil {
			g.Rating = *a.Rating
		}
	case "favorite":
		if a.Enabled == nil {
			return invalid
		}
		if g.Fav == *a.Enabled {
			return conflict
		}
		g.Fav = *a.Enabled
	case "wishlist":
		if a.Enabled == nil || len(g.Copies) != 0 {
			return invalid
		}
		ids, e := changeIDs(l.Wish, a.GameID, *a.Enabled)
		if e != nil {
			return e
		}
		l.Wish = ids
	case "create_list":
		if a.GameID != 0 || !library.Title(a.Title, 55) {
			return invalid
		}
		for _, list := range l.Lists {
			if strings.EqualFold(list.Label, a.Title) {
				return conflict
			}
		}
		l.Lists = append(l.Lists, library.List{ID: randID(), Label: strings.TrimSpace(a.Title), Games: []int{}})
	case "add_to_list", "remove_from_list":
		j := slices.IndexFunc(l.Lists, func(x library.List) bool { return x.ID == a.ListID })
		if j < 0 {
			return errNotFound
		}
		ids, e := changeIDs(l.Lists[j].Games, a.GameID, a.Op == "add_to_list")
		if e != nil {
			return e
		}
		l.Lists[j].Games = ids
	default:
		return invalid
	}
	if g != nil {
		g.Touched = time.Now().UnixMilli()
	}
	return l.Validate()
}

var requestID = regexp.MustCompile("^[0-9A-Za-z._~-]{8,96}$")

func (s *Server) propose(ctx context.Context, c grant, a action) (m, error) {
	if c.scope != writeScope {
		return nil, errForbidden
	}
	key := a.Request
	if key != "" && !requestID.MatchString(key) {
		return nil, invalid
	}
	a.Request = ""
	raw := encoded(a)
	var id string
	state := "pending"
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, err := access(ctx, tx, c)
		if err != nil {
			return errForbidden
		}
		var count int
		if key != "" {
			var saved string
			e := tx.QueryRow(`SELECT p.id,r.fingerprint,
			CASE WHEN p.expires<=? THEN 'expired' WHEN p.status='pending' AND p.version!=o.version THEN 'stale' ELSE p.status END
			FROM proposal_receipts r JOIN proposals p ON p.id=r.proposal JOIN owners o ON o.owner=p.owner
			WHERE r.connection=? AND r.key=? AND p.owner=?`, now(), c.id, hash(key), c.owner).Scan(&id, &saved, &state)
			if e == nil {
				if saved != hash(string(raw)) {
					return conflict
				}
				return nil
			}
			if e != sql.ErrNoRows {
				return e
			}
		}
		rec, e := load(ctx, tx, c.owner)
		if e != nil {
			return e
		}
		if a.System != "" {
			id, ok := platform.Resolve(a.System)
			if !ok {
				return invalid
			}
			a.System = id
		}
		if a.Op == "add_copy" {
			// Bind a known source to the existing title before the user sees
			// the request. Keep the original wire body as the retry receipt.
			if _, _, err := identifyCopy(&rec.Library, &a); err != nil {
				return err
			}
		}
		payload := encoded(a)
		if e = reviewAction(ctx, tx, c.owner, &rec.Library, a, false); e != nil {
			return e
		}
		remember := func() error {
			if key == "" {
				return nil
			}
			_, e := tx.Exec("INSERT INTO proposal_receipts VALUES(?,?,?,?)", c.id, hash(key), hash(string(raw)), id)
			return e
		}
		e = tx.QueryRow("SELECT id FROM proposals WHERE owner=? AND connection=? AND version=? AND action=? AND expires>? AND status='pending'", c.owner, c.id, rec.Version, payload, now()).Scan(&id)
		if e == nil {
			return remember()
		}
		if e != sql.ErrNoRows {
			return e
		}
		if e = tx.QueryRow("SELECT count(*) FROM proposals WHERE owner=? AND expires>? AND status='pending'", c.owner, now()).Scan(&count); e != nil {
			return e
		}
		if rights.Direct && key != "" && !a.Unsure && !a.AllowDuplicate {
			// Validation above used a disposable library. Commit against the same
			// version and keep the receipt and mutation in this transaction.
			current, err := load(ctx, tx, c.owner)
			if err != nil {
				return err
			}
			id = randID()
			if err = commitAction(ctx, tx, c.owner, id, &current, a); err != nil {
				return err
			}
			state = "approved"
			if _, err = tx.Exec("INSERT INTO proposals VALUES(?,?,?,?,X'',?,?,'approved')", id, c.owner, c.id, rec.Version, now()+86400, now()); err != nil {
				return err
			}
			if err = remember(); err != nil {
				return err
			}
			return logEvent(tx, c.owner, c.label, "direct_change")
		}
		if count >= 30 {
			return errLimit
		}
		id = randID()
		if _, e = tx.Exec("INSERT INTO proposals VALUES(?,?,?,?,?,?,?,'pending')", id, c.owner, c.id, rec.Version, payload, now()+900, now()); e != nil {
			return e
		}
		if a.Batch != "" || a.Position != "" {
			if _, e = tx.Exec("INSERT INTO shelf_drafts(id,owner,connection,payload,expires) VALUES(?,?,?,?,?)", id, c.owner, c.id, payload, now()+86400); e != nil {
				return e
			}
		}
		if e = remember(); e != nil {
			return e
		}
		return logEvent(tx, c.owner, c.label, "propose_change")
	})
	if err != nil {
		return nil, err
	}
	out := m{"id": id, "status": state, "requires_user_confirmation": state == "pending"}
	if state == "pending" {
		out["review_url"] = s.cfg.Origin + "/?page=dots"
	}
	return out, nil
}
func (s *Server) proposal(ctx context.Context, c grant, p proposalStatus) (m, error) {
	var state string
	err := s.db.QueryRowContext(ctx, `SELECT CASE WHEN status='pending' AND p.version!=o.version THEN 'stale' ELSE status END
 FROM proposals p JOIN owners o USING(owner) WHERE p.owner=? AND connection=? AND id=? AND expires>?`, c.owner, c.id, p.ID, now()).Scan(&state)
	if err == sql.ErrNoRows {
		return s.taskStatus(ctx, c, p.ID)
	}
	if err != nil {
		return nil, err
	}
	return m{"status": state}, nil
}

// Only an authenticated owner can decide a previously queued proposal.
func (s *Server) resolve(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Approve          *bool  `json:"approve"`
		ConfirmDuplicate bool   `json:"confirmDuplicate"`
		Proof            string `json:"proof"`
	}
	if parse(r, &in) != nil || in.Approve == nil {
		return invalid
	}
	ctx := r.Context()
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		var ver int
		var payload []byte
		var label string
		e := tx.QueryRow(`SELECT p.version,p.action,c.label FROM proposals p JOIN connections c ON c.id=p.connection
    WHERE p.id=? AND p.status='pending' AND p.owner=? AND c.owner=? AND c.scope=? AND p.expires>? AND c.deadline>?`, r.PathValue("id"), u.owner, u.owner, writeScope, now(), now()).Scan(&ver, &payload, &label)
		if e != nil {
			return e
		}
		if in.Proof != "" && in.Proof != reviewProof(r.PathValue("id"), payload) {
			return conflict
		}
		state := "rejected"
		if *in.Approve {
			rec, e := load(ctx, tx, u.owner)
			if e != nil {
				return e
			}
			if ver != rec.Version {
				return conflict
			}
			var act action
			if !reviewable(payload, &act) {
				return invalid
			}
			if act.rich() && in.Proof != reviewProof(r.PathValue("id"), payload) {
				return conflict
			}
			if act.AllowDuplicate != in.ConfirmDuplicate {
				return conflict
			}
			if e = commitAction(ctx, tx, u.owner, r.PathValue("id"), &rec, act); e != nil {
				return e
			}
			state = "approved"
		}
		// Preserve outcome but remove the request body once decided.
		if _, e = tx.Exec("UPDATE proposals SET status=?,action=X'',expires=? WHERE id=? AND owner=?", state, now()+86400, r.PathValue("id"), u.owner); e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM shelf_drafts WHERE owner=? AND id=?", u.owner, r.PathValue("id")); e != nil {
			return e
		}
		return logEvent(tx, u.owner, label, state)
	})
	if e != nil {
		return e
	}
	respond(w, 200, m{"approved": *in.Approve})
	return nil
}

// Recover the outcome of an interrupted browser approval without repeating a write.
func (s *Server) decision(w http.ResponseWriter, r *http.Request, u user) error {
	var state string
	err := s.db.QueryRowContext(r.Context(), `SELECT CASE WHEN p.status='pending' AND p.version!=o.version THEN 'stale' ELSE p.status END
 FROM proposals p JOIN owners o ON o.owner=p.owner JOIN connections c ON c.id=p.connection AND c.owner=p.owner
 WHERE p.id=? AND p.owner=? AND p.expires>? AND c.deadline>? AND c.scope=?`, r.PathValue("id"), u.owner, now(), now(), writeScope).Scan(&state)
	if err != nil {
		return err
	}
	respond(w, 200, m{"status": state})
	return nil
}

// Shared by the owner decision and explicitly delegated writes.
func commitAction(ctx context.Context, tx *sql.Tx, owner, id string, rec *record, act action) error {
	var e error
	before := len(rec.Games)
	if e = reviewAction(ctx, tx, owner, &rec.Library, act, true); e != nil {
		return e
	}
	if e = updatePhotos(tx, owner, &rec.Library, nil); e != nil {
		return e
	}
	if act.Op == "add_copy" || act.Op == "edit_copy" {
		target := act.GameID
		if target == 0 && len(rec.Games) > before {
			target = rec.Games[len(rec.Games)-1].ID
		}
		if target == 0 && act.Source != "" {
			if g := rec.FindSource(act.Source); g != nil {
				target = g.ID
			}
		}
		kind := "batch"
		if act.Op == "edit_copy" {
			kind = "revision"
		}
		if target == 0 {
			return conflict
		}
		if _, e = rememberChanges(ctx, tx, owner, kind, rec, map[int][]string{target: {id}}); e != nil {
			return e
		}
	}
	if e = rec.persist(tx, owner); e != nil {
		return e
	}
	if e = advanceQueue(tx, owner, id, rec, act, before); e != nil {
		return e
	}

	return nil
}
