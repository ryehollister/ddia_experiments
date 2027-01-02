// Package career
package career

import (
	"fmt"
	"sync/atomic"

	"github.com/brianvoe/gofakeit/v7"
)

type CareerGenerator struct {
	fake          *gofakeit.Faker
	maxRegions    int
	userIDSeq     atomic.Uint64
	positionIDSeq atomic.Uint64
}

func NewCareerGenerator(seed uint64, maxRegions int) *CareerGenerator {
	return &CareerGenerator{
		fake:       gofakeit.New(seed),
		maxRegions: maxRegions,
	}
}

func (cg *CareerGenerator) NextUserID() int {
	return int(cg.userIDSeq.Add(1))
}

func (cg *CareerGenerator) NextPositionID() int {
	return int(cg.positionIDSeq.Add(1))
}

func (cg *CareerGenerator) NewRegionRowsCatalog() []RegionRow {
	catalog := make([]RegionRow, cg.maxRegions)

	for i := range cg.maxRegions {
		r := RegionRow{
			ID:         i + 1,
			RegionName: fmt.Sprintf("%s, %s", cg.fake.City(), cg.fake.State()),
		}
		catalog[i] = r
	}

	return catalog
}

func (cg *CareerGenerator) RegionRowPicker(regions []RegionRow) func() RegionRow {
	return func() RegionRow {
		index := cg.fake.Number(1, len(regions)-1)

		return regions[index]
	}
}

func (cg *CareerGenerator) RegionName() string {
	return fmt.Sprintf("%s, %s", cg.fake.City(), cg.fake.State())
}

func (cg *CareerGenerator) PositionsSlice(userID int, count int) []Position {
	p := make([]Position, count)
	for i := range p {
		p[i] = Position{
			JobTitle:     cg.fake.JobTitle(),
			Organization: cg.fake.Company(),
		}
	}

	return p
}

func (cg *CareerGenerator) PositionRowsSlice(userID int, count int) []PositionRow {
	p := make([]PositionRow, count)
	for i := range p {
		p[i] = PositionRow{
			ID:           cg.NextPositionID(),
			UserID:       userID,
			JobTitle:     cg.fake.JobTitle(),
			Organization: cg.fake.Company(),
		}
	}

	return p
}

func (cg *CareerGenerator) DenormalizedUser(regionRowPicker func() RegionRow, opts ...func(*User)) User {
	userID := cg.NextUserID()

	u := User{
		UserID:     userID,
		FirstName:  cg.fake.FirstName(),
		LastName:   cg.fake.LastName(),
		PhotoURL:   fmt.Sprintf("https://cdn.example.test/avatars/%d", userID),
		Headline:   cg.fake.JobTitle(),
		RegionName: regionRowPicker().RegionName,
		Positions:  cg.PositionsSlice(userID, cg.fake.Number(1, 4)),
	}

	for _, opt := range opts {
		opt(&u)
	}

	return u
}

func (cg *CareerGenerator) UserNormalized(regionRowPicker func() RegionRow, opts ...func(*UserNormalized)) UserNormalized {
	userID := cg.NextUserID()

	u := UserNormalized{
		UserID:    userID,
		FirstName: cg.fake.FirstName(),
		LastName:  cg.fake.LastName(),
		PhotoURL:  fmt.Sprintf("https://cdn.example.test/avatars/%d", userID),
		Headline:  cg.fake.JobTitle(),
		Region:    regionRowPicker(),
		Positions: cg.PositionRowsSlice(userID, cg.fake.Number(1, 4)),
	}

	for _, opt := range opts {
		opt(&u)
	}

	return u
}
