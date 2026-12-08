package models

import (
	"errors"
	"strings"
)

type Customer struct {
	ID        string `json:"id"`
	Name      string `json:"name"` // can't be empty - VALIDATE
	Role      string `json:"role"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Contacted bool   `json:"contacted"` // `json0'th value is false
}

//var myVar string            //emptyString (0'th value)
//var myMap map[string]string // nil
//var myMap2 map[int]int      // nil

// Validate checks the minimum rules for a customer record: a non-blank name,
// and at least one of email or phone.
//
// TODO: these rules are deliberately minimal and TEMPORARY. Further validation
// is needed in the future, for example:
//   - Role is currently optional (an empty role is accepted). Decide whether it
//     should be required.
//   - Email is only checked for being non-blank, not for a valid format
//     ("not-an-email" is accepted).
//   - Phone has no format check either.
//
// If these rules change, update TestCustomer_Validate to match; some cases
// there ("role is not required") document the current behavior.
func (c Customer) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("name is required and cannot be empty")
	}

	if strings.TrimSpace(c.Email) == "" && strings.TrimSpace(c.Phone) == "" {
		return errors.New("email or phone number is required and cannot be empty")
	}
	return nil
}
