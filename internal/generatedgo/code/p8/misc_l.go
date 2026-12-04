package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, int32(18485088))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		v14 = l3 * v10
		v17 = F_alloc_root(m, l1, v14+int32(1))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
			if v17 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), l2, l3, v17, v14)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
					v28 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v17)), 0, 1))) = uint8(v28)
					return
				}
			} else {
				return
			}
		}
	}
}
func F_load_3(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int64
	_ = v3
	v2 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v3 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	return v2 | v3<<(uint(int64(16))%64)
}
func F_logAPIs(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18890896, 0, 1))))
	if v3 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18890897, 0, 1))))
		v18 = v5
		return v18 & int32(1)
	} else {
		v7 = F_getenv(m, int32(8735793))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			v12 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18890896, 0, 1))) = uint8(v12)
			v16 = base.B2i32(v7 != int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18890897, 0, 1))) = uint8(v16)
			v18 = v16
			return v18 & int32(1)
		}
	}
}
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	v8 = m.G0
	v10 = v8 - int32(80)
	if int64(0) <= l0 {
		if l0 != int64(0) {
			v27 = l0
			v28 = l1
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
			v32 = v10 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
				v35 = v27
				v38 = v32
				for {
					v43 = v38 - int32(1)
					v45 = base.I64_div_u_s(v35, int64(10))
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
					if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
						v35 = v45
						v38 = v43
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v35) < base.Ui64(int64(10)) {
					v87 = v43
				} else {
					v56 = v45
					v59 = v43
					v66 = base.I32_wrap_i64(v56)
					v67 = v59
					for {
						v72 = v67 - int32(1)
						v74 = base.I32_div_u_s(v66, int32(10))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
						if base.Ui32(int32(9)) < base.Ui32(v66) {
							v66 = v74
							v67 = v72
							continue
						} else {
							break
						}
						break
					}
					v87 = v72
				}
			} else {
				v56 = v27
				v59 = v32
				v66 = base.I32_wrap_i64(v56)
				v67 = v59
				for {
					v72 = v67 - int32(1)
					v74 = base.I32_div_u_s(v66, int32(10))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
					if base.Ui32(int32(9)) < base.Ui32(v66) {
						v66 = v74
						v67 = v72
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
			}
			v95 = v28 - int32(1)
			v96 = v87
			for {
				v100 = int32(1)
				v101 = v95 + v100
				v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
				if v102 != 0 {
					v95 = v101
					v96 = v96 + v100
					continue
				} else {
					break
				}
				break
			}
			v108 = v101
		} else {
			v23 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v23)
			v108 = l1 + int32(1)
		}
	} else {
		if int32(0) <= l2 {
			if l0 != int64(0) {
				v27 = l0
				v28 = l1
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
				v32 = v10 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
					v35 = v27
					v38 = v32
					for {
						v43 = v38 - int32(1)
						v45 = base.I64_div_u_s(v35, int64(10))
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
						if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
							v35 = v45
							v38 = v43
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v35) < base.Ui64(int64(10)) {
						v87 = v43
					} else {
						v56 = v45
						v59 = v43
						v66 = base.I32_wrap_i64(v56)
						v67 = v59
						for {
							v72 = v67 - int32(1)
							v74 = base.I32_div_u_s(v66, int32(10))
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
							if base.Ui32(int32(9)) < base.Ui32(v66) {
								v66 = v74
								v67 = v72
								continue
							} else {
								break
							}
							break
						}
						v87 = v72
					}
				} else {
					v56 = v27
					v59 = v32
					v66 = base.I32_wrap_i64(v56)
					v67 = v59
					for {
						v72 = v67 - int32(1)
						v74 = base.I32_div_u_s(v66, int32(10))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
						if base.Ui32(int32(9)) < base.Ui32(v66) {
							v66 = v74
							v67 = v72
							continue
						} else {
							break
						}
						break
					}
					v87 = v72
				}
				v95 = v28 - int32(1)
				v96 = v87
				for {
					v100 = int32(1)
					v101 = v95 + v100
					v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
					if v102 != 0 {
						v95 = v101
						v96 = v96 + v100
						continue
					} else {
						break
					}
					break
				}
				v108 = v101
			} else {
				v23 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v23)
				v108 = l1 + int32(1)
			}
		} else {
			v15 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v15)
			v27 = int64(0) - l0
			v28 = l1 + int32(1)
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
			v32 = v10 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
				v35 = v27
				v38 = v32
				for {
					v43 = v38 - int32(1)
					v45 = base.I64_div_u_s(v35, int64(10))
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
					if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
						v35 = v45
						v38 = v43
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v35) < base.Ui64(int64(10)) {
					v87 = v43
				} else {
					v56 = v45
					v59 = v43
					v66 = base.I32_wrap_i64(v56)
					v67 = v59
					for {
						v72 = v67 - int32(1)
						v74 = base.I32_div_u_s(v66, int32(10))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
						if base.Ui32(int32(9)) < base.Ui32(v66) {
							v66 = v74
							v67 = v72
							continue
						} else {
							break
						}
						break
					}
					v87 = v72
				}
			} else {
				v56 = v27
				v59 = v32
				v66 = base.I32_wrap_i64(v56)
				v67 = v59
				for {
					v72 = v67 - int32(1)
					v74 = base.I32_div_u_s(v66, int32(10))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
					if base.Ui32(int32(9)) < base.Ui32(v66) {
						v66 = v74
						v67 = v72
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
			}
			v95 = v28 - int32(1)
			v96 = v87
			for {
				v100 = int32(1)
				v101 = v95 + v100
				v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
				if v102 != 0 {
					v95 = v101
					v96 = v96 + v100
					continue
				} else {
					break
				}
				break
			}
			v108 = v101
		}
	}
	return v108
}
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int64
	_ = v12
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v137 int32
	_ = v137
	var v141 int64
	_ = v141
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int64
	_ = v164
	var v167 int64
	_ = v167
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v200 int64
	_ = v200
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v222 int64
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int64
	_ = v231
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int64
	_ = v255
	var v262 int32
	_ = v262
	var v266 int64
	_ = v266
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v291 int64
	_ = v291
	var v294 int64
	_ = v294
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v309 int64
	_ = v309
	var v311 int32
	_ = v311
	var v316 int64
	_ = v316
	var v318 int64
	_ = v318
	var v319 int64
	_ = v319
	var v321 int64
	_ = v321
	var v327 int64
	_ = v327
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	v3 = int32(0)
	v12 = int64(base.Ui64(l0) >> (uint(int64(63)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v12)
	if l0 < int64(0) {
		if l0 == int64(-9223372036854775807-1) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v19 <= int32(2) {
				v23 = v19
				v24 = int32(2)
			} else {
				v23 = int32(3)
				v24 = v3
			}
			v25 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23*int32(9) - int32(8)
			if v23 == v25 {
				v340 = v24
				return v340
			} else {
				v35 = v23 << (uint(int32(2)) % 32)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				if v23 == int32(1) {
					v355 = v36 + v35
					v358 = int64(-9223372036854775807 - 1)
					v366 = base.I64_div_u_s(v358, int64(1000000000))
					v369 = v366*int64(3294967296) + v358
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355-int32(4))), 0, 4))) = uint32(v369)
					return v24
				} else {
					v51 = v36 + v35 - int32(8)
					v54 = int64(-9223372036854775807 - 1)
					v55 = v23 & int32(-2)
					for {
						v60 = base.I64_div_u_s(v54, int64(1000000000000000000))
						v61 = int64(3294967296)
						v64 = base.I64_div_u_s(v54, int64(1000000000))
						v65 = v60*v61 + v64
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = uint32(v65)
						v71 = v54 + v64*v61
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(4))), 0, 4))) = uint32(v71)
						v74 = v51 - int32(8)
						v76 = v55 - int32(2)
						if v76 != 0 {
							v51 = v74
							v54 = v60
							v55 = v76
							continue
						} else {
							break
						}
						break
					}
					if v23&int32(1) == int32(0) {
						v340 = v24
						return v340
					} else {
						v355 = v74 + int32(8)
						v358 = v60
						v366 = base.I64_div_u_s(v358, int64(1000000000))
						v369 = v366*int64(3294967296) + v358
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355-int32(4))), 0, 4))) = uint32(v369)
						return v24
					}
				}
			}
		} else {
			v81 = int32(1)
			v83 = int64(0) - l0
			if base.Ui64(int64(1000000000)) <= base.Ui64(v83) {
				v89 = v81
				v90 = v83
				for {
					v97 = base.I64_div_u_s(v90, int64(1000000000))
					v99 = v89 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v90) {
						v89 = v99
						v90 = v97
						continue
					} else {
						break
					}
					break
				}
				v105 = v99
				v106 = v97
			} else {
				v105 = v81
				v106 = v83
			}
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v112 < v105 {
				v115 = v112
				v116 = int32(2)
			} else {
				v115 = v105
				v116 = v3
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v119 = int32(9)
			v122 = v115*v119 - v119
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v122
			if v106 != int64(0) {
				v128 = v122
				v130 = v106
				for {
					v137 = v128 + int32(1)
					v141 = base.I64_div_u_s(v130, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v130) {
						v128 = v137
						v130 = v141
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v137
			} else {
			}
			if v115 == int32(0) {
				v340 = v116
			} else {
				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v158 = v155 + v115<<(uint(int32(2))%32)
				if v115&int32(1) != 0 {
					v162 = v158 - int32(4)
					v164 = base.I64_div_u_s(v83, int64(1000000000))
					v167 = v164*int64(3294967296) - l0
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = uint32(v167)
					v171 = v162
					v172 = v164
					v173 = v115 - int32(1)
				} else {
					v171 = v158
					v172 = v83
					v173 = v115
				}
				if v115 == int32(1) {
					v340 = v116
				} else {
					v180 = v171 - int32(8)
					v183 = v172
					v184 = v173
					for {
						v189 = base.I64_div_u_s(v183, int64(1000000000))
						v191 = base.I64_div_u_s(v183, int64(1000000000000000000))
						v192 = int64(3294967296)
						v194 = v189 + v191*v192
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = uint32(v194)
						v200 = v189*v192 + v183
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180+int32(4))), 0, 4))) = uint32(v200)
						v205 = v184 - int32(2)
						if v205 != 0 {
							v180 = v180 - int32(8)
							v183 = v191
							v184 = v205
							continue
						} else {
							break
						}
						break
					}
					v340 = v116
				}
			}
			return v340
		}
	} else {
		if l0 == int64(0) {
			v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v345 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = v345
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v345)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
			return v345
		} else {
			v208 = int32(1)
			if base.Ui64(int64(1000000000)) <= base.Ui64(l0) {
				v214 = v208
				v215 = l0
				for {
					v222 = base.I64_div_u_s(v215, int64(1000000000))
					v224 = v214 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v215) {
						v214 = v224
						v215 = v222
						continue
					} else {
						break
					}
					break
				}
				v230 = v224
				v231 = v222
			} else {
				v230 = v208
				v231 = l0
			}
			v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v237 < v230 {
				v240 = v237
				v241 = int32(2)
			} else {
				v240 = v230
				v241 = v3
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v244 = int32(9)
			v247 = v240*v244 - v244
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v247
			if v231 != int64(0) {
				v253 = v247
				v255 = v231
				for {
					v262 = v253 + int32(1)
					v266 = base.I64_div_u_s(v255, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v255) {
						v253 = v262
						v255 = v266
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v262
			} else {
			}
			if v240 == int32(0) {
				v340 = v241
			} else {
				v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v283 = v280 + v240<<(uint(int32(2))%32)
				if v240&int32(1) == int32(0) {
					v298 = v283
					v299 = l0
					v300 = v240
				} else {
					v289 = v283 - int32(4)
					v291 = base.I64_div_u_s(l0, int64(1000000000))
					v294 = v291*int64(3294967296) + l0
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = uint32(v294)
					v298 = v289
					v299 = v291
					v300 = v240 - int32(1)
				}
				if v240 == int32(1) {
					v340 = v241
				} else {
					v307 = v298 - int32(8)
					v309 = v299
					v311 = v300
					for {
						v316 = base.I64_div_u_s(v309, int64(1000000000))
						v318 = base.I64_div_u_s(v309, int64(1000000000000000000))
						v319 = int64(3294967296)
						v321 = v316 + v318*v319
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = uint32(v321)
						v327 = v316*v319 + v309
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(4))), 0, 4))) = uint32(v327)
						v332 = v311 - int32(2)
						if v332 != 0 {
							v307 = v307 - int32(8)
							v309 = v318
							v311 = v332
							continue
						} else {
							break
						}
						break
					}
					v340 = v241
				}
			}
			return v340
		}
	}
}
