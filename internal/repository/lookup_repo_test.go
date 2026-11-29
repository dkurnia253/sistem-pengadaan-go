package repository

import "testing"

func TestLookupPatternEscapesSQLWildcards(t *testing.T) {
	pattern := lookupPattern("abc%_!")
	if pattern != "%abc!%!_!!%" {
		t.Fatalf("unexpected lookup pattern: %q", pattern)
	}
}
