package library

import (
	"slices"
	"strings"
	"time"
)

// Reassign changes the matching title, never the ownership or identity of the
// copy. Notes and progress belong to their original title. Previously shared
// snapshots are immutable, so correcting a match cannot expand their audience.
func (l *Library) Reassign(from int, copyID string, to int, title string) (int, error) {
	src := l.Find(from)
	if src == nil || from == to {
		return 0, ErrInvalid
	}
	index := slices.IndexFunc(src.Copies, func(c Copy) bool { return c.ID == copyID })
	if index < 0 {
		return 0, ErrInvalid
	}
	c := src.Copies[index]
	var linked *Steam
	if src.Steam != nil && src.Steam.CopyID == copyID {
		linked = src.Steam
	}
	if to == 0 {
		title = strings.TrimSpace(title)
		if !Title(title, 240) {
			return 0, ErrInvalid
		}
		normalized := Normalize(title)
		for i := range l.Games {
			if Normalize(l.Games[i].Name) == normalized {
				return 0, ErrConflict
			}
		}
		to = l.Next()
		l.Games = append(l.Games, Game{ID: to, Name: title, Art: src.Art, State: "pending", Genre: "unknown", Platforms: []string{c.Sys}, Copies: []Copy{}})
		src = l.Find(from)
	} else if title != "" {
		return 0, ErrInvalid
	}
	dst := l.Find(to)
	if dst == nil {
		return 0, ErrInvalid
	}
	if (linked != nil && dst.Steam != nil) || slices.ContainsFunc(dst.Copies, func(item Copy) bool { return item.ID == copyID }) {
		return 0, ErrConflict
	}
	if dst.Verified && (!slices.Contains(dst.Platforms, c.Sys) || !dst.Physical && c.Kind == "physical") {
		return 0, ErrInvalid
	}
	if !slices.Contains(dst.Platforms, c.Sys) {
		dst.Platforms = append(dst.Platforms, c.Sys)
	}
	if e := l.RemoveCopy(from, copyID); e != nil {
		return 0, e
	}
	if linked != nil {
		dst.Steam = linked
	}
	dst.Copies = append(dst.Copies, c)
	dst.Touched = time.Now().UnixMilli()
	src.Touched = dst.Touched
	l.Wish = slices.DeleteFunc(l.Wish, func(n int) bool { return n == to })
	return to, l.Validate()
}
