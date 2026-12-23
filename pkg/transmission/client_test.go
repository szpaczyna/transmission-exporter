package transmission

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := New(ClientParams{Host: server.URL, User: "user", Password: "pass"})
	require.NoError(t, err)
	return client
}

func TestClientSessionIDRetry(t *testing.T) {
	var requests int32
	var sawSessionID atomic.Value

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.Header().Set(sessionIDHeader, "session-123")
			w.WriteHeader(http.StatusConflict)
			return
		}
		sawSessionID.Store(r.Header.Get(sessionIDHeader))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"success","arguments":{"version":"4.0.5 (abc123)"}}`))
	})

	session, err := client.SessionGet(context.Background())
	require.NoError(t, err)
	assert.Equal(t, Version("4.0.5 (abc123)"), session.Version)
	assert.Equal(t, int32(2), atomic.LoadInt32(&requests))
	assert.Equal(t, "session-123", sawSessionID.Load())
}

func TestClientErrorResponse(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("401 Unauthorized"))
	})

	_, err := client.SessionGet(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestClientUnsuccessfulResult(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"error","arguments":{}}`))
	})

	_, err := client.SessionGet(context.Background())
	require.Error(t, err)
	assert.Equal(t, "error", err.Error())
}

func TestClientConcurrentRequests(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(sessionIDHeader) == "" {
			w.Header().Set(sessionIDHeader, "session-id")
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"success","arguments":{"torrentCount":0}}`))
	})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				_, err := client.SessionStats(context.Background())
				assert.NoError(t, err)
			}
		}()
	}
	wg.Wait()
}

func TestVersionSem(t *testing.T) {
	assert.Equal(t, "4.0.5", Version("4.0.5 (abc123)").Sem())
	assert.Equal(t, "", Version("4.0.5").Sem())
}
