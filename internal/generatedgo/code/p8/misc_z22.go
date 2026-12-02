package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z22destroy_background_thdP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v8 = F__my_thread_var(m)
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	F_set_mysys_var(m, v9)
	mBase = m.M
	F__Z15set_current_thdP3THD(m, l0)
	mBase = m.M
	v12 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4))) = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8)))
	if v17 == int64(0) {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8))) = v20
		v24 = v16
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 8))) = v17
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
		v24 = v23
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10328, 4))) = int32(0)
	v27 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10308, 4))) = v27
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, l0+int32(5428), v24+int32(108), v34)
	mBase = m.M
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v36 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0
	} else {
	}
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	F_thr_lock_info_init(m, l0+int32(5192), v40)
	mBase = m.M
	v45 = base.AtomicRmwAdd32(m, int32(0), int32(27395808), int32(1))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	m.T0[v47].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return
	} else {
		v50 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(368))), 0, 4))) = v8
		v55 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4))) = int32(0)
		v59 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(368))), 0, 4))) = v4
		v63 = int32(0)
		v65 = m.G1
		v67 = v65 + int32(368)
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v63
		if v68 == v63 {
		} else {
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 144, 1))))
			if v73 == int32(0) {
			} else {
				v78 = F_pthread_mutex_destroy(m, v68+int32(56))
				mBase = m.M
				v81 = F_pthread_cond_destroy(m, v68+int32(4))
				mBase = m.M
				v83 = F___pthread_mutex_lock(m, int32(18966624))
				mBase = m.M
				v84 = int32(18966424)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
				v88 = v86 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v88
				if v88 == int32(0) {
					v93 = F_pthread_cond_signal(m, int32(18966680))
					mBase = m.M
				} else {
				}
				v95 = F___pthread_mutex_unlock(m, int32(18966624))
				mBase = m.M
				F___wrap_free(m, v68)
				mBase = m.M
			}
		}
		v98 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(368))), 0, 4))) = v8
		return
	}
}
func F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v208 int32
	_ = v208
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v375 int32
	_ = v375
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	v15 = m.G0
	v17 = v15 - int32(1024)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v23 = int32(base.Ui32(v19)>>(uint(int32(20))%32)) & int32(1023)
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v26 = v24 + v23
	goto L3
L2:
	;
	v26 = v23
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v27 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v36 = int32(base.Ui32(v30)>>(uint(int32(10))%32))&int32(1023) - int32(3)
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	m.G0 = v17 + int32(1024)
	return
L7:
	;
	base.MemoryFill(m, v17, int32(0), v36)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v43 = F___wrap_calloc(m, int32(1), (v26+v36)<<(uint(int32(2))%32))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v43
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v49
	v52 = F__ZnwmRKSt9nothrow_t(m, v49, int32(16486836))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 288, 4)))
	base.MemoryCopy(m, v52, v56, v49)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v62 = int32(base.Ui32(v58)>>(uint(int32(20))%32)) & int32(1023)
	if v62 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v70 = int32(0)
	goto L19
L17:
	;
	goto L18
L18:
	;
	if l3 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v80 = v63 + v70<<(uint(int32(5))%32)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 24, 4)))
	v83 = v81 & int32(1023)
	if v83 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v208 = v70 + int32(1)
	if v208 != v62 {
		v70 = v208
		goto L19
	} else {
		goto L33
	}
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
	v88 = v81 & int32(3)
	if v88 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v99 = v86 + v83<<(uint(int32(2))%32) - int32(4)
	v100 = v88
	goto L26
L24:
	;
	v127 = v83
	goto L25
L25:
	;
	if base.Ui32(v83) < base.Ui32(int32(4)) {
		goto L21
	} else {
		goto L29
	}
L26:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	v114 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v110&int32(1023))), 0, 1))) = uint8(v114)
	v119 = v100 - v114
	if v119 != 0 {
		v99 = v99 - int32(4)
		v100 = v119
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v127 = v83 - v88
	goto L25
L28:
	;
	goto L27
L29:
	;
	v145 = v86 + v127<<(uint(int32(2))%32) - int32(16)
	v148 = v127
	goto L30
L30:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(12))), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v159 = int32(1023)
	v162 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v158&v159)), 0, 1))) = uint8(v162)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(8))), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v167&v159)), 0, 1))) = uint8(v162)
	v173 = int32(4)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v173)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v176&v159)), 0, 1))) = uint8(v162)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v183&v159)), 0, 1))) = uint8(v162)
	v192 = v148 - v173
	if v192 != 0 {
		v145 = v145 - int32(16)
		v148 = v192
		goto L30
	} else {
		goto L32
	}
L31:
	;
	goto L21
L32:
	;
	goto L31
L33:
	;
	goto L20
L34:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 588, 4)))
	if v391 != 0 {
		goto L52
	} else {
		goto L53
	}
L35:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v226 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v237 = int32(0)
	goto L37
L37:
	;
	v247 = v229 + v237<<(uint(int32(5))%32)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 24, 4)))
	v250 = v248 & int32(1023)
	if v250 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L34
L39:
	;
	v375 = v237 + int32(1)
	if v375 != v226 {
		v237 = v375
		goto L37
	} else {
		goto L51
	}
L40:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 20, 4)))
	v255 = v248 & int32(3)
	if v255 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v266 = v253 + v250<<(uint(int32(2))%32) - int32(4)
	v267 = v255
	goto L44
L42:
	;
	v294 = v250
	goto L43
L43:
	;
	if base.Ui32(v250) < base.Ui32(int32(4)) {
		goto L39
	} else {
		goto L47
	}
L44:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 8, 4)))
	v281 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v277&int32(1023))), 0, 1))) = uint8(v281)
	v286 = v267 - v281
	if v286 != 0 {
		v266 = v266 - int32(4)
		v267 = v286
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v294 = v250 - v255
	goto L43
L46:
	;
	goto L45
L47:
	;
	v312 = v253 + v294<<(uint(int32(2))%32) - int32(16)
	v315 = v294
	goto L48
L48:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(12))), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 8, 4)))
	v326 = int32(1023)
	v329 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v325&v326)), 0, 1))) = uint8(v329)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(8))), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v334&v326)), 0, 1))) = uint8(v329)
	v340 = int32(4)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v340)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v343&v326)), 0, 1))) = uint8(v329)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v350&v326)), 0, 1))) = uint8(v329)
	v359 = v315 - v340
	if v359 != 0 {
		v312 = v312 - int32(16)
		v315 = v359
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L39
L50:
	;
	goto L49
L51:
	;
	goto L38
L52:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v393 = int32(0)
	v401 = v393
	v402 = v393
	v403 = v393
	v404 = v393
	goto L55
L53:
	;
	v508 = v55
	goto L54
L54:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 344, 4)))
	v514 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l2+int32(12), v513)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L10
	} else {
		goto L73
	}
L55:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411+v402)), 0, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 124, 4)))
	if v414 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v508 = v494
	goto L54
L57:
	;
	v493 = v404 + int32(1)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 588, 4)))
	if base.Ui32(v493) < base.Ui32(v495) {
		v401 = v485
		v402 = v402 + int32(4)
		v403 = v486
		v404 = v493
		goto L55
	} else {
		goto L72
	}
L58:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+v17)), 0, 1))))
	if v460 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L59:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	if v417 == int32(1) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v424 = int32(base.Ui32(v420)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v424) <= base.Ui32(v403) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v437 = F___wrap_malloc(m, int32(72))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L10
	} else {
		goto L65
	}
L62:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v435 = v426 + (v403-v424)<<(uint(int32(5))%32)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v435 = v431 + v403<<(uint(int32(5))%32)
	goto L61
L65:
	;
	v439 = int32(2)
	v440 = v403 << (uint(v439) % 32)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v441+v443<<(uint(v439)%32))), 0, 4))) = v437
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v440+v450<<(uint(v439)%32))), 0, 4)))
	F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm(m, l0, v392, v413, v435, v454, v403)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L10
	} else {
		goto L66
	}
L66:
	;
	v485 = v401
	v486 = v403 + int32(1)
	goto L57
L67:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v465 = F___wrap_malloc(m, int32(72))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L10
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v485 = v401 + int32(1)
	v486 = v403
	goto L57
L70:
	;
	v468 = v401 << (uint(int32(2)) % 32)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+v469)), 0, 4))) = v465
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+v468)), 0, 4)))
	F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm(m, l0, v392, v413, v463+v401*int32(20), v477, v401)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L10
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	goto L56
L73:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 352, 4)))
	v520 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l2+int32(24), v519)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L10
	} else {
		goto L74
	}
L74:
	;
	goto L6
}
func F__Z22is_lex_native_functionPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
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
	var v102 int32
	_ = v102
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v8-int32(30)) < base.Ui32(int32(-29)) {
		v102 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v102
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32)+int32(16784572))), 0, 4)))
	v20 = v18 & int32(255)
	if v20 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v59 = v52 >> (uint(int32(16)) % 32)
	if v59 == int32(696) {
		v102 = v2
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v51 = v13
	v52 = v18
	goto L3
L5:
	;
	goto L6
L6:
	;
	v23 = v13
	v24 = v18
	v25 = v20
	goto L7
L7:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16800960, 1))))
	if base.Ui32(v31) < base.Ui32(v25) {
		v102 = v2
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v51 = v39
	v52 = v48
	goto L3
L9:
	;
	if base.Ui32(int32(base.Ui32(v24)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v31) {
		v102 = v2
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v39 = v23 + int32(1)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v24)>>(uint(int32(16))%32))-v25+v31)<<(uint(int32(2))%32)+int32(16784576))), 0, 4)))
	v50 = v48 & int32(255)
	if v50 != 0 {
		v23 = v39
		v24 = v48
		v25 = v50
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v62 = v51 - v13
	v63 = v8 - v62
	if v63 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v102 = int32(1)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v69 = v59 << (uint(int32(4)) % 32)
	if v59 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v75 = int32(18583344) - v69
	goto L18
L17:
	;
	v75 = v69 + int32(18572224)
	goto L18
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v78 = v51
	v79 = v76 + v62
	v80 = v63
	goto L19
L19:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16800960, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16800960, 1))))
	if v86 == v88 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	return int32(0)
L21:
	;
	v90 = int32(1)
	v96 = v80 - v90
	if v96 != 0 {
		v78 = v78 + v90
		v79 = v79 + v90
		v80 = v96
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	v102 = v90
	goto L1
}
func F__Z22page_zip_rec_set_ownedP11buf_block_tPKhmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v12 = int32(65535)
	v16 = (v11 + v12) & l1 & v12
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v20 = base.AtomicLoad32_16u(m, l0, int32(178))
	v22 = v20 & int32(7)
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = int32(512) << (uint(v22) % 32)
	goto L3
L2:
	;
	v25 = int32(0)
	goto L3
L3:
	;
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(54))), 0, 2))))
	v30 = int32(8)
	v38 = (v29<<(uint(v30)%32) | int32(base.Ui32(v29)>>(uint(v30)%32))) & int32(65535) << (uint(int32(1)) % 32)
	v39 = v17 + v25 - v38
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
	if v16 != (v40<<(uint(v30)%32)|int32(base.Ui32(v40)>>(uint(v30)%32)))&int32(16383) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v57 = v25 - v38 + v17 + int32(2)
	goto L7
L5:
	;
	v79 = v39
	goto L6
L6:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if l2 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
	v64 = v57 + int32(2)
	v65 = int32(8)
	if (v62<<(uint(v65)%32)|int32(base.Ui32(v62)>>(uint(v65)%32)))&int32(16383) != v16 {
		v57 = v64
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v79 = v64 - int32(2)
	goto L6
L9:
	;
	goto L8
L10:
	;
	v89 = int32(64)
	goto L12
L11:
	;
	v89 = int32(0)
	goto L12
L12:
	;
	v90 = v84&int32(191) | v89
	if v84 != v90 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v90)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v98) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	return
L16:
	;
	v172 = int32(1)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v174&v172 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	v101 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v101))
	goto L16
L18:
	;
	goto L19
L19:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v106 = v104 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v106)
	if v104&int32(3) == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v112 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v120 = v117
	v121 = v112 << (uint(int32(3)) % 32)
	goto L23
L23:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v124 != l0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L20
L25:
	;
	v156 = int32(8)
	v159 = v121 - v156
	if v159 != 0 {
		v120 = v120 + v156
		v121 = v159
		goto L23
	} else {
		goto L33
	}
L26:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(4))), 0, 4)))
	if v128&int32(6) == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if v128&int32(16) != 0 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(4))), 0, 4))) = v128 | int32(16)
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v140&int32(8) != 0 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v144 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v144) < base.Ui64(int64(2)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v152 = int32(8)
	goto L32
L31:
	;
	v152 = int32(0)
	goto L32
L32:
	;
	v153 = v145&int32(247) | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v153)
	goto L16
L33:
	;
	goto L24
L34:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v180 = int32(1)
	v185 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v179, l0, v180, v180, (v79-v93)&int32(65535))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v196 = v79 + v172 - v93
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v196)
	goto L15
L37:
	;
	return
L38:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))) = uint8(v187)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 516, 4))) = v185 - v189 - int32(7)
	goto L36
}
func F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int64(4294967840)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v13
	v23 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(16), v5, v5)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v251
L2:
	;
	return int32(0)
L3:
	;
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v251 = int32(0)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v28 = l0
	goto L7
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 284, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 24, 1))))
	v251 = base.B2i32(v242&int32(4) == int32(0))
	goto L1
L9:
	;
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v251 = int32(1)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 236, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int64)(m, v28)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L2
	} else {
		goto L18
	}
L14:
	;
	if v43 != int32(1) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 872, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v49 != int32(42) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v251 = int32(0)
	goto L1
L18:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 8)))
	if v56&v58 == int64(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v251 = l3
	goto L1
L20:
	;
	goto L21
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 112, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L23
	}
L22:
	;
	goto L8
L23:
	;
	if v64 != int32(12) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	switch v64 {
	case 0:
		goto L27
	case 1:
		goto L29
	default:
		v251 = int32(0)
		goto L1
	case 11:
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 396, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L2
	} else {
		goto L78
	}
L27:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 152, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	if v115 != l1 {
		v251 = int32(1)
		goto L1
	} else {
		goto L41
	}
L28:
	;
	v102 = v28 + int32(132)
	goto L36
L29:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 4)))
	if v70 == int32(0) {
		v251 = int32(1)
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4)))
	v78 = v73
	v85 = v70<<(uint(int32(2))%32) - int32(4)
	goto L31
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v87 = F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m, v86, l1, l2, l3)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L2
	} else {
		goto L33
	}
L32:
	;
	v251 = v87
	goto L1
L33:
	;
	if v87 == int32(0) {
		v251 = v87
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v91 = int32(4)
	if v85 != 0 {
		v78 = v78 + v91
		v85 = v85 - v91
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v108 = base.B2i32(v106 == int32(0))
	if v106 == int32(0) {
		v251 = v108
		goto L1
	} else {
		goto L38
	}
L37:
	;
	v251 = v108
	goto L1
L38:
	;
	v111 = F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m, v106, l1, l2, l3)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	if v111 != 0 {
		v102 = v105
		goto L36
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 56, 8)))
	if int64(base.Ui64(v117)>>(uint(base.I64_extend_i32_u(l2))%64))&int64(1) == int64(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v251 = int32(0)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 240, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v114)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L2
	} else {
		goto L45
	}
L45:
	;
	if v127 == int32(255) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v251 = int32(0)
	goto L1
L47:
	;
	goto L48
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 240, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v114)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	if v134 == int32(252) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v251 = int32(0)
	goto L1
L51:
	;
	goto L52
L52:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v142 = v139 + l2*int32(120)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 16, 4)))
	if v143 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 72, 4)))
	v152 = v144
	goto L56
L54:
	;
	goto L55
L55:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 17, 1))))
	if v173&int32(128) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 144, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32) int32)(m, v114, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	if v159 != 0 {
		v238 = v152
		goto L22
	} else {
		goto L59
	}
L59:
	;
	v162 = v152 + int32(28)
	if base.Ui32(v162) < base.Ui32(v144+v143*int32(28)) {
		v152 = v162
		goto L56
	} else {
		goto L60
	}
L60:
	;
	goto L57
L61:
	;
	v251 = int32(0)
	goto L1
L62:
	;
	goto L63
L63:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 684, 4)))
	if v180 == int32(64) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v251 = int32(0)
	goto L1
L65:
	;
	goto L66
L66:
	;
	if l2 == v180 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v251 = int32(0)
	goto L1
L68:
	;
	goto L69
L69:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v189 = v186 + v180*int32(120)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 4)))
	if v190 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v251 = int32(0)
	goto L1
L71:
	;
	goto L72
L72:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 72, 4)))
	v202 = v194
	goto L73
L73:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 144, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v114, v206)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L2
	} else {
		goto L75
	}
L74:
	;
	v251 = int32(0)
	goto L1
L75:
	;
	if v209 != 0 {
		v238 = v202
		goto L22
	} else {
		goto L76
	}
L76:
	;
	v212 = v202 + int32(28)
	if base.Ui32(v212) < base.Ui32(v194+v190*int32(28)) {
		v202 = v212
		goto L73
	} else {
		goto L77
	}
L77:
	;
	goto L74
L78:
	;
	v219 = int64(4294967840)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v219
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v219
	v225 = int32(0)
	v230 = m.T0[v222].(func(*base.Module, int32, int32, int32, int32) int32)(m, v217, v11+int32(8), v225, v225)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L2
	} else {
		goto L79
	}
L79:
	;
	if v230 == int32(0) {
		v28 = v217
		goto L7
	} else {
		goto L80
	}
L80:
	;
	v251 = v225
	goto L1
}
