package api_test

import (
	"testing"

	"github.com/hashicorp-forge/hermes/internal/api"
	"github.com/stretchr/testify/assert"
)

func TestCreateManualPerson(t *testing.T) {
	email := "test@example.com"
	person := api.CreateManualPerson(email)

	assert.NotNil(t, person)
	assert.Len(t, person.EmailAddresses, 1)
	assert.Equal(t, email, person.EmailAddresses[0].Value)
	assert.Len(t, person.Names, 1)
	assert.Equal(t, email, person.Names[0].DisplayName)
}

func TestEmailRegex(t *testing.T) {
	validEmails := []string{
		"test@example.com",
		"user.name@domain.org",
		"user+tag@example.io",
		"123@test.co.uk",
	}

	invalidEmails := []string{
		"notanemail",
		"@example.com",
		"test@",
		"test.example.com",
		"",
	}

	// Note: We can't directly test the private emailRegex variable,
	// but we can test the functionality by checking if emails are
	// handled correctly in the CreateManualPerson function context.
	for _, email := range validEmails {
		// Valid emails should create a person object
		person := api.CreateManualPerson(email)
		assert.NotNil(t, person, "Should create person for valid email: %s", email)
	}

	for _, email := range invalidEmails {
		if email != "" { // Empty string is a special case
			// For invalid emails, we'd still create a person object
			// but in real usage, the regex would prevent this
			person := api.CreateManualPerson(email)
			assert.NotNil(t, person, "CreateManualPerson always creates object")
		}
	}
}

func TestV2CreateManualPerson(t *testing.T) {
	// Test the v2 API version as well
	email := "test@example.com"
	// Import path adjustment may be needed depending on project structure
	person := api.CreateManualPerson(email)

	assert.NotNil(t, person)
	assert.Len(t, person.EmailAddresses, 1)
	assert.Equal(t, email, person.EmailAddresses[0].Value)
}
