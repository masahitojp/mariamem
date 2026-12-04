package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24convert_error_to_warningP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m, l0, v5, int32(16786155), int32(1), v4+int32(18))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
		if v13 == int32(0) {
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = v16 + int32(1)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4)))
			if v21 != int32(5) {
			} else {
				v24 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 544, 8))) = v24
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v24
				v28 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 17, 2))) = uint16(v28)
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 564, 1))))
				if v30 == v28 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 552, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 536, 8))) = int64(0)
				} else {
				}
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4)))
				v38 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = v38
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 1))) = uint8(v38)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 564, 1))))
				if v42 != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 560, 4)))
					v44 = v43
				} else {
					v44 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 556, 4))) = v44
			}
		}
		v47 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v47)
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
		if v49 == int32(2) {
			F__ZN3THD12reset_killedEv(m, l0)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				v54 = m.G1
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(0)
				return
			}
		} else {
			v54 = m.G1
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(0)
			return
		}
	}
}
func F__Z24dict_tables_have_same_dbPKcS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v41 int32
	_ = v41
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v5 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818735), int32(8702545), int32(192))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v8 = int32(1)
	v12 = l0 + v8
	v13 = l1 + v8
	v14 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	return int32(0)
L5:
	;
	if v14 == int32(47) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	if v14 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v24 = int32(1)
	if v23 == v22 {
		v12 = v12 + v24
		v13 = v13 + v24
		v14 = v23
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	return int32(0)
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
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
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v163 int32
	_ = v163
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v263 int32
	_ = v263
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v267 int32
	_ = v267
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v285, v285__h uint64
	_, _ = v285, v285__h
	var v288, v288__h uint64
	_, _ = v288, v288__h
	var v291, v291__h uint64
	_, _ = v291, v291__h
	var v293, v293__h uint64
	_, _ = v293, v293__h
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v328 int32
	_ = v328
	var v331, v331__h uint64
	_, _ = v331, v331__h
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v415 int32
	_ = v415
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, l4, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v35&int32(16) != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v58 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v60 = v58 << (uint(int64(32)) % 64)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v64 != 0 {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	v41 = v35&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v41) {
		v57 = int32(0)
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v51 = int32(base.Ui32(v35)>>(uint(int32(1))%32)) & int32(7)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v51 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41<<(uint(int32(2))%32))), 16875432, 4)))
	v57 = v46
	goto L3
L8:
	;
	v55 = int32(512) << (uint(v51) % 32)
	goto L10
L9:
	;
	v55 = v54
	goto L10
L10:
	;
	v57 = v55
	goto L3
L11:
	;
	m.G0 = v26 + int32(16)
	return v506
L12:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v30) {
		goto L39
	} else {
		goto L40
	}
L13:
	;
	if v99 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	goto L13
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v66 = v65
	v70 = v64
	goto L18
L16:
	;
	goto L17
L17:
	;
	v99 = int32(0)
	goto L14
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(4))), 0, 4)))
	v75 = v73 & int32(-17)
	if base.B2i32(v75 != int32(2))&base.B2i32(int32(4) != v75) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	if v83 == v60 {
		v99 = v82
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v89 = v70 - int32(1)
	if v89 != 0 {
		v66 = v66 + int32(8)
		v70 = v89
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L19
L25:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	if v103&int32(16) != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = int32(0)
	v145 = v99
	goto L12
L28:
	;
	goto L30
L29:
	;
	goto L31
L30:
	;
	v122 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v60, int32(4), int32(0), int32(16), l4, v26+int32(12))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L34
	}
L31:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	if v122 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 168, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 38, 4)))
	v132 = int32(8)
	if v124 == int32(base.Ui32((v126^base.I32_rotr(v126, int32(16)))&int32(-16711936))>>(uint(v132)%32))^base.I32_rotr(v126, v132) {
		v145 = v122
		goto L12
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v506 = v141
	goto L11
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = int32(37)
	goto L37
L39:
	;
	v152 = int32(6)
	goto L41
L40:
	;
	v152 = int32(20) - v30
	goto L41
L41:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v30) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v163 = int32(64)
	goto L44
L43:
	;
	v163 = int32(base.Ui32(int32(1048576)) >> (uint(v30) % 32))
	goto L44
L44:
	;
	goto L45
L45:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 168, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 46, 4)))
	v198 = int32(8)
	v202 = int32(base.Ui32((v192^base.I32_rotr(v192, int32(16)))&int32(-16711936))>>(uint(v198)%32)) ^ base.I32_rotr(v192, v198)
	if base.Ui32(int32(base.Ui32(v163)>>(uint(int32(1))%32))) <= base.Ui32(int32(2)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v506 = int32(14)
	goto L11
L47:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 62, 4)))
	v440 = int32(16)
	v443 = int32(-16711936)
	v445 = int32(8)
	v450 = int32(0)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 50, 4)))
	v461 = int32(base.Ui32((v451^base.I32_rotr(v451, v440))&v443)>>(uint(v445)%32)) ^ base.I32_rotr(v451, v445)
	if base.Ui32(v202) < base.Ui32(v461) {
		v471 = v450
		goto L77
	} else {
		goto L78
	}
L48:
	;
	if base.Ui32(v163) <= base.Ui32(v202) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v204 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v204
	v206 = int32(14)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 168, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 50, 4)))
	if v208 == v204 {
		v506 = v206
		goto L11
	} else {
		goto L50
	}
L50:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 46, 4)))
	if v211 == int32(0) {
		v506 = v206
		goto L11
	} else {
		goto L51
	}
L51:
	;
	v215 = v207 + int32(150)
	if v215 == int32(0) {
		v506 = v206
		goto L11
	} else {
		goto L52
	}
L52:
	;
	v218 = int32(0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v223) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v428 = v415 + int32(2)
	if base.Ui32(v428) <= base.Ui32(v202) {
		v506 = v218
		goto L11
	} else {
		goto L69
	}
L54:
	;
	v227 = int32(64)
	goto L56
L55:
	;
	v227 = int32(base.Ui32(int32(1048576)) >> (uint(v223) % 32))
	goto L56
L56:
	;
	if v227 == int32(0) {
		v415 = v218
		goto L53
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(v227) < base.Ui32(int32(4)) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v368 = v341
	v370 = v341<<(uint(int32(1))%32) - int32(2)
	v376 = v349
	goto L66
L59:
	;
	v341 = v227
	v349 = v218
	goto L58
L60:
	;
	goto L61
L61:
	;
	v238 = v227 & int32(2097148)
	v244 = v238
	v254, v254__h = base.Simd_p_fx182(m, v227, 0xffffffff00000000, 0xfffffffdfffffffe)
	v255, v255__h = 0x0, 0x0
	goto L62
L62:
	;
	v263 = int32(1)
	v267 = int32(3)
	v266, v266__h, v268, v268__h = base.Simd_p_fx183(m, v254, v254__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v272 = int32(2)
	v278 = int32(0)
	v281 = int32(24)
	v282, v282__h = base.Simd_p_v128_load8_splat(m, v215+base.Simd_p_i32x4_extract_lane(v268, v268__h, v278), v281)
	v285, v285__h = base.Simd_p_v128_load8_lane(m, v215+base.Simd_p_i32x4_extract_lane(v268, v268__h, v263), v281, v263, v282, v282__h)
	v288, v288__h = base.Simd_p_v128_load8_lane(m, v215+base.Simd_p_i32x4_extract_lane(v268, v268__h, v272), v281, v272, v285, v285__h)
	v291, v291__h = base.Simd_p_v128_load8_lane(m, v215+base.Simd_p_i32x4_extract_lane(v268, v268__h, v267), v281, v267, v288, v288__h)
	v293, v293__h = base.Simd_p_fx184(m, v291, v291__h)
	v297, v297__h = base.Simd_p_v128_and(v266, v266__h, 0x600000006, 0x600000006)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v293, v293__h, v278)) >> (uint(base.Simd_p_i32x4_extract_lane(v297, v297__h, v278)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v263, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v293, v293__h, v263))>>(uint(base.Simd_p_i32x4_extract_lane(v297, v297__h, v263))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v272, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v293, v293__h, v272))>>(uint(base.Simd_p_i32x4_extract_lane(v297, v297__h, v272))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v267, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v293, v293__h, v267))>>(uint(base.Simd_p_i32x4_extract_lane(v297, v297__h, v267))%32)))
	v324, v324__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv1, __sv1__h, v255, v255__h)
	v328 = v244 - int32(4)
	if v328 != 0 {
		v244 = v328
		v254, v254__h = base.Simd_p_i32x4_add(v254, v254__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		v255, v255__h = v324, v324__h
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v331, v331__h = base.Simd_p_fx104(m, v324, v324__h, v293, v293__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v331, v331__h)
	v336 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v227 == v238 {
		v415 = v336
		goto L53
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v341 = v227 & int32(3)
	v349 = v336
	goto L58
L66:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+int32(base.Ui32(v370)>>(uint(int32(3))%32)))), 24, 1))))
	v397 = int32(1)
	v399 = (int32(base.Ui32(v391)>>(uint(v370&int32(6))%32))^int32(-1))&v397 + v376
	v403 = v368 - v397
	if v403 != 0 {
		v368 = v403
		v370 = v370 - int32(2)
		v376 = v399
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v415 = v399
	goto L53
L68:
	;
	goto L67
L69:
	;
	if base.Ui32(v202) < base.Ui32(v415) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v506 = int32(37)
	goto L11
L71:
	;
	goto L72
L72:
	;
	v436 = F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t(m, l1, v428-int32(1), v145, l4)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L1
	} else {
		goto L73
	}
L73:
	;
	if v436 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v438 = int32(0)
	goto L76
L75:
	;
	v438 = int32(14)
	goto L76
L76:
	;
	v506 = v438
	goto L11
L77:
	;
	v473 = v471 + (int32(base.Ui32((v439^base.I32_rotr(v439, v440))&v443)>>(uint(v445)%32)) ^ base.I32_rotr(v439, v445))
	switch l3 {
	case 0:
		goto L82
	case 1:
		goto L83
	case 2, 3:
		goto L81
	default:
		goto L84
	}
L78:
	;
	v464 = int32(base.Ui32(v202-v461) >> (uint(v152) % 32))
	if v464 == int32(0) {
		v471 = v450
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v468 = v464 - int32(1)
	v469 = base.I32_div_u_s(v468, int32(base.Ui32(v57)>>(uint(v152)%32)))
	v471 = v468 - v469
	goto L77
L80:
	;
	v497 = F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t(m, l1, v145, l4)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L1
	} else {
		goto L89
	}
L81:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v492 = v491 + l2
	if base.Ui32(v473) < base.Ui32(v492) {
		goto L80
	} else {
		goto L88
	}
L82:
	;
	v488 = base.I32_div_u_s(int32(base.Ui32(v202)>>(uint(v152)%32))<<(uint(int32(1))%32), int32(200))
	if base.Ui32(v473) <= base.Ui32(l2+int32(2)+v488) {
		goto L80
	} else {
		goto L87
	}
L83:
	;
	v481 = base.I32_div_u_s(int32(base.Ui32(v202)>>(uint(v152)%32)), int32(200))
	if base.Ui32(v473) <= base.Ui32(l2+int32(1)+v481) {
		goto L80
	} else {
		goto L86
	}
L84:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703498), int32(2522))
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L1
	} else {
		goto L85
	}
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	goto L81
L87:
	;
	goto L81
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v492
	v506 = int32(0)
	goto L11
L89:
	;
	if v497 != 0 {
		goto L45
	} else {
		goto L90
	}
L90:
	;
	goto L46
}
func F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v18 == v3 {
		goto L8
	} else {
		goto L9
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576612), int32(8702075), int32(390))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L13
	} else {
		goto L60
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576611), int32(8702075), int32(386))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L13
	} else {
		goto L59
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8724300), int32(8702075), int32(383))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L13
	} else {
		goto L58
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8432709), int32(8702075), int32(380))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L13
	} else {
		goto L57
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L13
	} else {
		goto L56
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576593), int32(8702075), int32(67))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L13
	} else {
		goto L55
	}
L7:
	;
	m.G0 = v16 + int32(16)
	if v134 != 0 {
		goto L52
	} else {
		goto L53
	}
L8:
	;
	v134 = v3
	v137 = v3
	goto L7
L9:
	;
	goto L10
L10:
	;
	v23 = v3
	v26 = v3
	v28 = v3
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v34, v35+v28, v35+v18, v16+int32(4))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v134 = v123
	v137 = v126
	goto L7
L13:
	;
	return int32(0)
L14:
	;
	if v40 == int32(0) {
		v134 = v23
		v137 = v26
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v46 == int32(0) {
		v123 = v23
		v126 = v26
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v130 = v28 + v40
	if base.Ui32(v130) < base.Ui32(v18) {
		v23 = v123
		v26 = v126
		v28 = v130
		goto L11
	} else {
		goto L51
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570332, 0, 4)))
	if base.B2i32(v26 != int32(0))&base.B2i32(base.Ui32(v46) < base.Ui32(v52)) != 0 {
		v123 = v23
		v126 = v26
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570328, 0, 4)))
	if base.Ui32(v56) < base.Ui32(v46) {
		v123 = v23
		v126 = v26
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v60 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(2)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v67 = F___wrap_malloc(m, int32(8))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v71 = F___wrap_malloc(m, v64+int32(1))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v71
	if v64 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	base.MemoryCopy(m, v71, v65, v64)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v67
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v71)), 0, 1))) = uint8(v78)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v81 == v78 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v60
	if v26 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if v80 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4))) = v60
	goto L26
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v60
	goto L26
L31:
	;
	v123 = v23
	v126 = v60
	goto L16
L32:
	;
	goto L33
L33:
	;
	if v23 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v93 = F___wrap_calloc(m, int32(1), int32(56))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L13
	} else {
		goto L37
	}
L35:
	;
	v106 = v23
	goto L36
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
	if v108 != 0 {
		goto L4
	} else {
		goto L43
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 24, 4))) = v26
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v100 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v93
	v106 = v93
	goto L36
L39:
	;
	if v99 != 0 {
		goto L5
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4))) = v93
	goto L38
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v93
	goto L38
L43:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v109-int32(4)) {
		goto L3
	} else {
		goto L44
	}
L44:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 28, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 4)))
	if v115 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 28, 4))) = v60
	v123 = v106
	v126 = v26
	goto L16
L46:
	;
	if v114 != 0 {
		goto L2
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if v114 == int32(0) {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 24, 4))) = v60
	goto L45
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4))) = v60
	goto L45
L51:
	;
	goto L12
L52:
	;
	v148 = v134
	goto L54
L53:
	;
	v148 = v137
	goto L54
L54:
	;
	return v148
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v8 = m.G0
	v10 = v8 - int32(848)
	m.G0 = v10
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(784), v12, v12__h)
	base.Simd_p_v128_store(m, v10, int32(808), v12, v12__h)
	base.Simd_p_v128_store(m, v10, int32(344), v12, v12__h)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v10, v21, int32(0), v23, l3, int32(1))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		v30 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, l0, v10, int32(9))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v30 == int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 644, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v34
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 648, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v36
			} else {
			}
			F__ZN11TABLE_SHARE7destroyEv(m, v10)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(848)
				return v30
			}
		}
	}
}
func F__Z24get_quick_select_for_refP3THDP5TABLEP12st_table_refy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v306 int32
	_ = v306
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(96)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 91, 1))) = uint8(v5)
	base.MemoryFill(m, v15+int32(8), v5, int32(80))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v28 = F__Znwm(m, int32(208))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v36 = v5
		v37 = int32(m.ExcTag)
		v38 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v15
		if v36 == int32(0) {
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v44 == int32(0) {
			} else {
				v48 = F_malloc_usable_size(m, v36)
				mBase = m.M
				v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
			}
		}
		F_dlfree(m, v36)
		mBase = m.M
		{
			m.ExcTag = uint32(v37)
			m.ExcVals[0] = uint64(v38)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v30 = int32(0)
		v34 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v28, l0, l1, v18, v30, v30, v15+int32(91))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			v36 = v28
			v37 = int32(m.ExcTag)
			v38 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v15
			if v36 == int32(0) {
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v44 == int32(0) {
				} else {
					v48 = F_malloc_usable_size(m, v36)
					mBase = m.M
					v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
				}
			}
			F_dlfree(m, v36)
			mBase = m.M
			{
				m.ExcTag = uint32(v37)
				m.ExcVals[0] = uint64(v38)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v26
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 91, 1))))
			if v58 != 0 {
				v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
				m.T0[v322].(func(*base.Module, int32))(m, v34)
				mBase = m.M
				v324 = m.ExcPending
				if v324 != 0 {
					return int32(0)
				} else {
					v332 = int32(0)
					m.G0 = v15 + int32(96)
					return v332
				}
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
				v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v34)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					if v61 != 0 {
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
						m.T0[v322].(func(*base.Module, int32))(m, v34)
						mBase = m.M
						v324 = m.ExcPending
						if v324 != 0 {
							return int32(0)
						} else {
							v332 = int32(0)
							m.G0 = v15 + int32(96)
							return v332
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8))) = l3
						v64 = F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref(m, l0, l2)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							if v64 != 0 {
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								if v66 != 0 {
									v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
									v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
									m.T0[v322].(func(*base.Module, int32))(m, v34)
									mBase = m.M
									v324 = m.ExcPending
									if v324 != 0 {
										return int32(0)
									} else {
										v332 = int32(0)
										m.G0 = v15 + int32(96)
										return v332
									}
								} else {
									v68 = F_alloc_root(m, v56, int32(24))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v68 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = int32(0)
											v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
											v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
											m.T0[v322].(func(*base.Module, int32))(m, v34)
											mBase = m.M
											v324 = m.ExcPending
											if v324 != 0 {
												return int32(0)
											} else {
												v332 = int32(0)
												m.G0 = v15 + int32(96)
												return v332
											}
										} else {
											v80 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v80
											v83 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8))) = v83
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8))) = v83
											v87 = int32(3)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 2))) = uint16(v87)
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v89
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v68
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v89
											v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 2))) = uint16(v93)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 10, 2))) = uint16(v93)
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											if v96 != 0 {
												v98 = int32(1)
												v109 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v96-v98))%64))^int32(-1))<<(uint(v98)%32) | v98
											} else {
												v109 = v80
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v109
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v109
											v112 = int32(32)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 2))) = uint16(v112)
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											v119 = F_alloc_root(m, v34+int32(172), v116*int32(20))
											mBase = m.M
											v120 = m.ExcPending
											if v120 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v119
												if v119 == int32(0) {
													v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
													v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
													m.T0[v322].(func(*base.Module, int32))(m, v34)
													mBase = m.M
													v324 = m.ExcPending
													if v324 != 0 {
														return int32(0)
													} else {
														v332 = int32(0)
														m.G0 = v15 + int32(96)
														return v332
													}
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													if v124 == int32(0) {
														v207 = int32(0)
													} else {
														v130 = v17 + v18*int32(120)
														v131 = int32(0)
														v138 = v119
														v139 = int32(16)
														v141 = v131
														v142 = v131
														for {
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(2))), 0, 2))) = uint16(v141)
															v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v139-int32(16))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(12))), 0, 4))) = v155
															v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v161 = int32(4)
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v139-v161)), 0, 4)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(6))), 0, 2))) = uint16(v163)
															v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v139)), 0, 4)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v161)), 0, 2))) = uint16(v169)
															v171 = int32(8)
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v139+int32(11))), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v171)), 0, 1))) = uint8(v177)
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v139+v171)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(9))), 0, 1))) = uint8(v185)
															v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v139)), 0, 4)))
															v192 = v191 + v142
															v196 = v141 + int32(1)
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															if base.Ui32(v196) < base.Ui32(v197) {
																v138 = v138 + int32(20)
																v139 = v139 + int32(28)
																v141 = v196
																v142 = v192
																continue
															} else {
																break
															}
															break
														}
														v207 = v192
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v207
													v213 = v34 + int32(124)
													v216 = F_insert_dynamic(m, v213, v15+int32(92))
													mBase = m.M
													v217 = m.ExcPending
													if v217 != 0 {
														return int32(0)
													} else {
														if v216 != 0 {
															v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
															v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
															m.T0[v322].(func(*base.Module, int32))(m, v34)
															mBase = m.M
															v324 = m.ExcPending
															if v324 != 0 {
																return int32(0)
															} else {
																v332 = int32(0)
																m.G0 = v15 + int32(96)
																return v332
															}
														} else {
															v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
															if v218 != 0 {
																v219 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))) = uint8(v219)
																v222 = F_alloc_root(m, v56, int32(24))
																mBase = m.M
																v223 = m.ExcPending
																if v223 != 0 {
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v229 = m.ExcPending
																	if v229 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v222 == int32(0) {
																		v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																		v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																		m.T0[v322].(func(*base.Module, int32))(m, v34)
																		mBase = m.M
																		v324 = m.ExcPending
																		if v324 != 0 {
																			return int32(0)
																		} else {
																			v332 = int32(0)
																			m.G0 = v15 + int32(96)
																			return v332
																		}
																	} else {
																		v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																		v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																		v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																		if v235 != 0 {
																			v237 = int32(1)
																			v248 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v235-v237))%64))^int32(-1))<<(uint(v237)%32) | v237
																		} else {
																			v248 = int32(0)
																		}
																		v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																		v251 = v232 + int32(1)
																		v252 = F_memdup_root(m, v249, v233, v251)
																		mBase = m.M
																		v253 = m.ExcPending
																		if v253 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v252
																			v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																			v256 = F_memdup_root(m, v255, v233, v251)
																			mBase = m.M
																			v257 = m.ExcPending
																			if v257 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 20, 4))) = v248
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 16, 4))) = v248
																				v260 = int32(32)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 2))) = uint16(v260)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 10, 2))) = uint16(v232)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 2))) = uint16(v232)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v256
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v222
																				v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
																				v267 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v267)
																				v271 = F_insert_dynamic(m, v213, v15+int32(4))
																				mBase = m.M
																				v272 = m.ExcPending
																				if v272 != 0 {
																					return int32(0)
																				} else {
																					if v271 != 0 {
																						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																						v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																						m.T0[v322].(func(*base.Module, int32))(m, v34)
																						mBase = m.M
																						v324 = m.ExcPending
																						if v324 != 0 {
																							return int32(0)
																						} else {
																							v332 = int32(0)
																							m.G0 = v15 + int32(96)
																							return v332
																						}
																					} else {
																						v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																						v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 392, 4)))
																						if base.Ui32(v281) < base.Ui32(int32(64)) {
																							v284 = int32(20)
																						} else {
																							v284 = int32(4)
																						}
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v284
																						v287 = v34 + int32(112)
																						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																						v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
																						if v289 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v284 | int32(64)
																						} else {
																						}
																						v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2260, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v293
																						v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
																						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
																						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 236, 4)))
																						v305 = m.T0[v304].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int64)(m, v280, v295, int32(1), base.I32_wrap_i64(l3), int32(-1), v34+int32(116), v287, v15+int32(8))
																						mBase = m.M
																						v306 = m.ExcPending
																						if v306 != 0 {
																							return int32(0)
																						} else {
																							if v305 == int64(0) {
																								v332 = v34
																								m.G0 = v15 + int32(96)
																								return v332
																							} else {
																								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																								v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																								m.T0[v322].(func(*base.Module, int32))(m, v34)
																								mBase = m.M
																								v324 = m.ExcPending
																								if v324 != 0 {
																									return int32(0)
																								} else {
																									v332 = int32(0)
																									m.G0 = v15 + int32(96)
																									return v332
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
																v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 392, 4)))
																if base.Ui32(v281) < base.Ui32(int32(64)) {
																	v284 = int32(20)
																} else {
																	v284 = int32(4)
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v284
																v287 = v34 + int32(112)
																v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
																if v289 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v284 | int32(64)
																} else {
																}
																v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2260, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v293
																v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
																v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
																v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 236, 4)))
																v305 = m.T0[v304].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int64)(m, v280, v295, int32(1), base.I32_wrap_i64(l3), int32(-1), v34+int32(116), v287, v15+int32(8))
																mBase = m.M
																v306 = m.ExcPending
																if v306 != 0 {
																	return int32(0)
																} else {
																	if v305 == int64(0) {
																		v332 = v34
																		m.G0 = v15 + int32(96)
																		return v332
																	} else {
																		v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																		v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																		m.T0[v322].(func(*base.Module, int32))(m, v34)
																		mBase = m.M
																		v324 = m.ExcPending
																		if v324 != 0 {
																			return int32(0)
																		} else {
																			v332 = int32(0)
																			m.G0 = v15 + int32(96)
																			return v332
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
								v68 = F_alloc_root(m, v56, int32(24))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v68 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = int32(0)
										v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
										v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
										m.T0[v322].(func(*base.Module, int32))(m, v34)
										mBase = m.M
										v324 = m.ExcPending
										if v324 != 0 {
											return int32(0)
										} else {
											v332 = int32(0)
											m.G0 = v15 + int32(96)
											return v332
										}
									} else {
										v80 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v80
										v83 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8))) = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 8))) = v83
										v87 = int32(3)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 2))) = uint16(v87)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = v89
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v68
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v89
										v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 2))) = uint16(v93)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 10, 2))) = uint16(v93)
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v96 != 0 {
											v98 = int32(1)
											v109 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v96-v98))%64))^int32(-1))<<(uint(v98)%32) | v98
										} else {
											v109 = v80
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v109
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 4))) = v109
										v112 = int32(32)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 2))) = uint16(v112)
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										v119 = F_alloc_root(m, v34+int32(172), v116*int32(20))
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 160, 4))) = v119
											if v119 == int32(0) {
												v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
												v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
												m.T0[v322].(func(*base.Module, int32))(m, v34)
												mBase = m.M
												v324 = m.ExcPending
												if v324 != 0 {
													return int32(0)
												} else {
													v332 = int32(0)
													m.G0 = v15 + int32(96)
													return v332
												}
											} else {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												if v124 == int32(0) {
													v207 = int32(0)
												} else {
													v130 = v17 + v18*int32(120)
													v131 = int32(0)
													v138 = v119
													v139 = int32(16)
													v141 = v131
													v142 = v131
													for {
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(2))), 0, 2))) = uint16(v141)
														v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v139-int32(16))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(12))), 0, 4))) = v155
														v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v161 = int32(4)
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v139-v161)), 0, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(6))), 0, 2))) = uint16(v163)
														v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v139)), 0, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v161)), 0, 2))) = uint16(v169)
														v171 = int32(8)
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v139+int32(11))), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v171)), 0, 1))) = uint8(v177)
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v139+v171)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+int32(9))), 0, 1))) = uint8(v185)
														v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 72, 4)))
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v139)), 0, 4)))
														v192 = v191 + v142
														v196 = v141 + int32(1)
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														if base.Ui32(v196) < base.Ui32(v197) {
															v138 = v138 + int32(20)
															v139 = v139 + int32(28)
															v141 = v196
															v142 = v192
															continue
														} else {
															break
														}
														break
													}
													v207 = v192
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v207
												v213 = v34 + int32(124)
												v216 = F_insert_dynamic(m, v213, v15+int32(92))
												mBase = m.M
												v217 = m.ExcPending
												if v217 != 0 {
													return int32(0)
												} else {
													if v216 != 0 {
														v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
														v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
														m.T0[v322].(func(*base.Module, int32))(m, v34)
														mBase = m.M
														v324 = m.ExcPending
														if v324 != 0 {
															return int32(0)
														} else {
															v332 = int32(0)
															m.G0 = v15 + int32(96)
															return v332
														}
													} else {
														v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
														if v218 != 0 {
															v219 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))) = uint8(v219)
															v222 = F_alloc_root(m, v56, int32(24))
															mBase = m.M
															v223 = m.ExcPending
															if v223 != 0 {
																m.ExcPending = 0
																m.G0 = v15
																F__ZSt9terminatev(m)
																mBase = m.M
																v229 = m.ExcPending
																if v229 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v222 == int32(0) {
																	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																	m.T0[v322].(func(*base.Module, int32))(m, v34)
																	mBase = m.M
																	v324 = m.ExcPending
																	if v324 != 0 {
																		return int32(0)
																	} else {
																		v332 = int32(0)
																		m.G0 = v15 + int32(96)
																		return v332
																	}
																} else {
																	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
																	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
																	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
																	if v235 != 0 {
																		v237 = int32(1)
																		v248 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v235-v237))%64))^int32(-1))<<(uint(v237)%32) | v237
																	} else {
																		v248 = int32(0)
																	}
																	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																	v251 = v232 + int32(1)
																	v252 = F_memdup_root(m, v249, v233, v251)
																	mBase = m.M
																	v253 = m.ExcPending
																	if v253 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v252
																		v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																		v256 = F_memdup_root(m, v255, v233, v251)
																		mBase = m.M
																		v257 = m.ExcPending
																		if v257 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 20, 4))) = v248
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 16, 4))) = v248
																			v260 = int32(32)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 2))) = uint16(v260)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 10, 2))) = uint16(v232)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 2))) = uint16(v232)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v256
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v222
																			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
																			v267 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v267)
																			v271 = F_insert_dynamic(m, v213, v15+int32(4))
																			mBase = m.M
																			v272 = m.ExcPending
																			if v272 != 0 {
																				return int32(0)
																			} else {
																				if v271 != 0 {
																					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																					v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																					m.T0[v322].(func(*base.Module, int32))(m, v34)
																					mBase = m.M
																					v324 = m.ExcPending
																					if v324 != 0 {
																						return int32(0)
																					} else {
																						v332 = int32(0)
																						m.G0 = v15 + int32(96)
																						return v332
																					}
																				} else {
																					v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																					v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 392, 4)))
																					if base.Ui32(v281) < base.Ui32(int32(64)) {
																						v284 = int32(20)
																					} else {
																						v284 = int32(4)
																					}
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v284
																					v287 = v34 + int32(112)
																					v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																					v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
																					if v289 != 0 {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v284 | int32(64)
																					} else {
																					}
																					v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2260, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v293
																					v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
																					v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
																					v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 236, 4)))
																					v305 = m.T0[v304].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int64)(m, v280, v295, int32(1), base.I32_wrap_i64(l3), int32(-1), v34+int32(116), v287, v15+int32(8))
																					mBase = m.M
																					v306 = m.ExcPending
																					if v306 != 0 {
																						return int32(0)
																					} else {
																						if v305 == int64(0) {
																							v332 = v34
																							m.G0 = v15 + int32(96)
																							return v332
																						} else {
																							v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																							v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																							m.T0[v322].(func(*base.Module, int32))(m, v34)
																							mBase = m.M
																							v324 = m.ExcPending
																							if v324 != 0 {
																								return int32(0)
																							} else {
																								v332 = int32(0)
																								m.G0 = v15 + int32(96)
																								return v332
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
															v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 392, 4)))
															if base.Ui32(v281) < base.Ui32(int32(64)) {
																v284 = int32(20)
															} else {
																v284 = int32(4)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v284
															v287 = v34 + int32(112)
															v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
															v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
															if v289 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v284 | int32(64)
															} else {
															}
															v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2260, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v293
															v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
															v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
															v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 236, 4)))
															v305 = m.T0[v304].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int64)(m, v280, v295, int32(1), base.I32_wrap_i64(l3), int32(-1), v34+int32(116), v287, v15+int32(8))
															mBase = m.M
															v306 = m.ExcPending
															if v306 != 0 {
																return int32(0)
															} else {
																if v305 == int64(0) {
																	v332 = v34
																	m.G0 = v15 + int32(96)
																	return v332
																} else {
																	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
																	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
																	m.T0[v322].(func(*base.Module, int32))(m, v34)
																	mBase = m.M
																	v324 = m.ExcPending
																	if v324 != 0 {
																		return int32(0)
																	} else {
																		v332 = int32(0)
																		m.G0 = v15 + int32(96)
																		return v332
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
func F__Z24get_table_name_for_tracePK13st_join_tableP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(96)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(0) {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v34 != 0 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 668, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
			v38 = F__ZN17Item_in_subselect14get_identifierEv(m, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v38
				v45 = F_my_snprintf(m, v8+int32(32), int32(63), int32(8801289), v8)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					v53 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v8+int32(32), v45)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return
					} else {
						m.G0 = v8 + int32(96)
						return
					}
				}
			}
		} else {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
			if v58 == int32(1) {
				v61 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v61)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				F_my_free(m, v63)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					m.G0 = v8 + int32(96)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
				m.G0 = v8 + int32(96)
				return
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4)))
		if v13 == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v34 != 0 {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 668, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
				v38 = F__ZN17Item_in_subselect14get_identifierEv(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v38
					v45 = F_my_snprintf(m, v8+int32(32), int32(63), int32(8801289), v8)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
						v53 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v8+int32(32), v45)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							m.G0 = v8 + int32(96)
							return
						}
					}
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 48, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
				if v58 == int32(1) {
					v61 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v61)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					F_my_free(m, v63)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
						m.G0 = v8 + int32(96)
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					m.G0 = v8 + int32(96)
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v13
			v23 = F_my_snprintf(m, v8+int32(32), int32(63), int32(8800735), v8+int32(16))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
				v31 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v8+int32(32), v23)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					m.G0 = v8 + int32(96)
					return
				}
			}
		}
	}
}
func F__Z24innobase_get_stmt_unsafeP3THDPm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	return v5
}
func F__Z24log_buffer_flush_to_diskb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v125 int32
	_ = v125
	goto L1
L1:
	;
	v6 = int32(27746216)
	v9 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v9 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v79 = int32(0)
	v80 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v83 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	goto L29
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v14 = int32(-100)
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v29 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v29 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v19 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v20 = base.AtomicFence(m)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v25 = base.AtomicFence(m)
	v27 = v14 + int32(2)
	if v27 != 0 {
		v14 = v27
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v35 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v69 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v69 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v45 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v41, v41+int32(1))
	if v41 != v45 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v48 = v35 | int32(-2147483648)
	v50 = base.AtomicRmwCmpxchg32(m, v6, int32(0), v35, v48)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v52 = F___timedwait(m, v6, v48)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v60 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v56, v56-int32(1))
	if v56 != v60 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v52 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v52 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v84 = int32(27746216)
	goto L33
L30:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v83&int64(8589934591)+v80, l0, int32(0))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	goto L30
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v96 = int32(1)
	v100 = v95 & int32(2147483647)
	if v100 != v96 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v107 != 0 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v103 = v95 - v96
	goto L37
L36:
	;
	v103 = int32(0)
	goto L37
L37:
	;
	if v100 != int32(2147483647) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v107 = v103
	goto L40
L39:
	;
	v107 = int32(0)
	goto L40
L40:
	;
	v109 = base.AtomicRmwCmpxchg32(m, v84, int32(0), v95, v107)
	if v109 != v95 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	goto L32
L43:
	;
	v111 = int32(0)
	if base.B2i32(v94 == v111)&base.B2i32(v111 <= v95) != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v84, v100)
	mBase = m.M
	goto L42
L45:
	;
	return
L46:
	;
	return
}
func F__Z24maria_prepare_for_backupv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v1 = int32(27395484)
	v2 = F___pthread_mutex_lock(m, v1)
	mBase = m.M
	v3 = int32(19001488)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001488, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001488, 0, 4))) = v5 + int32(1)
	v10 = F___pthread_mutex_unlock(m, v1)
	mBase = m.M
	return
}
func F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v95 int32
	_ = v95
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int64
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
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
	v89 = int32(-128)
	goto L12
L11:
	;
	v89 = int32(0)
	goto L12
L12:
	;
	v90 = v84&int32(127) | v89
	if v84 != v90&int32(255) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v90)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v100) {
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
	v174 = int32(1)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v176&v174 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	v103 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v103))
	goto L16
L18:
	;
	goto L19
L19:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v108 = v106 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v108)
	if v106&int32(3) == int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v114 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v122 = v119
	v123 = v114 << (uint(int32(3)) % 32)
	goto L23
L23:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v126 != l0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L20
L25:
	;
	v158 = int32(8)
	v161 = v123 - v158
	if v161 != 0 {
		v122 = v122 + v158
		v123 = v161
		goto L23
	} else {
		goto L33
	}
L26:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(4))), 0, 4)))
	if v130&int32(6) == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if v130&int32(16) != 0 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(4))), 0, 4))) = v130 | int32(16)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v142&int32(8) != 0 {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v146 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v146) < base.Ui64(int64(2)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v154 = int32(8)
	goto L32
L31:
	;
	v154 = int32(0)
	goto L32
L32:
	;
	v155 = v147&int32(247) | v154
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v155)
	goto L16
L33:
	;
	goto L24
L34:
	;
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v182 = int32(1)
	v187 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v181, l0, v182, v182, (v79-v95)&int32(65535))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v198 = v79 + v174 - v95
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v198)
	goto L15
L37:
	;
	return
L38:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v189)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 516, 4))) = v187 - v191 - int32(7)
	goto L36
}
func F__Z24trx_i_s_cache_start_readv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	goto L1
L1:
	;
	v3 = int32(27619640)
	v6 = F___pthread_rwlock_tryrdlock(m, v3)
	mBase = m.M
	if v6 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v11 = int32(-100)
	goto L7
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 0, 4)))
	if v13 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v26 = F___pthread_rwlock_tryrdlock(m, v3)
	mBase = m.M
	if v26 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 4, 4)))
	if v16 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v17 = base.AtomicFence(m)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 0, 4)))
	if v18 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 4, 4)))
	if v21 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v22 = base.AtomicFence(m)
	v24 = v11 + int32(2)
	if v24 != 0 {
		v11 = v24
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 0, 4)))
	v33 = int32(2147483647)
	if v32&v33 != v33 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v68 = F___pthread_rwlock_tryrdlock(m, v3)
	mBase = m.M
	if v68 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 4, 4)))
	v44 = base.AtomicRmwCmpxchg32(m, v3, int32(4), v40, v40+int32(1))
	if v40 != v44 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v46 = int32(-1)
	v48 = base.AtomicRmwCmpxchg32(m, v3, int32(0), v32, v46)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 8, 4)))
	v51 = F___timedwait(m, v3, v46)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619640, 4, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v3, int32(4), v55, v55-int32(1))
	if v55 != v59 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v51 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v51 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
}
func F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 664, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v12 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v8, int32(9), base.F64_convert_i32_u(v10))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v40 = int32(1)
			return v40
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 232, 4)))
			F__ZN11TDC_element5flushEP3THDb(m, v17, l0, int32(1))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v21 = int32(0)
				if l2 == int32(2) {
					v40 = v21
					return v40
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 340, 4)))
					v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v24, l2)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						if v27 == int32(0) {
							v40 = v21
							return v40
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 4)))
							m.T0[v34].(func(*base.Module, int32, int32, int32))(m, v31, v27, int32(0))
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v40 = int32(1)
								return v40
							}
						}
					}
				}
			}
		}
	}
}
