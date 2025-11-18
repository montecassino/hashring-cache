package hashring

import (
	"strconv"
	"testing"
)

func TestHashRing_GetNode(t *testing.T) {
	nodes := []string{"node1:7001", "node2:7002", "node3:7003"}
	ring := NewHashRing(nodes, 100)

	node1 := ring.GetNode("user:123")
	node2 := ring.GetNode("user:123")
	if node1 != node2 {
		t.Errorf("same key mapped to different nodes: %s vs %s", node1, node2)
	}

	if node1 == "" {
		t.Error("expected non-empty node")
	}
}

func TestHashRing_AddNode(t *testing.T) {
	nodes1 := []string{"node1:7001", "node2:7002"}
	ring1 := NewHashRing(nodes1, 100)

	nodes2 := []string{"node1:7001", "node2:7002", "node3:7003"}
	ring2 := NewHashRing(nodes2, 100)

	keys := []string{}
	for i := 0; i < 1000; i++ {
		keys = append(keys, "key:"+strconv.Itoa(i))
	}

	moved := 0
	for _, k := range keys {
		n1 := ring1.GetNode(k)
		n2 := ring2.GetNode(k)
		if n1 != n2 {
			moved++
		}
	}

	movePct := float64(moved) / float64(len(keys))
	if movePct > 0.4 {
		t.Logf("warning: %.1f%% of keys moved. ideal is around 33 for n=3%%", movePct*100)
	}
}