package hashring

import (
	"hash/crc32"
	"sort"
	"strconv"
)

type VirtualNode struct {
	Node string // address of the actual node like the db node or cache node
	Hash uint32
}

type HashRing struct {
	VirtualNodes []VirtualNode
	PhysicalNodes []string
	VirtualNodeCount int
}

func NewHashRing(nodes []string, virtualNodeCount int) *HashRing {
	ring := &HashRing{
		VirtualNodeCount: virtualNodeCount,
		PhysicalNodes: nodes,
	}

	ring.build()
	return ring
}

func hashKey(key string) uint32 {
	return crc32.ChecksumIEEE([]byte(key))
}

func (hr *HashRing) build() {
	var vnodes []VirtualNode

	for _, node := range hr.PhysicalNodes {
		for i := 0; i < hr.VirtualNodeCount; i++ {
			k := node + "#" + strconv.Itoa(i)
			hk := hashKey(k)
			vnodes = append(vnodes, VirtualNode{Hash: hk, Node: node})
		}
	}

	sort.Slice(vnodes, func(i int, j int) bool {
		return vnodes[i].Hash < vnodes[j].Hash
	})

	hr.VirtualNodes = vnodes
}


func (hr *HashRing) GetNode(key string) string {
	vnodesLen := len(hr.VirtualNodes)

	if vnodesLen == 0 {
		return ""
	}

	hk := hashKey(key)

	i := sort.Search(vnodesLen, func(i int) bool {
		return hr.VirtualNodes[i].Hash >= hk
	})

	if i == vnodesLen {
		i = 0
	}

	vnode := hr.VirtualNodes[i]

	return vnode.Node
}