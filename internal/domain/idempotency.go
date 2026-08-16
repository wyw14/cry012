package domain

import "strings"

func IdempotencyScope(projectID, actorID, operation, key string) string {
	parts := []string{projectID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
