package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wait(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	v9 = int32(-100)
	goto L4
L1:
	;
	return
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 == v38 {
		goto L21
	} else {
		goto L22
	}
L3:
	;
	goto L18
L4:
	;
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if l1 != 0 {
		goto L3
	} else {
		goto L17
	}
L6:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 != l2 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	v13 = base.AtomicFence(m)
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v15 != l2 {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	v17 = base.AtomicFence(m)
	v19 = v9 + int32(2)
	if v19 != 0 {
		v9 = v19
		goto L4
	} else {
		goto L16
	}
L16:
	;
	goto L5
L17:
	;
	v37 = int32(1)
	goto L2
L18:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v30 = base.AtomicRmwCmpxchg32(m, l1, int32(0), v26, v26+int32(1))
	if v26 != v30 {
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v37 = int32(0)
	goto L2
L20:
	;
	goto L19
L21:
	;
	goto L24
L22:
	;
	goto L23
L23:
	;
	if v37 != 0 {
		goto L1
	} else {
		goto L27
	}
L24:
	;
	v45 = F___wasilibc_futex_wait_wasix(m, l0, l2, int64(-1))
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v46 == l2 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	goto L25
L27:
	;
	goto L28
L28:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v60 = base.AtomicRmwCmpxchg32(m, l1, int32(0), v56, v56-int32(1))
	if v56 != v60 {
		goto L28
	} else {
		goto L30
	}
L29:
	;
	goto L1
L30:
	;
	goto L29
}
func F___wasilibc_futex_wait_wasix(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l0&int32(3) != 0 {
		v39 = int32(-28)
		m.G0 = v8 + int32(32)
		return v39
	} else {
		v13 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))) = uint8(v13)
		if int64(0) < l2 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = l2
			v21 = int32(1)
		} else {
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v19)
			v21 = int32(0)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v21)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l1 != v24 {
			v39 = int32(-6)
			m.G0 = v8 + int32(32)
			return v39
		} else {
			v30 = m.Wasix_32v1.Futex_wait(m, l0, l1, v8+int32(8), v8+int32(31))
			mBase = m.M
			if v30&int32(65535) != 0 {
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 31, 1))))
				if v33 != 0 {
					v39 = int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v34 != l1 {
						v39 = int32(0)
					} else {
						v39 = int32(-73)
					}
				}
				m.G0 = v8 + int32(32)
				return v39
			}
		}
	}
}
func F___wasm_signal(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	v5 = m.G0
	v6 = int32(32)
	v7 = v5 - v6
	m.G0 = v7
	if base.Ui32(l0-v6) < base.Ui32(int32(3)) {
		m.G0 = v7 + int32(32)
		return
	} else {
		if base.Ui32(l0-int32(65)) < base.Ui32(int32(-64)) {
			m.G0 = v7 + int32(32)
			return
		} else {
			v17 = int32(18772224)
			F___lock(m, v17)
			mBase = m.M
			v20 = l0 * int32(20)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 18772240, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v21
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(18772252))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(16))), 0, 8))) = v27
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 18772244, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v29
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4)))
			if int32(0) <= v33 {
			} else {
				for {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4)))
					v42 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v38, v38+int32(2147483647))
					if v38 != v42 {
						continue
					} else {
						break
					}
					break
				}
				if v38 == int32(-2147483647) {
				} else {
					F___wasilibc_futex_wake_wasix(m, v17, int32(1))
					mBase = m.M
				}
			}
			if v21 != 0 {
				m.T0[v21].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					m.G0 = v7 + int32(32)
					return
				}
			} else {
				v52 = base.AtomicFence(m)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772224, 0, 4))) = int32(1)
				v56 = base.AtomicFence(m)
				F___wasi_callback_signal(m, int32(8688316))
				mBase = m.M
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773540, 0, 4)))
				m.T0[v60].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return
				} else {
					F___wasi_callback_signal(m, int32(8578681))
					mBase = m.M
					m.G0 = v7 + int32(32)
					return
				}
			}
		}
	}
}
func F_wait_for_free_space(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	if l1 == int32(0) {
		v10 = m.G1
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(368))), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(60)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = l0
		F_my_error(m, int32(20), int32(2116), v6+int32(16))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(2576980377660)
			F_my_printf_error(m, int32(20), int32(8501964), int32(2116), v6)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18494076, 0, 4)))
				m.T0[v38].(func(*base.Module, int32))(m, int32(60))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return
				} else {
					m.G0 = v6 + int32(32)
					return
				}
			}
		}
	} else {
		v26 = base.I32_rem_s(l1, int32(10))
		if v26 != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18494076, 0, 4)))
			m.T0[v38].(func(*base.Module, int32))(m, int32(60))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				m.G0 = v6 + int32(32)
				return
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(2576980377660)
			F_my_printf_error(m, int32(20), int32(8501964), int32(2116), v6)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18494076, 0, 4)))
				m.T0[v38].(func(*base.Module, int32))(m, int32(60))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return
				} else {
					m.G0 = v6 + int32(32)
					return
				}
			}
		}
	}
}
func F_wild_compare(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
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
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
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
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v341 int32
	_ = v341
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v10 == int32(0) {
		v325 = l0
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v341
L2:
	;
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	v341 = base.B2i32(v334 != int32(0))
	goto L1
L3:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460240, 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18551569, 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18551568, 0, 1))))
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l2 != 0 {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	v19 = l0
	v20 = l1
	v22 = v10
	goto L8
L6:
	;
	goto L7
L7:
	;
	v108 = l0
	v109 = l1
	v111 = v10
	goto L43
L8:
	;
	v29 = v22 & int32(255)
	if base.B2i32(v29 != v18)&base.B2i32(v29 != v16) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v94 = int32(1)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v95 == int32(0) {
		v341 = v94
		goto L1
	} else {
		goto L34
	}
L11:
	;
	v36 = v20 + int32(1)
	if v29 != v16 {
		v184 = v19
		v185 = v36
		goto L4
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v38 = v19
	v39 = v20
	v41 = v22
	goto L16
L14:
	;
	v85 = v19
	v86 = v36
	goto L10
L15:
	;
	if v70 == int32(0) {
		v325 = v69
		goto L2
	} else {
		goto L32
	}
L16:
	;
	if v14 != v41&int32(255) {
		v61 = v38
		v62 = v41
		v63 = v39
		goto L18
	} else {
		goto L19
	}
L17:
	;
	return int32(1)
L18:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v64 == v62&int32(255) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	if v50 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v61 = v38
	v62 = v14
	v63 = v39
	goto L18
L21:
	;
	goto L22
L22:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v14 != v53 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(1)
L24:
	;
	goto L25
L25:
	;
	v57 = int32(1)
	v61 = v38 + v57
	v62 = v50
	v63 = v39 + v57
	goto L18
L26:
	;
	v69 = v61 + int32(1)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	if v70 == int32(0) {
		goto L15
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L17
L29:
	;
	if v70 == v18 {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	if v70 == v16 {
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v38 = v69
	v39 = v63 + int32(1)
	v41 = v70
	goto L16
L32:
	;
	v83 = v63 + int32(2)
	if v70 != v16 {
		v184 = v69
		v185 = v83
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v85 = v69
	v86 = v83
	goto L10
L34:
	;
	if v95 == v18 {
		v341 = v94
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v100 = v85 + int32(1)
	if v95 != v14 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v106 = v100
	goto L38
L37:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
	if v104 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v107 != 0 {
		v19 = v106
		v20 = v86
		v22 = v107
		goto L8
	} else {
		goto L42
	}
L39:
	;
	v105 = v85 + int32(2)
	goto L41
L40:
	;
	v105 = v100
	goto L41
L41:
	;
	v106 = v105
	goto L38
L42:
	;
	v325 = v106
	goto L2
L43:
	;
	v118 = v111 & int32(255)
	if base.B2i32(v118 != v18)&base.B2i32(v118 != v16) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v325 = v182
	goto L2
L45:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	if v176 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L46:
	;
	v125 = v109 + int32(1)
	if v118 == v16 {
		v167 = v108
		v168 = v125
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v127 = v108
	v128 = v109
	v130 = v111
	goto L50
L49:
	;
	v184 = v108
	v185 = v125
	goto L4
L50:
	;
	if v14 != v130&int32(255) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v154 == int32(0) {
		v325 = v153
		goto L2
	} else {
		goto L66
	}
L52:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v146 != v144&int32(255) {
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v144 = v130
	v145 = v128
	goto L52
L54:
	;
	goto L55
L55:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 1))))
	if v141 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v142 = v128 + int32(1)
	goto L58
L57:
	;
	v142 = v128
	goto L58
L58:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v144 = v143
	v145 = v142
	goto L52
L59:
	;
	return int32(1)
L60:
	;
	goto L61
L61:
	;
	v153 = v127 + int32(1)
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 1, 1))))
	if v154 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L51
L63:
	;
	if v154 == v18 {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	if v154 != v16 {
		v127 = v153
		v128 = v145 + int32(1)
		v130 = v154
		goto L50
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	v165 = v145 + int32(2)
	if v154 != v16 {
		v184 = v153
		v185 = v165
		goto L4
	} else {
		goto L67
	}
L67:
	;
	v167 = v153
	v168 = v165
	goto L45
L68:
	;
	return int32(1)
L69:
	;
	goto L70
L70:
	;
	v182 = v167 + int32(1)
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v183 != 0 {
		v108 = v182
		v109 = v168
		v111 = v183
		goto L43
	} else {
		goto L71
	}
L71:
	;
	goto L44
L72:
	;
	v195 = v184 - int32(1)
	goto L75
L73:
	;
	v208 = v184
	goto L74
L74:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	v218 = base.B2i32(v217 == v18)
	v219 = int32(0)
	if base.B2i32(v218 == v219)&base.B2i32(v217 != v16) == v219 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	v205 = v195 + int32(1)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v206 == v18 {
		v195 = v205
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v208 = v205
	goto L74
L77:
	;
	goto L76
L78:
	;
	v225 = v208
	v226 = v185
	v229 = v218
	goto L81
L79:
	;
	v285 = v208
	v286 = v185
	v290 = v217
	goto L80
L80:
	;
	v294 = int32(0)
	if v290 == v294 {
		v341 = v294
		goto L1
	} else {
		goto L98
	}
L81:
	;
	if v229&int32(1) != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v285 = v271
	v286 = v281
	v290 = v282
	goto L80
L83:
	;
	v281 = v226 + int32(1)
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 1))))
	v283 = base.B2i32(v282 == v18)
	if v282 == v18 {
		v225 = v271
		v226 = v281
		v229 = v283
		goto L81
	} else {
		goto L96
	}
L84:
	;
	if l2 == int32(0) {
		v271 = v225
		goto L83
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if l2 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	v240 = v225 - int32(1)
	goto L88
L88:
	;
	v250 = v240 + int32(1)
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	if v251 == v18 {
		v240 = v250
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v271 = v250
	goto L83
L90:
	;
	goto L89
L91:
	;
	if v253&int32(255) == int32(0) {
		v341 = int32(1)
		goto L1
	} else {
		goto L95
	}
L92:
	;
	if v253&int32(255) != v14 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	if v259 == int32(0) {
		goto L91
	} else {
		goto L94
	}
L94:
	;
	v271 = v225 + int32(2)
	goto L83
L95:
	;
	v271 = v225 + int32(1)
	goto L83
L96:
	;
	if v282 == v16 {
		v225 = v271
		v226 = v281
		v229 = v283
		goto L81
	} else {
		goto L97
	}
L97:
	;
	goto L82
L98:
	;
	if v290 == v14 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 1, 1))))
	if v298 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v302 = v290
	goto L101
L101:
	;
	v305 = v285
	goto L108
L102:
	;
	v299 = v298
	goto L104
L103:
	;
	v299 = v14
	goto L104
L104:
	;
	if l2 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v300 = v14
	goto L107
L106:
	;
	v300 = v299
	goto L107
L107:
	;
	v302 = v300
	goto L101
L108:
	;
	v315 = v305 + int32(1)
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	if v302&int32(255) != v316 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v341 = v294
	goto L1
L110:
	;
	v319 = v316
	goto L112
L111:
	;
	v319 = int32(0)
	goto L112
L112:
	;
	if v319 != 0 {
		v305 = v315
		goto L108
	} else {
		goto L113
	}
L113:
	;
	if v316 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	return int32(1)
L115:
	;
	goto L116
L116:
	;
	v324 = F_wild_compare(m, v305, v286, l2)
	mBase = m.M
	if v324 != 0 {
		v305 = v315
		goto L108
	} else {
		goto L117
	}
L117:
	;
	goto L109
}
func F_wmemcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	v4 = int32(0)
	if l2 == v4 {
		v28 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v28
L2:
	;
	v9 = l0
	v10 = l1
	v11 = l2
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v15 == v16 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v28 = v15 - v16
	goto L1
L5:
	;
	v18 = int32(4)
	v23 = v11 - int32(1)
	if v23 != 0 {
		v9 = v9 + v18
		v10 = v10 + v18
		v11 = v23
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v28 = v4
	goto L1
}
func F_wolfCrypt_Cleanup(m *base.Module) int32 {
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v1 = int32(0)
	v4 = int32(1)
	v6 = base.AtomicRmwSub32(m, int32(18998136), v1, v4)
	v8 = v6 - v4
	if v8 == v4 {
		v12 = F_wc_LoggingCleanup(m)
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v18 = base.AtomicRmwSub32(m, int32(18998136), int32(0), int32(1))
			return v12
		}
	} else {
		if v8 < int32(0) {
			v25 = base.AtomicRmwAdd32(m, int32(18998136), int32(0), int32(1))
			v27 = int32(-1007)
		} else {
			v27 = v1
		}
		return v27
	}
}
func F_write_block_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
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
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int64
	_ = v69
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v341 int32
	_ = v341
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v456 int32
	_ = v456
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v485 int32
	_ = v485
	var v493 int32
	_ = v493
	var v507 int32
	_ = v507
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v606 int32
	_ = v606
	var v614 int32
	_ = v614
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v756 int32
	_ = v756
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v805 int32
	_ = v805
	var v845 int32
	_ = v845
	var v871 int32
	_ = v871
	var v879 int32
	_ = v879
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1101 int64
	_ = v1101
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1189 int32
	_ = v1189
	var v1194 int32
	_ = v1194
	var v1195 int64
	_ = v1195
	var v1197 int64
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1228 int32
	_ = v1228
	var v1258 int32
	_ = v1258
	var v1263 int32
	_ = v1263
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1293 int32
	_ = v1293
	var v1294 int64
	_ = v1294
	var v1297 int64
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1319 int32
	_ = v1319
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1352 int32
	_ = v1352
	var v1357 int32
	_ = v1357
	var v1358 int64
	_ = v1358
	var v1360 int64
	_ = v1360
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1374 int32
	_ = v1374
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1381 int32
	_ = v1381
	var v1402 int32
	_ = v1402
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1429 int32
	_ = v1429
	var v1455 int32
	_ = v1455
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1474 int32
	_ = v1474
	var v1475 int64
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1482 int64
	_ = v1482
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1512 int64
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1520 int32
	_ = v1520
	var v1523 int64
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1546 int64
	_ = v1546
	var v1547 int64
	_ = v1547
	var v1548 int64
	_ = v1548
	var v1549 int64
	_ = v1549
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1557 int32
	_ = v1557
	var v1568 int32
	_ = v1568
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1581 int32
	_ = v1581
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1635 int32
	_ = v1635
	var v1637 int32
	_ = v1637
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1659 int32
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1683 int32
	_ = v1683
	var v1686 int64
	_ = v1686
	var v1688 int64
	_ = v1688
	var v1694 int32
	_ = v1694
	var v1699 int32
	_ = v1699
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1707 int32
	_ = v1707
	var v1733 int32
	_ = v1733
	var v1735 int32
	_ = v1735
	var v1740 int32
	_ = v1740
	var v1753 int32
	_ = v1753
	var v1760 int32
	_ = v1760
	var v1779 int32
	_ = v1779
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1796 int32
	_ = v1796
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1827 int32
	_ = v1827
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1834 int32
	_ = v1834
	var v1838 int32
	_ = v1838
	var v1840 int32
	_ = v1840
	var v1854 int32
	_ = v1854
	var v1855 int32
	_ = v1855
	var v1860 int32
	_ = v1860
	var v1864 int32
	_ = v1864
	var v1887 int32
	_ = v1887
	var v1890 int64
	_ = v1890
	var v1892 int64
	_ = v1892
	var v1898 int32
	_ = v1898
	var v1903 int32
	_ = v1903
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1916 int32
	_ = v1916
	var v1927 int32
	_ = v1927
	var v1937 int32
	_ = v1937
	var v1939 int32
	_ = v1939
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1978 int32
	_ = v1978
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1985 int32
	_ = v1985
	var v1987 int32
	_ = v1987
	var v2003 int32
	_ = v2003
	var v2025 int32
	_ = v2025
	var v2027 int32
	_ = v2027
	var v2030 int32
	_ = v2030
	var v2032 int32
	_ = v2032
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2048 int32
	_ = v2048
	var v2050 int32
	_ = v2050
	var v2052 int32
	_ = v2052
	var v2057 int32
	_ = v2057
	var v2059 int32
	_ = v2059
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2071 int32
	_ = v2071
	var v2074 int32
	_ = v2074
	var v2121 int32
	_ = v2121
	var v2122 int32
	_ = v2122
	var v2123 int32
	_ = v2123
	var v2125 int32
	_ = v2125
	var v2130 int32
	_ = v2130
	var v2131 int32
	_ = v2131
	var v2134 int32
	_ = v2134
	var v2135 int32
	_ = v2135
	var v2136 int64
	_ = v2136
	var v2139 int64
	_ = v2139
	var v2141 int64
	_ = v2141
	var v2142 int64
	_ = v2142
	var v2146 int64
	_ = v2146
	var v2148 int32
	_ = v2148
	var v2151 int64
	_ = v2151
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2169 int32
	_ = v2169
	var v2171 int32
	_ = v2171
	var v2172 int32
	_ = v2172
	var v2179 int32
	_ = v2179
	var v2180 int64
	_ = v2180
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2194 int32
	_ = v2194
	var v2196 int32
	_ = v2196
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2200 int32
	_ = v2200
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2212 int32
	_ = v2212
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2228 int32
	_ = v2228
	var v2229 int32
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2234 int32
	_ = v2234
	var v2235 int32
	_ = v2235
	var v2237 int32
	_ = v2237
	var v2242 int32
	_ = v2242
	var v2247 int32
	_ = v2247
	var v2254 int32
	_ = v2254
	var v2257 int32
	_ = v2257
	var v2263 int32
	_ = v2263
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2279 int32
	_ = v2279
	var v2282 int32
	_ = v2282
	var v2284 int32
	_ = v2284
	var v2294 int32
	_ = v2294
	var v2305 int32
	_ = v2305
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2317 int32
	_ = v2317
	var v2318 int32
	_ = v2318
	var v2319 int32
	_ = v2319
	var v2324 int32
	_ = v2324
	var v2325 int32
	_ = v2325
	var v2326 int32
	_ = v2326
	var v2330 int32
	_ = v2330
	var v2331 int32
	_ = v2331
	var v2333 int32
	_ = v2333
	var v2338 int32
	_ = v2338
	var v2343 int32
	_ = v2343
	var v2346 int32
	_ = v2346
	var v2349 int32
	_ = v2349
	var v2359 int32
	_ = v2359
	var v2363 int32
	_ = v2363
	var v2369 int32
	_ = v2369
	var v2372 int32
	_ = v2372
	var v2376 int32
	_ = v2376
	var v2379 int32
	_ = v2379
	var v2380 int32
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2388 int32
	_ = v2388
	var v2391 int32
	_ = v2391
	var v2392 int32
	_ = v2392
	var v2393 int32
	_ = v2393
	var v2394 int32
	_ = v2394
	var v2397 int32
	_ = v2397
	var v2399 int32
	_ = v2399
	var v2408 int32
	_ = v2408
	var v2413 int32
	_ = v2413
	var v2423 int32
	_ = v2423
	var v2434 int32
	_ = v2434
	var v2440 int32
	_ = v2440
	var v2441 int32
	_ = v2441
	var v2444 int32
	_ = v2444
	var v2450 int32
	_ = v2450
	var v2460 int32
	_ = v2460
	var v2461 int32
	_ = v2461
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2481 int32
	_ = v2481
	var v2487 int32
	_ = v2487
	var v2490 int32
	_ = v2490
	var v2493 int32
	_ = v2493
	var v2495 int32
	_ = v2495
	var v2499 int32
	_ = v2499
	var v2502 int32
	_ = v2502
	var v2503 int32
	_ = v2503
	var v2505 int32
	_ = v2505
	var v2509 int32
	_ = v2509
	var v2511 int32
	_ = v2511
	var v2513 int32
	_ = v2513
	var v2516 int32
	_ = v2516
	var v2526 int32
	_ = v2526
	var v2530 int32
	_ = v2530
	var v2536 int32
	_ = v2536
	var v2539 int32
	_ = v2539
	var v2543 int32
	_ = v2543
	var v2546 int32
	_ = v2546
	var v2547 int32
	_ = v2547
	var v2548 int32
	_ = v2548
	var v2553 int32
	_ = v2553
	var v2559 int32
	_ = v2559
	var v2561 int32
	_ = v2561
	var v2563 int32
	_ = v2563
	var v2568 int32
	_ = v2568
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2573 int32
	_ = v2573
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2584 int32
	_ = v2584
	var v2588 int32
	_ = v2588
	var v2589 int32
	_ = v2589
	var v2590 int32
	_ = v2590
	var v2594 int32
	_ = v2594
	var v2595 int32
	_ = v2595
	var v2596 int32
	_ = v2596
	var v2600 int32
	_ = v2600
	var v2601 int32
	_ = v2601
	var v2602 int32
	_ = v2602
	var v2606 int32
	_ = v2606
	var v2610 int32
	_ = v2610
	var v2611 int32
	_ = v2611
	var v2612 int32
	_ = v2612
	var v2615 int32
	_ = v2615
	var v2619 int32
	_ = v2619
	var v2620 int32
	_ = v2620
	var v2622 int32
	_ = v2622
	var v2623 int32
	_ = v2623
	var v2626 int32
	_ = v2626
	var v2630 int32
	_ = v2630
	var v2631 int32
	_ = v2631
	var v2632 int32
	_ = v2632
	var v2635 int32
	_ = v2635
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2642 int32
	_ = v2642
	var v2643 int32
	_ = v2643
	var v2646 int32
	_ = v2646
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2654 int32
	_ = v2654
	var v2657 int32
	_ = v2657
	var v2662 int32
	_ = v2662
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2668 int32
	_ = v2668
	var v2669 int32
	_ = v2669
	var v2671 int32
	_ = v2671
	var v2676 int32
	_ = v2676
	var v2681 int32
	_ = v2681
	var v2687 int32
	_ = v2687
	var v2689 int32
	_ = v2689
	var v2690 int32
	_ = v2690
	var v2693 int32
	_ = v2693
	var v2694 int32
	_ = v2694
	var v2697 int32
	_ = v2697
	var v2707 int32
	_ = v2707
	var v2711 int32
	_ = v2711
	var v2717 int32
	_ = v2717
	var v2720 int32
	_ = v2720
	var v2724 int32
	_ = v2724
	var v2727 int32
	_ = v2727
	var v2728 int32
	_ = v2728
	var v2738 int32
	_ = v2738
	var v2742 int32
	_ = v2742
	var v2748 int32
	_ = v2748
	var v2751 int32
	_ = v2751
	var v2755 int32
	_ = v2755
	var v2758 int32
	_ = v2758
	var v2766 int32
	_ = v2766
	var v2770 int32
	_ = v2770
	var v2771 int32
	_ = v2771
	var v2773 int32
	_ = v2773
	var v2777 int32
	_ = v2777
	var v2779 int32
	_ = v2779
	var v2795 int32
	_ = v2795
	var v2805 int32
	_ = v2805
	var v2816 int32
	_ = v2816
	var v2826 int32
	_ = v2826
	var v2835 int32
	_ = v2835
	var v2836 int32
	_ = v2836
	var v2841 int32
	_ = v2841
	var v2844 int32
	_ = v2844
	var v2850 int32
	_ = v2850
	var v2851 int32
	_ = v2851
	var v2856 int32
	_ = v2856
	var v2859 int32
	_ = v2859
	var v2862 int32
	_ = v2862
	var v2869 int32
	_ = v2869
	var v2870 int32
	_ = v2870
	var v2876 int32
	_ = v2876
	var v2877 int32
	_ = v2877
	var v2880 int32
	_ = v2880
	var v2885 int32
	_ = v2885
	var v2886 int32
	_ = v2886
	var v2927 int32
	_ = v2927
	var v2928 int32
	_ = v2928
	var v2929 int32
	_ = v2929
	var v2931 int32
	_ = v2931
	var v2932 int32
	_ = v2932
	var v2933 int32
	_ = v2933
	var v2936 int32
	_ = v2936
	var v2938 int32
	_ = v2938
	var v2939 int32
	_ = v2939
	var v2942 int32
	_ = v2942
	var v2945 int32
	_ = v2945
	var v2947 int32
	_ = v2947
	var v2949 int32
	_ = v2949
	var v2954 int32
	_ = v2954
	var v2955 int32
	_ = v2955
	var v2957 int32
	_ = v2957
	var v2959 int32
	_ = v2959
	var v2961 int32
	_ = v2961
	var v2963 int64
	_ = v2963
	var v2964 int32
	_ = v2964
	var v2965 int32
	_ = v2965
	var v2968 int32
	_ = v2968
	var v2972 int32
	_ = v2972
	var v2987 int32
	_ = v2987
	var v3019 int32
	_ = v3019
	var v3024 int32
	_ = v3024
	var v3026 int32
	_ = v3026
	var v3032 int32
	_ = v3032
	var v3033 int32
	_ = v3033
	var v3036 int32
	_ = v3036
	var v3040 int32
	_ = v3040
	var v3042 int32
	_ = v3042
	var v3043 int32
	_ = v3043
	var v3051 int32
	_ = v3051
	var v3054 int32
	_ = v3054
	var v3056 int32
	_ = v3056
	var v3057 int32
	_ = v3057
	var v3059 int64
	_ = v3059
	var v3060 int32
	_ = v3060
	var v3061 int32
	_ = v3061
	var v3064 int32
	_ = v3064
	var v3066 int64
	_ = v3066
	var v3067 int32
	_ = v3067
	var v3068 int32
	_ = v3068
	var v3071 int32
	_ = v3071
	var v3076 int32
	_ = v3076
	var v3118 int32
	_ = v3118
	var v3121 int32
	_ = v3121
	var v3125 int32
	_ = v3125
	var v3127 int32
	_ = v3127
	var v3129 int32
	_ = v3129
	var v3130 int32
	_ = v3130
	var v3131 int32
	_ = v3131
	var v3144 int32
	_ = v3144
	var v3174 int32
	_ = v3174
	var v3175 int32
	_ = v3175
	var v3176 int32
	_ = v3176
	var v3178 int32
	_ = v3178
	var v3181 int32
	_ = v3181
	var v3183 int64
	_ = v3183
	var v3188 int32
	_ = v3188
	var v3229 int32
	_ = v3229
	var v3231 int32
	_ = v3231
	var v3235 int32
	_ = v3235
	var v3237 int32
	_ = v3237
	var v3241 int32
	_ = v3241
	var v3242 int32
	_ = v3242
	var v3244 int32
	_ = v3244
	var v3247 int32
	_ = v3247
	var v3251 int32
	_ = v3251
	var v3301 int32
	_ = v3301
	var v3343 int32
	_ = v3343
	var v3344 int64
	_ = v3344
	var v3348 int32
	_ = v3348
	var v3349 int32
	_ = v3349
	var v3354 int32
	_ = v3354
	var v3357 int32
	_ = v3357
	var v3358 int32
	_ = v3358
	var v3359 int32
	_ = v3359
	var v3360 int32
	_ = v3360
	var v3362 int32
	_ = v3362
	var v3365 int32
	_ = v3365
	var v3367 int32
	_ = v3367
	var v3368 int64
	_ = v3368
	var v3371 int32
	_ = v3371
	var v3374 int32
	_ = v3374
	var v3382 int64
	_ = v3382
	var v3385 int32
	_ = v3385
	var v3387 int32
	_ = v3387
	var v3388 int32
	_ = v3388
	var v3408 int32
	_ = v3408
	var v3422 int32
	_ = v3422
	var v3428 int32
	_ = v3428
	var v3431 int32
	_ = v3431
	var v3432 int32
	_ = v3432
	var v3434 int32
	_ = v3434
	var v3435 int32
	_ = v3435
	var v3437 int32
	_ = v3437
	var v3442 int32
	_ = v3442
	var v3443 int32
	_ = v3443
	var v3449 int32
	_ = v3449
	var v3452 int32
	_ = v3452
	var v3453 int32
	_ = v3453
	var v3457 int32
	_ = v3457
	var v3458 int32
	_ = v3458
	var v3461 int32
	_ = v3461
	var v3462 int64
	_ = v3462
	var v3463 int32
	_ = v3463
	var v3464 int32
	_ = v3464
	var v3465 int32
	_ = v3465
	var v3467 int32
	_ = v3467
	var v3474 int32
	_ = v3474
	var v3478 int32
	_ = v3478
	var v3522 int32
	_ = v3522
	var v3568 int32
	_ = v3568
	var v3609 int32
	_ = v3609
	var v3612 int32
	_ = v3612
	var v3613 int32
	_ = v3613
	var v3618 int32
	_ = v3618
	var v3619 int32
	_ = v3619
	var v3624 int32
	_ = v3624
	var v3627 int32
	_ = v3627
	var v3628 int32
	_ = v3628
	var v3629 int32
	_ = v3629
	var v3630 int32
	_ = v3630
	var v3632 int32
	_ = v3632
	var v3635 int32
	_ = v3635
	var v3637 int32
	_ = v3637
	var v3638 int64
	_ = v3638
	var v3641 int32
	_ = v3641
	var v3644 int32
	_ = v3644
	var v3654 int32
	_ = v3654
	var v3657 int32
	_ = v3657
	var v3660 int32
	_ = v3660
	var v3672 int32
	_ = v3672
	v10 = int32(0)
	v41 = m.G0
	v43 = v41 - int32(720)
	m.G0 = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 92, 4)))
	v53 = base.B2i32(base.Ui32(v52) <= base.Ui32(v51))
	if v53 == v10 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v43 + int32(720)
	return v3672
L2:
	;
	v3609 = m.G1
	v3612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3609+int32(368))), 0, 4)))
	goto L571
L3:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v3568 = m.ExcPending
	if v3568 != 0 {
		goto L35
	} else {
		goto L570
	}
L4:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(v56) < base.Ui32(int32(2)) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	v61 = v45
	goto L6
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v61)
	if v61&int32(1) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v61 = v45 | int32(128)
	goto L6
L8:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 4))) = uint32(v66)
	v69 = int64(base.Ui64(v66) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 5, 2))) = uint16(v69)
	v76 = v50 + int32(7)
	goto L10
L9:
	;
	v76 = v50 + int32(1)
	goto L10
L10:
	;
	if v61&int32(8) != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 912, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 908, 4)))
	v81 = v79 - v80
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v81)
	v85 = v76 + int32(1)
	goto L13
L12:
	;
	v85 = v76
	goto L13
L13:
	;
	if v53 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v90 = v88 - int32(1)
	if base.Ui32(v90) <= base.Ui32(int32(254)) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v115 = v85
	v117 = v10
	goto L16
L16:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 872, 4)))
	if v118 == int32(0) {
		v138 = v115
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v115 = v112 + int32(7)
	v117 = v112
	goto L16
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v90)
	v112 = v85 + int32(1)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v96 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v96)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))))
	v100 = v98 - int32(1)
	v101 = int32(8)
	v107 = v100<<(uint(v101)%32) | int32(base.Ui32(v100&int32(65280))>>(uint(v101)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 2))) = uint16(v107)
	v112 = v85 + int32(3)
	goto L17
L21:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1288, 4)))
	if v140 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	if base.Ui32(v121) <= base.Ui32(int32(254)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v121)
	v138 = v115 + int32(1)
	goto L21
L24:
	;
	goto L25
L25:
	;
	v127 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v127)
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 2))))
	v130 = int32(8)
	v134 = v129<<(uint(v130)%32) | int32(base.Ui32(v129)>>(uint(v130)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1, 2))) = uint16(v134)
	v138 = v115 + int32(3)
	goto L21
L26:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))) = uint8(v141)
	v145 = v138 + int32(1)
	goto L28
L27:
	;
	v145 = v138
	goto L28
L28:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 912, 4)))
	if v146 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v145, l2, v146)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 912, 4)))
	v149 = v145 + v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 904, 4)))
	if v150 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4)))
	base.MemoryCopy(m, v149, v151, v150)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 904, 4)))
	v156 = l0 + int32(616)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 100, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1376, 4)))
	v163 = F__ma_alloc_buffer(m, v156, l0+int32(760), v159, v160|int32(16))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(0)
L36:
	;
	if v163 != 0 {
		v3672 = int32(1)
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v167 = v51 + v50
	v168 = v149 + v153
	if base.Ui32(v52) <= base.Ui32(v51) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1132, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 864, 4)))
	if v187 != 0 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	v183 = int32(0)
	v184 = v168
	v185 = v10
	goto L38
L40:
	;
	goto L41
L41:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v175 = v171*int32(7) - int32(14)
	if base.Ui32(v168+v175) <= base.Ui32(v167) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v179 = int32(0)
	v180 = v168
	goto L44
L43:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v179 = v168
	v180 = v178
	goto L44
L44:
	;
	v183 = v179
	v184 = v175 + v180
	v185 = v180
	goto L38
L45:
	;
	v202 = v183
	v208 = v186
	v212 = v184
	goto L48
L46:
	;
	v261 = v183
	v267 = v186
	v271 = v184
	goto L47
L47:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	if v261 != 0 {
		goto L58
	} else {
		goto L59
	}
L48:
	;
	v232 = v208 + int32(8)
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	if v202 != 0 {
		v238 = v202
		v239 = v212
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v261 = v238
	v267 = v248
	v271 = v246
	goto L47
L50:
	;
	if v233 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if base.Ui32(v233+v212) <= base.Ui32(v167) {
		v238 = int32(0)
		v239 = v212
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v238 = v212
	v239 = v237
	goto L50
L53:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+int32(4))), 0, 4)))
	base.MemoryCopy(m, v239, l2+v242, v233)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	v246 = v239 + v245
	v248 = v208 + int32(40)
	if base.Ui32(v248) < base.Ui32(v186+v187*int32(40)) {
		v202 = v238
		v208 = v248
		v212 = v246
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
	if v290 != 0 {
		goto L64
	} else {
		goto L65
	}
L58:
	;
	v295 = v271
	v296 = v261
	goto L57
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v290+v271) <= base.Ui32(v167) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v295 = v271
	v296 = int32(0)
	goto L57
L62:
	;
	goto L63
L63:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v295 = v294
	v296 = v271
	goto L57
L64:
	;
	base.MemoryCopy(m, v295, v297, v290)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 108, 4)))
	v300 = v295 + v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1132, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 860, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 900, 4)))
	v309 = v301 + v302*int32(40) + v306*int32(-40)
	if base.Ui32(v267) < base.Ui32(v309) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v325 = v297
	v328 = v267
	v332 = v296
	v341 = v300
	goto L70
L68:
	;
	v435 = v306
	v443 = v267
	v447 = v296
	v456 = v300
	goto L69
L69:
	;
	v468 = v443 + v435*int32(40)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v472 = v49 + v469*int32(24)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4)))
	if v447 != 0 {
		goto L96
	} else {
		goto L97
	}
L70:
	;
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(18))), 0, 1))))
	v356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(14))), 0, 2))))
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v356)), 0, 1))))
	if v353&v358 != 0 {
		v418 = v325
		v420 = v332
		v421 = v341
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 900, 4)))
	v435 = v425
	v443 = v423
	v447 = v420
	v456 = v421
	goto L69
L72:
	;
	v423 = v328 + int32(40)
	if base.Ui32(v423) < base.Ui32(v309) {
		v325 = v418
		v328 = v423
		v332 = v420
		v341 = v421
		goto L70
	} else {
		goto L94
	}
L73:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(19))), 0, 1))))
	if v362 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4)))
	v366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(16))), 0, 2))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+v366)), 0, 1))))
	if v368&v362 != 0 {
		v418 = v325
		v420 = v332
		v421 = v341
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(4))), 0, 4)))
	v373 = l2 + v372
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	switch v375 {
	case 0, 2, 3:
		goto L81
	case 1:
		goto L80
	default:
		v405 = int32(0)
		v406 = v373
		v407 = v325
		goto L78
	case 8:
		goto L79
	}
L77:
	;
	goto L76
L78:
	;
	if v332 != 0 {
		v412 = v332
		v413 = v341
		goto L88
	} else {
		goto L89
	}
L79:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(8))), 0, 2))))
	if base.Ui32(v392) <= base.Ui32(int32(256)) {
		goto L85
	} else {
		goto L86
	}
L80:
	;
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(8))), 0, 2))))
	if base.Ui32(v381) <= base.Ui32(int32(255)) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(8))), 0, 2))))
	v405 = v378
	v406 = v373
	v407 = v325
	goto L78
L82:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	v405 = v384
	v406 = v373
	v407 = v325 + int32(1)
	goto L78
L83:
	;
	goto L84
L84:
	;
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 2))))
	v405 = v387
	v406 = v373
	v407 = v325 + int32(2)
	goto L78
L85:
	;
	v395 = int32(1)
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 1))))
	v405 = v397
	v406 = v373 + v395
	v407 = v325 + v395
	goto L78
L86:
	;
	goto L87
L87:
	;
	v400 = int32(2)
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 2))))
	v405 = v402
	v406 = v373 + v400
	v407 = v325 + v400
	goto L78
L88:
	;
	if v405 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	if base.Ui32(v405+v341) <= base.Ui32(v167) {
		v412 = int32(0)
		v413 = v341
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v412 = v341
	v413 = v411
	goto L88
L91:
	;
	base.MemoryCopy(m, v413, v406, v405)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v418 = v407
	v420 = v412
	v421 = v405 + v413
	goto L72
L94:
	;
	goto L71
L95:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 852, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v639 = v606 - v638
	if base.Ui32(v639) < base.Ui32(v637) {
		goto L116
	} else {
		goto L117
	}
L96:
	;
	v606 = v447
	v614 = v443
	v628 = v472
	v634 = v473
	goto L95
L97:
	;
	goto L98
L98:
	;
	if v435 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if base.Ui32(v563) < base.Ui32(int32(2)) {
		v606 = v562
		v614 = v570
		v628 = v584
		v634 = v590
		goto L95
	} else {
		goto L115
	}
L100:
	;
	v562 = v456
	v563 = v469
	v570 = v443
	v584 = v472
	v590 = v473
	goto L99
L101:
	;
	goto L102
L102:
	;
	v485 = v456
	v493 = v443
	v507 = v472
	v513 = v473
	goto L103
L103:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	if base.Ui32(v516) <= base.Ui32(v167-v485) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v562 = v548
	v563 = v552
	v570 = v549
	v584 = v550
	v590 = v551
	goto L99
L105:
	;
	if v516 == int32(0) {
		v541 = v485
		v542 = v507
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v548 = v485
	v549 = v493
	v550 = v507
	v551 = v513
	goto L107
L107:
	;
	goto L104
L108:
	;
	v544 = v513 + int32(4)
	v546 = v493 + int32(40)
	if base.Ui32(v546) < base.Ui32(v468) {
		v485 = v541
		v493 = v546
		v507 = v542
		v513 = v544
		goto L103
	} else {
		goto L114
	}
L109:
	;
	if v516 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v521 = int32(8)
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v521)), 0, 2))))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(4))), 0, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+(l2+v526)-v521)), 0, 4)))
	base.MemoryCopy(m, v485, v531, v516)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v534 = v485 + v533
	if l7 != int64(1) {
		v541 = v534
		v542 = v507
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v537 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v537)
	v541 = v534
	v542 = v507 + int32(24)
	goto L108
L114:
	;
	v548 = v541
	v549 = v546
	v550 = v542
	v551 = v544
	goto L107
L115:
	;
	v595 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 9, 1))) = uint8(v595)
	v606 = v562
	v614 = v570
	v628 = v584
	v634 = v590
	goto L95
L116:
	;
	v641 = v637 - v639
	if v641 != 0 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v646 = v639
	goto L118
L118:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 2, 2))) = uint16(v646)
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	v650 = v649 - v646
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4))) = v650
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 10, 2))) = uint16(v650)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v653
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 1))))
	if v655 != int32(255) {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	base.MemoryFill(m, v606, int32(0), v641)
	goto L121
L120:
	;
	goto L121
L121:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 852, 4)))
	v646 = v644
	goto L118
L122:
	;
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))))
	v665 = v663 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 1))) = uint8(v665)
	if base.Ui32(v52) <= base.Ui32(v51) {
		v1455 = v447
		v1464 = v456
		v1469 = v10
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 9, 1))))
	if v658 != int32(255) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = int32(0)
	goto L122
L125:
	;
	v1474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1543, 1))))
	if v1474 != 0 {
		goto L230
	} else {
		goto L231
	}
L126:
	;
	if base.Ui32(v614) < base.Ui32(v468) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v677 = v628
	v679 = v634
	v682 = v614
	v703 = v10
	goto L130
L128:
	;
	v916 = v10
	goto L129
L129:
	;
	if v447 != 0 {
		goto L150
	} else {
		goto L151
	}
L130:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	if v708 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v916 = v871
	goto L129
L132:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 16, 4)))
	v713 = v677 + v710*int32(24)
	v714 = int32(4)
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713-v714)), 0, 1))))
	if v716&v714 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	v845 = v677
	v871 = v703
	goto L134
L134:
	;
	v879 = v682 + int32(40)
	if base.Ui32(v879) < base.Ui32(v468) {
		v677 = v845
		v679 = v679 + int32(4)
		v682 = v879
		v703 = v871
		goto L130
	} else {
		goto L149
	}
L135:
	;
	v721 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 8, 2))))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 4, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721+(l2+v722)-int32(8))), 0, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2128, 4)))
	v734 = base.I32_rem_u_s(v708, v729-v730-int32(12))
	v736 = F_write_tail(m, l0, v713-int32(24), v727+v708-v734, v734)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L35
	} else {
		goto L138
	}
L136:
	;
	v742 = v710
	v743 = int32(1)
	goto L137
L137:
	;
	if v742 != 0 {
		goto L143
	} else {
		goto L144
	}
L138:
	;
	if v736 != 0 {
		goto L2
	} else {
		goto L139
	}
L139:
	;
	if v708 != v734 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v740 = int32(1)
	goto L142
L141:
	;
	v740 = v703
	goto L142
L142:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 16, 4)))
	v742 = v741
	v743 = v740
	goto L137
L143:
	;
	v756 = v677
	goto L146
L144:
	;
	v805 = v677
	goto L145
L145:
	;
	v845 = v805
	v871 = v743
	goto L134
L146:
	;
	v788 = v756 + int32(20)
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))))
	v791 = v789 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))) = uint8(v791)
	v794 = v756 + int32(24)
	if base.Ui32(v794) < base.Ui32(v677+v742*int32(24)) {
		v756 = v794
		goto L146
	} else {
		goto L148
	}
L147:
	;
	v805 = v794
	goto L145
L148:
	;
	goto L147
L149:
	;
	goto L131
L150:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	if v921 == int32(1) {
		goto L3
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v1303 = v1301 - int32(1)
	if v1303 != 0 {
		goto L214
	} else {
		goto L215
	}
L153:
	;
	v924 = int32(24)
	v925 = v921 * v924
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v927 = v456 - v926
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2128, 4)))
	v934 = v928 * (v929 - v930 - int32(12))
	v936 = base.B2i32(v928 == int32(0))
	v938 = v49 + v924
	if v928 == int32(0) {
		v1025 = v927
		v1026 = v936
		v1030 = v934
		v1055 = v938
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v1056 = v925 + v49
	if v1025 != 0 {
		goto L165
	} else {
		goto L166
	}
L155:
	;
	if base.Ui32(v927) < base.Ui32(v934) {
		v1025 = v927
		v1026 = v936
		v1030 = v934
		v1055 = v938
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v955 = v49 + int32(56)
	v956 = v927
	v961 = v934
	v964 = v925 - int32(24)
	goto L157
L157:
	;
	v987 = v955 - int32(12)
	v988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 1))))
	if v988&int32(1) != 0 {
		goto L3
	} else {
		goto L159
	}
L158:
	;
	v1025 = v994
	v1026 = base.B2i32(v995 == int32(0))
	v1030 = v1001
	v1055 = v955 - int32(8)
	goto L154
L159:
	;
	v992 = v988 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 0, 1))) = uint8(v992)
	v994 = v956 - v961
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 4)))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2128, 4)))
	v1001 = v995 * (v996 - v997 - int32(12))
	if v995 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	goto L158
L161:
	;
	if base.Ui32(v994) < base.Ui32(v1001) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v1005 = int32(24)
	v1008 = v964 - v1005
	if v1008 == int32(0) {
		goto L3
	} else {
		goto L163
	}
L163:
	;
	v955 = v955 + v1005
	v956 = v994
	v961 = v1001
	v964 = v1008
	goto L157
L164:
	;
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v1143 = v1141 - int32(1)
	if v1143 != 0 {
		goto L187
	} else {
		goto L188
	}
L165:
	;
	if v1026 != 0 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	v1124 = int32(0)
	v1125 = int32(4)
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056-v1125)), 0, 1))))
	if v1127&v1125 == v1124 {
		v1134 = v1124
		v1138 = v1055
		goto L164
	} else {
		goto L186
	}
L168:
	;
	v1059 = int32(24)
	goto L170
L169:
	;
	v1059 = int32(0)
	goto L170
L170:
	;
	v1060 = v1055 + v1059
	if base.Ui32(v1056) <= base.Ui32(v1060) {
		goto L3
	} else {
		goto L171
	}
L171:
	;
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 20, 1))))
	if v1062&int32(4) != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v1066 = v1062 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 20, 1))) = uint8(v1066)
	v1134 = v1060
	v1138 = v1055
	goto L164
L173:
	;
	goto L174
L174:
	;
	if base.Ui32(v1030-int32(base.Ui32(v48*int32(3))>>(uint(int32(2))%32))) < base.Ui32(v1025) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1075 = v1062 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 20, 1))) = uint8(v1075)
	v1080 = int32(0)
	if v1060 == v1056-int32(24) {
		v1134 = v1080
		v1138 = v1055
		goto L164
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 8, 4)))
	if v1091 != int32(1) {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	v1081 = int32(4)
	v1083 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056-v1081)), 0, 1))))
	if v1083&v1081 == int32(0) {
		v1134 = v1080
		v1138 = v1055
		goto L164
	} else {
		goto L179
	}
L179:
	;
	v1088 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v1088)
	v1134 = v1080
	v1138 = v1055
	goto L164
L180:
	;
	v1094 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 44, 1))) = uint8(v1094)
	v1096 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 32, 4))) = v1096
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 8, 4))) = v1091 - v1096
	v1101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 24, 8))) = v1101 + base.I64_extend_i32_u(v1091) - int64(1)
	v1109 = v1060 + int32(24)
	v1110 = v1109
	v1111 = v1096
	v1112 = v1109
	goto L182
L181:
	;
	v1110 = v1060
	v1111 = int32(5)
	v1112 = v1055
	goto L182
L182:
	;
	v1113 = v1062 | v1111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 20, 1))) = uint8(v1113)
	v1115 = int32(4)
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056-v1115)), 0, 1))))
	if v1117&v1115 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v1134 = v1110
	v1138 = v1112
	goto L164
L184:
	;
	goto L185
L185:
	;
	v1122 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v1122)
	v1134 = v1110
	v1138 = v1112
	goto L164
L186:
	;
	v1132 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v1132)
	v1134 = v1124
	v1138 = v1055
	goto L164
L187:
	;
	v1157 = v117
	v1158 = v938
	v1162 = int32(0)
	goto L190
L188:
	;
	v1228 = v117
	goto L189
L189:
	;
	v1258 = int32(7)
	v1263 = v185 + v1143*v1258 - v1228 - v1258
	if v1263 != 0 {
		goto L202
	} else {
		goto L203
	}
L190:
	;
	v1189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158+int32(20))), 0, 1))))
	if v1189&int32(1) != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v1228 = v1211
	goto L189
L192:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158+int32(8))), 0, 4)))
	v1195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 0, 8)))
	v1197 = int64(base.Ui64(v1195) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 4, 1))) = uint8(v1197)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 0, 4))) = uint32(v1195)
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158+int32(16))), 0, 4)))
	if v1204 != 0 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	v1211 = v1157
	v1212 = v1162
	goto L194
L194:
	;
	v1216 = v1158 + int32(24)
	if base.Ui32(v1216) < base.Ui32(v938+v1143*int32(24)) {
		v1157 = v1211
		v1158 = v1216
		v1162 = v1212
		goto L190
	} else {
		goto L201
	}
L195:
	;
	v1205 = v1194 | int32(16384)
	goto L197
L196:
	;
	v1205 = v1194
	goto L197
L197:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 5, 2))) = uint16(v1205)
	if v1162 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v1209 = v1157 + int32(7)
	goto L200
L199:
	;
	v1209 = v185
	goto L200
L200:
	;
	v1211 = v1209
	v1212 = int32(1)
	goto L194
L201:
	;
	goto L191
L202:
	;
	base.MemoryFill(m, v1228, int32(0), v1263)
	goto L204
L203:
	;
	goto L204
L204:
	;
	if v1134 == int32(0) {
		v1455 = v447
		v1464 = v456
		v1469 = v916
		goto L125
	} else {
		goto L205
	}
L205:
	;
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2128, 4)))
	v1275 = base.I32_rem_u_s(v456-v1268, v1270-v1271-int32(12))
	v1277 = F_write_tail(m, l0, v1134, v456-v1275, v1275)
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L35
	} else {
		goto L206
	}
L206:
	;
	if v1277 != 0 {
		goto L2
	} else {
		goto L207
	}
L207:
	;
	v1280 = v456 - v1275
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v1280 != v1281 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v1283 = v447
	goto L210
L209:
	;
	v1283 = int32(0)
	goto L210
L210:
	;
	if v1134 != v938 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1287 = base.I32_div_s(v1138-v49, int32(24))
	v1293 = v185 + v1287*int32(7) - int32(14)
	goto L213
L212:
	;
	v1293 = v117
	goto L213
L213:
	;
	v1294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = uint32(v1294)
	v1297 = int64(base.Ui64(v1294) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 4, 1))) = uint8(v1297)
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 5, 2))) = uint16(v1299)
	v1455 = v1283
	v1464 = v1280
	v1469 = v916
	goto L125
L214:
	;
	v1304 = int32(24)
	v1305 = v49 + v1304
	v1319 = v1305
	v1325 = int32(0)
	v1329 = v117
	goto L217
L215:
	;
	v1402 = v117
	goto L216
L216:
	;
	v1423 = int32(0)
	v1424 = int32(7)
	v1429 = v185 + v1303*v1424 - v1402 - v1424
	if v1429 == v1423 {
		v1455 = v1423
		v1464 = v456
		v1469 = v916
		goto L125
	} else {
		goto L229
	}
L217:
	;
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319+int32(20))), 0, 1))))
	if v1352&int32(1) != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v1402 = v1378
	goto L216
L219:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319+int32(8))), 0, 4)))
	v1358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319)), 0, 8)))
	v1360 = int64(base.Ui64(v1358) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329)), 4, 1))) = uint8(v1360)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329)), 0, 4))) = uint32(v1358)
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319+int32(16))), 0, 4)))
	if v1367 != 0 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	v1377 = v1325
	v1378 = v1329
	goto L221
L221:
	;
	v1381 = v1319 + int32(24)
	if base.Ui32(v1381) < base.Ui32(v1305+v1303*v1304) {
		v1319 = v1381
		v1325 = v1377
		v1329 = v1378
		goto L217
	} else {
		goto L228
	}
L222:
	;
	v1368 = v1357 | int32(16384)
	goto L224
L223:
	;
	v1368 = v1357
	goto L224
L224:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329)), 5, 2))) = uint16(v1368)
	if v1325&int32(255) != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v1374 = v1329 + int32(7)
	goto L227
L226:
	;
	v1374 = v185
	goto L227
L227:
	;
	v1377 = int32(1)
	v1378 = v1374
	goto L221
L228:
	;
	goto L218
L229:
	;
	base.MemoryFill(m, v1402, int32(0), v1429)
	v1455 = v1423
	v1464 = v456
	v1469 = v916
	goto L125
L230:
	;
	v1475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 34, 4))) = uint32(v1475)
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 39, 1))) = uint8(v1477)
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 360, 4))) = v1479
	v1482 = int64(base.Ui64(v1475) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 38, 1))) = uint8(v1482)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 364, 4))) = v646
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 356, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 352, 4))) = v43 + int32(32)
	if l5 != 0 {
		goto L233
	} else {
		goto L234
	}
L231:
	;
	goto L232
L232:
	;
	if l5 != 0 {
		goto L239
	} else {
		goto L240
	}
L233:
	;
	v1494 = int32(1)
	goto L235
L234:
	;
	v1494 = int32(3)
	goto L235
L235:
	;
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1504 = F_translog_write_record(m, v43+int32(696), v1494, v1495, l0, v646+int32(8), int32(4), v43+int32(336), v43+int32(32), int32(0))
	mBase = m.M
	v1505 = m.ExcPending
	if v1505 != 0 {
		goto L35
	} else {
		goto L236
	}
L236:
	;
	if v1504 != 0 {
		goto L2
	} else {
		goto L237
	}
L237:
	;
	goto L232
L238:
	;
	v1557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1543, 1))))
	if v1557 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L239:
	;
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1196, 4)))
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 0, 4)))
	v1512 = int64(0)
	v1514 = int32(1)
	F_pagecache_unlock_by_link(m, v1507, v1509, int32(7), int32(0), v1512, v1512, v1514)
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 12, 1))) = uint8(v1514)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 4, 4))) = int32(5)
	goto L238
L240:
	;
	goto L241
L241:
	;
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1196, 4)))
	v1523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	v1524 = int32(0)
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1484, 4)))
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 72, 4)))
	v1534 = F_pagecache_write_part(m, v1520, l0+int32(768), v1523, v1524, v46, v1525, int32(3), int32(2), v1524, v43+int32(704), int64(0), v1524, v1533)
	mBase = m.M
	v1535 = m.ExcPending
	if v1535 != 0 {
		goto L35
	} else {
		goto L242
	}
L242:
	;
	if v1534 != 0 {
		goto L2
	} else {
		goto L243
	}
L243:
	;
	v1536 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 716, 1))) = uint8(v1536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 708, 4))) = int32(5)
	v1544 = F_insert_dynamic(m, l0+int32(512), v43+int32(704))
	mBase = m.M
	v1545 = m.ExcPending
	if v1545 != 0 {
		goto L35
	} else {
		goto L244
	}
L244:
	;
	v1546 = base.I64_extend_i32_u(v48)
	v1547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	v1548 = v1546 * v1547
	v1549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 8)))
	if base.Ui64(v1548) < base.Ui64(v1549) {
		goto L238
	} else {
		goto L245
	}
L245:
	;
	v1552 = F__ma_set_share_data_file_length(m, l0, v1546+v1548)
	mBase = m.M
	v1553 = m.ExcPending
	if v1553 != 0 {
		goto L35
	} else {
		goto L246
	}
L246:
	;
	if v1552 != 0 {
		goto L2
	} else {
		goto L247
	}
L247:
	;
	goto L238
L248:
	;
	v2927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v2928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v2929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2931 = v2929 + int32(1920)
	v2932 = F___pthread_mutex_lock(m, v2931)
	mBase = m.M
	v2933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2927)), 20, 1))))
	if v2933&int32(1) != 0 {
		goto L479
	} else {
		goto L480
	}
L249:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8))) = int64(0)
	goto L248
L250:
	;
	goto L251
L251:
	;
	if v1455 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	if l7 != int64(1) {
		goto L299
	} else {
		goto L300
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4))) = int32(0)
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(v1568) <= base.Ui32(int32(31)) {
		goto L257
	} else {
		goto L258
	}
L254:
	;
	if v1469&int32(255) != 0 {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8))) = int64(0)
	goto L252
L256:
	;
	v1611 = v1608 + int32(6)
	if v1455 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L257:
	;
	v1572 = v43 + int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4))) = v1572
	v1575 = v43 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4))) = v1575
	v1608 = v1572
	v1609 = v1575
	goto L256
L258:
	;
	goto L259
L259:
	;
	v1581 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v1581)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v1568*int32(11) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v1568<<(uint(int32(3))%32) + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v43 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v43 + int32(28)
	v1602 = F_my_multi_malloc(m, v1581, v43)
	mBase = m.M
	v1603 = m.ExcPending
	if v1603 != 0 {
		goto L35
	} else {
		goto L260
	}
L260:
	;
	if v1602 == int32(0) {
		goto L2
	} else {
		goto L261
	}
L261:
	;
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4)))
	v1607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	v1608 = v1606
	v1609 = v1607
	goto L256
L262:
	;
	if v1469&int32(255) == int32(0) {
		v2025 = v1733
		v2027 = v1735
		v2030 = v1753
		v2032 = v1740
		goto L272
	} else {
		goto L273
	}
L263:
	;
	v1614 = int32(0)
	v1733 = v1611
	v1735 = v1614
	v1740 = v1614
	v1753 = v1609 + int32(24)
	goto L262
L264:
	;
	goto L265
L265:
	;
	v1618 = int32(24)
	v1621 = v43 + v1618
	v1623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v1624 = v1464 - v1623
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(2128))), 0, 4)))
	v1631 = v1625 - v1628 - int32(12)
	v1635 = base.I32_div_u_s(v1624+v1631-int32(1), v1631)
	v1637 = v1635*v1631 - v1624
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 2, 2))) = uint16(v1637)
	v1651 = int32(0)
	v1652 = v49 + v1618
	v1659 = v1635
	v1660 = v1608 + int32(10)
	goto L266
L266:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652+int32(8))), 0, 4)))
	v1686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1652)), 0, 8)))
	v1688 = int64(base.Ui64(v1686) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660+int32(4))), 0, 1))) = uint8(v1688)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 0, 4))) = uint32(v1686)
	if base.Ui32(v1683) < base.Ui32(v1659) {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 0, 2))) = uint16(v1699)
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 0, 4))) = v1704 + v1699
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 28, 4))) = v1624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1609)), 24, 4))) = v1707
	v1733 = v1701
	v1735 = int32(1)
	v1740 = v1624
	v1753 = v1609 + int32(32)
	goto L262
L268:
	;
	v1694 = v1683
	goto L270
L269:
	;
	v1694 = v1659
	goto L270
L270:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660+int32(5))), 0, 2))) = uint16(v1694)
	v1699 = v1651 + int32(1)
	v1701 = v1660 + int32(7)
	v1702 = v1659 - v1694
	if v1702 != 0 {
		v1651 = v1699
		v1652 = v1652 + int32(24)
		v1659 = v1702
		v1660 = v1701
		goto L266
	} else {
		goto L271
	}
L271:
	;
	goto L267
L272:
	;
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2045)), 16, 4))) = v2046
	v2048 = v2025 - v2046
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2045)), 20, 4))) = v2048
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2046)), 2, 2))) = uint16(v2050)
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 4, 2))) = uint16(v2027)
	v2057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	v2064 = F_translog_write_record(m, v43+int32(696), int32(5), v2057, l0, v2048+v2032, (v2030-v2059)>>(uint(int32(3))%32), v2059, v2052, int32(0))
	mBase = m.M
	v2065 = m.ExcPending
	if v2065 != 0 {
		goto L35
	} else {
		goto L292
	}
L273:
	;
	if base.Ui32(v468) <= base.Ui32(v614) {
		v2025 = v1733
		v2027 = v1735
		v2030 = v1753
		v2032 = v1740
		goto L272
	} else {
		goto L274
	}
L274:
	;
	v1760 = v47 + int32(2128)
	v1779 = v628
	v1781 = v1733
	v1783 = v1735
	v1786 = v1753
	v1787 = v614
	v1788 = v1740
	v1796 = v634
	goto L275
L275:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 0, 4)))
	if v1801 != 0 {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	v2025 = v1980
	v2027 = v1982
	v2030 = v1985
	v2032 = v1987
	goto L272
L277:
	;
	v1802 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787)), 8, 2))))
	v1803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1779)), 16, 4)))
	v1807 = int32(4)
	v1809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1779+v1803*int32(24)-v1807)), 0, 1))))
	if v1809&v1807 != 0 {
		goto L281
	} else {
		goto L282
	}
L278:
	;
	v1978 = v1779
	v1980 = v1781
	v1982 = v1783
	v1985 = v1786
	v1987 = v1788
	goto L279
L279:
	;
	v2003 = v1787 + int32(40)
	if base.Ui32(v2003) < base.Ui32(v468) {
		v1779 = v1978
		v1781 = v1980
		v1783 = v1982
		v1786 = v1985
		v1787 = v2003
		v1788 = v1987
		v1796 = v1796 + int32(4)
		goto L275
	} else {
		goto L291
	}
L280:
	;
	v1978 = v1779 + v1927*int32(24)
	v1980 = v1937
	v1982 = v1939
	v1985 = v1942
	v1987 = v1944
	goto L279
L281:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 0, 4)))
	v1817 = base.I32_rem_u_s(v1801, v1812-v1813-int32(12))
	v1818 = v1801 - v1817
	if v1818 == int32(0) {
		v1927 = v1803
		v1937 = v1781
		v1939 = v1783
		v1942 = v1786
		v1944 = v1788
		goto L280
	} else {
		goto L284
	}
L282:
	;
	v1821 = v1801
	goto L283
L283:
	;
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1787)), 4, 4)))
	v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v1822+v1802-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 4, 4))) = v1821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 0, 4))) = v1827
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1760)), 0, 4)))
	v1834 = v1830 - v1831 - int32(12)
	v1838 = base.I32_div_u_s(v1821+v1834-int32(1), v1834)
	v1840 = v1838*v1834 - v1821
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 2, 2))) = uint16(v1840)
	v1854 = v1781 + int32(4)
	v1855 = v1838
	v1860 = v1779
	v1864 = int32(0)
	goto L285
L284:
	;
	v1821 = v1818
	goto L283
L285:
	;
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860+int32(8))), 0, 4)))
	v1890 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1860)), 0, 8)))
	v1892 = int64(base.Ui64(v1890) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854+int32(4))), 0, 1))) = uint8(v1892)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854)), 0, 4))) = uint32(v1890)
	if base.Ui32(v1887) < base.Ui32(v1855) {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 2))) = uint16(v1903)
	v1908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4))) = v1908 + v1903
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1779)), 16, 4)))
	v1927 = v1916
	v1937 = v1905
	v1939 = v1783 + int32(1)
	v1942 = v1786 + int32(8)
	v1944 = v1821 + v1788
	goto L280
L287:
	;
	v1898 = v1887
	goto L289
L288:
	;
	v1898 = v1855
	goto L289
L289:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1854+int32(5))), 0, 2))) = uint16(v1898)
	v1903 = v1864 + int32(1)
	v1905 = v1854 + int32(7)
	v1906 = v1855 - v1898
	if v1906 != 0 {
		v1854 = v1905
		v1855 = v1906
		v1860 = v1860 + int32(24)
		v1864 = v1903
		goto L285
	} else {
		goto L290
	}
L290:
	;
	goto L286
L291:
	;
	goto L276
L292:
	;
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
	if v2066 != v43+int32(32) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	F_my_free(m, v2066)
	mBase = m.M
	v2071 = m.ExcPending
	if v2071 != 0 {
		goto L35
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	if v2064 != 0 {
		goto L2
	} else {
		goto L297
	}
L296:
	;
	goto L295
L297:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8))) = int64(0)
	v2074 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1543, 1))))
	if v2074 == int32(0) {
		goto L248
	} else {
		goto L298
	}
L298:
	;
	goto L252
L299:
	;
	if l1 != 0 {
		goto L302
	} else {
		goto L303
	}
L300:
	;
	goto L301
L301:
	;
	v2134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v2135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2135)), 88, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 339, 4))) = uint32(v2136)
	v2139 = int64(base.Ui64(v2136) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 338, 1))) = uint8(v2139)
	v2141 = int64(32)
	v2142 = int64(base.Ui64(v2136) >> (uint(v2141) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 336, 2))) = uint16(v2142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = int32(0)
	v2146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 345, 4))) = uint32(v2146)
	v2148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 350, 1))) = uint8(v2148)
	v2151 = int64(base.Ui64(v2146) >> (uint(v2141) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 349, 1))) = uint8(v2151)
	v2156 = v43 + int32(336) | int32(7)
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1288, 4)))
	if v2157 != 0 {
		goto L307
	} else {
		goto L308
	}
L302:
	;
	v2121 = int32(20)
	goto L304
L303:
	;
	v2121 = int32(19)
	goto L304
L304:
	;
	v2122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1288, 4)))
	v2123 = int32(0)
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v2130 = F__ma_write_clr(m, l0, l7, v2121, base.B2i32(v2122 != v2123), v2125-l8, v43+int32(696), v2123)
	mBase = m.M
	v2131 = m.ExcPending
	if v2131 != 0 {
		goto L35
	} else {
		goto L305
	}
L305:
	;
	if v2130 == int32(0) {
		goto L248
	} else {
		goto L306
	}
L306:
	;
	goto L2
L307:
	;
	v2158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v2159 = v2158 - l8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = v2159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 351, 4))) = v2159
	v2169 = v43 + int32(355)
	goto L309
L308:
	;
	v2169 = v43 + int32(336) | int32(15)
	goto L309
L309:
	;
	v2171 = v43 + int32(336)
	v2172 = v2169 - v2171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 20, 4))) = v2172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 16, 4))) = v2171
	if l1 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2179)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 8))) = v2180
	v2185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 20, 4)))
	v2190 = F_translog_write_record(m, v43+int32(696), int32(18), v2185, l0, v2186, int32(3), v2134, v2156, v43+int32(32))
	mBase = m.M
	v2191 = m.ExcPending
	if v2191 != 0 {
		goto L35
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 2, 2))) = uint16(v2194)
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v2197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v2198 = v2196 - v2197
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 2))) = uint16(v2198)
	v2200 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 20, 4))) = v2172 + v2200
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203)), 24, 4))) = v2204
	v2206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v2209 = v2207 * int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2206)), 28, 4))) = v2209
	v2212 = v2134 + int32(32)
	v2215 = int32(0)
	v2216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v2218 = v2216 + v2200
	v2219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v2220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v2221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 912, 4)))
	if v2222 == v2215 {
		v2247 = v2215
		goto L317
	} else {
		goto L318
	}
L313:
	;
	if v2190 == int32(0) {
		goto L248
	} else {
		goto L314
	}
L314:
	;
	goto L2
L315:
	;
	v2266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 1132, 4)))
	v2267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 864, 4)))
	if v2267 != 0 {
		goto L328
	} else {
		goto L329
	}
L316:
	;
	if v2247 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L317:
	;
	goto L316
L318:
	;
	v2228 = l1
	v2229 = l2
	v2230 = v2222
	goto L319
L319:
	;
	v2234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2228)), 0, 1))))
	v2235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2229)), 0, 1))))
	if v2234 == v2235 {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	v2247 = v2234 - v2235
	goto L317
L321:
	;
	v2237 = int32(1)
	v2242 = v2230 - v2237
	if v2242 != 0 {
		v2228 = v2228 + v2237
		v2229 = v2229 + v2237
		v2230 = v2242
		goto L319
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	goto L320
L324:
	;
	v2247 = v2215
	goto L317
L325:
	;
	v2263 = v2134 + int32(40)
	v2264 = v2215
	v2265 = v2218
	goto L315
L326:
	;
	goto L327
L327:
	;
	v2254 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2216)), 4, 1))) = uint8(v2254)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 8, 4))) = l1
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 912, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 12, 4))) = v2257
	v2263 = v2134 + int32(48)
	v2264 = v2257
	v2265 = v2216 + int32(5)
	goto L315
L328:
	;
	v2279 = v2266
	v2282 = v2266
	v2284 = v2265
	v2294 = v2263
	v2305 = v2264
	goto L331
L329:
	;
	v2408 = v2266
	v2413 = v2265
	v2423 = v2263
	v2434 = v2264
	v2440 = v2266
	goto L330
L330:
	;
	v2441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 860, 4)))
	v2444 = v2440 + v2441*int32(40)
	if base.Ui32(v2408) < base.Ui32(v2444) {
		goto L359
	} else {
		goto L360
	}
L331:
	;
	v2312 = v2279 + int32(4)
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2312)), 0, 4)))
	v2317 = v2279 + int32(8)
	v2318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2317)), 0, 2))))
	v2319 = int32(0)
	if v2318 == v2319 {
		v2343 = v2319
		goto L334
	} else {
		goto L335
	}
L332:
	;
	v2399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 1132, 4)))
	v2408 = v2397
	v2413 = v2391
	v2423 = v2392
	v2434 = v2393
	v2440 = v2399
	goto L330
L333:
	;
	if v2343 != 0 {
		goto L342
	} else {
		goto L343
	}
L334:
	;
	goto L333
L335:
	;
	v2324 = l1 + v2313
	v2325 = l2 + v2313
	v2326 = v2318
	goto L336
L336:
	;
	v2330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2324)), 0, 1))))
	v2331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2325)), 0, 1))))
	if v2330 == v2331 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	v2343 = v2330 - v2331
	goto L334
L338:
	;
	v2333 = int32(1)
	v2338 = v2326 - v2333
	if v2338 != 0 {
		v2324 = v2324 + v2333
		v2325 = v2325 + v2333
		v2326 = v2338
		goto L336
	} else {
		goto L341
	}
L339:
	;
	goto L340
L340:
	;
	goto L337
L341:
	;
	v2343 = v2319
	goto L334
L342:
	;
	v2346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 1132, 4)))
	v2349 = base.I32_div_s(v2282-v2346, int32(40))
	if base.Ui32(v2349) <= base.Ui32(int32(250)) {
		goto L346
	} else {
		goto L347
	}
L343:
	;
	v2391 = v2284
	v2392 = v2294
	v2393 = v2305
	goto L344
L344:
	;
	v2394 = int32(40)
	v2397 = v2279 + v2394
	if base.Ui32(v2397) < base.Ui32(v2266+v2267*int32(40)) {
		v2279 = v2397
		v2282 = v2282 + v2394
		v2284 = v2391
		v2294 = v2392
		v2305 = v2393
		goto L331
	} else {
		goto L358
	}
L345:
	;
	v2380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2312)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 4))) = l1 + v2380
	v2383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2317)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 4, 4))) = v2383
	v2388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2317)), 0, 2))))
	v2391 = v2379 + v2284
	v2392 = v2294 + int32(8)
	v2393 = v2305 + v2388
	goto L344
L346:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 1))) = uint8(v2349)
	v2379 = int32(1)
	goto L345
L347:
	;
	goto L348
L348:
	;
	if base.Ui32(v2349) <= base.Ui32(int32(65535)) {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	if base.Ui32(v2349) <= base.Ui32(int32(255)) {
		goto L352
	} else {
		goto L353
	}
L350:
	;
	goto L351
L351:
	;
	if base.Ui32(v2349) <= base.Ui32(int32(16777215)) {
		goto L355
	} else {
		goto L356
	}
L352:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 1, 1))) = uint8(v2349)
	v2359 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 1))) = uint8(v2359)
	v2379 = int32(2)
	goto L345
L353:
	;
	goto L354
L354:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 1, 2))) = uint16(v2349)
	v2363 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 1))) = uint8(v2363)
	v2379 = int32(3)
	goto L345
L355:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 1, 2))) = uint16(v2349)
	v2369 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 1))) = uint8(v2369)
	v2372 = int32(base.Ui32(v2349) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 3, 1))) = uint8(v2372)
	v2379 = int32(4)
	goto L345
L356:
	;
	goto L357
L357:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 1, 4))) = v2349
	v2376 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 1))) = uint8(v2376)
	v2379 = int32(5)
	goto L345
L358:
	;
	goto L332
L359:
	;
	v2450 = v2220
	v2460 = v2413
	v2461 = v2219
	v2469 = int32(0)
	v2470 = v2423
	v2481 = v2434
	goto L362
L360:
	;
	v2795 = v2413
	v2805 = v2423
	v2816 = v2434
	goto L361
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(332))), 0, 4))) = (v2805 - v2212) >> (uint(int32(3)) % 32)
	v2826 = v2795 - v2218
	if base.Ui32(int32(251)) <= base.Ui32(v2826) {
		goto L457
	} else {
		goto L458
	}
L362:
	;
	v2487 = v2408 + v2469
	v2490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(18))), 0, 1))))
	v2493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(14))), 0, 2))))
	v2495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2493)), 0, 1))))
	if v2490&v2495 != 0 {
		v2766 = v2450
		v2770 = v2460
		v2771 = v2461
		v2773 = v2470
		v2777 = v2481
		goto L364
	} else {
		goto L365
	}
L363:
	;
	v2795 = v2770
	v2805 = v2773
	v2816 = v2777
	goto L361
L364:
	;
	v2779 = v2469 + int32(40)
	if base.Ui32(v2408+v2779) < base.Ui32(v2444) {
		v2450 = v2766
		v2460 = v2770
		v2461 = v2771
		v2469 = v2779
		v2470 = v2773
		v2481 = v2777
		goto L362
	} else {
		goto L455
	}
L365:
	;
	v2499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(19))), 0, 1))))
	if v2499 != 0 {
		goto L368
	} else {
		goto L369
	}
L366:
	;
	v2570 = v2487 + int32(4)
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 0, 4)))
	v2572 = l2 + v2571
	v2573 = v2571 + l1
	v2576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(8))), 0, 2))))
	v2577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487)), 0, 4)))
	switch v2577 - int32(1) {
	case 0:
		v2588 = v2576
		v2589 = v2572
		v2590 = v2573
		goto L390
	default:
		v2648 = v2450
		v2649 = v2576
		v2650 = v2576
		v2651 = v2461
		v2652 = v2572
		v2654 = v2573
		goto L388
	case 3:
		goto L389
	case 7:
		goto L391
	}
L367:
	;
	v2559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2493)), 0, 1))))
	if v2490&v2559 != 0 {
		v2568 = int32(1)
		goto L366
	} else {
		goto L386
	}
L368:
	;
	v2502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(16))), 0, 2))))
	v2503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v2505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2502+v2503)), 0, 1))))
	if v2505&v2499 == int32(0) {
		goto L367
	} else {
		goto L371
	}
L369:
	;
	goto L370
L370:
	;
	v2553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2493)), 0, 1))))
	v2568 = base.B2i32(v2490&v2553 != int32(0))
	goto L366
L371:
	;
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v2511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2509+v2502)), 0, 1))))
	if v2511&v2499 != 0 {
		v2766 = v2450
		v2770 = v2460
		v2771 = v2461
		v2773 = v2470
		v2777 = v2481
		goto L364
	} else {
		goto L372
	}
L372:
	;
	v2513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 1132, 4)))
	v2516 = base.I32_div_s(v2487-v2513, int32(40))
	if base.Ui32(v2516) <= base.Ui32(int32(250)) {
		goto L374
	} else {
		goto L375
	}
L373:
	;
	v2547 = v2546 + v2460
	v2548 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 1))) = uint8(v2548)
	v2766 = v2450
	v2770 = v2547 + int32(1)
	v2771 = v2461
	v2773 = v2470
	v2777 = v2481
	goto L364
L374:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2516)
	v2546 = int32(1)
	goto L373
L375:
	;
	goto L376
L376:
	;
	if base.Ui32(v2516) <= base.Ui32(int32(65535)) {
		goto L377
	} else {
		goto L378
	}
L377:
	;
	if base.Ui32(v2516) <= base.Ui32(int32(255)) {
		goto L380
	} else {
		goto L381
	}
L378:
	;
	goto L379
L379:
	;
	if base.Ui32(v2516) <= base.Ui32(int32(16777215)) {
		goto L383
	} else {
		goto L384
	}
L380:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 1))) = uint8(v2516)
	v2526 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2526)
	v2546 = int32(2)
	goto L373
L381:
	;
	goto L382
L382:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 2))) = uint16(v2516)
	v2530 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2530)
	v2546 = int32(3)
	goto L373
L383:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 2))) = uint16(v2516)
	v2536 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2536)
	v2539 = int32(base.Ui32(v2516) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 3, 1))) = uint8(v2539)
	v2546 = int32(4)
	goto L373
L384:
	;
	goto L385
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 4))) = v2516
	v2543 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2543)
	v2546 = int32(5)
	goto L373
L386:
	;
	v2561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v2563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561+v2502)), 0, 1))))
	v2568 = base.B2i32(v2563&v2499 != int32(0))
	goto L366
L387:
	;
	v2694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2221)), 1132, 4)))
	v2697 = base.I32_div_s(v2487-v2694, int32(40))
	if base.Ui32(v2697) <= base.Ui32(int32(250)) {
		goto L430
	} else {
		goto L431
	}
L388:
	;
	if base.B2i32(v2649 != v2650)|v2568 != 0 {
		goto L416
	} else {
		goto L417
	}
L389:
	;
	v2606 = v2576 - int32(8)
	switch v2606 - int32(1) {
	case 0:
		goto L406
	case 1:
		goto L405
	case 2:
		goto L404
	case 3:
		goto L403
	default:
		v2620 = int32(0)
		goto L402
	}
L390:
	;
	if base.Ui32(v2588) <= base.Ui32(int32(255)) {
		goto L392
	} else {
		goto L393
	}
L391:
	;
	v2584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+int32(12))), 0, 2))))
	v2588 = v2576 - int32(1)
	v2589 = v2572 + v2584
	v2590 = v2584 + v2573
	goto L390
L392:
	;
	v2594 = v2450 + int32(1)
	v2595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2450)), 0, 1))))
	if v2568 != 0 {
		goto L395
	} else {
		goto L396
	}
L393:
	;
	goto L394
L394:
	;
	v2600 = v2450 + int32(2)
	v2601 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2450)), 0, 2))))
	if v2568 != 0 {
		goto L398
	} else {
		goto L399
	}
L395:
	;
	v2687 = v2594
	v2689 = v2595
	v2690 = v2461
	v2693 = v2590
	goto L387
L396:
	;
	goto L397
L397:
	;
	v2596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2461)), 0, 1))))
	v2648 = v2594
	v2649 = v2595
	v2650 = v2596
	v2651 = v2461 + int32(1)
	v2652 = v2589
	v2654 = v2590
	goto L388
L398:
	;
	v2687 = v2600
	v2689 = v2601
	v2690 = v2461
	v2693 = v2590
	goto L387
L399:
	;
	goto L400
L400:
	;
	v2602 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2461)), 0, 2))))
	v2648 = v2600
	v2649 = v2601
	v2650 = v2602
	v2651 = v2461 + int32(2)
	v2652 = v2589
	v2654 = v2590
	goto L388
L401:
	;
	v2623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 0, 4)))
	v2626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2623+v2606)), 0, 4)))
	if v2568 != 0 {
		goto L407
	} else {
		goto L408
	}
L402:
	;
	v2622 = v2620
	goto L401
L403:
	;
	v2619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 0, 4)))
	v2620 = v2619
	goto L402
L404:
	;
	v2612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 0, 2))))
	v2615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573+int32(2))), 0, 1))))
	v2622 = v2612 | v2615<<(uint(int32(16))%32)
	goto L401
L405:
	;
	v2611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 0, 2))))
	v2622 = v2611
	goto L401
L406:
	;
	v2610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2573)), 0, 1))))
	v2622 = v2610
	goto L401
L407:
	;
	v2687 = v2450
	v2689 = v2622
	v2690 = v2461
	v2693 = v2626
	goto L387
L408:
	;
	goto L409
L409:
	;
	switch v2606 - int32(1) {
	case 0:
		goto L415
	case 1:
		goto L414
	case 2:
		goto L413
	case 3:
		goto L412
	default:
		v2640 = int32(0)
		goto L411
	}
L410:
	;
	v2643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 0, 4)))
	v2646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2643+v2606)), 0, 4)))
	v2648 = v2450
	v2649 = v2622
	v2650 = v2642
	v2651 = v2461
	v2652 = v2646
	v2654 = v2626
	goto L388
L411:
	;
	v2642 = v2640
	goto L410
L412:
	;
	v2639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572)), 0, 4)))
	v2640 = v2639
	goto L411
L413:
	;
	v2632 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572)), 0, 2))))
	v2635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572+int32(2))), 0, 1))))
	v2642 = v2632 | v2635<<(uint(int32(16))%32)
	goto L410
L414:
	;
	v2631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572)), 0, 2))))
	v2642 = v2631
	goto L410
L415:
	;
	v2630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2572)), 0, 1))))
	v2642 = v2630
	goto L410
L416:
	;
	v2687 = v2648
	v2689 = v2649
	v2690 = v2651
	v2693 = v2654
	goto L387
L417:
	;
	goto L418
L418:
	;
	v2657 = int32(0)
	if v2650 == v2657 {
		v2681 = v2657
		goto L420
	} else {
		goto L421
	}
L419:
	;
	if v2681 == int32(0) {
		v2766 = v2648
		v2770 = v2460
		v2771 = v2651
		v2773 = v2470
		v2777 = v2481
		goto L364
	} else {
		goto L428
	}
L420:
	;
	goto L419
L421:
	;
	v2662 = v2654
	v2663 = v2652
	v2664 = v2650
	goto L422
L422:
	;
	v2668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2662)), 0, 1))))
	v2669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2663)), 0, 1))))
	if v2668 == v2669 {
		goto L424
	} else {
		goto L425
	}
L423:
	;
	v2681 = v2668 - v2669
	goto L420
L424:
	;
	v2671 = int32(1)
	v2676 = v2664 - v2671
	if v2676 != 0 {
		v2662 = v2662 + v2671
		v2663 = v2663 + v2671
		v2664 = v2676
		goto L422
	} else {
		goto L427
	}
L425:
	;
	goto L426
L426:
	;
	goto L423
L427:
	;
	v2681 = v2657
	goto L420
L428:
	;
	v2687 = v2648
	v2689 = v2650
	v2690 = v2651
	v2693 = v2654
	goto L387
L429:
	;
	v2728 = v2727 + v2460
	if base.Ui32(v2689) <= base.Ui32(int32(250)) {
		goto L443
	} else {
		goto L444
	}
L430:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2697)
	v2727 = int32(1)
	goto L429
L431:
	;
	goto L432
L432:
	;
	if base.Ui32(v2697) <= base.Ui32(int32(65535)) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	if base.Ui32(v2697) <= base.Ui32(int32(255)) {
		goto L436
	} else {
		goto L437
	}
L434:
	;
	goto L435
L435:
	;
	if base.Ui32(v2697) <= base.Ui32(int32(16777215)) {
		goto L439
	} else {
		goto L440
	}
L436:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 1))) = uint8(v2697)
	v2707 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2707)
	v2727 = int32(2)
	goto L429
L437:
	;
	goto L438
L438:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 2))) = uint16(v2697)
	v2711 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2711)
	v2727 = int32(3)
	goto L429
L439:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 2))) = uint16(v2697)
	v2717 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2717)
	v2720 = int32(base.Ui32(v2697) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 3, 1))) = uint8(v2720)
	v2727 = int32(4)
	goto L429
L440:
	;
	goto L441
L441:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 1, 4))) = v2697
	v2724 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2460)), 0, 1))) = uint8(v2724)
	v2727 = int32(5)
	goto L429
L442:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470)), 4, 4))) = v2689
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2470)), 0, 4))) = v2693
	v2766 = v2687
	v2770 = v2758 + v2728
	v2771 = v2690
	v2773 = v2470 + int32(8)
	v2777 = v2689 + v2481
	goto L364
L443:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 1))) = uint8(v2689)
	v2758 = int32(1)
	goto L442
L444:
	;
	goto L445
L445:
	;
	if base.Ui32(v2689) <= base.Ui32(int32(65535)) {
		goto L446
	} else {
		goto L447
	}
L446:
	;
	if base.Ui32(v2689) <= base.Ui32(int32(255)) {
		goto L449
	} else {
		goto L450
	}
L447:
	;
	goto L448
L448:
	;
	if base.Ui32(v2689) <= base.Ui32(int32(16777215)) {
		goto L452
	} else {
		goto L453
	}
L449:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 1, 1))) = uint8(v2689)
	v2738 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 1))) = uint8(v2738)
	v2758 = int32(2)
	goto L442
L450:
	;
	goto L451
L451:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 1, 2))) = uint16(v2689)
	v2742 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 1))) = uint8(v2742)
	v2758 = int32(3)
	goto L442
L452:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 1, 2))) = uint16(v2689)
	v2748 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 1))) = uint8(v2748)
	v2751 = int32(base.Ui32(v2689) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 3, 1))) = uint8(v2751)
	v2758 = int32(4)
	goto L442
L453:
	;
	goto L454
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 1, 4))) = v2689
	v2755 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2728)), 0, 1))) = uint8(v2755)
	v2758 = int32(5)
	goto L442
L455:
	;
	goto L363
L456:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 0, 4)))
	v2870 = v2795 - v2869
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 4, 4))) = v2870
	v2876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2134)), 20, 4)))
	v2880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4)))
	v2885 = F_translog_write_record(m, v43+int32(696), int32(20), v2876, l0, v2877+(v2209+(v2870+v2816)), v2880+int32(4), v2134, v2156, v43+int32(32))
	mBase = m.M
	v2886 = m.ExcPending
	if v2886 != 0 {
		goto L35
	} else {
		goto L475
	}
L457:
	;
	if base.Ui32(v2826) < base.Ui32(int32(65536)) {
		goto L460
	} else {
		goto L461
	}
L458:
	;
	goto L459
L459:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 0, 4))) = v2216 + int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2216)), 3, 1))) = uint8(v2826)
	goto L456
L460:
	;
	if base.Ui32(v2826) < base.Ui32(int32(256)) {
		goto L463
	} else {
		goto L464
	}
L461:
	;
	goto L462
L462:
	;
	if base.Ui32(v2826) < base.Ui32(int32(16777216)) {
		goto L469
	} else {
		goto L470
	}
L463:
	;
	v2835 = int32(-2)
	goto L465
L464:
	;
	v2835 = int32(-3)
	goto L465
L465:
	;
	v2836 = v2218 + v2835
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 0, 4))) = v2836
	if base.Ui32(v2826) <= base.Ui32(int32(255)) {
		goto L466
	} else {
		goto L467
	}
L466:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2836)), 1, 1))) = uint8(v2826)
	v2841 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2836)), 0, 1))) = uint8(v2841)
	goto L456
L467:
	;
	goto L468
L468:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2836)), 1, 2))) = uint16(v2826)
	v2844 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2836)), 0, 1))) = uint8(v2844)
	goto L456
L469:
	;
	v2850 = int32(-4)
	goto L471
L470:
	;
	v2850 = int32(-5)
	goto L471
L471:
	;
	v2851 = v2218 + v2850
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2212)), 0, 4))) = v2851
	if base.Ui32(v2826) <= base.Ui32(int32(16777215)) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 1, 2))) = uint16(v2826)
	v2856 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 0, 1))) = uint8(v2856)
	v2859 = int32(base.Ui32(v2826) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 3, 1))) = uint8(v2859)
	goto L456
L473:
	;
	goto L474
L474:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 1, 4))) = v2826
	v2862 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 0, 1))) = uint8(v2862)
	goto L456
L475:
	;
	if v2885 != 0 {
		goto L2
	} else {
		goto L476
	}
L476:
	;
	goto L248
L477:
	;
	if v3343 != 0 {
		goto L2
	} else {
		goto L541
	}
L478:
	;
	v2961 = v2929 + int32(1824)
	if v2957 == v2959 {
		goto L487
	} else {
		goto L488
	}
L479:
	;
	v2936 = int32(4)
	v2938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2927)), 12, 4)))
	v2939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2012, 4)))
	if base.Ui32(v2938) < base.Ui32(v2939) {
		v2949 = v2936
		goto L482
	} else {
		goto L483
	}
L480:
	;
	goto L481
L481:
	;
	v2955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2927)), 21, 1))))
	v2957 = v2955
	v2959 = int32(4)
	goto L478
L482:
	;
	if v2933&int32(2) == int32(0) {
		v2957 = v2949
		v2959 = v2936
		goto L478
	} else {
		goto L486
	}
L483:
	;
	v2942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2008, 4)))
	if base.Ui32(v2938) < base.Ui32(v2942) {
		v2949 = int32(3)
		goto L482
	} else {
		goto L484
	}
L484:
	;
	v2945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2004, 4)))
	if base.Ui32(v2938) < base.Ui32(v2945) {
		v2949 = int32(2)
		goto L482
	} else {
		goto L485
	}
L485:
	;
	v2947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2000, 4)))
	v2949 = base.B2i32(base.Ui32(v2938) < base.Ui32(v2947))
	goto L482
L486:
	;
	v2954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2927)), 21, 1))))
	v2957 = v2949
	v2959 = v2954
	goto L478
L487:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v2928) {
		goto L491
	} else {
		goto L492
	}
L488:
	;
	v2963 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2927)), 0, 8)))
	v2964 = F_set_page_bits(m, l0, v2961, v2963, v2957)
	mBase = m.M
	v2965 = m.ExcPending
	if v2965 != 0 {
		goto L35
	} else {
		goto L489
	}
L489:
	;
	if v2964 == int32(0) {
		goto L487
	} else {
		goto L490
	}
L490:
	;
	v2968 = F___pthread_mutex_unlock(m, v2931)
	mBase = m.M
	v3343 = int32(1)
	goto L477
L491:
	;
	v2972 = int32(24)
	v2987 = v2927 + v2972
	goto L494
L492:
	;
	goto L493
L493:
	;
	v3118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4)))
	if v3118 == int32(0) {
		goto L519
	} else {
		goto L520
	}
L494:
	;
	v3019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987+int32(8))), 0, 4)))
	if v3019 == int32(0) {
		goto L496
	} else {
		goto L497
	}
L495:
	;
	goto L493
L496:
	;
	v3076 = v2987 + int32(24)
	if base.Ui32(v3076) < base.Ui32(v2927+v2928*v2972) {
		v2987 = v3076
		goto L494
	} else {
		goto L518
	}
L497:
	;
	v3024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987+int32(20))), 0, 1))))
	v3026 = v3024 & int32(1)
	if v3024&int32(4) != 0 {
		goto L498
	} else {
		goto L499
	}
L498:
	;
	if v3026 != 0 {
		goto L502
	} else {
		goto L503
	}
L499:
	;
	goto L500
L500:
	;
	if v3026 != 0 {
		goto L496
	} else {
		goto L515
	}
L501:
	;
	if v3057 == v3056 {
		goto L496
	} else {
		goto L512
	}
L502:
	;
	v3032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987+int32(12))), 0, 4)))
	v3033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2000, 4)))
	if base.Ui32(v3033) <= base.Ui32(v3032) {
		v3043 = int32(0)
		goto L505
	} else {
		goto L506
	}
L503:
	;
	goto L504
L504:
	;
	v3054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987+int32(21))), 0, 1))))
	v3056 = v3054
	v3057 = int32(7)
	goto L501
L505:
	;
	if v3024&int32(2) == int32(0) {
		v3056 = v3043
		v3057 = int32(7)
		goto L501
	} else {
		goto L511
	}
L506:
	;
	v3036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2024, 4)))
	if base.Ui32(v3032) < base.Ui32(v3036) {
		v3043 = int32(7)
		goto L505
	} else {
		goto L507
	}
L507:
	;
	v3040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 2020, 4)))
	if base.Ui32(v3032) < base.Ui32(v3040) {
		goto L508
	} else {
		goto L509
	}
L508:
	;
	v3042 = int32(6)
	goto L510
L509:
	;
	v3042 = int32(5)
	goto L510
L510:
	;
	v3043 = v3042
	goto L505
L511:
	;
	v3051 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987+int32(21))), 0, 1))))
	v3056 = v3043
	v3057 = v3051
	goto L501
L512:
	;
	v3059 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987)), 0, 8)))
	v3060 = F_set_page_bits(m, l0, v2961, v3059, v3056)
	mBase = m.M
	v3061 = m.ExcPending
	if v3061 != 0 {
		goto L35
	} else {
		goto L513
	}
L513:
	;
	if v3060 == int32(0) {
		goto L496
	} else {
		goto L514
	}
L514:
	;
	v3064 = F___pthread_mutex_unlock(m, v2931)
	mBase = m.M
	v3343 = int32(1)
	goto L477
L515:
	;
	v3066 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987)), 0, 8)))
	v3067 = F__ma_bitmap_reset_full_page_bits(m, l0, v2961, v3066, v3019)
	mBase = m.M
	v3068 = m.ExcPending
	if v3068 != 0 {
		goto L35
	} else {
		goto L516
	}
L516:
	;
	if v3067 == int32(0) {
		goto L496
	} else {
		goto L517
	}
L517:
	;
	v3071 = F___pthread_mutex_unlock(m, v2931)
	mBase = m.M
	v3343 = int32(1)
	goto L477
L518:
	;
	goto L495
L519:
	;
	v3121 = F___pthread_mutex_unlock(m, v2931)
	mBase = m.M
	v3343 = int32(0)
	goto L477
L520:
	;
	goto L521
L521:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = int32(0)
	v3125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 1872, 4)))
	v3127 = v3125 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 1872, 4))) = v3127
	if v3127 != 0 {
		goto L522
	} else {
		goto L523
	}
L522:
	;
	v3301 = F___pthread_mutex_unlock(m, v2931)
	mBase = m.M
	v3343 = int32(0)
	goto L477
L523:
	;
	v3129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3129)), 2056, 4)))
	if v3130 != 0 {
		goto L524
	} else {
		goto L525
	}
L524:
	;
	v3131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3129)), 2052, 4)))
	v3144 = v3130 << (uint(int32(4)) % 32)
	goto L527
L525:
	;
	goto L526
L526:
	;
	v3229 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3129)), 2056, 4))) = v3229
	v3231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2929)), 1876, 4)))
	if v3231 == v3229 {
		goto L522
	} else {
		goto L530
	}
L527:
	;
	v3174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3129)), 1196, 4)))
	v3175 = v3131 + v3144
	v3176 = int32(16)
	v3178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3175-v3176)), 0, 4)))
	v3181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3175-int32(12))), 0, 4)))
	v3183 = int64(0)
	F_pagecache_unlock_by_link(m, v3174, v3178, v3181, int32(3), v3183, v3183, int32(0))
	mBase = m.M
	v3188 = v3144 - v3176
	if v3188 != 0 {
		v3144 = v3188
		goto L527
	} else {
		goto L529
	}
L528:
	;
	goto L526
L529:
	;
	goto L528
L530:
	;
	v3235 = v2929 + int32(1948)
	v3237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 0, 4)))
	if v3237 == int32(0) {
		goto L532
	} else {
		goto L533
	}
L531:
	;
	goto L522
L532:
	;
	v3241 = F___private_cond_signal(m, v3235, int32(-1))
	mBase = m.M
	goto L531
L533:
	;
	goto L534
L534:
	;
	v3242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3235)), 12, 4)))
	if v3242 != 0 {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v3244 = v2929 + int32(1956)
	goto L538
L536:
	;
	goto L537
L537:
	;
	goto L531
L538:
	;
	v3247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3244)), 0, 4)))
	v3251 = base.AtomicRmwCmpxchg32(m, v3244, int32(0), v3247, v3247+int32(1))
	if v3247 != v3251 {
		goto L538
	} else {
		goto L540
	}
L539:
	;
	F___wasilibc_futex_wake_wasix(m, v3244, int32(2147483647))
	mBase = m.M
	goto L537
L540:
	;
	goto L539
L541:
	;
	v3344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8)))
	v3348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v3348 != 0 {
		goto L543
	} else {
		goto L544
	}
L542:
	;
	if v1455 != 0 {
		goto L549
	} else {
		goto L550
	}
L543:
	;
	v3349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v3354 = v3348 << (uint(int32(4)) % 32)
	goto L546
L544:
	;
	goto L545
L545:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L542
L546:
	;
	v3357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3357)), 1196, 4)))
	v3359 = v3354 + v3349
	v3360 = int32(16)
	v3362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3359-v3360)), 0, 4)))
	v3365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3359-int32(12))), 0, 4)))
	v3367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3367)), 80, 8)))
	v3371 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3359-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v3358, v3362, v3365, int32(3), v3368, v3344, v3371)
	mBase = m.M
	v3374 = v3354 - v3360
	if v3374 != 0 {
		v3354 = v3374
		goto L546
	} else {
		goto L548
	}
L547:
	;
	goto L545
L548:
	;
	goto L547
L549:
	;
	v3382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8)))
	v3385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v3387 = F_write_full_pages(m, l0, v3382, v49+int32(24), v3385, v1464-v3385)
	mBase = m.M
	v3388 = m.ExcPending
	if v3388 != 0 {
		goto L35
	} else {
		goto L552
	}
L550:
	;
	goto L551
L551:
	;
	if base.Ui32(v614) < base.Ui32(v468) {
		goto L554
	} else {
		goto L555
	}
L552:
	;
	if v3387 != 0 {
		goto L2
	} else {
		goto L553
	}
L553:
	;
	goto L551
L554:
	;
	v3408 = v614
	v3422 = v628
	v3428 = v634
	goto L557
L555:
	;
	goto L556
L556:
	;
	v3522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3522)), 80, 8))) = int64(0)
	v3672 = int32(0)
	goto L1
L557:
	;
	v3431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3428)), 0, 4)))
	if v3431 != 0 {
		goto L559
	} else {
		goto L560
	}
L558:
	;
	goto L556
L559:
	;
	v3432 = int32(8)
	v3434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3408+v3432)), 0, 2))))
	v3435 = int32(4)
	v3437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3408+v3435)), 0, 4)))
	v3442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3434+(l2+v3437)-v3432)), 0, 4)))
	v3443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3422)), 16, 4)))
	v3449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3422+v3443*int32(24)-v3435)), 0, 1))))
	if v3449&v3435 != 0 {
		goto L563
	} else {
		goto L564
	}
L560:
	;
	v3474 = v3422
	goto L561
L561:
	;
	v3478 = v3408 + int32(40)
	if base.Ui32(v3478) < base.Ui32(v468) {
		v3408 = v3478
		v3422 = v3474
		v3428 = v3428 + int32(4)
		goto L557
	} else {
		goto L569
	}
L562:
	;
	v3474 = v3422 + v3467*int32(24)
	goto L561
L563:
	;
	v3452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1464, 4)))
	v3453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2128, 4)))
	v3457 = base.I32_rem_u_s(v3431, v3452-v3453-int32(12))
	v3458 = v3431 - v3457
	if v3458 == int32(0) {
		v3467 = v3443
		goto L562
	} else {
		goto L566
	}
L564:
	;
	v3461 = v3431
	goto L565
L565:
	;
	v3462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8)))
	v3463 = F_write_full_pages(m, l0, v3462, v3422, v3442, v3461)
	mBase = m.M
	v3464 = m.ExcPending
	if v3464 != 0 {
		goto L35
	} else {
		goto L567
	}
L566:
	;
	v3461 = v3458
	goto L565
L567:
	;
	if v3463 != 0 {
		goto L2
	} else {
		goto L568
	}
L568:
	;
	v3465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3422)), 16, 4)))
	v3467 = v3465
	goto L562
L569:
	;
	goto L558
L570:
	;
	goto L2
L571:
	;
	v3613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3612)), 0, 4)))
	v3618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v3618 != 0 {
		goto L573
	} else {
		goto L574
	}
L572:
	;
	v3654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3654)), 80, 8))) = int64(0)
	v3657 = m.G1
	v3660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3657+int32(368))), 0, 4)))
	goto L579
L573:
	;
	v3619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v3624 = v3618 << (uint(int32(4)) % 32)
	goto L576
L574:
	;
	goto L575
L575:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L572
L576:
	;
	v3627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3627)), 1196, 4)))
	v3629 = v3624 + v3619
	v3630 = int32(16)
	v3632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3629-v3630)), 0, 4)))
	v3635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3629-int32(12))), 0, 4)))
	v3637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3638 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3637)), 80, 8)))
	v3641 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3629-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v3628, v3632, v3635, int32(3), v3638, int64(0), v3641)
	mBase = m.M
	v3644 = v3624 - v3630
	if v3644 != 0 {
		v3624 = v3644
		goto L576
	} else {
		goto L578
	}
L577:
	;
	goto L575
L578:
	;
	goto L577
L579:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3660)), 0, 4))) = v3613
	v3672 = int32(1)
	goto L1
}
func F_write_tail(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int64
	_ = v180
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1464, 4))))
	v19 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v19)
	v22 = int32(32)
	if base.Ui32(l3) <= base.Ui32(v22) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = v22
	goto L3
L2:
	;
	v25 = l3
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v27 == int32(65535) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v15 + int32(80)
	return v233
L5:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	if l3 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v33 = F_get_head_or_tail_page(m, l0, l1, v26, v25, int32(2), v15+int32(56))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v44 = F_get_rowpos_in_head_or_tail_page(m, l0, l1, v26, v25, int32(2), v27&int32(-32769), v15+int32(56))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L9
	} else {
		goto L12
	}
L9:
	;
	return int32(0)
L10:
	;
	if v33 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v233 = v19
	goto L4
L12:
	;
	if v44 != 0 {
		v233 = v19
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	base.MemoryCopy(m, v47, l2, l3)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1543, 1))))
	if v49 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 2, 2))) = uint16(v25)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	v91 = v90 - v25
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 10, 2))) = uint16(v91)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v85 + int32(32768)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 900, 4)))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 1))))
	v100 = v96 + v97 + int32(1)
	if base.Ui32(v100) < base.Ui32(int32(256)) {
		v151 = v91
		goto L26
	} else {
		goto L27
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	v85 = v52
	goto L17
L19:
	;
	goto L20
L20:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 55, 1))) = uint8(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v47
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 50, 4))) = uint32(v56)
	v59 = int64(base.Ui64(v56) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 54, 1))) = uint8(v59)
	v61 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v15 + int32(48)
	if v46&int32(255) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v73 = int32(2)
	goto L23
L22:
	;
	v73 = int32(4)
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v83 = F_translog_write_record(m, v15+v61, v73, v74, l0, v25+int32(8), int32(4), v15+int32(16), v15+int32(48), int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if v83 != 0 {
		v233 = v19
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v85 = v53
	goto L17
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v151
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	v164 = v162 | int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v164)
	if v46&int32(255) != 0 {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 9, 1))))
	if v103 == int32(255) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v151 = int32(0)
	goto L26
L29:
	;
	v107 = v100 - int32(256)
	if v107 == int32(0) {
		v151 = v91
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1464, 4)))
	v115 = v103
	v117 = v107
	goto L31
L31:
	;
	v124 = int32(255)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v110-v115&v124<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v131 == v124 {
		goto L28
	} else {
		goto L33
	}
L32:
	;
	v151 = v91
	goto L26
L33:
	;
	v135 = v117 - int32(1)
	if v135 != 0 {
		v115 = v131
		v117 = v135
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v168 = int32(0)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1196, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	v174 = v170 + v171<<(uint(int32(4))%32)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174-int32(16))), 0, 4)))
	v180 = int64(0)
	F_pagecache_unlock_by_link(m, v169, v177, int32(7), v168, v180, v180, int32(1))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174-int32(12))), 0, 4))) = int32(5)
	v233 = v168
	goto L4
L36:
	;
	goto L37
L37:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1196, 4)))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v192 = int32(0)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1484, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4)))
	v202 = F_pagecache_write_part(m, v188, l0+int32(768), v191, v192, v89, v193, int32(3), int32(2), v192, v15+int32(16), int64(0), v192, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	if v202 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v206 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v206)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = int32(5)
	v214 = F_insert_dynamic(m, l0+int32(512), v15+int32(16))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L9
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v217 = v216 * v18
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 8)))
	if base.Ui64(v217) < base.Ui64(v218) {
		v233 = v202
		goto L4
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v222 = F__ma_set_share_data_file_length(m, l0, v217+v18)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	if v222 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v224 = int32(1)
	goto L47
L46:
	;
	v224 = v202
	goto L47
L47:
	;
	v233 = v224
	goto L4
}
func F_wt_resource_create(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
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
	var v41 int64
	_ = v41
	var v45 int64
	_ = v45
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v57 int64
	_ = v57
	var v61 int64
	_ = v61
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v91 int64
	_ = v91
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16003488, 0, 4)))
	v4 = l0 + v3
	base.MemoryFill(m, v4, int32(0), int32(184))
	v8 = int32(24)
	v16 = m.G0
	v17 = int32(48)
	v18 = v16 - v17
	v20 = v18 + int32(8)
	v21 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v21
	v24 = v18 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v21
	v28 = v18 + v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8))) = v21
	v31 = int32(32)
	v32 = v18 + v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v21
	v35 = int32(40)
	v36 = v18 + v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v21
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v8)), 0, 8))) = v41
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v31)), 0, 8))) = v45
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v35)), 0, 8))) = v49
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v17)), 0, 8))) = v53
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(56))), 0, 8))) = v57
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(64))), 0, 8))) = v61
	v70 = m.G0
	v72 = v70 - int32(32)
	v74 = v72 + int32(16)
	v75 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v75
	v78 = v72 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v75
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 8))) = v75
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(72))), 0, 8))) = v83
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(80))), 0, 8))) = v87
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(88))), 0, 8))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 148, 4))) = int32(0)
	v106 = m.G0
	v108 = v106 - int32(48)
	v110 = v108 + int32(8)
	v111 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8))) = v111
	v114 = v108 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8))) = v111
	v118 = v108 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8))) = v111
	v122 = v108 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = v111
	v126 = v108 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v111
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v111
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(100))), 0, 8))) = v131
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(108))), 0, 8))) = v135
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(116))), 0, 8))) = v139
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(124))), 0, 8))) = v143
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(132))), 0, 8))) = v147
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(140))), 0, 8))) = v151
	v154 = int32(0)
	v162 = F_init_dynamic_array2(m, v154, v4+int32(152), int32(4), v154, v154, int32(5), v154)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		return
	} else {
		return
	}
}
