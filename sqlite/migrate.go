package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// migrations is every schema change ever made to an existing database,
// applied in order after brand-new-database creation. schema.sql is always
// the current full shape (what a fresh database gets via CREATE TABLE IF NOT
// EXISTS) — an entry here exists only to bring an already-existing database
// up to match it. Append, never edit or remove past entries.
var migrations = []string{
	// 1: sessions.tags — comma-joined tag filter, added alongside topic/part.
	`ALTER TABLE sessions ADD COLUMN tags TEXT;`,
	// 2: sessions.unanswered — restrict pool to never-attempted questions.
	`ALTER TABLE sessions ADD COLUMN unanswered BOOLEAN NOT NULL DEFAULT FALSE;`,
	// 3: attempts.score — fraction of a multi-part (Part B sq/bq) question's
	// blanks answered correctly, so those questions can be graded per-blank
	// instead of all-or-nothing. Backfilled from the existing boolean so old
	// rows (all of them single-part at the time) stay consistent.
	`ALTER TABLE attempts ADD COLUMN score REAL NOT NULL DEFAULT 1.0;
	 UPDATE attempts SET score = CASE WHEN correct THEN 1.0 ELSE 0.0 END;`,
	// 4: attempts.assisted - answered after running an option against the
	// stem examples (generated questions), so it stays out of accuracy and
	// the review queue.
	`ALTER TABLE attempts ADD COLUMN assisted BOOLEAN NOT NULL DEFAULT FALSE;`,
	// 5: question_reports - questions reported as broken during practice.
	`CREATE TABLE IF NOT EXISTS question_reports (
	   question_id TEXT PRIMARY KEY,
	   reason      TEXT NOT NULL,
	   created_at  TIMESTAMP NOT NULL
	 );`,
	// 6: sessions.source - real or generated questions; a session never
	// mixes them.
	`ALTER TABLE sessions ADD COLUMN source TEXT NOT NULL DEFAULT 'real';`,
	// 7: ignored_questions - questions never to be asked again.
	`CREATE TABLE IF NOT EXISTS ignored_questions (
	   question_id TEXT PRIMARY KEY,
	   created_at  TIMESTAMP NOT NULL
	 );`,
}

// migrate brings db up to the latest schema. Tracked via SQLite's built-in
// PRAGMA user_version (no extra table needed) — but that pragma defaults to
// 0 on both a brand-new database and a pre-migrations database that's never
// had it set, so the two cases are told apart by whether the sessions table
// already existed before schema.sql ran: a brand-new database is created
// already in the latest shape (schema.sql), so it's stamped straight to
// len(migrations) without running any of them; an existing one runs
// whichever migrations are still pending.
func migrate(ctx context.Context, db *sql.DB, sessionsTableExisted bool) error {
	var version int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version;`).Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}

	if !sessionsTableExisted {
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d;`, len(migrations))); err != nil {
			return fmt.Errorf("stamp new database as up to date: %w", err)
		}
		return nil
	}

	for i := version; i < len(migrations); i++ {
		if _, err := db.ExecContext(ctx, migrations[i]); err != nil {
			return fmt.Errorf("apply migration %d: %w", i+1, err)
		}
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d;`, i+1)); err != nil {
			return fmt.Errorf("record migration %d: %w", i+1, err)
		}
	}
	return nil
}

// tableExists reports whether name is a table in db.
func tableExists(ctx context.Context, db *sql.DB, name string) (bool, error) {
	var dummy int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?;`, name).Scan(&dummy)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
