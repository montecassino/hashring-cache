package client

import (
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/hashring-cache/internal/server"
)

func startTestServer(addr string) func() {
	srv := server.NewServer()
	httpSrv := &http.Server{
		Addr: addr,
		Handler: nil, 
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/set", srv.SetHandler)
	mux.HandleFunc("/get", srv.GetHandler)

	httpSrv.Handler = mux

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			_, _ = os.Stderr.Write([]byte("Test server error: " + err.Error() + "\n"))
		}
	}()

	time.Sleep(50 * time.Millisecond) // let it start for a while

	return func() {
		_ = httpSrv.Close()
		wg.Wait()
	}
}

func TestClient_SetAndGet(t *testing.T) {
	shutdown1 := startTestServer("127.0.0.1:9001")
	defer shutdown1()

	shutdown2 := startTestServer("127.0.0.1:9002")
	defer shutdown2()

	nodes := []string{"127.0.0.1:9001", "127.0.0.1:9002"}
	client := NewClient(nodes)

	err := client.Set("color", "blue")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, err := client.Get("color")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "blue" {
		t.Errorf("Expected 'blue', got %q", val)
	}

	// Test missing key
	_, err = client.Get("missing")
	if err == nil {
		t.Error("Expected error for missing key")
	} else {
		t.Log("Got expected error:", err)
	}

}