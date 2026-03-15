package models

// PageData is the top-level struct passed to every template.
// Embed your real data in the Data field.
type PageData struct {
	Title string
	User  *User // currently logged-in user (nil if anonymous)
	Data  any   // page-specific payload (slice, struct, etc.)
}
