package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ECDSA_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l5 == v7 {
		v59 = v7
		m.G0 = v10 + int32(16)
		return v59
	} else {
		v14 = F_wc_InitRng(m, v10)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
				if v19 == int32(0) {
					v25 = F___pthread_mutex_lock(m, int32(18998020))
					mBase = m.M
					if v25 != 0 {
						v26 = int32(-106)
					} else {
						v26 = int32(0)
					}
					if v26 == int32(0) {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
						if v30 != 0 {
							v40 = F___pthread_mutex_unlock(m, int32(18998020))
							mBase = m.M
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
							if v43 == int32(0) {
								v59 = v7
								m.G0 = v10 + int32(16)
								return v59
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
								v48 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, int32(18997860), v47)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									v59 = base.B2i32(v48 == int32(0))
									m.G0 = v10 + int32(16)
									return v59
								}
							}
						} else {
							v32 = F_wc_InitRng(m, int32(18997860))
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								if v32 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
								}
								v40 = F___pthread_mutex_unlock(m, int32(18998020))
								mBase = m.M
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v43 == int32(0) {
									v59 = v7
									m.G0 = v10 + int32(16)
									return v59
								} else {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
									v48 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, int32(18997860), v47)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										v59 = base.B2i32(v48 == int32(0))
										m.G0 = v10 + int32(16)
										return v59
									}
								}
							}
						}
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
						if v43 == int32(0) {
							v59 = v7
							m.G0 = v10 + int32(16)
							return v59
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
							v48 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, int32(18997860), v47)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v59 = base.B2i32(v48 == int32(0))
								m.G0 = v10 + int32(16)
								return v59
							}
						}
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
					v48 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, int32(18997860), v47)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						v59 = base.B2i32(v48 == int32(0))
						m.G0 = v10 + int32(16)
						return v59
					}
				}
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
				v53 = F_wc_ecc_sign_hash(m, l1, l2, l3, l4, v10, v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					v57 = F_wc_FreeRng(m, v10)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v59 = base.B2i32(v53 == int32(0))
						m.G0 = v10 + int32(16)
						return v59
					}
				}
			}
		}
	}
}
