package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ECDSA_SIG_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v3 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F_wolfSSL_Free(m, v3)
			mBase = m.M
			v6 = m.ExcPending
			if v6 != 0 {
				return
			} else {
				v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v7 != 0 {
					v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
					F_wolfSSL_Free(m, v7)
					mBase = m.M
					v10 = m.ExcPending
					if v10 != 0 {
						return
					} else {
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v12 = m.ExcPending
						if v12 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v12 = m.ExcPending
					if v12 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v7 != 0 {
				v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				F_wolfSSL_Free(m, v7)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v12 = m.ExcPending
					if v12 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
