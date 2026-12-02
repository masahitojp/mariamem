package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_INTEGER_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
		if v3&int32(1) == int32(0) {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				return
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v8 == int32(0) {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					return
				}
			} else {
				F_wolfSSL_Free(m, v8)
				mBase = m.M
				v12 = m.ExcPending
				if v12 != 0 {
					return
				} else {
					F_wolfSSL_Free(m, l0)
					mBase = m.M
					v15 = m.ExcPending
					if v15 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_ASN1_INTEGER_get(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v200 int32
	_ = v200
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v335
L2:
	;
	v335 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v18 != int32(2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v335 = int32(-1)
	goto L1
L6:
	;
	v22 = v8 + int32(12)
	v24 = v8 + int32(8)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v26 = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v26
	v37 = int32(-132)
	v39 = v34 + int32(1)
	if base.Ui32(v25) < base.Ui32(v39) {
		v200 = v37
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v218 <= int32(0) {
		goto L5
	} else {
		goto L44
	}
L8:
	;
	v218 = v200
	goto L7
L9:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v34)), 0, 1))))
	v43 = base.I32_extend8_s(v42)
	if int32(0) <= v43 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if base.Ui32(v25) < base.Ui32(v178+v181) {
		v200 = int32(-132)
		goto L8
	} else {
		goto L40
	}
L11:
	;
	v178 = v42
	v181 = v39
	goto L10
L12:
	;
	goto L13
L13:
	;
	v47 = v42 & int32(127)
	if v43 != int32(-128) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v170 = int32(-140)
	if v162 < int32(0) {
		v200 = v170
		goto L8
	} else {
		goto L38
	}
L15:
	;
	v71 = int32(3)
	v72 = v42 & v71
	if base.Ui32(v71) <= base.Ui32(v47-int32(1)) {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	v67 = v34 + int32(2)
	if base.Ui32(v25) < base.Ui32(v67) {
		v200 = v37
		goto L8
	} else {
		goto L26
	}
L17:
	;
	if v47 == int32(1) {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	v61 = v26
	goto L19
L19:
	;
	v62 = v39 + v47
	if base.Ui32(v25) < base.Ui32(v62) {
		v200 = v37
		goto L8
	} else {
		goto L24
	}
L20:
	;
	if base.Ui32(int32(4)) < base.Ui32(v47) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v218 = int32(-140)
	goto L7
L22:
	;
	goto L23
L23:
	;
	v61 = int32(1) << (uint(v47<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L19
L24:
	;
	if v47 != 0 {
		v69 = v61
		v70 = v62
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v162 = int32(0)
	v165 = v39
	v168 = v61
	goto L14
L26:
	;
	v69 = int32(128)
	v70 = v67
	goto L15
L27:
	;
	v162 = v150
	v165 = v70
	v168 = v69
	goto L14
L28:
	;
	v79 = v42 & int32(124)
	v82 = v34 + v79 + int32(1)
	v87 = v79
	goto L31
L29:
	;
	v117 = int32(0)
	v120 = v39
	goto L30
L30:
	;
	v130 = v117
	v131 = v17 + v120
	v132 = v72
	goto L35
L31:
	;
	v96 = v87 - int32(4)
	if v96 != 0 {
		v87 = v96
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v82-int32(4))), 0, 4)))
	v106 = int32(8)
	v110 = int32(base.Ui32((v100^base.I32_rotr(v100, int32(16)))&int32(-16711936))>>(uint(v106)%32)) ^ base.I32_rotr(v100, v106)
	if v72 == int32(0) {
		v150 = v110
		goto L27
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v117 = v110
	v120 = v82
	goto L30
L35:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	v141 = v138 | v130<<(uint(int32(8))%32)
	v142 = int32(1)
	v145 = v132 - v142
	if v145 != 0 {
		v130 = v141
		v131 = v131 + v142
		v132 = v145
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v150 = v141
	goto L27
L37:
	;
	goto L36
L38:
	;
	if base.Ui32(v162) < base.Ui32(v168) {
		v200 = v170
		goto L8
	} else {
		goto L39
	}
L39:
	;
	v178 = v162
	v181 = v165
	goto L10
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v181
	if v178 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v218 = int32(0)
	goto L7
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v178
	v200 = v178
	goto L8
L44:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v226 = F_wolfSSL_BN_bin2bn(m, v221+v222, v224, int32(0))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return int32(0)
L46:
	;
	if v226 == int32(0) {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	v233 = v226 + int32(4)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	if v234 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 1))) = uint8(base.B2i32(v235 != int32(0)))
	goto L50
L49:
	;
	goto L50
L50:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	if v239 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	F_wolfSSL_Free(m, v226)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L45
	} else {
		goto L86
	}
L52:
	;
	v328 = int32(0)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v243 = int32(0)
	if v239 == v243 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v304 = int32(4)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+v304)), 0, 4)))
	if v303 <= v304 {
		goto L76
	} else {
		goto L77
	}
L56:
	;
	v303 = int32(0)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 2))))
	if v249 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v303 = (v293 + int32(7)) >> (uint(int32(3)) % 32)
	goto L55
L60:
	;
	v293 = v243
	goto L59
L61:
	;
	goto L62
L62:
	;
	v261 = v249<<(uint(int32(2))%32) + v239 + int32(4)
	v263 = v249 << (uint(int32(5)) % 32)
	v264 = v249 + int32(1)
	goto L64
L63:
	;
	if base.Ui32(v265) <= base.Ui32(int32(65535)) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	if v265 != 0 {
		goto L63
	} else {
		goto L66
	}
L65:
	;
	v293 = int32(0)
	goto L59
L66:
	;
	v271 = v264 - int32(1)
	if int32(2) <= v271 {
		v261 = v261 - int32(4)
		v263 = v263 - int32(32)
		v264 = v271
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L65
L68:
	;
	v293 = v263 - base.I32_clz(v265)
	goto L59
L69:
	;
	goto L70
L70:
	;
	if v265 < int32(0) {
		v293 = v263
		goto L59
	} else {
		goto L71
	}
L71:
	;
	v282 = v265
	v283 = v263
	goto L72
L72:
	;
	v285 = int32(1)
	v286 = v283 - v285
	v288 = v282 << (uint(v285) % 32)
	if int32(0) <= v288 {
		v282 = v288
		v283 = v286
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v293 = v286
	goto L59
L74:
	;
	goto L73
L75:
	;
	v328 = v326
	goto L51
L76:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+int32(8))), 0, 4)))
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v314 == int32(1) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v318 = int32(1)
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v320 == v318 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v317 = int32(0) - v312
	goto L81
L80:
	;
	v317 = v312
	goto L81
L81:
	;
	v326 = v317
	goto L75
L82:
	;
	v323 = v318
	goto L84
L83:
	;
	v323 = int32(-1)
	goto L84
L84:
	;
	if v306 == int32(0) {
		v328 = v323
		goto L51
	} else {
		goto L85
	}
L85:
	;
	v326 = v323
	goto L75
L86:
	;
	v335 = v328
	goto L1
}
func F_wolfSSL_ASN1_INTEGER_get_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v203 int32
	_ = v203
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v2 {
		v231 = v2
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v12 == int32(0) {
			v231 = v2
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v15 <= int32(0) {
				v231 = v2
			} else {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
				if v18 != int32(2) {
					v231 = v15
				} else {
					v21 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v21
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v23
					v26 = v8 + int32(12)
					v28 = v8 + int32(8)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v23
					v40 = int32(-132)
					v42 = v37 + v21
					if base.Ui32(v15) < base.Ui32(v42) {
						v203 = v40
						v221 = v203
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v37)), 0, 1))))
						v46 = base.I32_extend8_s(v45)
						if int32(0) <= v46 {
							v181 = v45
							v184 = v42
							if base.Ui32(v15) < base.Ui32(v181+v184) {
								v203 = int32(-132)
								v221 = v203
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
								if v181 == int32(0) {
									v221 = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
									v203 = v181
									v221 = v203
								}
							}
						} else {
							v50 = v45 & int32(127)
							if v46 != int32(-128) {
								if v50 == int32(1) {
									v70 = v37 + int32(2)
									if base.Ui32(v15) < base.Ui32(v70) {
										v203 = v40
										v221 = v203
									} else {
										v72 = int32(128)
										v73 = v70
										v74 = int32(3)
										v75 = v45 & v74
										if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
											v82 = v45 & int32(124)
											v85 = v37 + v82 + int32(1)
											v90 = v82
											for {
												v99 = v90 - int32(4)
												if v99 != 0 {
													v90 = v99
													continue
												} else {
													break
												}
												break
											}
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
											v109 = int32(8)
											v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
											if v75 == int32(0) {
												v153 = v113
											} else {
												v120 = v113
												v123 = v85
												v133 = v120
												v134 = v12 + v123
												v135 = v75
												for {
													v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
													v144 = v141 | v133<<(uint(int32(8))%32)
													v145 = int32(1)
													v148 = v135 - v145
													if v148 != 0 {
														v133 = v144
														v134 = v134 + v145
														v135 = v148
														continue
													} else {
														break
													}
													break
												}
												v153 = v144
											}
										} else {
											v120 = int32(0)
											v123 = v42
											v133 = v120
											v134 = v12 + v123
											v135 = v75
											for {
												v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
												v144 = v141 | v133<<(uint(int32(8))%32)
												v145 = int32(1)
												v148 = v135 - v145
												if v148 != 0 {
													v133 = v144
													v134 = v134 + v145
													v135 = v148
													continue
												} else {
													break
												}
												break
											}
											v153 = v144
										}
										v165 = v153
										v168 = v73
										v171 = v72
										v173 = int32(-140)
										if v165 < int32(0) {
											v203 = v173
											v221 = v203
										} else {
											if base.Ui32(v165) < base.Ui32(v171) {
												v203 = v173
												v221 = v203
											} else {
												v181 = v165
												v184 = v168
												if base.Ui32(v15) < base.Ui32(v181+v184) {
													v203 = int32(-132)
													v221 = v203
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
													if v181 == int32(0) {
														v221 = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
														v203 = v181
														v221 = v203
													}
												}
											}
										}
									}
								} else {
									if base.Ui32(int32(4)) < base.Ui32(v50) {
										v221 = int32(-140)
									} else {
										v64 = int32(1) << (uint(v50<<(uint(int32(3))%32)-int32(8)) % 32)
										v65 = v42 + v50
										if base.Ui32(v15) < base.Ui32(v65) {
											v203 = v40
											v221 = v203
										} else {
											if v50 != 0 {
												v72 = v64
												v73 = v65
												v74 = int32(3)
												v75 = v45 & v74
												if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
													v82 = v45 & int32(124)
													v85 = v37 + v82 + int32(1)
													v90 = v82
													for {
														v99 = v90 - int32(4)
														if v99 != 0 {
															v90 = v99
															continue
														} else {
															break
														}
														break
													}
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
													v109 = int32(8)
													v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
													if v75 == int32(0) {
														v153 = v113
													} else {
														v120 = v113
														v123 = v85
														v133 = v120
														v134 = v12 + v123
														v135 = v75
														for {
															v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
															v144 = v141 | v133<<(uint(int32(8))%32)
															v145 = int32(1)
															v148 = v135 - v145
															if v148 != 0 {
																v133 = v144
																v134 = v134 + v145
																v135 = v148
																continue
															} else {
																break
															}
															break
														}
														v153 = v144
													}
												} else {
													v120 = int32(0)
													v123 = v42
													v133 = v120
													v134 = v12 + v123
													v135 = v75
													for {
														v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
														v144 = v141 | v133<<(uint(int32(8))%32)
														v145 = int32(1)
														v148 = v135 - v145
														if v148 != 0 {
															v133 = v144
															v134 = v134 + v145
															v135 = v148
															continue
														} else {
															break
														}
														break
													}
													v153 = v144
												}
												v165 = v153
												v168 = v73
												v171 = v72
											} else {
												v165 = int32(0)
												v168 = v42
												v171 = v64
											}
											v173 = int32(-140)
											if v165 < int32(0) {
												v203 = v173
												v221 = v203
											} else {
												if base.Ui32(v165) < base.Ui32(v171) {
													v203 = v173
													v221 = v203
												} else {
													v181 = v165
													v184 = v168
													if base.Ui32(v15) < base.Ui32(v181+v184) {
														v203 = int32(-132)
														v221 = v203
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
														if v181 == int32(0) {
															v221 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
															v203 = v181
															v221 = v203
														}
													}
												}
											}
										}
									}
								}
							} else {
								v64 = v23
								v65 = v42 + v50
								if base.Ui32(v15) < base.Ui32(v65) {
									v203 = v40
									v221 = v203
								} else {
									if v50 != 0 {
										v72 = v64
										v73 = v65
										v74 = int32(3)
										v75 = v45 & v74
										if base.Ui32(v74) <= base.Ui32(v50-int32(1)) {
											v82 = v45 & int32(124)
											v85 = v37 + v82 + int32(1)
											v90 = v82
											for {
												v99 = v90 - int32(4)
												if v99 != 0 {
													v90 = v99
													continue
												} else {
													break
												}
												break
											}
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v85-int32(4))), 0, 4)))
											v109 = int32(8)
											v113 = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v109)%32)) ^ base.I32_rotr(v103, v109)
											if v75 == int32(0) {
												v153 = v113
											} else {
												v120 = v113
												v123 = v85
												v133 = v120
												v134 = v12 + v123
												v135 = v75
												for {
													v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
													v144 = v141 | v133<<(uint(int32(8))%32)
													v145 = int32(1)
													v148 = v135 - v145
													if v148 != 0 {
														v133 = v144
														v134 = v134 + v145
														v135 = v148
														continue
													} else {
														break
													}
													break
												}
												v153 = v144
											}
										} else {
											v120 = int32(0)
											v123 = v42
											v133 = v120
											v134 = v12 + v123
											v135 = v75
											for {
												v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
												v144 = v141 | v133<<(uint(int32(8))%32)
												v145 = int32(1)
												v148 = v135 - v145
												if v148 != 0 {
													v133 = v144
													v134 = v134 + v145
													v135 = v148
													continue
												} else {
													break
												}
												break
											}
											v153 = v144
										}
										v165 = v153
										v168 = v73
										v171 = v72
									} else {
										v165 = int32(0)
										v168 = v42
										v171 = v64
									}
									v173 = int32(-140)
									if v165 < int32(0) {
										v203 = v173
										v221 = v203
									} else {
										if base.Ui32(v165) < base.Ui32(v171) {
											v203 = v173
											v221 = v203
										} else {
											v181 = v165
											v184 = v168
											if base.Ui32(v15) < base.Ui32(v181+v184) {
												v203 = int32(-132)
												v221 = v203
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v184
												if v181 == int32(0) {
													v221 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v181
													v203 = v181
													v221 = v203
												}
											}
										}
									}
								}
							}
						}
					}
					v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v221 < int32(0) {
						v231 = v222
					} else {
						v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
						v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						if v225+v226 == v222 {
							v229 = v225
						} else {
							v229 = v222
						}
						v231 = v229
					}
				}
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v231
}
func F_wolfSSL_ASN1_TIME_adj(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = base.I64_extend_i32_s(l3) + (base.I64_extend_i32_s(l2)*int64(86400) + l1)
	v23 = F_GetFormattedTime(m, v9+int32(8), v9+int32(16), int32(25))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 <= int32(0) {
			v73 = int32(0)
			m.G0 = v9 + int32(48)
			return v73
		} else {
			if l0 != 0 {
				v42 = l0
				v45 = F_strlen(m, v9+int32(16))
				mBase = m.M
				if v42 == int32(0) {
					if l0 == v42 {
						v73 = v42
						m.G0 = v9 + int32(48)
						return v73
					} else {
						if v45 < int32(32) {
							v73 = v42
							m.G0 = v9 + int32(48)
							return v73
						} else {
							if v42 == int32(0) {
								v73 = int32(0)
								m.G0 = v9 + int32(48)
								return v73
							} else {
								F_wolfSSL_Free(m, v42)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									v73 = int32(0)
									m.G0 = v9 + int32(48)
									return v73
								}
							}
						}
					}
				} else {
					if int32(31) < v45 {
						if l0 == v42 {
							v73 = v42
							m.G0 = v9 + int32(48)
							return v73
						} else {
							if v45 < int32(32) {
								v73 = v42
								m.G0 = v9 + int32(48)
								return v73
							} else {
								if v42 == int32(0) {
									v73 = int32(0)
									m.G0 = v9 + int32(48)
									return v73
								} else {
									F_wolfSSL_Free(m, v42)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										v73 = int32(0)
										m.G0 = v9 + int32(48)
										return v73
									}
								}
							}
						}
					} else {
						v51 = v45 + int32(1)
						if v51 != 0 {
							base.MemoryCopy(m, v42, v9+int32(16), v51)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
						if v51 == int32(14) {
							v60 = int32(23)
						} else {
							v60 = int32(24)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
						v73 = v42
						m.G0 = v9 + int32(48)
						return v73
					}
				}
			} else {
				v30 = F_wolfSSL_Malloc(m, int32(40))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v42 = int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = int64(0)
						v37, v37__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v30, int32(16), v37, v37__h)
						base.Simd_p_v128_store(m, v30, int32(0), v6, v6__h)
						v42 = v30
					}
					v45 = F_strlen(m, v9+int32(16))
					mBase = m.M
					if v42 == int32(0) {
						if l0 == v42 {
							v73 = v42
							m.G0 = v9 + int32(48)
							return v73
						} else {
							if v45 < int32(32) {
								v73 = v42
								m.G0 = v9 + int32(48)
								return v73
							} else {
								if v42 == int32(0) {
									v73 = int32(0)
									m.G0 = v9 + int32(48)
									return v73
								} else {
									F_wolfSSL_Free(m, v42)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										v73 = int32(0)
										m.G0 = v9 + int32(48)
										return v73
									}
								}
							}
						}
					} else {
						if int32(31) < v45 {
							if l0 == v42 {
								v73 = v42
								m.G0 = v9 + int32(48)
								return v73
							} else {
								if v45 < int32(32) {
									v73 = v42
									m.G0 = v9 + int32(48)
									return v73
								} else {
									if v42 == int32(0) {
										v73 = int32(0)
										m.G0 = v9 + int32(48)
										return v73
									} else {
										F_wolfSSL_Free(m, v42)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v73 = int32(0)
											m.G0 = v9 + int32(48)
											return v73
										}
									}
								}
							}
						} else {
							v51 = v45 + int32(1)
							if v51 != 0 {
								base.MemoryCopy(m, v42, v9+int32(16), v51)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 4))) = v45
							if v51 == int32(14) {
								v60 = int32(23)
							} else {
								v60 = int32(24)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 36, 4))) = v60
							v73 = v42
							m.G0 = v9 + int32(48)
							return v73
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_TYPE_get(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v2 = int32(0)
	if l0 == v2 {
		v12 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		switch v6 - int32(1) {
		case 0, 4:
			v12 = v6
		default:
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v9 == int32(0) {
				v12 = v2
			} else {
				v12 = v6
			}
		}
	}
	return v12
}
