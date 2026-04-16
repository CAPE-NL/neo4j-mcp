// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package database

import "context"

type contextKey string

const databaseOverrideKey contextKey = "databaseOverride"

// WithDatabase returns a context with a database override value.
// When set, the database service will use this value instead of the configured default.
func WithDatabase(ctx context.Context, database string) context.Context {
	return context.WithValue(ctx, databaseOverrideKey, database)
}

// GetDatabaseOverride retrieves the database override from the context, if set.
func GetDatabaseOverride(ctx context.Context) (string, bool) {
	db, ok := ctx.Value(databaseOverrideKey).(string)
	return db, ok && db != ""
}
