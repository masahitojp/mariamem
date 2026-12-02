package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_Init_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_wolfSSL_HMAC_Init(m, l0, l1, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_HMAC_cleanup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	if l0 != 0 {
		if l0 != 0 {
			v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
			switch v2 - int32(5) {
			case 0:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
			case 1:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
			case 2:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
			case 3:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
			default:
			}
			v9 = base.AtomicFence(m)
			base.MemoryFill(m, l0, int32(0), int32(552))
			v13 = base.AtomicFence(m)
		} else {
		}
	} else {
	}
	return int32(1)
}
