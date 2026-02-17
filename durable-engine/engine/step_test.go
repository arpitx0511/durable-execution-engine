package engine

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestMemoization(t *testing.T) {

	db, _ := sql.Open("sqlite", ":memory:")
	InitDB(db)

	ctx := NewContext("test", db)

	count := 0

	fn := func() (int, error) {
		count++
		return 42, nil
	}

	Step(ctx, "test", fn)
	Step(ctx, "test", fn)

	if count != 1 {
		t.Fatalf("expected function to run once, ran %d times", count)
	}
}
