package pointsService

import (
	"context"
	"errors"
	"testing"

	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/fortaber/Navigation-system/internal/services/pointsService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type StudentServiceSuite struct {
	suite.Suite
	ctx           context.Context
	pointsStorage *mocks.PointsStorage
	pointsService *PointsService
}

func (s *StudentServiceSuite) SetupTest() {
	s.pointsStorage = mocks.NewPointsStorage(s.T())
	s.ctx = context.Background()
	s.pointsService = NewPointsService(s.ctx, s.pointsStorage)
}

func (s *StudentServiceSuite) TestUpsertSuccess() {
	studentsInfos := []*models.Point{
		{
			ID:   1,
			Name: "Point",
			Type: "test_point",
			Long: 1.0,
			Lati: 2.0,
		},
	}

	s.pointsStorage.EXPECT().UpsertPoints(s.ctx, studentsInfos).Return(nil)

	err := s.pointsService.UpsertPoints(s.ctx, studentsInfos)

	assert.NilError(s.T(), err)

}

func (s *StudentServiceSuite) TestUpsertStorageError() {
	points := []*models.Point{
		{
			ID:   1,
			Name: "Point",
			Type: "test_point",
			Long: 1.0,
			Lati: 2.0,
		},
	}
	wantErr := errors.New("error")

	s.pointsStorage.EXPECT().UpsertPoints(s.ctx, points).Return(wantErr)

	err := s.pointsService.UpsertPoints(s.ctx, points)

	assert.ErrorIs(s.T(), err, wantErr)

}

func (s *StudentServiceSuite) TestUpsertEmptyNameError() {
	points := []*models.Point{
		{
			ID:   1,
			Name: "Point",
			Type: "test_point",
			Long: 1.0,
			Lati: 2.0,
		},
	}

	err := s.pointsService.UpsertPoints(s.ctx, points)

	assert.Check(s.T(), err != nil)

}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(StudentServiceSuite))
}
