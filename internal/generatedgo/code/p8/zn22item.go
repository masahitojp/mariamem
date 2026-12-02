package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22Item_func_bit_operator5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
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
	var v82 int32
	_ = v82
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v12 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = v4
	v21 = v4
	goto L4
L2:
	;
	v68 = v4
	goto L3
L3:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v68<<(uint(int32(2))%32))), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 292, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L14
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v19)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 292, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v68 = v61
	goto L3
L6:
	;
	return
L7:
	;
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v24, l1, l2, v27)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v31 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v31)
	v36 = F__ZN6String6appendEPKcm(m, l1, v10+int32(14), int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 860, 4)))
	m.T0[v41].(func(*base.Module, int32, int32))(m, v10+int32(4), l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v46 = F__ZN6String6appendEPKcm(m, l1, v44, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v48 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v48)
	v53 = F__ZN6String6appendEPKcm(m, l1, v10+int32(15), int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v57 = int32(1)
	v58 = v21 + v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v61 = v59 - v57
	if base.Ui32(v58) < base.Ui32(v61) {
		v19 = v19 + int32(4)
		v21 = v58
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v74, l1, l2, v77+int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	m.G0 = v10 + int32(16)
	return
}
func F__ZN22Item_func_conv_charset11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v18 = F__ZN13Item_str_func11val_decimalEP10my_decimal(m, l0, l1)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					return v18
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v22, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
					if v29 != 0 {
						v32 = int32(0)
					} else {
						v32 = v25
					}
					return v32
				}
			}
		}
	}
}
func F__ZN22Item_func_format_bytesD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16596208)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZN22Item_func_get_user_var11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v11 = F__ZN14user_var_entry11val_decimalEPbP10my_decimal(m, v4, l0+int32(74), l1)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZN22Item_func_get_user_var7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v25 int32
	_ = v25
	var v26 float64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v359 int64
	_ = v359
	var v362 int64
	_ = v362
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v402 int32
	_ = v402
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v444 int64
	_ = v444
	var v452 int64
	_ = v452
	var v458 int64
	_ = v458
	var v471 int64
	_ = v471
	var v480 int64
	_ = v480
	var v492 int64
	_ = v492
	var v494 int32
	_ = v494
	var v527 int64
	_ = v527
	var v529 int64
	_ = v529
	v3 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v9 == int32(0) {
		v529 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v529
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v14 = base.B2i32(v12 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
	if v12 == int32(0) {
		v529 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v37 = v7 + int32(12)
	v50 = m.G0
	v52 = v50 - int32(16)
	goto L15
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v32 = F__ZNK10my_decimal11to_longlongEb(m, v30, int32(0))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L8
	} else {
		goto L10
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v529 = v29
	goto L1
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	v529 = base.I64_trunc_sat_f64_s(v26)
	goto L1
L8:
	;
	return int64(0)
L9:
	;
	switch v21 {
	case 0:
		goto L4
	case 1:
		goto L7
	case 2:
		goto L6
	default:
		v529 = v3
		goto L1
	case 4:
		goto L5
	}
L10:
	;
	v529 = v32
	goto L1
L11:
	;
	v529 = v527
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = v34
	v527 = int64(0)
	goto L11
L13:
	;
	if v74&int32(255) == int32(45) {
		goto L32
	} else {
		goto L33
	}
L14:
	;
	v143 = v52 + int32(12)
	v145 = v69 + int32(65535)
	goto L13
L15:
	;
	v56 = v52 + int32(12)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v57 == int32(0) {
		v494 = v56
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v69 = v34
	v71 = v34 + int32(65535)
	v74 = v57
	goto L19
L19:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(1)+v74&int32(255))), 0, 1))))
	if v84&int32(8) == int32(0) {
		goto L14
	} else {
		goto L21
	}
L20:
	;
	v494 = v56
	goto L12
L21:
	;
	v89 = int32(1)
	v92 = v69 + v89
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v93 != 0 {
		v69 = v92
		v71 = v71 + v89
		v74 = v93
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L30:
	;
	if v195&int32(255) == int32(48) {
		goto L45
	} else {
		goto L46
	}
L31:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	v194 = v188
	v195 = v193
	v196 = v190
	v197 = v192
	v198 = v191
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(-1)
	v169 = v69 + int32(1)
	if v169 == v145 {
		v494 = v143
		goto L12
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(0)
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v176 != int32(43) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v188 = v169
	v190 = int32(368547758)
	v191 = int32(8)
	v192 = int32(92233720)
	goto L31
L36:
	;
	v194 = v69
	v195 = v176
	v196 = int32(737095516)
	v197 = int32(184467440)
	v198 = int32(15)
	goto L30
L37:
	;
	goto L38
L38:
	;
	v183 = v69 + int32(1)
	if v183 == v145 {
		v494 = v143
		goto L12
	} else {
		goto L39
	}
L39:
	;
	v188 = v183
	v190 = int32(737095516)
	v191 = int32(15)
	v192 = int32(184467440)
	goto L31
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(34)
	if v74&int32(255) == int32(45) {
		goto L106
	} else {
		goto L107
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v378
	v471 = base.I64_extend_i32_u(v342)*int64(10) + base.I64_extend_i32_u(v299)*int64(10000000000) + base.I64_extend_i32_u(v371)&int64(255)
	if v74&int32(255) == int32(45) {
		goto L102
	} else {
		goto L103
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v345
	v452 = base.I64_extend_i32_u(v342) + base.I64_extend_i32_u(v299)*int64(1000000000)
	if v74&int32(255) == int32(45) {
		goto L99
	} else {
		goto L100
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v425
	if v74&int32(255) == int32(45) {
		goto L96
	} else {
		goto L97
	}
L44:
	;
	if base.Ui32(v145) < base.Ui32(v248) {
		goto L56
	} else {
		goto L57
	}
L45:
	;
	v203 = int32(0)
	if v194+int32(1) == v145 {
		v424 = v203
		v425 = v71
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v237 = v195 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v237&int32(255)) {
		v494 = v143
		goto L12
	} else {
		goto L55
	}
L48:
	;
	v209 = v194 + int32(10)
	goto L49
L49:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209-int32(9))), 0, 1))))
	if v226 == int32(48) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v248 = v209
	v252 = v203
	v263 = v209 - int32(9)
	goto L44
L51:
	;
	if v209-int32(8) != v145 {
		v209 = v209 + int32(1)
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	goto L50
L54:
	;
	v424 = v203
	v425 = v71
	goto L43
L55:
	;
	v248 = v194 + int32(9)
	v252 = v237 & int32(255)
	v263 = v194 + int32(1)
	goto L44
L56:
	;
	v265 = v145
	goto L58
L57:
	;
	v265 = v248
	goto L58
L58:
	;
	if v263 != v265 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v271 = v252
	v272 = v263
	goto L62
L60:
	;
	v299 = v252
	v300 = v263
	goto L61
L61:
	;
	if v300 == v145 {
		v424 = v299
		v425 = v300
		goto L43
	} else {
		goto L66
	}
L62:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	v286 = (v282 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v286) {
		v424 = v271
		v425 = v272
		goto L43
	} else {
		goto L64
	}
L63:
	;
	v299 = v291
	v300 = v293
	goto L61
L64:
	;
	v291 = v271*int32(10) + v286
	v293 = v272 + int32(1)
	if v293 != v265 {
		v271 = v291
		v272 = v293
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v312 = v300 + int32(9)
	if base.Ui32(v145) < base.Ui32(v312) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v314 = v145
	goto L69
L68:
	;
	v314 = v312
	goto L69
L69:
	;
	v315 = int32(0)
	v320 = v315
	v324 = v315
	goto L72
L70:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	v371 = v369 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v371&int32(255)) {
		goto L42
	} else {
		goto L81
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v350
	v359 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v350-v300)<<(uint(int32(2))%32))), 8963936, 4))))
	v362 = base.I64_extend_i32_u(v352) + v359*base.I64_extend_i32_u(v299)
	if v74&int32(255) == int32(45) {
		goto L78
	} else {
		goto L79
	}
L72:
	;
	v332 = v320 + v300
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v337 = (v333 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v337) {
		v350 = v332
		v352 = v324
		goto L71
	} else {
		goto L74
	}
L73:
	;
	if v145 != v314 {
		goto L70
	} else {
		goto L76
	}
L74:
	;
	v342 = v324*int32(10) + v337
	v344 = v320 + int32(1)
	v345 = v300 + v344
	if v345 != v314 {
		v320 = v344
		v324 = v342
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	if v344 == int32(9) {
		goto L42
	} else {
		goto L77
	}
L77:
	;
	v350 = v345
	v352 = v342
	goto L71
L78:
	;
	v368 = int64(0) - v362
	goto L80
L79:
	;
	v368 = v362
	goto L80
L80:
	;
	v527 = v368
	goto L11
L81:
	;
	v376 = v344 + v300
	v378 = v376 + int32(1)
	if v378 == v145 {
		goto L41
	} else {
		goto L82
	}
L82:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v382 = v380 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v382&int32(255)) {
		goto L41
	} else {
		goto L83
	}
L83:
	;
	v388 = v376 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v388
	if v388 != v145 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v402 = v382 + v371*int32(10)
	if v299 != v197 {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	if base.Ui32((v391-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L40
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if base.Ui32(v197) < base.Ui32(v299) {
		goto L40
	} else {
		goto L90
	}
L88:
	;
	if base.Ui32(v299) <= base.Ui32(v197) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L40
L90:
	;
	goto L84
L91:
	;
	v527 = base.I64_extend_i32_u(v342)*int64(100) + base.I64_extend_i32_u(v299)*int64(100000000000) + base.I64_extend_i32_u(v402)&int64(255)
	goto L11
L92:
	;
	if base.Ui32(v196) < base.Ui32(v342) {
		goto L40
	} else {
		goto L93
	}
L93:
	;
	if v342 != v196 {
		goto L91
	} else {
		goto L94
	}
L94:
	;
	if base.Ui32(v198) < base.Ui32(v402&int32(255)) {
		goto L40
	} else {
		goto L95
	}
L95:
	;
	goto L91
L96:
	;
	v444 = base.I64_extend_i32_s(int32(0) - v424)
	goto L98
L97:
	;
	v444 = base.I64_extend_i32_u(v424)
	goto L98
L98:
	;
	v527 = v444
	goto L11
L99:
	;
	v458 = int64(0) - v452
	goto L101
L100:
	;
	v458 = v452
	goto L101
L101:
	;
	v527 = v458
	goto L11
L102:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v471) {
		goto L40
	} else {
		goto L105
	}
L103:
	;
	v480 = v471
	goto L104
L104:
	;
	v527 = v480
	goto L11
L105:
	;
	v480 = int64(0) - v471
	goto L104
L106:
	;
	v492 = int64(-9223372036854775807 - 1)
	goto L108
L107:
	;
	v492 = int64(-1)
	goto L108
L108:
	;
	v527 = v492
	goto L11
}
func F__ZN22Item_func_group_concat15fix_fields_implEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
	m.T0[v23].(func(*base.Module, int32, int32))(m, v15+int32(8), l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v28 = int32(1)
		v32 = l0 + int32(12)
		v33 = v19 - v18
		v38 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v32, v15+int32(8), v17, v33, int32(11), v28)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if v38 != 0 {
				v171 = v28
				m.G0 = v15 + int32(16)
				return v171
			} else {
				v44 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v32, v15+int32(8), v17, v33, int32(1), int32(0))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					if v44 != 0 {
						v171 = v28
						m.G0 = v15 + int32(16)
						return v171
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
						v48 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v48)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v50
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2404, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2136, 4)))
						if base.Ui32(v54) < base.Ui32(v55) {
							v57 = v54
						} else {
							v57 = v55
						}
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4)))
						v59 = base.I32_div_u_s(v57, v58)
						if base.Ui64(int64(4294967295)) <= base.Ui64(base.I64_extend_i32_u(v53)*base.I64_extend_i32_u(v59)) {
							v66 = int32(-1)
						} else {
							v66 = v53 * v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v66
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						v72 = v15 + int32(8)
						v73 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v73
						if v70 == v50 {
							v98 = v73
						} else {
							if v50 == int32(0) {
								v98 = v73
							} else {
								if v50 == int32(18519724) {
									v98 = v73
								} else {
									v81 = int32(16)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v81)), 0, 4)))
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v81)), 0, 4)))
									if v83 == v86 {
										v98 = v73
									} else {
										if v70 == int32(18519724) {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 84, 4)))
											v91 = base.I32_rem_u_s(v69, v90)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v91
											if v91 == int32(0) {
												v98 = v73
											} else {
												v98 = int32(1)
											}
										} else {
											v98 = int32(1)
										}
									}
								}
							}
						}
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
						if v98 != 0 {
							v101 = l1 + int32(12)
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
							if v103 == int32(5) {
								v106 = v101
							} else {
								v106 = v102
							}
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 88, 4)))
							v111 = v108 * v110
							v112 = F_alloc_root(m, v107, v111)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								return int32(0)
							} else {
								if v112 == int32(0) {
									v171 = int32(1)
									m.G0 = v15 + int32(16)
									return v171
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									if v117 == int32(5) {
										v120 = v101
									} else {
										v120 = v116
									}
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
									v123 = F_alloc_root(m, v121, int32(24))
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										m.ExcPending = 0
										m.G0 = v15
										F__ZSt9terminatev(m)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v123 == int32(0) {
											v171 = int32(1)
											m.G0 = v15 + int32(16)
											return v171
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 12, 4))) = v111
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v112
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v133
											v137 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4))) = v111
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 20, 2))) = uint16(v137)
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
											v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
											v149 = F_my_convert(m, v112, v111, v142, v144, v145, v146, v15+int32(4))
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4))) = v149
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v123
												v154 = v123
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
												v161 = F_my_string_repertoire(m, v158, v159, v160)
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v161 | v163
													v171 = int32(0)
													m.G0 = v15 + int32(16)
													return v171
												}
											}
										}
									}
								}
							}
						} else {
							v154 = v99
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
							v161 = F_my_string_repertoire(m, v158, v159, v160)
							mBase = m.M
							v162 = m.ExcPending
							if v162 != 0 {
								return int32(0)
							} else {
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v161 | v163
								v171 = int32(0)
								m.G0 = v15 + int32(16)
								return v171
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	v4 = l3
	v8 = l7
	v11 = int32(0)
	v13, v13__h = 0x0, 0x0
	v14 = m.G0
	v15 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 1))) = uint8(v16)
	v18 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 1))) = uint8(v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = v15 + int32(148)
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 2))))
	v37 = v35 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 2))) = uint16(v37)
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2320, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 596, 4))) = v48 + int32(1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 496, 4)))
	v53 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 496, 4))) = v52 | v53
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 119, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(16614716)
	v68, v68__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(180), v68, v68__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 2))) = uint16(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 568, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 564, 4))) = v56
	v76 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 556, 8))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 544, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4))) = l6
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 70, 2))))
	v85 = v81&int32(65523) | v53
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 70, 2))) = uint16(v85)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 600, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 8))) = v76
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 587, 1))) = uint8(v56)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 585, 2))) = uint16(v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 584, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 580, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 576, 4))) = v89
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 1))) = uint8(v56)
	base.Simd_p_v128_store(m, v15, int32(608), v13, v13__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 624, 4))) = v56
	v107 = v87 + v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = v107
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v117 = F_alloc_root(m, v111, v107<<(uint(int32(3))%32)+v87<<(uint(int32(2))%32))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		v119 = int32(m.ExcTag)
		v120 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v14
		F__ZN6StringD2Ev(m, v15+int32(176))
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
		} else {
			v127 = F__ZN16Item_basic_valueD2Ev(m, v15)
			mBase = m.M
			v128 = m.ExcPending
			if v128 != 0 {
			} else {
				{
					m.ExcTag = uint32(v119)
					m.ExcVals[0] = uint64(v120)
					m.ExcPending = 1
				}
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v117
		if v117 == int32(0) {
		} else {
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
			v136 = v117 + v133<<(uint(int32(2))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 564, 4))) = v136
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
			if v139 != 0 {
				v140 = v117
				v141 = v138
				v146 = v139
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v146
					v155 = v140 + int32(4)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
					if v157 != 0 {
						v140 = v155
						v141 = v156
						v146 = v157
						continue
					} else {
						break
					}
					break
				}
				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 564, 4)))
				v159 = v155
				v162 = v158
			} else {
				v159 = v117
				v162 = v136
			}
			v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
			if v172 == int32(0) {
				v207 = v162
				v210 = int32(0)
			} else {
				v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
				if v176 == int32(0) {
					v207 = v162
					v210 = v172
				} else {
					v179 = v159
					v180 = v176
					v182 = v162
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v180
						v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v194
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4))) = v179
						v197 = int32(4)
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
						if v201 != 0 {
							v179 = v179 + v197
							v180 = v201
							v182 = v182 + v197
							continue
						} else {
							break
						}
						break
					}
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 572, 4)))
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 564, 4)))
					v207 = v203
					v210 = v202
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v207 + v210<<(uint(int32(2))%32)
			if v8 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 596, 4))) = l9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 592, 4))) = l8
			}
		}
		return v15
	}
}
func F__ZN22Item_func_group_concatD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16614716)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	if v7 != 0 {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
		if v16 == int32(1) {
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))) = uint8(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			F_my_free(m, v21)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v32 == int32(1) {
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v32 == int32(1) {
				v35 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
		if v8 == int32(0) {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
			if v16 == int32(1) {
				v19 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))) = uint8(v19)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
				F_my_free(m, v21)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v32 == int32(1) {
						v35 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v32 == int32(1) {
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			F__ZN6UniqueD2Ev(m, v8)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
				if v16 == int32(1) {
					v19 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))) = uint8(v19)
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
					F_my_free(m, v21)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
						if v32 == int32(1) {
							v35 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return l0
							}
						} else {
							return l0
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v32 == int32(1) {
						v35 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v35)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_json_extract7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v14 = F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m, l0, l1, v6+int32(12), v6+int32(8), v6+int32(4))
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v14
	}
}
func F__ZN22Item_func_json_unquote7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v15, l0+int32(232))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
		if v26 != 0 {
			v172 = int32(0)
			m.G0 = v12 + int32(48)
			return v172
		} else {
			v29 = l0 + int32(128)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v30
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v31 + v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v38
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4))) = int32(15988984)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 4))) = v34
			v52 = F_json_read_value(m, v29)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				if v52 == int32(0) {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
					if v72 != 0 {
						v172 = v20
						m.G0 = v12 + int32(48)
						return v172
					} else {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
						if v73 != int32(3) {
							v172 = v20
							m.G0 = v12 + int32(48)
							return v172
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484680, 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484696, 0, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484592)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
							v88 = l1 + int32(4)
							if v80 == v82 {
								v91 = int32(1)
							} else {
								v91 = v78
							}
							v92 = v76 * v91
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v93) <= base.Ui32(v92) {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								if base.Ui32(v95) <= base.Ui32(int32(4095)) {
									v101 = v95<<(uint(int32(1))%32) + int32(128)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v101
									v103 = v101
								} else {
									v103 = v95
								}
								v106 = F__ZN13Binary_string11realloc_rawEm(m, v88, v92+v103)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									if v106 != 0 {
										v127 = int32(-1)
										v129 = m.G1
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
										if v132 == int32(0) {
											v172 = v20
											m.G0 = v12 + int32(48)
											return v172
										} else {
											switch v127 + int32(2) {
											case 0:
												v142 = m.G1
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
												v146 = m.G1
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
												v153 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
												mBase = m.M
												v164 = m.ExcPending
												if v164 != 0 {
													return int32(0)
												} else {
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											case 1:
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
												F_my_error(m, int32(1037), int32(0), v12)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return int32(0)
												} else {
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											default:
												v172 = v20
												m.G0 = v12 + int32(48)
												return v172
											}
										}
									} else {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										v112 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
											return int32(0)
										} else {
											if v121 < int32(0) {
												v127 = v121
												v129 = m.G1
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
												if v132 == int32(0) {
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												} else {
													switch v127 + int32(2) {
													case 0:
														v142 = m.G1
														v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
														v146 = m.G1
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
														v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
														v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
														v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
														v153 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
														F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
														mBase = m.M
														v164 = m.ExcPending
														if v164 != 0 {
															return int32(0)
														} else {
															v172 = v20
															m.G0 = v12 + int32(48)
															return v172
														}
													case 1:
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
														F_my_error(m, int32(1037), int32(0), v12)
														mBase = m.M
														v141 = m.ExcPending
														if v141 != 0 {
															return int32(0)
														} else {
															v172 = v20
															m.G0 = v12 + int32(48)
															return v172
														}
													default:
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
												v172 = l1
												m.G0 = v12 + int32(48)
												return v172
											}
										}
									}
								}
							} else {
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								v112 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									return int32(0)
								} else {
									if v121 < int32(0) {
										v127 = v121
										v129 = m.G1
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
										if v132 == int32(0) {
											v172 = v20
											m.G0 = v12 + int32(48)
											return v172
										} else {
											switch v127 + int32(2) {
											case 0:
												v142 = m.G1
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
												v146 = m.G1
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
												v153 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
												mBase = m.M
												v164 = m.ExcPending
												if v164 != 0 {
													return int32(0)
												} else {
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											case 1:
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
												F_my_error(m, int32(1037), int32(0), v12)
												mBase = m.M
												v141 = m.ExcPending
												if v141 != 0 {
													return int32(0)
												} else {
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											default:
												v172 = v20
												m.G0 = v12 + int32(48)
												return v172
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
										v172 = l1
										m.G0 = v12 + int32(48)
										return v172
									}
								}
							}
						}
					}
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
					if v56 != int32(3) {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						if v72 != 0 {
							v172 = v20
							m.G0 = v12 + int32(48)
							return v172
						} else {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
							if v73 != int32(3) {
								v172 = v20
								m.G0 = v12 + int32(48)
								return v172
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484680, 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484696, 0, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484592)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
								v88 = l1 + int32(4)
								if v80 == v82 {
									v91 = int32(1)
								} else {
									v91 = v78
								}
								v92 = v76 * v91
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if base.Ui32(v93) <= base.Ui32(v92) {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									if base.Ui32(v95) <= base.Ui32(int32(4095)) {
										v101 = v95<<(uint(int32(1))%32) + int32(128)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v101
										v103 = v101
									} else {
										v103 = v95
									}
									v106 = F__ZN13Binary_string11realloc_rawEm(m, v88, v92+v103)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										if v106 != 0 {
											v127 = int32(-1)
											v129 = m.G1
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
											if v132 == int32(0) {
												v172 = v20
												m.G0 = v12 + int32(48)
												return v172
											} else {
												switch v127 + int32(2) {
												case 0:
													v142 = m.G1
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
													v146 = m.G1
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
													v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
													v153 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
													mBase = m.M
													v164 = m.ExcPending
													if v164 != 0 {
														return int32(0)
													} else {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													}
												case 1:
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
													F_my_error(m, int32(1037), int32(0), v12)
													mBase = m.M
													v141 = m.ExcPending
													if v141 != 0 {
														return int32(0)
													} else {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													}
												default:
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											}
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v112 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
											mBase = m.M
											v122 = m.ExcPending
											if v122 != 0 {
												return int32(0)
											} else {
												if v121 < int32(0) {
													v127 = v121
													v129 = m.G1
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
													if v132 == int32(0) {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													} else {
														switch v127 + int32(2) {
														case 0:
															v142 = m.G1
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
															v146 = m.G1
															v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
															v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
															v153 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
															F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
															mBase = m.M
															v164 = m.ExcPending
															if v164 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														case 1:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
															F_my_error(m, int32(1037), int32(0), v12)
															mBase = m.M
															v141 = m.ExcPending
															if v141 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														default:
															v172 = v20
															m.G0 = v12 + int32(48)
															return v172
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
													v172 = l1
													m.G0 = v12 + int32(48)
													return v172
												}
											}
										}
									}
								} else {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v112 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
										return int32(0)
									} else {
										if v121 < int32(0) {
											v127 = v121
											v129 = m.G1
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
											if v132 == int32(0) {
												v172 = v20
												m.G0 = v12 + int32(48)
												return v172
											} else {
												switch v127 + int32(2) {
												case 0:
													v142 = m.G1
													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
													v146 = m.G1
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
													v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
													v153 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
													mBase = m.M
													v164 = m.ExcPending
													if v164 != 0 {
														return int32(0)
													} else {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													}
												case 1:
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
													F_my_error(m, int32(1037), int32(0), v12)
													mBase = m.M
													v141 = m.ExcPending
													if v141 != 0 {
														return int32(0)
													} else {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													}
												default:
													v172 = v20
													m.G0 = v12 + int32(48)
													return v172
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
											v172 = l1
											m.G0 = v12 + int32(48)
											return v172
										}
									}
								}
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 860, 4)))
						m.T0[v63].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
							F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v59, v29, v66, int32(0), int32(1))
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
								if v72 != 0 {
									v172 = v20
									m.G0 = v12 + int32(48)
									return v172
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
									if v73 != int32(3) {
										v172 = v20
										m.G0 = v12 + int32(48)
										return v172
									} else {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484680, 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484696, 0, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18484592)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
										v88 = l1 + int32(4)
										if v80 == v82 {
											v91 = int32(1)
										} else {
											v91 = v78
										}
										v92 = v76 * v91
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
										if base.Ui32(v93) <= base.Ui32(v92) {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											if base.Ui32(v95) <= base.Ui32(int32(4095)) {
												v101 = v95<<(uint(int32(1))%32) + int32(128)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v101
												v103 = v101
											} else {
												v103 = v95
											}
											v106 = F__ZN13Binary_string11realloc_rawEm(m, v88, v92+v103)
											mBase = m.M
											v107 = m.ExcPending
											if v107 != 0 {
												return int32(0)
											} else {
												if v106 != 0 {
													v127 = int32(-1)
													v129 = m.G1
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
													if v132 == int32(0) {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													} else {
														switch v127 + int32(2) {
														case 0:
															v142 = m.G1
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
															v146 = m.G1
															v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
															v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
															v153 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
															F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
															mBase = m.M
															v164 = m.ExcPending
															if v164 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														case 1:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
															F_my_error(m, int32(1037), int32(0), v12)
															mBase = m.M
															v141 = m.ExcPending
															if v141 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														default:
															v172 = v20
															m.G0 = v12 + int32(48)
															return v172
														}
													}
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
													v112 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
													v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
													mBase = m.M
													v122 = m.ExcPending
													if v122 != 0 {
														return int32(0)
													} else {
														if v121 < int32(0) {
															v127 = v121
															v129 = m.G1
															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
															if v132 == int32(0) {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															} else {
																switch v127 + int32(2) {
																case 0:
																	v142 = m.G1
																	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
																	v146 = m.G1
																	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
																	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
																	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
																	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
																	v153 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
																	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
																	mBase = m.M
																	v164 = m.ExcPending
																	if v164 != 0 {
																		return int32(0)
																	} else {
																		v172 = v20
																		m.G0 = v12 + int32(48)
																		return v172
																	}
																case 1:
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
																	F_my_error(m, int32(1037), int32(0), v12)
																	mBase = m.M
																	v141 = m.ExcPending
																	if v141 != 0 {
																		return int32(0)
																	} else {
																		v172 = v20
																		m.G0 = v12 + int32(48)
																		return v172
																	}
																default:
																	v172 = v20
																	m.G0 = v12 + int32(48)
																	return v172
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
															v172 = l1
															m.G0 = v12 + int32(48)
															return v172
														}
													}
												}
											}
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v112 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v92)), 0, 1))) = uint8(v112)
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
											v121 = F_json_unescape(m, v114, v115, v115+v116, int32(18484592), v119, v119+v92)
											mBase = m.M
											v122 = m.ExcPending
											if v122 != 0 {
												return int32(0)
											} else {
												if v121 < int32(0) {
													v127 = v121
													v129 = m.G1
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
													if v132 == int32(0) {
														v172 = v20
														m.G0 = v12 + int32(48)
														return v172
													} else {
														switch v127 + int32(2) {
														case 0:
															v142 = m.G1
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+int32(372))), 0, 4)))
															v146 = m.G1
															v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(372))), 0, 4)))
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2516, 4)))
															v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 4)))
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 140, 4)))
															v153 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v153
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8619296)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v153
															F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v145, int32(1), int32(4035), v152, v12+int32(16))
															mBase = m.M
															v164 = m.ExcPending
															if v164 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														case 1:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v92
															F_my_error(m, int32(1037), int32(0), v12)
															mBase = m.M
															v141 = m.ExcPending
															if v141 != 0 {
																return int32(0)
															} else {
																v172 = v20
																m.G0 = v12 + int32(48)
																return v172
															}
														default:
															v172 = v20
															m.G0 = v12 + int32(48)
															return v172
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v121
													v172 = l1
													m.G0 = v12 + int32(48)
													return v172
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
func F__ZN22Item_func_random_bytes18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v6 = v4 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v6)
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v8 | int64(-9223372036854775807-1)
	v12 = int32(1024)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 284, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			v43 = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 800, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v14)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v43 = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
					return int32(0)
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32) int64)(m, v29)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v34 = base.I32_wrap_i64(v32)
						v35 = int32(0)
						if v35 < v34 {
							v38 = v34
						} else {
							v38 = v35
						}
						if int32(1024) <= v38 {
							v41 = int32(1024)
						} else {
							v41 = v38
						}
						v43 = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldbb(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float64
	_ = v7
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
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
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 float64
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 float64
	_ = v135
	var v136 int32
	_ = v136
	var v137 float64
	_ = v137
	var v138 int32
	_ = v138
	var v140 float64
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
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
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
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 float64
	_ = v206
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v210 int32
	_ = v210
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v404 int32
	_ = v404
	var v415 int32
	_ = v415
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v537 int64
	_ = v537
	var v540 int64
	_ = v540
	var v546 int64
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v580 int32
	_ = v580
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v622 int64
	_ = v622
	var v630 int64
	_ = v630
	var v636 int64
	_ = v636
	var v649 int64
	_ = v649
	var v658 int64
	_ = v658
	var v670 int64
	_ = v670
	var v672 int32
	_ = v672
	var v705 int64
	_ = v705
	var v707 int64
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	v7 = float64(0)
	v8 = int64(0)
	v10 = m.G0
	v12 = v10 - int32(768)
	m.G0 = v12
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v20 = base.B2i32(v14 != int32(0)) & base.B2i32(l1 != v14)
	goto L3
L2:
	;
	v20 = int32(0)
	goto L3
L3:
	;
	v21 = F__ZN22Item_func_set_user_var5checkEb(m, l0, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v25 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v12 + int32(768)
	return v726
L8:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 92, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L4
	} else {
		goto L38
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v29)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v55 = l0 + int32(28)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v57 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v37)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	if v41 != int32(1) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 236, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 52, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if v51 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	goto L13
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = int64(3289944949502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v12
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v56
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v68 = F__ZNK14user_var_entry7val_strEPbP6Stringj(m, v64, l0+int32(74), v55, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v70 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v73 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v83 != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	goto L29
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
	v81 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v726 = v81
	goto L7
L31:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	v88 = v84 & (v85 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v88)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 48, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v90, v91, v56)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v96 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	goto L37
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
	v726 = v94
	goto L7
L38:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 52, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	if v111 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v118 = base.B2i32(v116 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v118)
	if v116 == int32(0) {
		v140 = v7
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L4
	} else {
		goto L60
	}
L43:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v141 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L44:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 52, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v122)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L4
	} else {
		goto L49
	}
L45:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v137 = F_my_atof(m, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L51
	}
L46:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v133 = F_decimal2double(m, v132, v12)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L50
	}
L47:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
	v140 = base.F64_convert_i64_s(v130)
	goto L43
L48:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
	v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
	v140 = v128
	goto L43
L49:
	;
	switch v125 {
	case 0:
		goto L45
	case 1:
		goto L48
	case 2:
		goto L47
	default:
		v140 = v7
		goto L43
	case 4:
		goto L46
	}
L50:
	;
	v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v140 = v135
	goto L43
L51:
	;
	v140 = v137
	goto L43
L52:
	;
	v144 = F__Z17set_field_to_nullP5Field(m, l1)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L4
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v146 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v726 = v144
	goto L7
L56:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	v151 = v147 & (v148 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v151)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 68, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, float64) int32)(m, l1, v140)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v726 = v155
	goto L7
L60:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 52, 4)))
	v163 = m.T0[v162].(func(*base.Module, int32) int32)(m, v159)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	if v163 == int32(4) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(20)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v175 = F__ZN14user_var_entry11val_decimalEPbP10my_decimal(m, v172, l0+int32(74), v12)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L4
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	v196 = base.B2i32(v194 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v196)
	if v194 == int32(0) {
		v707 = v8
		goto L74
	} else {
		goto L75
	}
L65:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v177 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v180 = F__Z17set_field_to_nullP5Field(m, l1)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L4
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v182 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v726 = v180
	goto L7
L70:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	v187 = v183 & (v184 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v187)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 76, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32, int32) int32)(m, l1, v175)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L4
	} else {
		goto L73
	}
L73:
	;
	v726 = v191
	goto L7
L74:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v708 == int32(1) {
		goto L180
	} else {
		goto L181
	}
L75:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 52, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32) int32)(m, v200)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L4
	} else {
		goto L80
	}
L76:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	v228 = m.G0
	v230 = v228 - int32(16)
	goto L86
L77:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	v212 = F__ZNK10my_decimal11to_longlongEb(m, v210, int32(0))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L4
	} else {
		goto L81
	}
L78:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8)))
	v707 = v209
	goto L74
L79:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	v206 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 8)))
	v707 = base.I64_trunc_sat_f64_s(v206)
	goto L74
L80:
	;
	switch v203 {
	case 0:
		goto L76
	case 1:
		goto L79
	case 2:
		goto L78
	default:
		v707 = v8
		goto L74
	case 4:
		goto L77
	}
L81:
	;
	v707 = v212
	goto L74
L82:
	;
	v707 = v705
	goto L74
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = v214
	v705 = int64(0)
	goto L82
L84:
	;
	if v252&int32(255) == int32(45) {
		goto L103
	} else {
		goto L104
	}
L85:
	;
	v321 = v230 + int32(12)
	v323 = v247 + int32(65535)
	goto L84
L86:
	;
	v234 = v230 + int32(12)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v235 == int32(0) {
		v672 = v234
		goto L83
	} else {
		goto L89
	}
L89:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v247 = v214
	v249 = v214 + int32(65535)
	v252 = v235
	goto L90
L90:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(1)+v252&int32(255))), 0, 1))))
	if v262&int32(8) == int32(0) {
		goto L85
	} else {
		goto L92
	}
L91:
	;
	v672 = v234
	goto L83
L92:
	;
	v267 = int32(1)
	v270 = v247 + v267
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if v271 != 0 {
		v247 = v270
		v249 = v249 + v267
		v252 = v271
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L101:
	;
	if v373&int32(255) == int32(48) {
		goto L116
	} else {
		goto L117
	}
L102:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	v372 = v366
	v373 = v371
	v374 = v368
	v375 = v370
	v376 = v369
	goto L101
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(-1)
	v347 = v247 + int32(1)
	if v347 == v323 {
		v672 = v321
		goto L83
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(0)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if v354 != int32(43) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v366 = v347
	v368 = int32(368547758)
	v369 = int32(8)
	v370 = int32(92233720)
	goto L102
L107:
	;
	v372 = v247
	v373 = v354
	v374 = int32(737095516)
	v375 = int32(184467440)
	v376 = int32(15)
	goto L101
L108:
	;
	goto L109
L109:
	;
	v361 = v247 + int32(1)
	if v361 == v323 {
		v672 = v321
		goto L83
	} else {
		goto L110
	}
L110:
	;
	v366 = v361
	v368 = int32(737095516)
	v369 = int32(15)
	v370 = int32(184467440)
	goto L102
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(34)
	if v252&int32(255) == int32(45) {
		goto L177
	} else {
		goto L178
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v556
	v649 = base.I64_extend_i32_u(v520)*int64(10) + base.I64_extend_i32_u(v477)*int64(10000000000) + base.I64_extend_i32_u(v549)&int64(255)
	if v252&int32(255) == int32(45) {
		goto L173
	} else {
		goto L174
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v523
	v630 = base.I64_extend_i32_u(v520) + base.I64_extend_i32_u(v477)*int64(1000000000)
	if v252&int32(255) == int32(45) {
		goto L170
	} else {
		goto L171
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v603
	if v252&int32(255) == int32(45) {
		goto L167
	} else {
		goto L168
	}
L115:
	;
	if base.Ui32(v323) < base.Ui32(v426) {
		goto L127
	} else {
		goto L128
	}
L116:
	;
	v381 = int32(0)
	if v372+int32(1) == v323 {
		v602 = v381
		v603 = v249
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v415 = v373 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v415&int32(255)) {
		v672 = v321
		goto L83
	} else {
		goto L126
	}
L119:
	;
	v387 = v372 + int32(10)
	goto L120
L120:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387-int32(9))), 0, 1))))
	if v404 == int32(48) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v426 = v387
	v430 = v381
	v441 = v387 - int32(9)
	goto L115
L122:
	;
	if v387-int32(8) != v323 {
		v387 = v387 + int32(1)
		goto L120
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	v602 = v381
	v603 = v249
	goto L114
L126:
	;
	v426 = v372 + int32(9)
	v430 = v415 & int32(255)
	v441 = v372 + int32(1)
	goto L115
L127:
	;
	v443 = v323
	goto L129
L128:
	;
	v443 = v426
	goto L129
L129:
	;
	if v441 != v443 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v449 = v430
	v450 = v441
	goto L133
L131:
	;
	v477 = v430
	v478 = v441
	goto L132
L132:
	;
	if v478 == v323 {
		v602 = v477
		v603 = v478
		goto L114
	} else {
		goto L137
	}
L133:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))))
	v464 = (v460 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v464) {
		v602 = v449
		v603 = v450
		goto L114
	} else {
		goto L135
	}
L134:
	;
	v477 = v469
	v478 = v471
	goto L132
L135:
	;
	v469 = v449*int32(10) + v464
	v471 = v450 + int32(1)
	if v471 != v443 {
		v449 = v469
		v450 = v471
		goto L133
	} else {
		goto L136
	}
L136:
	;
	goto L134
L137:
	;
	v490 = v478 + int32(9)
	if base.Ui32(v323) < base.Ui32(v490) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v492 = v323
	goto L140
L139:
	;
	v492 = v490
	goto L140
L140:
	;
	v493 = int32(0)
	v498 = v493
	v502 = v493
	goto L143
L141:
	;
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))))
	v549 = v547 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v549&int32(255)) {
		goto L113
	} else {
		goto L152
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v528
	v537 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v528-v478)<<(uint(int32(2))%32))), 8963936, 4))))
	v540 = base.I64_extend_i32_u(v530) + v537*base.I64_extend_i32_u(v477)
	if v252&int32(255) == int32(45) {
		goto L149
	} else {
		goto L150
	}
L143:
	;
	v510 = v498 + v478
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v515 = (v511 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v515) {
		v528 = v510
		v530 = v502
		goto L142
	} else {
		goto L145
	}
L144:
	;
	if v323 != v492 {
		goto L141
	} else {
		goto L147
	}
L145:
	;
	v520 = v502*int32(10) + v515
	v522 = v498 + int32(1)
	v523 = v478 + v522
	if v523 != v492 {
		v498 = v522
		v502 = v520
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	if v522 == int32(9) {
		goto L113
	} else {
		goto L148
	}
L148:
	;
	v528 = v523
	v530 = v520
	goto L142
L149:
	;
	v546 = int64(0) - v540
	goto L151
L150:
	;
	v546 = v540
	goto L151
L151:
	;
	v705 = v546
	goto L82
L152:
	;
	v554 = v522 + v478
	v556 = v554 + int32(1)
	if v556 == v323 {
		goto L112
	} else {
		goto L153
	}
L153:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))))
	v560 = v558 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v560&int32(255)) {
		goto L112
	} else {
		goto L154
	}
L154:
	;
	v566 = v554 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = v566
	if v566 != v323 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v580 = v560 + v549*int32(10)
	if v477 != v375 {
		goto L162
	} else {
		goto L163
	}
L156:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 1))))
	if base.Ui32((v569-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L111
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if base.Ui32(v375) < base.Ui32(v477) {
		goto L111
	} else {
		goto L161
	}
L159:
	;
	if base.Ui32(v477) <= base.Ui32(v375) {
		goto L155
	} else {
		goto L160
	}
L160:
	;
	goto L111
L161:
	;
	goto L155
L162:
	;
	v705 = base.I64_extend_i32_u(v520)*int64(100) + base.I64_extend_i32_u(v477)*int64(100000000000) + base.I64_extend_i32_u(v580)&int64(255)
	goto L82
L163:
	;
	if base.Ui32(v374) < base.Ui32(v520) {
		goto L111
	} else {
		goto L164
	}
L164:
	;
	if v520 != v374 {
		goto L162
	} else {
		goto L165
	}
L165:
	;
	if base.Ui32(v376) < base.Ui32(v580&int32(255)) {
		goto L111
	} else {
		goto L166
	}
L166:
	;
	goto L162
L167:
	;
	v622 = base.I64_extend_i32_s(int32(0) - v602)
	goto L169
L168:
	;
	v622 = base.I64_extend_i32_u(v602)
	goto L169
L169:
	;
	v705 = v622
	goto L82
L170:
	;
	v636 = int64(0) - v630
	goto L172
L171:
	;
	v636 = v630
	goto L172
L172:
	;
	v705 = v636
	goto L82
L173:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v649) {
		goto L111
	} else {
		goto L176
	}
L174:
	;
	v658 = v649
	goto L175
L175:
	;
	v705 = v658
	goto L82
L176:
	;
	v658 = int64(0) - v649
	goto L175
L177:
	;
	v670 = int64(-9223372036854775807 - 1)
	goto L179
L178:
	;
	v670 = int64(-1)
	goto L179
L179:
	;
	v705 = v670
	goto L82
L180:
	;
	v711 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L4
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v713 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v726 = v711
	goto L7
L184:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))))
	v715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	v718 = v714 & (v715 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v718)
	goto L186
L185:
	;
	goto L186
L186:
	;
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 72, 4)))
	v723 = m.T0[v722].(func(*base.Module, int32, int64, int32) int32)(m, l1, v707, v720)
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L4
	} else {
		goto L187
	}
L187:
	;
	v726 = v723
	goto L7
}
func F__ZN22Item_func_set_user_var14val_int_resultEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v28 int32
	_ = v28
	var v29 float64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v362 int64
	_ = v362
	var v365 int64
	_ = v365
	var v371 int64
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v405 int32
	_ = v405
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v447 int64
	_ = v447
	var v455 int64
	_ = v455
	var v461 int64
	_ = v461
	var v474 int64
	_ = v474
	var v483 int64
	_ = v483
	var v495 int64
	_ = v495
	var v497 int32
	_ = v497
	var v530 int64
	_ = v530
	var v532 int64
	_ = v532
	v3 = int64(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = F__ZN22Item_func_set_user_var5checkEb(m, l0, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	v14 = F__ZN22Item_func_set_user_var6updateEv(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v19 = base.B2i32(v17 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
	if v17 == int32(0) {
		v532 = v3
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v7 + int32(16)
	return v532
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L10
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v40 = v7 + int32(12)
	v53 = m.G0
	v55 = v53 - int32(16)
	goto L16
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v35 = F__ZNK10my_decimal11to_longlongEb(m, v33, int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L11
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v532 = v32
	goto L4
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v532 = base.I64_trunc_sat_f64_s(v29)
	goto L4
L10:
	;
	switch v26 {
	case 0:
		goto L6
	case 1:
		goto L9
	case 2:
		goto L8
	default:
		v532 = v3
		goto L4
	case 4:
		goto L7
	}
L11:
	;
	v532 = v35
	goto L4
L12:
	;
	v532 = v530
	goto L4
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v37
	v530 = int64(0)
	goto L12
L14:
	;
	if v77&int32(255) == int32(45) {
		goto L33
	} else {
		goto L34
	}
L15:
	;
	v146 = v55 + int32(12)
	v148 = v72 + int32(65535)
	goto L14
L16:
	;
	v59 = v55 + int32(12)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v60 == int32(0) {
		v497 = v59
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v72 = v37
	v74 = v37 + int32(65535)
	v77 = v60
	goto L20
L20:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(1)+v77&int32(255))), 0, 1))))
	if v87&int32(8) == int32(0) {
		goto L15
	} else {
		goto L22
	}
L21:
	;
	v497 = v59
	goto L13
L22:
	;
	v92 = int32(1)
	v95 = v72 + v92
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v96 != 0 {
		v72 = v95
		v74 = v74 + v92
		v77 = v96
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L31:
	;
	if v198&int32(255) == int32(48) {
		goto L46
	} else {
		goto L47
	}
L32:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v197 = v191
	v198 = v196
	v199 = v193
	v200 = v195
	v201 = v194
	goto L31
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(-1)
	v172 = v72 + int32(1)
	if v172 == v148 {
		v497 = v146
		goto L13
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(0)
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v179 != int32(43) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v191 = v172
	v193 = int32(368547758)
	v194 = int32(8)
	v195 = int32(92233720)
	goto L32
L37:
	;
	v197 = v72
	v198 = v179
	v199 = int32(737095516)
	v200 = int32(184467440)
	v201 = int32(15)
	goto L31
L38:
	;
	goto L39
L39:
	;
	v186 = v72 + int32(1)
	if v186 == v148 {
		v497 = v146
		goto L13
	} else {
		goto L40
	}
L40:
	;
	v191 = v186
	v193 = int32(737095516)
	v194 = int32(15)
	v195 = int32(184467440)
	goto L32
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(34)
	if v77&int32(255) == int32(45) {
		goto L107
	} else {
		goto L108
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v381
	v474 = base.I64_extend_i32_u(v345)*int64(10) + base.I64_extend_i32_u(v302)*int64(10000000000) + base.I64_extend_i32_u(v374)&int64(255)
	if v77&int32(255) == int32(45) {
		goto L103
	} else {
		goto L104
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v348
	v455 = base.I64_extend_i32_u(v345) + base.I64_extend_i32_u(v302)*int64(1000000000)
	if v77&int32(255) == int32(45) {
		goto L100
	} else {
		goto L101
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v428
	if v77&int32(255) == int32(45) {
		goto L97
	} else {
		goto L98
	}
L45:
	;
	if base.Ui32(v148) < base.Ui32(v251) {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	v206 = int32(0)
	if v197+int32(1) == v148 {
		v427 = v206
		v428 = v74
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v240 = v198 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v240&int32(255)) {
		v497 = v146
		goto L13
	} else {
		goto L56
	}
L49:
	;
	v212 = v197 + int32(10)
	goto L50
L50:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(9))), 0, 1))))
	if v229 == int32(48) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v251 = v212
	v255 = v206
	v266 = v212 - int32(9)
	goto L45
L52:
	;
	if v212-int32(8) != v148 {
		v212 = v212 + int32(1)
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v427 = v206
	v428 = v74
	goto L44
L56:
	;
	v251 = v197 + int32(9)
	v255 = v240 & int32(255)
	v266 = v197 + int32(1)
	goto L45
L57:
	;
	v268 = v148
	goto L59
L58:
	;
	v268 = v251
	goto L59
L59:
	;
	if v266 != v268 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v274 = v255
	v275 = v266
	goto L63
L61:
	;
	v302 = v255
	v303 = v266
	goto L62
L62:
	;
	if v303 == v148 {
		v427 = v302
		v428 = v303
		goto L44
	} else {
		goto L67
	}
L63:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	v289 = (v285 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v289) {
		v427 = v274
		v428 = v275
		goto L44
	} else {
		goto L65
	}
L64:
	;
	v302 = v294
	v303 = v296
	goto L62
L65:
	;
	v294 = v274*int32(10) + v289
	v296 = v275 + int32(1)
	if v296 != v268 {
		v274 = v294
		v275 = v296
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v315 = v303 + int32(9)
	if base.Ui32(v148) < base.Ui32(v315) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v317 = v148
	goto L70
L69:
	;
	v317 = v315
	goto L70
L70:
	;
	v318 = int32(0)
	v323 = v318
	v327 = v318
	goto L73
L71:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))))
	v374 = v372 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v374&int32(255)) {
		goto L43
	} else {
		goto L82
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v353
	v362 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v353-v303)<<(uint(int32(2))%32))), 8963936, 4))))
	v365 = base.I64_extend_i32_u(v355) + v362*base.I64_extend_i32_u(v302)
	if v77&int32(255) == int32(45) {
		goto L79
	} else {
		goto L80
	}
L73:
	;
	v335 = v323 + v303
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 1))))
	v340 = (v336 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v340) {
		v353 = v335
		v355 = v327
		goto L72
	} else {
		goto L75
	}
L74:
	;
	if v148 != v317 {
		goto L71
	} else {
		goto L77
	}
L75:
	;
	v345 = v327*int32(10) + v340
	v347 = v323 + int32(1)
	v348 = v303 + v347
	if v348 != v317 {
		v323 = v347
		v327 = v345
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	if v347 == int32(9) {
		goto L43
	} else {
		goto L78
	}
L78:
	;
	v353 = v348
	v355 = v345
	goto L72
L79:
	;
	v371 = int64(0) - v365
	goto L81
L80:
	;
	v371 = v365
	goto L81
L81:
	;
	v530 = v371
	goto L12
L82:
	;
	v379 = v347 + v303
	v381 = v379 + int32(1)
	if v381 == v148 {
		goto L42
	} else {
		goto L83
	}
L83:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	v385 = v383 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v385&int32(255)) {
		goto L42
	} else {
		goto L84
	}
L84:
	;
	v391 = v379 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v391
	if v391 != v148 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v405 = v385 + v374*int32(10)
	if v302 != v200 {
		goto L92
	} else {
		goto L93
	}
L86:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if base.Ui32((v394-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L41
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v200) < base.Ui32(v302) {
		goto L41
	} else {
		goto L91
	}
L89:
	;
	if base.Ui32(v302) <= base.Ui32(v200) {
		goto L85
	} else {
		goto L90
	}
L90:
	;
	goto L41
L91:
	;
	goto L85
L92:
	;
	v530 = base.I64_extend_i32_u(v345)*int64(100) + base.I64_extend_i32_u(v302)*int64(100000000000) + base.I64_extend_i32_u(v405)&int64(255)
	goto L12
L93:
	;
	if base.Ui32(v199) < base.Ui32(v345) {
		goto L41
	} else {
		goto L94
	}
L94:
	;
	if v345 != v199 {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	if base.Ui32(v201) < base.Ui32(v405&int32(255)) {
		goto L41
	} else {
		goto L96
	}
L96:
	;
	goto L92
L97:
	;
	v447 = base.I64_extend_i32_s(int32(0) - v427)
	goto L99
L98:
	;
	v447 = base.I64_extend_i32_u(v427)
	goto L99
L99:
	;
	v530 = v447
	goto L12
L100:
	;
	v461 = int64(0) - v455
	goto L102
L101:
	;
	v461 = v455
	goto L102
L102:
	;
	v530 = v461
	goto L12
L103:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v474) {
		goto L41
	} else {
		goto L106
	}
L104:
	;
	v483 = v474
	goto L105
L105:
	;
	v530 = v483
	goto L12
L106:
	;
	v483 = int64(0) - v474
	goto L105
L107:
	;
	v495 = int64(-9223372036854775807 - 1)
	goto L109
L108:
	;
	v495 = int64(-1)
	goto L109
L109:
	;
	v530 = v495
	goto L12
}
func F__ZN22Item_func_set_user_var15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 360, 4)))
		m.T0[v7].(func(*base.Module, int32, int32))(m, v5, l2)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			if v10 == int32(0) {
				return
			} else {
				v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8))) = v13
				return
			}
		}
	} else {
		F__ZN4Item15make_send_fieldEP3THDP10Send_field(m, l0, l1, l2)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN22Item_func_set_user_var24register_field_in_bitmapEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v3 != 0 {
		if l1 == int32(0) {
			return int32(1)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 100, 2))))
			v14 = v8 + int32(base.Ui32(v9)>>(uint(int32(3))%32))&int32(8184)
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v15 | int64(1)<<(uint(base.I64_extend_i32_u(v9))%64)
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZN22Item_func_vec_fromtextD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16839512)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN22Item_static_float_func22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m, l0, l1, l2, l0+int32(96))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN22Item_timestamp_literal13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v7 + int32(22)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v23 = F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m, l0+int32(88), v7+int32(4), v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v25 = int32(m.ExcTag)
		v26 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))))
		if v29 == int32(1) {
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))) = uint8(v32)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			F_my_free(m, v34)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v25)
					m.ExcVals[0] = uint64(v26)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v25)
				m.ExcVals[0] = uint64(v26)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v23 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(0)
		} else {
		}
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
		v51 = F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m, v7+int32(4), l1, v50)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			v53 = int32(m.ExcTag)
			v54 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))))
			if v57 == int32(1) {
				v60 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))) = uint8(v60)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				F_my_free(m, v62)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v53)
					m.ExcVals[0] = uint64(v54)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))))
			if v72 == int32(1) {
				v75 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 1))) = uint8(v75)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				F_my_free(m, v77)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(32)
					return v51
				}
			} else {
				m.G0 = v7 + int32(32)
				return v51
			}
		}
	}
}
func F__ZN22Item_timestamp_literal7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v56 int64
	_ = v56
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v111 int64
	_ = v111
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v14 == int32(1) {
		v19 = base.AtomicLoad32_8u(m, int32(27458040), int32(0))
		if v19&int32(1) != 0 {
			v38 = int32(-2)
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
			if base.B2i32(v40&int32(1) == int32(0))&base.B2i32(v46 < int64(0)) != 0 {
				v69 = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
				v79 = v69
			} else {
				v51 = v46 >> (uint(int64(63)) % 64)
				if v40&int32(1) != 0 {
					v56 = v46
				} else {
					v56 = v46 ^ v51 - v51
				}
				v63 = F_number_to_datetime_or_date(m, v56, int32(0), v8+int32(8), int64(0), v8+int32(44))
				mBase = m.M
				if v63 == int64(-1) {
					v69 = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
					v79 = v69
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
					if v67 != 0 {
						v79 = v67
					} else {
						v69 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
						v79 = v69
					}
				}
			}
			if v79 == int32(1) {
				v87 = v8 + int32(8)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
				v90 = int32(100)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
				v93 = int32(10000)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
				v111 = base.I64_extend_i32_u(v88+(v89*v90+v92*v93)) + base.I64_extend_i32_u(v98+(v99*v90+v102*v93))*int64(1000000)
			} else {
				v111 = int64(0)
			}
			m.G0 = v8 + int32(48)
			return v111
		} else {
			v23 = F___cxa_guard_acquire(m, int32(27458040))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int64(0)
			} else {
				if v23 == int32(0) {
					v38 = int32(-2)
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
					if base.B2i32(v40&int32(1) == int32(0))&base.B2i32(v46 < int64(0)) != 0 {
						v69 = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
						v79 = v69
					} else {
						v51 = v46 >> (uint(int64(63)) % 64)
						if v40&int32(1) != 0 {
							v56 = v46
						} else {
							v56 = v46 ^ v51 - v51
						}
						v63 = F_number_to_datetime_or_date(m, v56, int32(0), v8+int32(8), int64(0), v8+int32(44))
						mBase = m.M
						if v63 == int64(-1) {
							v69 = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
							v79 = v69
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
							if v67 != 0 {
								v79 = v67
							} else {
								v69 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
								v79 = v69
							}
						}
					}
					if v79 == int32(1) {
						v87 = v8 + int32(8)
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
						v90 = int32(100)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
						v93 = int32(10000)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
						v111 = base.I64_extend_i32_u(v88+(v89*v90+v92*v93)) + base.I64_extend_i32_u(v98+(v99*v90+v102*v93))*int64(1000000)
					} else {
						v111 = int64(0)
					}
					m.G0 = v8 + int32(48)
					return v111
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8))) = int64(0)
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))) = uint8(v33)
					F___cxa_guard_release(m, int32(27458040))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int64(0)
					} else {
						v38 = int32(-2)
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
						if base.B2i32(v40&int32(1) == int32(0))&base.B2i32(v46 < int64(0)) != 0 {
							v69 = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
							v79 = v69
						} else {
							v51 = v46 >> (uint(int64(63)) % 64)
							if v40&int32(1) != 0 {
								v56 = v46
							} else {
								v56 = v46 ^ v51 - v51
							}
							v63 = F_number_to_datetime_or_date(m, v56, int32(0), v8+int32(8), int64(0), v8+int32(44))
							mBase = m.M
							if v63 == int64(-1) {
								v69 = v38
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
								v79 = v69
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
								if v67 != 0 {
									v79 = v67
								} else {
									v69 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v69
									v79 = v69
								}
							}
						}
						if v79 == int32(1) {
							v87 = v8 + int32(8)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
							v90 = int32(100)
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
							v93 = int32(10000)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							v111 = base.I64_extend_i32_u(v88+(v89*v90+v92*v93)) + base.I64_extend_i32_u(v98+(v99*v90+v102*v93))*int64(1000000)
						} else {
							v111 = int64(0)
						}
						m.G0 = v8 + int32(48)
						return v111
					}
				}
			}
		}
	} else {
		v76 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v8+int32(8), v13, l0+int32(88))
		mBase = m.M
		v77 = m.ExcPending
		if v77 != 0 {
			return int64(0)
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 4)))
			v79 = v78
			if v79 == int32(1) {
				v87 = v8 + int32(8)
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
				v90 = int32(100)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
				v93 = int32(10000)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
				v111 = base.I64_extend_i32_u(v88+(v89*v90+v92*v93)) + base.I64_extend_i32_u(v98+(v99*v90+v102*v93))*int64(1000000)
			} else {
				v111 = int64(0)
			}
			m.G0 = v8 + int32(48)
			return v111
		}
	}
}
func F__ZN22Item_timestamp_literal7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))))
	if v16 == int32(1) {
		v21 = base.AtomicLoad32_8u(m, int32(27458040), int32(0))
		if v21&int32(1) != 0 {
			v40 = int32(-2)
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
			if base.B2i32(v42&int32(1) == int32(0))&base.B2i32(v48 < int64(0)) != 0 {
				v70 = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
				v82 = v70
			} else {
				v53 = v48 >> (uint(int64(63)) % 64)
				if v42&int32(1) != 0 {
					v58 = v48
				} else {
					v58 = v48 ^ v53 - v53
				}
				v65 = F_number_to_datetime_or_date(m, v58, int32(0), v10+int32(8), int64(0), v10+int32(44))
				mBase = m.M
				if v65 == int64(-1) {
					v70 = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
					v82 = v70
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
					if v69 != 0 {
						v82 = v69
					} else {
						v70 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
						v82 = v70
					}
				}
			}
			if v82 == int32(1) {
				v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v91) <= base.Ui32(int32(29)) {
					v97 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						if v97 != 0 {
						} else {
							v100 = v10 + int32(8)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
							v105 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
							v107 = int32(100)
							v108 = base.I32_div_u_s(v104, v107)
							v111 = int32(1)
							v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
							v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
							v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
							v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
							v132 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
							v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
							v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
							v139 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
							v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
							if v88 == int32(39) {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
								if v149 != 0 {
									v150 = int32(6)
								} else {
									v150 = int32(0)
								}
								v151 = v150
							} else {
								v151 = v88
							}
							v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
							v153 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
							v155 = int32(1)
							v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
							v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
							if v151 != 0 {
								v164 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
								v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
								v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
								v172 = base.I64_div_s(v166, v171)
								v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
								mBase = m.M
								v179 = v176
							} else {
								v179 = v101 + int32(19)
							}
							v180 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
						}
						v185 = l1
						m.G0 = v10 + int32(48)
						return v185
					}
				} else {
					v100 = v10 + int32(8)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
					v105 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
					v107 = int32(100)
					v108 = base.I32_div_u_s(v104, v107)
					v111 = int32(1)
					v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
					v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
					v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
					v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
					v132 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
					v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
					v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
					v139 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
					if v88 == int32(39) {
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
						if v149 != 0 {
							v150 = int32(6)
						} else {
							v150 = int32(0)
						}
						v151 = v150
					} else {
						v151 = v88
					}
					v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
					v153 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
					v155 = int32(1)
					v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
					v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
					if v151 != 0 {
						v164 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
						v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
						v172 = base.I64_div_s(v166, v171)
						v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
						mBase = m.M
						v179 = v176
					} else {
						v179 = v101 + int32(19)
					}
					v180 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
					v185 = l1
					m.G0 = v10 + int32(48)
					return v185
				}
			} else {
				v185 = int32(0)
				m.G0 = v10 + int32(48)
				return v185
			}
		} else {
			v25 = F___cxa_guard_acquire(m, int32(27458040))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 == int32(0) {
					v40 = int32(-2)
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
					if base.B2i32(v42&int32(1) == int32(0))&base.B2i32(v48 < int64(0)) != 0 {
						v70 = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
						v82 = v70
					} else {
						v53 = v48 >> (uint(int64(63)) % 64)
						if v42&int32(1) != 0 {
							v58 = v48
						} else {
							v58 = v48 ^ v53 - v53
						}
						v65 = F_number_to_datetime_or_date(m, v58, int32(0), v10+int32(8), int64(0), v10+int32(44))
						mBase = m.M
						if v65 == int64(-1) {
							v70 = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
							v82 = v70
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
							if v69 != 0 {
								v82 = v69
							} else {
								v70 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
								v82 = v70
							}
						}
					}
					if v82 == int32(1) {
						v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if base.Ui32(v91) <= base.Ui32(int32(29)) {
							v97 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return int32(0)
							} else {
								if v97 != 0 {
								} else {
									v100 = v10 + int32(8)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
									v105 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
									v107 = int32(100)
									v108 = base.I32_div_u_s(v104, v107)
									v111 = int32(1)
									v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
									v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
									v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
									v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
									v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
									v132 = int32(32)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
									v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
									v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
									v139 = int32(58)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
									v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
									if v88 == int32(39) {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
										if v149 != 0 {
											v150 = int32(6)
										} else {
											v150 = int32(0)
										}
										v151 = v150
									} else {
										v151 = v88
									}
									v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
									v153 = int32(58)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
									v155 = int32(1)
									v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
									v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
									if v151 != 0 {
										v164 = int32(46)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
										v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
										v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
										v172 = base.I64_div_s(v166, v171)
										v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
										mBase = m.M
										v179 = v176
									} else {
										v179 = v101 + int32(19)
									}
									v180 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
								}
								v185 = l1
								m.G0 = v10 + int32(48)
								return v185
							}
						} else {
							v100 = v10 + int32(8)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
							v105 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
							v107 = int32(100)
							v108 = base.I32_div_u_s(v104, v107)
							v111 = int32(1)
							v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
							v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
							v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
							v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
							v132 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
							v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
							v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
							v139 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
							v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
							if v88 == int32(39) {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
								if v149 != 0 {
									v150 = int32(6)
								} else {
									v150 = int32(0)
								}
								v151 = v150
							} else {
								v151 = v88
							}
							v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
							v153 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
							v155 = int32(1)
							v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
							v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
							if v151 != 0 {
								v164 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
								v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
								v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
								v172 = base.I64_div_s(v166, v171)
								v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
								mBase = m.M
								v179 = v176
							} else {
								v179 = v101 + int32(19)
							}
							v180 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
							v185 = l1
							m.G0 = v10 + int32(48)
							return v185
						}
					} else {
						v185 = int32(0)
						m.G0 = v10 + int32(48)
						return v185
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8))) = int64(0)
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))) = uint8(v35)
					F___cxa_guard_release(m, int32(27458040))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v40 = int32(-2)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27458032, 0, 1))))
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27458024, 0, 8)))
						if base.B2i32(v42&int32(1) == int32(0))&base.B2i32(v48 < int64(0)) != 0 {
							v70 = v40
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
							v82 = v70
						} else {
							v53 = v48 >> (uint(int64(63)) % 64)
							if v42&int32(1) != 0 {
								v58 = v48
							} else {
								v58 = v48 ^ v53 - v53
							}
							v65 = F_number_to_datetime_or_date(m, v58, int32(0), v10+int32(8), int64(0), v10+int32(44))
							mBase = m.M
							if v65 == int64(-1) {
								v70 = v40
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
								v82 = v70
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
								if v69 != 0 {
									v82 = v69
								} else {
									v70 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v70
									v82 = v70
								}
							}
						}
						if v82 == int32(1) {
							v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v91) <= base.Ui32(int32(29)) {
								v97 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									return int32(0)
								} else {
									if v97 != 0 {
									} else {
										v100 = v10 + int32(8)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
										v105 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
										v107 = int32(100)
										v108 = base.I32_div_u_s(v104, v107)
										v111 = int32(1)
										v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
										v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
										v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
										v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
										v132 = int32(32)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
										v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
										v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
										v139 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
										v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
										if v88 == int32(39) {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
											if v149 != 0 {
												v150 = int32(6)
											} else {
												v150 = int32(0)
											}
											v151 = v150
										} else {
											v151 = v88
										}
										v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
										v153 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
										v155 = int32(1)
										v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
										v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
										if v151 != 0 {
											v164 = int32(46)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
											v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
											v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
											v172 = base.I64_div_s(v166, v171)
											v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
											mBase = m.M
											v179 = v176
										} else {
											v179 = v101 + int32(19)
										}
										v180 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
									}
									v185 = l1
									m.G0 = v10 + int32(48)
									return v185
								}
							} else {
								v100 = v10 + int32(8)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
								v105 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
								v107 = int32(100)
								v108 = base.I32_div_u_s(v104, v107)
								v111 = int32(1)
								v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
								v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
								v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
								v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
								v132 = int32(32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
								v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
								v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
								v139 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
								v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
								if v88 == int32(39) {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
									if v149 != 0 {
										v150 = int32(6)
									} else {
										v150 = int32(0)
									}
									v151 = v150
								} else {
									v151 = v88
								}
								v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
								v153 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
								v155 = int32(1)
								v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
								v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
								v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
								if v151 != 0 {
									v164 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
									v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
									v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
									v172 = base.I64_div_s(v166, v171)
									v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
									mBase = m.M
									v179 = v176
								} else {
									v179 = v101 + int32(19)
								}
								v180 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
								v185 = l1
								m.G0 = v10 + int32(48)
								return v185
							}
						} else {
							v185 = int32(0)
							m.G0 = v10 + int32(48)
							return v185
						}
					}
				}
			}
		}
	} else {
		v78 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v10+int32(8), v15, l0+int32(88))
		mBase = m.M
		v79 = m.ExcPending
		if v79 != 0 {
			return int32(0)
		} else {
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 32, 4)))
			v82 = v80
			if v82 == int32(1) {
				v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v91) <= base.Ui32(int32(29)) {
					v97 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
					mBase = m.M
					v98 = m.ExcPending
					if v98 != 0 {
						return int32(0)
					} else {
						if v97 != 0 {
						} else {
							v100 = v10 + int32(8)
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
							v105 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
							v107 = int32(100)
							v108 = base.I32_div_u_s(v104, v107)
							v111 = int32(1)
							v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
							v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
							v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
							v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
							v132 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
							v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
							v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
							v139 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
							v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
							if v88 == int32(39) {
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
								if v149 != 0 {
									v150 = int32(6)
								} else {
									v150 = int32(0)
								}
								v151 = v150
							} else {
								v151 = v88
							}
							v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
							v153 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
							v155 = int32(1)
							v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
							v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
							if v151 != 0 {
								v164 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
								v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
								v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
								v172 = base.I64_div_s(v166, v171)
								v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
								mBase = m.M
								v179 = v176
							} else {
								v179 = v101 + int32(19)
							}
							v180 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
						}
						v185 = l1
						m.G0 = v10 + int32(48)
						return v185
					}
				} else {
					v100 = v10 + int32(8)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
					v105 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))) = uint8(v105)
					v107 = int32(100)
					v108 = base.I32_div_u_s(v104, v107)
					v111 = int32(1)
					v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108&int32(255)<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))) = uint16(v113)
					v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104-v108*v107)&int32(65535)<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2, 2))) = uint16(v122)
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 7, 1))) = uint8(v105)
					v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 5, 2))) = uint16(v129)
					v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 1))))
					v132 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10, 1))) = uint8(v132)
					v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v136)
					v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
					v139 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 13, 1))) = uint8(v139)
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(v111)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 11, 2))) = uint16(v143)
					if v88 == int32(39) {
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4)))
						if v149 != 0 {
							v150 = int32(6)
						} else {
							v150 = int32(0)
						}
						v151 = v150
					} else {
						v151 = v88
					}
					v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 1))))
					v153 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 1))) = uint8(v153)
					v155 = int32(1)
					v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152<<(uint(v155)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 14, 2))) = uint16(v157)
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 1))))
					v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159<<(uint(v155)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 17, 2))) = uint16(v162)
					if v151 != 0 {
						v164 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 19, 1))) = uint8(v164)
						v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 24, 4))))
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v151)<<(uint(int32(3))%32))), 18548192, 8)))
						v172 = base.I64_div_s(v166, v171)
						v176 = F_fmt_usec(m, base.I32_wrap_i64(v172), v101+int32(20), v151)
						mBase = m.M
						v179 = v176
					} else {
						v179 = v101 + int32(19)
					}
					v180 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v180)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v179 - v101
					v185 = l1
					m.G0 = v10 + int32(48)
					return v185
				}
			} else {
				v185 = int32(0)
				m.G0 = v10 + int32(48)
				return v185
			}
		}
	}
}
