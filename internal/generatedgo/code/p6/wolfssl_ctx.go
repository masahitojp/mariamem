package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_CTX_GetHeap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		return v3
	} else {
		if l1 == int32(0) {
			return int32(0)
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
			return v9
		}
	}
}
func F_wolfSSL_CTX_SetCRL_Cb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v4 = int32(-173)
	if l0 == int32(0) {
		v13 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v7 == int32(0) {
			v13 = v4
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 4))) = l1
			v13 = int32(1)
		}
	}
	return v13
}
func F_wolfSSL_CTX_SetMinDhKey_Sz(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = int32(-173)
	if l0 == int32(0) {
		v15 = v4
	} else {
		if base.Ui32(int32(16000)) < base.Ui32(l1) {
			v15 = v4
		} else {
			if l1&int32(7) != 0 {
				v15 = v4
			} else {
				v12 = int32(base.Ui32(l1) >> (uint(int32(3)) % 32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 2))) = uint16(v12)
				v15 = int32(1)
			}
		}
	}
	return v15
}
func F_wolfSSL_CTX_add1_to_CA_list(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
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
	v3 = int32(0)
	if l0 == v3 {
		v27 = v3
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v3
			return v27
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			if v8 == int32(0) {
				v12 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v12 == int32(0) {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v29
						return v29
					} else {
						v18, v18__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(0), v18, v18__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(38654705664)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v12
						v24 = v12
						v25 = F_add_to_ca_names_list(m, v24, l1)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = v25
							return v27
						}
					}
				}
			} else {
				v24 = v8
				v25 = F_add_to_ca_names_list(m, v24, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = v25
					return v27
				}
			}
		}
	}
}
func F_wolfSSL_CTX_add_client_CA(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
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
	v3 = int32(0)
	if l0 == v3 {
		v27 = v3
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v3
			return v27
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			if v8 == int32(0) {
				v12 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v12 == int32(0) {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v29
						return v29
					} else {
						v18, v18__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v12, int32(0), v18, v18__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(38654705664)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v12
						v24 = v12
						v25 = F_add_to_ca_names_list(m, v24, l1)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = v25
							return v27
						}
					}
				}
			} else {
				v24 = v8
				v25 = F_add_to_ca_names_list(m, v24, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = v25
					return v27
				}
			}
		}
	}
}
func F_wolfSSL_CTX_flush_sessions(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v111, v111__h uint64
	_, _ = v111, v111__h
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	v4, v4__h = 0x0, 0x0
	v8 = int32(0)
	goto L1
L1:
	;
	v14 = F___pthread_mutex_lock(m, int32(18972976))
	mBase = m.M
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return
L3:
	;
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v15 = int32(-106)
	goto L6
L5:
	;
	v15 = int32(0)
	goto L6
L6:
	;
	goto L3
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973116))), 0, 1))))
	if v22 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	goto L2
L10:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973332))), 0, 1))))
	if v81 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973080))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973076))), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v29+v32) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973064))), 0, 4)))
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	m.T0[v37].(func(*base.Module, int32, int32))(m, int32(0), v8+int32(18973016))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v47 = base.AtomicFence(m)
	v52, v52__h = 0x0, 0x0
	v53 = int32(0)
	base.Simd_p_v128_store(m, v8+int32(18973149), v53, v52, v52__h)
	base.Simd_p_v128_store(m, v8+int32(18973133), v53, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973117), v53, v4, v4__h)
	v63 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973116))), 0, 1))) = uint8(v53)
	base.Simd_p_v128_store(m, v8+int32(18973100), v53, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973084), v53, v4, v4__h)
	goto L10
L16:
	;
	return
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973064))), 0, 4))) = int32(0)
	goto L15
L18:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973548))), 0, 1))))
	if v140 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973296))), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973292))), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v88+v91) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973280))), 0, 4)))
	if v96 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	m.T0[v96].(func(*base.Module, int32, int32))(m, int32(0), v8+int32(18973232))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L16
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v106 = base.AtomicFence(m)
	v111, v111__h = 0x0, 0x0
	v112 = int32(0)
	base.Simd_p_v128_store(m, v8+int32(18973365), v112, v111, v111__h)
	base.Simd_p_v128_store(m, v8+int32(18973349), v112, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973333), v112, v4, v4__h)
	v122 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973332))), 0, 1))) = uint8(v112)
	base.Simd_p_v128_store(m, v8+int32(18973316), v112, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973300), v112, v4, v4__h)
	goto L18
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973280))), 0, 4))) = int32(0)
	goto L23
L25:
	;
	v198 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L33
L26:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973512))), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973508))), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v147+v150) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973496))), 0, 4)))
	if v155 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	m.T0[v155].(func(*base.Module, int32, int32))(m, int32(0), v8+int32(18973448))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L16
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v165 = base.AtomicFence(m)
	v170, v170__h = 0x0, 0x0
	v171 = int32(0)
	base.Simd_p_v128_store(m, v8+int32(18973581), v171, v170, v170__h)
	base.Simd_p_v128_store(m, v8+int32(18973565), v171, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973549), v171, v4, v4__h)
	v181 = base.AtomicFence(m)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973548))), 0, 1))) = uint8(v171)
	base.Simd_p_v128_store(m, v8+int32(18973532), v171, v4, v4__h)
	base.Simd_p_v128_store(m, v8+int32(18973516), v171, v4, v4__h)
	goto L25
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(18973496))), 0, 4))) = int32(0)
	goto L30
L32:
	;
	v201 = v8 + int32(656)
	if v201 != int32(7216) {
		v8 = v201
		goto L1
	} else {
		goto L36
	}
L33:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	goto L9
}
func F_wolfSSL_CTX_get_verify_depth(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
		return v6
	}
}
func F_wolfSSL_CTX_load_verify_locations_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v97 int32
	_ = v97
	var v118 int32
	_ = v118
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v224 int32
	_ = v224
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(432)
	m.G0 = v11
	if l0 == v5 {
		v347 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(432)
	return v347
L2:
	;
	if l1|l2 == int32(0) {
		v347 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
	v20 = int32(2)
	if l3&v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = int32(5)
	goto L6
L5:
	;
	v26 = base.B2i32(v19&v20 == int32(0))
	goto L6
L6:
	;
	if l1 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if l2 == int32(0) {
		v347 = v42
		goto L1
	} else {
		goto L13
	}
L8:
	;
	v42 = int32(1)
	v43 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v33 = int32(0)
	v36 = F_ProcessFile(m, l0, l1, int32(1), int32(6), v33, v33, v33, v26)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v42 = v36
	v43 = base.B2i32(v36 == int32(1))
	goto L7
L13:
	;
	if v42 != int32(1) {
		v347 = v42
		goto L1
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4))) = v43
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 424, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 420, 4))) = v49
	v55 = F_wc_ReadDirFirst(m, v11, l2, v11+int32(424))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L16
	}
L15:
	;
	if v11 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L16:
	;
	if v55 != 0 {
		v320 = v55
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 424, 4)))
	if v57 == int32(0) {
		v320 = v55
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v65 = v57
	goto L19
L19:
	;
	v76 = int32(0)
	v79 = F_ProcessFile(m, l0, v65, int32(1), int32(6), v76, v76, v76, v26)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	v320 = v313
	goto L15
L21:
	;
	v313 = F_wc_ReadDirNext(m, v11, l2, v11+int32(424))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L11
	} else {
		goto L115
	}
L22:
	;
	if v79 != int32(1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if base.B2i32(l3&int32(4) != int32(0))&base.B2i32(v79 == int32(-162))|l3&int32(1) != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v298 = v11 + int32(428)
	goto L25
L25:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v299 + int32(1)
	goto L21
L26:
	;
	v97 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v97 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	F_WOLFSSL_ERROR_LINE(m, v79, int32(8639032), int32(2789), int32(8707255), int32(0))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L11
	} else {
		goto L114
	}
L29:
	;
	if v148 == int32(162) {
		goto L53
	} else {
		goto L54
	}
L30:
	;
	goto L36
L31:
	;
	v148 = int32(-106)
	goto L32
L32:
	;
	goto L29
L33:
	;
	v143 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v148 = v141
	goto L32
L34:
	;
	if v118 == int32(0) {
		v141 = int32(-192)
		goto L33
	} else {
		goto L43
	}
L36:
	;
	goto L37
L37:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L34
L43:
	;
	goto L45
L45:
	;
	goto L46
L46:
	;
	goto L48
L48:
	;
	goto L49
L49:
	;
	goto L51
L51:
	;
	goto L52
L52:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 172, 4)))
	v141 = v135
	goto L33
L53:
	;
	v151 = int32(150995451)
	goto L55
L54:
	;
	v151 = v148
	goto L55
L55:
	;
	v152 = int32(0)
	if v152 <= v148 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v155 = v151
	goto L58
L57:
	;
	v155 = v152
	goto L58
L58:
	;
	v157 = v155 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v157-int32(507)))&base.B2i32(v157 != int32(162)) != 0 {
		goto L21
	} else {
		goto L59
	}
L59:
	;
	v166 = int32(0) - v155
	if base.Ui32(v155-int32(1000)) < base.Ui32(int32(9)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v171 = v166
	goto L62
L61:
	;
	v171 = v155
	goto L62
L62:
	;
	if base.Ui32(v155-int32(97)) < base.Ui32(int32(203)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v176 = v166
	goto L65
L64:
	;
	v176 = v171
	goto L65
L65:
	;
	if base.Ui32(v155-int32(301)) < base.Ui32(int32(217)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v181 = v166
	goto L68
L67:
	;
	v181 = v176
	goto L68
L68:
	;
	if v181 != int32(507) {
		goto L21
	} else {
		goto L69
	}
L69:
	;
	goto L70
L70:
	;
	F_wc_RemoveErrorNode(m, int32(-1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L11
	} else {
		goto L72
	}
L71:
	;
	goto L21
L72:
	;
	v203 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v203 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v254 == int32(162) {
		goto L97
	} else {
		goto L98
	}
L74:
	;
	goto L80
L75:
	;
	v254 = int32(-106)
	goto L76
L76:
	;
	goto L73
L77:
	;
	v249 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v254 = v247
	goto L76
L78:
	;
	if v224 == int32(0) {
		v247 = int32(-192)
		goto L77
	} else {
		goto L87
	}
L80:
	;
	goto L81
L81:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	goto L78
L87:
	;
	goto L89
L89:
	;
	goto L90
L90:
	;
	goto L92
L92:
	;
	goto L93
L93:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 172, 4)))
	v247 = v241
	goto L77
L97:
	;
	v257 = int32(150995451)
	goto L99
L98:
	;
	v257 = v254
	goto L99
L99:
	;
	v258 = int32(0)
	if v258 <= v254 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v261 = v257
	goto L102
L101:
	;
	v261 = v258
	goto L102
L102:
	;
	v263 = v261 & int32(16777215)
	if base.B2i32(base.Ui32(int32(4)) <= base.Ui32(v263-int32(507)))&base.B2i32(v263 != int32(162)) != 0 {
		goto L21
	} else {
		goto L103
	}
L103:
	;
	v272 = int32(0) - v261
	if base.Ui32(v261-int32(1000)) < base.Ui32(int32(9)) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v277 = v272
	goto L106
L105:
	;
	v277 = v261
	goto L106
L106:
	;
	if base.Ui32(v261-int32(97)) < base.Ui32(int32(203)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v282 = v272
	goto L109
L108:
	;
	v282 = v277
	goto L109
L109:
	;
	if base.Ui32(v261-int32(301)) < base.Ui32(int32(217)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v287 = v272
	goto L112
L111:
	;
	v287 = v282
	goto L112
L112:
	;
	if v287 == int32(507) {
		goto L70
	} else {
		goto L113
	}
L113:
	;
	goto L71
L114:
	;
	v298 = v11 + int32(420)
	goto L25
L115:
	;
	if v313 != 0 {
		v320 = v313
		goto L15
	} else {
		goto L116
	}
L116:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 424, 4)))
	if v315 != 0 {
		v65 = v315
		goto L19
	} else {
		goto L117
	}
L117:
	;
	goto L20
L118:
	;
	if v320 != int32(-1) {
		v347 = v320
		goto L1
	} else {
		goto L122
	}
L119:
	;
	goto L118
L120:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v327 == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	F_closedir(m, v327)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
	goto L119
L122:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4)))
	v337 = int32(0)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 420, 4)))
	v347 = base.B2i32(v336 != v337) & base.B2i32(v339 <= v337)
	goto L1
}
func F_wolfSSL_CTX_set1_groups_list(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = int32(0)
	if l0 == v3 {
		v14 = v3
		return v14
	} else {
		if l1 == int32(0) {
			v14 = v3
			return v14
		} else {
			v8 = int32(0)
			v10 = F_set_curves_list(m, v8, l0, l1, v8)
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v10
				return v14
			}
		}
	}
}
func F_wolfSSL_CTX_set_cert_cb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_CTX_set_max_proto_version(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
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
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	v2 = l1
	v3 = int32(0)
	if l0 == v3 {
		return int32(0)
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
		if v10&int32(64) == int32(0) {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
			v19 = (v15 - int32(1)) & int32(255)
			if base.Ui32(v19) < base.Ui32(int32(4)) {
				v25 = v19 + int32(769)
			} else {
				v25 = int32(0)
			}
			v26 = v25
		} else {
			v26 = v3
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v27 & int32(-738205697)
		v31 = int32(0)
		if l0 == v31 {
		} else {
			if v26 != 0 {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
				v40 = v38 & int32(-65)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v40)
				switch v26 - int32(768) {
				case 0:
					v138 = v26
					v140 = v31
					v141 = v40
				case 1:
					v138 = v26
					v140 = int32(1)
					v141 = v40
				case 2:
					v138 = v26
					v140 = int32(2)
					v141 = v40
				case 3:
					v138 = v26
					v140 = int32(3)
					v141 = v40
				case 4:
					v138 = v26
					v140 = int32(4)
					v141 = v40
				default:
					switch v26 - int32(65277) {
					case 0:
						v138 = v26
						v140 = int32(6)
						v141 = v40
					default:
						v138 = v26
						v140 = int32(7)
						v141 = v40
					case 2:
						v138 = v26
						v140 = int32(5)
						v141 = v40
					}
				}
			} else {
				v47 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v47)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				v51 = int32(738205696)
				if v50&v51 == v51 {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v61 | int32(4096)
					v65 = int32(738205696)
					if v61&v65 == v65 {
						v74 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v74)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v79 = v77 | int32(12288)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v79
						v81 = int32(738205696)
						if v79&v81 == v81 {
							v90 = int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v95 = v93 | int32(67121152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
							v97 = int32(738205696)
							if v95&v97 == v97 {
								v106 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v111 = v109 | int32(201338880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
								v113 = int32(738205696)
								if v111&v113 == v113 {
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v138 = int32(0)
									v140 = int32(7)
									v141 = v122
								} else {
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
									if v118 != int32(3) {
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v138 = int32(0)
										v140 = int32(7)
										v141 = v122
									} else {
										v131 = int32(772)
										v133 = v106
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v136 = v134 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
										v138 = v131
										v140 = v133
										v141 = v136
									}
								}
							} else {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
								if v102 != int32(3) {
									v106 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v111 = v109 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
									v113 = int32(738205696)
									if v111&v113 == v113 {
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v138 = int32(0)
										v140 = int32(7)
										v141 = v122
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
										if v118 != int32(3) {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v131 = int32(772)
											v133 = v106
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v131 = int32(771)
									v133 = v90
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v136 = v134 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
									v138 = v131
									v140 = v133
									v141 = v136
								}
							}
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
							if v86 != int32(3) {
								v90 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v95 = v93 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
								v97 = int32(738205696)
								if v95&v97 == v97 {
									v106 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v111 = v109 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
									v113 = int32(738205696)
									if v111&v113 == v113 {
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v138 = int32(0)
										v140 = int32(7)
										v141 = v122
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
										if v118 != int32(3) {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v131 = int32(772)
											v133 = v106
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									if v102 != int32(3) {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v131 = int32(771)
										v133 = v90
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v136 = v134 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
										v138 = v131
										v140 = v133
										v141 = v136
									}
								}
							} else {
								v131 = int32(770)
								v133 = v74
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v136 = v134 | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
								v138 = v131
								v140 = v133
								v141 = v136
							}
						}
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
						if v70 != int32(3) {
							v74 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v74)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v79 = v77 | int32(12288)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v79
							v81 = int32(738205696)
							if v79&v81 == v81 {
								v90 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v95 = v93 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
								v97 = int32(738205696)
								if v95&v97 == v97 {
									v106 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v111 = v109 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
									v113 = int32(738205696)
									if v111&v113 == v113 {
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v138 = int32(0)
										v140 = int32(7)
										v141 = v122
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
										if v118 != int32(3) {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v131 = int32(772)
											v133 = v106
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									if v102 != int32(3) {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v131 = int32(771)
										v133 = v90
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v136 = v134 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
										v138 = v131
										v140 = v133
										v141 = v136
									}
								}
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
								if v86 != int32(3) {
									v90 = int32(3)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v95 = v93 | int32(67121152)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
									v97 = int32(738205696)
									if v95&v97 == v97 {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
										if v102 != int32(3) {
											v106 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											v111 = v109 | int32(201338880)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
											v113 = int32(738205696)
											if v111&v113 == v113 {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												if v118 != int32(3) {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v138 = int32(0)
													v140 = int32(7)
													v141 = v122
												} else {
													v131 = int32(772)
													v133 = v106
													v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v136 = v134 | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
													v138 = v131
													v140 = v133
													v141 = v136
												}
											}
										} else {
											v131 = int32(771)
											v133 = v90
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v131 = int32(770)
									v133 = v74
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v136 = v134 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
									v138 = v131
									v140 = v133
									v141 = v136
								}
							}
						} else {
							v131 = int32(769)
							v133 = v47
							v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
							v136 = v134 | int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
							v138 = v131
							v140 = v133
							v141 = v136
						}
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
					if v56 != int32(3) {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v61 | int32(4096)
						v65 = int32(738205696)
						if v61&v65 == v65 {
							v74 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v74)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v79 = v77 | int32(12288)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v79
							v81 = int32(738205696)
							if v79&v81 == v81 {
								v90 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v95 = v93 | int32(67121152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
								v97 = int32(738205696)
								if v95&v97 == v97 {
									v106 = int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v111 = v109 | int32(201338880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
									v113 = int32(738205696)
									if v111&v113 == v113 {
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v138 = int32(0)
										v140 = int32(7)
										v141 = v122
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
										if v118 != int32(3) {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v131 = int32(772)
											v133 = v106
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									if v102 != int32(3) {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v131 = int32(771)
										v133 = v90
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v136 = v134 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
										v138 = v131
										v140 = v133
										v141 = v136
									}
								}
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
								if v86 != int32(3) {
									v90 = int32(3)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v95 = v93 | int32(67121152)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
									v97 = int32(738205696)
									if v95&v97 == v97 {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
										if v102 != int32(3) {
											v106 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											v111 = v109 | int32(201338880)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
											v113 = int32(738205696)
											if v111&v113 == v113 {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												if v118 != int32(3) {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v138 = int32(0)
													v140 = int32(7)
													v141 = v122
												} else {
													v131 = int32(772)
													v133 = v106
													v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v136 = v134 | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
													v138 = v131
													v140 = v133
													v141 = v136
												}
											}
										} else {
											v131 = int32(771)
											v133 = v90
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v131 = int32(770)
									v133 = v74
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v136 = v134 | int32(64)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
									v138 = v131
									v140 = v133
									v141 = v136
								}
							}
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
							if v70 != int32(3) {
								v74 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v74)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v79 = v77 | int32(12288)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v79
								v81 = int32(738205696)
								if v79&v81 == v81 {
									v90 = int32(3)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v95 = v93 | int32(67121152)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
									v97 = int32(738205696)
									if v95&v97 == v97 {
										v106 = int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v111 = v109 | int32(201338880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
										v113 = int32(738205696)
										if v111&v113 == v113 {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v138 = int32(0)
											v140 = int32(7)
											v141 = v122
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
											if v118 != int32(3) {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v131 = int32(772)
												v133 = v106
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
										if v102 != int32(3) {
											v106 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											v111 = v109 | int32(201338880)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
											v113 = int32(738205696)
											if v111&v113 == v113 {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												if v118 != int32(3) {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v138 = int32(0)
													v140 = int32(7)
													v141 = v122
												} else {
													v131 = int32(772)
													v133 = v106
													v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v136 = v134 | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
													v138 = v131
													v140 = v133
													v141 = v136
												}
											}
										} else {
											v131 = int32(771)
											v133 = v90
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v136 = v134 | int32(64)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
											v138 = v131
											v140 = v133
											v141 = v136
										}
									}
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
									if v86 != int32(3) {
										v90 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v90)
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										v95 = v93 | int32(67121152)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v95
										v97 = int32(738205696)
										if v95&v97 == v97 {
											v106 = int32(4)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											v111 = v109 | int32(201338880)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
											v113 = int32(738205696)
											if v111&v113 == v113 {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v138 = int32(0)
												v140 = int32(7)
												v141 = v122
											} else {
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
												if v118 != int32(3) {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v138 = int32(0)
													v140 = int32(7)
													v141 = v122
												} else {
													v131 = int32(772)
													v133 = v106
													v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v136 = v134 | int32(64)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
													v138 = v131
													v140 = v133
													v141 = v136
												}
											}
										} else {
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
											if v102 != int32(3) {
												v106 = int32(4)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v106)
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
												v111 = v109 | int32(201338880)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v111
												v113 = int32(738205696)
												if v111&v113 == v113 {
													v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v138 = int32(0)
													v140 = int32(7)
													v141 = v122
												} else {
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
													if v118 != int32(3) {
														v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
														v138 = int32(0)
														v140 = int32(7)
														v141 = v122
													} else {
														v131 = int32(772)
														v133 = v106
														v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
														v136 = v134 | int32(64)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
														v138 = v131
														v140 = v133
														v141 = v136
													}
												}
											} else {
												v131 = int32(771)
												v133 = v90
												v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
												v136 = v134 | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
												v138 = v131
												v140 = v133
												v141 = v136
											}
										}
									} else {
										v131 = int32(770)
										v133 = v74
										v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v136 = v134 | int32(64)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
										v138 = v131
										v140 = v133
										v141 = v136
									}
								}
							} else {
								v131 = int32(769)
								v133 = v47
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v136 = v134 | int32(64)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
								v138 = v131
								v140 = v133
								v141 = v136
							}
						}
					} else {
						v131 = int32(768)
						v133 = int32(0)
						v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
						v136 = v134 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v136)
						v138 = v131
						v140 = v133
						v141 = v136
					}
				}
			}
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			if base.I32_extend8_s(v141) < int32(0) {
				v169 = v142
			} else {
				if v142&int32(536870912) == int32(0) {
					v164 = int32(4)
					if base.Ui32(v140) <= base.Ui32(v164) {
						v169 = v142
					} else {
						v167 = v142 & int32(-738205697)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v167
						v169 = v167
					}
				} else {
					if v142&int32(134217728) == int32(0) {
						v164 = int32(3)
						if base.Ui32(v140) <= base.Ui32(v164) {
							v169 = v142
						} else {
							v167 = v142 & int32(-738205697)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v167
							v169 = v167
						}
					} else {
						if v142&int32(67108864) == int32(0) {
							v164 = int32(2)
							if base.Ui32(v140) <= base.Ui32(v164) {
								v169 = v142
							} else {
								v167 = v142 & int32(-738205697)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v167
								v169 = v167
							}
						} else {
							if v142&int32(8192) != 0 {
								v169 = v142
							} else {
								v164 = int32(1)
								if base.Ui32(v140) <= base.Ui32(v164) {
									v169 = v142
								} else {
									v167 = v142 & int32(-738205697)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v167
									v169 = v167
								}
							}
						}
					}
				}
			}
			switch v138 - int32(768) {
			case 0, 1:
				v178 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v178)
				if v138 != int32(768) {
					v190 = v169
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v190 | int32(4096)
				} else {
				}
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
			case 2:
				v172 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v172)
				v187 = v169
				v190 = v187 | int32(8192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v190 | int32(4096)
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
			case 3:
				v182 = int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v182)
				v184 = v169
				v187 = v184 | int32(67108864)
				v190 = v187 | int32(8192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v190 | int32(4096)
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
			case 4:
				v174 = int32(4)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v174)
				v184 = v169 | int32(134217728)
				v187 = v184 | int32(67108864)
				v190 = v187 | int32(8192)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v190 | int32(4096)
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
			default:
			}
		}
		if v2 == int32(0) {
			v214 = int32(0)
			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v215 == v214 {
				v308 = v214
				return v308
			} else {
				v218 = int32(3)
				v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
				if v219 != v218 {
					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v268 = v266 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v268
					v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
					v273 = int32(738205696)
					if base.B2i32(v270 == int32(3))&base.B2i32(v268&v273 != v273) != 0 {
						v311 = v218
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
						v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
						v316 = v314 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
						return int32(1)
					} else {
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v280 = v278 | int32(671088640)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v280
						v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
						if v282 != int32(3) {
							v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v292 = v290 | int32(738197504)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v292
							v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
							if v294 != int32(3) {
								v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
								v308 = v214
								return v308
							} else {
								v297 = int32(738205696)
								if v292&v297 == v297 {
									v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
									v308 = v214
									return v308
								} else {
									v311 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
									v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v316 = v314 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
									return int32(1)
								}
							}
						} else {
							v285 = int32(738205696)
							if v280&v285 == v285 {
								v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v292 = v290 | int32(738197504)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v292
								v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
								if v294 != int32(3) {
									v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
									v308 = v214
									return v308
								} else {
									v297 = int32(738205696)
									if v292&v297 == v297 {
										v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
										v308 = v214
										return v308
									} else {
										v311 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
										v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v316 = v314 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
										return int32(1)
									}
								}
							} else {
								v311 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
								v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
								v316 = v314 | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
								return int32(1)
							}
						}
					}
				} else {
					v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v223 = int32(738205696)
					if v222&v223 == v223 {
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						v268 = v266 | int32(536870912)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v268
						v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
						v273 = int32(738205696)
						if base.B2i32(v270 == int32(3))&base.B2i32(v268&v273 != v273) != 0 {
							v311 = v218
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
							v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
							v316 = v314 | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
							return int32(1)
						} else {
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
							v280 = v278 | int32(671088640)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v280
							v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
							if v282 != int32(3) {
								v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								v292 = v290 | int32(738197504)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v292
								v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
								if v294 != int32(3) {
									v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
									v308 = v214
									return v308
								} else {
									v297 = int32(738205696)
									if v292&v297 == v297 {
										v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
										v308 = v214
										return v308
									} else {
										v311 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
										v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
										v316 = v314 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
										return int32(1)
									}
								}
							} else {
								v285 = int32(738205696)
								if v280&v285 == v285 {
									v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									v292 = v290 | int32(738197504)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v292
									v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
									if v294 != int32(3) {
										v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
										v308 = v214
										return v308
									} else {
										v297 = int32(738205696)
										if v292&v297 == v297 {
											v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v302 | int32(738205696)
											v308 = v214
											return v308
										} else {
											v311 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
											v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
											v316 = v314 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
											return int32(1)
										}
									}
								} else {
									v311 = int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
									v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
									v316 = v314 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
									return int32(1)
								}
							}
						}
					} else {
						v311 = int32(4)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 1, 1))) = uint8(v311)
						v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
						v316 = v314 | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v316)
						return int32(1)
					}
				}
			}
		} else {
			v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
			v230 = v228 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v230)
			v232 = int32(0)
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v233 == v232 {
				v308 = v232
				return v308
			} else {
				switch v2 - int32(768) {
				case 0:
					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v245 = v242 | int32(8192)
					v248 = v245 | int32(67108864)
					v251 = v248 | int32(134217728)
					v253 = v251 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v253
					v255 = v253
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
					if v256 != int32(3) {
						v308 = v232
						return v308
					} else {
						v259 = int32(738205696)
						if v255&v259 == v259 {
							v308 = v232
							return v308
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1, 1))) = uint8(v2)
							return int32(1)
						}
					}
				case 1:
					v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v245 = v241
					v248 = v245 | int32(67108864)
					v251 = v248 | int32(134217728)
					v253 = v251 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v253
					v255 = v253
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
					if v256 != int32(3) {
						v308 = v232
						return v308
					} else {
						v259 = int32(738205696)
						if v255&v259 == v259 {
							v308 = v232
							return v308
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1, 1))) = uint8(v2)
							return int32(1)
						}
					}
				case 2:
					v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v248 = v240
					v251 = v248 | int32(134217728)
					v253 = v251 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v253
					v255 = v253
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
					if v256 != int32(3) {
						v308 = v232
						return v308
					} else {
						v259 = int32(738205696)
						if v255&v259 == v259 {
							v308 = v232
							return v308
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1, 1))) = uint8(v2)
							return int32(1)
						}
					}
				case 3:
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v251 = v239
					v253 = v251 | int32(536870912)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v253
					v255 = v253
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
					if v256 != int32(3) {
						v308 = v232
						return v308
					} else {
						v259 = int32(738205696)
						if v255&v259 == v259 {
							v308 = v232
							return v308
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1, 1))) = uint8(v2)
							return int32(1)
						}
					}
				case 4:
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
					v255 = v238
					v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
					if v256 != int32(3) {
						v308 = v232
						return v308
					} else {
						v259 = int32(738205696)
						if v255&v259 == v259 {
							v308 = v232
							return v308
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 1, 1))) = uint8(v2)
							return int32(1)
						}
					}
				default:
					v308 = v232
					return v308
				}
			}
		}
	}
}
func F_wolfSSL_CTX_set_tmp_dh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v479 int32
	_ = v479
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v540 int32
	_ = v540
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v670 int32
	_ = v670
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v750 int32
	_ = v750
	var v756 int32
	_ = v756
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v804 int32
	_ = v804
	var v815 int32
	_ = v815
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	v8 = int32(-173)
	if l0 == int32(0) {
		v867 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v867
L2:
	;
	if l1 == int32(0) {
		v867 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(-1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 == int32(0) {
		v84 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v85 == int32(0) {
		v867 = v13
		goto L1
	} else {
		goto L27
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v19 == int32(0) {
		v84 = int32(-1)
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v22 = int32(0)
	if v19 == v22 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v84 = v82
	goto L4
L8:
	;
	v82 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	if v28 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v82 = (v72 + int32(7)) >> (uint(int32(3)) % 32)
	goto L7
L12:
	;
	v72 = v22
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = v28<<(uint(int32(2))%32) + v19 + int32(4)
	v42 = v28 << (uint(int32(5)) % 32)
	v43 = v28 + int32(1)
	goto L16
L15:
	;
	if base.Ui32(v44) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v72 = int32(0)
	goto L11
L18:
	;
	v50 = v43 - int32(1)
	if int32(2) <= v50 {
		v40 = v40 - int32(4)
		v42 = v42 - int32(32)
		v43 = v50
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v72 = v42 - base.I32_clz(v44)
	goto L11
L21:
	;
	goto L22
L22:
	;
	if v44 < int32(0) {
		v72 = v42
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v61 = v44
	v62 = v42
	goto L24
L24:
	;
	v64 = int32(1)
	v65 = v62 - v64
	v67 = v61 << (uint(v64) % 32)
	if int32(0) <= v67 {
		v61 = v67
		v62 = v65
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v72 = v65
	goto L11
L26:
	;
	goto L25
L27:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 == int32(0) {
		v867 = v13
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v91 = int32(0)
	if v88 == v91 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v84 <= int32(0) {
		v867 = v13
		goto L1
	} else {
		goto L49
	}
L30:
	;
	v151 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	if v97 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v151 = (v141 + int32(7)) >> (uint(int32(3)) % 32)
	goto L29
L34:
	;
	v141 = v91
	goto L33
L35:
	;
	goto L36
L36:
	;
	v109 = v97<<(uint(int32(2))%32) + v88 + int32(4)
	v111 = v97 << (uint(int32(5)) % 32)
	v112 = v97 + int32(1)
	goto L38
L37:
	;
	if base.Ui32(v113) <= base.Ui32(int32(65535)) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v113 != 0 {
		goto L37
	} else {
		goto L40
	}
L39:
	;
	v141 = int32(0)
	goto L33
L40:
	;
	v119 = v112 - int32(1)
	if int32(2) <= v119 {
		v109 = v109 - int32(4)
		v111 = v111 - int32(32)
		v112 = v119
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v141 = v111 - base.I32_clz(v113)
	goto L33
L43:
	;
	goto L44
L44:
	;
	if v113 < int32(0) {
		v141 = v111
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v130 = v113
	v131 = v111
	goto L46
L46:
	;
	v133 = int32(1)
	v134 = v131 - v133
	v136 = v130 << (uint(v133) % 32)
	if int32(0) <= v136 {
		v130 = v136
		v131 = v134
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v141 = v134
	goto L33
L48:
	;
	goto L47
L49:
	;
	if v151 <= int32(0) {
		v867 = v13
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v156 = F_wolfSSL_Malloc(m, v84)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return int32(0)
L52:
	;
	v160 = F_wolfSSL_Malloc(m, v151)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if v156 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if v160 != 0 {
		goto L212
	} else {
		goto L213
	}
L55:
	;
	F_wolfSSL_Free(m, v156)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L51
	} else {
		goto L211
	}
L56:
	;
	v850 = int32(-125)
	if v156 == int32(0) {
		v859 = v850
		goto L54
	} else {
		goto L210
	}
L57:
	;
	if v160 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v166 = int32(-1)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v168 == int32(0) {
		v504 = v166
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v505 == int32(0) {
		v840 = v166
		goto L133
	} else {
		goto L134
	}
L60:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v172 == int32(0) {
		v504 = int32(-1)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v176 = int32(0)
	if v172 == v176 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	v238 = int32(0)
	v250 = int32(-98)
	if v237 == v238 {
		v479 = v250
		goto L83
	} else {
		goto L84
	}
L63:
	;
	v236 = int32(0)
	goto L62
L64:
	;
	goto L65
L65:
	;
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))))
	if v182 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v236 = (v226 + int32(7)) >> (uint(int32(3)) % 32)
	goto L62
L67:
	;
	v226 = v176
	goto L66
L68:
	;
	goto L69
L69:
	;
	v194 = v182<<(uint(int32(2))%32) + v172 + int32(4)
	v196 = v182 << (uint(int32(5)) % 32)
	v197 = v182 + int32(1)
	goto L71
L70:
	;
	if base.Ui32(v198) <= base.Ui32(int32(65535)) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v198 != 0 {
		goto L70
	} else {
		goto L73
	}
L72:
	;
	v226 = int32(0)
	goto L66
L73:
	;
	v204 = v197 - int32(1)
	if int32(2) <= v204 {
		v194 = v194 - int32(4)
		v196 = v196 - int32(32)
		v197 = v204
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v226 = v196 - base.I32_clz(v198)
	goto L66
L76:
	;
	goto L77
L77:
	;
	if v198 < int32(0) {
		v226 = v196
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v215 = v198
	v216 = v196
	goto L79
L79:
	;
	v218 = int32(1)
	v219 = v216 - v218
	v221 = v215 << (uint(v218) % 32)
	if int32(0) <= v221 {
		v215 = v221
		v216 = v219
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v226 = v219
	goto L66
L81:
	;
	goto L80
L82:
	;
	if v501 != 0 {
		goto L130
	} else {
		goto L131
	}
L83:
	;
	v501 = v479
	goto L82
L84:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if v253 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v156 == int32(0) {
		v479 = v250
		goto L83
	} else {
		goto L101
	}
L86:
	;
	v317 = v238
	goto L85
L87:
	;
	goto L88
L88:
	;
	v267 = v253 << (uint(int32(5)) % 32)
	v268 = v253 + int32(1)
	v269 = v253<<(uint(int32(2))%32) + v237 + int32(4)
	goto L90
L89:
	;
	if base.Ui32(v279) <= base.Ui32(int32(65535)) {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	if v279 != 0 {
		goto L89
	} else {
		goto L92
	}
L91:
	;
	v317 = int32(0)
	goto L85
L92:
	;
	v285 = v268 - int32(1)
	if int32(2) <= v285 {
		v267 = v267 - int32(32)
		v268 = v285
		v269 = v269 - int32(4)
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v317 = v267 - base.I32_clz(v279)
	goto L85
L95:
	;
	goto L96
L96:
	;
	if v279 < int32(0) {
		v317 = v267
		goto L85
	} else {
		goto L97
	}
L97:
	;
	v297 = v267
	v300 = v279
	goto L98
L98:
	;
	v309 = int32(1)
	v310 = v297 - v309
	v312 = v300 << (uint(v309) % 32)
	if int32(0) <= v312 {
		v297 = v310
		v300 = v312
		goto L98
	} else {
		goto L100
	}
L99:
	;
	v317 = v310
	goto L85
L100:
	;
	goto L99
L101:
	;
	v334 = (v317 + int32(7)) >> (uint(int32(3)) % 32)
	if v334 < int32(0) {
		v479 = v250
		goto L83
	} else {
		goto L102
	}
L102:
	;
	if v334 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v468 = int32(0)
	if v457 == v468 {
		v479 = v468
		goto L83
	} else {
		goto L129
	}
L104:
	;
	if v334 != 0 {
		v457 = v334
		goto L103
	} else {
		goto L128
	}
L105:
	;
	if v253 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v334-int32(1))), 0, 1))) = uint8(v345)
	v348 = int32(base.Ui32(v345) >> (uint(int32(8)) % 32))
	v349 = int32(2)
	v352 = int32(base.Ui32(v334+v349) >> (uint(v349) % 32))
	if v352 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v444 = int32(-98)
	if v434 != 0 {
		goto L122
	} else {
		goto L123
	}
L108:
	;
	v361 = int32(0)
	v365 = v361
	v367 = v348
	v368 = v345
	v369 = v361
	v371 = int32(-1)
	v372 = v156 - int32(5)
	goto L111
L109:
	;
	v420 = v348
	goto L110
L110:
	;
	v434 = v420
	v436 = v352
	goto L107
L111:
	;
	v377 = v334 + v372
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(3))), 0, 1))) = uint8(v367)
	v382 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
	if v365 == v334-int32(2) {
		v434 = v382
		v436 = v369
		goto L107
	} else {
		goto L113
	}
L112:
	;
	v420 = v414
	goto L110
L113:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(2))), 0, 1))) = uint8(v382)
	v388 = int32(base.Ui32(v368) >> (uint(int32(24)) % 32))
	if base.Ui32(v334+v371) < base.Ui32(int32(3)) {
		v434 = v388
		v436 = v369
		goto L107
	} else {
		goto L114
	}
L114:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(1))), 0, 1))) = uint8(v388)
	if v365 == v334-int32(4) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v434 = int32(0)
	v436 = v369
	goto L107
L116:
	;
	goto L117
L117:
	;
	v398 = v369 + int32(1)
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if base.Ui32(v399) <= base.Ui32(v398) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v457 = v334 - v365 - int32(4)
	goto L103
L119:
	;
	goto L120
L120:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+(v237+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))) = uint8(v405)
	v407 = int32(4)
	v414 = int32(base.Ui32(v405) >> (uint(int32(8)) % 32))
	if v398 != v352 {
		v365 = v365 + v407
		v367 = v414
		v368 = v405
		v369 = v398
		v371 = v371 - v407
		v372 = v372 - v407
		goto L111
	} else {
		goto L121
	}
L121:
	;
	goto L112
L122:
	;
	v447 = v444
	goto L124
L123:
	;
	v447 = int32(0)
	goto L124
L124:
	;
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if base.Ui32(v436) < base.Ui32(v448-int32(1)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v452 = v444
	goto L127
L126:
	;
	v452 = v447
	goto L127
L127:
	;
	v501 = v452
	goto L82
L128:
	;
	v501 = int32(0)
	goto L82
L129:
	;
	base.MemoryFill(m, v156, int32(0), v457)
	v479 = v468
	goto L83
L130:
	;
	v502 = int32(-1)
	goto L132
L131:
	;
	v502 = v236
	goto L132
L132:
	;
	v504 = v502
	goto L59
L133:
	;
	if v504&v840 < int32(0) {
		v853 = int32(-1)
		goto L55
	} else {
		goto L207
	}
L134:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	if v508 == int32(0) {
		v840 = v166
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v512 = int32(0)
	if v508 == v512 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	v574 = int32(0)
	v586 = int32(-98)
	if v573 == v574 {
		v815 = v586
		goto L157
	} else {
		goto L158
	}
L137:
	;
	v572 = int32(0)
	goto L136
L138:
	;
	goto L139
L139:
	;
	v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 2))))
	if v518 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v572 = (v562 + int32(7)) >> (uint(int32(3)) % 32)
	goto L136
L141:
	;
	v562 = v512
	goto L140
L142:
	;
	goto L143
L143:
	;
	v530 = v518<<(uint(int32(2))%32) + v508 + int32(4)
	v532 = v518 << (uint(int32(5)) % 32)
	v533 = v518 + int32(1)
	goto L145
L144:
	;
	if base.Ui32(v534) <= base.Ui32(int32(65535)) {
		goto L149
	} else {
		goto L150
	}
L145:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
	if v534 != 0 {
		goto L144
	} else {
		goto L147
	}
L146:
	;
	v562 = int32(0)
	goto L140
L147:
	;
	v540 = v533 - int32(1)
	if int32(2) <= v540 {
		v530 = v530 - int32(4)
		v532 = v532 - int32(32)
		v533 = v540
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v562 = v532 - base.I32_clz(v534)
	goto L140
L150:
	;
	goto L151
L151:
	;
	if v534 < int32(0) {
		v562 = v532
		goto L140
	} else {
		goto L152
	}
L152:
	;
	v551 = v534
	v552 = v532
	goto L153
L153:
	;
	v554 = int32(1)
	v555 = v552 - v554
	v557 = v551 << (uint(v554) % 32)
	if int32(0) <= v557 {
		v551 = v557
		v552 = v555
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v562 = v555
	goto L140
L155:
	;
	goto L154
L156:
	;
	if v837 != 0 {
		goto L204
	} else {
		goto L205
	}
L157:
	;
	v837 = v815
	goto L156
L158:
	;
	v589 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 2))))
	if v589 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if v160 == int32(0) {
		v815 = v586
		goto L157
	} else {
		goto L175
	}
L160:
	;
	v653 = v574
	goto L159
L161:
	;
	goto L162
L162:
	;
	v603 = v589 << (uint(int32(5)) % 32)
	v604 = v589 + int32(1)
	v605 = v589<<(uint(int32(2))%32) + v573 + int32(4)
	goto L164
L163:
	;
	if base.Ui32(v615) <= base.Ui32(int32(65535)) {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	if v615 != 0 {
		goto L163
	} else {
		goto L166
	}
L165:
	;
	v653 = int32(0)
	goto L159
L166:
	;
	v621 = v604 - int32(1)
	if int32(2) <= v621 {
		v603 = v603 - int32(32)
		v604 = v621
		v605 = v605 - int32(4)
		goto L164
	} else {
		goto L167
	}
L167:
	;
	goto L165
L168:
	;
	v653 = v603 - base.I32_clz(v615)
	goto L159
L169:
	;
	goto L170
L170:
	;
	if v615 < int32(0) {
		v653 = v603
		goto L159
	} else {
		goto L171
	}
L171:
	;
	v633 = v603
	v636 = v615
	goto L172
L172:
	;
	v645 = int32(1)
	v646 = v633 - v645
	v648 = v636 << (uint(v645) % 32)
	if int32(0) <= v648 {
		v633 = v646
		v636 = v648
		goto L172
	} else {
		goto L174
	}
L173:
	;
	v653 = v646
	goto L159
L174:
	;
	goto L173
L175:
	;
	v670 = (v653 + int32(7)) >> (uint(int32(3)) % 32)
	if v670 < int32(0) {
		v815 = v586
		goto L157
	} else {
		goto L176
	}
L176:
	;
	if v670 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v804 = int32(0)
	if v793 == v804 {
		v815 = v804
		goto L157
	} else {
		goto L203
	}
L178:
	;
	if v670 != 0 {
		v793 = v670
		goto L177
	} else {
		goto L202
	}
L179:
	;
	if v589 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v670-int32(1))), 0, 1))) = uint8(v681)
	v684 = int32(base.Ui32(v681) >> (uint(int32(8)) % 32))
	v685 = int32(2)
	v688 = int32(base.Ui32(v670+v685) >> (uint(v685) % 32))
	if v688 != 0 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v780 = int32(-98)
	if v770 != 0 {
		goto L196
	} else {
		goto L197
	}
L182:
	;
	v697 = int32(0)
	v701 = v697
	v703 = v684
	v704 = v681
	v705 = v697
	v707 = int32(-1)
	v708 = v160 - int32(5)
	goto L185
L183:
	;
	v756 = v684
	goto L184
L184:
	;
	v770 = v756
	v772 = v688
	goto L181
L185:
	;
	v713 = v670 + v708
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713+int32(3))), 0, 1))) = uint8(v703)
	v718 = int32(base.Ui32(v704) >> (uint(int32(16)) % 32))
	if v701 == v670-int32(2) {
		v770 = v718
		v772 = v705
		goto L181
	} else {
		goto L187
	}
L186:
	;
	v756 = v750
	goto L184
L187:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713+int32(2))), 0, 1))) = uint8(v718)
	v724 = int32(base.Ui32(v704) >> (uint(int32(24)) % 32))
	if base.Ui32(v670+v707) < base.Ui32(int32(3)) {
		v770 = v724
		v772 = v705
		goto L181
	} else {
		goto L188
	}
L188:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713+int32(1))), 0, 1))) = uint8(v724)
	if v701 == v670-int32(4) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v770 = int32(0)
	v772 = v705
	goto L181
L190:
	;
	goto L191
L191:
	;
	v734 = v705 + int32(1)
	v735 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 2))))
	if base.Ui32(v735) <= base.Ui32(v734) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v793 = v670 - v701 - int32(4)
	goto L177
L193:
	;
	goto L194
L194:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701+(v573+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 1))) = uint8(v741)
	v743 = int32(4)
	v750 = int32(base.Ui32(v741) >> (uint(int32(8)) % 32))
	if v734 != v688 {
		v701 = v701 + v743
		v703 = v750
		v704 = v741
		v705 = v734
		v707 = v707 - v743
		v708 = v708 - v743
		goto L185
	} else {
		goto L195
	}
L195:
	;
	goto L186
L196:
	;
	v783 = v780
	goto L198
L197:
	;
	v783 = int32(0)
	goto L198
L198:
	;
	v784 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 2))))
	if base.Ui32(v772) < base.Ui32(v784-int32(1)) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v788 = v780
	goto L201
L200:
	;
	v788 = v783
	goto L201
L201:
	;
	v837 = v788
	goto L156
L202:
	;
	v837 = int32(0)
	goto L156
L203:
	;
	base.MemoryFill(m, v160, int32(0), v793)
	v815 = v804
	goto L157
L204:
	;
	v838 = int32(-1)
	goto L206
L205:
	;
	v838 = v572
	goto L206
L206:
	;
	v840 = v838
	goto L133
L207:
	;
	v846 = F_wolfssl_ctx_set_tmp_dh(m, l0, v156, v504, v160, v840)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L51
	} else {
		goto L208
	}
L208:
	;
	if v846 != int32(1) {
		v853 = v846
		goto L55
	} else {
		goto L209
	}
L209:
	;
	v867 = int32(1)
	goto L1
L210:
	;
	v853 = v850
	goto L55
L211:
	;
	v859 = v853
	goto L54
L212:
	;
	F_wolfSSL_Free(m, v160)
	mBase = m.M
	v864 = m.ExcPending
	if v864 != 0 {
		goto L51
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v867 = v859
	goto L1
L215:
	;
	goto L214
}
func F_wolfSSL_CTX_up_ref(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = l0 + int32(4)
	v13 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	if v13 != 0 {
		v20 = int32(-106)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v14 + int32(1)
		v18 = F___pthread_mutex_unlock(m, v8)
		mBase = m.M
		v20 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 4))) = v20
	m.G0 = v5 + int32(16)
	return int32(1)
}
func F_wolfSSL_CTX_use_PrivateKey_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v6 = m.G0
	v8 = v6 - int32(1040)
	m.G0 = v8
	if l0 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
		v19 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if v19 == int32(0) {
				v26 = int32(0)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v28 = int32(1)
				v33 = F_ProcessBuffer(m, v26, v23, v27, l2, v28, v26, v26, v26, v28, v8)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v33
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v36 == int32(0) {
						v76 = v35
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						if v23 == int32(0) {
							v76 = v35
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						} else {
							F_wolfSSL_Free(m, v23)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v76 = v35
								m.G0 = v8 + int32(1040)
								return base.B2i32(v76 == int32(1))
							}
						}
					}
				}
			} else {
				v35 = v19
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v36 == int32(0) {
					v76 = v35
					m.G0 = v8 + int32(1040)
					return base.B2i32(v76 == int32(1))
				} else {
					if v23 == int32(0) {
						v76 = v35
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						F_wolfSSL_Free(m, v23)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v76 = v35
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						}
					}
				}
			}
		}
	} else {
		v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(1024)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(16)
		v51 = F_wolfssl_read_file_static(m, l1, v8+int32(4), v8)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if v51 != 0 {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v66 = v53
				v67 = v51
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v68 == int32(0) {
					v76 = v67
					m.G0 = v8 + int32(1040)
					return base.B2i32(v76 == int32(1))
				} else {
					if v66 == int32(0) {
						v76 = v67
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						F_wolfSSL_Free(m, v66)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v76 = v67
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						}
					}
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v57 = int32(0)
				v64 = F_ProcessBuffer(m, l0, v54, v55, l2, int32(1), v57, v57, v57, base.B2i32(v43&int32(2) == v57), v8)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					v66 = v54
					v67 = v64
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v68 == int32(0) {
						v76 = v67
						m.G0 = v8 + int32(1040)
						return base.B2i32(v76 == int32(1))
					} else {
						if v66 == int32(0) {
							v76 = v67
							m.G0 = v8 + int32(1040)
							return base.B2i32(v76 == int32(1))
						} else {
							F_wolfSSL_Free(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								v76 = v67
								m.G0 = v8 + int32(1040)
								return base.B2i32(v76 == int32(1))
							}
						}
					}
				}
			}
		}
	}
}
