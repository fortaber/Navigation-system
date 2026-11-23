package pgstorage

type PointInfo struct {
	ID        uint64  `db:"id"`
	Name      string  `db:"name"`
	Type      string  `db:"type"`
	Longitude float32 `db:"longitude"`
	Latitude  float32 `db:"latitude"`
}

const (
	tableName = "map_points"

	IDСolumnName        = "id"
	NameСolumnName      = "name"
	TypeСolumnName      = "type"
	LongitudeСolumnName = "longitude"
	LatitudeСolumnName  = "latitude"
)
