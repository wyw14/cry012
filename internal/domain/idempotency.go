package domain

import "strings"

func IdempotencyScope(projectID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
