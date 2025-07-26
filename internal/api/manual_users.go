package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"

	"github.com/hashicorp-forge/hermes/internal/config"
	"github.com/hashicorp/go-hclog"
	"google.golang.org/api/people/v1"
)

// ManualUserRequest contains the fields for manually adding a user.
type ManualUserRequest struct {
	Email string `json:"email"`
}

// ManualUserResponse represents a manually added user.
type ManualUserResponse struct {
	EmailAddress string `json:"emailAddress"`
	Name         string `json:"name,omitempty"`
	PhotoURL     string `json:"photoUrl,omitempty"`
}

// emailRegex is used to validate email addresses.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// ManualUserHandler allows adding users manually by email when directory search
// doesn't work (e.g., when not using Google Workspace).
func ManualUserHandler(
	cfg *config.Config,
	log hclog.Logger) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			req := &ManualUserRequest{}
			if err := decodeRequest(r, &req); err != nil {
				log.Error("error decoding manual user request", "error", err)
				http.Error(w, fmt.Sprintf("Bad request: %q", err),
					http.StatusBadRequest)
				return
			}

			// Validate email format
			if !emailRegex.MatchString(req.Email) {
				log.Error("invalid email format", "email", req.Email)
				http.Error(w, "Invalid email format", http.StatusBadRequest)
				return
			}

			// Create a mock Person object for the manually added user
			response := &ManualUserResponse{
				EmailAddress: req.Email,
				Name:         req.Email, // Use email as display name by default
				PhotoURL:     "",        // No photo available for manual users
			}

			// Write response.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			enc := json.NewEncoder(w)
			err := enc.Encode(response)
			if err != nil {
				log.Error("error encoding manual user response", "error", err)
				http.Error(w, "Error encoding response",
					http.StatusInternalServerError)
				return
			}

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	})
}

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
