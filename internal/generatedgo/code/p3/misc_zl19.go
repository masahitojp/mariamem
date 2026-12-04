package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL19fix_host_cache_sizeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461096, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461100, 0, 4)))
	v9 = v7 + int32(36)
	v10 = F___pthread_mutex_lock(m, v9)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v5
	v15 = v7 - int32(-64)
	F_my_hash_free(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v21 = int32(0)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
		v29 = F_my_hash_init2(m, v20, v15, v21, v22, v23, v24, v25, v26, v27, v21)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = F___pthread_mutex_unlock(m, v9)
			mBase = m.M
			return int32(0)
		}
	}
}
func F__ZL19i_s_fts_config_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12603)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18748048)
	return int32(0)
}
func F__ZL19innodb_metrics_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12593)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18746544)
	return int32(0)
}
func F__ZL19join_read_next_sameP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 548, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 576, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 568, 4)))
	v9 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v4, v5, v7, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			if v9 != int32(137) {
				v15 = F__Z12report_errorP5TABLEi(m, v3, v9)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return v15
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 472, 4))) = int32(1)
				v21 = int32(-1)
				return v21
			}
		} else {
			v21 = v9
			return v21
		}
	}
}
func F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v94 int64
	_ = v94
	var v99 int64
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v187 int64
	_ = v187
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v241 int64
	_ = v241
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v335 int64
	_ = v335
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v356 int32
	_ = v356
	v9 = int64(0)
	v14 = m.G0
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L6
	}
L2:
	;
	v17 = F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m, l1, l2, l3, l4)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v17 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(0)
L6:
	;
	if v27 != int32(11) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return l1
L8:
	;
	goto L9
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 872, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v34 == int32(12) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	return v356
L12:
	;
	if v40 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L13:
	;
	goto L16
L14:
	;
	goto L15
L15:
	;
	goto L21
L16:
	;
	v40 = F_alloc_root(m, v36, int32(176))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L20
	}
L19:
	;
	goto L12
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v49 = F_alloc_root(m, v36, int32(152))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v49 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L3
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	return int32(0)
L27:
	;
	goto L28
L28:
	;
	v61 = F__ZN4ItemC2EP3THD(m, v49, l0)
	mBase = m.M
	v62 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 80, 8))) = v62
	v64 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 70, 2))) = uint16(v64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16363304)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 2))))
	v74 = v72 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 2))) = uint16(v74)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 120, 8))) = v62
	v78 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 112, 1))) = uint8(v78)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 8))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 96, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 140, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 132, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4))) = v61 + int32(132)
	v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16216200)
	v99 = v94 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v99)>>(uint(int64(32))%64))) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v104 = int32(-1)
	goto L31
L30:
	;
	v104 = base.I32_wrap_i64(v99)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v104
	goto L32
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v107].(func(*base.Module, int32))(m, v61)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 112, 1))) = uint8(v117)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 128, 4))) = int32(16253456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16252556)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	if v124 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v110 = int32(m.ExcTag)
	v111 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v114 = F__ZN16Item_basic_valueD2Ev(m, v61)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	{
		m.ExcTag = uint32(v110)
		m.ExcVals[0] = uint64(v111)
		m.ExcPending = 1
	}
	goto L3
L37:
	;
	v131 = v124
	v133 = v9
	v136 = v123
	goto L40
L38:
	;
	v187 = v9
	goto L39
L39:
	;
	F__ZN9Item_func15quick_fix_fieldEv(m, v61)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L3
	} else {
		goto L57
	}
L40:
	;
	v139 = F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb(m, l0, v131, l2, l3, l4, int32(0))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L3
	} else {
		goto L42
	}
L41:
	;
	v187 = v176
	goto L39
L42:
	;
	if v139 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	return int32(0)
L44:
	;
	goto L45
L45:
	;
	goto L46
L46:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v147 = F_alloc_root(m, v145, int32(8))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v147 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 236, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32) int64)(m, v139)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L3
	} else {
		goto L55
	}
L52:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(0)
	goto L51
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(18586424)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v147
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 136, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 140, 4))) = v168 + int32(1)
	goto L51
L55:
	;
	v176 = v174 | v133
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	if v178 != 0 {
		v131 = v178
		v133 = v176
		v136 = v177
		goto L40
	} else {
		goto L56
	}
L56:
	;
	goto L41
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 8))) = v187
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 2))))
	v197 = v195 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 2))) = uint16(v197)
	v356 = v61
	goto L11
L58:
	;
	return int32(0)
L59:
	;
	goto L60
L60:
	;
	v203 = F__ZN4ItemC2EP3THD(m, v40, l0)
	mBase = m.M
	v204 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 80, 8))) = v204
	v206 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 70, 2))) = uint16(v206)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(16363304)
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 68, 2))))
	v216 = v214 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 68, 2))) = uint16(v216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 120, 8))) = v204
	v220 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 112, 1))) = uint8(v220)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 104, 8))) = v204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 96, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 140, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 128, 4))) = int32(16217100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 132, 4))) = int32(18586424)
	v233 = v203 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 136, 4))) = v233
	v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(16216200)
	v241 = v236 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v241)>>(uint(int64(32))%64))) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v246 = int32(-1)
	goto L63
L62:
	;
	v246 = base.I32_wrap_i64(v241)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v246
	goto L64
L64:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16216308, 0, 4)))
	m.T0[v249].(func(*base.Module, int32))(m, v203)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v259 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 168, 4))) = v259
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 112, 1))) = uint8(v259)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 156, 4))) = v259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 164, 4))) = v203 + int32(160)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
	if v275 != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v252 = int32(m.ExcTag)
	v253 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v256 = F__ZN16Item_basic_valueD2Ev(m, v203)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L3
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	{
		m.ExcTag = uint32(v252)
		m.ExcVals[0] = uint64(v253)
		m.ExcPending = 1
	}
	goto L3
L69:
	;
	v283 = v275
	v284 = v9
	v287 = v274
	goto L72
L70:
	;
	v335 = v9
	goto L71
L71:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 140, 4)))
	switch v341 {
	case 0:
		v356 = int32(0)
		goto L11
	case 1:
		goto L90
	default:
		goto L89
	}
L72:
	;
	v289 = F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb(m, l0, v283, l2, l3, l4, l5)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L3
	} else {
		goto L74
	}
L73:
	;
	v335 = v324
	goto L71
L74:
	;
	if v289 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	goto L78
L76:
	;
	v324 = v284
	goto L77
L77:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v326 != 0 {
		v283 = v326
		v284 = v324
		v287 = v325
		goto L72
	} else {
		goto L88
	}
L78:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v293 = F_alloc_root(m, v291, int32(8))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v293 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L3
	} else {
		goto L82
	}
L81:
	;
	goto L79
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 236, 4)))
	v320 = m.T0[v319].(func(*base.Module, int32) int64)(m, v289)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L3
	} else {
		goto L87
	}
L84:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = int32(0)
	goto L83
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = v289
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(18586424)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4))) = v293
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 136, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 136, 4))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 140, 4))) = v314 + int32(1)
	goto L83
L87:
	;
	v324 = v320 | v284
	goto L77
L88:
	;
	goto L73
L89:
	;
	F__ZN9Item_func15quick_fix_fieldEv(m, v203)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L3
	} else {
		goto L91
	}
L90:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4)))
	return v343
L91:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 104, 8))) = v335
	return v203
}
func F__ZL19opt_find_test_condsP10sel_node_tmP11func_node_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return
L2:
	;
	v21 = l2
	goto L3
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	if v31 == int32(263) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v43 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v21, l0, l1+int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L11
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	F__ZL19opt_find_test_condsP10sel_node_tmP11func_node_t(m, l0, l1, v34)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	return
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(8))), 0, 4)))
	if v39 != 0 {
		v21 = v39
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	if v43 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if l1 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v47 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v21, l0, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L8
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v51 = v40 + l1*int32(336)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 132, 4)))
	if v52 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	if v47 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2, 2))))
	v55 = v53
	goto L20
L19:
	;
	v55 = int32(0)
	goto L20
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 140, 4)))
	if v56 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 208, 4)))
	v220 = v21 + v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = int32(0)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v223
	if v223 != 0 {
		goto L56
	} else {
		goto L57
	}
L22:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 192, 4)))
	v202 = v21 + v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4))) = int32(0)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v205
	if v205 != 0 {
		goto L50
	} else {
		goto L51
	}
L23:
	;
	if base.Ui32(v55) <= base.Ui32(v56) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(44))), 0, 4)))
	if v61 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 128, 4)))
	v72 = v4
	goto L26
L26:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v72<<(uint(int32(2))%32))), 0, 4)))
	v85 = v61
	goto L28
L27:
	;
	goto L23
L28:
	;
	if v85 == v80 {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	v98 = v72 + int32(1)
	if v98 != v56 {
		v72 = v98
		goto L26
	} else {
		goto L32
	}
L30:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(8))), 0, 4)))
	if v96 != 0 {
		v85 = v96
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	goto L27
L33:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(32))), 0, 4)))
	if base.Ui32(v156&int32(1023)) <= base.Ui32(v56) {
		goto L21
	} else {
		goto L40
	}
L34:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(44))), 0, 4)))
	if v115 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 128, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v55<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v129 = v115
	goto L36
L36:
	;
	if v129 == v124 {
		goto L1
	} else {
		goto L38
	}
L37:
	;
	goto L33
L38:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(8))), 0, 4)))
	if v140 != 0 {
		v129 = v140
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(40))), 0, 4)))
	v164 = int32(12)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v56*v164)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(8))), 0, 4)))
	v175 = F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm(m, int32(2), v170&int32(1023), v21, l0, l1, v15+v164)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	if v175 == int32(0) {
		goto L21
	} else {
		goto L42
	}
L42:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v180 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v179 == int32(60) {
		goto L22
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if v179 == int32(62) {
		goto L22
	} else {
		goto L48
	}
L46:
	;
	if v179 == int32(267) {
		goto L22
	} else {
		goto L47
	}
L47:
	;
	goto L21
L48:
	;
	if v179 != int32(266) {
		goto L21
	} else {
		goto L49
	}
L49:
	;
	goto L22
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v201)), 4, 4))) = v21
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 188, 4))) = v21
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 184, 4)))
	if v210 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 184, 4))) = v21
	goto L55
L54:
	;
	goto L55
L55:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4))) = v214 + int32(1)
	goto L1
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v219)), 4, 4))) = v21
	goto L58
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 204, 4))) = v21
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 200, 4)))
	if v228 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 200, 4))) = v21
	goto L61
L60:
	;
	goto L61
L61:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 196, 4))) = v232 + int32(1)
	goto L1
}
func F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232, v232__h uint64
	_, _ = v232, v232__h
	var v235, v235__h uint64
	_, _ = v235, v235__h
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v241, v241__h uint64
	_, _ = v241, v241__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v252 int32
	_ = v252
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v341 int32
	_ = v341
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v521 int32
	_ = v521
	v19 = m.G0
	v20 = int32(16)
	v21 = v19 - v20
	m.G0 = v21
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v23&v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v521
L2:
	;
	v26 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v26)
	if l4 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l4 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v30 = int32(-5)
	goto L7
L6:
	;
	v30 = int32(-6)
	goto L7
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v30)), 0, 1))))
	v35 = int32(1)
	v521 = int32(base.Ui32(v32)>>(uint(int32(4))%32))&v35 - v35
	goto L1
L8:
	;
	v41 = int32(-5)
	goto L10
L9:
	;
	v41 = int32(-6)
	goto L10
L10:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v41)), 0, 1))))
	if v43&int32(16) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v46)
	v521 = int32(1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if l4 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v52) <= base.Ui32(v49) {
		v128 = int32(0)
		v131 = v49
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(3))), 0, 1))))
	if v144&int32(7) == int32(4) {
		goto L31
	} else {
		goto L32
	}
L17:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v131)
	v521 = v128
	goto L1
L18:
	;
	v66 = v49 * int32(20)
	v67 = v49*int32(12) + int32(8)
	v68 = v49
	goto L19
L19:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L21
L20:
	;
	v128 = v113
	v131 = v120
	goto L17
L21:
	;
	v81 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, l1, v68, v21+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v91 = v78 + v66
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(16))), 0, 1))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(12))), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v67+int32(2))), 0, 1))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(8))), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v113 = F__Z8cmp_datammbPKhmS0_m(m, v94, v97, int32(base.Ui32(v102)>>(uint(int32(6))%32))&int32(1), v107, v110, l1+v81, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L25
	} else {
		goto L27
	}
L23:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	return int32(0)
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	if v113 != 0 {
		v128 = v113
		v131 = v68
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v120 = v68 + int32(1)
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if base.Ui32(v120) < base.Ui32(v121) {
		v66 = v66 + int32(20)
		v67 = v67 + int32(12)
		v68 = v120
		goto L19
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v371 = l1
	v374 = v362
	v375 = v354 - v360
	v376 = int32(0)
	v377 = int32(8)
	v379 = int32(1)
	v382 = v354
	goto L53
L31:
	;
	v152 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(6))), 0, 1))))
	v154 = v152 & int32(255)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v152 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 1))))
	v354 = l1 - int32(6)
	v360 = v341
	goto L30
L34:
	;
	v164 = int32(7)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v164)), 0, 1))))
	v171 = v154&int32(127) | v166<<(uint(v164)%32)
	v172 = int32(-7)
	goto L36
L35:
	;
	v171 = v154
	v172 = int32(-6)
	goto L36
L36:
	;
	v175 = int32(1023)
	v176 = int32(base.Ui32(v155)>>(uint(int32(10))%32)) & v175
	v177 = int32(base.Ui32(v155)>>(uint(int32(20))%32))&int32(1023) + v171
	v179 = v177 + int32(1)
	v181 = v155 & v175
	if base.Ui32(v179) < base.Ui32(v181) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v186 = v181 + (v177 ^ int32(-1))
	if base.Ui32(int32(5)) <= base.Ui32(v186) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v320 = v176
	goto L39
L39:
	;
	v354 = l1 + v172 - int32(1)
	v360 = int32(base.Ui32(v320+int32(7)) >> (uint(int32(3)) % 32))
	goto L30
L40:
	;
	v198 = v186 & int32(3)
	if v198 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v266 = v179
	v267 = v176
	goto L42
L42:
	;
	v287 = v183 + v266*int32(12)
	v289 = v267
	v290 = v181 - v266
	goto L49
L43:
	;
	v200 = v198
	goto L45
L44:
	;
	v200 = int32(4)
	goto L45
L45:
	;
	v201 = v186 - v200
	v207 = v177*int32(12) + v183 + int32(48)
	v209 = v201
	v213, v213__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v176)
	goto L46
L46:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(12))), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(24))), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207-int32(36))), 0, 4)))
	v231 = int32(0)
	v248, v248__h = base.Simd_p_fx181(m, v230, v227, v224, v221, v213, v213__h, 0x100000001, 0x100000001, 0xffffffffffffffff, 0xffffffffffffffff)
	v252 = v209 - int32(4)
	if v252 != 0 {
		v207 = v207 + int32(48)
		v209 = v252
		v213, v213__h = v248, v248__h
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v255, v255__h = base.Simd_p_fx96(m, v248, v248__h)
	v266 = v179 + v201
	__sv1, __sv1__h = base.Simd_p_fx97(m, v255, v255__h)
	v267 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	goto L42
L48:
	;
	goto L47
L49:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v305 = int32(1)
	v309 = v289 + int32(base.Ui32(v302)>>(uint(int32(8))%32))&v305 - v305
	v313 = v290 - v305
	if v313 != 0 {
		v287 = v287 + int32(12)
		v289 = v309
		v290 = v313
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v320 = v309
	goto L39
L51:
	;
	goto L50
L52:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v507)
	v521 = v506
	goto L1
L53:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 1, 1))))
	if v389&int32(1) != 0 {
		v424 = v379
		v425 = v382
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v506 = int32(0)
	v507 = v498
	goto L52
L55:
	;
	v498 = v376 + int32(1)
	v500 = v374 + int32(12)
	if base.Ui32(v500) < base.Ui32(v362+v363*int32(12)) {
		v371 = v486
		v374 = v500
		v375 = v488
		v376 = v498
		v377 = v377 + int32(20)
		v379 = v489
		v382 = v491
		goto L53
	} else {
		goto L79
	}
L56:
	;
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(8))), 0, 2))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(10))), 0, 1))))
	v434 = v428 | v431<<(uint(int32(16))%32)
	v438 = int32(base.Ui32(v434)>>(uint(int32(12))%32)) & int32(1023)
	if v438 != 0 {
		goto L68
	} else {
		goto L69
	}
L57:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	v395 = v379 << (uint(int32(1)) % 32)
	if v395&int32(254) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v400 = int32(1)
	v403 = v400
	v404 = v382 - v400
	goto L60
L59:
	;
	v403 = v395
	v404 = v382
	goto L60
L60:
	;
	if v392&v379&int32(255) == int32(0) {
		v424 = v403
		v425 = v404
		goto L56
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(v376) < base.Ui32(v49) {
		v486 = v371
		v488 = v375
		v489 = v403
		v491 = v404
		goto L55
	} else {
		goto L62
	}
L62:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+v377)), 0, 4)))
	if v412 == int32(-1) {
		v486 = v371
		v488 = v375
		v489 = v403
		v491 = v404
		goto L55
	} else {
		goto L63
	}
L63:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374+int32(10))), 0, 1))))
	if v419&int32(64) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v422 = int32(-1)
	goto L66
L65:
	;
	v422 = int32(1)
	goto L66
L66:
	;
	v506 = v422
	v507 = v376
	goto L52
L67:
	;
	if base.Ui32(v49) <= base.Ui32(v376) {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	v461 = v438
	v462 = v375
	goto L67
L69:
	;
	goto L70
L70:
	;
	v440 = v375 - int32(1)
	v441 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v443 = v441 & int32(255)
	if int32(0) <= v441 {
		v461 = v443
		v462 = v440
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	if v446&int32(16711680) != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 1))))
	v461 = v453 | v443<<(uint(int32(8))%32)&int32(16128)
	v462 = v375 - int32(2)
	goto L67
L73:
	;
	switch v446&int32(255) - int32(5) {
	case 0, 9:
		goto L72
	default:
		v461 = v443
		v462 = v440
		goto L67
	}
L74:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v467 = v466 + v377
	v468 = int32(8)
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+v468)), 0, 1))))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(4))), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467-v468)), 0, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v482 = F__Z8cmp_datammbPKhmS0_m(m, v470, v473, int32(base.Ui32(v434&int32(4194304))>>(uint(int32(22))%32)), v480, v481, v371, v461)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L25
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v486 = v371 + v461
	v488 = v462
	v489 = v424
	v491 = v425
	goto L55
L77:
	;
	if v482 != 0 {
		v506 = v482
		v507 = v376
		goto L52
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	goto L54
}
func F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = int32(0)
	v26 = l1 - int32(1)
	v27 = l0 + int32(8)
	goto L1
L1:
	;
	v34 = v20 + int32(20)
	v35 = int32(12)
	v36 = v27 + v35
	v37 = v20 + v18
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(16))), 0, 1))))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v35)), 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(2))), 0, 1))))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v52 = int32(8)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v52)), 0, 4)))
	v55 = v20 + l4
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v52)), 0, 4)))
	v60 = F__Z8cmp_datammbPKhmS0_m(m, v40, v43, int32(base.Ui32(v46)>>(uint(int32(6))%32))&int32(1), v51, v54, v56, v59)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if v60 != 0 {
		v196 = v60
		goto L8
	} else {
		goto L9
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	if v60 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v26 != 0 {
		v20 = v34
		v26 = v26 - int32(1)
		v27 = v36
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L3
L8:
	;
	return v196
L9:
	;
	v69 = v34 + v18
	if l5 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if l1 == l2 {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v72 != v69 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v78 = v72 + int32(8)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v112 + int32(1)
	if v112 != 0 {
		goto L10
	} else {
		goto L19
	}
L15:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	if v91 == int32(-1) {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	if v78-int32(8) != v69-int32(20) {
		v78 = v78 + int32(20)
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if v116 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t(m, v116, v119, v72)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	return int32(0)
L23:
	;
	goto L24
L24:
	;
	v147 = int32(0)
	v148 = l1 - l2
	v152 = v36
	goto L25
L25:
	;
	v154 = v147 + v69
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(16))), 0, 1))))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(12))), 0, 4)))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(2))), 0, 1))))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v169 = int32(8)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v169)), 0, 4)))
	v172 = v147 + (l4 + v34)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v169)), 0, 4)))
	v177 = F__Z8cmp_datammbPKhmS0_m(m, v157, v160, int32(base.Ui32(v163)>>(uint(int32(6))%32))&int32(1), v168, v171, v173, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	return int32(0)
L27:
	;
	if v177 != 0 {
		v196 = v177
		goto L8
	} else {
		goto L28
	}
L28:
	;
	v184 = v148 + int32(1)
	if v184 != 0 {
		v147 = v147 + int32(20)
		v148 = v184
		v152 = v152 + int32(12)
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
}
func F__ZL19variable_is_ignoredP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(0)
	return int32(0)
}
