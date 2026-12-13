package sqlite_test

import (
	"errors"
	"path/filepath"
	"testing"

	"goforj.dev/sqlite/gorm"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// openDatabase isolates each integration test and keeps PRAGMA state on one connection.
func openDatabase(t *testing.T, translate bool) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "gorm.db")), &gorm.Config{
		TranslateError: translate,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		t.Fatal(err)
	}
	return db
}

// TestAutoMigratePreservesData exercises repeated schema migration and SQLite table recreation.
func TestAutoMigratePreservesData(t *testing.T) {
	db := openDatabase(t, false)
	type accountBefore struct {
		ID     uint `gorm:"primaryKey"`
		Name   string
		Legacy string
	}
	type accountAfter struct {
		ID     uint `gorm:"primaryKey"`
		Name   string
		Legacy string
		Status string `gorm:"not null;default:active;index:idx_accounts_status"`
	}
	if err := db.Table("accounts").AutoMigrate(&accountBefore{}); err != nil {
		t.Fatal(err)
	}
	account := accountBefore{Name: "Ada", Legacy: "retired"}
	if err := db.Table("accounts").Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.ID == 0 {
		t.Fatal("insert did not populate the generated primary key")
	}
	for i := 0; i < 2; i++ {
		if err := db.Table("accounts").AutoMigrate(&accountAfter{}); err != nil {
			t.Fatal(err)
		}
	}
	migration := db.Table("accounts").Migrator()
	if !migration.HasIndex(&accountAfter{}, "idx_accounts_status") {
		t.Fatal("migration did not create the status index")
	}
	columns, err := migration.ColumnTypes(&accountAfter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(columns) != 4 {
		t.Fatalf("got %d columns, want 4", len(columns))
	}
	if err := migration.DropColumn(&accountAfter{}, "Legacy"); err != nil {
		t.Fatal(err)
	}
	if migration.HasColumn(&accountAfter{}, "Legacy") {
		t.Fatal("legacy column remains after table recreation")
	}
	var got accountAfter
	if err := db.Table("accounts").First(&got, account.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Name != "Ada" || got.Status != "active" {
		t.Fatalf("migration changed stored values: %+v", got)
	}
}

// TestConstraintTranslation verifies errors from the actual driver reach GORM's public sentinels.
func TestConstraintTranslation(t *testing.T) {
	db := openDatabase(t, true)
	type owner struct {
		ID int `gorm:"primaryKey;autoIncrement:false"`
	}
	type item struct {
		ID      int    `gorm:"primaryKey;autoIncrement:false"`
		Name    string `gorm:"uniqueIndex"`
		OwnerID int
		Owner   owner `gorm:"constraint:OnDelete:RESTRICT"`
	}
	if err := db.AutoMigrate(&owner{}, &item{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&owner{ID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&item{ID: 1, Name: "first", OwnerID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		row  item
		want error
	}{
		{"unique", item{ID: 2, Name: "first", OwnerID: 1}, gorm.ErrDuplicatedKey},
		{"primary key", item{ID: 1, Name: "second", OwnerID: 1}, gorm.ErrDuplicatedKey},
		{"foreign key", item{ID: 3, Name: "third", OwnerID: 999}, gorm.ErrForeignKeyViolated},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := db.Create(&test.row).Error; !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

// TestTranslatePreservesOtherErrors keeps unrelated application and SQLite failures intact.
func TestTranslatePreservesOtherErrors(t *testing.T) {
	dialector := sqlite.Dialector{}
	original := errors.New("application error")
	if got := dialector.Translate(original); got != original {
		t.Fatalf("got %v, want original error", got)
	}
	db := openDatabase(t, true)
	if err := db.Exec("SELECT * FROM missing_table").Error; err == nil || errors.Is(err, gorm.ErrDuplicatedKey) || errors.Is(err, gorm.ErrForeignKeyViolated) {
		t.Fatalf("unexpected translation of missing table error: %v", err)
	}
}
