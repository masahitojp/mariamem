package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z11add_join_onP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	if l2 != 0 {
		v5 = m.G0
		v6 = F__Z14normalize_condP3THDP4Item(m, l0, l2)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			if v8 != 0 {
				v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v11 = F_alloc_root(m, v9, int32(176))
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					m.ExcPending = 0
					m.G0 = v5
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
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v20 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v11, l0, v19, v6)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return
					} else {
						v22 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = int32(16252508)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16251608)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 160, 4))) = int32(18586424)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 4))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4))) = v20 + int32(160)
						v35 = v20
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v35
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 4)))
						m.T0[v39].(func(*base.Module, int32))(m, v35)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							return
						}
					}
				}
			} else {
				v35 = v6
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v35
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 4)))
				m.T0[v39].(func(*base.Module, int32))(m, v35)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		return
	}
}
func F__Z11dict_createv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v166 int64
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	v9 = m.G0
	v11 = v9 - int32(736)
	m.G0 = v11
	goto L2
L1:
	;
	F__ZN5mtr_tD2Ev(m, v14)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L75
	} else {
		goto L77
	}
L2:
	;
	goto L5
L3:
	;
	v348 = v331
	goto L1
L4:
	;
	v339 = int32(m.ExcTag)
	v340 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN5mtr_tD2Ev(m, v14)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L75
	} else {
		goto L76
	}
L5:
	;
	v14 = v11 + int32(8)
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v11 + int32(40)
	v30 = v11 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v30
	v33 = v11 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v30
	goto L8
L6:
	;
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v37
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = v37
	v54 = v11 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v54
	v57 = v11 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v54
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v63 = v61 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v63)
	goto L9
L8:
	;
	goto L6
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v70 = int32(0)
	v72 = F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m, v66, int32(94), v14, v11+int32(732), v70, v70)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	F__ZN5mtr_t6commitEv(m, v14)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L4
	} else {
		goto L72
	}
L11:
	;
	if v72 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	if v76 != int64(7) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667116), int32(8702449), int32(119))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, v14, v72, v84+int32(46))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, v14, v72, v89+int32(54))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v96 = v94 + int32(66)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	if v97&int32(1) != 0 {
		v112 = v96
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v254 = F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m, v249, int64(1), int32(0), v14, v11+int32(732))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L4
	} else {
		goto L57
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = int32(167772160)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v120) {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v100 != 0 {
		v112 = v96
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 1, 1))))
	if v103 != 0 {
		v112 = v94 + int32(67)
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 2, 1))))
	if v106 != 0 {
		v112 = v94 + int32(68)
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 3, 1))))
	if v107 == int32(10) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v112 = v94 + int32(69)
	goto L20
L26:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	if v194&int32(1) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L27:
	;
	v123 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v72, int32(16), 8))), uint64(v123))
	goto L26
L28:
	;
	goto L29
L29:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v128 = v126 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v128)
	if v126&int32(3) == int32(1) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	goto L26
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v134 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v142 = v139
	v143 = v134 << (uint(int32(3)) % 32)
	goto L33
L33:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	if v146 != v72 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L30
L35:
	;
	v178 = int32(8)
	v181 = v143 - v178
	if v181 != 0 {
		v142 = v142 + v178
		v143 = v181
		goto L33
	} else {
		goto L43
	}
L36:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(4))), 0, 4)))
	if v150&int32(6) == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v150&int32(16) != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(4))), 0, 4))) = v150 | int32(16)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	if v162&int32(8) != 0 {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v166 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v72, int32(16), 8)))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	if base.Ui64(v166) < base.Ui64(int64(2)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v174 = int32(8)
	goto L42
L41:
	;
	v174 = int32(0)
	goto L42
L42:
	;
	v175 = v167&int32(247) | v174
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v175)
	goto L26
L43:
	;
	goto L34
L44:
	;
	v199 = v112 - v115
	v202 = v94 + int32(70) - v112
	if base.Ui32(v202) <= base.Ui32(int32(490)) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	goto L19
L47:
	;
	v236 = v202 + v199
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v236)
	goto L46
L48:
	;
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v209 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v14, v205, v72, v202, int32(1), v199&int32(65535))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L4
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	v222 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v14, v218, v72, v202, int32(0), v199&int32(65535))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L4
	} else {
		goto L55
	}
L51:
	;
	if v202 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	base.MemoryCopy(m, v209, v112, v202)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 516, 4))) = v209 + v202 - v212 - int32(8)
	goto L47
L55:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 516, 4))) = v222 - v224 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, v11+int32(168), v112, v202)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	goto L47
L57:
	;
	if v254 == int32(-1) {
		goto L10
	} else {
		goto L58
	}
L58:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v261 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v14, v72, v258+int32(70), v254)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v269 = F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m, v264, int64(5), int32(0), v14, v11+int32(732))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	if v269 == int32(-1) {
		goto L10
	} else {
		goto L61
	}
L61:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v276 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v14, v72, v273+int32(74), v269)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L4
	} else {
		goto L62
	}
L62:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v284 = F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m, v279, int64(2), int32(0), v14, v11+int32(732))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	if v284 == int32(-1) {
		goto L10
	} else {
		goto L64
	}
L64:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v291 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v14, v72, v288+int32(78), v284)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v299 = F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m, v294, int64(3), int32(0), v14, v11+int32(732))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L4
	} else {
		goto L66
	}
L66:
	;
	if v299 == int32(-1) {
		goto L10
	} else {
		goto L67
	}
L67:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v306 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v14, v72, v303+int32(82), v299)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v314 = F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m, v309, int64(4), int32(0), v14, v11+int32(732))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L4
	} else {
		goto L69
	}
L69:
	;
	if v314 == int32(-1) {
		goto L10
	} else {
		goto L70
	}
L70:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 168, 4)))
	v321 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v14, v72, v318+int32(86), v314)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L4
	} else {
		goto L71
	}
L71:
	;
	goto L10
L72:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 732, 4)))
	if v330 != 0 {
		v348 = v330
		goto L1
	} else {
		goto L73
	}
L73:
	;
	v331 = F__Z9dict_bootv(m)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L4
	} else {
		goto L74
	}
L74:
	;
	goto L3
L75:
	;
	return int32(0)
L76:
	;
	{
		m.ExcTag = uint32(v339)
		m.ExcVals[0] = uint64(v340)
		m.ExcPending = 1
	}
	goto L75
L77:
	;
	m.G0 = v11 + int32(736)
	return v348
}
func F__Z11os_aio_initv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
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
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v124 int32
	_ = v124
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
	v13 = int32(8)
	v14 = v12 << (uint(v13) % 32)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
	v18 = v16 << (uint(v13) % 32)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621248, 0, 1))))
	if v20 != 0 {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v22, v14+v18, int32(0))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v27
			if v29 != 0 {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
				m.T0[v32].(func(*base.Module, int32))(m, v29)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v137 = m.ExcPending
					if v137 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v36 = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
					if v36 != 0 {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
						v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v72)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v75
							F__Z21sql_print_informationPKcz(m, int32(8510216), v9)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v85 = F__Znwm(m, int32(248))
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
									v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											v96 = int32(m.ExcTag)
											v97 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
											} else {
												{
													m.ExcTag = uint32(v96)
													m.ExcVals[0] = uint64(v97)
													m.ExcPending = 1
												}
											}
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
											v107 = F__Znwm(m, int32(248))
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
												v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
													mBase = m.M
													v118 = m.ExcPending
													if v118 != 0 {
														v119 = int32(m.ExcTag)
														v120 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
														mBase = m.M
														v124 = m.ExcPending
														if v124 != 0 {
														} else {
															{
																m.ExcTag = uint32(v119)
																m.ExcVals[0] = uint64(v120)
																m.ExcPending = 1
															}
														}
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
														v144 = int32(0)
														m.G0 = v9 + int32(16)
														return v144
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v40 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621248, 0, 1))) = uint8(v40)
						F__Z17sql_print_warningPKcz(m, int32(8769264), v40)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
							v52 = F__Znwm(m, int32(8))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v50
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16876348)
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v52
								if v57 != 0 {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
									m.T0[v60].(func(*base.Module, int32))(m, v57)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
										v64 = v63
										if v64 != 0 {
											v85 = F__Znwm(m, int32(248))
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
												v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														v96 = int32(m.ExcTag)
														v97 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
														} else {
															{
																m.ExcTag = uint32(v96)
																m.ExcVals[0] = uint64(v97)
																m.ExcPending = 1
															}
														}
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
														v107 = F__Znwm(m, int32(248))
														mBase = m.M
														v108 = m.ExcPending
														if v108 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
															v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
															mBase = m.M
															v112 = m.ExcPending
															if v112 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v137 = m.ExcPending
																if v137 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
																mBase = m.M
																v118 = m.ExcPending
																if v118 != 0 {
																	v119 = int32(m.ExcTag)
																	v120 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
																	mBase = m.M
																	v124 = m.ExcPending
																	if v124 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v119)
																			m.ExcVals[0] = uint64(v120)
																			m.ExcPending = 1
																		}
																	}
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v137 = m.ExcPending
																	if v137 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
																	v144 = int32(0)
																	m.G0 = v9 + int32(16)
																	return v144
																}
															}
														}
													}
												}
											}
										} else {
											F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v144 = int32(-1)
												m.G0 = v9 + int32(16)
												return v144
											}
										}
									}
								} else {
									v64 = v52
									if v64 != 0 {
										v85 = F__Znwm(m, int32(248))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
											v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													v96 = int32(m.ExcTag)
													v97 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
													mBase = m.M
													v101 = m.ExcPending
													if v101 != 0 {
													} else {
														{
															m.ExcTag = uint32(v96)
															m.ExcVals[0] = uint64(v97)
															m.ExcPending = 1
														}
													}
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
													v107 = F__Znwm(m, int32(248))
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
														v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
															mBase = m.M
															v118 = m.ExcPending
															if v118 != 0 {
																v119 = int32(m.ExcTag)
																v120 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
																mBase = m.M
																v124 = m.ExcPending
																if v124 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v119)
																		m.ExcVals[0] = uint64(v120)
																		m.ExcPending = 1
																	}
																}
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v137 = m.ExcPending
																if v137 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
																v144 = int32(0)
																m.G0 = v9 + int32(16)
																return v144
															}
														}
													}
												}
											}
										}
									} else {
										F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v144 = int32(-1)
											m.G0 = v9 + int32(16)
											return v144
										}
									}
								}
							}
						}
					}
				}
			} else {
				v36 = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(0)
				if v36 != 0 {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
					v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v72)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v75
						F__Z21sql_print_informationPKcz(m, int32(8510216), v9)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v85 = F__Znwm(m, int32(248))
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
								v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										v96 = int32(m.ExcTag)
										v97 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
										} else {
											{
												m.ExcTag = uint32(v96)
												m.ExcVals[0] = uint64(v97)
												m.ExcPending = 1
											}
										}
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
										v107 = F__Znwm(m, int32(248))
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
											v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													v119 = int32(m.ExcTag)
													v120 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
													mBase = m.M
													v124 = m.ExcPending
													if v124 != 0 {
													} else {
														{
															m.ExcTag = uint32(v119)
															m.ExcVals[0] = uint64(v120)
															m.ExcPending = 1
														}
													}
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
													v144 = int32(0)
													m.G0 = v9 + int32(16)
													return v144
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v40 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621248, 0, 1))) = uint8(v40)
					F__Z17sql_print_warningPKcz(m, int32(8769264), v40)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
						v52 = F__Znwm(m, int32(8))
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16876348)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v52
							if v57 != 0 {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
								m.T0[v60].(func(*base.Module, int32))(m, v57)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
									v64 = v63
									if v64 != 0 {
										v85 = F__Znwm(m, int32(248))
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
											v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													v96 = int32(m.ExcTag)
													v97 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
													mBase = m.M
													v101 = m.ExcPending
													if v101 != 0 {
													} else {
														{
															m.ExcTag = uint32(v96)
															m.ExcVals[0] = uint64(v97)
															m.ExcPending = 1
														}
													}
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
													v107 = F__Znwm(m, int32(248))
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
														v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
															mBase = m.M
															v118 = m.ExcPending
															if v118 != 0 {
																v119 = int32(m.ExcTag)
																v120 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
																mBase = m.M
																v124 = m.ExcPending
																if v124 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v119)
																		m.ExcVals[0] = uint64(v120)
																		m.ExcPending = 1
																	}
																}
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v137 = m.ExcPending
																if v137 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
																v144 = int32(0)
																m.G0 = v9 + int32(16)
																return v144
															}
														}
													}
												}
											}
										}
									} else {
										F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v144 = int32(-1)
											m.G0 = v9 + int32(16)
											return v144
										}
									}
								}
							} else {
								v64 = v52
								if v64 != 0 {
									v85 = F__Znwm(m, int32(248))
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
										v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												v96 = int32(m.ExcTag)
												v97 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
												} else {
													{
														m.ExcTag = uint32(v96)
														m.ExcVals[0] = uint64(v97)
														m.ExcPending = 1
													}
												}
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
												v107 = F__Znwm(m, int32(248))
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
													v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
													mBase = m.M
													v112 = m.ExcPending
													if v112 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
														mBase = m.M
														v118 = m.ExcPending
														if v118 != 0 {
															v119 = int32(m.ExcTag)
															v120 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
															mBase = m.M
															v124 = m.ExcPending
															if v124 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v119)
																	m.ExcVals[0] = uint64(v120)
																	m.ExcPending = 1
																}
															}
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
															v144 = int32(0)
															m.G0 = v9 + int32(16)
															return v144
														}
													}
												}
											}
										}
									}
								} else {
									F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v144 = int32(-1)
										m.G0 = v9 + int32(16)
										return v144
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
		v52 = F__Znwm(m, int32(8))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16876348)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v52
			if v57 != 0 {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 20, 4)))
				m.T0[v60].(func(*base.Module, int32))(m, v57)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v137 = m.ExcPending
					if v137 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
					v64 = v63
					if v64 != 0 {
						v85 = F__Znwm(m, int32(248))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
							v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									v96 = int32(m.ExcTag)
									v97 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
									} else {
										{
											m.ExcTag = uint32(v96)
											m.ExcVals[0] = uint64(v97)
											m.ExcPending = 1
										}
									}
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
									v107 = F__Znwm(m, int32(248))
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
										v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												v119 = int32(m.ExcTag)
												v120 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
												} else {
													{
														m.ExcTag = uint32(v119)
														m.ExcVals[0] = uint64(v120)
														m.ExcPending = 1
													}
												}
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
												v144 = int32(0)
												m.G0 = v9 + int32(16)
												return v144
											}
										}
									}
								}
							}
						}
					} else {
						F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v144 = int32(-1)
							m.G0 = v9 + int32(16)
							return v144
						}
					}
				}
			} else {
				v64 = v52
				if v64 != 0 {
					v85 = F__Znwm(m, int32(248))
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621304, 0, 4)))
						v89 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v85, v14)
						mBase = m.M
						v90 = m.ExcPending
						if v90 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v137 = m.ExcPending
							if v137 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN5tpool10task_groupC2Ejb(m, v89+int32(112), v88, int32(0))
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								v96 = int32(m.ExcTag)
								v97 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v89)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
								} else {
									{
										m.ExcTag = uint32(v96)
										m.ExcVals[0] = uint64(v97)
										m.ExcPending = 1
									}
								}
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618856, 0, 4))) = v89
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 240, 4))) = v14
								v107 = F__Znwm(m, int32(248))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621308, 0, 4)))
									v111 = F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m, v107, v18)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F__ZN5tpool10task_groupC2Ejb(m, v111+int32(112), v110, int32(0))
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											v119 = int32(m.ExcTag)
											v120 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m, v111)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
											} else {
												{
													m.ExcTag = uint32(v119)
													m.ExcVals[0] = uint64(v120)
													m.ExcPending = 1
												}
											}
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618860, 0, 4))) = v111
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 240, 4))) = v18
											v144 = int32(0)
											m.G0 = v9 + int32(16)
											return v144
										}
									}
								}
							}
						}
					}
				} else {
					F__Z15sql_print_errorPKcz(m, int32(8571947), int32(0))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v137 = m.ExcPending
						if v137 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v144 = int32(-1)
						m.G0 = v9 + int32(16)
						return v144
					}
				}
			}
		}
	}
}
func F__Z11tdc_iterateP3THDPFcPvS1_ES1_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	if l0 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4)))
		if v12 != 0 {
			v31 = v12
			v32 = int32(3)
			v33 = int32(65536)
			v37 = int32(4096)
			F_init_alloc_root(m, int32(0), v10+int32(68), v37, v37, v33)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = int32(0)
				v48 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27752064), int32(0), 4)))))
				v53 = F_my_hash_init2(m, v41, v10+int32(4), v41, int32(18521900), v48, v41, v41, int32(16398), v41, v32)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = l1
					v61 = F_lf_hash_iterate(m, int32(27751948), v31, int32(16399), v10+int32(4))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						if l0 == int32(0) {
							F_lf_pinbox_put_pins(m, v31)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								F_my_hash_free(m, v10+int32(4))
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									F_free_root(m, v10+int32(68), int32(0))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										v76 = v61
										m.G0 = v10 + int32(112)
										return v76
									}
								}
							}
						} else {
							F_my_hash_free(m, v10+int32(4))
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								F_free_root(m, v10+int32(68), int32(0))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v76 = v61
									m.G0 = v10 + int32(112)
									return v76
								}
							}
						}
					}
				}
			}
		} else {
			v16 = F_lf_pinbox_get_pins(m, int32(27751968))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16376, 4))) = v16
				v27 = v16
				v28 = int32(3)
				v29 = int32(65536)
				if v27 != 0 {
					v31 = v27
					v32 = v28
					v33 = v29
					v37 = int32(4096)
					F_init_alloc_root(m, int32(0), v10+int32(68), v37, v37, v33)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = int32(0)
						v48 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27752064), int32(0), 4)))))
						v53 = F_my_hash_init2(m, v41, v10+int32(4), v41, int32(18521900), v48, v41, v41, int32(16398), v41, v32)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = l1
							v61 = F_lf_hash_iterate(m, int32(27751948), v31, int32(16399), v10+int32(4))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								if l0 == int32(0) {
									F_lf_pinbox_put_pins(m, v31)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										F_my_hash_free(m, v10+int32(4))
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return int32(0)
										} else {
											F_free_root(m, v10+int32(68), int32(0))
											mBase = m.M
											v75 = m.ExcPending
											if v75 != 0 {
												return int32(0)
											} else {
												v76 = v61
												m.G0 = v10 + int32(112)
												return v76
											}
										}
									}
								} else {
									F_my_hash_free(m, v10+int32(4))
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int32(0)
									} else {
										F_free_root(m, v10+int32(68), int32(0))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											v76 = v61
											m.G0 = v10 + int32(112)
											return v76
										}
									}
								}
							}
						}
					}
				} else {
					v76 = int32(1037)
					m.G0 = v10 + int32(112)
					return v76
				}
			}
		}
	} else {
		v25 = F_lf_pinbox_get_pins(m, int32(27751968))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = v25
			v28 = int32(1)
			v29 = int32(0)
			if v27 != 0 {
				v31 = v27
				v32 = v28
				v33 = v29
				v37 = int32(4096)
				F_init_alloc_root(m, int32(0), v10+int32(68), v37, v37, v33)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = int32(0)
					v48 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27752064), int32(0), 4)))))
					v53 = F_my_hash_init2(m, v41, v10+int32(4), v41, int32(18521900), v48, v41, v41, int32(16398), v41, v32)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = l1
						v61 = F_lf_hash_iterate(m, int32(27751948), v31, int32(16399), v10+int32(4))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if l0 == int32(0) {
								F_lf_pinbox_put_pins(m, v31)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									F_my_hash_free(m, v10+int32(4))
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int32(0)
									} else {
										F_free_root(m, v10+int32(68), int32(0))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											v76 = v61
											m.G0 = v10 + int32(112)
											return v76
										}
									}
								}
							} else {
								F_my_hash_free(m, v10+int32(4))
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									F_free_root(m, v10+int32(68), int32(0))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										v76 = v61
										m.G0 = v10 + int32(112)
										return v76
									}
								}
							}
						}
					}
				}
			} else {
				v76 = int32(1037)
				m.G0 = v10 + int32(112)
				return v76
			}
		}
	}
}
