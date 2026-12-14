"""Chạy count_leading_zeros của đặc tả Osaka trên các giá trị mà ch13/clz đã ghi ra."""
import gzip
from types import SimpleNamespace
from ethereum_types.numeric import U256, Uint
from ethereum.forks.osaka.vm.instructions.bitwise import count_leading_zeros
from ethereum.forks.osaka.vm.gas import GasCosts
n = 0
for dong in gzip.open("ch13/ket-qua/clz-geth.txt.gz", "rt"):
    x, mong = dong.split()
    evm = SimpleNamespace(stack=[U256(int(x, 16))], gas_left=Uint(5), pc=Uint(0))
    count_leading_zeros(evm)
    assert evm.stack == [U256(int(mong))] and evm.gas_left == 0 and evm.pc == 1, dong
    n += 1
print("đặc tả và Geth khớp trên", n, "giá trị; gas mỗi lệnh", int(GasCosts.OPCODE_CLZ))
