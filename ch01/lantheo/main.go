// Khởi động một nút Geth trong tiến trình và in khối nguyên thủy, dùng để lần theo
// chuỗi khởi động bằng công cụ thuchanh/vet.
package main

import (
	"context"
	"fmt"

	"ethbook/mang"
)

func main() {
	n := mang.New()
	defer n.Close()
	h := mang.Must(n.HeaderByNumber(context.Background(), nil))
	fmt.Printf("mã số chuỗi %v, khối mới nhất %d, hash %s\n", n.ChainID, h.Number, h.Hash())
}
