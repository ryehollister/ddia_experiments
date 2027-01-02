// Package career
package career

import (
	"math/rand/v2"
	"testing"
)

func BenchmarkGetUserNormalized(b *testing.B) {
	userID := 1
	for b.Loop() {
		_, err := GetUserNormalized(b.Context(), globalPgb, userID)
		userID++
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}

func BenchmarkGetUserDenormalized(b *testing.B) {
	userID := 1
	for b.Loop() {
		_, err := GetUser(b.Context(), globalPgb, userID)
		userID++
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}

func BenchmarkGetUsersInRegionNormalized(b *testing.B) {
	regions, err := GetRegions(b.Context(), globalPgb)
	if err != nil {
		b.Fatalf("unexpected error - %v", err)
	}

	totalRegions := len(regions)

	for b.Loop() {
		randomRegionIndex := rand.IntN(totalRegions)
		region := regions[randomRegionIndex]

		_, err := GetUsersInRegion(b.Context(), globalPgb, region.ID)
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}

func BenchmarkGetUsersInRegionDenormalized(b *testing.B) {
	regions, err := GetRegions(b.Context(), globalPgb)
	if err != nil {
		b.Fatalf("unexpected error - %v", err)
	}

	totalRegions := len(regions)

	for b.Loop() {
		randomRegionIndex := rand.IntN(totalRegions)
		region := regions[randomRegionIndex]

		_, err := GetUsersInRegionDenormalized(b.Context(), globalPgb, region.RegionName)
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}
