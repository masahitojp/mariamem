package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_init(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(0)
		base.MemoryFill(m, l0, v6, int32(104))
		return v6
	}
}
func F_wc_ed25519_make_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108 int32
	_ = v108
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116 int32
	_ = v116
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	v6 = m.G0
	v8 = v6 - int32(288)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v225 = v10
	} else {
		if l1 == int32(0) {
			v225 = v10
		} else {
			if l2 != int32(32) {
				v225 = v10
			} else {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
				if v18&int32(1) == int32(0) {
					v225 = int32(-216)
				} else {
					v24 = v8 - int32(-64)
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
					if v24 == int32(0) {
						v54 = int32(-173)
					} else {
						v34 = int32(0)
						base.MemoryFill(m, v24-int32(-64), v34, int32(160))
						v37, v37__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
						base.Simd_p_v128_store(m, v24, int32(48), v37, v37__h)
						v40, v40__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
						base.Simd_p_v128_store(m, v24, int32(32), v40, v40__h)
						v43, v43__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
						base.Simd_p_v128_store(m, v24, int32(16), v43, v43__h)
						v46, v46__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
						base.Simd_p_v128_store(m, v24, v34, v46, v46__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 216, 4))) = v27
						v50, v50__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v24, int32(200), v50, v50__h)
						v54 = v34
					}
					if v54 != 0 {
						v225 = v54
					} else {
						v57 = int32(32)
						v60 = F_wc_Sha512Update(m, v8-int32(-64), l0+v57, v57)
						mBase = m.M
						if v60 != 0 {
							v62 = v8 - int32(-64)
							if v62 != 0 {
								v65 = base.AtomicFence(m)
								v67 = v62 & int32(3)
								if v67 == int32(0) {
									base.MemoryFill(m, v62, int32(0), int32(224))
								} else {
									v74 = int32(4) - v67
									if v74 != 0 {
										base.MemoryFill(m, v62, int32(0), v74)
									} else {
									}
									v77 = v62 + v74
									v78 = int32(0)
									base.MemoryFill(m, v77, v78, int32(220))
									if v67 == v78 {
									} else {
										if v67 == int32(0) {
										} else {
											base.MemoryFill(m, v77+int32(220), int32(0), v67)
										}
									}
								}
								v91 = base.AtomicFence(m)
							} else {
							}
							v225 = v60
						} else {
							v96 = v8 - int32(-64)
							v98 = int32(-173)
							if v96 == int32(0) {
								v138 = v98
							} else {
								if v8 == int32(0) {
									v138 = v98
								} else {
									v103 = F_Sha512Final(m, v96)
									mBase = m.M
									if v103 != 0 {
										v138 = v103
									} else {
										v104 = int32(48)
										v108 = int32(32)
										v112 = int32(16)
										v116 = int32(0)
										v120, v120__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
										v123, v123__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
										v126, v126__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
										v129, v129__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
										base.Simd_p_fx122(m, v96, v8, v120, v120__h, v123, v123__h, v126, v126__h, v129, v129__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 192, 4))) = v116
										v135, v135__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(200), v135, v135__h)
										v138 = v116
									}
								}
							}
							v140 = v8 - int32(-64)
							if v140 != 0 {
								v143 = base.AtomicFence(m)
								v145 = v140 & int32(3)
								if v145 == int32(0) {
									base.MemoryFill(m, v140, int32(0), int32(224))
								} else {
									v152 = int32(4) - v145
									if v152 != 0 {
										base.MemoryFill(m, v140, int32(0), v152)
									} else {
									}
									v155 = v140 + v152
									v156 = int32(0)
									base.MemoryFill(m, v155, v156, int32(220))
									if v145 == v156 {
									} else {
										if v145 == int32(0) {
										} else {
											base.MemoryFill(m, v155+int32(220), int32(0), v145)
										}
									}
								}
								v169 = base.AtomicFence(m)
							} else {
							}
							if v138 != 0 {
								v225 = v138
							} else {
								v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
								v175 = v173 & int32(248)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v175)
								v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))))
								v181 = v177&int32(63) | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v181)
								v184 = v8 - int32(-64)
								F_ge_scalarmult_base(m, v184, v8)
								mBase = m.M
								v189 = m.G0
								v190 = int32(144)
								v191 = v189 - v190
								m.G0 = v191
								v194 = v191 + int32(96)
								F_fe_invert(m, v194, v184+int32(80))
								mBase = m.M
								v199 = v191 + int32(48)
								F_fe_mul(m, v199, v184, v194)
								mBase = m.M
								F_fe_mul(m, v191, v184+int32(40), v194)
								mBase = m.M
								F_fe_tobytes(m, l1, v191)
								mBase = m.M
								v211 = F_fe_isnegative(m, v199)
								mBase = m.M
								v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
								v215 = v211<<(uint(int32(7))%32) ^ v214
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))) = uint8(v215)
								m.G0 = v191 + v190
								v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
								v222 = v220 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v222)
								v225 = int32(0)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v8 + int32(288)
	return v225
}
func F_wc_ed25519_priv_size(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(64)
	} else {
		v4 = int32(-173)
	}
	return v4
}
func F_wc_ed25519_sign_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v7 = int32(0)
	v9 = F_wc_ed25519_sign_msg_ex(m, l0, l1, l2, l3, l4, int32(255), v7, v7)
	return v9
}
