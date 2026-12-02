package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_get0_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	if l1 != 0 {
		if l0 != 0 {
			v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v7 = v5
		} else {
			v7 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	} else {
	}
	if l2 != 0 {
		if l0 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = v9
		} else {
			v11 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	} else {
	}
	if l3 != 0 {
		if l0 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v15 = v13
		} else {
			v15 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v15
	} else {
	}
	return
}
func F_wolfSSL_RSA_set0_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	v5 = int32(0)
	if l0 == v5 {
		v245 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v245
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l1|v9 == int32(0) {
		v245 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l2|v13 == int32(0) {
		v245 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	if v9 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if l2 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	F_wolfSSL_Free(m, v9)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	goto L7
L11:
	;
	return int32(0)
L12:
	;
	goto L10
L13:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v23 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	if l3 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L11
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	goto L15
L19:
	;
	goto L18
L20:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v29 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	if l0 != 0 {
		goto L58
	} else {
		goto L59
	}
L23:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	goto L22
L26:
	;
	F_wolfSSL_Free(m, v29)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L11
	} else {
		goto L55
	}
L27:
	;
	if v30 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	goto L26
L29:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 2))))
	v38 = v36 << (uint(int32(2)) % 32)
	v39 = base.AtomicFence(m)
	v41 = v30 + int32(8)
	if v41&int32(3) == int32(0) {
		v84 = v38
		v85 = v41
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v108 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))) = uint16(v108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v108
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 1))) = uint8(v108)
	goto L31
L33:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v84) {
		goto L45
	} else {
		goto L46
	}
L34:
	;
	if v36 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 1))) = uint8(v48)
	v51 = v30 + int32(9)
	if v51&int32(3) == v48 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v84 = v38 - int32(1)
	v85 = v51
	goto L33
L37:
	;
	goto L38
L38:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 9, 1))) = uint8(v58)
	v61 = v30 + int32(10)
	if v61&int32(3) == v58 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v84 = v38 - int32(2)
	v85 = v61
	goto L33
L40:
	;
	goto L41
L41:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 1))) = uint8(v68)
	v71 = v30 + int32(11)
	if v71&int32(3) == v68 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v84 = v38 - int32(3)
	v85 = v71
	goto L33
L43:
	;
	goto L44
L44:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 11, 1))) = uint8(v78)
	v84 = v38 - int32(4)
	v85 = v30 + int32(12)
	goto L33
L45:
	;
	v89 = v84 & int32(-4)
	if v89 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v95 = v84
	v96 = v85
	goto L47
L47:
	;
	if v95 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	base.MemoryFill(m, v85, int32(0), v89)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v95 = v84 & int32(3)
	v96 = v85 + v89
	goto L47
L51:
	;
	v104 = base.AtomicFence(m)
	goto L32
L52:
	;
	if v95 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	base.MemoryFill(m, v96, int32(0), v95)
	goto L51
L55:
	;
	goto L25
L56:
	;
	if v233 == int32(1) {
		v245 = int32(1)
		goto L1
	} else {
		goto L109
	}
L57:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v132 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L58:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v129 != 0 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v233 = int32(-1)
	goto L56
L61:
	;
	goto L60
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16488, 4))) = int32(0)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v160 != 0 {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16488, 4))) = int32(0)
	v233 = int32(-1)
	goto L56
L64:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v142 == int32(0) {
		goto L62
	} else {
		goto L68
	}
L65:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v135 == int32(0) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	v138 = F_sp_copy(m, v135, v129)
	mBase = m.M
	if v138 == int32(0) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L63
L68:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v145 == int32(0) {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	v150 = F_sp_copy(m, v145, v129+int32(2060))
	mBase = m.M
	if v150 == int32(0) {
		goto L62
	} else {
		goto L70
	}
L70:
	;
	goto L63
L71:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v161 != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	goto L73
L73:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v171 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16488, 4))) = int32(1)
	goto L73
L75:
	;
	v164 = F_sp_copy(m, v161, v129+int32(4120))
	mBase = m.M
	if v164 == int32(0) {
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v233 = int32(-1)
	goto L56
L78:
	;
	goto L77
L79:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v182 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L80:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v174 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v177 = F_sp_copy(m, v174, v129+int32(6180))
	mBase = m.M
	if v177 == int32(0) {
		goto L79
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v233 = int32(-1)
	goto L56
L84:
	;
	goto L83
L85:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v193 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 4, 4)))
	if v185 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v188 = F_sp_copy(m, v185, v129+int32(8240))
	mBase = m.M
	if v188 == int32(0) {
		goto L85
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v233 = int32(-1)
	goto L56
L90:
	;
	goto L89
L91:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v204 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	if v196 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v199 = F_sp_copy(m, v196, v129+int32(10300))
	mBase = m.M
	if v199 == int32(0) {
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v233 = int32(-1)
	goto L56
L96:
	;
	goto L95
L97:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v215 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L98:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v207 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v210 = F_sp_copy(m, v207, v129+int32(12360))
	mBase = m.M
	if v210 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v233 = int32(-1)
	goto L56
L102:
	;
	goto L101
L103:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v227 = int32(1)
	v228 = v226 | v227
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v228)
	v233 = v227
	goto L56
L104:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v218 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v221 = F_sp_copy(m, v218, v129+int32(14420))
	mBase = m.M
	if v221 == int32(0) {
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v233 = int32(-1)
	goto L56
L108:
	;
	goto L107
L109:
	;
	if l1 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L112
L111:
	;
	goto L112
L112:
	;
	if l2 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v240 = int32(0)
	if l3 == v240 {
		v245 = v240
		goto L1
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v245 = v240
	goto L1
}
func F_wolfSSL_RSA_up_ref(m *base.Module, l0 int32) int32 {
	var v6 int32
	_ = v6
	if l0 != 0 {
		v6 = base.AtomicRmwAdd32(m, l0+int32(44), int32(0), int32(1))
	} else {
	}
	return int32(1)
}
