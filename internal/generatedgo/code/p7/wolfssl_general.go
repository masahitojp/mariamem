package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_GENERAL_SUBTREE_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 != 0 {
			F_wolfSSL_GENERAL_NAME_type_free(m, v3)
			mBase = m.M
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				F_wolfSSL_Free(m, v3)
				mBase = m.M
				v7 = m.ExcPending
				if v7 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v9 = m.ExcPending
					if v9 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v9 = m.ExcPending
			if v9 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
