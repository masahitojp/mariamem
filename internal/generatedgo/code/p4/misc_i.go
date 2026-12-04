package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Indent(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v9)
	v11 = int32(128)
	if v11 <= l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v11
	goto L3
L2:
	;
	v14 = l1
	goto L3
L3:
	;
	if l1 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v7 + int32(16)
	return v14 - v36
L5:
	;
	v36 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v20 = int32(0)
	goto L8
L8:
	;
	v26 = F_wolfSSL_BIO_write(m, l0, v7+int32(15), int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v36 = v14
	goto L4
L10:
	;
	return int32(0)
L11:
	;
	if v26 < int32(0) {
		v36 = v20
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v33 = v20 + int32(1)
	if v14 != v33 {
		v20 = v33
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
}
func F_InitCiphers(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v6 int32
	_ = v6
	v2 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v2
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4492, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))) = uint8(v6)
	return
}
func F_InitDecodedCRL(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	base.MemoryFill(m, l0, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = l1
	return
}
func F_InitDecodedCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	v5, v5__h = 0x0, 0x0
	if l0 != 0 {
		v6 = int32(0)
		base.MemoryFill(m, l0, v6, int32(1420))
		v9, v9__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(1272), v9, v9__h)
		v12 = int32(12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1148, 1))) = uint8(v12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 1))) = uint8(v12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 1))) = uint8(v12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))) = uint8(v12)
		v20 = int32(19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1100, 1))) = uint8(v20)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 1))) = uint8(v12)
		v24 = int32(127)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))) = uint16(v24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4))) = l1
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v12)
		base.Simd_p_v128_store(m, l0, int32(1256), v5, v5__h)
		base.Simd_p_v128_store(m, l0, int32(1288), v5, v5__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = int32(-2)
	} else {
	}
	return
}
func F_InitDecodedCert_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v6, v6__h = 0x0, 0x0
	if l0 != 0 {
		v7 = int32(0)
		base.MemoryFill(m, l0, v7, int32(1420))
		v10, v10__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(1272), v10, v10__h)
		v13 = int32(12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1148, 1))) = uint8(v13)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 1))) = uint8(v13)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 1))) = uint8(v13)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))) = uint8(v13)
		v21 = int32(19)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1100, 1))) = uint8(v21)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 1))) = uint8(v13)
		v25 = int32(127)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))) = uint16(v25)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 852, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4))) = l1
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 477, 1))) = uint8(v7)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v13)
		base.Simd_p_v128_store(m, l0, int32(1256), v6, v6__h)
		base.Simd_p_v128_store(m, l0, int32(1288), v6, v6__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1276, 4))) = l4
	} else {
	}
	return
}
func F_InitSSL_Ctx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	v14 = l0 + int32(4)
	base.MemoryFill(m, v14, v4, int32(360))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = int32(500)
	if l2 != 0 {
		v20 = l2
	} else {
		v20 = l0
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v23)
	v27 = int32(0)
	v29 = F_pthread_mutex_init(m, v14, v27)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v23
	if v29 != 0 {
		v34 = int32(-106)
	} else {
		v34 = v27
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v34
	v36 = int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 2))) = uint16(v36)
	v38 = int32(28)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 2))) = uint16(v38)
	v40 = int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 134, 2))) = uint16(v40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 4))) = int32(67108992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(-2)
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v46)
	v48 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v48)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	if v50 == int32(1) {
		v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))))
		v55 = v53 | int32(10240)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 2))) = uint16(v55)
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))))
		v59 = v57 | int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 127, 1))) = uint8(v59)
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = int32(-2)
	v63 = F_wolfSSL_CertManagerNew_ex(m, l2)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v63
		if v63 == int32(0) {
			v131 = int32(-359)
			m.G0 = v9 + int32(16)
			return v131
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v63
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 124, 4))) = l0 + int32(276)
			v76 = F_wolfSSL_Malloc(m, int32(336))
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v76
				v79 = int32(-125)
				if v76 == int32(0) {
					v131 = v79
					m.G0 = v9 + int32(16)
					return v131
				} else {
					base.MemoryFill(m, v76, int32(0), int32(336))
					v86 = F_wolfSSL_Malloc(m, int32(28))
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = v86
						if v86 == int32(0) {
							v131 = v79
							m.G0 = v9 + int32(16)
							return v131
						} else {
							v91 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4))) = v91
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = int64(0)
							v95, v95__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v86, v91, v95, v95__h)
							v99 = F_wolfSSL_Malloc(m, int32(336))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v99
								if v99 == int32(0) {
									v131 = v79
								} else {
									v104 = int32(0)
									base.MemoryFill(m, v99, v104, int32(336))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
									v113 = F_pthread_mutex_init(m, v107+int32(4), v104)
									mBase = m.M
									if v113 != 0 {
										v131 = int32(-106)
									} else {
										v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
										if v116 != int32(1) {
										} else {
											v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
											if v119 != int32(3) {
											} else {
												v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
												if v122 == int32(0) {
												} else {
													v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
													v127 = v125 | int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v127)
												}
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = l2
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v131 = v130
									}
								}
								m.G0 = v9 + int32(16)
								return v131
							}
						}
					}
				}
			}
		}
	}
}
func F_InitSSL_Suites(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v819 int32
	_ = v819
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v901 int32
	_ = v901
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v938 int32
	_ = v938
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v987 int32
	_ = v987
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 == int32(0) {
		v987 = int32(-173)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		if v20&int32(768) == int32(0) {
			v39 = int32(8388608)
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
			v30 = (v26 - int32(9)) & int32(255)
			if base.Ui32(int32(8)) < base.Ui32(v30) {
				v39 = int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32)+int32(15921536))), 0, 4)))
				v39 = v37
			}
		}
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v39 | v40&int32(-8388609)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v45 != 0 {
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 2))) = uint16(v46)
			v48 = int32(1)
			v49 = v40 & v48
			v51 = int32(base.Ui32(v20) >> (uint(int32(31)) % 32))
			v55 = int32(base.Ui32(v20)>>(uint(int32(29))%32)) & v48
			v59 = int32(base.Ui32(v20)>>(uint(int32(8))%32)) & int32(3)
			if v59 == int32(0) {
				v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 2))) = uint16(v62)
				v65 = v12 + int32(4)
				v70 = int32(base.Ui32(v20)>>(uint(int32(30))%32)) & int32(1)
				if v45 == int32(0) {
				} else {
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))))
					if v84&int32(1) != 0 {
					} else {
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
						v88 = int32(3)
						v89 = base.B2i32(v87 == v88)
						v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
						v93 = v89 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v90))
						if base.B2i32(base.Ui32(v88) < base.Ui32(v90))&v89 != 0 {
							v97 = int32(531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 2))) = uint16(v97)
							v104 = int32(275)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6, 2))) = uint16(v104)
							v109 = int32(787)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(8))), 0, 2))) = uint16(v109)
							v117 = int32(1)
							v119 = int32(6)
						} else {
							v117 = int32(1)
							v119 = int32(0)
						}
						v120 = int32(0)
						v129 = base.B2i32(v55 != v120) & v93
						if v129 == v120 {
							v148 = v119
							v151 = v120
						} else {
							v133 = v45 + int32(4)
							v135 = int32(11456)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v119)), 0, 2))) = uint16(v135)
							v138 = v119 + int32(2)
							if v117 == int32(0) {
								v148 = v138
								v151 = int32(0)
							} else {
								v143 = int32(11200)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v133)), 0, 2))) = uint16(v143)
								v148 = v119 + int32(4)
								v151 = int32(1)
							}
						}
						v152 = int32(0)
						v154 = int32(1) & (base.B2i32(v49 == v120) | int32(0))
						v158 = (v154 | base.B2i32(v51 != v152)) & v93
						if v158 == v152 {
							v174 = v148
							v176 = v120
						} else {
							v162 = int32(12480)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v148)), 4, 2))) = uint16(v162)
							v165 = v148 + int32(2)
							if v117 == int32(0) {
								v174 = v165
								v176 = v120
							} else {
								v169 = int32(12224)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v165)), 4, 2))) = uint16(v169)
								v174 = v148 + int32(4)
								v176 = int32(1)
							}
						}
						v177 = v93 & v154
						v178 = int32(0)
						v183 = v154 & (base.B2i32(v70 != v178) & v93)
						if v183 == v178 {
							v202 = v174
							v205 = v178
						} else {
							v187 = v45 + int32(4)
							v189 = int32(40704)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v174)), 0, 2))) = uint16(v189)
							v192 = v174 + int32(2)
							if v117 == int32(0) {
								v202 = v192
								v205 = int32(0)
							} else {
								v197 = int32(40448)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v187)), 0, 2))) = uint16(v197)
								v202 = v174 + int32(4)
								v205 = int32(1)
							}
						}
						v208 = int32(1) & v177
						if v208 == int32(0) {
							v226 = v202
							v228 = v178
						} else {
							v212 = v45 + int32(4)
							v214 = int32(40192)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v202)), 0, 2))) = uint16(v214)
							v217 = v202 + int32(2)
							if v117 == int32(0) {
								v226 = v217
								v228 = v178
							} else {
								v221 = int32(39936)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v212)), 0, 2))) = uint16(v221)
								v226 = v202 + int32(4)
								v228 = int32(1)
							}
						}
						if v129 != 0 {
							v231 = int32(43468)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v226)), 4, 2))) = uint16(v231)
							v235 = v226 + int32(2)
						} else {
							v235 = v226
						}
						if v158 != 0 {
							v237 = int32(43212)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v235)), 4, 2))) = uint16(v237)
							v241 = v235 + int32(2)
						} else {
							v241 = v235
						}
						if v177 != 0 {
							v243 = int32(43724)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v241)), 4, 2))) = uint16(v243)
							v247 = v241 + int32(2)
						} else {
							v247 = v241
						}
						if v176 != 0 {
							v249 = int32(10176)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v247)), 4, 2))) = uint16(v249)
							v253 = v247 + int32(2)
						} else {
							v253 = v247
						}
						if v151 != 0 {
							v255 = int32(9152)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v253)), 4, 2))) = uint16(v255)
							v259 = v253 + int32(2)
						} else {
							v259 = v253
						}
						if v158 != 0 {
							v263 = int32(10432)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v259)), 4, 2))) = uint16(v263)
							v267 = v259 + int32(2)
						} else {
							v267 = v259
						}
						v268 = base.B2i32(v90 != int32(0)) & v89
						if v129 != 0 {
							v270 = int32(9408)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v267)), 4, 2))) = uint16(v270)
							v274 = v267 + int32(2)
						} else {
							v274 = v267
						}
						v277 = base.B2i32(v55 != int32(0)) & v268
						v280 = v277 & int32(1)
						if v280 != 0 {
							v282 = int32(2752)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v274)), 4, 2))) = uint16(v282)
							v286 = v274 + int32(2)
						} else {
							v286 = v274
						}
						if v117&v277 == int32(0) {
							v297 = v286
						} else {
							v293 = int32(2496)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v286)), 4, 2))) = uint16(v293)
							v297 = v286 + int32(2)
						}
						if v280 != 0 {
							v301 = int32(2240)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v297&int32(65535))), 4, 2))) = uint16(v301)
							v305 = v297 + int32(2)
						} else {
							v305 = v297
						}
						v309 = (v154 | base.B2i32(v51 != int32(0))) & v268
						v312 = v309 & int32(1)
						if v312 != 0 {
							v316 = int32(5312)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v305&int32(65535))), 4, 2))) = uint16(v316)
							v320 = v305 + int32(2)
						} else {
							v320 = v305
						}
						if v309&v117 == int32(0) {
							v333 = v320
						} else {
							v329 = int32(5056)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v320&int32(65535))), 4, 2))) = uint16(v329)
							v333 = v320 + int32(2)
						}
						if v312 != 0 {
							v337 = int32(4800)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v333&int32(65535))), 4, 2))) = uint16(v337)
							v341 = v333 + int32(2)
						} else {
							v341 = v333
						}
						if v183 != 0 {
							v345 = int32(27392)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v341&int32(65535))), 4, 2))) = uint16(v345)
							v349 = v341 + int32(2)
						} else {
							v349 = v341
						}
						if v205 != 0 {
							v353 = int32(26368)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v349&int32(65535))), 4, 2))) = uint16(v353)
							v357 = v349 + int32(2)
						} else {
							v357 = v349
						}
						v361 = v154 & (base.B2i32(v70 != int32(0)) & v268)
						v364 = v361 & int32(1)
						if v364 != 0 {
							v368 = int32(14592)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v357&int32(65535))), 4, 2))) = uint16(v368)
							v372 = v357 + int32(2)
						} else {
							v372 = v357
						}
						if v361&v117 == int32(0) {
							v385 = v372
						} else {
							v381 = int32(13056)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v372&int32(65535))), 4, 2))) = uint16(v381)
							v385 = v372 + int32(2)
						}
						if v364 != 0 {
							v389 = int32(5632)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v385&int32(65535))), 4, 2))) = uint16(v389)
							v393 = v385 + int32(2)
						} else {
							v393 = v385
						}
						if v208 != 0 {
							v397 = int32(15616)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v393&int32(65535))), 4, 2))) = uint16(v397)
							v401 = v393 + int32(2)
						} else {
							v401 = v393
						}
						if v228 != 0 {
							v406 = int32(15360)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v401&int32(65535))), 4, 2))) = uint16(v406)
							v410 = v401 + int32(2)
						} else {
							v410 = v401
						}
						v413 = int32(1) & (v154 & v268)
						if v413 == int32(0) {
							v425 = v410
						} else {
							v421 = int32(13568)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v410&int32(65535))), 4, 2))) = uint16(v421)
							v425 = v410 + int32(2)
						}
						if v413&v117 == int32(0) {
							v438 = v425
						} else {
							v434 = int32(12032)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v425&int32(65535))), 4, 2))) = uint16(v434)
							v438 = v425 + int32(2)
						}
						if v129 != 0 {
							v442 = int32(5324)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v438&int32(65535))), 4, 2))) = uint16(v442)
							v446 = v438 + int32(2)
						} else {
							v446 = v438
						}
						if v158 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v446&int32(65535))), 4, 4))) = int32(365695948)
							v454 = v446 + int32(4)
						} else {
							v454 = v446
						}
						if int32(1)&v154 == int32(0) {
							v469 = v454
						} else {
							v465 = int32(2560)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v454&int32(65535))), 4, 2))) = uint16(v465)
							v469 = v454 + int32(2)
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))) = uint16(v469)
						v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 2))))
						if v471 != 0 {
						} else {
							v472 = int32(1800)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 312, 2))) = uint16(v472)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 304, 8))) = int64(216739047832617734)
							if v93 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 322, 4))) = int32(151520264)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 314, 8))) = int64(722833272295917064)
								v484 = int32(22)
							} else {
								v484 = int32(10)
							}
							v485 = v484 + (v45 + int32(304))
							v486 = int32(258)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 8, 2))) = uint16(v486)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 8))) = int64(72903135676662022)
							v491 = v484 + int32(10)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 2))) = uint16(v491)
						}
					}
				}
			} else {
				v513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 6, 2))) = uint16(v513)
				v516 = v12 + int32(6)
				if v45 == int32(0) {
				} else {
					v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))))
					if v531&int32(1) != 0 {
					} else {
						v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
						v535 = int32(3)
						v536 = base.B2i32(v534 == v535)
						v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 1, 1))))
						v540 = v536 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v537))
						if base.B2i32(base.Ui32(v535) < base.Ui32(v537))&v536 != 0 {
							v544 = int32(531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 2))) = uint16(v544)
							v551 = int32(275)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 6, 2))) = uint16(v551)
							v556 = int32(787)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(8))), 0, 2))) = uint16(v556)
							v564 = int32(1)
							v566 = int32(6)
						} else {
							v564 = int32(1)
							v566 = int32(0)
						}
						v567 = int32(0)
						v576 = base.B2i32(v55 != v567) & v540
						if v576 == v567 {
							v595 = v566
							v598 = v567
						} else {
							v580 = v45 + int32(4)
							v582 = int32(11456)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580+v566)), 0, 2))) = uint16(v582)
							v585 = v566 + int32(2)
							if v564 == int32(0) {
								v595 = v585
								v598 = int32(0)
							} else {
								v590 = int32(11200)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+v580)), 0, 2))) = uint16(v590)
								v595 = v566 + int32(4)
								v598 = int32(1)
							}
						}
						v599 = int32(0)
						v601 = int32(1) & (base.B2i32(v49 == v567) | base.B2i32(v59 != v567))
						v605 = (v601 | base.B2i32(v51 != v599)) & v540
						if v605 == v599 {
							v621 = v595
							v623 = v567
						} else {
							v609 = int32(12480)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v595)), 4, 2))) = uint16(v609)
							v612 = v595 + int32(2)
							if v564 == int32(0) {
								v621 = v612
								v623 = v567
							} else {
								v616 = int32(12224)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v612)), 4, 2))) = uint16(v616)
								v621 = v595 + int32(4)
								v623 = int32(1)
							}
						}
						v624 = v540 & v601
						v625 = int32(0)
						v630 = v601 & (int32(1) & v540)
						if v630 == v625 {
							v649 = v621
							v652 = v625
						} else {
							v634 = v45 + int32(4)
							v636 = int32(40704)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v621)), 0, 2))) = uint16(v636)
							v639 = v621 + int32(2)
							if v564 == int32(0) {
								v649 = v639
								v652 = int32(0)
							} else {
								v644 = int32(40448)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639+v634)), 0, 2))) = uint16(v644)
								v649 = v621 + int32(4)
								v652 = int32(1)
							}
						}
						v655 = int32(1) & v624
						if v655 == int32(0) {
							v673 = v649
							v675 = v625
						} else {
							v659 = v45 + int32(4)
							v661 = int32(40192)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659+v649)), 0, 2))) = uint16(v661)
							v664 = v649 + int32(2)
							if v564 == int32(0) {
								v673 = v664
								v675 = v625
							} else {
								v668 = int32(39936)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v659)), 0, 2))) = uint16(v668)
								v673 = v649 + int32(4)
								v675 = int32(1)
							}
						}
						if v576 != 0 {
							v678 = int32(43468)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v673)), 4, 2))) = uint16(v678)
							v682 = v673 + int32(2)
						} else {
							v682 = v673
						}
						if v605 != 0 {
							v684 = int32(43212)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v682)), 4, 2))) = uint16(v684)
							v688 = v682 + int32(2)
						} else {
							v688 = v682
						}
						if v624 != 0 {
							v690 = int32(43724)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v688)), 4, 2))) = uint16(v690)
							v694 = v688 + int32(2)
						} else {
							v694 = v688
						}
						if v623 != 0 {
							v696 = int32(10176)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v694)), 4, 2))) = uint16(v696)
							v700 = v694 + int32(2)
						} else {
							v700 = v694
						}
						if v598 != 0 {
							v702 = int32(9152)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v700)), 4, 2))) = uint16(v702)
							v706 = v700 + int32(2)
						} else {
							v706 = v700
						}
						if v605 != 0 {
							v710 = int32(10432)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v706)), 4, 2))) = uint16(v710)
							v714 = v706 + int32(2)
						} else {
							v714 = v706
						}
						v715 = base.B2i32(v537 != int32(0)) & v536
						if v576 != 0 {
							v717 = int32(9408)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v714)), 4, 2))) = uint16(v717)
							v721 = v714 + int32(2)
						} else {
							v721 = v714
						}
						v724 = base.B2i32(v55 != int32(0)) & v715
						v727 = v724 & int32(1)
						if v727 != 0 {
							v729 = int32(2752)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v721)), 4, 2))) = uint16(v729)
							v733 = v721 + int32(2)
						} else {
							v733 = v721
						}
						if v564&v724 == int32(0) {
							v744 = v733
						} else {
							v740 = int32(2496)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v733)), 4, 2))) = uint16(v740)
							v744 = v733 + int32(2)
						}
						if v727 != 0 {
							v748 = int32(2240)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v744&int32(65535))), 4, 2))) = uint16(v748)
							v752 = v744 + int32(2)
						} else {
							v752 = v744
						}
						v756 = (v601 | base.B2i32(v51 != int32(0))) & v715
						v759 = v756 & int32(1)
						if v759 != 0 {
							v763 = int32(5312)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v752&int32(65535))), 4, 2))) = uint16(v763)
							v767 = v752 + int32(2)
						} else {
							v767 = v752
						}
						if v756&v564 == int32(0) {
							v780 = v767
						} else {
							v776 = int32(5056)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v767&int32(65535))), 4, 2))) = uint16(v776)
							v780 = v767 + int32(2)
						}
						if v759 != 0 {
							v784 = int32(4800)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v780&int32(65535))), 4, 2))) = uint16(v784)
							v788 = v780 + int32(2)
						} else {
							v788 = v780
						}
						if v630 != 0 {
							v792 = int32(27392)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v788&int32(65535))), 4, 2))) = uint16(v792)
							v796 = v788 + int32(2)
						} else {
							v796 = v788
						}
						if v652 != 0 {
							v800 = int32(26368)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v796&int32(65535))), 4, 2))) = uint16(v800)
							v804 = v796 + int32(2)
						} else {
							v804 = v796
						}
						v806 = int32(1)
						v808 = v601 & (v806 & v715)
						v811 = v808 & v806
						if v811 != 0 {
							v815 = int32(14592)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v804&int32(65535))), 4, 2))) = uint16(v815)
							v819 = v804 + int32(2)
						} else {
							v819 = v804
						}
						if v808&v564 == int32(0) {
							v832 = v819
						} else {
							v828 = int32(13056)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v819&int32(65535))), 4, 2))) = uint16(v828)
							v832 = v819 + int32(2)
						}
						if v811 != 0 {
							v836 = int32(5632)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v832&int32(65535))), 4, 2))) = uint16(v836)
							v840 = v832 + int32(2)
						} else {
							v840 = v832
						}
						if v655 != 0 {
							v844 = int32(15616)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v840&int32(65535))), 4, 2))) = uint16(v844)
							v848 = v840 + int32(2)
						} else {
							v848 = v840
						}
						if v675 != 0 {
							v853 = int32(15360)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v848&int32(65535))), 4, 2))) = uint16(v853)
							v857 = v848 + int32(2)
						} else {
							v857 = v848
						}
						v860 = int32(1) & (v601 & v715)
						if v860 == int32(0) {
							v872 = v857
						} else {
							v868 = int32(13568)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v857&int32(65535))), 4, 2))) = uint16(v868)
							v872 = v857 + int32(2)
						}
						if v860&v564 == int32(0) {
							v885 = v872
						} else {
							v881 = int32(12032)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v872&int32(65535))), 4, 2))) = uint16(v881)
							v885 = v872 + int32(2)
						}
						if v576 != 0 {
							v889 = int32(5324)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v885&int32(65535))), 4, 2))) = uint16(v889)
							v893 = v885 + int32(2)
						} else {
							v893 = v885
						}
						if v605 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v893&int32(65535))), 4, 4))) = int32(365695948)
							v901 = v893 + int32(4)
						} else {
							v901 = v893
						}
						if int32(1)&v601 == int32(0) {
							v916 = v901
						} else {
							v912 = int32(2560)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v901&int32(65535))), 4, 2))) = uint16(v912)
							v916 = v901 + int32(2)
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))) = uint16(v916)
						v918 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 2))))
						if v918 != 0 {
						} else {
							v919 = int32(1800)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 312, 2))) = uint16(v919)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 304, 8))) = int64(216739047832617734)
							if v540 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 322, 4))) = int32(151520264)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 314, 8))) = int64(722833272295917064)
								v931 = int32(22)
							} else {
								v931 = int32(10)
							}
							v932 = v931 + (v45 + int32(304))
							v933 = int32(258)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 8, 2))) = uint16(v933)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 0, 8))) = int64(72903135676662022)
							v938 = v931 + int32(10)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 2))) = uint16(v938)
						}
					}
				}
			}
			v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v961 = v960
		} else {
			v961 = v20
		}
		if v18 != 0 {
			v987 = int32(1)
		} else {
			if v961&int32(768) != 0 {
				v987 = int32(1)
			} else {
				v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
				if v968 != 0 {
					v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 4)))
					if v969 != 0 {
						v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						if v973 != 0 {
							v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
							if v974 != 0 {
								v987 = int32(1)
							} else {
								v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
								if v976 != 0 {
									v987 = int32(1)
								} else {
									v987 = int32(-317)
								}
							}
						} else {
							v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
							if v976 != 0 {
								v987 = int32(1)
							} else {
								v987 = int32(-317)
							}
						}
					} else {
						v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 80, 4)))
						if v971 != 0 {
							v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
							if v973 != 0 {
								v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
								if v974 != 0 {
									v987 = int32(1)
								} else {
									v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
									if v976 != 0 {
										v987 = int32(1)
									} else {
										v987 = int32(-317)
									}
								}
							} else {
								v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
								if v976 != 0 {
									v987 = int32(1)
								} else {
									v987 = int32(-317)
								}
							}
						} else {
							v987 = int32(-317)
						}
					}
				} else {
					v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 80, 4)))
					if v971 != 0 {
						v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						if v973 != 0 {
							v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 4)))
							if v974 != 0 {
								v987 = int32(1)
							} else {
								v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
								if v976 != 0 {
									v987 = int32(1)
								} else {
									v987 = int32(-317)
								}
							}
						} else {
							v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4)))
							if v976 != 0 {
								v987 = int32(1)
							} else {
								v987 = int32(-317)
							}
						}
					} else {
						v987 = int32(-317)
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(16)
	return v987
}
func F___iswcntrl_l(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0) < base.Ui32(int32(32))) | base.B2i32(base.Ui32(l0-int32(127)) < base.Ui32(int32(33))) | base.B2i32(l0&int32(-2) == int32(8232)) | base.B2i32(base.Ui32(l0-int32(65529)) < base.Ui32(int32(3)))
}
func F___isxdigit_l(m *base.Module, l0 int32) int32 {
	return base.B2i32(base.Ui32(l0-int32(48)) < base.Ui32(int32(10))) | base.B2i32(base.Ui32(l0|int32(32)-int32(97)) < base.Ui32(int32(6)))
}
func F_is_file_marker(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541952, 0, 4)))
	return base.B2i32(l0 == v3)
}
func F_is_prefix(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	v7 = l0
	v8 = l1
	goto L2
L1:
	;
	return v24
L2:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v12 == int32(0) {
		v24 = int32(1)
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v24 = int32(0)
	goto L1
L4:
	;
	v15 = int32(1)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v12 == v17 {
		v7 = v7 + v15
		v8 = v8 + v15
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
}
