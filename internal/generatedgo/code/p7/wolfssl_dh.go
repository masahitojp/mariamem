package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_8192_prime(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v32 = l0
		v33 = v4
		v34 = int32(0)
		v37 = F_sp_read_radix(m, v33, int32(15927392), int32(16))
		mBase = m.M
		if v34 == int32(0) {
			if v37 == int32(0) {
				v51 = v32
			} else {
				v51 = int32(0)
			}
			return v51
		} else {
			if v37 == int32(0) {
				if v37 == int32(0) {
					v51 = v32
				} else {
					v51 = int32(0)
				}
				return v51
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
				F_wolfSSL_Free(m, v34)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v51 = int32(0)
					return v51
				}
			}
		}
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(2068))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				v51 = int32(0)
				return v51
			} else {
				v13 = int32(0)
				base.MemoryFill(m, v7, v13, int32(2068))
				v17 = v7 + int32(8)
				if v17 == v13 {
				} else {
					v21 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))) = uint16(v21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v21
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v21)
					v27 = int32(513)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 2))) = uint16(v27)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v17
				v32 = v7
				v33 = v17
				v34 = v7
				v37 = F_sp_read_radix(m, v33, int32(15927392), int32(16))
				mBase = m.M
				if v34 == int32(0) {
					if v37 == int32(0) {
						v51 = v32
					} else {
						v51 = int32(0)
					}
					return v51
				} else {
					if v37 == int32(0) {
						if v37 == int32(0) {
							v51 = v32
						} else {
							v51 = int32(0)
						}
						return v51
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						F_wolfSSL_Free(m, v34)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							v51 = int32(0)
							return v51
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_DH_generate_key(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v2
	if l0 == v2 {
		v293 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v293
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v17 == int32(0) {
		v293 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v20 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v293 = v2
	goto L1
L5:
	;
	goto L6
L6:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v67 = F_wc_InitRng(m, v11)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L27
	} else {
		goto L28
	}
L8:
	;
	if l0 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if v64 == int32(1) {
		goto L7
	} else {
		goto L24
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v35 = F_wc_FreeDhKey(m, v34)
	mBase = m.M
	v36 = int32(-1)
	v37 = F_wc_InitDhKey(m, v34)
	mBase = m.M
	if v37 != 0 {
		v60 = v36
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v64 = int32(-1)
	goto L9
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v29 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v32 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v64 = v60
	goto L9
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v38 == int32(0) {
		v60 = v36
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v34 == int32(0) {
		v60 = v36
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v43 == int32(0) {
		v60 = v36
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v46 = F_sp_copy(m, v43, v34)
	mBase = m.M
	if v46 != 0 {
		v60 = v36
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v47 == int32(0) {
		v60 = v36
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v50 == int32(0) {
		v60 = v36
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v55 = F_sp_copy(m, v50, v34+int32(2060))
	mBase = m.M
	if v55 != 0 {
		v60 = v36
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v56)
	v60 = v56
	goto L15
L24:
	;
	v293 = v2
	goto L1
L25:
	;
	if v67 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v102 != 0 {
		goto L49
	} else {
		goto L50
	}
L27:
	;
	return int32(0)
L28:
	;
	if v67 == int32(0) {
		v101 = v11
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v75 != 0 {
		v101 = int32(18997860)
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v79 = F___pthread_mutex_lock(m, int32(18998020))
	mBase = m.M
	if v79 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v80 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v80 = int32(-106)
	goto L34
L33:
	;
	v80 = int32(0)
	goto L34
L34:
	;
	goto L31
L35:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v84 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
	if v97 == int32(0) {
		v293 = v2
		goto L1
	} else {
		goto L46
	}
L38:
	;
	v94 = F___pthread_mutex_unlock(m, int32(18998020))
	mBase = m.M
	goto L43
L39:
	;
	v86 = F_wc_InitRng(m, int32(18997860))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	if v86 != 0 {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
	goto L38
L42:
	;
	goto L37
L43:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v101 = int32(18997860)
	goto L26
L47:
	;
	v279 = v274
	v280 = v275
	v282 = int32(0)
	goto L25
L48:
	;
	v107 = int32(0)
	if v103 == v107 {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v103 != 0 {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = int32(0)
	v274 = v2
	v275 = v2
	goto L47
L52:
	;
	goto L51
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v167
	if v167 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L54:
	;
	v167 = int32(0)
	goto L53
L55:
	;
	goto L56
L56:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))))
	if v113 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v167 = (v157 + int32(7)) >> (uint(int32(3)) % 32)
	goto L53
L58:
	;
	v157 = v107
	goto L57
L59:
	;
	goto L60
L60:
	;
	v125 = v113<<(uint(int32(2))%32) + v103 + int32(4)
	v127 = v113 << (uint(int32(5)) % 32)
	v128 = v113 + int32(1)
	goto L62
L61:
	;
	if base.Ui32(v129) <= base.Ui32(int32(65535)) {
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v129 != 0 {
		goto L61
	} else {
		goto L64
	}
L63:
	;
	v157 = int32(0)
	goto L57
L64:
	;
	v135 = v128 - int32(1)
	if int32(2) <= v135 {
		v125 = v125 - int32(4)
		v127 = v127 - int32(32)
		v128 = v135
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v157 = v127 - base.I32_clz(v129)
	goto L57
L67:
	;
	goto L68
L68:
	;
	if v129 < int32(0) {
		v157 = v127
		goto L57
	} else {
		goto L69
	}
L69:
	;
	v146 = v129
	v147 = v127
	goto L70
L70:
	;
	v149 = int32(1)
	v150 = v147 - v149
	v152 = v146 << (uint(v149) % 32)
	if int32(0) <= v152 {
		v146 = v152
		v147 = v150
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v157 = v150
	goto L57
L72:
	;
	goto L71
L73:
	;
	v274 = int32(0)
	v275 = v2
	goto L47
L74:
	;
	goto L75
L75:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v172 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v175 = base.I32_div_s(v172, int32(8))
	if v172 == int32(128) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v179 = v167
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v179
	v181 = F_wolfSSL_Malloc(m, v167)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L27
	} else {
		goto L82
	}
L79:
	;
	v178 = int32(21)
	goto L81
L80:
	;
	v178 = v175
	goto L81
L81:
	;
	v179 = v178
	goto L78
L82:
	;
	v183 = F_wolfSSL_Malloc(m, v179)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L27
	} else {
		goto L83
	}
L83:
	;
	if v181 == int32(0) {
		v274 = v181
		v275 = v183
		goto L47
	} else {
		goto L84
	}
L84:
	;
	if v183 == int32(0) {
		v274 = v181
		v275 = v183
		goto L47
	} else {
		goto L85
	}
L85:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v189 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4)))
	F_wolfSSL_Free(m, v189)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L27
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v193 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L88
L90:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	F_wolfSSL_Free(m, v193)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L27
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v198 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L27
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	if v198 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v200 = int32(0)
	base.MemoryFill(m, v198, v200, int32(2068))
	v204 = v198 + int32(8)
	if v204 == v200 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v198
	v222 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L27
	} else {
		goto L104
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4))) = v204
	goto L97
L99:
	;
	goto L98
L100:
	;
	goto L101
L101:
	;
	v208 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 2))) = uint16(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v208
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 1))) = uint8(v208)
	v214 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 2, 2))) = uint16(v214)
	goto L98
L102:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v272 != 0 {
		v274 = v181
		v275 = v183
		goto L47
	} else {
		goto L122
	}
L103:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v254 = F_wc_DhGenerateKeyPair(m, v249, v101, v183, v11+int32(24), v181, v11+int32(28))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L27
	} else {
		goto L114
	}
L104:
	;
	if v222 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v224 = int32(0)
	base.MemoryFill(m, v222, v224, int32(2068))
	v228 = v222 + int32(8)
	if v228 == v224 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v222
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v246 == int32(0) {
		goto L102
	} else {
		goto L113
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v222
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v244 != 0 {
		goto L103
	} else {
		goto L112
	}
L109:
	;
	goto L108
L110:
	;
	goto L111
L111:
	;
	v232 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))) = uint16(v232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 8, 4))) = v232
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 1))) = uint8(v232)
	v238 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 2, 2))) = uint16(v238)
	goto L108
L112:
	;
	goto L102
L113:
	;
	v274 = v181
	v275 = v183
	goto L47
L114:
	;
	if v254 < int32(0) {
		v274 = v181
		v275 = v183
		goto L47
	} else {
		goto L115
	}
L115:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v260 = F_wolfSSL_BN_bin2bn(m, v181, v258, v259)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L27
	} else {
		goto L116
	}
L116:
	;
	if v260 == int32(0) {
		v274 = v181
		v275 = v183
		goto L47
	} else {
		goto L117
	}
L117:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v266 = F_wolfSSL_BN_bin2bn(m, v183, v264, v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L27
	} else {
		goto L118
	}
L118:
	;
	if v266 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v274 = v181
	v275 = v183
	goto L47
L120:
	;
	goto L121
L121:
	;
	v279 = v181
	v280 = v183
	v282 = int32(1)
	goto L25
L122:
	;
	v274 = v181
	v275 = v183
	goto L47
L123:
	;
	v285 = F_wc_FreeRng(m, v101)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L27
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	if v279 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L125
L127:
	;
	F_wolfSSL_Free(m, v279)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L27
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	if v280 == int32(0) {
		v293 = v282
		goto L1
	} else {
		goto L131
	}
L130:
	;
	goto L129
L131:
	;
	F_wolfSSL_Free(m, v280)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L27
	} else {
		goto L132
	}
L132:
	;
	v293 = v282
	goto L1
}
func F_wolfSSL_DH_get0_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v9 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
			}
		}
		if l2 == int32(0) {
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v16 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16
			}
		}
	}
	return
}
