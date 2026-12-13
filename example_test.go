package sqlite_test

import (
	"database/sql"
	"fmt"
	"log"

	"goforj.dev/sqlite"
)

// Example demonstrates the driver registration without requiring a database server.
func Example() {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var answer int
	if err := db.QueryRow("SELECT 6 * 7").Scan(&answer); err != nil {
		log.Fatal(err)
	}
	fmt.Println(answer)
	// Output: 42
}
