package main

import (
	"CRMBackendProject/internal/database"
	"CRMBackendProject/internal/handlers"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
)

// listenAddr is the DEFAULT address, used when no -addr flag is given. It binds
// to localhost only, so the API isn't reachable from other machines on the
// network. Pass -addr (e.g. -addr 0.0.0.0:3000) only if external access is
// genuinely needed.
const listenAddr = "127.0.0.1:3000"

func main() {
	addr, err := parseFlags(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return // -h/-help: usage was already printed
	}
	if err != nil {
		os.Exit(2) // the flag package already printed the problem and usage
	}

	// main only reports the failure. The real work is in run so that run's
	// deferred cleanup (closing the database) executes before the program
	// exits: log.Fatal calls os.Exit, and os.Exit skips deferred functions.
	if err := run(addr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

// parseFlags reads the command-line arguments (without the program name) and
// returns the address to listen on: the -addr value, or listenAddr if absent.
//
// It uses its own flag.FlagSet instead of the package-level flag.String/Parse
// so that tests can call it repeatedly with different arguments; the global
// flag set can only be parsed once per process. ContinueOnError makes Parse
// return errors to us rather than calling os.Exit itself.
func parseFlags(args []string, out io.Writer) (string, error) {
	fs := flag.NewFlagSet("crm", flag.ContinueOnError)
	fs.SetOutput(out) // where usage and error messages are written
	addr := fs.String("addr", listenAddr, "address to listen on, as host:port")
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	if fs.NArg() > 0 {
		err := fmt.Errorf("unexpected argument %q (did you mean -addr?)", fs.Arg(0))
		fmt.Fprintln(out, err)
		return "", err
	}
	if _, _, err := net.SplitHostPort(*addr); err != nil {
		err = fmt.Errorf("invalid -addr %q: want host:port, e.g. 127.0.0.1:8080: %w", *addr, err)
		fmt.Fprintln(out, err)
		return "", err
	}
	return *addr, nil
}

// isLoopbackAddr reports whether addr (host:port) only accepts connections
// from this machine. An empty host (":3000") or 0.0.0.0 means every network
// interface, so those are not loopback.
func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func run(addr string) error {
	db, err := initializeDatabase()
	if err != nil {
		return err // already has context from initializeDatabase
	}
	defer database.CloseDB(db)

	if !isLoopbackAddr(addr) {
		log.Printf("WARNING: listening on %s, which may be reachable from other machines on your network", addr)
	}
	srv := newServer(addr, newRouter(handlers.NewHandlers(db)))
	log.Printf("Server starting on %s", srv.Addr)
	// ListenAndServe blocks until the server stops, and always returns a
	// non-nil error (for example, if the port is already in use).
	return srv.ListenAndServe()
}

// newRouter registers every route. It's separate from run so tests can send
// requests through the real routing table without opening a port.
func newRouter(h *handlers.Handlers) *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/", handlers.ShowHomePage) // I know we don't have to put this
	// as part of the handlers struct,
	// but should we to maintain consistency?

	router.HandleFunc("/customers", h.RetrieveAllCustomers).Methods("GET")
	router.HandleFunc("/customers/{id}", h.RetrieveSingleCustomer).Methods("GET")
	router.HandleFunc("/customers", h.CreateNewCustomer).Methods("POST")
	router.HandleFunc("/customers/{id}", h.DeleteCustomer).Methods("DELETE")
	router.HandleFunc("/customers/{id}", h.UpdateCustomer).Methods("PUT")
	return router
}

// newServer builds an http.Server rather than calling http.ListenAndServe
// directly, because the bare helper has no timeouts: a client that connects
// and then sends its headers very slowly (or never) would hold a connection
// open forever.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func initializeDatabase() (*sql.DB, error) {
	db, err := database.InitDB("crm.db")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	err = database.CreateTables(db)
	if err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	log.Println("Database initialized successfully")
	return db, nil
}
