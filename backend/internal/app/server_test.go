package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestServeHTTPStartsAndShutsDown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve server address: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release server address: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- ServeHTTP(ctx, address, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}), time.Second)
	}()

	waitForTCPServer(t, address)

	response, err := testHTTPClient().Get("http://" + address)
	if err != nil {
		t.Fatalf("request running server: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected status: got %d, want %d", response.StatusCode, http.StatusNoContent)
	}

	cancel()
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatalf("serve HTTP server: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop after context cancellation")
	}
}

func TestServeHTTPReturnsListenFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve server address: %v", err)
	}
	defer func() {
		if err := listener.Close(); err != nil {
			t.Errorf("close reserved listener: %v", err)
		}
	}()

	err = ServeHTTP(context.Background(), listener.Addr().String(), http.NotFoundHandler(), time.Second)
	if err == nil {
		t.Fatal("expected listen failure")
	}
	if !strings.Contains(err.Error(), "listen for HTTP server") {
		t.Fatalf("expected a descriptive listen failure, got %v", err)
	}
}

func TestServeHTTPGracefullyWaitsForActiveRequest(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve server address: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release server address: %v", err)
	}

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- ServeHTTP(ctx, address, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(requestStarted)
			<-releaseRequest
			w.WriteHeader(http.StatusNoContent)
		}), time.Second)
	}()

	waitForTCPServer(t, address)
	responseDone := make(chan error, 1)
	go func() {
		response, err := testHTTPClient().Get("http://" + address)
		if err == nil {
			err = response.Body.Close()
			if response.StatusCode != http.StatusNoContent {
				err = fmt.Errorf("unexpected status: got %d, want %d", response.StatusCode, http.StatusNoContent)
			}
		}
		responseDone <- err
	}()

	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach handler")
	}
	cancel()
	waitForListenerShutdown(t, address, serverDone)
	close(releaseRequest)

	select {
	case err := <-responseDone:
		if err != nil {
			t.Fatalf("finish active request: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("active request did not finish")
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatalf("serve HTTP server: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop after active request finished")
	}
}

func TestServeHTTPReturnsShutdownTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve server address: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release server address: %v", err)
	}

	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	defer close(releaseRequest)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serverDone := make(chan error, 1)
	go func() {
		serverDone <- ServeHTTP(ctx, address, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			close(requestStarted)
			<-releaseRequest
		}), 20*time.Millisecond)
	}()

	waitForTCPServer(t, address)
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		response, _ := testHTTPClient().Get("http://" + address)
		if response != nil {
			if err := response.Body.Close(); err != nil {
				t.Errorf("close response body: %v", err)
			}
		}
	}()
	select {
	case <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach handler")
	}

	cancel()
	select {
	case err := <-serverDone:
		if err == nil || !strings.Contains(err.Error(), "gracefully shut down HTTP server") {
			t.Fatalf("expected shutdown timeout error, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not return after shutdown timeout")
	}
	<-requestDone
}

func TestServeHTTPRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name            string
		ctx             context.Context
		address         string
		handler         http.Handler
		shutdownTimeout time.Duration
	}{
		{name: "missing context", address: "127.0.0.1:0", handler: http.NotFoundHandler(), shutdownTimeout: time.Second},
		{name: "missing address", ctx: context.Background(), handler: http.NotFoundHandler(), shutdownTimeout: time.Second},
		{name: "missing handler", ctx: context.Background(), address: "127.0.0.1:0", shutdownTimeout: time.Second},
		{name: "invalid shutdown timeout", ctx: context.Background(), address: "127.0.0.1:0", handler: http.NotFoundHandler()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ServeHTTP(test.ctx, test.address, test.handler, test.shutdownTimeout); err == nil {
				t.Fatal("expected invalid options to return an error")
			}
		})
	}
}

func waitForTCPServer(t *testing.T, address string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			if err := connection.Close(); err != nil {
				t.Errorf("close readiness connection: %v", err)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server did not accept connections before timeout")
}

func waitForListenerShutdown(t *testing.T, address string, serverDone <-chan error) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-serverDone:
			t.Fatalf("server stopped before active request was released: %v", err)
		default:
		}

		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err != nil {
			return
		}
		if err := connection.Close(); err != nil {
			t.Errorf("close listener probe: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server listener remained open while shutdown was pending")
}

func testHTTPClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Second}
}
