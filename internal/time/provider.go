package time

import (
	"time"
)

type Provider interface {
	Now() time.Time
	Location() *time.Location
}

type RealProvider struct {
	loc *time.Location
}

func NewRealProvider(loc *time.Location) *RealProvider {
	if loc == nil {
		loc = time.Local
	}
	return &RealProvider{
		loc: loc,
	}
}

func (p *RealProvider) Now() time.Time {
	return time.Now().In(p.loc)
}

func (p *RealProvider) Location() *time.Location {
	return p.loc
}

type FixedProvider struct {
	fixedTime time.Time
	loc       *time.Location
}

func NewFixedProvider(t time.Time, loc *time.Location) *FixedProvider {
	if loc == nil {
		loc = time.Local
	}
	return &FixedProvider{
		fixedTime: t.In(loc),
		loc:       loc,
	}
}

func (p *FixedProvider) Now() time.Time {
	return p.fixedTime
}

func (p *FixedProvider) Location() *time.Location {
	return p.loc
}
