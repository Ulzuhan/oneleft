package server

import (
	"database/sql"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/library"
)

// Only a successful, reviewed action can advance its independent siblings.
// Ordinary edits, old conflicts, other owners and expired requests are never
// rebased. All decisions still go through reviewAction in a fresh transaction.
func advanceQueue(tx *sql.Tx, owner, decided string, rec *record, applied action, before int) error {
	return advanceMany(tx, owner, decided, rec, []action{applied}, before)
}
func advanceMany(tx *sql.Tx, owner, decided string, rec *record, applied []action, before int) error {
	rows, err := tx.Query(`SELECT id,action FROM proposals
        WHERE owner=? AND id<>? AND version=? AND status='pending' AND expires>?`,
		owner, decided, rec.Version-1, now())
	if err != nil {
		return err
	}
	defer rows.Close()
	// Only appended games can turn a previously new title into a match.
	added := library.Library{Games: rec.Games[before:]}
	keep := map[string][]byte{}
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return err
		}
		var next action
		if reviewable(raw, &next) && advanceOnly(&rec.Library, &added, applied, &next) {
			keep[id] = encoded(next)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, payload := range keep {
		if _, err := tx.Exec(`UPDATE proposals SET version=?, action=? WHERE id=? AND owner=? AND version=? AND status='pending'`, rec.Version, payload, id, owner, rec.Version-1); err != nil {
			return err
		}
	}
	return nil
}

func independent(l, added *library.Library, applied action, next *action) bool {
	switch next.Op {
	case "create_list":
		return applied.Op != "create_list" || !strings.EqualFold(strings.TrimSpace(applied.Title), strings.TrimSpace(next.Title))
	case "revoke_share":
		return next.Share != applied.Share
	case "share_titles":
		// Never publish a selection if ownership or the selected titles changed.
		if applied.Op == "share_titles" && applied.System == next.System && slices.Equal(applied.IDs, next.IDs) {
			return false
		}
		_, err := project(l, shareInput{Scope: "sys-" + next.System, Audience: "link", IDs: next.IDs})
		return err == nil
	case "import_steam":
		// New or removed copies can change matching targets across the import.
		return !slices.Contains([]string{"add_copy", "edit_copy", "remove_copy", "import_steam"}, applied.Op)
	case "add_copy":
		if next.GameID == 0 {
			if next.Source != "" {
				// Two releases of the very same indexed game may arrive in
				// either order. Bind the remaining review to the new ID only
				// when its reference is identical and the copy is distinct.
				if game := added.FindSource(next.Source); game != nil {
					if duplicate(game.CheckCopy(next.copy())) {
						return false
					}
					next.GameID, next.Source = game.ID, ""
					return true
				}
			}
			return len(added.Candidates(next.Source, next.Title)) == 0
		}
		if next.GameID == applied.GameID && applied.Op == "add_copy" {
			return !duplicate(library.CopyMatch(applied.copy(), next.copy()))
		}
	case "favorite", "progress", "wishlist", "remove_copy", "edit_copy", "add_to_list", "remove_from_list":
	default:
		return false
	}
	// An existing game's data, membership or copy must still be the one that
	// was reviewed. Distinct IDs remain stable when new titles are appended.
	return next.GameID != 0 && next.GameID != applied.GameID && !slices.ContainsFunc(applied.Steam, func(row steamRow) bool { return row.Target == next.GameID })
}
