package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// SR-5496: Existing commands explain how to watch and stop watching work.
func TestWatchingHelpUsesWatchingVocabulary(t *testing.T) {
	tests := []struct {
		args  []string
		words []string
	}{
		{[]string{"focus", "--help"}, []string{"Watch", "Stop watching", "--clear", "--drop"}},
		{[]string{"backlog", "create", "--help"}, []string{"--focus", "watch"}},
	}
	for _, tt := range tests {
		out, err := runRoot(t, tt.args...)
		if err != nil {
			t.Fatalf("help %v: %v", tt.args, err)
		}
		for _, word := range tt.words {
			if !strings.Contains(out, word) {
				t.Errorf("help %v missing %q", tt.args, word)
			}
		}
	}
}

// SR-5496: Human receipts describe watching while preserving the focus endpoint.
func TestWatchingHumanReceipts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/focus" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		switch r.Method {
		case http.MethodPost:
			_, _ = io.WriteString(w, `{"data":{"focus":{"ref_id":42,"ref_kind":"epic","title":"Cart","resolved":true,"set_by":"declared"}}}`)
		case http.MethodDelete:
			_, _ = io.WriteString(w, `{"data":{"ended":[{"ref_id":42,"ref_kind":"epic"}]}}`)
		case http.MethodGet:
			_, _ = io.WriteString(w, `{"data":{"focus_states":[]}}`)
		}
	}))
	defer server.Close()
	env := &cliEnv{APIURL: server.URL, token: "t", SystemID: 42, Root: "."}
	cases := []struct {
		name string
		run  func() error
		want string
	}{
		{"watch", func() error { return runFocusDeclare(env, "42") }, "watching: 42"},
		{"stop", func() error { return runFocusDrop(env, "42") }, "stopped watching: 42"},
		{"clear", func() error { return runFocusClear(env) }, "stopped watching: 42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out []byte
			if err := captureStdout(t, tc.run, &out); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(out), tc.want) {
				t.Errorf("got %q, want %q", out, tc.want)
			}
		})
	}
}

// SR-5496: A bad reference explains which record the caller can watch.
func TestWatchingInvalidReference(t *testing.T) {
	_, _, err := focusReference("invalid", "")
	if err == nil || !strings.HasPrefix(err.Error(), "to watch") {
		t.Fatalf("unexpected watching error: %v", err)
	}
}
