package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z16add_proc_to_listP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(76))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v6 + int32(72)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3068, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3068, 4))) = v15 + int32(1)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3076, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3076, 4))) = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(0)
		} else {
		}
		return base.B2i32(v6 == int32(0))
	}
}
func F__Z16btr_read_autoincP12dict_index_t(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	v5 = m.G0
	v7 = v5 - int32(736)
	m.G0 = v7
	v10 = v7 + int32(16)
	v11 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v7 + int32(48)
	v26 = v7 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4))) = v26
	v29 = v7 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = v26
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v33
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 2))) = uint16(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 712, 4))) = v33
	v50 = v7 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4))) = v50
	v53 = v7 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = v50
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))))
	v59 = v57 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))) = uint8(v59)
	v64 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l0, int32(1), v10, v7+int32(12))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		v110 = int32(m.ExcTag)
		v111 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZN5mtr_tD2Ev(m, v10)
		mBase = m.M
		v117 = m.ExcPending
		if v117 != 0 {
		} else {
			{
				m.ExcTag = uint32(v110)
				m.ExcVals[0] = uint64(v111)
				m.ExcPending = 1
			}
		}
		return int64(0)
	} else {
		if v64 != 0 {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 168, 4)))
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
			v68 = int64(56)
			v70 = int64(65280)
			v72 = int64(40)
			v75 = int64(16711680)
			v77 = int64(24)
			v79 = int64(4278190080)
			v81 = int64(8)
			v105 = v67<<(uint(v68)%64) | v67&v70<<(uint(v72)%64) | (v67&v75<<(uint(v77)%64) | v67&v79<<(uint(v81)%64)) | (int64(base.Ui64(v67)>>(uint(v81)%64))&v79 | int64(base.Ui64(v67)>>(uint(v77)%64))&v75 | (int64(base.Ui64(v67)>>(uint(v72)%64))&v70 | int64(base.Ui64(v67)>>(uint(v68)%64))))
		} else {
			v105 = int64(0)
		}
		F__ZN5mtr_t6commitEv(m, v10)
		mBase = m.M
		v107 = m.ExcPending
		if v107 != 0 {
			v110 = int32(m.ExcTag)
			v111 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZN5mtr_tD2Ev(m, v10)
			mBase = m.M
			v117 = m.ExcPending
			if v117 != 0 {
			} else {
				{
					m.ExcTag = uint32(v110)
					m.ExcVals[0] = uint64(v111)
					m.ExcPending = 1
				}
			}
			return int64(0)
		} else {
			F__ZN5mtr_tD2Ev(m, v10)
			mBase = m.M
			v120 = m.ExcPending
			if v120 != 0 {
				return int64(0)
			} else {
				m.G0 = v7 + int32(736)
				return v105
			}
		}
	}
}
func F__Z16buf_page_get_zip9page_id_t(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v200 int64
	_ = v200
	var v202 int32
	_ = v202
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v328 int32
	_ = v328
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v377 int32
	_ = v377
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v416 int64
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v435 int32
	_ = v435
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	goto L3
L1:
	;
	m.G0 = v14 + int32(16)
	return v502
L2:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 172, 4)))
	if v455 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L3:
	;
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
	goto L7
L5:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L114
	} else {
		goto L115
	}
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742312, 0, 4)))
	v40 = base.I32_wrap_i64(l0)
	v43 = base.I32_wrap_i64(int64(base.Ui64(l0) >> (uint(int64(32)) % 64)))
	v48 = int32(0)
	v49 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18742308), int32(0), 4)))))
	v50 = base.I32_rem_u_s(v40+v43*int32(1048577), v49)
	v51 = int32(2)
	v55 = base.I32_div_u_s(v50, int32(15))
	v60 = v39 + v50<<(uint(v51)%32) + v55<<(uint(v51)%32) + int32(4)
	v62 = v60 & int32(-64)
	v65 = v48
	goto L12
L7:
	;
	if v19 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v22 = F__Z10thd_to_trxPK3THD(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if v22 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1472, 4))) = v26 + int32(1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1468, 4)))
	if v30 == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v33 + int64(1)
	goto L6
L12:
	;
	v77 = int32(0)
	v78 = base.AtomicRmwCmpxchg32(m, v62, v77, v65, v65+int32(1))
	v79 = base.B2i32(v78 == v65)
	if v79 == v77 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32(v78) < base.Ui32(int32(1073741824)) {
		v65 = v78
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v78 == v65 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v188 != 0 {
		goto L48
	} else {
		goto L49
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v89 = v86
	goto L20
L20:
	;
	if v89 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L35
L22:
	;
	v102 = int32(-200)
	goto L25
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v113 = v102 + int32(10)
	if v113 != 0 {
		v102 = v113
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v116 = int32(0)
	goto L28
L27:
	;
	goto L26
L28:
	;
	v128 = int32(0)
	v129 = base.AtomicRmwCmpxchg32(m, v62, v128, v116, v116+int32(1))
	v130 = base.B2i32(v129 == v116)
	if v130 == v128 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v130 == int32(0) {
		v89 = v89 - int32(1)
		goto L20
	} else {
		goto L34
	}
L30:
	;
	if base.Ui32(v129) < base.Ui32(int32(1073741824)) {
		v116 = v129
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	goto L32
L34:
	;
	goto L18
L35:
	;
	goto L37
L36:
	;
	goto L18
L37:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L38
L38:
	;
	v155 = int32(0)
	goto L40
L40:
	;
	v167 = int32(0)
	v168 = base.AtomicRmwCmpxchg32(m, v62, v167, v155, v155+int32(1))
	v169 = base.B2i32(v168 == v155)
	if v169 == v167 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v169 == int32(0) {
		goto L35
	} else {
		goto L46
	}
L42:
	;
	if base.Ui32(v168) < base.Ui32(int32(1073741824)) {
		v155 = v168
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	goto L44
L46:
	;
	goto L36
L47:
	;
	v377 = int32(0)
	goto L98
L48:
	;
	v191 = v188
	goto L51
L49:
	;
	goto L50
L50:
	;
	v215 = int32(0)
	v216 = base.AtomicRmwSub32(m, v62, v215, int32(1))
	v220 = F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m, l0, v14+int32(12), v60, v215)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L57
	}
L51:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	if v200 == l0 {
		v366 = v191
		goto L47
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4)))
	if v202 != 0 {
		v191 = v202
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v363 = base.AtomicRmwSub32(m, v220, int32(180), int32(1))
	v366 = v220
	goto L47
L56:
	;
	goto L86
L57:
	;
	if v220 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v224 = int32(0)
	goto L61
L59:
	;
	goto L60
L60:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v299 != int32(40) {
		goto L81
	} else {
		goto L82
	}
L61:
	;
	v236 = int32(0)
	v237 = base.AtomicRmwCmpxchg32(m, v62, v236, v224, v224+int32(1))
	v238 = base.B2i32(v237 == v224)
	if v238 == v236 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v237 == v224 {
		goto L55
	} else {
		goto L67
	}
L63:
	;
	if base.Ui32(v237) < base.Ui32(int32(1073741824)) {
		v224 = v237
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	goto L65
L67:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	v254 = v245
	goto L68
L68:
	;
	if v254 == int32(0) {
		goto L56
	} else {
		goto L70
	}
L69:
	;
	goto L55
L70:
	;
	v263 = int32(-200)
	goto L71
L71:
	;
	v274 = v263 + int32(10)
	if v274 != 0 {
		v263 = v274
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v277 = int32(0)
	goto L74
L73:
	;
	goto L72
L74:
	;
	v289 = int32(0)
	v290 = base.AtomicRmwCmpxchg32(m, v62, v289, v277, v277+int32(1))
	v291 = base.B2i32(v290 == v277)
	if v291 == v289 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v291 == int32(0) {
		v254 = v254 - int32(1)
		goto L68
	} else {
		goto L80
	}
L76:
	;
	if base.Ui32(v290) < base.Ui32(int32(1073741824)) {
		v277 = v290
		goto L74
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	goto L78
L80:
	;
	goto L69
L81:
	;
	v302 = F__Z9ut_strerr7dberr_t(m, v299)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L5
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v502 = int32(0)
	goto L1
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v43
	F__Z15sql_print_errorPKcz(m, int32(8513859), v14)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L5
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	goto L88
L87:
	;
	goto L55
L88:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L89
L89:
	;
	v328 = int32(0)
	goto L91
L91:
	;
	v340 = int32(0)
	v341 = base.AtomicRmwCmpxchg32(m, v62, v340, v328, v328+int32(1))
	v342 = base.B2i32(v341 == v328)
	if v342 == v340 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v342 == int32(0) {
		goto L86
	} else {
		goto L97
	}
L93:
	;
	if base.Ui32(v341) < base.Ui32(int32(1073741824)) {
		v328 = v341
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	goto L95
L97:
	;
	goto L87
L98:
	;
	v390 = base.AtomicRmwCmpxchg32(m, v366, int32(156), v377, v377+int32(1))
	v391 = base.B2i32(v390 == v377)
	if v391 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v399 = base.AtomicRmwSub32(m, v62, int32(0), int32(1))
	if v390 == v377 {
		goto L2
	} else {
		goto L104
	}
L100:
	;
	if int32(0) <= v390 {
		v377 = v390
		goto L98
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	goto L99
L103:
	;
	goto L102
L104:
	;
	v401 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v402 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v435 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v65 = int32(0)
	goto L12
L106:
	;
	v406 = v402
	goto L107
L107:
	;
	v416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 8)))
	if l0 != v416 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v420 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v406, int32(0))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L5
	} else {
		goto L113
	}
L109:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 8, 4)))
	if v418 != 0 {
		v406 = v418
		goto L107
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	goto L105
L113:
	;
	goto L105
L114:
	;
	return int32(0)
L115:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L116:
	;
	v460 = base.AtomicRmwSub32(m, v366, int32(156), int32(1))
	if v460 != int32(-2147483647) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	goto L118
L118:
	;
	v470 = base.AtomicLoad32_16u(m, v366, int32(30))
	if v470 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L119:
	;
	v502 = int32(0)
	goto L1
L120:
	;
	goto L121
L121:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v366+int32(32))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	v502 = int32(0)
	goto L1
L123:
	;
	v475 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	base.AtomicStore32_16(m, v366, int32(30), v475)
	goto L125
L124:
	;
	goto L125
L125:
	;
	v479 = base.AtomicLoad32_16u(m, v366, int32(178))
	if v479&int32(16) != 0 {
		v502 = v366
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v484 = base.AtomicLoad32_16u(m, int32(18742210), int32(0))
	if v484 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v486 = base.AtomicLoad32_16u(m, v366, int32(30))
	if v486 == int32(0) {
		v502 = v366
		goto L1
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v499 = base.AtomicRmwOr32_16u(m, v366, int32(178), int32(16))
	v502 = v366
	goto L1
L130:
	;
	v491 = base.AtomicLoad32_16u(m, int32(18742208), int32(0))
	if base.Ui32((v491-v486)&int32(65535)) <= base.Ui32(v484) {
		v502 = v366
		goto L1
	} else {
		goto L131
	}
L131:
	;
	goto L129
}
func F__Z16collect_longlongPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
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
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(800)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v4)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
	if v20 == int32(1) {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v27 = int32(44)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v27)
		v32 = F__ZN6String6appendEPKcm(m, v26, v10+int32(799), int32(1))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			v109 = int32(m.ExcTag)
			v110 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v113 == int32(1) {
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v118)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v38 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v38)
			v43 = F__ZN6String6appendEPKcm(m, v37, v10+int32(799), int32(1))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v113 == int32(1) {
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v118)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v49 = m.G1
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(372))), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2484, 4)))
				v54 = F__ZN6String7set_intExbPK15charset_info_st(m, v10+int32(8), v47, int32(0), v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v113 == int32(1) {
						v116 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v118)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					if v56 == int32(0) {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v96 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
						v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v130 == int32(1) {
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v135)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
						v62 = v61 + v56
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
						if base.Ui32(v63) <= base.Ui32(v62) {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
							if base.Ui32(v65) <= base.Ui32(int32(4095)) {
								v71 = v65<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v71
								v73 = v71
							} else {
								v73 = v65
							}
							v77 = F__ZN13Binary_string11realloc_rawEm(m, v60+int32(4), v73+v62)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v77 != 0 {
								} else {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									v82 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
									if v56 != 0 {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
										base.MemoryCopy(m, v84+v85, v59, v56)
									} else {
									}
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
								}
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v96 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
								v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v113 == int32(1) {
										v116 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v118)
										mBase = m.M
										v120 = m.ExcPending
										if v120 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v109)
												m.ExcVals[0] = uint64(v110)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v130 == int32(1) {
										v133 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v135)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v143 = m.ExcPending
											if v143 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(800)
											return int32(0)
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								}
							}
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v82 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
							if v56 != 0 {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								base.MemoryCopy(m, v84+v85, v59, v56)
							} else {
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v96 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
							v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v130 == int32(1) {
									v133 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v135)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	} else {
		v34 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v34)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v38 = int32(39)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v38)
		v43 = F__ZN6String6appendEPKcm(m, v37, v10+int32(799), int32(1))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			v109 = int32(m.ExcTag)
			v110 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v113 == int32(1) {
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v118)
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v49 = m.G1
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(372))), 0, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2484, 4)))
			v54 = F__ZN6String7set_intExbPK15charset_info_st(m, v10+int32(8), v47, int32(0), v53)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v113 == int32(1) {
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v118)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
				if v56 == int32(0) {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v96 = int32(39)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
					v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						v109 = int32(m.ExcTag)
						v110 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v113 == int32(1) {
							v116 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v118)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v130 == int32(1) {
							v133 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v135)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						} else {
							m.G0 = v10 + int32(800)
							return int32(0)
						}
					}
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
					v62 = v61 + v56
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
					if base.Ui32(v63) <= base.Ui32(v62) {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
						if base.Ui32(v65) <= base.Ui32(int32(4095)) {
							v71 = v65<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = v71
							v73 = v71
						} else {
							v73 = v65
						}
						v77 = F__ZN13Binary_string11realloc_rawEm(m, v60+int32(4), v73+v62)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v77 != 0 {
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
								v82 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
								if v56 != 0 {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
									base.MemoryCopy(m, v84+v85, v59, v56)
								} else {
								}
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
							}
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v96 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
							v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v113 == int32(1) {
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v118)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v130 == int32(1) {
									v133 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v135)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(800)
										return int32(0)
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							}
						}
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
						v82 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v62)), 0, 1))) = uint8(v82)
						if v56 != 0 {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
							base.MemoryCopy(m, v84+v85, v59, v56)
						} else {
						}
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v88 + v56
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v96 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 799, 1))) = uint8(v96)
						v101 = F__ZN6String6appendEPKcm(m, v95, v10+int32(799), int32(1))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v113 == int32(1) {
								v116 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v116)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v118)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v130 == int32(1) {
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v133)
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v135)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(800)
									return int32(0)
								}
							} else {
								m.G0 = v10 + int32(800)
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	if l1 == int32(0) {
		return
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		if v6 == int32(0) {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(int32(3)) <= base.Ui32(v9-int32(4)) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8724300), int32(8702075), int32(383))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v15 == int32(0) {
					if v14 != 0 {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576611), int32(8702075), int32(386))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
						return
					}
				} else {
					if v14 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8576612), int32(8702075), int32(390))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l1
						return
					}
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8432709), int32(8702075), int32(380))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z16hint_table_statePK3THDPK5TABLE14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1188, 4)))
	if v8 == int32(0) {
		v41 = l2
	} else {
		v12 = l1 * int32(12)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27752361, 1))))
		if v13 != 0 {
			v41 = l2
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1184, 4)))
			if v14 != 0 {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
				v16 = base.I64_extend_i32_u(l1)
				if base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(v16)%64)))&int32(1) != 0 {
					v35 = v14
					v36 = v16
					v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
					v41 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v36) % 64)))
				} else {
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(27752352))), 8, 1))))
					if v24 != int32(1) {
						v41 = l2
					} else {
						v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
						v28 = base.I64_extend_i32_u(l1)
						if base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(v28)%64)))&int32(1) == int32(0) {
							v41 = l2
						} else {
							v35 = v8
							v36 = v28
							v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
							v41 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v36) % 64)))
						}
					}
				}
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(27752352))), 8, 1))))
				if v24 != int32(1) {
					v41 = l2
				} else {
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
					v28 = base.I64_extend_i32_u(l1)
					if base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(v28)%64)))&int32(1) == int32(0) {
						v41 = l2
					} else {
						v35 = v8
						v36 = v28
						v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8)))
						v41 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v36) % 64)))
					}
				}
			}
		}
	}
	return v41 & int32(1)
}
func F__Z16reuse_freed_buffP8st_queueP11Merge_chunkj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v15 = v10 + int32(4)
	v19 = int32(1)
	goto L4
L3:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8))) = v35 + v36
	goto L1
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if v13 == v22 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v13
	goto L3
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v24
	goto L3
L7:
	;
	goto L8
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v26 != v27 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v32 = v19 + int32(1)
	if base.Ui32(v7) < base.Ui32(v32) {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L5
L12:
	;
	v15 = v15 + int32(4)
	v19 = v32
	goto L4
}
func F__Z16row_log_allocatePK5trx_tP12dict_index_tP12dict_table_tbPK8dtuple_tPKmPKcPK5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v45 int64
	_ = v45
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v64 int64
	_ = v64
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	v4 = l3
	v9 = l8
	v11, v11__h = 0x0, 0x0
	v14 = F___wrap_malloc(m, int32(131264))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(-1)
			v32 = m.G0
			v34 = v32 - int32(32)
			v36 = v34 + int32(16)
			v37 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = v37
			v40 = v34 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8))) = v37
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 8))) = v45
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(12))), 0, 8))) = v49
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 8))) = v53
			v58 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = l4
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 1))) = uint8(v4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = l2
			v64 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8))) = v64
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v58
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 8))) = v64
			v72, v72__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v14, int32(65624), v72, v72__h)
			base.Simd_p_v128_store(m, v14, int32(131200), v11, v11__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131224, 4))) = l6
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131248, 8))) = v64
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131240, 4))) = l7
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131236, 1))) = uint8(v9)
			v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8))) = v82
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v86 = int32(base.Ui32(v84) >> (uint(int32(20)) % 32))
			v88 = v86 & int32(1023)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131228, 4))) = v88
			if l2 == v58 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4))) = int32(0)
				v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
				v170 = v166&int32(62463) | int32(1024)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v170)
				v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
				if v173 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
					if l2 == int32(0) {
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
					} else {
					}
					v209 = int32(0)
					v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
					if v210&int32(67108864) == v209 {
					} else {
						v216 = int64(1)
						v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
						v220 = v218 + v216
						v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
						if base.Ui64(v220) <= base.Ui64(v222) {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
						}
					}
					return int32(1)
				} else {
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131216, 4))) = v177
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65640, 4))) = v177
					v183 = F_my_large_malloc(m, v14+int32(131216), int32(16))
					mBase = m.M
					v184 = m.ExcPending
					if v184 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v183
						v189 = F_my_large_malloc(m, v14+int32(65640), int32(16))
						mBase = m.M
						v190 = m.ExcPending
						if v190 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 4))) = v189
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4)))
							if v189 != 0 {
								v194 = v192
							} else {
								v194 = int32(0)
							}
							if v194 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
								if l2 == int32(0) {
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
								} else {
								}
								v209 = int32(0)
								v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
								if v210&int32(67108864) == v209 {
								} else {
									v216 = int64(1)
									v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
									v220 = v218 + v216
									v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
									if base.Ui64(v220) <= base.Ui64(v222) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
									}
								}
								return int32(1)
							} else {
								F__Z12row_log_freeP9row_log_t(m, v14)
								mBase = m.M
								v196 = m.ExcPending
								if v196 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					}
				}
			} else {
				if (v86^v84)&int32(1023) == int32(0) {
					v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
					if v97&int32(64) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4))) = int32(0)
						v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
						v170 = v166&int32(62463) | int32(1024)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v170)
						v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
						if v173 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
							if l2 == int32(0) {
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
							} else {
							}
							v209 = int32(0)
							v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
							if v210&int32(67108864) == v209 {
							} else {
								v216 = int64(1)
								v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
								v220 = v218 + v216
								v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
								if base.Ui64(v220) <= base.Ui64(v222) {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
								}
							}
							return int32(1)
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131216, 4))) = v177
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65640, 4))) = v177
							v183 = F_my_large_malloc(m, v14+int32(131216), int32(16))
							mBase = m.M
							v184 = m.ExcPending
							if v184 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v183
								v189 = F_my_large_malloc(m, v14+int32(65640), int32(16))
								mBase = m.M
								v190 = m.ExcPending
								if v190 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 4))) = v189
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4)))
									if v189 != 0 {
										v194 = v192
									} else {
										v194 = int32(0)
									}
									if v194 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
										if l2 == int32(0) {
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
										} else {
										}
										v209 = int32(0)
										v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
										if v210&int32(67108864) == v209 {
										} else {
											v216 = int64(1)
											v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
											v220 = v218 + v216
											v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
											if base.Ui64(v220) <= base.Ui64(v222) {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
											}
										}
										return int32(1)
									} else {
										F__Z12row_log_freeP9row_log_t(m, v14)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								}
							}
						}
					} else {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 64, 4)))
						if v103 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4))) = int32(0)
							v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
							v170 = v166&int32(62463) | int32(1024)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v170)
							v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
							if v173 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
								if l2 == int32(0) {
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
								} else {
								}
								v209 = int32(0)
								v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
								if v210&int32(67108864) == v209 {
								} else {
									v216 = int64(1)
									v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
									v220 = v218 + v216
									v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
									if base.Ui64(v220) <= base.Ui64(v222) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
									}
								}
								return int32(1)
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131216, 4))) = v177
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65640, 4))) = v177
								v183 = F_my_large_malloc(m, v14+int32(131216), int32(16))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v183
									v189 = F_my_large_malloc(m, v14+int32(65640), int32(16))
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 4))) = v189
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4)))
										if v189 != 0 {
											v194 = v192
										} else {
											v194 = int32(0)
										}
										if v194 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
											if l2 == int32(0) {
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
											} else {
											}
											v209 = int32(0)
											v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
											if v210&int32(67108864) == v209 {
											} else {
												v216 = int64(1)
												v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
												v220 = v218 + v216
												v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
												if base.Ui64(v220) <= base.Ui64(v222) {
												} else {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
												}
											}
											return int32(1)
										} else {
											F__Z12row_log_freeP9row_log_t(m, v14)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								}
							}
						} else {
							v108 = v84 & int32(1023)
							v109 = v108 - v88
							if base.Ui32(int32(536870911)) < base.Ui32(v109) {
								v114 = int32(-1)
							} else {
								v114 = v109 << (uint(int32(3)) % 32)
							}
							v116 = F__ZnwmRKSt9nothrow_t(m, v114, int32(16489012))
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4))) = v116
								if base.Ui32(v108) <= base.Ui32(v88) {
								} else {
									v129 = v88
									v130 = int32(0)
									v131 = v88 * int32(12)
									for {
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4)))
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v131)), 0, 4)))
										v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v130)), 0, 8))) = v140
										v147 = v129 + int32(1)
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
										if base.Ui32(v147) < base.Ui32(v148&int32(1023)) {
											v129 = v147
											v130 = v130 + int32(8)
											v131 = v131 + int32(12)
											continue
										} else {
											break
										}
										break
									}
								}
								v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
								v170 = v166&int32(62463) | int32(1024)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v170)
								v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
								if v173 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
									if l2 == int32(0) {
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
									} else {
									}
									v209 = int32(0)
									v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
									if v210&int32(67108864) == v209 {
									} else {
										v216 = int64(1)
										v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
										v220 = v218 + v216
										v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
										if base.Ui64(v220) <= base.Ui64(v222) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
										}
									}
									return int32(1)
								} else {
									v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131216, 4))) = v177
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65640, 4))) = v177
									v183 = F_my_large_malloc(m, v14+int32(131216), int32(16))
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v183
										v189 = F_my_large_malloc(m, v14+int32(65640), int32(16))
										mBase = m.M
										v190 = m.ExcPending
										if v190 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 4))) = v189
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4)))
											if v189 != 0 {
												v194 = v192
											} else {
												v194 = int32(0)
											}
											if v194 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
												if l2 == int32(0) {
													v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
												} else {
												}
												v209 = int32(0)
												v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
												if v210&int32(67108864) == v209 {
												} else {
													v216 = int64(1)
													v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
													v220 = v218 + v216
													v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
													if base.Ui64(v220) <= base.Ui64(v222) {
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
													}
												}
												return int32(1)
											} else {
												F__Z12row_log_freeP9row_log_t(m, v14)
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
													return int32(0)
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
				} else {
					v108 = v84 & int32(1023)
					v109 = v108 - v88
					if base.Ui32(int32(536870911)) < base.Ui32(v109) {
						v114 = int32(-1)
					} else {
						v114 = v109 << (uint(int32(3)) % 32)
					}
					v116 = F__ZnwmRKSt9nothrow_t(m, v114, int32(16489012))
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4))) = v116
						if base.Ui32(v108) <= base.Ui32(v88) {
						} else {
							v129 = v88
							v130 = int32(0)
							v131 = v88 * int32(12)
							for {
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131232, 4)))
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v131)), 0, 4)))
								v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v130)), 0, 8))) = v140
								v147 = v129 + int32(1)
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
								if base.Ui32(v147) < base.Ui32(v148&int32(1023)) {
									v129 = v147
									v130 = v130 + int32(8)
									v131 = v131 + int32(12)
									continue
								} else {
									break
								}
								break
							}
						}
						v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))))
						v170 = v166&int32(62463) | int32(1024)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 2))) = uint16(v170)
						v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
						if v173 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
							if l2 == int32(0) {
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
							} else {
							}
							v209 = int32(0)
							v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
							if v210&int32(67108864) == v209 {
							} else {
								v216 = int64(1)
								v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
								v220 = v218 + v216
								v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
								if base.Ui64(v220) <= base.Ui64(v222) {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
								}
							}
							return int32(1)
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131216, 4))) = v177
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65640, 4))) = v177
							v183 = F_my_large_malloc(m, v14+int32(131216), int32(16))
							mBase = m.M
							v184 = m.ExcPending
							if v184 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4))) = v183
								v189 = F_my_large_malloc(m, v14+int32(65640), int32(16))
								mBase = m.M
								v190 = m.ExcPending
								if v190 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 65644, 4))) = v189
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131220, 4)))
									if v189 != 0 {
										v194 = v192
									} else {
										v194 = int32(0)
									}
									if v194 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v14
										if l2 == int32(0) {
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 80, 4))) = v204
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 131256, 4))) = l0
										} else {
										}
										v209 = int32(0)
										v210 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
										if v210&int32(67108864) == v209 {
										} else {
											v216 = int64(1)
											v218 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), v216)
											v220 = v218 + v216
											v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8)))
											if base.Ui64(v220) <= base.Ui64(v222) {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568528, 0, 8))) = v220
											}
										}
										return int32(1)
									} else {
										F__Z12row_log_freeP9row_log_t(m, v14)
										mBase = m.M
										v196 = m.ExcPending
										if v196 != 0 {
											return int32(0)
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
	}
}
func F__Z16rr_from_pointersP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v7 == v8 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v18 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	return int32(-1)
L4:
	;
	goto L5
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v7 + v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	v18 = F__ZN7handler10ha_rnd_posEPhS0_(m, v16, v17, v7)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v18 == int32(120) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L2
L9:
	;
	v24 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	v26 = v18
	goto L11
L11:
	;
	return v26
L12:
	;
	v26 = v24
	goto L11
}
func F__Z16srv_mon_get_name12monitor_id_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	if int32(196) <= l0 {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739486), int32(8703740), int32(1080))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(24))), 18634736, 4)))
		return v13
	}
}
