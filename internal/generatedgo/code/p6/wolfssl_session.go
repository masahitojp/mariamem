package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_set_cipher(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	if l0 == v3 {
		v74 = v3
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v74 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v74 = l0
			} else {
				v19 = F_wc_LockMutex(m, int32(18978048))
				mBase = m.M
				if v19 != 0 {
					v74 = v3
				} else {
					v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v20) {
						v68 = v3
					} else {
						v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v23) {
							v68 = v3
						} else {
							v26 = base.AtomicFence(m)
							v28 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v28 != 0 {
								v68 = v3
							} else {
								v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v30 = base.AtomicFence(m)
								v37 = v20*int32(656) + int32(18970832) + v29*int32(216)
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 108, 1))))
								if v38 == int32(0) {
									v63 = v3
								} else {
									v46 = F_wc_Md5Hash(m, v37+int32(76), int32(32), v10)
									mBase = m.M
									if v46 != 0 {
										v63 = v3
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
										v55 = int32(8)
										if v48 == int32(base.Ui32((v49^base.I32_rotr(v49, int32(16)))&int32(-16711936))>>(uint(v55)%32))^base.I32_rotr(v49, v55) {
											v61 = v37 + int32(8)
										} else {
											v61 = int32(0)
										}
										v63 = v61
									}
								}
								v66 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v68 = v63
							}
						}
					}
					v72 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v74 = v68
				}
			}
		}
	}
	m.G0 = v10 - int32(-64)
	if l1 == int32(0) {
		v89 = v3
	} else {
		if v74 == int32(0) {
			v89 = v3
		} else {
			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 154, 1))) = uint8(v84)
			v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 155, 1))) = uint8(v86)
			v89 = int32(1)
		}
	}
	return v89
}
