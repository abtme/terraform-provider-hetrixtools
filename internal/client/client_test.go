package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func i(v int64) *int64 { return &v }

func newTest(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New("TOKEN123", WithBaseURL(srv.URL), WithRequestInterval(0))
}

func base() UptimeMonitorInput {
	return UptimeMonitorInput{Type: TypeService, Name: "n", Target: "example.com", Port: i(80), Timeout: 10,
		Frequency: i(1), FailsBefore: i(3), Locations: []string{"amsterdam", "london", "frankfurt"}}
}

// The legacy add endpoint ignores MID and creates duplicates, so edits must hit
// /uptime/edit/ and creates must never send a MID. Verified against the live API.
func TestCreateUsesAddWithoutMIDAndUpdateUsesEdit(t *testing.T) {
	var paths []string
	var bodies []map[string]any
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		paths, bodies = append(paths, r.URL.Path), append(bodies, m)
		io.WriteString(w, `{"status":"SUCCESS","monitor_id":"abc","action":"x"}`)
	})
	in := base()
	in.MID = "should-be-dropped"
	if _, _, err := c.CreateUptimeMonitor(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if err := c.UpdateUptimeMonitor(context.Background(), "abc", base()); err != nil {
		t.Fatal(err)
	}
	if paths[0] != "/v2/TOKEN123/uptime/add/" || paths[1] != "/v2/TOKEN123/uptime/edit/" {
		t.Fatalf("paths = %v", paths)
	}
	if _, ok := bodies[0]["MID"]; ok {
		t.Error("create sent MID")
	}
	if bodies[1]["MID"] != "abc" {
		t.Errorf("update MID = %v", bodies[1]["MID"])
	}
}

func TestPayloadPerType(t *testing.T) {
	svc := base()
	p, err := svc.payload()
	if err != nil {
		t.Fatal(err)
	}
	if p["Type"] != 2 || p["Port"] != int64(80) {
		t.Errorf("service payload: type=%v port=%v", p["Type"], p["Port"])
	}
	ping := base()
	ping.Type, ping.Port = TypePing, i(80)
	if p, _ = ping.payload(); p["Port"] != "" {
		t.Errorf("ping must send an empty Port (a port makes it a service monitor), got %v", p["Port"])
	}
	hb := UptimeMonitorInput{Type: TypeHeartbeat, Name: "h", Timeout: 300, Grace: i(60)}
	p, _ = hb.payload()
	if p["Type"] != 9 || p["Grace"] != int64(60) {
		t.Errorf("heartbeat payload: %v", p)
	}
	if _, has := p["Locations"]; has {
		t.Error("heartbeat must not send Locations")
	}
	bad := base()
	bad.Locations = []string{"atlantis"}
	if _, err := bad.payload(); err == nil {
		t.Error("unknown location accepted")
	}
	locs := p2locs(t, base())
	if !locs["ams"] || !locs["lon"] || !locs["fra"] || locs["nyc"] {
		t.Errorf("location codes wrong: %v", locs)
	}
}

func p2locs(t *testing.T, in UptimeMonitorInput) map[string]bool {
	t.Helper()
	p, err := in.payload()
	if err != nil {
		t.Fatal(err)
	}
	return p["Locations"].(map[string]bool)
}

// Legacy endpoints report failures as HTTP 200 with status ERROR.
func TestLegacyErrorOn200(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"ERROR","error_message":"select at least 3 monitoring locations"}`)
	})
	_, _, err := c.CreateUptimeMonitor(context.Background(), base())
	if err == nil || !strings.Contains(err.Error(), "at least 3") {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteMissingMonitorIsNotAnError(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"ERROR","error_message":"monitor id does not exist"}`)
	})
	if err := c.DeleteUptimeMonitor(context.Background(), "gone"); err != nil {
		t.Fatal(err)
	}
}

func TestV3UsesBearerAndTokenNeverInURLOrErrors(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer TOKEN123" || strings.Contains(r.URL.String(), "TOKEN123") {
			t.Errorf("bad v3 auth: %q %s", r.Header.Get("Authorization"), r.URL)
		}
		w.WriteHeader(400)
		io.WriteString(w, `{"status":"bad_request","message":"invalid endpoint"}`)
	})
	_, err := c.GetJSON(context.Background(), "/x", nil)
	if err == nil || strings.Contains(err.Error(), "TOKEN123") {
		t.Fatalf("err = %v", err)
	}
}

func TestRateLimitIsRetried(t *testing.T) {
	var n atomic.Int32
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	})
	if _, err := c.GetJSON(context.Background(), "/x", nil); err != nil {
		t.Fatal(err)
	}
	if n.Load() != 2 {
		t.Fatalf("calls = %d", n.Load())
	}
}

// Writes must not be retried on network errors: the first attempt may have landed.
func TestWriteNotRetriedOnNetworkError(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		hj := w.(http.Hijacker)
		conn, _, _ := hj.Hijack()
		conn.Close()
	}))
	defer srv.Close()
	c := New("TOKEN123", WithBaseURL(srv.URL), WithRequestInterval(0))
	_, _, err := c.CreateUptimeMonitor(context.Background(), base())
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "TOKEN123") {
		t.Errorf("token leaked in error: %v", err)
	}
	if n.Load() != 1 {
		t.Fatalf("write attempted %d times", n.Load())
	}
}

func TestWaitForUptimeMonitorPollsUntilVisible(t *testing.T) {
	old, oldI := PollTimeout, PollInterval
	PollTimeout, PollInterval = 5*time.Second, 10*time.Millisecond
	defer func() { PollTimeout, PollInterval = old, oldI }()
	var n atomic.Int32
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) < 3 {
			io.WriteString(w, `{"monitors":[],"meta":{"pagination":{"last":0}}}`)
			return
		}
		io.WriteString(w, `{"monitors":[{"id":"abc","name":"x","type":"ping"}],"meta":{"pagination":{"last":1}}}`)
	})
	m, err := c.WaitForUptimeMonitor(context.Background(), "abc", nil)
	if err != nil || m == nil || m.ID != "abc" {
		t.Fatalf("m=%v err=%v", m, err)
	}
}

func TestPollTimeoutIsDistinguishable(t *testing.T) {
	old, oldI := PollTimeout, PollInterval
	PollTimeout, PollInterval = 30*time.Millisecond, 10*time.Millisecond
	defer func() { PollTimeout, PollInterval = old, oldI }()
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"monitors":[{"id":"abc","name":"stale"}],"meta":{"pagination":{"last":1}}}`)
	})
	m, err := c.WaitForUptimeMonitor(context.Background(), "abc", func(m *UptimeMonitor) bool { return m.Name == "fresh" })
	if err == nil || !strings.Contains(err.Error(), ErrPollTimeout.Error()) {
		t.Fatalf("err = %v", err)
	}
	if m == nil || m.Name != "stale" {
		t.Errorf("last value not returned: %v", m)
	}
}
