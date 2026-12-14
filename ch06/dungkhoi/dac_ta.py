"""Kiểm tra các khối do dungkhoi tạo bằng state_transition của execution-specs (Osaka).

PYTHONPATH=../code-ethereum/execution-specs/src <pyenv>/bin/python ch06/dungkhoi/dac_ta.py
"""
import dataclasses
import json
import traceback

from ethereum.crypto.hash import keccak256
from ethereum.exceptions import EthereumException
from ethereum.forks.osaka.blocks import Block
from ethereum.forks.osaka.fork import BlockChain, state_transition
from ethereum.state import Account, Address, EMPTY_CODE_HASH
from ethereum.state_mpt import State, set_account, set_storage, state_root, store_code
from ethereum_rlp import rlp
from ethereum_types.bytes import Bytes32
from ethereum_types.numeric import U64, U256, Uint

d = json.load(open("ch06/ket-qua/dungkhoi.json"))
unhex = lambda s: bytes.fromhex(s[2:] if s.startswith("0x") else s)
load = lambda s: rlp.decode_to(Block, unhex(s))
genesis = load(d["Genesis"])
blocks = [load(b) for b in d["Blocks"]]


def fresh():
    """Dựng chuỗi gồm khối nguyên thủy và khối 1."""
    state = State()
    for a, acc in d["Alloc"].items():
        addr = Address(unhex(a))
        code = unhex(acc.get("code", "0x"))
        h = store_code(state, code) if code else EMPTY_CODE_HASH
        set_account(state, addr, Account(Uint(int(acc.get("nonce", "0x0"), 16)), U256(int(acc["balance"], 16)), h))
        for k, v in acc.get("storage", {}).items():
            set_storage(state, addr, Bytes32(unhex(k)), U256(int(v, 16)))
    assert state_root(state) == genesis.header.state_root
    chain = BlockChain([genesis], state, U64(1337))
    state_transition(chain, blocks[0])
    return chain


chain = fresh()
print("gốc trạng thái nguyên thủy khớp")
print("khối 1 hợp lệ theo đặc tả, hash", keccak256(rlp.encode(blocks[0].header)).hex())

# Sửa từng phần của khối 2 và xem đặc tả từ chối ở đâu.
good = blocks[1]
h = good.header


def with_header(**kw):
    return dataclasses.replace(good, header=dataclasses.replace(h, **kw))


cases = {
    "tăng gas_used 1 đơn vị": with_header(gas_used=h.gas_used + Uint(1)),
    "đổi state_root": with_header(state_root=h.parent_hash),
    "đổi receipt_root": with_header(receipt_root=h.parent_hash),
    "base fee tăng 1 wei": with_header(base_fee_per_gas=h.base_fee_per_gas + Uint(1)),
    "dấu thời gian bằng khối cha": with_header(timestamp=blocks[0].header.timestamp),
    "gas_limit tăng 1/1024": with_header(gas_limit=h.gas_limit + h.gas_limit // Uint(1024)),
    "đổi chỗ hai giao dịch": dataclasses.replace(good, transactions=(good.transactions[1], good.transactions[0], good.transactions[2])),
    "bỏ withdrawal": dataclasses.replace(good, withdrawals=()),
    "đổi người nhận phí": with_header(coinbase=Address(b"\x11" * 20)),
    "đổi extra_data": with_header(extra_data=b"khac"),
}
for name, b in cases.items():
    c = fresh()
    try:
        state_transition(c, b)
        print(f"{name:32s} chấp nhận, hash mới {keccak256(rlp.encode(b.header)).hex()[:16]}")
    except EthereumException as e:
        tb = traceback.extract_tb(e.__traceback__)[-1]
        print(f"{name:32s} {type(e).__name__} tại {tb.name}: {tb.line or ''} {e}")
state_transition(chain, good)
print("khối 2 hợp lệ theo đặc tả, hash", keccak256(rlp.encode(h)).hex())
