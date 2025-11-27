package client

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashring-cache/internal/hashring"
)

type Client struct {
	ring *hashring.HashRing
}

func NewClient(nodes []string) *Client {
	return &Client{
		ring : hashring.NewHashRing(nodes, 100),
	}
} 

func (c *Client) Set(key string, value string) error {
	node_addr := c.ring.GetNode(key)
	target_url := fmt.Sprintf("http://%s/set", node_addr)

	params := url.Values{}
	params.Add("key", key)
	params.Add("value", value)

	full_url := target_url + "?" + params.Encode()

	resp, err := http.Post(full_url, "text/plain", nil)
	if err != nil {
		return fmt.Errorf("failed to set key %q on node %s: %w", key, node_addr, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("set failed on %s : %s (status %d)", node_addr, string(body), resp.StatusCode)
	}

	return nil
}

func (c *Client) Get(key string) (string, error) {
	node_addr := c.ring.GetNode(key)
	target_url := fmt.Sprintf("http://%s/get?key=%s", node_addr, key)

	resp, err := http.Get(target_url)
	if err != nil {
		return "", fmt.Errorf("failed to get key %q from node %s: %w", key, node_addr, err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return "", fmt.Errorf("failed to read response from %s: %w", node_addr, err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("failed to find key %q", key)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get failed on %s: %s (status %d)", node_addr, string(body), resp.StatusCode)
	}

	return strings.TrimSpace(string(body)), nil
}