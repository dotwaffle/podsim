package session

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/sim"
)

func TestStreamHTTPStoppedHasNoRetryAfterAndBusyCountsShed(t *testing.T) {
	t.Parallel()
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)

	p := s.publisher()
	if p == nil {
		t.Fatal("publisher is nil")
	}

	// Fill admission slots to trigger busy 503 with Retry-After and shed metric.
	p.mu.Lock()
	dummies := make([]*streamSubscriber, streamConnections)
	for index := range dummies {
		dummies[index] = &streamSubscriber{}
		p.clients[dummies[index]] = true
	}
	p.mu.Unlock()

	busyRec := httptest.NewRecorder()
	s.streamHTTP(busyRec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/api/state/stream", http.NoBody))
	if busyRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("busy status = %d, want 503", busyRec.Code)
	}
	if busyRec.Header().Get("Retry-After") != "1" {
		t.Fatalf("busy Retry-After = %q, want 1", busyRec.Header().Get("Retry-After"))
	}
	if !strings.Contains(busyRec.Body.String(), "state stream busy") {
		t.Fatalf("busy body = %q", busyRec.Body.String())
	}
	if got := s.Metrics().HTTPSheds; got != 1 {
		t.Fatalf("HTTPSheds = %d, want 1", got)
	}

	// Mark publisher stopped: must return 503 without Retry-After and not count as busy shed.
	p.mu.Lock()
	for _, dummy := range dummies {
		delete(p.clients, dummy)
	}
	p.stopped = true
	p.mu.Unlock()

	stopRec := httptest.NewRecorder()
	s.streamHTTP(stopRec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/api/state/stream", http.NoBody))
	if stopRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("stopped status = %d, want 503", stopRec.Code)
	}
	if got := stopRec.Header().Get("Retry-After"); got != "" {
		t.Fatalf("stopped Retry-After = %q, want empty", got)
	}
	if !strings.Contains(stopRec.Body.String(), "server stopping") {
		t.Fatalf("stopped body = %q", stopRec.Body.String())
	}
	if got := s.Metrics().HTTPSheds; got != 1 {
		t.Fatalf("HTTPSheds after stop = %d, want 1", got)
	}
}

func TestHEADRequestsReturnEmptyBodyWithoutErrors(t *testing.T) {
	t.Parallel()
	search, _ := placeFixture(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, placeFixtureJSON)
	})
	var logs bytes.Buffer
	s, err := NewWithProject(project.Default(), WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}
	s.places = search
	t.Cleanup(s.Close)

	server := httptest.NewServer(s.HandlerFS(fstest.MapFS{}))
	t.Cleanup(server.Close)
	client := server.Client()

	paths := []struct {
		path   string
		accept string
	}{
		{"/healthz", ""},
		{"/api/topology", ""},
		{"/api/project", ""},
		{"/api/places?q=London", ""},
		{"/api/state", StateMediaType},
	}
	for _, tc := range paths {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodHead, server.URL+tc.path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		if tc.accept != "" {
			req.Header.Set("Accept", tc.accept)
		}
		req.Header.Set("Accept-Encoding", "gzip")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("HEAD %s: %v", tc.path, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			t.Fatalf("HEAD %s read: %v", tc.path, readErr)
		}
		if resp.StatusCode != http.StatusOK || len(body) != 0 {
			t.Fatalf("HEAD %s: status=%d body=%q", tc.path, resp.StatusCode, body)
		}
	}
	if strings.Contains(logs.String(), "level=ERROR") || strings.Contains(logs.String(), "body not allowed") {
		t.Fatalf("unexpected error logs on HEAD requests:\n%s", logs.String())
	}
}

func TestPlaceSearchClientCancelIsNotBadGateway(t *testing.T) {
	t.Parallel()
	started := make(chan struct{})
	release := make(chan struct{})
	search, _ := placeFixture(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
			_, _ = io.WriteString(w, placeFixtureJSON)
		}
	})
	t.Cleanup(func() { close(release) })

	var logs bytes.Buffer
	s, err := NewWithProject(project.Default(), WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}
	s.places = search
	t.Cleanup(s.Close)

	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "http://example.com/api/places?q=London", http.NoBody)
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.placesHTTP(rec, req)
	}()
	<-started
	cancel()
	<-done
	if rec.Code == http.StatusBadGateway {
		t.Fatalf("canceled place search returned 502: %s", rec.Body.String())
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled place search status = %d, want 503", rec.Code)
	}
}

func TestCompressedResponseUnwrapAndFinishBody(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	zw, err := gzip.NewWriterLevel(rec, gzip.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	cr := &compressedResponse{ResponseWriter: rec, writer: zw, bodyAllowed: true}
	if cr.Unwrap() != rec {
		t.Fatal("Unwrap did not return underlying ResponseWriter")
	}
	if _, err := cr.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := cr.finishBody(); err != nil {
		t.Fatal(err)
	}
	if err := cr.finishBody(); err != nil {
		t.Fatalf("second finishBody failed: %v", err)
	}
}

func TestRejectAndBackupTimeoutWhenStoreBlocks(t *testing.T) {
	t.Parallel()
	blockReject := make(chan struct{})
	t.Cleanup(func() { close(blockReject) })
	store := &fakeStore{blockReject: blockReject}
	s := newSession(newPersistence(store), nil)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := s.startRejected(ctx, rejectInput{
		err:     context.DeadlineExceeded,
		reason:  "invalid_state",
		project: project.Default(),
	}); err != nil {
		t.Fatal(err)
	}
	if s.persist.enabled.Load() {
		t.Fatal("saving remained enabled after timed-out Reject")
	}

	blockBackup := make(chan struct{})
	t.Cleanup(func() { close(blockBackup) })
	backupStore := &fakeStore{blockBackup: blockBackup}
	bs := newSession(newPersistence(backupStore), nil)
	bctx, bcancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer bcancel()
	bs.backUpDegraded(bctx, sim.RestoreResult{Tier: sim.RestoreLogical})
	if len(backupStore.callList()) != 1 || backupStore.callList()[0] != "backup" {
		t.Fatalf("backup calls = %v, want [backup]", backupStore.callList())
	}
}
