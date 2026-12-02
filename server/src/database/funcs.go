package database

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	queryTimeout = 10 * time.Second

	// dataTimeout is longer than queryTimeout, since message data can be tens of megabytes
	dataTimeout = time.Minute

	// migrationTimeout is how long one migration can take, which may go through every stored message
	migrationTimeout = time.Hour

	// schemaID is the ID of the SchemaDocument
	schemaID = "schema"
)

type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	data     *mongo.GridFSBucket
}

func New() *MongoDB {
	return &MongoDB{}
}

// NewID returns a random ID for a new document
func NewID() string {
	data := make([]byte, 12)

	if _, err := rand.Read(data); err != nil {
		panic(err)
	}

	return hex.EncodeToString(data)
}

func (c *MongoDB) Connect(uri, database string) error {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second))

	if err != nil {
		return err
	}

	// The setup wizard connects again when a later step fails, so an earlier connection is closed first
	if c.client != nil {
		c.Close()
	}

	c.client = client
	c.database = client.Database(database)
	c.data = c.database.GridFSBucket(options.GridFSBucket().SetName(BucketMessageData))

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	return client.Ping(ctx, nil)
}

// TestConnection checks that a database can be connected to and read, for the setup wizard to test the details it
// was given before saving them
func TestConnection(uri, database string) error {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second))

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()
	defer client.Disconnect(ctx)

	if err = client.Ping(ctx, nil); err != nil {
		return err
	}

	_, err = client.Database(database).ListCollectionNames(ctx, bson.M{})

	return err
}

func (c *MongoDB) InsertOne(collection string, document any) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	_, err := c.database.Collection(collection).InsertOne(ctx, document)

	return err
}

func (c *MongoDB) InsertMany(collection string, documents []any) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	_, err := c.database.Collection(collection).InsertMany(ctx, documents)

	return err
}

// UpdateOne updates the first document matching filter and reports whether one matched
func (c *MongoDB) UpdateOne(collection string, filter, update bson.M, opts ...options.Lister[options.UpdateOneOptions]) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	result, err := c.database.Collection(collection).UpdateOne(ctx, filter, update, opts...)

	if err != nil {
		return false, err
	}

	return result.MatchedCount > 0, nil
}

func (c *MongoDB) UpdateMany(collection string, filter, update bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	_, err := c.database.Collection(collection).UpdateMany(ctx, filter, update)

	return err
}

// DeleteOne deletes the first document matching filter and reports whether one did
func (c *MongoDB) DeleteOne(collection string, filter bson.M) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	result, err := c.database.Collection(collection).DeleteOne(ctx, filter)

	if err != nil {
		return false, err
	}

	return result.DeletedCount > 0, nil
}

func (c *MongoDB) DeleteMany(collection string, filter bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	_, err := c.database.Collection(collection).DeleteMany(ctx, filter)

	return err
}

func (c *MongoDB) Count(collection string, filter bson.M) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	return c.database.Collection(collection).CountDocuments(ctx, filter)
}

// Distinct returns the distinct values of a field among the documents matching filter
func (c *MongoDB) Distinct(collection, field string, filter bson.M) ([]bson.RawValue, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	result := c.database.Collection(collection).Distinct(ctx, field, filter)

	if err := result.Err(); err != nil {
		return nil, err
	}

	array, err := result.Raw()

	if err != nil {
		return nil, err
	}

	return array.Values()
}

// Aggregate runs a pipeline and decodes its results into out, a pointer to a slice
func (c *MongoDB) Aggregate(collection string, pipeline bson.A, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	cur, err := c.database.Collection(collection).Aggregate(ctx, pipeline)

	if err != nil {
		return err
	}

	return cur.All(ctx, out)
}

// AllocateUIDs takes the next count UIDs of a folder, for messages being added to it, and returns the first
func (c *MongoDB) AllocateUIDs(folderID string, count int) (uint32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	var folder FolderDocument

	err := c.database.Collection(CollectionFolders).FindOneAndUpdate(
		ctx,
		bson.M{"_id": folderID},
		bson.M{"$inc": bson.M{"uidNext": count}},
		options.FindOneAndUpdate().SetReturnDocument(options.Before),
	).Decode(&folder)

	if err != nil {
		return 0, err
	}

	return folder.UIDNext, nil
}

// ClaimQueueItem marks the next due queue item as being sent and returns it, or nil when none is due. The claim
// pushes its next attempt into the future, so an item claimed by a process that stops is tried again later.
func (c *MongoDB) ClaimQueueItem(now time.Time, lease time.Duration) (*QueueDocument, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	var item QueueDocument

	err := c.database.Collection(CollectionQueue).FindOneAndUpdate(
		ctx,
		bson.M{
			"status":        bson.M{"$in": bson.A{QueueStatusQueued, QueueStatusSending}},
			"nextAttemptAt": bson.M{"$lte": now},
		},
		bson.M{
			"$set": bson.M{"status": QueueStatusSending, "nextAttemptAt": now.Add(lease), "updatedAt": now},
			"$inc": bson.M{"attempts": 1},
		},
		options.FindOneAndUpdate().SetSort(bson.D{{Key: "nextAttemptAt", Value: 1}}).SetReturnDocument(options.After),
	).Decode(&item)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}

		return nil, err
	}

	return &item, nil
}

// IncrementStats adds to the counters of today's stats document
func (c *MongoDB) IncrementStats(counters bson.M) error {
	_, err := c.UpdateOne(
		CollectionStats,
		bson.M{"_id": time.Now().UTC().Format(time.DateOnly)},
		bson.M{"$inc": counters},
		options.UpdateOne().SetUpsert(true),
	)

	return err
}

// IncrementDomainStats adds to the counters of a domain's stats document for today
func (c *MongoDB) IncrementDomainStats(domainID string, counters bson.M) error {
	_, err := c.UpdateOne(
		CollectionDomainStats,
		bson.M{"domainID": domainID, "date": time.Now().UTC().Format(time.DateOnly)},
		bson.M{"$inc": counters, "$setOnInsert": bson.M{"_id": NewID()}},
		options.UpdateOne().SetUpsert(true),
	)

	return err
}

// UploadData stores raw message data and returns its ID
func (c *MongoDB) UploadData(data []byte) (bson.ObjectID, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dataTimeout)

	defer cancel()

	return c.data.UploadFromStream(ctx, "message.eml", bytes.NewReader(data))
}

// ReadData returns raw message data stored with UploadData
func (c *MongoDB) ReadData(id bson.ObjectID) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dataTimeout)

	defer cancel()

	var buffer bytes.Buffer

	if _, err := c.data.DownloadToStream(ctx, id, &buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// DeleteData deletes raw message data, ignoring data that is already gone
func (c *MongoDB) DeleteData(id bson.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), dataTimeout)

	defer cancel()

	if err := c.data.Delete(ctx, id); err != nil && !errors.Is(err, mongo.ErrFileNotFound) {
		return err
	}

	return nil
}

func findOne[T any](c *MongoDB, collection string, filter bson.M, opts ...options.Lister[options.FindOneOptions]) (*T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	var result T

	if err := c.database.Collection(collection).FindOne(ctx, filter, opts...).Decode(&result); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}

		return nil, err
	}

	return &result, nil
}

func findMany[T any](c *MongoDB, collection string, filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	cur, err := c.database.Collection(collection).Find(ctx, filter, opts...)

	if err != nil {
		return nil, err
	}

	result := make([]*T, 0)

	if err = cur.All(ctx, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *MongoDB) FindOneUser(filter bson.M) (*UserDocument, error) {
	return findOne[UserDocument](c, CollectionUsers, filter)
}

func (c *MongoDB) FindManyUsers(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*UserDocument, error) {
	return findMany[UserDocument](c, CollectionUsers, filter, opts...)
}

func (c *MongoDB) FindOneSession(filter bson.M) (*SessionDocument, error) {
	return findOne[SessionDocument](c, CollectionSessions, filter)
}

func (c *MongoDB) FindOneDomain(filter bson.M) (*DomainDocument, error) {
	return findOne[DomainDocument](c, CollectionDomains, filter)
}

func (c *MongoDB) FindManyDomains(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*DomainDocument, error) {
	return findMany[DomainDocument](c, CollectionDomains, filter, opts...)
}

func (c *MongoDB) FindOneMailbox(filter bson.M) (*MailboxDocument, error) {
	return findOne[MailboxDocument](c, CollectionMailboxes, filter)
}

func (c *MongoDB) FindManyMailboxes(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*MailboxDocument, error) {
	return findMany[MailboxDocument](c, CollectionMailboxes, filter, opts...)
}

func (c *MongoDB) FindOneFilter(filter bson.M) (*FilterDocument, error) {
	return findOne[FilterDocument](c, CollectionFilters, filter)
}

func (c *MongoDB) FindManyFilters(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*FilterDocument, error) {
	return findMany[FilterDocument](c, CollectionFilters, filter, opts...)
}

func (c *MongoDB) FindOneAlias(filter bson.M) (*AliasDocument, error) {
	return findOne[AliasDocument](c, CollectionAliases, filter)
}

func (c *MongoDB) FindManyAliases(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*AliasDocument, error) {
	return findMany[AliasDocument](c, CollectionAliases, filter, opts...)
}

func (c *MongoDB) FindOneFolder(filter bson.M) (*FolderDocument, error) {
	return findOne[FolderDocument](c, CollectionFolders, filter)
}

func (c *MongoDB) FindManyFolders(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*FolderDocument, error) {
	return findMany[FolderDocument](c, CollectionFolders, filter, opts...)
}

func (c *MongoDB) FindOneMessage(filter bson.M, opts ...options.Lister[options.FindOneOptions]) (*MessageDocument, error) {
	return findOne[MessageDocument](c, CollectionMessages, filter, opts...)
}

func (c *MongoDB) FindManyMessages(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*MessageDocument, error) {
	return findMany[MessageDocument](c, CollectionMessages, filter, opts...)
}

func (c *MongoDB) FindOneQueueItem(filter bson.M) (*QueueDocument, error) {
	return findOne[QueueDocument](c, CollectionQueue, filter)
}

func (c *MongoDB) FindManyQueueItems(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*QueueDocument, error) {
	return findMany[QueueDocument](c, CollectionQueue, filter, opts...)
}

func (c *MongoDB) FindManyEvents(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*EventDocument, error) {
	return findMany[EventDocument](c, CollectionEvents, filter, opts...)
}

func (c *MongoDB) FindManyStats(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*StatsDocument, error) {
	return findMany[StatsDocument](c, CollectionStats, filter, opts...)
}

func (c *MongoDB) FindManyDomainStats(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*DomainStatsDocument, error) {
	return findMany[DomainStatsDocument](c, CollectionDomainStats, filter, opts...)
}

func (c *MongoDB) FindOneAPIKey(filter bson.M) (*APIKeyDocument, error) {
	return findOne[APIKeyDocument](c, CollectionAPIKeys, filter)
}

func (c *MongoDB) FindManyAPIKeys(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*APIKeyDocument, error) {
	return findMany[APIKeyDocument](c, CollectionAPIKeys, filter, opts...)
}

func (c *MongoDB) FindOneZone(filter bson.M) (*ZoneDocument, error) {
	return findOne[ZoneDocument](c, CollectionZones, filter)
}

func (c *MongoDB) FindManyZones(filter bson.M, opts ...options.Lister[options.FindOptions]) ([]*ZoneDocument, error) {
	return findMany[ZoneDocument](c, CollectionZones, filter, opts...)
}

// EnsureIndexes creates the indexes in Indexes, which MongoDB skips when they already exist
func (c *MongoDB) EnsureIndexes() error {
	for _, index := range Indexes {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)

		model := mongo.IndexModel{Keys: index.Keys, Options: options.Index()}

		if index.Unique {
			model.Options.SetUnique(true)
		}

		if index.ExpireAfter > 0 {
			model.Options.SetExpireAfterSeconds(int32(index.ExpireAfter.Seconds()))
		}

		_, err := c.database.Collection(index.Collection).Indexes().CreateOne(ctx, model)

		cancel()

		if err != nil {
			return err
		}
	}

	return nil
}

// Migrate brings the database to the latest schema version by running the Migrations it has not had, in order. A new,
// empty database is recorded at the latest version straight away. A database a newer version of Mailstead has already
// migrated is refused, since this version could misread or damage data in a layout it does not know.
func (c *MongoDB) Migrate(appVersion string) error {
	if err := validateMigrations(Migrations); err != nil {
		return err
	}

	latest := len(Migrations)
	schema, err := findOne[SchemaDocument](c, CollectionSchema, bson.M{"_id": schemaID})

	if err != nil {
		return err
	}

	current := 0

	if schema != nil {
		current = schema.Version
	} else {
		empty, err := c.isEmpty()

		if err != nil {
			return err
		}

		// Nothing is stored in a new database yet, so it already has the latest layout
		if empty {
			current = latest
		}
	}

	if current > latest {
		return fmt.Errorf("Mailstead %s moved this database to schema version %d, but this version only knows up to %d: install %s or later again, or restore the backup taken before upgrading", schema.AppVersion, current, latest, schema.AppVersion)
	}

	if schema != nil && current == latest {
		return nil
	}

	for _, migration := range Migrations[current:] {
		slog.Info("Migrating the database", slog.Int("version", migration.Version), slog.String("migration", migration.Description))

		ctx, cancel := context.WithTimeout(context.Background(), migrationTimeout)
		err = migration.Up(ctx, c.database)
		cancel()

		if err != nil {
			return fmt.Errorf("migration %d (%s) failed: %w", migration.Version, migration.Description, err)
		}

		if err = c.setSchemaVersion(migration.Version-1, migration.Version, appVersion); err != nil {
			return err
		}
	}

	if current == latest {
		return c.setSchemaVersion(latest, latest, appVersion)
	}

	slog.Info("The database is migrated", slog.Int("version", latest))

	return nil
}

// validateMigrations checks that migrations are numbered 1, 2, 3 and so on, each with a description and a function
func validateMigrations(migrations []Migration) error {
	for i, migration := range migrations {
		if migration.Version != i+1 {
			return fmt.Errorf("migration %d is numbered %d, but migrations must be numbered 1, 2, 3 and so on", i+1, migration.Version)
		}

		if len(migration.Description) < 1 || migration.Up == nil {
			return fmt.Errorf("migration %d needs a description and an Up function", migration.Version)
		}
	}

	return nil
}

// setSchemaVersion records that the database moved from schema version from to version to, failing when it is not at
// from anymore, such as when another Mailstead using the same database migrated it at the same time. A database
// without a SchemaDocument is at version 0, or new.
func (c *MongoDB) setSchemaVersion(from, to int, appVersion string) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	_, err := c.database.Collection(CollectionSchema).UpdateOne(
		ctx,
		bson.M{"_id": schemaID, "version": from},
		bson.M{"$set": bson.M{"version": to, "appVersion": appVersion, "updatedAt": time.Now()}},
		options.UpdateOne().SetUpsert(true),
	)

	if mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("the database's schema version changed while migrating it from %d to %d: is another Mailstead using the same database?", from, to)
	}

	return err
}

// isEmpty tells whether the database has no collections yet, as when it is new
func (c *MongoDB) isEmpty() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	names, err := c.database.ListCollectionNames(ctx, bson.M{})

	if err != nil {
		return false, err
	}

	return !slices.ContainsFunc(names, func(name string) bool { return !strings.HasPrefix(name, "system.") }), nil
}

func (c *MongoDB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)

	defer cancel()

	return c.client.Disconnect(ctx)
}
