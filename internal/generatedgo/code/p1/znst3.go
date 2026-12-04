package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__210to_wstringEf(m *base.Module, l0 int32, l1 float32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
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
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v15 = F__Znwm(m, int32(88))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(-2147483626)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v15
	v20 = int32(0)
	base.MemoryFill(m, v15, v20, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4))) = v20
	v25 = int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v25
	v33 = int32(128)
	v34 = v15
	v35 = v25
	goto L3
L3:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = base.F64_promote_f32(l1)
	goto L11
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v113<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	v33 = v233
	v34 = v232
	v35 = v113
	goto L3
L6:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if base.I32_extend8_s(v202) < int32(0) {
		goto L69
	} else {
		goto L70
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v118
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	v202 = v201
	goto L6
L8:
	;
	if v115 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L9:
	;
	v166 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v49<<(uint(int32(2))%32))), 0, 4))) = v166
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v168
	v173 = v12 + int32(24)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(0)
	v181 = v12 + int32(16)
	v182 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 11, 1))))
	if v182 < v166 {
		goto L63
	} else {
		goto L64
	}
L10:
	;
	v158 = v49 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))) = uint8(v158)
	v160 = v88
	goto L9
L11:
	;
	if base.I32_extend8_s(v33) < int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v144 = int32(m.ExcTag)
	v145 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v149 = v12 + int32(16)
	v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 11, 1))))
	if v150 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L14:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	v117 = base.B2i32(v115 < int32(0))
	if v115 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L15:
	;
	v45 = v34
	goto L17
L16:
	;
	v45 = v12 + int32(16)
	goto L17
L17:
	;
	v49 = F_swprintf(m, v45, v35+int32(1), int32(8963864), v12)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if int32(0) <= v49 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui32(v35) < base.Ui32(v49) {
		v113 = v49
		goto L14
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v109 = int32(1)
	v113 = v35<<(uint(v109)%32) | v109
	goto L14
L22:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	v57 = base.B2i32(v55 < int32(0))
	if v55 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v58 = v54
	goto L25
L24:
	;
	v58 = v55
	goto L25
L25:
	;
	if base.Ui32(v58) < base.Ui32(v49) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v63 = int32(1)
	if v55 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	if v55 < int32(0) {
		goto L44
	} else {
		goto L45
	}
L29:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if base.I32_extend8_s(v81) < int32(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v66 = v60&int32(2147483647) - v63
	goto L32
L31:
	;
	v66 = v63
	goto L32
L32:
	;
	v68 = v49 - v58
	if base.Ui32(v68) <= base.Ui32(v66-v58) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v81 = int32(base.Ui32(v60) >> (uint(int32(24)) % 32))
	goto L29
L34:
	;
	goto L35
L35:
	;
	v75 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, v12+int32(16), v66, v49-v66, v58, v58, v75, v75)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v58
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	v81 = v80
	goto L29
L37:
	;
	v88 = v82
	goto L39
L38:
	;
	v88 = v12 + int32(16)
	goto L39
L39:
	;
	v90 = v68 << (uint(int32(2)) % 32)
	if v90 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryFill(m, v88+v58<<(uint(int32(2))%32), int32(0), v90)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	if int32(0) <= v96 {
		goto L10
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v49
	v160 = v88
	goto L9
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v49
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v160 = v103
	goto L9
L45:
	;
	goto L46
L46:
	;
	v105 = v49 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))) = uint8(v105)
	v160 = v12 + int32(16)
	goto L9
L47:
	;
	v118 = v114
	goto L49
L48:
	;
	v118 = v115
	goto L49
L49:
	;
	if base.Ui32(v113) <= base.Ui32(v118) {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v123 = int32(1)
	if v115 < int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v126 = v120&int32(2147483647) - v123
	goto L53
L52:
	;
	v126 = v123
	goto L53
L53:
	;
	v128 = v113 - v118
	if base.Ui32(v128) <= base.Ui32(v126-v118) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v202 = int32(base.Ui32(v120) >> (uint(int32(24)) % 32))
	goto L6
L55:
	;
	goto L56
L56:
	;
	v135 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, v12+int32(16), v126, v113-v126, v118, v118, v135, v135)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L13
	} else {
		goto L57
	}
L57:
	;
	goto L7
L58:
	;
	{
		m.ExcTag = uint32(v144)
		m.ExcVals[0] = uint64(v145)
		m.ExcPending = 1
	}
	goto L1
L59:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	F___wrap_free(m, v154)
	mBase = m.M
	goto L61
L60:
	;
	goto L61
L61:
	;
	goto L58
L62:
	;
	m.G0 = v12 + int32(32)
	return
L63:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	F___wrap_free(m, v186)
	mBase = m.M
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v113
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v224 = v194
	goto L5
L67:
	;
	goto L68
L68:
	;
	v196 = v113 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))) = uint8(v196)
	v224 = v12 + int32(16)
	goto L5
L69:
	;
	v209 = v203
	goto L71
L70:
	;
	v209 = v12 + int32(16)
	goto L71
L71:
	;
	v211 = v128 << (uint(int32(2)) % 32)
	if v211 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	base.MemoryFill(m, v209+v118<<(uint(int32(2))%32), int32(0), v211)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v217 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))))
	if v217 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v113
	v224 = v209
	goto L5
L76:
	;
	goto L77
L77:
	;
	v222 = v113 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 27, 1))) = uint8(v222)
	v224 = v209
	goto L5
}
func F__ZNSt3__210unique_ptrINS_11__hash_nodeINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEEPvEENS_22__hash_node_destructorINS_9allocatorISC_EEEEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v4 != 0 {
		v7 = m.G0
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v8 != int32(1) {
			if v4 == int32(0) {
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v28 == int32(0) {
				} else {
					v32 = F_malloc_usable_size(m, v4)
					mBase = m.M
					v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
				}
			}
			F_dlfree(m, v4)
			mBase = m.M
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			if v12 == int32(0) {
				if v4 == int32(0) {
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v28 == int32(0) {
					} else {
						v32 = F_malloc_usable_size(m, v4)
						mBase = m.M
						v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
					}
				}
				F_dlfree(m, v4)
				mBase = m.M
				return
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
				m.T0[v12].(func(*base.Module, int32))(m, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v4 == int32(0) {
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v28 == int32(0) {
						} else {
							v32 = F_malloc_usable_size(m, v4)
							mBase = m.M
							v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
						}
					}
					F_dlfree(m, v4)
					mBase = m.M
					return
				}
			}
		}
	} else {
		return
	}
}
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	if v3 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(0)
		if v6 != 0 {
			v9 = F__ZNSt3__215__thread_structD2Ev(m, v6)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				if v9 == int32(0) {
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v14 == int32(0) {
					} else {
						v18 = F_malloc_usable_size(m, v9)
						mBase = m.M
						v21 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v18))
					}
				}
				F_dlfree(m, v9)
				mBase = m.M
				if v3 == int32(0) {
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v26 == int32(0) {
					} else {
						v30 = F_malloc_usable_size(m, v3)
						mBase = m.M
						v33 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v30))
					}
				}
				F_dlfree(m, v3)
				mBase = m.M
				return
			}
		} else {
			if v3 == int32(0) {
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v26 == int32(0) {
				} else {
					v30 = F_malloc_usable_size(m, v3)
					mBase = m.M
					v33 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v30))
				}
			}
			F_dlfree(m, v3)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v5 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	v8 = int32(11310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503628)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v20 < int32(0) {
		v23 = v19
	} else {
		v23 = l1
	}
	F__ZNSt3__215numpunct_bynameIcE6__initEPKc(m, l0, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v26 = int32(m.ExcTag)
		v27 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503504)
		v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
		if v32 < int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			F___wrap_free(m, v36)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v26)
			m.ExcVals[0] = uint64(v27)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__215numpunct_bynameIwE6__initEPKc(m *base.Module, l0 int32, l1 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v143 int32
	_ = v143
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v9 == int32(67) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		if v12 == int32(0) {
			m.G0 = v7 + int32(32)
			return
		} else {
			v15 = F___newlocale(m, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
				if v15 == int32(0) {
					v22 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(4), l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(16), int32(8919874), v22)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
							if v64 < int32(0) {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v72 == int32(0) {
									} else {
										v76 = F_malloc_usable_size(m, v68)
										mBase = m.M
										v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
									}
								}
								F_dlfree(m, v68)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
							v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
							if v32 < int32(0) {
								v35 = v29
							} else {
								v35 = v7 + int32(16)
							}
							F__ZNSt3__221__throw_runtime_errorEPKc(m, v35)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								v38 = int32(m.ExcTag)
								v39 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
								if v42 < int32(0) {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
									if v46 == int32(0) {
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v50 == int32(0) {
										} else {
											v54 = F_malloc_usable_size(m, v46)
											mBase = m.M
											v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
										}
									}
									F_dlfree(m, v46)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v38)
									m.ExcVals[0] = uint64(v39)
									m.ExcPending = 1
								}
								v60 = int32(m.ExcTag)
								v61 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
								if v64 < int32(0) {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									if v68 == int32(0) {
									} else {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v72 == int32(0) {
										} else {
											v76 = F_malloc_usable_size(m, v68)
											mBase = m.M
											v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
										}
									}
									F_dlfree(m, v68)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
					if v15 != 0 {
						if v15 == int32(-1) {
							v89 = int32(18772168)
						} else {
							v89 = v15
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v89
					} else {
					}
					v91 = int32(-1)
					if v84 != 0 {
						v93 = v84
					} else {
						v93 = v91
					}
					if v93 == int32(18772168) {
						v96 = v91
					} else {
						v96 = v93
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v96
					if v96 != 0 {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
						if v96 != 0 {
							if v96 == int32(-1) {
								v105 = int32(18772168)
							} else {
								v105 = v96
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v105
						} else {
						}
					} else {
					}
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501776, 0, 4)))
					v120 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, l0+int32(8), v119, v15)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501780, 0, 4)))
						v126 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, l0+int32(12), v125, v15)
						mBase = m.M
						v127 = m.ExcPending
						if v127 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501784, 0, 4)))
							v132 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(16), v131)
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								v136 = int32(m.ExcTag)
								v137 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v136)
										m.ExcVals[0] = uint64(v137)
										m.ExcPending = 1
									}
								}
								return
							} else {
								if base.B2i32(v15 != int32(0))&base.B2i32(v15 != int32(8962632))&base.B2i32(v15 != int32(8962656))&base.B2i32(v15 != int32(27464304))&base.B2i32(v15 != int32(27464328)) != 0 {
									F_dlfree(m, v15)
									mBase = m.M
								} else {
								}
								m.G0 = v7 + int32(32)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v15 = F___newlocale(m, l1)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v15
			if v15 == int32(0) {
				v22 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v7+int32(4), l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
					} else {
						{
							m.ExcTag = uint32(v136)
							m.ExcVals[0] = uint64(v137)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v7+int32(16), int32(8919874), v22)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
						if v64 < int32(0) {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							if v68 == int32(0) {
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v72 == int32(0) {
								} else {
									v76 = F_malloc_usable_size(m, v68)
									mBase = m.M
									v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
								}
							}
							F_dlfree(m, v68)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
						v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
						if v32 < int32(0) {
							v35 = v29
						} else {
							v35 = v7 + int32(16)
						}
						F__ZNSt3__221__throw_runtime_errorEPKc(m, v35)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							v38 = int32(m.ExcTag)
							v39 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 27, 1))))
							if v42 < int32(0) {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
								if v46 == int32(0) {
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v50 == int32(0) {
									} else {
										v54 = F_malloc_usable_size(m, v46)
										mBase = m.M
										v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
									}
								}
								F_dlfree(m, v46)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v38)
								m.ExcVals[0] = uint64(v39)
								m.ExcPending = 1
							}
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))))
							if v64 < int32(0) {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v72 == int32(0) {
									} else {
										v76 = F_malloc_usable_size(m, v68)
										mBase = m.M
										v79 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v76))
									}
								}
								F_dlfree(m, v68)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
				if v15 != 0 {
					if v15 == int32(-1) {
						v89 = int32(18772168)
					} else {
						v89 = v15
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v89
				} else {
				}
				v91 = int32(-1)
				if v84 != 0 {
					v93 = v84
				} else {
					v93 = v91
				}
				if v93 == int32(18772168) {
					v96 = v91
				} else {
					v96 = v93
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v96
				if v96 != 0 {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
					if v96 != 0 {
						if v96 == int32(-1) {
							v105 = int32(18772168)
						} else {
							v105 = v96
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v105
					} else {
					}
				} else {
				}
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501776, 0, 4)))
				v120 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, l0+int32(8), v119, v15)
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					v136 = int32(m.ExcTag)
					v137 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
					mBase = m.M
					v143 = m.ExcPending
					if v143 != 0 {
					} else {
						{
							m.ExcTag = uint32(v136)
							m.ExcVals[0] = uint64(v137)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501780, 0, 4)))
					v126 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, l0+int32(12), v125, v15)
					mBase = m.M
					v127 = m.ExcPending
					if v127 != 0 {
						v136 = int32(m.ExcTag)
						v137 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
						} else {
							{
								m.ExcTag = uint32(v136)
								m.ExcVals[0] = uint64(v137)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501784, 0, 4)))
						v132 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(16), v131)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							v136 = int32(m.ExcTag)
							v137 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v7+int32(28))
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v136)
									m.ExcVals[0] = uint64(v137)
									m.ExcPending = 1
								}
							}
							return
						} else {
							if base.B2i32(v15 != int32(0))&base.B2i32(v15 != int32(8962632))&base.B2i32(v15 != int32(8962656))&base.B2i32(v15 != int32(27464304))&base.B2i32(v15 != int32(27464328)) != 0 {
								F_dlfree(m, v15)
								mBase = m.M
							} else {
							}
							m.G0 = v7 + int32(32)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__215system_categoryEv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = base.AtomicLoad32_8u(m, int32(18890976), int32(0))
	if v3&int32(1) != 0 {
		return int32(18128736)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(18890976))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(18128736)
			} else {
				F___cxa_guard_release(m, int32(18890976))
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					return int32(18128736)
				}
			}
		}
	}
}
func F__ZNSt3__217iostream_categoryEv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = base.AtomicLoad32_8u(m, int32(27464216), int32(0))
	if v3&int32(1) != 0 {
		return int32(18556432)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27464216))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(18556432)
			} else {
				F___cxa_guard_release(m, int32(27464216))
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					return int32(18556432)
				}
			}
		}
	}
}
func F__ZNSt3__221recursive_timed_mutex6unlockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	v4 = m.G0
	v5 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v5 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v19 = v17 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v19
		if v19 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(0)
			v25 = F___pthread_mutex_unlock(m, l0)
			mBase = m.M
			F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(24))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				return
			}
		} else {
			v29 = F___pthread_mutex_unlock(m, l0)
			mBase = m.M
			return
		}
	} else {
		F__ZNSt3__220__throw_system_errorEiPKc(m, v5, int32(8684629))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__225__throw_bad_function_callB8ne200100Ev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	v3 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(16001640)
		F___cxa_throw(m, v3, int32(16001652), int32(923))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__24stodERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPm(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v147 int64
	_ = v147
	var v152 int64
	_ = v152
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int64
	_ = v194
	var v200 int64
	_ = v200
	var v205 int64
	_ = v205
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v222 int64
	_ = v222
	var v232 int64
	_ = v232
	var v236 int32
	_ = v236
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v246 int64
	_ = v246
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v319 int64
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int64
	_ = v393
	var v395 int32
	_ = v395
	var v400 int64
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v433 int32
	_ = v433
	var v434 int64
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(1685025907)
	v20 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))) = uint8(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v3
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v25 < v3 {
		v28 = v24
	} else {
		v28 = l0
	}
	v29 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v31
	v34 = v14 + int32(12)
	v35 = m.G0
	v37 = v35 - int32(224)
	m.G0 = v37
	base.MemoryFill(m, v37+int32(24), v31, int32(136))
	v46 = int32(4)
	v47 = v37 + int32(160) | v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4))) = int32(65)
	v65 = v28 - v46
	for {
		v71 = v65 + int32(4)
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
		if v72 == int32(0) {
			v79 = int32(0)
		} else {
			v76 = F_wcschr(m, v72)
			mBase = m.M
			v79 = base.B2i32(v76 != int32(0))
		}
		if v79 != 0 {
			v65 = v71
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 4))) = v71
	v82 = v37 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 104, 8))) = int64(0)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 40, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 112, 8))) = base.I64_extend_i32_s(v87 - v88)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 100, 4))) = v92
	v104 = int32(1)
	F___floatscan(m, v37, v37+int32(24), v104, v104)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		v433 = int32(m.ExcTag)
		v434 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v14
		v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
		if v437 < int32(0) {
			v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			F___wrap_free(m, v441)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v433)
			m.ExcVals[0] = uint64(v434)
			m.ExcPending = 1
		}
		return float64(0)
	} else {
		v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8)))
		v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
		if v34 != 0 {
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 136, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
			v114 = v110 + (v111 - v112)
			if v114 != 0 {
				v118 = v71 + v114<<(uint(int32(2))%32)
			} else {
				v118 = v28
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v118
		} else {
		}
		v128 = m.G0
		v130 = v128 - int32(32)
		m.G0 = v130
		v133 = v108 & int64(281474976710655)
		v137 = int64(base.Ui64(v108)>>(uint(int64(48))%64)) & int64(32767)
		v138 = base.I32_wrap_i64(v137)
		if base.Ui32(v138-int32(15361)) <= base.Ui32(int32(2045)) {
			v147 = v133<<(uint(int64(4))%64) | int64(base.Ui64(v109)>>(uint(int64(60))%64))
			v152 = v109 & int64(1152921504606846975)
			if base.Ui64(int64(576460752303423489)) <= base.Ui64(v152) {
				v162 = v147 + int64(1)
			} else {
				if v152 != int64(576460752303423488) {
					v162 = v147
				} else {
					v162 = v147&int64(1) + v147
				}
			}
			v165 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v162))
			if base.Ui64(int64(4503599627370495)) < base.Ui64(v162) {
				v166 = int64(0)
			} else {
				v166 = v162
			}
			v239 = v166
			v246 = base.I64_extend_i32_u(v165) + base.I64_extend_i32_u(v138-int32(15360))
		} else {
			if v109|v133 == int64(0) {
				if base.Ui32(int32(17406)) < base.Ui32(v138) {
					v239 = int64(0)
					v246 = int64(2047)
				} else {
					v189 = base.B2i32(v137 == int64(0))
					if v137 == int64(0) {
						v190 = int32(15360)
					} else {
						v190 = int32(15361)
					}
					v191 = v190 - v138
					if int32(112) < v191 {
						v194 = int64(0)
						v239 = v194
						v246 = v194
					} else {
						if v137 == int64(0) {
							v200 = v133
						} else {
							v200 = v133 | int64(281474976710656)
						}
						F___ashlti3(m, v130+int32(16), v109, v200, int32(128)-v191)
						mBase = m.M
						F___lshrti3(m, v130, v109, v200, v191)
						mBase = m.M
						v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8)))
						v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
						v211 = v205<<(uint(int64(4))%64) | int64(base.Ui64(v208)>>(uint(int64(60))%64))
						v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8)))
						v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 8)))
						v222 = base.I64_extend_i32_u(base.B2i32(v138 != v190)&base.B2i32(v213|v214 != int64(0))) | v208&int64(1152921504606846975)
						if base.Ui64(int64(576460752303423489)) <= base.Ui64(v222) {
							v232 = v211 + int64(1)
						} else {
							if v222 != int64(576460752303423488) {
								v232 = v211
							} else {
								v232 = v211&int64(1) + v211
							}
						}
						v236 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v232))
						if base.Ui64(int64(4503599627370495)) < base.Ui64(v232) {
							v237 = v232 ^ int64(4503599627370496)
						} else {
							v237 = v232
						}
						v239 = v237
						v246 = base.I64_extend_i32_u(v236)
					}
				}
			} else {
				if v137 != int64(32767) {
					if base.Ui32(int32(17406)) < base.Ui32(v138) {
						v239 = int64(0)
						v246 = int64(2047)
					} else {
						v189 = base.B2i32(v137 == int64(0))
						if v137 == int64(0) {
							v190 = int32(15360)
						} else {
							v190 = int32(15361)
						}
						v191 = v190 - v138
						if int32(112) < v191 {
							v194 = int64(0)
							v239 = v194
							v246 = v194
						} else {
							if v137 == int64(0) {
								v200 = v133
							} else {
								v200 = v133 | int64(281474976710656)
							}
							F___ashlti3(m, v130+int32(16), v109, v200, int32(128)-v191)
							mBase = m.M
							F___lshrti3(m, v130, v109, v200, v191)
							mBase = m.M
							v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8)))
							v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8)))
							v211 = v205<<(uint(int64(4))%64) | int64(base.Ui64(v208)>>(uint(int64(60))%64))
							v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8)))
							v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 24, 8)))
							v222 = base.I64_extend_i32_u(base.B2i32(v138 != v190)&base.B2i32(v213|v214 != int64(0))) | v208&int64(1152921504606846975)
							if base.Ui64(int64(576460752303423489)) <= base.Ui64(v222) {
								v232 = v211 + int64(1)
							} else {
								if v222 != int64(576460752303423488) {
									v232 = v211
								} else {
									v232 = v211&int64(1) + v211
								}
							}
							v236 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v232))
							if base.Ui64(int64(4503599627370495)) < base.Ui64(v232) {
								v237 = v232 ^ int64(4503599627370496)
							} else {
								v237 = v232
							}
							v239 = v237
							v246 = base.I64_extend_i32_u(v236)
						}
					}
				} else {
					v239 = v133<<(uint(int64(4))%64) | int64(base.Ui64(v109)>>(uint(int64(60))%64)) | int64(2251799813685248)
					v246 = int64(2047)
				}
			}
		}
		m.G0 = v130 + int32(32)
		m.G0 = v37 + int32(224)
		v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v30
		if v260 == int32(68) {
			v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
			if v265 < int32(0) {
				v268 = v264
			} else {
				v268 = v265
			}
			v270 = v268 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v270) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v274 = m.ExcPending
				if v274 != 0 {
					v433 = int32(m.ExcTag)
					v434 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
					if v437 < int32(0) {
						v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						F___wrap_free(m, v441)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v433)
						m.ExcVals[0] = uint64(v434)
						m.ExcPending = 1
					}
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v270) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v270)
					v300 = v14 + int32(16)
					if v268 == int32(0) {
						v309 = v300
					} else {
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						if v265 < int32(0) {
							v306 = v303
						} else {
							v306 = v14
						}
						base.MemoryCopy(m, v300, v306, v268)
						v309 = v300
					}
					v310 = v268 + v309
					v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v312
					v314 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 14, 1))) = uint8(v314)
					v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(6))), 0, 8))) = v319
					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
					v324 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
					if v324 < int32(0) {
						v327 = v321
					} else {
						v327 = v14 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v327)
					mBase = m.M
					v329 = m.ExcPending
					if v329 != 0 {
						v330 = int32(m.ExcTag)
						v331 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v335 = v14 + int32(16)
						v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 11, 1))))
						if v336 < int32(0) {
							v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4)))
							v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
							F___wrap_free(m, v340)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v330)
							m.ExcVals[0] = uint64(v331)
							m.ExcPending = 1
						}
						v433 = int32(m.ExcTag)
						v434 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v437 < int32(0) {
							v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v441)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v433)
							m.ExcVals[0] = uint64(v434)
							m.ExcPending = 1
						}
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v289 = v270 | int32(7) + int32(1)
					v290 = F__Znwm(m, v289)
					mBase = m.M
					v291 = m.ExcPending
					if v291 != 0 {
						v433 = int32(m.ExcTag)
						v434 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v437 < int32(0) {
							v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v441)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v433)
							m.ExcVals[0] = uint64(v434)
							m.ExcPending = 1
						}
						return float64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v270
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v290
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v289 | int32(-2147483648)
						if v268 == int32(0) {
							v309 = v290
						} else {
							v300 = v290
							if v268 == int32(0) {
								v309 = v300
							} else {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								if v265 < int32(0) {
									v306 = v303
								} else {
									v306 = v14
								}
								base.MemoryCopy(m, v300, v306, v268)
								v309 = v300
							}
						}
						v310 = v268 + v309
						v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v312
						v314 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 14, 1))) = uint8(v314)
						v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(6))), 0, 8))) = v319
						v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v324 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v324 < int32(0) {
							v327 = v321
						} else {
							v327 = v14 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v327)
						mBase = m.M
						v329 = m.ExcPending
						if v329 != 0 {
							v330 = int32(m.ExcTag)
							v331 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v335 = v14 + int32(16)
							v336 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 11, 1))))
							if v336 < int32(0) {
								v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4)))
								v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
								F___wrap_free(m, v340)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v330)
								m.ExcVals[0] = uint64(v331)
								m.ExcPending = 1
							}
							v433 = int32(m.ExcTag)
							v434 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v437 < int32(0) {
								v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v441)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v433)
								m.ExcVals[0] = uint64(v434)
								m.ExcPending = 1
							}
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			if v343 != v28 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = (v343 - v28) >> (uint(int32(2)) % 32)
				} else {
				}
				v450 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
				if v450 < int32(0) {
					v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					F___wrap_free(m, v454)
					mBase = m.M
				} else {
				}
				m.G0 = v14 + int32(32)
				return base.F64_reinterpret_i64(v108&int64(-9223372036854775807-1) | v246<<(uint(int64(52))%64) | v239)
			} else {
				v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				v346 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
				if v346 < int32(0) {
					v349 = v345
				} else {
					v349 = v346
				}
				v351 = v349 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v351) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v355 = m.ExcPending
					if v355 != 0 {
						v433 = int32(m.ExcTag)
						v434 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
						if v437 < int32(0) {
							v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							F___wrap_free(m, v441)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v433)
							m.ExcVals[0] = uint64(v434)
							m.ExcPending = 1
						}
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v351) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v351)
						v381 = v14 + int32(16)
						if v349 == int32(0) {
							v390 = v381
						} else {
							v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							if v346 < int32(0) {
								v387 = v384
							} else {
								v387 = v14
							}
							base.MemoryCopy(m, v381, v387, v349)
							v390 = v381
						}
						v391 = v349 + v390
						v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8))) = v393
						v395 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 15, 1))) = uint8(v395)
						v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+int32(7))), 0, 8))) = v400
						v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v405 < int32(0) {
							v408 = v402
						} else {
							v408 = v14 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v408)
						mBase = m.M
						v410 = m.ExcPending
						if v410 != 0 {
							v411 = int32(m.ExcTag)
							v412 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v416 = v14 + int32(16)
							v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 11, 1))))
							if v417 < int32(0) {
								v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 8, 4)))
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
								F___wrap_free(m, v421)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v411)
								m.ExcVals[0] = uint64(v412)
								m.ExcPending = 1
							}
							v433 = int32(m.ExcTag)
							v434 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v437 < int32(0) {
								v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v441)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v433)
								m.ExcVals[0] = uint64(v434)
								m.ExcPending = 1
							}
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v370 = v351 | int32(7) + int32(1)
						v371 = F__Znwm(m, v370)
						mBase = m.M
						v372 = m.ExcPending
						if v372 != 0 {
							v433 = int32(m.ExcTag)
							v434 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
							if v437 < int32(0) {
								v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
								F___wrap_free(m, v441)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v433)
								m.ExcVals[0] = uint64(v434)
								m.ExcPending = 1
							}
							return float64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v351
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v371
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v370 | int32(-2147483648)
							if v349 == int32(0) {
								v390 = v371
							} else {
								v381 = v371
								if v349 == int32(0) {
									v390 = v381
								} else {
									v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									if v346 < int32(0) {
										v387 = v384
									} else {
										v387 = v14
									}
									base.MemoryCopy(m, v381, v387, v349)
									v390 = v381
								}
							}
							v391 = v349 + v390
							v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 8))) = v393
							v395 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 15, 1))) = uint8(v395)
							v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+int32(7))), 0, 8))) = v400
							v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
							v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
							if v405 < int32(0) {
								v408 = v402
							} else {
								v408 = v14 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v408)
							mBase = m.M
							v410 = m.ExcPending
							if v410 != 0 {
								v411 = int32(m.ExcTag)
								v412 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v416 = v14 + int32(16)
								v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 11, 1))))
								if v417 < int32(0) {
									v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 8, 4)))
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
									F___wrap_free(m, v421)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v411)
									m.ExcVals[0] = uint64(v412)
									m.ExcPending = 1
								}
								v433 = int32(m.ExcTag)
								v434 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v437 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
								if v437 < int32(0) {
									v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									F___wrap_free(m, v441)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v433)
									m.ExcVals[0] = uint64(v434)
									m.ExcPending = 1
								}
								return float64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__24stofERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPm(m *base.Module, l0 int32, l1 int32) float32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v106 int64
	_ = v106
	var v107 int64
	_ = v107
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v161 int64
	_ = v161
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v179 int64
	_ = v179
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v188 int32
	_ = v188
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int64
	_ = v281
	var v283 int32
	_ = v283
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int64
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int64
	_ = v362
	var v364 int32
	_ = v364
	var v369 int64
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int64
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v401 int32
	_ = v401
	var v402 int64
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(1718580339)
	v19 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v3
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v24 < v3 {
		v27 = v23
	} else {
		v27 = l0
	}
	v28 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(0)
	v33 = v13 + int32(12)
	v34 = m.G0
	v36 = v34 - int32(160)
	m.G0 = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 64, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = int32(-1)
	v43 = v36 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 8))) = int64(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 8))) = base.I64_extend_i32_s(v48 - v49)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = v53
	F___floatscan(m, v36, v36+int32(24), int32(0), int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		v401 = int32(m.ExcTag)
		v402 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
		if v405 < int32(0) {
			v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			F___wrap_free(m, v409)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v401)
			m.ExcVals[0] = uint64(v402)
			m.ExcPending = 1
		}
		return float32(0)
	} else {
		v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8)))
		v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
		if v33 != 0 {
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 136, 4)))
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v71 + (v27 + (v72 - v73))
		} else {
		}
		v85 = m.G0
		v87 = v85 - int32(32)
		m.G0 = v87
		v90 = v69 & int64(281474976710655)
		v94 = int64(base.Ui64(v69)>>(uint(int64(48))%64)) & int64(32767)
		v95 = base.I32_wrap_i64(v94)
		if base.Ui32(v95-int32(16257)) <= base.Ui32(int32(253)) {
			v102 = base.I32_wrap_i64(int64(base.Ui64(v90) >> (uint(int64(25)) % 64)))
			v106 = v69 & int64(33554431)
			v107 = int64(16777216)
			if v106 == v107 {
				v111 = base.B2i32(v70 == int64(0))
			} else {
				v111 = base.B2i32(base.Ui64(v106) < base.Ui64(v107))
			}
			if v111 == int32(0) {
				v124 = v102 + int32(1)
			} else {
				if v70|(v106^int64(16777216)) != int64(0) {
					v124 = v102
				} else {
					v124 = v102&int32(1) + v102
				}
			}
			v127 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v124))
			if base.Ui32(int32(8388607)) < base.Ui32(v124) {
				v128 = int32(0)
			} else {
				v128 = v124
			}
			if base.Ui32(int32(8388607)) < base.Ui32(v124) {
				v131 = int32(-16255)
			} else {
				v131 = int32(-16256)
			}
			v208 = v128
			v210 = v131 + v95
		} else {
			if v70|v90 == int64(0) {
				if base.Ui32(int32(16510)) < base.Ui32(v95) {
					v208 = int32(0)
					v210 = int32(255)
				} else {
					v150 = base.B2i32(v94 == int64(0))
					if v94 == int64(0) {
						v151 = int32(16256)
					} else {
						v151 = int32(16257)
					}
					v152 = v151 - v95
					if int32(112) < v152 {
						v155 = int32(0)
						v208 = v155
						v210 = v155
					} else {
						if v94 == int64(0) {
							v161 = v90
						} else {
							v161 = v90 | int64(281474976710656)
						}
						F___ashlti3(m, v87+int32(16), v70, v161, int32(128)-v152)
						mBase = m.M
						F___lshrti3(m, v87, v70, v161, v152)
						mBase = m.M
						v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8)))
						v169 = base.I32_wrap_i64(int64(base.Ui64(v166) >> (uint(int64(25)) % 64)))
						v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 8)))
						v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 8)))
						v175 = int64(0)
						v179 = v170 | base.I64_extend_i32_u(base.B2i32(v95 != v151)&base.B2i32(v172|v173 != v175))
						v183 = v166 & int64(33554431)
						v184 = int64(16777216)
						if v183 == v184 {
							v188 = base.B2i32(v179 == v175)
						} else {
							v188 = base.B2i32(base.Ui64(v183) < base.Ui64(v184))
						}
						if v188 == int32(0) {
							v201 = v169 + int32(1)
						} else {
							if v179|(v183^int64(16777216)) != int64(0) {
								v201 = v169
							} else {
								v201 = v169&int32(1) + v169
							}
						}
						v205 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v201))
						if base.Ui32(int32(8388607)) < base.Ui32(v201) {
							v206 = v201 ^ int32(8388608)
						} else {
							v206 = v201
						}
						v208 = v206
						v210 = v205
					}
				}
			} else {
				if v94 != int64(32767) {
					if base.Ui32(int32(16510)) < base.Ui32(v95) {
						v208 = int32(0)
						v210 = int32(255)
					} else {
						v150 = base.B2i32(v94 == int64(0))
						if v94 == int64(0) {
							v151 = int32(16256)
						} else {
							v151 = int32(16257)
						}
						v152 = v151 - v95
						if int32(112) < v152 {
							v155 = int32(0)
							v208 = v155
							v210 = v155
						} else {
							if v94 == int64(0) {
								v161 = v90
							} else {
								v161 = v90 | int64(281474976710656)
							}
							F___ashlti3(m, v87+int32(16), v70, v161, int32(128)-v152)
							mBase = m.M
							F___lshrti3(m, v87, v70, v161, v152)
							mBase = m.M
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8)))
							v169 = base.I32_wrap_i64(int64(base.Ui64(v166) >> (uint(int64(25)) % 64)))
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 8)))
							v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 8)))
							v175 = int64(0)
							v179 = v170 | base.I64_extend_i32_u(base.B2i32(v95 != v151)&base.B2i32(v172|v173 != v175))
							v183 = v166 & int64(33554431)
							v184 = int64(16777216)
							if v183 == v184 {
								v188 = base.B2i32(v179 == v175)
							} else {
								v188 = base.B2i32(base.Ui64(v183) < base.Ui64(v184))
							}
							if v188 == int32(0) {
								v201 = v169 + int32(1)
							} else {
								if v179|(v183^int64(16777216)) != int64(0) {
									v201 = v169
								} else {
									v201 = v169&int32(1) + v169
								}
							}
							v205 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v201))
							if base.Ui32(int32(8388607)) < base.Ui32(v201) {
								v206 = v201 ^ int32(8388608)
							} else {
								v206 = v201
							}
							v208 = v206
							v210 = v205
						}
					}
				} else {
					v208 = base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(25))%64))) | int32(4194304)
					v210 = int32(255)
				}
			}
		}
		m.G0 = v87 + int32(32)
		m.G0 = v36 + int32(160)
		v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v29
		if v229 == int32(68) {
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v234 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
			if v234 < int32(0) {
				v237 = v233
			} else {
				v237 = v234
			}
			v239 = v237 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v239) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v243 = m.ExcPending
				if v243 != 0 {
					v401 = int32(m.ExcTag)
					v402 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
					if v405 < int32(0) {
						v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						F___wrap_free(m, v409)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v401)
						m.ExcVals[0] = uint64(v402)
						m.ExcPending = 1
					}
					return float32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v239) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v239)
					v269 = v13 + int32(16)
					if v237 == int32(0) {
						v278 = v269
					} else {
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						if v234 < int32(0) {
							v275 = v272
						} else {
							v275 = v13
						}
						base.MemoryCopy(m, v269, v275, v237)
						v278 = v269
					}
					v279 = v237 + v278
					v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 8))) = v281
					v283 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 14, 1))) = uint8(v283)
					v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(6))), 0, 8))) = v288
					v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
					v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
					if v293 < int32(0) {
						v296 = v290
					} else {
						v296 = v13 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v296)
					mBase = m.M
					v298 = m.ExcPending
					if v298 != 0 {
						v299 = int32(m.ExcTag)
						v300 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v304 = v13 + int32(16)
						v305 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 11, 1))))
						if v305 < int32(0) {
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4)))
							v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
							F___wrap_free(m, v309)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v299)
							m.ExcVals[0] = uint64(v300)
							m.ExcPending = 1
						}
						v401 = int32(m.ExcTag)
						v402 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v405 < int32(0) {
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v409)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v401)
							m.ExcVals[0] = uint64(v402)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v258 = v239 | int32(7) + int32(1)
					v259 = F__Znwm(m, v258)
					mBase = m.M
					v260 = m.ExcPending
					if v260 != 0 {
						v401 = int32(m.ExcTag)
						v402 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v405 < int32(0) {
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v409)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v401)
							m.ExcVals[0] = uint64(v402)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v239
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v259
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v258 | int32(-2147483648)
						if v237 == int32(0) {
							v278 = v259
						} else {
							v269 = v259
							if v237 == int32(0) {
								v278 = v269
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								if v234 < int32(0) {
									v275 = v272
								} else {
									v275 = v13
								}
								base.MemoryCopy(m, v269, v275, v237)
								v278 = v269
							}
						}
						v279 = v237 + v278
						v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 8))) = v281
						v283 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 14, 1))) = uint8(v283)
						v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(6))), 0, 8))) = v288
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v293 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v293 < int32(0) {
							v296 = v290
						} else {
							v296 = v13 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v296)
						mBase = m.M
						v298 = m.ExcPending
						if v298 != 0 {
							v299 = int32(m.ExcTag)
							v300 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v304 = v13 + int32(16)
							v305 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 11, 1))))
							if v305 < int32(0) {
								v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 8, 4)))
								v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
								F___wrap_free(m, v309)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v299)
								m.ExcVals[0] = uint64(v300)
								m.ExcPending = 1
							}
							v401 = int32(m.ExcTag)
							v402 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v405 < int32(0) {
								v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v409)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v401)
								m.ExcVals[0] = uint64(v402)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v312 != v27 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v312 - v27
				} else {
				}
				v416 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v416 < int32(0) {
					v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					F___wrap_free(m, v420)
					mBase = m.M
				} else {
				}
				m.G0 = v13 + int32(32)
				return base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v69)>>(uint(int64(32))%64)))&int32(-2147483648) | v210<<(uint(int32(23))%32) | v208)
			} else {
				v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v315 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v315 < int32(0) {
					v318 = v314
				} else {
					v318 = v315
				}
				v320 = v318 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v320) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v324 = m.ExcPending
					if v324 != 0 {
						v401 = int32(m.ExcTag)
						v402 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v405 < int32(0) {
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v409)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v401)
							m.ExcVals[0] = uint64(v402)
							m.ExcPending = 1
						}
						return float32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v320) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v320)
						v350 = v13 + int32(16)
						if v318 == int32(0) {
							v359 = v350
						} else {
							v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							if v315 < int32(0) {
								v356 = v353
							} else {
								v356 = v13
							}
							base.MemoryCopy(m, v350, v356, v318)
							v359 = v350
						}
						v360 = v318 + v359
						v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 8))) = v362
						v364 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 15, 1))) = uint8(v364)
						v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(7))), 0, 8))) = v369
						v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v374 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v374 < int32(0) {
							v377 = v371
						} else {
							v377 = v13 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v377)
						mBase = m.M
						v379 = m.ExcPending
						if v379 != 0 {
							v380 = int32(m.ExcTag)
							v381 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v385 = v13 + int32(16)
							v386 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 11, 1))))
							if v386 < int32(0) {
								v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 8, 4)))
								v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
								F___wrap_free(m, v390)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v380)
								m.ExcVals[0] = uint64(v381)
								m.ExcPending = 1
							}
							v401 = int32(m.ExcTag)
							v402 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v405 < int32(0) {
								v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v409)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v401)
								m.ExcVals[0] = uint64(v402)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v339 = v320 | int32(7) + int32(1)
						v340 = F__Znwm(m, v339)
						mBase = m.M
						v341 = m.ExcPending
						if v341 != 0 {
							v401 = int32(m.ExcTag)
							v402 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v405 < int32(0) {
								v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v409)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v401)
								m.ExcVals[0] = uint64(v402)
								m.ExcPending = 1
							}
							return float32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v320
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v340
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v339 | int32(-2147483648)
							if v318 == int32(0) {
								v359 = v340
							} else {
								v350 = v340
								if v318 == int32(0) {
									v359 = v350
								} else {
									v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									if v315 < int32(0) {
										v356 = v353
									} else {
										v356 = v13
									}
									base.MemoryCopy(m, v350, v356, v318)
									v359 = v350
								}
							}
							v360 = v318 + v359
							v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 8))) = v362
							v364 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 15, 1))) = uint8(v364)
							v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360+int32(7))), 0, 8))) = v369
							v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							v374 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
							if v374 < int32(0) {
								v377 = v371
							} else {
								v377 = v13 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v377)
							mBase = m.M
							v379 = m.ExcPending
							if v379 != 0 {
								v380 = int32(m.ExcTag)
								v381 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v385 = v13 + int32(16)
								v386 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 11, 1))))
								if v386 < int32(0) {
									v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 8, 4)))
									v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
									F___wrap_free(m, v390)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v380)
									m.ExcVals[0] = uint64(v381)
									m.ExcPending = 1
								}
								v401 = int32(m.ExcTag)
								v402 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v405 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
								if v405 < int32(0) {
									v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									F___wrap_free(m, v409)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v401)
									m.ExcVals[0] = uint64(v402)
									m.ExcPending = 1
								}
								return float32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__25ctypeIcEC1EPKmbm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3 - int32(1)
	if l1 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(16502304)
	} else {
	}
	return l0
}
func F__ZNSt3__25ctypeIcED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 == int32(0) {
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v8&int32(1) == int32(0) {
		} else {
			F___wrap_free(m, v5)
			mBase = m.M
		}
	}
	if l0 == int32(0) {
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v17 == int32(0) {
		} else {
			v21 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v24 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v21))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZNSt3__25ctypeIcED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16502260)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 == int32(0) {
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v8&int32(1) == int32(0) {
		} else {
			if v5 == int32(0) {
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v16 == int32(0) {
				} else {
					v20 = F_malloc_usable_size(m, v5)
					mBase = m.M
					v23 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v20))
				}
			}
			F_dlfree(m, v5)
			mBase = m.M
		}
	}
	return l0
}
func F__ZNSt3__25dequeI15trx_purge_rec_tNS_9allocatorIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = (v8 - v9) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v12) {
		v16 = v9
		for {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			if v20 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v20)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v20)
			mBase = m.M
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v35 = v33 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v39 = int32(2)
			v40 = (v37 - v35) >> (uint(v39) % 32)
			if base.Ui32(v39) < base.Ui32(v40) {
				v16 = v35
				continue
			} else {
				break
			}
			break
		}
		v44 = v35
		v45 = v37
		v46 = v40
	} else {
		v44 = v9
		v45 = v8
		v46 = v12
	}
	switch v46 - int32(1) {
	case 0:
		v52 = int32(128)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	case 1:
		v52 = int32(256)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	default:
	}
	if v44 == v45 {
	} else {
		v57 = v44
		for {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
			if v61 == int32(0) {
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v65 == int32(0) {
				} else {
					v69 = F_malloc_usable_size(m, v61)
					mBase = m.M
					v72 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v69))
				}
			}
			F_dlfree(m, v61)
			mBase = m.M
			v75 = v57 + int32(4)
			if v75 != v45 {
				v57 = v75
				continue
			} else {
				break
			}
			break
		}
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v77 == v78 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v78 + (v77-v78+int32(3))&int32(-4)
		}
	}
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v92 != 0 {
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v92 == int32(0) {
		} else {
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v97 == int32(0) {
			} else {
				v101 = F_malloc_usable_size(m, v92)
				mBase = m.M
				v104 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v101))
			}
		}
		F_dlfree(m, v92)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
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
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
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
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v207 int32
	_ = v207
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v284 int32
	_ = v284
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int64
	_ = v355
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460, v460__h uint64
	_, _ = v460, v460__h
	var v463 int32
	_ = v463
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v490 int64
	_ = v490
	var v493 int32
	_ = v493
	var v514 int32
	_ = v514
	var v515 int64
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v580, v580__h uint64
	_, _ = v580, v580__h
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v667 int64
	_ = v667
	var v673 int32
	_ = v673
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	v3 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = base.B2i32(v23 == v24)
	v26 = l1 + v25
	v33 = int32(base.Ui32(v26)>>(uint(int32(12))%32)) + base.B2i32(v26&int32(4095) != v3)
	v35 = v23 - v24
	if v23 == v24 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v40 = v3
	goto L3
L2:
	;
	v40 = v35<<(uint(int32(10))%32) - int32(1)
	goto L3
L3:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v46 = int32(base.Ui32(v40-(v41+v42)) >> (uint(int32(12)) % 32))
	if base.Ui32(v33) < base.Ui32(v46) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v48 = v33
	goto L6
L5:
	;
	v48 = v46
	goto L6
L6:
	;
	if base.Ui32(v33) <= base.Ui32(v46) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	m.G0 = v21 + int32(32)
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v48<<(uint(int32(12))%32) + v41
	if v48 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v84 = v33 - v48
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = v85 - v86
	v88 = int32(2)
	v91 = v35 >> (uint(v88) % 32)
	if base.Ui32(v84) <= base.Ui32(v87>>(uint(v88)%32)-v91) {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	v62 = v48
	goto L12
L12:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v76 = v74 - int32(4)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v77
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, l0, v21)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L7
L14:
	;
	return
L15:
	;
	v83 = v62 - int32(1)
	if v83 != 0 {
		v62 = v83
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	if v84 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = l0
	v236 = v87 >> (uint(int32(1)) % 32)
	v237 = v84 + v91
	if base.Ui32(v237) < base.Ui32(v236) {
		goto L46
	} else {
		goto L47
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v186 + v183<<(uint(int32(12))%32)
	if v183 == int32(0) {
		goto L7
	} else {
		goto L40
	}
L21:
	;
	v95 = v33
	v96 = v24
	v101 = v84
	goto L24
L22:
	;
	v168 = v41
	goto L23
L23:
	;
	v183 = v48
	v186 = v168
	goto L20
L24:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v112 == v96 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v168 = v158
	goto L23
L26:
	;
	v117 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v144 = F__Znwm(m, int32(4096))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L14
	} else {
		goto L34
	}
L29:
	;
	v134 = F__Znwm(m, int32(4096))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L14
	} else {
		goto L31
	}
L30:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v183 = v95
	v186 = v142
	goto L20
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v134
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, l0, v21)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L14
	} else {
		goto L32
	}
L32:
	;
	v140 = v117 + int32(1)
	if v101 != v140 {
		v117 = v140
		goto L29
	} else {
		goto L33
	}
L33:
	;
	goto L30
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v144
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, l0, v21)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v152-v153 == int32(4) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v157 = int32(4095)
	goto L38
L37:
	;
	v157 = int32(4096)
	goto L38
L38:
	;
	v158 = v149 + v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v158
	v160 = int32(1)
	v163 = v101 - v160
	if v163 != 0 {
		v95 = v95 - v160
		v96 = v153
		v101 = v163
		goto L24
	} else {
		goto L39
	}
L39:
	;
	goto L25
L40:
	;
	v207 = v183
	goto L41
L41:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v226 = v224 - int32(4)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v227
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, l0, v21)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L14
	} else {
		goto L43
	}
L42:
	;
	goto L7
L43:
	;
	v233 = v207 - int32(1)
	if v233 != 0 {
		v207 = v233
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L14
	} else {
		goto L151
	}
L46:
	;
	v239 = v236
	goto L48
L47:
	;
	v239 = v237
	goto L48
L48:
	;
	if v239 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v239) {
		goto L45
	} else {
		goto L52
	}
L50:
	;
	v247 = int32(0)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v247 + v239<<(uint(int32(2))%32)
	v260 = v247
	v265 = v84
	goto L54
L52:
	;
	v244 = F__Znwm(m, v239<<(uint(int32(2))%32))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L14
	} else {
		goto L53
	}
L53:
	;
	v247 = v244
	goto L51
L54:
	;
	goto L58
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4))) = v310
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v690 = v688 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v690
	v260 = v690
	v265 = v265 - int32(1)
	goto L54
L57:
	;
	v537 = v347 + v340&int32(-4)
	if v260 == v314 {
		v637 = v537
		goto L133
	} else {
		goto L134
	}
L58:
	;
	if v265 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v514 = int32(m.ExcTag)
	v515 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v520 != v521 {
		goto L127
	} else {
		goto L128
	}
L61:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v438 = v435
	goto L112
L62:
	;
	v284 = v48
	goto L65
L63:
	;
	goto L64
L64:
	;
	goto L69
L65:
	;
	if v284 == int32(0) {
		goto L61
	} else {
		goto L67
	}
L67:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, v21, v298-int32(4))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v303 - int32(4)
	v284 = v284 - int32(1)
	goto L65
L69:
	;
	v310 = F__Znwm(m, int32(4096))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v354 = int32(m.ExcTag)
	v355 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v354 == int32(1) {
		goto L90
	} else {
		goto L91
	}
L72:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v312 != v260 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v673 = v260
	goto L56
L74:
	;
	goto L75
L75:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if base.Ui32(v315) < base.Ui32(v314) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v317 = v260 - v314
	v319 = int32(2)
	v324 = base.I32_div_s((v314-v315)>>(uint(v319)%32)+int32(1), int32(-2))
	v327 = v314 + v324<<(uint(v319)%32)
	if v260 == v314 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v335 = int32(1)
	if v260 == v315 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v327
	v333 = v327 + v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v333
	v673 = v333
	goto L56
L80:
	;
	if v317 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	base.MemoryCopy(m, v327, v314, v317)
	goto L79
L82:
	;
	v340 = v335
	goto L84
L83:
	;
	v340 = (v260 - v315) >> (uint(v335) % 32)
	goto L84
L84:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v340) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L71
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	v346 = v340 << (uint(int32(2)) % 32)
	v347 = F__Znwm(m, v346)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L71
	} else {
		goto L89
	}
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	goto L57
L90:
	;
	m.G0 = v21
	v361 = F___cxa_begin_catch(m, int32(v355))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L60
	} else {
		goto L92
	}
L91:
	;
	m.ExcPending = 1
	goto L60
L92:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v363 != v364 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v366 = v363
	goto L96
L94:
	;
	goto L95
L95:
	;
	goto L103
L96:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	if v384 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L95
L98:
	;
	v398 = v366 + int32(4)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v398 != v399 {
		v366 = v398
		goto L96
	} else {
		goto L102
	}
L99:
	;
	F_dlfree(m, v384)
	mBase = m.M
	goto L98
L100:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v388 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v392 = F_malloc_usable_size(m, v384)
	mBase = m.M
	v395 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v392))
	goto L99
L102:
	;
	goto L97
L103:
	;
	F___cxa_rethrow(m)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v421 = int32(m.ExcTag)
	v422 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	goto L107
L106:
	;
	goto L104
L107:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	{
		m.ExcTag = uint32(v421)
		m.ExcVals[0] = uint64(v422)
		m.ExcPending = 1
	}
	goto L60
L109:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L60
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v454 == v438 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v459 = int32(0)
	base.Simd_p_fx0(m, v21, l0)
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v33<<(uint(int32(12))%32) - v25 + v463
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v454
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v458
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v457
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v456
	if v438 != v458 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, v21, v438)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L60
	} else {
		goto L125
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v454 + (v458-v438+int32(3))&int32(-4)
	goto L119
L118:
	;
	goto L119
L119:
	;
	if v457 == int32(0) {
		goto L7
	} else {
		goto L120
	}
L120:
	;
	if v457 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L7
L122:
	;
	F_dlfree(m, v457)
	mBase = m.M
	goto L121
L123:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v483 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v487 = F_malloc_usable_size(m, v457)
	mBase = m.M
	v490 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v487))
	goto L122
L125:
	;
	v438 = v438 + int32(4)
	goto L112
L126:
	;
	{
		m.ExcTag = uint32(v514)
		m.ExcVals[0] = uint64(v515)
		m.ExcPending = 1
	}
	goto L14
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v521 + (v520-v521+int32(3))&int32(-4)
	goto L129
L128:
	;
	goto L129
L129:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v530 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	F___wrap_free(m, v530)
	mBase = m.M
	goto L132
L131:
	;
	goto L132
L132:
	;
	goto L126
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v346 + v347
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v347
	if v315 == int32(0) {
		v673 = v637
		goto L56
	} else {
		goto L146
	}
L134:
	;
	v539 = v260 - v314
	v540 = v537 + v539
	v542 = v539 - int32(4)
	if base.Ui32(v542) < base.Ui32(int32(12)) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v609 = v591
	v610 = v592
	goto L143
L136:
	;
	v591 = v314
	v592 = v537
	goto L135
L137:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v314-(v340&int32(1073741820)+v347)) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v551 = int32(2)
	v554 = int32(base.Ui32(v542)>>(uint(v551)%32)) + int32(1)
	v556 = v554 & int32(2147483644)
	v558 = v556 << (uint(v551) % 32)
	v566 = v314
	v569 = v537
	v575 = v556
	goto L139
L139:
	;
	v579 = int32(0)
	base.Simd_p_fx0(m, v566, v569)
	v583 = int32(16)
	v588 = v575 - int32(4)
	if v588 != 0 {
		v566 = v566 + v583
		v569 = v569 + v583
		v575 = v588
		goto L139
	} else {
		goto L141
	}
L140:
	;
	if v556 == v554 {
		v637 = v540
		goto L133
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	v591 = v314 + v558
	v592 = v558 + v537
	goto L135
L143:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4))) = v626
	v628 = int32(4)
	v631 = v610 + v628
	if v631 != v540 {
		v609 = v609 + v628
		v610 = v631
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v637 = v540
	goto L133
L145:
	;
	goto L144
L146:
	;
	if v315 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v673 = v637
	goto L56
L148:
	;
	F_dlfree(m, v315)
	mBase = m.M
	goto L147
L149:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v660 == int32(0) {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v664 = F_malloc_usable_size(m, v315)
	mBase = m.M
	v667 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v664))
	goto L148
L151:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module) {
	var v3 int32
	_ = v3
	F__ZNSt3__220__throw_length_errorB8ne200100EPKc(m, int32(8519687))
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int64
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int64
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(l3) <= base.Ui32((v11-v12)>>(uint(int32(3))%32)) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v18 = v17 - v12
		if base.Ui32(v18>>(uint(int32(3))%32)) < base.Ui32(l3) {
			v22 = l1 + v18
			if v12 == v17 {
				v26 = v17
			} else {
				if v18 != 0 {
					base.MemoryCopy(m, v12, l1, v18)
				} else {
				}
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v26 = v25
			}
			if l2 == v22 {
				v229 = v26
			} else {
				v29 = l1 + v17
				v32 = l2 + v12 - v29 - int32(8)
				if base.Ui32(v32) < base.Ui32(int32(72)) {
					v202 = v26
					v203 = v22
					v212 = v202
					v213 = v203
					for {
						v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v219
						v221 = int32(8)
						v222 = v212 + v221
						v224 = v213 + v221
						if v224 != l2 {
							v212 = v222
							v213 = v224
							continue
						} else {
							break
						}
						break
					}
					v229 = v222
				} else {
					if base.Ui32(int32(-16)) < base.Ui32(v29-(v12+v26)) {
						v202 = v26
						v203 = v22
						v212 = v202
						v213 = v203
						for {
							v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v219
							v221 = int32(8)
							v222 = v212 + v221
							v224 = v213 + v221
							if v224 != l2 {
								v212 = v222
								v213 = v224
								continue
							} else {
								break
							}
							break
						}
						v229 = v222
					} else {
						v39 = int32(3)
						v42 = int32(base.Ui32(v32)>>(uint(v39)%32)) + int32(1)
						v44 = v42 & int32(1073741822)
						v46 = v44 << (uint(v39) % 32)
						v47 = v26 + v46
						v50 = v26
						v54 = v22
						v56 = v44
						for {
							v59 = int32(0)
							base.Simd_p_fx0(m, v54, v50)
							v63 = int32(16)
							v68 = v56 - int32(2)
							if v68 != 0 {
								v50 = v50 + v63
								v54 = v54 + v63
								v56 = v68
								continue
							} else {
								break
							}
							break
						}
						if v44 == v42 {
							v229 = v47
						} else {
							v202 = v47
							v203 = v46 + v22
							v212 = v202
							v213 = v203
							for {
								v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v219
								v221 = int32(8)
								v222 = v212 + v221
								v224 = v213 + v221
								if v224 != l2 {
									v212 = v222
									v213 = v224
									continue
								} else {
									break
								}
								break
							}
							v229 = v222
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v26 + (v229 - v26)
			return
		} else {
			v70 = l2 - l1
			if l1 == l2 {
			} else {
				if v70 == int32(0) {
				} else {
					base.MemoryCopy(m, v12, l1, v70)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v70 + v12
			return
		}
	} else {
		if v12 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v12
			if v12 == int32(0) {
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v81 == int32(0) {
				} else {
					v85 = F_malloc_usable_size(m, v12)
					mBase = m.M
					v88 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v85))
				}
			}
			F_dlfree(m, v12)
			mBase = m.M
			v90 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v90
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			v95 = v90
		} else {
			v95 = v11
		}
		if base.Ui32(int32(536870912)) <= base.Ui32(l3) {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v160 = m.ExcPending
			if v160 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v100 = v95 >> (uint(int32(2)) % 32)
			if base.Ui32(l3) < base.Ui32(v100) {
				v102 = v100
			} else {
				v102 = l3
			}
			if base.Ui32(int32(2147483640)) <= base.Ui32(v95) {
				v105 = int32(536870911)
			} else {
				v105 = v102
			}
			if base.Ui32(int32(536870912)) <= base.Ui32(v105) {
				F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v160 = m.ExcPending
				if v160 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v108 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v105)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v108
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v108 + v105<<(uint(int32(3))%32)
					if l1 == l2 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v108
						return
					} else {
						v120 = l2 - l1 - int32(8)
						if base.Ui32(v120) < base.Ui32(int32(40)) {
							v164 = v108
							v165 = l1
							v174 = v164
							v175 = v165
							for {
								v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8))) = v181
								v183 = int32(8)
								v184 = v174 + v183
								v186 = v175 + v183
								if v186 != l2 {
									v174 = v184
									v175 = v186
									continue
								} else {
									break
								}
								break
							}
							v191 = v184
						} else {
							if base.Ui32(int32(-16)) < base.Ui32(l1-v108) {
								v164 = v108
								v165 = l1
								v174 = v164
								v175 = v165
								for {
									v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8))) = v181
									v183 = int32(8)
									v184 = v174 + v183
									v186 = v175 + v183
									if v186 != l2 {
										v174 = v184
										v175 = v186
										continue
									} else {
										break
									}
									break
								}
								v191 = v184
							} else {
								v126 = int32(3)
								v129 = int32(base.Ui32(v120)>>(uint(v126)%32)) + int32(1)
								v131 = v129 & int32(1073741822)
								v133 = v131 << (uint(v126) % 32)
								v134 = v108 + v133
								v137 = l1
								v141 = v108
								v143 = v131
								for {
									v146 = int32(0)
									base.Simd_p_fx0(m, v137, v141)
									v150 = int32(16)
									v155 = v143 - int32(2)
									if v155 != 0 {
										v137 = v137 + v150
										v141 = v141 + v150
										v143 = v155
										continue
									} else {
										break
									}
									break
								}
								if v131 == v129 {
									v191 = v134
								} else {
									v164 = v134
									v165 = l1 + v133
									v174 = v164
									v175 = v165
									for {
										v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8))) = v181
										v183 = int32(8)
										v184 = v174 + v183
										v186 = v175 + v183
										if v186 != l2 {
											v174 = v184
											v175 = v186
											continue
										} else {
											break
										}
										break
									}
									v191 = v184
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v191
						return
					}
				}
			}
		}
	}
}
func F__ZNSt3__27promiseIvE10get_futureEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v3 == int32(0) {
		F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(3))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v9 = F__ZNSt3__26futureIvEC2EPNS_17__assoc_sub_stateE(m, l0, v3)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNSt3__27promiseIvED2Ev(m *base.Module, l0 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 == int32(0) {
		m.G0 = v8 + int32(32)
		return l0
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))))
		if v13&int32(1) != 0 {
			v197 = v10
			v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
			if v200 != 0 {
				m.G0 = v8 + int32(32)
				return l0
			} else {
				v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
				m.T0[v202].(func(*base.Module, int32))(m, v197)
				mBase = m.M
				v204 = m.ExcPending
				if v204 != 0 {
					return int32(0)
				} else {
					m.G0 = v8 + int32(32)
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(0)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v21 = F__ZNSt13exception_ptrD2Ev(m, v8+int32(28))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v18 != 0 {
					v197 = v25
					v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
					if v200 != 0 {
						m.G0 = v8 + int32(32)
						return l0
					} else {
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
						v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
						m.T0[v202].(func(*base.Module, int32))(m, v197)
						mBase = m.M
						v204 = m.ExcPending
						if v204 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(32)
							return l0
						}
					}
				} else {
					v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v25, int32(4), 4)))))
					if v27 <= int32(0) {
						v197 = v25
						v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
						if v200 != 0 {
							m.G0 = v8 + int32(32)
							return l0
						} else {
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
							m.T0[v202].(func(*base.Module, int32))(m, v197)
							mBase = m.M
							v204 = m.ExcPending
							if v204 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(32)
								return l0
							}
						}
					} else {
						v32 = m.G0
						v34 = v32 - int32(32)
						m.G0 = v34
						v38 = base.AtomicLoad32_8u(m, int32(18892880), int32(0))
						if v38&int32(1) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18128880)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = int32(4)
							F__ZNKSt3__215error_condition7messageEv(m, v34+int32(20), v34+int32(8))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v61 = F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v8+int32(8), v34+int32(20))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									v63 = int32(m.ExcTag)
									v64 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v34
									v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
									if v67 < int32(0) {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
										if v71 == int32(0) {
										} else {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v75 == int32(0) {
											} else {
												v79 = F_malloc_usable_size(m, v71)
												mBase = m.M
												v82 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v79))
											}
										}
										F_dlfree(m, v71)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v63)
										m.ExcVals[0] = uint64(v64)
										m.ExcPending = 1
									}
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v173 = m.ExcPending
									if v173 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
									if v85 < int32(0) {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
										if v89 == int32(0) {
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v93 == int32(0) {
											} else {
												v97 = F_malloc_usable_size(m, v89)
												mBase = m.M
												v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
											}
										}
										F_dlfree(m, v89)
										mBase = m.M
									} else {
									}
									v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8))) = v102
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8965444)
									m.G0 = v34 + int32(32)
									v110 = F___cxa_allocate_exception(m, int32(16))
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v114 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(36))), 0, 4))) = v114
										v123 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(72))), 0, 4))) = v123
										v127 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128724), int32(0), 4)))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(24))), 0, 4))) = int32(62)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(32))), 0, 8))) = int64(4849336966747728640)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(76))), 0, 4))) = int32(105)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(80))), 0, 4))) = int32(8965456)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(68))), 0, 4))) = v127
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8963400)
										v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v147
										v153 = base.AtomicRmwAdd32(m, v147-int32(4), int32(0), int32(1))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8965444)
										v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8))) = v156
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v110
										F___cxa_increment_exception_refcount(m, v110)
										mBase = m.M
										F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m, v25, v8+int32(24))
										mBase = m.M
										v165 = m.ExcPending
										if v165 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v176 = F__ZNSt13exception_ptrD2Ev(m, v8+int32(24))
											mBase = m.M
											v177 = m.ExcPending
											if v177 != 0 {
												return int32(0)
											} else {
												v178 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8963400)
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
												v186 = base.AtomicRmwAdd32(m, v181-int32(4), v178, int32(-1))
												if v186-int32(1) < v178 {
													F___wrap_free(m, v181-int32(12))
													mBase = m.M
												} else {
												}
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v197 = v194
												v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
												if v200 != 0 {
													m.G0 = v8 + int32(32)
													return l0
												} else {
													v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
													v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
													m.T0[v202].(func(*base.Module, int32))(m, v197)
													mBase = m.M
													v204 = m.ExcPending
													if v204 != 0 {
														return int32(0)
													} else {
														m.G0 = v8 + int32(32)
														return l0
													}
												}
											}
										}
									}
								}
							}
						} else {
							v42 = F___cxa_guard_acquire(m, int32(18892880))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v42 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18128880)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = int32(4)
									F__ZNKSt3__215error_condition7messageEv(m, v34+int32(20), v34+int32(8))
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v61 = F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v8+int32(8), v34+int32(20))
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											v63 = int32(m.ExcTag)
											v64 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v34
											v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
											if v67 < int32(0) {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
												if v71 == int32(0) {
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v75 == int32(0) {
													} else {
														v79 = F_malloc_usable_size(m, v71)
														mBase = m.M
														v82 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v79))
													}
												}
												F_dlfree(m, v71)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v63)
												m.ExcVals[0] = uint64(v64)
												m.ExcPending = 1
											}
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
											if v85 < int32(0) {
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
												if v89 == int32(0) {
												} else {
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v93 == int32(0) {
													} else {
														v97 = F_malloc_usable_size(m, v89)
														mBase = m.M
														v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
													}
												}
												F_dlfree(m, v89)
												mBase = m.M
											} else {
											}
											v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8))) = v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8965444)
											m.G0 = v34 + int32(32)
											v110 = F___cxa_allocate_exception(m, int32(16))
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v114 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(36))), 0, 4))) = v114
												v123 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(72))), 0, 4))) = v123
												v127 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128724), int32(0), 4)))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(24))), 0, 4))) = int32(62)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(32))), 0, 8))) = int64(4849336966747728640)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(76))), 0, 4))) = int32(105)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(80))), 0, 4))) = int32(8965456)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(68))), 0, 4))) = v127
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8963400)
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v147
												v153 = base.AtomicRmwAdd32(m, v147-int32(4), int32(0), int32(1))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8965444)
												v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8))) = v156
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v110
												F___cxa_increment_exception_refcount(m, v110)
												mBase = m.M
												F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m, v25, v8+int32(24))
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													m.ExcPending = 0
													m.G0 = v8
													F__ZSt9terminatev(m)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v176 = F__ZNSt13exception_ptrD2Ev(m, v8+int32(24))
													mBase = m.M
													v177 = m.ExcPending
													if v177 != 0 {
														return int32(0)
													} else {
														v178 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8963400)
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
														v186 = base.AtomicRmwAdd32(m, v181-int32(4), v178, int32(-1))
														if v186-int32(1) < v178 {
															F___wrap_free(m, v181-int32(12))
															mBase = m.M
														} else {
														}
														v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v197 = v194
														v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
														if v200 != 0 {
															m.G0 = v8 + int32(32)
															return l0
														} else {
															v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
															v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
															m.T0[v202].(func(*base.Module, int32))(m, v197)
															mBase = m.M
															v204 = m.ExcPending
															if v204 != 0 {
																return int32(0)
															} else {
																m.G0 = v8 + int32(32)
																return l0
															}
														}
													}
												}
											}
										}
									}
								} else {
									F___cxa_guard_release(m, int32(18892880))
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = int32(18128880)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = int32(4)
										F__ZNKSt3__215error_condition7messageEv(m, v34+int32(20), v34+int32(8))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v61 = F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v8+int32(8), v34+int32(20))
											mBase = m.M
											v62 = m.ExcPending
											if v62 != 0 {
												v63 = int32(m.ExcTag)
												v64 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v34
												v67 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
												if v67 < int32(0) {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
													if v71 == int32(0) {
													} else {
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v75 == int32(0) {
														} else {
															v79 = F_malloc_usable_size(m, v71)
															mBase = m.M
															v82 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v79))
														}
													}
													F_dlfree(m, v71)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v63)
													m.ExcVals[0] = uint64(v64)
													m.ExcPending = 1
												}
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 31, 1))))
												if v85 < int32(0) {
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
													if v89 == int32(0) {
													} else {
														v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v93 == int32(0) {
														} else {
															v97 = F_malloc_usable_size(m, v89)
															mBase = m.M
															v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
														}
													}
													F_dlfree(m, v89)
													mBase = m.M
												} else {
												}
												v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8))) = v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8965444)
												m.G0 = v34 + int32(32)
												v110 = F___cxa_allocate_exception(m, int32(16))
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													m.ExcPending = 0
													m.G0 = v8
													F__ZSt9terminatev(m)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v114 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(36))), 0, 4))) = v114
													v123 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(72))), 0, 4))) = v123
													v127 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128724), int32(0), 4)))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(24))), 0, 4))) = int32(62)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(32))), 0, 8))) = int64(4849336966747728640)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(76))), 0, 4))) = int32(105)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(80))), 0, 4))) = int32(8965456)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(68))), 0, 4))) = v127
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8963400)
													v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v147
													v153 = base.AtomicRmwAdd32(m, v147-int32(4), int32(0), int32(1))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(8965444)
													v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 8))) = v156
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v110
													F___cxa_increment_exception_refcount(m, v110)
													mBase = m.M
													F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m, v25, v8+int32(24))
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														m.ExcPending = 0
														m.G0 = v8
														F__ZSt9terminatev(m)
														mBase = m.M
														v173 = m.ExcPending
														if v173 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v176 = F__ZNSt13exception_ptrD2Ev(m, v8+int32(24))
														mBase = m.M
														v177 = m.ExcPending
														if v177 != 0 {
															return int32(0)
														} else {
															v178 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(8963400)
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
															v186 = base.AtomicRmwAdd32(m, v181-int32(4), v178, int32(-1))
															if v186-int32(1) < v178 {
																F___wrap_free(m, v181-int32(12))
																mBase = m.M
															} else {
															}
															v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v197 = v194
															v200 = base.AtomicRmwAdd32(m, v197, int32(4), int32(-1))
															if v200 != 0 {
																m.G0 = v8 + int32(32)
																return l0
															} else {
																v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
																m.T0[v202].(func(*base.Module, int32))(m, v197)
																mBase = m.M
																v204 = m.ExcPending
																if v204 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v8 + int32(32)
																	return l0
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
			}
		}
	}
}
func F__ZNSt3__28numpunctIcEC1Em(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	v5 = int32(11310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 4))) = int32(0)
	return l0
}
func F__ZNSt3__29to_stringEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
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
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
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
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = v9 + int32(5)
	if base.Ui32(l1) <= base.Ui32(int32(999999)) {
		if base.Ui32(l1) <= base.Ui32(int32(9999)) {
			if base.Ui32(l1) <= base.Ui32(int32(99)) {
				if base.Ui32(l1) <= base.Ui32(int32(9)) {
					v24 = l1 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v24)
					v285 = v9 + int32(6)
				} else {
					v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(1))%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v30)
					v285 = v9 + int32(7)
				}
			} else {
				v35 = l1 & int32(65535)
				v37 = base.I32_div_u_s(v35, int32(100))
				if base.Ui32(l1) <= base.Ui32(int32(999)) {
					v41 = v37 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v41)
					v44 = base.I32_rem_u_s(v35, int32(100))
					v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44<<(uint(int32(1))%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 2))) = uint16(v47)
					v285 = v9 + int32(8)
				} else {
					v51 = int32(1)
					v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(v51)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v53)
					v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l1-v37*int32(100))&int32(65535)<<(uint(v51)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v62)
					v285 = v9 + int32(9)
				}
			}
		} else {
			v67 = base.I32_div_u_s(l1, int32(10000))
			if base.Ui32(l1) <= base.Ui32(int32(99999)) {
				v71 = v67 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v71)
				v74 = base.I32_rem_u_s(l1, int32(10000))
				v75 = int32(100)
				v76 = base.I32_div_u_s(v74, v75)
				v77 = int32(1)
				v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76<<(uint(v77)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 2))) = uint16(v79)
				v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74-v76*v75)&int32(65535)<<(uint(v77)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 2))) = uint16(v88)
				v285 = v9 + int32(10)
			} else {
				v92 = int32(1)
				v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(v92)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v94)
				v98 = l1 - v67*int32(10000)
				v99 = int32(65535)
				v101 = int32(100)
				v102 = base.I32_div_u_s(v98&v99, v101)
				v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(v92)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v105)
				v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98-v102*v101)&v99<<(uint(v92)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v114)
				v285 = v9 + int32(11)
			}
		}
	} else {
		if base.Ui32(l1) <= base.Ui32(int32(99999999)) {
			v121 = base.I32_div_u_s(l1, int32(1000000))
			if base.Ui32(l1) <= base.Ui32(int32(9999999)) {
				v125 = v121 + int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v125)
				v128 = base.I32_rem_u_s(l1, int32(1000000))
				v129 = int32(10000)
				v130 = base.I32_div_u_s(v128, v129)
				v131 = int32(1)
				v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(v131)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 2))) = uint16(v133)
				v137 = v128 - v130*v129
				v138 = int32(65535)
				v140 = int32(100)
				v141 = base.I32_div_u_s(v137&v138, v140)
				v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141<<(uint(v131)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 2))) = uint16(v144)
				v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v137-v141*v140)&v138<<(uint(v131)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 5, 2))) = uint16(v153)
				v285 = v9 + int32(12)
			} else {
				v157 = int32(1)
				v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121<<(uint(v157)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v159)
				v163 = l1 - v121*int32(1000000)
				v164 = int32(10000)
				v165 = base.I32_div_u_s(v163, v164)
				v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165<<(uint(v157)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v168)
				v172 = v163 - v165*v164
				v173 = int32(65535)
				v175 = int32(100)
				v176 = base.I32_div_u_s(v172&v173, v175)
				v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176<<(uint(v157)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v179)
				v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v172-v176*v175)&v173<<(uint(v157)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 2))) = uint16(v188)
				v285 = v9 + int32(13)
			}
		} else {
			v193 = base.I32_div_u_s(l1, int32(100000000))
			if base.Ui32(l1) <= base.Ui32(int32(999999999)) {
				v197 = v193 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v197)
				v200 = base.I32_rem_u_s(l1, int32(100000000))
				v201 = int32(1000000)
				v202 = base.I32_div_u_s(v200, v201)
				v203 = int32(1)
				v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202<<(uint(v203)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 2))) = uint16(v205)
				v209 = v200 - v202*v201
				v210 = int32(10000)
				v211 = base.I32_div_u_s(v209, v210)
				v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211<<(uint(v203)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 2))) = uint16(v214)
				v218 = v209 - v211*v210
				v219 = int32(65535)
				v221 = int32(100)
				v222 = base.I32_div_u_s(v218&v219, v221)
				v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(v203)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 5, 2))) = uint16(v225)
				v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218-v222*v221)&v219<<(uint(v203)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 2))) = uint16(v234)
				v285 = v9 + int32(14)
			} else {
				v238 = int32(1)
				v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193<<(uint(v238)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v240)
				v244 = l1 - v193*int32(100000000)
				v245 = int32(1000000)
				v246 = base.I32_div_u_s(v244, v245)
				v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246<<(uint(v238)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v249)
				v253 = v244 - v246*v245
				v254 = int32(10000)
				v255 = base.I32_div_u_s(v253, v254)
				v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255<<(uint(v238)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v258)
				v262 = v253 - v255*v254
				v263 = int32(65535)
				v265 = int32(100)
				v266 = base.I32_div_u_s(v262&v263, v265)
				v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266<<(uint(v238)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 2))) = uint16(v269)
				v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v262-v266*v265)&v263<<(uint(v238)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 2))) = uint16(v278)
				v285 = v9 + int32(15)
			}
		}
	}
	v288 = v285 - (v9 + int32(5))
	if base.Ui32(v288) < base.Ui32(int32(2147483640)) {
		if base.Ui32(v288) <= base.Ui32(int32(10)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v288)
			v305 = l0
			if v285 == v9+int32(5) {
			} else {
				if v288 == int32(0) {
				} else {
					base.MemoryCopy(m, v305, v9+int32(5), v288)
				}
			}
			v317 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+v288)), 0, 1))) = uint8(v317)
			m.G0 = v9 + int32(16)
			return
		} else {
			v295 = v288 | int32(7)
			v298 = F__Znwm(m, v295+int32(1))
			mBase = m.M
			v299 = m.ExcPending
			if v299 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v295 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v298
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v288
				v305 = v298
				if v285 == v9+int32(5) {
				} else {
					if v288 == int32(0) {
					} else {
						base.MemoryCopy(m, v305, v9+int32(5), v288)
					}
				}
				v317 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305+v288)), 0, 1))) = uint8(v317)
				m.G0 = v9 + int32(16)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v323 = m.ExcPending
		if v323 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__29to_stringEx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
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
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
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
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v325 int64
	_ = v325
	var v326 int64
	_ = v326
	var v330 int32
	_ = v330
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v604 int64
	_ = v604
	var v605 int32
	_ = v605
	var v607 int64
	_ = v607
	var v608 int64
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v651 int32
	_ = v651
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = v11 + int32(20)
	if l1 < int64(0) {
		v17 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v17)
		v23 = int64(0) - l1
		v24 = v11 | int32(1)
	} else {
		v23 = l1
		v24 = v11
	}
	v25 = v14 - v24
	if v25 <= int32(19) {
		v37 = int32(base.Ui32((int32(64)-base.I32_wrap_i64(base.I64_clz(v23|int64(1))))*int32(1233)) >> (uint(int32(12)) % 32))
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(int32(3))%32))), 8964160, 8)))
		if v25 < v37-base.B2i32(base.Ui64(v23) < base.Ui64(v40))+int32(1) {
			v657 = v14
		} else {
			if base.Ui64(v23) <= base.Ui64(int64(4294967295)) {
				v49 = base.I32_wrap_i64(v23)
				if base.Ui32(v49) <= base.Ui32(int32(999999)) {
					if base.Ui32(v49) <= base.Ui32(int32(9999)) {
						if base.Ui32(v49) <= base.Ui32(int32(99)) {
							if base.Ui32(v49) <= base.Ui32(int32(9)) {
								v61 = v49 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v61)
								v322 = v24 + int32(1)
							} else {
								v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(1))%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v67)
								v322 = v24 + int32(2)
							}
						} else {
							v72 = v49 & int32(65535)
							v74 = base.I32_div_u_s(v72, int32(100))
							if base.Ui32(v49) <= base.Ui32(int32(999)) {
								v78 = v74 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v78)
								v81 = base.I32_rem_u_s(v72, int32(100))
								v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81<<(uint(int32(1))%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v84)
								v322 = v24 + int32(3)
							} else {
								v88 = int32(1)
								v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(v88)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v90)
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v49-v74*int32(100))&int32(65535)<<(uint(v88)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v99)
								v322 = v24 + int32(4)
							}
						}
					} else {
						v104 = base.I32_div_u_s(v49, int32(10000))
						if base.Ui32(v49) <= base.Ui32(int32(99999)) {
							v108 = v104 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v108)
							v111 = base.I32_rem_u_s(v49, int32(10000))
							v112 = int32(100)
							v113 = base.I32_div_u_s(v111, v112)
							v114 = int32(1)
							v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113<<(uint(v114)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v116)
							v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v111-v113*v112)&int32(65535)<<(uint(v114)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v125)
							v322 = v24 + int32(5)
						} else {
							v129 = int32(1)
							v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104<<(uint(v129)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v131)
							v135 = v49 - v104*int32(10000)
							v136 = int32(65535)
							v138 = int32(100)
							v139 = base.I32_div_u_s(v135&v136, v138)
							v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139<<(uint(v129)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v142)
							v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v135-v139*v138)&v136<<(uint(v129)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v151)
							v322 = v24 + int32(6)
						}
					}
				} else {
					if base.Ui32(v49) <= base.Ui32(int32(99999999)) {
						v158 = base.I32_div_u_s(v49, int32(1000000))
						if base.Ui32(v49) <= base.Ui32(int32(9999999)) {
							v162 = v158 + int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v162)
							v165 = base.I32_rem_u_s(v49, int32(1000000))
							v166 = int32(10000)
							v167 = base.I32_div_u_s(v165, v166)
							v168 = int32(1)
							v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167<<(uint(v168)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v170)
							v174 = v165 - v167*v166
							v175 = int32(65535)
							v177 = int32(100)
							v178 = base.I32_div_u_s(v174&v175, v177)
							v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178<<(uint(v168)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v181)
							v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v174-v178*v177)&v175<<(uint(v168)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v190)
							v322 = v24 + int32(7)
						} else {
							v194 = int32(1)
							v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158<<(uint(v194)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v196)
							v200 = v49 - v158*int32(1000000)
							v201 = int32(10000)
							v202 = base.I32_div_u_s(v200, v201)
							v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202<<(uint(v194)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v205)
							v209 = v200 - v202*v201
							v210 = int32(65535)
							v212 = int32(100)
							v213 = base.I32_div_u_s(v209&v210, v212)
							v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213<<(uint(v194)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v216)
							v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v209-v213*v212)&v210<<(uint(v194)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v225)
							v322 = v24 + int32(8)
						}
					} else {
						v230 = base.I32_div_u_s(v49, int32(100000000))
						if base.Ui32(v49) <= base.Ui32(int32(999999999)) {
							v234 = v230 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v234)
							v237 = base.I32_rem_u_s(v49, int32(100000000))
							v238 = int32(1000000)
							v239 = base.I32_div_u_s(v237, v238)
							v240 = int32(1)
							v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239<<(uint(v240)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v242)
							v246 = v237 - v239*v238
							v247 = int32(10000)
							v248 = base.I32_div_u_s(v246, v247)
							v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248<<(uint(v240)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v251)
							v255 = v246 - v248*v247
							v256 = int32(65535)
							v258 = int32(100)
							v259 = base.I32_div_u_s(v255&v256, v258)
							v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259<<(uint(v240)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v262)
							v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v255-v259*v258)&v256<<(uint(v240)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v271)
							v322 = v24 + int32(9)
						} else {
							v275 = int32(1)
							v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230<<(uint(v275)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v277)
							v281 = v49 - v230*int32(100000000)
							v282 = int32(1000000)
							v283 = base.I32_div_u_s(v281, v282)
							v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283<<(uint(v275)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v286)
							v290 = v281 - v283*v282
							v291 = int32(10000)
							v292 = base.I32_div_u_s(v290, v291)
							v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292<<(uint(v275)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v295)
							v299 = v290 - v292*v291
							v300 = int32(65535)
							v302 = int32(100)
							v303 = base.I32_div_u_s(v299&v300, v302)
							v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303<<(uint(v275)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v306)
							v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v299-v303*v302)&v300<<(uint(v275)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v315)
							v322 = v24 + int32(10)
						}
					}
				}
				v657 = v322
			} else {
				if base.Ui64(int64(10000000000)) <= base.Ui64(v23) {
					v325 = int64(10000000000)
					v326 = base.I64_div_u_s(v23, v325)
					v330 = base.I32_wrap_i64(v326)
					if base.Ui32(v330) <= base.Ui32(int32(999999)) {
						if base.Ui32(v330) <= base.Ui32(int32(9999)) {
							if base.Ui32(v330) <= base.Ui32(int32(99)) {
								if base.Ui32(v330) <= base.Ui32(int32(9)) {
									v342 = v330 | int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v342)
									v603 = v24 + int32(1)
								} else {
									v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330<<(uint(int32(1))%32))), 8963952, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v348)
									v603 = v24 + int32(2)
								}
							} else {
								v353 = v330 & int32(65535)
								v355 = base.I32_div_u_s(v353, int32(100))
								if base.Ui32(v330) <= base.Ui32(int32(999)) {
									v359 = v355 | int32(48)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v359)
									v362 = base.I32_rem_u_s(v353, int32(100))
									v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362<<(uint(int32(1))%32))), 8963952, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v365)
									v603 = v24 + int32(3)
								} else {
									v369 = int32(1)
									v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355<<(uint(v369)%32))), 8963952, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v371)
									v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v330-v355*int32(100))&int32(65535)<<(uint(v369)%32))), 8963952, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v380)
									v603 = v24 + int32(4)
								}
							}
						} else {
							v385 = base.I32_div_u_s(v330, int32(10000))
							if base.Ui32(v330) <= base.Ui32(int32(99999)) {
								v389 = v385 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v389)
								v392 = base.I32_rem_u_s(v330, int32(10000))
								v393 = int32(100)
								v394 = base.I32_div_u_s(v392, v393)
								v395 = int32(1)
								v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394<<(uint(v395)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v397)
								v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v392-v394*v393)&int32(65535)<<(uint(v395)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v406)
								v603 = v24 + int32(5)
							} else {
								v410 = int32(1)
								v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(v410)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v412)
								v416 = v330 - v385*int32(10000)
								v417 = int32(65535)
								v419 = int32(100)
								v420 = base.I32_div_u_s(v416&v417, v419)
								v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420<<(uint(v410)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v423)
								v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v416-v420*v419)&v417<<(uint(v410)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v432)
								v603 = v24 + int32(6)
							}
						}
					} else {
						if base.Ui32(v330) <= base.Ui32(int32(99999999)) {
							v439 = base.I32_div_u_s(v330, int32(1000000))
							if base.Ui32(v330) <= base.Ui32(int32(9999999)) {
								v443 = v439 + int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v443)
								v446 = base.I32_rem_u_s(v330, int32(1000000))
								v447 = int32(10000)
								v448 = base.I32_div_u_s(v446, v447)
								v449 = int32(1)
								v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448<<(uint(v449)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v451)
								v455 = v446 - v448*v447
								v456 = int32(65535)
								v458 = int32(100)
								v459 = base.I32_div_u_s(v455&v456, v458)
								v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459<<(uint(v449)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v462)
								v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v455-v459*v458)&v456<<(uint(v449)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v471)
								v603 = v24 + int32(7)
							} else {
								v475 = int32(1)
								v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439<<(uint(v475)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v477)
								v481 = v330 - v439*int32(1000000)
								v482 = int32(10000)
								v483 = base.I32_div_u_s(v481, v482)
								v486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483<<(uint(v475)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v486)
								v490 = v481 - v483*v482
								v491 = int32(65535)
								v493 = int32(100)
								v494 = base.I32_div_u_s(v490&v491, v493)
								v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494<<(uint(v475)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v497)
								v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v490-v494*v493)&v491<<(uint(v475)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v506)
								v603 = v24 + int32(8)
							}
						} else {
							v511 = base.I32_div_u_s(v330, int32(100000000))
							if base.Ui32(v330) <= base.Ui32(int32(999999999)) {
								v515 = v511 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v515)
								v518 = base.I32_rem_u_s(v330, int32(100000000))
								v519 = int32(1000000)
								v520 = base.I32_div_u_s(v518, v519)
								v521 = int32(1)
								v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520<<(uint(v521)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v523)
								v527 = v518 - v520*v519
								v528 = int32(10000)
								v529 = base.I32_div_u_s(v527, v528)
								v532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529<<(uint(v521)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v532)
								v536 = v527 - v529*v528
								v537 = int32(65535)
								v539 = int32(100)
								v540 = base.I32_div_u_s(v536&v537, v539)
								v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540<<(uint(v521)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v543)
								v552 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v536-v540*v539)&v537<<(uint(v521)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v552)
								v603 = v24 + int32(9)
							} else {
								v556 = int32(1)
								v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511<<(uint(v556)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v558)
								v562 = v330 - v511*int32(100000000)
								v563 = int32(1000000)
								v564 = base.I32_div_u_s(v562, v563)
								v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564<<(uint(v556)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v567)
								v571 = v562 - v564*v563
								v572 = int32(10000)
								v573 = base.I32_div_u_s(v571, v572)
								v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573<<(uint(v556)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v576)
								v580 = v571 - v573*v572
								v581 = int32(65535)
								v583 = int32(100)
								v584 = base.I32_div_u_s(v580&v581, v583)
								v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584<<(uint(v556)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v587)
								v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v580-v584*v583)&v581<<(uint(v556)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v596)
								v603 = v24 + int32(10)
							}
						}
					}
					v604 = v23 - v326*v325
					v605 = v603
				} else {
					v604 = v23
					v605 = v24
				}
				v607 = int64(100000000)
				v608 = base.I64_div_u_s(v604, v607)
				v610 = int32(1)
				v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v608)<<(uint(v610)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 2))) = uint16(v612)
				v617 = base.I32_wrap_i64(v604 - v608*v607)
				v618 = int32(1000000)
				v619 = base.I32_div_u_s(v617, v618)
				v622 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619<<(uint(v610)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 2, 2))) = uint16(v622)
				v626 = v617 - v619*v618
				v627 = int32(10000)
				v628 = base.I32_div_u_s(v626, v627)
				v631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628<<(uint(v610)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 2))) = uint16(v631)
				v635 = v626 - v628*v627
				v636 = int32(65535)
				v638 = int32(100)
				v639 = base.I32_div_u_s(v635&v636, v638)
				v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639<<(uint(v610)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 6, 2))) = uint16(v642)
				v651 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v635-v639*v638)&v636<<(uint(v610)%32))), 8963952, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 2))) = uint16(v651)
				v657 = v605 + int32(10)
			}
		}
	} else {
		if base.Ui64(v23) <= base.Ui64(int64(4294967295)) {
			v49 = base.I32_wrap_i64(v23)
			if base.Ui32(v49) <= base.Ui32(int32(999999)) {
				if base.Ui32(v49) <= base.Ui32(int32(9999)) {
					if base.Ui32(v49) <= base.Ui32(int32(99)) {
						if base.Ui32(v49) <= base.Ui32(int32(9)) {
							v61 = v49 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v61)
							v322 = v24 + int32(1)
						} else {
							v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v67)
							v322 = v24 + int32(2)
						}
					} else {
						v72 = v49 & int32(65535)
						v74 = base.I32_div_u_s(v72, int32(100))
						if base.Ui32(v49) <= base.Ui32(int32(999)) {
							v78 = v74 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v78)
							v81 = base.I32_rem_u_s(v72, int32(100))
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v84)
							v322 = v24 + int32(3)
						} else {
							v88 = int32(1)
							v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(v88)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v90)
							v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v49-v74*int32(100))&int32(65535)<<(uint(v88)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v99)
							v322 = v24 + int32(4)
						}
					}
				} else {
					v104 = base.I32_div_u_s(v49, int32(10000))
					if base.Ui32(v49) <= base.Ui32(int32(99999)) {
						v108 = v104 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v108)
						v111 = base.I32_rem_u_s(v49, int32(10000))
						v112 = int32(100)
						v113 = base.I32_div_u_s(v111, v112)
						v114 = int32(1)
						v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113<<(uint(v114)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v116)
						v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v111-v113*v112)&int32(65535)<<(uint(v114)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v125)
						v322 = v24 + int32(5)
					} else {
						v129 = int32(1)
						v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104<<(uint(v129)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v131)
						v135 = v49 - v104*int32(10000)
						v136 = int32(65535)
						v138 = int32(100)
						v139 = base.I32_div_u_s(v135&v136, v138)
						v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139<<(uint(v129)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v142)
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v135-v139*v138)&v136<<(uint(v129)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v151)
						v322 = v24 + int32(6)
					}
				}
			} else {
				if base.Ui32(v49) <= base.Ui32(int32(99999999)) {
					v158 = base.I32_div_u_s(v49, int32(1000000))
					if base.Ui32(v49) <= base.Ui32(int32(9999999)) {
						v162 = v158 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v162)
						v165 = base.I32_rem_u_s(v49, int32(1000000))
						v166 = int32(10000)
						v167 = base.I32_div_u_s(v165, v166)
						v168 = int32(1)
						v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167<<(uint(v168)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v170)
						v174 = v165 - v167*v166
						v175 = int32(65535)
						v177 = int32(100)
						v178 = base.I32_div_u_s(v174&v175, v177)
						v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178<<(uint(v168)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v181)
						v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v174-v178*v177)&v175<<(uint(v168)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v190)
						v322 = v24 + int32(7)
					} else {
						v194 = int32(1)
						v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158<<(uint(v194)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v196)
						v200 = v49 - v158*int32(1000000)
						v201 = int32(10000)
						v202 = base.I32_div_u_s(v200, v201)
						v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202<<(uint(v194)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v205)
						v209 = v200 - v202*v201
						v210 = int32(65535)
						v212 = int32(100)
						v213 = base.I32_div_u_s(v209&v210, v212)
						v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213<<(uint(v194)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v216)
						v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v209-v213*v212)&v210<<(uint(v194)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v225)
						v322 = v24 + int32(8)
					}
				} else {
					v230 = base.I32_div_u_s(v49, int32(100000000))
					if base.Ui32(v49) <= base.Ui32(int32(999999999)) {
						v234 = v230 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v234)
						v237 = base.I32_rem_u_s(v49, int32(100000000))
						v238 = int32(1000000)
						v239 = base.I32_div_u_s(v237, v238)
						v240 = int32(1)
						v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239<<(uint(v240)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v242)
						v246 = v237 - v239*v238
						v247 = int32(10000)
						v248 = base.I32_div_u_s(v246, v247)
						v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248<<(uint(v240)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v251)
						v255 = v246 - v248*v247
						v256 = int32(65535)
						v258 = int32(100)
						v259 = base.I32_div_u_s(v255&v256, v258)
						v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259<<(uint(v240)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v262)
						v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v255-v259*v258)&v256<<(uint(v240)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v271)
						v322 = v24 + int32(9)
					} else {
						v275 = int32(1)
						v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230<<(uint(v275)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v277)
						v281 = v49 - v230*int32(100000000)
						v282 = int32(1000000)
						v283 = base.I32_div_u_s(v281, v282)
						v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283<<(uint(v275)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v286)
						v290 = v281 - v283*v282
						v291 = int32(10000)
						v292 = base.I32_div_u_s(v290, v291)
						v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292<<(uint(v275)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v295)
						v299 = v290 - v292*v291
						v300 = int32(65535)
						v302 = int32(100)
						v303 = base.I32_div_u_s(v299&v300, v302)
						v306 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303<<(uint(v275)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v306)
						v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v299-v303*v302)&v300<<(uint(v275)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v315)
						v322 = v24 + int32(10)
					}
				}
			}
			v657 = v322
		} else {
			if base.Ui64(int64(10000000000)) <= base.Ui64(v23) {
				v325 = int64(10000000000)
				v326 = base.I64_div_u_s(v23, v325)
				v330 = base.I32_wrap_i64(v326)
				if base.Ui32(v330) <= base.Ui32(int32(999999)) {
					if base.Ui32(v330) <= base.Ui32(int32(9999)) {
						if base.Ui32(v330) <= base.Ui32(int32(99)) {
							if base.Ui32(v330) <= base.Ui32(int32(9)) {
								v342 = v330 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v342)
								v603 = v24 + int32(1)
							} else {
								v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330<<(uint(int32(1))%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v348)
								v603 = v24 + int32(2)
							}
						} else {
							v353 = v330 & int32(65535)
							v355 = base.I32_div_u_s(v353, int32(100))
							if base.Ui32(v330) <= base.Ui32(int32(999)) {
								v359 = v355 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v359)
								v362 = base.I32_rem_u_s(v353, int32(100))
								v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362<<(uint(int32(1))%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v365)
								v603 = v24 + int32(3)
							} else {
								v369 = int32(1)
								v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355<<(uint(v369)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v371)
								v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v330-v355*int32(100))&int32(65535)<<(uint(v369)%32))), 8963952, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v380)
								v603 = v24 + int32(4)
							}
						}
					} else {
						v385 = base.I32_div_u_s(v330, int32(10000))
						if base.Ui32(v330) <= base.Ui32(int32(99999)) {
							v389 = v385 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v389)
							v392 = base.I32_rem_u_s(v330, int32(10000))
							v393 = int32(100)
							v394 = base.I32_div_u_s(v392, v393)
							v395 = int32(1)
							v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394<<(uint(v395)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v397)
							v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v392-v394*v393)&int32(65535)<<(uint(v395)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v406)
							v603 = v24 + int32(5)
						} else {
							v410 = int32(1)
							v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(v410)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v412)
							v416 = v330 - v385*int32(10000)
							v417 = int32(65535)
							v419 = int32(100)
							v420 = base.I32_div_u_s(v416&v417, v419)
							v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420<<(uint(v410)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v423)
							v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v416-v420*v419)&v417<<(uint(v410)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v432)
							v603 = v24 + int32(6)
						}
					}
				} else {
					if base.Ui32(v330) <= base.Ui32(int32(99999999)) {
						v439 = base.I32_div_u_s(v330, int32(1000000))
						if base.Ui32(v330) <= base.Ui32(int32(9999999)) {
							v443 = v439 + int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v443)
							v446 = base.I32_rem_u_s(v330, int32(1000000))
							v447 = int32(10000)
							v448 = base.I32_div_u_s(v446, v447)
							v449 = int32(1)
							v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448<<(uint(v449)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v451)
							v455 = v446 - v448*v447
							v456 = int32(65535)
							v458 = int32(100)
							v459 = base.I32_div_u_s(v455&v456, v458)
							v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459<<(uint(v449)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v462)
							v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v455-v459*v458)&v456<<(uint(v449)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v471)
							v603 = v24 + int32(7)
						} else {
							v475 = int32(1)
							v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439<<(uint(v475)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v477)
							v481 = v330 - v439*int32(1000000)
							v482 = int32(10000)
							v483 = base.I32_div_u_s(v481, v482)
							v486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483<<(uint(v475)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v486)
							v490 = v481 - v483*v482
							v491 = int32(65535)
							v493 = int32(100)
							v494 = base.I32_div_u_s(v490&v491, v493)
							v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494<<(uint(v475)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v497)
							v506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v490-v494*v493)&v491<<(uint(v475)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v506)
							v603 = v24 + int32(8)
						}
					} else {
						v511 = base.I32_div_u_s(v330, int32(100000000))
						if base.Ui32(v330) <= base.Ui32(int32(999999999)) {
							v515 = v511 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v515)
							v518 = base.I32_rem_u_s(v330, int32(100000000))
							v519 = int32(1000000)
							v520 = base.I32_div_u_s(v518, v519)
							v521 = int32(1)
							v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520<<(uint(v521)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v523)
							v527 = v518 - v520*v519
							v528 = int32(10000)
							v529 = base.I32_div_u_s(v527, v528)
							v532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529<<(uint(v521)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v532)
							v536 = v527 - v529*v528
							v537 = int32(65535)
							v539 = int32(100)
							v540 = base.I32_div_u_s(v536&v537, v539)
							v543 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540<<(uint(v521)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v543)
							v552 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v536-v540*v539)&v537<<(uint(v521)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v552)
							v603 = v24 + int32(9)
						} else {
							v556 = int32(1)
							v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511<<(uint(v556)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v558)
							v562 = v330 - v511*int32(100000000)
							v563 = int32(1000000)
							v564 = base.I32_div_u_s(v562, v563)
							v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564<<(uint(v556)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v567)
							v571 = v562 - v564*v563
							v572 = int32(10000)
							v573 = base.I32_div_u_s(v571, v572)
							v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573<<(uint(v556)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v576)
							v580 = v571 - v573*v572
							v581 = int32(65535)
							v583 = int32(100)
							v584 = base.I32_div_u_s(v580&v581, v583)
							v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584<<(uint(v556)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v587)
							v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v580-v584*v583)&v581<<(uint(v556)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v596)
							v603 = v24 + int32(10)
						}
					}
				}
				v604 = v23 - v326*v325
				v605 = v603
			} else {
				v604 = v23
				v605 = v24
			}
			v607 = int64(100000000)
			v608 = base.I64_div_u_s(v604, v607)
			v610 = int32(1)
			v612 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v608)<<(uint(v610)%32))), 8963952, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 2))) = uint16(v612)
			v617 = base.I32_wrap_i64(v604 - v608*v607)
			v618 = int32(1000000)
			v619 = base.I32_div_u_s(v617, v618)
			v622 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619<<(uint(v610)%32))), 8963952, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 2, 2))) = uint16(v622)
			v626 = v617 - v619*v618
			v627 = int32(10000)
			v628 = base.I32_div_u_s(v626, v627)
			v631 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628<<(uint(v610)%32))), 8963952, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 2))) = uint16(v631)
			v635 = v626 - v628*v627
			v636 = int32(65535)
			v638 = int32(100)
			v639 = base.I32_div_u_s(v635&v636, v638)
			v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639<<(uint(v610)%32))), 8963952, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 6, 2))) = uint16(v642)
			v651 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v635-v639*v638)&v636<<(uint(v610)%32))), 8963952, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 2))) = uint16(v651)
			v657 = v605 + int32(10)
		}
	}
	v661 = v657 - v11
	if base.Ui32(v661) < base.Ui32(int32(2147483640)) {
		if base.Ui32(v661) <= base.Ui32(int32(10)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v661)
			v678 = l0
			if v657 == v11 {
			} else {
				if v661 == int32(0) {
				} else {
					base.MemoryCopy(m, v678, v11, v661)
				}
			}
			v686 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v661)), 0, 1))) = uint8(v686)
			m.G0 = v11 + int32(32)
			return
		} else {
			v668 = v661 | int32(7)
			v671 = F__Znwm(m, v668+int32(1))
			mBase = m.M
			v672 = m.ExcPending
			if v672 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v668 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v671
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v661
				v678 = v671
				if v657 == v11 {
				} else {
					if v661 == int32(0) {
					} else {
						base.MemoryCopy(m, v678, v11, v661)
					}
				}
				v686 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v661)), 0, 1))) = uint8(v686)
				m.G0 = v11 + int32(32)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v692 = m.ExcPending
		if v692 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
