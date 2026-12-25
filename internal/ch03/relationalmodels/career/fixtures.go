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

func (cg *CareerGenerator) Region(opts ...func(*Region)) Region {
	r := Region{
		ID:         cg.fake.Number(1, 500),
		RegionName: fmt.Sprintf("%s, %s", cg.fake.City(), cg.fake.State()),
	}

	for _, opt := range opts {
		opt(&r)
	}

	return r
}

func (cg *CareerGenerator) Education(userID int, opts ...func(*Education)) Education {
	startYear := cg.fake.Number(1980, 2020)
	endYear := startYear + cg.fake.Number(2, 6)

	e := Education{
		UserID:     userID,
		SchoolName: cg.fake.School(),
		StartYear:  startYear,
		EndYear:    endYear,
	}

	for _, opt := range opts {
		opt(&e)
	}

	return e
}

func (cg *CareerGenerator) ContactInfo(userID int, opts ...func(*ContactInfo)) ContactInfo {
	handle := fmt.Sprintf("user-%d", userID)
	kind := cg.fake.RandomString([]string{"github", "gitlab", "sourceforge"})

	c := ContactInfo{
		UserID: userID,
		Type:   kind,
		URL:    fmt.Sprintf("https://%s/example.test/%s", kind, handle),
	}

	for _, opt := range opts {
		opt(&c)
	}

	return c
}

func (cg *CareerGenerator) PositionsSlice(userID int, count int) []Position {
	p := make([]Position, count)
	for i := range p {
		p[i] = Position{
			ID:           cg.NextID(),
			UserID:       userID,
			JobTitle:     cg.fake.JobTitle(),
			Organization: cg.fake.Company(),
		}
	}

	return p
}

func (cg *CareerGenerator) User(opts ...func(*User)) User {
	userID := cg.NextID()

	u := User{
		UserID:      userID,
		FirstName:   cg.fake.FirstName(),
		LastName:    cg.fake.LastName(),
		PhotoURL:    fmt.Sprintf("https://cdn.example.test/avatars/%d", userID),
		Headline:    cg.fake.JobTitle(),
		Region:      cg.Region(),
		Positions:   cg.PositionsSlice(userID, cg.fake.Number(1, 4)),
		Education:   cg.Education(userID),
		ContactInfo: cg.ContactInfo(userID),
	}

	for _, opt := range opts {
		opt(&u)
	}

	return u
}
