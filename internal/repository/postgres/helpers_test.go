//go:build integration

package postgres_test

import "github.com/google/uuid"

// nonExistentUUID returns a valid UUID that is guaranteed not to exist in test data.
func nonExistentUUID() uuid.UUID {
	return uuid.MustParse("00000000-0000-0000-0000-000000000000")
}
