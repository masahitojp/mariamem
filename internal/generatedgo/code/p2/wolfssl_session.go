package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	if l0 == v2 {
		v72 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18980256)) {
			v72 = l0
		} else {
			if base.Ui32(int32(18997856)) <= base.Ui32(l0) {
				v72 = l0
			} else {
				v17 = F_wc_LockMutex(m, int32(18980224))
				mBase = m.M
				if v17 != 0 {
					v72 = v2
				} else {
					v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v18) {
						v66 = v2
					} else {
						v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v21) {
							v66 = v2
						} else {
							v24 = base.AtomicFence(m)
							v26 = F_wc_LockMutex(m, int32(18972976))
							mBase = m.M
							if v26 != 0 {
								v66 = v2
							} else {
								v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v28 = base.AtomicFence(m)
								v35 = v18*int32(656) + int32(18973008) + v27*int32(216)
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 1))))
								if v36 == int32(0) {
									v61 = v2
								} else {
									v44 = F_wc_Md5Hash(m, v35+int32(76), int32(32), v8)
									mBase = m.M
									if v44 != 0 {
										v61 = v2
									} else {
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
										v53 = int32(8)
										if v46 == int32(base.Ui32((v47^base.I32_rotr(v47, int32(16)))&int32(-16711936))>>(uint(v53)%32))^base.I32_rotr(v47, v53) {
											v59 = v35 + int32(8)
										} else {
											v59 = int32(0)
										}
										v61 = v59
									}
								}
								v64 = F_wc_UnLockMutex(m, int32(18972976))
								mBase = m.M
								v66 = v61
							}
						}
					}
					v70 = F_wc_UnLockMutex(m, int32(18980224))
					mBase = m.M
					v72 = v66
				}
			}
		}
	}
	m.G0 = v8 - int32(-64)
	F_wolfSSL_FreeSession(m, l0, v72)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		return
	} else {
		return
	}
}
func F_wolfSSL_session_reused(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 2))))
		return base.B2i32(v6&int32(384) != int32(0))
	}
}
