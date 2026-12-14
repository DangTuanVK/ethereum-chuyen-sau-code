package pos

import "math/big"

const (
	BaseRewardFactor = 64
	WeightDenom      = 64
	ProposerWeight   = 8
	SyncWeight       = 2
	SyncSize         = 512
	ScoreBias        = 4
	ScoreRecovery    = 16
	InactQuotient    = 1 << 24
	SlashQuotient    = 4096
	SlashMultiplier  = 3
	MinLeakEpochs    = 4
)

// Trọng số của ba cờ: nguồn, đích, đầu chuỗi.
var Weights = [3]uint64{14, 26, 14}

// PerIncrement là phần thưởng cơ sở cho mỗi ETH số dư hiệu dụng.
func PerIncrement(total uint64) uint64 {
	r := new(big.Int).Sqrt(new(big.Int).SetUint64(total))
	return uint64(Increment) * BaseRewardFactor / r.Uint64()
}

// Validator chứa phần trạng thái cần cho thưởng phạt.
type Validator struct {
	Balance, Effective, Score uint64
	Flags                     [3]bool // các cờ của epoch trước
	Slashed                   bool
}

func sub(a, b uint64) uint64 {
	if a < b {
		return 0
	}
	return a - b
}

// Epoch cập nhật điểm mất hoạt động và số dư; leak cho biết chuỗi có đang rò rỉ hay không.
func Epoch(vs []Validator, leak bool) {
	var total uint64
	for _, v := range vs {
		total += v.Effective
	}
	total = max(total, Increment)
	for i := range vs {
		v := &vs[i]
		if v.Flags[1] && !v.Slashed {
			v.Score = sub(v.Score, 1)
		} else {
			v.Score += ScoreBias
		}
		if !leak {
			v.Score = sub(v.Score, ScoreRecovery)
		}
	}
	per := PerIncrement(total)
	var part [3]uint64
	for _, v := range vs {
		for f, ok := range v.Flags {
			if ok && !v.Slashed {
				part[f] += v.Effective
			}
		}
	}
	for i := range vs {
		v := &vs[i]
		base := v.Effective / Increment * per
		for f, w := range Weights {
			if v.Flags[f] && !v.Slashed {
				if !leak {
					v.Balance += base * w * (part[f] / Increment) / (total / Increment * WeightDenom)
				}
			} else if f != 2 {
				v.Balance = sub(v.Balance, base*w/WeightDenom)
			}
		}
		if !v.Flags[1] || v.Slashed {
			v.Balance = sub(v.Balance, v.Effective*v.Score/(ScoreBias*InactQuotient))
		}
	}
}

// SlashPenalty là khoản phạt tương quan, áp dụng giữa thời gian chờ rút.
func SlashPenalty(effective, slashedSum, total uint64) uint64 {
	adj := min(slashedSum*SlashMultiplier, total)
	return adj / (total / Increment) * (effective / Increment)
}

// UpdateEffective làm mới số dư hiệu dụng với ngưỡng trễ.
func UpdateEffective(balance, eff, cap uint64) uint64 {
	if balance+Increment/4 < eff || eff+Increment/4*5 < balance {
		return min(balance-balance%Increment, cap)
	}
	return eff
}
