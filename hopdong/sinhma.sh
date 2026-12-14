#!/usr/bin/env bash
# Biên dịch các hợp đồng và sinh mã Go. Chạy sau khi `source ../../../ethereum-tools/env.sh`.
set -euo pipefail
cd "$(dirname "$0")"
for f in Shop BoTri DoGas UyNhiem ChuyenAnToan Nft KeThua Quy LoHong San GiayPhep NangCap ThemLoi DauGia RollupNho DemBit KiemGroth16; do
    solc --optimize --overwrite --abi --bin -o out "$f.sol"
done
for c in Shop BoTri DoGas UyNhiem BoDem ChuyenAnToan TokenKhongTra TokenTraFalse TokenDung Nft Cuoi \
    QuyLoi QuyThuTu QuyKhoaThieu TaiNhap TaiNhapCheo ViOrigin LuaDao TokenTran ChiaThuong QuyCoPhan San GiayPhep RutBangChuKy \
    UyNhiemLoi LogicSo LogicV1 LogicV2 LogicV2Dung ViUyQuyen \
    ChoVay VayNhanh DayGia PhieuThuong QuyDoc ThanhLy DocGiuaChung TroChoi EpGui DauGiaDung KeXau XoSo LuonThang RollupNho DemBit KiemGroth16; do
    abigen --v2 --abi "out/$c.abi" --bin "out/$c.bin" --pkg hopdong --type "$c" --out "$c.go"
done
# DauGia dùng chung mã gói dữ liệu với DauGiaDung, nên chỉ sinh phần bytecode.
echo "[]" > out/rong.abi
abigen --v2 --abi out/rong.abi --bin out/DauGia.bin --pkg hopdong --type DauGia --out DauGia.go

# Các hợp đồng của ViThongMinh.sol dùng chung kiểu PackedUserOperation, nên sinh vào một tệp.
solc --optimize --combined-json abi,bin ViThongMinh.sol > out/ViThongMinh.json
abigen --v2 --combined-json out/ViThongMinh.json --pkg hopdong --out ViThongMinh.go
