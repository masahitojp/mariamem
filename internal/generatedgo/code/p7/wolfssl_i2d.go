package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_PrivateKey_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
		return v37
	} else {
		if l1 == int32(0) {
			v37 = v3
			return v37
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v11 == int32(0) {
				v37 = v3
				return v37
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 2))))
				if v15 < v11 {
					v18 = v15
				} else {
					v18 = int32(0)
				}
				v19 = v11 - v18
				v20 = F_wolfSSL_Malloc(m, v19)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 == int32(0) {
						v37 = v3
						return v37
					} else {
						if v19 != 0 {
							base.MemoryCopy(m, v20, v14+v18, v19)
						} else {
						}
						if v19 <= int32(0) {
							v37 = v3
							return v37
						} else {
							v30 = F_wolfSSL_BIO_write(m, l0, v20, v19)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								F_wolfSSL_Free(m, v20)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									v37 = base.B2i32(v19 == v30)
									return v37
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_X509_NAME_canon(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(2304)
	m.G0 = v12
	if l0 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(2304)
	return v335
L2:
	;
	v335 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	base.MemoryFill(m, v12, int32(0), int32(2304))
	v26 = l0 + int32(608)
	v27 = v3
	v28 = v3
	goto L6
L5:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L11
	} else {
		goto L163
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if int32(0) < v31 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if l1 == int32(0) {
		v335 = v141
		goto L1
	} else {
		goto L64
	}
L8:
	;
	v35 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v141 = v27
	goto L10
L10:
	;
	v147 = v28 + int32(144)
	if v147 != int32(2304) {
		v26 = v26 + int32(20)
		v27 = v141
		v28 = v147
		goto L6
	} else {
		goto L63
	}
L11:
	;
	return int32(0)
L12:
	;
	if v35 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v335 = int32(-125)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v42 = int32(0)
	base.MemoryFill(m, v35, v42, int32(88))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(8))), 0, 4)))
	if v47 == v42 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v50 = F_wolfSSL_ASN1_STRING_canon(m, v35, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if v50 != int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	if v54 <= int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	if v71 != 0 {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L11
	} else {
		goto L26
	}
L22:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 1))))
	if v57&int32(1) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	if v62 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	F_wolfSSL_Free(m, v62)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v335 = int32(0)
	goto L1
L27:
	;
	v73 = int32(4)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-v73)), 0, 4)))
	switch v75 - v73 {
	case 0:
		goto L47
	case 1:
		goto L38
	case 2:
		goto L46
	case 3:
		goto L45
	case 4:
		goto L44
	case 5:
		goto L43
	case 6:
		goto L42
	case 7:
		goto L41
	case 8, 9, 12, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto L31
	case 10:
		v97 = int32(3)
		goto L30
	case 11:
		goto L36
	case 13:
		goto L34
	case 21:
		goto L35
	case 44:
		goto L40
	case 46:
		goto L39
	default:
		goto L48
	}
L28:
	;
	v121 = v27
	goto L29
L29:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	if v123 <= int32(0) {
		goto L57
	} else {
		goto L58
	}
L30:
	;
	v99 = int32(12)
	v103 = F_EncodeName(m, v12+v28, v71, v99, v97, v99)
	mBase = m.M
	goto L49
L31:
	;
	v97 = int32(255)
	goto L30
L32:
	;
	v97 = int32(19)
	goto L30
L33:
	;
	v97 = int32(20)
	goto L30
L34:
	;
	v97 = int32(17)
	goto L30
L35:
	;
	v97 = int32(25)
	goto L30
L36:
	;
	v97 = int32(15)
	goto L30
L37:
	;
	v97 = int32(18)
	goto L30
L38:
	;
	v97 = int32(5)
	goto L30
L39:
	;
	v97 = int32(151)
	goto L30
L40:
	;
	v97 = int32(152)
	goto L30
L41:
	;
	v97 = int32(11)
	goto L30
L42:
	;
	v97 = int32(10)
	goto L30
L43:
	;
	v97 = int32(9)
	goto L30
L44:
	;
	v97 = int32(8)
	goto L30
L45:
	;
	v97 = int32(7)
	goto L30
L46:
	;
	v97 = int32(6)
	goto L30
L47:
	;
	v97 = int32(4)
	goto L30
L48:
	;
	switch v75 - int32(458) {
	case 0:
		goto L37
	default:
		goto L31
	case 2:
		goto L33
	case 4:
		goto L32
	}
L49:
	;
	if v103 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	if v106 <= int32(0) {
		goto L5
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v121 = v103 + v27
	goto L29
L53:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 1))))
	if v109&int32(1) == int32(0) {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	if v114 == int32(0) {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	F_wolfSSL_Free(m, v114)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L11
	} else {
		goto L56
	}
L56:
	;
	goto L5
L57:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L11
	} else {
		goto L62
	}
L58:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 1))))
	if v126&int32(1) == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 76, 4)))
	if v131 == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	F_wolfSSL_Free(m, v131)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L11
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v141 = v121
	goto L10
L63:
	;
	goto L7
L64:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v152 != 0 {
		v157 = v152
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v158 != 0 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v153 = F_wolfSSL_Malloc(m, v141)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L11
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v153
	if v153 != 0 {
		v157 = v153
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v335 = int32(-125)
	goto L1
L69:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v159 != 0 {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v166 = int32(0)
	goto L71
L71:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4)))
	if v167 != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	base.MemoryCopy(m, v157, v12+int32(16), v159)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v166 = v163
	goto L71
L75:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	if v168 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v175 = v166
	goto L77
L77:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
	if v177 != 0 {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	base.MemoryCopy(m, v166+v157, v12+int32(160), v168)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	v175 = v173 + v166
	goto L77
L81:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 292, 4)))
	if v178 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v185 = v175
	goto L83
L83:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 444, 4)))
	if v187 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	base.MemoryCopy(m, v175+v157, v12+int32(304), v178)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 292, 4)))
	v185 = v183 + v175
	goto L83
L87:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 436, 4)))
	if v188 != 0 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v195 = v185
	goto L89
L89:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 588, 4)))
	if v197 != 0 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	base.MemoryCopy(m, v185+v157, v12+int32(448), v188)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 436, 4)))
	v195 = v193 + v185
	goto L89
L93:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 4)))
	if v198 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v205 = v195
	goto L95
L95:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 732, 4)))
	if v207 != 0 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	base.MemoryCopy(m, v195+v157, v12+int32(592), v198)
	goto L98
L97:
	;
	goto L98
L98:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 580, 4)))
	v205 = v203 + v195
	goto L95
L99:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 724, 4)))
	if v208 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v215 = v205
	goto L101
L101:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 876, 4)))
	if v217 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	base.MemoryCopy(m, v205+v157, v12+int32(736), v208)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 724, 4)))
	v215 = v213 + v205
	goto L101
L105:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 868, 4)))
	if v218 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v225 = v215
	goto L107
L107:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1020, 4)))
	if v227 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	base.MemoryCopy(m, v215+v157, v12+int32(880), v218)
	goto L110
L109:
	;
	goto L110
L110:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 868, 4)))
	v225 = v223 + v215
	goto L107
L111:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1012, 4)))
	if v228 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v235 = v225
	goto L113
L113:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1164, 4)))
	if v237 != 0 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	base.MemoryCopy(m, v225+v157, v12+int32(1024), v228)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1012, 4)))
	v235 = v233 + v225
	goto L113
L117:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1156, 4)))
	if v238 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v245 = v235
	goto L119
L119:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1308, 4)))
	if v247 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	base.MemoryCopy(m, v235+v157, v12+int32(1168), v238)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1156, 4)))
	v245 = v243 + v235
	goto L119
L123:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1300, 4)))
	if v248 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v255 = v245
	goto L125
L125:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1452, 4)))
	if v257 != 0 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	base.MemoryCopy(m, v245+v157, v12+int32(1312), v248)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1300, 4)))
	v255 = v253 + v245
	goto L125
L129:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1444, 4)))
	if v258 != 0 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v265 = v255
	goto L131
L131:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1596, 4)))
	if v267 != 0 {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	base.MemoryCopy(m, v255+v157, v12+int32(1456), v258)
	goto L134
L133:
	;
	goto L134
L134:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1444, 4)))
	v265 = v263 + v255
	goto L131
L135:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1588, 4)))
	if v268 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v275 = v265
	goto L137
L137:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1740, 4)))
	if v277 != 0 {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	base.MemoryCopy(m, v265+v157, v12+int32(1600), v268)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1588, 4)))
	v275 = v273 + v265
	goto L137
L141:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1732, 4)))
	if v278 != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v285 = v275
	goto L143
L143:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1884, 4)))
	if v287 != 0 {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	base.MemoryCopy(m, v275+v157, v12+int32(1744), v278)
	goto L146
L145:
	;
	goto L146
L146:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1732, 4)))
	v285 = v283 + v275
	goto L143
L147:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1876, 4)))
	if v288 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v295 = v285
	goto L149
L149:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2028, 4)))
	if v297 != 0 {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	base.MemoryCopy(m, v285+v157, v12+int32(1888), v288)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1876, 4)))
	v295 = v293 + v285
	goto L149
L153:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2020, 4)))
	if v298 != 0 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	v305 = v295
	goto L155
L155:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2172, 4)))
	if v307 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L156:
	;
	base.MemoryCopy(m, v295+v157, v12+int32(2032), v298)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2020, 4)))
	v305 = v303 + v295
	goto L155
L159:
	;
	if v152 == int32(0) {
		v335 = v141
		goto L1
	} else {
		goto L162
	}
L160:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2164, 4)))
	if v310 == int32(0) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	base.MemoryCopy(m, v305+v157, v12+int32(2176), v310)
	goto L159
L162:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v320 + v141
	v335 = v141
	goto L1
L163:
	;
	v335 = int32(-1)
	goto L1
}
