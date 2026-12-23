package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modernpath/cli/internal/api"
	"github.com/modernpath/cli/internal/zitadel"
	"golang.org/x/oauth2"
)

// runPrepareJSON runs prepare --json in the current workspace and returns its
// report; prepare exits non-zero in these workspaces (no kit installed).
func runPrepareJSON(t *testing.T) prepareReport {
	t.Helper()
	var out bytes.Buffer
	prepareCmd.SetOut(&out)
	defer prepareCmd.SetOut(nil)
	if err := prepareCmd.Flags().Set("json", "true"); err != nil {
		t.Fatal(err)
	}
	defer prepareCmd.Flags().Set("json", "false")
	_ = runPrepare(prepareCmd, nil)
	var report prepareReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v: %q", err, out.String())
	}
	return report
}

// stubPrepareSystems answers the System listing for system 7 and records the
// bearer each call carried.
func stubPrepareSystems(t *testing.T) *[]string {
	t.Helper()
	var bearers []string
	saved := listSystemsFn
	listSystemsFn = func(apiURL, token string) ([]api.System, error) {
		bearers = append(bearers, token)
		if token != "refreshed-bearer" {
			return nil, api.ErrUnauthorized
		}
		return []api.System{{ID: 7, Name: "system-7"}}, nil
	}
	t.Cleanup(func() { listSystemsFn = saved })
	return &bearers
}

// TestCase 1e5ec105-b47e-4354-a154-511250bdd40a
func TestPrepareRefreshesAnExpiredCredentialBeforeTheSessionCheck(t *testing.T) {
	// SR-5340 criterion b034a7d5: an expired access token with a stored
	// refresh token is refreshed once, saved, and the session is verified.
	root := expiryWorkspace(t, "http://127.0.0.1:1", time.Now().Add(-time.Hour), "rt-1")
	refreshes := stubRefresh(t, 0, time.Now().Add(12*time.Hour))
	bearers := stubPrepareSystems(t)

	report := runPrepareJSON(t)

	if refreshes.Load() != 1 {
		t.Fatalf("want exactly one refresh, got %d", refreshes.Load())
	}
	if report.Session != "authenticated" || report.Access != "reachable" {
		t.Fatalf("a refreshed credential must authenticate: session=%q detail=%q access=%q", report.Session, report.SessionDetail, report.Access)
	}
	if len(*bearers) != 1 || (*bearers)[0] != "refreshed-bearer" {
		t.Fatalf("the session check must carry the refreshed bearer, got %v", *bearers)
	}
	if steps := strings.Join(report.NextSteps, "\n"); strings.Contains(steps, "modernpath auth --") {
		t.Fatalf("no sign-in Next line after a successful refresh: %v", report.NextSteps)
	}
	stored := readAuthFile(t, root)
	if stored["token"] != "refreshed-bearer" || stored["refresh_token"] != "rt-2" {
		t.Fatalf("auth.json must hold the refreshed pair, got %v", stored)
	}
}

// TestCase b0e666b8-0b9a-426d-8139-ff211dc597c2
func TestPrepareReportsAFailedRefreshByItsCause(t *testing.T) {
	// SR-5340 criterion 70e8d54b: a refused refresh or no refresh token asks
	// for a sign-in; a network or server failure is unknown, not a sign-in.
	refused := &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadRequest}, ErrorCode: "invalid_grant"}
	for _, tc := range []struct {
		name         string
		refreshToken string
		refreshErr   error
		session      string
		nextStep     string
		refreshes    int32
	}{
		{"provider refused", "rt-1", refused, "unavailable", "modernpath auth --", 1},
		{"no refresh token", "", nil, "unavailable", "modernpath auth --", 0},
		{"network failure", "rt-1", errors.New("dial tcp 127.0.0.1:443: connect: connection refused"), "unknown", "modernpath auth status", 1},
		{"server failure", "rt-1", &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusServiceUnavailable}}, "unknown", "modernpath auth status", 1},
		{"request timeout", "rt-1", &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusRequestTimeout}}, "unknown", "modernpath auth status", 1},
		{"rate limited", "rt-1", &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusTooManyRequests}}, "unknown", "modernpath auth status", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expiryWorkspace(t, "http://127.0.0.1:1", time.Now().Add(-time.Hour), tc.refreshToken)
			var calls atomic.Int32
			saved := refreshCredentialFn
			refreshCredentialFn = func(ctx context.Context, profile zitadel.Profile, refreshToken string) (*zitadel.Token, error) {
				calls.Add(1)
				return nil, tc.refreshErr
			}
			t.Cleanup(func() { refreshCredentialFn = saved })
			bearers := stubPrepareSystems(t)

			report := runPrepareJSON(t)

			if calls.Load() != tc.refreshes {
				t.Fatalf("refreshes = %d, want %d", calls.Load(), tc.refreshes)
			}
			if report.Session != tc.session {
				t.Fatalf("session = %q (%s), want %q", report.Session, report.SessionDetail, tc.session)
			}
			if len(*bearers) != 0 {
				t.Fatalf("an expired credential must not be sent to the server: %v", *bearers)
			}
			steps := strings.Join(report.NextSteps, "\n")
			if !strings.Contains(steps, tc.nextStep) {
				t.Fatalf("Next lines %v must contain %q", report.NextSteps, tc.nextStep)
			}
			if tc.session == "unknown" && strings.Contains(steps, "modernpath auth --") {
				t.Fatalf("a transient refresh failure must not ask for a sign-in: %v", report.NextSteps)
			}
		})
	}
}
