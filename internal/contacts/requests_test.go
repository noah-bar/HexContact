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
			req:  contactRequest{Name: "Bob", Email: "bob@example.com", Body: "Hello"},
		},
		{
			name: "empty body is allowed",
			req:  contactRequest{Name: "Bob", Email: "bob@example.com"},
		},
		{
			name: "whitespace-only website is allowed",
			req:  contactRequest{Name: "Bob", Email: "bob@example.com", Website: " \t "},
		},
		{
			name:    "missing name",
			req:     contactRequest{Name: "   ", Email: "bob@example.com"},
			wantErr: "name is required",
		},
		{
			name:    "name with header injection",
			req:     contactRequest{Name: "Bob\r\nBcc: x@y.com", Email: "bob@example.com"},
			wantErr: "name is invalid",
		},
		{
			name:    "name too long",
			req:     contactRequest{Name: strings.Repeat("a", 101), Email: "bob@example.com"},
			wantErr: "name is too long",
		},
		{
			name:    "invalid email",
			req:     contactRequest{Name: "Bob", Email: "not-an-email"},
			wantErr: "email is invalid",
		},
		{
			name:    "email with display name",
			req:     contactRequest{Name: "Bob", Email: "Bob <bob@example.com>"},
			wantErr: "email is invalid",
		},
		{
			name:    "body too long",
			req:     contactRequest{Name: "Bob", Email: "bob@example.com", Body: strings.Repeat("a", 5001)},
			wantErr: "body is too long",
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
	req := contactRequest{Name: "  Bob  ", Email: " bob@example.com ", Body: "\n Hello \n"}

	if err := req.validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if req.Name != "Bob" || req.Email != "bob@example.com" || req.Body != "Hello" {
		t.Errorf("fields not trimmed: %+v", req)
	}
}
