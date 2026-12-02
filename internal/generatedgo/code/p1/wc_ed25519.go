package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_export_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v6 = int32(-173)
	if l0 == int32(0) {
		v28 = v6
	} else {
		if l1 == int32(0) {
			v28 = v6
		} else {
			if l2 == int32(0) {
				v28 = v6
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v14 = int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v14
				if base.Ui32(v13) < base.Ui32(v14) {
					v28 = int32(-132)
				} else {
					v25 = int32(0)
					base.Simd_p_fx240(m, l0, l1)
					v28 = v25
				}
			}
		}
	}
	return v28
}
func F_wc_ed25519_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v88 int32
	_ = v88
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v237 int32
	_ = v237
	var v241, v241__h uint64
	_, _ = v241, v241__h
	var v244 int32
	_ = v244
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v252 int32
	_ = v252
	v8, v8__h = 0x0, 0x0
	v9 = int32(-173)
	if l0 == int32(0) {
		v252 = v9
		return v252
	} else {
		if l4 == int32(0) {
			v252 = v9
			return v252
		} else {
			if base.B2i32(l1 != int32(64))&base.B2i32(l1 != int32(32)) != 0 {
				v252 = v9
				return v252
			} else {
				if l2 == int32(0) {
					if l1 != int32(64) {
						v252 = v9
						return v252
					} else {
						if l3 != 0 {
							v252 = v9
							return v252
						} else {
							v23 = int32(32)
							v28 = l0 + v23
							v29 = v23
							v31, v31__h, v35, v35__h = base.Simd_p_fx238(m, l0, l4)
							v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
							v40 = v38 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v40)
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
							if v29 != int32(33) {
								if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
									v72 = v28 + int32(1)
									v74 = v28 + int32(33)
									v75 = int32(32)
									v76 = int32(0)
									v80 = m.G0
									v82 = v80 - int32(368)
									m.G0 = v82
									v88 = int32(16)
									v85, v85__h, v89, v89__h, v93, v93__h, v97, v97__h = base.Simd_p_fx49(m, v72, v76, v82, v75, v88, v74)
									v101 = v82 + int32(104)
									F_fe_frombytes(m, v101, v82+v75)
									mBase = m.M
									v106 = v82 + int32(144)
									F_fe_frombytes(m, v106, v82)
									mBase = m.M
									v109 = v82 + int32(184)
									F_fe_1(m, v109)
									mBase = m.M
									v112 = v82 + int32(320)
									F_fe_invert(m, v112, v109)
									mBase = m.M
									v115 = v82 + int32(272)
									F_fe_mul(m, v115, v101, v112)
									mBase = m.M
									v122 = v82 + int32(224)
									F_fe_mul(m, v122, v106, v112)
									mBase = m.M
									F_fe_tobytes(m, v82-int32(-64), v122)
									mBase = m.M
									v133 = F_fe_isnegative(m, v115)
									mBase = m.M
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))))
									v137 = v133<<(uint(int32(7))%32) ^ v136
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))) = uint8(v137)
									v151 = l4 + v75 - int32(16)
									v152 = v82 - int32(-64)
									v156 = int32(32)
									for {
										v158 = int32(0)
										v159, v159__h, v161, v161__h = base.Simd_p_fx50(m, v152, v158, v151, 0x0, 0x0)
										v164 = int32(16)
										v169 = v156 - v164
										if v169 != 0 {
											v151 = v151 - v164
											v152 = v152 + v164
											v156 = v169
											continue
										} else {
											break
										}
										break
									}
									m.G0 = v82 + int32(368)
									v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
									v213 = v212
									v217 = v213 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
									if l5 != 0 {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v219 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v219 == int32(0) {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v223 = v222
											v225 = v219
											v227 = v223 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
											v229 = base.AtomicFence(m)
											v231 = l4 + int32(32)
											v232, v232__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
											base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
											v237 = base.AtomicFence(m)
											return v225
										}
									}
								} else {
									if v29 != int32(32) {
										v223 = v40
										v225 = int32(-173)
										v227 = v223 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
										v229 = base.AtomicFence(m)
										v231 = l4 + int32(32)
										v232, v232__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
										base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
										v237 = base.AtomicFence(m)
										return v225
									} else {
										v61 = v28
										v63 = int32(16)
										v67 = int32(0)
										v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
										v213 = v40
										v217 = v213 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
										if l5 != 0 {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v219 = F_wc_ed25519_check_key(m, l4)
											mBase = m.M
											if v219 == int32(0) {
												v244 = int32(0)
												v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
												v252 = v244
												return v252
											} else {
												v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
												v223 = v222
												v225 = v219
												v227 = v223 & int32(252)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
												v229 = base.AtomicFence(m)
												v231 = l4 + int32(32)
												v232, v232__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
												base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
												v237 = base.AtomicFence(m)
												return v225
											}
										}
									}
								}
							} else {
								if v42&int32(255) != int32(64) {
									if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
										v72 = v28 + int32(1)
										v74 = v28 + int32(33)
										v75 = int32(32)
										v76 = int32(0)
										v80 = m.G0
										v82 = v80 - int32(368)
										m.G0 = v82
										v88 = int32(16)
										v85, v85__h, v89, v89__h, v93, v93__h, v97, v97__h = base.Simd_p_fx49(m, v72, v76, v82, v75, v88, v74)
										v101 = v82 + int32(104)
										F_fe_frombytes(m, v101, v82+v75)
										mBase = m.M
										v106 = v82 + int32(144)
										F_fe_frombytes(m, v106, v82)
										mBase = m.M
										v109 = v82 + int32(184)
										F_fe_1(m, v109)
										mBase = m.M
										v112 = v82 + int32(320)
										F_fe_invert(m, v112, v109)
										mBase = m.M
										v115 = v82 + int32(272)
										F_fe_mul(m, v115, v101, v112)
										mBase = m.M
										v122 = v82 + int32(224)
										F_fe_mul(m, v122, v106, v112)
										mBase = m.M
										F_fe_tobytes(m, v82-int32(-64), v122)
										mBase = m.M
										v133 = F_fe_isnegative(m, v115)
										mBase = m.M
										v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))))
										v137 = v133<<(uint(int32(7))%32) ^ v136
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))) = uint8(v137)
										v151 = l4 + v75 - int32(16)
										v152 = v82 - int32(-64)
										v156 = int32(32)
										for {
											v158 = int32(0)
											v159, v159__h, v161, v161__h = base.Simd_p_fx50(m, v152, v158, v151, 0x0, 0x0)
											v164 = int32(16)
											v169 = v156 - v164
											if v169 != 0 {
												v151 = v151 - v164
												v152 = v152 + v164
												v156 = v169
												continue
											} else {
												break
											}
											break
										}
										m.G0 = v82 + int32(368)
										v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v213 = v212
										v217 = v213 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
										if l5 != 0 {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v219 = F_wc_ed25519_check_key(m, l4)
											mBase = m.M
											if v219 == int32(0) {
												v244 = int32(0)
												v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
												v252 = v244
												return v252
											} else {
												v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
												v223 = v222
												v225 = v219
												v227 = v223 & int32(252)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
												v229 = base.AtomicFence(m)
												v231 = l4 + int32(32)
												v232, v232__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
												base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
												v237 = base.AtomicFence(m)
												return v225
											}
										}
									} else {
										if v29 != int32(32) {
											v223 = v40
											v225 = int32(-173)
											v227 = v223 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
											v229 = base.AtomicFence(m)
											v231 = l4 + int32(32)
											v232, v232__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
											base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
											v237 = base.AtomicFence(m)
											return v225
										} else {
											v61 = v28
											v63 = int32(16)
											v67 = int32(0)
											v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
											v213 = v40
											v217 = v213 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
											if l5 != 0 {
												v244 = int32(0)
												v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
												v252 = v244
												return v252
											} else {
												v219 = F_wc_ed25519_check_key(m, l4)
												mBase = m.M
												if v219 == int32(0) {
													v244 = int32(0)
													v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
													v252 = v244
													return v252
												} else {
													v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
													v223 = v222
													v225 = v219
													v227 = v223 & int32(252)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
													v229 = base.AtomicFence(m)
													v231 = l4 + int32(32)
													v232, v232__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
													base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
													v237 = base.AtomicFence(m)
													return v225
												}
											}
										}
									}
								} else {
									v61 = v28 + int32(1)
									v63 = int32(16)
									v67 = int32(0)
									v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
									v213 = v40
									v217 = v213 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
									if l5 != 0 {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v219 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v219 == int32(0) {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v223 = v222
											v225 = v219
											v227 = v223 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
											v229 = base.AtomicFence(m)
											v231 = l4 + int32(32)
											v232, v232__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
											base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
											v237 = base.AtomicFence(m)
											return v225
										}
									}
								}
							}
						}
					}
				} else {
					if base.Ui32(l3) < base.Ui32(int32(32)) {
						v252 = v9
						return v252
					} else {
						v28 = l2
						v29 = l3
						v31, v31__h, v35, v35__h = base.Simd_p_fx238(m, l0, l4)
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
						v40 = v38 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v40)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
						if v29 != int32(33) {
							if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
								v72 = v28 + int32(1)
								v74 = v28 + int32(33)
								v75 = int32(32)
								v76 = int32(0)
								v80 = m.G0
								v82 = v80 - int32(368)
								m.G0 = v82
								v88 = int32(16)
								v85, v85__h, v89, v89__h, v93, v93__h, v97, v97__h = base.Simd_p_fx49(m, v72, v76, v82, v75, v88, v74)
								v101 = v82 + int32(104)
								F_fe_frombytes(m, v101, v82+v75)
								mBase = m.M
								v106 = v82 + int32(144)
								F_fe_frombytes(m, v106, v82)
								mBase = m.M
								v109 = v82 + int32(184)
								F_fe_1(m, v109)
								mBase = m.M
								v112 = v82 + int32(320)
								F_fe_invert(m, v112, v109)
								mBase = m.M
								v115 = v82 + int32(272)
								F_fe_mul(m, v115, v101, v112)
								mBase = m.M
								v122 = v82 + int32(224)
								F_fe_mul(m, v122, v106, v112)
								mBase = m.M
								F_fe_tobytes(m, v82-int32(-64), v122)
								mBase = m.M
								v133 = F_fe_isnegative(m, v115)
								mBase = m.M
								v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))))
								v137 = v133<<(uint(int32(7))%32) ^ v136
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))) = uint8(v137)
								v151 = l4 + v75 - int32(16)
								v152 = v82 - int32(-64)
								v156 = int32(32)
								for {
									v158 = int32(0)
									v159, v159__h, v161, v161__h = base.Simd_p_fx50(m, v152, v158, v151, 0x0, 0x0)
									v164 = int32(16)
									v169 = v156 - v164
									if v169 != 0 {
										v151 = v151 - v164
										v152 = v152 + v164
										v156 = v169
										continue
									} else {
										break
									}
									break
								}
								m.G0 = v82 + int32(368)
								v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
								v213 = v212
								v217 = v213 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
								if l5 != 0 {
									v244 = int32(0)
									v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
									v252 = v244
									return v252
								} else {
									v219 = F_wc_ed25519_check_key(m, l4)
									mBase = m.M
									if v219 == int32(0) {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v223 = v222
										v225 = v219
										v227 = v223 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
										v229 = base.AtomicFence(m)
										v231 = l4 + int32(32)
										v232, v232__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
										base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
										v237 = base.AtomicFence(m)
										return v225
									}
								}
							} else {
								if v29 != int32(32) {
									v223 = v40
									v225 = int32(-173)
									v227 = v223 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
									v229 = base.AtomicFence(m)
									v231 = l4 + int32(32)
									v232, v232__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
									base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
									v237 = base.AtomicFence(m)
									return v225
								} else {
									v61 = v28
									v63 = int32(16)
									v67 = int32(0)
									v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
									v213 = v40
									v217 = v213 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
									if l5 != 0 {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v219 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v219 == int32(0) {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v223 = v222
											v225 = v219
											v227 = v223 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
											v229 = base.AtomicFence(m)
											v231 = l4 + int32(32)
											v232, v232__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
											base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
											v237 = base.AtomicFence(m)
											return v225
										}
									}
								}
							}
						} else {
							if v42&int32(255) != int32(64) {
								if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
									v72 = v28 + int32(1)
									v74 = v28 + int32(33)
									v75 = int32(32)
									v76 = int32(0)
									v80 = m.G0
									v82 = v80 - int32(368)
									m.G0 = v82
									v88 = int32(16)
									v85, v85__h, v89, v89__h, v93, v93__h, v97, v97__h = base.Simd_p_fx49(m, v72, v76, v82, v75, v88, v74)
									v101 = v82 + int32(104)
									F_fe_frombytes(m, v101, v82+v75)
									mBase = m.M
									v106 = v82 + int32(144)
									F_fe_frombytes(m, v106, v82)
									mBase = m.M
									v109 = v82 + int32(184)
									F_fe_1(m, v109)
									mBase = m.M
									v112 = v82 + int32(320)
									F_fe_invert(m, v112, v109)
									mBase = m.M
									v115 = v82 + int32(272)
									F_fe_mul(m, v115, v101, v112)
									mBase = m.M
									v122 = v82 + int32(224)
									F_fe_mul(m, v122, v106, v112)
									mBase = m.M
									F_fe_tobytes(m, v82-int32(-64), v122)
									mBase = m.M
									v133 = F_fe_isnegative(m, v115)
									mBase = m.M
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))))
									v137 = v133<<(uint(int32(7))%32) ^ v136
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 95, 1))) = uint8(v137)
									v151 = l4 + v75 - int32(16)
									v152 = v82 - int32(-64)
									v156 = int32(32)
									for {
										v158 = int32(0)
										v159, v159__h, v161, v161__h = base.Simd_p_fx50(m, v152, v158, v151, 0x0, 0x0)
										v164 = int32(16)
										v169 = v156 - v164
										if v169 != 0 {
											v151 = v151 - v164
											v152 = v152 + v164
											v156 = v169
											continue
										} else {
											break
										}
										break
									}
									m.G0 = v82 + int32(368)
									v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
									v213 = v212
									v217 = v213 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
									if l5 != 0 {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v219 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v219 == int32(0) {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v223 = v222
											v225 = v219
											v227 = v223 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
											v229 = base.AtomicFence(m)
											v231 = l4 + int32(32)
											v232, v232__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
											base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
											v237 = base.AtomicFence(m)
											return v225
										}
									}
								} else {
									if v29 != int32(32) {
										v223 = v40
										v225 = int32(-173)
										v227 = v223 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
										v229 = base.AtomicFence(m)
										v231 = l4 + int32(32)
										v232, v232__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
										base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
										v237 = base.AtomicFence(m)
										return v225
									} else {
										v61 = v28
										v63 = int32(16)
										v67 = int32(0)
										v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
										v213 = v40
										v217 = v213 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
										if l5 != 0 {
											v244 = int32(0)
											v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
											v252 = v244
											return v252
										} else {
											v219 = F_wc_ed25519_check_key(m, l4)
											mBase = m.M
											if v219 == int32(0) {
												v244 = int32(0)
												v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
												v252 = v244
												return v252
											} else {
												v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
												v223 = v222
												v225 = v219
												v227 = v223 & int32(252)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
												v229 = base.AtomicFence(m)
												v231 = l4 + int32(32)
												v232, v232__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
												base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
												v237 = base.AtomicFence(m)
												return v225
											}
										}
									}
								}
							} else {
								v61 = v28 + int32(1)
								v63 = int32(16)
								v67 = int32(0)
								v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
								v213 = v40
								v217 = v213 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v217)
								if l5 != 0 {
									v244 = int32(0)
									v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
									v252 = v244
									return v252
								} else {
									v219 = F_wc_ed25519_check_key(m, l4)
									mBase = m.M
									if v219 == int32(0) {
										v244 = int32(0)
										v241, v241__h, v245, v245__h = base.Simd_p_fx239(m, l4, v244)
										v252 = v244
										return v252
									} else {
										v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v223 = v222
										v225 = v219
										v227 = v223 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v227)
										v229 = base.AtomicFence(m)
										v231 = l4 + int32(32)
										v232, v232__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v231, int32(16), v232, v232__h)
										base.Simd_p_v128_store(m, v231, int32(0), v8, v8__h)
										v237 = base.AtomicFence(m)
										return v225
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
