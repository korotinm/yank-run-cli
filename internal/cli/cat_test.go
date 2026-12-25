package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/korotinm/yank-run-cli/internal/api"
)

func TestRunCatDoesNotPrintBodyOnContentIntegrityError(t *testing.T) {
	const id = "cea23dd4b87e8b00d19fb9ccaaef93e97353c7353e2070f3baf05aeb3995dff4"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(api.Snippet{ID: id, Body: "tampered"}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer server.Close()

	oldURL, oldTimeout := flagURL, flagTimeout
	flagURL, flagTimeout = server.URL, time.Second
	defer func() {
		flagURL, flagTimeout = oldURL, oldTimeout
	}()

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	os.Stdout = w

	runErr := runCat(nil, []string{id})

	if err := w.Close(); err != nil {
		t.Fatalf("close stdout writer: %v", err)
	}
	os.Stdout = oldStdout
	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("close stdout reader: %v", err)
	}

	if runErr == nil {
		t.Error("runCat() error = nil, want content integrity error")
	}
	if len(output) != 0 {
		t.Errorf("runCat() stdout = %q, want no body on integrity error", output)
	}
}
