package pgstorage

// Done
type Point struct {
	ID   uint64  `db:"id"`
	Name string  `db:"name"`
	Type string  `db:"type"`
	Lati float64 `db:"latitude"`
	Long float64 `db:"longitude"`
}

const (
	tableName = "points"

	IDСolumnName       = "id"
	NameСolumnName     = "name"
	TypeСolumnName     = "type"
	LatitudeСolumnName = "latitude"
	LongtudeСolumnName = "longitude"
)
