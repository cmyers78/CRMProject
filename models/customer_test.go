package models

import (
	"strings"
	"testing"
)

// Table-driven test: each entry in the slice is one case, and a single loop
// runs them all. Adding a case is one new line, and t.Run gives every case
// its own name in the output (go test -run 'TestCustomer_Validate/blank_name').
func TestCustomer_Validate(t *testing.T) {
	tests := []struct {
		name    string
		c       Customer
		wantErr string // "" means no error expected; otherwise the error must contain this text
	}{
		{
			name: "valid with email and phone",
			c:    Customer{Name: "Hank Hill", Email: "hank@example.com", Phone: "555-0100"},
		},
		{
			name: "valid with email only",
			c:    Customer{Name: "Hank Hill", Email: "hank@example.com"},
		},
		{
			name: "valid with phone only",
			c:    Customer{Name: "Hank Hill", Phone: "555-0100"},
		},
		{
			// Temporary behavior, see the TODO on Validate: role may become required.
			name: "role is not required",
			c:    Customer{Name: "Hank Hill", Email: "hank@example.com", Role: ""},
		},
		{
			name: "contacted false is fine (zero value)",
			c:    Customer{Name: "Hank Hill", Email: "hank@example.com", Contacted: false},
		},
		{
			name:    "empty name",
			c:       Customer{Name: "", Email: "hank@example.com"},
			wantErr: "name",
		},
		{
			name:    "name of only spaces",
			c:       Customer{Name: "   ", Email: "hank@example.com"},
			wantErr: "name",
		},
		{
			name:    "name of only tabs and newlines",
			c:       Customer{Name: "\t\n", Email: "hank@example.com"},
			wantErr: "name",
		},
		{
			name:    "no email and no phone",
			c:       Customer{Name: "Hank Hill"},
			wantErr: "email",
		},
		{
			name:    "email and phone both only spaces",
			c:       Customer{Name: "Hank Hill", Email: "  ", Phone: " \t "},
			wantErr: "email",
		},
		{
			name: "blank email is fine when phone is present",
			c:    Customer{Name: "Hank Hill", Email: "   ", Phone: "555-0100"},
		},
		{
			name: "blank phone is fine when email is present",
			c:    Customer{Name: "Hank Hill", Email: "hank@example.com", Phone: "   "},
		},
		{
			name:    "everything empty reports the name first",
			c:       Customer{},
			wantErr: "name",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.c.Validate()

			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error mentioning %q", tc.wantErr)
			}
			if !strings.Contains(strings.ToLower(err.Error()), tc.wantErr) {
				t.Errorf("Validate() = %q, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

// Validate must not modify the customer it checks (it has a value receiver,
// so it works on a copy; this guards against that changing by accident).
func TestCustomer_Validate_DoesNotTrimOrChangeFields(t *testing.T) {
	c := Customer{Name: "  Hank  ", Email: " hank@example.com "}
	before := c
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	if c != before {
		t.Errorf("customer changed during Validate: before %+v, after %+v", before, c)
	}
}
