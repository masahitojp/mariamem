package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Table_map_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16753004)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 4)))
	F_my_free(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
		F_my_free(m, v10)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
			F_my_free(m, v13)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4))) = int32(0)
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
				if v26 == int32(1) {
					v29 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))) = uint8(v29)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					F_my_free(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v42 == int32(0) {
							return l0
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
							if v45&int32(1) == int32(0) {
								return l0
							} else {
								F_my_free(m, v42)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									m.ExcPending = 0
									m.G0 = v4
									F__ZSt9terminatev(m)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return l0
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16752116)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v42 == int32(0) {
						return l0
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
						if v45&int32(1) == int32(0) {
							return l0
						} else {
							F_my_free(m, v42)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return l0
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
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
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v264 int32
	_ = v264
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int64
	_ = v321
	var v323 int64
	_ = v323
	var v326 int64
	_ = v326
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v400 int32
	_ = v400
	v7 = int32(0)
	if l1&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = l0 + l2<<(uint(int32(2))%32)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	if l1&int32(2) != 0 {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = l5
	v91 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4))) = v83 + v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 164, 4))) = l2
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))))
	v97 = v95 | v91
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))) = uint8(v97)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if v99 != 0 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v83 = v7
	v85 = v16
	goto L4
L6:
	;
	goto L7
L7:
	;
	if l3 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v42 = v7
	v43 = v17
	v44 = v16
	goto L15
L9:
	;
	goto L8
L10:
	;
	goto L11
L11:
	;
	v26 = v7
	v27 = v17
	goto L12
L12:
	;
	v32 = v26 + int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v33 != 0 {
		v26 = v32
		v27 = v33
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v83 = v32
	v85 = v27 + int32(8)
	goto L4
L14:
	;
	goto L13
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v51 = int64(32)
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 8)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v48, base.I32_wrap_i64(v49), base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(v51)%64))), base.I32_wrap_i64(v54), base.I32_wrap_i64(int64(base.Ui64(v54)>>(uint(v51)%64))), int32(0))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if l3 != int32(1) {
		v83 = v42
		v85 = v44
		goto L4
	} else {
		goto L23
	}
L17:
	;
	return
L18:
	;
	if v62 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v65 = v42 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v68 = v66 + int32(8)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	if v69 != 0 {
		v42 = v65
		v43 = v69
		v44 = v68
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L16
L22:
	;
	v83 = v65
	v85 = v68
	goto L4
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v83 = v42 + int32(1)
	v85 = v74 + int32(8)
	goto L4
L24:
	;
	v108 = v83 + int32(2)
	v109 = v99
	goto L27
L25:
	;
	goto L26
L26:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v128 + int32(1)
	goto L3
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 168, 4))) = v108
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	if v116 != 0 {
		v108 = v108 + int32(1)
		v109 = v116
		goto L27
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	goto L28
L30:
	;
	v147 = l0 + l2<<(uint(int32(2))%32)
	v149 = v147 + int32(8)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
	if v150 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	if l1&int32(4) != 0 {
		goto L58
	} else {
		goto L59
	}
L33:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 172, 4))) = v219 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 164, 4))) = l2
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))))
	v233 = v231 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))) = uint8(v233)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v235 != 0 {
		goto L52
	} else {
		goto L53
	}
L34:
	;
	v219 = int32(0)
	v221 = v149
	goto L33
L35:
	;
	goto L36
L36:
	;
	if l3 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v178 = int32(0)
	v179 = v150
	v180 = v149
	goto L44
L38:
	;
	goto L37
L39:
	;
	goto L40
L40:
	;
	v162 = int32(0)
	v163 = v150
	goto L41
L41:
	;
	v168 = v162 + int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 4)))
	if v169 != 0 {
		v162 = v168
		v163 = v169
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v219 = v168
	v221 = v163 + int32(12)
	goto L33
L43:
	;
	goto L42
L44:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v187 = int64(32)
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 8)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 108, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v184, base.I32_wrap_i64(v185), base.I32_wrap_i64(int64(base.Ui64(v185)>>(uint(v187)%64))), base.I32_wrap_i64(v190), base.I32_wrap_i64(int64(base.Ui64(v190)>>(uint(v187)%64))), int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L17
	} else {
		goto L46
	}
L45:
	;
	if l3 != int32(1) {
		v219 = v178
		v221 = v180
		goto L33
	} else {
		goto L51
	}
L46:
	;
	if v198 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v201 = v178 + int32(1)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v204 = v202 + int32(12)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
	if v205 != 0 {
		v178 = v201
		v179 = v205
		v180 = v204
		goto L44
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L45
L50:
	;
	v219 = v201
	v221 = v204
	goto L33
L51:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v219 = v178 + int32(1)
	v221 = v210 + int32(12)
	goto L33
L52:
	;
	v244 = v219 + int32(2)
	v245 = v235
	goto L55
L53:
	;
	goto L54
L54:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v264 + int32(1)
	goto L32
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 172, 4))) = v244
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	if v252 != 0 {
		v244 = v244 + int32(1)
		v245 = v252
		goto L55
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	goto L56
L58:
	;
	v283 = l0 + l2<<(uint(int32(2))%32)
	v285 = v283 + int32(16)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
	if v286 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	return
L61:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 176, 4))) = v355 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 164, 4))) = l2
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))))
	v369 = v367 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 1))) = uint8(v369)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v371 != 0 {
		goto L80
	} else {
		goto L81
	}
L62:
	;
	v355 = int32(0)
	v357 = v285
	goto L61
L63:
	;
	goto L64
L64:
	;
	if l3 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v314 = int32(0)
	v315 = v286
	v316 = v285
	goto L72
L66:
	;
	goto L65
L67:
	;
	goto L68
L68:
	;
	v298 = int32(0)
	v299 = v286
	goto L69
L69:
	;
	v304 = v298 + int32(1)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 4)))
	if v305 != 0 {
		v298 = v304
		v299 = v305
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v355 = v304
	v357 = v299 + int32(16)
	goto L61
L71:
	;
	goto L70
L72:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v323 = int64(32)
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 20, 8)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 108, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	v334 = m.T0[v333].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v320, base.I32_wrap_i64(v321), base.I32_wrap_i64(int64(base.Ui64(v321)>>(uint(v323)%64))), base.I32_wrap_i64(v326), base.I32_wrap_i64(int64(base.Ui64(v326)>>(uint(v323)%64))), int32(0))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L17
	} else {
		goto L74
	}
L73:
	;
	if l3 != int32(1) {
		v355 = v314
		v357 = v316
		goto L61
	} else {
		goto L79
	}
L74:
	;
	if v334 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v337 = v314 + int32(1)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v340 = v338 + int32(16)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 4)))
	if v341 != 0 {
		v314 = v337
		v315 = v341
		v316 = v340
		goto L72
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	goto L73
L78:
	;
	v355 = v337
	v357 = v340
	goto L61
L79:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v355 = v314 + int32(1)
	v357 = v346 + int32(16)
	goto L61
L80:
	;
	v380 = v355 + int32(2)
	v381 = v371
	goto L83
L81:
	;
	goto L82
L82:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v400 + int32(1)
	goto L60
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 176, 4))) = v380
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 16, 4)))
	if v388 != 0 {
		v380 = v380 + int32(1)
		v381 = v388
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	goto L84
}
func F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v112 int32
	_ = v112
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v182 int32
	_ = v182
	v14 = m.G0
	v16 = v14 - int32(512)
	m.G0 = v16
	if l4 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 1))))
		if v21 == int32(1) {
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			F_my_free(m, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v18
				v38 = int32(1)
				v40 = F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m, l0, l3, v38)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(0) {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1440, 4)))
						F_my_message(m, int32(1360), v47, int32(0))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							v182 = v38
							m.G0 = v16 + int32(512)
							return v182
						}
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
						F__ZN7sp_head7destroyEPS_(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if l5 != 0 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
								if l4 != 0 {
									v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v62
								} else {
								}
								v64 = m.G0
								v66 = v64 - int32(784)
								m.G0 = v66
								v70 = l2 + int32(20)
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
								v73 = l2 + int32(28)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842688, 0, 4)))
								v78 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v66, int32(512), v71, v74, v76, int32(0))
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									v83 = F_my_stat(m, v66, v66+int32(520), int32(2064))
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 568, 8)))
										base.MemoryFill(m, v66+int32(680), int32(0), int32(104))
										if v83 != 0 {
											v92 = v85
										} else {
											v92 = int64(0)
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 752, 8))) = v92
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 776, 4))) = int32(10)
										v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 688, 8))) = v96
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 664, 8))) = v98
										v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 672, 8))) = v100
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
										v105 = int64(32)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500968, 0, 4)))
										if base.Ui32(v102) <= base.Ui32(v104-(base.I32_wrap_i64(int64(base.Ui64(v100)>>(uint(v105)%64)))+(base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v105)%64)))+(v112+base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(v105)%64))))))-int32(24)) {
											v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 712, 8))) = v123
										} else {
										}
										v127 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, l5, v66+int32(664))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											m.G0 = v66 + int32(784)
											if v127 != 0 {
												v182 = int32(1)
												m.G0 = v16 + int32(512)
												return v182
											} else {
												v140 = l2 + int32(28)
												v142 = l2 + int32(20)
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
												if v143 == int32(0) {
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
													v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
													v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
													mBase = m.M
													v152 = m.ExcPending
													if v152 != 0 {
														return int32(0)
													} else {
														v154 = F_my_delete(m, v16, int32(16))
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															if v154 == int32(0) {
																v160 = int32(0)
																v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
																v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
																mBase = m.M
																v167 = m.ExcPending
																if v167 != 0 {
																	return int32(0)
																} else {
																	v169 = F_my_delete(m, v16, int32(16))
																	mBase = m.M
																	v170 = m.ExcPending
																	if v170 != 0 {
																		return int32(0)
																	} else {
																		if v169 == int32(0) {
																			v182 = v160
																		} else {
																			v182 = int32(1)
																		}
																		m.G0 = v16 + int32(512)
																		return v182
																	}
																}
															} else {
																v182 = int32(1)
																m.G0 = v16 + int32(512)
																return v182
															}
														}
													}
												} else {
													v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														return int32(0)
													} else {
														if v158 != 0 {
															v182 = int32(1)
															m.G0 = v16 + int32(512)
															return v182
														} else {
															v160 = int32(0)
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
															mBase = m.M
															v167 = m.ExcPending
															if v167 != 0 {
																return int32(0)
															} else {
																v169 = F_my_delete(m, v16, int32(16))
																mBase = m.M
																v170 = m.ExcPending
																if v170 != 0 {
																	return int32(0)
																} else {
																	if v169 == int32(0) {
																		v182 = v160
																	} else {
																		v182 = int32(1)
																	}
																	m.G0 = v16 + int32(512)
																	return v182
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
								v140 = l2 + int32(28)
								v142 = l2 + int32(20)
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
								if v143 == int32(0) {
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
									v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
									mBase = m.M
									v152 = m.ExcPending
									if v152 != 0 {
										return int32(0)
									} else {
										v154 = F_my_delete(m, v16, int32(16))
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											return int32(0)
										} else {
											if v154 == int32(0) {
												v160 = int32(0)
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int32(0)
												} else {
													v169 = F_my_delete(m, v16, int32(16))
													mBase = m.M
													v170 = m.ExcPending
													if v170 != 0 {
														return int32(0)
													} else {
														if v169 == int32(0) {
															v182 = v160
														} else {
															v182 = int32(1)
														}
														m.G0 = v16 + int32(512)
														return v182
													}
												}
											} else {
												v182 = int32(1)
												m.G0 = v16 + int32(512)
												return v182
											}
										}
									}
								} else {
									v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
									mBase = m.M
									v159 = m.ExcPending
									if v159 != 0 {
										return int32(0)
									} else {
										if v158 != 0 {
											v182 = int32(1)
											m.G0 = v16 + int32(512)
											return v182
										} else {
											v160 = int32(0)
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												v169 = F_my_delete(m, v16, int32(16))
												mBase = m.M
												v170 = m.ExcPending
												if v170 != 0 {
													return int32(0)
												} else {
													if v169 == int32(0) {
														v182 = v160
													} else {
														v182 = int32(1)
													}
													m.G0 = v16 + int32(512)
													return v182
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v18
			v38 = int32(1)
			v40 = F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m, l0, l3, v38)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v40 == int32(0) {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1440, 4)))
					F_my_message(m, int32(1360), v47, int32(0))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v182 = v38
						m.G0 = v16 + int32(512)
						return v182
					}
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
					F__ZN7sp_head7destroyEPS_(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l5 != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
							if l4 != 0 {
								v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v62
							} else {
							}
							v64 = m.G0
							v66 = v64 - int32(784)
							m.G0 = v66
							v70 = l2 + int32(20)
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
							v73 = l2 + int32(28)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842688, 0, 4)))
							v78 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v66, int32(512), v71, v74, v76, int32(0))
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								v83 = F_my_stat(m, v66, v66+int32(520), int32(2064))
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 568, 8)))
									base.MemoryFill(m, v66+int32(680), int32(0), int32(104))
									if v83 != 0 {
										v92 = v85
									} else {
										v92 = int64(0)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 752, 8))) = v92
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 776, 4))) = int32(10)
									v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 688, 8))) = v96
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 664, 8))) = v98
									v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 672, 8))) = v100
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
									v105 = int64(32)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500968, 0, 4)))
									if base.Ui32(v102) <= base.Ui32(v104-(base.I32_wrap_i64(int64(base.Ui64(v100)>>(uint(v105)%64)))+(base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v105)%64)))+(v112+base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(v105)%64))))))-int32(24)) {
										v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 712, 8))) = v123
									} else {
									}
									v127 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, l5, v66+int32(664))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										m.G0 = v66 + int32(784)
										if v127 != 0 {
											v182 = int32(1)
											m.G0 = v16 + int32(512)
											return v182
										} else {
											v140 = l2 + int32(28)
											v142 = l2 + int32(20)
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
											if v143 == int32(0) {
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
												v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
												mBase = m.M
												v152 = m.ExcPending
												if v152 != 0 {
													return int32(0)
												} else {
													v154 = F_my_delete(m, v16, int32(16))
													mBase = m.M
													v155 = m.ExcPending
													if v155 != 0 {
														return int32(0)
													} else {
														if v154 == int32(0) {
															v160 = int32(0)
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
															mBase = m.M
															v167 = m.ExcPending
															if v167 != 0 {
																return int32(0)
															} else {
																v169 = F_my_delete(m, v16, int32(16))
																mBase = m.M
																v170 = m.ExcPending
																if v170 != 0 {
																	return int32(0)
																} else {
																	if v169 == int32(0) {
																		v182 = v160
																	} else {
																		v182 = int32(1)
																	}
																	m.G0 = v16 + int32(512)
																	return v182
																}
															}
														} else {
															v182 = int32(1)
															m.G0 = v16 + int32(512)
															return v182
														}
													}
												}
											} else {
												v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
												mBase = m.M
												v159 = m.ExcPending
												if v159 != 0 {
													return int32(0)
												} else {
													if v158 != 0 {
														v182 = int32(1)
														m.G0 = v16 + int32(512)
														return v182
													} else {
														v160 = int32(0)
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
														mBase = m.M
														v167 = m.ExcPending
														if v167 != 0 {
															return int32(0)
														} else {
															v169 = F_my_delete(m, v16, int32(16))
															mBase = m.M
															v170 = m.ExcPending
															if v170 != 0 {
																return int32(0)
															} else {
																if v169 == int32(0) {
																	v182 = v160
																} else {
																	v182 = int32(1)
																}
																m.G0 = v16 + int32(512)
																return v182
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
							v140 = l2 + int32(28)
							v142 = l2 + int32(20)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
							if v143 == int32(0) {
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
								v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
								mBase = m.M
								v152 = m.ExcPending
								if v152 != 0 {
									return int32(0)
								} else {
									v154 = F_my_delete(m, v16, int32(16))
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return int32(0)
									} else {
										if v154 == int32(0) {
											v160 = int32(0)
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
											mBase = m.M
											v167 = m.ExcPending
											if v167 != 0 {
												return int32(0)
											} else {
												v169 = F_my_delete(m, v16, int32(16))
												mBase = m.M
												v170 = m.ExcPending
												if v170 != 0 {
													return int32(0)
												} else {
													if v169 == int32(0) {
														v182 = v160
													} else {
														v182 = int32(1)
													}
													m.G0 = v16 + int32(512)
													return v182
												}
											}
										} else {
											v182 = int32(1)
											m.G0 = v16 + int32(512)
											return v182
										}
									}
								}
							} else {
								v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
								mBase = m.M
								v159 = m.ExcPending
								if v159 != 0 {
									return int32(0)
								} else {
									if v158 != 0 {
										v182 = int32(1)
										m.G0 = v16 + int32(512)
										return v182
									} else {
										v160 = int32(0)
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = F_my_delete(m, v16, int32(16))
											mBase = m.M
											v170 = m.ExcPending
											if v170 != 0 {
												return int32(0)
											} else {
												if v169 == int32(0) {
													v182 = v160
												} else {
													v182 = int32(1)
												}
												m.G0 = v16 + int32(512)
												return v182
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
		v38 = int32(1)
		v40 = F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m, l0, l3, v38)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			if v40 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1440, 4)))
				F_my_message(m, int32(1360), v47, int32(0))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v182 = v38
					m.G0 = v16 + int32(512)
					return v182
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
				F__ZN7sp_head7destroyEPS_(m, v51)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					m.ExcPending = 0
					m.G0 = v16
					F__ZSt9terminatev(m)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l5 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
						if l4 != 0 {
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v62
						} else {
						}
						v64 = m.G0
						v66 = v64 - int32(784)
						m.G0 = v66
						v70 = l2 + int32(20)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						v73 = l2 + int32(28)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842688, 0, 4)))
						v78 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v66, int32(512), v71, v74, v76, int32(0))
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v83 = F_my_stat(m, v66, v66+int32(520), int32(2064))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 568, 8)))
								base.MemoryFill(m, v66+int32(680), int32(0), int32(104))
								if v83 != 0 {
									v92 = v85
								} else {
									v92 = int64(0)
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 752, 8))) = v92
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 776, 4))) = int32(10)
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 688, 8))) = v96
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 664, 8))) = v98
								v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 672, 8))) = v100
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
								v105 = int64(32)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500968, 0, 4)))
								if base.Ui32(v102) <= base.Ui32(v104-(base.I32_wrap_i64(int64(base.Ui64(v100)>>(uint(v105)%64)))+(base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v105)%64)))+(v112+base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(v105)%64))))))-int32(24)) {
									v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 712, 8))) = v123
								} else {
								}
								v127 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, l5, v66+int32(664))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									m.G0 = v66 + int32(784)
									if v127 != 0 {
										v182 = int32(1)
										m.G0 = v16 + int32(512)
										return v182
									} else {
										v140 = l2 + int32(28)
										v142 = l2 + int32(20)
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
										if v143 == int32(0) {
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
											v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
											mBase = m.M
											v152 = m.ExcPending
											if v152 != 0 {
												return int32(0)
											} else {
												v154 = F_my_delete(m, v16, int32(16))
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return int32(0)
												} else {
													if v154 == int32(0) {
														v160 = int32(0)
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
														mBase = m.M
														v167 = m.ExcPending
														if v167 != 0 {
															return int32(0)
														} else {
															v169 = F_my_delete(m, v16, int32(16))
															mBase = m.M
															v170 = m.ExcPending
															if v170 != 0 {
																return int32(0)
															} else {
																if v169 == int32(0) {
																	v182 = v160
																} else {
																	v182 = int32(1)
																}
																m.G0 = v16 + int32(512)
																return v182
															}
														}
													} else {
														v182 = int32(1)
														m.G0 = v16 + int32(512)
														return v182
													}
												}
											}
										} else {
											v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												return int32(0)
											} else {
												if v158 != 0 {
													v182 = int32(1)
													m.G0 = v16 + int32(512)
													return v182
												} else {
													v160 = int32(0)
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
													mBase = m.M
													v167 = m.ExcPending
													if v167 != 0 {
														return int32(0)
													} else {
														v169 = F_my_delete(m, v16, int32(16))
														mBase = m.M
														v170 = m.ExcPending
														if v170 != 0 {
															return int32(0)
														} else {
															if v169 == int32(0) {
																v182 = v160
															} else {
																v182 = int32(1)
															}
															m.G0 = v16 + int32(512)
															return v182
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
						v140 = l2 + int32(28)
						v142 = l2 + int32(20)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
						if v143 == int32(0) {
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
							v151 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v147, v148, int32(8766461), int32(0))
							mBase = m.M
							v152 = m.ExcPending
							if v152 != 0 {
								return int32(0)
							} else {
								v154 = F_my_delete(m, v16, int32(16))
								mBase = m.M
								v155 = m.ExcPending
								if v155 != 0 {
									return int32(0)
								} else {
									if v154 == int32(0) {
										v160 = int32(0)
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = F_my_delete(m, v16, int32(16))
											mBase = m.M
											v170 = m.ExcPending
											if v170 != 0 {
												return int32(0)
											} else {
												if v169 == int32(0) {
													v182 = v160
												} else {
													v182 = int32(1)
												}
												m.G0 = v16 + int32(512)
												return v182
											}
										}
									} else {
										v182 = int32(1)
										m.G0 = v16 + int32(512)
										return v182
									}
								}
							}
						} else {
							v158 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, v142, v140)
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								return int32(0)
							} else {
								if v158 != 0 {
									v182 = int32(1)
									m.G0 = v16 + int32(512)
									return v182
								} else {
									v160 = int32(0)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v166 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v16, int32(511), v162, v163, int32(8749918), v160)
									mBase = m.M
									v167 = m.ExcPending
									if v167 != 0 {
										return int32(0)
									} else {
										v169 = F_my_delete(m, v16, int32(16))
										mBase = m.M
										v170 = m.ExcPending
										if v170 != 0 {
											return int32(0)
										} else {
											if v169 == int32(0) {
												v182 = v160
											} else {
												v182 = int32(1)
											}
											m.G0 = v16 + int32(512)
											return v182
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
func F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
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
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v9 = int32(1)
	v10 = v8 >> (uint(v9) % 32)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v8&v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	v361 = m.T0[v358].(func(*base.Module, int32, int32) int32)(m, v355, l2)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L15
	} else {
		goto L136
	}
L2:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+v12)), 0, 4)))
	v355 = v345
	v357 = v347
	v358 = v353
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v11 != 0 {
		goto L72
	} else {
		goto L73
	}
L7:
	;
	v18 = v11
	goto L10
L8:
	;
	goto L9
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 1))))
	if v22&(int32(0)-v22) == int32(1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v28 = v18 + v10
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v12)), 0, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, v28, l2)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v37 != 0 {
		v18 = v37
		goto L10
	} else {
		goto L18
	}
L15:
	;
	return int32(0)
L16:
	;
	if v32 != 0 {
		v345 = v28
		v347 = v18
		goto L2
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	goto L11
L19:
	;
	v49 = v45
	goto L22
L20:
	;
	goto L21
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v74 != 0 {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 160, 1))))
	if v53&(int32(0)-v53) == int32(1) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	v59 = v49 + v10
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v12)), 0, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32) int32)(m, v59, l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L15
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
	if v66 != 0 {
		v49 = v66
		goto L22
	} else {
		goto L29
	}
L27:
	;
	if v63 != 0 {
		v345 = v59
		v347 = v49
		goto L2
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L23
L30:
	;
	v78 = v74
	goto L33
L31:
	;
	goto L32
L32:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v103 != 0 {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 160, 1))))
	if v82&(int32(0)-v82) == int32(2) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v88 = v78 + v10
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v12)), 0, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32, int32) int32)(m, v88, l2)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L15
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4)))
	if v95 != 0 {
		v78 = v95
		goto L33
	} else {
		goto L40
	}
L38:
	;
	if v92 != 0 {
		v345 = v88
		v347 = v78
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	goto L34
L41:
	;
	v107 = v103
	goto L44
L42:
	;
	goto L43
L43:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v132 != 0 {
		goto L52
	} else {
		goto L53
	}
L44:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 160, 1))))
	if v111&(int32(0)-v111) == int32(2) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v117 = v107 + v10
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v12)), 0, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32) int32)(m, v117, l2)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L15
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	if v124 != 0 {
		v107 = v124
		goto L44
	} else {
		goto L51
	}
L49:
	;
	if v121 != 0 {
		v345 = v117
		v347 = v107
		goto L2
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	goto L45
L52:
	;
	v136 = v132
	goto L55
L53:
	;
	goto L54
L54:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v161 == int32(0) {
		goto L3
	} else {
		goto L63
	}
L55:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 160, 1))))
	if v140&(int32(0)-v140) == int32(4) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v146 = v136 + v10
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v12)), 0, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32) int32)(m, v146, l2)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L15
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	if v153 != 0 {
		v136 = v153
		goto L55
	} else {
		goto L62
	}
L60:
	;
	if v150 != 0 {
		v345 = v146
		v347 = v136
		goto L2
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	goto L56
L63:
	;
	v167 = v161
	goto L64
L64:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 160, 1))))
	if v171&(int32(0)-v171) == int32(4) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L3
L66:
	;
	v177 = v167 + v10
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+v12)), 0, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32) int32)(m, v177, l2)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L15
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	if v184 != 0 {
		v167 = v184
		goto L64
	} else {
		goto L71
	}
L69:
	;
	if v181 != 0 {
		v345 = v177
		v347 = v167
		goto L2
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	goto L65
L72:
	;
	v188 = v11
	goto L75
L73:
	;
	goto L74
L74:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v210 != 0 {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 160, 1))))
	if v192&(int32(0)-v192) == int32(1) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	v198 = v188 + v10
	v199 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v198, l2)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L15
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
	if v202 != 0 {
		v188 = v202
		goto L75
	} else {
		goto L82
	}
L80:
	;
	if v199 != 0 {
		v355 = v198
		v357 = v188
		v358 = v12
		goto L1
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	goto L76
L83:
	;
	v214 = v210
	goto L86
L84:
	;
	goto L85
L85:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v236 != 0 {
		goto L94
	} else {
		goto L95
	}
L86:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 160, 1))))
	if v218&(int32(0)-v218) == int32(1) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L85
L88:
	;
	v224 = v214 + v10
	v225 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v224, l2)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L15
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	if v228 != 0 {
		v214 = v228
		goto L86
	} else {
		goto L93
	}
L91:
	;
	if v225 != 0 {
		v355 = v224
		v357 = v214
		v358 = v12
		goto L1
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	goto L87
L94:
	;
	v240 = v236
	goto L97
L95:
	;
	goto L96
L96:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v262 != 0 {
		goto L105
	} else {
		goto L106
	}
L97:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 160, 1))))
	if v244&(int32(0)-v244) == int32(2) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	v250 = v240 + v10
	v251 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v250, l2)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L15
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4)))
	if v254 != 0 {
		v240 = v254
		goto L97
	} else {
		goto L104
	}
L102:
	;
	if v251 != 0 {
		v355 = v250
		v357 = v240
		v358 = v12
		goto L1
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	goto L98
L105:
	;
	v266 = v262
	goto L108
L106:
	;
	goto L107
L107:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v288 != 0 {
		goto L116
	} else {
		goto L117
	}
L108:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 160, 1))))
	if v270&(int32(0)-v270) == int32(2) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	v276 = v266 + v10
	v277 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v276, l2)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L15
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 12, 4)))
	if v280 != 0 {
		v266 = v280
		goto L108
	} else {
		goto L115
	}
L113:
	;
	if v277 != 0 {
		v355 = v276
		v357 = v266
		v358 = v12
		goto L1
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	goto L109
L116:
	;
	v292 = v288
	goto L119
L117:
	;
	goto L118
L118:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v314 == int32(0) {
		goto L3
	} else {
		goto L127
	}
L119:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 160, 1))))
	if v296&(int32(0)-v296) == int32(4) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L118
L121:
	;
	v302 = v292 + v10
	v303 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v302, l2)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L15
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 4)))
	if v306 != 0 {
		v292 = v306
		goto L119
	} else {
		goto L126
	}
L124:
	;
	if v303 != 0 {
		v355 = v302
		v357 = v292
		v358 = v12
		goto L1
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	goto L120
L127:
	;
	v320 = v314
	goto L128
L128:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 160, 1))))
	if v324&(int32(0)-v324) == int32(4) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L3
L130:
	;
	v330 = v320 + v10
	v331 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v330, l2)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L15
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 16, 4)))
	if v334 != 0 {
		v320 = v334
		goto L128
	} else {
		goto L135
	}
L133:
	;
	if v331 != 0 {
		v355 = v330
		v357 = v320
		v358 = v12
		goto L1
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	goto L129
L136:
	;
	return v357
}
func F__ZN19Table_triggers_list29change_table_name_in_triggersEP3THDPK25st_mysql_const_lex_stringS4_S4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = l1
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(11644)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v21
	v27 = F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m, l0, v12+int32(8), v12+int32(540))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v16
		v32 = int32(1)
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
		if v33 != 0 {
			v68 = v32
			m.G0 = v12 + int32(560)
			return v68
		} else {
			v34 = F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m, l0, l1, l3, l5)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v34 != 0 {
					v68 = v32
					m.G0 = v12 + int32(560)
					return v68
				} else {
					v36 = int32(0)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v44 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12+int32(16), int32(511), v40, v41, int32(8766461), v36)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v46 = int32(16)
						v49 = F_my_delete(m, v12+v46, v46)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 == int32(0) {
								v68 = v36
								m.G0 = v12 + int32(560)
								return v68
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								v60 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12+int32(16), int32(511), v56, v57, int32(8766461), int32(0))
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									v62 = int32(16)
									v65 = F_my_delete(m, v12+v62, v62)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										v68 = int32(1)
										m.G0 = v12 + int32(560)
										return v68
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
func F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v345 int32
	_ = v345
	v16 = m.G0
	v18 = v16 - int32(400)
	m.G0 = v18
	v21 = l1 + int32(8)
	v22 = int32(12)
	v23 = l0 + v22
	v25 = v18 + v22
	v27 = v25 ^ int32(-1)
	v29 = v18 + int32(13)
	v37 = int32(0)
	goto L1
L1:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 732, 1))))
	if int32(base.Ui32(v45)>>(uint(v37)%32))&int32(1) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	m.G0 = v18 + int32(400)
	return int32(0)
L3:
	;
	v345 = v37 + int32(1)
	if v345 != int32(3) {
		v37 = v345
		goto L1
	} else {
		goto L72
	}
L4:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 140, 4)))
	v54 = v37 << (uint(int32(3)) % 32)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v54)), 0, 4)))
	if v56 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v62 = v56
	goto L8
L6:
	;
	v200 = v52
	goto L7
L7:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v54)), 4, 4)))
	if v202 == int32(0) {
		goto L3
	} else {
		goto L40
	}
L8:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v72 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 140, 4)))
	v200 = v184
	goto L7
L10:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v37<<(uint(int32(2))%32))), 8, 4)))
	if v182 != 0 {
		v62 = v182
		goto L8
	} else {
		goto L39
	}
L11:
	;
	v75 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v75)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
	goto L14
L12:
	;
	v105 = v101 + v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 2))) = uint16(v105)
	goto L23
L13:
	;
	goto L12
L14:
	;
	v81 = v29
	v82 = v78
	v83 = int32(192)
	goto L17
L16:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v99)
	v101 = v90
	goto L13
L17:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v85)
	if v85 == int32(0) {
		v101 = v81
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v89 = int32(1)
	v90 = v81 + v89
	v94 = v83 - v89
	if v94 != 0 {
		v81 = v90
		v82 = v82 + v89
		v83 = v94
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v139 = int32(1)
	v140 = v134 - v25 + v139
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v140)
	v147 = F_my_hash_sort(m, int32(18521900), v29, v140&int32(65535)-v139)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	goto L21
L23:
	;
	v114 = v25 + v105&int32(65535) + int32(2)
	v115 = v77
	v116 = int32(192)
	goto L26
L25:
	;
	v132 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))) = uint8(v132)
	v134 = v123
	goto L22
L26:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v118)
	if v118 == int32(0) {
		v134 = v114
		goto L22
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v122 = int32(1)
	v123 = v114 + v122
	v127 = v116 - v122
	if v127 != 0 {
		v114 = v123
		v115 = v115 + v122
		v116 = v127
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	return int32(0)
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v147
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v153 == int32(5) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v156 = v23
	goto L34
L33:
	;
	v156 = v152
	goto L34
L34:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	v161 = F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m, l1, v156, v18+int32(4), int32(18561420), v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	if v161 == int32(0) {
		goto L10
	} else {
		goto L36
	}
L36:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m, v72, l0, v21, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L30
	} else {
		goto L37
	}
L37:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m, l0, l1, v72+int32(508), v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v173 | v174
	goto L10
L39:
	;
	goto L9
L40:
	;
	v212 = v202
	goto L41
L41:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v222 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L3
L43:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v37<<(uint(int32(2))%32))), 8, 4)))
	if v328 != 0 {
		v212 = v328
		goto L41
	} else {
		goto L71
	}
L44:
	;
	v225 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 1))) = uint8(v225)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 28, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 20, 4)))
	goto L47
L45:
	;
	v255 = v251 + v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 2))) = uint16(v255)
	goto L56
L46:
	;
	goto L45
L47:
	;
	v231 = v29
	v232 = v228
	v233 = int32(192)
	goto L50
L49:
	;
	v249 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v249)
	v251 = v240
	goto L46
L50:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v235)
	if v235 == int32(0) {
		v251 = v231
		goto L46
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	v239 = int32(1)
	v240 = v231 + v239
	v244 = v233 - v239
	if v244 != 0 {
		v231 = v240
		v232 = v232 + v239
		v233 = v244
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v289 = int32(1)
	v290 = v284 - v25 + v289
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v290)
	v297 = F_my_hash_sort(m, int32(18521900), v29, v290&int32(65535)-v289)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L30
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	v264 = v25 + v255&int32(65535) + int32(2)
	v265 = v227
	v266 = int32(192)
	goto L59
L58:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))) = uint8(v282)
	v284 = v273
	goto L55
L59:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))) = uint8(v268)
	if v268 == int32(0) {
		v284 = v264
		goto L55
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	v272 = int32(1)
	v273 = v264 + v272
	v277 = v266 - v272
	if v277 != 0 {
		v264 = v273
		v265 = v265 + v272
		v266 = v277
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v297
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v301 == int32(5) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v304 = v23
	goto L66
L65:
	;
	v304 = v300
	goto L66
L66:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	v309 = F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m, l1, v304, v18+int32(4), int32(18561420), v308)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L30
	} else {
		goto L67
	}
L67:
	;
	if v309 == int32(0) {
		goto L43
	} else {
		goto L68
	}
L68:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m, v222, l0, v21, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L30
	} else {
		goto L69
	}
L69:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 268, 4)))
	F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m, l0, l1, v222+int32(508), v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L30
	} else {
		goto L70
	}
L70:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v321 | v322
	goto L43
L71:
	;
	goto L42
L72:
	;
	goto L2
}
