package handlers

import (
	"CRMBackendProject/internal/database"
	"CRMBackendProject/models"
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// setupTestDB returns an empty in-memory database using the REAL schema from
// database.CreateTables, so tests see the same constraints (NOT NULL, UNIQUE
// email) as production.
//
// NOT useful with parallel testing: ":memory:" databases are per-connection, so
// the pool is pinned to a single connection and tests share nothing.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.InitDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := database.CreateTables(db); err != nil {
		t.Fatalf("Failed to create customers table: %v", err)
	}
	return db
}

func TestRetrieveAllCustomers(t *testing.T) {
	// 1. Set up: Create a test database
	db := setupTestDB(t)
	defer db.Close() // This runs at the end of the function

	// 2. Insert test data (2 customers)
	insertSQL := `INSERT INTO customers (id, name, role, email, phone, contacted)
	              VALUES (?, ?, ?, ?, ?, ?)`

	db.Exec(insertSQL, "1", "John Doe", "Developer", "john@example.com", "555-0001", false)
	db.Exec(insertSQL, "2", "Jane Smith", "Manager", "jane@example.com", "555-0002", true)

	// 3. Create your handler with the test database
	h := NewHandlers(db)

	// 4. Create a fake HTTP GET request
	req := httptest.NewRequest("GET", "/customers", nil)

	// 5. Create a recorder to capture the response
	rr := httptest.NewRecorder()

	// 6. Call your handler (this is where it runs!)
	h.RetrieveAllCustomers(rr, req)

	// 7. Check the HTTP status code
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}
	// 8. Parse the JSON response
	var customers []models.Customer
	json.NewDecoder(rr.Body).Decode(&customers)

	// 9. Verify we got 2 customers back
	if len(customers) != 2 {
		t.Errorf("Expected 2 customers, got %d", len(customers))
	}

	// 10. Check the data is correct
	if customers[0].Name != "John Doe" {
		t.Errorf("Expected 'John Doe', got '%s'", customers[0].Name)
	}

	if customers[1].Role != "Manager" {
		t.Errorf("Expected 'Manager', got '%s'", customers[1].Role)
	}
}

func TestRetrieveOneCustomer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	insertSQL := `INSERT INTO customers (id, name, role, email, phone, contacted)
	              VALUES (?, ?, ?, ?, ?, ?)`

	db.Exec(insertSQL, "1", "John Doe", "Developer", "john@example.com", "555-0001", false)

	// 3. Create your handler with the test database
	h := NewHandlers(db)

	// 4. Create a fake HTTP GET request
	req := httptest.NewRequest("GET", "/customers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})

	// 5. Create a recorder to capture the response
	rr := httptest.NewRecorder()

	// 6. Call your handler (this is where it runs!)
	h.RetrieveSingleCustomer(rr, req)

	// 7. Check the HTTP status code
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	// 8. Parse the JSON response
	var customer models.Customer
	json.NewDecoder(rr.Body).Decode(&customer)

	// 10. Check the data is correct
	if customer.Name != "John Doe" {
		t.Errorf("Expected 'John Doe', got '%s'", customer.Name)
	}
}

func TestDeleteCustomer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	insertSQL := `INSERT INTO customers (id, name, role, email, phone, contacted)
	              VALUES (?, ?, ?, ?, ?, ?)`

	db.Exec(insertSQL, "1", "John Doe", "Developer", "john@example.com", "555-0001", false)

	// 3. Create your handler with the test database
	h := NewHandlers(db)

	req := httptest.NewRequest("DELETE", "/customers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})

	rr := httptest.NewRecorder()
	h.DeleteCustomer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	// Parse the JSON response (should return the deleted customer)
	var deletedCustomer models.Customer
	json.NewDecoder(rr.Body).Decode(&deletedCustomer)

	// Verify the response contains the customer that was deleted
	if deletedCustomer.Name != "John Doe" {
		t.Errorf("Expected deleted customer name 'John Doe', got '%s'", deletedCustomer.Name)
	}

	// Verify the customer is actually deleted from the database
	var count int
	db.QueryRow("SELECT COUNT(*) FROM customers WHERE id = ?", "1").Scan(&count)

	if count != 0 {
		t.Errorf("Expected customer to be deleted, but it still exists")
	}
}

func TestCreateNewCustomer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	// Create the customer data to send
	newCustomer := models.Customer{
		Name:  "Jane Doe",
		Role:  "Tester",
		Email: "jane@example.com",
		Phone: "555-9999",
	}

	// Convert to JSON
	jsonData, _ := json.Marshal(newCustomer)

	// Create POST request with JSON body
	req := httptest.NewRequest("POST", "/customers", bytes.NewBuffer(jsonData))
	rr := httptest.NewRecorder()

	h.CreateNewCustomer(rr, req)

	// Check status is 201 Created
	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rr.Code)
	}

	// Parse response
	var createdCustomer models.Customer
	json.NewDecoder(rr.Body).Decode(&createdCustomer)

	// Verify it has an ID
	if createdCustomer.ID == "" {
		t.Errorf("Expected customer to have an ID, got empty string")
	}

	// Verify name matches
	if createdCustomer.Name != "Jane Doe" {
		t.Errorf("Expected name 'Jane Doe', got '%s'", createdCustomer.Name)
	}

	// Query database to verify it was actually inserted
	var dbCustomer models.Customer

	row := db.QueryRow("SELECT id, name, role, email, phone, contacted FROM customers WHERE id = ?", createdCustomer.ID)
	err := row.Scan(&dbCustomer.ID, &dbCustomer.Name, &dbCustomer.Role, &dbCustomer.Email, &dbCustomer.Phone, &dbCustomer.Contacted)

	if err != nil {
		t.Errorf("Customer was not inserted into database: %v", err)
	}

	if dbCustomer.Name != "Jane Doe" {
		t.Errorf("Database customer name mismatch: expected 'Jane Doe', got '%s'", dbCustomer.Name)
	}
	if dbCustomer.Role != "Tester" {
		t.Errorf("Database customer role mismatch: expected 'Manager', got '%s'", dbCustomer.Role)
	}
}

func TestUpdateCustomer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	initialCustomer := models.Customer{
		Name:      "Old Name",
		Role:      "Old Role",
		Email:     "old@example.com",
		Phone:     "111-1111",
		Contacted: false,
	}
	customerJSON, _ := json.Marshal(initialCustomer)
	req := httptest.NewRequest(http.MethodPost, "/customers", bytes.NewBuffer(customerJSON))
	rr := httptest.NewRecorder()
	h.CreateNewCustomer(rr, req)

	var createdCustomer models.Customer
	json.NewDecoder(rr.Body).Decode(&createdCustomer)

	updatedCustomer := models.Customer{
		ID:        createdCustomer.ID,
		Name:      "New Name",
		Role:      "New Role",
		Email:     "new@example.com",
		Phone:     "222-2222",
		Contacted: true,
	}

	updateJson, _ := json.Marshal(updatedCustomer)
	updateReq := httptest.NewRequest(http.MethodPut, "/customers/"+updatedCustomer.ID, bytes.NewBuffer(updateJson))
	updateReq = mux.SetURLVars(updateReq, map[string]string{"id": updatedCustomer.ID})
	updateRR := httptest.NewRecorder()
	h.UpdateCustomer(updateRR, updateReq)

	if updateRR.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", updateRR.Code)
	}

	var dbCustomer models.Customer
	row := db.QueryRow("SELECT id, name, role, email, phone, contacted FROM customers WHERE id = ?", createdCustomer.ID)
	err := row.Scan(&dbCustomer.ID, &dbCustomer.Name, &dbCustomer.Role, &dbCustomer.Email, &dbCustomer.Phone, &dbCustomer.Contacted)
	if err != nil {
		t.Errorf("Could not find customer in database: %v", err)
	}

	if dbCustomer.Name != "New Name" {
		t.Errorf("Expected name 'New Name', got '%s'", dbCustomer.Name)
	}
	if dbCustomer.Role != "New Role" {
		t.Errorf("Expected role 'New Role', got '%s'", dbCustomer.Role)
	}
	if dbCustomer.Email != "new@example.com" {
		t.Errorf("Expected email 'new@example.com', got '%s'", dbCustomer.Email)
	}
	if !dbCustomer.Contacted {
		t.Errorf("Expected Contacted to be true")
	}
}

// ---- helpers for the error-path tests below ----

// seedCustomer inserts a customer with the given id and email and returns the id.
func seedCustomer(t *testing.T, db *sql.DB, id, email string) string {
	t.Helper()
	_, err := db.Exec(`INSERT INTO customers (id, name, role, email, phone, contacted)
	                   VALUES (?, ?, ?, ?, ?, ?)`, id, "Seed "+id, "Role", email, "555-0000", false)
	if err != nil {
		t.Fatalf("seedCustomer: %v", err)
	}
	return id
}

// do builds a request, runs it through the handler and returns the recorder.
// id is set as the {id} URL variable the way gorilla/mux would.
func do(t *testing.T, handler http.HandlerFunc, method, id string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, "/customers/"+id, &buf)
	if id != "" {
		req = mux.SetURLVars(req, map[string]string{"id": id})
	}
	rr := httptest.NewRecorder()
	handler(rr, req)
	return rr
}

func customerByID(t *testing.T, db *sql.DB, id string) models.Customer {
	t.Helper()
	var c models.Customer
	err := db.QueryRow("SELECT id, name, role, email, phone, contacted FROM customers WHERE id = ?", id).
		Scan(&c.ID, &c.Name, &c.Role, &c.Email, &c.Phone, &c.Contacted)
	if err != nil {
		t.Fatalf("customerByID(%q): %v", id, err)
	}
	return c
}

func validCustomer(email string) models.Customer {
	return models.Customer{Name: "Valid Name", Role: "Role", Email: email, Phone: "555-1111"}
}

// ---- PUT /customers/{id} ----

func TestUpdateCustomer_URLIDWinsOverBodyID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")
	seedCustomer(t, db, "2", "two@example.com")

	// URL says customer 1, body claims to be customer 2.
	body := validCustomer("updated@example.com")
	body.ID = "2"
	rr := do(t, h.UpdateCustomer, http.MethodPut, "1", body)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if got := customerByID(t, db, "1"); got.Email != "updated@example.com" {
		t.Errorf("customer 1 email = %q, want it updated", got.Email)
	}
	if got := customerByID(t, db, "2"); got.Email != "two@example.com" {
		t.Errorf("customer 2 was modified (email = %q); the body id must be ignored", got.Email)
	}
}

func TestUpdateCustomer_ReturnsUpdatedRecord(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")

	rr := do(t, h.UpdateCustomer, http.MethodPut, "1", validCustomer("new@example.com"))

	var got models.Customer
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "1" || got.Name != "Valid Name" || got.Email != "new@example.com" {
		t.Errorf("response = %+v, want the NEW values with id 1 (not the old record)", got)
	}
}

func TestUpdateCustomer_ValidationFails(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")

	// The body carries an id so the ONLY thing that can reject it is validation.
	blank := models.Customer{ID: "1", Name: "  ", Email: "x@example.com"}
	rr := do(t, h.UpdateCustomer, http.MethodPut, "1", blank)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
	if got := customerByID(t, db, "1"); got.Name != "Seed 1" {
		t.Errorf("name = %q; an invalid update must not change the record", got.Name)
	}
}

func TestUpdateCustomer_BadJSON(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")

	req := httptest.NewRequest(http.MethodPut, "/customers/1", strings.NewReader("{not json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()
	h.UpdateCustomer(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rr.Code)
	}
}

func TestUpdateCustomer_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	rr := do(t, h.UpdateCustomer, http.MethodPut, "nope", validCustomer("a@example.com"))
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestUpdateCustomer_DuplicateEmail(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")
	seedCustomer(t, db, "2", "two@example.com")

	rr := do(t, h.UpdateCustomer, http.MethodPut, "2", validCustomer("one@example.com"))
	if rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

func TestUpdateCustomer_DatabaseDown(t *testing.T) {
	db := setupTestDB(t)
	h := NewHandlers(db)
	_ = db.Close()

	rr := do(t, h.UpdateCustomer, http.MethodPut, "1", validCustomer("a@example.com"))
	assertGenericServerError(t, rr)
}

// ---- DELETE /customers/{id} ----

func TestDeleteCustomer_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	rr := do(t, h.DeleteCustomer, http.MethodDelete, "nope", nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestDeleteCustomer_DeleteFails(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "one@example.com")
	// A trigger that makes every DELETE fail lets us reach the "lookup worked,
	// delete failed" path, which used to be reported as success (200).
	if _, err := db.Exec(`CREATE TRIGGER block_delete BEFORE DELETE ON customers
	                      BEGIN SELECT RAISE(ABORT, 'delete blocked'); END;`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	rr := do(t, h.DeleteCustomer, http.MethodDelete, "1", nil)

	assertGenericServerError(t, rr)
	customerByID(t, db, "1") // still there (fails the test if it was removed)
}

// ---- GET ----

func TestRetrieveSingleCustomer_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	rr := do(t, h.RetrieveSingleCustomer, http.MethodGet, "nope", nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestRetrieveSingleCustomer_DatabaseDown(t *testing.T) {
	db := setupTestDB(t)
	h := NewHandlers(db)
	_ = db.Close()

	// A broken database used to be reported as 404 "not found".
	rr := do(t, h.RetrieveSingleCustomer, http.MethodGet, "1", nil)
	assertGenericServerError(t, rr)
}

func TestRetrieveAllCustomers_DatabaseDown(t *testing.T) {
	db := setupTestDB(t)
	h := NewHandlers(db)
	_ = db.Close()

	// This used to be reported as 204 No Content.
	rr := do(t, h.RetrieveAllCustomers, http.MethodGet, "", nil)
	assertGenericServerError(t, rr)
}

// ---- POST /customers ----

func TestCreateNewCustomer_DuplicateEmail(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)
	seedCustomer(t, db, "1", "taken@example.com")

	rr := do(t, h.CreateNewCustomer, http.MethodPost, "", validCustomer("taken@example.com"))
	if rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

func TestCreateNewCustomer_ValidationFails(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	rr := do(t, h.CreateNewCustomer, http.MethodPost, "", models.Customer{Name: ""})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestCreateNewCustomer_BadJSON(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	h := NewHandlers(db)

	req := httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader("{not json"))
	rr := httptest.NewRecorder()
	h.CreateNewCustomer(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rr.Code)
	}
}

// assertGenericServerError checks for a 500 whose body does not leak internal
// details (SQL, driver or file-path text) to the client.
func assertGenericServerError(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rr.Code)
	}
	body := rr.Body.String()
	for _, leaked := range []string{"sql", "sqlite", "closed", "trigger", "blocked", "SELECT", "customers"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(leaked)) {
			t.Errorf("response body %q leaks internal detail %q", body, leaked)
		}
	}
}

// ---- error response contract ----

// Every failing response, from every handler, must have the same shape:
// the given status, a JSON Content-Type, and a body of exactly {"error": "<msg>"}.
// Each case builds its own database and returns the recorder to check.
func TestErrorResponses_ShareOneJSONShape(t *testing.T) {
	// freshDB returns a handler set over an empty database that is closed when the test ends.
	freshDB := func(t *testing.T) (*Handlers, *sql.DB) {
		t.Helper()
		db := setupTestDB(t)
		t.Cleanup(func() { _ = db.Close() })
		return NewHandlers(db), db
	}
	// brokenDB returns handlers whose database is already closed, so every query fails.
	brokenDB := func(t *testing.T) *Handlers {
		t.Helper()
		db := setupTestDB(t)
		_ = db.Close()
		return NewHandlers(db)
	}
	badJSON := func(method, path, id string, h http.HandlerFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{not json"))
		if id != "" {
			req = mux.SetURLVars(req, map[string]string{"id": id})
		}
		rr := httptest.NewRecorder()
		h(rr, req)
		return rr
	}

	tests := []struct {
		name         string
		wantStatus   int
		wantContains string // text the message must include ("" = any non-empty message)
		run          func(t *testing.T) *httptest.ResponseRecorder
	}{
		{"create: invalid JSON", http.StatusUnprocessableEntity, "JSON", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return badJSON(http.MethodPost, "/customers", "", h.CreateNewCustomer)
		}},
		{"create: validation failure", http.StatusBadRequest, "name", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.CreateNewCustomer, http.MethodPost, "", models.Customer{Name: ""})
		}},
		{"create: missing contact info", http.StatusBadRequest, "email", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.CreateNewCustomer, http.MethodPost, "", models.Customer{Name: "No Contact"})
		}},
		{"create: duplicate email", http.StatusConflict, "email", func(t *testing.T) *httptest.ResponseRecorder {
			h, db := freshDB(t)
			seedCustomer(t, db, "1", "taken@example.com")
			return do(t, h.CreateNewCustomer, http.MethodPost, "", validCustomer("taken@example.com"))
		}},
		{"update: invalid JSON", http.StatusUnprocessableEntity, "JSON", func(t *testing.T) *httptest.ResponseRecorder {
			h, db := freshDB(t)
			seedCustomer(t, db, "1", "one@example.com")
			return badJSON(http.MethodPut, "/customers/1", "1", h.UpdateCustomer)
		}},
		{"update: validation failure", http.StatusBadRequest, "name", func(t *testing.T) *httptest.ResponseRecorder {
			h, db := freshDB(t)
			seedCustomer(t, db, "1", "one@example.com")
			return do(t, h.UpdateCustomer, http.MethodPut, "1", models.Customer{Name: " ", Email: "x@example.com"})
		}},
		{"update: empty id", http.StatusBadRequest, "id", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.UpdateCustomer, http.MethodPut, "", validCustomer("a@example.com"))
		}},
		{"update: not found", http.StatusNotFound, "not found", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.UpdateCustomer, http.MethodPut, "nope", validCustomer("a@example.com"))
		}},
		{"update: duplicate email", http.StatusConflict, "email", func(t *testing.T) *httptest.ResponseRecorder {
			h, db := freshDB(t)
			seedCustomer(t, db, "1", "one@example.com")
			seedCustomer(t, db, "2", "two@example.com")
			return do(t, h.UpdateCustomer, http.MethodPut, "2", validCustomer("one@example.com"))
		}},
		{"update: database down", http.StatusInternalServerError, "", func(t *testing.T) *httptest.ResponseRecorder {
			return do(t, brokenDB(t).UpdateCustomer, http.MethodPut, "1", validCustomer("a@example.com"))
		}},
		{"delete: empty id", http.StatusBadRequest, "id", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.DeleteCustomer, http.MethodDelete, "", nil)
		}},
		{"delete: not found", http.StatusNotFound, "not found", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.DeleteCustomer, http.MethodDelete, "nope", nil)
		}},
		{"delete: database down", http.StatusInternalServerError, "", func(t *testing.T) *httptest.ResponseRecorder {
			return do(t, brokenDB(t).DeleteCustomer, http.MethodDelete, "1", nil)
		}},
		{"get one: not found", http.StatusNotFound, "not found", func(t *testing.T) *httptest.ResponseRecorder {
			h, _ := freshDB(t)
			return do(t, h.RetrieveSingleCustomer, http.MethodGet, "nope", nil)
		}},
		{"get one: database down", http.StatusInternalServerError, "", func(t *testing.T) *httptest.ResponseRecorder {
			return do(t, brokenDB(t).RetrieveSingleCustomer, http.MethodGet, "1", nil)
		}},
		{"get all: database down", http.StatusInternalServerError, "", func(t *testing.T) *httptest.ResponseRecorder {
			return do(t, brokenDB(t).RetrieveAllCustomers, http.MethodGet, "", nil)
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := tc.run(t)

			if rr.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d (body %q)", rr.Code, tc.wantStatus, rr.Body.String())
			}
			if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			// Decoding into map[string]string fails if any value isn't a string,
			// and the length check rejects extra keys such as an echoed customer.
			var body map[string]string
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %q is not a JSON object of strings: %v", rr.Body.String(), err)
			}
			if len(body) != 1 || body["error"] == "" {
				t.Fatalf("body = %v, want exactly one non-empty \"error\" key", body)
			}
			if tc.wantContains != "" && !strings.Contains(strings.ToLower(body["error"]), strings.ToLower(tc.wantContains)) {
				t.Errorf("error message %q should mention %q", body["error"], tc.wantContains)
			}
		})
	}
}
