package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetVerifiesContentID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		responseID string
		body       string
		wantErr    bool
	}{
		{
			name: "ascii",
			id:   "65fc12be8f0f47e291c57db9fabd7f7d8e85bbeb1e25d55806e52ea4596d5339",
			body: "kubectl get pods",
		},
		{
			name: "unicode",
			id:   "9c603ca51855213469d518006a41b8f28c53ff8e10d67101ead2924612177e9a",
			body: "printf 'привет 👋'\n",
		},
		{
			name: "spaces are preserved",
			id:   "fa2938f4b588cb76105878a3c6cf6c21a1a93c8d8a65a7125f26a0444ec6b746",
			body: "  echo  a  \n",
		},
		{
			name: "CRLF is preserved",
			id:   "a9597d99af0989a1f61ec77f6fc1077242deb61f81d3289aebf0c5ac7af984eb",
			body: "echo one\r\necho two\r\n",
		},
		{
			name: "no final newline",
			id:   "f00293d2bcab9ae6e4b5e81fb4752d3a2e64e8c887bde9fe40b12bf33553b92e",
			body: "printf done",
		},
		{
			name: "final newline",
			id:   "0ae60ce8b15c6ffdf4e9c4132e667181da0a30088af07a710955dcde99939af8",
			body: "printf done\n",
		},
		{
			name:    "body does not match requested id",
			id:      "cea23dd4b87e8b00d19fb9ccaaef93e97353c7353e2070f3baf05aeb3995dff4",
			body:    "tampered",
			wantErr: true,
		},
		{
			name:       "response id does not match requested id",
			id:         "cea23dd4b87e8b00d19fb9ccaaef93e97353c7353e2070f3baf05aeb3995dff4",
			responseID: "d9298a10d1b0735837dc4bd85dac641b0f3cef27a47e5d53a54f2f3f5b2fcffa",
			body:       "other",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responseID := tt.responseID
			if responseID == "" {
				responseID = tt.id
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/snippets/"+tt.id {
					t.Errorf("request path = %q, want %q", r.URL.Path, "/api/snippets/"+tt.id)
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(Snippet{ID: responseID, Body: tt.body}); err != nil {
					t.Errorf("encode response: %v", err)
				}
			}))
			defer server.Close()

			snip, err := New(server.URL, time.Second, "test").Get(tt.id)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Get() error = nil, want content integrity error")
				}
				if !strings.Contains(err.Error(), "content integrity") {
					t.Errorf("Get() error = %q, want content integrity error", err)
				}
				if snip != nil {
					t.Errorf("Get() snippet = %+v, want nil on integrity error", snip)
				}
				return
			}

			if err != nil {
				t.Fatalf("Get() unexpected error: %v", err)
			}
			if snip.Body != tt.body {
				t.Errorf("Get() body = %q, want exact body %q", snip.Body, tt.body)
			}
			if snip.ID != tt.id {
				t.Errorf("Get() id = %q, want %q", snip.ID, tt.id)
			}
		})
	}
}
