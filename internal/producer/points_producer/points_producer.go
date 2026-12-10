package pointsproducer

type PointsWithRoadsProducer struct {
	address   []string
	topicName string
}

func NewPointsWithRoadsProducer(address []string, topicName string) *PointsWithRoadsProducer {
	return &PointsWithRoadsProducer{
		address:   address,
		topicName: topicName,
	}
}
