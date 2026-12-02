package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_cli_fetch_lengths(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v4 = int32(0)
	if l2&int32(1) != 0 {
		v26 = l0
		v27 = v4
		v28 = v4
		v29 = l1
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v13 == int32(0) {
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
			v20 = v16
			v21 = v16
		} else {
			v20 = v13
			v21 = l0
		}
		v22 = int32(4)
		v26 = l0 + v22
		v27 = v20
		v28 = v21
		v29 = l1 + v22
	}
	if l2&int32(1073741823) != 0 {
		v35 = v26
		v37 = v29 - int32(4)
		v38 = v27
		v39 = v28
		for {
			v44 = v37 + int32(4)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
			if v45 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(0)
				v57 = v38
				v58 = v39
			} else {
				if v38 == int32(0) {
					v57 = v45
					v58 = v35
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v45 + (v38 ^ int32(-1))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
					v57 = v56
					v58 = v35
				}
			}
			v60 = v35 + int32(4)
			v62 = v37 + int32(8)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
			if v63 != 0 {
				if v57 == int32(0) {
					v73 = v63
					v74 = v60
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v63 + (v57 ^ int32(-1))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
					v73 = v70
					v74 = v60
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
				v73 = v57
				v74 = v58
			}
			if v62 != l1+l2<<(uint(int32(2))%32) {
				v35 = v35 + int32(8)
				v37 = v62
				v38 = v73
				v39 = v74
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v268 int32
	_ = v268
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = int32(0)
	goto L6
L1:
	;
	m.G0 = v14 + int32(16)
	return v268
L2:
	;
	v268 = int32(-1)
	goto L1
L3:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v255 & int32(-9)
	goto L2
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2000)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548384, 0, 4)))
	v248 = F___stpcpy(m, l0+int32(95), v247)
	mBase = m.M
	goto L67
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v67
	v161 = v33 - int32(2)
	v163 = v60 + int32(3)
	if v66&int32(512) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v27 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2027)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v155 = F___stpcpy(m, l0+int32(95), v154)
	mBase = m.M
	goto L39
L8:
	;
	v29 = F_my_net_read_packet_reallen(m, l0, int32(0), l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v33 = v18
	goto L10
L10:
	;
	v34 = int32(1)
	if base.Ui32(v33+v34) <= base.Ui32(v34) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	return int32(0)
L12:
	;
	v33 = v29
	goto L10
L13:
	;
	F_end_server(m, l0)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v61 != int32(255) {
		v268 = v33
		goto L1
	} else {
		goto L22
	}
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v42 == int32(1153) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v45 = int32(2020)
	goto L19
L18:
	;
	v45 = int32(2013)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45<<(uint(int32(2))%32)+int32(18540384))), 0, 4)))
	v56 = F___stpcpy(m, l0+int32(95), v55)
	mBase = m.M
	goto L20
L20:
	;
	v59 = F___stpcpy(m, l0+int32(607), v48)
	mBase = m.M
	goto L21
L21:
	;
	goto L2
L22:
	;
	if base.Ui32(v33) < base.Ui32(int32(4)) {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 2))))
	if v67 != int32(65535) {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	if v66&int32(536870912) == int32(0) {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v33) < base.Ui32(int32(8)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	goto L7
L27:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	if v76 == int32(0) {
		v18 = v33
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	if v79 == int32(0) {
		v18 = v33
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(8))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v60 + int32(9)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 6, 2))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 5, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))))
	v92 = v14 + int32(12)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if base.Ui32(v96) <= base.Ui32(int32(250)) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if base.Ui32(v33+v60) < base.Ui32(v127+v128) {
		goto L26
	} else {
		goto L38
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v95 + int32(1)
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	v127 = v102
	goto L30
L32:
	;
	goto L33
L33:
	;
	switch v96 - int32(251) {
	case 0:
		goto L37
	case 1:
		goto L36
	case 2:
		goto L35
	default:
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v95 + int32(9)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1, 4)))
	v127 = v126
	goto L30
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v95 + int32(4)
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1, 2))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(3))), 0, 1))))
	v127 = v116 | v119<<(uint(int32(16))%32)
	goto L30
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v95 + int32(3)
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 1, 2))))
	v127 = v112
	goto L30
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v95 + int32(1)
	v127 = int32(-1)
	goto L30
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
	m.T0[v139].(func(*base.Module, int32, int32, int32, float64, int32, int32))(m, l0, v90, v89, base.F64_div(base.F64_convert_i32_u(v84<<(uint(int32(16))%32)|v88), float64(1000)), v128, v127)
	mBase = m.M
	v18 = v33
	goto L6
L39:
	;
	v158 = F___stpcpy(m, l0+int32(607), v150)
	mBase = m.M
	goto L40
L40:
	;
	goto L2
L41:
	;
	v210 = l0 + int32(95)
	v211 = int32(511)
	if base.Ui32(v211) <= base.Ui32(v161) {
		goto L55
	} else {
		goto L56
	}
L42:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v207 = F___stpcpy(m, l0+int32(607), v206)
	mBase = m.M
	goto L54
L43:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v168 != int32(35) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	goto L47
L45:
	;
	v208 = v60 + int32(9)
	goto L41
L46:
	;
	goto L45
L47:
	;
	v177 = l0 + int32(607)
	v178 = v60 + int32(4)
	v179 = int32(5)
	goto L50
L49:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))) = uint8(v195)
	goto L46
L50:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v181)
	if v181 == int32(0) {
		goto L46
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	v185 = int32(1)
	v186 = v177 + v185
	v190 = v179 - v185
	if v190 != 0 {
		v177 = v186
		v178 = v178 + v185
		v179 = v190
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v208 = v163
	goto L41
L55:
	;
	v214 = v211
	goto L57
L56:
	;
	v214 = v161
	goto L57
L57:
	;
	if v214 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L3
L59:
	;
	goto L58
L60:
	;
	v216 = v210
	v217 = v208
	v218 = v214
	goto L63
L61:
	;
	v230 = v210
	goto L62
L62:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v234)
	goto L59
L63:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v220)
	if v220 == int32(0) {
		goto L59
	} else {
		goto L65
	}
L64:
	;
	v230 = v225
	goto L62
L65:
	;
	v224 = int32(1)
	v225 = v216 + v224
	v229 = v218 - v224
	if v229 != 0 {
		v216 = v225
		v217 = v217 + v224
		v218 = v229
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v251 = F___stpcpy(m, l0+int32(607), v243)
	mBase = m.M
	goto L68
L68:
	;
	goto L3
}
func F_cli_unbuffered_fetch(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v3 = F_cli_safe_read(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 == int32(-1) {
			return int32(1)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
			if v15 != int32(254) {
				v18 = v11 + int32(1)
			} else {
				v18 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v18
			return int32(0)
		}
	}
}
