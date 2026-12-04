package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v2 == int32(0) {
		return
	} else {
		v7 = base.AtomicRmwAdd32(m, v2, int32(4), int32(-1))
		if v7 != 0 {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			m.T0[v9].(func(*base.Module, int32))(m, v2)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v2)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZNSt3__210to_wstringEe(m *base.Module, l0 int32, l1 int64, l2 int64) {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = l2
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
	v49 = F_swprintf(m, v45, v35+int32(1), int32(8963876), v12)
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
func F__ZNSt3__212system_errorD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8963420)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = base.AtomicRmwAdd32(m, v5-int32(4), v2, int32(-1))
	if v10-int32(1) < v2 {
		F___wrap_free(m, v5-int32(12))
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__214codecvt_bynameIwc11__mbstate_tED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__215recursive_mutexC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v39 int64
	_ = v39
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v10 = v7 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v15&int32(-4) | int32(1)
	v26 = m.G0
	v28 = v26 - int32(32)
	v30 = v28 + v6
	v31 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v31
	v34 = v28 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8))) = v31
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v39
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v43
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6)), 0, 8))) = v47
	if v10 != 0 {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
	} else {
	}
	m.G0 = v7 + int32(16)
	return l0
}
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		v9 = F___private_cond_signal(m, l0, int32(1))
		mBase = m.M
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v10 != 0 {
			v12 = l0 + int32(8)
			for {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v19 = base.AtomicRmwCmpxchg32(m, v12, int32(0), v15, v15+int32(1))
				if v15 != v19 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v12, int32(1))
			mBase = m.M
		} else {
		}
	}
	return
}
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v237 int32
	_ = v237
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(int32(512)) <= base.Ui32(v14) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L12
	} else {
		goto L68
	}
L2:
	;
	m.G0 = v12 + int32(32)
	return
L3:
	;
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, l0, v12)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L12
	} else {
		goto L67
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v14 - int32(512)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v20 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v21
	goto L3
L5:
	;
	goto L6
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = v26 - v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = v29 - v30
	if base.Ui32(v28) < base.Ui32(v31) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v205 = F__Znwm(m, int32(4096))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L12
	} else {
		goto L65
	}
L8:
	;
	if v29 == v26 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l0
	v41 = int32(1)
	if v29 == v30 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v35 = F__Znwm(m, int32(4096))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v35
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m, l0, v12)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	goto L2
L15:
	;
	v45 = v41
	goto L17
L16:
	;
	v45 = v31 >> (uint(v41) % 32)
	goto L17
L17:
	;
	if base.Ui32(int32(1073741824)) <= base.Ui32(v45) {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v49 = v45 << (uint(int32(2)) % 32)
	v50 = F__Znwm(m, v49)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v50
	v53 = v28 + v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v50 + v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v53
	goto L20
L20:
	;
	v59 = F__Znwm(m, int32(4096))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v184 = int32(m.ExcTag)
	v185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v190 != v191 {
		goto L59
	} else {
		goto L60
	}
L23:
	;
	goto L24
L24:
	;
	if v28 != v49 {
		v94 = v26
		v95 = v53
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v158 = int32(m.ExcTag)
	v159 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	if v151 != 0 {
		goto L51
	} else {
		goto L52
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v95 + int32(4)
	v103 = v94
	goto L37
L28:
	;
	if v26 != v27 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v63 = int32(2)
	v68 = base.I32_div_s(v28>>(uint(v63)%32)+int32(1), int32(-2))
	v71 = v53 + v68<<(uint(v63)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v71
	v94 = v26
	v95 = v71
	goto L27
L30:
	;
	goto L31
L31:
	;
	v74 = F__Znwm(m, int32(4))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		v151 = v59
		goto L26
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v74 + int32(4)
	if v50 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v94 = v93
	v95 = v74
	goto L27
L34:
	;
	F_dlfree(m, v50)
	mBase = m.M
	goto L33
L35:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v84 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v88 = F_malloc_usable_size(m, v50)
	mBase = m.M
	v91 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v88))
	goto L34
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v109 == v103 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v114 = int32(0)
	base.Simd_p_fx0(m, v12, l0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v111
	if v103 != v113 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v146 = v103 - int32(4)
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, v12, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		v151 = int32(0)
		goto L26
	} else {
		goto L50
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v113 + (v103-v113+int32(3))&int32(-4)
	goto L44
L43:
	;
	goto L44
L44:
	;
	if v112 == int32(0) {
		goto L2
	} else {
		goto L45
	}
L45:
	;
	if v112 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L2
L47:
	;
	F_dlfree(m, v112)
	mBase = m.M
	goto L46
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v135 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v139 = F_malloc_usable_size(m, v112)
	mBase = m.M
	v142 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v139))
	goto L47
L50:
	;
	v103 = v146
	goto L37
L51:
	;
	if v151 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	{
		m.ExcTag = uint32(v158)
		m.ExcVals[0] = uint64(v159)
		m.ExcPending = 1
	}
	goto L22
L54:
	;
	goto L53
L55:
	;
	F_dlfree(m, v151)
	mBase = m.M
	goto L54
L56:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v165 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v169 = F_malloc_usable_size(m, v151)
	mBase = m.M
	v172 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v169))
	goto L55
L58:
	;
	{
		m.ExcTag = uint32(v184)
		m.ExcVals[0] = uint64(v185)
		m.ExcPending = 1
	}
	goto L12
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v191 + (v190-v191+int32(3))&int32(-4)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v200 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F___wrap_free(m, v200)
	mBase = m.M
	goto L64
L63:
	;
	goto L64
L64:
	;
	goto L58
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v205
	F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m, l0, v12)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L12
	} else {
		goto L66
	}
L66:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v210 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v211
	goto L3
L67:
	;
	goto L2
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNSt3__26localeC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v13 int64
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v34 int32
	_ = v34
	v5 = m.G0
	v7 = F__Znwm(m, int32(156))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		v11 = int32(0)
		v12 = int32(m.ExcTag)
		v13 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		if v11 == int32(0) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v19 == int32(0) {
			} else {
				v23 = F_malloc_usable_size(m, v11)
				mBase = m.M
				v26 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v23))
			}
		}
		F_dlfree(m, v11)
		mBase = m.M
		{
			m.ExcTag = uint32(v12)
			m.ExcVals[0] = uint64(v13)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v9 = F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m, v7, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			v11 = v7
			v12 = int32(m.ExcTag)
			v13 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			if v11 == int32(0) {
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v19 == int32(0) {
				} else {
					v23 = F_malloc_usable_size(m, v11)
					mBase = m.M
					v26 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v23))
				}
			}
			F_dlfree(m, v11)
			mBase = m.M
			{
				m.ExcTag = uint32(v12)
				m.ExcVals[0] = uint64(v13)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
			v34 = base.AtomicRmwAdd32(m, v9, int32(4), int32(1))
			return l0
		}
	}
}
func F__ZNSt3__26stoullERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v110 int64
	_ = v110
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
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8575001, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 2))) = uint16(v18)
	v20 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))) = uint8(v4)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8574997, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v4
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v30 < v4 {
		v33 = v29
	} else {
		v33 = l0
	}
	v34 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v36
	v39 = v13 + int32(12)
	v40 = m.G0
	v42 = v40 - int32(208)
	m.G0 = v42
	base.MemoryFill(m, v42+int32(8), v36, int32(136))
	v51 = int32(4)
	v52 = v42 + int32(144) | v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = int32(64)
	v70 = v33 - v51
	for {
		v75 = v70 + int32(4)
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
		if v76 == int32(0) {
			v83 = int32(0)
		} else {
			v80 = F_wcschr(m, v76)
			mBase = m.M
			v83 = base.B2i32(v80 != int32(0))
		}
		if v83 != 0 {
			v70 = v75
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4))) = v75
	v86 = v42 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = int64(0)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 40, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 8))) = base.I64_extend_i32_s(v91 - v92)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 100, 4))) = v96
	v110 = F___intscan(m, v42+int32(8), l2, int32(1), int64(-1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v296 = int32(m.ExcTag)
		v297 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
		if v300 < int32(0) {
			v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			F___wrap_free(m, v304)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v296)
			m.ExcVals[0] = uint64(v297)
			m.ExcPending = 1
		}
		return int64(0)
	} else {
		if v39 != 0 {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 120, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
			v116 = v112 + (v113 - v114)
			if v116 != 0 {
				v120 = v75 + v116<<(uint(int32(2))%32)
			} else {
				v120 = v33
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v120
		} else {
		}
		m.G0 = v42 + int32(208)
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v35
		if v126 == int32(68) {
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v131 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
			if v131 < int32(0) {
				v134 = v130
			} else {
				v134 = v131
			}
			v136 = v134 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v136) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
					v296 = int32(m.ExcTag)
					v297 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
					if v300 < int32(0) {
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						F___wrap_free(m, v304)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v296)
						m.ExcVals[0] = uint64(v297)
						m.ExcPending = 1
					}
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v136) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v136)
					v165 = v13 + int32(16)
					if v134 == int32(0) {
						v174 = v165
					} else {
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						if v131 < int32(0) {
							v172 = v169
						} else {
							v172 = v13
						}
						base.MemoryCopy(m, v165, v172, v134)
						v174 = v165
					}
					v176 = v134 + v174
					v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8))) = v178
					v180 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 1))) = uint8(v180)
					v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(6))), 0, 8))) = v185
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
					v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
					if v190 < int32(0) {
						v193 = v187
					} else {
						v193 = v13 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v193)
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						v196 = int32(m.ExcTag)
						v197 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v201 = v13 + int32(16)
						v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 11, 1))))
						if v202 < int32(0) {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
							F___wrap_free(m, v206)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v196)
							m.ExcVals[0] = uint64(v197)
							m.ExcPending = 1
						}
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v155 = v136 | int32(7) + int32(1)
					v156 = F__Znwm(m, v155)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v136
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v156
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v155 | int32(-2147483648)
						if v134 == int32(0) {
							v174 = v156
						} else {
							v165 = v156
							if v134 == int32(0) {
								v174 = v165
							} else {
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								if v131 < int32(0) {
									v172 = v169
								} else {
									v172 = v13
								}
								base.MemoryCopy(m, v165, v172, v134)
								v174 = v165
							}
						}
						v176 = v134 + v174
						v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8))) = v178
						v180 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 14, 1))) = uint8(v180)
						v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(6))), 0, 8))) = v185
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v190 < int32(0) {
							v193 = v187
						} else {
							v193 = v13 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v193)
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							v196 = int32(m.ExcTag)
							v197 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v201 = v13 + int32(16)
							v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 11, 1))))
							if v202 < int32(0) {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
								F___wrap_free(m, v206)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v196)
								m.ExcVals[0] = uint64(v197)
								m.ExcPending = 1
							}
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			if v209 != v33 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = (v209 - v33) >> (uint(int32(2)) % 32)
				} else {
				}
				v313 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v313 < int32(0) {
					v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					F___wrap_free(m, v317)
					mBase = m.M
				} else {
				}
				m.G0 = v13 + int32(32)
				return v110
			} else {
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				v212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
				if v212 < int32(0) {
					v215 = v211
				} else {
					v215 = v212
				}
				v217 = v215 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v217) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v221 = m.ExcPending
					if v221 != 0 {
						v296 = int32(m.ExcTag)
						v297 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v300 < int32(0) {
							v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							F___wrap_free(m, v304)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v296)
							m.ExcVals[0] = uint64(v297)
							m.ExcPending = 1
						}
						return int64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v217) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))) = uint8(v217)
						v246 = v13 + int32(16)
						if v215 == int32(0) {
							v255 = v246
						} else {
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
							if v212 < int32(0) {
								v253 = v250
							} else {
								v253 = v13
							}
							base.MemoryCopy(m, v246, v253, v215)
							v255 = v246
						}
						v257 = v215 + v255
						v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8))) = v259
						v261 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 15, 1))) = uint8(v261)
						v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(7))), 0, 8))) = v266
						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
						v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
						if v271 < int32(0) {
							v274 = v268
						} else {
							v274 = v13 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v274)
						mBase = m.M
						v276 = m.ExcPending
						if v276 != 0 {
							v277 = int32(m.ExcTag)
							v278 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v282 = v13 + int32(16)
							v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 11, 1))))
							if v283 < int32(0) {
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
								v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
								F___wrap_free(m, v287)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v277)
								m.ExcVals[0] = uint64(v278)
								m.ExcPending = 1
							}
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v236 = v217 | int32(7) + int32(1)
						v237 = F__Znwm(m, v236)
						mBase = m.M
						v238 = m.ExcPending
						if v238 != 0 {
							v296 = int32(m.ExcTag)
							v297 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v300 < int32(0) {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
								F___wrap_free(m, v304)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v296)
								m.ExcVals[0] = uint64(v297)
								m.ExcPending = 1
							}
							return int64(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v217
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v237
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v236 | int32(-2147483648)
							if v215 == int32(0) {
								v255 = v237
							} else {
								v246 = v237
								if v215 == int32(0) {
									v255 = v246
								} else {
									v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									if v212 < int32(0) {
										v253 = v250
									} else {
										v253 = v13
									}
									base.MemoryCopy(m, v246, v253, v215)
									v255 = v246
								}
							}
							v257 = v215 + v255
							v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 8))) = v259
							v261 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 15, 1))) = uint8(v261)
							v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(7))), 0, 8))) = v266
							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
							v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 27, 1))))
							if v271 < int32(0) {
								v274 = v268
							} else {
								v274 = v13 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v274)
							mBase = m.M
							v276 = m.ExcPending
							if v276 != 0 {
								v277 = int32(m.ExcTag)
								v278 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v282 = v13 + int32(16)
								v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 11, 1))))
								if v283 < int32(0) {
									v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
									v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
									F___wrap_free(m, v287)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v277)
									m.ExcVals[0] = uint64(v278)
									m.ExcPending = 1
								}
								v296 = int32(m.ExcTag)
								v297 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								v300 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
								if v300 < int32(0) {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
									F___wrap_free(m, v304)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v296)
									m.ExcVals[0] = uint64(v297)
									m.ExcPending = 1
								}
								return int64(0)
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
func F__ZNSt3__26thread20hardware_concurrencyEv(m *base.Module) int32 {
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = F_sysconf(m, int32(84))
	v8 = int32(0)
	if v8 < v4 {
		v11 = v4
	} else {
		v11 = v8
	}
	return v11
}
func F__ZNSt3__26threadC2IMN5tpool19thread_pool_genericEFvPNS2_11worker_dataEEJPS3_RS5_ETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSB_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v82 int32
	_ = v82
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = F__Znwm(m, int32(4))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		v17 = int32(0)
		v18 = int32(m.ExcTag)
		v19 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		if v17 == int32(0) {
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v25 == int32(0) {
			} else {
				v29 = F_malloc_usable_size(m, v17)
				mBase = m.M
				v32 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v29))
			}
		}
		F_dlfree(m, v17)
		mBase = m.M
		{
			m.ExcTag = uint32(v18)
			m.ExcVals[0] = uint64(v19)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v15 = F__ZNSt3__215__thread_structC2Ev(m, v13)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			v17 = v13
			v18 = int32(m.ExcTag)
			v19 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			if v17 == int32(0) {
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v25 == int32(0) {
				} else {
					v29 = F_malloc_usable_size(m, v17)
					mBase = m.M
					v32 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v29))
				}
			}
			F_dlfree(m, v17)
			mBase = m.M
			{
				m.ExcTag = uint32(v18)
				m.ExcVals[0] = uint64(v19)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v15
			v39 = F__Znwm(m, int32(20))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				v75 = int32(m.ExcTag)
				v76 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v10+int32(12))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
				} else {
					{
						m.ExcTag = uint32(v75)
						m.ExcVals[0] = uint64(v76)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v15
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 8))) = v42
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v44
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v39
				v53 = F___wrap_pthread_create(m, l0, int32(0), int32(12332), v39)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v65 = int32(m.ExcTag)
					v66 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v10+int32(8))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
					} else {
						{
							m.ExcTag = uint32(v65)
							m.ExcVals[0] = uint64(v66)
							m.ExcPending = 1
						}
					}
					v75 = int32(m.ExcTag)
					v76 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v10+int32(12))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
					} else {
						{
							m.ExcTag = uint32(v75)
							m.ExcVals[0] = uint64(v76)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v53 == int32(0) {
						m.G0 = v10 + int32(16)
						return l0
					} else {
						F__ZNSt3__220__throw_system_errorEiPKc(m, v53, int32(8683869))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							v65 = int32(m.ExcTag)
							v66 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v10+int32(8))
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
							} else {
								{
									m.ExcTag = uint32(v65)
									m.ExcVals[0] = uint64(v66)
									m.ExcPending = 1
								}
							}
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v10+int32(12))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return int32(0)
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
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v2 != 0 {
		F__ZSt9terminatev(m)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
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
func F__ZNSt3__27promiseIvE28set_exception_at_thread_exitESt13exception_ptr(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 != 0 {
		v10 = v6 + int32(12)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v11
		F___cxa_increment_exception_refcount(m, v11)
		mBase = m.M
		F__ZNSt3__217__assoc_sub_state28set_exception_at_thread_exitESt13exception_ptr(m, v8, v10)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v20 = F__ZNSt13exception_ptrD2Ev(m, v10)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
			} else {
				{
					m.ExcTag = uint32(v16)
					m.ExcVals[0] = uint64(v17)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v26 = F__ZNSt13exception_ptrD2Ev(m, v10)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				m.G0 = v6 + int32(16)
				return
			}
		}
	} else {
		F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(3))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__27promiseIvEC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = F__Znwm(m, int32(88))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(8965500)
		v10 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v10
		base.MemoryFill(m, v4+int32(8), v10, int32(80))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		return l0
	}
}
func F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l0 != l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(16)
	return
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v22 = v20 + int32(192)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v120 = v18
	goto L8
L8:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 52, 4)))
	if v121 != 0 {
		goto L38
	} else {
		goto L39
	}
L9:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v120 = v119
	goto L8
L10:
	;
	goto L9
L11:
	;
	goto L12
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v37 = v20 + int32(196)
	v39 = v30
	v40 = v37
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v47 = F_strcmp(m, v46, v35)
	mBase = m.M
	if v47 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v50 == v37 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v50 = v40
	goto L17
L16:
	;
	v50 = v39
	goto L17
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(base.Ui32(v47)>>(uint(int32(29))%32))&int32(4))), 0, 4)))
	if v56 != 0 {
		v39 = v56
		v40 = v50
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	goto L9
L20:
	;
	goto L21
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v62 = F_strcmp(m, v35, v61)
	mBase = m.M
	if int32(0) <= v62 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v65 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	goto L9
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v50 == v93 {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v69 = v50
	goto L29
L27:
	;
	goto L28
L28:
	;
	v81 = v65
	goto L32
L29:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v69 != v76 {
		v69 = v75
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v87 = v75
	goto L25
L31:
	;
	goto L30
L32:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v85 != 0 {
		v81 = v85
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v87 = v81
	goto L25
L34:
	;
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v87
	goto L37
L36:
	;
	goto L37
L37:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v96 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v30, v50)
	mBase = m.M
	F___wrap_free(m, v50)
	mBase = m.M
	goto L24
L38:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v122 != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4)))
	if v141 != 0 {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	if v121 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v121, v123)
	mBase = m.M
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v121, v125)
	mBase = m.M
	F___wrap_free(m, v122)
	mBase = m.M
	goto L44
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	goto L40
L46:
	;
	F_dlfree(m, v121)
	mBase = m.M
	goto L45
L47:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v131 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v135 = F_malloc_usable_size(m, v121)
	mBase = m.M
	v138 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v135))
	goto L46
L49:
	;
	v144 = v141
	goto L52
L50:
	;
	goto L51
L51:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v157 != 0 {
		goto L58
	} else {
		goto L59
	}
L52:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v140, v144)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	return
L55:
	;
	if v148 != 0 {
		v144 = v148
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L53
L57:
	;
	if v174 != l1 {
		v12 = v174
		goto L4
	} else {
		goto L67
	}
L58:
	;
	v160 = v157
	goto L61
L59:
	;
	goto L60
L60:
	;
	v165 = v12
	goto L64
L61:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v164 != 0 {
		v160 = v164
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v174 = v160
	goto L57
L64:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v165 != v172 {
		v165 = v171
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v174 = v171
	goto L57
L66:
	;
	goto L65
L67:
	;
	goto L5
}
func F__ZNSt3__28numpunctIcED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503504)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__28numpunctIwEC1Em(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(188978561070)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 4))) = int32(0)
	return l0
}
func F__ZNSt3__29to_stringEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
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
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v291 int64
	_ = v291
	var v292 int64
	_ = v292
	var v296 int32
	_ = v296
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v372 int32
	_ = v372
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
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v570 int64
	_ = v570
	var v571 int32
	_ = v571
	var v573 int64
	_ = v573
	var v574 int64
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v617 int32
	_ = v617
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if base.Ui64(l1) <= base.Ui64(int64(4294967295)) {
		v15 = base.I32_wrap_i64(l1)
		if base.Ui32(v15) <= base.Ui32(int32(999999)) {
			if base.Ui32(v15) <= base.Ui32(int32(9999)) {
				if base.Ui32(v15) <= base.Ui32(int32(99)) {
					if base.Ui32(v15) <= base.Ui32(int32(9)) {
						v27 = v15 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v27)
						v288 = v11 + int32(1)
					} else {
						v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(1))%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v33)
						v288 = v11 + int32(2)
					}
				} else {
					v38 = v15 & int32(65535)
					v40 = base.I32_div_u_s(v38, int32(100))
					if base.Ui32(v15) <= base.Ui32(int32(999)) {
						v44 = v40 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v44)
						v47 = base.I32_rem_u_s(v38, int32(100))
						v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47<<(uint(int32(1))%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v50)
						v288 = v11 + int32(3)
					} else {
						v54 = int32(1)
						v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(v54)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v56)
						v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v15-v40*int32(100))&int32(65535)<<(uint(v54)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v65)
						v288 = v11 + int32(4)
					}
				}
			} else {
				v70 = base.I32_div_u_s(v15, int32(10000))
				if base.Ui32(v15) <= base.Ui32(int32(99999)) {
					v74 = v70 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v74)
					v77 = base.I32_rem_u_s(v15, int32(10000))
					v78 = int32(100)
					v79 = base.I32_div_u_s(v77, v78)
					v80 = int32(1)
					v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79<<(uint(v80)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v82)
					v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v77-v79*v78)&int32(65535)<<(uint(v80)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v91)
					v288 = v11 + int32(5)
				} else {
					v95 = int32(1)
					v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(v95)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v97)
					v101 = v15 - v70*int32(10000)
					v102 = int32(65535)
					v104 = int32(100)
					v105 = base.I32_div_u_s(v101&v102, v104)
					v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105<<(uint(v95)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v108)
					v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v101-v105*v104)&v102<<(uint(v95)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v117)
					v288 = v11 + int32(6)
				}
			}
		} else {
			if base.Ui32(v15) <= base.Ui32(int32(99999999)) {
				v124 = base.I32_div_u_s(v15, int32(1000000))
				if base.Ui32(v15) <= base.Ui32(int32(9999999)) {
					v128 = v124 + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v128)
					v131 = base.I32_rem_u_s(v15, int32(1000000))
					v132 = int32(10000)
					v133 = base.I32_div_u_s(v131, v132)
					v134 = int32(1)
					v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133<<(uint(v134)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v136)
					v140 = v131 - v133*v132
					v141 = int32(65535)
					v143 = int32(100)
					v144 = base.I32_div_u_s(v140&v141, v143)
					v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144<<(uint(v134)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v147)
					v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v140-v144*v143)&v141<<(uint(v134)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 2))) = uint16(v156)
					v288 = v11 + int32(7)
				} else {
					v160 = int32(1)
					v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v160)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v162)
					v166 = v15 - v124*int32(1000000)
					v167 = int32(10000)
					v168 = base.I32_div_u_s(v166, v167)
					v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168<<(uint(v160)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v171)
					v175 = v166 - v168*v167
					v176 = int32(65535)
					v178 = int32(100)
					v179 = base.I32_div_u_s(v175&v176, v178)
					v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179<<(uint(v160)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v182)
					v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v175-v179*v178)&v176<<(uint(v160)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v191)
					v288 = v11 + int32(8)
				}
			} else {
				v196 = base.I32_div_u_s(v15, int32(100000000))
				if base.Ui32(v15) <= base.Ui32(int32(999999999)) {
					v200 = v196 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v200)
					v203 = base.I32_rem_u_s(v15, int32(100000000))
					v204 = int32(1000000)
					v205 = base.I32_div_u_s(v203, v204)
					v206 = int32(1)
					v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205<<(uint(v206)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v208)
					v212 = v203 - v205*v204
					v213 = int32(10000)
					v214 = base.I32_div_u_s(v212, v213)
					v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214<<(uint(v206)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v217)
					v221 = v212 - v214*v213
					v222 = int32(65535)
					v224 = int32(100)
					v225 = base.I32_div_u_s(v221&v222, v224)
					v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225<<(uint(v206)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 2))) = uint16(v228)
					v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v221-v225*v224)&v222<<(uint(v206)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 2))) = uint16(v237)
					v288 = v11 + int32(9)
				} else {
					v241 = int32(1)
					v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196<<(uint(v241)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v243)
					v247 = v15 - v196*int32(100000000)
					v248 = int32(1000000)
					v249 = base.I32_div_u_s(v247, v248)
					v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249<<(uint(v241)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v252)
					v256 = v247 - v249*v248
					v257 = int32(10000)
					v258 = base.I32_div_u_s(v256, v257)
					v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258<<(uint(v241)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v261)
					v265 = v256 - v258*v257
					v266 = int32(65535)
					v268 = int32(100)
					v269 = base.I32_div_u_s(v265&v266, v268)
					v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269<<(uint(v241)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v272)
					v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v265-v269*v268)&v266<<(uint(v241)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v281)
					v288 = v11 + int32(10)
				}
			}
		}
		v626 = v288
	} else {
		if base.Ui64(int64(10000000000)) <= base.Ui64(l1) {
			v291 = int64(10000000000)
			v292 = base.I64_div_u_s(l1, v291)
			v296 = base.I32_wrap_i64(v292)
			if base.Ui32(v296) <= base.Ui32(int32(999999)) {
				if base.Ui32(v296) <= base.Ui32(int32(9999)) {
					if base.Ui32(v296) <= base.Ui32(int32(99)) {
						if base.Ui32(v296) <= base.Ui32(int32(9)) {
							v308 = v296 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v308)
							v569 = v11 + int32(1)
						} else {
							v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v314)
							v569 = v11 + int32(2)
						}
					} else {
						v319 = v296 & int32(65535)
						v321 = base.I32_div_u_s(v319, int32(100))
						if base.Ui32(v296) <= base.Ui32(int32(999)) {
							v325 = v321 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v325)
							v328 = base.I32_rem_u_s(v319, int32(100))
							v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v331)
							v569 = v11 + int32(3)
						} else {
							v335 = int32(1)
							v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321<<(uint(v335)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v337)
							v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v296-v321*int32(100))&int32(65535)<<(uint(v335)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v346)
							v569 = v11 + int32(4)
						}
					}
				} else {
					v351 = base.I32_div_u_s(v296, int32(10000))
					if base.Ui32(v296) <= base.Ui32(int32(99999)) {
						v355 = v351 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v355)
						v358 = base.I32_rem_u_s(v296, int32(10000))
						v359 = int32(100)
						v360 = base.I32_div_u_s(v358, v359)
						v361 = int32(1)
						v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360<<(uint(v361)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v363)
						v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v358-v360*v359)&int32(65535)<<(uint(v361)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v372)
						v569 = v11 + int32(5)
					} else {
						v376 = int32(1)
						v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351<<(uint(v376)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v378)
						v382 = v296 - v351*int32(10000)
						v383 = int32(65535)
						v385 = int32(100)
						v386 = base.I32_div_u_s(v382&v383, v385)
						v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386<<(uint(v376)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v389)
						v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v382-v386*v385)&v383<<(uint(v376)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v398)
						v569 = v11 + int32(6)
					}
				}
			} else {
				if base.Ui32(v296) <= base.Ui32(int32(99999999)) {
					v405 = base.I32_div_u_s(v296, int32(1000000))
					if base.Ui32(v296) <= base.Ui32(int32(9999999)) {
						v409 = v405 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v409)
						v412 = base.I32_rem_u_s(v296, int32(1000000))
						v413 = int32(10000)
						v414 = base.I32_div_u_s(v412, v413)
						v415 = int32(1)
						v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414<<(uint(v415)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v417)
						v421 = v412 - v414*v413
						v422 = int32(65535)
						v424 = int32(100)
						v425 = base.I32_div_u_s(v421&v422, v424)
						v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425<<(uint(v415)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v428)
						v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v421-v425*v424)&v422<<(uint(v415)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 2))) = uint16(v437)
						v569 = v11 + int32(7)
					} else {
						v441 = int32(1)
						v443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405<<(uint(v441)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v443)
						v447 = v296 - v405*int32(1000000)
						v448 = int32(10000)
						v449 = base.I32_div_u_s(v447, v448)
						v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449<<(uint(v441)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v452)
						v456 = v447 - v449*v448
						v457 = int32(65535)
						v459 = int32(100)
						v460 = base.I32_div_u_s(v456&v457, v459)
						v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460<<(uint(v441)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v463)
						v472 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v456-v460*v459)&v457<<(uint(v441)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v472)
						v569 = v11 + int32(8)
					}
				} else {
					v477 = base.I32_div_u_s(v296, int32(100000000))
					if base.Ui32(v296) <= base.Ui32(int32(999999999)) {
						v481 = v477 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v481)
						v484 = base.I32_rem_u_s(v296, int32(100000000))
						v485 = int32(1000000)
						v486 = base.I32_div_u_s(v484, v485)
						v487 = int32(1)
						v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486<<(uint(v487)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 2))) = uint16(v489)
						v493 = v484 - v486*v485
						v494 = int32(10000)
						v495 = base.I32_div_u_s(v493, v494)
						v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495<<(uint(v487)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 3, 2))) = uint16(v498)
						v502 = v493 - v495*v494
						v503 = int32(65535)
						v505 = int32(100)
						v506 = base.I32_div_u_s(v502&v503, v505)
						v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506<<(uint(v487)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 5, 2))) = uint16(v509)
						v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v502-v506*v505)&v503<<(uint(v487)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 2))) = uint16(v518)
						v569 = v11 + int32(9)
					} else {
						v522 = int32(1)
						v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477<<(uint(v522)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v524)
						v528 = v296 - v477*int32(100000000)
						v529 = int32(1000000)
						v530 = base.I32_div_u_s(v528, v529)
						v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530<<(uint(v522)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v533)
						v537 = v528 - v530*v529
						v538 = int32(10000)
						v539 = base.I32_div_u_s(v537, v538)
						v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539<<(uint(v522)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v542)
						v546 = v537 - v539*v538
						v547 = int32(65535)
						v549 = int32(100)
						v550 = base.I32_div_u_s(v546&v547, v549)
						v553 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550<<(uint(v522)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v553)
						v562 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v546-v550*v549)&v547<<(uint(v522)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))) = uint16(v562)
						v569 = v11 + int32(10)
					}
				}
			}
			v570 = l1 - v292*v291
			v571 = v569
		} else {
			v570 = l1
			v571 = v11
		}
		v573 = int64(100000000)
		v574 = base.I64_div_u_s(v570, v573)
		v576 = int32(1)
		v578 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v574)<<(uint(v576)%32))), 8963952, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 2))) = uint16(v578)
		v583 = base.I32_wrap_i64(v570 - v574*v573)
		v584 = int32(1000000)
		v585 = base.I32_div_u_s(v583, v584)
		v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585<<(uint(v576)%32))), 8963952, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 2, 2))) = uint16(v588)
		v592 = v583 - v585*v584
		v593 = int32(10000)
		v594 = base.I32_div_u_s(v592, v593)
		v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594<<(uint(v576)%32))), 8963952, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 4, 2))) = uint16(v597)
		v601 = v592 - v594*v593
		v602 = int32(65535)
		v604 = int32(100)
		v605 = base.I32_div_u_s(v601&v602, v604)
		v608 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605<<(uint(v576)%32))), 8963952, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 6, 2))) = uint16(v608)
		v617 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v601-v605*v604)&v602<<(uint(v576)%32))), 8963952, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 8, 2))) = uint16(v617)
		v626 = v571 + int32(10)
	}
	v627 = v626 - v11
	if base.Ui32(v627) < base.Ui32(int32(2147483640)) {
		if base.Ui32(v627) <= base.Ui32(int32(10)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v627)
			v644 = l0
			if v626 == v11 {
			} else {
				if v627 == int32(0) {
				} else {
					base.MemoryCopy(m, v644, v11, v627)
				}
			}
			v652 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644+v627)), 0, 1))) = uint8(v652)
			m.G0 = v11 + int32(32)
			return
		} else {
			v634 = v627 | int32(7)
			v637 = F__Znwm(m, v634+int32(1))
			mBase = m.M
			v638 = m.ExcPending
			if v638 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v634 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v637
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v627
				v644 = v637
				if v626 == v11 {
				} else {
					if v627 == int32(0) {
					} else {
						base.MemoryCopy(m, v644, v11, v627)
					}
				}
				v652 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644+v627)), 0, 1))) = uint8(v652)
				m.G0 = v11 + int32(32)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v658 = m.ExcPending
		if v658 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
