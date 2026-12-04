package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg12keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v54 float64
	_ = v54
	var v58 int32
	_ = v58
	var v61 float64
	_ = v61
	var v62 int32
	_ = v62
	var v66 float64
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 float64
	_ = v76
	var v80 float64
	_ = v80
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	if v10 == int32(0) {
		v47 = l5
		v50 = int64(0)
	} else {
		if l5 == int64(0) {
			v15 = int64(1)
			if base.Ui64(l4) <= base.Ui64(v15) {
				v47 = v15
				v50 = base.I64_extend_i32_u(int32(base.Ui32(v10+int32(4095)) >> (uint(int32(12)) % 32)))
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v24 = F__ZN5TABLE18key_storage_lengthEj(m, v23, l2)
				mBase = m.M
				v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4))))
				v32 = base.I64_div_u_s(l4*base.I64_extend_i32_u(v24), int64(3))
				v38 = base.I64_div_u_s(v28+v32<<(uint(int64(2))%64)-int64(1), v28)
				v39 = base.I64_extend_i32_u(l3-int32(1)) + v38
				v47 = v39
				v50 = int64(base.Ui64(v39*v28) >> (uint(int64(12)) % 64))
			}
		} else {
			v47 = l5
			v50 = int64(base.Ui64(l5*base.I64_extend_i32_u(v10)) >> (uint(int64(12)) % 64))
		}
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_convert_i64_u(v50)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v54, base.F64_convert_i64_u(v47))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1240, 4)))
	if l5 == int64(0) {
		v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_mul(v61, base.F64_convert_i32_u(v62))
		v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v66, base.F64_convert_i32_u(v67))
	} else {
	}
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
	if v71 != 0 {
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
		v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 32, 8)))
		v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_u(v71-int32(1)), base.F64_mul(v76, base.F64_convert_i32_u(l3))), v80)
	} else {
	}
	return
}
func F__ZN12ha_myisammrg15delete_all_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	if v5 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v12 = v5
	goto L5
L4:
	;
	return v14
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = F_mi_delete_all_rows(m, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v14 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v19 = v12 + int32(16)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v19 != v21 {
		v12 = v19
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN12ha_myisammrg19index_read_last_mapEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v8 = F_myrg_rkey(m, v5, l1, v6, l2, l3, int32(6))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN12ha_myisammrg4infoEj(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v171 int64
	_ = v171
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v241 int32
	_ = v241
	var v256 int32
	_ = v256
	var v260 int64
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v356 int32
	_ = v356
	var v360 int64
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	v3 = int32(0)
	v8 = int64(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v16 = v10 + int32(-56)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v21 == v3 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		if v24 != v26 {
			v28 = v24
		} else {
			v28 = int32(0)
		}
		v34 = v28
		v35 = int64(4294967295)
	} else {
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 224, 8)))
		v34 = v21
		v35 = v30 + v32
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v35
	if l1 != int32(1) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(0)
		v41, v41__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v14, int32(16), v41, v41__h)
		v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 69, 1))))
		if v44 == int32(0) {
			v113 = v8
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			if v47 != v48 {
				v53 = v47
				v58 = v8
				for {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(8))), 0, 8))) = v58
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
					v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 64, 8)))
					v66 = v62 + v65
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = v66
					v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 8)))
					v72 = v68 + v71
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v72
					v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v74 + v77
					v81 = v53 + int32(16)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					if v81 != v82 {
						v53 = v81
						v58 = v66
						continue
					} else {
						break
					}
					break
				}
				v91 = v72
			} else {
				v91 = v8
			}
			if v34 == int32(0) {
				v113 = v91
			} else {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v96
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 272, 8)))
				v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = v99 + v100
				v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(16))), 0, 8)))
				v113 = v105
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v113
		v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v116
		v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = v118
		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v120
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v122
		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v124
	} else {
	}
	base.Simd_p_fx684(m, v12, l0)
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 644, 4)))
	if v143 <= v141 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = int32(64)
	} else {
	}
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v150 = v148 + int32(376)
	v151 = int32(64)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 644, 4)))
	if base.Ui32(v151) <= base.Ui32(v152) {
		v155 = v151
	} else {
		v155 = v152
	}
	v157 = int32(base.Ui32(v155) >> (uint(int32(6)) % 32))
	if v157 == int32(0) {
		if v152 != 0 {
			v171 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v157<<(uint(int32(3))%32))), 0, 8))) = v171<<(uint(base.I64_extend_i32_u(v155))%64) ^ v171
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = int64(0)
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = int64(-1)
		if v155&int32(63) == int32(0) {
		} else {
			v171 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v157<<(uint(int32(3))%32))), 0, 8))) = v171<<(uint(base.I64_extend_i32_u(v155))%64) ^ v171
		}
	}
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = int64(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544308, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v184
	if l1&int32(8) == int32(0) {
	} else {
		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 652, 4)))
		if v192 == int32(0) {
		} else {
			v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4)))
			if v195 == int32(0) {
			} else {
				v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 60, 4)))
				if base.Ui32(v199) < base.Ui32(v192) {
					v201 = v199
				} else {
					v201 = v192
				}
				v203 = v201 << (uint(int32(2)) % 32)
				if v203 == int32(0) {
				} else {
					v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 112, 4)))
					v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 80, 4)))
					base.MemoryCopy(m, v207, v195, v203)
				}
			}
		}
	}
	if l1&int32(32) != 0 {
		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v215
		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
		v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
		switch v218 - int32(1) {
		case 0:
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v219)
		case 1:
			v371 = base.I32_wrap_i64(v219)
			v372 = int32(8)
			v378 = v371<<(uint(v372)%32) | int32(base.Ui32(v371&int32(65280))>>(uint(v372)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v378)
		case 2:
			v360 = int64(base.Ui64(v219) >> (uint(int64(16)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v360)
			v362 = base.I32_wrap_i64(v219)
			v363 = int32(8)
			v369 = v362<<(uint(v363)%32) | int32(base.Ui32(v362&int32(65280))>>(uint(v363)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 1, 2))) = uint16(v369)
		case 3:
			v342 = base.I32_wrap_i64(v219)
			v356 = int32(0)
			__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v342) >> (uint(int32(24)) % 32)))
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v342)>>(uint(int32(16))%32)))
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v342)>>(uint(int32(8))%32)))
			__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v342)
			base.Simd_p_v128_store32_lane(m, v217, v356, v356, __sv1, __sv1__h)
		case 4:
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v219)
			v326 = base.I32_wrap_i64(v219)
			v339 = int32(0)
			__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v219) >> (uint(int64(32)) % 64))))
			__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v326)>>(uint(int32(24))%32)))
			__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v326)>>(uint(int32(16))%32)))
			__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v326)>>(uint(int32(8))%32)))
			base.Simd_p_v128_store32_lane(m, v217, v339, v339, __sv5, __sv5__h)
		case 5:
			v292 = base.I32_wrap_i64(v219)
			v293 = int32(8)
			v299 = v292<<(uint(v293)%32) | int32(base.Ui32(v292&int32(65280))>>(uint(v293)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 2))) = uint16(v299)
			v318 = int32(0)
			__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v219) >> (uint(int64(40)) % 64))))
			__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(32))%64))))
			__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v292)>>(uint(int32(24))%32)))
			__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v292)>>(uint(int32(16))%32)))
			base.Simd_p_v128_store32_lane(m, v217, v318, v318, __sv9, __sv9__h)
		case 6:
			v260 = int64(base.Ui64(v219) >> (uint(int64(16)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v260)
			v262 = base.I32_wrap_i64(v219)
			v263 = int32(8)
			v269 = v262<<(uint(v263)%32) | int32(base.Ui32(v262&int32(65280))>>(uint(v263)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 5, 2))) = uint16(v269)
			v289 = int32(0)
			__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v219) >> (uint(int64(48)) % 64))))
			__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(40))%64))))
			__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(32))%64))))
			__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v262)>>(uint(int32(24))%32)))
			base.Simd_p_v128_store32_lane(m, v217, v289, v289, __sv13, __sv13__h)
		case 7:
			v241 = base.I32_wrap_i64(v219)
			v256 = int32(0)
			__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v219) >> (uint(int64(56)) % 64))))
			__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(48))%64))))
			__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(40))%64))))
			__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v219)>>(uint(int64(32))%64))))
			__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v241)>>(uint(int32(24))%32)))
			__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v241)>>(uint(int32(16))%32)))
			__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v241)>>(uint(int32(8))%32)))
			__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v241)
			base.Simd_p_v128_store64_lane(m, v217, v256, v256, __sv17, __sv17__h)
		default:
		}
	} else {
	}
	m.G0 = v12 - int32(-64)
	return int32(0)
}
func F__ZN12ha_myisammrg5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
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
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 727, 1))))
	if v11 != 0 {
		v20 = int32(1)
	} else {
		v12 = int32(0)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 432, 4)))
		if v13 == v12 {
			v20 = v12
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(36))), 0, 4)))
			v20 = v18
		}
	}
	v21 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v10, l2, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 == int32(0) {
			return int32(0)
		} else {
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1244, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v38 = F_alloc_root(m, l2, (v31<<(uint(v29)%32)+int32(14))&int32(-16))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 124, 4))) = v38
				if v38 == int32(0) {
					F_free_root(m, v21+int32(1248), int32(0))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v105 = int32(0)
						return v105
					}
				} else {
					v55 = int32(0)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 476, 4)))
					v61 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v21, v56, l1, v57, int32(2), v55, v55)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						if v61 != 0 {
							F_free_root(m, v21+int32(1248), int32(0))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v105 = v55
								return v105
							}
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
							if base.Ui32(v75) < base.Ui32(v76) {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1240, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v82 = v75
								v84 = v79
								for {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v88
									v90 = int32(16)
									v93 = v82 + v90
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
									if base.Ui32(v93) < base.Ui32(v95) {
										v82 = v93
										v84 = v84 + v90
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v105 = v21
							return v105
						}
					}
				}
			}
		}
	}
}
func F__ZN12ha_myisammrg7recordsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = int64(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
	if v5 != v6 {
		v9 = v3
		v10 = v5
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
			v14 = v13 + v9
			v16 = v10 + int32(16)
			if v16 != v6 {
				v9 = v14
				v10 = v16
				continue
			} else {
				break
			}
			break
		}
		v19 = v14
	} else {
		v19 = v3
	}
	return v19
}
func F__ZN12ha_partition10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int64
	_ = v14
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 192, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(base.Ui32(v8)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v14)>>(uint(base.I64_extend_i32_u(v8))%64))&int64(1) == int64(0) {
		return int32(178)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v8<<(uint(int32(2))%32))), 0, 4)))
		v28 = F__ZN7handler13ha_delete_rowEPKh(m, v27, l1)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			return v28
		}
	}
}
func F__ZN12ha_partition10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if base.Ui32(l3+int32(1)) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = l0 + int32(1552)
	goto L3
L2:
	;
	v17 = v10 + int32(192)
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if base.Ui32(v21) <= base.Ui32(v22) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v49) < base.Ui32(v50) {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v25 = int32(0)
	v26 = v21
	goto L8
L6:
	;
	goto L7
L7:
	;
	v49 = int32(-1)
	goto L4
L8:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	if v29 != int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v49 = base.I32_wrap_i64(base.I64_ctz(v29)) + v25
	goto L4
L11:
	;
	goto L12
L12:
	;
	v38 = v26 + int32(8)
	if base.Ui32(v38) <= base.Ui32(v22) {
		v25 = v25 - int32(-64)
		v26 = v38
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v54 = l2
	v56 = v49
	goto L17
L15:
	;
	v143 = l2
	goto L16
L16:
	;
	return v143
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v56<<(uint(int32(2))%32))), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 516, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v63, l1, v54, l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v143 = v66
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	v74 = int32(-1)
	v76 = v56 + int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		v129 = v74
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v138) < base.Ui32(v139) {
		v54 = v66
		v56 = v138
		goto L17
	} else {
		goto L34
	}
L22:
	;
	v138 = v129
	goto L21
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v84 = v79 + int32(base.Ui32(v76)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	v89 = v85 & (int64(-1) << (uint(base.I64_extend_i32_u(v76)) % 64))
	if v89 == int64(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v95 = v84 + int32(8)
	v96 = v76
	goto L27
L25:
	;
	goto L26
L26:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v89)>>(uint(base.I64_extend_i32_u(v76&int32(63)))%64)))&int32(1) != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if base.Ui32(v92) < base.Ui32(v95) {
		v129 = v74
		goto L22
	} else {
		goto L29
	}
L28:
	;
	v138 = base.I32_wrap_i64(base.I64_ctz(v104)) | v103&int32(-64)
	goto L21
L29:
	;
	v103 = v96 - int32(-64)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
	if v104 == int64(0) {
		v95 = v95 + int32(8)
		v96 = v103
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v138 = v76
	goto L21
L32:
	;
	goto L33
L33:
	;
	v129 = base.I32_wrap_i64(base.I64_ctz(v89)) | v76&int32(-64)
	goto L22
L34:
	;
	goto L18
}
func F__ZN12ha_partition12rnd_pos_timeEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v197 float64
	_ = v197
	v4 = int32(0)
	v5, v5__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	base.Simd_p_v128_store(m, l0, v4, v5, v5__h)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v19 = v17 + int32(168)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if base.Ui32(v23) <= base.Ui32(v24) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v27 = v4
	v28 = v23
	goto L5
L3:
	;
	v43 = v4
	goto L4
L4:
	;
	goto L1
L5:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v38 = base.I32_popcnt(base.I32_wrap_i64(v30)) + v27 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))))
	v40 = v28 + int32(8)
	if base.Ui32(v40) <= base.Ui32(v24) {
		v27 = v38
		v28 = v40
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v43 = v38
	goto L4
L7:
	;
	goto L6
L8:
	;
	v46 = base.I64_extend_i32_u(v43)
	v50 = base.I64_div_u_s(l2+v46-int64(1), v46)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v53 = v51 + int32(168)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if base.Ui32(v57) <= base.Ui32(v58) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	m.G0 = v12 + int32(16)
	return
L11:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v85) < base.Ui32(v86) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v61 = int32(0)
	v62 = v57
	goto L15
L13:
	;
	goto L14
L14:
	;
	v85 = int32(-1)
	goto L11
L15:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	if v65 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v85 = base.I32_wrap_i64(base.I64_ctz(v65)) + v61
	goto L11
L18:
	;
	goto L19
L19:
	;
	v74 = v62 + int32(8)
	if base.Ui32(v74) <= base.Ui32(v58) {
		v61 = v61 - int32(-64)
		v62 = v74
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v91 = v85
	v92, v92__h = v5, v5__h
	goto L24
L22:
	;
	v197 = float64(0)
	goto L23
L23:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v197
	goto L10
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1296, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v91<<(uint(int32(2))%32))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 80, 4)))
	m.T0[v103].(func(*base.Module, int32, int32, int64))(m, v12, v101, v50)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.Simd_p_f64x2_extract_lane(v108, v108__h, int32(1))
	v197 = base.Simd_p_f64x2_extract_lane(v108, v108__h, int32(0))
	goto L23
L26:
	;
	return
L27:
	;
	v108, v108__h = base.Simd_p_fx653(m, v12, v92, v92__h)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v111 = v109 + int32(168)
	v116 = int32(-1)
	v118 = v91 + int32(1)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	if base.Ui32(v119) <= base.Ui32(v118) {
		v171 = v116
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1404, 4)))
	if base.Ui32(v180) < base.Ui32(v181) {
		v91 = v180
		v92, v92__h = v108, v108__h
		goto L24
	} else {
		goto L41
	}
L29:
	;
	v180 = v171
	goto L28
L30:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v126 = v121 + int32(base.Ui32(v118)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	v131 = v127 & (int64(-1) << (uint(base.I64_extend_i32_u(v118)) % 64))
	if v131 == int64(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	v137 = v126 + int32(8)
	v138 = v118
	goto L34
L32:
	;
	goto L33
L33:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v131)>>(uint(base.I64_extend_i32_u(v118&int32(63)))%64)))&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if base.Ui32(v134) < base.Ui32(v137) {
		v171 = v116
		goto L29
	} else {
		goto L36
	}
L35:
	;
	v180 = base.I32_wrap_i64(base.I64_ctz(v146)) | v145&int32(-64)
	goto L28
L36:
	;
	v145 = v138 - int32(-64)
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
	if v146 == int64(0) {
		v137 = v137 + int32(8)
		v138 = v145
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v180 = v118
	goto L28
L39:
	;
	goto L40
L40:
	;
	v171 = base.I32_wrap_i64(base.I64_ctz(v131)) | v118&int32(-64)
	goto L29
L41:
	;
	goto L25
}
func F__ZN12ha_partition14enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = v6
	v16 = v5 + int32(4)
	goto L5
L4:
	;
	return v17
L5:
	;
	v17 = F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m, v13, l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v17 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v21 != 0 {
		v13 = v21
		v16 = v16 + int32(4)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN12ha_partition15disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = v6
	v16 = v5 + int32(4)
	goto L5
L4:
	;
	return v17
L5:
	;
	v17 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, v13, l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v17 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v21 != 0 {
		v13 = v21
		v16 = v16 + int32(4)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN12ha_partition15drop_partitionsEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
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
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	v3 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(528)
	m.G0 = v20
	v22 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	if base.Ui32(v24) <= base.Ui32(v22) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = v22
	goto L3
L2:
	;
	v27 = v24
	goto L3
L3:
	;
	v28 = int32(1)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 332, 4)))
	if base.Ui32(v29) <= base.Ui32(v28) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = v28
	goto L6
L5:
	;
	v32 = v29
	goto L6
L6:
	;
	v42 = v3
	v46 = v3
	v47 = v3
	v48 = v23 + int32(16)
	goto L7
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 84, 4)))
	if v56 != int32(2) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	F__Z12ddl_log_syncv(m)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L19
	} else {
		goto L42
	}
L9:
	;
	v175 = v47 + int32(1)
	if v175 != v27 {
		v42 = v161
		v46 = v46 + v29<<(uint(int32(2))%32)
		v47 = v175
		v48 = v54
		goto L7
	} else {
		goto L41
	}
L10:
	;
	v158 = v42
	v161 = v42
	goto L9
L11:
	;
	goto L12
L12:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v59 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 84, 4))) = base.B2i32(v152 != int32(7))
	v158 = v137
	v161 = v137
	goto L9
L14:
	;
	v68 = v42
	v69 = v46
	v70 = v55 + int32(4)
	v78 = v32
	goto L17
L15:
	;
	goto L16
L16:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 4)))
	v116 = F__Z21create_partition_namePcmPKcS1_jb(m, v20, int32(513), l1, v113, int32(0), int32(1))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L19
	} else {
		goto L33
	}
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v89 = F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m, v20, int32(513), l1, v55+int32(56), v85+int32(56), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v137 = v107
	goto L13
L19:
	;
	return int32(0)
L20:
	;
	if v89 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v93 = v89
	goto L23
L22:
	;
	v93 = v68
	goto L23
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v69)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 620, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, v96, v20)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	if v99 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v101 = v99
	goto L27
L26:
	;
	v101 = v93
	goto L27
L27:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v105 = F__Z23ddl_log_increment_phasej(m, v104)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	if v105 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v107 = int32(1)
	goto L31
L30:
	;
	v107 = v101
	goto L31
L31:
	;
	v111 = v78 - int32(1)
	if v111 != 0 {
		v68 = v107
		v69 = v69 + int32(4)
		v70 = v84
		v78 = v111
		goto L17
	} else {
		goto L32
	}
L32:
	;
	goto L18
L33:
	;
	if v116 != 0 {
		v137 = v116
		goto L13
	} else {
		goto L34
	}
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v47<<(uint(int32(2))%32))), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 620, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32) int32)(m, v122, v20)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	if v125 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v127 = v125
	goto L38
L37:
	;
	v127 = v42
	goto L38
L38:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 64, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v130 = F__Z23ddl_log_increment_phasej(m, v129)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L19
	} else {
		goto L39
	}
L39:
	;
	if v130 == int32(0) {
		v137 = v127
		goto L13
	} else {
		goto L40
	}
L40:
	;
	v137 = int32(1)
	goto L13
L41:
	;
	goto L8
L42:
	;
	m.G0 = v20 + int32(528)
	return v158
}
func F__ZN12ha_partition15reset_copy_infoEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v3, v3__h = 0x0, 0x0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = int64(0)
	base.Simd_p_v128_store(m, l0, int32(1040), v3, v3__h)
	base.Simd_p_v128_store(m, l0, int32(1024), v3, v3__h)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v17 = v13
	v18 = v13
	for {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
		v23 = (v18 - v20) >> (uint(int32(2)) % 32)
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(base.Ui32(v23)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
		if base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(base.I64_extend_i32_u(v23))%64))&int64(1)) != 0 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1056, 8))) = int64(0)
			base.Simd_p_v128_store(m, v35, int32(1040), v3, v3__h)
			base.Simd_p_v128_store(m, v35, int32(1024), v3, v3__h)
		} else {
		}
		v43 = int32(4)
		v46 = v17 + v43
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
		if v47 != 0 {
			v17 = v46
			v18 = v18 + v43
			continue
		} else {
			break
		}
		break
	}
	return
}
func F__ZN12ha_partition20check_misplaced_rowsEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v210 int64
	_ = v210
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v298 int64
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int64
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int64
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(3280)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 224, 4)))
	if v18 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(3280)
	return v623
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 336, 4)))
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 76, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	if l1 == v22 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4)))
	if int32(19) < v24 {
		v623 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+l1<<(uint(int32(2))%32))), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 640, 4)))
	v225 = m.T0[v224].(func(*base.Module, int32, int32) int32)(m, v221, int32(1))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L51
	} else {
		goto L52
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v70 = v17 + int32(112)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v82 = int32(63)
	v84 = int32(6)
	v85 = int32(base.Ui32(v81+v82) >> (uint(v84) % 32))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	v90 = int32(base.Ui32(v86+v82) >> (uint(v84) % 32))
	if base.Ui32(v85) < base.Ui32(v90) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v37 = int32(base.Ui32(v29+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v48 = v27
	goto L12
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 340, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	if v50 == int32(0) {
		goto L6
	} else {
		goto L16
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	base.MemoryFill(m, v38, int32(255), v37)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v42 ^ int64(-1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v48 = v46
	goto L12
L16:
	;
	v60 = int32(base.Ui32(v50+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v60 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	base.MemoryFill(m, v61, int32(255), v60)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v65 ^ int64(-1)
	goto L6
L20:
	;
	goto L6
L21:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 8)))
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8)))
	if base.Ui32(v81) < base.Ui32(v86) {
		goto L45
	} else {
		goto L46
	}
L22:
	;
	v92 = v85
	goto L24
L23:
	;
	v92 = v90
	goto L24
L24:
	;
	if base.Ui32(v92) < base.Ui32(int32(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v188 = v80
	v189 = v79
	goto L21
L26:
	;
	goto L27
L27:
	;
	v96 = v79 ^ int32(-1)
	v99 = v79 + v92<<(uint(int32(3))%32)
	v100 = int32(8)
	v101 = v99 - v100
	v103 = v79 + v100
	if base.Ui32(v103) < base.Ui32(v101) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v169 = v159
	v170 = v160
	goto L42
L29:
	;
	v159 = v80
	v160 = v79
	goto L28
L30:
	;
	v105 = v101
	goto L32
L31:
	;
	v105 = v103
	goto L32
L32:
	;
	v106 = v96 + v105
	if base.Ui32(v106) < base.Ui32(int32(152)) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v110 = v99 - int32(8)
	if base.Ui32(v103) < base.Ui32(v110) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v112 = v110
	goto L36
L35:
	;
	v112 = v103
	goto L36
L36:
	;
	v117 = (v112+v96)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v79) < base.Ui32(v80+v117))&base.B2i32(base.Ui32(v80) < base.Ui32(v117+v79)) != 0 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	v123 = int32(3)
	v126 = int32(base.Ui32(v106)>>(uint(v123)%32)) + int32(1)
	v128 = v126 & int32(1073741822)
	v130 = v128 << (uint(v123) % 32)
	v131 = v80 + v130
	v132 = v130 + v79
	v135 = v79
	v136 = v80
	v137 = v128
	goto L38
L38:
	;
	v143 = int32(0)
	base.Simd_p_fx108(m, v135, v136)
	v150 = int32(16)
	v155 = v137 - int32(2)
	if v155 != 0 {
		v135 = v135 + v150
		v136 = v136 + v150
		v137 = v155
		goto L38
	} else {
		goto L40
	}
L39:
	;
	if v128 == v126 {
		v188 = v131
		v189 = v132
		goto L21
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	v159 = v131
	v160 = v132
	goto L28
L42:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v179 | v180
	v183 = int32(8)
	v184 = v169 + v183
	v186 = v170 + v183
	if base.Ui32(v186) < base.Ui32(v101) {
		v169 = v184
		v170 = v186
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v188 = v184
	v189 = v186
	goto L21
L44:
	;
	goto L43
L45:
	;
	v202 = v81
	goto L47
L46:
	;
	v202 = v86
	goto L47
L47:
	;
	v205 = int64(-1)
	if v202&int32(63) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v210 = int64(-1)<<(uint(base.I64_extend_i32_u(v202))%64) ^ v205
	goto L50
L49:
	;
	v210 = v205
	goto L50
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 8))) = v198 | v199&v210
	goto L20
L51:
	;
	return int32(0)
L52:
	;
	v229 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 352, 4))) = v229
	if v225 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v233 = v229
	goto L55
L54:
	;
	v233 = int32(2)
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 404, 4))) = v233
	if v225 != 0 {
		v623 = v225
		goto L1
	} else {
		goto L56
	}
L56:
	;
	if l2 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605+l1<<(uint(int32(2))%32))), 0, 4)))
	v610 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 352, 4))) = v610
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 404, 4))) = v610
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 644, 4)))
	v616 = m.T0[v615].(func(*base.Module, int32) int32)(m, v609)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L51
	} else {
		goto L171
	}
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	v290 = l1 << (uint(int32(2)) % 32)
	v298 = int64(0)
	goto L81
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+l1<<(uint(int32(2))%32))), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 36, 4)))
	v256 = F__ZN7handler11ha_rnd_nextEPh(m, v253, v255)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L51
	} else {
		goto L63
	}
L62:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v271 != 0 {
		goto L73
	} else {
		goto L74
	}
L63:
	;
	if v256 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	if v256 != int32(137) {
		v597 = v256
		goto L57
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 64, 4)))
	v267 = m.T0[v266].(func(*base.Module, int32, int32, int32) int32)(m, v261, v15+int32(3276), v15+int32(3264))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L51
	} else {
		goto L68
	}
L67:
	;
	v597 = int32(0)
	goto L57
L68:
	;
	if v267 != 0 {
		v597 = v267
		goto L57
	} else {
		goto L69
	}
L69:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	if v269 == l1 {
		goto L61
	} else {
		goto L70
	}
L70:
	;
	goto L62
L71:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 344, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v286 = F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m, v275, int32(512), int32(1), v279, v280+int32(164), int32(16071704), int32(8422289), int32(0))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L51
	} else {
		goto L77
	}
L72:
	;
	goto L71
L73:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 32, 4)))
	if v272 != 0 {
		v275 = v272
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v274 = F__current_thd(m)
	mBase = m.M
	v275 = v274
	goto L72
L76:
	;
	goto L75
L77:
	;
	v597 = int32(-10)
	goto L57
L78:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))))
	if v579 != int32(1) {
		v597 = v341
		goto L57
	} else {
		goto L165
	}
L79:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v559 != 0 {
		goto L160
	} else {
		goto L161
	}
L80:
	;
	v419 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v419
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v422
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 2))) = uint16(v419)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8))) = int64(13606456393728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v15 + int32(96)
	goto L114
L81:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v290)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 36, 4)))
	v308 = F__ZN7handler11ha_rnd_nextEPh(m, v305, v307)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L51
	} else {
		goto L83
	}
L82:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v346<<(uint(int32(2))%32))), 0, 4)))
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 16, 8)))
	if v351&int64(281474976710657) == int64(0) {
		goto L96
	} else {
		goto L97
	}
L83:
	;
	if v308 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	if v308 != int32(137) {
		v597 = v308
		goto L57
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 64, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32, int32, int32) int32)(m, v315, v15+int32(3276), v15+int32(3264))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L51
	} else {
		goto L89
	}
L87:
	;
	if v298 != int64(0) {
		goto L79
	} else {
		goto L88
	}
L88:
	;
	v597 = int32(0)
	goto L57
L89:
	;
	if v321 != 0 {
		v597 = v321
		goto L57
	} else {
		goto L90
	}
L90:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	if v323 == l1 {
		goto L81
	} else {
		goto L91
	}
L91:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+v323<<(uint(int32(2))%32))), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 36, 4)))
	v332 = F__ZN7handler12ha_write_rowEPKh(m, v329, v331)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L51
	} else {
		goto L92
	}
L92:
	;
	if v332 != 0 {
		goto L80
	} else {
		goto L93
	}
L93:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+v290)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 36, 4)))
	v341 = F__ZN7handler13ha_delete_rowEPKh(m, v338, v340)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L51
	} else {
		goto L94
	}
L94:
	;
	if v341 == int32(0) {
		v298 = v298 + int64(1)
		goto L81
	} else {
		goto L95
	}
L95:
	;
	goto L82
L96:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 112, 4)))
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 10, 1))))
	if v357&int32(1) == int32(0) {
		v597 = v341
		goto L57
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v362 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v362
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v367
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 2))) = uint16(v362)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8))) = int64(13606456393728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v15 + int32(96)
	goto L100
L99:
	;
	goto L98
L100:
	;
	F__ZN12ha_partition17append_row_to_strER6String(m, l0, v15+int32(72))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v400 = int32(m.ExcTag)
	v401 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))))
	if v404 == int32(1) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 352, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	v388 = F__ZN13Binary_string10c_ptr_safeEv(m, v15+int32(76))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(16))), 0, 4))) = v388
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v382
	F__Z15sql_print_errorPKcz(m, int32(8518783), v15)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L78
L106:
	;
	v407 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))) = uint8(v407)
	goto L109
L107:
	;
	goto L108
L108:
	;
	{
		m.ExcTag = uint32(v400)
		m.ExcVals[0] = uint64(v401)
		m.ExcPending = 1
	}
	goto L51
L109:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	F_my_free(m, v409)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L108
L111:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L51
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	if v332 == int32(121) {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))))
	if v545 != int32(1) {
		v597 = v440
		goto L57
	} else {
		goto L152
	}
L116:
	;
	v526 = int32(m.ExcTag)
	v527 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))))
	if v530 == int32(1) {
		goto L144
	} else {
		goto L145
	}
L117:
	;
	v438 = F__ZN6String6appendEPKcm(m, v15+int32(72), int32(8947300), int32(57))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	v440 = v332
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(0)
	F__ZN12ha_partition17append_row_to_strER6String(m, l0, v15+int32(72))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L116
	} else {
		goto L121
	}
L120:
	;
	v440 = int32(-3)
	goto L119
L121:
	;
	v448 = v15 + int32(76)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+v450<<(uint(int32(2))%32))), 0, 4)))
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 16, 8)))
	if v455&int64(281474976710657) == int64(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v481 != 0 {
		goto L131
	} else {
		goto L132
	}
L123:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 112, 4)))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 10, 1))))
	if v461&int32(1) == int32(0) {
		goto L122
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 352, 4)))
	v469 = F__ZN13Binary_string10c_ptr_safeEv(m, v448)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L116
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v468
	F__Z15sql_print_errorPKcz(m, int32(8518956), v15+int32(48))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L116
	} else {
		goto L128
	}
L128:
	;
	goto L122
L129:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 344, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3276, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	if v491 != 0 {
		goto L137
	} else {
		goto L138
	}
L130:
	;
	goto L129
L131:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 32, 4)))
	if v482 != 0 {
		v485 = v482
		goto L130
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v484 = F__current_thd(m)
	mBase = m.M
	v485 = v484
	goto L130
L134:
	;
	goto L133
L135:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v504
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v490
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = l1
	v516 = F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m, v485, int32(512), int32(1), v488, v486+int32(164), int32(16071712), int32(8519029), v15+int32(32))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L116
	} else {
		goto L143
	}
L136:
	;
	v501 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v499)), 0, 1))) = uint8(v501)
	goto L135
L137:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
	if base.Ui32(v489) < base.Ui32(v492) {
		v499 = v491
		goto L136
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v496 = F__ZN13Binary_string11realloc_rawEm(m, v448, v489+int32(1))
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L116
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	if v496 != 0 {
		goto L135
	} else {
		goto L142
	}
L142:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	v499 = v498
	goto L136
L143:
	;
	goto L115
L144:
	;
	v533 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))) = uint8(v533)
	goto L147
L145:
	;
	goto L146
L146:
	;
	{
		m.ExcTag = uint32(v526)
		m.ExcVals[0] = uint64(v527)
		m.ExcPending = 1
	}
	goto L51
L147:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	F_my_free(m, v535)
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L146
L149:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L51
	} else {
		goto L151
	}
L150:
	;
	goto L148
L151:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L152:
	;
	v548 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))) = uint8(v548)
	goto L153
L153:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	F_my_free(m, v550)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L51
	} else {
		goto L157
	}
L156:
	;
	v597 = v440
	goto L57
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 344, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 8))) = v298
	v568 = int32(0)
	v577 = F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m, v563, int32(512), v568, v565, v566+int32(164), int32(16071712), int32(8458804), v15-int32(-64))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L51
	} else {
		goto L164
	}
L159:
	;
	goto L158
L160:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 32, 4)))
	if v560 != 0 {
		v563 = v560
		goto L159
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v562 = F__current_thd(m)
	mBase = m.M
	v563 = v562
	goto L159
L163:
	;
	goto L162
L164:
	;
	v597 = v568
	goto L57
L165:
	;
	v582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 1))) = uint8(v582)
	goto L166
L166:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	F_my_free(m, v584)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v597 = v341
	goto L57
L168:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L51
	} else {
		goto L170
	}
L169:
	;
	goto L167
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	if v597 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v618 = v597
	goto L174
L173:
	;
	v618 = v616
	goto L174
L174:
	;
	v623 = v618
	goto L1
}
func F__ZN12ha_partition22cancel_pushed_idx_condEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v11 = v9 + int32(168)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if base.Ui32(v15) <= base.Ui32(v16) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(v43) < base.Ui32(v8) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v19 = int32(0)
	v20 = v15
	goto L5
L3:
	;
	goto L4
L4:
	;
	v43 = int32(-1)
	goto L1
L5:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	if v23 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v43 = base.I32_wrap_i64(base.I64_ctz(v23)) + v19
	goto L1
L8:
	;
	goto L9
L9:
	;
	v32 = v20 + int32(8)
	if base.Ui32(v32) <= base.Ui32(v16) {
		v19 = v19 - int32(-64)
		v20 = v32
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v46 = v43
	goto L14
L12:
	;
	goto L13
L13:
	;
	v135 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v135)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 8))) = int64(274877906944)
	return
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v46<<(uint(int32(2))%32))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 556, 4)))
	m.T0[v56].(func(*base.Module, int32))(m, v54)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return
L17:
	;
	v63 = int32(-1)
	v65 = v46 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if base.Ui32(v66) <= base.Ui32(v65) {
		v118 = v63
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if base.Ui32(v127) < base.Ui32(v8) {
		v46 = v127
		goto L14
	} else {
		goto L31
	}
L19:
	;
	v127 = v118
	goto L18
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v73 = v68 + int32(base.Ui32(v65)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
	v78 = v74 & (int64(-1) << (uint(base.I64_extend_i32_u(v65)) % 64))
	if v78 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v84 = v73 + int32(8)
	v85 = v65
	goto L24
L22:
	;
	goto L23
L23:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(base.I64_extend_i32_u(v65&int32(63)))%64)))&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v81) < base.Ui32(v84) {
		v118 = v63
		goto L19
	} else {
		goto L26
	}
L25:
	;
	v127 = base.I32_wrap_i64(base.I64_ctz(v93)) | v92&int32(-64)
	goto L18
L26:
	;
	v92 = v85 - int32(-64)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	if v93 == int64(0) {
		v84 = v84 + int32(8)
		v85 = v92
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v127 = v65
	goto L18
L29:
	;
	goto L30
L30:
	;
	v118 = base.I32_wrap_i64(base.I64_ctz(v78)) | v65&int32(-64)
	goto L19
L31:
	;
	goto L15
}
func F__ZN12ha_partition22set_partitions_to_openEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1652, 4))) = l1
	return
}
func F__ZN12ha_partition26get_dynamic_partition_infoEP15PARTITION_STATSj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+l2<<(uint(int32(2))%32))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, v8, int32(150))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 208, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v16
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v18
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v20
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v22
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v24
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v26
		v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v28
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 232, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v30
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 224, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v32
		v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 244, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v34
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 248, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 1))) = uint8(v36)
		return
	}
}
func F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l4 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	goto L1
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
	if v12 != 0 {
		v15 = v12
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v14 = F__current_thd(m)
	mBase = m.M
	v15 = v14
	goto L2
L6:
	;
	goto L5
L7:
	;
	m.G0 = v9 + int32(16)
	return v77
L8:
	;
	v77 = int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 408, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 400, 8))) = v23
	v25 = int32(1)
	v29 = F_strlen(m, l2)
	mBase = m.M
	v36 = v29 + v25
	goto L13
L11:
	;
	v50 = v48 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v50
	v52 = F_strlen(m, v50)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 4)))
	if v54 != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v38 = int32(0)
	if v36 == v38 {
		v48 = v38
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v48 = v43
	goto L12
L15:
	;
	v42 = v36 - int32(1)
	v43 = v42 + l2
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v44 != int32(47) {
		v36 = v42
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v59 = F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m, v15, l4+int32(76), v9+int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 72, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	return int32(0)
L21:
	;
	if v59 != 0 {
		v77 = v25
		goto L7
	} else {
		goto L22
	}
L22:
	;
	goto L19
L23:
	;
	v68 = F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m, v15, l4+int32(72), v9+int32(8))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L20
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 176, 4))) = v74
	v77 = int32(0)
	goto L7
L26:
	;
	if v68 != 0 {
		v77 = v25
		goto L7
	} else {
		goto L27
	}
L27:
	;
	goto L25
}
func F__ZN12ha_partition28create_partitioning_metadataEPKcS1_16chf_create_flagsb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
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
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	v7 = m.G0
	v9 = v7 - int32(1056)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v11 == int32(0) {
		v14 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v14)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v19 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
			if v20 != 0 {
				v23 = v20
			} else {
				v22 = F__current_thd(m)
				mBase = m.M
				v23 = v22
			}
		} else {
			v22 = F__current_thd(m)
			mBase = m.M
			v23 = v22
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v28 = v23 + v25<<(uint(int32(5))%32)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7560, 4)))
		if v29 == int32(0) {
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v32 != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 552, 4)))
				if v33 != 0 {
					v39 = v24
				} else {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))))
					v36 = v34 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))) = uint8(v36)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v39 = v38
				}
			} else {
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))))
				v36 = v34 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))) = uint8(v36)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v39 = v38
			}
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 10, 1))))
			if v40&int32(1) == int32(0) {
			} else {
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))))
				v47 = v45 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 7564, 1))) = uint8(v47)
			}
		}
	} else {
	}
	v51 = int32(1)
	if base.Ui32(l3-v51) <= base.Ui32(v51) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(8536183)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
		v60 = v9 + int32(544)
		v61 = int32(16)
		v65 = m.G0
		v67 = v65 - v61
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = v9 + v61
		if l1 != 0 {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
			v70 = v60
			v71 = l1
			v72 = v69
			for {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v75)
				if v75 != 0 {
					v77 = int32(1)
					v70 = v70 + v77
					v71 = v71 + v77
					continue
				} else {
				}
				v82 = v72 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = v82
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
				if v84 != 0 {
					v71 = v84
					v72 = v82
					continue
				} else {
					break
				}
				break
			}
			v85 = v70
		} else {
			v85 = v60
		}
		v90 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v90)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8536183)
		v97 = v9 + int32(32)
		v100 = m.G0
		v102 = v100 - int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v9
		if l2 != 0 {
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4)))
			v105 = v97
			v106 = l2
			v107 = v104
			for {
				v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v110)
				if v110 != 0 {
					v112 = int32(1)
					v105 = v105 + v112
					v106 = v106 + v112
					continue
				} else {
				}
				v117 = v107 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v117
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
				if v119 != 0 {
					v106 = v119
					v107 = v117
					continue
				} else {
					break
				}
				break
			}
			v120 = v105
		} else {
			v120 = v97
		}
		v125 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v125)
		if l3 == int32(1) {
			if l4 != 0 {
				v133 = int32(0)
			} else {
				v133 = int32(16)
			}
			v134 = F_my_delete(m, v9+int32(544), v133)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				return int32(0)
			} else {
				if v134 == int32(0) {
					v156 = int32(0)
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
					if v157 == v156 {
						v181 = v156
						m.G0 = v9 + int32(1056)
						return v181
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4)))
						if v162 == int32(0) {
							v181 = v156
							m.G0 = v9 + int32(1056)
							return v181
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
							if v165 == int32(0) {
								v181 = v156
								m.G0 = v9 + int32(1056)
								return v181
							} else {
								v168 = m.T0[v165].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return int32(0)
								} else {
									if v168 == int32(0) {
										v181 = v156
										m.G0 = v9 + int32(1056)
										return v181
									} else {
										v173 = int32(0)
										F_my_error(m, int32(1501), v173, v173)
										mBase = m.M
										v176 = m.ExcPending
										if v176 != 0 {
											return int32(0)
										} else {
											v181 = int32(1)
											m.G0 = v9 + int32(1056)
											return v181
										}
									}
								}
							}
						}
					}
				} else {
					v181 = int32(1)
					m.G0 = v9 + int32(1056)
					return v181
				}
			}
		} else {
			v145 = F_my_rename(m, v9+int32(32), v9+int32(544), int32(16))
			mBase = m.M
			v146 = m.ExcPending
			if v146 != 0 {
				return int32(0)
			} else {
				if v145 != 0 {
					v181 = int32(1)
					m.G0 = v9 + int32(1056)
					return v181
				} else {
					v156 = int32(0)
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
					if v157 == v156 {
						v181 = v156
						m.G0 = v9 + int32(1056)
						return v181
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4)))
						if v162 == int32(0) {
							v181 = v156
							m.G0 = v9 + int32(1056)
							return v181
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
							if v165 == int32(0) {
								v181 = v156
								m.G0 = v9 + int32(1056)
								return v181
							} else {
								v168 = m.T0[v165].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return int32(0)
								} else {
									if v168 == int32(0) {
										v181 = v156
										m.G0 = v9 + int32(1056)
										return v181
									} else {
										v173 = int32(0)
										F_my_error(m, int32(1501), v173, v173)
										mBase = m.M
										v176 = m.ExcPending
										if v176 != 0 {
											return int32(0)
										} else {
											v181 = int32(1)
											m.G0 = v9 + int32(1056)
											return v181
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		if l3 != 0 {
			v156 = int32(0)
			v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
			if v157 == v156 {
				v181 = v156
				m.G0 = v9 + int32(1056)
				return v181
			} else {
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
				v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4)))
				if v162 == int32(0) {
					v181 = v156
					m.G0 = v9 + int32(1056)
					return v181
				} else {
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
					if v165 == int32(0) {
						v181 = v156
						m.G0 = v9 + int32(1056)
						return v181
					} else {
						v168 = m.T0[v165].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
						mBase = m.M
						v169 = m.ExcPending
						if v169 != 0 {
							return int32(0)
						} else {
							if v168 == int32(0) {
								v181 = v156
								m.G0 = v9 + int32(1056)
								return v181
							} else {
								v173 = int32(0)
								F_my_error(m, int32(1501), v173, v173)
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									return int32(0)
								} else {
									v181 = int32(1)
									m.G0 = v9 + int32(1056)
									return v181
								}
							}
						}
					}
				}
			}
		} else {
			v147 = F__ZN12ha_partition19create_handler_fileEPKc(m, l0, l1)
			mBase = m.M
			v148 = m.ExcPending
			if v148 != 0 {
				return int32(0)
			} else {
				if v147 == int32(0) {
					v156 = int32(0)
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
					if v157 == v156 {
						v181 = v156
						m.G0 = v9 + int32(1056)
						return v181
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4)))
						if v162 == int32(0) {
							v181 = v156
							m.G0 = v9 + int32(1056)
							return v181
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
							if v165 == int32(0) {
								v181 = v156
								m.G0 = v9 + int32(1056)
								return v181
							} else {
								v168 = m.T0[v165].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return int32(0)
								} else {
									if v168 == int32(0) {
										v181 = v156
										m.G0 = v9 + int32(1056)
										return v181
									} else {
										v173 = int32(0)
										F_my_error(m, int32(1501), v173, v173)
										mBase = m.M
										v176 = m.ExcPending
										if v176 != 0 {
											return int32(0)
										} else {
											v181 = int32(1)
											m.G0 = v9 + int32(1056)
											return v181
										}
									}
								}
							}
						}
					}
				} else {
					v152 = int32(0)
					F_my_error(m, int32(1501), v152, v152)
					mBase = m.M
					v155 = m.ExcPending
					if v155 != 0 {
						return int32(0)
					} else {
						v181 = int32(1)
						m.G0 = v9 + int32(1056)
						return v181
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition29destroy_record_priority_queueEv(m *base.Module, l0 int32) {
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
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 608, 4)))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	F_delete_queue(m, l0+int32(1352))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L27
	} else {
		goto L44
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v16 = v14 + int32(168)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if base.Ui32(v20) <= base.Ui32(v21) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v49) <= base.Ui32(v48) {
		goto L4
	} else {
		goto L16
	}
L7:
	;
	v24 = int32(0)
	v25 = v20
	goto L10
L8:
	;
	goto L9
L9:
	;
	v48 = int32(-1)
	goto L6
L10:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	if v28 != int64(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v48 = base.I32_wrap_i64(base.I64_ctz(v28)) + v24
	goto L6
L13:
	;
	goto L14
L14:
	;
	v37 = v25 + int32(8)
	if base.Ui32(v37) <= base.Ui32(v21) {
		v24 = v24 - int32(-64)
		v25 = v37
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v52 = v8
	v55 = v48
	goto L17
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 608, 4)))
	if v60 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L4
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v65 = v61
	v68 = int32(0)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v103 = v101 + int32(168)
	v108 = int32(-1)
	v110 = v55 + int32(1)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4)))
	if base.Ui32(v111) <= base.Ui32(v110) {
		v163 = v108
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 1))))
	if v73 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 20, 1))) = uint8(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	F_my_free(m, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v81, v81__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v70+int32(4), int32(0), v81, v81__h)
	v87 = v68 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 608, 4)))
	if base.Ui32(v87) < base.Ui32(v90) {
		v65 = v65 + int32(4)
		v68 = v87
		goto L22
	} else {
		goto L29
	}
L27:
	;
	return
L28:
	;
	goto L26
L29:
	;
	goto L23
L30:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v172) < base.Ui32(v173) {
		v52 = v52 + v99
		v55 = v172
		goto L17
	} else {
		goto L43
	}
L31:
	;
	v172 = v163
	goto L30
L32:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v118 = v113 + int32(base.Ui32(v110)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
	v123 = v119 & (int64(-1) << (uint(base.I64_extend_i32_u(v110)) % 64))
	if v123 == int64(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	v129 = v118 + int32(8)
	v130 = v110
	goto L36
L34:
	;
	goto L35
L35:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(base.I64_extend_i32_u(v110&int32(63)))%64)))&int32(1) != 0 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	if base.Ui32(v126) < base.Ui32(v129) {
		v163 = v108
		goto L31
	} else {
		goto L38
	}
L37:
	;
	v172 = base.I32_wrap_i64(base.I64_ctz(v138)) | v137&int32(-64)
	goto L30
L38:
	;
	v137 = v130 - int32(-64)
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
	if v138 == int64(0) {
		v129 = v129 + int32(8)
		v130 = v137
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v172 = v110
	goto L30
L41:
	;
	goto L42
L42:
	;
	v163 = base.I32_wrap_i64(base.I64_ctz(v123)) | v110&int32(-64)
	goto L31
L43:
	;
	goto L18
L44:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	F_my_free(m, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L27
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4))) = int32(0)
	goto L3
}
func F__ZN12ha_partition4infoEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int64
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int64
	_ = v221
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int64
	_ = v248
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v308 int64
	_ = v308
	var v309 int64
	_ = v309
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v316 int64
	_ = v316
	var v317 int64
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v352 int64
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v419 int32
	_ = v419
	var v420 int64
	_ = v420
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int64
	_ = v432
	var v435 int64
	_ = v435
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v440 int32
	_ = v440
	var v458 int32
	_ = v458
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int64
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v489 int64
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int64
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int64
	_ = v503
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int64
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int64
	_ = v517
	var v519 int64
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int64
	_ = v550
	var v552 int32
	_ = v552
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v620 int32
	_ = v620
	var v644 int32
	_ = v644
	v3 = int32(0)
	v16 = l1 & int32(2)
	if l1&int32(64) == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v644
L2:
	;
	v217 = l1 & int32(16)
	if v217 != 0 {
		goto L49
	} else {
		goto L50
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = int64(0)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 1))))
	if v30 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if v28&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 696, 4)))
	if v28&int32(1) != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v35
	goto L2
L11:
	;
	goto L12
L12:
	;
	v37 = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
	if v38 == v37 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v43 = F___pthread_mutex_lock(m, v29+int32(8))
	mBase = m.M
	v44 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	v48 = v47
	v49 = v46
	goto L15
L14:
	;
	v48 = v37
	v49 = v29
	goto L15
L15:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v50
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v52 != int32(1) {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v48&int32(1) != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v57)
	v61 = F___pthread_mutex_unlock(m, v49+int32(8))
	mBase = m.M
	goto L2
L18:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v190 != int32(1) {
		goto L2
	} else {
		goto L47
	}
L19:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v83 = v80
	v84 = v80
	v85 = int64(0)
	goto L24
L20:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
	if v65 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v68 = F___pthread_mutex_lock(m, v29+int32(8))
	mBase = m.M
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v69)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 1))))
	if v72 != v69 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v75
	goto L18
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v85
	goto L18
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v99 = (v83 - v96) >> (uint(int32(2)) % 32)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(base.Ui32(v99)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v105)>>(uint(base.I64_extend_i32_u(v99))%64))&int64(1) == int64(0) {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v134
	if v62 != 0 {
		goto L18
	} else {
		goto L38
	}
L26:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 320, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32) int32)(m, v112, v16|int32(64))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	return int32(0)
L28:
	;
	if v115 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v119 != int32(1) {
		v644 = v115
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 184, 8)))
	if base.Ui64(v132) < base.Ui64(v85) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v122&int32(1) != 0 {
		v644 = v115
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v125)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v130 = F___pthread_mutex_unlock(m, v127+int32(8))
	mBase = m.M
	return v115
L34:
	;
	v134 = v85
	goto L36
L35:
	;
	v134 = v132
	goto L36
L36:
	;
	v135 = int32(4)
	v138 = v84 + v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	if v139 != 0 {
		v83 = v83 + v135
		v84 = v138
		v85 = v134
		goto L24
	} else {
		goto L37
	}
L37:
	;
	goto L25
L38:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 8)))
	if base.Ui64(v142) < base.Ui64(v134) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 40, 8))) = v134
	goto L41
L40:
	;
	goto L41
L41:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v151 = v148
	v152 = v145 + int32(4)
	goto L42
L42:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 372, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L27
	} else {
		goto L44
	}
L43:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v173 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 1))) = uint8(v173)
	goto L18
L44:
	;
	if v165 == int32(0) {
		goto L18
	} else {
		goto L45
	}
L45:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v169 != 0 {
		v151 = v169
		v152 = v152 + int32(4)
		goto L42
	} else {
		goto L46
	}
L46:
	;
	goto L43
L47:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v193&int32(1) != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v196 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v196)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v201 = F___pthread_mutex_unlock(m, v198+int32(8))
	mBase = m.M
	goto L2
L49:
	;
	v218 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v218
	v221 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v221
	v229, v229__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(192), v229, v229__h)
	v232 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v232)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v236 = v234 + int32(168)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	if base.Ui32(v240) <= base.Ui32(v241) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	if l1&int32(8) != 0 {
		goto L94
	} else {
		goto L95
	}
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v268) < base.Ui32(v269) {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v244 = int32(0)
	v245 = v240
	goto L56
L54:
	;
	goto L55
L55:
	;
	v268 = int32(-1)
	goto L52
L56:
	;
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8)))
	if v248 != int64(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	v268 = base.I32_wrap_i64(base.I64_ctz(v248)) + v244
	goto L52
L59:
	;
	goto L60
L60:
	;
	v257 = v245 + int32(8)
	if base.Ui32(v257) <= base.Ui32(v241) {
		v244 = v244 - int32(-64)
		v245 = v257
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v276 = v268
	goto L65
L63:
	;
	goto L64
L64:
	;
	v419 = l0 + int32(192)
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 8)))
	if base.Ui64(int64(1)) < base.Ui64(v420) {
		v435 = v420
		goto L90
	} else {
		goto L91
	}
L65:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v276<<(uint(int32(2))%32))), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 320, 4)))
	v294 = m.T0[v293].(func(*base.Module, int32, int32) int32)(m, v291, l1&int32(146))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L27
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	if v294 != 0 {
		v644 = v294
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v296 + v297
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v300 + v301
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v304 + v305
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v308 + v309
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v312 + v313
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 224, 8)))
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if v317 < v316 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v316
	goto L71
L70:
	;
	goto L71
L71:
	;
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 248, 1))))
	if v320 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 244, 4)))
	v324 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v324)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4))) = v323 + v326
	goto L74
L73:
	;
	goto L74
L74:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v332 = v330 + int32(168)
	v337 = int32(-1)
	v339 = v276 + int32(1)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 16, 4)))
	if base.Ui32(v340) <= base.Ui32(v339) {
		v392 = v337
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v401) < base.Ui32(v402) {
		v276 = v401
		goto L65
	} else {
		goto L88
	}
L76:
	;
	v401 = v392
	goto L75
L77:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v347 = v342 + int32(base.Ui32(v339)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 8)))
	v352 = v348 & (int64(-1) << (uint(base.I64_extend_i32_u(v339)) % 64))
	if v352 == int64(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	v358 = v347 + int32(8)
	v359 = v339
	goto L81
L79:
	;
	goto L80
L80:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v352)>>(uint(base.I64_extend_i32_u(v339&int32(63)))%64)))&int32(1) != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	if base.Ui32(v355) < base.Ui32(v358) {
		v392 = v337
		goto L76
	} else {
		goto L83
	}
L82:
	;
	v401 = base.I32_wrap_i64(base.I64_ctz(v367)) | v366&int32(-64)
	goto L75
L83:
	;
	v366 = v359 - int32(-64)
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 8)))
	if v367 == int64(0) {
		v358 = v358 + int32(8)
		v359 = v366
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v401 = v339
	goto L75
L86:
	;
	goto L87
L87:
	;
	v392 = base.I32_wrap_i64(base.I64_ctz(v352)) | v339&int32(-64)
	goto L76
L88:
	;
	goto L66
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v440
	goto L51
L90:
	;
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v437 = base.I64_div_u_s(v436, v435)
	v440 = base.I32_wrap_i64(v437)
	goto L89
L91:
	;
	if base.I32_wrap_i64(v420)-int32(1) != 0 {
		v440 = v218
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 17, 1))))
	if v429&int32(32) != 0 {
		v435 = int64(1)
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v432 = int64(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 8))) = v432
	v435 = v432
	goto L90
L94:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v467 = int32(0)
	v471 = v465
	v472 = v458
	v473 = int64(0)
	v474 = v458 + int32(4)
	v476 = v467
	v477 = v467
	v480 = v3
	goto L97
L95:
	;
	goto L96
L96:
	;
	if l1&int32(32) != 0 {
		goto L119
	} else {
		goto L120
	}
L97:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v487 = (v472 - v484) >> (uint(int32(2)) % 32)
	v489 = int64(1) << (uint(base.I64_extend_i32_u(v487)) % 64)
	v493 = int32(base.Ui32(v487)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v496 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v494)), 0, 8)))
	if v489&v496 != int64(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	F_my_qsort2(m, v531, v532, int32(4), int32(3015), l0)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L27
	} else {
		goto L116
	}
L99:
	;
	if v217 != 0 {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	v519 = v473
	v521 = v477
	v523 = v480
	goto L101
L101:
	;
	v524 = int32(4)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if v528 != 0 {
		v471 = v528
		v472 = v472 + v524
		v473 = v519
		v474 = v474 + v524
		v476 = v476 + int32(1)
		v477 = v521
		v480 = v523
		goto L97
	} else {
		goto L115
	}
L102:
	;
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 192, 8)))
	v514 = base.B2i32(base.Ui64(v512) <= base.Ui64(v473)) & v480
	if v514 != 0 {
		goto L109
	} else {
		goto L110
	}
L103:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 168, 4)))
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+v493)), 0, 8)))
	if v503&v489 != int64(0) {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 320, 4)))
	v509 = m.T0[v508].(func(*base.Module, int32, int32) int32)(m, v471, l1&int32(130)|int32(16))
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L27
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	if v509 != 0 {
		v644 = v509
		goto L1
	} else {
		goto L108
	}
L108:
	;
	goto L102
L109:
	;
	v515 = v477
	goto L111
L110:
	;
	v515 = v476
	goto L111
L111:
	;
	if v514 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v517 = v473
	goto L114
L113:
	;
	v517 = v512
	goto L114
L114:
	;
	v519 = v517
	v521 = v515
	v523 = int32(1)
	goto L101
L115:
	;
	goto L98
L116:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+v521<<(uint(int32(2))%32))), 0, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 320, 4)))
	v546 = m.T0[v545].(func(*base.Module, int32, int32) int32)(m, v541, v16|int32(8))
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L27
	} else {
		goto L117
	}
L117:
	;
	if v546 != 0 {
		v644 = v546
		goto L1
	} else {
		goto L118
	}
L118:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v548
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v550
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v552
	goto L96
L119:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570+v571<<(uint(int32(2))%32))), 0, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 380, 4))) = v576
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 320, 4)))
	v582 = m.T0[v581].(func(*base.Module, int32, int32) int32)(m, v575, v16|int32(32))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L27
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	if l1&int32(4) != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	if v582 != 0 {
		v644 = v582
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v584
	goto L121
L124:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = int64(0)
	v592 = int32(4)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4)))
	v600 = v597
	v601 = v594 + v592
	goto L127
L125:
	;
	goto L126
L126:
	;
	v644 = int32(0)
	goto L1
L127:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 320, 4)))
	v614 = m.T0[v613].(func(*base.Module, int32, int32) int32)(m, v600, v16|v592)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L27
	} else {
		goto L129
	}
L128:
	;
	goto L126
L129:
	;
	if v614 != 0 {
		v644 = v614
		goto L1
	} else {
		goto L130
	}
L130:
	;
	v616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 232, 8)))
	v617 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
	if v617 < v616 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v616
	goto L133
L132:
	;
	goto L133
L133:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	if v620 != 0 {
		v600 = v620
		v601 = v601 + int32(4)
		goto L127
	} else {
		goto L134
	}
L134:
	;
	goto L128
}
func F__ZN12ha_partition7rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v106 int64
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	switch v4 {
	case 0:
		goto L2
	case 1:
		goto L3
	default:
		goto L1
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	return int32(0)
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v33 = v31 + int32(168)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if base.Ui32(v37) <= base.Ui32(v38) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v5 == int32(-1) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v8 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v11&int32(1) == int32(0) {
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v5<<(uint(int32(2))%32))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 340, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v20, int32(4))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L2
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v66) <= base.Ui32(v65) {
		goto L1
	} else {
		goto L21
	}
L12:
	;
	v41 = int32(0)
	v42 = v37
	goto L15
L13:
	;
	goto L14
L14:
	;
	v65 = int32(-1)
	goto L11
L15:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	if v45 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v65 = base.I32_wrap_i64(base.I64_ctz(v45)) + v41
	goto L11
L18:
	;
	goto L19
L19:
	;
	v54 = v42 + int32(8)
	if base.Ui32(v54) <= base.Ui32(v38) {
		v41 = v41 - int32(-64)
		v42 = v54
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v70 = v65
	goto L22
L22:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v70<<(uint(int32(2))%32))), 0, 4)))
	v76 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 352, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 404, 4))) = v76
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 644, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v75)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L9
	} else {
		goto L24
	}
L23:
	;
	goto L1
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v86 = v84 + int32(168)
	v91 = int32(-1)
	v93 = v70 + int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	if base.Ui32(v94) <= base.Ui32(v93) {
		v146 = v91
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v155) < base.Ui32(v156) {
		v70 = v155
		goto L22
	} else {
		goto L38
	}
L26:
	;
	v155 = v146
	goto L25
L27:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v101 = v96 + int32(base.Ui32(v93)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
	v106 = v102 & (int64(-1) << (uint(base.I64_extend_i32_u(v93)) % 64))
	if v106 == int64(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v112 = v101 + int32(8)
	v113 = v93
	goto L31
L29:
	;
	goto L30
L30:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v106)>>(uint(base.I64_extend_i32_u(v93&int32(63)))%64)))&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(v109) < base.Ui32(v112) {
		v146 = v91
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v155 = base.I32_wrap_i64(base.I64_ctz(v121)) | v120&int32(-64)
	goto L25
L33:
	;
	v120 = v113 - int32(-64)
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	if v121 == int64(0) {
		v112 = v112 + int32(8)
		v113 = v120
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v155 = v93
	goto L25
L36:
	;
	goto L37
L37:
	;
	v146 = base.I32_wrap_i64(base.I64_ctz(v106)) | v93&int32(-64)
	goto L26
L38:
	;
	goto L23
}
func F__ZN12ha_partitionD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN12ha_partitionD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
