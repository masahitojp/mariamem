package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE12cmp_item_fbt3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 31, 1))) = uint8(v12)
		v17 = int32(-1)
		if v12 != 0 {
			v38 = v17
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			if v18&int32(1) != 0 {
				v38 = v17
			} else {
				v21 = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = l0 + int32(9)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v21
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v7 + int32(15)
				v35 = F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m, v7+int32(40), v7+int32(32))
				mBase = m.M
				v38 = base.B2i32(v35 != int32(0))
			}
		}
		m.G0 = v7 + int32(48)
		return v38
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE16Item_literal_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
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
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(429496729600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(22)
	v25 = base.AtomicLoad32_8u(m, int32(27749040), v4)
	if v25&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L7
L2:
	;
	v29 = F___cxa_guard_acquire(m, int32(27749040))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v29 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749028, 0, 4))) = int32(16924004)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 8))) = int64(0)
	F___cxa_guard_release(m, int32(27749040))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L1
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749036, 0, 4)))
	v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v189 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L9:
	;
	v170 = int32(m.ExcTag)
	v171 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v174 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L10:
	;
	v48 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 127, 1))) = uint8(v48)
	v53 = F__ZN6String6appendEPKcm(m, l1, v10+int32(127), int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(18519836)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v57) <= base.Ui32(int32(36)) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v156 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 127, 1))) = uint8(v156)
	v161 = F__ZN6String6appendEPKcm(m, l1, v10+int32(127), int32(1))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L9
	} else {
		goto L38
	}
L13:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v119 = v118 + v110
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v120) <= base.Ui32(v119) {
		goto L27
	} else {
		goto L28
	}
L14:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v107 == int32(0) {
		goto L12
	} else {
		goto L26
	}
L15:
	;
	v63 = F__ZN13Binary_string10real_allocEm(m, v10+int32(4), int32(37))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v69 = v68
	v72 = int32(680)
	v73 = v4
	goto L20
L18:
	;
	if v63 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v76 = v73 + (l0 + int32(84))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v77)>>(uint(int32(4))%32)))), 9690432, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82&int32(15)+int32(9690432))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))) = uint8(v87)
	if v72&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v104 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v104
	v110 = v104
	goto L13
L22:
	;
	v91 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))) = uint8(v91)
	v97 = v69 + int32(3)
	goto L24
L23:
	;
	v97 = v69 + int32(2)
	goto L24
L24:
	;
	v98 = int32(1)
	v101 = v73 + v98
	if v101 != int32(16) {
		v69 = v97
		v72 = int32(base.Ui32(v72) >> (uint(v98) % 32))
		v73 = v101
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v110 = v107
	goto L13
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v124) <= base.Ui32(int32(4095)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v119)), 0, 1))) = uint8(v140)
	if v110 != 0 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v130 = v124<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v130
	v132 = v130
	goto L32
L31:
	;
	v132 = v124
	goto L32
L32:
	;
	v134 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v132+v119)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	if v134 != 0 {
		goto L12
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	base.MemoryCopy(m, v142+v143, v117, v110)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v146 + v110
	goto L12
L38:
	;
	goto L8
L39:
	;
	v177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v177)
	goto L42
L40:
	;
	goto L41
L41:
	;
	{
		m.ExcTag = uint32(v170)
		m.ExcVals[0] = uint64(v171)
		m.ExcPending = 1
	}
	goto L3
L42:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	F_my_free(m, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v192 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v192)
	goto L50
L48:
	;
	goto L49
L49:
	;
	m.G0 = v10 + int32(128)
	return
L50:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	F_my_free(m, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L3
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE17Item_typecast_fbt5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZN6String6appendEPKcm(m, l1, int32(8895441), int32(5))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 296, 4)))
		m.T0[v16].(func(*base.Module, int32, int32, int32))(m, v14, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v21 = F__ZN6String6appendEPKcm(m, l1, int32(8917630), int32(4))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v25 = base.AtomicLoad32_8u(m, int32(27749040), int32(0))
				if v25&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749036, 0, 4)))
					v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						v48 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
						v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				} else {
					v29 = F___cxa_guard_acquire(m, int32(27749040))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						if v29 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749036, 0, 4)))
							v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								v48 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
								v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749028, 0, 4))) = int32(16924004)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 8))) = int64(0)
							F___cxa_guard_release(m, int32(27749040))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749032, 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749036, 0, 4)))
								v46 = F__ZN6String6appendEPKcm(m, l1, v43, v45)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = int32(41)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v48)
									v53 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return
									} else {
										m.G0 = v7 + int32(16)
										return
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
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32) {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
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
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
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
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	v11 = m.G0
	v13 = v11 - int32(544)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10364, 4)))
	if int32(2) <= v22 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v29 = base.AtomicLoad32_8u(m, int32(27748892), int32(0))
		if v29&int32(1) != 0 {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v54 != 0 {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
				v60 = v55
			} else {
				v56 = m.G1
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
				v60 = v59
			}
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748884, 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
			m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return
			} else {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				if v26 != 0 {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
					v73 = v72
					v74 = v71
				} else {
					v73 = int32(0)
					v74 = int32(0)
				}
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
				if v74 != 0 {
					v94 = v74
				} else {
					v94 = int32(8951523)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
				if v73 != 0 {
					v97 = v73
				} else {
					v97 = int32(8951523)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
				v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
				mBase = m.M
				v104 = m.ExcPending
				if v104 != 0 {
					return
				} else {
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return
					} else {
						m.G0 = v13 + int32(544)
						return
					}
				}
			}
		} else {
			v33 = F___cxa_guard_acquire(m, int32(27748892))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				if v33 == int32(0) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
						v60 = v55
					} else {
						v56 = m.G1
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
						v60 = v59
					}
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748884, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
						if v26 != 0 {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
							v73 = v72
							v74 = v71
						} else {
							v73 = int32(0)
							v74 = int32(0)
						}
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
						if v74 != 0 {
							v94 = v74
						} else {
							v94 = int32(8951523)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
						if v73 != 0 {
							v97 = v73
						} else {
							v97 = int32(8951523)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
						v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return
						} else {
							F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return
							} else {
								m.G0 = v13 + int32(544)
								return
							}
						}
					}
				} else {
					v37 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						v39 = int32(m.ExcTag)
						v40 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F___cxa_guard_abort(m, int32(27748892))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
						} else {
							{
								m.ExcTag = uint32(v39)
								m.ExcVals[0] = uint64(v40)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748884, 0, 8))) = v48
						F___cxa_guard_release(m, int32(27748892))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v54 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
								v60 = v55
							} else {
								v56 = m.G1
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
								v60 = v59
							}
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748884, 0, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
							m.T0[v66].(func(*base.Module, int32, int32))(m, v13+int32(32), l1)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
								if v26 != 0 {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
									v73 = v72
									v74 = v71
								} else {
									v73 = int32(0)
									v74 = int32(0)
								}
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2516, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1464, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16248, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 688, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 64, 4)))
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v83
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v62
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v69
								if v74 != 0 {
									v94 = v74
								} else {
									v94 = int32(8951523)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v94
								if v73 != 0 {
									v97 = v73
								} else {
									v97 = int32(8951523)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v97
								v103 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13+int32(32), int32(512), v80, v13)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v60, int32(1), int32(1292), v13+int32(32))
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										return
									} else {
										m.G0 = v13 + int32(544)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v13 + int32(544)
		return
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6, int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 520, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16058324)
	F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v19, v19__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v18, int32(0), v19, v19__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE12cmp_item_fbt12cmp_not_nullEPK5Value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))))
	if v13&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 19, 1))) = uint8(v344)
	v346 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = l0 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 + int32(3)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(32))), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763664, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(20))), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763672, 0, 4)))
	v369 = F_memcmp(m, v361+v363, v363+v365, v368)
	mBase = m.M
	if v369 != 0 {
		v398 = v369
		goto L76
	} else {
		goto L77
	}
L2:
	;
	v17 = v8 + int32(3)
	v19 = v8 + int32(32)
	v26 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v8+int32(20), int32(18519836), v19, int32(37), v12, v11, v10, v10)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v187 = v8 + int32(3)
	if base.Ui32(v10) < base.Ui32(int32(32)) {
		goto L43
	} else {
		goto L44
	}
L5:
	;
	return int32(0)
L6:
	;
	if base.Ui32(v26) < base.Ui32(int32(32)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v344 = v185
	goto L1
L8:
	;
	goto L7
L9:
	;
	v174, v174__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(0), v174, v174__h)
	v185 = int32(1)
	goto L8
L10:
	;
	v36 = v19 + v26
	v38 = v19
	v40 = int32(0)
	goto L11
L11:
	;
	if base.Ui32(v36) <= base.Ui32(v38) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	if base.Ui32(v152) < base.Ui32(v36) {
		goto L9
	} else {
		goto L39
	}
L13:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if base.Ui32((v46-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v67 = int32(208)
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v69 = v38 + int32(1)
	if base.Ui32(v36) <= base.Ui32(v69) {
		v85 = v69
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if base.Ui32((v46-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v67 = int32(169)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(int32(5)) < base.Ui32((v46-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v67 = int32(201)
	goto L14
L18:
	;
	if base.Ui32(v36) <= base.Ui32(v85) {
		goto L9
	} else {
		goto L24
	}
L19:
	;
	v72 = v69
	goto L20
L20:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v78 != int32(45) {
		v85 = v72
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v85 = v36
	goto L18
L22:
	;
	v82 = v72 + int32(1)
	if v82 != v36 {
		v72 = v82
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if base.Ui32((v94-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v115 = int32(208)
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v120 = v115 + (v94 + (v46+v67)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v40)), 0, 1))) = uint8(v120)
	v123 = v85 + int32(1)
	if v40 != int32(15) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if base.Ui32((v94-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v115 = int32(169)
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(int32(5)) < base.Ui32((v94-int32(65))&int32(255)) {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v115 = int32(201)
	goto L25
L29:
	;
	if base.Ui32(v36) <= base.Ui32(v123) {
		v141 = v123
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v152 = v123
	goto L31
L31:
	;
	goto L12
L32:
	;
	v148 = v40 + int32(1)
	if v148 != int32(16) {
		v38 = v141
		v40 = v148
		goto L11
	} else {
		goto L38
	}
L33:
	;
	v128 = v123
	goto L34
L34:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v134 != int32(45) {
		v141 = v128
		goto L32
	} else {
		goto L36
	}
L35:
	;
	v141 = v36
	goto L32
L36:
	;
	v138 = v128 + int32(1)
	if v138 != v36 {
		v128 = v138
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v152 = v141
	goto L31
L39:
	;
	v159 = int32(0)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 1))))
	if base.Ui32(v160&(v159-v162)) < base.Ui32(int32(128)) {
		v185 = v159
		goto L8
	} else {
		goto L40
	}
L40:
	;
	goto L9
L41:
	;
	v344 = v343
	goto L1
L42:
	;
	goto L41
L43:
	;
	v332, v332__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v187, int32(0), v332, v332__h)
	v343 = int32(1)
	goto L42
L44:
	;
	v194 = v11 + v10
	v196 = v11
	v198 = int32(0)
	goto L45
L45:
	;
	if base.Ui32(v194) <= base.Ui32(v196) {
		goto L43
	} else {
		goto L47
	}
L46:
	;
	if base.Ui32(v310) < base.Ui32(v194) {
		goto L43
	} else {
		goto L73
	}
L47:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if base.Ui32((v204-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v225 = int32(208)
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v227 = v196 + int32(1)
	if base.Ui32(v194) <= base.Ui32(v227) {
		v243 = v227
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if base.Ui32((v204-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v225 = int32(169)
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(int32(5)) < base.Ui32((v204-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	v225 = int32(201)
	goto L48
L52:
	;
	if base.Ui32(v194) <= base.Ui32(v243) {
		goto L43
	} else {
		goto L58
	}
L53:
	;
	v230 = v227
	goto L54
L54:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	if v236 != int32(45) {
		v243 = v230
		goto L52
	} else {
		goto L56
	}
L55:
	;
	v243 = v194
	goto L52
L56:
	;
	v240 = v230 + int32(1)
	if v240 != v194 {
		v230 = v240
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	if base.Ui32((v252-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v273 = int32(208)
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v278 = v273 + (v252 + (v204+v225)<<(uint(int32(4))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v198)), 0, 1))) = uint8(v278)
	v281 = v243 + int32(1)
	if v198 != int32(15) {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if base.Ui32((v252-int32(97))&int32(255)) < base.Ui32(int32(6)) {
		v273 = int32(169)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32(int32(5)) < base.Ui32((v252-int32(65))&int32(255)) {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v273 = int32(201)
	goto L59
L63:
	;
	if base.Ui32(v194) <= base.Ui32(v281) {
		v299 = v281
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v310 = v281
	goto L65
L65:
	;
	goto L46
L66:
	;
	v306 = v198 + int32(1)
	if v306 != int32(16) {
		v196 = v299
		v198 = v306
		goto L45
	} else {
		goto L72
	}
L67:
	;
	v286 = v281
	goto L68
L68:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v292 != int32(45) {
		v299 = v286
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v299 = v194
	goto L66
L70:
	;
	v296 = v286 + int32(1)
	if v296 != v194 {
		v286 = v296
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v310 = v299
	goto L65
L73:
	;
	v317 = int32(0)
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 6, 1))))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))))
	if base.Ui32(v318&(v317-v320)) < base.Ui32(int32(128)) {
		v343 = v317
		goto L42
	} else {
		goto L74
	}
L74:
	;
	goto L43
L75:
	;
	m.G0 = v8 + int32(80)
	return v398
L76:
	;
	goto L75
L77:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763652, 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763660, 0, 4)))
	v376 = F_memcmp(m, v361+v371, v365+v371, v375)
	mBase = m.M
	if v376 != 0 {
		v398 = v376
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763640, 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763648, 0, 4)))
	v383 = F_memcmp(m, v361+v378, v365+v378, v382)
	mBase = m.M
	if v383 != 0 {
		v398 = v383
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763628, 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763636, 0, 4)))
	v390 = F_memcmp(m, v361+v385, v365+v385, v389)
	mBase = m.M
	if v390 != 0 {
		v398 = v390
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763616, 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763624, 0, 4)))
	v397 = F_memcmp(m, v361+v392, v365+v392, v396)
	mBase = m.M
	v398 = v397
	goto L76
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE6in_fbt9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v12 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l1, int32(1))
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v20 = int32(28)
			base.Simd_p_fx474(m, v7, l0)
			v24 = l0 + v20
		} else {
			v24 = int32(0)
		}
		m.G0 = v7 + int32(32)
		return v24
	}
}
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16058544)
	F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23, v23__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v22, int32(0), v23, v23__h)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE13Item_fbt_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v17 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v9+int32(11), v15, v11)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v17)
		if v17 != 0 {
			v39 = v11
			v40 = v3
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
			m.G0 = v9 + int32(16)
			return v40
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v24) <= base.Ui32(int32(15)) {
				v30 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v39 = v11
						v40 = v3
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
						m.G0 = v9 + int32(16)
						return v40
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v35 = F__ZNK5Inet49to_stringEPcm(m, v9+int32(11), v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
							v39 = int32(0)
							v40 = l1
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
							m.G0 = v9 + int32(16)
							return v40
						}
					}
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v35 = F__ZNK5Inet49to_stringEPcm(m, v9+int32(11), v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v35
					v39 = int32(0)
					v40 = l1
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
					m.G0 = v9 + int32(16)
					return v40
				}
			}
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE16Item_literal_fbt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v6) <= base.Ui32(int32(15)) {
		v12 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(16))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v22 = int32(0)
				return v22
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v19 = F__ZNK5Inet49to_stringEPcm(m, l0+int32(84), v18)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19
					v22 = l1
					return v22
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v19 = F__ZNK5Inet49to_stringEPcm(m, l0+int32(84), v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v19
			v22 = l1
			return v22
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE16Item_literal_fbt8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	v6, v6__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(16), v6, v6__h)
	base.Simd_p_v128_store(m, l2, int32(0), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
	return int32(0)
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE16Item_literal_fbt8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v10 int32
	_ = v10
	v3 = int32(1)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	if v4 != 0 {
		v10 = v3
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 85, 1))))
		if v5 != 0 {
			v10 = v3
		} else {
			v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 86, 1))))
			if v6 != 0 {
				v10 = v3
			} else {
				v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 87, 1))))
				v10 = base.B2i32(v7 != int32(0))
			}
		}
	}
	return v10
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE6in_fbt13value_to_itemEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+l1<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v8
	return
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE6in_fbt3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v8+int32(8), l2, int32(1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		if v14 != 0 {
			v23 = int32(0)
		} else {
			v23 = v22
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+l1<<(uint(int32(2))%32))), 0, 4))) = v23
		m.G0 = v8 + int32(16)
		return v14
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v4) <= base.Ui32(int32(3)) {
		v9 = F__ZN13Binary_string10real_allocEm(m, l1, int32(4))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 != 0 {
				v21 = int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(4)
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v18
				v21 = int32(0)
			}
			return v21
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(4)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v18
		v21 = int32(0)
		return v21
	}
}
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(528)
	m.G0 = v6
	base.MemoryFill(m, v6+int32(12), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 524, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(16058372)
	F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m, l0, v6+int32(8))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
		m.G0 = v6 + int32(528)
		return int32(1)
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE12cmp_item_fbt12cmp_not_nullEPK5Value(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v81 int64
	_ = v81
	var v116 int64
	_ = v116
	var v152 int64
	_ = v152
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 13, 1))))
	if v17&int32(32) != 0 {
		v23 = v12 + int32(32)
		v30 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v12+int32(20), int32(18519836), v23, int32(40), v16, v15, v14, v14)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			v34 = F__ZN5Inet612ascii_to_fbtEPKcm(m, v12+int32(3), v23, v30)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 8)))
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 8)))
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 8)))
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 8)))
				m.G0 = v12 + int32(80)
				v47 = int64(56)
				v49 = int64(65280)
				v51 = int64(40)
				v54 = int64(16711680)
				v56 = int64(24)
				v58 = int64(4278190080)
				v60 = int64(8)
				v81 = v43<<(uint(v47)%64) | v43&v49<<(uint(v51)%64) | (v43&v54<<(uint(v56)%64) | v43&v58<<(uint(v60)%64)) | (int64(base.Ui64(v43)>>(uint(v60)%64))&v58 | int64(base.Ui64(v43)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v43)>>(uint(v51)%64))&v49 | int64(base.Ui64(v43)>>(uint(v47)%64))))
				v116 = v42<<(uint(v47)%64) | v42&v49<<(uint(v51)%64) | (v42&v54<<(uint(v56)%64) | v42&v58<<(uint(v60)%64)) | (int64(base.Ui64(v42)>>(uint(v60)%64))&v58 | int64(base.Ui64(v42)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v42)>>(uint(v51)%64))&v49 | int64(base.Ui64(v42)>>(uint(v47)%64))))
				v152 = v41<<(uint(v47)%64) | v41&v49<<(uint(v51)%64) | (v41&v54<<(uint(v56)%64) | v41&v58<<(uint(v60)%64)) | (int64(base.Ui64(v41)>>(uint(v60)%64))&v58 | int64(base.Ui64(v41)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v41)>>(uint(v51)%64))&v49 | int64(base.Ui64(v41)>>(uint(v47)%64))))
				v187 = v40<<(uint(v47)%64) | v40&v49<<(uint(v51)%64) | (v40&v54<<(uint(v56)%64) | v40&v58<<(uint(v60)%64)) | (int64(base.Ui64(v40)>>(uint(v60)%64))&v58 | int64(base.Ui64(v40)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v40)>>(uint(v51)%64))&v49 | int64(base.Ui64(v40)>>(uint(v47)%64))))
				v189 = base.B2i32(v187 == v152)
				if v187 == v152 {
					v190 = base.B2i32(base.Ui64(v116) < base.Ui64(v81))
				} else {
					v190 = base.B2i32(base.Ui64(v187) < base.Ui64(v152))
				}
				if v187 == v152 {
					v193 = base.B2i32(base.Ui64(v81) < base.Ui64(v116))
				} else {
					v193 = base.B2i32(base.Ui64(v152) < base.Ui64(v187))
				}
				return v190 - v193
			}
		}
	} else {
		v38 = F__ZN5Inet612ascii_to_fbtEPKcm(m, v12+int32(3), v15, v14)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 8)))
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 8)))
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 8)))
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 8)))
			m.G0 = v12 + int32(80)
			v47 = int64(56)
			v49 = int64(65280)
			v51 = int64(40)
			v54 = int64(16711680)
			v56 = int64(24)
			v58 = int64(4278190080)
			v60 = int64(8)
			v81 = v43<<(uint(v47)%64) | v43&v49<<(uint(v51)%64) | (v43&v54<<(uint(v56)%64) | v43&v58<<(uint(v60)%64)) | (int64(base.Ui64(v43)>>(uint(v60)%64))&v58 | int64(base.Ui64(v43)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v43)>>(uint(v51)%64))&v49 | int64(base.Ui64(v43)>>(uint(v47)%64))))
			v116 = v42<<(uint(v47)%64) | v42&v49<<(uint(v51)%64) | (v42&v54<<(uint(v56)%64) | v42&v58<<(uint(v60)%64)) | (int64(base.Ui64(v42)>>(uint(v60)%64))&v58 | int64(base.Ui64(v42)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v42)>>(uint(v51)%64))&v49 | int64(base.Ui64(v42)>>(uint(v47)%64))))
			v152 = v41<<(uint(v47)%64) | v41&v49<<(uint(v51)%64) | (v41&v54<<(uint(v56)%64) | v41&v58<<(uint(v60)%64)) | (int64(base.Ui64(v41)>>(uint(v60)%64))&v58 | int64(base.Ui64(v41)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v41)>>(uint(v51)%64))&v49 | int64(base.Ui64(v41)>>(uint(v47)%64))))
			v187 = v40<<(uint(v47)%64) | v40&v49<<(uint(v51)%64) | (v40&v54<<(uint(v56)%64) | v40&v58<<(uint(v60)%64)) | (int64(base.Ui64(v40)>>(uint(v60)%64))&v58 | int64(base.Ui64(v40)>>(uint(v56)%64))&v54 | (int64(base.Ui64(v40)>>(uint(v51)%64))&v49 | int64(base.Ui64(v40)>>(uint(v47)%64))))
			v189 = base.B2i32(v187 == v152)
			if v187 == v152 {
				v190 = base.B2i32(base.Ui64(v116) < base.Ui64(v81))
			} else {
				v190 = base.B2i32(base.Ui64(v187) < base.Ui64(v152))
			}
			if v187 == v152 {
				v193 = base.B2i32(base.Ui64(v81) < base.Ui64(v116))
			} else {
				v193 = base.B2i32(base.Ui64(v152) < base.Ui64(v187))
			}
			return v190 - v193
		}
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE6in_fbt3setEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v9 + l1<<(uint(int32(4))%32)
	v16 = F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m, v7+int32(15), l2, int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20, v20__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(0), v20, v20__h)
		} else {
			base.Simd_p_fx473(m, v7, v12)
		}
		m.G0 = v7 + int32(32)
		return v16
	}
}
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 444, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != int32(18519724) {
			v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v88 = v72
				m.G0 = v7 + int32(48)
				return v88
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
			v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v19 == int32(0) {
					v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v88 = v72
						m.G0 = v7 + int32(48)
						return v88
					}
				} else {
					v26 = F___dynamic_cast(m, v19, int32(16950100), int32(16950168), int32(0))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 == int32(0) {
							v72 = F__ZN5Field17save_in_field_strEPS_(m, l0, l1)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v88 = v72
								m.G0 = v7 + int32(48)
								return v88
							}
						} else {
							v30 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v30
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v30)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(73014444032)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4)))
							v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, l0, v7+int32(12))
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v56 == int32(1) {
									v59 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v61)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 48, 4)))
								v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v45, v46, int32(18519724))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									v52 = int32(m.ExcTag)
									v53 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
									if v56 == int32(1) {
										v59 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										F_my_free(m, v61)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v52)
												m.ExcVals[0] = uint64(v53)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
									if v74 != int32(1) {
										v88 = v50
										m.G0 = v7 + int32(48)
										return v88
									} else {
										v77 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v77)
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
										F_my_free(m, v79)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											m.ExcPending = 0
											m.G0 = v7
											F__ZSt9terminatev(m)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v88 = v50
											m.G0 = v7 + int32(48)
											return v88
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
