package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_get0_crt_params(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
			v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v7 = v5
		} else {
			v7 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	} else {
	}
	if l2 != 0 {
		if l0 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v11 = v9
		} else {
			v11 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	} else {
	}
	if l3 != 0 {
		if l0 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v15 = v13
		} else {
			v15 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v15
	} else {
	}
	return
}
func F_wolfSSL_RSA_private_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v312 int32
	_ = v312
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l0 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v312
L2:
	;
	v312 = int32(-1)
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if l4 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	goto L2
L8:
	;
	goto L9
L9:
	;
	v22 = int32(1)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	if v23&v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	if v175&int32(1) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L11:
	;
	v136 = v19
	goto L13
L12:
	;
	if l3 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16500, 4)))
	if v137 != 0 {
		v173 = v22
		v174 = v137
		goto L10
	} else {
		goto L68
	}
L14:
	;
	if v132 != int32(1) {
		goto L2
	} else {
		goto L67
	}
L15:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v31 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v28 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v132 = int32(-1)
	goto L14
L19:
	;
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16488, 4))) = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v59 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16488, 4))) = int32(0)
	v132 = int32(-1)
	goto L14
L22:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v41 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L23:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v34 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v37 = F_sp_copy(m, v34, v28)
	mBase = m.M
	if v37 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v44 == int32(0) {
		goto L21
	} else {
		goto L27
	}
L27:
	;
	v49 = F_sp_copy(m, v44, v28+int32(2060))
	mBase = m.M
	if v49 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v60 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v70 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16488, 4))) = int32(1)
	goto L31
L33:
	;
	v63 = F_sp_copy(m, v60, v28+int32(4120))
	mBase = m.M
	if v63 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v132 = int32(-1)
	goto L14
L36:
	;
	goto L35
L37:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v81 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v73 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v76 = F_sp_copy(m, v73, v28+int32(6180))
	mBase = m.M
	if v76 == int32(0) {
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v132 = int32(-1)
	goto L14
L42:
	;
	goto L41
L43:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v92 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v84 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v87 = F_sp_copy(m, v84, v28+int32(8240))
	mBase = m.M
	if v87 == int32(0) {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v132 = int32(-1)
	goto L14
L48:
	;
	goto L47
L49:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v103 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	if v95 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v98 = F_sp_copy(m, v95, v28+int32(10300))
	mBase = m.M
	if v98 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v132 = int32(-1)
	goto L14
L54:
	;
	goto L53
L55:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v114 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v106 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v109 = F_sp_copy(m, v106, v28+int32(12360))
	mBase = m.M
	if v109 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v132 = int32(-1)
	goto L14
L60:
	;
	goto L59
L61:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v126 = int32(1)
	v127 = v125 | v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v127)
	v132 = v126
	goto L14
L62:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v117 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v120 = F_sp_copy(m, v117, v28+int32(14420))
	mBase = m.M
	if v120 == int32(0) {
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v132 = int32(-1)
	goto L14
L66:
	;
	goto L65
L67:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v136 = v135
	goto L13
L68:
	;
	v138 = F_wc_InitRng(m, v11)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	return int32(0)
L70:
	;
	if v138 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v173 = int32(0)
	v174 = v11
	goto L10
L72:
	;
	goto L73
L73:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v146 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v173 = v22
	v174 = int32(18997860)
	goto L10
L75:
	;
	goto L76
L76:
	;
	v151 = F___pthread_mutex_lock(m, int32(18998020))
	mBase = m.M
	if v151 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v152 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	v152 = int32(-106)
	goto L80
L79:
	;
	v152 = int32(0)
	goto L80
L80:
	;
	goto L77
L81:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v156 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v169 == int32(0) {
		goto L2
	} else {
		goto L92
	}
L84:
	;
	v166 = F___pthread_mutex_unlock(m, int32(18998020))
	mBase = m.M
	goto L89
L85:
	;
	v158 = F_wc_InitRng(m, int32(18997860))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L69
	} else {
		goto L86
	}
L86:
	;
	if v158 != 0 {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
	goto L84
L88:
	;
	goto L83
L89:
	;
	goto L91
L91:
	;
	goto L88
L92:
	;
	v173 = v22
	v174 = int32(18997860)
	goto L10
L93:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v299 = F_wc_RsaSSL_Sign(m, l1, l0, l2, v297, v298, v174)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L69
	} else {
		goto L155
	}
L94:
	;
	if l3 != 0 {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	goto L96
L96:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v291 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L97:
	;
	if v287 != int32(1) {
		v297 = int32(0)
		goto L93
	} else {
		goto L150
	}
L98:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v186 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L99:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v183 != 0 {
		goto L98
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v287 = int32(-1)
	goto L97
L102:
	;
	goto L101
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16488, 4))) = int32(0)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v214 != 0 {
		goto L112
	} else {
		goto L113
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16488, 4))) = int32(0)
	v287 = int32(-1)
	goto L97
L105:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v196 == int32(0) {
		goto L103
	} else {
		goto L109
	}
L106:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v189 == int32(0) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	v192 = F_sp_copy(m, v189, v183)
	mBase = m.M
	if v192 == int32(0) {
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L104
L109:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	if v199 == int32(0) {
		goto L104
	} else {
		goto L110
	}
L110:
	;
	v204 = F_sp_copy(m, v199, v183+int32(2060))
	mBase = m.M
	if v204 == int32(0) {
		goto L103
	} else {
		goto L111
	}
L111:
	;
	goto L104
L112:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4)))
	if v215 != 0 {
		goto L116
	} else {
		goto L117
	}
L113:
	;
	goto L114
L114:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v225 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16488, 4))) = int32(1)
	goto L114
L116:
	;
	v218 = F_sp_copy(m, v215, v183+int32(4120))
	mBase = m.M
	if v218 == int32(0) {
		goto L115
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v287 = int32(-1)
	goto L97
L119:
	;
	goto L118
L120:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if v236 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L121:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	if v228 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v231 = F_sp_copy(m, v228, v183+int32(6180))
	mBase = m.M
	if v231 == int32(0) {
		goto L120
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v287 = int32(-1)
	goto L97
L125:
	;
	goto L124
L126:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v247 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L127:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	if v239 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v242 = F_sp_copy(m, v239, v183+int32(8240))
	mBase = m.M
	if v242 == int32(0) {
		goto L126
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v287 = int32(-1)
	goto L97
L131:
	;
	goto L130
L132:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v258 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L133:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 4, 4)))
	if v250 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v253 = F_sp_copy(m, v250, v183+int32(10300))
	mBase = m.M
	if v253 == int32(0) {
		goto L132
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v287 = int32(-1)
	goto L97
L137:
	;
	goto L136
L138:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v269 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L139:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	if v261 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v264 = F_sp_copy(m, v261, v183+int32(12360))
	mBase = m.M
	if v264 == int32(0) {
		goto L138
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v287 = int32(-1)
	goto L97
L143:
	;
	goto L142
L144:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))))
	v281 = int32(1)
	v282 = v280 | v281
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 1))) = uint8(v282)
	v287 = v281
	goto L97
L145:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 4)))
	if v272 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v275 = F_sp_copy(m, v272, v183+int32(14420))
	mBase = m.M
	if v275 == int32(0) {
		goto L144
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v287 = int32(-1)
	goto L97
L149:
	;
	goto L148
L150:
	;
	goto L96
L151:
	;
	v297 = v296
	goto L93
L152:
	;
	v296 = int32(-173)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v295 = F_sp_unsigned_bin_size(m, v291)
	mBase = m.M
	v296 = v295
	goto L151
L155:
	;
	if v173 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v303 = F_wc_FreeRng(m, v11)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L69
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if int32(0) < v299 {
		v312 = v299
		goto L1
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	goto L2
}
func F_wolfSSL_RSA_set_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v3 | l1
	} else {
	}
	return
}
