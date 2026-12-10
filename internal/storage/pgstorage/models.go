package pgstorage

type Point struct {
	ID   uint64  `db:"id"`
	Name string  `db:"name"`
	Type string  `db:"type"`
	Lati float64 `db:"latitude"`
	Long float64 `db:"longitude"`
}

type Road struct {
	ID         uint64  `db:"id"`
	Length     float64 `db:"length"`
	PointStart uint64  `db:"point_start"`
	PointEnd   uint64  `db:"point_end"`
}

var points = struct {
	tableName           string
	idColumnName        string
	nameColumnName      string
	typeColumnName      string
	latitudeColumnName  string
	longitudeColumnName string
}{
	tableName:           "points",
	idColumnName:        "id",
	nameColumnName:      "name",
	typeColumnName:      "type",
	latitudeColumnName:  "latitude",
	longitudeColumnName: "longitude",
}

var roads = struct {
	tableName            string
	idColumnName         string
	lengthColumnName     string
	pointStartColumnName string
	pointEndColumnName   string
}{
	tableName:            "roads",
	idColumnName:         "id",
	lengthColumnName:     "length",
	pointStartColumnName: "point_start",
	pointEndColumnName:   "point_end",
}
