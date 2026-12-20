package server

import (
	"bytes"
	"context"
	"database/sql"
	"slices"

	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/steam"
)

type steamRow struct {
	AppID   int64  `json:"appid"`
	Name    string `json:"name"`
	Minutes *int   `json:"playtime_forever,omitempty" jsonschema:"Minutes played as reported by the local export."`
	Target  int    `json:"target" jsonschema:"Use an existing game ID, or 0 only when no matching game exists."`
}

// Validate and apply to a disposable record first. On approval rebuild against
// the reviewed version, including any unrelated approvals advanced by advanceQueue.
func reviewAction(ctx context.Context, tx *sql.Tx, owner string, l *library.Library, a action, commit bool) error {
	exact := func(expected action) bool { return bytes.Equal(encoded(expected), encoded(a)) }
	switch a.Op {
	case "import_steam":
		if !exact(action{Op: a.Op, Steam: a.Steam}) || len(a.Steam) == 0 || len(a.Steam) > 50 {
			return invalid
		}
		items := make([]steam.Item, 0, len(a.Steam))
		for _, r := range a.Steam {
			items = append(items, steam.Item{AppID: r.AppID, Name: r.Name, Playtime: r.Minutes})
		}
		p, e := steam.Plan(l, items)
		if e != nil {
			return e
		}
		if p.Repeated != 0 {
			return conflict
		}
		picks := make([]steam.Selection, 0, len(a.Steam))
		for i, r := range p.Rows {
			target := a.Steam[i].Target
			if r.Match == "same" || r.Match != "new" && target == 0 {
				return conflict
			}
			if r.Match == "minutes" && target != r.Target {
				return conflict
			}
			picks = append(picks, steam.Selection{AppID: r.AppID, Target: target})
		}
		_, e = steam.Apply(l, p, picks)
		return e
	case "share_titles":
		if !exact(action{Op: a.Op, IDs: a.IDs, System: a.System}) || len(a.IDs) == 0 || len(a.IDs) > 100 || !slices.Contains(library.Systems, a.System) {
			return invalid
		}
		in := shareInput{Scope: "sys-" + a.System, Audience: "link", IDs: a.IDs}
		snapshot, e := project(l, in)
		if e != nil || !commit {
			return e
		}
		_, e = insertSnapshot(tx, owner, snapshot, in)
		return e
	case "revoke_share":
		if !exact(action{Op: a.Op, Share: a.Share}) || len(a.Share) != 22 {
			return invalid
		}
		links, e := readLinks(ctx, tx, owner)
		if e != nil {
			return e
		}
		for _, v := range links {
			if a.Share != v.Reference {
				continue
			}
			if commit {
				_, e = tx.Exec("DELETE FROM shares WHERE owner=? AND id=?", owner, v.ID)
			}
			return e
		}
		return errNotFound
	default:
		return applyAction(l, a)
	}
}
