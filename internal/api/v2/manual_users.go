package api

import (
	"regexp"

	"google.golang.org/api/people/v1"
)

// emailRegex is used to validate email addresses.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// CreateManualPerson creates a people.Person object for a manually added email.
// This is useful when the user can't be found in Google's directory.
func CreateManualPerson(email string) *people.Person {
	return &people.Person{
		EmailAddresses: []*people.EmailAddress{
			{
				Value: email,
			},
		},
		Names: []*people.Name{
			{
				DisplayName: email,
			},
		},
	}
}
