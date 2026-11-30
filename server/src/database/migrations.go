package database

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Migration changes the stored data from the layout of schema version Version-1 to that of Version
type Migration struct {
	Version     int
	Description string
	Up          func(ctx context.Context, database *mongo.Database) error
}

// Migrations are run in order by Migrate when Mailstead starts on a database an older version used, before the indexes
// are ensured. A new database starts at the latest version, and a database from before migrations existed (v0.2.0 and
// earlier) is at version 0.
//
// To change how data is stored, such as renaming a field or changing what a value means, add a migration numbered one
// past the last. Each migration:
//
//   - works on documents as the previous version stored them, with bson.M rather than the structs in defs.go, which
//     only describe the latest layout;
//   - is safe to run again: one stopped partway, by a crash or a timeout, runs again from the start next time, since
//     MongoDB has no transactions without a replica set;
//   - can drop an index whose keys or options change, which EnsureIndexes then creates again with the new ones;
//   - never changes once released, so a mistake is fixed by another migration.
//
// For example:
//
//	{Version: 1, Description: "Rename the mailbox quota field to storageLimit", Up: func(ctx context.Context, database *mongo.Database) error {
//		_, err := database.Collection(CollectionMailboxes).UpdateMany(ctx, bson.M{"quota": bson.M{"$exists": true}}, bson.M{"$rename": bson.M{"quota": "storageLimit"}})
//
//		return err
//	}},
var Migrations = []Migration{}
