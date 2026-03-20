package models

// PageData is the top-level struct passed to every template.
type PageData struct {
	Title string
	User  *User
	Data  any
}

// SheetDetailPageData è usata direttamente al posto di PageData
// per sheet_detail.html per evitare problemi di reflection con Data any
type SheetDetailPageData struct {
	Title     string
	User      *User
	Sheet     *ServiceSheet
	Crossings []Crossing
	Rows      []SheetRow
	Vessels   []Vessel
	Users     []User
}
