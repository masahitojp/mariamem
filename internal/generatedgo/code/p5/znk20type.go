package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	if l1 == l2 {
		v105 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v105
L2:
	;
	v9 = base.AtomicLoad32_8u(m, int32(27750904), int32(0))
	if v9&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v28 = int32(27750892)
	if l1 == v28 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v13 = F___cxa_guard_acquire(m, int32(27750904))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v13 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750892, 0, 4))) = int32(16918488)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27750896, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27750904))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	v40 = int32(0)
	v43 = base.AtomicLoad32_8u(m, int32(27750648), v40)
	if v43&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v38 = l2
	v39 = v28
	goto L9
L11:
	;
	goto L12
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v35 = base.B2i32(v33 == l0)
	if v33 == l0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v36 = l1
	goto L16
L15:
	;
	v36 = l2
	goto L16
L16:
	;
	if v33 == l0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v37 = l2
	goto L19
L18:
	;
	v37 = l1
	goto L19
L19:
	;
	v38 = v36
	v39 = v37
	goto L9
L20:
	;
	v87 = l3 << (uint(int32(2)) % 32)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(27750608))), 0, 4)))
	if v90 == v39 {
		v105 = v40
		goto L1
	} else {
		goto L27
	}
L21:
	;
	v47 = F___cxa_guard_acquire(m, int32(27750648))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v47 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750636, 0, 4))) = int32(18770124)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750632, 0, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750628, 0, 4))) = int32(18770076)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750624, 0, 4))) = int32(18770112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750620, 0, 4))) = int32(18770136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750616, 0, 4))) = int32(18770100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750612, 0, 4))) = int32(18770040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750608, 0, 4))) = int32(18770064)
	v76 = F__ZL5inet4v(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750640, 0, 4))) = v76
	v80 = F__ZL5inet6v(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750644, 0, 4))) = v80
	F___cxa_guard_release(m, int32(27750648))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	goto L20
L27:
	;
	v96 = v90
	v97 = v87 + int32(27750612)
	goto L28
L28:
	;
	if v38 != v96 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v105 = v39
	goto L1
L30:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v100 != v39 {
		v96 = v100
		v97 = v97 + int32(4)
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v105 = v40
	goto L1
}
func F__ZNK20Type_collection_uuid20aggregate_for_resultEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK20Type_handler_varchar16show_binlog_typeERK11Conv_sourceRK5FieldP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 236, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			if v21 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 464, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					if v29 != 0 {
						v31 = int32(8871595)
					} else {
						v31 = int32(8868693)
					}
					v32 = v31
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v37
					v39 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v13, v34, v33, v32, v11)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v39
						m.G0 = v11 + int32(16)
						return
					}
				}
			} else {
				v32 = int32(8871595)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 4)))
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v37
				v39 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v13, v34, v33, v32, v11)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v39
					m.G0 = v11 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZNK20Type_handler_varchar17make_schema_fieldEP11st_mem_rootP5TABLERK11Record_addrRK13ST_FIELD_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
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
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v78 int64
	_ = v78
	var v99 int32
	_ = v99
	var v117 int32
	_ = v117
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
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
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171, v171__h uint64
	_, _ = v171, v171__h
	var v180 int64
	_ = v180
	var v200 int32
	_ = v200
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v233 int64
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v17 = v15 * int32(3)
	if base.Ui32(int32(65533)) <= base.Ui32(v17) {
		v21 = F_alloc_root(m, l1, int32(200))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v21 == int32(0) {
				v268 = int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(2)
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v146
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
				v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 13, 1))))
				if v154&int32(16) != 0 {
					v157 = int32(223)
				} else {
					v157 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v157
				if v150 != 0 {
					v162 = int32(1) << (uint(v151) % 32)
				} else {
					v162 = int32(0)
				}
				v164 = v162 & int32(255)
				v165 = int32(0)
				v170 = v11 + int32(12)
				v171, v171__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v165
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v150
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v149
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16040584)
				v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8))) = v180
				base.Simd_p_v128_store(m, v21, int32(40), v171, v171__h)
				base.Simd_p_v128_store(m, v21, int32(56), v171, v171__h)
				base.Simd_p_v128_store(m, v21, int32(72), v171, v171__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 103, 1))) = uint8(v165)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 102, 1))) = uint8(v164)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 89, 1))) = uint8(v165)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 1))) = uint8(v165)
				base.Simd_p_v128_store(m, v21, int32(116), v171, v171__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 4))) = v165
				v200 = base.B2i32(v150 == v165)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v200
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4))) = v165
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 2))) = uint16(v165)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = v165
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(int32(32)))%64)) ^ int32(-1)
				v225 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v225
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16041176)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 8))) = int64(1095216660481)
				v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = v231
				v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 8))) = v233
				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 4))) = v225
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16041772)
				base.Simd_p_v128_store(m, v21, int32(156), v171, v171__h)
				v244 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 2))) = uint16(v244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v225
				base.Simd_p_v128_store(m, v21, int32(180), v171, v171__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 2))) = uint16(v244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v236<<(uint(int32(3))%32)&int32(128) | v200 | int32(16)
				v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 608, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 608, 4))) = v260 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v17
				v268 = v21
			}
			m.G0 = v11 + int32(32)
			return v268
		}
	} else {
		v32 = F_alloc_root(m, l1, int32(152))
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			m.ExcPending = 0
			m.G0 = v11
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
			if v32 == int32(0) {
				v268 = v32
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(2)
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 13, 1))))
				if v53&int32(16) != 0 {
					v56 = int32(223)
				} else {
					v56 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v56
				if v47 != 0 {
					v61 = int32(1) << (uint(v48) % 32)
				} else {
					v61 = int32(0)
				}
				v63 = v61 & int32(255)
				v64 = int32(0)
				v68 = v11 + int32(12)
				v69, v69__h = 0x0, 0x0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v64
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16040584)
				v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 8))) = v78
				base.Simd_p_v128_store(m, v32, int32(40), v69, v69__h)
				base.Simd_p_v128_store(m, v32, int32(56), v69, v69__h)
				base.Simd_p_v128_store(m, v32, int32(72), v69, v69__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 103, 1))) = uint8(v64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 102, 1))) = uint8(v63)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v17
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 89, 1))) = uint8(v64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 1))) = uint8(v64)
				base.Simd_p_v128_store(m, v32, int32(116), v69, v69__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4))) = v64
				v99 = base.B2i32(v47 == v64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = v99
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4))) = v64
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 8))) = int64(4607182418800017408)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 2))) = uint16(v64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))) = v64
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = int32(8953159)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 140, 8))) = int64(1095216660481)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 136, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16041176)
				v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4))) = v117
				v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 136, 8))) = v119
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
				v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 1))))
				if v122&int32(16) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 96, 4))) = v99 | int32(128)
				} else {
				}
				if base.Ui32(v17) < base.Ui32(int32(256)) {
					v132 = int32(1)
				} else {
					v132 = int32(2)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 148, 4))) = v132
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(16056460)
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 612, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 612, 4))) = v136 + int32(1)
				v268 = v32
			}
			m.G0 = v11 + int32(32)
			return v268
		}
	}
}
func F__ZNK20Type_handler_varchar32Column_definition_set_attributesEP3THDP17Column_definitionRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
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
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	v15 = m.G0
	v17 = v15 - int32(544)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	v22 = v20 & int32(7)
	if v22 != int32(1) {
		v97 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v97
	v102 = int32(0)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	if v22 == int32(4) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2640, 4)))
	if int32(0) < v25 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v82 | int32(16)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v97 = v86
	goto L1
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v33 = v25 - int32(1)
	v39 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v78 | int32(16)
	v97 = v19
	goto L1
L7:
	;
	v49 = int32(base.Ui32(v33+v39) >> (uint(int32(1)) % 32))
	v52 = l1 + int32(2576) + v49<<(uint(int32(3))%32)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v54 == v30 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	v58 = base.B2i32(base.Ui32(v54) < base.Ui32(v30))
	if base.Ui32(v54) < base.Ui32(v30) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v59 = v49 + int32(1)
	goto L12
L11:
	;
	v59 = v39
	goto L12
L12:
	;
	if base.Ui32(v54) < base.Ui32(v30) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v62 = v33
	goto L15
L14:
	;
	v62 = v49 - int32(1)
	goto L15
L15:
	;
	if v59 <= v62 {
		v33 = v62
		v39 = v59
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L8
L17:
	;
	v110 = int32(131072)
	goto L19
L18:
	;
	v110 = v102
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v103&int32(-131073) | v110
	v113 = int32(8)
	v114 = l2 + v113
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	if v116&v113 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	if v131&int32(8) != 0 {
		v186 = v102
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	if v116&int32(32) != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v126 = v116
	goto L23
L23:
	;
	if v126&int32(16) != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v123 = int64(4294967296)
	goto L26
L25:
	;
	v123 = v120
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 8))) = v123
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
	v126 = v125
	goto L23
L27:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 24, 2))) = uint16(v129)
	goto L29
L28:
	;
	goto L29
L29:
	;
	goto L20
L30:
	;
	m.G0 = v17 + int32(544)
	return v186
L31:
	;
	switch l4 - int32(1) {
	case 0, 2:
		goto L33
	default:
		goto L32
	}
L32:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 596, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v151 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1881, 1))))
	if v136&int32(2) == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(4000)
	v143 = int32(4000)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 2))) = uint16(v143)
	v186 = v102
	goto L30
L35:
	;
	v154 = int32(16)
	goto L37
L36:
	;
	v154 = int32(28)
	goto L37
L37:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v154)), 0, 4)))
	if v156 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v158 = v156
	goto L40
L39:
	;
	v158 = int32(8953159)
	goto L40
L40:
	;
	v159 = F_strlen(m, v158)
	mBase = m.M
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v162 = v17 + int32(20)
	v164 = int32(512)
	base.MemoryFill(m, v162, int32(0), v164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 540, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 532, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16060348)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 256, 4)))
	v173 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v162, v164, v158, v159, v160)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return int32(0)
L42:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v177
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v147
	F_my_printf_error(m, int32(1064), v171, int32(0), v17)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v186 = int32(1)
	goto L30
}
