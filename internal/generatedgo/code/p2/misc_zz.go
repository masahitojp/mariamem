package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZZN18Rows_event_factory3getI31Write_rows_compressed_log_eventEES_vENUlP3THDP5TABLEybE_8__invokeES3_S5_yb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473136, 0, 4)))
	v12 = F_my_malloc(m, int32(200), int32(24))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v22 = int32(0)
		v23 = int32(m.ExcTag)
		v24 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F_my_free(m, v22)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			{
				m.ExcTag = uint32(v23)
				m.ExcVals[0] = uint64(v24)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
		v16 = F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m, v12, l0, l1, l2, v14, l3, int32(23))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			v22 = v12
			v23 = int32(m.ExcTag)
			v24 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F_my_free(m, v22)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v23)
					m.ExcVals[0] = uint64(v24)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4))) = int32(166)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16754776)
			return v16
		}
	}
}
func F__ZZN18Rows_event_factory3getI32Delete_rows_compressed_log_eventEES_vENUlP3THDP5TABLEybE_8__invokeES3_S5_yb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473136, 0, 4)))
	v12 = F_my_malloc(m, int32(200), int32(24))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v22 = int32(0)
		v23 = int32(m.ExcTag)
		v24 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F_my_free(m, v22)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			{
				m.ExcTag = uint32(v23)
				m.ExcVals[0] = uint64(v24)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
		v16 = F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m, v12, l0, l1, l2, v14, l3, int32(25))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			v22 = v12
			v23 = int32(m.ExcTag)
			v24 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F_my_free(m, v22)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v23)
					m.ExcVals[0] = uint64(v24)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4))) = int32(168)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16754904)
			return v16
		}
	}
}
func F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179, v179__h uint64
	_, _ = v179, v179__h
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = v12 & int32(16777215)
	if v14 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v82 != 0 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = v17 + int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v20) < base.Ui32(v19) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v22].(func(*base.Module, int32, int32))(m, l1, v19)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v30 = v17
	v31 = v19
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v30)), 0, 1))) = uint8(v12)
	v37 = int32(base.Ui32(v14) >> (uint(int32(8)) % 32))
	if v37 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v30 = v27
	v31 = v27 + int32(1)
	goto L5
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v42 = v40 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v43) < base.Ui32(v42) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v45].(func(*base.Module, int32, int32))(m, l1, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	v51 = v40
	v52 = v42
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v51)), 0, 1))) = uint8(v37)
	v58 = int32(base.Ui32(v14) >> (uint(int32(16)) % 32))
	if v58 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v51 = v48
	v52 = v48 + int32(1)
	goto L11
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v63 = v61 + int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v64) < base.Ui32(v63) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v66].(func(*base.Module, int32, int32))(m, l1, v63)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	v72 = v61
	v73 = v63
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v72)), 0, 1))) = uint8(v58)
	goto L1
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v72 = v69
	v73 = v69 + int32(1)
	goto L16
L18:
	;
	v86 = v82
	goto L21
L19:
	;
	goto L20
L20:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v125 != v126 {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v96 = v94 + int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v97) < base.Ui32(v96) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v99].(func(*base.Module, int32, int32))(m, l1, v96)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	v105 = v94
	v106 = v96
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v110 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v105)), 0, 1))) = uint8(v110)
	v113 = v86 - int32(1)
	if v113 != 0 {
		v86 = v113
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v105 = v102
	v106 = v102 + int32(1)
	goto L25
L27:
	;
	goto L22
L28:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v131 = v128
	v136 = v125
	goto L31
L29:
	;
	goto L30
L30:
	;
	return l1
L31:
	;
	v140 = v126 - v136
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v141-v131) < base.Ui32(v140) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v145].(func(*base.Module, int32, int32))(m, l1, v131+v140)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L6
	} else {
		goto L36
	}
L34:
	;
	v153 = v131
	v155 = v140
	goto L35
L35:
	;
	if v155 != 0 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v150 = v148 - v149
	if base.Ui32(v140) < base.Ui32(v150) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v152 = v140
	goto L39
L38:
	;
	v152 = v150
	goto L39
L39:
	;
	v153 = v149
	v155 = v152
	goto L35
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v157 = v156 + v153
	v158 = int32(0)
	if base.Ui32(v155) < base.Ui32(int32(16)) {
		v197 = v158
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v298 = v153
	goto L42
L42:
	;
	v299 = v298 + v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v299
	v301 = v155 + v136
	if v301 != v126 {
		v131 = v299
		v136 = v301
		goto L31
	} else {
		goto L61
	}
L43:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v298 = v286
	goto L42
L44:
	;
	v201 = v155 & int32(3)
	if v201 != 0 {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v136-(v153+v156)) {
		v197 = v158
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v166 = v155 & int32(-16)
	v167 = v166
	v169 = v136
	v170 = v157
	goto L47
L47:
	;
	v178 = int32(0)
	base.Simd_p_fx0(m, v169, v170)
	v182 = int32(16)
	v187 = v167 - v182
	if v187 != 0 {
		v167 = v187
		v169 = v169 + v182
		v170 = v170 + v182
		goto L47
	} else {
		goto L49
	}
L48:
	;
	if v155 == v166 {
		goto L43
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v197 = v166
	goto L44
L51:
	;
	v204 = v197
	v205 = v201
	goto L54
L52:
	;
	v223 = v197
	goto L53
L53:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v197-v155) {
		goto L43
	} else {
		goto L57
	}
L54:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v136)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v157)), 0, 1))) = uint8(v215)
	v217 = int32(1)
	v218 = v204 + v217
	v220 = v205 - v217
	if v220 != 0 {
		v204 = v218
		v205 = v220
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v223 = v218
	goto L53
L56:
	;
	goto L55
L57:
	;
	v239 = v157
	v241 = v136
	v245 = v155
	goto L58
L58:
	;
	v246 = v223 + v239
	v247 = v223 + v241
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v248)
	v250 = int32(1)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v250)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v250)), 0, 1))) = uint8(v254)
	v256 = int32(2)
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v256)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v256)), 0, 1))) = uint8(v260)
	v262 = int32(3)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v262)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v262)), 0, 1))) = uint8(v266)
	v268 = int32(4)
	v273 = v245 - v268
	if v223 != v273 {
		v239 = v239 + v268
		v241 = v241 + v268
		v245 = v273
		goto L58
	} else {
		goto L60
	}
L59:
	;
	goto L43
L60:
	;
	goto L59
L61:
	;
	goto L32
}
func F__ZZNK28Type_handler_datetime_common27convert_item_for_comparisonEP3THDP4ItemPKS2_EN13Count_handler16handle_conditionES1_jPKcPN21Sql_state_errno_level18enum_warning_levelES8_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	if l2 != int32(1441) {
		if l2 != int32(1292) {
			v20 = int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13 + int32(1)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v20 = base.B2i32(int32(0) < v17)
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13 + int32(1)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v20 = base.B2i32(int32(0) < v17)
	}
	return v20
}
