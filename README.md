# Mã nguồn của sách "Ethereum chuyên sâu"

Mã nguồn đi kèm sách **Ethereum chuyên sâu -- Từ giao dịch đến đồng thuận: đặc tả,
mã nguồn và thực nghiệm** (TS. Đặng Minh Tuấn). Các con số, bảng và kết quả chạy in
trong sách do các chương trình trong kho này sinh ra; đầu ra gốc lưu ở
`chNN/ket-qua/`. Trong sách, đường dẫn bắt đầu bằng `code/` tính từ thư mục gốc của
kho này.

> **Cảnh báo.** Một số hợp đồng trong `hopdong/` (`LoHong.sol`, `DauGia.sol` và các tệp
> có ghi chú tương tự) **cố ý có lỗi** để minh họa. Không hợp đồng nào trong kho đã được
> kiểm toán; không triển khai lên mạng thật. Các khóa bí mật trong mã là khóa thử công
> khai, không dùng để giữ tài sản.

## Cấu trúc

```
chNN/<tên>/        chương trình ví dụ của Chương NN
chNN/ket-qua/      kết quả chạy thật (lantheo.txt: ngăn xếp của mục "Thực hành: lần theo")
hopdong/           hợp đồng Solidity dùng chung, bytecode và mã Go sinh bởi abigen
mang/              mạng thử trong bộ nhớ theo quy tắc Osaka, tài khoản Alice, Bob, Carol
phuluc/            chương trình của các phụ lục
thuchanh/vet/      in ngăn xếp lời gọi tại một hàm của Geth, không sửa mã Geth
VERSIONS.md        phiên bản Geth, các kho đặc tả và công cụ dùng trong sách
```

## Chạy

Phần lớn ví dụ chỉ cần Go 1.26.12; thư viện `go-ethereum` v1.17.11 được tải tự động.

```bash
git clone https://github.com/DangTuanVK/ethereum-chuyen-sau-code.git code
cd code
go build ./...
go run ./ch04/jsonrpc          # một phiên JSON-RPC trên mạng thử
go run ./ch12/groth16          # kiểm tra bằng chứng Groth16 bằng hợp đồng
go run ./thuchanh/vet -ham 'core/txpool.(*TxPool).Add' -lan 2 ./ch04/jsonrpc
```

Một số chương trình cần thêm công cụ hoặc dữ liệu:

- **Chương trình Python** và `ch13/eip.py` đọc các kho đặc tả ở `../code-ethereum/`, tải
  theo lệnh trong `VERSIONS.md`.
- **Nút Geth cục bộ** (các chương trình dùng gói `ch11/nut`) cần chương trình `geth` trong `PATH`.
- **Dữ liệu mạng chính**: các chương trình của Chương 1 và một số chương khác nhận địa chỉ
  RPC ở tham số đầu; một số ví dụ của Chương 9 cần tệp dữ liệu tải từ nút beacon.
- **Dữ liệu công khai đọc trực tiếp**: `ch08/vi4337` (lấy mã EntryPoint v0.9 từ mạng chính,
  đối chiếu hash), `ch09/mevboost` (API dữ liệu của các relay), `ch09/nhiemvu` (Beacon API),
  `ch12/cau` (OP Mainnet). Có thể đổi địa chỉ nút bằng các biến môi trường `RPC`, `RPC2`,
  `BEACON`. Dữ liệu blob chỉ tồn tại khoảng 18 ngày, nên `ch12/cau lo` cần đổi số khối khi
  chạy lại sau thời gian này.
- **Hợp đồng của thư viện ngoài**: `ch07/thuvien` và phần cuối của `ch12/groth16` biên dịch mã của
  OpenZeppelin và mẫu của snarkjs từ `../code-ethereum/`, cần `solc` 0.9.0 trong `PATH`. Gói
  `thuvien/` chỉ đổi dòng `pragma` trong bản sao tạm; mã của hai thư viện không nằm trong kho này.
- **Kiểm chứng mã nguồn** (`ch07/kiemchung`): cần `solc` 0.8.28 (đặt đường dẫn ở biến `SOLC`), thẻ
  `v0.8.0` của `account-abstraction` và các thẻ `v5.x` của `openzeppelin-contracts` trong `../code-ethereum/`.
- **Biên dịch lại hợp đồng** (`hopdong/sinhma.sh`) cần `solc` 0.9.0 và `abigen`.

Cách dựng đầy đủ môi trường, gồm thư mục `ethereum-tools`, nằm ở phụ lục "Cài đặt môi trường và chạy lại các ví dụ" của sách.

Ba chương trình `phuluc/nguonma.py`, `phuluc/kiemtrich.py` và `phuluc/tranguoc.py` đọc tệp LaTeX của sách để gắn
số dòng mã; chúng không chạy được nếu chỉ có kho này.

## Giấy phép

MIT (xem `LICENSE`). Danh sách từ `ch02/vi/english.txt` lấy từ BIP-39. Các ví dụ dùng thư viện
`go-ethereum` (LGPL-3.0) như một phần phụ thuộc, không kèm mã của thư viện.
