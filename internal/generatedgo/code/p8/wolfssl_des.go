package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DES_check_key_parity(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	var v4 int32
	_ = v4
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	v4 = int32(0)
	v5, v5__h = base.Simd_p_v128_load64_zero(m, l0, v4)
	v8 = int32(2)
	v10 = int32(1)
	v13 = int32(3)
	v16 = int32(4)
	v19 = int32(5)
	v22 = int32(6)
	v25 = int32(7)
	v57, v57__h = base.Simd_p_fx994(m, v5, v5__h)
	__sv1, __sv1__h = base.Simd_p_fx512(m, v57, v57__h)
	return base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, v4) & v10
}
func F_wolfSSL_DES_set_key_checked(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v207 int32
	_ = v207
	v4 = int32(-2)
	if l0 == int32(0) {
		v207 = v4
		return v207
	} else {
		if l1 == int32(0) {
			v207 = v4
			return v207
		} else {
			v11 = int32(0)
			v12, v12__h = base.Simd_p_v128_load64_zero(m, l0, v11)
			v15 = int32(2)
			v17 = int32(1)
			v20 = int32(3)
			v23 = int32(4)
			v26 = int32(5)
			v29 = int32(6)
			v32 = int32(7)
			v64, v64__h = base.Simd_p_fx994(m, v12, v12__h)
			__sv1, __sv1__h = base.Simd_p_fx512(m, v64, v64__h)
			if base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, v11)&v17 == int32(0) {
				return int32(-1)
			} else {
				v78 = int32(1)
				if l0 == int32(0) {
					v200 = v78
					v203 = v200
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v81 <= int32(16843008) {
						if v81 <= int32(-33423872) {
							if v81 <= int32(-522133281) {
								if v81 == int32(-536748031) {
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v158 == int32(-251531007) {
										v200 = int32(1)
									} else {
										v200 = int32(0)
									}
									v203 = v200
								} else {
									if v81 == int32(-534781921) {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v174 == int32(-250679026) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							} else {
								if v81 == int32(-522133280) {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v139 != int32(-235802127) {
										v203 = int32(0)
									} else {
										v200 = v78
										v203 = v200
									}
								} else {
									if v81 == int32(-520167170) {
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v186 == int32(-234950146) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							}
						} else {
							if v81 <= int32(-18809121) {
								if v81 == int32(-33423871) {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v166 == int32(-33423871) {
										v200 = int32(1)
									} else {
										v200 = int32(0)
									}
									v203 = v200
								} else {
									if v81 == int32(-31457761) {
										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v182 == int32(-32571890) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							} else {
								if v81 == int32(-18809120) {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v194 != int32(-17694991) {
										v200 = int32(0)
									} else {
										v200 = int32(1)
									}
									v203 = v200
								} else {
									if v81 == int32(-16843010) {
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v136 != int32(-16843010) {
											v203 = int32(0)
										} else {
											v200 = v78
											v203 = v200
										}
									} else {
										v203 = int32(0)
									}
								}
							}
						}
					} else {
						if v81 <= int32(520167168) {
							if v81 <= int32(31457759) {
								if v81 == int32(16843009) {
									v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v189 == int32(16843009) {
										v200 = v78
										v203 = v200
									} else {
										v203 = int32(0)
									}
								} else {
									if v81 == int32(18809119) {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v146 == int32(17694990) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							} else {
								if v81 == int32(31457760) {
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v154 == int32(32571889) {
										v200 = int32(1)
									} else {
										v200 = int32(0)
									}
									v203 = v200
								} else {
									if v81 == int32(33423870) {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v162 == int32(33423870) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							}
						} else {
							if v81 <= int32(534781919) {
								if v81 == int32(520167169) {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v150 == int32(234950145) {
										v200 = int32(1)
									} else {
										v200 = int32(0)
									}
									v203 = v200
								} else {
									if v81 == int32(522133279) {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v142 != int32(235802126) {
											v203 = int32(0)
										} else {
											v200 = v78
											v203 = v200
										}
									} else {
										v203 = int32(0)
									}
								}
							} else {
								if v81 == int32(534781920) {
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v170 == int32(250679025) {
										v200 = int32(1)
									} else {
										v200 = int32(0)
									}
									v203 = v200
								} else {
									if v81 == int32(536748030) {
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v178 == int32(251531006) {
											v200 = int32(1)
										} else {
											v200 = int32(0)
										}
										v203 = v200
									} else {
										v203 = int32(0)
									}
								}
							}
						}
					}
				}
				if v203 != 0 {
					v207 = v4
				} else {
					v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v204
					v207 = int32(0)
				}
				return v207
			}
		}
	}
}
