package contacts

import (
	"strings"
	"testing"
)

func TestContactRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     ContactRequest
		wantErr string
	}{
		{
			name: "valid",
			req:  ContactRequest{Name: "Bob", Email: "bob@example.com", Body: "Hello"},
		},
		{
			name: "empty body is allowed",
			req:  ContactRequest{Name: "Bob", Email: "bob@example.com"},
		},
		{
			name: "whitespace-only website is allowed",
			req:  ContactRequest{Name: "Bob", Email: "bob@example.com", Website: " \t "},
		},
		{
			name:    "missing name",
			req:     ContactRequest{Name: "   ", Email: "bob@example.com"},
			wantErr: "name is required",
		},
		{
			name:    "name with header injection",
			req:     ContactRequest{Name: "Bob\r\nBcc: x@y.com", Email: "bob@example.com"},
			wantErr: "name is invalid",
		},
		{
			name:    "name too long",
			req:     ContactRequest{Name: strings.Repeat("a", 101), Email: "bob@example.com"},
			wantErr: "name is too long",
		},
		{
			name:    "invalid email",
			req:     ContactRequest{Name: "Bob", Email: "not-an-email"},
			wantErr: "email is invalid",
		},
		{
			name:    "email with display name",
			req:     ContactRequest{Name: "Bob", Email: "Bob <bob@example.com>"},
			wantErr: "email is invalid",
		},
		{
			name:    "body too long",
			req:     ContactRequest{Name: "Bob", Email: "bob@example.com", Body: strings.Repeat("a", 5001)},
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
	req := ContactRequest{Name: "  Bob  ", Email: " bob@example.com ", Body: "\n Hello \n"}

	if err := req.validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if req.Name != "Bob" || req.Email != "bob@example.com" || req.Body != "Hello" {
		t.Errorf("fields not trimmed: %+v", req)
	}
}
