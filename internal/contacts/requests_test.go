package contacts

import (
	"strings"
	"testing"
)

func TestContactRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     contactRequest
		wantErr string
	}{
		{
			name: "valid",
			req:  contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com", Company: "Acme", Message: "Hello"},
		},
		{
			name: "optional fields omitted",
			req:  contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com"},
		},
		{
			name: "whitespace-only website is allowed",
			req:  contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com", Website: " \t "},
		},
		{
			name:    "missing first name",
			req:     contactRequest{FirstName: "   ", LastName: "Martin", Email: "bob@example.com"},
			wantErr: "firstName is required",
		},
		{
			name:    "missing last name",
			req:     contactRequest{FirstName: "Bob", Email: "bob@example.com"},
			wantErr: "lastName is required",
		},
		{
			name:    "last name with line break",
			req:     contactRequest{FirstName: "Bob", LastName: "Martin\r\nextra", Email: "bob@example.com"},
			wantErr: "lastName is invalid",
		},
		{
			name:    "first name too long",
			req:     contactRequest{FirstName: strings.Repeat("é", 101), LastName: "Martin", Email: "bob@example.com"},
			wantErr: "firstName is too long",
		},
		{
			name: "Unicode fields at their limits after trimming",
			req: contactRequest{
				FirstName: " " + strings.Repeat("é", 100), LastName: strings.Repeat("é", 100), Email: "bob@example.com",
				Company: strings.Repeat("é", 150) + " ", Message: strings.Repeat("é", 2000) + "\n",
			},
		},
		{
			name:    "invalid email",
			req:     contactRequest{FirstName: "Bob", LastName: "Martin", Email: "not-an-email"},
			wantErr: "email is invalid",
		},
		{
			name:    "email with display name",
			req:     contactRequest{FirstName: "Bob", LastName: "Martin", Email: "Bob <bob@example.com>"},
			wantErr: "email is invalid",
		},
		{
			name:    "company too long",
			req:     contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com", Company: strings.Repeat("é", 151)},
			wantErr: "company is too long",
		},
		{
			name:    "message too long",
			req:     contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com", Message: strings.Repeat("é", 2001)},
			wantErr: "message is too long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.validate()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestContactRequestValidateTrimsFields(t *testing.T) {
	req := contactRequest{FirstName: "  Bob  ", LastName: " Martin ", Email: " bob@example.com ", Company: " Acme ", Message: "\n Hello \n"}

	if err := req.validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := contactRequest{FirstName: "Bob", LastName: "Martin", Email: "bob@example.com", Company: "Acme", Message: "Hello"}
	if req != want {
		t.Errorf("fields not trimmed: %+v", req)
	}
}
