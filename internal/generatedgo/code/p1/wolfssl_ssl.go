package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SSL_SESSION_set_timeout(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	v3 = int32(0)
	v4 = int32(-173)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	if l0 == v3 {
		v75 = v3
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v75 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v75 = l0
			} else {
				v20 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v20 != 0 {
					v75 = v3
				} else {
					v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v21) {
						v69 = v3
					} else {
						v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v24) {
							v69 = v3
						} else {
							v27 = base.AtomicFence(m)
							v29 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v29 != 0 {
								v69 = v3
							} else {
								v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v31 = base.AtomicFence(m)
								v38 = v21*int32(656) + int32(18970832) + v30*int32(216)
								v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 1))))
								if v39 == int32(0) {
									v64 = v3
								} else {
									v47 = F_wc_Md5Hash(m, v38+int32(76), int32(32), v11)
									mBase = m.M
									if v47 != 0 {
										v64 = v3
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
										v56 = int32(8)
										if v49 == int32(base.Ui32((v50^base.I32_rotr(v50, int32(16)))&int32(-16711936))>>(uint(v56)%32))^base.I32_rotr(v50, v56) {
											v62 = v38 + int32(8)
										} else {
											v62 = int32(0)
										}
										v64 = v62
									}
								}
								v67 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v69 = v64
							}
						}
					}
					v73 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v75 = v69
				}
			}
		}
	}
	m.G0 = v11 - int32(-64)
	if l1 < int32(0) {
		v87 = v4
	} else {
		if v75 == int32(0) {
			v87 = v4
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 64, 4))) = l1
			v87 = int32(1)
		}
	}
	return v87
}
func F_wolfSSL_get_SSL_CTX(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return v2
}
