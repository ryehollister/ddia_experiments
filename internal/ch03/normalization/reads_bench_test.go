// Package career
package career

import (
	"testing"
)

func BenchmarkNormalizedReads(b *testing.B) {
	userID := 1
	for b.Loop() {
		_, err := GetUser(b.Context(), globalPgb, userID)
		userID++
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}

func BenchmarkDenormalizedReads(b *testing.B) {
	userID := 1
	for b.Loop() {
		_, err := GetUserDenormalized(b.Context(), globalPgb, userID)
		userID++
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}
