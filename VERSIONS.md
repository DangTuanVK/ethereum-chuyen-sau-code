# Phiên bản mã nguồn dùng cho sách

Ghi ngày 13/12/2026. Mọi trích dẫn mã và số dòng trong sách lấy theo các commit dưới đây.

| Repo | Nhánh hoặc bản phát hành | Commit | Ngày commit |
|---|---|---|---|
| [go-ethereum](https://github.com/ethereum/go-ethereum) | `v1.17.11` | `8f1cb1550562e2066276b9b815af025758e03926` | 03/12/2026 |
| [execution-specs](https://github.com/ethereum/execution-specs) | `forks/bogota` | `c6b189512483884d9cf10faef40bd186703a0803` | 12/12/2026 |
| [consensus-specs](https://github.com/ethereum/consensus-specs) | `master` | `4285d8aeeb2da9b19fa0eb2c80240671601be2ba` | 10/12/2026 |
| [EIPs](https://github.com/ethereum/EIPs) | `master` | `3af21509df4a2fa9f3fda3fcdd7950192d412535` | 13/12/2026 |
| [ssz-specs](https://github.com/ethereum/ssz-specs) | nhánh mặc định | `8cfbcc8b1820ebfb6532ad6e454099746bfb6075` | 07/12/2026 |
| [devp2p](https://github.com/ethereum/devp2p) | nhánh mặc định | `9a2eb4d5b9f652063eb28e55753fb877a311e07d` | 11/12/2026 |
| [execution-apis](https://github.com/ethereum/execution-apis) | nhánh mặc định | `ea956d3f4e433b6896d5d7b23fd0e6f96aef424c` | 05/12/2026 |
| [ERCs](https://github.com/ethereum/ERCs) | nhánh mặc định | `5e3b94f9487900962002d7daa7b3310e799a78e3` | 11/12/2026 |
| [account-abstraction](https://github.com/eth-infinitism/account-abstraction) | nhánh mặc định (v0.9.0) | `1c6b669d0eea734e09a87e095ba15e076151718a` | 17/12/2025 |
| [builder-specs](https://github.com/ethereum/builder-specs) | nhánh mặc định | `4dc458ecd9febd1ec5b8e2f45a325aac1d493a8e` | 02/12/2026 |
| [beacon-APIs](https://github.com/ethereum/beacon-APIs) | nhánh mặc định | `64763d44e4ed09eef432c5b94d9688a444064b13` | 10/12/2026 |
| [mev-boost](https://github.com/PBS-Foundation/mev-boost) | nhánh mặc định | `6a98df38ed7e3ab36f775c2f307802ebf1e23b91` | 09/12/2026 |
| [optimism](https://github.com/ethereum-optimism/optimism) | nhánh mặc định | `167f6701be3ef3d4539e3d92870c945778751080` | 11/12/2026 |
| [openzeppelin-contracts](https://github.com/OpenZeppelin/openzeppelin-contracts) | `v5.7.0` | `cab19933c33c2ad1d4c7a84864a3601dddfd16f3` | 29/07/2026 |
| [snarkjs](https://github.com/iden3/snarkjs) | `v0.8.0` | `f4f9035fdc5468148c67a88b0cc7ae5517d60fca` | 10/12/2026 |

go-ethereum dùng bản phát hành v1.17.11 (phát hành ngày 03/12/2026), mới nhất lúc ghi. Các repo còn lại dùng commit mới nhất của nhánh mặc định.

## Lấy lại đúng các phiên bản này

Chạy trong một thư mục tên `code-ethereum`, đặt cạnh thư mục `code` (xem README):

```bash
[ -d go-ethereum ] || git clone https://github.com/ethereum/go-ethereum.git
git -C go-ethereum checkout v1.17.11
[ -d execution-specs ] || git clone https://github.com/ethereum/execution-specs.git
git -C execution-specs checkout c6b189512483884d9cf10faef40bd186703a0803
[ -d consensus-specs ] || git clone https://github.com/ethereum/consensus-specs.git
git -C consensus-specs checkout 4285d8aeeb2da9b19fa0eb2c80240671601be2ba
[ -d EIPs ] || git clone https://github.com/ethereum/EIPs.git
git -C EIPs checkout 3af21509df4a2fa9f3fda3fcdd7950192d412535
[ -d ssz-specs ] || git clone --filter=blob:none https://github.com/ethereum/ssz-specs.git
git -C ssz-specs checkout 8cfbcc8b1820ebfb6532ad6e454099746bfb6075
[ -d devp2p ] || git clone --filter=blob:none https://github.com/ethereum/devp2p.git
git -C devp2p checkout 9a2eb4d5b9f652063eb28e55753fb877a311e07d
[ -d execution-apis ] || git clone --filter=blob:none https://github.com/ethereum/execution-apis.git
git -C execution-apis checkout ea956d3f4e433b6896d5d7b23fd0e6f96aef424c
[ -d ERCs ] || git clone --filter=blob:none https://github.com/ethereum/ERCs.git
git -C ERCs checkout 5e3b94f9487900962002d7daa7b3310e799a78e3
[ -d account-abstraction ] || git clone --filter=blob:none https://github.com/eth-infinitism/account-abstraction.git
git -C account-abstraction checkout 1c6b669d0eea734e09a87e095ba15e076151718a
[ -d builder-specs ] || git clone --filter=blob:none https://github.com/ethereum/builder-specs.git
git -C builder-specs checkout 4dc458ecd9febd1ec5b8e2f45a325aac1d493a8e
[ -d beacon-APIs ] || git clone --filter=blob:none https://github.com/ethereum/beacon-APIs.git
git -C beacon-APIs checkout 64763d44e4ed09eef432c5b94d9688a444064b13
[ -d mev-boost ] || git clone --filter=blob:none https://github.com/PBS-Foundation/mev-boost.git
git -C mev-boost checkout 6a98df38ed7e3ab36f775c2f307802ebf1e23b91
[ -d optimism ] || git clone --filter=blob:none https://github.com/ethereum-optimism/optimism.git
git -C optimism checkout 167f6701be3ef3d4539e3d92870c945778751080
[ -d openzeppelin-contracts ] || git clone --filter=blob:none https://github.com/OpenZeppelin/openzeppelin-contracts.git
git -C openzeppelin-contracts checkout v5.7.0
[ -d snarkjs ] || git clone --filter=blob:none https://github.com/iden3/snarkjs.git
git -C snarkjs checkout v0.8.0
```

## Công cụ chạy ví dụ

Đặt ngoài thư mục sách, ở `../../ethereum-tools/` (khoảng 2,5 GB). Chạy `source env.sh` trong thư mục đó trước khi dùng.

| Công cụ | Phiên bản | Nguồn |
|---|---|---|
| Go | 1.26.12 | go.dev, đã kiểm SHA-256 |
| solc | 0.9.0+commit.e1c1dafd, mặc định `osaka` | binaries.soliditylang.org, đã kiểm SHA-256 |
| geth, abigen, evm | 1.17.11 | build từ commit `go-ethereum` trong bảng trên |

## Khi cập nhật

Nếu chạy `git pull` ở repo nào thì sửa lại commit và ngày trong bảng, rồi kiểm tra lại các trích dẫn lấy từ repo đó.
