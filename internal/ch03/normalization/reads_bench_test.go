// Package career
package career

import (
	"math/rand/v2"
	"testing"
)

func BenchmarkGetUserNormalized(b *testing.B) {
	for b.Loop() {
		userID := rand.IntN(UserCount) + 1

		u, err := GetUserNormalized(b.Context(), globalPgb, userID)

		if userID != u.UserID {
			b.Fatalf("userID does not match %d - %d", userID, u.UserID)
		}

		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}

func BenchmarkGetUserDenormalized(b *testing.B) {
	for b.Loop() {
		userID := rand.IntN(UserCount) + 1

		u, err := GetUserDenormalized(b.Context(), globalPgb, userID)
		if userID != u.UserID {
			b.Fatalf("userID does not match: %d - %d", userID, u.UserID)
		}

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

		users, err := GetUsersInRegion(b.Context(), globalPgb, region.ID)

		if len(users) > 0 && users[0].RegionName != region.RegionName {
			b.Fatalf("regionName does not match: %s - %s", region.RegionName, users[0].RegionName)
		}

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

		users, err := GetUsersInRegionDenormalized(b.Context(), globalPgb, region.RegionName)

		if len(users) > 0 && users[0].RegionName != region.RegionName {
			b.Fatalf("regionName does not match: %s - %s", region.RegionName, users[0].RegionName)
		}

		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}
