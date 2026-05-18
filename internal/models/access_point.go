package models

type AccessPoint struct {
	ID          int     `db:"id" json:"id"`
	MACAddress  string  `db:"mac_address" json:"mac_address"`
	Room        string  `db:"room" json:"room"`
	Building    *string `db:"building" json:"building,omitempty"`
	Description *string `db:"description" json:"description,omitempty"`
}
