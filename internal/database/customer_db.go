package database

import (
	"CRMBackendProject/models"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/mattn/go-sqlite3"
)

// ErrNotFound is returned when no customer matches the requested id.
// Callers check for it with errors.Is(err, database.ErrNotFound).
var ErrNotFound = errors.New("customer not found")

// ErrDuplicateEmail is returned when an insert or update would give two
// customers the same email (the customers.email column is UNIQUE).
var ErrDuplicateEmail = errors.New("a customer with that email already exists")

// wrapWriteError turns a raw driver error from an INSERT/UPDATE into one the
// handlers can act on. The driver reports a violated UNIQUE constraint as a
// sqlite3.Error whose ExtendedCode is sqlite3.ErrConstraintUnique;
// errors.As digs that concrete type out of the error chain (errors.Is only
// compares against a specific error value, errors.As extracts a type).
func wrapWriteError(action string, err error) error {
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
		return fmt.Errorf("failed to %s customer: %w: %w", action, ErrDuplicateEmail, err)
	}
	return fmt.Errorf("failed to %s customer: %w", action, err)
}

func GetAllCustomers(db *sql.DB) ([]models.Customer, error) {
	const queryStatement = "SELECT id, name, role, email, phone, contacted FROM customers" // we don't want this to change, also more performant
	rows, err := db.Query(queryStatement)
	if err != nil {
		return nil, fmt.Errorf("error executing query: %w", err)
	}
	// Close "closes" the stream of data from the database connection
	defer func() {
		if err := rows.Close(); err != nil {
			fmt.Printf("Error closing rows: %v\n", err)
		}
	}()

	// it is more efficient to reuse database pointers than to delete or re-size db pointers
	// example: 100 open connections and just reuse those same 100 rather than expand and contract

	customers := make([]models.Customer, 0)
	for rows.Next() {
		var c models.Customer
		err := rows.Scan(&c.ID, &c.Name, &c.Role, &c.Email, &c.Phone, &c.Contacted)
		if err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}
		customers = append(customers, c)
	}
	// rows.Next() returns false both at the end of the data and when an error
	// interrupts iteration; rows.Err() tells the two apart.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating customer rows: %w", err)
	}
	return customers, nil
}

func GetCustomer(id string, db *sql.DB) (models.Customer,
	error) {
	const queryStatement = "SELECT id, name, role, email, phone,contacted FROM customers WHERE id = ?"
	row := db.QueryRow(queryStatement, id)

	var c models.Customer
	err := row.Scan(&c.ID, &c.Name, &c.Role,
		&c.Email, &c.Phone, &c.Contacted)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Customer{}, fmt.Errorf("get customer %q: %w", id, ErrNotFound)
	}
	if err != nil {
		return models.Customer{}, fmt.Errorf("failed to get customer %q: %w", id, err)
	}
	return c, nil
}

func InsertCustomer(c models.Customer, db *sql.DB) (string,
	error) {
	id := uuid.New().String()
	const queryStatement = "INSERT INTO customers (id, name, role,email, phone, contacted) VALUES (?, ?, ?, ?, ?,?)"

	_, err := db.Exec(queryStatement, id, c.Name, c.Role, c.Email, c.Phone, c.Contacted)
	if err != nil {
		return "", wrapWriteError("insert", err)
	}
	return id, nil
}

func UpdateCustomer(c models.Customer, db *sql.DB) error {
	const queryStatement = "UPDATE customers SET name = ?, role =?, email = ?, phone = ?, contacted = ? WHERE id= ?"

	result, err := db.Exec(queryStatement, c.Name, c.Role,
		c.Email, c.Phone, c.Contacted, c.ID)
	if err != nil {
		return wrapWriteError("update", err)
	}
	return requireRowAffected(result, "update", c.ID)
}

func DeleteCustomer(id string, db *sql.DB) error {
	const queryStatement = "DELETE FROM customers WHERE id = ?"

	result, err := db.Exec(queryStatement, id)
	if err != nil {
		return fmt.Errorf("failed to delete customer: %w", err)
	}
	return requireRowAffected(result, "delete", id)
}

// requireRowAffected turns "the statement ran but changed nothing" into
// ErrNotFound. An UPDATE or DELETE whose WHERE matches no row is not an error
// to SQL, so without this check a missing id would look like success.
// result.RowsAffected() reports how many rows the statement matched/changed.
func requireRowAffected(result sql.Result, action, id string) error {
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to %s customer %q: reading rows affected: %w", action, id, err)
	}
	if n == 0 {
		return fmt.Errorf("failed to %s customer %q: %w", action, id, ErrNotFound)
	}
	return nil
}
