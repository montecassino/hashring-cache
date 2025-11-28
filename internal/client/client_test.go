package client

import (
	"testing"
	"github.com/hashring-cache/internal/server"
)

func TestClient_SetAndGet(t *testing.T) {
	shutdown1 := server.SpinServer("127.0.0.1:9001")
	defer shutdown1()

	shutdown2 := server.SpinServer("127.0.0.1:9002")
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