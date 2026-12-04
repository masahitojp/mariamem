package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Backward_lifo_buffer4readEPPhS1_S1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = base.B2i32(v11-v12 < v8+v9)
	if v11-v12 < v8+v9 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12 + v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v12
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v18 == int32(0) {
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21 + v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v21
		}
	}
	return v14
}
func F__ZN20Bad_db_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	if l2 == int32(1049) {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v10)
	} else {
	}
	return base.B2i32(l2 == int32(1049))
}
func F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return
L2:
	;
	v51 = v10 - int32(1)
	if base.Ui32(v51) <= base.Ui32(int32(5)) {
		goto L20
	} else {
		goto L21
	}
L3:
	;
	if int32(1)<<(uint(v10)%32)&int32(137) == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8652546))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	F__ZN11Json_writer12start_objectEv(m, v20)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v25 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8416957))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v25, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v31 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8461564))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	F__ZN11Json_writer11start_arrayEv(m, v31)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v36 = v35
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v41 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	F__ZN11Json_writer9end_arrayEv(m, l1)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L18
	}
L14:
	;
	F__ZN11Json_writer7add_strEPKc(m, l1, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v36 = v44
	goto L12
L18:
	;
	F__ZN11Json_writer10end_objectEv(m, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51<<(uint(int32(2))%32))), 16951644, 4)))
	v57 = v56
	goto L22
L21:
	;
	v57 = int32(8631303)
	goto L22
L22:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(16764744)
	if l1 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v64 = F__ZN11Json_writer10add_memberEPKc(m, l1, v57)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L5
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L29
L26:
	;
	F__ZN11Json_writer11start_arrayEv(m, l1)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L1
L29:
	;
	v70 = l0 + int32(32)
	goto L32
L31:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L5
	} else {
		goto L62
	}
L32:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if v76 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if l1 == int32(0) {
		v70 = v75
		goto L32
	} else {
		goto L60
	}
L35:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16259480)
	goto L38
L36:
	;
	goto L37
L37:
	;
	if l1 == int32(0) {
		goto L28
	} else {
		goto L54
	}
L38:
	;
	if l1 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v94 = int32(m.ExcTag)
	v95 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v100 = F__ZN17Json_writer_arrayD2Ev(m, v8+int32(16))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L31
	} else {
		goto L50
	}
L41:
	;
	F__ZN11Json_writer12start_objectEv(m, l1)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L45
L44:
	;
	goto L43
L45:
	;
	F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m, v76, l1)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v87 = int32(m.ExcTag)
	v88 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	v91 = F__ZN18Json_writer_objectD2Ev(m, v8)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L40
	} else {
		goto L49
	}
L48:
	;
	goto L34
L49:
	;
	{
		m.ExcTag = uint32(v87)
		m.ExcVals[0] = uint64(v88)
		m.ExcPending = 1
	}
	goto L40
L50:
	;
	goto L51
L51:
	;
	{
		m.ExcTag = uint32(v94)
		m.ExcVals[0] = uint64(v95)
		m.ExcPending = 1
	}
	goto L53
L53:
	;
	goto L31
L54:
	;
	goto L55
L55:
	;
	F__ZN11Json_writer9end_arrayEv(m, l1)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L31
	} else {
		goto L59
	}
L58:
	;
	goto L28
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	F__ZN11Json_writer10end_objectEv(m, l1)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L31
	} else {
		goto L61
	}
L61:
	;
	v70 = v75
	goto L32
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN20Frame_range_n_bottom14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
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
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v5 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = l1
		F__ZN20Frame_range_n_bottom18walk_till_non_peerEv(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			return
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v14 = v10 + v11*base.I32_wrap_i64(l1)
		if base.Ui32(v9) < base.Ui32(v14) {
			v16 = v9
		} else {
			v16 = v14
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v16
		F__ZN20Frame_range_n_bottom18walk_till_non_peerEv(m, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v254 int64
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v302, v302__h uint64
	_, _ = v302, v302__h
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v356 int64
	_ = v356
	var v357 int64
	_ = v357
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v416 int32
	_ = v416
	var v417 int64
	_ = v417
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v424 int32
	_ = v424
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v432 int32
	_ = v432
	var v433 int64
	_ = v433
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(32)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v22 = l0 + int32(4)
	base.MemoryFill(m, v22, v4, int32(132))
	v27 = l1 + int32(2648)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
	if v28 == v4 {
		v245 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v245
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 8))) = int64(0)
		v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v250
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))) = uint16(v245)
		v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = v254
		v260 = F__ZN8Sql_path9from_textERK16system_variablesP6String(m, v27, l1+int32(1800), v18+int32(8))
		mBase = m.M
		v261 = m.ExcPending
		if v261 != 0 {
			v496 = int32(m.ExcTag)
			v497 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v18
			F__ZN8Sql_pathD2Ev(m, v22)
			mBase = m.M
			v501 = m.ExcPending
			if v501 != 0 {
			} else {
				{
					m.ExcTag = uint32(v496)
					m.ExcVals[0] = uint64(v497)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v260 == int32(0) {
				m.G0 = v18 + int32(32)
				return l0
			} else {
				v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				if base.Ui32(v265) < base.Ui32(v264) {
					v267 = v264
				} else {
					v267 = v265
				}
				if v267 != 0 {
					v268 = int32(0)
					if base.Ui32(v267) < base.Ui32(int32(10)) {
						v324 = v268
						v331 = (v267 - v324) & int32(3)
						if v331 != 0 {
							v334 = v324 << (uint(int32(3)) % 32)
							v344 = v334 + l1 + int32(2648)
							v345 = l0 + v334 + int32(4)
							v350 = v331
							for {
								v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
								v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
								v360 = int32(8)
								v365 = v350 - int32(1)
								if v365 != 0 {
									v344 = v344 + v360
									v345 = v345 + v360
									v350 = v365
									continue
								} else {
									break
								}
								break
							}
							v374 = v324 + v331
						} else {
							v374 = v324
						}
						if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
						} else {
							v385 = v374 << (uint(int32(3)) % 32)
							v393 = l0
							v395 = v267 - v374
							v396 = l1
							for {
								v402 = v396 + v385
								v404 = v402 + int32(2648)
								v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
								v406 = v393 + v385
								v407 = int32(4)
								v408 = v406 + v407
								v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
								v413 = v402 + int32(2656)
								v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
								v416 = v406 + int32(12)
								v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
								v421 = v402 + int32(2664)
								v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
								v424 = v406 + int32(20)
								v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
								v429 = v402 + int32(2672)
								v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
								v432 = v406 + int32(28)
								v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
								v436 = int32(32)
								v441 = v395 - v407
								if v441 != 0 {
									v393 = v393 + v436
									v395 = v441
									v396 = v396 + v436
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v272 = v267 << (uint(int32(3)) % 32)
						if base.B2i32(base.Ui32(v27) < base.Ui32(l0+v272+int32(4)))&base.B2i32(base.Ui32(v22) < base.Ui32(l1+v272+int32(2648))) != 0 {
							v324 = v268
							v331 = (v267 - v324) & int32(3)
							if v331 != 0 {
								v334 = v324 << (uint(int32(3)) % 32)
								v344 = v334 + l1 + int32(2648)
								v345 = l0 + v334 + int32(4)
								v350 = v331
								for {
									v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
									v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
									v360 = int32(8)
									v365 = v350 - int32(1)
									if v365 != 0 {
										v344 = v344 + v360
										v345 = v345 + v360
										v350 = v365
										continue
									} else {
										break
									}
									break
								}
								v374 = v324 + v331
							} else {
								v374 = v324
							}
							if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
							} else {
								v385 = v374 << (uint(int32(3)) % 32)
								v393 = l0
								v395 = v267 - v374
								v396 = l1
								for {
									v402 = v396 + v385
									v404 = v402 + int32(2648)
									v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
									v406 = v393 + v385
									v407 = int32(4)
									v408 = v406 + v407
									v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
									v413 = v402 + int32(2656)
									v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
									v416 = v406 + int32(12)
									v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
									v421 = v402 + int32(2664)
									v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
									v424 = v406 + int32(20)
									v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
									v429 = v402 + int32(2672)
									v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
									v432 = v406 + int32(28)
									v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
									v436 = int32(32)
									v441 = v395 - v407
									if v441 != 0 {
										v393 = v393 + v436
										v395 = v441
										v396 = v396 + v436
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v283 = v267 & int32(-2)
							v287 = v22
							v288 = v283
							v295 = v27
							for {
								v299 = int32(0)
								v300, v300__h, v302, v302__h = base.Simd_p_fx347(m, v295, v299, v287)
								v307 = int32(16)
								v312 = v288 - int32(2)
								if v312 != 0 {
									v287 = v287 + v307
									v288 = v312
									v295 = v295 + v307
									continue
								} else {
									break
								}
								break
							}
							if v267 == v283 {
							} else {
								v324 = v283
								v331 = (v267 - v324) & int32(3)
								if v331 != 0 {
									v334 = v324 << (uint(int32(3)) % 32)
									v344 = v334 + l1 + int32(2648)
									v345 = l0 + v334 + int32(4)
									v350 = v331
									for {
										v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
										v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
										v360 = int32(8)
										v365 = v350 - int32(1)
										if v365 != 0 {
											v344 = v344 + v360
											v345 = v345 + v360
											v350 = v365
											continue
										} else {
											break
										}
										break
									}
									v374 = v324 + v331
								} else {
									v374 = v324
								}
								if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
								} else {
									v385 = v374 << (uint(int32(3)) % 32)
									v393 = l0
									v395 = v267 - v374
									v396 = l1
									for {
										v402 = v396 + v385
										v404 = v402 + int32(2648)
										v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
										v406 = v393 + v385
										v407 = int32(4)
										v408 = v406 + v407
										v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
										v413 = v402 + int32(2656)
										v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
										v416 = v406 + int32(12)
										v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
										v421 = v402 + int32(2664)
										v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
										v424 = v406 + int32(20)
										v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
										v429 = v402 + int32(2672)
										v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
										v432 = v406 + int32(28)
										v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
										v436 = int32(32)
										v441 = v395 - v407
										if v441 != 0 {
											v393 = v393 + v436
											v395 = v441
											v396 = v396 + v436
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
					}
					v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
					v462 = v458
					v463 = v457
				} else {
					v462 = v264
					v463 = v265
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v463
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v462
				if v462 == int32(0) {
					v503 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
					m.G0 = v18 + int32(32)
					return l0
				} else {
					v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					F_my_free(m, v478)
					mBase = m.M
					v480 = m.ExcPending
					if v480 != 0 {
						v496 = int32(m.ExcTag)
						v497 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						F__ZN8Sql_pathD2Ev(m, v22)
						mBase = m.M
						v501 = m.ExcPending
						if v501 != 0 {
						} else {
							{
								m.ExcTag = uint32(v496)
								m.ExcVals[0] = uint64(v497)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v503 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
						m.G0 = v18 + int32(32)
						return l0
					}
				}
			}
		}
	} else {
		if base.Ui32(v28) < base.Ui32(int32(10)) {
			v82 = v4
			v93 = (v28 - v82) & int32(3)
			if v93 != 0 {
				v96 = v82 << (uint(int32(3)) % 32)
				v106 = v96 + l0 + int32(4)
				v107 = l1 + v96 + int32(2648)
				v112 = v93
				for {
					v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
					v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v119
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v118
					v122 = int32(8)
					v127 = v112 - int32(1)
					if v127 != 0 {
						v106 = v106 + v122
						v107 = v107 + v122
						v112 = v127
						continue
					} else {
						break
					}
					break
				}
				v133 = v82 + v93
			} else {
				v133 = v82
			}
			if base.Ui32(int32(-4)) < base.Ui32(v82-v28) {
			} else {
				v147 = v133 << (uint(int32(3)) % 32)
				v155 = l1
				v157 = v28 - v133
				v158 = l0
				for {
					v164 = v158 + v147
					v165 = int32(4)
					v166 = v164 + v165
					v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
					v168 = v155 + v147
					v170 = v168 + int32(2648)
					v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8))) = v171
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v167
					v175 = v164 + int32(12)
					v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
					v178 = v168 + int32(2656)
					v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8))) = v179
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v176
					v183 = v164 + int32(20)
					v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
					v186 = v168 + int32(2664)
					v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8))) = v187
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v184
					v191 = v164 + int32(28)
					v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
					v194 = v168 + int32(2672)
					v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8))) = v195
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v192
					v198 = int32(32)
					v203 = v157 - v165
					if v203 != 0 {
						v155 = v155 + v198
						v157 = v203
						v158 = v158 + v198
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			v34 = v28 << (uint(int32(3)) % 32)
			if base.B2i32(base.Ui32(v22) < base.Ui32(l1+v34+int32(2648)))&base.B2i32(base.Ui32(v27) < base.Ui32(l0+v34+int32(4))) != 0 {
				v82 = v4
				v93 = (v28 - v82) & int32(3)
				if v93 != 0 {
					v96 = v82 << (uint(int32(3)) % 32)
					v106 = v96 + l0 + int32(4)
					v107 = l1 + v96 + int32(2648)
					v112 = v93
					for {
						v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
						v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v119
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v118
						v122 = int32(8)
						v127 = v112 - int32(1)
						if v127 != 0 {
							v106 = v106 + v122
							v107 = v107 + v122
							v112 = v127
							continue
						} else {
							break
						}
						break
					}
					v133 = v82 + v93
				} else {
					v133 = v82
				}
				if base.Ui32(int32(-4)) < base.Ui32(v82-v28) {
				} else {
					v147 = v133 << (uint(int32(3)) % 32)
					v155 = l1
					v157 = v28 - v133
					v158 = l0
					for {
						v164 = v158 + v147
						v165 = int32(4)
						v166 = v164 + v165
						v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
						v168 = v155 + v147
						v170 = v168 + int32(2648)
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8))) = v171
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v167
						v175 = v164 + int32(12)
						v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
						v178 = v168 + int32(2656)
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8))) = v179
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v176
						v183 = v164 + int32(20)
						v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
						v186 = v168 + int32(2664)
						v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8))) = v187
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v184
						v191 = v164 + int32(28)
						v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
						v194 = v168 + int32(2672)
						v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8))) = v195
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v192
						v198 = int32(32)
						v203 = v157 - v165
						if v203 != 0 {
							v155 = v155 + v198
							v157 = v203
							v158 = v158 + v198
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v45 = v28 & int32(-2)
				v49 = v22
				v50 = v27
				v55 = v45
				for {
					v61 = int32(0)
					base.Simd_p_fx8(m, v49, v50)
					v69 = int32(16)
					v74 = v55 - int32(2)
					if v74 != 0 {
						v49 = v49 + v69
						v50 = v50 + v69
						v55 = v74
						continue
					} else {
						break
					}
					break
				}
				if v45 == v28 {
				} else {
					v82 = v45
					v93 = (v28 - v82) & int32(3)
					if v93 != 0 {
						v96 = v82 << (uint(int32(3)) % 32)
						v106 = v96 + l0 + int32(4)
						v107 = l1 + v96 + int32(2648)
						v112 = v93
						for {
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8)))
							v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 8))) = v119
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v118
							v122 = int32(8)
							v127 = v112 - int32(1)
							if v127 != 0 {
								v106 = v106 + v122
								v107 = v107 + v122
								v112 = v127
								continue
							} else {
								break
							}
							break
						}
						v133 = v82 + v93
					} else {
						v133 = v82
					}
					if base.Ui32(int32(-4)) < base.Ui32(v82-v28) {
					} else {
						v147 = v133 << (uint(int32(3)) % 32)
						v155 = l1
						v157 = v28 - v133
						v158 = l0
						for {
							v164 = v158 + v147
							v165 = int32(4)
							v166 = v164 + v165
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
							v168 = v155 + v147
							v170 = v168 + int32(2648)
							v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8))) = v171
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v167
							v175 = v164 + int32(12)
							v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
							v178 = v168 + int32(2656)
							v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8))) = v179
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v176
							v183 = v164 + int32(20)
							v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
							v186 = v168 + int32(2664)
							v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8))) = v187
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v184
							v191 = v164 + int32(28)
							v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
							v194 = v168 + int32(2672)
							v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8))) = v195
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8))) = v192
							v198 = int32(32)
							v203 = v157 - v165
							if v203 != 0 {
								v155 = v155 + v198
								v157 = v203
								v158 = v158 + v198
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
		v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v220
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v219
		if v219 == int32(0) {
			v245 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v245
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 8))) = int64(0)
			v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v250
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))) = uint16(v245)
			v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = v254
			v260 = F__ZN8Sql_path9from_textERK16system_variablesP6String(m, v27, l1+int32(1800), v18+int32(8))
			mBase = m.M
			v261 = m.ExcPending
			if v261 != 0 {
				v496 = int32(m.ExcTag)
				v497 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				F__ZN8Sql_pathD2Ev(m, v22)
				mBase = m.M
				v501 = m.ExcPending
				if v501 != 0 {
				} else {
					{
						m.ExcTag = uint32(v496)
						m.ExcVals[0] = uint64(v497)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v260 == int32(0) {
					m.G0 = v18 + int32(32)
					return l0
				} else {
					v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
					v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					if base.Ui32(v265) < base.Ui32(v264) {
						v267 = v264
					} else {
						v267 = v265
					}
					if v267 != 0 {
						v268 = int32(0)
						if base.Ui32(v267) < base.Ui32(int32(10)) {
							v324 = v268
							v331 = (v267 - v324) & int32(3)
							if v331 != 0 {
								v334 = v324 << (uint(int32(3)) % 32)
								v344 = v334 + l1 + int32(2648)
								v345 = l0 + v334 + int32(4)
								v350 = v331
								for {
									v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
									v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
									v360 = int32(8)
									v365 = v350 - int32(1)
									if v365 != 0 {
										v344 = v344 + v360
										v345 = v345 + v360
										v350 = v365
										continue
									} else {
										break
									}
									break
								}
								v374 = v324 + v331
							} else {
								v374 = v324
							}
							if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
							} else {
								v385 = v374 << (uint(int32(3)) % 32)
								v393 = l0
								v395 = v267 - v374
								v396 = l1
								for {
									v402 = v396 + v385
									v404 = v402 + int32(2648)
									v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
									v406 = v393 + v385
									v407 = int32(4)
									v408 = v406 + v407
									v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
									v413 = v402 + int32(2656)
									v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
									v416 = v406 + int32(12)
									v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
									v421 = v402 + int32(2664)
									v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
									v424 = v406 + int32(20)
									v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
									v429 = v402 + int32(2672)
									v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
									v432 = v406 + int32(28)
									v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
									v436 = int32(32)
									v441 = v395 - v407
									if v441 != 0 {
										v393 = v393 + v436
										v395 = v441
										v396 = v396 + v436
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v272 = v267 << (uint(int32(3)) % 32)
							if base.B2i32(base.Ui32(v27) < base.Ui32(l0+v272+int32(4)))&base.B2i32(base.Ui32(v22) < base.Ui32(l1+v272+int32(2648))) != 0 {
								v324 = v268
								v331 = (v267 - v324) & int32(3)
								if v331 != 0 {
									v334 = v324 << (uint(int32(3)) % 32)
									v344 = v334 + l1 + int32(2648)
									v345 = l0 + v334 + int32(4)
									v350 = v331
									for {
										v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
										v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
										v360 = int32(8)
										v365 = v350 - int32(1)
										if v365 != 0 {
											v344 = v344 + v360
											v345 = v345 + v360
											v350 = v365
											continue
										} else {
											break
										}
										break
									}
									v374 = v324 + v331
								} else {
									v374 = v324
								}
								if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
								} else {
									v385 = v374 << (uint(int32(3)) % 32)
									v393 = l0
									v395 = v267 - v374
									v396 = l1
									for {
										v402 = v396 + v385
										v404 = v402 + int32(2648)
										v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
										v406 = v393 + v385
										v407 = int32(4)
										v408 = v406 + v407
										v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
										v413 = v402 + int32(2656)
										v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
										v416 = v406 + int32(12)
										v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
										v421 = v402 + int32(2664)
										v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
										v424 = v406 + int32(20)
										v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
										v429 = v402 + int32(2672)
										v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
										v432 = v406 + int32(28)
										v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
										v436 = int32(32)
										v441 = v395 - v407
										if v441 != 0 {
											v393 = v393 + v436
											v395 = v441
											v396 = v396 + v436
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v283 = v267 & int32(-2)
								v287 = v22
								v288 = v283
								v295 = v27
								for {
									v299 = int32(0)
									v300, v300__h, v302, v302__h = base.Simd_p_fx347(m, v295, v299, v287)
									v307 = int32(16)
									v312 = v288 - int32(2)
									if v312 != 0 {
										v287 = v287 + v307
										v288 = v312
										v295 = v295 + v307
										continue
									} else {
										break
									}
									break
								}
								if v267 == v283 {
								} else {
									v324 = v283
									v331 = (v267 - v324) & int32(3)
									if v331 != 0 {
										v334 = v324 << (uint(int32(3)) % 32)
										v344 = v334 + l1 + int32(2648)
										v345 = l0 + v334 + int32(4)
										v350 = v331
										for {
											v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
											v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
											v360 = int32(8)
											v365 = v350 - int32(1)
											if v365 != 0 {
												v344 = v344 + v360
												v345 = v345 + v360
												v350 = v365
												continue
											} else {
												break
											}
											break
										}
										v374 = v324 + v331
									} else {
										v374 = v324
									}
									if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
									} else {
										v385 = v374 << (uint(int32(3)) % 32)
										v393 = l0
										v395 = v267 - v374
										v396 = l1
										for {
											v402 = v396 + v385
											v404 = v402 + int32(2648)
											v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
											v406 = v393 + v385
											v407 = int32(4)
											v408 = v406 + v407
											v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
											v413 = v402 + int32(2656)
											v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
											v416 = v406 + int32(12)
											v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
											v421 = v402 + int32(2664)
											v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
											v424 = v406 + int32(20)
											v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
											v429 = v402 + int32(2672)
											v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
											v432 = v406 + int32(28)
											v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
											v436 = int32(32)
											v441 = v395 - v407
											if v441 != 0 {
												v393 = v393 + v436
												v395 = v441
												v396 = v396 + v436
												continue
											} else {
												break
											}
											break
										}
									}
								}
							}
						}
						v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
						v462 = v458
						v463 = v457
					} else {
						v462 = v264
						v463 = v265
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v463
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v462
					if v462 == int32(0) {
						v503 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
						m.G0 = v18 + int32(32)
						return l0
					} else {
						v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						F_my_free(m, v478)
						mBase = m.M
						v480 = m.ExcPending
						if v480 != 0 {
							v496 = int32(m.ExcTag)
							v497 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v18
							F__ZN8Sql_pathD2Ev(m, v22)
							mBase = m.M
							v501 = m.ExcPending
							if v501 != 0 {
							} else {
								{
									m.ExcTag = uint32(v496)
									m.ExcVals[0] = uint64(v497)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v503 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
							m.G0 = v18 + int32(32)
							return l0
						}
					}
				}
			}
		} else {
			v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			F_my_free(m, v225)
			mBase = m.M
			v229 = m.ExcPending
			if v229 != 0 {
				return int32(0)
			} else {
				v245 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v245
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 8))) = int64(0)
				v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v250
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 2))) = uint16(v245)
				v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = v254
				v260 = F__ZN8Sql_path9from_textERK16system_variablesP6String(m, v27, l1+int32(1800), v18+int32(8))
				mBase = m.M
				v261 = m.ExcPending
				if v261 != 0 {
					v496 = int32(m.ExcTag)
					v497 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v18
					F__ZN8Sql_pathD2Ev(m, v22)
					mBase = m.M
					v501 = m.ExcPending
					if v501 != 0 {
					} else {
						{
							m.ExcTag = uint32(v496)
							m.ExcVals[0] = uint64(v497)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v260 == int32(0) {
						m.G0 = v18 + int32(32)
						return l0
					} else {
						v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
						v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						if base.Ui32(v265) < base.Ui32(v264) {
							v267 = v264
						} else {
							v267 = v265
						}
						if v267 != 0 {
							v268 = int32(0)
							if base.Ui32(v267) < base.Ui32(int32(10)) {
								v324 = v268
								v331 = (v267 - v324) & int32(3)
								if v331 != 0 {
									v334 = v324 << (uint(int32(3)) % 32)
									v344 = v334 + l1 + int32(2648)
									v345 = l0 + v334 + int32(4)
									v350 = v331
									for {
										v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
										v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
										v360 = int32(8)
										v365 = v350 - int32(1)
										if v365 != 0 {
											v344 = v344 + v360
											v345 = v345 + v360
											v350 = v365
											continue
										} else {
											break
										}
										break
									}
									v374 = v324 + v331
								} else {
									v374 = v324
								}
								if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
								} else {
									v385 = v374 << (uint(int32(3)) % 32)
									v393 = l0
									v395 = v267 - v374
									v396 = l1
									for {
										v402 = v396 + v385
										v404 = v402 + int32(2648)
										v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
										v406 = v393 + v385
										v407 = int32(4)
										v408 = v406 + v407
										v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
										v413 = v402 + int32(2656)
										v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
										v416 = v406 + int32(12)
										v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
										v421 = v402 + int32(2664)
										v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
										v424 = v406 + int32(20)
										v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
										v429 = v402 + int32(2672)
										v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
										v432 = v406 + int32(28)
										v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
										v436 = int32(32)
										v441 = v395 - v407
										if v441 != 0 {
											v393 = v393 + v436
											v395 = v441
											v396 = v396 + v436
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v272 = v267 << (uint(int32(3)) % 32)
								if base.B2i32(base.Ui32(v27) < base.Ui32(l0+v272+int32(4)))&base.B2i32(base.Ui32(v22) < base.Ui32(l1+v272+int32(2648))) != 0 {
									v324 = v268
									v331 = (v267 - v324) & int32(3)
									if v331 != 0 {
										v334 = v324 << (uint(int32(3)) % 32)
										v344 = v334 + l1 + int32(2648)
										v345 = l0 + v334 + int32(4)
										v350 = v331
										for {
											v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
											v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
											v360 = int32(8)
											v365 = v350 - int32(1)
											if v365 != 0 {
												v344 = v344 + v360
												v345 = v345 + v360
												v350 = v365
												continue
											} else {
												break
											}
											break
										}
										v374 = v324 + v331
									} else {
										v374 = v324
									}
									if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
									} else {
										v385 = v374 << (uint(int32(3)) % 32)
										v393 = l0
										v395 = v267 - v374
										v396 = l1
										for {
											v402 = v396 + v385
											v404 = v402 + int32(2648)
											v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
											v406 = v393 + v385
											v407 = int32(4)
											v408 = v406 + v407
											v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
											v413 = v402 + int32(2656)
											v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
											v416 = v406 + int32(12)
											v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
											v421 = v402 + int32(2664)
											v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
											v424 = v406 + int32(20)
											v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
											v429 = v402 + int32(2672)
											v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
											v432 = v406 + int32(28)
											v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
											v436 = int32(32)
											v441 = v395 - v407
											if v441 != 0 {
												v393 = v393 + v436
												v395 = v441
												v396 = v396 + v436
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v283 = v267 & int32(-2)
									v287 = v22
									v288 = v283
									v295 = v27
									for {
										v299 = int32(0)
										v300, v300__h, v302, v302__h = base.Simd_p_fx347(m, v295, v299, v287)
										v307 = int32(16)
										v312 = v288 - int32(2)
										if v312 != 0 {
											v287 = v287 + v307
											v288 = v312
											v295 = v295 + v307
											continue
										} else {
											break
										}
										break
									}
									if v267 == v283 {
									} else {
										v324 = v283
										v331 = (v267 - v324) & int32(3)
										if v331 != 0 {
											v334 = v324 << (uint(int32(3)) % 32)
											v344 = v334 + l1 + int32(2648)
											v345 = l0 + v334 + int32(4)
											v350 = v331
											for {
												v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
												v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v357
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 8))) = v356
												v360 = int32(8)
												v365 = v350 - int32(1)
												if v365 != 0 {
													v344 = v344 + v360
													v345 = v345 + v360
													v350 = v365
													continue
												} else {
													break
												}
												break
											}
											v374 = v324 + v331
										} else {
											v374 = v324
										}
										if base.Ui32(int32(-4)) < base.Ui32(v324-v267) {
										} else {
											v385 = v374 << (uint(int32(3)) % 32)
											v393 = l0
											v395 = v267 - v374
											v396 = l1
											for {
												v402 = v396 + v385
												v404 = v402 + int32(2648)
												v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8)))
												v406 = v393 + v385
												v407 = int32(4)
												v408 = v406 + v407
												v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 8))) = v409
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 8))) = v405
												v413 = v402 + int32(2656)
												v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
												v416 = v406 + int32(12)
												v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8))) = v417
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = v414
												v421 = v402 + int32(2664)
												v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
												v424 = v406 + int32(20)
												v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8))) = v425
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = v422
												v429 = v402 + int32(2672)
												v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
												v432 = v406 + int32(28)
												v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v433
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8))) = v430
												v436 = int32(32)
												v441 = v395 - v407
												if v441 != 0 {
													v393 = v393 + v436
													v395 = v441
													v396 = v396 + v436
													continue
												} else {
													break
												}
												break
											}
										}
									}
								}
							}
							v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4)))
							v462 = v458
							v463 = v457
						} else {
							v462 = v264
							v463 = v265
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2776, 4))) = v463
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v462
						if v462 == int32(0) {
							v503 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
							m.G0 = v18 + int32(32)
							return l0
						} else {
							v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							F_my_free(m, v478)
							mBase = m.M
							v480 = m.ExcPending
							if v480 != 0 {
								v496 = int32(m.ExcTag)
								v497 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v18
								F__ZN8Sql_pathD2Ev(m, v22)
								mBase = m.M
								v501 = m.ExcPending
								if v501 != 0 {
								} else {
									{
										m.ExcTag = uint32(v496)
										m.ExcVals[0] = uint64(v497)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v503 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v503
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v503
								m.G0 = v18 + int32(32)
								return l0
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN20Sql_path_instant_setD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	v2 = int32(0)
	v14 = l0 + int32(4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2776, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		v19 = v16
	} else {
		v19 = v17
	}
	if v19 != 0 {
		if base.Ui32(v19) < base.Ui32(int32(10)) {
			v70 = v2
			v78 = (v19 - v70) & int32(3)
			if v78 != 0 {
				v81 = v70 << (uint(int32(3)) % 32)
				v89 = l0 + v81 + int32(4)
				v90 = v81 + v15 + int32(2648)
				v93 = v78
				for {
					v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
					v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v101
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v100
					v104 = int32(8)
					v109 = v93 - int32(1)
					if v109 != 0 {
						v89 = v89 + v104
						v90 = v90 + v104
						v93 = v109
						continue
					} else {
						break
					}
					break
				}
				v119 = v78 + v70
			} else {
				v119 = v70
			}
			if base.Ui32(int32(-4)) < base.Ui32(v70-v19) {
			} else {
				v126 = v119 << (uint(int32(3)) % 32)
				v131 = l0
				v133 = v15
				v137 = v19 - v119
				for {
					v140 = v133 + v126
					v142 = v140 + int32(2648)
					v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
					v144 = v131 + v126
					v145 = int32(4)
					v146 = v144 + v145
					v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v147
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v143
					v151 = v140 + int32(2656)
					v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
					v154 = v144 + int32(12)
					v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v155
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v152
					v159 = v140 + int32(2664)
					v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
					v162 = v144 + int32(20)
					v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8))) = v163
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8))) = v160
					v167 = v140 + int32(2672)
					v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
					v170 = v144 + int32(28)
					v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v171
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v168
					v174 = int32(32)
					v179 = v137 - v145
					if v179 != 0 {
						v131 = v131 + v174
						v133 = v133 + v174
						v137 = v179
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			v22 = int32(2648)
			v23 = v15 + v22
			v25 = v19 << (uint(int32(3)) % 32)
			if base.B2i32(base.Ui32(v23) < base.Ui32(l0+v25+int32(4)))&base.B2i32(base.Ui32(v14) < base.Ui32(v25+v15+v22)) != 0 {
				v70 = v2
				v78 = (v19 - v70) & int32(3)
				if v78 != 0 {
					v81 = v70 << (uint(int32(3)) % 32)
					v89 = l0 + v81 + int32(4)
					v90 = v81 + v15 + int32(2648)
					v93 = v78
					for {
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
						v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v101
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v100
						v104 = int32(8)
						v109 = v93 - int32(1)
						if v109 != 0 {
							v89 = v89 + v104
							v90 = v90 + v104
							v93 = v109
							continue
						} else {
							break
						}
						break
					}
					v119 = v78 + v70
				} else {
					v119 = v70
				}
				if base.Ui32(int32(-4)) < base.Ui32(v70-v19) {
				} else {
					v126 = v119 << (uint(int32(3)) % 32)
					v131 = l0
					v133 = v15
					v137 = v19 - v119
					for {
						v140 = v133 + v126
						v142 = v140 + int32(2648)
						v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
						v144 = v131 + v126
						v145 = int32(4)
						v146 = v144 + v145
						v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v147
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v143
						v151 = v140 + int32(2656)
						v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
						v154 = v144 + int32(12)
						v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v155
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v152
						v159 = v140 + int32(2664)
						v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
						v162 = v144 + int32(20)
						v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8))) = v163
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8))) = v160
						v167 = v140 + int32(2672)
						v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
						v170 = v144 + int32(28)
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v171
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v168
						v174 = int32(32)
						v179 = v137 - v145
						if v179 != 0 {
							v131 = v131 + v174
							v133 = v133 + v174
							v137 = v179
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v36 = v19 & int32(-2)
				v38 = v14
				v39 = v23
				v42 = v36
				for {
					v49 = int32(0)
					base.Simd_p_fx8(m, v39, v38)
					v57 = int32(16)
					v62 = v42 - int32(2)
					if v62 != 0 {
						v38 = v38 + v57
						v39 = v39 + v57
						v42 = v62
						continue
					} else {
						break
					}
					break
				}
				if v19 == v36 {
				} else {
					v70 = v36
					v78 = (v19 - v70) & int32(3)
					if v78 != 0 {
						v81 = v70 << (uint(int32(3)) % 32)
						v89 = l0 + v81 + int32(4)
						v90 = v81 + v15 + int32(2648)
						v93 = v78
						for {
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
							v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v101
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v100
							v104 = int32(8)
							v109 = v93 - int32(1)
							if v109 != 0 {
								v89 = v89 + v104
								v90 = v90 + v104
								v93 = v109
								continue
							} else {
								break
							}
							break
						}
						v119 = v78 + v70
					} else {
						v119 = v70
					}
					if base.Ui32(int32(-4)) < base.Ui32(v70-v19) {
					} else {
						v126 = v119 << (uint(int32(3)) % 32)
						v131 = l0
						v133 = v15
						v137 = v19 - v119
						for {
							v140 = v133 + v126
							v142 = v140 + int32(2648)
							v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
							v144 = v131 + v126
							v145 = int32(4)
							v146 = v144 + v145
							v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v147
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 8))) = v143
							v151 = v140 + int32(2656)
							v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
							v154 = v144 + int32(12)
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v155
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v152
							v159 = v140 + int32(2664)
							v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
							v162 = v144 + int32(20)
							v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8))) = v163
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8))) = v160
							v167 = v140 + int32(2672)
							v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
							v170 = v144 + int32(28)
							v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v171
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v168
							v174 = int32(32)
							v179 = v137 - v145
							if v179 != 0 {
								v131 = v131 + v174
								v133 = v133 + v174
								v137 = v179
								continue
							} else {
								break
							}
							break
						}
					}
				}
			}
		}
		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2776, 4)))
		v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v195 = v193
		v196 = v192
	} else {
		v195 = v17
		v196 = v16
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2776, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v196
	if v196 != 0 {
		v208 = m.G0
		v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		F_my_free(m, v209)
		mBase = m.M
		v211 = m.ExcPending
		if v211 != 0 {
			m.ExcPending = 0
			m.G0 = v208
			F__ZSt9terminatev(m)
			mBase = m.M
			v217 = m.ExcPending
			if v217 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN20XA_prepare_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	return v2 + v3 + int32(12)
}
func F__ZN20cmp_item_sort_stringD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16242480)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN21Condition_information9aggregateEP3THDPK16Diagnostics_area(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v124 int32
	_ = v124
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v335 int32
	_ = v335
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 688, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 1))))
	if v22&int32(4) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v335
L2:
	;
	v29 = l0 + int32(8)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v21, l1, v29)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v38 = v21
	goto L4
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 132, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int64)(m, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L9
	}
L5:
	;
	return int32(0)
L6:
	;
	if v32 != 0 {
		v335 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v38 = v36
	goto L4
L8:
	;
	v321 = int32(0)
	F_my_error(m, int32(1758), v321, v321)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L5
	} else {
		goto L107
	}
L9:
	;
	if v42 <= int64(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 688, 4)))
	v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))))
	if base.Ui64(v47) < base.Ui64(v42) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v50 = v42 & int64(3)
	if v50 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if base.Ui64(int64(4)) <= base.Ui64(v42) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	v80 = v38
	v81 = v20
	v83 = v42
	goto L12
L14:
	;
	goto L15
L15:
	;
	v59 = v20
	v61 = v42
	v65 = v50
	goto L16
L16:
	;
	if v59 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v80 = v59
	v81 = v68
	v83 = v70
	goto L12
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
	v68 = v66
	goto L20
L19:
	;
	v68 = int32(0)
	goto L20
L20:
	;
	v69 = int64(1)
	v70 = v61 - v69
	v72 = v65 - v69
	if v72 != int64(0) {
		v59 = v68
		v61 = v70
		v65 = v72
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v96 = v81
	v98 = v83
	goto L25
L23:
	;
	v124 = v80
	goto L24
L24:
	;
	v143 = v18
	goto L40
L25:
	;
	v103 = int32(0)
	if v96 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v124 = v112
	goto L24
L27:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 288, 4)))
	v106 = v105
	goto L29
L28:
	;
	v106 = v103
	goto L29
L29:
	;
	if v106 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 288, 4)))
	v108 = v107
	goto L32
L31:
	;
	v108 = v103
	goto L32
L32:
	;
	v109 = int32(0)
	if v108 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 288, 4)))
	v112 = v111
	goto L35
L34:
	;
	v112 = v109
	goto L35
L35:
	;
	if v112 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 288, 4)))
	v114 = v113
	goto L38
L37:
	;
	v114 = v109
	goto L38
L38:
	;
	v116 = v98 - int64(4)
	if v116 != int64(0) {
		v96 = v114
		v98 = v116
		goto L25
	} else {
		goto L39
	}
L39:
	;
	goto L26
L40:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v147 = int32(0)
	v148 = base.B2i32(v146 != v147)
	if v146 == v147 {
		v335 = v148
		goto L1
	} else {
		goto L42
	}
L41:
	;
	v335 = v148
	goto L1
L42:
	;
	v151 = int32(0)
	v152 = m.G0
	v154 = v152 - int32(32)
	m.G0 = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = int32(18521900)
	v158, v158__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v154, int32(12), v158, v158__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 2))) = uint16(v151)
	goto L45
L43:
	;
	m.G0 = v154 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v298
	if v298 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 12, 4))) = int32(18522012)
	v286 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 10, 1))) = uint8(v286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4))) = int32(10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 88, 8))) = base.I64_extend_i32_u(v279)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 80, 4))) = int32(16268648)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = int32(16267772)
	v298 = v281
	goto L43
L45:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	switch v163 {
	case 0:
		goto L61
	case 1:
		goto L60
	case 2:
		goto L59
	case 3:
		goto L58
	case 4:
		goto L57
	case 5:
		goto L56
	case 6:
		goto L55
	case 7:
		goto L54
	case 8:
		goto L53
	case 9:
		goto L52
	case 10:
		goto L51
	case 11:
		goto L50
	case 12:
		goto L49
	case 13:
		goto L48
	default:
		v298 = v151
		goto L43
	}
L46:
	;
	v279 = v257
	v281 = v258
	goto L44
L47:
	;
	v260 = int32(m.ExcTag)
	v261 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v154
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 1))))
	if v264 == int32(1) {
		goto L93
	} else {
		goto L94
	}
L48:
	;
	goto L87
L49:
	;
	v224 = F_strlen(m, v124)
	mBase = m.M
	F__ZN6String9set_asciiEPKcm(m, v154+int32(8), v124, v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L47
	} else {
		goto L79
	}
L50:
	;
	goto L73
L51:
	;
	v206 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(264))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L47
	} else {
		goto L72
	}
L52:
	;
	v202 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(236))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L47
	} else {
		goto L71
	}
L53:
	;
	v198 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(212))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L47
	} else {
		goto L70
	}
L54:
	;
	v194 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(188))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L47
	} else {
		goto L69
	}
L55:
	;
	v190 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(164))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L47
	} else {
		goto L68
	}
L56:
	;
	v186 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(140))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L47
	} else {
		goto L67
	}
L57:
	;
	v182 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(116))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L47
	} else {
		goto L66
	}
L58:
	;
	v178 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(92))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L47
	} else {
		goto L65
	}
L59:
	;
	v174 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(68))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L47
	} else {
		goto L64
	}
L60:
	;
	v170 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(44))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L47
	} else {
		goto L63
	}
L61:
	;
	v166 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v124+int32(20))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L47
	} else {
		goto L62
	}
L62:
	;
	v298 = v166
	goto L43
L63:
	;
	v298 = v170
	goto L43
L64:
	;
	v298 = v174
	goto L43
L65:
	;
	v298 = v178
	goto L43
L66:
	;
	v298 = v182
	goto L43
L67:
	;
	v298 = v186
	goto L43
L68:
	;
	v298 = v190
	goto L43
L69:
	;
	v298 = v194
	goto L43
L70:
	;
	v298 = v198
	goto L43
L71:
	;
	v298 = v202
	goto L43
L72:
	;
	v298 = v206
	goto L43
L73:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v210 = F_alloc_root(m, v208, int32(96))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v210 == int32(0) {
		v298 = v151
		goto L43
	} else {
		goto L78
	}
L75:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L47
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v221 = F__ZN4ItemC2EP3THD(m, v210, l1)
	mBase = m.M
	v279 = v220
	v281 = v221
	goto L44
L79:
	;
	v229 = F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m, l1, v154+int32(8))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L47
	} else {
		goto L80
	}
L80:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 1))))
	if v231 != int32(1) {
		v298 = v229
		goto L43
	} else {
		goto L81
	}
L81:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 1))) = uint8(v234)
	goto L82
L82:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	F_my_free(m, v236)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L47
	} else {
		goto L86
	}
L85:
	;
	v298 = v229
	goto L43
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v247 = F_alloc_root(m, v245, int32(96))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	if v247 == int32(0) {
		v298 = v151
		goto L43
	} else {
		goto L92
	}
L89:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L47
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 260, 4)))
	v258 = F__ZN4ItemC2EP3THD(m, v247, l1)
	mBase = m.M
	goto L46
L93:
	;
	v267 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 28, 1))) = uint8(v267)
	goto L96
L94:
	;
	goto L95
L95:
	;
	{
		m.ExcTag = uint32(v260)
		m.ExcVals[0] = uint64(v261)
		m.ExcPending = 1
	}
	goto L5
L96:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	F_my_free(m, v269)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L5
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L101:
	;
	v335 = int32(1)
	goto L1
L102:
	;
	goto L103
L103:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 792, 4)))
	v309 = m.T0[v308].(func(*base.Module, int32) int32)(m, v306)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L5
	} else {
		goto L104
	}
L104:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int32, int32, int32) int32)(m, v309, l1, v311, v16+int32(12))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L5
	} else {
		goto L105
	}
L105:
	;
	if v316 == int32(0) {
		v143 = v145
		goto L40
	} else {
		goto L106
	}
L106:
	;
	goto L41
L107:
	;
	v335 = int32(1)
	goto L1
}
func F__ZN21Delete_file_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	v14 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, int32(4))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v49 = int32(1)
			m.G0 = v8 + int32(16)
			return v49
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v23 = F_crc32_z(m, v19, v8+int32(12), int32(4))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v23
			} else {
			}
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v26 = int32(1)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v30 = l1 + v27>>(uint(v26)%32)
			if v27&v26 != 0 {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v25)), 0, 4)))
				v39 = v38
			} else {
				v39 = v25
			}
			v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v30, v8+int32(12), int32(4))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v40 != 0 {
					v49 = v26
					m.G0 = v8 + int32(16)
					return v49
				} else {
					v42 = F__ZN16Log_event_writer12write_footerEv(m, l1)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v49 = base.B2i32(v42 != int32(0))
						m.G0 = v8 + int32(16)
						return v49
					}
				}
			}
		}
	}
}
func F__ZN21Execute_sql_statement19execute_server_codeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = F__ZL19execute_server_codeP3THDPKcm(m, l1, v3, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN22Gcalc_poly_transporter13complete_ringEv(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v5 == v4 {
			v7 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4))) = v7
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v7
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v12 == int32(1) {
				v15 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = v15
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v18
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v15
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 48, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
				if v23 != v24 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = v5
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v58
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 52, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 52, 4)))
					if v26 != v27 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = v5
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v58
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 40, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
						if v29 != v30 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = v5
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v58
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 44, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4)))
							if v32 != v33 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4))) = v5
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v58
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v4
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v39
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4)))
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v43 == v44 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v41
								} else {
								}
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v47
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v44
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v52 - int32(1)
							}
						}
					}
				}
			}
		}
	} else {
	}
	v64 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v66 + int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v71-v72 <= v64 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(1)
	} else {
	}
	return int32(0)
}
func F__ZN22Histogram_json_builder4nextEPvj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v18 int64
	_ = v18
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v181 int64
	_ = v181
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v12 + int64(1)
	if l2 == int32(1) {
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v18 + int64(1)
	} else {
	}
	v22 = base.I64_extend_i32_u(l2)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v24 = v22 + v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v28 = v27 + v22
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v30 = v28 - v29
	if v30 < v29 {
		v33 = base.B2i32(v30 < int64(0))
		if v33|v26 == int32(0) {
			v85 = l0 + int32(88)
			F__ZN11Json_writer12start_objectEv(m, v85)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return int32(0)
			} else {
				v88 = int32(1)
				v90 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v88)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					if v90 != 0 {
						v203 = v88
						return v203
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
						v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
						if v24 == v95 {
							v97 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return int32(0)
							} else {
								if v97 == int32(0) {
									v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
									if v190 != v24 {
										v203 = int32(0)
										return v203
									} else {
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
										if v192 == int32(0) {
											v203 = int32(0)
											return v203
										} else {
											v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												if v195 == int32(0) {
													v203 = int32(0)
													return v203
												} else {
													return int32(1)
												}
											}
										}
									}
								} else {
									v203 = v88
									return v203
								}
							}
						} else {
							v102 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8613211))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								F__ZN11Json_writer10add_doubleEd(m, v102, base.F64_div(base.F64_convert_i32_u(l2), base.F64_convert_i64_u(v95)))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return int32(0)
								} else {
									v110 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8423903))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										v112 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
										F__ZN11Json_writer6add_llEx(m, v110, v112)
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											F__ZN11Json_writer10end_objectEv(m, v85)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v119 + int32(1)
												v181 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
												v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												if v190 != v24 {
													v203 = int32(0)
													return v203
												} else {
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
													if v192 == int32(0) {
														v203 = int32(0)
														return v203
													} else {
														v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																return int32(1)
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
					}
				}
			}
		} else {
			if v30 < int64(0) {
				if v26 == int32(0) {
					F__ZN11Json_writer12start_objectEv(m, l0+int32(88))
					mBase = m.M
					v167 = m.ExcPending
					if v167 != 0 {
						return int32(0)
					} else {
						v168 = int32(1)
						v170 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v168)
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							if v170 != 0 {
								v203 = v168
								return v203
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
								v181 = v22
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
								v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
								if v190 != v24 {
									v203 = int32(0)
									return v203
								} else {
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									if v192 == int32(0) {
										v203 = int32(0)
										return v203
									} else {
										v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
											return int32(0)
										} else {
											if v195 == int32(0) {
												v203 = int32(0)
												return v203
											} else {
												return int32(1)
											}
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v26 + int32(1)
					v181 = v28
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
					v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
					if v190 != v24 {
						v203 = int32(0)
						return v203
					} else {
						v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						if v192 == int32(0) {
							v203 = int32(0)
							return v203
						} else {
							v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
							mBase = m.M
							v196 = m.ExcPending
							if v196 != 0 {
								return int32(0)
							} else {
								if v195 == int32(0) {
									v203 = int32(0)
									return v203
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v26 + int32(1)
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				if v29 != v28 {
					v125 = l0 + int32(88)
					v127 = F__ZN11Json_writer10add_memberEPKc(m, v125, int32(8613211))
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						F__ZN11Json_writer10add_doubleEd(m, v127, base.F64_div(base.F64_convert_i64_s(v29), base.F64_convert_i64_u(v41)))
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							return int32(0)
						} else {
							v135 = F__ZN11Json_writer10add_memberEPKc(m, v125, int32(8423903))
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v137 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
								F__ZN11Json_writer6add_llEx(m, v135, v137)
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									F__ZN11Json_writer10end_objectEv(m, v125)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v146 + int32(1)
										if v29 == v28 {
											v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
											if v190 != v24 {
												v203 = int32(0)
												return v203
											} else {
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
												if v192 == int32(0) {
													v203 = int32(0)
													return v203
												} else {
													v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
													mBase = m.M
													v196 = m.ExcPending
													if v196 != 0 {
														return int32(0)
													} else {
														if v195 == int32(0) {
															v203 = int32(0)
															return v203
														} else {
															return int32(1)
														}
													}
												}
											}
										} else {
											F__ZN11Json_writer12start_objectEv(m, l0+int32(88))
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												return int32(0)
											} else {
												v156 = int32(1)
												v158 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v156)
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													return int32(0)
												} else {
													if v158 != 0 {
														v203 = v156
														return v203
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
														v181 = v30
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
														v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														if v190 != v24 {
															v203 = int32(0)
															return v203
														} else {
															v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
															if v192 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 == int32(0) {
																		v203 = int32(0)
																		return v203
																	} else {
																		return int32(1)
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
							}
						}
					}
				} else {
					if v41 != v24 {
						v125 = l0 + int32(88)
						v127 = F__ZN11Json_writer10add_memberEPKc(m, v125, int32(8613211))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							F__ZN11Json_writer10add_doubleEd(m, v127, base.F64_div(base.F64_convert_i64_s(v29), base.F64_convert_i64_u(v41)))
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								return int32(0)
							} else {
								v135 = F__ZN11Json_writer10add_memberEPKc(m, v125, int32(8423903))
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									v137 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
									F__ZN11Json_writer6add_llEx(m, v135, v137)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return int32(0)
									} else {
										F__ZN11Json_writer10end_objectEv(m, v125)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v146 + int32(1)
											if v29 == v28 {
												v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												if v190 != v24 {
													v203 = int32(0)
													return v203
												} else {
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
													if v192 == int32(0) {
														v203 = int32(0)
														return v203
													} else {
														v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																return int32(1)
															}
														}
													}
												}
											} else {
												F__ZN11Json_writer12start_objectEv(m, l0+int32(88))
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													v156 = int32(1)
													v158 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v156)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														return int32(0)
													} else {
														if v158 != 0 {
															v203 = v156
															return v203
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
															v181 = v30
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
															v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
															if v190 != v24 {
																v203 = int32(0)
																return v203
															} else {
																v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
																if v192 == int32(0) {
																	v203 = int32(0)
																	return v203
																} else {
																	v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
																	mBase = m.M
																	v196 = m.ExcPending
																	if v196 != 0 {
																		return int32(0)
																	} else {
																		if v195 == int32(0) {
																			v203 = int32(0)
																			return v203
																		} else {
																			return int32(1)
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
								}
							}
						}
					} else {
						v44 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v44 == int32(0) {
								if v29 == v28 {
									v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
									if v190 != v24 {
										v203 = int32(0)
										return v203
									} else {
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
										if v192 == int32(0) {
											v203 = int32(0)
											return v203
										} else {
											v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												if v195 == int32(0) {
													v203 = int32(0)
													return v203
												} else {
													return int32(1)
												}
											}
										}
									}
								} else {
									F__ZN11Json_writer12start_objectEv(m, l0+int32(88))
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return int32(0)
									} else {
										v156 = int32(1)
										v158 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v156)
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											return int32(0)
										} else {
											if v158 != 0 {
												v203 = v156
												return v203
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
												v181 = v30
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
												v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												if v190 != v24 {
													v203 = int32(0)
													return v203
												} else {
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
													if v192 == int32(0) {
														v203 = int32(0)
														return v203
													} else {
														v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																return int32(1)
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		}
	} else {
		if v26 == int32(0) {
			v85 = l0 + int32(88)
			F__ZN11Json_writer12start_objectEv(m, v85)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return int32(0)
			} else {
				v88 = int32(1)
				v90 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v88)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					if v90 != 0 {
						v203 = v88
						return v203
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
						v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
						if v24 == v95 {
							v97 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return int32(0)
							} else {
								if v97 == int32(0) {
									v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
									if v190 != v24 {
										v203 = int32(0)
										return v203
									} else {
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
										if v192 == int32(0) {
											v203 = int32(0)
											return v203
										} else {
											v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												if v195 == int32(0) {
													v203 = int32(0)
													return v203
												} else {
													return int32(1)
												}
											}
										}
									}
								} else {
									v203 = v88
									return v203
								}
							}
						} else {
							v102 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8613211))
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								F__ZN11Json_writer10add_doubleEd(m, v102, base.F64_div(base.F64_convert_i32_u(l2), base.F64_convert_i64_u(v95)))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return int32(0)
								} else {
									v110 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8423903))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int32(0)
									} else {
										v112 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
										F__ZN11Json_writer6add_llEx(m, v110, v112)
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											F__ZN11Json_writer10end_objectEv(m, v85)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v119 + int32(1)
												v181 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
												v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
												if v190 != v24 {
													v203 = int32(0)
													return v203
												} else {
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
													if v192 == int32(0) {
														v203 = int32(0)
														return v203
													} else {
														v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															if v195 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																return int32(1)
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
					}
				}
			}
		} else {
			v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			v56 = l0 + int32(88)
			v58 = F__ZN11Json_writer10add_memberEPKc(m, v56, int32(8613211))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				F__ZN11Json_writer10add_doubleEd(m, v58, base.F64_div(base.F64_convert_i64_s(v27), base.F64_convert_i64_u(v54)))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v66 = F__ZN11Json_writer10add_memberEPKc(m, v56, int32(8423903))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
						F__ZN11Json_writer6add_llEx(m, v66, v68)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							F__ZN11Json_writer10end_objectEv(m, v56)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v77 + int32(1)
								v85 = l0 + int32(88)
								F__ZN11Json_writer12start_objectEv(m, v85)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									v88 = int32(1)
									v90 = F__ZN22Histogram_json_builder19append_column_valueEPvb(m, l0, l1, v88)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										if v90 != 0 {
											v203 = v88
											return v203
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v22
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
											v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
											if v24 == v95 {
												v97 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
												mBase = m.M
												v98 = m.ExcPending
												if v98 != 0 {
													return int32(0)
												} else {
													if v97 == int32(0) {
														v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
														if v190 != v24 {
															v203 = int32(0)
															return v203
														} else {
															v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
															if v192 == int32(0) {
																v203 = int32(0)
																return v203
															} else {
																v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	if v195 == int32(0) {
																		v203 = int32(0)
																		return v203
																	} else {
																		return int32(1)
																	}
																}
															}
														}
													} else {
														v203 = v88
														return v203
													}
												}
											} else {
												v102 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8613211))
												mBase = m.M
												v103 = m.ExcPending
												if v103 != 0 {
													return int32(0)
												} else {
													F__ZN11Json_writer10add_doubleEd(m, v102, base.F64_div(base.F64_convert_i32_u(l2), base.F64_convert_i64_u(v95)))
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														return int32(0)
													} else {
														v110 = F__ZN11Json_writer10add_memberEPKc(m, v85, int32(8423903))
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															v112 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))))
															F__ZN11Json_writer6add_llEx(m, v110, v112)
															mBase = m.M
															v114 = m.ExcPending
															if v114 != 0 {
																return int32(0)
															} else {
																F__ZN11Json_writer10end_objectEv(m, v85)
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
																	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v119 + int32(1)
																	v181 = int64(0)
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v181
																	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
																	if v190 != v24 {
																		v203 = int32(0)
																		return v203
																	} else {
																		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
																		if v192 == int32(0) {
																			v203 = int32(0)
																			return v203
																		} else {
																			v195 = F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m, l0, l1)
																			mBase = m.M
																			v196 = m.ExcPending
																			if v196 != 0 {
																				return int32(0)
																			} else {
																				if v195 == int32(0) {
																					v203 = int32(0)
																					return v203
																				} else {
																					return int32(1)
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
}
func F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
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
	var v97 int32
	_ = v97
	var v117 int32
	_ = v117
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v117
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4396, 4)))
	v18 = v12
	v19 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	if l2 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v24 = int32(1)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 324, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v25, v18)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v28 != 0 {
		v117 = v24
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v33 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v18, l0, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v33 != 0 {
		v117 = v24
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v35 | int32(32768)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v40 != 0 {
		v18 = v40
		v19 = v39
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	v59 = l2
	v63 = int32(0) - l2<<(uint(int32(2))%32)
	goto L16
L14:
	;
	goto L15
L15:
	;
	v117 = int32(0)
	goto L1
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4444, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 60, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v69<<(uint(int32(2))%32)+v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 156, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 4))) = v56
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4396, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 64, 8))) = v78
	v80 = int32(1)
	v82 = v74 + int32(24)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 324, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32) int32)(m, v56, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	if v85 != 0 {
		v117 = v80
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	v88 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v82, l0, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	if v88 != 0 {
		v117 = v80
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 52, 4))) = v90 | int32(32768)
	v97 = v59 - int32(1)
	if v97 != 0 {
		v59 = v97
		v63 = v63 + int32(4)
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L17
}
func F__ZN22select_union_recursiveD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16843280)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16843020)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v55 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10-int32(4))), 0, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = v15 * int32(76)
	goto L4
L4:
	;
	v26 = v21 + v10
	v28 = v26 - int32(12)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v29 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v32)
	goto L9
L7:
	;
	goto L8
L8:
	;
	v46 = v21 - int32(76)
	if v46 != 0 {
		v21 = v46
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(28))), 0, 4)))
	F_my_free(m, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L5
L16:
	;
	return
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55-int32(4))), 0, 4)))
	if v60 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v66 = v60 * int32(76)
	goto L19
L19:
	;
	v71 = v66 + v55
	v73 = v71 - int32(12)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v74 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
	goto L24
L22:
	;
	goto L23
L23:
	;
	v91 = v66 - int32(76)
	if v91 != 0 {
		v66 = v91
		goto L19
	} else {
		goto L29
	}
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71-int32(28))), 0, 4)))
	F_my_free(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L13
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	goto L20
}
func F__ZN23Field_datetime_with_dec8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v71 float64
	_ = v71
	var v73 int32
	_ = v73
	var v74 float64
	_ = v74
	var v77 float64
	_ = v77
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(12), int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return float64(0)
	} else {
		v18 = v6 + int32(12)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		switch v21 {
		case 0:
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v77 = base.F64_convert_i32_u(v32 + (v33*int32(100) + v36*int32(10000)))
		case 1:
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
			v44 = int32(100)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v47 = int32(10000)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v65 = base.I64_extend_i32_u(v42+(v43*v44+v46*v47)) + base.I64_extend_i32_u(v52+(v53*v44+v56*v47))*int64(1000000)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
			v71 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v66), float64(1e+06)), base.F64_convert_i64_u(v65))
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))))
			if v73 != 0 {
				v74 = base.F64_neg(v71)
			} else {
				v74 = v71
			}
			v77 = v74
		case 2:
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v65 = base.I64_extend_i32_u(v22 + (v23*int32(100) + v26*int32(10000)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
			v71 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v66), float64(1e+06)), base.F64_convert_i64_u(v65))
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))))
			if v73 != 0 {
				v74 = base.F64_neg(v71)
			} else {
				v74 = v71
			}
			v77 = v74
		default:
			v65 = int64(0)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
			v71 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v66), float64(1e+06)), base.F64_convert_i64_u(v65))
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 1))))
			if v73 != 0 {
				v74 = base.F64_neg(v71)
			} else {
				v74 = v71
			}
			v77 = v74
		}
		m.G0 = v6 + int32(48)
		return v77
	}
}
func F__ZN23Mrr_simple_index_reader11skip_recordEPvPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 276, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 260, 4)))
		v12 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v11, l1, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN23Mrr_simple_index_reader4initEP7handlerP15st_range_seq_ifPvjjP14Key_parametersP11Lifo_bufferP17st_buffer_manager(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v26 int32
	_ = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l3, l4, l5)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 260, 4))) = v13
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v19 = int32(0)
		v20, v20__h = base.Simd_p_v128_load(m, l2, v19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 365, 1))) = uint8(v19)
		v26 = int32(base.Ui32(l5)>>(uint(int32(3))%32)) & int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 364, 1))) = uint8(v26)
		base.Simd_p_v128_store(m, l1, int32(264), v20, v20__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4))) = v18
		return v19
	}
}
func F__ZN24Histogram_binary_builder4nextEPvj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 float64
	_ = v25
	var v26 float64
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 float64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 float64
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v8 + int64(1)
	if l2 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v14 + int64(1)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v20 = v18 + base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v22 == v23 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v25 = base.F64_convert_i64_u(v20)
	v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	if base.F64_gt(v25, base.F64_mul(v26, base.F64_convert_i32_u(v22+int32(1)))) == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 300, 4)))
	m.T0[v37].(func(*base.Module, int32, int32, int32))(m, v34, l1, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 520, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32) float64)(m, v44, v45, v46)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	switch v51 {
	case 0:
		goto L12
	case 1:
		goto L11
	default:
		goto L10
	}
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v68 = v66 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v68 == v70 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v64 = base.I32_trunc_sat_f64_u(base.F64_mul(v49, float64(65535)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v42<<(uint(int32(1))%32))), 0, 2))) = uint16(v64)
	goto L10
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	v56 = base.I32_trunc_sat_f64_u(base.F64_mul(v49, float64(255)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v42)), 0, 1))) = uint8(v56)
	goto L10
L13:
	;
	v73 = v66
	v74 = v68
	goto L14
L14:
	;
	v79 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	if base.F64_lt(base.F64_mul(v79, base.F64_convert_i32_u(v73+int32(2))), v25) == int32(0) {
		goto L4
	} else {
		goto L16
	}
L15:
	;
	goto L4
L16:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	switch v88 {
	case 0:
		goto L19
	case 1:
		goto L18
	default:
		goto L17
	}
L17:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v106 = v104 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v106 != v108 {
		v73 = v104
		v74 = v106
		goto L14
	} else {
		goto L20
	}
L18:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v97 = v94 + v74<<(uint(int32(1))%32)
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-int32(2))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))) = uint16(v100)
	goto L17
L19:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v89)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v74)), 0, 1))) = uint8(v92)
	goto L17
L20:
	;
	goto L15
}
func F__ZN24ha_partition_inplace_ctxD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16071844)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = v11
	v16 = v2
	v17 = v2
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v16)), 0, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v29 = v15
	goto L8
L8:
	;
	v33 = v17 + int32(1)
	if base.Ui32(v33) < base.Ui32(v29) {
		v15 = v29
		v16 = v16 + int32(4)
		v17 = v33
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v29 = v28
	goto L8
L11:
	;
	goto L5
}
func F__ZN24set_var_collation_client5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	if v8 == int32(1) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		if v12 != int32(17) {
			v26 = int32(0)
			m.G0 = v5 + int32(16)
			return v26
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(8448656)
			F_my_error(m, int32(1231), int32(0), v5)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v26 = int32(1)
				m.G0 = v5 + int32(16)
				return v26
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(8448656)
		F_my_error(m, int32(1231), int32(0), v5)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v26 = int32(1)
			m.G0 = v5 + int32(16)
			return v26
		}
	}
}
func F__ZN25Lex_extended_collation_st11set_by_nameEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	v11 = v8 + int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = int32(666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4))) = int32(667)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 144, 4))) = v25
	goto L1
L1:
	;
	v27 = int32(8714424)
	goto L5
L2:
	;
	m.G0 = v8 + int32(224)
	return v130
L3:
	;
	if v71-v73 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	goto L6
L6:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v71 = F_tolower(m, v69)
	mBase = m.M
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v73 = F_tolower(m, v72)
	mBase = m.M
	goto L3
L8:
	;
	v39 = l1 + int32(1)
	v40 = v27
	v41 = int32(7)
	v42 = v34
	goto L11
L9:
	;
	v61 = v27
	goto L10
L10:
	;
	v67 = v61
	v69 = int32(0)
	goto L7
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v44 == int32(0) {
		v67 = v40
		v69 = v42
		goto L7
	} else {
		goto L13
	}
L12:
	;
	v61 = v56
	goto L10
L13:
	;
	if v41 == int32(0) {
		v67 = v40
		v69 = v42
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if v42 != v44 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = F_tolower(m, v42)
	mBase = m.M
	v51 = F_tolower(m, v44)
	mBase = m.M
	if v50 != v51 {
		v67 = v40
		v69 = v42
		goto L7
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v53 = int32(1)
	v56 = v40 + v53
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v57 != 0 {
		v39 = v39 + v53
		v40 = v56
		v41 = v41 - v53
		v42 = v57
		goto L11
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L12
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18486672, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v85
	v91 = F_my_snprintf(m, v8+int32(160), int32(64), int32(8505742), v8)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v113)
	v117 = F_my_collation_get_by_name(m, v8+int32(8), l1, l2)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L23
	} else {
		goto L30
	}
L23:
	;
	return int32(0)
L24:
	;
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v95)
	v101 = F_my_collation_get_by_name(m, v8+int32(8), v8+int32(160), l2)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v101 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc(m, v8+int32(8), l1)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L23
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v101
	v130 = v4
	goto L2
L29:
	;
	v130 = int32(1)
	goto L2
L30:
	;
	if v117 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc(m, v8+int32(8), l1)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L23
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v117
	v130 = v4
	goto L2
L34:
	;
	v130 = int32(1)
	goto L2
}
func F__ZN25Lock_wait_timeout_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	if l2 == int32(1205) {
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v10)
		return v10
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v16 != int32(0))
		}
	}
}
func F__ZN25Log_to_file_event_handler4initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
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
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	v5 = m.G0
	v7 = v5 - int32(512)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1912, 1))))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v7 + int32(512)
	return int32(0)
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407260, 0, 4)))
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397812, 0, 1))))
	if v61 != 0 {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v56 = F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m, l0+int32(960), v53, int32(1), int32(2))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L21
	} else {
		goto L23
	}
L8:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v18 != 0 {
		v53 = v17
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L14
L11:
	;
	goto L10
L12:
	;
	v49 = F_fn_format(m, v7, v7, int32(8953159), int32(8596518), int32(3))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L21
	} else {
		goto L22
	}
L13:
	;
	goto L12
L14:
	;
	v22 = v7
	v23 = int32(27398944)
	v24 = int32(502)
	goto L17
L16:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v40)
	goto L13
L17:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v26)
	if v26 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v30 = int32(1)
	v31 = v22 + v30
	v35 = v24 - v30
	if v35 != 0 {
		v22 = v31
		v23 = v23 + v30
		v24 = v35
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	return int32(0)
L22:
	;
	v53 = v49
	goto L7
L23:
	;
	goto L6
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407256, 0, 4)))
	if v65 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v106 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1912, 1))) = uint8(v106)
	goto L3
L27:
	;
	v102 = F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m, l0+int32(8), v99, int32(1), int32(2))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L21
	} else {
		goto L42
	}
L28:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v66 != 0 {
		v99 = v65
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L34
L31:
	;
	goto L30
L32:
	;
	v97 = F_fn_format(m, v7, v7, int32(8953159), int32(8596553), int32(3))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L21
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	v70 = v7
	v71 = int32(27398944)
	v72 = int32(507)
	goto L37
L36:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v88)
	goto L33
L37:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v74)
	if v74 == int32(0) {
		goto L33
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	v78 = int32(1)
	v79 = v70 + v78
	v83 = v72 - v78
	if v83 != 0 {
		v70 = v79
		v71 = v71 + v78
		v72 = v83
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v99 = v97
	goto L27
L42:
	;
	goto L26
}
func F__ZN25Log_to_file_event_handler7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 770, 1))))
	if v2 == int32(1) {
		v5 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 770, 1))) = uint8(v5)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 4)))
		F__ZN9MYSQL_LOG5closeEj(m, l0+int32(8), int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1722, 1))))
			if v20 == int32(1) {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1722, 1))) = uint8(v23)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(964))), 0, 4)))
				F__ZN9MYSQL_LOG5closeEj(m, l0+int32(960), int32(0))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1722, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1722, 1))) = uint8(v23)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(964))), 0, 4)))
			F__ZN9MYSQL_LOG5closeEj(m, l0+int32(960), int32(0))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN25Rowid_filter_sorted_array3addEPvPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	v7 = l0 + int32(40)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v10 == v11 {
		v14 = F_alloc_dynamic(m, v8)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v43 = int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v9 + v14
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v22 + v23*v9
				if v9 == int32(0) {
					v43 = int32(0)
				} else {
					base.MemoryCopy(m, v14, l2, v9)
					v43 = int32(0)
				}
			}
			return base.B2i32(v43 != int32(0))
		}
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v31 + int32(1)
		if v9 != 0 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			base.MemoryCopy(m, v35, l2, v9)
		} else {
		}
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v37 + v9
		v43 = int32(0)
		return base.B2i32(v43 != int32(0))
	}
}
func F__ZN25Sj_materialization_picker9set_emptyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v2)
	return
}
func F__ZN26Deadlock_detection_visitor10leave_nodeEP11MDL_context(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v5 - v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v9 != v6 {
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
			v17 = l1 + int32(104)
			v18 = F___pthread_mutex_lock(m, v17)
			mBase = m.M
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4))) = v19 + int32(1)
			v23 = F___pthread_mutex_unlock(m, v17)
			mBase = m.M
			return
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 4)))
					if base.Ui32(v27+v29) < base.Ui32(v34+v36) {
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
						v42 = l1 + int32(104)
						v43 = F___pthread_mutex_lock(m, v42)
						mBase = m.M
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 72, 4))) = v44 + int32(1)
						v48 = F___pthread_mutex_unlock(m, v42)
						mBase = m.M
						if v39 == int32(0) {
						} else {
							v52 = v39 + int32(104)
							v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 1))))
							if v54 != 0 {
								v55 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 1))) = uint8(v55)
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 4)))
								if v57 != 0 {
									v69 = F_pthread_cond_signal(m, v39+int32(128))
									mBase = m.M
								} else {
								}
							} else {
								v58 = F___pthread_mutex_lock(m, v52)
								mBase = m.M
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 72, 4)))
								v61 = v59 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 72, 4))) = v61
								if v61 != 0 {
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 4)))
									if v63 == int32(0) {
									} else {
										v69 = F_pthread_cond_signal(m, v39+int32(128))
										mBase = m.M
									}
								}
							}
							v71 = F___pthread_mutex_unlock(m, v52)
							mBase = m.M
						}
					}
					return
				}
			}
		}
	}
}
func F__ZN26Field_varstring_compressed14make_new_fieldEP11st_mem_rootP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int64
	_ = v92
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v112 int32
	_ = v112
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	v6, v6__h = 0x0, 0x0
	v13 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 552, 4)))
	if v15 != int32(3) {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 332, 4)))
		v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			v37 = F_memdup_root(m, l1, l0, v35)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				if v37 == int32(0) {
					return int32(0)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 484, 4)))
					v45 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 116, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = l2
					v48, v48__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v37, int32(48), v48, v48__h)
					base.Simd_p_v128_store(m, v37, int32(72), v6, v6__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 1))) = uint8(v45)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
					if v44 != 0 {
						v58 = int32(2544)
					} else {
						v58 = int32(2545)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = v55 & v58
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 196, 4)))
					m.T0[v62].(func(*base.Module, int32))(m, v37)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v65 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 89, 1))) = uint8(v65)
						v154 = v37
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 148, 4))) = v162
						return v154
					}
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 348, 4)))
		if v18 != 0 {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 332, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = F_memdup_root(m, l1, l0, v35)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 == int32(0) {
						return int32(0)
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 484, 4)))
						v45 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 116, 4))) = v45
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = l2
						v48, v48__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v37, int32(48), v48, v48__h)
						base.Simd_p_v128_store(m, v37, int32(72), v6, v6__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 1))) = uint8(v45)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
						if v44 != 0 {
							v58 = int32(2544)
						} else {
							v58 = int32(2545)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = v55 & v58
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 196, 4)))
						m.T0[v62].(func(*base.Module, int32))(m, v37)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 89, 1))) = uint8(v65)
							v154 = v37
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 148, 4))) = v162
							return v154
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 356, 4)))
			if v19 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 332, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = F_memdup_root(m, l1, l0, v35)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 484, 4)))
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 116, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = l2
							v48, v48__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v37, int32(48), v48, v48__h)
							base.Simd_p_v128_store(m, v37, int32(72), v6, v6__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 1))) = uint8(v45)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
							if v44 != 0 {
								v58 = int32(2544)
							} else {
								v58 = int32(2545)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = v55 & v58
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 196, 4)))
							m.T0[v62].(func(*base.Module, int32))(m, v37)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v65 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 89, 1))) = uint8(v65)
								v154 = v37
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 148, 4))) = v162
								return v154
							}
						}
					}
				}
			} else {
				v23 = F_alloc_root(m, l1, int32(152))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v23 == int32(0) {
						return int32(0)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 13, 1))))
						if v80&int32(16) != 0 {
							v83 = int32(223)
						} else {
							v83 = int32(255)
						}
						v84 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v84
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16040584)
						v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = v92
						v94, v94__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v23, int32(40), v94, v94__h)
						base.Simd_p_v128_store(m, v23, int32(56), v6, v6__h)
						base.Simd_p_v128_store(m, v23, int32(72), v6, v6__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 2))) = uint16(v84)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 103, 1))) = uint8(v84)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 102, 1))) = uint8(v74)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = v73
						base.Simd_p_v128_store(m, v23, int32(116), v6, v6__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4))) = v84
						v112 = base.B2i32(v76 == v84)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v112
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = v84
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 8))) = int64(4607182418800017408)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 100, 2))) = uint16(v84)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(8953159)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16041176)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 136, 4))) = v77
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 140, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 144, 4))) = v83
						v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 1))))
						if v130&int32(16) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = v112 | int32(128)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4))) = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(16056460)
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 612, 4)))
						v140 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 612, 4))) = v139 + v140
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = l2 + int32(168)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v143
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4))) = v149 - v140
						v154 = v23
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 148, 4))) = v162
						return v154
					}
				}
			}
		}
	}
}
func F__ZN26Query_compressed_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16754380)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v7 != 0 {
		F_my_free(m, v7)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16754308)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v18 != 0 {
				F_my_free(m, v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v29 == int32(0) {
						F_my_free(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
						if v32&int32(1) == int32(0) {
							F_my_free(m, l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						} else {
							F_my_free(m, v29)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F_my_free(m, l0)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									m.ExcPending = 0
									m.G0 = v4
									F__ZSt9terminatev(m)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v29 == int32(0) {
					F_my_free(m, l0)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
					if v32&int32(1) == int32(0) {
						F_my_free(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						F_my_free(m, v29)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F_my_free(m, l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16754308)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v18 != 0 {
			F_my_free(m, v18)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v29 == int32(0) {
					F_my_free(m, l0)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
					if v32&int32(1) == int32(0) {
						F_my_free(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						F_my_free(m, v29)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F_my_free(m, l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v29 == int32(0) {
				F_my_free(m, l0)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
				if v32&int32(1) == int32(0) {
					F_my_free(m, l0)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					F_my_free(m, v29)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F_my_free(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN26Start_encryption_log_event15write_data_bodyEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v9)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v11
	v13 = int32(1)
	v17 = F__ZN16Log_event_writer10write_dataEPKhm(m, l1, v7+int32(15), v13)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 != 0 {
			v33 = v13
			m.G0 = v7 + int32(16)
			return v33
		} else {
			v24 = F__ZN16Log_event_writer10write_dataEPKhm(m, l1, v7+int32(8), int32(4))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 != 0 {
					v33 = v13
					m.G0 = v7 + int32(16)
					return v33
				} else {
					v29 = F__ZN16Log_event_writer10write_dataEPKhm(m, l1, l0-int32(-64), int32(12))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						v33 = base.B2i32(v29 != int32(0))
						m.G0 = v7 + int32(16)
						return v33
					}
				}
			}
		}
	}
}
func F__ZN27Binlog_checkpoint_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16754504)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v20 == int32(0) {
			return l0
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
			if v23&int32(1) == int32(0) {
				return l0
			} else {
				F_my_free(m, v20)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN27Default_object_creation_ctxC2EPK15charset_info_stS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16844116)
	return l0
}
func F__ZN27Frame_range_current_row_top18pre_next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	v6 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(96))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 < int32(0) {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
			if v10 != int32(1) {
			} else {
				v13 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v13)
			}
		} else {
			v13 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v13)
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v15 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l1
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v22 = v18 + v19*base.I32_wrap_i64(l1)
			if base.Ui32(v17) < base.Ui32(v22) {
				v24 = v17
			} else {
				v24 = v22
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v24
			return
		}
	}
}
func F__ZN27No_such_table_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v10 == v8 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	} else {
	}
	v14 = int32(8)
	if l2 == int32(1146) {
		v25 = v14
		v26 = l0 + v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v27 + int32(1)
	} else {
		if l2 == int32(1932) {
			v25 = v14
			v26 = l0 + v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v27 + int32(1)
		} else {
			if l2 == int32(4091) {
				v25 = v14
				v26 = l0 + v25
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v27 + int32(1)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				if v22 != int32(2) {
				} else {
					v25 = int32(12)
					v26 = l0 + v25
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v27 + int32(1)
				}
			}
		}
	}
	return base.B2i32(l2 == int32(1146)) | base.B2i32(l2 == int32(1932)) | base.B2i32(l2 == int32(4091))
}
func F__ZN27my_var_sp_row_field_by_name3setEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v16 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v25 = m.G0
		v27 = v25 - int32(16)
		m.G0 = v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(0)
		v33 = v20 << (uint(int32(2)) % 32)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v35)), 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 568, 4)))
		v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 116, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v33)), 0, 4)))
			v50 = F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_(m, v40, v27+int32(12), v47+int32(24), l0+int32(32))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				if v50 == int32(0) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 116, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v33)), 0, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 568, 4)))
					v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v57)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 116, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v63<<(uint(int32(2))%32))), 0, 4)))
						v68 = F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m, l1, v67, v12+int32(12))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v71 = v68
							v72 = int32(16)
							m.G0 = v27 + v72
							m.G0 = v12 + v72
							return base.B2i32(v71 != int32(0))
						}
					}
				} else {
					v71 = int32(1)
					v72 = int32(16)
					m.G0 = v27 + v72
					m.G0 = v12 + v72
					return base.B2i32(v71 != int32(0))
				}
			}
		}
	}
}
func F__ZN28Column_definition_attributes16frm_unpack_basicEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v3
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v5
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
	v9 = v7 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v9)
	return
}
func F__ZN28Format_description_log_event20master_version_splitC2EPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v3)
	v21 = F_strtoul(m, l1, v12+int32(12), int32(10))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if base.Ui32(int32(255)) < base.Ui32(v21) {
			v58 = l1
			v62 = v58
			v63 = int32(0)
			v64 = v3
			v65 = v3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v63)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v65)
			v73 = F_strstr(m, v62, int32(8798007))
			mBase = m.M
			if v73 != 0 {
				v78 = int32(1)
			} else {
				v75 = F_strstr(m, v62, int32(8863682))
				mBase = m.M
				v78 = base.B2i32(v75 != int32(0))
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78
			m.G0 = v12 + int32(16)
			return l0
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
			if v28 != int32(46) {
				v58 = l1
				v62 = v58
				v63 = int32(0)
				v64 = v3
				v65 = v3
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v63)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v65)
				v73 = F_strstr(m, v62, int32(8798007))
				mBase = m.M
				if v73 != 0 {
					v78 = int32(1)
				} else {
					v75 = F_strstr(m, v62, int32(8863682))
					mBase = m.M
					v78 = base.B2i32(v75 != int32(0))
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78
				m.G0 = v12 + int32(16)
				return l0
			} else {
				v32 = v27 + int32(1)
				v36 = F_strtoul(m, v32, v12+int32(12), int32(10))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if base.Ui32(int32(255)) < base.Ui32(v36) {
						v58 = v32
						v62 = v58
						v63 = int32(0)
						v64 = v3
						v65 = v3
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v63)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v65)
						v73 = F_strstr(m, v62, int32(8798007))
						mBase = m.M
						if v73 != 0 {
							v78 = int32(1)
						} else {
							v75 = F_strstr(m, v62, int32(8863682))
							mBase = m.M
							v78 = base.B2i32(v75 != int32(0))
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78
						m.G0 = v12 + int32(16)
						return l0
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
						v45 = v41 + base.B2i32(v42 == int32(46))
						v49 = F_strtoul(m, v45, v12+int32(12), int32(10))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if base.Ui32(int32(255)) < base.Ui32(v49) {
								v62 = v45
								v63 = int32(0)
								v64 = v3
								v65 = v3
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
								v62 = v53 + base.B2i32(v54 == int32(46))
								v63 = v36
								v64 = v49
								v65 = v21
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v63)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v65)
							v73 = F_strstr(m, v62, int32(8798007))
							mBase = m.M
							if v73 != 0 {
								v78 = int32(1)
							} else {
								v75 = F_strstr(m, v62, int32(8863682))
								mBase = m.M
								v78 = base.B2i32(v75 != int32(0))
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78
							m.G0 = v12 + int32(16)
							return l0
						}
					}
				}
			}
		}
	}
}
func F__ZN28Select_fetch_protocol_binary8send_eofEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16248, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4)))
	v8 = base.B2i32(v6 == int32(5))
	if v8 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10064, 8))) = int64(-1)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4)))
		switch v13 - int32(4) {
		case 0:
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10476, 4)))
			if v16 != 0 {
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v17 + v19
			}
		case 1, 2:
		default:
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10476, 4)))
			if v22 != 0 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 536, 8))) = int64(0)
				v28 = int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 688, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4)))
				v28 = v27
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = v28
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 564, 1))))
			if v32 != 0 {
				v33 = int32(4)
			} else {
				v33 = int32(2)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 556, 4))) = v33
			if v32 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 560, 4))) = int32(4)
			}
		}
	} else {
	}
	return v8
}
func F__ZN28subselect_rowid_merge_engineD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	v2 = int32(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16780688)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L5
L2:
	;
	goto L3
L3:
	;
	goto L28
L4:
	;
	goto L3
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	F_my_free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L26
	} else {
		goto L27
	}
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v14 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v16 = v2
	v18 = v14
	v19 = v2
	goto L12
L10:
	;
	goto L11
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 404, 4)))
	if v52 != int32(2) {
		goto L4
	} else {
		goto L24
	}
L12:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v16)), 0, 4)))
	if v23 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	goto L17
L15:
	;
	v38 = v18
	goto L16
L16:
	;
	v42 = v19 + int32(1)
	if base.Ui32(v42) < base.Ui32(v38) {
		v16 = v16 + int32(4)
		v18 = v38
		v19 = v42
		goto L12
	} else {
		goto L23
	}
L17:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	F_my_free(m, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v38 = v37
	goto L16
L19:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	F_my_bitmap_free(m, v23+int32(48))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	goto L13
L24:
	;
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 352, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 404, 4))) = v55
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 644, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L7
	} else {
		goto L25
	}
L25:
	;
	goto L6
L26:
	;
	return int32(0)
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	F_delete_queue(m, l0+int32(112))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	return l0
L30:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN29Frame_rows_current_row_bottom18pre_next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = l1
	return
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = v6
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 900, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v9 = v18
	goto L3
}
func F__ZN29Json_schema_dependent_schemasD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16748488)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		F_my_hash_free(m, l0+int32(32))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN29Sys_var_charset_collation_map13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		m.T0[v8].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		base.MemoryCopy(m, int32(27403632), v16, int32(72))
		return int32(0)
	}
}
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__Z11ut_get_namePK5trx_tPKc(m, v7+int32(4), int32(0), v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
		v22 = base.B2i32(v20 < int32(0))
		if v20 < int32(0) {
			v23 = v17
		} else {
			v23 = v7 + int32(4)
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		if v20 < int32(0) {
			v25 = v24
		} else {
			v25 = v20
		}
		v26 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v23, v25)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			v28 = int32(m.ExcTag)
			v29 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
			if v32 < int32(0) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v36 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v40 == int32(0) {
					} else {
						v44 = F_malloc_usable_size(m, v36)
						mBase = m.M
						v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
					}
				}
				F_dlfree(m, v36)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v28)
				m.ExcVals[0] = uint64(v29)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
			if v50 < int32(0) {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v54 == int32(0) {
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v58 == int32(0) {
					} else {
						v62 = F_malloc_usable_size(m, v54)
						mBase = m.M
						v65 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v62))
					}
				}
				F_dlfree(m, v54)
				mBase = m.M
			} else {
			}
			m.G0 = v7 + int32(16)
			return l0
		}
	}
}
func F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F__Z12dtuple_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPK8dtuple_t(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
