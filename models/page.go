package models

type PageData struct {
	Title string
	User  *User
	Data  any
}

type SheetDetailPageData struct {
	Title     string
	User      *User
	Sheet     *ServiceSheet
	Crossings []Crossing
	Rows      []SheetRow
	Vessels   []Vessel
	Users     []User
	Sheets    []ServiceSheet
}
