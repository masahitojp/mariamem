package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v233 int32
	_ = v233
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	v13 = m.G0
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v14 == v15+v16*int32(24) {
		v21 = m.G1
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
		v27 = v16 << (uint(int32(1)) % 32)
		v30 = base.I64_extend_i32_u(v27) * int64(24)
		if base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))) != 0 {
			v37 = int32(-1)
		} else {
			v37 = base.I32_wrap_i64(v30) | int32(4)
		}
		v38 = F_thd_alloc(m, v24, v37)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v38 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v27
				if v27 == int32(0) {
				} else {
					v53 = int32(24)
					v54 = v16*int32(48) - v53
					v56 = base.I32_div_u_s(v54, v53)
					v58 = v56 + int32(1)
					v60 = v58 & int32(3)
					if base.Ui32(int32(72)) <= base.Ui32(v54) {
						v74 = int32(0)
						v75 = v58 & int32(536870908)
						for {
							v79 = v74 + v38
							v82 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(32))), 0, 4))) = v82
							v84 = int32(4)
							v86 = int32(16829664)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v84)), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(8))), 0, 4))) = v82
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(56))), 0, 4))) = v82
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(28))), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(80))), 0, 4))) = v82
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(52))), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(76))), 0, 4))) = v86
							v115 = v75 - v84
							if v115 != 0 {
								v74 = v74 + int32(96)
								v75 = v115
								continue
							} else {
								break
							}
							break
						}
						if v60 == int32(0) {
						} else {
							v126 = v74 + int32(100)
							v141 = v126 + v38
							v142 = v60 * int32(24)
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = int32(16829664)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(4))), 0, 4))) = int32(0)
								v153 = int32(24)
								v156 = v142 - v153
								if v156 != 0 {
									v141 = v141 + v153
									v142 = v156
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						v126 = int32(4)
						v141 = v126 + v38
						v142 = v60 * int32(24)
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = int32(16829664)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(4))), 0, 4))) = int32(0)
							v153 = int32(24)
							v156 = v142 - v153
							if v156 != 0 {
								v141 = v141 + v153
								v142 = v156
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v169 << (uint(int32(1)) % 32)
				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if int32(0) < v173-v174 {
					v178 = int32(0)
					v186 = v178
					v187 = v174
					v188 = v178
					for {
						v192 = v186 + v38
						v193 = int32(8)
						v195 = v186 + v187
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(4))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v193)), 0, 4))) = v198
						v204 = int32(0)
						base.Simd_p_fx671(m, v195, v192)
						v208 = int32(24)
						v211 = v188 + int32(1)
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v216 = base.I32_div_s(v212-v213, v208)
						if v211 < v216 {
							v186 = v186 + v208
							v187 = v213
							v188 = v211
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + int32(4)
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v246 = v233
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = l3
				v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 4))) = l4
				v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 20, 4))) = l2
				v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4))) = l5
				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v254 + int32(24)
			}
			return
		}
	} else {
		v246 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = l3
		v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 4))) = l4
		v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 20, 4))) = l2
		v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4))) = l5
		v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v254 + int32(24)
		return
	}
}
func F__ZL15dict_stats_funcPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int64
	_ = v315
	var v321 int32
	_ = v321
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v362 int64
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v438 int32
	_ = v438
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567456, 0, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = F__Z30innobase_create_background_thdPKc(m, int32(8501850))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v24 = v16
	goto L3
L3:
	;
	v25 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4))) = v24
	goto L6
L4:
	;
	return
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567456, 0, 4))) = v21
	v24 = v21
	goto L3
L6:
	;
	goto L8
L7:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567456, 0, 4)))
	F__Z9reset_thdP3THD(m, v450)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L4
	} else {
		goto L119
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567456, 0, 4)))
	v42 = F___pthread_mutex_lock(m, int32(27567372))
	mBase = m.M
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	if v44 == v46 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v438 = F___pthread_mutex_unlock(m, int32(27567372))
	mBase = m.M
	goto L7
L10:
	;
	goto L9
L11:
	;
	v49 = v44
	v50 = v46
	goto L12
L12:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	if v58 != int64(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L10
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = int32(1)
	v73 = F___pthread_mutex_unlock(m, int32(27567372))
	mBase = m.M
	v74 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v74
	v80 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v58, v74, v74, v40, v13+int32(12))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L21
	}
L15:
	;
	v62 = v49 + int32(8)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v63 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v68 = v49 + int32(16)
	if v68 != v50 {
		v49 = v68
		goto L12
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	goto L10
L20:
	;
	v346 = F___pthread_mutex_lock(m, int32(27567372))
	mBase = m.M
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	if v348 == v350 {
		v368 = v348
		goto L94
	} else {
		goto L95
	}
L21:
	;
	if v80 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v84 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v113 = m.G0
	v115 = v113 - int32(16)
	m.G0 = v115
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 8))) = int64(0)
	v120 = int64(1000000000)
	v123 = F___wasi_clock_time_get(m, int32(0), v120, v115+int32(8))
	mBase = m.M
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 8)))
	v126 = base.I64_div_u_s(v124, v120)
	goto L35
L24:
	;
	v106 = base.AtomicRmwSub32(m, v80, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v40, v102)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L32
	}
L25:
	;
	v102 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 38, 1))))
	if v88&int32(128) != 0 {
		v102 = v84
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 49, 1))))
	if v91&int32(8) != 0 {
		v102 = v84
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 28, 4)))
	if v94 == int32(0) {
		v102 = v84
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v94, int32(92), 4)))))
	if base.Ui32(v98) < base.Ui32(int32(1073741824)) {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v102 = v101
	goto L24
L32:
	;
	goto L20
L33:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 208, 8)))
	goto L37
L35:
	;
	goto L36
L36:
	;
	m.G0 = v115 + int32(16)
	goto L33
L37:
	;
	v135 = base.F64_ge(base.F64_convert_i64_s(v126-v131), float64(10))
	if v135 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v137 = F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t(m, int32(0), v80)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L41
	}
L39:
	;
	v141 = int32(1)
	goto L40
L40:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v145 = base.AtomicRmwSub32(m, v80, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v40, v142)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L4
	} else {
		goto L42
	}
L41:
	;
	v141 = base.B2i32(v137 == int32(9))
	goto L40
L42:
	;
	v149 = F___pthread_mutex_lock(m, int32(27567372))
	mBase = m.M
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	if v151 == v153 {
		v171 = v151
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v171 == v153 {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v156 = v151
	goto L45
L45:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 8)))
	if v165 == v58 {
		v171 = v156
		goto L43
	} else {
		goto L47
	}
L46:
	;
	v171 = v168
	goto L43
L47:
	;
	v168 = v156 + int32(16)
	if v168 != v153 {
		v156 = v168
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L4
	} else {
		goto L93
	}
L50:
	;
	v340 = F___pthread_mutex_unlock(m, int32(27567372))
	mBase = m.M
	if v135 != 0 {
		goto L8
	} else {
		goto L92
	}
L51:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4)))
	if v181 == int32(2) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = int32(3)
	v186 = int32(27567400)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567400, 0, 4)))
	if v188 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	v213 = v171 + int32(16)
	v214 = v153 - v213
	if v153 == v213 {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	goto L50
L56:
	;
	v192 = F___private_cond_signal(m, v186, int32(-1))
	mBase = m.M
	goto L55
L57:
	;
	goto L58
L58:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567400, 12, 4)))
	if v193 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v195 = int32(27567408)
	goto L62
L60:
	;
	goto L61
L61:
	;
	goto L55
L62:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567408, 0, 4)))
	v202 = base.AtomicRmwCmpxchg32(m, v195, int32(0), v198, v198+int32(1))
	if v198 != v202 {
		goto L62
	} else {
		goto L64
	}
L63:
	;
	F___wasilibc_futex_wake_wasix(m, v195, int32(2147483647))
	mBase = m.M
	goto L61
L64:
	;
	goto L63
L65:
	;
	v220 = v171 + v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4))) = v220
	if v141 == int32(0) {
		goto L50
	} else {
		goto L68
	}
L66:
	;
	if v214 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	base.MemoryCopy(m, v171, v213, v214)
	goto L65
L68:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567368, 0, 4)))
	if base.Ui32(v220) < base.Ui32(v225) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4))) = v321
	goto L50
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = v58
	v321 = v220 + int32(16)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v234 = v220 - v233
	v238 = v234>>(uint(int32(4))%32) + int32(1)
	if base.Ui32(int32(268435456)) <= base.Ui32(v238) {
		goto L49
	} else {
		goto L73
	}
L73:
	;
	v242 = v225 - v233
	v244 = v242 >> (uint(int32(3)) % 32)
	if base.Ui32(v238) < base.Ui32(v244) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v246 = v244
	goto L76
L75:
	;
	v246 = v238
	goto L76
L76:
	;
	if base.Ui32(int32(2147483632)) <= base.Ui32(v242) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v249 = int32(268435455)
	goto L79
L78:
	;
	v249 = v246
	goto L79
L79:
	;
	v250 = F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L4
	} else {
		goto L80
	}
L80:
	;
	v252 = v250 + v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 8))) = v58
	v260 = v252 + int32(16)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	v266 = v252 + (v262 - v264)
	if v264 != v262 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v269 = v262
	v270 = v266
	goto L84
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567368, 0, 4))) = v250 + v249<<(uint(int32(4))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4))) = v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4))) = v266
	if v262 == int32(0) {
		v321 = v260
		goto L69
	} else {
		goto L87
	}
L84:
	;
	v278 = int32(0)
	base.Simd_p_fx0(m, v269, v270)
	v282 = int32(16)
	v285 = v269 + v282
	if v285 != v264 {
		v269 = v285
		v270 = v270 + v282
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L83
L86:
	;
	goto L85
L87:
	;
	if v262 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v321 = v260
	goto L69
L89:
	;
	F_dlfree(m, v262)
	mBase = m.M
	goto L88
L90:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v308 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v312 = F_malloc_usable_size(m, v262)
	mBase = m.M
	v315 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v312))
	goto L89
L92:
	;
	goto L7
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	if v368 == v350 {
		v421 = v350
		goto L100
	} else {
		goto L101
	}
L95:
	;
	v353 = v348
	goto L96
L96:
	;
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 8)))
	if v362 == v58 {
		v368 = v353
		goto L94
	} else {
		goto L98
	}
L97:
	;
	v368 = v365
	goto L94
L98:
	;
	v365 = v353 + int32(16)
	if v365 != v350 {
		v353 = v365
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	if v425 != v421 {
		v49 = v425
		v50 = v421
		goto L12
	} else {
		goto L118
	}
L101:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4)))
	if v378 == int32(1) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v382 = v368 + int32(16)
	v383 = v350 - v382
	if v350 == v382 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 8, 4))) = int32(3)
	v393 = int32(27567400)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567400, 0, 4)))
	if v395 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v389 = v368 + v383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4))) = v389
	v421 = v389
	goto L100
L106:
	;
	if v383 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	base.MemoryCopy(m, v368, v382, v383)
	goto L105
L108:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	v421 = v420
	goto L100
L109:
	;
	v399 = F___private_cond_signal(m, v393, int32(-1))
	mBase = m.M
	goto L108
L110:
	;
	goto L111
L111:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567400, 12, 4)))
	if v400 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v402 = int32(27567408)
	goto L115
L113:
	;
	goto L114
L114:
	;
	goto L108
L115:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567408, 0, 4)))
	v409 = base.AtomicRmwCmpxchg32(m, v402, int32(0), v405, v405+int32(1))
	if v405 != v409 {
		goto L115
	} else {
		goto L117
	}
L116:
	;
	F___wasilibc_futex_wake_wasix(m, v402, int32(2147483647))
	mBase = m.M
	goto L114
L117:
	;
	goto L116
L118:
	;
	goto L13
L119:
	;
	v454 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+int32(372))), 0, 4))) = int32(0)
	goto L120
L120:
	;
	v458 = int32(27567372)
	v459 = F___pthread_mutex_lock(m, v458)
	mBase = m.M
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567364, 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567360, 0, 4)))
	v465 = F___pthread_mutex_unlock(m, v458)
	mBase = m.M
	if v461 == v463 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	m.G0 = v13 + int32(16)
	return
L122:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567452, 0, 4)))
	if v468 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	m.T0[v474].(func(*base.Module, int32, int32, int32))(m, v468, int32(10000), int32(0))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L4
	} else {
		goto L124
	}
L124:
	;
	goto L121
}
func F__ZL15join_read_firstP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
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
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v78 int32
	_ = v78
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v197 float32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 float64
	_ = v261
	var v262 int64
	_ = v262
	var v263 int32
	_ = v263
	var v264 float32
	_ = v264
	var v265 float64
	_ = v265
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 float32
	_ = v366
	var v367 float32
	_ = v367
	var v369 float32
	_ = v369
	var v371 float64
	_ = v371
	var v372 float64
	_ = v372
	var v374 float64
	_ = v374
	var v376 int64
	_ = v376
	var v379 float64
	_ = v379
	var v380 int64
	_ = v380
	var v381 int64
	_ = v381
	var v383 float64
	_ = v383
	var v384 float64
	_ = v384
	var v386 float64
	_ = v386
	var v387 float64
	_ = v387
	var v391 float64
	_ = v391
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int64
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int64
	_ = v424
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v449 int32
	_ = v449
	var v450 int64
	_ = v450
	var v456 int32
	_ = v456
	var v474 int32
	_ = v474
	var v475 int64
	_ = v475
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v511 int32
	_ = v511
	var v514 int64
	_ = v514
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	v2 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 472, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v17
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 644, 4)))
	if base.Ui32(v23) <= base.Ui32(v21) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	switch v601 - int32(120) {
	case 0, 17:
		goto L141
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L142
	default:
		goto L143
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(11414)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 208, 8)))
	v32 = int32(126)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = F__ZN5TABLE12hlindex_openEj(m, v33, v21)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(11415)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 404, 4)))
	if v582 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L5:
	;
	v601 = v566
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v34 != 0 {
		v566 = v32
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v38 = F__ZN5TABLE12hlindex_lockEj(m, v33)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v38 != 0 {
		v566 = v32
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 644, 4)))
	v43 = m.G0
	v45 = v43 - int32(144)
	m.G0 = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 156, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 396, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 120, 4))) = int32(18519724)
	v55, v55__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v45, int32(124), v55, v55__h)
	v58 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 2))) = uint16(v58)
	goto L14
L12:
	;
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 1))))
	if v546 == int32(1) {
		goto L124
	} else {
		goto L125
	}
L13:
	;
	goto L119
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 396, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L16
	} else {
		goto L19
	}
L15:
	;
	v495 = v431
	goto L13
L16:
	;
	v474 = int32(m.ExcTag)
	v475 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 1))))
	if v478 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L17:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 148, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v101, v45+int32(120))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L27
	}
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 396, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v83)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L16
	} else {
		goto L24
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	if v68 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 284, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	if v74 == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v100 = v78 + int32(4)
	goto L17
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 112, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 284, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v100 = v98
	goto L17
L27:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 640, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, int32) int32)(m, v110, int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v116 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 352, 4))) = v116
	if v114 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v120 = v116
	goto L31
L30:
	;
	v120 = int32(2)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 404, 4))) = v120
	if v114 != 0 {
		v532 = v114
		goto L12
	} else {
		goto L32
	}
L32:
	;
	v125 = F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m, v45+int32(116), v33, int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L16
	} else {
		goto L33
	}
L33:
	;
	v127 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 1))) = uint8(v127)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 108, 4))) = v33
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 104, 4))) = v130
	if v125 != 0 {
		v495 = v125
		goto L13
	} else {
		goto L34
	}
L34:
	;
	goto L35
L35:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v133 = int64(10000)
	if base.Ui64(v133) <= base.Ui64(v31) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L15
L37:
	;
	v449 = int32(m.ExcTag)
	v450 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v45+int32(104))
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L16
	} else {
		goto L110
	}
L38:
	;
	v136 = v133
	goto L40
L39:
	;
	v136 = v31
	goto L40
L40:
	;
	v137 = base.I32_wrap_i64(v136)
	v141 = v137<<(uint(int32(2))%32) + int32(28)
	v142 = F_alloc_root(m, v132, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 96, 4))) = v142
	v146 = v141 & int32(131040)
	if v146 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryFill(m, v142, int32(0), v146)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 468, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 100, 4))) = int32(1)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 464, 4)))
	if v106 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v226 = F_alloc_root(m, v221, v210<<(uint(int32(1))%32)+int32(12))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L37
	} else {
		goto L63
	}
L46:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 132, 4)))
	if v159 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	if v153 != v156 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 460, 4)))
	v210 = v158
	v212 = v106
	goto L45
L49:
	;
	v162 = base.B2i32(base.Ui32(v153) <= base.Ui32(v159))
	goto L51
L50:
	;
	v162 = int32(0)
	goto L51
L51:
	;
	if v162 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v168 = v153
	goto L54
L53:
	;
	v165 = F__ZN13Binary_string10real_allocEm(m, v45+int32(124), v153)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L37
	} else {
		goto L55
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 128, 4))) = v168
	v171 = v45 + int32(120)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 460, 4)))
	if v172 == int32(0) {
		v210 = v2
		v212 = v171
		goto L45
	} else {
		goto L56
	}
L55:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 464, 4)))
	v168 = v167
	goto L54
L56:
	;
	v175 = int32(0)
	v179 = v175
	v180 = v175
	goto L57
L57:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 124, 4)))
	if v180 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v210 = v203
	v212 = v171
	goto L45
L59:
	;
	v197 = float32(0)
	goto L61
L60:
	;
	v197 = float32(1)
	goto L61
L61:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v179)), 0, 4))) = v197
	v202 = v180 + int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 460, 4)))
	if base.Ui32(v202) < base.Ui32(v203) {
		v179 = v179 + int32(4)
		v180 = v202
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	v229 = F__ZN7FVector6createEPK11MHNSW_SharePvPKv(m, v130, v226, v228)
	mBase = m.M
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 640, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int32) int32)(m, v230, int32(0))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L37
	} else {
		goto L64
	}
L64:
	;
	v236 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 352, 4))) = v236
	if v234 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v240 = v236
	goto L67
L66:
	;
	v240 = int32(2)
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 404, 4))) = v240
	if v234 != 0 {
		v495 = v234
		goto L13
	} else {
		goto L68
	}
L68:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v47
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 12, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 8))) = int64(4603579539098121011)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = v244
	v248, v248__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v45, int32(32), v248, v248__h)
	base.Simd_p_v128_store(m, v45, int32(48), v248, v248__h)
	base.Simd_p_v128_store(m, v45, int32(64), v248, v248__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v130
	v259 = v130 + int32(4)
	v260 = F___pthread_mutex_lock(m, v259)
	mBase = m.M
	v261 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 328, 8)))
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 312, 8)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 308, 4)))
	v264 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 304, 4)))
	v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 296, 8)))
	v266 = F___pthread_mutex_unlock(m, v259)
	mBase = m.M
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = v264
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 8))) = v265
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 8))) = base.F64_div(base.F64_convert_i32_u(v263), float64(1.3))
	v274 = v45 + int32(24)
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 488, 1))))
	if v276 != int32(1) {
		v290 = int32(0)
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v290
	v294 = v244
	goto L75
L70:
	;
	if base.Ui64(v262) < base.Ui64(int64(10001)) {
		v290 = int32(1)
		goto L69
	} else {
		goto L71
	}
L71:
	;
	if base.F64_lt(base.F64_sqrt(base.F64_div(v261, base.F64_convert_i64_u(v262))), float64(0.05)) != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v289 = int32(2)
	goto L74
L73:
	;
	v289 = int32(0)
	goto L74
L74:
	;
	v290 = v289
	goto L69
L75:
	;
	if int32(0) < v294 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v338 = F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m, v45+int32(8), v229, float32(-1), v137, v45+int32(96), int32(0))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L37
	} else {
		goto L85
	}
L77:
	;
	v317 = F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m, v45+int32(8), v229, float32(-1), int32(1), v45+int32(96), int32(0))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L37
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	goto L76
L80:
	;
	if v317 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 352, 4))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 404, 4))) = v320
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 644, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32) int32)(m, v319)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L37
	} else {
		goto L84
	}
L82:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v330 = v328 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = v330
	v294 = v330
	goto L75
L84:
	;
	v495 = v317
	goto L13
L85:
	;
	if v338 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v341 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 352, 4))) = v341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 404, 4))) = v341
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 644, 4)))
	v347 = m.T0[v346].(func(*base.Module, int32) int32)(m, v340)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L37
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v360 = v130 + int32(4)
	v361 = F___pthread_mutex_lock(m, v360)
	mBase = m.M
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 308, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 308, 4))) = v362 + v363
	v366 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 8, 4)))
	v367 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 304, 4)))
	if base.F32_gt(v366, v367) != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	v495 = v338
	goto L13
L90:
	;
	goto L100
L91:
	;
	v369 = v366
	goto L93
L92:
	;
	v369 = v367
	goto L93
L93:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 304, 4))) = v369
	v371 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 8)))
	v372 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 296, 8)))
	if base.F64_gt(v371, v372) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v374 = v371
	goto L96
L95:
	;
	v374 = v372
	goto L96
L96:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 296, 8))) = v374
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 16, 8)))
	if v376 != int64(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v379 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 24, 8)))
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 312, 8)))
	v381 = v380 + v376
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 312, 8))) = v381
	v383 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 320, 8)))
	v384 = base.F64_sub(v379, v383)
	v386 = base.F64_div(v384, base.F64_convert_i64_u(v381))
	v387 = base.F64_convert_i64_u(v376)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 320, 8))) = base.F64_add(base.F64_mul(v386, v387), v383)
	v391 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 328, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 328, 8))) = base.F64_add(v391, base.F64_mul(base.F64_mul(base.F64_mul(v384, v386), base.F64_convert_i64_u(v380)), v387))
	goto L99
L98:
	;
	goto L99
L99:
	;
	v404 = F___pthread_mutex_unlock(m, v360)
	mBase = m.M
	goto L90
L100:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4)))
	v407 = F_alloc_root(m, v405, int32(40))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v407 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L37
	} else {
		goto L104
	}
L103:
	;
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4, 8))) = v415
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 16, 4)))
	v420 = m.T0[v419].(func(*base.Module, int32, int32) int32)(m, v130, int32(0))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L37
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 160, 4))) = v407
	v431 = F__Z15mhnsw_read_nextP5TABLE(m, v33)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L37
	} else {
		goto L109
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 12, 4))) = v420
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 8))) = int64(-4683743612465315840)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 24, 8))) = v424
	goto L107
L109:
	;
	goto L36
L110:
	;
	{
		m.ExcTag = uint32(v449)
		m.ExcVals[0] = uint64(v450)
		m.ExcPending = 1
	}
	goto L16
L111:
	;
	v481 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 1))) = uint8(v481)
	goto L114
L112:
	;
	goto L113
L113:
	;
	{
		m.ExcTag = uint32(v474)
		m.ExcVals[0] = uint64(v475)
		m.ExcPending = 1
	}
	goto L6
L114:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 124, 4)))
	F_my_free(m, v483)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L113
L116:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L6
	} else {
		goto L118
	}
L117:
	;
	goto L115
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(4))), 0, 4)))
	v514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(16))), 0, 8)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 12, 4)))
	m.T0[v521].(func(*base.Module, int32, int32, int32))(m, v130, base.B2i32(v514&int64(281474976710657) == int64(0)), v519)
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v532 = v495
	goto L12
L121:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L6
	} else {
		goto L123
	}
L122:
	;
	goto L120
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	v549 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 140, 1))) = uint8(v549)
	goto L127
L125:
	;
	goto L126
L126:
	;
	m.G0 = v45 + int32(144)
	v566 = v532
	goto L5
L127:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 124, 4)))
	F_my_free(m, v551)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L126
L129:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L6
	} else {
		goto L131
	}
L130:
	;
	goto L128
L131:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L132:
	;
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 1))))
	v586 = F__ZN7handler13ha_index_initEjb(m, v581, v21, v585)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L6
	} else {
		goto L135
	}
L133:
	;
	v590 = v581
	goto L134
L134:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 24, 4)))
	v593 = m.T0[v592].(func(*base.Module, int32) int32)(m, v590)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L6
	} else {
		goto L137
	}
L135:
	;
	if v586 != 0 {
		v601 = v586
		goto L1
	} else {
		goto L136
	}
L136:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v590 = v588
	goto L134
L137:
	;
	if v593 != 0 {
		v601 = v593
		goto L1
	} else {
		goto L138
	}
L138:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 36, 4)))
	v598 = F__ZN7handler14ha_index_firstEPh(m, v596, v597)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L6
	} else {
		goto L139
	}
L139:
	;
	v601 = v598
	goto L1
L140:
	;
	return v623
L141:
	;
	v623 = int32(-1)
	goto L140
L142:
	;
	v620 = F__Z12report_errorP5TABLEi(m, v17, v601)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L6
	} else {
		goto L145
	}
L143:
	;
	if v601 == int32(0) {
		v623 = v601
		goto L140
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	goto L141
}
func F__ZL15read_rand_seed2P3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4))))
	return v2
}
func F__ZL15resize_keycacheP3THDP12st_key_cachely(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l2)), 0, 8))) = l3
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v7)
	v10 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v11 = F__Z19ha_resize_key_cacheP12st_key_cache(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		v17 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v17)
		return base.B2i32(v11 != v17)
	}
}
func F__ZL15spike_connectedP6st_vio(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	return base.B2i32(v2 == int32(1))
}
