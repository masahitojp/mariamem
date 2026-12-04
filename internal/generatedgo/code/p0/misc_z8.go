package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v3 = m.G0
	v5 = v3 - int32(48)
	m.G0 = v5
	if l0 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			if v9 != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
				m.T0[v12].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4))) = v15
					v18, v18__h, v22, v22__h = base.Simd_p_fx148(m, l0, v5)
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
					m.T0[v26].(func(*base.Module, int32))(m, l0)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return
					} else {
						F_free_root(m, v5+int32(8), int32(0))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							m.G0 = v5 + int32(48)
							return
						}
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4))) = v15
				v18, v18__h, v22, v22__h = base.Simd_p_fx148(m, l0, v5)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
				m.T0[v26].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					F_free_root(m, v5+int32(8), int32(0))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						m.G0 = v5 + int32(48)
						return
					}
				}
			}
		}
	} else {
		m.G0 = v5 + int32(48)
		return
	}
}
func F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	mBase := m.M
	_ = mBase
	var v14 int64
	_ = v14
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v50 int64
	_ = v50
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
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
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v382 int64
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v396 int64
	_ = v396
	var v415 int64
	_ = v415
	v14 = int64(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = l3
	goto L3
L2:
	;
	v23 = int32(18522012)
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v23, l1, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int64(0)
L5:
	;
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v30
	if v26 == v30 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	m.G0 = v20 + int32(16)
	return v415
L7:
	;
	v415 = v14
	goto L6
L8:
	;
	goto L9
L9:
	;
	v36 = l1 + v26
	v38 = l1
	v50 = v14
	goto L10
L10:
	;
	if l3 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v415 = v396
	goto L6
L12:
	;
	if base.Ui32(v391) < base.Ui32(v36) {
		v38 = v390 + v391
		v50 = v396
		goto L10
	} else {
		goto L74
	}
L13:
	;
	if base.Ui32(v328) <= base.Ui32(int32(64)) {
		goto L71
	} else {
		goto L72
	}
L14:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v369 != 0 {
		v390 = v359
		v391 = v360
		v396 = v50
		goto L12
	} else {
		goto L70
	}
L15:
	;
	v359 = v346
	v360 = v343
	v361 = v344
	goto L14
L16:
	;
	if v328 != 0 {
		goto L13
	} else {
		goto L69
	}
L17:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v273 == int32(0) {
		v343 = v264
		v344 = v265
		v346 = v267
		goto L15
	} else {
		goto L62
	}
L18:
	;
	if v38 == v36 {
		v145 = v38
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	if base.Ui32(v56) < base.Ui32(int32(2)) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(v36) <= base.Ui32(v38) {
		v103 = v38
		v106 = int32(1)
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v264 = v103
	v265 = v103 - v38
	v267 = v106
	goto L17
L22:
	;
	v69 = v38
	goto L23
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v20+int32(12), v69, v36)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	v103 = v93
	v106 = v87
	goto L21
L25:
	;
	if v83 <= int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v87 = int32(1)
	goto L28
L27:
	;
	v87 = v83
	goto L28
L28:
	;
	if int32(0) < v83 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v90 == int32(44) {
		v103 = v69
		v106 = v87
		goto L21
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v93 = v69 + v87
	if base.Ui32(v93) < base.Ui32(v36) {
		v69 = v93
		goto L23
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L24
L34:
	;
	v154 = v145 - v38
	v155 = int32(1)
	if l3 != 0 {
		v264 = v145
		v265 = v154
		v267 = v155
		goto L17
	} else {
		goto L40
	}
L35:
	;
	v122 = v38
	goto L36
L36:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v131 == int32(44) {
		v145 = v122
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v145 = v36
	goto L34
L38:
	;
	v135 = v122 + int32(1)
	if v135 != v36 {
		v122 = v135
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v157 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v359 = int32(1)
	v360 = v145
	v361 = v154
	goto L14
L42:
	;
	goto L43
L43:
	;
	if v154 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v168 = v157
	v175 = v156 + int32(4)
	v176 = int32(1)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 48, 4)))
	v200 = v157
	v212 = int32(1)
	goto L53
L47:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v183 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v359 = v187
	v360 = v145
	v361 = int32(0)
	goto L14
L49:
	;
	v326 = v145
	v327 = int32(0)
	v328 = v176
	v329 = v155
	goto L16
L50:
	;
	goto L51
L51:
	;
	v187 = int32(1)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	if v190 != 0 {
		v168 = v190
		v175 = v175 + int32(4)
		v176 = v176 + v187
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	v218 = v200
	v223 = v38
	goto L56
L54:
	;
	v359 = v249
	v360 = v145
	v361 = v154
	goto L14
L55:
	;
	v249 = int32(1)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v212<<(uint(int32(2))%32))), 0, 4)))
	if v255 != 0 {
		v200 = v255
		v212 = v212 + v249
		goto L53
	} else {
		goto L61
	}
L56:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v233)), 0, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v236)), 0, 1))))
	if v235 != v238 {
		goto L55
	} else {
		goto L58
	}
L57:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v154)), 0, 1))))
	if v245 != 0 {
		goto L55
	} else {
		goto L60
	}
L58:
	;
	v240 = int32(1)
	v243 = v223 + v240
	if v243 != v145 {
		v218 = v218 + v240
		v223 = v243
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v326 = v145
	v327 = v154
	v328 = v212
	v329 = int32(1)
	goto L16
L61:
	;
	goto L54
L62:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	if v277 == int32(0) {
		v343 = v264
		v344 = v265
		v346 = v267
		goto L15
	} else {
		goto L63
	}
L63:
	;
	v284 = int32(4)
	v289 = v277
	v292 = int32(1)
	goto L64
L64:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v284-int32(4))), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l3, v289, v303, v38, v265, int32(0))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L4
	} else {
		goto L66
	}
L65:
	;
	v343 = v264
	v344 = v265
	v346 = v267
	goto L15
L66:
	;
	if v307 == int32(0) {
		v326 = v264
		v327 = v265
		v328 = v292
		v329 = v267
		goto L16
	} else {
		goto L67
	}
L67:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+v284)), 0, 4)))
	if v317 != 0 {
		v284 = v284 + int32(4)
		v289 = v317
		v292 = v292 + int32(1)
		goto L64
	} else {
		goto L68
	}
L68:
	;
	goto L65
L69:
	;
	v343 = v326
	v344 = v327
	v346 = v329
	goto L15
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v361
	v372 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v372)
	v390 = v359
	v391 = v360
	v396 = v50
	goto L12
L71:
	;
	v382 = int64(1)<<(uint(base.I64_extend_i32_u(v328-int32(1)))%64) | v50
	goto L73
L72:
	;
	v382 = v50
	goto L73
L73:
	;
	v390 = v329
	v391 = v326
	v396 = v382
	goto L12
L74:
	;
	goto L11
}
func F__Z8rbt_freeP8ib_rbt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2 != v3 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
		F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v5, v3)
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
		F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v7, v3)
		mBase = m.M
		F___wrap_free(m, v2)
		mBase = m.M
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(0) {
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v14 == int32(0) {
		} else {
			v18 = F_malloc_usable_size(m, v10)
			mBase = m.M
			v21 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v18))
		}
	}
	F_dlfree(m, v10)
	mBase = m.M
	if l0 == int32(0) {
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v26 == int32(0) {
		} else {
			v30 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v33 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v30))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
