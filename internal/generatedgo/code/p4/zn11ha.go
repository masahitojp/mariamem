package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	v8 = m.G0
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v12<<(uint(int32(5))%32))), 7552, 4)))
	goto L4
L2:
	;
	goto L7
L4:
	;
	goto L2
L5:
	;
	return int32(165)
L6:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 44, 4)))
	if v70 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v21 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v24, int32(1), int32(1836), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v35 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v33, int32(112), 4)))))
	if v35 != int32(2) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return int32(165)
L14:
	;
	if v35 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 1))))
	if v46&int32(30) == int32(0) {
		goto L6
	} else {
		goto L20
	}
L17:
	;
	return int32(200)
L18:
	;
	goto L19
L19:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	v42 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1594, 1))) = uint8(v42)
	goto L16
L20:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744552, 0, 1))))
	if v52 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v55, int32(1), int32(4047), int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	goto L5
L23:
	;
	return int32(0)
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v73 = F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t(m, v44)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v75 = int32(1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 776, 4)))
	if v78 != int32(2) {
		v122 = v75
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L27
L29:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4))) = v122
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1600, 8))) = int64(0)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v129 != 0 {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 533, 1))))
	if v81&int32(1) == int32(0) {
		v122 = v75
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 116, 4)))
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 782, 2))))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v87<<(uint(int32(2))%32))), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 36, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, v91, l1+(v92-v94))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L23
	} else {
		goto L32
	}
L32:
	;
	if v99 == int32(0) {
		v122 = v75
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v104 = int32(2)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 116, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 780, 2))))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v109<<(uint(v104)%32))), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 36, 4)))
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v114-v116))), 0, 8)))
	if v105 == v119 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v121 = int32(1)
	goto L36
L35:
	;
	v121 = v104
	goto L36
L36:
	;
	v122 = v121
	goto L29
L37:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 72, 4)))
	if v131 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v134 = int32(0)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1468, 4))) = v134
	goto L43
L40:
	;
	v132 = v129
	goto L42
L41:
	;
	v132 = int32(0)
	goto L42
L42:
	;
	v134 = v132
	goto L39
L43:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v137 = F__Z20row_update_for_mysqlP14row_prebuilt_t(m, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1468, 4))) = int32(0)
	return v145
L45:
	;
	v147 = int32(m.ExcTag)
	v148 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1468, 4))) = int32(0)
	{
		m.ExcTag = uint32(v147)
		m.ExcVals[0] = uint64(v148)
		m.ExcPending = 1
	}
	goto L23
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 36, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v145 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v137, v141&int32(16383), v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L44
}
func F__ZN11ha_innobase15index_read_lastEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m, l0, l1, l2, l3, int32(6))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN11ha_innobase18can_switch_enginesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
		if v6 != 0 {
			v9 = v6
		} else {
			v8 = F__current_thd(m)
			mBase = m.M
			v9 = v8
		}
	} else {
		v8 = F__current_thd(m)
		mBase = m.M
		v9 = v8
	}
	v10 = F__ZL16check_trx_existsP3THD(m, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
		if v10 != v15 {
			F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v14, v10)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v20 = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v9
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 188, 4)))
				if v24 != 0 {
					v28 = int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 200, 4)))
					v28 = base.B2i32(v25 == int32(0))
				}
				return v28
			}
		} else {
			v20 = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v9
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 188, 4)))
			if v24 != 0 {
				v28 = int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 200, 4)))
				v28 = base.B2i32(v25 == int32(0))
			}
			return v28
		}
	}
}
func F__ZN11ha_innobase21innobase_lock_autoincEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v584 int32
	_ = v584
	var v596 int32
	_ = v596
	v2 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744548, 0, 4)))
	switch v12 {
	case 0:
		goto L4
	case 1:
		goto L7
	case 2:
		goto L8
	default:
		goto L6
	}
L1:
	;
	return v596
L2:
	;
	v596 = int32(0)
	goto L1
L3:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v574)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L114
	} else {
		goto L188
	}
L4:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v355 = m.G0
	v357 = v355 - int32(16)
	m.G0 = v357
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	v362 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v360, int32(328), 4)))))
	if v359 != v362 {
		goto L124
	} else {
		goto L125
	}
L5:
	;
	if v328 != 0 {
		goto L116
	} else {
		goto L117
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706011), int32(7881))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L114
	} else {
		goto L115
	}
L7:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 48, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	if v170 == int32(5) {
		goto L60
	} else {
		goto L61
	}
L8:
	;
	goto L9
L9:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v16 = v14 + int32(256)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v23&int32(15) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if v164 != 0 {
		v574 = v16
		goto L3
	} else {
		goto L59
	}
L12:
	;
	goto L10
L13:
	;
	v29 = int32(10)
	v31 = base.AtomicRmwCmpxchg32(m, v16, int32(4), int32(0), v29)
	v164 = v31 & v29
	goto L12
L14:
	;
	goto L15
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v37 = v35 & int32(1073741823)
	v38 = m.G1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	if v37 != v42 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v164 = v157
	goto L12
L17:
	;
	v157 = v151
	goto L16
L18:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v127
	v130 = v41 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v130
	v133 = v14 + int32(272)
	if v127 != v130 {
		goto L55
	} else {
		goto L56
	}
L19:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v114 == int32(0) {
		v124 = v111
		goto L18
	} else {
		goto L51
	}
L20:
	;
	v67 = int32(56)
	if v37 == int32(1073741822) {
		v151 = v67
		goto L17
	} else {
		goto L27
	}
L21:
	;
	if v34&int32(8) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v34&int32(3) != int32(1) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if int32(0) <= v48 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(0)
	v111 = v35 & int32(1073741824)
	goto L19
L25:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v60) {
		v151 = int32(6)
		goto L17
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v60 + int32(1)
	v157 = int32(0)
	goto L16
L27:
	;
	if v37 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v34&int32(128) != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	if v35 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v157 = int32(10)
	goto L16
L32:
	;
	if v34&int32(4) != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 76, 4)))
	if v79 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v92 = v42
	goto L36
L36:
	;
	v97 = base.AtomicRmwCmpxchg32(m, v16, int32(4), v35, v92|v35&int32(1073741824))
	if v35 != v97 {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 76, 4))) = int32(-12)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = v14 + int32(272)
	if v84 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v90 = v42 | int32(-2147483648)
	goto L42
L41:
	;
	v90 = v42
	goto L42
L42:
	;
	v92 = v90
	goto L36
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = int32(0)
	v101 = int32(12)
	if v34&v101 == v101 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v34&int32(8) == int32(0) {
		v124 = v35
		goto L18
	} else {
		goto L50
	}
L46:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	if v105 != 0 {
		v151 = v67
		goto L17
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v157 = int32(10)
	goto L16
L49:
	;
	goto L48
L50:
	;
	v111 = v35
	goto L19
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = int32(0)
	if v34&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v123 = int32(56)
	goto L54
L53:
	;
	v123 = int32(10)
	goto L54
L54:
	;
	v157 = v123
	goto L16
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127-int32(4))), 0, 4))) = v133
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 72, 4))) = v133
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4))) = v139
	if v124 == v139 {
		v151 = v139
		goto L17
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(0)
	v151 = int32(62)
	goto L17
L59:
	;
	goto L2
L60:
	;
	goto L64
L61:
	;
	if v170 == int32(162) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	if v170 != int32(40) {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	goto L60
L64:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v180 = v178 + int32(256)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	if v187&int32(15) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L5
L68:
	;
	v193 = int32(10)
	v195 = base.AtomicRmwCmpxchg32(m, v180, int32(4), int32(0), v193)
	v328 = v195 & v193
	goto L67
L69:
	;
	goto L70
L70:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	v201 = v199 & int32(1073741823)
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(4))), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 20, 4)))
	if v201 != v206 {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v328 = v321
	goto L67
L72:
	;
	v321 = v315
	goto L71
L73:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4))) = v291
	v294 = v205 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 12, 4))) = v294
	v297 = v178 + int32(272)
	if v291 != v294 {
		goto L110
	} else {
		goto L111
	}
L74:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v278 == int32(0) {
		v288 = v275
		goto L73
	} else {
		goto L106
	}
L75:
	;
	v231 = int32(56)
	if v201 == int32(1073741822) {
		v315 = v231
		goto L72
	} else {
		goto L82
	}
L76:
	;
	if v198&int32(8) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	if v198&int32(3) != int32(1) {
		goto L75
	} else {
		goto L80
	}
L78:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4)))
	if int32(0) <= v212 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4))) = int32(0)
	v275 = v199 & int32(1073741824)
	goto L74
L80:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v224) {
		v315 = int32(6)
		goto L72
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4))) = v224 + int32(1)
	v321 = int32(0)
	goto L71
L82:
	;
	if v201 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v198&int32(128) != 0 {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	if v199 == int32(0) {
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v321 = int32(10)
	goto L71
L87:
	;
	if v198&int32(4) != 0 {
		goto L83
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 76, 4)))
	if v243 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v256 = v206
	goto L91
L91:
	;
	v261 = base.AtomicRmwCmpxchg32(m, v180, int32(4), v199, v256|v199&int32(1073741824))
	if v199 != v261 {
		goto L98
	} else {
		goto L99
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 76, 4))) = int32(-12)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 80, 4))) = v178 + int32(272)
	if v248 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v254 = v206 | int32(-2147483648)
	goto L97
L96:
	;
	v254 = v206
	goto L97
L97:
	;
	v256 = v254
	goto L91
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 80, 4))) = int32(0)
	v265 = int32(12)
	if v198&v265 == v265 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	if v198&int32(8) == int32(0) {
		v288 = v199
		goto L73
	} else {
		goto L105
	}
L101:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4)))
	if v269 != 0 {
		v315 = v231
		goto L72
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v321 = int32(10)
	goto L71
L104:
	;
	goto L103
L105:
	;
	v275 = v199
	goto L74
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 80, 4))) = int32(0)
	if v198&int32(4) != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v287 = int32(56)
	goto L109
L108:
	;
	v287 = int32(10)
	goto L109
L109:
	;
	v321 = v287
	goto L71
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291-int32(4))), 0, 4))) = v297
	goto L112
L111:
	;
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 72, 4))) = v297
	v303 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 80, 4))) = v303
	if v288 == v303 {
		v315 = v303
		goto L72
	} else {
		goto L113
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4))) = int32(0)
	v315 = int32(62)
	goto L72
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
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v180)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 332, 4)))
	if v343 == int32(0) {
		goto L2
	} else {
		goto L120
	}
L119:
	;
	goto L118
L120:
	;
	goto L121
L121:
	;
	v348 = F___pthread_mutex_unlock(m, v342+int32(256))
	mBase = m.M
	goto L122
L122:
	;
	goto L4
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 1428, 4))) = int32(8581876)
	F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t(m, v354)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L114
	} else {
		goto L127
	}
L125:
	;
	v411 = v2
	goto L126
L126:
	;
	m.G0 = v357 + int32(16)
	if v411 != 0 {
		v596 = v411
		goto L1
	} else {
		goto L136
	}
L127:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 56, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(56))), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 28, 4)))
	goto L129
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 1428, 4))) = int32(8951523)
	v411 = v402
	goto L126
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 52, 4))) = v372
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 48, 4))) = v372
	F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v359, int32(1))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L114
	} else {
		goto L131
	}
L130:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4)))
	v402 = v401
	goto L128
L131:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 4)))
	v390 = F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m, v387, int32(0), int32(4), v371)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L114
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 1496, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4))) = v390
	if v390 == int32(0) {
		v402 = v2
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v399 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v357+int32(12), v359, v371, int32(0))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L114
	} else {
		goto L134
	}
L134:
	;
	if v399 != 0 {
		goto L129
	} else {
		goto L135
	}
L135:
	;
	goto L130
L136:
	;
	goto L137
L137:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 4, 4)))
	v420 = v418 + int32(256)
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))))
	if v427&int32(15) == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	if v568 == int32(0) {
		goto L2
	} else {
		goto L187
	}
L140:
	;
	goto L138
L141:
	;
	v433 = int32(10)
	v435 = base.AtomicRmwCmpxchg32(m, v420, int32(4), int32(0), v433)
	v568 = v435 & v433
	goto L140
L142:
	;
	goto L143
L143:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4)))
	v441 = v439 & int32(1073741823)
	v442 = m.G1
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+int32(4))), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 20, 4)))
	if v441 != v446 {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	v568 = v561
	goto L140
L145:
	;
	v561 = v555
	goto L144
L146:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 16, 4))) = v531
	v534 = v445 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 12, 4))) = v534
	v537 = v418 + int32(272)
	if v531 != v534 {
		goto L183
	} else {
		goto L184
	}
L147:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	if v518 == int32(0) {
		v528 = v515
		goto L146
	} else {
		goto L179
	}
L148:
	;
	v471 = int32(56)
	if v441 == int32(1073741822) {
		v555 = v471
		goto L145
	} else {
		goto L155
	}
L149:
	;
	if v438&int32(8) == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	if v438&int32(3) != int32(1) {
		goto L148
	} else {
		goto L153
	}
L151:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4)))
	if int32(0) <= v452 {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4))) = int32(0)
	v515 = v439 & int32(1073741824)
	goto L147
L153:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v464) {
		v555 = int32(6)
		goto L145
	} else {
		goto L154
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4))) = v464 + int32(1)
	v561 = int32(0)
	goto L144
L155:
	;
	if v441 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v438&int32(128) != 0 {
		goto L162
	} else {
		goto L163
	}
L157:
	;
	if v439 == int32(0) {
		goto L156
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v561 = int32(10)
	goto L144
L160:
	;
	if v438&int32(4) != 0 {
		goto L156
	} else {
		goto L161
	}
L161:
	;
	goto L159
L162:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 76, 4)))
	if v483 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	v496 = v446
	goto L164
L164:
	;
	v501 = base.AtomicRmwCmpxchg32(m, v420, int32(4), v439, v496|v439&int32(1073741824))
	if v439 != v501 {
		goto L171
	} else {
		goto L172
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 76, 4))) = int32(-12)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 80, 4))) = v418 + int32(272)
	if v488 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v494 = v446 | int32(-2147483648)
	goto L170
L169:
	;
	v494 = v446
	goto L170
L170:
	;
	v496 = v494
	goto L164
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 80, 4))) = int32(0)
	v505 = int32(12)
	if v438&v505 == v505 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L173
L173:
	;
	if v438&int32(8) == int32(0) {
		v528 = v439
		goto L146
	} else {
		goto L178
	}
L174:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	if v509 != 0 {
		v555 = v471
		goto L145
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v561 = int32(10)
	goto L144
L177:
	;
	goto L176
L178:
	;
	v515 = v439
	goto L147
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 80, 4))) = int32(0)
	if v438&int32(4) != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v527 = int32(56)
	goto L182
L181:
	;
	v527 = int32(10)
	goto L182
L182:
	;
	v561 = v527
	goto L144
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531-int32(4))), 0, 4))) = v537
	goto L185
L184:
	;
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 72, 4))) = v537
	v543 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 80, 4))) = v543
	if v528 == v543 {
		v555 = v543
		goto L145
	} else {
		goto L186
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 20, 4))) = int32(0)
	v555 = int32(62)
	goto L145
L187:
	;
	v574 = v420
	goto L3
L188:
	;
	goto L2
}
func F__ZN11ha_innobase25estimate_rows_upper_boundEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v15 = F__ZL16check_trx_existsP3THD(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	if v11 != 0 {
		v14 = v11
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v13 = F__current_thd(m)
	mBase = m.M
	v14 = v13
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int64(0)
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v15 != v20 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v19, v15)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v25 = v19
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v14
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 100, 4)))
	if v29 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v25 = v24
	goto L11
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822486), int32(8706011), int32(14775))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(32))), 0, 4)))
	v47 = v45 & int32(1023)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	v51 = v49 & int32(1)
	if v51 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v270 = base.I64_div_u_s(base.I64_extend_i32_u(v29)<<(uint(v39)%64)<<(uint(int64(1))%64), base.I64_extend_i32_u(v268))
	return v270
L18:
	;
	v268 = v243 + v45&int32(1023)<<(uint(base.B2i32(base.Ui32(int32(127)) < base.Ui32(v243)))%32) + int32(6)
	goto L17
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L7
	} else {
		goto L68
	}
L20:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L7
	} else {
		goto L67
	}
L21:
	;
	if v47 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	if v47 == int32(0) {
		v268 = int32(5)
		goto L17
	} else {
		goto L50
	}
L24:
	;
	v243 = int32(0)
	goto L18
L25:
	;
	goto L26
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 4)))
	if v51 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v61 = v59
	v62 = int32(0)
	v65 = v47
	goto L30
L28:
	;
	goto L29
L29:
	;
	v112 = v59
	v113 = int32(0)
	v116 = v47
	goto L42
L30:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+int32(4))), 0, 4)))
	v75 = v73 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v75) {
		goto L20
	} else {
		goto L32
	}
L31:
	;
	v243 = v108
	goto L18
L32:
	;
	v81 = int32(base.Ui32(v73)>>(uint(int32(8))%32)) & int32(65535)
	v83 = int32(1) << (uint(v75) % 32)
	if v83&int32(1868) != 0 {
		v105 = v81
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v108 = v62 + v105
	v110 = v65 - int32(1)
	if v110 != 0 {
		v61 = v61 + int32(12)
		v62 = v108
		v65 = v110
		goto L30
	} else {
		goto L41
	}
L34:
	;
	if v83&int32(22578) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	if v75 != int32(13) {
		goto L20
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v105 = int32(0)
	goto L33
L38:
	;
	if (int32(base.Ui32(v73)>>(uint(int32(24))%32))^int32(base.Ui32(v73)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		v105 = v81
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v101&int32(1024) != 0 {
		v105 = v81
		goto L33
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	goto L31
L42:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(4))), 0, 4)))
	v126 = v124 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v126) {
		goto L20
	} else {
		goto L44
	}
L43:
	;
	v243 = v145
	goto L18
L44:
	;
	v130 = int32(1) << (uint(v126) % 32)
	if v130&int32(10060) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v142 = int32(base.Ui32(v124)>>(uint(int32(8))%32)) & int32(65535)
	goto L47
L46:
	;
	if v130&int32(22578) == int32(0) {
		goto L20
	} else {
		goto L48
	}
L47:
	;
	v145 = v113 + v142
	v147 = v116 - int32(1)
	if v147 != 0 {
		v112 = v112 + int32(12)
		v113 = v145
		v116 = v147
		goto L42
	} else {
		goto L49
	}
L48:
	;
	v142 = int32(0)
	goto L47
L49:
	;
	goto L43
L50:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 4)))
	v155 = v153
	v156 = int32(5)
	v159 = v47
	v161 = int32(0)
	goto L51
L51:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(4))), 0, 4)))
	v169 = v167 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v169) {
		goto L19
	} else {
		goto L53
	}
L52:
	;
	v268 = int32(base.Ui32(v213+int32(7))>>(uint(int32(3))%32)) + v203
	goto L17
L53:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v174 = int32(1) << (uint(v169) % 32)
	if v174&int32(1868) != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v211 = int32(1)
	v213 = int32(base.Ui32(v172^int32(-1))>>(uint(int32(8))%32))&v211 + v161
	v215 = v159 - v211
	if v215 != 0 {
		v155 = v155 + int32(12)
		v156 = v203
		v159 = v215
		v161 = v213
		goto L51
	} else {
		goto L66
	}
L55:
	;
	if v167&int32(16744448) != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v193 = int32(base.Ui32(v167)>>(uint(int32(8))%32)) & int32(65535)
	v194 = v193 + v156
	if v193 != 0 {
		v203 = v194
		goto L54
	} else {
		goto L62
	}
L57:
	;
	if v174&int32(22578) != 0 {
		v195 = v156
		goto L55
	} else {
		goto L58
	}
L58:
	;
	if v169 != int32(13) {
		goto L19
	} else {
		goto L59
	}
L59:
	;
	if v172&int32(1024) != 0 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	if (int32(base.Ui32(v167)>>(uint(int32(24))%32))^int32(base.Ui32(v167)>>(uint(int32(27))%32)))&int32(7) != 0 {
		v195 = v156
		goto L55
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	v195 = v194
	goto L55
L63:
	;
	v201 = int32(2)
	goto L65
L64:
	;
	v201 = int32(1)
	goto L65
L65:
	;
	v203 = v195 + v201
	goto L54
L66:
	;
	goto L52
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11ha_innobase32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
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
	var v246 int32
	_ = v246
	var v253 int64
	_ = v253
	var v261 int64
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int64
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v302 int64
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int64
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v487, v487__h uint64
	_, _ = v487, v487__h
	var v498 int32
	_ = v498
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v502, v502__h uint64
	_, _ = v502, v502__h
	var v505, v505__h uint64
	_, _ = v505, v505__h
	var v508, v508__h uint64
	_, _ = v508, v508__h
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v515 int32
	_ = v515
	var v518, v518__h uint64
	_, _ = v518, v518__h
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v562 int32
	_ = v562
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v590 int32
	_ = v590
	var v600 int64
	_ = v600
	var v601 int32
	_ = v601
	var v606 int64
	_ = v606
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v653 int32
	_ = v653
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int64
	_ = v798
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v929 int64
	_ = v929
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v960 int64
	_ = v960
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v1003 int32
	_ = v1003
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1016 int64
	_ = v1016
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1041 int32
	_ = v1041
	var v1047 int64
	_ = v1047
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1079 int32
	_ = v1079
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1100 int64
	_ = v1100
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1117 int64
	_ = v1117
	var v1118 int64
	_ = v1118
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1135 int64
	_ = v1135
	var v1146 int32
	_ = v1146
	var v1150 int32
	_ = v1150
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1208 int64
	_ = v1208
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1228 int32
	_ = v1228
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1261 int64
	_ = v1261
	var v1264 int64
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1273 int64
	_ = v1273
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1306 int32
	_ = v1306
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1345 int32
	_ = v1345
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1359 int32
	_ = v1359
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1376 int32
	_ = v1376
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1387 int32
	_ = v1387
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1421 int32
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1426 int64
	_ = v1426
	var v1428 int64
	_ = v1428
	var v1431 int64
	_ = v1431
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1441 int32
	_ = v1441
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1449 int32
	_ = v1449
	var v1456 int32
	_ = v1456
	var v1460 int32
	_ = v1460
	var v1478 int32
	_ = v1478
	var v1493 int32
	_ = v1493
	var v1499 int32
	_ = v1499
	var v1501 int32
	_ = v1501
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1523 int32
	_ = v1523
	var v1559 int32
	_ = v1559
	var v1604 int32
	_ = v1604
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1639 int32
	_ = v1639
	var v1645 int32
	_ = v1645
	var v1674 int32
	_ = v1674
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1701 int32
	_ = v1701
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1721 int32
	_ = v1721
	var v1744 int32
	_ = v1744
	var v1787 int32
	_ = v1787
	var v1812 int32
	_ = v1812
	var v1815 int32
	_ = v1815
	var v1820 int32
	_ = v1820
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1828 int32
	_ = v1828
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1851 int32
	_ = v1851
	var v1857 int32
	_ = v1857
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1887 int32
	_ = v1887
	var v1913 int32
	_ = v1913
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1929 int32
	_ = v1929
	var v1932 int32
	_ = v1932
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1942 int32
	_ = v1942
	var v1945 int32
	_ = v1945
	var v1948 int32
	_ = v1948
	var v1955 int32
	_ = v1955
	var v1956 int32
	_ = v1956
	var v1958 int32
	_ = v1958
	var v1962 int32
	_ = v1962
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1977 int32
	_ = v1977
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1983 int32
	_ = v1983
	var v1984 int32
	_ = v1984
	var v1990 int32
	_ = v1990
	var v1991 int32
	_ = v1991
	var v1995 int32
	_ = v1995
	var v2001 int32
	_ = v2001
	var v2007 int32
	_ = v2007
	var v2008 int32
	_ = v2008
	var v2010 int32
	_ = v2010
	var v2012 int32
	_ = v2012
	var v2013 int32
	_ = v2013
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2030 int32
	_ = v2030
	var v2033 int32
	_ = v2033
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2042 int32
	_ = v2042
	var v2044 int32
	_ = v2044
	var v2049 int32
	_ = v2049
	var v2052 int32
	_ = v2052
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2061 int32
	_ = v2061
	var v2062 int32
	_ = v2062
	var v2064 int32
	_ = v2064
	var v2065 int64
	_ = v2065
	var v2070 int32
	_ = v2070
	var v2071 int32
	_ = v2071
	var v2078 int32
	_ = v2078
	var v2090 int32
	_ = v2090
	var v2091 int32
	_ = v2091
	var v2100 int32
	_ = v2100
	var v2104 int32
	_ = v2104
	var v2107 int32
	_ = v2107
	var v2108 int32
	_ = v2108
	var v2132 int32
	_ = v2132
	var v2133 int32
	_ = v2133
	var v2139 int32
	_ = v2139
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619057, 0, 1))))
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v32 = int32(2)
	goto L3
L2:
	;
	v32 = v4
	goto L3
L3:
	;
	v33 = v25&int32(253) | v32
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v33)
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 35, 2))))
	if v35&int32(384) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v23 + int32(16)
	return v2139
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 712, 1))))
	if base.Ui32(int32(10)) < base.Ui32(v48) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 776, 4)))
	if v41 != int32(1) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8491898)
	v2139 = int32(6)
	goto L4
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 588, 4)))
	if base.Ui32(int32(1018)) <= base.Ui32(v56) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 596, 4)))
	if v51 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v2139 = int32(6)
	goto L4
L11:
	;
	v60 = F_my_get_err_msg(m, int32(1117))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 107, 1))))
	if v67&int32(2) != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v60
	v2139 = int32(6)
	goto L4
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8784223)
	v2139 = int32(6)
	goto L4
L17:
	;
	goto L18
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v73 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v78 = F__ZL16check_trx_existsP3THD(m, v77)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L14
	} else {
		goto L25
	}
L20:
	;
	goto L19
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 32, 4)))
	if v74 != 0 {
		v77 = v74
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v76 = F__current_thd(m)
	mBase = m.M
	v77 = v76
	goto L20
L24:
	;
	goto L23
L25:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	if v78 != v81 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v80, v78)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L14
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v77
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	if v88 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L28
L30:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v94
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v91, int32(1), int32(1814), v23)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L14
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v101 = int32(0)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v103 != 0 {
		v114 = v101
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L32
L34:
	;
	v116 = m.G0
	goto L41
L35:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 1))))
	if v104&int32(128) == int32(0) {
		v114 = v101
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 108, 4)))
	if v110 != 0 {
		v114 = v101
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 144, 4)))
	v114 = base.B2i32(v111 != int32(3))
	goto L34
L38:
	;
	if v172 != 0 {
		goto L57
	} else {
		goto L58
	}
L39:
	;
	v172 = v168
	goto L38
L40:
	;
	v168 = int32(165)
	goto L39
L41:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619058, 0, 1))))
	if v118 == int32(1) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L40
L43:
	;
	m.ExcPending = 0
	m.G0 = v116
	F__ZSt9terminatev(m)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L14
	} else {
		goto L56
	}
L44:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v121, int32(1), int32(1836), int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 12, 4)))
	v130 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v128, int32(112), 4)))))
	if v130 != int32(2) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L40
L48:
	;
	if v130 != 0 {
		v172 = int32(200)
		goto L38
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	if v114 != 0 {
		v172 = int32(0)
		goto L38
	} else {
		goto L52
	}
L51:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 12, 4)))
	v136 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1594, 1))) = uint8(v136)
	goto L50
L52:
	;
	v139 = int32(0)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 36, 1))))
	if v142&int32(30) == v139 {
		v168 = v139
		goto L39
	} else {
		goto L53
	}
L53:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744552, 0, 1))))
	if v148 == int32(0) {
		v168 = v139
		goto L39
	} else {
		goto L54
	}
L54:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v151, int32(1), int32(4047), int32(0))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L43
	} else {
		goto L55
	}
L55:
	;
	goto L42
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	v174 = F_my_get_err_msg(m, int32(1836))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L14
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v178&int64(-8898681828565589409) != int64(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v174
	v2139 = int32(6)
	goto L4
L61:
	;
	if v178&int64(281474976710656) == int64(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	if v178&int64(2097152) == int64(0) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	v2139 = int32(6)
	goto L4
L65:
	;
	goto L66
L66:
	;
	v189 = F_my_get_err_msg(m, int32(1850))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L14
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v189
	v2139 = int32(6)
	goto L4
L68:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744492, 0, 4)))
	switch v210 {
	case 0:
		goto L76
	case 1:
		goto L75
	default:
		v261 = v178
		v262 = v4
		goto L72
	}
L69:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 12, 4)))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1432, 1))))
	if v199&int32(8) == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v205 = F_my_get_err_msg(m, int32(1851))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L14
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v205
	v2139 = int32(6)
	goto L4
L72:
	;
	v263 = int32(5)
	v265 = v261 & int64(-8881098465451444513)
	if v265 == int64(0) {
		v2139 = v263
		goto L4
	} else {
		goto L84
	}
L73:
	;
	v261 = v178
	v262 = int32(0)
	goto L72
L74:
	;
	if v178&int64(1024) != int64(0) {
		goto L73
	} else {
		goto L83
	}
L75:
	;
	v234 = int32(8440883)
	if v178&int64(1161084278931456) != int64(0) {
		v246 = v234
		goto L74
	} else {
		goto L81
	}
L76:
	;
	v211 = int32(8528458)
	if v178&int64(1165482325442560) != int64(0) {
		v246 = v211
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 92, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 32, 4)))
	if (int32(base.Ui32(v219)>>(uint(int32(20))%32))^v219)&int32(1023) != 0 {
		v246 = v211
		goto L74
	} else {
		goto L78
	}
L78:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 24, 1))))
	if v225&int32(64) == int32(0) {
		goto L73
	} else {
		goto L79
	}
L79:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 64, 4)))
	if v231 == int32(0) {
		goto L73
	} else {
		goto L80
	}
L80:
	;
	v246 = v211
	goto L74
L81:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 64, 4)))
	if v241 == int32(0) {
		goto L73
	} else {
		goto L82
	}
L82:
	;
	v246 = v234
	goto L74
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v246
	v253 = v178 | int64(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8))) = v253
	v261 = v253
	v262 = v246
	goto L72
L84:
	;
	if v265 == int64(128) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v270&int32(2) != 0 {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v302 = v261
	v304 = v4
	v305 = v262
	goto L87
L87:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v306&int32(4) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L88:
	;
	v296 = F_my_get_err_msg(m, int32(4144))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L14
	} else {
		goto L97
	}
L89:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 32, 4)))
	if v275 == int32(0) {
		goto L88
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 105, 2))))
	if v279&int32(2176) != 0 {
		goto L88
	} else {
		goto L93
	}
L92:
	;
	goto L91
L93:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 176, 4)))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v283 != v285 {
		goto L88
	} else {
		goto L94
	}
L94:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 20, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 20, 4)))
	if v287 != v288 {
		goto L88
	} else {
		goto L95
	}
L95:
	;
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 24, 8)))
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 24, 8)))
	if v290 == v291 {
		v2139 = v263
		goto L4
	} else {
		goto L96
	}
L96:
	;
	goto L88
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v296
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	v302 = v300
	v304 = int32(1)
	v305 = v296
	goto L87
L98:
	;
	if v302&int64(1649267441664) == int64(1099511627776) {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	if v302&int64(687194767360) == int64(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v316 = F_my_get_err_msg(m, int32(1852))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L14
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v316
	v2139 = int32(6)
	goto L4
L102:
	;
	v325 = F_my_get_err_msg(m, int32(1853))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L14
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	if v302&int64(4503599627370496) == int64(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v325
	v2139 = int32(6)
	goto L4
L106:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 588, 4)))
	if v352 != 0 {
		goto L114
	} else {
		goto L115
	}
L107:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 684, 4)))
	if base.Ui32(v334) < base.Ui32(int32(64)) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 92, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 24, 4)))
	if v340&int32(16320) == int32(64) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v346 = F_my_get_err_msg(m, int32(1171))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L14
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v346
	v2139 = int32(6)
	goto L4
L111:
	;
	v2132 = F_my_get_err_msg(m, int32(1795))
	mBase = m.M
	v2133 = m.ExcPending
	if v2133 != 0 {
		goto L14
	} else {
		goto L411
	}
L112:
	;
	v2107 = F_my_get_err_msg(m, int32(1855))
	mBase = m.M
	v2108 = m.ExcPending
	if v2108 != 0 {
		goto L14
	} else {
		goto L410
	}
L113:
	;
	v2139 = int32(6)
	goto L4
L114:
	;
	v353 = int32(0)
	v358 = v353
	v359 = v350
	v360 = v4
	v363 = v353
	goto L117
L115:
	;
	goto L116
L116:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 80, 4)))
	if v433 != 0 {
		goto L128
	} else {
		goto L129
	}
L117:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 52, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 116, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v358)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 124, 4)))
	if v381 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L116
L119:
	;
	v407 = v360 + int32(1)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 588, 4)))
	if base.Ui32(v407) < base.Ui32(v409) {
		v358 = v358 + int32(4)
		v359 = v402
		v360 = v407
		v363 = v403
		goto L117
	} else {
		goto L127
	}
L120:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	if v382 != int32(1) {
		v402 = v359
		v403 = v363
		goto L119
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v387 = v377 + v363*int32(20)
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 1))))
	v391 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v23+int32(12), v380)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L14
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	if v388 != v391 {
		goto L113
	} else {
		goto L125
	}
L125:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	if v394 != v395&int32(512) {
		goto L113
	} else {
		goto L126
	}
L126:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v402 = v401
	v403 = v363 + int32(1)
	goto L119
L127:
	;
	goto L118
L128:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 88, 4)))
	v436 = F_my_get_err_msg(m, int32(1082))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L14
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v445&int32(8) == int32(0) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v436
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4)))
	F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m, v439, v441, l1, v434)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L14
	} else {
		goto L132
	}
L132:
	;
	v2139 = int32(6)
	goto L4
L133:
	;
	v457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 644, 4)))
	if v459 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L134:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 28, 4)))
	if v450 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v454 = F__ZL23innobase_table_is_emptyP14row_prebuilt_tb(m, v431, int32(1))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L14
	} else {
		goto L136
	}
L136:
	;
	if v454 != 0 {
		goto L133
	} else {
		goto L137
	}
L137:
	;
	v2139 = int32(6)
	goto L4
L138:
	;
	v600 = v457 & int64(2271591022985216)
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	if v601 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L139:
	;
	v590 = int32(0)
	goto L138
L140:
	;
	goto L141
L141:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v464 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v459) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v471 = v459 & int32(-4)
	v475 = v463 + int32(424)
	v476 = v471
	v487, v487__h = 0x0, 0x0
	goto L145
L143:
	;
	v530 = v464
	v536 = v464
	goto L144
L144:
	;
	v554 = v530*int32(120) + v463 - int32(-64)
	v555 = v459 - v530
	v562 = v536
	goto L149
L145:
	;
	v498 = int32(0)
	v511, v511__h = base.Simd_p_fx675(m, v475-int32(360), v475-int32(240), v475-int32(120), v475, v487, v487__h, 0x400000004, 0x400000004)
	v515 = v476 - int32(4)
	if v515 != 0 {
		v475 = v475 + int32(480)
		v476 = v515
		v487, v487__h = v511, v511__h
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v518, v518__h = base.Simd_p_fx96(m, v511, v511__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v518, v518__h)
	v523 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v471 == v459 {
		v590 = v523
		goto L138
	} else {
		goto L148
	}
L147:
	;
	goto L146
L148:
	;
	v530 = v471
	v536 = v523
	goto L144
L149:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
	v574 = v562 + base.B2i32(v571 == int32(4))
	v578 = v555 - int32(1)
	if v578 != 0 {
		v554 = v554 + int32(120)
		v555 = v578
		v562 = v574
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v590 = v574
	goto L138
L151:
	;
	goto L150
L152:
	;
	if v590 == int32(0) {
		v1079 = v907
		goto L198
	} else {
		goto L199
	}
L153:
	;
	v905 = int32(1)
	v907 = v304
	goto L152
L154:
	;
	goto L155
L155:
	;
	v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16872128, 0, 8)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v616 = v601
	v617 = v611
	v622 = v611
	v623 = int32(1)
	v625 = v304
	goto L156
L156:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 64, 4)))
	if v633 != int32(4) {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	v905 = v879
	v907 = v881
	goto L152
L158:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 16, 4)))
	if v646 != 0 {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	if v600 == int64(0) {
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 4, 4)))
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 37, 1))))
	if v640&int32(128) != 0 {
		goto L158
	} else {
		goto L161
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473332)
	v2139 = int32(6)
	goto L4
L162:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 72, 4)))
	v653 = v647
	v658 = v623
	v660 = v625
	goto L165
L163:
	;
	v872 = v616
	v873 = v617
	v879 = v623
	v881 = v625
	goto L164
L164:
	;
	v889 = int32(120)
	v890 = v622 + v889
	if base.Ui32(v890) < base.Ui32(v873+v872*v889) {
		v616 = v872
		v617 = v873
		v622 = v890
		v623 = v879
		v625 = v881
		goto L156
	} else {
		goto L197
	}
L165:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v670 = v668 - int32(-64)
	v671 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 22, 2))))
	v673 = v671 + int32(1)
	v674 = int32(7)
	v675 = v673 & v674
	if base.Ui32(v674) <= base.Ui32(v671) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	v872 = v868
	v873 = v867
	v879 = v857
	v881 = v858
	goto L164
L167:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 4, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+v671<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4))) = v780
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4)))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 8, 4))) = v782 - v784
	v787 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 27, 1))) = uint8(v787)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 132, 4)))
	if v789 != 0 {
		v857 = v658
		v858 = v660
		goto L178
	} else {
		goto L179
	}
L168:
	;
	v683 = v670
	v688 = v673 & int32(131064)
	goto L171
L169:
	;
	v715 = v670
	goto L170
L170:
	;
	v735 = v715
	v736 = v675
	goto L175
L171:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 4)))
	v709 = v688 - int32(8)
	if v709 != 0 {
		v683 = v707
		v688 = v709
		goto L171
	} else {
		goto L173
	}
L172:
	;
	if v675 == int32(0) {
		v758 = v707
		goto L167
	} else {
		goto L174
	}
L173:
	;
	goto L172
L174:
	;
	v715 = v707
	goto L170
L175:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 4)))
	v754 = v736 - int32(1)
	if v754 != 0 {
		v735 = v752
		v736 = v754
		goto L175
	} else {
		goto L177
	}
L176:
	;
	v758 = v752
	goto L167
L177:
	;
	goto L176
L178:
	;
	v859 = int32(28)
	v860 = v653 + v859
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 72, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 16, 4)))
	if base.Ui32(v860) < base.Ui32(v861+v862*v859) {
		v653 = v860
		v658 = v857
		v660 = v858
		goto L165
	} else {
		goto L196
	}
L179:
	;
	if v590 == int32(0) {
		v812 = v780
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v814 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 97, 1))))
	if v814&int32(2) == int32(0) {
		v831 = v812
		v832 = v658
		v833 = v660
		goto L185
	} else {
		goto L186
	}
L181:
	;
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 4, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 340, 4)))
	if v794 == int32(0) {
		v812 = v780
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v798 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 24, 8)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 4, 4)))
	v807 = m.T0[v806].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v798), base.I32_wrap_i64(int64(base.Ui64(v798)>>(uint(int64(32))%64))), base.I32_wrap_i64(v606), base.I32_wrap_i64(int64(base.Ui64(v606)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L14
	} else {
		goto L183
	}
L183:
	;
	if v807 == int32(0) {
		goto L112
	} else {
		goto L184
	}
L184:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v812 = v811
	goto L180
L185:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 124, 4)))
	if v834 == int32(0) {
		v857 = v832
		v858 = v833
		goto L178
	} else {
		goto L189
	}
L186:
	;
	v819 = int32(1)
	v820 = int32(0)
	v821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v821&v819 == v820 {
		v831 = v812
		v832 = v820
		v833 = v819
		goto L185
	} else {
		goto L187
	}
L187:
	;
	v827 = F_my_get_err_msg(m, int32(1854))
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L14
	} else {
		goto L188
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v827
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v831 = v830
	v832 = v820
	v833 = v819
	goto L185
L189:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 4, 4)))
	if v837 == int32(1) {
		v857 = v832
		v858 = v833
		goto L178
	} else {
		goto L190
	}
L190:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 37, 1))))
	if v840&int32(16) != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473332)
	v2139 = int32(6)
	goto L4
L192:
	;
	goto L193
L193:
	;
	v846 = int32(0)
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v847&int32(1) == v846 {
		v857 = v846
		v858 = v833
		goto L178
	} else {
		goto L194
	}
L194:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v852 != 0 {
		v857 = v846
		v858 = v833
		goto L178
	} else {
		goto L195
	}
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473332)
	v857 = v846
	v858 = v833
	goto L178
L196:
	;
	goto L166
L197:
	;
	goto L157
L198:
	;
	v1087 = int32(1)
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 1594, 1))) = uint8(v1087)
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v1079&v1087 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L199:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 4, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 340, 4)))
	if v919 == int32(0) {
		v1079 = v907
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 776, 4)))
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 776, 4)))
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	if v927 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v929 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16872136, 0, 8)))
	v934 = int32(0)
	v939 = v934
	v940 = v934
	goto L205
L202:
	;
	v986 = v924
	goto L203
L203:
	;
	v1003 = int32(0)
	v1008 = base.B2i32(v926 != v1003) ^ base.B2i32(v923 != v1003) | v907
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 116, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 0, 4)))
	if v1010 == v1003 {
		v1079 = v1008
		goto L198
	} else {
		goto L213
	}
L204:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v986 = v982
	goto L203
L205:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957+v939)), 0, 4)))
	v960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 56, 8)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 4, 4)))
	v969 = m.T0[v968].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v960), base.I32_wrap_i64(int64(base.Ui64(v960)>>(uint(int64(32))%64))), base.I32_wrap_i64(v929), base.I32_wrap_i64(int64(base.Ui64(v929)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L14
	} else {
		goto L207
	}
L206:
	;
	v978 = F_my_get_err_msg(m, int32(1856))
	mBase = m.M
	v979 = m.ExcPending
	if v979 != 0 {
		goto L14
	} else {
		goto L212
	}
L207:
	;
	if v969 != 0 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v974 = v940 + int32(1)
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	if base.Ui32(v974) < base.Ui32(v975) {
		v939 = v939 + int32(4)
		v940 = v974
		goto L205
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	goto L206
L211:
	;
	goto L204
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v978
	v2139 = int32(6)
	goto L4
L213:
	;
	v1016 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16872128, 0, 8)))
	v1024 = v1010
	v1025 = v1009 + int32(4)
	goto L214
L214:
	;
	v1041 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 98, 2))))
	if v1041&int32(1056) == int32(0) {
		goto L216
	} else {
		goto L217
	}
L215:
	;
	v1079 = v1008
	goto L198
L216:
	;
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 4)))
	if v1064 != 0 {
		v1024 = v1064
		v1025 = v1025 + int32(4)
		goto L214
	} else {
		goto L221
	}
L217:
	;
	v1047 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 24, 8)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 4, 4)))
	v1056 = m.T0[v1055].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v1047), base.I32_wrap_i64(int64(base.Ui64(v1047)>>(uint(int64(32))%64))), base.I32_wrap_i64(v1016), base.I32_wrap_i64(int64(base.Ui64(v1016)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v1057 = m.ExcPending
	if v1057 != 0 {
		goto L14
	} else {
		goto L218
	}
L218:
	;
	if v1056 != 0 {
		goto L216
	} else {
		goto L219
	}
L219:
	;
	v1059 = F_my_get_err_msg(m, int32(1856))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L14
	} else {
		goto L220
	}
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v1059
	v2139 = int32(6)
	goto L4
L221:
	;
	goto L215
L222:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v1100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v1100&int64(-8884003891648141601) == int64(128) {
		goto L227
	} else {
		goto L228
	}
L223:
	;
	v1129 = v1087
	goto L224
L224:
	;
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 64, 4)))
	if v1131 != int32(18584248) {
		goto L233
	} else {
		goto L234
	}
L225:
	;
	v1129 = v1128
	goto L224
L226:
	;
	v1128 = v1125
	goto L225
L227:
	;
	v1105 = int32(1)
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 105, 2))))
	if v1107&int32(2176) != 0 {
		v1125 = v1105
		goto L226
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	v1125 = base.B2i32(v1100&int64(14677936917447808) != int64(0))
	goto L226
L230:
	;
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 176, 4)))
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 1))))
	v1112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 0, 1))))
	if v1111 != v1112 {
		v1125 = v1105
		goto L226
	} else {
		goto L231
	}
L231:
	;
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 20, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 20, 4)))
	if v1114 != v1115 {
		v1125 = v1105
		goto L226
	} else {
		goto L232
	}
L232:
	;
	v1117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 24, 8)))
	v1118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 24, 8)))
	v1128 = base.B2i32(v1117 != v1118)
	goto L225
L233:
	;
	v1135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16872128, 0, 8)))
	v1146 = v1092
	v1150 = v1131
	goto L236
L234:
	;
	goto L235
L235:
	;
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 4, 4)))
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v1255 = F__ZN11ha_innobase21is_innodb_strict_modeEP3THD(m, v1254)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L14
	} else {
		goto L261
	}
L236:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 4, 4)))
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162)), 132, 4)))
	if v1163 != 0 {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	goto L235
L238:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 0, 4)))
	if v1228 != int32(18584248) {
		v1146 = v1146 + int32(4)
		v1150 = v1228
		goto L236
	} else {
		goto L260
	}
L239:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 8, 4)))
	if v1164 == int32(0) {
		goto L238
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 4)))
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189+int32(132))), 0, 4)))
	if v1192 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L242:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 8, 4)))
	if v1168 != 0 {
		goto L238
	} else {
		goto L243
	}
L243:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 240, 4)))
	v1171 = m.T0[v1170].(func(*base.Module, int32) int32)(m, v1167)
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L14
	} else {
		goto L245
	}
L244:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 132, 4)))
	if v1176 != 0 {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	switch v1171 - int32(7) {
	case 0, 10:
		goto L244
	default:
		goto L238
	}
L246:
	;
	v1185 = F_my_get_err_msg(m, int32(1861))
	mBase = m.M
	v1186 = m.ExcPending
	if v1186 != 0 {
		goto L14
	} else {
		goto L250
	}
L247:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 8, 4)))
	if v1177 == int32(0) {
		goto L246
	} else {
		goto L248
	}
L248:
	;
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 102, 1))))
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 1))))
	if v1180&v1181 != 0 {
		goto L238
	} else {
		goto L249
	}
L249:
	;
	goto L246
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v1185
	v2139 = int32(6)
	goto L4
L251:
	;
	v1201 = int32(6)
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1189)), 0, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 200, 4)))
	v1204 = m.T0[v1203].(func(*base.Module, int32) int32)(m, v1189)
	mBase = m.M
	v1205 = m.ExcPending
	if v1205 != 0 {
		goto L14
	} else {
		goto L255
	}
L252:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 24, 4)))
	if v1195&int32(-13) == int32(0) {
		goto L251
	} else {
		goto L253
	}
L253:
	;
	v2139 = int32(6)
	goto L4
L254:
	;
	if base.Ui32(v590) < base.Ui32(int32(2)) {
		goto L238
	} else {
		goto L256
	}
L255:
	;
	switch v1204 {
	case 0, 3:
		goto L254
	default:
		v2139 = v1201
		goto L4
	}
L256:
	;
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 4)))
	v1208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 24, 8)))
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 4, 4)))
	v1217 = m.T0[v1216].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v1208), base.I32_wrap_i64(int64(base.Ui64(v1208)>>(uint(int64(32))%64))), base.I32_wrap_i64(v1135), base.I32_wrap_i64(int64(base.Ui64(v1135)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v1218 = m.ExcPending
	if v1218 != 0 {
		goto L14
	} else {
		goto L257
	}
L257:
	;
	if v1217 != 0 {
		goto L238
	} else {
		goto L258
	}
L258:
	;
	v1220 = F_my_get_err_msg(m, int32(1795))
	mBase = m.M
	v1221 = m.ExcPending
	if v1221 != 0 {
		goto L14
	} else {
		goto L259
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v1220
	v2139 = v1201
	goto L4
L260:
	;
	goto L237
L261:
	;
	v1257 = F__ZL29instant_alter_column_possibleRK12dict_table_tPK18Alter_inplace_infoPK22ha_table_option_structPK5TABLEb(m, v1252, l2, v1253, l1, v1255)
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L14
	} else {
		goto L262
	}
L262:
	;
	if v600 == int64(0) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	if v1257 != 0 {
		goto L311
	} else {
		goto L312
	}
L264:
	;
	v1261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v1257 != 0 {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473332)
	v2139 = int32(6)
	goto L4
L266:
	;
	v1264 = int64(-2615520562256019457)
	goto L268
L267:
	;
	v1264 = int64(-2614359477977088001)
	goto L268
L268:
	;
	if v1261&v1264 != int64(0) {
		goto L265
	} else {
		goto L269
	}
L269:
	;
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 760, 4)))
	if v1269 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 764, 4)))
	if v1270 != 0 {
		goto L265
	} else {
		goto L273
	}
L271:
	;
	goto L272
L272:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v1273&int64(2199023255552) == int64(0) {
		goto L275
	} else {
		goto L276
	}
L273:
	;
	goto L272
L274:
	;
	if v1559 != 0 {
		goto L263
	} else {
		goto L310
	}
L275:
	;
	v1345 = int32(1)
	if v1273&int64(2251799813685248) == int64(0) {
		v1523 = v1345
		goto L288
	} else {
		goto L289
	}
L276:
	;
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 64, 4)))
	if v1279 == int32(18584248) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	v1286 = v1279
	v1289 = int32(0)
	goto L278
L278:
	;
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 4, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 96, 4)))
	if v1303 == int32(0) {
		v1321 = v1289
		goto L280
	} else {
		goto L281
	}
L279:
	;
	goto L275
L280:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 4)))
	if v1322 != int32(18584248) {
		v1286 = v1322
		v1289 = v1321
		goto L278
	} else {
		goto L287
	}
L281:
	;
	v1306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 4, 4)))
	if v1306 == int32(1) {
		v1321 = v1289
		goto L280
	} else {
		goto L282
	}
L282:
	;
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 132, 4)))
	v1311 = base.B2i32(v1309 == int32(0))
	if v1309 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v1321 = v1311
	goto L280
L284:
	;
	goto L285
L285:
	;
	v1314 = int32(1)
	if (v1289^v1314)&v1314 != 0 {
		v1321 = v1311
		goto L280
	} else {
		goto L286
	}
L286:
	;
	v1559 = int32(0)
	goto L274
L287:
	;
	goto L279
L288:
	;
	v1559 = v1523
	goto L274
L289:
	;
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4)))
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 588, 4)))
	if v1351 == int32(0) {
		v1523 = v1345
		goto L288
	} else {
		goto L290
	}
L290:
	;
	v1354 = int32(0)
	v1359 = v1354
	v1361 = v1354
	v1363 = v1350
	goto L291
L291:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 116, 4)))
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1376+v1359<<(uint(int32(2))%32))), 0, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 124, 4)))
	if v1381 == int32(0) {
		v1499 = v1361
		v1501 = v1363
		goto L293
	} else {
		goto L294
	}
L292:
	;
	v1523 = v1514
	goto L288
L293:
	;
	v1514 = int32(1)
	v1516 = v1359 + v1514
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1501)), 588, 4)))
	if base.Ui32(v1516) < base.Ui32(v1517) {
		v1359 = v1516
		v1361 = v1499
		v1363 = v1501
		goto L291
	} else {
		goto L309
	}
L294:
	;
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 4, 4)))
	if v1384 == int32(1) {
		v1499 = v1361
		v1501 = v1363
		goto L293
	} else {
		goto L295
	}
L295:
	;
	v1387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 99, 1))))
	if v1387&int32(4) != 0 {
		v1499 = v1361
		v1501 = v1363
		goto L293
	} else {
		goto L296
	}
L296:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 588, 4)))
	if base.Ui32(v1391) <= base.Ui32(v1361) {
		v1456 = v1361
		v1460 = v1391
		goto L298
	} else {
		goto L299
	}
L297:
	;
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 0, 4)))
	v1499 = v1478
	v1501 = v1493
	goto L293
L298:
	;
	if base.Ui32(v1456) <= base.Ui32(v1460) {
		v1478 = v1456
		goto L297
	} else {
		goto L308
	}
L299:
	;
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 252, 4)))
	v1401 = v1393 + v1361<<(uint(int32(2))%32)
	v1402 = v1361
	goto L300
L300:
	;
	v1417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1401)), 0, 4)))
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 124, 4)))
	if v1418 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	v1478 = v1391
	goto L297
L302:
	;
	v1449 = v1402 + int32(1)
	if v1391 != v1449 {
		v1401 = v1401 + int32(4)
		v1402 = v1449
		goto L300
	} else {
		goto L307
	}
L303:
	;
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 4, 4)))
	if v1421 == int32(1) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v1424 = int32(0)
	v1426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1380)), 24, 8)))
	v1428 = int64(32)
	v1431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 24, 8)))
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1438)), 4, 4)))
	v1440 = m.T0[v1439].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v1426), base.I32_wrap_i64(int64(base.Ui64(v1426)>>(uint(v1428)%64))), base.I32_wrap_i64(v1431), base.I32_wrap_i64(int64(base.Ui64(v1431)>>(uint(v1428)%64))), v1424)
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L14
	} else {
		goto L305
	}
L305:
	;
	if v1440 != 0 {
		v1523 = v1424
		goto L288
	} else {
		goto L306
	}
L306:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 588, 4)))
	v1456 = v1402 + int32(1)
	v1460 = v1445
	goto L298
L307:
	;
	goto L301
L308:
	;
	v1559 = int32(0)
	goto L274
L309:
	;
	goto L292
L310:
	;
	goto L265
L311:
	;
	v1604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 1))))
	if v1604&int32(120) == int32(0) {
		v2139 = int32(5)
		goto L4
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	if v1129 == int32(0) {
		v1913 = v905
		goto L315
	} else {
		goto L316
	}
L314:
	;
	goto L313
L315:
	;
	v1923 = int32(0)
	v1924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 1))))
	if v1924&int32(8) == v1923 {
		v2030 = v1913
		v2033 = v1923
		goto L360
	} else {
		goto L361
	}
L316:
	;
	if v590 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v590) {
		goto L111
	} else {
		goto L344
	}
L318:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(112))), 0, 4)))
	v1615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1615)), 644, 4)))
	if v1616 != 0 {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1622 = v1614 - int32(-64)
	v1623 = v1616
	goto L322
L320:
	;
	goto L321
L321:
	;
	if v1616 != 0 {
		goto L327
	} else {
		goto L328
	}
L322:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 0, 4)))
	if v1639 == int32(2) {
		goto L317
	} else {
		goto L324
	}
L323:
	;
	goto L321
L324:
	;
	v1645 = v1623 - int32(1)
	if v1645 != 0 {
		v1622 = v1622 + int32(120)
		v1623 = v1645
		goto L322
	} else {
		goto L325
	}
L325:
	;
	goto L323
L326:
	;
	if v1787 == int32(0) {
		v1913 = v905
		goto L315
	} else {
		goto L343
	}
L327:
	;
	v1674 = v1614
	goto L330
L328:
	;
	goto L329
L329:
	;
	v1787 = int32(0)
	goto L326
L330:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 16, 4)))
	if v1689 != 0 {
		goto L332
	} else {
		goto L333
	}
L331:
	;
	goto L329
L332:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 72, 4)))
	v1701 = v1690
	goto L335
L333:
	;
	goto L334
L334:
	;
	v1744 = v1674 + int32(120)
	if base.Ui32(v1744) < base.Ui32(v1614+v1616*int32(120)) {
		v1674 = v1744
		goto L330
	} else {
		goto L342
	}
L335:
	;
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 4)))
	v1715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1714)), 124, 4)))
	if v1715 != 0 {
		goto L337
	} else {
		goto L338
	}
L336:
	;
	goto L334
L337:
	;
	v1716 = int32(1)
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 4, 4)))
	if v1717 != v1716 {
		v1787 = v1716
		goto L326
	} else {
		goto L340
	}
L338:
	;
	goto L339
L339:
	;
	v1721 = v1701 + int32(28)
	if base.Ui32(v1721) < base.Ui32(v1690+v1689*int32(28)) {
		v1701 = v1721
		goto L335
	} else {
		goto L341
	}
L340:
	;
	goto L339
L341:
	;
	goto L336
L342:
	;
	goto L331
L343:
	;
	goto L317
L344:
	;
	v1812 = int32(0)
	if v905 == v1812 {
		v1913 = v1812
		goto L315
	} else {
		goto L345
	}
L345:
	;
	v1815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v1815&int32(1) == int32(0) {
		v1913 = v1812
		goto L315
	} else {
		goto L346
	}
L346:
	;
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v1820 != v305 {
		v1913 = v1812
		goto L315
	} else {
		goto L347
	}
L347:
	;
	if v590 != 0 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v1887
	v1913 = v1812
	goto L315
L349:
	;
	v1879 = int32(1857)
	goto L351
L350:
	;
	v1823 = int32(8476755)
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 644, 4)))
	if v1825 == int32(0) {
		v1887 = v1823
		goto L348
	} else {
		goto L352
	}
L351:
	;
	v1880 = F_my_get_err_msg(m, v1879)
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L14
	} else {
		goto L359
	}
L352:
	;
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v1834 = v1828 - int32(-64)
	v1835 = v1825
	goto L353
L353:
	;
	v1851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834)), 0, 4)))
	if v1851 != int32(2) {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	v1879 = int32(3060)
	goto L351
L355:
	;
	v1857 = v1835 - int32(1)
	if v1857 != 0 {
		v1834 = v1834 + int32(120)
		v1835 = v1857
		goto L353
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	goto L354
L358:
	;
	v1887 = v1823
	goto L348
L359:
	;
	v1887 = v1880
	goto L348
L360:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v2041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2040)), 4, 4)))
	v2042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2041)), 12, 4)))
	v2044 = F_strcmp(m, v2042, int32(8464872))
	mBase = m.M
	if v2044 == int32(0) {
		goto L387
	} else {
		goto L388
	}
L361:
	;
	v1929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if v1929 == int32(0) {
		v2030 = v1913
		v2033 = v1923
		goto L360
	} else {
		goto L362
	}
L362:
	;
	v1932 = int32(0)
	v1938 = v1932
	v1939 = v1932
	v1942 = v1932
	v1945 = v1913
	v1948 = v1923
	goto L363
L363:
	;
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1956+v1938)), 0, 4)))
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1955+v1958*int32(120))), 64, 4)))
	if v1962 == int32(4) {
		goto L366
	} else {
		goto L367
	}
L364:
	;
	v2030 = v2012
	v2033 = v2013
	goto L360
L365:
	;
	v2017 = v1939 + int32(1)
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if base.Ui32(v2017) < base.Ui32(v2018) {
		v1938 = v1938 + int32(4)
		v1939 = v2017
		v1942 = v2010
		v1945 = v2012
		v1948 = v2013
		goto L363
	} else {
		goto L384
	}
L366:
	;
	if v1942&int32(1) != 0 {
		goto L111
	} else {
		goto L369
	}
L367:
	;
	goto L368
L368:
	;
	v1995 = int32(0)
	if v1945 == v1995 {
		v2010 = v1942
		v2012 = v1995
		v2013 = v1948
		goto L365
	} else {
		goto L378
	}
L369:
	;
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 776, 4)))
	if v1968 != 0 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473799)
	v2139 = int32(6)
	goto L4
L371:
	;
	goto L372
L372:
	;
	v1972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v1972&int32(1) == int32(0) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1982 = int32(1)
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v1984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1983)), 4, 4)))
	v1990 = F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b(m, v1984, l1, v23+int32(12), v23+int32(8), v1982)
	mBase = m.M
	v1991 = m.ExcPending
	if v1991 != 0 {
		goto L14
	} else {
		goto L377
	}
L374:
	;
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v1977 != 0 {
		goto L373
	} else {
		goto L375
	}
L375:
	;
	v1979 = F_my_get_err_msg(m, int32(1857))
	mBase = m.M
	v1980 = m.ExcPending
	if v1980 != 0 {
		goto L14
	} else {
		goto L376
	}
L376:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v1979
	goto L373
L377:
	;
	v2010 = v1982
	v2012 = int32(0)
	v2013 = v1990 ^ int32(1)
	goto L365
L378:
	;
	if v1962 != int32(2) {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v2010 = v1942
	v2012 = int32(1)
	v2013 = v1948
	goto L365
L380:
	;
	goto L381
L381:
	;
	v2001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v2001&int32(1) == int32(0) {
		v2010 = v1942
		v2012 = v1995
		v2013 = v1948
		goto L365
	} else {
		goto L382
	}
L382:
	;
	v2007 = F_my_get_err_msg(m, int32(3060))
	mBase = m.M
	v2008 = m.ExcPending
	if v2008 != 0 {
		goto L14
	} else {
		goto L383
	}
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v2007
	v2010 = v1942
	v2012 = v1995
	v2013 = v1948
	goto L365
L384:
	;
	goto L364
L385:
	;
	v2065 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v2065&int64(6442450944) == int64(0) {
		v2078 = v2064
		goto L392
	} else {
		goto L393
	}
L386:
	;
	if v2052 == int32(0) {
		v2064 = v2030
		goto L385
	} else {
		goto L390
	}
L387:
	;
	v2052 = int32(1)
	goto L386
L388:
	;
	goto L389
L389:
	;
	v2049 = F_strcmp(m, v2042, int32(8464794))
	mBase = m.M
	v2052 = base.B2i32(v2049 == int32(0))
	goto L386
L390:
	;
	v2055 = int32(0)
	v2056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v2056&int32(1) == v2055 {
		v2064 = v2055
		goto L385
	} else {
		goto L391
	}
L391:
	;
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2061)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v2062
	v2064 = v2055
	goto L385
L392:
	;
	if (v1129&(v1257^int32(-1))|v2033)&int32(1) != 0 {
		goto L395
	} else {
		goto L396
	}
L393:
	;
	v2070 = int32(0)
	v2071 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
	if v2071&int32(1) == v2070 {
		v2078 = v2070
		goto L392
	} else {
		goto L394
	}
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = int32(8473799)
	v2078 = v2070
	goto L392
L395:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8))) = v2065 | int64(1024)
	if v2078 != 0 {
		goto L398
	} else {
		goto L399
	}
L396:
	;
	goto L397
L397:
	;
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	if v2091 == int32(0) {
		goto L401
	} else {
		goto L402
	}
L398:
	;
	v2090 = int32(1)
	goto L400
L399:
	;
	v2090 = int32(2)
	goto L400
L400:
	;
	v2139 = v2090
	goto L4
L401:
	;
	if v2065&int64(171798691840) == int64(0) {
		goto L404
	} else {
		goto L405
	}
L402:
	;
	goto L403
L403:
	;
	if v2078 != 0 {
		goto L407
	} else {
		goto L408
	}
L404:
	;
	v2100 = int32(8720941)
	goto L406
L405:
	;
	v2100 = int32(8721069)
	goto L406
L406:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v2100
	goto L403
L407:
	;
	v2104 = int32(4)
	goto L409
L408:
	;
	v2104 = int32(3)
	goto L409
L409:
	;
	v2139 = v2104
	goto L4
L410:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v2107
	v2139 = int32(6)
	goto L4
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v2132
	v2139 = int32(6)
	goto L4
}
func F__ZN11ha_innobase5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 180, 4)))
	if v4 != 0 {
		F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t(m, v3)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v10 = v9
			v11 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 1))) = uint8(v11)
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14 & int32(-9)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 188, 1))) = uint8(v11)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 224, 4)))
			if v22 != 0 {
				v23 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 224, 4))) = v23
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 228, 4))) = v23
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v29&int32(-97) | int32(64)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v36 = v35
			} else {
				v36 = v21
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
			if v37 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4))) = int32(0)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v41&int32(-97) | int32(64)
			} else {
			}
			F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1240))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 8))) = int64(0)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 1))) = uint8(v56)
				return v56
			}
		}
	} else {
		v10 = v3
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v14 & int32(-9)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 188, 1))) = uint8(v11)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 224, 4)))
		if v22 != 0 {
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 224, 4))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 228, 4))) = v23
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v29&int32(-97) | int32(64)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v36 = v35
		} else {
			v36 = v21
		}
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
		if v37 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4))) = int32(0)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v41&int32(-97) | int32(64)
		} else {
		}
		F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1240))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 8))) = int64(0)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v56 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 1))) = uint8(v56)
			return v56
		}
	}
}
func F__ZN11ha_innobase8optimizeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744560, 0, 1))))
	if v5 == int32(0) {
		return int32(-7)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 340, 4)))
		if v12 == int32(0) {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if v15 == int32(0) {
				return int32(0)
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
				if v18 == int32(0) {
					return int32(0)
				} else {
					v22 = F__Z14fts_sync_tableP12dict_table_tb(m, v11, int32(1))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
						v28 = F__Z18fts_optimize_tableP12dict_table_t(m, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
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
func F__ZN11ha_sequence10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 516, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, l1, l2, l3)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN11ha_sequence10unbind_psiEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	m.T0[v4].(func(*base.Module, int32))(m, v2)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZN11ha_sequence6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	v5 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 8))) = v5
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 784, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, v12, l1, l2, l3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
