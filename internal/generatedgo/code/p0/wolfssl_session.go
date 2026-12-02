package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_SESSION_get_master_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	if l0 == v4 {
		v75 = v4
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
					v75 = v4
				} else {
					v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v21) {
						v69 = v4
					} else {
						v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v24) {
							v69 = v4
						} else {
							v27 = base.AtomicFence(m)
							v29 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v29 != 0 {
								v69 = v4
							} else {
								v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v31 = base.AtomicFence(m)
								v38 = v21*int32(656) + int32(18970832) + v30*int32(216)
								v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 1))))
								if v39 == int32(0) {
									v64 = v4
								} else {
									v47 = F_wc_Md5Hash(m, v38+int32(76), int32(32), v11)
									mBase = m.M
									if v47 != 0 {
										v64 = v4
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
	if l2 == int32(0) {
		return int32(48)
	} else {
		v85 = int32(0)
		if l2 < v85 {
			v101 = v85
		} else {
			if l1 == int32(0) {
				v101 = v85
			} else {
				if v75 == int32(0) {
					v101 = v85
				} else {
					v92 = int32(48)
					if base.Ui32(v92) <= base.Ui32(l2) {
						v95 = v92
					} else {
						v95 = l2
					}
					if v95 == int32(0) {
						v101 = v95
					} else {
						base.MemoryCopy(m, l1, v75+int32(101), v95)
						v101 = v95
					}
				}
			}
		}
		return v101
	}
}
func F_wolfSSL_SESSION_is_resumable(m *base.Module, l0 int32) int32 {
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
	var v82 int32
	_ = v82
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	if l0 == v2 {
		v72 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v72 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v72 = l0
			} else {
				v17 = F_wc_LockMutex(m, int32(18978048))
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
							v26 = F_wc_LockMutex(m, int32(18970800))
							mBase = m.M
							if v26 != 0 {
								v66 = v2
							} else {
								v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v28 = base.AtomicFence(m)
								v35 = v18*int32(656) + int32(18970832) + v27*int32(216)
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
								v64 = F_wc_UnLockMutex(m, int32(18970800))
								mBase = m.M
								v66 = v61
							}
						}
					}
					v70 = F_wc_UnLockMutex(m, int32(18978048))
					mBase = m.M
					v72 = v66
				}
			}
		}
	}
	m.G0 = v8 - int32(-64)
	if v72 == int32(0) {
		return int32(0)
	} else {
		v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 100, 1))))
		return base.B2i32(v82 != int32(0))
	}
}
func F_wolfSSL_set_session_id_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	v3 = l2
	v4 = int32(0)
	if l1 == v4 {
		v16 = v4
	} else {
		if l0 == int32(0) {
			v16 = v4
		} else {
			if base.Ui32(int32(32)) < base.Ui32(v3) {
				v16 = v4
			} else {
				if v3 != 0 {
					base.MemoryCopy(m, l0+int32(848), l1, v3)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))) = uint8(v3)
				v16 = int32(1)
			}
		}
	}
	return v16
}
