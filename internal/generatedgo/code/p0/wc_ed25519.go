package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_delete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = base.AtomicFence(m)
		v11 = l0 & int32(3)
		if v11 == int32(0) {
			base.MemoryFill(m, l0, int32(0), int32(104))
		} else {
			v18 = int32(4) - v11
			if v18 != 0 {
				base.MemoryFill(m, l0, int32(0), v18)
			} else {
			}
			v21 = l0 + v18
			v22 = int32(0)
			base.MemoryFill(m, v21, v22, int32(100))
			if v11 == v22 {
			} else {
				base.MemoryFill(m, v21+int32(100), int32(0), v11)
			}
		}
		v32 = base.AtomicFence(m)
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			} else {
			}
			return int32(0)
		}
	}
}
func F_wc_ed25519_import_public_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39 int32
	_ = v39
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60 int32
	_ = v60
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	v7 = int32(-173)
	if base.Ui32(l1) < base.Ui32(int32(32)) {
		v202 = v7
	} else {
		if l0 == int32(0) {
			v202 = v7
		} else {
			if l2 == int32(0) {
				v202 = v7
			} else {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if l1 != int32(33) {
					if base.B2i32(v14&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l1)) != 0 {
						v44 = l0 + int32(1)
						v46 = l0 + int32(33)
						v47 = int32(32)
						v48 = int32(0)
						v52 = m.G0
						v54 = v52 - int32(368)
						m.G0 = v54
						v60 = int32(16)
						v57, v57__h, v61, v61__h, v65, v65__h, v69, v69__h = base.Simd_p_fx49(m, v44, v48, v54, v47, v60, v46)
						v73 = v54 + int32(104)
						F_fe_frombytes(m, v73, v54+v47)
						mBase = m.M
						v78 = v54 + int32(144)
						F_fe_frombytes(m, v78, v54)
						mBase = m.M
						v81 = v54 + int32(184)
						F_fe_1(m, v81)
						mBase = m.M
						v84 = v54 + int32(320)
						F_fe_invert(m, v84, v81)
						mBase = m.M
						v87 = v54 + int32(272)
						F_fe_mul(m, v87, v73, v84)
						mBase = m.M
						v94 = v54 + int32(224)
						F_fe_mul(m, v94, v78, v84)
						mBase = m.M
						F_fe_tobytes(m, v54-int32(-64), v94)
						mBase = m.M
						v105 = F_fe_isnegative(m, v87)
						mBase = m.M
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 95, 1))))
						v109 = v105<<(uint(int32(7))%32) ^ v108
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 95, 1))) = uint8(v109)
						v123 = l2 + v47 - int32(16)
						v124 = v54 - int32(-64)
						v128 = int32(32)
						for {
							v130 = int32(0)
							v131, v131__h, v133, v133__h = base.Simd_p_fx50(m, v124, v130, v123, 0x0, 0x0)
							v136 = int32(16)
							v141 = v128 - v136
							if v141 != 0 {
								v123 = v123 - v136
								v124 = v124 + v136
								v128 = v141
								continue
							} else {
								break
							}
							break
						}
						m.G0 = v54 + int32(368)
						v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v188 = v186 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v188)
						v190 = int32(0)
						if l3 != 0 {
							v202 = v190
						} else {
							v191 = F_wc_ed25519_check_key(m, l2)
							mBase = m.M
							if v191 == int32(0) {
								v202 = v190
							} else {
								v196 = v191
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v199 = v197 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
								v202 = v196
							}
						}
					} else {
						if l1 != int32(32) {
							v196 = int32(-173)
							v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v199 = v197 & int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
							v202 = v196
						} else {
							v33 = l0
							v35 = int32(16)
							v39 = int32(0)
							v36, v36__h, v40, v40__h = base.Simd_p_fx51(m, v33, v35, l2, v39)
							v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v188 = v186 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v188)
							v190 = int32(0)
							if l3 != 0 {
								v202 = v190
							} else {
								v191 = F_wc_ed25519_check_key(m, l2)
								mBase = m.M
								if v191 == int32(0) {
									v202 = v190
								} else {
									v196 = v191
									v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
									v199 = v197 & int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
									v202 = v196
								}
							}
						}
					}
				} else {
					if v14&int32(255) != int32(64) {
						if base.B2i32(v14&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(l1)) != 0 {
							v44 = l0 + int32(1)
							v46 = l0 + int32(33)
							v47 = int32(32)
							v48 = int32(0)
							v52 = m.G0
							v54 = v52 - int32(368)
							m.G0 = v54
							v60 = int32(16)
							v57, v57__h, v61, v61__h, v65, v65__h, v69, v69__h = base.Simd_p_fx49(m, v44, v48, v54, v47, v60, v46)
							v73 = v54 + int32(104)
							F_fe_frombytes(m, v73, v54+v47)
							mBase = m.M
							v78 = v54 + int32(144)
							F_fe_frombytes(m, v78, v54)
							mBase = m.M
							v81 = v54 + int32(184)
							F_fe_1(m, v81)
							mBase = m.M
							v84 = v54 + int32(320)
							F_fe_invert(m, v84, v81)
							mBase = m.M
							v87 = v54 + int32(272)
							F_fe_mul(m, v87, v73, v84)
							mBase = m.M
							v94 = v54 + int32(224)
							F_fe_mul(m, v94, v78, v84)
							mBase = m.M
							F_fe_tobytes(m, v54-int32(-64), v94)
							mBase = m.M
							v105 = F_fe_isnegative(m, v87)
							mBase = m.M
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 95, 1))))
							v109 = v105<<(uint(int32(7))%32) ^ v108
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 95, 1))) = uint8(v109)
							v123 = l2 + v47 - int32(16)
							v124 = v54 - int32(-64)
							v128 = int32(32)
							for {
								v130 = int32(0)
								v131, v131__h, v133, v133__h = base.Simd_p_fx50(m, v124, v130, v123, 0x0, 0x0)
								v136 = int32(16)
								v141 = v128 - v136
								if v141 != 0 {
									v123 = v123 - v136
									v124 = v124 + v136
									v128 = v141
									continue
								} else {
									break
								}
								break
							}
							m.G0 = v54 + int32(368)
							v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v188 = v186 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v188)
							v190 = int32(0)
							if l3 != 0 {
								v202 = v190
							} else {
								v191 = F_wc_ed25519_check_key(m, l2)
								mBase = m.M
								if v191 == int32(0) {
									v202 = v190
								} else {
									v196 = v191
									v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
									v199 = v197 & int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
									v202 = v196
								}
							}
						} else {
							if l1 != int32(32) {
								v196 = int32(-173)
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v199 = v197 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
								v202 = v196
							} else {
								v33 = l0
								v35 = int32(16)
								v39 = int32(0)
								v36, v36__h, v40, v40__h = base.Simd_p_fx51(m, v33, v35, l2, v39)
								v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v188 = v186 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v188)
								v190 = int32(0)
								if l3 != 0 {
									v202 = v190
								} else {
									v191 = F_wc_ed25519_check_key(m, l2)
									mBase = m.M
									if v191 == int32(0) {
										v202 = v190
									} else {
										v196 = v191
										v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
										v199 = v197 & int32(253)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
										v202 = v196
									}
								}
							}
						}
					} else {
						v33 = l0 + int32(1)
						v35 = int32(16)
						v39 = int32(0)
						v36, v36__h, v40, v40__h = base.Simd_p_fx51(m, v33, v35, l2, v39)
						v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v188 = v186 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v188)
						v190 = int32(0)
						if l3 != 0 {
							v202 = v190
						} else {
							v191 = F_wc_ed25519_check_key(m, l2)
							mBase = m.M
							if v191 == int32(0) {
								v202 = v190
							} else {
								v196 = v191
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								v199 = v197 & int32(253)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v199)
								v202 = v196
							}
						}
					}
				}
			}
		}
	}
	return v202
}
func F_wc_ed25519_verify_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v8 = int32(0)
	v10 = F_wc_ed25519_verify_msg_ex(m, l0, l1, l2, l3, l4, l5, int32(255), v8, v8)
	return v10
}
