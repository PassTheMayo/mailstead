package database

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type IndexDefinition struct {
	Collection  string
	Keys        bson.D
	Unique      bool
	ExpireAfter time.Duration
}

var Indexes = []IndexDefinition{
	{Collection: CollectionUsers, Keys: bson.D{{Key: "username", Value: 1}}, Unique: true},

	{Collection: CollectionSessions, Keys: bson.D{{Key: "subjectID", Value: 1}}},
	{Collection: CollectionSessions, Keys: bson.D{{Key: "expiresAt", Value: 1}}, ExpireAfter: time.Second},

	{Collection: CollectionDomains, Keys: bson.D{{Key: "name", Value: 1}}, Unique: true},

	{Collection: CollectionMailboxes, Keys: bson.D{{Key: "address", Value: 1}}, Unique: true},
	{Collection: CollectionMailboxes, Keys: bson.D{{Key: "domainID", Value: 1}, {Key: "address", Value: 1}}},

	{Collection: CollectionFilters, Keys: bson.D{{Key: "mailboxID", Value: 1}, {Key: "position", Value: 1}}},

	{Collection: CollectionAliases, Keys: bson.D{{Key: "address", Value: 1}}, Unique: true},
	{Collection: CollectionAliases, Keys: bson.D{{Key: "domainID", Value: 1}, {Key: "address", Value: 1}}},

	{Collection: CollectionFolders, Keys: bson.D{{Key: "mailboxID", Value: 1}, {Key: "name", Value: 1}}, Unique: true},
	{Collection: CollectionFolders, Keys: bson.D{{Key: "name", Value: 1}}},

	{Collection: CollectionMessages, Keys: bson.D{{Key: "folderID", Value: 1}, {Key: "uid", Value: 1}}, Unique: true},
	{Collection: CollectionMessages, Keys: bson.D{{Key: "folderID", Value: 1}, {Key: "internalDate", Value: -1}}},
	{Collection: CollectionMessages, Keys: bson.D{{Key: "mailboxID", Value: 1}}},
	{Collection: CollectionMessages, Keys: bson.D{{Key: "dataID", Value: 1}}},

	{Collection: CollectionQueue, Keys: bson.D{{Key: "status", Value: 1}, {Key: "nextAttemptAt", Value: 1}}},
	{Collection: CollectionQueue, Keys: bson.D{{Key: "status", Value: 1}, {Key: "updatedAt", Value: 1}}},
	{Collection: CollectionQueue, Keys: bson.D{{Key: "createdAt", Value: -1}}},
	{Collection: CollectionQueue, Keys: bson.D{{Key: "dataID", Value: 1}}},

	{Collection: CollectionEvents, Keys: bson.D{{Key: "timestamp", Value: 1}}, ExpireAfter: 30 * 24 * time.Hour},
	{Collection: CollectionEvents, Keys: bson.D{{Key: "direction", Value: 1}, {Key: "timestamp", Value: -1}}},

	{Collection: CollectionDomainStats, Keys: bson.D{{Key: "domainID", Value: 1}, {Key: "date", Value: 1}}, Unique: true},

	{Collection: CollectionAPIKeys, Keys: bson.D{{Key: "keyHash", Value: 1}}, Unique: true},
	{Collection: CollectionAPIKeys, Keys: bson.D{{Key: "domainID", Value: 1}, {Key: "createdAt", Value: 1}}},

	{Collection: CollectionZones, Keys: bson.D{{Key: "domainID", Value: 1}, {Key: "name", Value: 1}}},
}
