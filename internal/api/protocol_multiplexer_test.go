package api

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestStopDrainsInFlightRequest(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(requestStarted)
		<-releaseRequest
		_, _ = io.WriteString(w, "completed")
	})

	httpListener := newMuxListener(listener.Addr(), 1)
	server := &Server{
		server:          &http.Server{Handler: handler},
		muxBaseListener: listener,
		muxHTTPListener: httpListener,
	}
	serveDone := make(chan error, 1)
	acceptDone := make(chan error, 1)
	go func() { serveDone <- server.server.Serve(httpListener) }()
	go func() { acceptDone <- server.acceptMuxConnections(listener, httpListener) }()

	responseDone := make(chan struct{})
	var responseBody string
	var responseErr error
	go func() {
		defer close(responseDone)
		resp, errGet := http.Get("http://" + listener.Addr().String())
		if errGet != nil {
			responseErr = errGet
			return
		}
		defer resp.Body.Close()
		body, errRead := io.ReadAll(resp.Body)
		responseBody = string(body)
		responseErr = errRead
	}()

	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach handler")
	}

	stopDone := make(chan error, 1)
	go func() { stopDone <- server.Stop(context.Background()) }()
	select {
	case errStop := <-stopDone:
		t.Fatalf("Stop returned before the in-flight request completed: %v", errStop)
	case <-time.After(50 * time.Millisecond):
	}

	close(releaseRequest)
	select {
	case errStop := <-stopDone:
		if errStop != nil {
			t.Fatalf("Stop returned an error: %v", errStop)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not return after the in-flight request completed")
	}
	<-responseDone
	if responseErr != nil {
		t.Fatalf("in-flight request failed: %v", responseErr)
	}
	if responseBody != "completed" {
		t.Fatalf("unexpected response body: got %q want %q", responseBody, "completed")
	}

	if errServe := normalizeHTTPServeError(<-serveDone); errServe != nil {
		t.Fatalf("HTTP server returned an error: %v", errServe)
	}
	if errAccept := normalizeListenerError(<-acceptDone); errAccept != nil {
		t.Fatalf("accept loop returned an error: %v", errAccept)
	}
}

func TestAcceptMuxNotBlockedByIdleConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	var routed atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routed.Add(1)
		w.WriteHeader(http.StatusOK)
	})
	srv := httptest.NewUnstartedServer(handler)
	defer srv.Close()

	muxLn := newMuxListener(listener.Addr(), 1024)
	server := &Server{managementRoutesEnabled: atomic.Bool{}}
	server.managementRoutesEnabled.Store(false)

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.acceptMuxConnections(listener, muxLn)
	}()

	srv.Listener = muxLn
	srv.Start()

	// Open an idle TCP connection that never sends any bytes.
	idleConn, err := net.DialTimeout("tcp", listener.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("failed to dial idle connection: %v", err)
	}
	defer idleConn.Close()

	// Give the accept loop time to pick up the idle connection.
	time.Sleep(50 * time.Millisecond)

	// Send a real HTTP request. Before the fix, the accept loop would be
	// blocked on Peek(1) for the idle connection, causing this request to
	// time out.
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + listener.Addr().String() + "/")
	if err != nil {
		listener.Close()
		t.Fatalf("HTTP request failed (accept loop may be blocked by idle connection): %v", err)
	}
	resp.Body.Close()

	listener.Close()

	if routed.Load() == 0 {
		t.Error("expected at least one request to be routed")
	}
}
