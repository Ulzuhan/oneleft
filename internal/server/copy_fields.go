package server

import (
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

func (a action) rich() bool {
	return a.Batch != "" || a.Position != "" || a.Unsure || a.Date != nil || a.Price != nil || a.Region != "" || a.Barcode != "" || a.Medium != "" || a.Access != "" || a.Language != "" || a.Box != "" || a.Manual != "" || a.Seal != "" || a.Condition == "unknown" || a.Op == "edit_copy" && a.System != ""
}
func (a action) updateCopy(c *library.Copy) error {
	if a.System != "" {
		if !platform.Known(a.System) {
			return invalid
		}
		c.Sys = a.System
	}
	if a.Condition != "" {
		if c.Kind != "physical" {
			return invalid
		}
		c.Condition = a.Condition
		if c.Condition == "unknown" {
			c.Condition = ""
		}
	}
	if a.Date != nil {
		c.Date = *a.Date
	}
	if a.Price != nil {
		c.Price = *a.Price
	}
	for ptr, value := range map[*string]string{&c.Store: a.Store, &c.Edition: a.Edition, &c.Region: a.Region, &c.Language: a.Language, &c.Barcode: a.Barcode, &c.Medium: a.Medium, &c.Access: a.Access, &c.Seal: a.Seal, &c.Box: a.Box, &c.Manual: a.Manual} {
		if value != "" {
			*ptr = value
		}
	}
	if c.Sys != "sw2" && library.EditionKey(c.Edition) == "nintendo switch 2 edition" {
		return invalid
	}
	return nil
}
func reviewProof(id string, payload []byte) string { return hash(id + "/" + string(payload)) }
