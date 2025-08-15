package time

import (
	"testing"
	"time"
)

func TestRealProvider(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	provider := NewRealProvider(jst)

	if provider.Location() != jst {
		t.Errorf("expected location to be JST, got %v", provider.Location())
	}

	now := provider.Now()
	if now.Location() != jst {
		t.Errorf("expected time location to be JST, got %v", now.Location())
	}

	timeDiff := time.Since(now)
	if timeDiff > time.Second {
		t.Errorf("RealProvider.Now() returned time too far in the past: %v", timeDiff)
	}
}

func TestRealProviderWithNilLocation(t *testing.T) {
	provider := NewRealProvider(nil)

	if provider.Location() != time.Local {
		t.Errorf("expected location to be Local when nil is passed, got %v", provider.Location())
	}
}

func TestFixedProvider(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	fixedTime := time.Date(2025, 8, 15, 10, 0, 0, 0, jst)
	provider := NewFixedProvider(fixedTime, jst)

	if provider.Location() != jst {
		t.Errorf("expected location to be JST, got %v", provider.Location())
	}

	now := provider.Now()
	if !now.Equal(fixedTime) {
		t.Errorf("expected Now() to return %v, got %v", fixedTime, now)
	}

	now2 := provider.Now()
	if !now2.Equal(fixedTime) {
		t.Errorf("expected Now() to always return the same time %v, got %v", fixedTime, now2)
	}
}

func TestFixedProviderWithNilLocation(t *testing.T) {
	fixedTime := time.Date(2025, 8, 15, 10, 0, 0, 0, time.Local)
	provider := NewFixedProvider(fixedTime, nil)

	if provider.Location() != time.Local {
		t.Errorf("expected location to be Local when nil is passed, got %v", provider.Location())
	}
}

func TestFixedProviderLocationConversion(t *testing.T) {
	utc := time.UTC
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	utcTime := time.Date(2025, 8, 15, 0, 0, 0, 0, utc)
	provider := NewFixedProvider(utcTime, jst)

	now := provider.Now()
	if now.Location() != jst {
		t.Errorf("expected Now() to return time in JST, got %v", now.Location())
	}

	expectedJSTTime := utcTime.In(jst)
	if !now.Equal(expectedJSTTime) {
		t.Errorf("expected Now() to return %v, got %v", expectedJSTTime, now)
	}
}
