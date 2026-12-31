package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// SR d1435a0f
func TestNoReleaseActivation(t *testing.T) {
	applyGroupUnknownArgGuard(rootCmd)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	cobraWorkspace(t, server)

	for _, tc := range []struct {
		path    []string
		unknown string
	}{
		{[]string{"releases", "activate"}, "activate"},
		{[]string{"factory", "release", "activate"}, "release"},
	} {
		path := tc.path
		command, _, err := rootCmd.Find(path)
		if err == nil && command.Name() == "activate" {
			t.Fatalf("%v is still registered", path)
		}
		out, err := runRoot(t, append(path, "rel-1")...)
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("unknown command %q", tc.unknown)) {
			t.Errorf("%v: expected an unknown command, got %v\n%s", path, err, out)
		}
	}
	help, err := runRoot(t, "releases", "--help")
	if err != nil || !strings.Contains(help, "set-reference-revision") || strings.Contains(help, "activate") {
		t.Errorf("releases --help: %v\n%s", err, help)
	}
	if requests != 0 {
		t.Errorf("activation or help sent %d requests", requests)
	}
}

// A PIN refusal must never echo arbitrary fields sent by the server.
func TestReleasePinRedactsUnrecognizedErrors(t *testing.T) {
	err := releaseFailure(422, map[string]any{"error": "unknown", "message": "echo 482913", "pin": "482913"})
	if got := err.Error(); got != "release operation refused (HTTP 422)" {
		t.Fatalf("unsafe refusal: %s", got)
	}
}

func TestReleasePinStatusUsesBodylessGET(t *testing.T) {
	for _, hasPIN := range []bool{false, true} {
		t.Run(fmt.Sprintf("has_pin=%t", hasPIN), func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodGet || r.URL.RequestURI() != "/api/compliance/pin" {
					t.Errorf("unexpected PIN status request: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil || len(body) != 0 {
					t.Errorf("PIN status GET must have no body: %q, error %v", body, err)
				}
				fmt.Fprintf(w, `{"data":{"has_pin":%t}}`, hasPIN)
			}))
			defer server.Close()
			c := newReleasesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			c.SetArgs([]string{"pin", "status", "--json"})
			var out bytes.Buffer
			c.SetOut(&out)
			c.SilenceErrors = true
			c.SilenceUsage = true
			if err := c.Execute(); err != nil {
				t.Fatalf("PIN status failed: %v", err)
			}
			if requests != 1 {
				t.Fatalf("expected one PIN status request, got %d", requests)
			}
			var result map[string]any
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatalf("invalid PIN status output: %v", err)
			}
			if result["has_pin"] != hasPIN {
				t.Fatalf("has_pin = %v, want %t", result["has_pin"], hasPIN)
			}
		})
	}
}

func TestReleasePinSetUsesNativeEndpointAndNeverEchoesPIN(t *testing.T) {
	for _, pin := range []string{"482913", "123", "1234567", "abcd"} {
		t.Run(pin, func(t *testing.T) {
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writes++
				if r.Method != "POST" || r.URL.Path != "/api/compliance/pin" {
					t.Errorf("wrong PIN endpoint")
				}
				var payload map[string]any
				json.NewDecoder(r.Body).Decode(&payload)
				if payload["pin"] != pin {
					t.Error("PIN not transmitted correctly")
				}
				fmt.Fprint(w, `{"data":{"has_pin":true}}`)
			}))
			defer server.Close()
			c := newReleasesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			c.SetArgs([]string{"pin", "set", "--pin-stdin", "--json"})
			c.SetIn(strings.NewReader(pin + "\n"))
			var out bytes.Buffer
			c.SetOut(&out)
			c.SetErr(&out)
			c.SilenceErrors = true
			err := c.Execute()
			if pin == "482913" {
				if err != nil || writes != 1 {
					t.Fatalf("error %v writes %d", err, writes)
				}
			} else if err == nil || writes != 0 {
				t.Fatal("invalid PIN accepted")
			}
			if strings.Contains(out.String(), pin) {
				t.Fatal("PIN echoed")
			}
		})
	}
}

func TestLegacyReleaseCommandsAreThinNativeCompatibility(t *testing.T) {
	for _, args := range [][]string{{"factory", "pin", "set"}} {
		c, _, err := rootCmd.Find(args)
		if err != nil || c.Name() != args[len(args)-1] {
			t.Fatalf("legacy command %v missing", args)
		}
	}
}

func TestReleasePINHiddenTerminal(t *testing.T) {
	if os.Getenv("MP_RELEASE_PIN_PTY_CHILD") == "1" {
		c := &cobra.Command{Use: "pin"}
		c.Flags().Bool("pin-stdin", false, "")
		ackFD, err := strconv.Atoi(os.Getenv("MP_RELEASE_PIN_PTY_ACK"))
		if err != nil {
			t.Fatal(err)
		}
		ack := os.NewFile(uintptr(ackFD), "prompt-ack")
		defer ack.Close()
		c.SetErr(releasePINPromptWriter{Writer: c.ErrOrStderr(), ack: ack})
		pin, err := readReleasePIN(c, os.Getenv("MP_RELEASE_PIN_CONFIRM") == "true")
		if expected := os.Getenv("MP_RELEASE_PIN_ERROR"); expected != "" {
			if err == nil || err.Error() != expected || pin != "" {
				t.Fatalf("expected PIN refusal %q, got %v", expected, err)
			}
		} else if err != nil || pin != "482913" {
			t.Fatalf("hidden PIN read failed: %v", err)
		}
		fmt.Println("PIN read finished")
		return
	}
	if runtime.GOOS == "windows" {
		t.Skip("POSIX pseudo-terminal test")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 required for POSIX pseudo-terminal test")
	}
	script := `import json,os,pty,select,subprocess,sys,termios,time
master,slave=pty.openpty()
original=termios.tcgetattr(slave)
ack_read,ack_write=os.pipe()
inputs=json.loads(sys.argv[2])
prompts=[b"Compliance PIN: ",b"Confirm PIN: "]
env=dict(os.environ,MP_RELEASE_PIN_PTY_CHILD="1",MP_RELEASE_PIN_PTY_ACK=str(ack_read),MP_RELEASE_PIN_CONFIRM=sys.argv[3],MP_RELEASE_PIN_ERROR=sys.argv[4])
p=subprocess.Popen([sys.argv[1],"-test.run=^TestReleasePINHiddenTerminal$"],stdin=slave,stdout=slave,stderr=slave,env=env,pass_fds=(ack_read,))
os.close(ack_read)
seen=b"";sent=0;deadline=time.monotonic()+10
try:
 while time.monotonic()<deadline:
  ready,_,_=select.select([master],[],[],0.1)
  if ready:
   try: chunk=os.read(master,4096)
   except OSError: break
   if not chunk: break
   seen+=chunk
   if sent<len(inputs) and prompts[sent] in seen:
    assert not termios.tcgetattr(slave)[3] & termios.ECHO, "terminal echo enabled at PIN prompt"
    os.write(master,inputs[sent].encode());os.write(ack_write,b"1");sent+=1
  if p.poll() is not None and not select.select([master],[],[],0)[0]: break
 if p.poll() is None: p.kill()
 assert p.wait()==0, "hidden prompt child failed"
 assert all(secret not in seen for secret in [b"482913",b"123456",b"abcd"]), "terminal echoed the PIN"
 assert sent==len(inputs) and b"PIN read finished" in seen, "PIN read did not complete"
 # macOS sets PENDIN itself when a terminal leaves raw mode; it is not a setting the CLI changed.
 settled=lambda a: a[:3]+[a[3]&~getattr(termios,"PENDIN",0)]+a[4:]
 assert settled(termios.tcgetattr(slave))==settled(original), "terminal settings were not restored"
finally:
 os.close(master)
 os.close(slave)
 os.close(ack_write)
 if p.poll() is None: p.kill();p.wait()
`
	for _, tc := range []struct {
		name, expectedError string
		inputs              []string
		confirm             bool
	}{
		{name: "single", inputs: []string{"482913\r"}},
		{name: "confirmation", inputs: []string{"482913\r", "482913\r"}, confirm: true},
		{name: "mismatch", inputs: []string{"482913\r", "123456\r"}, confirm: true, expectedError: "PINs do not match"},
		{name: "invalid", inputs: []string{"abcd\r"}, expectedError: "PIN must be 4–6 digits"},
		{name: "interrupt", inputs: []string{"\x03"}, expectedError: "cannot read PIN"},
		{name: "EOF", inputs: []string{"\x04"}, expectedError: "cannot read PIN"},
		{name: "confirmation interrupt", inputs: []string{"482913\r", "\x03"}, confirm: true, expectedError: "PINs do not match"},
		{name: "editing", inputs: []string{"48291x\x7f3\r"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inputs, err := json.Marshal(tc.inputs)
			if err != nil {
				t.Fatal(err)
			}
			command := exec.Command(python, "-c", script, os.Args[0], string(inputs), strconv.FormatBool(tc.confirm), tc.expectedError)
			if out, err := command.CombinedOutput(); err != nil {
				t.Fatalf("pseudo-terminal check failed: %s", out)
			}
		})
	}
}

// Hold each prompt write until the PTY has checked echo and sent input. This
// reproduces fast input before the prompt writer returns without a timing race.
type releasePINPromptWriter struct {
	io.Writer
	ack io.Reader
}

func (w releasePINPromptWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err == nil && bytes.Contains(p, []byte("PIN: ")) {
		var ack [1]byte
		_, err = io.ReadFull(w.ack, ack[:])
	}
	return n, err
}

// SR-4873-0: a release 404 names the System code and the binding hint, and
// prints nothing else of the response body.
func TestReleaseFailure404NamesTheSystemAndTheBindingHint(t *testing.T) {
	const refusal = `{"error":"system_not_found","detail":"body text 7731"}`
	for _, scenario := range []struct {
		name       string
		listStatus int
		args       []string
	}{
		{"list", 404, []string{"list", "--json"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && scenario.listStatus == 200 {
					fmt.Fprint(w, `{"data":{"items":[{"id":1,"system_id":4,"slug":"current","status":"open"},{"id":2,"system_id":4,"slug":"next","status":"open"}]}}`)
					return
				}
				w.WriteHeader(404)
				fmt.Fprint(w, refusal)
			}))
			defer server.Close()
			cmd := newReleasesCommand(func() (*cliEnv, error) { return nativeCLIEnv(t, server, 4), nil })
			cmd.SetArgs(scenario.args)
			cmd.SetIn(strings.NewReader("482913\n"))
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SilenceErrors = true
			cmd.SilenceUsage = true
			err := cmd.Execute()
			if err == nil {
				t.Fatal("a 404 must fail the command")
			}
			if want := "release operation refused (HTTP 404): system_not_found\nRun 'modernpath status' to check the System binding."; err.Error() != want {
				t.Fatalf("error =\n  %q\nwant\n  %q", err.Error(), want)
			}
		})
	}
}
