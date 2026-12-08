package contacts

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeMailer struct {
	called  bool
	subject string
	body    string
	replyTo string
	err     error
}

func (f *fakeMailer) Send(subject, body, replyTo string) error {
	f.called = true
	f.subject = subject
	f.body = body
	f.replyTo = replyTo
	return f.err
}

func doContact(t *testing.T, mailer *fakeMailer, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewHandler(mailer).Contact(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return got
}

func TestContactSendsMail(t *testing.T) {
	mailer := &fakeMailer{}

	rec := doContact(t, mailer, `{"firstName":"Bob","lastName":"Martin","email":"bob@example.com","company":"Acme","message":"Hello","website":""}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := decode(t, rec); got["status"] != "sent" {
		t.Errorf("response = %v, want status sent", got)
	}
	if !mailer.called {
		t.Fatal("mailer was not called")
	}
	if mailer.replyTo != "bob@example.com" {
		t.Errorf("replyTo = %q, want bob@example.com", mailer.replyTo)
	}
	if !strings.Contains(mailer.subject, "Bob Martin") {
		t.Errorf("subject = %q, want it to contain the name", mailer.subject)
	}
	for _, want := range []string{"Bob", "Martin", "bob@example.com", "Acme", "Hello"} {
		if !strings.Contains(mailer.body, want) {
			t.Errorf("body = %q, want it to contain %q", mailer.body, want)
		}
	}
}

func TestContactAcceptsNullOptionals(t *testing.T) {
	mailer := &fakeMailer{}
	rec := doContact(t, mailer, `{"firstName":"Bob","lastName":"Martin","email":"bob@example.com","company":null,"message":null,"website":null}`)
	if rec.Code != http.StatusOK || !mailer.called || !strings.Contains(mailer.subject, "Bob Martin") {
		t.Fatalf("status = %d, mail sent = %t, subject = %q", rec.Code, mailer.called, mailer.subject)
	}
}

func TestContactHoneypotRespondsWithoutSendingMail(t *testing.T) {
	for _, body := range []string{
		`{"firstName":"Bob","lastName":"Martin","email":"bob@example.com","website":"https://example.com"}`,
		`{"website":" https://example.com "}`,
	} {
		mailer := &fakeMailer{}
		rec := doContact(t, mailer, body)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := decode(t, rec); len(got) != 1 || got["status"] != "sent" {
			t.Errorf("response = %v, want status sent", got)
		}
		if mailer.called {
			t.Error("mailer should not be called")
		}
	}
}

func TestContactRejectsBadRequests(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"invalid JSON", `{not json`, "Invalid request body"},
		{"validation error", `{"firstName":"","lastName":"Martin","email":"bob@example.com"}`, "firstName is required"},
		{"null required name", `{"firstName":null,"lastName":"Martin","email":"bob@example.com"}`, "firstName is required"},
		{"invalid first name type", `{"firstName":42,"lastName":"Martin","email":"bob@example.com"}`, "Invalid request body"},
		{"first name with line break", `{"firstName":"Bob\r\nextra","lastName":"Martin","email":"bob@example.com"}`, "firstName is invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mailer := &fakeMailer{}

			rec := doContact(t, mailer, tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
			if got := decode(t, rec); got["error"] != tt.wantErr {
				t.Errorf("error = %q, want %q", got["error"], tt.wantErr)
			}
			if mailer.called {
				t.Error("mailer should not be called")
			}
		})
	}
}

func TestContactMailFailure(t *testing.T) {
	prev := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(prev) })

	mailer := &fakeMailer{err: errors.New("smtp down")}

	rec := doContact(t, mailer, `{"firstName":"Bob","lastName":"Martin","email":"bob@example.com","message":"Hello"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	got := decode(t, rec)
	if got["error"] != "Could not send message" {
		t.Errorf("error = %q, want generic message", got["error"])
	}
	if strings.Contains(got["error"], "smtp down") {
		t.Error("internal error leaked to client")
	}
}

func TestContactRejectsLargeBody(t *testing.T) {
	mailer := &fakeMailer{}
	body := `{"firstName":"Bob","lastName":"Martin","email":"bob@example.com","message":"` +
		strings.Repeat("a", maxBodyBytes) + `"}`

	rec := doContact(t, mailer, body)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	if mailer.called {
		t.Error("mailer should not be called")
	}
}
