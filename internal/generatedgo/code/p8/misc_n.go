package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_native_password_auth_client(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v138 int32
	_ = v138
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v145 int32
	_ = v145
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v11 != 0 {
		v13 = l1 + int32(902)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v13
		v37 = v13
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 632, 4)))
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
		if v40 != 0 {
			v41 = m.G0
			v43 = v41 - int32(96)
			m.G0 = v43
			v47 = F_strlen(m, v39)
			mBase = m.M
			v49 = m.G0
			v50 = int32(112)
			v51 = v49 - v50
			m.G0 = v51
			v54 = v51 + int32(12)
			v55 = F_wc_InitSha(m, v54)
			mBase = m.M
			v58 = F_wc_ShaUpdate(m, v54, v39, v47)
			mBase = m.M
			v61 = F_wc_ShaFinal(m, v54, v43-int32(-64))
			mBase = m.M
			m.G0 = v51 + v50
			v71 = m.G0
			v72 = int32(112)
			v73 = v71 - v72
			m.G0 = v73
			v76 = v73 + int32(12)
			v77 = F_wc_InitSha(m, v76)
			mBase = m.M
			v80 = F_wc_ShaUpdate(m, v76, v43-int32(-64), int32(20))
			mBase = m.M
			v83 = F_wc_ShaFinal(m, v76, v43+int32(32))
			mBase = m.M
			m.G0 = v73 + v72
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 8))) = int64(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v43 + int32(32)
			v97 = m.G0
			v99 = v97 - int32(112)
			m.G0 = v99
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v43
			v104 = F_wc_InitSha(m, v99+int32(8))
			mBase = m.M
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v105 + int32(4)
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
			if v109 != 0 {
				v111 = v105
				v113 = v109
				for {
					v114 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v111 + v114
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
					v120 = F_wc_ShaUpdate(m, v99+v114, v113, v119)
					mBase = m.M
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v121 + int32(4)
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
					if v125 != 0 {
						v111 = v121
						v113 = v125
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v132 = F_wc_ShaFinal(m, v99+int32(8), v9)
			mBase = m.M
			m.G0 = v99 + int32(112)
			v138 = int32(0)
			v137, v137__h, v139, v139__h, v140, v140__h, v144, v144__h = base.Simd_p_fx1015(m, v43, v9, v138)
			v145 = int32(16)
			v146, v146__h = base.Simd_p_v128_load32_zero(m, v9, v145)
			__sv1, __sv1__h = base.Simd_p_v128_xor(v144, v144__h, v146, v146__h)
			base.Simd_p_v128_store32_lane(m, v9, v145, v138, __sv1, __sv1__h)
			m.G0 = v43 + int32(96)
			v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v156 = m.T0[v155].(func(*base.Module, int32, int32, int32) int32)(m, l0, v9, int32(20))
			mBase = m.M
			v157 = m.ExcPending
			if v157 != 0 {
				return int32(0)
			} else {
				if v156 == int32(0) {
					v172 = int32(-1)
				} else {
					v172 = int32(0)
				}
				m.G0 = v9 + int32(32)
				return v172
			}
		} else {
			v161 = int32(0)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v165 = m.T0[v164].(func(*base.Module, int32, int32, int32) int32)(m, l0, v161, v161)
			mBase = m.M
			v166 = m.ExcPending
			if v166 != 0 {
				return int32(0)
			} else {
				if v165 != 0 {
					v172 = v161
				} else {
					v172 = int32(-1)
				}
				m.G0 = v9 + int32(32)
				return v172
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l0, v9+int32(28))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 < int32(0) {
				v172 = int32(0)
				m.G0 = v9 + int32(32)
				return v172
			} else {
				if v18 != int32(21) {
					v172 = int32(2012)
					m.G0 = v9 + int32(32)
					return v172
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
					v29 = int32(0)
					v30, v30__h = base.Simd_p_v128_load(m, v27, v29)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 922, 1))) = uint8(v29)
					base.Simd_p_v128_store(m, l1, int32(902), v30, v30__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 918, 4))) = v28
					v37 = v27
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 632, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
					if v40 != 0 {
						v41 = m.G0
						v43 = v41 - int32(96)
						m.G0 = v43
						v47 = F_strlen(m, v39)
						mBase = m.M
						v49 = m.G0
						v50 = int32(112)
						v51 = v49 - v50
						m.G0 = v51
						v54 = v51 + int32(12)
						v55 = F_wc_InitSha(m, v54)
						mBase = m.M
						v58 = F_wc_ShaUpdate(m, v54, v39, v47)
						mBase = m.M
						v61 = F_wc_ShaFinal(m, v54, v43-int32(-64))
						mBase = m.M
						m.G0 = v51 + v50
						v71 = m.G0
						v72 = int32(112)
						v73 = v71 - v72
						m.G0 = v73
						v76 = v73 + int32(12)
						v77 = F_wc_InitSha(m, v76)
						mBase = m.M
						v80 = F_wc_ShaUpdate(m, v76, v43-int32(-64), int32(20))
						mBase = m.M
						v83 = F_wc_ShaFinal(m, v76, v43+int32(32))
						mBase = m.M
						m.G0 = v73 + v72
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 8))) = int64(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v43 + int32(32)
						v97 = m.G0
						v99 = v97 - int32(112)
						m.G0 = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v43
						v104 = F_wc_InitSha(m, v99+int32(8))
						mBase = m.M
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v105 + int32(4)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
						if v109 != 0 {
							v111 = v105
							v113 = v109
							for {
								v114 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v111 + v114
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
								v120 = F_wc_ShaUpdate(m, v99+v114, v113, v119)
								mBase = m.M
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 108, 4))) = v121 + int32(4)
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
								if v125 != 0 {
									v111 = v121
									v113 = v125
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v132 = F_wc_ShaFinal(m, v99+int32(8), v9)
						mBase = m.M
						m.G0 = v99 + int32(112)
						v138 = int32(0)
						v137, v137__h, v139, v139__h, v140, v140__h, v144, v144__h = base.Simd_p_fx1015(m, v43, v9, v138)
						v145 = int32(16)
						v146, v146__h = base.Simd_p_v128_load32_zero(m, v9, v145)
						__sv2, __sv2__h = base.Simd_p_v128_xor(v144, v144__h, v146, v146__h)
						base.Simd_p_v128_store32_lane(m, v9, v145, v138, __sv2, __sv2__h)
						m.G0 = v43 + int32(96)
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v156 = m.T0[v155].(func(*base.Module, int32, int32, int32) int32)(m, l0, v9, int32(20))
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							return int32(0)
						} else {
							if v156 == int32(0) {
								v172 = int32(-1)
							} else {
								v172 = int32(0)
							}
							m.G0 = v9 + int32(32)
							return v172
						}
					} else {
						v161 = int32(0)
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v165 = m.T0[v164].(func(*base.Module, int32, int32, int32) int32)(m, l0, v161, v161)
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							return int32(0)
						} else {
							if v165 != 0 {
								v172 = v161
							} else {
								v172 = int32(-1)
							}
							m.G0 = v9 + int32(32)
							return v172
						}
					}
				}
			}
		}
	}
}
