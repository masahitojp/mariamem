package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Field_float11sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 float32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if base.F32_eq(v9, float32(0)) != 0 {
		v12 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v12)
		v14 = int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v14)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v12)
		return
	} else {
		v18 = base.I32_reinterpret_f32(v9)
		v20 = int32(base.Ui32(v18) >> (uint(int32(24)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v20)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v23)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v26)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v29)
		if v18 < int32(0) {
			v41 = int32(0)
			__sv5, __sv5__h = base.Simd_p_i8x16_splat(v20)
			__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), v23)
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), v26)
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), v29)
			__sv1, __sv1__h = base.Simd_p_v128_not(__sv2, __sv2__h)
			base.Simd_p_v128_store32_lane(m, l1, v41, v41, __sv1, __sv1__h)
			return
		} else {
			v44 = int32(8)
			v48 = v20<<(uint(v44)%32) | v23 - int32(32640)
			v55 = v48<<(uint(v44)%32) | int32(base.Ui32(v48&int32(65280))>>(uint(v44)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v55)
			return
		}
	}
}
func F__ZN11Field_float7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 float32
	_ = v4
	var v5 float32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = base.F32_nearest(v4)
	if base.F32_le(v5, float32(-9.223372e+18)) != 0 {
		return int64(-9223372036854775807 - 1)
	} else {
		if base.F32_ge(v5, float32(9.223372e+18)) != 0 {
			return int64(9223372036854775807)
		} else {
			return base.I64_trunc_sat_f32_s(v5)
		}
	}
}
func F__ZN11Field_time010store_TIMEEPK13st_mysql_time(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = v6 + v7*int32(100) + (v11+v12*int32(24))*int32(10000)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v20 != 0 {
		v21 = int32(0) - v18
	} else {
		v21 = v18
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))) = uint16(v21)
	v24 = int32(base.Ui32(v21) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))) = uint8(v24)
	return
}
func F__ZN11Field_time011sort_stringEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
	v7 = v5 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v7)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v10)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v13)
	return
}
func F__ZN11Field_time07val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(2))), 0, 1))))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 2))))
	v9 = int32(8)
	return base.I64_extend_i32_s((v5<<(uint(int32(24))%32) | v8<<(uint(v9)%32)) >> (uint(v9) % 32))
}
func F__ZN11Field_timef15val_time_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v43 int32
	_ = v43
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v105 int32
	_ = v105
	var v110 int64
	_ = v110
	var v120 int64
	_ = v120
	var v131 int64
	_ = v131
	var v149 int64
	_ = v149
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v182, v182__h uint64
	_, _ = v182, v182__h
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v195 int64
	_ = v195
	var v205 int64
	_ = v205
	var v213 int64
	_ = v213
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v9 = v6 + int32(12)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	if base.Ui32(v11) <= base.Ui32(int32(6)) {
		v18 = int32(1) << (uint(v11) % 32)
		if v18&int32(6) != 0 {
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
			v48 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))))
			v51 = base.B2i32(int32(0) <= v43<<(uint(int32(24))%32)) & base.B2i32(v48 != int64(0))
			if v51 != 0 {
				v52 = int64(-8388607)
			} else {
				v52 = int64(-8388608)
			}
			v53 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
			v54 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
			if v51 != 0 {
				v69 = v48 | int64(1152921504606846720)
			} else {
				v69 = v48
			}
			v149 = (v52+(v53|v54<<(uint(int64(8))%64)|base.I64_extend_i32_u(v43)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + v69*int64(10000)
		} else {
			if v18&int32(24) != 0 {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
				v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))))
				v79 = v75 | v76<<(uint(int32(8))%32)
				v80 = int32(0)
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
				v87 = base.B2i32(v79 != v80) & base.B2i32(v80 <= v82<<(uint(int32(24))%32))
				if v87 != 0 {
					v88 = int64(-8388607)
				} else {
					v88 = int64(-8388608)
				}
				v89 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
				v90 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
				if v87 != 0 {
					v105 = v79 | int32(1073676288)
				} else {
					v105 = v79
				}
				v149 = (v88+(v89|v90<<(uint(int64(8))%64)|base.I64_extend_i32_u(v82)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + base.I64_extend_i32_s(v105*int32(100))
			} else {
				if int32(1)<<(uint(v11)%32)&int32(96) != 0 {
					v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))))
					v120 = int64(8)
					v131 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 2))))
					v149 = v110<<(uint(int64(40))%64)&int64(280375465082880) | v110<<(uint(int64(24))%64)&int64(1095216660480) | (v110<<(uint(v120)%64)&int64(4278190080) | int64(base.Ui64(v110)>>(uint(v120)%64))&int64(16711680) | (v131<<(uint(v120)%64)&int64(65280) | int64(base.Ui64(v131<<(uint(int64(48))%64))>>(uint(int64(56))%64)))) - int64(140737488355328)
				} else {
					v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
					v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
					v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
					v149 = v28<<(uint(int64(32))%64) | v31<<(uint(int64(24))%64) | v35<<(uint(int64(40))%64) - int64(140737488355328)
				}
			}
		}
	} else {
		v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1, 1))))
		v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 1))))
		v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
		v149 = v28<<(uint(int64(32))%64) | v31<<(uint(int64(24))%64) | v35<<(uint(int64(40))%64) - int64(140737488355328)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(2)
	v154 = int64(63)
	v155 = int64(base.Ui64(v149) >> (uint(v154) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v155)
	v158 = v149 >> (uint(v154) % 64)
	v160 = v149 ^ v158 - v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = base.I32_wrap_i64(v160) & int32(16777215)
	v167 = base.I32_wrap_i64(int64(base.Ui64(v160) >> (uint(int64(24)) % 64)))
	v168 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v167 & v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(base.Ui32(v167)>>(uint(int32(6))%32)) & v168
	v182, v182__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(3), int32(base.Ui32(v167)>>(uint(int32(12))%32))&int32(1023))
	base.Simd_p_v128_store(m, v9, int32(0), v182, v182__h)
	v186 = v6 + int32(12)
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 24, 4))))
	v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 20, 4))))
	v191 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 16, 4))))
	v192 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4))))
	v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))))
	v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4))))
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))))
	v205 = int64(60)
	v213 = v189 + (v190+(v191+(v192+(v193+(v194+v195*int64(13))<<(uint(int64(5))%64))*int64(24))*v205)*v205)*int64(1000000)
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 28, 1))))
	if v215 != 0 {
		v216 = int64(0) - v213
	} else {
		v216 = v213
	}
	m.G0 = v6 + int32(48)
	return v216
}
func F__ZN11Field_timef8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v95 int64
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v131 int32
	_ = v131
	var v136 int64
	_ = v136
	var v146 int64
	_ = v146
	var v157 int64
	_ = v157
	var v175 int64
	_ = v175
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v208, v208__h uint64
	_, _ = v208, v208__h
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = l2 & int32(8388612)
	if v11 == int32(8388608) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v14 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
			v20 = v15
		} else {
			v16 = m.G1
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
			v20 = v19
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2516, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1056, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16248, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 688, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v24
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v20, int32(1), int32(1264), v23, v8)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return base.B2i32(v11 == int32(8388608))
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
		if base.Ui32(v37) <= base.Ui32(int32(6)) {
			v44 = int32(1) << (uint(v37) % 32)
			if v44&int32(6) != 0 {
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
				v74 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
				v77 = base.B2i32(int32(0) <= v69<<(uint(int32(24))%32)) & base.B2i32(v74 != int64(0))
				if v77 != 0 {
					v78 = int64(-8388607)
				} else {
					v78 = int64(-8388608)
				}
				v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
				v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
				if v77 != 0 {
					v95 = v74 | int64(1152921504606846720)
				} else {
					v95 = v74
				}
				v175 = (v78+(v79|v80<<(uint(int64(8))%64)|base.I64_extend_i32_u(v69)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + v95*int64(10000)
			} else {
				if v44&int32(24) != 0 {
					v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))))
					v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
					v105 = v101 | v102<<(uint(int32(8))%32)
					v106 = int32(0)
					v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
					v113 = base.B2i32(v105 != v106) & base.B2i32(v106 <= v108<<(uint(int32(24))%32))
					if v113 != 0 {
						v114 = int64(-8388607)
					} else {
						v114 = int64(-8388608)
					}
					v115 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
					v116 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
					if v113 != 0 {
						v131 = v105 | int32(1073676288)
					} else {
						v131 = v105
					}
					v175 = (v114+(v115|v116<<(uint(int64(8))%64)|base.I64_extend_i32_u(v108)&int64(255)<<(uint(int64(16))%64)))<<(uint(int64(24))%64) + base.I64_extend_i32_s(v131*int32(100))
				} else {
					if int32(1)<<(uint(v37)%32)&int32(96) != 0 {
						v136 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))))
						v146 = int64(8)
						v157 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 2))))
						v175 = v136<<(uint(int64(40))%64)&int64(280375465082880) | v136<<(uint(int64(24))%64)&int64(1095216660480) | (v136<<(uint(v146)%64)&int64(4278190080) | int64(base.Ui64(v136)>>(uint(v146)%64))&int64(16711680) | (v157<<(uint(v146)%64)&int64(65280) | int64(base.Ui64(v157<<(uint(int64(48))%64))>>(uint(int64(56))%64)))) - int64(140737488355328)
					} else {
						v54 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
						v57 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
						v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						v175 = v54<<(uint(int64(32))%64) | v57<<(uint(int64(24))%64) | v61<<(uint(int64(40))%64) - int64(140737488355328)
					}
				}
			}
		} else {
			v54 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
			v57 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
			v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
			v175 = v54<<(uint(int64(32))%64) | v57<<(uint(int64(24))%64) | v61<<(uint(int64(40))%64) - int64(140737488355328)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(2)
		v180 = int64(63)
		v181 = int64(base.Ui64(v175) >> (uint(v180) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v181)
		v184 = v175 >> (uint(v180) % 64)
		v186 = v175 ^ v184 - v184
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = base.I32_wrap_i64(v186) & int32(16777215)
		v193 = base.I32_wrap_i64(int64(base.Ui64(v186) >> (uint(int64(24)) % 64)))
		v194 = int32(63)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v193 & v194
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32(v193)>>(uint(int32(6))%32)) & v194
		v208, v208__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(3), int32(base.Ui32(v193)>>(uint(int32(12))%32))&int32(1023))
		base.Simd_p_v128_store(m, l1, int32(0), v208, v208__h)
		m.G0 = v8 + int32(16)
		return base.B2i32(v11 == int32(8388608))
	}
}
