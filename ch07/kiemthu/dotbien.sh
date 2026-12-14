#!/usr/bin/env bash
# Kiểm thử đột biến: sửa sai Shop.sol từng chỗ, chạy lại bộ kiểm thử và xem bài nào phát hiện.
# Chạy trong thư mục code/ sau khi `source ../../ethereum-tools/env.sh`.
set -uo pipefail
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
thu() { # tên, biểu thức sed
    sed -E "$2" hopdong/Shop.sol > "$tmp/Shop.sol"
    if cmp -s hopdong/Shop.sol "$tmp/Shop.sol"; then echo "$1: không sửa được gì"; return; fi
    bin=$(solc --optimize --bin "$tmp/Shop.sol" 2>/dev/null | awk '/:Shop =/{p=1} p&&/^[0-9a-f]+$/{print; exit}')
    fail=$(SHOP_BIN=$bin go test -count=1 ./ch07/kiemthu 2>&1 | grep -E '^ *--- FAIL' | sed -E 's/^ *--- FAIL: ([^ ]+).*/\1/' | paste -sd' ')
    echo "$1: ${fail:-KHÔNG PHÁT HIỆN}"
}
thu "bỏ lệnh xóa đơn" '/delete orders\[id\];/d'
thu "bỏ kiểm tra số tiền" '/revert WrongPayment/d'
thu "phần người bán làm tròn riêng" 's/msg\.value - fee;/(msg.value * 99) \/ 100;/'
thu "bỏ onlyOwner của setPaused" 's/external onlyOwner/external/'
