# Đối chiếu ví dụ 64 validator và các khoản phạt với đặc tả Fulu chạy được.
from eth_consensus_specs.fulu import mainnet as s

E = 10**9


def make(score=0, final=8):
    n = 64
    st = s.BeaconState()
    st.slot = s.Slot(10 * 32 + 31)
    for i in range(n):
        st.validators.append(s.Validator(
            pubkey=i.to_bytes(48, "big"), withdrawal_credentials=b"\x01" + bytes(31), effective_balance=32 * E,
            slashed=False, activation_eligibility_epoch=0, activation_epoch=0,
            exit_epoch=s.FAR_FUTURE_EPOCH, withdrawable_epoch=s.FAR_FUTURE_EPOCH))
        st.balances.append(s.Gwei(32 * E))
        f = 7 if i < 50 else 3 if i < 56 else 1 if i < 58 else 0
        st.previous_epoch_participation.append(s.ParticipationFlags(f))
        st.current_epoch_participation.append(s.ParticipationFlags(0))
        st.inactivity_scores.append(s.Uint64(score))
    st.finalized_checkpoint.epoch = s.Epoch(final)
    return st


for final, rounds in ((8, 1), (1, 3)):
    st = make(final=final)
    for _ in range(rounds):
        s.process_inactivity_updates(st)
        s.process_rewards_and_penalties(st)
    print("rò rỉ:", bool(s.is_in_inactivity_leak(st)), "số epoch:", rounds,
          [(i, int(st.balances[i]) - 32 * E, int(st.inactivity_scores[i])) for i in (0, 50, 56, 58)])

st = make()
st.proposer_lookahead = s.ProposerLookahead(data=[0] * 64)
s.slash_validator(st, s.ValidatorIndex(60))
s.slash_validator(st, s.ValidatorIndex(61))
v = st.validators[60]
print("cắt giảm 2/64:", 32 * E - int(st.balances[60]), "gwei; exit", int(v.exit_epoch), "withdrawable", int(v.withdrawable_epoch))
before = int(st.balances[60])
st.slot = s.Slot((int(v.withdrawable_epoch) - 4096) * 32 + 31)
s.process_slashings(st)
print("phạt tương quan:", before - int(st.balances[60]), "ở epoch", int(v.withdrawable_epoch) - 4096)
