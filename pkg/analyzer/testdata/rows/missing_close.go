package rows

import (
	"database/sql"
	"log"
	"strings"
)

func missingClose() {
	age := 27
	rows, err := db.QueryContext(ctx, "SELECT name FROM users WHERE age=?", age) // want "Rows/Stmt/NamedStmt was not closed"
	if err != nil {
		log.Fatal(err)
	}
	// defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Fatal(err)
		}
		names = append(names, name)
	}

	// Check for errors from iterating over rows.
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s are %d years old", strings.Join(names, ", "), age)
}

func conditionalMissingClose(onlyAdults bool) {
	age := 21
	var (
		rows *sql.Rows
		err  error
	)
	if onlyAdults {
		rows, err = db.QueryContext(ctx, "SELECT name FROM users WHERE age >= ?", age) // want "Rows/Stmt/NamedStmt was not closed"
	} else {
		rows, err = db.QueryContext(ctx, "SELECT name FROM users") // want "Rows/Stmt/NamedStmt was not closed"
	}
	if err != nil {
		log.Fatal(err)
	}
	// defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Fatal(err)
		}
		names = append(names, name)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s are at least %d years old", strings.Join(names, ", "), age)
}
