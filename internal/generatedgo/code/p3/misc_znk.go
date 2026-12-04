package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Gcalc_heap4Info6get_xyEPdS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 float64
	_ = v15
	var v16 int32
	_ = v16
	var v17 float64
	_ = v17
	var v18 int32
	_ = v18
	var v19 float64
	_ = v19
	var v21 int32
	_ = v21
	var v22 float64
	_ = v22
	var v23 float64
	_ = v23
	var v24 float64
	_ = v24
	var v26 float64
	_ = v26
	var v28 float64
	_ = v28
	var v29 float64
	_ = v29
	var v32 int32
	_ = v32
	var v33 float64
	_ = v33
	var v34 float64
	_ = v34
	var v36 float64
	_ = v36
	var v37 float64
	_ = v37
	var v40 float64
	_ = v40
	var v48 float64
	_ = v48
	var v53 int32
	_ = v53
	var v54 float64
	_ = v54
	var v57 float64
	_ = v57
	var v59 float64
	_ = v59
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(1) {
		v15 = float64(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v17 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v22 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8)))
		v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
		v24 = base.F64_sub(v22, v23)
		v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8)))
		v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8)))
		v29 = base.F64_sub(v28, v17)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 8)))
		v34 = base.F64_sub(v33, v19)
		v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 8)))
		v37 = base.F64_sub(v36, v26)
		v40 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v17, v19), v24), base.F64_mul(base.F64_sub(v23, v26), v29)), base.F64_sub(base.F64_mul(v34, v24), base.F64_mul(v37, v29)))
		if base.F64_lt(v40, v15) != 0 {
			v48 = v15
		} else {
			if base.F64_gt(v40, float64(1)) == int32(0) {
				v48 = v40
			} else {
				v48 = float64(1)
			}
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.F64_add(base.F64_mul(v34, v48), v19)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = base.F64_add(base.F64_mul(v37, v48), v54)
		return
	} else {
		v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v57
		v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v59
		return
	}
}
func F__ZNK10MDL_ticket19get_deadlock_weightEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if int32(4) < v5 {
		v8 = int32(100)
	} else {
		v8 = int32(1)
	}
	if v5 != int32(5) {
		v13 = int32(100)
	} else {
		v13 = int32(0)
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
	if v15 != 0 {
		v16 = v8
	} else {
		v16 = v13
	}
	return v16
}
func F__ZNK10Sys_var_tz17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v4 | int32(2)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v8+int32(1800))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		return v19
	}
}
func F__ZNK10dict_sys_t23acquire_temporary_tableEy(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741944, 0, 4)))
	v14 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(l0)>>(uint(int64(32))%64)))+base.I32_wrap_i64(l0)*int32(31), v13)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v14<<(uint(int32(2))%32))), 0, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v18
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if l0 == v21 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v25 = base.AtomicRmwAdd32(m, v20, int32(352), int32(1))
	return v20
L7:
	;
	goto L8
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v27 != 0 {
		v20 = v27
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	v4 = int32(0)
	if l1 == l2 {
		v77 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4)))
	m.T0[v85].(func(*base.Module, int32, int32, int32))(m, v82, v36, int32(4096))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L4
	} else {
		goto L23
	}
L2:
	;
	return v77
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
	v17 = F__ZN7handler10ha_rnd_posEPhS0_(m, v10, v11, v12+v13*base.I32_wrap_i64(l1))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	m.T0[v25].(func(*base.Module, int32, int32, int32))(m, v22, v17, int32(4096))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	v36 = F__ZN7handler10ha_rnd_posEPhS0_(m, v31, v32, v12+v13*base.I32_wrap_i64(l2))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v36 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v38 == int32(0) {
		v77 = v4
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v46 = v4
	v47 = int32(0)
	goto L13
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v46)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 152, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 640, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 276, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v52, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L4
	} else {
		goto L15
	}
L14:
	;
	v77 = int32(0)
	goto L2
L15:
	;
	if v58 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v58 <= int32(0) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v69 = v47 + int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v69) < base.Ui32(v70) {
		v46 = v46 + int32(4)
		v47 = v69
		goto L13
	} else {
		goto L22
	}
L19:
	;
	v64 = int32(-1)
	goto L21
L20:
	;
	v64 = int32(1)
	goto L21
L21:
	;
	return v64
L22:
	;
	goto L14
L23:
	;
	return int32(0)
}
func F__ZNK12Sys_var_path16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	v4 = int32(27403704)
	v5 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403704, 128, 4)))
	if v14 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v143 = F_alloc_root(m, v140, v139+int32(1))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v139 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = v5
	v25 = v5
	goto L5
L5:
	;
	v31 = v4 + v25<<(uint(int32(3))%32)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v125 = int32(1)
	if base.Ui32(v121) <= base.Ui32(v125) {
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v121 = v112 + v23 + int32(3)
	v123 = v25 + int32(1)
	if v123 != v14 {
		v23 = v121
		v25 = v123
		goto L5
	} else {
		goto L22
	}
L8:
	;
	v34 = v31
	goto L10
L9:
	;
	v34 = int32(17040960)
	goto L10
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 == int32(0) {
		v112 = int32(0)
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v35) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v46 = v35 & int32(-4)
	v48 = v38
	v50 = v46
	v51, v51__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v35)
	goto L15
L13:
	;
	v82 = v35
	v85 = int32(0)
	goto L14
L14:
	;
	v92 = v85 + v38
	v93 = v35 - v85
	v94 = v82
	goto L19
L15:
	;
	v65, v65__h = base.Simd_p_fx291(m, v48, v51, v51__h, 0x6060606060606060, 0x6060606060606060, 0x100000001, 0x100000001)
	v66 = int32(4)
	v69 = v50 - v66
	if v69 != 0 {
		v48 = v48 + v66
		v50 = v69
		v51, v51__h = v65, v65__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v72, v72__h = base.Simd_p_fx96(m, v65, v65__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v72, v72__h)
	v77 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v35 == v46 {
		v112 = v77
		goto L7
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v82 = v77
	v85 = v46
	goto L14
L19:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v104 = v94 + base.B2i32(v101 == int32(96))
	v105 = int32(1)
	v108 = v93 - v105
	if v108 != 0 {
		v92 = v92 + v105
		v93 = v108
		v94 = v104
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v112 = v104
	goto L7
L21:
	;
	goto L20
L22:
	;
	goto L6
L23:
	;
	v128 = v125
	goto L25
L24:
	;
	v128 = v121
	goto L25
L25:
	;
	v139 = v128
	goto L1
L26:
	;
	return int32(0)
L27:
	;
	v147 = int32(0)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403704, 128, 4)))
	if v156 == v147 {
		v307 = v143
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v324 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317-v143+v143)), 0, 1))) = uint8(v324)
	return v143
L29:
	;
	v317 = v307 - base.B2i32(base.Ui32(v143) < base.Ui32(v307))
	if base.Ui32(v317) < base.Ui32(v143+v139) {
		goto L63
	} else {
		goto L64
	}
L30:
	;
	v164 = v143
	v167 = v147
	goto L31
L31:
	;
	v175 = v4 + v167<<(uint(int32(3))%32)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
	if v177 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v307 = v299
	goto L29
L33:
	;
	v178 = v175
	goto L35
L34:
	;
	v178 = int32(17040960)
	goto L35
L35:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if base.Ui32(v139) < base.Ui32(v179+(v164+(int32(3)-v143))) {
		v307 = v164
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	if v183 == int32(8799276) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v301 = v167 + int32(1)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403704, 128, 4)))
	if base.Ui32(v301) < base.Ui32(v302) {
		v164 = v299
		v167 = v301
		goto L31
	} else {
		goto L62
	}
L38:
	;
	if v179 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v193 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v193)
	v196 = v164 + int32(1)
	if v179 == int32(0) {
		v274 = v196
		goto L44
	} else {
		goto L45
	}
L41:
	;
	base.MemoryCopy(m, v164, int32(8799276), v179)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v188 = v164 + v179
	v189 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))) = uint8(v189)
	v299 = v188 + int32(1)
	goto L37
L44:
	;
	v283 = int32(11360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))) = uint16(v283)
	v299 = v274 + int32(2)
	goto L37
L45:
	;
	v199 = int32(0)
	if v179 != int32(1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v209 = v196
	v210 = v199
	goto L49
L47:
	;
	v251 = v196
	v252 = v199
	goto L48
L48:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v183)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v261)
	if v261 != int32(96) {
		goto L59
	} else {
		goto L60
	}
L49:
	;
	v218 = v210 + v183
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v219)
	if v219 != int32(96) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v179&int32(1) == int32(0) {
		v274 = v242
		goto L44
	} else {
		goto L58
	}
L51:
	;
	v229 = v209 + int32(1)
	goto L53
L52:
	;
	v225 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 1, 1))) = uint8(v225)
	v229 = v209 + int32(2)
	goto L53
L53:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(1))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v232)
	if v232 != int32(96) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v242 = v229 + int32(1)
	goto L56
L55:
	;
	v238 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1, 1))) = uint8(v238)
	v242 = v229 + int32(2)
	goto L56
L56:
	;
	v244 = v210 + int32(2)
	if v179&int32(-2) != v244 {
		v209 = v242
		v210 = v244
		goto L49
	} else {
		goto L57
	}
L57:
	;
	goto L50
L58:
	;
	v251 = v242
	v252 = v244
	goto L48
L59:
	;
	v274 = v251 + int32(1)
	goto L44
L60:
	;
	goto L61
L61:
	;
	v267 = int32(96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 1, 1))) = uint8(v267)
	v274 = v251 + int32(2)
	goto L44
L62:
	;
	goto L32
L63:
	;
	v320 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))) = uint8(v320)
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L28
}
func F__ZNK12dict_table_t9get_indexERK10dict_col_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 != l1 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 60, 4)))
	if v26 != 0 {
		v5 = v26
		goto L4
	} else {
		goto L14
	}
L7:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 37, 1))))
	if v11&int32(8) != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 25, 1))))
	if v14&int32(4) != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	if v17 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return v5
L11:
	;
	goto L12
L12:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 49, 1))))
	if v21&int32(8) != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	return v5
L14:
	;
	goto L5
}
func F__ZNK13Opt_hints_key12ignore_printE14opt_hints_enum(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	if base.Ui32(l1-int32(16)) < base.Ui32(int32(5)) {
		v12 = int32(1)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1*int32(12))), 27752362, 1))))
		v12 = v11
	}
	return v12
}
func F__ZNK13sp_instr_stmt9get_queryEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
	m.T0[v11].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v16 = F__ZN6String6appendEPKcm(m, l1, v14, v15)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			m.G0 = v6 + int32(16)
			return
		}
	}
}
func F__ZNK14store_key_item4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8699260)
}
func F__ZNK15Opt_hints_table12charset_infoEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	return v3
}
func F__ZNK15Opt_hints_table24get_unfixed_warning_codeEv(m *base.Module, l0 int32) int32 {
	return int32(4221)
}
func F__ZNK17Json_table_column11On_response5printEPKcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(560)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(2199023256064)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v4)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(32)
	goto L3
L1:
	;
	m.G0 = v11 + int32(560)
	return v153
L2:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v139 != int32(1) {
		goto L45
	} else {
		goto L46
	}
L3:
	;
	switch v21 {
	case 0:
		v153 = v4
		goto L1
	case 1:
		goto L9
	case 2:
		v40 = v4
		v41 = int32(8761110)
		v42 = int32(4)
		goto L6
	case 3:
		goto L8
	default:
		goto L7
	}
L4:
	;
	v138 = v110
	goto L2
L5:
	;
	v116 = int32(m.ExcTag)
	v117 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v120 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L6:
	;
	v43 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 559, 1))) = uint8(v43)
	v45 = int32(1)
	v49 = F__ZN6String6appendEPKcm(m, l2, v11+int32(559), v45)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L11
	}
L7:
	;
	v40 = v4
	v41 = int32(8953159)
	v42 = int32(0)
	goto L6
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, v29, v11+int32(8))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v40 = v4
	v41 = int32(8742351)
	v42 = int32(5)
	goto L6
L10:
	;
	v40 = v34
	v41 = int32(8728568)
	v42 = int32(7)
	goto L6
L11:
	;
	if v49 != 0 {
		v138 = v45
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v51 = F__ZN6String6appendEPKcm(m, l2, v41, v42)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v51 != 0 {
		v138 = v45
		goto L2
	} else {
		goto L14
	}
L14:
	;
	if v40 == int32(0) {
		v104 = v45
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v107 = F__ZN6String6appendEPKcm(m, l2, int32(8927440), int32(4))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L33
	}
L16:
	;
	v55 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 559, 1))) = uint8(v55)
	v60 = F__ZN6String6appendEPKcm(m, l2, v11+int32(559), int32(1))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v60 != 0 {
		v138 = v45
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 92, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 52, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v69 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v73 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 559, 1))) = uint8(v73)
	v75 = int32(1)
	v79 = F__ZN6String6appendEPKcm(m, l2, v11+int32(559), v75)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v84 = F__ZN6String23append_for_single_quoteEPKcm(m, l2, v82, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L26
	}
L24:
	;
	if v79 != 0 {
		v138 = v75
		goto L2
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v86 = int32(1)
	if v84 != 0 {
		v138 = v86
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 92, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 52, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, v90)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	if v94 != 0 {
		v104 = v86
		goto L15
	} else {
		goto L30
	}
L30:
	;
	v96 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 559, 1))) = uint8(v96)
	v101 = F__ZN6String6appendEPKcm(m, l2, v11+int32(559), int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	if v101 != 0 {
		v138 = v86
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v104 = v86
	goto L15
L33:
	;
	if v107 != 0 {
		v138 = v104
		goto L2
	} else {
		goto L34
	}
L34:
	;
	v109 = F_strlen(m, l1)
	mBase = m.M
	v110 = F__ZN6String6appendEPKcm(m, l2, l1, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	goto L4
L36:
	;
	v123 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v123)
	goto L39
L37:
	;
	goto L38
L38:
	;
	{
		m.ExcTag = uint32(v116)
		m.ExcVals[0] = uint64(v117)
		m.ExcPending = 1
	}
	goto L43
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v125)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	return int32(0)
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v153 = v138
	goto L1
L46:
	;
	goto L47
L47:
	;
	v142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v142)
	goto L48
L48:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v153 = v138
	goto L1
L50:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L43
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK17TRP_GROUP_MIN_MAX16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 float64
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v15 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3224, 4)))
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v43 = l0 + int32(3220)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v21 = F__ZN11Json_writer10add_memberEPKc(m, v15, int32(8631794))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v23, int32(8537959))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v28 = l0 + int32(3220)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v29 == int32(0) {
		v43 = v28
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v34 = F__ZN11Json_writer10add_memberEPKc(m, v29, int32(8421124))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v36, v37, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v43 = v28
	goto L1
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10300, 4)))
	if v92 != 0 {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v66 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L13:
	;
	if v44 == int32(0) {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v44 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v50 = F__ZN11Json_writer10add_memberEPKc(m, v44, int32(8595574))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v52, v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L12
L19:
	;
	v60 = F__ZN11Json_writer10add_memberEPKc(m, v44, int32(8595574))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer8add_nullEv(m, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3236, 1))))
	v71 = F__ZN18Json_writer_object3addEPKcb(m, l2, int32(8621965), v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3237, 1))))
	v75 = F__ZN18Json_writer_object3addEPKcb(m, v71, int32(8621932), v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3238, 1))))
	v79 = F__ZN18Json_writer_object3addEPKcb(m, v75, int32(8621946), v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v83 = F__ZN18Json_writer_object3addEPKcy(m, v79, int32(8458825), v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v87 = F__ZN18Json_writer_object3addEPKcd(m, v83, int32(8436255), v86)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L11
L28:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v120 != 0 {
		goto L37
	} else {
		goto L38
	}
L29:
	;
	v103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16764744)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v107
	if v107 == v103 {
		v119 = v103
		goto L28
	} else {
		goto L34
	}
L30:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 36, 4)))
	if v93 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v96 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v96)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16764744)
	v119 = v96
	goto L28
L33:
	;
	goto L32
L34:
	;
	v114 = F__ZN11Json_writer10add_memberEPKc(m, v107, int32(8465899))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L5
	} else {
		goto L35
	}
L35:
	;
	F__ZN11Json_writer11start_arrayEv(m, v107)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L36
	}
L36:
	;
	v119 = v107
	goto L28
L37:
	;
	v124 = v91
	v125 = int32(0)
	v127 = v120
	goto L40
L38:
	;
	goto L39
L39:
	;
	if v119 != 0 {
		goto L51
	} else {
		goto L52
	}
L40:
	;
	if v119 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	goto L45
L43:
	;
	v144 = v127
	goto L44
L44:
	;
	v148 = v125 + int32(1)
	if base.Ui32(v148) < base.Ui32(v144) {
		v124 = v124 + int32(28)
		v125 = v148
		v127 = v144
		goto L40
	} else {
		goto L50
	}
L45:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 24, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 28, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v119, v132, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v144 = v143
	goto L44
L47:
	;
	v136 = int32(m.ExcTag)
	v137 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v140 = F__ZN17Json_writer_arrayD2Ev(m, v12)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L5
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	{
		m.ExcTag = uint32(v136)
		m.ExcVals[0] = uint64(v137)
		m.ExcPending = 1
	}
	goto L5
L50:
	;
	goto L41
L51:
	;
	goto L54
L52:
	;
	goto L53
L53:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10300, 4)))
	if v167 != 0 {
		goto L61
	} else {
		goto L62
	}
L54:
	;
	F__ZN11Json_writer9end_arrayEv(m, v119)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L5
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3232, 4)))
	if v195 != 0 {
		goto L68
	} else {
		goto L69
	}
L60:
	;
	v178 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v178)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16764744)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v182
	if v182 == v178 {
		v194 = v178
		goto L59
	} else {
		goto L65
	}
L61:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 36, 4)))
	if v168 == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v171)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16764744)
	v194 = v171
	goto L59
L64:
	;
	goto L63
L65:
	;
	v189 = F__ZN11Json_writer10add_memberEPKc(m, v182, int32(8495429))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	F__ZN11Json_writer11start_arrayEv(m, v182)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	v194 = v182
	goto L59
L68:
	;
	goto L71
L69:
	;
	goto L70
L70:
	;
	if v194 != 0 {
		goto L76
	} else {
		goto L77
	}
L71:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m, v12, l1, v196, v195, v91)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L70
L73:
	;
	v199 = int32(m.ExcTag)
	v200 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v203 = F__ZN17Json_writer_arrayD2Ev(m, v12)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L5
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	{
		m.ExcTag = uint32(v199)
		m.ExcVals[0] = uint64(v200)
		m.ExcPending = 1
	}
	goto L5
L76:
	;
	goto L79
L77:
	;
	goto L78
L78:
	;
	m.G0 = v12 + int32(16)
	return
L79:
	;
	F__ZN11Json_writer9end_arrayEv(m, v194)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	goto L78
L81:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L5
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK18Sys_var_proxy_user17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 396, 1))))
	if v8 != 0 {
		v9 = v4 + int32(396)
	} else {
		v9 = int32(0)
	}
	return v9
}
func F__ZNK19Gcalc_scan_iterator5point9cmp_dx_dyEPKS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v188 int64
	_ = v188
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v205 int64
	_ = v205
	var v207 int64
	_ = v207
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v253 int64
	_ = v253
	var v255 int64
	_ = v255
	var v256 int64
	_ = v256
	var v257 int64
	_ = v257
	var v260 int64
	_ = v260
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v265 int64
	_ = v265
	var v272 int64
	_ = v272
	var v274 int64
	_ = v274
	var v277 int64
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = v8 + int32(16)
	v13 = l0 + int32(4)
	v15 = l1 + int32(12)
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, v3, v21, v21__h)
	v26 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))))
	v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))))
	v28 = v26 * v27
	v29 = int64(1000000000)
	v30 = base.I64_div_u_s(v28, v29)
	v33 = v28 - v30*v29
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(28))), 0, 4))) = uint32(v33)
	v36 = v8 + int32(24)
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))))
	v43 = v26*(v37&int64(2147483647)) + v30&int64(4294967295)
	v45 = base.I64_div_u_s(v43, v29)
	v48 = v43 - v45*v29
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = uint32(v48)
	v50 = base.I32_wrap_i64(v45)
	if v50 == v3 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(20))), 0, 4))) = v50
		if base.Ui32(v50) < base.Ui32(int32(1000000000)) {
		} else {
			v61 = v11
			v63 = v50
			for {
				v66 = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v66)), 0, 4))) = v63 - int32(1000000000)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
				v73 = v71 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v73
				if base.Ui32(int32(999999999)) < base.Ui32(v73) {
					v61 = v61 - v66
					v63 = v73
					continue
				} else {
					break
				}
				break
			}
		}
	}
	v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))))
	v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))))
	v89 = int64(2147483647)
	v90 = v88 & v89
	v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))))
	v93 = v87 + v90*v91
	v94 = int64(1000000000)
	v95 = base.I64_div_u_s(v93, v94)
	v98 = v93 - v95*v94
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = uint32(v98)
	v101 = v8 + int32(20)
	v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))))
	v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))))
	v110 = v102 + (v103&v89*v90 + v95&int64(4294967295))
	v112 = base.I64_div_u_s(v110, v94)
	v115 = v110 - v112*v94
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = uint32(v115)
	v117 = base.I32_wrap_i64(v112)
	if v117 == int32(0) {
	} else {
		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v121 = v120 + v117
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v121
		if base.Ui32(v121) < base.Ui32(int32(1000000000)) {
		} else {
			v130 = v11 - int32(4)
			v132 = v121
			for {
				v135 = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v135)), 0, 4))) = v132 - int32(1000000000)
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
				v142 = v140 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v142
				if base.Ui32(int32(999999999)) < base.Ui32(v142) {
					v130 = v130 - v135
					v132 = v142
					continue
				} else {
					break
				}
				break
			}
		}
	}
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v156 != 0 {
		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v166 | (v167^v168)&int32(-2147483648)
	} else {
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4)))
		if v159 != 0 {
			v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v166 | (v167^v168)&int32(-2147483648)
		} else {
			v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(20))), 0, 4)))
			if v162 != 0 {
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v166 | (v167^v168)&int32(-2147483648)
			} else {
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				if v163 == int32(0) {
				} else {
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v166 | (v167^v168)&int32(-2147483648)
				}
			}
		}
	}
	v174 = int32(12)
	v175 = l0 + v174
	v177 = l1 + int32(4)
	v178 = int32(0)
	v183, v183__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, v178, v183, v183__h)
	v188 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))))
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))))
	v190 = v188 * v189
	v191 = int64(1000000000)
	v192 = base.I64_div_u_s(v190, v191)
	v195 = v190 - v192*v191
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v174)), 0, 4))) = uint32(v195)
	v198 = v8 + int32(8)
	v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))))
	v205 = v188*(v199&int64(2147483647)) + v192&int64(4294967295)
	v207 = base.I64_div_u_s(v205, v191)
	v210 = v205 - v207*v191
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = uint32(v210)
	v212 = base.I32_wrap_i64(v207)
	if v212 == v178 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4))) = v212
		if base.Ui32(v212) < base.Ui32(int32(1000000000)) {
		} else {
			v223 = v8
			v225 = v212
			for {
				v228 = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v228)), 0, 4))) = v225 - int32(1000000000)
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
				v235 = v233 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v235
				if base.Ui32(int32(999999999)) < base.Ui32(v235) {
					v223 = v223 - v228
					v225 = v235
					continue
				} else {
					break
				}
				break
			}
		}
	}
	v249 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))))
	v250 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))))
	v251 = int64(2147483647)
	v252 = v250 & v251
	v253 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))))
	v255 = v249 + v252*v253
	v256 = int64(1000000000)
	v257 = base.I64_div_u_s(v255, v256)
	v260 = v255 - v257*v256
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = uint32(v260)
	v263 = v8 + int32(4)
	v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))))
	v265 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))))
	v272 = v264 + (v265&v251*v252 + v257&int64(4294967295))
	v274 = base.I64_div_u_s(v272, v256)
	v277 = v272 - v274*v256
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = uint32(v277)
	v279 = base.I32_wrap_i64(v274)
	if v279 == int32(0) {
	} else {
		v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v283 = v282 + v279
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v283
		if base.Ui32(v283) < base.Ui32(int32(1000000000)) {
		} else {
			v292 = v8 - int32(4)
			v294 = v283
			for {
				v297 = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+v297)), 0, 4))) = v294 - int32(1000000000)
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
				v304 = v302 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v304
				if base.Ui32(int32(999999999)) < base.Ui32(v304) {
					v292 = v292 - v297
					v294 = v304
					continue
				} else {
					break
				}
				break
			}
		}
	}
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v318 != 0 {
		v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
		v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v328 | (v329^v330)&int32(-2147483648)
	} else {
		v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4)))
		if v321 != 0 {
			v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
			v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v328 | (v329^v330)&int32(-2147483648)
		} else {
			v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4)))
			if v324 != 0 {
				v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
				v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v328 | (v329^v330)&int32(-2147483648)
			} else {
				v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				if v325 == int32(0) {
				} else {
					v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
					v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
					v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v328 | (v329^v330)&int32(-2147483648)
				}
			}
		}
	}
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v336 != v337 {
		v349 = v337
		v350 = v336
		if base.Ui32(v349) < base.Ui32(v350) {
			v363 = v336>>(uint(int32(31))%32) | int32(1)
		} else {
			if int32(0) <= v337 {
				v360 = int32(-1)
			} else {
				v360 = int32(1)
			}
			v363 = v360
		}
	} else {
		v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
		v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		if v339 != v340 {
			v349 = v340
			v350 = v339
			if base.Ui32(v349) < base.Ui32(v350) {
				v363 = v336>>(uint(int32(31))%32) | int32(1)
			} else {
				if int32(0) <= v337 {
					v360 = int32(-1)
				} else {
					v360 = int32(1)
				}
				v363 = v360
			}
		} else {
			v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
			v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			if v342 != v343 {
				v349 = v343
				v350 = v342
				if base.Ui32(v349) < base.Ui32(v350) {
					v363 = v336>>(uint(int32(31))%32) | int32(1)
				} else {
					if int32(0) <= v337 {
						v360 = int32(-1)
					} else {
						v360 = int32(1)
					}
					v363 = v360
				}
			} else {
				v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
				v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v346 == v347 {
					v363 = int32(0)
				} else {
					v349 = v347
					v350 = v346
					if base.Ui32(v349) < base.Ui32(v350) {
						v363 = v336>>(uint(int32(31))%32) | int32(1)
					} else {
						if int32(0) <= v337 {
							v360 = int32(-1)
						} else {
							v360 = int32(1)
						}
						v363 = v360
					}
				}
			}
		}
	}
	m.G0 = v8 + int32(32)
	return v363
}
func F__ZNK21Optimizer_hint_parser13Subquery_hint11append_argsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v5 != 0 {
		v7 = v5
	} else {
		v7 = v6
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v8 != 0 {
		v9 = v7
	} else {
		v9 = v6
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 != 0 {
		v11 = v9
	} else {
		v11 = v6
	}
	switch v11 - int32(269) {
	case 0:
		v20 = F__ZN6String6appendEPKcm(m, l2, int32(8753179), int32(15))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	default:
		return
	case 4:
		v16 = F__ZN6String6appendEPKcm(m, l2, int32(8732224), int32(10))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNK21Optimizer_hint_parser15Join_order_hint11append_argsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v5 == int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_(m, l1, l2, v8+int32(4), v8+int32(12))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v15 == int32(18586424) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = v15
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v25 = F__ZN6String6appendEPKcm(m, l2, int32(8864757), int32(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_(m, l1, l2, v22+int32(4), v22+int32(12))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v33 != int32(18586424) {
		v18 = v33
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
}
func F__ZNK21Sys_var_max_user_conn17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10120, 4)))
	if v5 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v16
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 52, 4)))
		if v8 == int32(0) {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return v16
			}
		} else {
			return v5 + int32(52)
		}
	}
}
func F__ZNK22sp_instr_set_case_expr10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZNK22subselect_union_engine4colsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1468, 4)))
	return v3
}
func F__ZNK25Rows_log_event_fragmenter25Fragmented_rows_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v7 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v13 = v7
	v14 = v2
	v16 = v2
	v17 = v2
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v19 = v18 + v14
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(-64))), 0, 4)))
	if v13 != v22 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return int32(1)
L6:
	;
	return int32(0)
L7:
	;
	goto L8
L8:
	;
	v27 = v19 + int32(60)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v28 != v16+int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v36 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L16
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v48 = v17 + int32(1)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v48) < base.Ui32(v49) {
		v13 = v49
		v14 = v14 + int32(112)
		v16 = v46
		v17 = v48
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L5
}
func F__ZNK26Func_handler_add_time_time8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	v10, v10__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(96)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v19&int32(4) != 0 {
		v22 = int32(64)
	} else {
		v22 = int32(32)
	}
	v25 = base.I64_extend_i32_u(v22) | int64(4328521732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v25
	F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v13+int32(60), l1, v13+int32(8), v16, v13)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
		if v36 != int32(2) {
			v222 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v222)
			m.G0 = v13 + int32(96)
			return v222
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(0)
			v46 = int32(1)
			v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v55&int32(4) != 0 {
				v58 = int32(64)
			} else {
				v58 = int32(32)
			}
			v60 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v13+int32(24), l1, v13+int32(8), v46, v41, int32(87649415), v58, int32(6))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
				if v62 != int32(2) {
					v222 = v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v222)
					m.G0 = v13 + int32(96)
					return v222
				} else {
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 1))))
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))))
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 21, 1))) = uint8(v67)
					v70 = v13 + int32(60)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v65 == v66 {
						v75 = v67 - v72
					} else {
						v75 = v72
					}
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4)))
					if v85 == int32(2) {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
						v102 = v88
						v103 = v89
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
						v93 = F_calc_daynr(m, v90, v91, v92)
						mBase = m.M
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
						if v94 == int32(2) {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							v102 = v93
							v103 = v97
						} else {
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							v101 = F_calc_daynr(m, v98, v99, v100)
							mBase = m.M
							v102 = v93
							v103 = v101
						}
					}
					v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 4))))
					v105 = base.I64_extend_i32_s(v75)
					v106 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
					v109 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 4))))
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
					v111 = int32(60)
					v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))))
					v125 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))))
					v128 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
					v137 = int64(1000000)
					v139 = v104 - v105*v106 + (v109+(base.I64_extend_i32_u(v110*v111)+(v114*int64(3600)+base.I64_extend_i32_s(v102-v75*v103)*int64(86400)))+(v125*int64(-3600)-(v128+base.I64_extend_i32_u(v129*v111)))*v105)*v137
					v140 = int64(63)
					v141 = v139 >> (uint(v140) % 64)
					v143 = v139 ^ v141 - v141
					v145 = base.I64_div_u_s(v143, v137)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8))) = v145
					v149 = v143 - v145*v137
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = uint32(v149)
					v153 = base.I32_wrap_i64(int64(base.Ui64(v139) >> (uint(v140) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v153)
					v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))))
					if v155 == int32(0) {
						v167 = v153
					} else {
						v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
						if v158 == int64(0) {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							if v161 == int32(0) {
								v167 = v153
							} else {
								v165 = v153 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v165)
								v167 = v165
							}
						} else {
							v165 = v153 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v165)
							v167 = v165
						}
					}
					v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 21, 1))))
					if v169 != 0 {
						v222 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v222)
						m.G0 = v13 + int32(96)
						return v222
					} else {
						v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
						v171, v171__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l3, int32(16), v171, v171__h)
						v174 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v174
						base.Simd_p_v128_store(m, l3, v174, v10, v10__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v167)
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
						v181 = base.I64_rem_u_s(v179, int64(86400))
						v182 = base.I32_wrap_i64(v181)
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v183
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v174
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
						v191 = int32(3600)
						v192 = base.I32_div_u_s(v182, v191)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v192
						v196 = v182 - v192*v191
						v197 = int32(65535)
						v199 = int32(60)
						v200 = base.I32_div_u_s(v196&v197, v199)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v200
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v196 - v200*v199) & v197
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
						v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
						v213 = base.I64_div_u_s(v211, int64(86400))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v210 + base.I32_wrap_i64(v213)*int32(24)
						v219 = F__Z27adjust_time_range_with_warnP3THDP13st_mysql_timej(m, l1, l3, v170)
						mBase = m.M
						v220 = m.ExcPending
						if v220 != 0 {
							return int32(0)
						} else {
							v222 = v219
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v222)
							m.G0 = v13 + int32(96)
							return v222
						}
					}
				}
			}
		}
	}
}
func F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int64
	_ = v42
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v12 == int32(1) {
		v17 = base.AtomicLoad32_8u(m, int32(27460216), int32(0))
		if v17&int32(1) != 0 {
			v34 = int32(-2)
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
			if base.B2i32(v36&int32(1) == int32(0))&base.B2i32(v42 < int64(0)) != 0 {
				v62 = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
			} else {
				v47 = v42 >> (uint(int64(63)) % 64)
				if v36&int32(1) != 0 {
					v52 = v42
				} else {
					v52 = v42 ^ v47 - v47
				}
				v57 = F_number_to_datetime_or_date(m, v52, int32(0), l0, int64(0), v10+int32(12))
				mBase = m.M
				if v57 == int64(-1) {
					v62 = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v61 != 0 {
					} else {
						v62 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
					}
				}
			}
			m.G0 = v10 + int32(16)
			return
		} else {
			v21 = F___cxa_guard_acquire(m, int32(27460216))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				if v21 == int32(0) {
					v34 = int32(-2)
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
					v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
					if base.B2i32(v36&int32(1) == int32(0))&base.B2i32(v42 < int64(0)) != 0 {
						v62 = v34
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
					} else {
						v47 = v42 >> (uint(int64(63)) % 64)
						if v36&int32(1) != 0 {
							v52 = v42
						} else {
							v52 = v42 ^ v47 - v47
						}
						v57 = F_number_to_datetime_or_date(m, v52, int32(0), l0, int64(0), v10+int32(12))
						mBase = m.M
						if v57 == int64(-1) {
							v62 = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v61 != 0 {
							} else {
								v62 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
							}
						}
					}
					m.G0 = v10 + int32(16)
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8))) = int64(0)
					v29 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))) = uint8(v29)
					F___cxa_guard_release(m, int32(27460216))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						v34 = int32(-2)
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
						v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
						if base.B2i32(v36&int32(1) == int32(0))&base.B2i32(v42 < int64(0)) != 0 {
							v62 = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
						} else {
							v47 = v42 >> (uint(int64(63)) % 64)
							if v36&int32(1) != 0 {
								v52 = v42
							} else {
								v52 = v42 ^ v47 - v47
							}
							v57 = F_number_to_datetime_or_date(m, v52, int32(0), l0, int64(0), v10+int32(12))
							mBase = m.M
							if v57 == int64(-1) {
								v62 = v34
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v61 != 0 {
								} else {
									v62 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v62
								}
							}
						}
						m.G0 = v10 + int32(16)
						return
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2524, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
		m.T0[v70].(func(*base.Module, int32, int32, int32))(m, v67, l0, v68)
		mBase = m.M
		v72 = m.ExcPending
		if v72 != 0 {
			return
		} else {
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v73
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 180, 4))) = v75 | int32(2)
			m.G0 = v10 + int32(16)
			return
		}
	}
}
func F__ZNK27sp_instr_set_ps_placeholder17decimal_precisionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 2))))
	return v2
}
func F__ZNK28Func_handler_add_time_string8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int64
	_ = v107
	var v118 int64
	_ = v118
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v172 int32
	_ = v172
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v230 int64
	_ = v230
	var v232 int64
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v261 int64
	_ = v261
	var v263 int64
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	v9, v9__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(96)
	m.G0 = v13
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	v27 = F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m, v13+int32(60), l1, v18, v24|int32(4))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
		if v31 == int32(-2) {
			v400 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v400)
			m.G0 = v13 + int32(96)
			return v400
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(0)
			v41 = int32(1)
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v50&int32(4) != 0 {
				v53 = int32(64)
			} else {
				v53 = int32(32)
			}
			v55 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v13+int32(24), l1, v13+int32(8), v41, v36, int32(87649415), v53, int32(6))
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
				if v57 != int32(2) {
					v400 = v41
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v400)
					m.G0 = v13 + int32(96)
					return v400
				} else {
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 1))))
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))))
					v62 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 21, 1))) = uint8(v62)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v60 == v61 {
						v68 = v62 - v65
					} else {
						v68 = v65
					}
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
					if v78 == int32(2) {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
						v95 = v81
						v96 = v82
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
						v86 = F_calc_daynr(m, v83, v84, v85)
						mBase = m.M
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
						if v87 == int32(2) {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
							v95 = v86
							v96 = v90
						} else {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
							v94 = F_calc_daynr(m, v91, v92, v93)
							mBase = m.M
							v95 = v86
							v96 = v94
						}
					}
					v97 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))))
					v98 = base.I64_extend_i32_s(v68)
					v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4))))
					v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
					v104 = int32(60)
					v107 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))))
					v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))))
					v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))))
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
					v130 = int64(1000000)
					v132 = v97 - v98*v99 + (v102+(base.I64_extend_i32_u(v103*v104)+(v107*int64(3600)+base.I64_extend_i32_s(v95-v68*v96)*int64(86400)))+(v118*int64(-3600)-(v121+base.I64_extend_i32_u(v122*v104)))*v98)*v130
					v133 = int64(63)
					v134 = v132 >> (uint(v133) % 64)
					v136 = v132 ^ v134 - v134
					v138 = base.I64_div_u_s(v136, v130)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(8))), 0, 8))) = v138
					v142 = v136 - v138*v130
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = uint32(v142)
					v146 = base.I32_wrap_i64(int64(base.Ui64(v132) >> (uint(v133) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v146)
					v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 1))))
					if v148 == int32(0) {
						v160 = v146
					} else {
						v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
						if v151 == int64(0) {
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							if v154 == int32(0) {
								v160 = v146
							} else {
								v158 = v146 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v158)
								v160 = v158
							}
						} else {
							v158 = v146 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v158)
							v160 = v158
						}
					}
					v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 21, 1))))
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
					if v162 == int32(2) {
						v165 = int32(1)
						if v161&v165 != 0 {
							v400 = v165
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v400)
							m.G0 = v13 + int32(96)
							return v400
						} else {
							v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
							v169, v169__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l3, int32(16), v169, v169__h)
							v172 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v172
							base.Simd_p_v128_store(m, l3, v172, v9, v9__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v160)
							v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
							v179 = base.I64_rem_u_s(v177, int64(86400))
							v180 = base.I32_wrap_i64(v179)
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v181
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v172
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
							v189 = int32(3600)
							v190 = base.I32_div_u_s(v180, v189)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v190
							v194 = v180 - v190*v189
							v195 = int32(65535)
							v197 = int32(60)
							v198 = base.I32_div_u_s(v194&v195, v197)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v198
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v194 - v198*v197) & v195
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
							v211 = base.I64_div_u_s(v209, int64(86400))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v208 + base.I32_wrap_i64(v211)*int32(24)
							v217 = F__Z27adjust_time_range_with_warnP3THDP13st_mysql_timej(m, l1, l3, v168)
							mBase = m.M
							v218 = m.ExcPending
							if v218 != 0 {
								return int32(0)
							} else {
								v400 = v217
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v400)
								m.G0 = v13 + int32(96)
								return v400
							}
						}
					} else {
						v219 = int32(1)
						if (v160|v161)&int32(255) != 0 {
							v400 = v219
						} else {
							v223 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v223
							v225, v225__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l3, int32(16), v225, v225__h)
							base.Simd_p_v128_store(m, l3, v223, v9, v9__h)
							v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
							v232 = base.I64_rem_u_s(v230, int64(86400))
							v233 = base.I32_wrap_i64(v232)
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v234
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v223
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
							v242 = int32(3600)
							v243 = base.I32_div_u_s(v233, v242)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v243
							v247 = v233 - v243*v242
							v248 = int32(65535)
							v250 = int32(60)
							v251 = base.I32_div_u_s(v247&v248, v250)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = (v247 - v251*v250) & v248
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(1)
							v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
							v263 = base.I64_div_u_s(v261, int64(86400))
							v264 = base.I32_wrap_i64(v263)
							v266 = l3 + int32(4)
							v268 = l3 + int32(8)
							v279 = base.B2i32(base.Ui32(v264-int32(3652425)) < base.Ui32(int32(-3652059)))
							if v279 == int32(0) {
								v282 = int32(100)
								v285 = base.I32_div_u_s(v264*v282, int32(36525))
								v290 = v285 - int32(1)
								v291 = int32(2)
								v297 = base.I32_div_u_s(v290&int32(65535), v282)
								v298 = int32(3)
								v304 = v285*int32(-365) + v264 - int32(base.Ui32(v290)>>(uint(v291)%32)) + int32(base.Ui32(v297*v298+v298)>>(uint(v291)%32))
								v305 = F_calc_days_in_year(m, v285)
								mBase = m.M
								if base.Ui32(v305) < base.Ui32(v304) {
									v307 = v304
									v311 = v305
									v312 = v285
									for {
										v318 = v307 - v311
										v320 = v312 + int32(1)
										v321 = F_calc_days_in_year(m, v320)
										mBase = m.M
										if base.Ui32(v321) < base.Ui32(v318) {
											v307 = v318
											v311 = v321
											v312 = v320
											continue
										} else {
											break
										}
										break
									}
									v323 = v318
									v327 = v321
									v328 = v320
								} else {
									v323 = v304
									v327 = v305
									v328 = v285
								}
								v334 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v334
								v338 = int32(59)
								v340 = base.B2i32(v327 == int32(366)) & base.B2i32(base.Ui32(v338) < base.Ui32(v323))
								v342 = v323 - v334
								if v340 != 0 {
									v346 = v342
								} else {
									v346 = v323
								}
								v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
								if base.Ui32(v348) < base.Ui32(v346) {
									v351 = int32(1)
									v355 = v346
									v357 = v348
									for {
										v363 = v351 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v363
										v367 = v355 - v357
										v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+int32(18550528))), 0, 1))))
										if base.Ui32(v368) < base.Ui32(v367) {
											v351 = v363
											v355 = v367
											v357 = v368
											continue
										} else {
											break
										}
										break
									}
									v374 = v367
								} else {
									v374 = v346
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v328
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v374 + v340&base.B2i32(v342 == v338)
							} else {
							}
							if base.Ui32(v264-int32(3652425)) < base.Ui32(int32(-3652059)) {
								v400 = v219
							} else {
								v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
								v400 = base.B2i32(v395 == int32(0))
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v400)
						m.G0 = v13 + int32(96)
						return v400
					}
				}
			}
		}
	}
}
func F__ZNK29Func_handler_assoc_array_last7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v7 = F___dynamic_cast(m, l1, int32(16265756), int32(16888780), int32(-2))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10476, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, v11, v13)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v19<<(uint(int32(2))%32))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 4)))
			v28 = F___dynamic_cast(m, v24, int32(16042980), int32(16889856), int32(0))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 592, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, v28, l2, int32(0))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v33)
					if v33 != 0 {
						v37 = int32(0)
					} else {
						v37 = l2
					}
					return v37
				}
			}
		}
	}
}
func F__ZNK29Sp_rcontext_handler_statement15get_name_prefixEv(m *base.Module, l0 int32) int32 {
	return int32(16770328)
}
func F__ZNK30Func_handler_assoc_array_first7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v7 = F___dynamic_cast(m, l1, int32(16265756), int32(16888780), int32(-2))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10476, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, v11, v13)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v19<<(uint(int32(2))%32))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 4)))
			v28 = F___dynamic_cast(m, v24, int32(16042980), int32(16889856), int32(0))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 592, 4)))
				v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, v28, l2, int32(1))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v33)
					if v33 != 0 {
						v37 = int32(0)
					} else {
						v37 = l2
					}
					return v37
				}
			}
		}
	}
}
func F__ZNK30Item_func_json_array_intersect12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(824))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16743828)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = v81
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v85
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 2))) = uint16(v36)
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4))) = v91
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 180, 4))) = v93
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4))) = v95
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 188, 4))) = v97
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 196, 2))) = uint16(v36)
			v103 = int32(200)
			base.MemoryCopy(m, v9+v103, l0+v103, int32(620))
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v109
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK30subselect_single_select_engine11is_executedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))))
	return v2
}
func F__ZNK31Item_char_typecast_func_handler7val_strEP17Item_handled_funcP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v5, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v14 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v14)
			return int32(0)
		} else {
			v18 = F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_(m, l1, v8)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return v18
			}
		}
	}
}
func F__ZNK32Item_nodeset_func_ancestorbyname17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8636475)
	return
}
func F__ZNK32Item_nodeset_to_const_comparator17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8519848)
	return
}
func F__ZNK32Sp_rcontext_handler_package_body12get_variableEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2548, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+l2<<(uint(int32(2))%32))), 0, 4)))
	return v12
}
func F__ZNK33Item_func_json_object_filter_keys12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(728))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16744768)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = v81
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v85
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 2))) = uint16(v36)
			v91 = int32(176)
			base.MemoryCopy(m, v9+v91, l0+v91, int32(552))
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v97
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 == int32(0) {
		v16 = base.AtomicLoad32_8u(m, int32(27460216), int32(0))
		if v16&int32(1) != 0 {
			v33 = int32(-2)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
			if base.B2i32(v35&int32(1) == int32(0))&base.B2i32(v41 < int64(0)) != 0 {
				v59 = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
			} else {
				v46 = v41 >> (uint(int64(63)) % 64)
				if v35&int32(1) != 0 {
					v51 = v41
				} else {
					v51 = v41 ^ v46 - v46
				}
				v54 = F_number_to_datetime_or_date(m, v51, int32(0), l0, int64(0), v9)
				mBase = m.M
				if v54 == int64(-1) {
					v59 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v58 != 0 {
					} else {
						v59 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
					}
				}
			}
			m.G0 = v9 + int32(16)
			return
		} else {
			v20 = F___cxa_guard_acquire(m, int32(27460216))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				if v20 == int32(0) {
					v33 = int32(-2)
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
					v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
					if base.B2i32(v35&int32(1) == int32(0))&base.B2i32(v41 < int64(0)) != 0 {
						v59 = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
					} else {
						v46 = v41 >> (uint(int64(63)) % 64)
						if v35&int32(1) != 0 {
							v51 = v41
						} else {
							v51 = v41 ^ v46 - v46
						}
						v54 = F_number_to_datetime_or_date(m, v51, int32(0), l0, int64(0), v9)
						mBase = m.M
						if v54 == int64(-1) {
							v59 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v58 != 0 {
							} else {
								v59 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
							}
						}
					}
					m.G0 = v9 + int32(16)
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8))) = int64(0)
					v28 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))) = uint8(v28)
					F___cxa_guard_release(m, int32(27460216))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						v33 = int32(-2)
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
						if base.B2i32(v35&int32(1) == int32(0))&base.B2i32(v41 < int64(0)) != 0 {
							v59 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
						} else {
							v46 = v41 >> (uint(int64(63)) % 64)
							if v35&int32(1) != 0 {
								v51 = v41
							} else {
								v51 = v41 ^ v46 - v46
							}
							v54 = F_number_to_datetime_or_date(m, v51, int32(0), l0, int64(0), v9)
							mBase = m.M
							if v54 == int64(-1) {
								v59 = v33
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v58 != 0 {
								} else {
									v59 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v59
								}
							}
						}
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		}
	} else {
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v65 = v63 - int32(5)
		if base.Ui32(v65) < base.Ui32(int32(3)) {
			v73 = v65<<(uint(int32(1))%32) + int32(2)
		} else {
			v73 = int32(0)
		}
		F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v9, v62, v73)
		mBase = m.M
		v75 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, l0, l2, v9)
		mBase = m.M
		v76 = m.ExcPending
		if v76 != 0 {
			return
		} else {
			m.G0 = v9 + int32(16)
			return
		}
	}
}
func F__ZNK34Item_nodeset_func_descendantbyname12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(800))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16708840)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 2))) = uint16(v36)
			v77 = int32(146)
			v81 = int32(192)
			base.MemoryCopy(m, v9+v77, l0+v77, v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4))) = v87
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 2))) = uint16(v36)
			v93 = int32(358)
			base.MemoryCopy(m, v9+v93, l0+v93, v81)
			v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 8))) = v99
			v101 = int32(552)
			base.Simd_p_fx303(m, l0, v9)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 580, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 588, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4))) = v109
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 2))) = uint16(v36)
			v115 = int32(594)
			base.MemoryCopy(m, v9+v115, l0+v115, v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16709732)
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16698320)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 788, 8))) = v123
			v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 796, 1))) = uint8(v127)
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v129
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK35Func_handler_date_add_interval_date8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v10+int32(12), l1, v15, int32(32))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
		switch v21 {
		case 0:
			v30 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, v10+int32(12), int32(25165824))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 == int32(0) {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
					if v35 == int32(-2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(-2)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v40
						v43, v43__h, v47, v47__h = base.Simd_p_fx225(m, v10, l3)
					}
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
					v57 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v53, v54, v10+int32(48))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v57 != 0 {
							v70 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
							m.G0 = v10 + int32(96)
							return v70
						} else {
							if v50&int32(1) != 0 {
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
								v63 = v61 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v63)
							} else {
							}
							v68 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v54, v10+int32(48), int32(1))
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								v70 = v68
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
								m.G0 = v10 + int32(96)
								return v70
							}
						}
					}
				} else {
					v70 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
					m.G0 = v10 + int32(96)
					return v70
				}
			}
		case 1:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(0)
			v24, v24__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v10, int32(24), v24, v24__h)
			v30 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, v10+int32(12), int32(25165824))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 == int32(0) {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
					if v35 == int32(-2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(-2)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v40
						v43, v43__h, v47, v47__h = base.Simd_p_fx225(m, v10, l3)
					}
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
					v57 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v53, v54, v10+int32(48))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v57 != 0 {
							v70 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
							m.G0 = v10 + int32(96)
							return v70
						} else {
							if v50&int32(1) != 0 {
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
								v63 = v61 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))) = uint8(v63)
							} else {
							}
							v68 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v54, v10+int32(48), int32(1))
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								v70 = v68
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
								m.G0 = v10 + int32(96)
								return v70
							}
						}
					}
				} else {
					v70 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
					m.G0 = v10 + int32(96)
					return v70
				}
			}
		default:
			v70 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v70)
			m.G0 = v10 + int32(96)
			return v70
		}
	}
}
func F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 12, 1))))
	if v3&int32(32) != 0 {
		v13 = v2
		return v13
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 16, 4)))
		v9 = F_get_charset_by_csname(m, v6, int32(32), int32(16))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = v9
			return v13
		}
	}
}
func F__ZNK3THD25type_handler_for_datetimeEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397891, 0, 1))))
	if v4 != 0 {
		v5 = int32(18770004)
	} else {
		v5 = int32(18769968)
	}
	return v5
}
func F__ZNK4Item18max_display_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 92, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 432, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, int32) int32)(m, v5, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v11 = F_my_hash_search(m, v5+int32(4), v9, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	if v11 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 252, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+(v11-v19))), 0, 4)))
	return v22
L8:
	;
	v28 = v24
	v30 = v25
	goto L9
L9:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 8)))
	v35 = int64(32)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v35)%64))), base.I32_wrap_i64(v38), base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(v35)%64))), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	if v47 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	return v51
L13:
	;
	goto L14
L14:
	;
	v54 = v28 + int32(4)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v55 != 0 {
		v28 = v54
		v30 = v55
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
}
func F__ZNK5mtr_t13memo_containsERK11fil_space_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = v7
	v10 = v4 << (uint(int32(3)) % 32)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v11 != l1 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v20 = int32(8)
	v23 = v10 - v20
	if v23 != 0 {
		v8 = v8 + v20
		v10 = v23
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4)))
	if v15 != int32(256) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	return int32(1)
L9:
	;
	goto L5
}
func F__ZNK6Parser4Goal5checkERKS_N21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v172, v172__h uint64
	_, _ = v172, v172__h
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v204, v204__h uint64
	_, _ = v204, v204__h
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v226 int32
	_ = v226
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v237, v237__h uint64
	_, _ = v237, v237__h
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v244 int32
	_ = v244
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v261 int32
	_ = v261
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v269 int32
	_ = v269
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v277 int32
	_ = v277
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v347 int32
	_ = v347
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v414 int32
	_ = v414
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v608 int32
	_ = v608
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v692 int32
	_ = v692
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v772 int32
	_ = v772
	var v796 int32
	_ = v796
	var v852 int32
	_ = v852
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v971 int64
	_ = v971
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	v4 = int32(0)
	v8, v8__h = 0x0, 0x0
	v30 = m.G0
	v32 = v30 - int32(672)
	m.G0 = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v34 == v4 {
		v86 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v86 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v37 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v40 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v43 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v46 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v49) {
		v86 = v4
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v52) {
		v86 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v55 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v56 != 0 {
		v86 = v4
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v57 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v60 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v63) {
		v86 = v4
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v66) {
		v86 = v4
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v69 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v70 != 0 {
		v86 = v4
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v71 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v74 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v77 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v80 == int32(0) {
		v86 = v4
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v86 = base.B2i32(v83 != int32(0))
	goto L1
L25:
	;
	m.G0 = v32 + int32(672)
	return v1009
L26:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc(m, l1, v89, l2, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4))) = v96
	v100 = m.G0
	v102 = v100 - int32(32)
	m.G0 = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v104 == v96 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	return int32(0)
L30:
	;
	v1009 = int32(1)
	goto L25
L31:
	;
	m.G0 = v102 + int32(32)
	if v852 == int32(0) {
		v1009 = v852
		goto L25
	} else {
		goto L178
	}
L32:
	;
	v852 = int32(0)
	goto L31
L33:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v107 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v110 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v113) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v116) {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v119 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v120 != 0 {
		goto L32
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v121 == int32(0) {
		goto L32
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v124 == int32(0) {
		goto L32
	} else {
		goto L43
	}
L43:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v127) {
		goto L32
	} else {
		goto L44
	}
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v130) {
		goto L32
	} else {
		goto L45
	}
L45:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v133 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v134 != 0 {
		goto L32
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v135 == int32(0) {
		goto L32
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v138 == int32(0) {
		goto L32
	} else {
		goto L51
	}
L51:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v141 == int32(0) {
		goto L32
	} else {
		goto L52
	}
L52:
	;
	v144 = int32(16)
	v145 = l0 + v144
	v146, v146__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v102, v144, v146, v146__h)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v149 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v149) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v414 = v4
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v414
	v438 = v102 + int32(12)
	v439 = int32(0)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 20, 4)))
	if v440 != 0 {
		goto L80
	} else {
		goto L81
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4))) = v387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 28, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 24, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4))) = v376
	v414 = v381
	goto L55
L57:
	;
	v153 = v149 & int32(-4)
	v154 = v107
	v166 = v153
	v170, v170__h = v8, v8__h
	v171, v171__h = v8, v8__h
	v172, v172__h = v8, v8__h
	v173, v173__h = v8, v8__h
	v174, v174__h = v8, v8__h
	goto L60
L58:
	;
	v290 = v4
	v295 = v4
	v297 = v4
	v300 = v4
	v301 = v4
	v302 = v4
	goto L59
L59:
	;
	v318 = v107 + v302
	v321 = v290
	v323 = v149 - v302
	v326 = v295
	v328 = v297
	v331 = v300
	v332 = v301
	goto L64
L60:
	;
	v184, v184__h, v186, v186__h, v188, v188__h, v190, v190__h = base.Simd_p_fx563(m, v154, 0x2424242424242424, 0x2424242424242424, 0x2c2c2c2c2c2c2c2c, 0x2c2c2c2c2c2c2c2c)
	v192, v192__h, v195, v195__h, v197, v197__h, v198, v198__h = base.Simd_p_fx564(m, v190, v190__h, v184, v184__h, 0x3030303030303030, 0x3030303030303030, v188, v188__h)
	v201, v201__h = 0x4747474747474747, 0x4747474747474747
	v200, v200__h, v204, v204__h = base.Simd_p_fx565(m, v184, v184__h, 0xdfdfdfdfdfdfdfdf, 0xdfdfdfdfdfdfdfdf, v201, v201__h)
	v219, v219__h = 0x100000001, 0x100000001
	__sv3, __sv3__h = base.Simd_p_fx566(m, v198, v198__h, v204, v204__h, v200, v200__h, 0x4242424242424242, 0x4242424242424242, v188, v188__h, v197, v197__h, v192, v192__h)
	__sv4, __sv4__h = base.Simd_p_fx567(m, v200, v200__h, v201, v201__h)
	__sv2, __sv2__h = base.Simd_p_v128_and(__sv3, __sv3__h, __sv4, __sv4__h)
	__sv1, __sv1__h = base.Simd_p_v128_and(__sv2, __sv2__h, v219, v219__h)
	v221, v221__h = base.Simd_p_i32x4_add(v170, v170__h, __sv1, __sv1__h)
	v225, v225__h = base.Simd_p_fx568(m, v171, v171__h, v204, v204__h, v198, v198__h, v219, v219__h)
	v226 = int32(4)
	v232, v232__h = base.Simd_p_fx569(m, v172, v172__h, v186, v186__h, v219, v219__h)
	v237, v237__h = base.Simd_p_fx569(m, v173, v173__h, v195, v195__h, v219, v219__h)
	v242, v242__h = base.Simd_p_fx569(m, v174, v174__h, v190, v190__h, v219, v219__h)
	v244 = v166 - v226
	if v244 != 0 {
		v154 = v154 + v226
		v166 = v244
		v170, v170__h = v221, v221__h
		v171, v171__h = v225, v225__h
		v172, v172__h = v232, v232__h
		v173, v173__h = v237, v237__h
		v174, v174__h = v242, v242__h
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v246, v246__h = 0xf0e0d0c0b0a0908, 0x302010003020100
	v248, v248__h = base.Simd_p_fx570(m, v232, v232__h, 0x100000001, 0x100000001, v246, v246__h)
	v249, v249__h = 0x302010007060504, 0x302010003020100
	v252 = int32(0)
	__sv5, __sv5__h = base.Simd_p_fx353(m, v248, v248__h, v249, v249__h)
	v253 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, v252)
	v256, v256__h = base.Simd_p_fx352(m, v237, v237__h, v248, v248__h, v246, v246__h)
	__sv6, __sv6__h = base.Simd_p_fx353(m, v256, v256__h, v249, v249__h)
	v261 = base.Simd_p_i32x4_extract_lane(__sv6, __sv6__h, v252)
	v264, v264__h = base.Simd_p_fx352(m, v242, v242__h, v256, v256__h, v246, v246__h)
	__sv7, __sv7__h = base.Simd_p_fx353(m, v264, v264__h, v249, v249__h)
	v269 = base.Simd_p_i32x4_extract_lane(__sv7, __sv7__h, v252)
	v272, v272__h = base.Simd_p_fx352(m, v221, v221__h, v264, v264__h, v246, v246__h)
	__sv8, __sv8__h = base.Simd_p_fx353(m, v272, v272__h, v249, v249__h)
	v277 = base.Simd_p_i32x4_extract_lane(__sv8, __sv8__h, v252)
	v280, v280__h = base.Simd_p_fx352(m, v225, v225__h, v272, v272__h, v246, v246__h)
	__sv9, __sv9__h = base.Simd_p_fx353(m, v280, v280__h, v249, v249__h)
	v285 = base.Simd_p_i32x4_extract_lane(__sv9, __sv9__h, v252)
	if v149 == v153 {
		v376 = v277
		v381 = v253
		v383 = v285
		v386 = v261
		v387 = v269
		goto L56
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	v290 = v277
	v295 = v253
	v297 = v285
	v300 = v261
	v301 = v269
	v302 = v153
	goto L59
L64:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	switch v347 - int32(36) {
	case 0:
		goto L70
	default:
		goto L67
	case 8:
		goto L69
	case 12:
		goto L68
	}
L65:
	;
	v376 = v364
	v381 = v365
	v383 = v366
	v386 = v367
	v387 = v368
	goto L56
L66:
	;
	v369 = int32(1)
	v372 = v323 - v369
	if v372 != 0 {
		v318 = v318 + v369
		v321 = v364
		v323 = v372
		v326 = v365
		v328 = v366
		v331 = v367
		v332 = v368
		goto L64
	} else {
		goto L73
	}
L67:
	;
	switch v347&int32(223) - int32(66) {
	case 0:
		goto L71
	default:
		v364 = v321
		v365 = v326
		v366 = v328
		v367 = v331
		v368 = v332
		goto L66
	case 5:
		goto L72
	}
L68:
	;
	v364 = v321
	v365 = v326
	v366 = v328
	v367 = v331 + int32(1)
	v368 = v332
	goto L66
L69:
	;
	v364 = v321
	v365 = v326
	v366 = v328
	v367 = v331
	v368 = v332 + int32(1)
	goto L66
L70:
	;
	v364 = v321
	v365 = v326 + int32(1)
	v366 = v328
	v367 = v331
	v368 = v332
	goto L66
L71:
	;
	v364 = v321 + int32(1)
	v365 = v326
	v366 = v328
	v367 = v331
	v368 = v332
	goto L66
L72:
	;
	v364 = v321
	v365 = v326
	v366 = v328 + int32(1)
	v367 = v331
	v368 = v332
	goto L66
L73:
	;
	goto L65
L74:
	;
	if v796 != 0 {
		v852 = int32(1)
		goto L31
	} else {
		goto L177
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(668))), 0, 4))) = v772
	v796 = int32(1)
	goto L74
L76:
	;
	if v440 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L77:
	;
	if v440 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L78:
	;
	v577 = int32(0)
	if v448 == v577 {
		v796 = v577
		goto L74
	} else {
		goto L117
	}
L79:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+v145)), 0, 4)))
	v772 = v575
	goto L75
L80:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 60, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
	v448 = v446 + v447
	if base.Ui32(int32(2)) <= base.Ui32(v445+v448) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 92, 4)))
	if v441 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v573 = int32(88)
	goto L79
L83:
	;
	if base.Ui32(v445) < base.Ui32(int32(2)) {
		goto L76
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 64, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 28, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v499+(v500+v501)) {
		goto L97
	} else {
		goto L98
	}
L86:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v454 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L87
	}
L87:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if v457 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L88
	}
L88:
	;
	v465 = v454
	v466 = int32(1)
	goto L89
L89:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 1))))
	if v491 != int32(36) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v772 = v439
	goto L75
L91:
	;
	v497 = v465 + int32(1)
	if base.Ui32(v497) < base.Ui32(v454+v457) {
		v465 = v497
		v466 = v495
		goto L89
	} else {
		goto L96
	}
L92:
	;
	v495 = v466
	goto L91
L93:
	;
	goto L94
L94:
	;
	if v466 != 0 {
		v495 = int32(0)
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v772 = v465
	goto L75
L96:
	;
	goto L90
L97:
	;
	if base.Ui32(v500) < base.Ui32(int32(2)) {
		goto L77
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	if v448|v445 == int32(0) {
		goto L78
	} else {
		goto L111
	}
L100:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v508 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L101
	}
L101:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if v511 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L102
	}
L102:
	;
	v519 = v508
	v520 = int32(1)
	goto L103
L103:
	;
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	if v545&int32(223) != int32(66) {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v772 = v439
	goto L75
L105:
	;
	v553 = v519 + int32(1)
	if base.Ui32(v553) < base.Ui32(v508+v511) {
		v519 = v553
		v520 = v551
		goto L103
	} else {
		goto L110
	}
L106:
	;
	v551 = v520
	goto L105
L107:
	;
	goto L108
L108:
	;
	if v520 != 0 {
		v551 = int32(0)
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v772 = v519
	goto L75
L110:
	;
	goto L104
L111:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
	if v558 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 44, 4)))
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))))
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 16690448, 1))))
	if v561 == int32(67) {
		v772 = v559
		goto L75
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 84, 4)))
	if v565 == int32(0) {
		goto L78
	} else {
		goto L116
	}
L115:
	;
	goto L114
L116:
	;
	v573 = int32(80)
	goto L79
L117:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	if v580 == int32(0) {
		v796 = v577
		goto L74
	} else {
		goto L118
	}
L118:
	;
	if v440 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v599 = int32(0)
	if v597 == v599 {
		v772 = v599
		goto L75
	} else {
		goto L129
	}
L120:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	v597 = v585
	v598 = v586
	goto L119
L121:
	;
	goto L122
L122:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	if v587 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v597 = v590
	v598 = v440
	goto L119
L124:
	;
	goto L125
L125:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	if v591 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v594 = v591 + v587
	goto L128
L127:
	;
	v594 = int32(0)
	goto L128
L128:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v597 = v595
	v598 = v594 - v595
	goto L119
L129:
	;
	if v598 == int32(0) {
		v772 = v599
		goto L75
	} else {
		goto L130
	}
L130:
	;
	v608 = v597
	goto L131
L131:
	;
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 1))))
	if v634 == int32(36) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v772 = v599
	goto L75
L133:
	;
	v772 = v608
	goto L75
L134:
	;
	goto L135
L135:
	;
	v638 = v608 + int32(1)
	if base.Ui32(v638) < base.Ui32(v597+v598) {
		v608 = v638
		goto L131
	} else {
		goto L136
	}
L136:
	;
	goto L132
L137:
	;
	if v654 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L147
	}
L138:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	v654 = v642
	v655 = v643
	goto L137
L139:
	;
	goto L140
L140:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	if v644 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v654 = v647
	v655 = v440
	goto L137
L142:
	;
	goto L143
L143:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	if v648 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v651 = v648 + v644
	goto L146
L145:
	;
	v651 = int32(0)
	goto L146
L146:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v654 = v652
	v655 = v651 - v652
	goto L137
L147:
	;
	if v655 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L148
	}
L148:
	;
	v666 = v654
	v667 = v500 ^ int32(1)
	goto L149
L149:
	;
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 1))))
	if v692&int32(223) != int32(66) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	v772 = v439
	goto L75
L151:
	;
	v700 = v666 + int32(1)
	if base.Ui32(v700) < base.Ui32(v654+v655) {
		v666 = v700
		v667 = v698
		goto L149
	} else {
		goto L156
	}
L152:
	;
	v698 = v667
	goto L151
L153:
	;
	goto L154
L154:
	;
	if v667 != 0 {
		v698 = int32(0)
		goto L151
	} else {
		goto L155
	}
L155:
	;
	v772 = v666
	goto L75
L156:
	;
	goto L150
L157:
	;
	if v716 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L167
	}
L158:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	v716 = v704
	v717 = v705
	goto L157
L159:
	;
	goto L160
L160:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	if v706 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v716 = v709
	v717 = v440
	goto L157
L162:
	;
	goto L163
L163:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	if v710 != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v713 = v710 + v706
	goto L166
L165:
	;
	v713 = int32(0)
	goto L166
L166:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
	v716 = v714
	v717 = v713 - v714
	goto L157
L167:
	;
	if v717 == int32(0) {
		v772 = v439
		goto L75
	} else {
		goto L168
	}
L168:
	;
	v728 = v716
	v729 = v445 ^ int32(1)
	goto L169
L169:
	;
	v754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 1))))
	if v754 != int32(36) {
		goto L172
	} else {
		goto L173
	}
L170:
	;
	v772 = v439
	goto L75
L171:
	;
	v760 = v728 + int32(1)
	if base.Ui32(v760) < base.Ui32(v716+v717) {
		v728 = v760
		v729 = v758
		goto L169
	} else {
		goto L176
	}
L172:
	;
	v758 = v729
	goto L171
L173:
	;
	goto L174
L174:
	;
	if v729 != 0 {
		v758 = int32(0)
		goto L171
	} else {
		goto L175
	}
L175:
	;
	v772 = v728
	goto L75
L176:
	;
	goto L170
L177:
	;
	goto L32
L178:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 668, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if base.Ui32(v886) <= base.Ui32(v887) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 584, 1))))
	if v995 != int32(1) {
		v1009 = v852
		goto L25
	} else {
		goto L208
	}
L180:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc(m, l1, v990, l2, v886)
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L29
	} else {
		goto L207
	}
L181:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v887 != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v891 = v889
	goto L184
L183:
	;
	v891 = int32(0)
	goto L184
L184:
	;
	if base.Ui32(v891) <= base.Ui32(v886) {
		goto L180
	} else {
		goto L185
	}
L185:
	;
	v893 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 580, 4))) = v893
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 584, 2))) = uint16(v893)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 572, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 568, 4))) = v32 + int32(586)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 564, 4))) = v902
	goto L186
L186:
	;
	v907 = F__ZN6String6appendEPKcm(m, v32+int32(564), v887, v886-v887)
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v970 = int32(m.ExcTag)
	v971 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v32
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 584, 1))))
	if v974 == int32(1) {
		goto L199
	} else {
		goto L200
	}
L189:
	;
	v913 = F__ZN6String6appendEPKcm(m, v32+int32(564), int32(8930946), int32(3))
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v918 = F__ZN6String6appendEPKcm(m, v32+int32(564), v886, v891-v886)
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v921 = v32 + int32(40)
	base.MemoryFill(m, v921, int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))) = int32(16060348)
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 552, 4))) = v927
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 556, 4))) = v929
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 560, 4))) = v931
	if l2 == int32(2) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v936 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v921, int32(512), v927, v929, v931)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L188
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 2516, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 0, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 1644, 4)))
	v952 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v921, int32(512), v927, v929, v931)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L188
	} else {
		goto L197
	}
L195:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v938
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v921
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(8800792)
	F_my_error(m, int32(1411), int32(0), v32)
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L188
	} else {
		goto L196
	}
L196:
	;
	goto L179
L197:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v954
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v921
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = int32(8800792)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v947, l2, int32(1411), v950, v32+int32(16))
	mBase = m.M
	v963 = m.ExcPending
	if v963 != 0 {
		goto L188
	} else {
		goto L198
	}
L198:
	;
	goto L179
L199:
	;
	v977 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 584, 1))) = uint8(v977)
	goto L202
L200:
	;
	goto L201
L201:
	;
	{
		m.ExcTag = uint32(v970)
		m.ExcVals[0] = uint64(v971)
		m.ExcPending = 1
	}
	goto L29
L202:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 568, 4)))
	F_my_free(m, v979)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	goto L201
L204:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L29
	} else {
		goto L206
	}
L205:
	;
	goto L203
L206:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L207:
	;
	v1009 = v852
	goto L25
L208:
	;
	v998 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 584, 1))) = uint8(v998)
	goto L209
L209:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 568, 4)))
	F_my_free(m, v1000)
	mBase = m.M
	v1002 = m.ExcPending
	if v1002 != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v1009 = v852
	goto L25
L211:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L29
	} else {
		goto L213
	}
L212:
	;
	goto L210
L213:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK6Schema19make_item_func_trimEP3THDRK11Lex_trim_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m, l2, l1)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK7Charset27eq_collation_specific_namesEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if v11 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v60 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v60 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v17 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v60 = v51 - v53
	goto L1
L6:
	;
	v49 = v10
	v51 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v21 = int32(1)
	v25 = v9 + v21
	v26 = v10
	v27 = v11 - v21
	v28 = v17
	goto L10
L9:
	;
	v49 = v45
	v51 = v47
	goto L5
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v28 != v30 {
		v45 = v26
		v47 = v28
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v45 = v39
	v47 = int32(0)
	goto L9
L12:
	;
	if v30 == int32(0) {
		v45 = v26
		v47 = v28
		goto L9
	} else {
		goto L13
	}
L13:
	;
	if v27 == int32(0) {
		v45 = v26
		v47 = v28
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v36 = int32(1)
	v39 = v26 + v36
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v40 != 0 {
		v25 = v25 + v36
		v26 = v39
		v27 = v27 - v36
		v28 = v40
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
	v66 = v64 - v11
	v67 = v11 + v9
	goto L18
L17:
	;
	v66 = v3
	v67 = v3
	goto L18
L18:
	;
	v68 = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v71 == v68 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v120 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L20:
	;
	v120 = int32(0)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v77 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v120 = v111 - v113
	goto L19
L24:
	;
	v109 = v70
	v111 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v81 = int32(1)
	v85 = v69 + v81
	v86 = v70
	v87 = v71 - v81
	v88 = v77
	goto L28
L27:
	;
	v109 = v105
	v111 = v107
	goto L23
L28:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v88 != v90 {
		v105 = v86
		v107 = v88
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v105 = v99
	v107 = int32(0)
	goto L27
L30:
	;
	if v90 == int32(0) {
		v105 = v86
		v107 = v88
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v87 == int32(0) {
		v105 = v86
		v107 = v88
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v96 = int32(1)
	v99 = v86 + v96
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v100 != 0 {
		v85 = v85 + v96
		v86 = v99
		v87 = v87 - v96
		v88 = v100
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v126 = v124 - v71
	v127 = v71 + v69
	goto L36
L35:
	;
	v126 = v68
	v127 = v3
	goto L36
L36:
	;
	v128 = int32(0)
	if v66 == v128 {
		v161 = v128
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return v161
L38:
	;
	if v126 != v66 {
		v161 = v128
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v132 = int32(0)
	if v66 == v132 {
		v156 = v132
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v161 = base.B2i32(v156 == int32(0))
	goto L37
L41:
	;
	goto L40
L42:
	;
	v137 = v67
	v138 = v127
	v139 = v66
	goto L43
L43:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if v143 == v144 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v156 = v143 - v144
	goto L41
L45:
	;
	v146 = int32(1)
	v151 = v139 - v146
	if v151 != 0 {
		v137 = v137 + v146
		v138 = v138 + v146
		v139 = v151
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	goto L44
L48:
	;
	v156 = v132
	goto L41
}
func F__ZNK7SEL_ARG7is_sameEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v9 != v10 {
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		if v14 != v15 {
			return int32(0)
		} else {
			if v9 != int32(3) {
				v126 = int32(1)
				return v126
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				v25 = v23 & int32(3)
				if v25 != 0 {
					if v25 == v22&int32(3) {
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
						v83 = v81 & int32(3)
						if v83 != 0 {
							return base.B2i32(v83 == v80&int32(3))
						} else {
							if v80&int32(3) != 0 {
								return int32(0)
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
								if v95 != 0 {
									v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
									v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
									if v96 != v97 {
										return int32(0)
									} else {
										if v96 != 0 {
											v116 = int32(12)
											v117 = v80 & v116
											v119 = v81 & v116
											if v119 != 0 {
												return base.B2i32(v117 == v119)
											} else {
												v126 = base.B2i32(v117 == int32(0))
												return v126
											}
										} else {
											v101 = int32(1)
											v105 = v92 + v101
											v107 = v93 + v101
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
											v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												if v111 != 0 {
													v126 = int32(0)
													return v126
												} else {
													v116 = int32(12)
													v117 = v80 & v116
													v119 = v81 & v116
													if v119 != 0 {
														return base.B2i32(v117 == v119)
													} else {
														v126 = base.B2i32(v117 == int32(0))
														return v126
													}
												}
											}
										}
									}
								} else {
									v105 = v92
									v107 = v93
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
									v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										if v111 != 0 {
											v126 = int32(0)
											return v126
										} else {
											v116 = int32(12)
											v117 = v80 & v116
											v119 = v81 & v116
											if v119 != 0 {
												return base.B2i32(v117 == v119)
											} else {
												v126 = base.B2i32(v117 == int32(0))
												return v126
											}
										}
									}
								}
							}
						}
					} else {
						return int32(0)
					}
				} else {
					if v22&int32(3) != 0 {
						return int32(0)
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
						if v38 != 0 {
							v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
							if v39 != v40 {
								return int32(0)
							} else {
								if v39 != 0 {
									v64 = int32(12)
									v65 = v22 & v64
									v67 = v23 & v64
									if v67 != 0 {
										if v67 == v65 {
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											v83 = v81 & int32(3)
											if v83 != 0 {
												return base.B2i32(v83 == v80&int32(3))
											} else {
												if v80&int32(3) != 0 {
													return int32(0)
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
													if v95 != 0 {
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
														if v96 != v97 {
															return int32(0)
														} else {
															if v96 != 0 {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															} else {
																v101 = int32(1)
																v105 = v92 + v101
																v107 = v93 + v101
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													} else {
														v105 = v92
														v107 = v93
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
														v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															return int32(0)
														} else {
															if v111 != 0 {
																v126 = int32(0)
																return v126
															} else {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															}
														}
													}
												}
											}
										} else {
											return int32(0)
										}
									} else {
										if v65 == int32(0) {
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											v83 = v81 & int32(3)
											if v83 != 0 {
												return base.B2i32(v83 == v80&int32(3))
											} else {
												if v80&int32(3) != 0 {
													return int32(0)
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
													if v95 != 0 {
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
														if v96 != v97 {
															return int32(0)
														} else {
															if v96 != 0 {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															} else {
																v101 = int32(1)
																v105 = v92 + v101
																v107 = v93 + v101
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													} else {
														v105 = v92
														v107 = v93
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
														v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															return int32(0)
														} else {
															if v111 != 0 {
																v126 = int32(0)
																return v126
															} else {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															}
														}
													}
												}
											}
										} else {
											return int32(0)
										}
									}
								} else {
									v44 = int32(1)
									v48 = v35 + v44
									v49 = v36 + v44
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v37, v49, v48)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										if v53 == int32(0) {
											v64 = int32(12)
											v65 = v22 & v64
											v67 = v23 & v64
											if v67 != 0 {
												if v67 == v65 {
													v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
													v83 = v81 & int32(3)
													if v83 != 0 {
														return base.B2i32(v83 == v80&int32(3))
													} else {
														if v80&int32(3) != 0 {
															return int32(0)
														} else {
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
															v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
															if v95 != 0 {
																v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
																v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
																if v96 != v97 {
																	return int32(0)
																} else {
																	if v96 != 0 {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	} else {
																		v101 = int32(1)
																		v105 = v92 + v101
																		v107 = v93 + v101
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																		v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			if v111 != 0 {
																				v126 = int32(0)
																				return v126
																			} else {
																				v116 = int32(12)
																				v117 = v80 & v116
																				v119 = v81 & v116
																				if v119 != 0 {
																					return base.B2i32(v117 == v119)
																				} else {
																					v126 = base.B2i32(v117 == int32(0))
																					return v126
																				}
																			}
																		}
																	}
																}
															} else {
																v105 = v92
																v107 = v93
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													}
												} else {
													return int32(0)
												}
											} else {
												if v65 == int32(0) {
													v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
													v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
													v83 = v81 & int32(3)
													if v83 != 0 {
														return base.B2i32(v83 == v80&int32(3))
													} else {
														if v80&int32(3) != 0 {
															return int32(0)
														} else {
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
															v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
															if v95 != 0 {
																v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
																v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
																if v96 != v97 {
																	return int32(0)
																} else {
																	if v96 != 0 {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	} else {
																		v101 = int32(1)
																		v105 = v92 + v101
																		v107 = v93 + v101
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																		v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																		mBase = m.M
																		v112 = m.ExcPending
																		if v112 != 0 {
																			return int32(0)
																		} else {
																			if v111 != 0 {
																				v126 = int32(0)
																				return v126
																			} else {
																				v116 = int32(12)
																				v117 = v80 & v116
																				v119 = v81 & v116
																				if v119 != 0 {
																					return base.B2i32(v117 == v119)
																				} else {
																					v126 = base.B2i32(v117 == int32(0))
																					return v126
																				}
																			}
																		}
																	}
																}
															} else {
																v105 = v92
																v107 = v93
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													}
												} else {
													return int32(0)
												}
											}
										} else {
											return int32(0)
										}
									}
								}
							}
						} else {
							v48 = v35
							v49 = v36
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
							v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v37, v49, v48)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								if v53 == int32(0) {
									v64 = int32(12)
									v65 = v22 & v64
									v67 = v23 & v64
									if v67 != 0 {
										if v67 == v65 {
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											v83 = v81 & int32(3)
											if v83 != 0 {
												return base.B2i32(v83 == v80&int32(3))
											} else {
												if v80&int32(3) != 0 {
													return int32(0)
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
													if v95 != 0 {
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
														if v96 != v97 {
															return int32(0)
														} else {
															if v96 != 0 {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															} else {
																v101 = int32(1)
																v105 = v92 + v101
																v107 = v93 + v101
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													} else {
														v105 = v92
														v107 = v93
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
														v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															return int32(0)
														} else {
															if v111 != 0 {
																v126 = int32(0)
																return v126
															} else {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															}
														}
													}
												}
											}
										} else {
											return int32(0)
										}
									} else {
										if v65 == int32(0) {
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
											v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
											v83 = v81 & int32(3)
											if v83 != 0 {
												return base.B2i32(v83 == v80&int32(3))
											} else {
												if v80&int32(3) != 0 {
													return int32(0)
												} else {
													v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
													if v95 != 0 {
														v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
														if v96 != v97 {
															return int32(0)
														} else {
															if v96 != 0 {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															} else {
																v101 = int32(1)
																v105 = v92 + v101
																v107 = v93 + v101
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
																v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
																mBase = m.M
																v112 = m.ExcPending
																if v112 != 0 {
																	return int32(0)
																} else {
																	if v111 != 0 {
																		v126 = int32(0)
																		return v126
																	} else {
																		v116 = int32(12)
																		v117 = v80 & v116
																		v119 = v81 & v116
																		if v119 != 0 {
																			return base.B2i32(v117 == v119)
																		} else {
																			v126 = base.B2i32(v117 == int32(0))
																			return v126
																		}
																	}
																}
															}
														}
													} else {
														v105 = v92
														v107 = v93
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 284, 4)))
														v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v94, v107, v105)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															return int32(0)
														} else {
															if v111 != 0 {
																v126 = int32(0)
																return v126
															} else {
																v116 = int32(12)
																v117 = v80 & v116
																v119 = v81 & v116
																if v119 != 0 {
																	return base.B2i32(v117 == v119)
																} else {
																	v126 = base.B2i32(v117 == int32(0))
																	return v126
																}
															}
														}
													}
												}
											}
										} else {
											return int32(0)
										}
									}
								} else {
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK7handler6ha_thdEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v2 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 32, 4)))
		if v3 != 0 {
			v9 = v3
		} else {
			v5 = m.G1
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
			v9 = v8
		}
	} else {
		v5 = m.G1
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
		v9 = v8
	}
	return v9
}
func F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v4 = v2 & int32(16384)
	if v4 != 0 {
		v6 = int32(0)
		F_my_error(m, int32(4105), v6, v6)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v4 != int32(0))
		}
	} else {
		return base.B2i32(v4 != int32(0))
	}
}
func F__ZNK7sys_var7charsetEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	return v4
}
func F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, v3, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZNK9my_var_sp19check_assignabilityEP3THDRK4ListI4ItemEPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	v5 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v5)
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v8 == v7 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v21 = v14 ^ int32(1)
			return v21
		}
	} else {
		v21 = v7
		return v21
	}
}
func F__ZNKSt20bad_array_new_length4whatEv(m *base.Module, l0 int32) int32 {
	return int32(8589921)
}
