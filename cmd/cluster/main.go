package main

import (
	"math"
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/hashring-cache/internal/hashring"
	"github.com/hashring-cache/internal/server"
)

// i just need to check whether if we have an ideal uniform distribution among the nodes inside the cluster

const IDEAL_DEVIATION = 0.10
const VIRTUAL_NODES_TUNING_CONSTANT = 2000

func main(){
	var nodeCount int
	var keyCount int

	flag.IntVar(&nodeCount, "nodes", 3, "number of nodes to start")
	flag.IntVar(&keyCount, "keys", 1000, "number of keys to insert")
	flag.Parse()

	nodes := make([]string, nodeCount)
	servers := make([]func(), nodeCount)

	for x := 0; x < nodeCount; x++{
		port := 7000 + x
		addr := "localhost:" + strconv.Itoa(port)
		nodes[x] = addr
		servers[x] = server.SpinServer(addr)
	}

	time.Sleep(100 * time.Millisecond)

	fmt.Printf("started %d nodes: %v\n", nodeCount, nodes)

	// get distribution of keys

	ring := hashring.NewHashRing(nodes, 200)
	counts := make(map[string]int)

	for x := 0; x < keyCount; x++ {
		key := fmt.Sprintf("key:%d", x)
		node := ring.GetNode(key)
		counts[node]++
	}

	fmt.Println("key distribution (by hash ring prediction):")
	total := 0
	for _, node := range nodes {
		c := counts[node]
		total += c
		fmt.Printf("  %s: %d keys\n", node, c)
	}

	expected := float64(keyCount) / float64(nodeCount)
	maxDeviation := 0.0

	for _, trueCount := range counts {
		dev := math.Abs(float64(trueCount) - expected) / expected
		maxDeviation = math.Max(dev, maxDeviation)
	}

	fmt.Printf("max deviation from ideal: %.1f%%\n", maxDeviation*100)

	if maxDeviation <= IDEAL_DEVIATION {
		fmt.Println("balanced within 10 percent - consistent hashing works")
	} else {
		fmt.Println("imbalanced detected")
	}

	// shutdown servers
	for _, stop:= range servers {
		stop()
	}
}