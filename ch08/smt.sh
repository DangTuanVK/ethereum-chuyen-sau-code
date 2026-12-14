#!/usr/bin/env bash
# Chứng minh bất biến bằng SMTChecker của solc. Cần z3 trong PATH (có ở ../../ethereum-tools/pyenv/bin).
# Chạy trong thư mục code/ sau khi `source ../../ethereum-tools/env.sh`.
export PATH="$PATH:$(cd ../../ethereum-tools/pyenv/bin && pwd)"
solc --model-checker-engine chc --model-checker-targets assert --model-checker-timeout 30000 \
     --model-checker-show-proved-safe --model-checker-invariants contract hopdong/BatBien.sol 2>&1
