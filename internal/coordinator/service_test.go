package coordinator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/YujiItad0ri100/Nebula/internal/store"
)

func testService(t *testing.T, lease time.Duration) *Service {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db, Config{LeaseDuration: lease, MaxAttempts: 2})
}
func call(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &b)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}
func TestRejectStaleFencingToken(t *testing.T) {
	s := testService(t, 5*time.Second)
	h := s.Handler()
	reg := call(t, h, "POST", "/v1/workers/register", map[string]any{"name": "worker-a", "hostname": "host", "cpu_cores": 2, "slots": 1})
	if reg.Code != 201 {
		t.Fatalf("register: %d %s", reg.Code, reg.Body)
	}
	var a struct {
		ID string `json:"worker_id"`
	}
	_ = json.Unmarshal(reg.Body.Bytes(), &a)
	job := call(t, h, "POST", "/v1/jobs", map[string]any{"type": "monte-carlo-pi", "tasks": 1, "samples_per_task": 1000})
	if job.Code != 201 {
		t.Fatalf("submit: %d %s", job.Code, job.Body)
	}
	first := call(t, h, "POST", "/v1/tasks/claim", map[string]string{"worker_id": a.ID})
	var c1 struct {
		Task *struct {
			ID       string `json:"id"`
			WorkerID string `json:"worker_id"`
			Token    int64  `json:"fencing_token"`
		} `json:"task"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &c1); err != nil || c1.Task == nil {
		t.Fatalf("first claim: %s (%v)", first.Body, err)
	}
	// Expire the first owner's lease deterministically without sleeping.
	_, err := s.db.Exec("UPDATE tasks SET lease_expires_at=? WHERE status='running'", time.Now().Add(-time.Second).UnixNano())
	if err != nil {
		t.Fatal(err)
	}
	reg2 := call(t, h, "POST", "/v1/workers/register", map[string]any{"name": "worker-b", "hostname": "host", "cpu_cores": 2, "slots": 1})
	var b struct {
		ID string `json:"worker_id"`
	}
	_ = json.Unmarshal(reg2.Body.Bytes(), &b)
	second := call(t, h, "POST", "/v1/tasks/claim", map[string]string{"worker_id": b.ID})
	var c2 struct {
		Task *struct {
			ID    string `json:"id"`
			Token int64  `json:"fencing_token"`
		} `json:"task"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &c2); err != nil || c2.Task == nil {
		t.Fatalf("second claim: %s (%v)", second.Body, err)
	}
	if c2.Task.Token <= c1.Task.Token {
		t.Fatalf("fencing token did not increase: %d <= %d", c2.Task.Token, c1.Task.Token)
	}
	stale := call(t, h, "POST", "/v1/tasks/"+c1.Task.ID+"/result", map[string]any{"worker_id": a.ID, "fencing_token": c1.Task.Token, "result": map[string]any{"samples": 1000, "inside": 750}})
	if stale.Code != 409 {
		t.Fatalf("stale result got %d; want 409: %s", stale.Code, stale.Body)
	}
	valid := call(t, h, "POST", "/v1/tasks/"+c2.Task.ID+"/result", map[string]any{"worker_id": b.ID, "fencing_token": c2.Task.Token, "result": map[string]any{"samples": 1000, "inside": 750}})
	if valid.Code != 200 {
		t.Fatalf("current result got %d: %s", valid.Code, valid.Body)
	}
}
