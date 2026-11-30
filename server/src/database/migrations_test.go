package database

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestMigrationsAreValid(t *testing.T) {
	if err := validateMigrations(Migrations); err != nil {
		t.Fatal(err)
	}
}

func TestValidateMigrations(t *testing.T) {
	up := func(context.Context, *mongo.Database) error { return nil }

	cases := map[string]struct {
		migrations []Migration
		valid      bool
	}{
		"none":           {nil, true},
		"in order":       {[]Migration{{1, "First", up}, {2, "Second", up}}, true},
		"starting at 0":  {[]Migration{{0, "First", up}}, false},
		"with a gap":     {[]Migration{{1, "First", up}, {3, "Third", up}}, false},
		"out of order":   {[]Migration{{2, "Second", up}, {1, "First", up}}, false},
		"no description": {[]Migration{{1, "", up}}, false},
		"no function":    {[]Migration{{1, "First", nil}}, false},
	}

	for name, c := range cases {
		if err := validateMigrations(c.migrations); (err == nil) != c.valid {
			t.Errorf("%s: valid is %v, got error %v", name, c.valid, err)
		}
	}
}
