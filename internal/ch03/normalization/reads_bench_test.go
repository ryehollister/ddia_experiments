// Package career
package career

import "testing"

func BenchmarkNormalizedReads(b *testing.B) {
	for b.Loop() {
		_, err := GetUser(b.Context(), pgb, 1)
		if err != nil {
			b.Fatalf("unexpected error - %v", err)
		}
	}
}
