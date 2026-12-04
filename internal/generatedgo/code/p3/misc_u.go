package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ulonglong2decimal(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v3)
	if l0 != int64(0) {
		v13 = int32(1)
		if base.Ui64(int64(1000000000)) <= base.Ui64(l0) {
			v19 = v13
			v20 = l0
			for {
				v25 = base.I64_div_u_s(v20, int64(1000000000))
				v27 = v19 + int32(1)
				if base.Ui64(int64(999999999999999999)) < base.Ui64(v20) {
					v19 = v27
					v20 = v25
					continue
				} else {
					break
				}
				break
			}
			v33 = v27
			v34 = v25
		} else {
			v33 = v13
			v34 = l0
		}
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v38 < v33 {
			v41 = v38
			v42 = int32(2)
		} else {
			v41 = v33
			v42 = v3
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
		v45 = int32(9)
		v48 = v41*v45 - v45
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
		if v34 != int64(0) {
			v54 = v48
			v56 = v34
			for {
				v61 = v54 + int32(1)
				v65 = base.I64_div_u_s(v56, int64(10))
				if base.Ui64(int64(9)) < base.Ui64(v56) {
					v54 = v61
					v56 = v65
					continue
				} else {
					break
				}
				break
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v61
		} else {
		}
		if v41 == int32(0) {
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v80 = v77 + v41<<(uint(int32(2))%32)
			if v41&int32(1) == int32(0) {
				v95 = v80
				v96 = l0
				v97 = v41
			} else {
				v86 = v80 - int32(4)
				v88 = base.I64_div_u_s(l0, int64(1000000000))
				v91 = v88*int64(3294967296) + l0
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = uint32(v91)
				v95 = v86
				v96 = v88
				v97 = v41 - int32(1)
			}
			if v41 == int32(1) {
			} else {
				v104 = v95 - int32(8)
				v106 = v96
				v107 = v97
				for {
					v111 = base.I64_div_u_s(v106, int64(1000000000))
					v113 = base.I64_div_u_s(v106, int64(1000000000000000000))
					v114 = int64(3294967296)
					v116 = v111 + v113*v114
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = uint32(v116)
					v122 = v111*v114 + v106
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(4))), 0, 4))) = uint32(v122)
					v127 = v107 - int32(2)
					if v127 != 0 {
						v104 = v104 - int32(8)
						v106 = v113
						v107 = v127
						continue
					} else {
						break
					}
					break
				}
			}
		}
		return v42
	} else {
		v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v138 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v138
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v138)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
		return v138
	}
}
func F_uname(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8583831, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 1))) = uint8(v7)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8583827, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v10
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8592401, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 8))) = v13
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8592409, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(73))), 0, 2))) = uint16(v18)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8822703, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 4))) = v21
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8822707, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(134))), 0, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 195, 4))) = v21
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(199))), 0, 2))) = uint16(v26)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8817647, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(263))), 0, 4))) = v35
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8817644, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v38
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8878712, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(328))), 0, 4))) = v43
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8878709, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 325, 4))) = v46
	return int32(0)
}
func F_unlink_deleted_block_2(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 200, 8)))
	if v10 == v12 {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 200, 8))) = v14
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
		v151 = int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
		v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
		v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8))) = v160 - v151
		v164 = int32(0)
		v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
		v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
		if v165 != v166 {
			v171 = v164
		} else {
			v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v165 + v168
			v171 = v164
		}
		m.G0 = v8 + int32(80)
		return v171
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = int32(0)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
		v22 = F__ma_get_block_info(m, l0, v8+int32(8), v20, v21)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22&int32(4) == int32(0) {
				v171 = int32(1)
				m.G0 = v8 + int32(80)
				return v171
			} else {
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				v50 = base.I32_wrap_i64(v30)
				v53 = int32(4)
				v59 = int32(8)
				v66 = int32(0)
				__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v30) >> (uint(int64(56)) % 64))))
				__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(48))%64))))
				__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(40))%64))))
				__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))))
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v53, int32(base.Ui32(v50)>>(uint(int32(24))%32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v50)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v50)>>(uint(v59)%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v50)
				base.Simd_p_v128_store64_lane(m, v8, int32(12), v66, __sv1, __sv1__h)
				v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1320, 4)))
				v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8+v59|v53, v59, v73+int64(4), v53)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					if v79 != 0 {
						v171 = int32(1)
						m.G0 = v8 + int32(80)
						return v171
					} else {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
						if v81 == int64(-1) {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
							v151 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
							v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8))) = v160 - v151
							v164 = int32(0)
							v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
							if v165 != v166 {
								v171 = v164
							} else {
								v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v165 + v168
								v171 = v164
							}
							m.G0 = v8 + int32(80)
							return v171
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
							v87 = F__ma_get_block_info(m, l0, v8+int32(8), v86, v81)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								if v87&int32(4) == int32(0) {
									v171 = int32(1)
									m.G0 = v8 + int32(80)
									return v171
								} else {
									v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
									v113 = base.I32_wrap_i64(v93)
									v116 = int32(4)
									v122 = int32(8)
									v128 = int32(20)
									v129 = int32(0)
									__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v93) >> (uint(int64(56)) % 64))))
									__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(48))%64))))
									__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(40))%64))))
									__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(int64(32))%64))))
									__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, v116, int32(base.Ui32(v113)>>(uint(int32(24))%32)))
									__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v113)>>(uint(int32(16))%32)))
									__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v113)>>(uint(v122)%32)))
									__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v113)
									base.Simd_p_v128_store64_lane(m, v8, v128, v129, __sv9, __sv9__h)
									v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 1320, 4)))
									v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v8+v128, v122, v134+int64(12), v116)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return int32(0)
									} else {
										if v140 == int32(0) {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8)))
											v151 = int64(1)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 8))) = v150 - v151
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
											v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
											v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v155 - v156
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 192, 8))) = v160 - v151
											v164 = int32(0)
											v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
											v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
											if v165 != v166 {
												v171 = v164
											} else {
												v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v165 + v168
												v171 = v164
											}
										} else {
											v171 = int32(1)
										}
										m.G0 = v8 + int32(80)
										return v171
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
