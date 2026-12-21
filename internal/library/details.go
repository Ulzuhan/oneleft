package library

import (
	"regexp"
	"slices"
)

// Details stay out of public profiles. Connections need the owner's additional
// inventory permission to read copy details.
type Details struct {
	Added    int64  `json:"added,omitempty"`
	Region   string `json:"region,omitempty"`
	Language string `json:"boxLanguage,omitempty"`
	Barcode  string `json:"barcode,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Box      string `json:"box,omitempty"`
	Manual   string `json:"manual,omitempty"`
	Seal     string `json:"seal,omitempty"`
	Access   string `json:"access,omitempty"`
}
type Milestone struct {
	Previous  bool   `json:"previous,omitempty"`
	At        int64  `json:"at"`
	Selection string `json:"selection"`
	Target    int    `json:"target"`
}

var barcodePattern = regexp.MustCompile("^(?:[0-9]{8}|[0-9]{12,14})$")

func (d Details) valid(kind string) bool {
	if d.Added < 0 || d.Added > 4102444800 || !Bounded(d.Region, 40) || !Bounded(d.Language, 60) {
		return false
	}
	if kind == "digital" {
		return d.Barcode == "" && d.Medium == "" && d.Box == "" && d.Manual == "" && d.Seal == "" && d.Language == "" && slices.Contains([]string{"", "owned", "subscription"}, d.Access)
	}
	part := func(s string) bool { return slices.Contains([]string{"", "yes", "no", "na"}, s) }
	return d.Access == "" && (d.Barcode == "" || barcodePattern.MatchString(d.Barcode)) &&
		slices.Contains([]string{"", "disc", "cartridge", "keyCard", "code", "other"}, d.Medium) &&
		part(d.Box) && part(d.Manual) && slices.Contains([]string{"", "sealed", "opened"}, d.Seal)
}
