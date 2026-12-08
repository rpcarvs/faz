package db

import (
	"fmt"
	"strings"
	"testing"
)

// TestMigrateAddsOptionalSDDAssociationsToLegacyIssues verifies upgrades preserve existing issue state.
func TestMigrateAddsOptionalSDDAssociationsToLegacyIssues(t *testing.T) {
	dbPath := t.TempDir() + "/legacy.db"
	sqlDB, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	if _, err := sqlDB.Exec(`CREATE TABLE issues (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		public_id TEXT,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		type TEXT NOT NULL,
		priority INTEGER NOT NULL DEFAULT 2,
		status TEXT NOT NULL DEFAULT 'open',
		claimed_at DATETIME,
		claim_expires_at DATETIME,
		parent_id INTEGER,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		closed_at DATETIME
	)`); err != nil {
		t.Fatalf("create legacy issues table: %v", err)
	}
	if _, err := sqlDB.Exec(`CREATE TABLE dependencies (issue_id INTEGER NOT NULL, depends_on_id INTEGER NOT NULL)`); err != nil {
		t.Fatalf("create legacy dependencies table: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO issues(id, public_id, title, type, status, claimed_at, claim_expires_at, created_at, updated_at) VALUES(1, 'faz-legacy', 'parent', 'epic', 'in_progress', '2026-01-01', '2026-01-02', '2025-01-01', '2025-01-02')`); err != nil {
		t.Fatalf("insert legacy parent: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO issues(id, title, type, parent_id) VALUES(2, 'child', 'task', 1)`); err != nil {
		t.Fatalf("insert legacy child: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO dependencies(issue_id, depends_on_id) VALUES(2, 1)`); err != nil {
		t.Fatalf("insert legacy dependency: %v", err)
	}

	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("migrate legacy database: %v", err)
	}
	var publicID string
	var planID, workID *string
	var parentID *int64
	if err := sqlDB.QueryRow(`SELECT public_id, plan_id, work_id, parent_id FROM issues WHERE id = 2`).Scan(&publicID, &planID, &workID, &parentID); err != nil {
		t.Fatalf("read migrated child: %v", err)
	}
	if publicID != "legacy-2" || parentID == nil || *parentID != 1 {
		t.Fatalf("migrated child = public_id %q, parent_id %v", publicID, parentID)
	}
	if planID != nil || workID != nil {
		t.Fatalf("optional associations = (%v, %v), want NULL values", planID, workID)
	}
	if _, err := sqlDB.Exec(`UPDATE issues SET plan_id = 'PLAN01', work_id = 'W01' WHERE id = 2`); err != nil {
		t.Fatalf("set migrated associations: %v", err)
	}
	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
	if err := sqlDB.QueryRow(`SELECT plan_id, work_id FROM issues WHERE id = 2`).Scan(&planID, &workID); err != nil {
		t.Fatalf("read repeated migration associations: %v", err)
	}
	if planID == nil || *planID != "PLAN01" || workID == nil || *workID != "W01" {
		t.Fatalf("repeat migration associations = (%v, %v)", planID, workID)
	}
	var claimedAt, claimExpiresAt *string
	if err := sqlDB.QueryRow(`SELECT claimed_at, claim_expires_at FROM issues WHERE id = 1`).Scan(&claimedAt, &claimExpiresAt); err != nil {
		t.Fatalf("read migrated claims: %v", err)
	}
	if claimedAt == nil || claimExpiresAt == nil {
		t.Fatalf("legacy claims were not preserved")
	}
	var createdAt, updatedAt string
	if err := sqlDB.QueryRow(`SELECT created_at, updated_at FROM issues WHERE id = 1`).Scan(&createdAt, &updatedAt); err != nil {
		t.Fatalf("read migrated timestamps: %v", err)
	}
	if !strings.HasPrefix(createdAt, "2025-01-01") || !strings.HasPrefix(updatedAt, "2025-01-02") {
		t.Fatalf("legacy timestamps = (%q, %q)", createdAt, updatedAt)
	}
	var dependencyCount int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM dependencies WHERE issue_id = 2 AND depends_on_id = 1`).Scan(&dependencyCount); err != nil {
		t.Fatalf("read migrated dependency: %v", err)
	}
	if dependencyCount != 1 {
		t.Fatalf("legacy dependency count = %d, want 1", dependencyCount)
	}

	for _, indexName := range []string{"idx_issues_work_id", "idx_issues_plan_work_id"} {
		var unique int
		if err := sqlDB.QueryRow(`SELECT "unique" FROM pragma_index_list('issues') WHERE name = ?`, indexName).Scan(&unique); err != nil {
			t.Fatalf("inspect %s: %v", indexName, err)
		}
		if unique != 0 {
			t.Fatalf("%s must be nonunique", indexName)
		}
	}
}

// TestMigrateAddsHoldColumnsToVersionOneDatabase verifies the v1 to v2 upgrade keeps data and adds empty holds.
func TestMigrateAddsHoldColumnsToVersionOneDatabase(t *testing.T) {
	sqlDB, err := Open(t.TempDir() + "/v1.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	statements := []string{
		`CREATE TABLE issues (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			public_id TEXT UNIQUE,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			type TEXT NOT NULL,
			priority INTEGER NOT NULL DEFAULT 2,
			status TEXT NOT NULL DEFAULT 'open',
			claimed_at DATETIME,
			claim_expires_at DATETIME,
			parent_id INTEGER,
			plan_id TEXT,
			work_id TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			closed_at DATETIME
		)`,
		`CREATE TABLE dependencies (issue_id INTEGER NOT NULL, depends_on_id INTEGER NOT NULL)`,
		`INSERT INTO issues(id, public_id, title, type, plan_id, work_id) VALUES(1, 'faz-v1aa', 'epic', 'epic', 'PLAN01', 'W01')`,
		`INSERT INTO issues(id, public_id, title, type, parent_id, status) VALUES(2, 'faz-v1aa.1', 'child', 'task', 1, 'closed')`,
		`INSERT INTO dependencies(issue_id, depends_on_id) VALUES(2, 1)`,
		`PRAGMA user_version = 1`,
	}
	for _, stmt := range statements {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("prepare v1 database: %v", err)
		}
	}

	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("migrate v1 database: %v", err)
	}
	assertSchemaVersion(t, sqlDB, schemaVersion)

	rows, err := sqlDB.Query(`SELECT public_id, status, plan_id, work_id, held_at, hold_reason FROM issues ORDER BY id`)
	if err != nil {
		t.Fatalf("read migrated issues: %v", err)
	}
	defer func() { _ = rows.Close() }()
	got := make([]string, 0, 2)
	for rows.Next() {
		var publicID, status string
		var planID, workID, heldAt, holdReason *string
		if err := rows.Scan(&publicID, &status, &planID, &workID, &heldAt, &holdReason); err != nil {
			t.Fatalf("scan migrated issue: %v", err)
		}
		if heldAt != nil || holdReason != nil {
			t.Fatalf("%s hold = (%v, %v), want NULL values", publicID, heldAt, holdReason)
		}
		got = append(got, publicID+":"+status+":"+stringOrNull(planID)+":"+stringOrNull(workID))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate migrated issues: %v", err)
	}
	want := "faz-v1aa:open:PLAN01:W01,faz-v1aa.1:closed:NULL:NULL"
	if strings.Join(got, ",") != want {
		t.Fatalf("migrated issues = %q, want %q", strings.Join(got, ","), want)
	}
	var dependencyCount int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM dependencies WHERE issue_id = 2 AND depends_on_id = 1`).Scan(&dependencyCount); err != nil {
		t.Fatalf("read migrated dependency: %v", err)
	}
	if dependencyCount != 1 {
		t.Fatalf("dependency count = %d, want 1", dependencyCount)
	}

	fresh, err := Open(t.TempDir() + "/fresh.db")
	if err != nil {
		t.Fatalf("open fresh database: %v", err)
	}
	defer func() { _ = fresh.Close() }()
	if err := Migrate(fresh); err != nil {
		t.Fatalf("migrate fresh database: %v", err)
	}
	for _, column := range []string{"held_at", "hold_reason"} {
		if !issueColumnExists(t, fresh, column) {
			t.Fatalf("fresh database lacks %s column", column)
		}
	}
}

// TestMigrateAddsCloseReasonToVersionTwoDatabase verifies the v2 to v3 upgrade keeps data and adds an empty close reason.
func TestMigrateAddsCloseReasonToVersionTwoDatabase(t *testing.T) {
	sqlDB, err := Open(t.TempDir() + "/v2.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = sqlDB.Close() }()

	statements := []string{
		`CREATE TABLE issues (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			public_id TEXT UNIQUE,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			type TEXT NOT NULL,
			priority INTEGER NOT NULL DEFAULT 2,
			status TEXT NOT NULL DEFAULT 'open',
			claimed_at DATETIME,
			claim_expires_at DATETIME,
			parent_id INTEGER,
			plan_id TEXT,
			work_id TEXT,
			held_at DATETIME,
			hold_reason TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			closed_at DATETIME
		)`,
		`CREATE TABLE dependencies (issue_id INTEGER NOT NULL, depends_on_id INTEGER NOT NULL)`,
		`INSERT INTO issues(id, public_id, title, description, type, held_at, hold_reason) VALUES(1, 'faz-v2aa', 'held', 'keep me', 'task', '2026-01-01', 'later')`,
		`INSERT INTO issues(id, public_id, title, type, status, closed_at) VALUES(2, 'faz-v2bb', 'done', 'task', 'closed', '2026-01-02')`,
		`PRAGMA user_version = 2`,
	}
	for _, stmt := range statements {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("prepare v2 database: %v", err)
		}
	}

	if err := Migrate(sqlDB); err != nil {
		t.Fatalf("migrate v2 database: %v", err)
	}
	assertSchemaVersion(t, sqlDB, schemaVersion)

	rows, err := sqlDB.Query(`SELECT public_id, description, status, hold_reason, closed_at IS NOT NULL, close_reason FROM issues ORDER BY id`)
	if err != nil {
		t.Fatalf("read migrated issues: %v", err)
	}
	defer func() { _ = rows.Close() }()
	got := make([]string, 0, 2)
	for rows.Next() {
		var publicID, description, status string
		var holdReason, closeReason *string
		var hasClosedAt bool
		if err := rows.Scan(&publicID, &description, &status, &holdReason, &hasClosedAt, &closeReason); err != nil {
			t.Fatalf("scan migrated issue: %v", err)
		}
		if closeReason != nil {
			t.Fatalf("%s close_reason = %q, want NULL", publicID, *closeReason)
		}
		got = append(got, fmt.Sprintf("%s:%s:%s:%s:%t", publicID, description, status, stringOrNull(holdReason), hasClosedAt))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate migrated issues: %v", err)
	}
	want := "faz-v2aa:keep me:open:later:false,faz-v2bb::closed:NULL:true"
	if strings.Join(got, ",") != want {
		t.Fatalf("migrated issues = %q, want %q", strings.Join(got, ","), want)
	}

	fresh, err := Open(t.TempDir() + "/fresh.db")
	if err != nil {
		t.Fatalf("open fresh database: %v", err)
	}
	defer func() { _ = fresh.Close() }()
	if err := Migrate(fresh); err != nil {
		t.Fatalf("migrate fresh database: %v", err)
	}
	if !issueColumnExists(t, fresh, "close_reason") {
		t.Fatalf("fresh database lacks close_reason column")
	}
}

// stringOrNull renders an optional string for compact assertions.
func stringOrNull(value *string) string {
	if value == nil {
		return "NULL"
	}
	return *value
}
