package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC_CTX_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
