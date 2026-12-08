package handlers

// Business Logic and Handler currently
import (
	"CRMBackendProject/internal/database"
	"CRMBackendProject/models"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gorilla/mux"
)

type Handlers struct {
	db *sql.DB
}

func NewHandlers(db *sql.DB) *Handlers {
	return &Handlers{db: db}
}

func ShowHomePage(writer http.ResponseWriter, req *http.Request) {
	path, err := os.Executable()
	if err != nil {
		http.Error(writer, "Unable to get executable path", http.StatusInternalServerError)
		return
	}
	staticPath := filepath.Join(filepath.Dir(path), "static/static.html")
	http.ServeFile(writer, req, staticPath)
}

func (h *Handlers) RetrieveAllCustomers(writer http.ResponseWriter, _ *http.Request) {
	customers, err := database.GetAllCustomers(h.db)
	if err != nil {
		writeStoreError(writer, "retrieve all customers", err)
		return
	}
	writeResponse(writer, customers, http.StatusOK)
}

func (h *Handlers) RetrieveSingleCustomer(writer http.ResponseWriter, req *http.Request) {
	id := extractOne("id", req)

	cst, err := database.GetCustomer(id, h.db)
	if err != nil {
		writeStoreError(writer, "retrieve customer", err)
		return
	}
	writeResponse(writer, cst, http.StatusOK)
}

func (h *Handlers) CreateNewCustomer(writer http.ResponseWriter, req *http.Request) {
	// 1. keep track of the new entry so it can be validated and stored
	var newEntry models.Customer

	// 2. this does a lot of work: read the body, decode it and assign it to newEntry
	err := json.NewDecoder(req.Body).Decode(&newEntry)
	if err != nil {
		writeResponse(writer, newEntry, http.StatusUnprocessableEntity)
		return
	}
	// 3. Validate new entry (i.e. name and email/phone cannot be empty)
	if validationError := newEntry.Validate(); validationError != nil {
		slog.Warn("create customer: validation failed", "err", validationError)
		writeResponse(writer, newEntry, http.StatusBadRequest)
		return
	}
	// 4. Store it; the database generates the id
	key, err := database.InsertCustomer(newEntry, h.db)
	if err != nil {
		writeStoreError(writer, "create customer", err)
		return
	}
	newEntry.ID = key

	// 5. Return the new customer record
	writeResponse(writer, newEntry, http.StatusCreated)
}

func (h *Handlers) DeleteCustomer(writer http.ResponseWriter, req *http.Request) {
	id := extractOne("id", req)
	// NOTE: Validation of id
	if id == "" {
		writeResponse(writer, id, http.StatusBadRequest)
		return
	}
	cst, err := database.GetCustomer(id, h.db)
	if err != nil {
		writeStoreError(writer, "delete customer (lookup)", err)
		return
	}

	if err := database.DeleteCustomer(cst.ID, h.db); err != nil {
		writeStoreError(writer, "delete customer", err)
		return
	}
	writeResponse(writer, cst, http.StatusOK)
}

func (h *Handlers) UpdateCustomer(writer http.ResponseWriter, req *http.Request) {
	// The id in the URL (/customers/{id}) is the source of truth for which
	// customer is being updated; any id in the JSON body is ignored.
	id := extractOne("id", req)
	// NOTE: Validation of id
	if id == "" {
		writeResponse(writer, id, http.StatusBadRequest)
		return
	}

	var newEntry models.Customer
	err := json.NewDecoder(req.Body).Decode(&newEntry)
	if err != nil {
		writeResponse(writer, newEntry, http.StatusUnprocessableEntity)
		return
	}
	newEntry.ID = id

	// An update must obey the same rules as a create.
	if validationError := newEntry.Validate(); validationError != nil {
		slog.Warn("update customer: validation failed", "id", id, "err", validationError)
		writeResponse(writer, newEntry, http.StatusBadRequest)
		return
	}

	// No separate existence check: UpdateCustomer returns ErrNotFound when no
	// row matches, which also avoids a window where another request deletes the
	// row between a lookup and the update.
	if err := database.UpdateCustomer(newEntry, h.db); err != nil {
		writeStoreError(writer, "update customer", err)
		return
	}
	// 200 OK with the updated record: the update has finished, so 202
	// Accepted ("will be processed later") would be wrong.
	writeResponse(writer, newEntry, http.StatusOK)
}

// NOTE: - Keep helpers at the bottom of the page
func writeResponse(writer http.ResponseWriter, data any, statusCode int) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	_ = json.NewEncoder(writer).Encode(data)
}

// writeStoreError maps an error from the database layer to an HTTP response.
// Known conditions get a specific status and a client-safe message. Anything
// else is logged in full here (server-side) and the client only sees a generic
// 500, so internal details never leak into a response body.
func writeStoreError(writer http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, database.ErrNotFound):
		writeResponse(writer, map[string]string{"error": "customer not found"}, http.StatusNotFound)
	case errors.Is(err, database.ErrDuplicateEmail):
		writeResponse(writer, map[string]string{"error": "a customer with that email already exists"}, http.StatusConflict)
	default:
		slog.Error("database error", "op", op, "err", err)
		writeResponse(writer, map[string]string{"error": "internal server error"}, http.StatusInternalServerError)
	}
}

func extractOne(key string, req *http.Request) string {
	params := mux.Vars(req) // this only needs to run one time
	value := params[key]
	return value
}

// QUESTIONS:
// 1. Why use Decode instead of Unmarshal?  answer: Unmarshal needs the whole body already in memory as a []byte.
// Decode reads straight from the request body (an io.Reader) as a stream, which suits request payloads.
