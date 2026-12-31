// Package career
package career

import (
	"fmt"
	"sync/atomic"

	"github.com/brianvoe/gofakeit/v7"
)

type CareerGenerator struct {
	fake *gofakeit.Faker
	seq  atomic.Uint64
}

func NewCareerGenerator(seed uint64) *CareerGenerator {
	return &CareerGenerator{
		fake: gofakeit.New(seed),
	}
}

func (cg *CareerGenerator) NextID() int {
	return int(cg.seq.Add(1))
}

func (cg *CareerGenerator) RegionName() string {
	return fmt.Sprintf("%s, %s", cg.fake.City(), cg.fake.State())
}

func (cg *CareerGenerator) RegionRow(opts ...func(*RegionRow)) RegionRow {
	r := RegionRow{
		ID:         cg.fake.Number(1, 500),
		RegionName: fmt.Sprintf("%s, %s", cg.fake.City(), cg.fake.State()),
	}

	for _, opt := range opts {
		opt(&r)
	}

	return r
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
			ID:           cg.NextID(),
			UserID:       userID,
			JobTitle:     cg.fake.JobTitle(),
			Organization: cg.fake.Company(),
		}
	}

	return p
}

func (cg *CareerGenerator) UserDenormalized(opts ...func(*User)) User {
	userID := cg.NextID()

	u := User{
		UserID:     userID,
		FirstName:  cg.fake.FirstName(),
		LastName:   cg.fake.LastName(),
		PhotoURL:   fmt.Sprintf("https://cdn.example.test/avatars/%d", userID),
		Headline:   cg.fake.JobTitle(),
		RegionName: cg.RegionName(),
		Positions:  cg.PositionsSlice(userID, cg.fake.Number(1, 4)),
	}

	for _, opt := range opts {
		opt(&u)
	}

	return u
}

func (cg *CareerGenerator) NormalizedUser(opts ...func(*NormalizedUser)) NormalizedUser {
	userID := cg.NextID()

	u := NormalizedUser{
		UserID:    userID,
		FirstName: cg.fake.FirstName(),
		LastName:  cg.fake.LastName(),
		PhotoURL:  fmt.Sprintf("https://cdn.example.test/avatars/%d", userID),
		Headline:  cg.fake.JobTitle(),
		Region:    cg.RegionRow(),
		Positions: cg.PositionRowsSlice(userID, cg.fake.Number(1, 4)),
	}

	for _, opt := range opts {
		opt(&u)
	}

	return u
}
