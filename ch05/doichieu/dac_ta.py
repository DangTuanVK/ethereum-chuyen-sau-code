"""Chạy các chương trình của doichieu trên execution-specs (Osaka) và so kết quả.

PYTHONPATH=../code-ethereum/execution-specs/src <pyenv>/bin/python ch05/doichieu/dac_ta.py
"""
import gzip
import json
import sys

from ethereum.crypto.hash import keccak256
from ethereum.forks.osaka import vm
from ethereum.forks.osaka.state_tracker import BlockState, TransactionState, get_storage, set_account, set_code, set_storage, incorporate_tx_into_block
from ethereum.forks.osaka.vm.exceptions import Revert
from ethereum.forks.osaka.vm.interpreter import process_message
from ethereum.state import Account, Address, EMPTY_CODE_HASH
from ethereum.state_mpt import State
from ethereum_types.bytes import Bytes32
from ethereum_types.numeric import U64, U256, Uint

ME, CALLER = Address(b"\0" * 12 + b"contract"), Address(b"\x99" * 20)
PRE = [0, 7, 1, 0]
slot = lambda k: Bytes32(k.to_bytes(32, "big"))


def run(code, data, gas):
    bs = BlockState(pre_state=State())
    ts = TransactionState(parent=bs)
    set_account(ts, ME, Account(Uint(1), U256(0), EMPTY_CODE_HASH))
    for k, v in enumerate(PRE):
        set_storage(ts, ME, slot(k), U256(v))
    incorporate_tx_into_block(ts)
    ts = TransactionState(parent=bs)
    zero = Bytes32(b"\0" * 32)
    be = vm.BlockEnvironment(U64(1), bs, Uint(60_000_000), [], CALLER, Uint(1), Uint(1), U256(1), zero, U64(0), zero)
    te = vm.TransactionEnvironment(CALLER, Uint(1), Uint(gas), set(), set(), ts, (), (), None, None)
    m = vm.Message(be, te, CALLER, ME, ME, Uint(gas), U256(0), data, ME, code, Uint(0), True, False, {ME, CALLER}, set(), False, None)
    e = process_message(m)
    return e, [int(get_storage(ts, ME, slot(k))) for k in range(4)]


def main():
    path = "ch05/ket-qua/vectors.json.gz"
    vs = json.load(gzip.open(path))
    steps = 0
    for i, v in enumerate(vs):
        e, slots = run(bytes.fromhex(v["Code"]), bytes.fromhex(v["Input"]), 60000)
        status = "ok" if e.error is None else "revert" if isinstance(e.error, Revert) else "halt"
        got = (status, int(e.gas_left), bytes(e.output).hex(), slots, e.refund_counter if status == "ok" else 0)
        want = (v["Status"], v["Gas"], v["Ret"], [int(x, 16) for x in v["Slots"]], v["Refund"])
        if got != want:
            print("KHÁC", i, v["Code"], "\nđặc tả", got, repr(e.error), "\nGeth  ", want)
            sys.exit(1)
        steps += v["Steps"]
    print(f"đặc tả Osaka khớp với Geth trên {len(vs)} chương trình ({steps} lệnh)")


main()
