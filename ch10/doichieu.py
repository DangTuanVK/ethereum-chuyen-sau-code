# Đối chiếu nhanh.go với đặc tả Fulu: chọn nhánh trên cây ngẫu nhiên, và mọi dãy biện minh 6 epoch.
import json
import sys
from eth_consensus_specs.fulu import mainnet as s

E = 10**9


def root(x):
    return s.Root(int(x).to_bytes(32, "big"))


def state(stake):
    st = s.BeaconState()
    st.slot = s.Slot(32)
    for i, b in enumerate(stake):
        st.validators.append(s.Validator(pubkey=i.to_bytes(48, "big"), withdrawal_credentials=bytes(32),
            effective_balance=b * E, slashed=False, activation_eligibility_epoch=0, activation_epoch=0,
            exit_epoch=s.FAR_FUTURE_EPOCH, withdrawable_epoch=s.FAR_FUTURE_EPOCH))
        st.balances.append(s.Gwei(b * E))
    return st


ok = 0
cases = json.load(open(sys.argv[1]))
for c in cases:
    r = [root(x + 1) for x in c["Root"]]
    st = state(c["Stake"])
    cp = s.Checkpoint(epoch=0, root=r[0])
    blocks = {}
    for b, p in enumerate(c["Parent"]):
        blocks[r[b]] = s.BeaconBlock(slot=s.Slot(b), parent_root=r[p] if p >= 0 else root(0))
    st.current_justified_checkpoint = cp
    store = s.Store(time_ms=s.Uint64(33 * 12000), genesis_time_ms=s.Uint64(0), justified_checkpoint=cp, finalized_checkpoint=cp,
        unrealized_justified_checkpoint=cp, unrealized_finalized_checkpoint=cp,
        proposer_boost_root=r[c["Boost"]] if c["Boost"] >= 0 else s.Root(),
        equivocating_indices={i for i, e in enumerate(c["Equiv"]) if e}, blocks=blocks,
        block_states={x: st for x in r}, block_timeliness={}, checkpoint_states={cp: st},
        latest_messages={i: s.LatestMessage(epoch=s.Epoch(0), root=r[b]) for i, b in enumerate(c["Latest"]) if b >= 0},
        unrealized_justifications={x: cp for x in r})
    w = [int(s.get_weight(store, s.ForkChoiceNode(root=x))) for x in r]
    if w == c["Weights"] and s.get_head(store).root == r[c["Head"]]:
        ok += 1
print("chọn nhánh: %d/%d cây trùng cả trọng số và đầu chuỗi" % (ok, len(cases)))

same = n = 0
for line in open(sys.argv[2]):
    k, pj, j, f = map(int, line.split())
    st = s.BeaconState()
    for i in range(6):
        st.slot = s.Slot((i + 2) * 32 + 31)
        s.weigh_justification_and_finalization(st, s.Gwei(3 * E), s.Gwei(2 * E * (k >> (2 * i) & 1)), s.Gwei(2 * E * (k >> (2 * i + 1) & 1)))
    n += 1
    same += (pj, j, f) == (int(st.previous_justified_checkpoint.epoch), int(st.current_justified_checkpoint.epoch), int(st.finalized_checkpoint.epoch))
print("biện minh và chốt: %d/%d dãy trùng" % (same, n))
