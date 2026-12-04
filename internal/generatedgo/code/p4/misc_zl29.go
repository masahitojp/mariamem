package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, v4, v6, int32(2), int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v13
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v13
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 232, 4)))
			if v19 != 0 {
				v23 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v4+int32(10564), v4, int32(0))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = v23
					return v25
				}
			} else {
				v25 = v13
				return v25
			}
		}
	} else {
		v13 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v13
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v13
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 232, 4)))
		if v19 != 0 {
			v23 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v4+int32(10564), v4, int32(0))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				return v25
			}
		} else {
			v25 = v13
			return v25
		}
	}
}
func F__ZL29create_json_schema_annotationP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16750632)
		} else {
		}
		return v7
	}
}
func F__ZL29innodb_binlog_prealloc_threadv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int64
	_ = v203
	var v206 int32
	_ = v206
	var v212 int64
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int64
	_ = v252
	var v258 int64
	_ = v258
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v316 int64
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	v11 = F_my_thread_init(m)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v14 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733302), int32(8704550), int32(2159))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L1
	} else {
		goto L111
	}
L4:
	;
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = F___pthread_mutex_lock(m, int32(27589352))
	mBase = m.M
	goto L8
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477218), int32(8704550), int32(2127))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L1
	} else {
		goto L110
	}
L8:
	;
	v30 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589520, 0, 8)))
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589528, 0, 8)))
	if base.Ui64(v30) < base.Ui64(v34) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v407 = F___pthread_mutex_unlock(m, int32(27589352))
	mBase = m.M
	F_lf_pinbox_put_pins(m, v14)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L1
	} else {
		goto L102
	}
L10:
	;
	if base.Ui64(v32) < base.Ui64(v30) {
		goto L94
	} else {
		goto L95
	}
L11:
	;
	if base.Ui64(v32) < base.Ui64(v34) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v38 = F___pthread_mutex_unlock(m, int32(27589352))
	mBase = m.M
	v40 = F___pthread_mutex_lock(m, int32(27614572))
	mBase = m.M
	v42 = v34 + int64(1)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614408, 0, 4)))
	v45 = m.G0
	v47 = v45 - int32(4336)
	m.G0 = v47
	v49 = int32(11)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v51 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 8))) = v42
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 48, 4))) = v56
	v64 = F_snprintf(m, v47+int32(320), int32(4000), int32(8708725), v47+int32(48))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	v308 = v49
	goto L15
L15:
	;
	m.G0 = v47 + int32(4336)
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8)))
	if v316 == int64(-1) {
		goto L74
	} else {
		goto L75
	}
L16:
	;
	v68 = F__Z32os_file_create_subdirs_if_neededPKc(m, v47+int32(320))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v72 = int32(0)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v80 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v47+int32(320), v72, int32(100), base.B2i32(v75 != v72), v47+int32(4335))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4335, 1))))
	if v82 != int32(1) {
		v296 = v49
		v297 = v80
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v300 = F__Z18os_file_close_funci(m, v297)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L73
	}
L20:
	;
	v85 = m.G1
	v94 = v80
	goto L21
L21:
	;
	v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	v103 = F__Z16os_file_set_sizePKciyb(m, v47+int32(320), v94, base.I64_extend_i32_u(v44)<<(uint(v100)%64), int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L23
	}
L22:
	;
	if v14 != 0 {
		v250 = v14
		goto L57
	} else {
		goto L58
	}
L23:
	;
	if v103 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v108 = v47 - int32(-64)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v110)
	if v109 <= v110 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	goto L26
L26:
	;
	goto L22
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v47 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v47 + int32(320)
	F__Z15sql_print_errorPKcz(m, int32(8861397), v47+int32(16))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L43
	}
L28:
	;
	goto L27
L29:
	;
	if v109 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	if base.Ui32(v109-int32(120)) <= base.Ui32(int32(82)) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v159 = F_strmake(m, v108, v157, int32(255))
	mBase = m.M
	goto L28
L32:
	;
	v118 = int32(8875231)
	goto L34
L33:
	;
	v118 = int32(8875191)
	goto L34
L34:
	;
	v157 = v118
	goto L31
L35:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v152 != 0 {
		goto L28
	} else {
		goto L42
	}
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(int32(2))%32)+int32(15919680))), 0, 4)))
	v129 = F_strmake(m, v108, v127, int32(255))
	mBase = m.M
	goto L35
L37:
	;
	goto L38
L38:
	;
	v131 = F_strerror_r(m, v109, v108, int32(256))
	mBase = m.M
	v133 = F_strstr(m, v108, int32(8521739))
	mBase = m.M
	if v133 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 13, 1))))
	if v136 != int32(58) {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v140 = v133 + int32(14)
	v141 = F_strlen(m, v140)
	mBase = m.M
	v143 = v141 + int32(1)
	if v143 == int32(0) {
		goto L35
	} else {
		goto L41
	}
L41:
	;
	base.MemoryCopy(m, v133+int32(13), v140, v143)
	goto L35
L42:
	;
	v157 = int32(8521725)
	goto L31
L43:
	;
	v176 = F__Z18os_file_close_funci(m, v94)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	F__Z19os_file_delete_funcPKc(m, v47+int32(320))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v182 = int32(60000000)
	v186 = m.G0
	v187 = int32(16)
	v188 = v186 - v187
	m.G0 = v188
	v190 = int32(1000000)
	v191 = base.I32_div_u_s(v182, v190)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8))) = base.I64_extend_i32_u(v191)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 8))) = base.I64_extend_i32_u(v182 - v191*v190)
	v199 = m.G0
	v201 = v199 - v187
	m.G0 = v201
	if v188 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v231 = int32(0)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v239 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v47+int32(320), v231, int32(100), base.B2i32(v234 != v231), v47+int32(4335))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L1
	} else {
		goto L54
	}
L47:
	;
	v223 = int32(16)
	m.G0 = v201 + v223
	m.G0 = v188 + v223
	goto L46
L48:
	;
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 8)))
	if base.Ui64(int64(1000000)) <= base.Ui64(v203) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v220 = F_pselect(m, int32(0))
	mBase = m.M
	goto L47
L51:
	;
	v206 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = int32(28)
	goto L47
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4))) = int32(0)
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4))) = base.I32_wrap_i64(v203) * int32(1000)
	v218 = F_pselect(m, v201)
	mBase = m.M
	goto L47
L54:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4335, 1))))
	if v241 != 0 {
		v94 = v239
		goto L21
	} else {
		goto L55
	}
L55:
	;
	v296 = v49
	v297 = v239
	goto L19
L56:
	;
	v283 = int32(0)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589600, 0, 4)))
	F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m, v285, v42, v44, int32(-1), v283)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L1
	} else {
		goto L72
	}
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 8))) = v42
	v252 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(72), 8))), uint64(v252))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(80), 8))), uint64(v252))
	v258 = int64(-1)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(88), 8))), uint64(v258))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(96), 8))), uint64(v258))
	v267 = F_lf_hash_insert(m, int32(27589608), v250, v47-int32(-64))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L1
	} else {
		goto L62
	}
L58:
	;
	v243 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	if v243 != 0 {
		v250 = v243
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v246 = int32(0)
	F_my_error(m, int32(1041), v246, v246)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	if v267 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v42
	if v267 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	if v14 != 0 {
		goto L56
	} else {
		goto L70
	}
L66:
	;
	v274 = int32(8410030)
	goto L68
L67:
	;
	v274 = int32(8522327)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v274
	F__Z15sql_print_errorPKcz(m, int32(8518495), v47)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	F_lf_pinbox_put_pins(m, v250)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	goto L56
L72:
	;
	v296 = v283
	v297 = v94
	goto L19
L73:
	;
	v308 = v296
	goto L15
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8))) = v42
	goto L76
L75:
	;
	goto L76
L76:
	;
	v321 = int32(27614600)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614600, 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614600, 0, 4))) = v323 + v44<<(uint(v325)%32)
	v330 = F___pthread_mutex_unlock(m, int32(27614572))
	mBase = m.M
	v332 = F___pthread_mutex_lock(m, int32(27589352))
	mBase = m.M
	if v308 != 0 {
		goto L3
	} else {
		goto L77
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589528, 0, 8))) = v42
	if v30 == int64(-1) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v338 = int32(3)
	v341 = base.I32_wrap_i64(v42) & v338 << (uint(v338) % 32)
	v342 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v341, int32(27589568), 8))), uint64(v342))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v341, int32(27589536), 8))), uint64(v342))
	v349 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v42))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v42))
	goto L80
L79:
	;
	goto L80
L80:
	;
	if v32 == int64(-1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589520, 0, 8))) = v42
	goto L83
L82:
	;
	goto L83
L83:
	;
	v359 = int32(27589380)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589380, 0, 4)))
	if v361 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L8
L85:
	;
	v365 = F___private_cond_signal(m, v359, int32(1))
	mBase = m.M
	goto L84
L86:
	;
	goto L87
L87:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589380, 12, 4)))
	if v366 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v368 = int32(27589388)
	goto L91
L89:
	;
	goto L90
L90:
	;
	goto L84
L91:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589388, 0, 4)))
	v375 = base.AtomicRmwCmpxchg32(m, v368, int32(0), v371, v371+int32(1))
	if v371 != v375 {
		goto L91
	} else {
		goto L93
	}
L92:
	;
	F___wasilibc_futex_wake_wasix(m, v368, int32(1))
	mBase = m.M
	goto L90
L93:
	;
	goto L92
L94:
	;
	v387 = F___pthread_mutex_unlock(m, int32(27589352))
	mBase = m.M
	F__Z27fsp_binlog_tablespace_closey(m, v30-int64(1))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L1
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27614612, 0, 1))))
	if v399 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v393 = F___pthread_mutex_lock(m, int32(27589352))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589520, 0, 8))) = v32 + int64(1)
	goto L8
L98:
	;
	v405 = F___pthread_cond_timedwait(m, int32(27589380), int32(27589352), int32(0))
	mBase = m.M
	goto L101
L99:
	;
	goto L100
L100:
	;
	goto L9
L101:
	;
	goto L8
L102:
	;
	v410 = int32(0)
	v412 = m.G1
	v414 = v412 + int32(368)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v410
	if v415 == v410 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	return
L104:
	;
	goto L103
L105:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 144, 1))))
	if v420 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v425 = F_pthread_mutex_destroy(m, v415+int32(56))
	mBase = m.M
	v428 = F_pthread_cond_destroy(m, v415+int32(4))
	mBase = m.M
	v430 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	v431 = int32(18968600)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	v435 = v433 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v435
	if v435 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v440 = F_pthread_cond_signal(m, int32(18968856))
	mBase = m.M
	goto L109
L108:
	;
	goto L109
L109:
	;
	v442 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	F___wrap_free(m, v415)
	mBase = m.M
	goto L104
L110:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL29innodb_io_capacity_max_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4)))
	if base.Ui32(v9) < base.Ui32(v11) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v9
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8830563), v7+int32(16))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621324, 0, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v9
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1210), int32(8428300), v7)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4))) = v9
				m.G0 = v7 + int32(32)
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621328, 0, 4))) = v9
		m.G0 = v7 + int32(32)
		return
	}
}
func F__ZL29instant_alter_column_possibleRK12dict_table_tPK18Alter_inplace_infoPK22ha_table_option_structPK5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v77 int32
	_ = v77
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v94 int32
	_ = v94
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v231 int32
	_ = v231
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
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
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int64
	_ = v374
	var v376 int64
	_ = v376
	var v378 int64
	_ = v378
	var v381 int64
	_ = v381
	var v386 int64
	_ = v386
	var v388 int64
	_ = v388
	var v389 int64
	_ = v389
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v773 int32
	_ = v773
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v795 int32
	_ = v795
	var v827 int64
	_ = v827
	var v840 int32
	_ = v840
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int64
	_ = v862
	var v863 int64
	_ = v863
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v901, v901__h uint64
	_, _ = v901, v901__h
	var v923 int32
	_ = v923
	var v924, v924__h uint64
	_, _ = v924, v924__h
	var v927, v927__h uint64
	_, _ = v927, v927__h
	var v930, v930__h uint64
	_, _ = v930, v930__h
	var v933, v933__h uint64
	_, _ = v933, v933__h
	var v936, v936__h uint64
	_, _ = v936, v936__h
	var v940 int32
	_ = v940
	var v943, v943__h uint64
	_, _ = v943, v943__h
	var v948 int32
	_ = v948
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1025 int32
	_ = v1025
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1135 int32
	_ = v1135
	var v1140 int32
	_ = v1140
	var v1143 int32
	_ = v1143
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1161 int32
	_ = v1161
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1220 int32
	_ = v1220
	var v1243 int32
	_ = v1243
	var v1291 int32
	_ = v1291
	v6 = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 2))))
	if v29&int32(1060) == v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v1291
L2:
	;
	v1291 = int32(0)
	goto L1
L3:
	;
	v827 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if v827&int64(2147483648) != int64(0) {
		v1291 = v6
		goto L1
	} else {
		goto L164
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v34 != 0 {
		v1291 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 644, 4)))
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 112, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v36) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	if v28 != 0 {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	if v179 != 0 {
		goto L2
	} else {
		goto L20
	}
L10:
	;
	v43 = v36 & int32(-4)
	v49 = v37 + int32(424)
	v51 = v43
	v55, v55__h = 0x0, 0x0
	goto L13
L11:
	;
	v111 = v6
	v113 = v6
	goto L12
L12:
	;
	v142 = v113*int32(120) + v37 - int32(-64)
	v143 = v36 - v113
	v144 = v111
	goto L17
L13:
	;
	v77 = int32(0)
	v90, v90__h = base.Simd_p_fx675(m, v49-int32(360), v49-int32(240), v49-int32(120), v49, v55, v55__h, 0x400000004, 0x400000004)
	v94 = v51 - int32(4)
	if v94 != 0 {
		v49 = v49 + int32(480)
		v51 = v94
		v55, v55__h = v90, v90__h
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v97, v97__h = base.Simd_p_fx96(m, v90, v90__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v97, v97__h)
	v102 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v36 == v43 {
		v179 = v102
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	v111 = v102
	v113 = v43
	goto L12
L17:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v167 = v144 + base.B2i32(v164 == int32(4))
	v171 = v143 - int32(1)
	if v171 != 0 {
		v142 = v142 + int32(120)
		v143 = v171
		v144 = v167
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v179 = v167
	goto L9
L19:
	;
	goto L18
L20:
	;
	goto L8
L21:
	;
	v231 = v28
	goto L24
L22:
	;
	goto L23
L23:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	v288 = v286 & int32(32)
	if v288 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 25, 1))))
	if v253&int32(32) != 0 {
		v1291 = v6
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 60, 4)))
	if v256 != 0 {
		v231 = v256
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v289 = int32(40)
	goto L30
L29:
	;
	v289 = int32(788)
	goto L30
L30:
	;
	if v288 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v292 = int32(20)
	goto L33
L32:
	;
	v292 = int32(788)
	goto L33
L33:
	;
	v293 = int32(0)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 588, 4)))
	if v294 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 116, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v307 = v295
	v309 = v299 - int32(-64)
	v311 = v293
	v314 = v6
	v315 = v6
	v318 = v6
	v319 = v6
	goto L37
L35:
	;
	v455 = v293
	v458 = v6
	v459 = v6
	v462 = v6
	v463 = v6
	goto L36
L36:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v475 = v473 & int32(1023)
	v476 = v475 + v458
	if base.Ui32(int32(1019)) < base.Ui32(v476) {
		v1291 = v6
		goto L1
	} else {
		goto L84
	}
L37:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 124, 4)))
	if v332 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v455 = v432
	v458 = v434
	v459 = v435
	v462 = v437
	v463 = v438
	goto L36
L39:
	;
	v444 = v307 + int32(4)
	if base.Ui32(v444) < base.Ui32(v295+v294<<(uint(int32(2))%32)) {
		v307 = v444
		v309 = v329
		v311 = v432
		v314 = v434
		v315 = v435
		v318 = v437
		v319 = v438
		goto L37
	} else {
		goto L83
	}
L40:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	if v333 != int32(1) {
		v432 = v311
		v434 = v314
		v435 = v315
		v437 = v318
		v438 = v319
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 132, 4)))
	if v336 != 0 {
		v432 = v311
		v434 = v314
		v435 = v315
		v437 = v318
		v438 = v319
		goto L39
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4)))
	if v337 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 102, 1))))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	v344 = base.B2i32(v338&v339 != int32(0))
	goto L47
L46:
	;
	v344 = int32(0)
	goto L47
L47:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 152, 4)))
	v349 = m.T0[v348].(func(*base.Module, int32) int32)(m, v331)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	return int32(0)
L49:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 240, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32) int32)(m, v353)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L48
	} else {
		goto L53
	}
L50:
	;
	v432 = v311 + base.B2i32(v337 != int32(0))
	v434 = v314 + int32(1)
	v435 = v420
	v437 = v419 + v318
	v438 = v424 + v319
	goto L39
L51:
	;
	if base.Ui32(v289) <= base.Ui32(v402) {
		goto L71
	} else {
		goto L72
	}
L52:
	;
	if v356 == int32(15) {
		v402 = v349
		goto L51
	} else {
		goto L63
	}
L53:
	;
	v359 = v356 - int32(249)
	if base.Ui32(int32(6)) < base.Ui32(v359) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	if int32(1)<<(uint(v359)%32)&int32(79) == int32(0) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 148, 4)))
	switch v370 - int32(1) {
	case 0:
		goto L62
	case 1:
		goto L61
	case 2:
		goto L60
	case 3:
		goto L59
	default:
		v389 = int64(0)
		goto L57
	case 7:
		goto L58
	}
L56:
	;
	v402 = v392
	goto L51
L57:
	;
	v392 = base.I32_wrap_i64(v389)
	goto L56
L58:
	;
	v388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 8)))
	v389 = v388
	goto L57
L59:
	;
	v386 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))))
	v392 = base.I32_wrap_i64(v386)
	goto L56
L60:
	;
	v378 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))))
	v381 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(2))), 0, 1))))
	v392 = base.I32_wrap_i64(v378 | v381<<(uint(int64(16))%64))
	goto L56
L61:
	;
	v376 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))))
	v392 = base.I32_wrap_i64(v376)
	goto L56
L62:
	;
	v374 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))))
	v392 = base.I32_wrap_i64(v374)
	goto L56
L63:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v349) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v397&int32(1) != 0 {
		v402 = v349
		goto L51
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	if v344 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L66
L68:
	;
	v401 = int32(0)
	goto L70
L69:
	;
	v401 = v349
	goto L70
L70:
	;
	v419 = v349
	v420 = v315
	v424 = v401
	goto L50
L71:
	;
	if v344 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(int32(255)) < base.Ui32(v402) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v410 = int32(0)
	goto L76
L75:
	;
	v410 = v292
	goto L76
L76:
	;
	v419 = v292
	v420 = v315 + int32(2)
	v424 = v410
	goto L50
L77:
	;
	v415 = int32(2)
	goto L79
L78:
	;
	v415 = int32(1)
	goto L79
L79:
	;
	if v344 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v418 = int32(0)
	goto L82
L81:
	;
	v418 = v402
	goto L82
L82:
	;
	v419 = v402
	v420 = v415 + v315
	v424 = v418
	goto L50
L83:
	;
	goto L38
L84:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if v481&int32(16320) == int32(64) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v486 = int32(19)
	goto L87
L86:
	;
	v486 = int32(13)
	goto L87
L87:
	;
	v487 = v486 + v463
	v488 = v486 + v462
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
	v493 = int32(base.Ui32(v473)>>(uint(int32(20))%32)) & int32(1023)
	if base.Ui32(v493) < base.Ui32(v475) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v495 = int32(12)
	v505 = v475*v495 + v489 - v495
	v506 = v487
	v508 = v488
	v509 = v455
	v510 = v475
	v513 = v459
	goto L91
L89:
	;
	v647 = v487
	v649 = v488
	v650 = v455
	v654 = v459
	goto L90
L90:
	;
	if base.Ui32(v475) < base.Ui32(v493) {
		goto L131
	} else {
		goto L132
	}
L91:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 1, 1))))
	if v528&int32(1) == int32(0) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v647 = v629
	v649 = v631
	v650 = v632
	v654 = v634
	goto L90
L93:
	;
	v639 = v510 - int32(1)
	if base.Ui32(v493) < base.Ui32(v639) {
		v505 = v505 - int32(12)
		v506 = v629
		v508 = v631
		v509 = v632
		v510 = v639
		v513 = v634
		goto L91
	} else {
		goto L130
	}
L94:
	;
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(8))), 0, 2))))
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(10))), 0, 1))))
	v616 = int32(base.Ui32(v606|v609<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if v616 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L95:
	;
	if base.Ui32(v289) <= base.Ui32(v586) {
		goto L115
	} else {
		goto L116
	}
L96:
	;
	v534 = v509 + int32(1)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4)))
	v536 = int32(1023)
	if v535&v536 == v536 {
		v629 = v506
		v631 = v508
		v632 = v534
		v634 = v513
		goto L93
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(8))), 0, 2))))
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505+int32(10))), 0, 1))))
	v556 = int32(base.Ui32(v546|v549<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if v556 != 0 {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 12, 4)))
	if v540 == int32(0) {
		v629 = v506
		v631 = v508
		v632 = v534
		v634 = v513
		goto L93
	} else {
		goto L100
	}
L100:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 16, 4)))
	v585 = v534
	v586 = v543
	goto L95
L101:
	;
	v629 = v506 + v556
	v631 = v508 + v556
	v632 = v509
	v634 = v513
	goto L93
L102:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4)))
	v579 = int32(1023)
	if v578&v579 == v579 {
		v629 = v506
		v631 = v508
		v632 = v509
		v634 = v513
		goto L93
	} else {
		goto L114
	}
L103:
	;
	if v557&int32(1) != 0 {
		goto L101
	} else {
		goto L113
	}
L104:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(v556) < base.Ui32(int32(256)) {
		goto L103
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 4)))
	v566 = int32(1023)
	if v565&v566 != v566 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	if v557&int32(1) == int32(0) {
		goto L102
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 16, 4)))
	if v570 != int32(-2) {
		v585 = v509
		v586 = v570
		goto L95
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v599 = v506
	v600 = v509
	v603 = v513 + int32(1)
	goto L94
L112:
	;
	goto L111
L113:
	;
	goto L102
L114:
	;
	goto L101
L115:
	;
	v599 = v506 + v292
	v600 = v585
	v603 = v513 + int32(2)
	goto L94
L116:
	;
	goto L117
L117:
	;
	if base.Ui32(int32(255)) < base.Ui32(v586) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v597 = int32(2)
	goto L120
L119:
	;
	v597 = int32(1)
	goto L120
L120:
	;
	v599 = v506 + v586
	v600 = v585
	v603 = v597 + v513
	goto L94
L121:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 5, 2))))
	if base.Ui32(v289) <= base.Ui32(v625) {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v616) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v621&int32(1) != 0 {
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v629 = v599
	v631 = v508 + v616
	v632 = v600
	v634 = v603
	goto L93
L126:
	;
	goto L125
L127:
	;
	v629 = v599
	v631 = v508 + v292
	v632 = v600
	v634 = v603
	goto L93
L128:
	;
	goto L129
L129:
	;
	v629 = v599
	v631 = v625 + v508
	v632 = v600
	v634 = v603
	goto L93
L130:
	;
	goto L92
L131:
	;
	v669 = v475
	goto L133
L132:
	;
	v669 = v493
	goto L133
L133:
	;
	v670 = int32(12)
	v680 = v669*v670 + v489 - v670
	v681 = v647
	v682 = v669
	v684 = v650
	v688 = v654
	goto L134
L134:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 1, 1))))
	if v703&int32(1) == int32(0) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v734 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L136:
	;
	v733 = v682 - int32(1)
	if v733 != 0 {
		v680 = v680 - int32(12)
		v681 = v726
		v682 = v733
		v684 = v727
		v688 = v729
		goto L134
	} else {
		goto L143
	}
L137:
	;
	v726 = v681
	v727 = v684 + int32(1)
	v729 = v688
	goto L136
L138:
	;
	goto L139
L139:
	;
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680+int32(8))), 0, 2))))
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680+int32(10))), 0, 1))))
	v722 = int32(base.Ui32(v712|v715<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if v722 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v726 = v681 + v722
	v727 = v684
	v729 = v688
	goto L136
L141:
	;
	goto L142
L142:
	;
	v726 = v681
	v727 = v684
	v729 = v688 + int32(1)
	goto L136
L143:
	;
	goto L135
L144:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v751&int32(1) != 0 {
		goto L150
	} else {
		goto L151
	}
L145:
	;
	v737 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 2))))
	if v737&int32(1056) == int32(0) {
		v748 = v726
		v749 = v729
		v750 = v476
		goto L144
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v748 = v726 + int32(20)
	v749 = v729 + int32(2)
	v750 = v476 + int32(1)
	goto L144
L148:
	;
	goto L147
L149:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(int32(base.Ui32(v780+v778)>>(uint(int32(1))%32))) <= base.Ui32(v777) {
		v1291 = v6
		goto L1
	} else {
		goto L155
	}
L150:
	;
	v761 = int32(base.Ui32(v727+int32(7))>>(uint(int32(3))%32)) + v748 + v749 + int32(5)
	if base.Ui32(int32(16383)) < base.Ui32(v761) {
		v1291 = v6
		goto L1
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v765 = int32(255)
	v773 = v748 + v750<<(uint(base.B2i32(base.Ui32(v765) < base.Ui32(v750))|base.B2i32(base.Ui32(v765) < base.Ui32(v748)))%32) + int32(6)
	if base.Ui32(int32(16382)) < base.Ui32(v773) {
		v1291 = v6
		goto L1
	} else {
		goto L154
	}
L153:
	;
	v777 = v761
	v778 = int32(-132)
	goto L149
L154:
	;
	v777 = v773
	v778 = int32(-137)
	goto L149
L155:
	;
	if l4 == int32(0) {
		goto L3
	} else {
		goto L156
	}
L156:
	;
	if v751&int32(1) != 0 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if base.Ui32(int32(base.Ui32(v795+v780)>>(uint(int32(1))%32))) <= base.Ui32(v649) {
		v1291 = v6
		goto L1
	} else {
		goto L163
	}
L158:
	;
	if base.Ui32(int32(16383)) < base.Ui32(v649) {
		v1291 = v6
		goto L1
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	if base.Ui32(int32(16382)) < base.Ui32(v649) {
		v1291 = v6
		goto L1
	} else {
		goto L162
	}
L161:
	;
	v795 = int32(-132)
	goto L157
L162:
	;
	v795 = int32(-137)
	goto L157
L163:
	;
	goto L3
L164:
	;
	if v827&int64(5669081952813056) == int64(0) {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	if v827&int64(9009024615842816) != int64(0) {
		v1291 = v6
		goto L1
	} else {
		goto L171
	}
L166:
	;
	if v827&int64(9008852817151104) == int64(0) {
		goto L165
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v840&int32(30) != 0 {
		v1291 = v6
		goto L1
	} else {
		goto L170
	}
L169:
	;
	v1291 = v6
	goto L1
L170:
	;
	goto L165
L171:
	;
	if v827&int64(128) != int64(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v852 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 105, 2))))
	if v852&int32(2176) != 0 {
		v1291 = v6
		goto L1
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	if v827&int64(4503599627370496) == int64(0) {
		goto L179
	} else {
		goto L180
	}
L175:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 176, 4)))
	v856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 1))))
	v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v856 != v857 {
		v1291 = v6
		goto L1
	} else {
		goto L176
	}
L176:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 20, 4)))
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if v859 != v860 {
		v1291 = v6
		goto L1
	} else {
		goto L177
	}
L177:
	;
	v862 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 24, 8)))
	v863 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
	if v862 != v863 {
		v1291 = v6
		goto L1
	} else {
		goto L178
	}
L178:
	;
	goto L174
L179:
	;
	return int32(1)
L180:
	;
	goto L181
L181:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v872&int32(1) != 0 {
		v1291 = v6
		goto L1
	} else {
		goto L182
	}
L182:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v876 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 644, 4)))
	if v877 == int32(0) {
		v1291 = v6
		goto L1
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 588, 4)))
	if v1074 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L186:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 112, 4)))
	v881 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v877) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	if v1025 == int32(0) {
		goto L2
	} else {
		goto L198
	}
L188:
	;
	v889 = v877 & int32(-4)
	v895 = v880 + int32(424)
	v897 = v889
	v901, v901__h = 0x0, 0x0
	goto L191
L189:
	;
	v957 = v881
	v960 = v881
	goto L190
L190:
	;
	v988 = v960*int32(120) + v880 - int32(-64)
	v989 = v877 - v960
	v990 = v957
	goto L195
L191:
	;
	v923 = int32(0)
	v936, v936__h = base.Simd_p_fx675(m, v895-int32(360), v895-int32(240), v895-int32(120), v895, v901, v901__h, 0x400000004, 0x400000004)
	v940 = v897 - int32(4)
	if v940 != 0 {
		v895 = v895 + int32(480)
		v897 = v940
		v901, v901__h = v936, v936__h
		goto L191
	} else {
		goto L193
	}
L192:
	;
	v943, v943__h = base.Simd_p_fx96(m, v936, v936__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v943, v943__h)
	v948 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
	if v877 == v889 {
		v1025 = v948
		goto L187
	} else {
		goto L194
	}
L193:
	;
	goto L192
L194:
	;
	v957 = v948
	v960 = v889
	goto L190
L195:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 4)))
	v1013 = v990 + base.B2i32(v1010 == int32(4))
	v1017 = v989 - int32(1)
	if v1017 != 0 {
		v988 = v988 + int32(120)
		v989 = v1017
		v990 = v1013
		goto L195
	} else {
		goto L197
	}
L196:
	;
	v1025 = v1013
	goto L187
L197:
	;
	goto L196
L198:
	;
	goto L185
L199:
	;
	return int32(1)
L200:
	;
	goto L201
L201:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 116, 4)))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1092 = v1079
	v1093 = int32(0)
	v1094 = v1083 - int32(-64)
	goto L202
L202:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 4)))
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1115)), 132, 4)))
	if v1116 == int32(0) {
		v1220 = v1093
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v1291 = int32(1)
	goto L1
L204:
	;
	v1243 = v1092 + int32(4)
	if base.Ui32(v1243) < base.Ui32(v1079+v1074<<(uint(int32(2))%32)) {
		v1092 = v1243
		v1093 = v1220
		v1094 = v1114
		goto L202
	} else {
		goto L219
	}
L205:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 4)))
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 124, 4)))
	if v1120 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	if v1121 != int32(1) {
		v1220 = v1093
		goto L204
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v1129 = v1126 + v1093*int32(20)
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 9, 1))))
	if v1130&int32(4) == int32(0) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	goto L208
L210:
	;
	v1220 = v1093 + int32(1)
	goto L204
L211:
	;
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 1, 1))))
	if v1135&int32(1) == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 8, 4)))
	if v1140 == int32(0) {
		goto L210
	} else {
		goto L213
	}
L213:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v1147 = int32(base.Ui32(v1143)>>(uint(int32(10))%32)) & int32(1023)
	if v1147 == int32(0) {
		goto L210
	} else {
		goto L214
	}
L214:
	;
	v1150 = int32(12)
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
	v1161 = v1147 * v1150
	goto L215
L215:
	;
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152-v1150+v1161)), 0, 4)))
	if v1183 == v1129 {
		goto L2
	} else {
		goto L217
	}
L216:
	;
	goto L210
L217:
	;
	v1186 = v1161 - int32(12)
	if v1186 != 0 {
		v1161 = v1186
		goto L215
	} else {
		goto L218
	}
L218:
	;
	goto L216
L219:
	;
	goto L203
}
