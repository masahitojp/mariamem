package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Histogram_binary11find_bucketEdb(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	v4 = int32(0)
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v13 == v12 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = int32(65535)
	goto L3
L2:
	;
	v16 = v12
	goto L3
L3:
	;
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = v16
	goto L6
L5:
	;
	v18 = int32(255)
	goto L6
L6:
	;
	v21 = base.I32_trunc_sat_f64_u(base.F64_mul(l1, base.F64_convert_i32_u(v18)))
	switch v13 {
	case 0:
		goto L10
	case 1:
		goto L9
	default:
		v92 = v4
		goto L7
	}
L7:
	;
	switch v13 {
	case 0:
		goto L31
	case 1:
		goto L30
	default:
		v107 = v4
		goto L29
	}
L8:
	;
	v28 = int32(base.Ui32(v26) >> (uint(int32(1)) % 32))
	if v28 == int32(0) {
		v92 = v4
		goto L7
	} else {
		goto L11
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = int32(base.Ui32(v23) >> (uint(int32(1)) % 32))
	goto L8
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = v22
	goto L8
L11:
	;
	v37 = v28
	v39 = int32(0)
	v42 = v26 - int32(1)
	goto L12
L12:
	;
	switch v13 {
	case 0:
		goto L16
	case 1:
		goto L15
	default:
		v53 = int32(0)
		goto L14
	}
L13:
	;
	v92 = v84
	goto L7
L14:
	;
	if v53 == v21 {
		v92 = v37
		goto L7
	} else {
		goto L17
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v37<<(uint(int32(1))%32))), 0, 2))))
	v53 = v52
	goto L14
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v37)), 0, 1))))
	v53 = v47
	goto L14
L17:
	;
	switch v13 {
	case 0:
		goto L22
	case 1:
		goto L21
	default:
		goto L19
	}
L18:
	;
	v81 = v80 - v78
	v82 = int32(2)
	v83 = base.I32_div_s(v81, v82)
	v84 = v83 + v78
	if base.Ui32(v82) < base.Ui32(v81+int32(1)) {
		v37 = v84
		v39 = v78
		v42 = v80
		goto L12
	} else {
		goto L28
	}
L19:
	;
	v66 = v37 + int32(1)
	switch v13 {
	case 0:
		goto L26
	case 1:
		goto L25
	default:
		v76 = int32(0)
		goto L24
	}
L20:
	;
	if base.Ui32(v63) <= base.Ui32(v21) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v37<<(uint(int32(1))%32))), 0, 2))))
	v63 = v62
	goto L20
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v37)), 0, 1))))
	v63 = v57
	goto L20
L23:
	;
	v78 = v39
	v80 = v37
	goto L18
L24:
	;
	if base.Ui32(v21) <= base.Ui32(v76) {
		v92 = v37
		goto L7
	} else {
		goto L27
	}
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v66<<(uint(int32(1))%32))), 0, 2))))
	v76 = v75
	goto L24
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v66)), 0, 1))))
	v76 = v70
	goto L24
L27:
	;
	v78 = v66
	v80 = v42
	goto L18
L28:
	;
	goto L13
L29:
	;
	if base.Ui32(v107) < base.Ui32(v21) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v92<<(uint(int32(1))%32))), 0, 2))))
	v107 = v106
	goto L29
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v92)), 0, 1))))
	v107 = v101
	goto L29
L32:
	;
	switch v13 {
	case 0:
		goto L37
	case 1:
		goto L36
	default:
		v114 = int32(0)
		goto L35
	}
L33:
	;
	v119 = v92
	goto L34
L34:
	;
	switch v13 {
	case 0:
		goto L40
	case 1:
		goto L39
	default:
		v130 = int32(0)
		goto L38
	}
L35:
	;
	v119 = v92 + base.B2i32(base.Ui32(v92) < base.Ui32(v114-int32(1)))
	goto L34
L36:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v114 = int32(base.Ui32(v111) >> (uint(int32(1)) % 32))
	goto L35
L37:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v114 = v110
	goto L35
L38:
	;
	if v130 != v21 {
		v257 = v119
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v119<<(uint(int32(1))%32))), 0, 2))))
	v130 = v129
	goto L38
L40:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v119)), 0, 1))))
	v130 = v124
	goto L38
L41:
	;
	return v257
L42:
	;
	if l2 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	switch v13 {
	case 0:
		goto L47
	case 1:
		goto L46
	default:
		v257 = v119
		goto L41
	}
L44:
	;
	goto L45
L45:
	;
	switch v13 {
	case 0:
		goto L70
	case 1:
		goto L71
	default:
		goto L68
	}
L46:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v166 = int32(1)
	v167 = int32(base.Ui32(v165) >> (uint(v166) % 32))
	v169 = v119 + v166
	if base.Ui32(v169) < base.Ui32(v167) {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v136 = v119 + int32(1)
	if base.Ui32(v136) < base.Ui32(v134) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v138 = v134
	goto L50
L49:
	;
	v138 = v136
	goto L50
L50:
	;
	v140 = v138 - int32(1)
	if base.Ui32(v134) <= base.Ui32(v136) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return v140
L52:
	;
	goto L53
L53:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v149 = v119
	goto L54
L54:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(1)+v149)), 0, 1))))
	if v21 != v157 {
		v257 = v149
		goto L41
	} else {
		goto L56
	}
L55:
	;
	return v140
L56:
	;
	if base.Ui32(v149+int32(2)) < base.Ui32(v134) {
		v149 = v149 + int32(1)
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v171 = v167
	goto L60
L59:
	;
	v171 = v169
	goto L60
L60:
	;
	v173 = v171 - int32(1)
	if base.Ui32(v167) <= base.Ui32(v169) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	return v173
L62:
	;
	goto L63
L63:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v185 = v119
	v186 = v176 + v119<<(uint(int32(1))%32) + int32(2)
	goto L64
L64:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 2))))
	if v21 != v192 {
		v257 = v185
		goto L41
	} else {
		goto L66
	}
L65:
	;
	return v173
L66:
	;
	v194 = int32(2)
	if base.Ui32(v185+v194) < base.Ui32(v167) {
		v185 = v185 + int32(1)
		v186 = v186 + v194
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L65
L68:
	;
	if v21 != 0 {
		goto L84
	} else {
		goto L85
	}
L69:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v237 = v119
	v238 = v228 + v119<<(uint(int32(1))%32) - int32(2)
	goto L80
L70:
	;
	if v119 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	if v119 != 0 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	return int32(0)
L73:
	;
	return int32(0)
L74:
	;
	goto L75
L75:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v214 = v119
	goto L76
L76:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+(v208-int32(1)))), 0, 1))))
	if v21 != v222 {
		v257 = v214
		goto L41
	} else {
		goto L78
	}
L77:
	;
	return int32(0)
L78:
	;
	v225 = v214 - int32(1)
	if v225 != 0 {
		v214 = v225
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 2))))
	if v21 != v244 {
		v257 = v237
		goto L41
	} else {
		goto L82
	}
L81:
	;
	return int32(0)
L82:
	;
	v249 = v237 - int32(1)
	if v249 != 0 {
		v237 = v249
		v238 = v238 - int32(2)
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v253 = v119
	goto L86
L85:
	;
	v253 = int32(0)
	goto L86
L86:
	;
	v257 = v253
	goto L41
}
func F__ZN16Histogram_binary5parseEP11st_mem_rootPKcS3_P5FieldS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l6
	v9 = F_alloc_root(m, l1, l6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
		if v9 == int32(0) {
		} else {
			if l6 == int32(0) {
			} else {
				base.MemoryCopy(m, v9, l5, l6)
			}
		}
		return base.B2i32(v9 == int32(0))
	}
}
func F__ZN16Histogram_binary9get_widthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v3 {
	case 0:
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		return v4
	case 1:
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v9 = int32(base.Ui32(v6) >> (uint(int32(1)) % 32))
		return v9
	default:
		v9 = int32(0)
		return v9
	}
}
