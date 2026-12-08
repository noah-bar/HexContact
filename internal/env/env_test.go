package env

import (
	"os"
	"path/filepath"
	"testing"
)

// unset retire une variable pendant le test et la restaure à la fin.
func unset(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	os.Unsetenv(key)
}

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	for _, k := range []string{"ENV_TEST_PLAIN", "ENV_TEST_DOUBLE", "ENV_TEST_SINGLE", "ENV_TEST_SPACES", "ENV_TEST_EQUALS"} {
		unset(t, k)
	}

	path := writeEnvFile(t, `
# comment
ENV_TEST_PLAIN=plain
ENV_TEST_DOUBLE="double quoted"
ENV_TEST_SINGLE='single quoted'
  ENV_TEST_SPACES  =  spaced
ENV_TEST_EQUALS=a=b
line without separator
`)

	if err := Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := map[string]string{
		"ENV_TEST_PLAIN":  "plain",
		"ENV_TEST_DOUBLE": "double quoted",
		"ENV_TEST_SINGLE": "single quoted",
		"ENV_TEST_SPACES": "spaced",
		"ENV_TEST_EQUALS": "a=b",
	}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestLoadDoesNotOverrideExisting(t *testing.T) {
	t.Setenv("ENV_TEST_EXISTING", "from-env")

	path := writeEnvFile(t, "ENV_TEST_EXISTING=from-file\n")

	if err := Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := os.Getenv("ENV_TEST_EXISTING"); got != "from-env" {
		t.Errorf("ENV_TEST_EXISTING = %q, want from-env", got)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if err := Load(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Errorf("Load on missing file: %v, want nil", err)
	}
}

func TestLoadInvalidKey(t *testing.T) {
	path := writeEnvFile(t, "=value\n")

	if err := Load(path); err == nil {
		t.Error("Load with empty key: want error, got nil")
	}
}

func TestUnquote(t *testing.T) {
	tests := map[string]string{
		`"double"`:              "double",
		`'single'`:              "single",
		`"mismatch'`:            `"mismatch'`,
		`"`:                     `"`,
		`""`:                    "",
		`["a","b"]`:             `["a","b"]`,
		`"keep "inner" quotes"`: `keep "inner" quotes`,
	}
	for in, want := range tests {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%q) = %q, want %q", in, got, want)
		}
	}
}
