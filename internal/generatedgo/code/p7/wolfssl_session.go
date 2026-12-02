package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_get_master_key_length(m *base.Module, l0 int32) int32 {
	return int32(48)
}
func F_wolfSSL_SESSION_up_ref(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	if l0 == v2 {
		v73 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v73 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v73 = l0
			} else {
				v18 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v18 != 0 {
					v73 = v2
				} else {
					v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v19) {
						v67 = v2
					} else {
						v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v22) {
							v67 = v2
						} else {
							v25 = base.AtomicFence(m)
							v27 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v27 != 0 {
								v67 = v2
							} else {
								v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v29 = base.AtomicFence(m)
								v36 = v19*int32(656) + int32(18970832) + v28*int32(216)
								v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 108, 1))))
								if v37 == int32(0) {
									v62 = v2
								} else {
									v45 = F_wc_Md5Hash(m, v36+int32(76), int32(32), v9)
									mBase = m.M
									if v45 != 0 {
										v62 = v2
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
										v54 = int32(8)
										if v47 == int32(base.Ui32((v48^base.I32_rotr(v48, int32(16)))&int32(-16711936))>>(uint(v54)%32))^base.I32_rotr(v48, v54) {
											v60 = v36 + int32(8)
										} else {
											v60 = int32(0)
										}
										v62 = v60
									}
								}
								v65 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v67 = v62
							}
						}
					}
					v71 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v73 = v67
				}
			}
		}
	}
	m.G0 = v9 - int32(-64)
	if v73 == int32(0) {
		v90 = v2
	} else {
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
		if v81 != int32(3) {
			v90 = v2
		} else {
			v84 = int32(1)
			v89 = base.AtomicRmwAdd32(m, v73+int32(8), int32(0), v84)
			v90 = v84
		}
	}
	return v90
}
