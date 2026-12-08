package main

import (
	"CRMBackendProject/internal/database"
	"CRMBackendProject/internal/handlers"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"CRMBackendProject/models"
)

func testRouter(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()
	db, err := database.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db.SetMaxOpenConns(1) // :memory: databases are per-connection
	t.Cleanup(func() { _ = database.CloseDB(db) })
	if err := database.CreateTables(db); err != nil {
		t.Fatalf("CreateTables: %v", err)
	}
	return newRouter(handlers.NewHandlers(db)), db
}

func send(router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req) // goes through the real routing table, URL vars included
	return rr
}

// The handler tests set URL variables by hand (mux.SetURLVars). This test
// instead goes through the real routes, proving {id} is wired up end to end.
func TestRoutes_CustomerLifecycle(t *testing.T) {
	router, _ := testRouter(t)

	rr := send(router, "POST", "/customers", models.Customer{Name: "Hank", Role: "Mgr", Email: "hank@example.com", Phone: "555"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201", rr.Code)
	}
	var created models.Customer
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil || created.ID == "" {
		t.Fatalf("POST response = %q (err %v), want a customer with an id", rr.Body.String(), err)
	}
	path := "/customers/" + created.ID

	if rr := send(router, "GET", path, nil); rr.Code != http.StatusOK {
		t.Errorf("GET one status = %d, want 200", rr.Code)
	}

	created.Name = "Hank Hill"
	rr = send(router, "PUT", path, created)
	if rr.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200", rr.Code)
	}
	var updated models.Customer
	_ = json.NewDecoder(rr.Body).Decode(&updated)
	if updated.Name != "Hank Hill" {
		t.Errorf("PUT returned name %q, want %q", updated.Name, "Hank Hill")
	}

	rr = send(router, "GET", "/customers", nil)
	var all []models.Customer
	_ = json.NewDecoder(rr.Body).Decode(&all)
	if rr.Code != http.StatusOK || len(all) != 1 || all[0].Name != "Hank Hill" {
		t.Errorf("GET all = %d %+v, want 200 with the updated customer", rr.Code, all)
	}

	if rr := send(router, "DELETE", path, nil); rr.Code != http.StatusOK {
		t.Errorf("DELETE status = %d, want 200", rr.Code)
	}
	if rr := send(router, "GET", path, nil); rr.Code != http.StatusNotFound {
		t.Errorf("GET after DELETE status = %d, want 404", rr.Code)
	}
}

func TestRoutes_WrongMethodAndUnknownPath(t *testing.T) {
	router, _ := testRouter(t)

	tests := []struct {
		name, method, path string
		want               int
	}{
		{"PATCH on a customer", "PATCH", "/customers/1", http.StatusMethodNotAllowed},
		{"DELETE on the collection", "DELETE", "/customers", http.StatusMethodNotAllowed},
		{"PUT on the collection", "PUT", "/customers", http.StatusMethodNotAllowed},
		{"unknown path", "GET", "/nope", http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if rr := send(router, tc.method, tc.path, nil); rr.Code != tc.want {
				t.Errorf("%s %s = %d, want %d", tc.method, tc.path, rr.Code, tc.want)
			}
		})
	}
}

func TestListenAddr_IsLoopbackOnly(t *testing.T) {
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		t.Fatalf("listenAddr %q is not host:port: %v", listenAddr, err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		t.Errorf("listenAddr host %q must be a loopback address (e.g. 127.0.0.1), not all interfaces", host)
	}
}

func TestNewServer(t *testing.T) {
	h := http.NewServeMux()
	srv := newServer("127.0.0.1:0", h)

	if srv.Addr != "127.0.0.1:0" || srv.Handler != http.Handler(h) {
		t.Errorf("newServer did not use the given addr and handler: %+v", srv)
	}
	if srv.ReadHeaderTimeout <= 0 {
		t.Error("ReadHeaderTimeout must be set so slow clients can't hold connections open forever")
	}
}

// The error path run() relies on: ListenAndServe fails (rather than silently
// exiting) when the address can't be bound, e.g. the port is already taken.
func TestServer_ListenFailureIsReported(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	srv := newServer(ln.Addr().String(), http.NewServeMux()) // that port is now taken
	if err := srv.ListenAndServe(); err == nil {
		t.Error("expected ListenAndServe to return an error for a port already in use")
	}
}

func TestParseFlags_DefaultsToListenAddr(t *testing.T) {
	got, err := parseFlags(nil, io.Discard)
	if err != nil {
		t.Fatalf("parseFlags: %v", err)
	}
	if got != listenAddr {
		t.Errorf("addr = %q, want the default %q when no flag is given", got, listenAddr)
	}
}

func TestParseFlags_AddrOverridesDefault(t *testing.T) {
	for _, args := range [][]string{
		{"-addr", "127.0.0.1:8080"},
		{"-addr=127.0.0.1:8080"},
		{"--addr", "127.0.0.1:8080"},
	} {
		got, err := parseFlags(args, io.Discard)
		if err != nil || got != "127.0.0.1:8080" {
			t.Errorf("parseFlags(%v) = %q, %v; want 127.0.0.1:8080, nil", args, got, err)
		}
	}
}

func TestParseFlags_Errors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"port without host", []string{"-addr", "3000"}},
		{"not an address", []string{"-addr", "banana"}},
		{"unknown flag", []string{"-port", "3000"}},
		{"flag missing its value", []string{"-addr"}},
		{"stray positional argument", []string{"8080"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			got, err := parseFlags(tc.args, &out)
			if err == nil {
				t.Fatalf("parseFlags(%v) = %q, nil; want an error", tc.args, got)
			}
			if out.Len() == 0 {
				t.Error("expected a message explaining the problem to be written to out")
			}
		})
	}
}

func TestParseFlags_Help(t *testing.T) {
	var out bytes.Buffer
	_, err := parseFlags([]string{"-h"}, &out)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("err = %v, want flag.ErrHelp", err)
	}
	if !bytes.Contains(out.Bytes(), []byte("-addr")) {
		t.Errorf("usage output %q should describe -addr", out.String())
	}
}

func TestIsLoopbackAddr(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:3000", true},
		{"localhost:3000", true},
		{"[::1]:3000", true},
		{":3000", false},        // empty host = every interface
		{"0.0.0.0:3000", false}, // every IPv4 interface
		{"192.168.1.20:3000", false},
		{"not-an-address", false},
	}
	for _, tc := range tests {
		if got := isLoopbackAddr(tc.addr); got != tc.want {
			t.Errorf("isLoopbackAddr(%q) = %v, want %v", tc.addr, got, tc.want)
		}
	}
}
