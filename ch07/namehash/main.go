// Tính namehash của ENS theo ERC-137 và đối chiếu với các giá trị trong văn bản ERC.
package main

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
)

// namehash giả định tên đã chuẩn hóa theo UTS-46 (chữ thường, không ký tự lạ).
func namehash(name string) []byte {
	node := make([]byte, 32)
	if name == "" {
		return node
	}
	labels := strings.Split(name, ".")
	for i := len(labels) - 1; i >= 0; i-- {
		node = crypto.Keccak256(node, crypto.Keccak256([]byte(labels[i])))
	}
	return node
}

func main() {
	want := map[string]string{
		"eth":     "93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae",
		"foo.eth": "de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f",
	}
	for _, n := range []string{"eth", "foo.eth", "alice.eth", "pay.alice.eth"} {
		h := fmt.Sprintf("%x", namehash(n))
		fmt.Printf("%-14s %s", n, h)
		if w, ok := want[n]; ok {
			fmt.Printf("  khớp ERC-137: %v", w == h)
		}
		fmt.Println()
	}
	fmt.Printf("labelhash(alice) %x\n", crypto.Keccak256([]byte("alice")))
}
