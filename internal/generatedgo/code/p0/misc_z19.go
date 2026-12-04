package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5428, 4)))
	v15 = v12 - (v10 + int32(28))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v15
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18521872, 0, 8)))
	v20 = base.I32_wrap_i64(v18) - l1
	if v20 <= v15 {
		v22 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))) = uint8(v22)
		v25 = F__Znwm(m, int32(512))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1744, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = l1
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v15
			v38 = F_my_snprintf(m, v25, int32(512), v31, v10)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				F_my_message(m, int32(1436), v25, int32(4096))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v25 == int32(0) {
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v47 == int32(0) {
						} else {
							v51 = F_malloc_usable_size(m, v25)
							mBase = m.M
							v54 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v51))
						}
					}
					F_dlfree(m, v25)
					mBase = m.M
					m.G0 = v10 + int32(32)
					return base.B2i32(v20 <= v15)
				}
			}
		}
	} else {
		m.G0 = v10 + int32(32)
		return base.B2i32(v20 <= v15)
	}
}
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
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
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v214 int32
	_ = v214
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v239 int64
	_ = v239
	var v240 int64
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549460, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v14, int64(32))
	v19 = l0 + int32(208)
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v11
	return v462
L2:
	;
	v21 = v19
	goto L5
L4:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L144
	} else {
		goto L145
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	if v94 != 0 {
		goto L32
	} else {
		goto L33
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v21 = v29 + int32(8)
	goto L5
L11:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 340, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32) int32)(m, v85, int32(46))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L31
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 660, 4)))
	if v33 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v73 != int32(2) {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 316, 4)))
	if v36 != int32(4) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	switch v42 - int32(4) {
	case 0, 36, 37, 67, 68:
		v61 = int32(1)
		goto L17
	case 1, 2:
		goto L20
	case 3:
		goto L21
	default:
		goto L18
	case 26:
		goto L19
	}
L16:
	;
	if v63 == int32(0) {
		goto L13
	} else {
		goto L22
	}
L17:
	;
	v63 = v61
	goto L16
L18:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 110, 1))))
	v61 = int32(base.Ui32(v56&int32(64)) >> (uint(int32(6)) % 32))
	goto L17
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4080, 4)))
	v63 = base.B2i32(v53 == int32(1))
	goto L16
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4080, 4)))
	v63 = base.B2i32(v50 == int32(2))
	goto L16
L21:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4692, 1))))
	v63 = base.B2i32(v45&int32(2) == int32(0))
	goto L16
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	if v67 == int32(0) {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 660, 4)))
	F__ZN14partition_info16vers_check_limitEP3THD(m, v70, l0)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	goto L13
L25:
	;
	F__ZN5TABLE17vcol_cleanup_exprEP3THD(m, v29)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L4
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 376, 8)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v81 != v82 {
		goto L10
	} else {
		goto L30
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v78 < int32(2) {
		goto L11
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	goto L11
L31:
	;
	goto L10
L32:
	;
	v96 = v94
	goto L35
L33:
	;
	goto L34
L34:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	if v118 != 0 {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	if v96 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = int32(0)
	goto L34
L37:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, l0, v96)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L4
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v96 = v104
	goto L35
L41:
	;
	v120 = v118
	goto L44
L42:
	;
	goto L43
L43:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v142 == int64(0) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	if v120 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = int32(0)
	goto L43
L46:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, l0, v120)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L4
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	v120 = v128
	goto L44
L50:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v228 != 0 {
		goto L74
	} else {
		goto L75
	}
L51:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v145 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v148 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v154 = v148
	goto L54
L54:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 856, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 848, 4)))
	if v160 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v214 == int32(0) {
		goto L50
	} else {
		goto L73
	}
L56:
	;
	v164 = v160
	goto L59
L57:
	;
	goto L58
L58:
	;
	if v161 != 0 {
		v154 = v161
		goto L54
	} else {
		goto L72
	}
L59:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 376, 8)))
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v172 != v173 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	goto L58
L61:
	;
	if v171 != 0 {
		v164 = v171
		goto L59
	} else {
		goto L71
	}
L62:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 523, 1))))
	if v175 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7190, 1))))
	if v176 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 376, 8))) = int64(0)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v194 = F__ZN7handler8ha_resetEv(m, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L69
	}
L65:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 636, 4)))
	if v178 != int32(1) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 369, 1))))
	if v182 != int32(1) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 552, 4)))
	if v185 == int32(0) {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 636, 4))) = int32(2)
	goto L64
L69:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 340, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32) int32)(m, v196, int32(46))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L4
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 552, 4))) = int32(13)
	goto L61
L71:
	;
	goto L60
L72:
	;
	goto L55
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = int32(0)
	goto L50
L74:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v229 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v420 != 0 {
		goto L136
	} else {
		goto L137
	}
L77:
	;
	v231 = v229
	goto L80
L78:
	;
	goto L79
L79:
	;
	v260 = int32(0)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4)))
	if v262 == v260 {
		v462 = v260
		goto L1
	} else {
		goto L88
	}
L80:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 376, 8)))
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v239 == v240 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L79
L82:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	if v250 != 0 {
		v231 = v250
		goto L80
	} else {
		goto L87
	}
L83:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 376, 8))) = int64(0)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v245 = F__ZN7handler8ha_resetEv(m, v244)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L4
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v248 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 370, 1))) = uint8(v248)
	goto L82
L86:
	;
	goto L82
L87:
	;
	goto L81
L88:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v265 - int32(1) {
	case 0:
		goto L90
	default:
		goto L89
	case 2:
		goto L91
	}
L89:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v286 != int32(1) {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v270 == int32(0) {
		v462 = v260
		goto L1
	} else {
		goto L92
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(1)
	goto L90
L92:
	;
	v275 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, l0, int32(1), int32(0))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L4
	} else {
		goto L93
	}
L93:
	;
	if v275 != 0 {
		v462 = v260
		goto L1
	} else {
		goto L94
	}
L94:
	;
	v277 = int32(1)
	v279 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, l0, v277, v277)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L4
	} else {
		goto L95
	}
L95:
	;
	v462 = v260
	goto L1
L96:
	;
	goto L76
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
	goto L96
L98:
	;
	v290 = l0 + int32(296)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 92, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 92, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 4))) = v291
	v296 = l0 + int32(388)
	v298 = l0 + int32(384)
	if v291 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 16, 4))) = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v301 = v300
	goto L101
L100:
	;
	v301 = v292
	goto L101
L101:
	;
	if v301 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(9940))), 4, 4)))
	if v333 != 0 {
		goto L114
	} else {
		goto L115
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4))) = v296
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	if v305 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v309 = v305
	goto L105
L105:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 16, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 12, 4)))
	if v315 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L102
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 16, 4))) = v314
	goto L109
L108:
	;
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = v315
	v319 = v309 + int32(12)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v320
	if v320 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 16, 4))) = v319
	goto L112
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 16, 4))) = v298
	if v315 != 0 {
		v309 = v315
		goto L105
	} else {
		goto L113
	}
L113:
	;
	goto L106
L114:
	;
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l0+int32(296), v333)
	mBase = m.M
	goto L116
L115:
	;
	goto L116
L116:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if v337 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if v339 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L119
L119:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7280, 4)))
	if v375 == int32(0) {
		goto L97
	} else {
		goto L129
	}
L120:
	;
	v347 = int32(0)
	goto L123
L121:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	v350 = F_my_hash_element(m, l0+int32(7204), v347)
	mBase = m.M
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	if v351 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L122
L125:
	;
	v360 = v347 + int32(1)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if base.Ui32(v360) < base.Ui32(v361) {
		v347 = v360
		goto L123
	} else {
		goto L128
	}
L126:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 664, 4)))
	if v354 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l0+int32(296), v354)
	mBase = m.M
	goto L125
L128:
	;
	goto L124
L129:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7280, 4)))
	if v379 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v387 = int32(0)
	goto L133
L131:
	;
	goto L132
L132:
	;
	goto L97
L133:
	;
	v390 = F_my_hash_element(m, l0+int32(7268), v387)
	mBase = m.M
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l0+int32(296), v391)
	mBase = m.M
	v394 = v387 + int32(1)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7280, 4)))
	if base.Ui32(v394) < base.Ui32(v395) {
		v387 = v394
		goto L133
	} else {
		goto L135
	}
L134:
	;
	goto L132
L135:
	;
	goto L134
L136:
	;
	v421 = F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m, l0, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L4
	} else {
		goto L139
	}
L137:
	;
	v429 = int32(0)
	goto L138
L138:
	;
	goto L140
L139:
	;
	v423 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v423
	v429 = base.B2i32(v421 != v423)
	goto L138
L140:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v439 == int32(0) {
		v462 = v429
		goto L1
	} else {
		goto L142
	}
L142:
	;
	F__Z18close_thread_tableP3THDPP5TABLE(m, l0, v19)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L4
	} else {
		goto L143
	}
L143:
	;
	goto L140
L144:
	;
	return int32(0)
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v100 int32
	_ = v100
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = F__ZL25dict_sys_tables_rec_checkPKh(m, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
			v100 = v11
			m.G0 = v9 + int32(48)
			return v100
		} else {
			v29 = F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_(m, l2, l1, l0, v9+int32(40), v9+int32(36), v9+int32(32), v9+int32(28), v9+int32(24), v9+int32(16))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v31 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v31
					if v29 == int32(1) {
						v37 = int32(8737112)
					} else {
						v37 = v31
					}
					v100 = v37
					m.G0 = v9 + int32(48)
					return v100
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
					v44 = int32(base.Ui32(v38)>>(uint(int32(16))%32)) & int32(32767)
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-int32(3))), 0, 1))))
					if v47&int32(1) != 0 {
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-int32(7))), 0, 1))))
						v66 = v52 & int32(127)
					} else {
						v55 = int32(8)
						v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-v55)), 0, 2))))
						v66 = (v57<<(uint(v55)%32) | int32(base.Ui32(v57)>>(uint(v55)%32))) & int32(16383)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l2
					v69 = int32(0)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
					v76 = F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m, v9+int32(8), v69, v38&int32(65535)+v44, v44, v74, v75)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v76
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 4))) = v79
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8))) = v82
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4))) = v85&int32(-8388609) | v75<<(uint(int32(18))%32)&int32(8388608)
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 160, 8))) = v95
						v100 = v69
						m.G0 = v9 + int32(48)
						return v100
					}
				}
			}
		}
	}
}
func F__Z19fix_rownum_pointersP3THDP13st_select_lexPy(m *base.Module, l0 int32, l1 int32) {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v5
	v8 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		v6 = v23
		v8 = v22
		goto L4
	} else {
		goto L12
	}
L7:
	;
	return
L8:
	;
	if v11 != int32(1) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 872, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v17 != int32(56) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = l1
	goto L6
L12:
	;
	goto L5
}
func F__Z19get_tmp_table_costsP3THDdjbb(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 float64
	_ = v27
	var v29 float64
	_ = v29
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v40 float64
	_ = v40
	var v43 float64
	_ = v43
	var v44 float64
	_ = v44
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v47 float64
	_ = v47
	v5 = float64(0)
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1816, 8)))
	v11 = int32(4)
	v13 = l3 + int32(8)
	if base.Ui32(v13) <= base.Ui32(v11) {
		v16 = v11
	} else {
		v16 = v13
	}
	if base.F64_lt(base.F64_div(base.F64_convert_i64_u(v9), base.F64_convert_i32_u(v16&int32(-4)+int32(4))), l2) != 0 {
		v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475512, 0, 8)))
		v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475456, 0, 8)))
		v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475504, 0, 8)))
		v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475488, 0, 8)))
		v43 = float64(4096)
		v44 = float64(1)
		v45 = v29
		v46 = v31
		v47 = base.F64_add(v27, base.F64_add(base.F64_mul(v29, v31), v34))
	} else {
		v40 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475408, 0, 8)))
		v43 = float64(1)
		v44 = float64(0.025)
		v45 = v5
		v46 = v5
		v47 = base.F64_add(v40, float64(0.00016097))
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v47
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v47
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v43
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v44
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v46
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v45
	return
}
func F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int64
	_ = v167
	var v191 int64
	_ = v191
	var v193 int32
	_ = v193
	var v198 int64
	_ = v198
	var v200 float64
	_ = v200
	var v202 float64
	_ = v202
	var v203 int32
	_ = v203
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v225 int32
	_ = v225
	var v229 int64
	_ = v229
	var v235 int64
	_ = v235
	var v236 float64
	_ = v236
	var v238 float64
	_ = v238
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v259 float64
	_ = v259
	var v260 float64
	_ = v260
	var v266 int64
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int64
	_ = v347
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v351 int64
	_ = v351
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v366 float64
	_ = v366
	var v368 float64
	_ = v368
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v381 int64
	_ = v381
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int64
	_ = v391
	var v394 int64
	_ = v394
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v404 int64
	_ = v404
	var v405 float64
	_ = v405
	var v407 float64
	_ = v407
	var v409 int64
	_ = v409
	var v412 int32
	_ = v412
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v447 int32
	_ = v447
	var v450 int64
	_ = v450
	var v455 int64
	_ = v455
	var v465 int32
	_ = v465
	var v469 int64
	_ = v469
	var v470 int32
	_ = v470
	var v474 int64
	_ = v474
	var v480 int64
	_ = v480
	var v483 int32
	_ = v483
	var v507 int32
	_ = v507
	var v508 int64
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	v7 = int32(0)
	v12 = int64(0)
	v24 = m.G0
	v26 = v24 - int32(96)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v31 = v28 + l2*int32(296)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v32 == v7 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v26 + int32(96)
	return
L2:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4))) = v31 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v31 + int32(240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v31 + int32(208)
	v54 = v31 + int32(176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10300, 4)))
	if v57 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 496, 1))))
	if v36&int32(2) != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4))) = int32(0)
	goto L1
L6:
	;
	goto L5
L7:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v83 != l2 {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16764744)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v71
	if v71 == v67 {
		v82 = v7
		goto L7
	} else {
		goto L13
	}
L9:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4)))
	if v58 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16764744)
	v82 = v7
	goto L7
L12:
	;
	goto L11
L13:
	;
	v77 = F__ZN11Json_writer10add_memberEPKc(m, v71, int32(8658865))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return
L15:
	;
	F__ZN11Json_writer11start_arrayEv(m, v71)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v82 = v71
	goto L7
L17:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(160))), 0, 8)))
	v88 = v87
	goto L19
L18:
	;
	v88 = v12
	goto L19
L19:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 668, 4)))
	if v90 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 8)))
	v93 = v91 | v88
	goto L22
L21:
	;
	v93 = v88
	goto L22
L22:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 440, 8)))
	goto L24
L23:
	;
	goto L1
L24:
	;
	if l2 == v83 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v507 = int32(m.ExcTag)
	v508 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v513 = F__ZN17Json_writer_arrayD2Ev(m, v26+int32(48))
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L14
	} else {
		goto L111
	}
L27:
	;
	v193 = v26 - int32(-64)
	v198 = l1 & (v94 ^ int64(-1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 8))) = v191
	v200 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 8))) = v200
	v202 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v203 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4))) = v203
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8))) = v202
	v221 = v54
	v223 = v193
	v224 = v93
	v225 = v203
	v229 = v191
	v235 = v12
	goto L41
L28:
	;
	v105 = v54
	v108 = v26 - int32(-64)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v142 = v54
	v145 = v26 - int32(-64)
	goto L35
L31:
	;
	if v105 == int32(0) {
		v191 = int64(0)
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	m.T0[v125].(func(*base.Module, int32))(m, v105)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v105 = v128
	v108 = v108 + int32(4)
	goto L31
L35:
	;
	if v142 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(152))), 0, 8)))
	v191 = v167
	goto L27
L37:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	m.T0[v159].(func(*base.Module, int32, int32))(m, v142, v31-int32(296))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L26
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v142 = v162
	v145 = v145 + int32(4)
	goto L35
L41:
	;
	if v221 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4)))
	v221 = v483
	v223 = v465 + int32(4)
	v224 = v469
	v225 = v470
	v229 = v474
	v235 = v480
	goto L41
L44:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 12, 4)))
	m.T0[v386].(func(*base.Module, int32))(m, v384)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L26
	} else {
		goto L92
	}
L45:
	;
	v381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v382 = v224
	v383 = v381
	goto L44
L46:
	;
	v236 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8))) = v236
	v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8))) = v238
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32, int32, int32, int64, int32, int32, int32, int32, int32, int32) int32)(m, v240, l0, l2, v198, v41, v26+int32(32), v26+int32(24), v26+int32(8), v26+int32(44), l5)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L26
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 10300, 4)))
	if v297 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L49:
	;
	if v251 == int32(0) {
		v465 = v223
		v469 = v224
		v470 = v225
		v474 = v229
		v480 = v235
		goto L43
	} else {
		goto L50
	}
L50:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	if v255&v224 == int64(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	m.T0[v293].(func(*base.Module, int32))(m, v291)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L26
	} else {
		goto L65
	}
L52:
	;
	v259 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v260 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8)))
	if base.F64_gt(v259, base.F64_add(v260, float64(1e-07))) == int32(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L26
	} else {
		goto L57
	}
L55:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 8)))
	if v266&v255 != int64(0) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4)))
	if v273 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	if v275 != 0 {
		goto L51
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if v275 == int32(0) {
		goto L45
	} else {
		goto L62
	}
L61:
	;
	goto L45
L62:
	;
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	if v278 == v224^v229 {
		v382 = v229
		v383 = v235
		goto L44
	} else {
		goto L63
	}
L63:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	m.T0[v283].(func(*base.Module, int32))(m, v281)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L26
	} else {
		goto L64
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4))) = int32(0)
	v465 = v193 | int32(8)
	v469 = v229
	v470 = v225
	v474 = v229
	v480 = v235
	goto L43
L65:
	;
	v465 = v223
	v469 = v224
	v470 = v225
	v474 = v229
	v480 = v235
	goto L43
L66:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 668, 4)))
	if v344 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L67:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 36, 4)))
	if v300 != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4)))
	if v301 == int32(0) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v304 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 1))) = uint8(v304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(16259480)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v308
	if v308 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	F__ZN11Json_writer12start_objectEv(m, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L26
	} else {
		goto L73
	}
L71:
	;
	v314 = v301
	goto L72
L72:
	;
	goto L74
L73:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4)))
	v314 = v313
	goto L72
L74:
	;
	v320 = v314 - int32(1)
	if base.Ui32(v320) <= base.Ui32(int32(4)) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v340 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(8))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L26
	} else {
		goto L82
	}
L76:
	;
	v329 = int32(m.ExcTag)
	v330 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v335 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(8))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L26
	} else {
		goto L81
	}
L77:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320<<(uint(int32(2))%32))), 16946120, 4)))
	v326 = v325
	goto L79
L78:
	;
	v326 = int32(8666641)
	goto L79
L79:
	;
	v327 = F__ZN18Json_writer_object3addEPKcS1_(m, v26+int32(8), int32(8415081), v326)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	goto L75
L81:
	;
	{
		m.ExcTag = uint32(v329)
		m.ExcVals[0] = uint64(v330)
		m.ExcPending = 1
	}
	goto L26
L82:
	;
	goto L66
L83:
	;
	v366 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 8))) = v366
	v368 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 136, 8))) = v224
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 8))) = v368
	if v82 == int32(0) {
		goto L23
	} else {
		goto L86
	}
L84:
	;
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8)))
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 72, 8)))
	v349 = v347 | v348
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = v349
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 72, 8)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 440, 8)))
	if v351&(v198&(v353^int64(-1))) != int64(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = v349 & (v351 ^ int64(-1))
	goto L83
L86:
	;
	goto L87
L87:
	;
	F__ZN11Json_writer9end_arrayEv(m, v82)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L26
	} else {
		goto L91
	}
L90:
	;
	goto L23
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 272, 4))) = v389
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	if v389 == int32(4) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v405 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v405
	v407 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v407
	v409 = v224 & v404
	if l2 < int32(0) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v394 | v391
	v404 = v391 ^ int64(-1)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v400 = v391 ^ int64(-1)
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v400 & v401
	v404 = v400
	goto L93
L97:
	;
	v465 = v223
	v469 = v409
	v470 = v223
	v474 = v382
	v480 = v383
	goto L43
L98:
	;
	goto L99
L99:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v422 = v412 + l2*int32(296)
	v424 = l2 + int32(1)
	goto L101
L100:
	;
	v450 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v439&(v450^int64(-1)) == v391 {
		goto L108
	} else {
		goto L109
	}
L101:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 668, 4)))
	if v438 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v465 = v223
	v469 = v409
	v470 = v223
	v474 = v382
	v480 = v383
	goto L43
L103:
	;
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 72, 8)))
	if v439&v391 != int64(0) {
		goto L100
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v447 = v424 - int32(1)
	if int32(0) < v447 {
		v422 = v422 - int32(296)
		v424 = v447
		goto L101
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	goto L102
L108:
	;
	v465 = v223
	v469 = v409
	v470 = v223
	v474 = v382
	v480 = v383
	goto L43
L109:
	;
	goto L110
L110:
	;
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 8))) = v455 | v391
	v465 = v223
	v469 = v409
	v470 = v223
	v474 = v382
	v480 = v383
	goto L43
L111:
	;
	{
		m.ExcTag = uint32(v507)
		m.ExcVals[0] = uint64(v508)
		m.ExcPending = 1
	}
	goto L14
}
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v7 = v5 + int32(56)
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l3, l0, v7, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		if l1 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v11
		} else {
		}
		return
	}
}
func F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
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
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int64
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int64
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int64
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v624 int32
	_ = v624
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v661 int32
	_ = v661
	var v683 int32
	_ = v683
	var v691 int32
	_ = v691
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v780 int32
	_ = v780
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v837 int32
	_ = v837
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int64
	_ = v857
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v872 int32
	_ = v872
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v995 int64
	_ = v995
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1033 int32
	_ = v1033
	v5 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(176)
	m.G0 = v23
	v25 = int32(40)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1504, 4))) = v5
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131248, 8)))
	if v35 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 232, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 131248, 8))) = v38
	goto L3
L2:
	;
	goto L3
L3:
	;
	v41 = v33 + int32(160)
	v42 = m.G1
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 4)))
	goto L5
L4:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	if v72 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v47 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4)))))
	if v45 == v47 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	v51 = v49 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v51
	v71 = v51
	goto L4
L7:
	;
	goto L8
L8:
	;
	v53 = int32(0)
	v56 = base.AtomicRmwCmpxchg32(m, v41, v53, v53, int32(3))
	if v56 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v41)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v63 = base.AtomicRmwOr32(m, v33, int32(284), int32(-2147483648))
	if v63 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L11
L14:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v41, v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v66 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v66
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4))), uint32(v45))
	v71 = v66
	goto L4
L17:
	;
	goto L16
L18:
	;
	v1019 = v999 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v1019
	if v1019 != 0 {
		goto L241
	} else {
		goto L242
	}
L19:
	;
	v999 = v71
	v1004 = int32(11)
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v30
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v78
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v33
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v85 = int32(1023)
	v86 = v84 & v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 92, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 28, 4)))
	v95 = int32(base.Ui32(v89)>>(uint(int32(10))%32))&v85 + int32(2)
	if base.Ui32(v95) < base.Ui32(v86) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v97 = v86
	goto L24
L23:
	;
	v97 = v95
	goto L24
L24:
	;
	v99 = v97 + int32(3)
	v100 = int32(-1)
	v104 = int32(base.Ui32(v89)>>(uint(int32(20))%32)) & int32(1023)
	if v104 == int32(0) {
		v166 = v100
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v171 = int32(40)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v171)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+v171)), 0, 4)))
	v179 = F___wrap_malloc(m, v99<<(uint(int32(1))%32))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L12
	} else {
		goto L33
	}
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 52, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 40, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 4)))
	v120 = v118
	v121 = v78
	goto L27
L27:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(8))), 0, 2))))
	if v141&int32(4095) != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v166 = v100
	goto L25
L29:
	;
	v149 = v121 + int32(1)
	if v104 != v149 {
		v120 = v120 + int32(12)
		v121 = v149
		goto L27
	} else {
		goto L32
	}
L30:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v144 != v107+int32(base.Ui32(v108)>>(uint(int32(10))%32))&int32(1023)*int32(20)-int32(40) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v166 = v121
	goto L25
L32:
	;
	goto L28
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 2))) = uint16(v99)
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 2))))
	v184 = v182 & int32(1023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 2, 2))) = uint16(v184)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v188 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v190 = v188
	goto L36
L35:
	;
	v190 = int32(64)
	goto L36
L36:
	;
	v192 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v190, int32(0))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L12
	} else {
		goto L37
	}
L37:
	;
	if v192 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4))) = v192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v192
	goto L40
L39:
	;
	goto L40
L40:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v204 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v206 = v204
	goto L43
L42:
	;
	v206 = int32(64)
	goto L43
L43:
	;
	v208 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v206, int32(0))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L12
	} else {
		goto L44
	}
L44:
	;
	if v208 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4))) = v208
	goto L47
L46:
	;
	goto L47
L47:
	;
	v218 = F__Z18trx_is_interruptedPK5trx_t(m, v176)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L12
	} else {
		goto L49
	}
L48:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4)))
	if v886 != 0 {
		goto L219
	} else {
		goto L220
	}
L49:
	;
	if v218 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v872 = int32(12)
	goto L48
L51:
	;
	goto L52
L52:
	;
	v238 = v5
	v239 = v5
	goto L58
L53:
	;
	v837 = v23 + int32(28)
	base.MemoryFill(m, v837, int32(0), int32(140))
	v843 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v837)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L12
	} else {
		goto L211
	}
L54:
	;
	v795 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4)))))
	if v45 == v795 {
		goto L200
	} else {
		goto L201
	}
L55:
	;
	v772 = int32(37)
	if v255 == v256 {
		v872 = v772
		goto L48
	} else {
		goto L199
	}
L56:
	;
	F__ZN2ib5errorD2Ev(m, v290)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L12
	} else {
		goto L198
	}
L57:
	;
	F__ZN2ib5errorD2Ev(m, v431)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L12
	} else {
		goto L197
	}
L58:
	;
	v241 = int32(52)
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 37, 1))))
	if v242&int32(8) != 0 {
		v872 = v241
		goto L48
	} else {
		goto L60
	}
L59:
	;
	v872 = int32(12)
	goto L48
L60:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 25, 1))))
	if v245&int32(4) != 0 {
		v872 = v241
		goto L48
	} else {
		goto L61
	}
L61:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v248 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 49, 1))))
	if v249&int32(8) != 0 {
		v872 = v241
		goto L48
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v253
	if v253 != 0 {
		v872 = v253
		goto L48
	} else {
		goto L66
	}
L65:
	;
	goto L64
L66:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 131200, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 65624, 4)))
	if base.Ui32(v256) < base.Ui32(v255) {
		goto L53
	} else {
		goto L67
	}
L67:
	;
	v258 = base.B2i32(v255 != v256)
	if v258 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v731 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4)))))
	if v45 == v731 {
		goto L184
	} else {
		goto L185
	}
L69:
	;
	v704 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 131204, 4))) = v704
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 65628, 4))) = v704
	v872 = v704
	goto L48
L70:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 48, 4)))
	if v494 != 0 {
		v654 = v494
		goto L134
	} else {
		goto L135
	}
L71:
	;
	if v255 != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	goto L73
L73:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	v364 = v362 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v364
	v367 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	if v364 != 0 {
		goto L101
	} else {
		goto L102
	}
L74:
	;
	v284 = v23 + int32(28)
	base.MemoryFill(m, v284, int32(0), int32(140))
	v290 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v284)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L12
	} else {
		goto L83
	}
L75:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	if int32(0) < v261 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v277 = v252
	goto L77
L77:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 65628, 4)))
	if v278 == int32(0) {
		v691 = v277
		goto L69
	} else {
		goto L82
	}
L78:
	;
	v265 = F___wrap_ftruncate(m, v261, int64(0))
	mBase = m.M
	if v265 == int32(-1) {
		goto L74
	} else {
		goto L81
	}
L79:
	;
	v269 = v252
	goto L80
L80:
	;
	v270 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 65624, 4))) = v270
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 131200, 4))) = v270
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v277 = v275
	goto L77
L81:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v269 = v268
	goto L80
L82:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 72, 4)))
	v488 = v281
	v491 = v277
	v493 = v281 + v278
	goto L70
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8912782)
	goto L84
L84:
	;
	v296 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v290, v23+int32(172))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v355 = int32(m.ExcTag)
	v356 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v290)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L12
	} else {
		goto L100
	}
L87:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v298 + int32(1)
	v304 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v296, v23+int32(24))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8919593)
	v310 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v304, v23+int32(172))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v312 = m.G1
	v313 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v310, v312)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L86
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8809481)
	v319 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v313, v23+int32(172))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v325 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = v347
	v351 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v319, v23+int32(172))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L86
	} else {
		goto L99
	}
L93:
	;
	v329 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v329
	v332 = v329
	goto L95
L94:
	;
	v332 = v325
	goto L95
L95:
	;
	v334 = v321 >> (uint(int32(31)) % 32)
	v336 = v321 ^ v334 - v334
	if base.Ui32(v336) <= base.Ui32(int32(79)) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v340 = v336
	goto L98
L97:
	;
	v340 = int32(0)
	goto L98
L98:
	;
	v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340<<(uint(int32(1))%32))), 8390192, 2))))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 20, 4)))
	v347 = F___lctrans_impl(m, v343+int32(8388608), v346)
	mBase = m.M
	goto L92
L99:
	;
	goto L56
L100:
	;
	{
		m.ExcTag = uint32(v355)
		m.ExcVals[0] = uint64(v356)
		m.ExcPending = 1
	}
	goto L12
L101:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L12
	} else {
		goto L105
	}
L102:
	;
	v368 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4))), uint32(v368))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(284), 4))), uint32(v368))
	v374 = int32(3)
	v376 = base.AtomicRmwSub32(m, v33, int32(160), v374)
	if v376 == v374 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v41)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L12
	} else {
		goto L104
	}
L104:
	;
	goto L101
L105:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 65648, 4)))
	if v386 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v389 = int32(13)
	if v384 == int32(0) {
		v780 = v389
		goto L54
	} else {
		goto L109
	}
L107:
	;
	v413 = v385
	v414 = v386
	v416 = v384
	goto L108
L108:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v420 = v367 * base.I64_extend_i32_u(v255)
	v422 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16876920), v418, v414, v420, v416, int32(0))
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L12
	} else {
		goto L114
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v384
	v396 = F_my_large_malloc(m, v23+int32(28), int32(0))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L12
	} else {
		goto L110
	}
L110:
	;
	if v396 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 65648, 4))) = int32(0)
	v780 = v389
	goto L54
L112:
	;
	goto L113
L113:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 65656, 4))) = v402
	v406 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v402)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 65648, 4))) = v396
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 65652, 4))) = v409
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 65648, 4)))
	v413 = v411
	v414 = v412
	v416 = v409
	goto L108
L114:
	;
	if v422 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v425 = v23 + int32(28)
	base.MemoryFill(m, v425, int32(0), int32(140))
	v431 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v425)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L12
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v452 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8924072)
	goto L119
L119:
	;
	v437 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v431, v23+int32(172))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v444 = int32(m.ExcTag)
	v445 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v431)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L12
	} else {
		goto L124
	}
L122:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v442 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v437, v439+int32(12))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	goto L57
L124:
	;
	{
		m.ExcTag = uint32(v444)
		m.ExcVals[0] = uint64(v445)
		m.ExcPending = 1
	}
	goto L12
L125:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v479 = int32(27621236)
	v480 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4))))
	F_posix_fadvise(m, v478, v420, v480, int32(4))
	mBase = m.M
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 65648, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v488 = v484
	v491 = v483
	v493 = v484 + v486
	goto L70
L126:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 131220, 4)))
	v460 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v414, v456, v458, v420, int32(0))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L12
	} else {
		goto L127
	}
L127:
	;
	if v460 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v780 = int32(63)
	goto L54
L129:
	;
	goto L130
L130:
	;
	v467 = int32(0)
	v468 = base.AtomicRmwAdd32(m, int32(27703360), v467, int32(1))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	if v470 == v467 {
		goto L125
	} else {
		goto L131
	}
L131:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 131220, 4)))
	base.MemoryCopy(m, v414, v474, v470)
	goto L125
L132:
	;
	if v255 != v256 {
		v712 = v493
		v728 = int32(0)
		goto L68
	} else {
		goto L182
	}
L133:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8663687), int32(8704633), int32(2658))
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L12
	} else {
		goto L181
	}
L134:
	;
	if v255 == v256 {
		v872 = v654
		goto L48
	} else {
		goto L180
	}
L135:
	;
	if v239 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v497 = v491 - v238 + int32(131200)
	if v497 != 0 {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v520 = v488
	goto L138
L138:
	;
	v523 = F__Z18trx_is_interruptedPK5trx_t(m, v176)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L12
	} else {
		goto L146
	}
L139:
	;
	base.MemoryCopy(m, v238, v488, v497)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v508 = F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt(m, l0, v166, v23+int32(4), v23+int32(168), v208, v192, v503+int32(65664), v503+int32(131200), v179)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L12
	} else {
		goto L142
	}
L142:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v510 != 0 {
		v654 = v510
		goto L134
	} else {
		goto L143
	}
L143:
	;
	if v508 == int32(0) {
		goto L55
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(v508) <= base.Ui32(v238) {
		goto L133
	} else {
		goto L145
	}
L145:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 131204, 4))) = v508 - v238
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 131204, 4)))
	v520 = v488 + v518
	goto L138
L146:
	;
	if v523 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v527 = base.B2i32(v255 == v256)
	if v255 == v256 {
		goto L151
	} else {
		goto L152
	}
L148:
	;
	goto L149
L149:
	;
	v652 = int32(12)
	if v255 != v256 {
		v780 = v652
		goto L54
	} else {
		goto L179
	}
L150:
	;
	if v255 == v256 {
		goto L53
	} else {
		goto L175
	}
L151:
	;
	v529 = v520
	goto L155
L152:
	;
	goto L153
L153:
	;
	v579 = v520
	goto L165
L154:
	;
	v572 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 131204, 4))) = v572
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 65628, 4))) = v572
	v872 = v572
	goto L48
L155:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	if v529 == v493 {
		goto L154
	} else {
		goto L157
	}
L156:
	;
	v872 = int32(12)
	goto L48
L157:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v550
	if v550 != 0 {
		v872 = v550
		goto L48
	} else {
		goto L158
	}
L158:
	;
	v556 = F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt(m, l0, v166, v23+int32(4), v23+int32(168), v208, v192, v529, v493, v179)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L12
	} else {
		goto L159
	}
L159:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v558 != 0 {
		v872 = v558
		goto L48
	} else {
		goto L160
	}
L160:
	;
	if v493 == v556 {
		goto L132
	} else {
		goto L161
	}
L161:
	;
	if v556 == int32(0) {
		v624 = v529
		goto L150
	} else {
		goto L162
	}
L162:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 131204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 131204, 4))) = v563 + (v556 - v529)
	v567 = F__Z18trx_is_interruptedPK5trx_t(m, v176)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L12
	} else {
		goto L163
	}
L163:
	;
	if v567 == int32(0) {
		v529 = v556
		goto L155
	} else {
		goto L164
	}
L164:
	;
	goto L156
L165:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L12
	} else {
		goto L167
	}
L166:
	;
	v780 = int32(12)
	goto L54
L167:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4))) = v601
	if v601 != 0 {
		v780 = v601
		goto L54
	} else {
		goto L168
	}
L168:
	;
	v607 = F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt(m, l0, v166, v23+int32(4), v23+int32(168), v208, v192, v579, v493, v179)
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L12
	} else {
		goto L169
	}
L169:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
	if v609 != 0 {
		v780 = v609
		goto L54
	} else {
		goto L170
	}
L170:
	;
	if v493 == v607 {
		goto L132
	} else {
		goto L171
	}
L171:
	;
	if v607 == int32(0) {
		v624 = v579
		goto L150
	} else {
		goto L172
	}
L172:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 131204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 131204, 4))) = v614 + (v607 - v579)
	v618 = F__Z18trx_is_interruptedPK5trx_t(m, v176)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L12
	} else {
		goto L173
	}
L173:
	;
	if v618 == int32(0) {
		v579 = v607
		goto L165
	} else {
		goto L174
	}
L174:
	;
	goto L166
L175:
	;
	v643 = v493 - v624
	if v643 != 0 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	base.MemoryCopy(m, v644+int32(65664), v624, v643)
	goto L178
L177:
	;
	goto L178
L178:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v650 = v648 + int32(65664)
	v712 = v650 + v643
	v728 = v650
	goto L68
L179:
	;
	v872 = v652
	goto L48
L180:
	;
	v780 = v654
	goto L54
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L182:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v691 = v683
	goto L69
L183:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 131204, 4))) = int32(0)
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 131200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 131200, 4))) = v757 + int32(1)
	v761 = F__Z18trx_is_interruptedPK5trx_t(m, v176)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L12
	} else {
		goto L195
	}
L184:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v733 + int32(1)
	goto L183
L185:
	;
	goto L186
L186:
	;
	v737 = int32(0)
	v740 = base.AtomicRmwCmpxchg32(m, v41, v737, v737, int32(3))
	if v740 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v41)
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L12
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v745 = base.AtomicRmwOr32(m, v33, int32(284), int32(-2147483648))
	if v745 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L189
L191:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v41, v745)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L12
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4))), uint32(v45))
	goto L183
L194:
	;
	goto L193
L195:
	;
	if v761 == int32(0) {
		v238 = v712
		v239 = v728
		goto L58
	} else {
		goto L196
	}
L196:
	;
	goto L59
L197:
	;
	v780 = int32(37)
	goto L54
L198:
	;
	v872 = int32(37)
	goto L48
L199:
	;
	v780 = v772
	goto L54
L200:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = v797 + int32(1)
	v872 = v780
	goto L48
L201:
	;
	goto L202
L202:
	;
	v801 = int32(0)
	v804 = base.AtomicRmwCmpxchg32(m, v41, v801, v801, int32(3))
	if v804 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v41)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L12
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v809 = base.AtomicRmwOr32(m, v33, int32(284), int32(-2147483648))
	if v809 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	goto L205
L207:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v41, v809)
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L12
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4))), uint32(v45))
	v872 = v780
	goto L48
L210:
	;
	goto L209
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4))) = int32(8924028)
	goto L212
L212:
	;
	v849 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v843, v23+int32(172))
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	F__ZN2ib5errorD2Ev(m, v843)
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L12
	} else {
		goto L218
	}
L214:
	;
	v856 = int32(m.ExcTag)
	v857 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	F__ZN2ib5errorD2Ev(m, v843)
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L12
	} else {
		goto L217
	}
L215:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	v854 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v849, v851+int32(12))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	goto L213
L217:
	;
	{
		m.ExcTag = uint32(v856)
		m.ExcVals[0] = uint64(v857)
		m.ExcPending = 1
	}
	goto L12
L218:
	;
	v872 = int32(37)
	goto L48
L219:
	;
	v888 = v886
	goto L222
L220:
	;
	goto L221
L221:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	if v930 != 0 {
		goto L226
	} else {
		goto L227
	}
L222:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v208, v888)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L12
	} else {
		goto L224
	}
L223:
	;
	goto L221
L224:
	;
	if v907 != 0 {
		v888 = v907
		goto L222
	} else {
		goto L225
	}
L225:
	;
	goto L223
L226:
	;
	v932 = v930
	goto L229
L227:
	;
	goto L228
L228:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4)))
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 65648, 4)))
	if v975 != 0 {
		goto L233
	} else {
		goto L234
	}
L229:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v192, v932)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L12
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	if v951 != 0 {
		v932 = v951
		goto L229
	} else {
		goto L232
	}
L232:
	;
	goto L230
L233:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 65656, 4)))
	v979 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v977)
	F_my_large_free(m, v975, v977)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L12
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	if v179 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 65648, 4))) = int32(0)
	goto L235
L237:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	v999 = v997
	v1004 = v872
	goto L18
L238:
	;
	F_dlfree(m, v179)
	mBase = m.M
	goto L237
L239:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v988 == int32(0) {
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v992 = F_malloc_usable_size(m, v179)
	mBase = m.M
	v995 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v992))
	goto L238
L241:
	;
	m.G0 = v23 + int32(176)
	return v1004
L242:
	;
	v1021 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(292), 4))), uint32(v1021))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(284), 4))), uint32(v1021))
	v1027 = int32(3)
	v1029 = base.AtomicRmwSub32(m, v33, int32(160), v1027)
	if v1029 == v1027 {
		goto L241
	} else {
		goto L243
	}
L243:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v41)
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L12
	} else {
		goto L244
	}
L244:
	;
	goto L241
}
func F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v120 int64
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	v1 = l0
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = F___wrap_calloc(m, int32(1), int32(104))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = l3
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 86, 1))) = uint8(v21)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = l2
		if l1 != 0 {
			v26 = F___wrap_calloc(m, int32(1), int32(44))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v26
				v31 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = int64(0)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v31
					v44 = m.G0
					v46 = v44 - int32(32)
					v48 = v46 + int32(16)
					v49 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = v49
					v52 = v46 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v49
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(12))), 0, 8))) = v57
					v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(20))), 0, 8))) = v61
					v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(28))), 0, 8))) = v65
					v74 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						if v74 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(0)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v74
						v83 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							if v83 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = int64(0)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 1))) = uint8(v1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v83
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(0)
							v99 = m.G0
							v101 = v99 - int32(32)
							v103 = v101 + int32(16)
							v104 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v104
							v107 = v101 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v104
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v104
							v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 8))) = v112
							v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(20))), 0, 8))) = v116
							v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(28))), 0, 8))) = v120
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
							v128 = F___pthread_mutex_lock(m, v125+int32(4))
							mBase = m.M
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
							v131 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v131
							v134 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v131)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v134
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v130
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v15
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v140
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
								v145 = F___pthread_mutex_unlock(m, v142+int32(4))
								mBase = m.M
								m.G0 = v10 + int32(16)
								return v15
							}
						}
					}
				}
			}
		} else {
			v74 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return int32(0)
			} else {
				if v74 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(0)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v74
				v83 = F__ZnwmRKSt9nothrow_t(m, int32(12), int32(16489012))
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					if v83 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = int64(0)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 1))) = uint8(v1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = int32(0)
					v99 = m.G0
					v101 = v99 - int32(32)
					v103 = v101 + int32(16)
					v104 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v104
					v107 = v101 + int32(24)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8))) = v104
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v104
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 8))) = v112
					v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(20))), 0, 8))) = v116
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(28))), 0, 8))) = v120
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
					v128 = F___pthread_mutex_lock(m, v125+int32(4))
					mBase = m.M
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
					v131 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v131
					v134 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v131)
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v134
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v130
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v15
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v140
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4)))
						v145 = F___pthread_mutex_unlock(m, v142+int32(4))
						mBase = m.M
						m.G0 = v10 + int32(16)
						return v15
					}
				}
			}
		}
	}
}
func F__Z19sym_tab_add_str_litP9sym_tab_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(24))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
	v24 = v22 + int32(120)
	if base.Ui32(v19) < base.Ui32(v24) {
		v27 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v15, int32(116))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4)))
			v36 = v27
			v37 = v33
			v38 = v33 + int32(120)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4))) = v38
			v42 = v36 + v37
			v43 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 8))) = int64(399431958529)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v43
			v51 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4))) = v51
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 31, 1))))
			v56 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4))) = v53<<(uint(int32(24))%32) | v56
			F__Z15dtype_get_mblenmmPjS_(m, v56, v51, v13+int32(12), v13+int32(8))
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4))) = v67<<(uint(int32(27))%32)&int32(939524096) | (v72&int32(-1056964609) | v75<<(uint(int32(24))%32)&int32(117440512))
				if l2 == int32(0) {
					v85 = int32(0)
					v127 = v85
					v128 = v85
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
					v136 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
					v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
					v141 = v139 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v144 = v42 + v143
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
					if v147 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v152 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
					} else {
					}
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
					m.G0 = v13 + int32(16)
					return v42
				} else {
					if l1 == int32(0) {
						v127 = l2
						v128 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
						v136 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
						v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
						v141 = v139 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v144 = v42 + v143
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
						if v147 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v152 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
						} else {
						}
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
						m.G0 = v13 + int32(16)
						return v42
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(24))), 0, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(36))), 0, 4)))
						v101 = (l2 + int32(7)) & int32(-8)
						v102 = v97 + v101
						if base.Ui32(v94) < base.Ui32(v102) {
							v105 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v90, l2)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								if v105 == int32(0) {
									v123 = int32(0)
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(36))), 0, 4)))
									v113 = v105
									v114 = v111
									v115 = v111 + v101
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(36))), 0, 4))) = v115
									v123 = v113 + v114
								}
								if l2 == int32(0) {
									v127 = l2
									v128 = v123
								} else {
									base.MemoryCopy(m, v123, l1, l2)
									v127 = l2
									v128 = v123
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
								v136 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
								v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
								v141 = v139 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v144 = v42 + v143
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
								if v147 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								if v152 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
								} else {
								}
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
								m.G0 = v13 + int32(16)
								return v42
							}
						} else {
							v113 = v91
							v114 = v97
							v115 = v102
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(36))), 0, 4))) = v115
							v123 = v113 + v114
							if l2 == int32(0) {
								v127 = l2
								v128 = v123
							} else {
								base.MemoryCopy(m, v123, l1, l2)
								v127 = l2
								v128 = v123
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
							v136 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
							v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
							v141 = v139 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v144 = v42 + v143
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
							if v147 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v152 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
							} else {
							}
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
							m.G0 = v13 + int32(16)
							return v42
						}
					}
				}
			}
		}
	} else {
		v36 = v16
		v37 = v22
		v38 = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4))) = v38
		v42 = v36 + v37
		v43 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = v43
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 8))) = int64(399431958529)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v43
		v51 = int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4))) = v51
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 31, 1))))
		v56 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4))) = v53<<(uint(int32(24))%32) | v56
		F__Z15dtype_get_mblenmmPjS_(m, v56, v51, v13+int32(12), v13+int32(8))
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return int32(0)
		} else {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4))) = v67<<(uint(int32(27))%32)&int32(939524096) | (v72&int32(-1056964609) | v75<<(uint(int32(24))%32)&int32(117440512))
			if l2 == int32(0) {
				v85 = int32(0)
				v127 = v85
				v128 = v85
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
				v136 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
				v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
				v141 = v139 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v144 = v42 + v143
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
				if v147 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v152 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
				} else {
				}
				v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
				m.G0 = v13 + int32(16)
				return v42
			} else {
				if l1 == int32(0) {
					v127 = l2
					v128 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
					v136 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
					v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
					v141 = v139 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v144 = v42 + v143
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
					if v147 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v152 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
					} else {
					}
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
					m.G0 = v13 + int32(16)
					return v42
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(24))), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(36))), 0, 4)))
					v101 = (l2 + int32(7)) & int32(-8)
					v102 = v97 + v101
					if base.Ui32(v94) < base.Ui32(v102) {
						v105 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v90, l2)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							if v105 == int32(0) {
								v123 = int32(0)
							} else {
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(36))), 0, 4)))
								v113 = v105
								v114 = v111
								v115 = v111 + v101
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(36))), 0, 4))) = v115
								v123 = v113 + v114
							}
							if l2 == int32(0) {
								v127 = l2
								v128 = v123
							} else {
								base.MemoryCopy(m, v123, l1, l2)
								v127 = l2
								v128 = v123
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
							v136 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
							v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
							v141 = v139 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v144 = v42 + v143
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
							if v147 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v152 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
							} else {
							}
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
							m.G0 = v13 + int32(16)
							return v42
						}
					} else {
						v113 = v91
						v114 = v97
						v115 = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(36))), 0, 4))) = v115
						v123 = v113 + v114
						if l2 == int32(0) {
							v127 = l2
							v128 = v123
						} else {
							base.MemoryCopy(m, v123, l1, l2)
							v127 = l2
							v128 = v123
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v128
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8))) = int64(0)
						v136 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v127
						v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))))
						v141 = v139 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 1))) = uint8(v141)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v144 = v42 + v143
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v136
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v147
						if v147 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v143)), 4, 4))) = v42
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v42
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v152 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v42
						} else {
						}
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v156 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 100, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 112, 4))) = int32(0)
						m.G0 = v13 + int32(16)
						return v42
					}
				}
			}
		}
	}
}
