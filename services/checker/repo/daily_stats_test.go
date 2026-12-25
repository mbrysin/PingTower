package repo

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type fakeDBExec struct {
	query string
	args  []any
	tag   pgconn.CommandTag
	err   error
	calls int
}

func (f *fakeDBExec) Exec(
	_ context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	f.calls++
	f.query = query
	f.args = args
	return f.tag, f.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestDailyStatsAggregateDay_NormalizesDateToUTC(t *testing.T) {
	db := &fakeDBExec{}
	repo := NewDailyStats(db, testLogger())

	input := time.Date(2025, time.January, 2, 1, 30, 0, 0, time.UTC).
		In(time.FixedZone("UTC-3", -3*60*60))

	err := repo.AggregateDay(context.Background(), input)
	if err != nil {
		t.Fatalf("AggregateDay() error = %v", err)
	}

	if db.calls != 1 {
		t.Fatalf("Exec calls = %d, want 1", db.calls)
	}

	if len(db.args) != 1 {
		t.Fatalf("Exec args = %#v, want exactly one argument", db.args)
	}

	gotDay, ok := db.args[0].(time.Time)
	if !ok {
		t.Fatalf("Exec arg type = %T, want time.Time", db.args[0])
	}

	wantDay := time.Date(2025, time.January, 2, 0, 0, 0, 0, time.UTC)
	if !gotDay.Equal(wantDay) {
		t.Errorf("Exec day = %s, want %s", gotDay, wantDay)
	}
	if gotDay.Location() != time.UTC {
		t.Errorf("Exec day location = %v, want UTC", gotDay.Location())
	}

	for _, fragment := range []string{
		"INSERT INTO daily_stat",
		"ON CONFLICT (site_id, stat_date) DO UPDATE",
	} {
		if !strings.Contains(db.query, fragment) {
			t.Errorf("query does not contain %q", fragment)
		}
	}
}

func TestDailyStatsAggregateDay_ReturnsWrappedExecError(t *testing.T) {
	dbErr := errors.New("database unavailable")
	db := &fakeDBExec{err: dbErr}
	repo := NewDailyStats(db, testLogger())

	day := time.Date(2025, time.January, 2, 12, 0, 0, 0, time.UTC)
	err := repo.AggregateDay(context.Background(), day)

	if !errors.Is(err, dbErr) {
		t.Fatalf("AggregateDay() error = %v, want wrapped database error", err)
	}

	if !strings.Contains(err.Error(), "2025-01-02") {
		t.Errorf("error = %q, want it to include formatted date", err)
	}

	if db.calls != 1 {
		t.Errorf("Exec calls = %d, want 1", db.calls)
	}
}
