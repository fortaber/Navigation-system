package models

type Point struct {
	ID   uint64
	Name string
	Type string
	Long float64
	Lati float64
}

type Road struct {
	ID         uint64
	Length     float64
	PointStart uint64
	PointEnd   uint64
}

type PointWithRoads struct {
	ID             uint64
	Name           string
	Type           string
	Long           float64
	Lati           float64
	ConnectedRoads []Road
}

type Route struct {
	Key    string
	Length float64
	Points []Point
}
