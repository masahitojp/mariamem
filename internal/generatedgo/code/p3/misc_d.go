package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeAsymKeyPublic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v7
	if l3 == v7 {
		v132 = int32(-173)
	} else {
		v21 = v10 + int32(8)
		v23 = v10 + int32(4)
		v25 = v10 + int32(12)
		v26 = int32(0)
		v31 = m.G0
		v33 = v31 - int32(112)
		m.G0 = v33
		v35 = int32(-173)
		if v25 == v26 {
			v110 = v35
		} else {
			if v23 == int32(0) {
				v110 = v35
			} else {
				if v21 == int32(0) {
					v110 = v35
				} else {
					if l1 == int32(0) {
						v110 = v35
					} else {
						if l0 == int32(0) {
							v110 = v35
						} else {
							if l2 == int32(0) {
								v110 = v35
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								base.MemoryFill(m, v33, int32(0), int32(112))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								if v52 <= int32(2058777634) {
									switch v52 - int32(2025223203) {
									case 0:
										v74 = int32(15940108)
										v76 = v74
										v77 = int32(9)
									case 1, 2, 3, 4:
										v76 = v26
										v77 = v26
									case 5:
										v74 = int32(15940117)
										v76 = v74
										v77 = int32(9)
									default:
										if v52 != int32(826901527) {
											v76 = v26
											v77 = v26
										} else {
											v76 = int32(15940126)
											v77 = int32(7)
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 4))) = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4))) = v76
									v80 = int32(6)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 1))) = uint8(v80)
								} else {
									if v52 == int32(2058777635) {
										v74 = int32(15940136)
										v76 = v74
										v77 = int32(9)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 4))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4))) = v76
										v80 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 1))) = uint8(v80)
									} else {
										if v52 == int32(2140104148) {
											v76 = int32(15940133)
											v77 = int32(3)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 4))) = v77
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4))) = v76
											v80 = int32(6)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 1))) = uint8(v80)
										} else {
											if v52 != int32(2147483647) {
												v76 = v26
												v77 = v26
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 4))) = v77
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 4))) = v76
												v80 = int32(6)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 1))) = uint8(v80)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4))) = int32(2)
											}
										}
									}
								}
								v87 = F_GetASN_Items(m, int32(15940720), v33, int32(4), int32(1), l0, l1, l2)
								mBase = m.M
								v88 = int32(-140)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v89 != l2 {
									v110 = v88
								} else {
									if v87 != 0 {
										v110 = v88
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
										if v92 == int32(2147483647) {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 76, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v95
										} else {
										}
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
										if v97+v98-(v100+l0) != l2-v48 {
											v110 = v88
										} else {
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v104
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 92, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v106
											v110 = int32(0)
										}
									}
								}
							}
						}
					}
				}
			}
		}
		m.G0 = v33 + int32(112)
		if v110 != 0 {
			v132 = v110
		} else {
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if base.Ui32(v120) < base.Ui32(v119) {
				v122 = int32(-132)
			} else {
				v122 = int32(0)
			}
			if base.Ui32(v120) < base.Ui32(v119) {
				v132 = v122
			} else {
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				if v124 == int32(0) {
					v132 = v122
				} else {
					if v119 != 0 {
						base.MemoryCopy(m, l3, v124, v119)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v119
					v132 = int32(0)
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v132
}
func F_DecodeSubtree(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v323 int32
	_ = v323
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(128)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v4
	if l1 == v4 {
		v323 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(128)
	return v323
L2:
	;
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))) = uint8(v23)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))) = uint8(v23)
	v40 = int32(1)
	goto L3
L3:
	;
	v43 = v17 + int32(16)
	v44 = int32(0)
	base.MemoryFill(m, v43, v44, int32(112))
	v47 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 1))) = uint8(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = int32(15940800)
	v51 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 1))) = uint8(v51)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 1))) = uint8(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v17 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4))) = v17 + int32(10)
	v68 = F_GetASN_Items(m, int32(15942688), v43, int32(4), v44, l0, v17+int32(12), l1)
	mBase = m.M
	if v68 != 0 {
		v323 = v68
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v323 = int32(-198)
	goto L1
L5:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 69, 1))))
	switch v69 - int32(129) {
	case 0, 1, 5, 6, 35:
		goto L7
	default:
		goto L6
	}
L6:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(l1) <= base.Ui32(v302) {
		goto L54
	} else {
		goto L55
	}
L7:
	;
	v72 = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	if v69&int32(32) == v72 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v258 = int32(-125)
	v260 = F_wolfSSL_Malloc(m, int32(16))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L43
	} else {
		goto L44
	}
L9:
	;
	v247 = v73
	v252 = v72
	goto L8
L10:
	;
	goto L11
L11:
	;
	v79 = int32(-140)
	if v73 == int32(0) {
		v323 = v79
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v73 == int32(1) {
		v323 = v79
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v84 != int32(48) {
		v323 = v79
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))))
	v89 = base.I32_extend8_s(v88)
	if v89 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v93 = v88 & int32(127)
	if v89 != int32(-128) {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	v231 = v88
	v236 = int32(2)
	goto L17
L17:
	;
	if base.Ui32(v73) < base.Ui32(v231+v236) {
		v323 = v79
		goto L1
	} else {
		goto L42
	}
L18:
	;
	if v214 < int32(0) {
		v323 = v79
		goto L1
	} else {
		goto L40
	}
L19:
	;
	v119 = int32(3)
	v120 = v88 & v119
	if base.Ui32(v93-int32(1)) < base.Ui32(v119) {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v113 = int32(3)
	if base.Ui32(v73) < base.Ui32(v113) {
		v323 = v79
		goto L1
	} else {
		goto L28
	}
L21:
	;
	if v93 == int32(1) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	v107 = int32(0)
	goto L23
L23:
	;
	v109 = v93 + int32(2)
	if base.Ui32(v73) < base.Ui32(v109) {
		v323 = v79
		goto L1
	} else {
		goto L26
	}
L24:
	;
	if base.Ui32(int32(4)) < base.Ui32(v93) {
		v323 = v79
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v107 = int32(1) << (uint(v93<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L23
L26:
	;
	if v93 != 0 {
		v117 = v109
		v118 = v107
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v214 = int32(0)
	v219 = int32(2)
	v222 = v107
	goto L18
L28:
	;
	v117 = v113
	v118 = int32(128)
	goto L19
L29:
	;
	v192 = v176
	v193 = v187 + v74
	v195 = v120
	goto L37
L30:
	;
	v176 = int32(0)
	v187 = int32(2)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v134 = int32(0)
	goto L33
L33:
	;
	v145 = v134 + int32(4)
	if v88&int32(124) != v145 {
		v134 = v145
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v147 = int32(2)
	v149 = v74 - v147 + v145
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(1))), 0, 1))))
	v156 = int32(8)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+v147)), 0, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(3))), 0, 1))))
	v168 = (v150<<(uint(int32(16))%32)|v155<<(uint(v156)%32)|v161)<<(uint(v156)%32) | v167
	if v120 == int32(0) {
		v214 = v168
		v219 = v117
		v222 = v118
		goto L18
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v176 = v168
	v187 = v134 + int32(6)
	goto L29
L37:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v206 = v203 | v192<<(uint(int32(8))%32)
	v207 = int32(1)
	v210 = v195 - v207
	if v210 != 0 {
		v192 = v206
		v193 = v193 + v207
		v195 = v210
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v214 = v206
	v219 = v117
	v222 = v118
	goto L18
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(v214) < base.Ui32(v222) {
		v323 = v79
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v231 = v214
	v236 = v219
	goto L17
L42:
	;
	v247 = v231
	v252 = v236
	goto L8
L43:
	;
	return int32(0)
L44:
	;
	if v260 == int32(0) {
		v323 = v258
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v268 = F_wolfSSL_Malloc(m, v247+int32(1))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v268
	if v268 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F_wolfSSL_Free(m, v260)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L43
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v247 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v323 = v258
	goto L1
L51:
	;
	base.MemoryCopy(m, v268, v252+v74, v247)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	v279 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v247)), 0, 1))) = uint8(v279)
	v282 = v69 & int32(31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 12, 1))) = uint8(v282)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4))) = v247
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v260
	goto L6
L54:
	;
	v323 = int32(0)
	goto L1
L55:
	;
	goto L56
L56:
	;
	v305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))) = uint8(v305)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10, 1))) = uint8(v305)
	if base.B2i32(v40 == int32(128)) == v305 {
		v40 = v40 + int32(1)
		goto L3
	} else {
		goto L57
	}
L57:
	;
	goto L4
}
func F_DeriveKeyMsg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147 int32
	_ = v147
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203, v203__h uint64
	_, _ = v203, v203__h
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v212, v212__h uint64
	_, _ = v212, v212__h
	var v213 int32
	_ = v213
	var v218, v218__h uint64
	_, _ = v218, v218__h
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v241 int32
	_ = v241
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v245 int32
	_ = v245
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v252, v252__h uint64
	_, _ = v252, v252__h
	var v255, v255__h uint64
	_, _ = v255, v255__h
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	v8 = m.G0
	v10 = v8 - int32(288)
	m.G0 = v10
	switch l3 - int32(4) {
	case 0:
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if v10 == int32(0) {
			v32 = int32(-173)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = v15
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = v21
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 8))) = int64(0)
			v25, v25__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
			base.Simd_p_v128_store(m, v10, int32(16), v25, v25__h)
			v28, v28__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
			base.Simd_p_v128_store(m, v10, v21, v28, v28__h)
			v32 = v21
		}
		if v32 != 0 {
			v387 = v32
		} else {
			v33 = int32(0)
			v35 = F_wc_Sha256Update(m, v10, v33, v33)
			mBase = m.M
			if v35 == v33 {
				v39 = v10 + int32(224)
				v41 = int32(-173)
				if v10 == int32(0) {
					v162 = v41
				} else {
					if v39 == int32(0) {
						v162 = v41
					} else {
						v46 = F_Sha256Final(m, v10)
						mBase = m.M
						if v46 != 0 {
							v162 = v46
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							v48 = int32(16)
							v51 = int32(-16711936)
							v53 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(base.Ui32((v47^base.I32_rotr(v47, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v47, v53)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(base.Ui32((v59^base.I32_rotr(v59, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v59, v53)
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(base.Ui32((v71^base.I32_rotr(v71, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v71, v53)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = int32(base.Ui32((v83^base.I32_rotr(v83, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v83, v53)
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(base.Ui32((v95^base.I32_rotr(v95, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v95, v53)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(base.Ui32((v107^base.I32_rotr(v107, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v107, v53)
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(base.Ui32((v119^base.I32_rotr(v119, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v119, v53)
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(base.Ui32((v131^base.I32_rotr(v131, v48))&v51)>>(uint(v53)%32)) ^ base.I32_rotr(v131, v53)
							v147 = int32(0)
							v151, v151__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
							v154, v154__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
							base.Simd_p_fx59(m, v10, v39, v151, v151__h, v154, v154__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = v147
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 8))) = int64(0)
							v162 = v147
						}
					}
				}
				v163 = v162
			} else {
				v163 = v35
			}
			if v10 != 0 {
				v166 = base.AtomicFence(m)
				v168 = v10 & int32(3)
				if v168 == int32(0) {
					base.MemoryFill(m, v10, int32(0), int32(112))
				} else {
					v175 = int32(4) - v168
					if v175 != 0 {
						base.MemoryFill(m, v10, int32(0), v175)
					} else {
					}
					v178 = v10 + v175
					v179 = int32(0)
					base.MemoryFill(m, v178, v179, int32(108))
					if v168 == v179 {
					} else {
						if v168 == int32(0) {
						} else {
							base.MemoryFill(m, v178+int32(108), int32(0), v168)
						}
					}
				}
				v192 = base.AtomicFence(m)
			} else {
			}
			v303 = v163
			v304 = int32(6)
			v305 = int32(32)
			if v303 != 0 {
				v387 = v303
			} else {
				v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if v306 != int32(4) {
					v387 = int32(-326)
				} else {
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
					v325 = m.G0
					v327 = v325 - int32(112)
					m.G0 = v327
					v330 = int32(13)
					if base.Ui32(v305+int32(17)) <= base.Ui32(int32(111)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 2, 1))) = uint8(v330)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 1, 1))) = uint8(v305)
						v339 = int32(base.Ui32(v305) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v339)
						base.MemoryCopy(m, v327|int32(3), int32(15930920), int32(6))
						base.MemoryCopy(m, int32(9)+v327, int32(15930927), int32(7))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(16)+v327)), 0, 1))) = uint8(v305)
						v355 = int32(17)
						if v305 != 0 {
							if v305 != 0 {
								base.MemoryCopy(m, v355+v327, v10+int32(224), v305)
							} else {
							}
							v359 = v355 + v305
						} else {
							v359 = v355
						}
						v360 = F_wc_HKDF_Expand_ex(m, v304, l2, v305, v327, v359, l1, v305, v318, v321)
						mBase = m.M
						v361 = base.AtomicFence(m)
						if base.Ui32(int32(4)) <= base.Ui32(v359) {
							v365 = v359 & int32(-4)
							if v365 != 0 {
								base.MemoryFill(m, v327, int32(0), v365)
							} else {
							}
							v371 = v359 & int32(3)
							v372 = v365 + v327
						} else {
							v371 = v359
							v372 = v327
						}
						if v371 == int32(0) {
						} else {
							if v371 == int32(0) {
							} else {
								base.MemoryFill(m, v372, int32(0), v371)
							}
						}
						v379 = base.AtomicFence(m)
						v382 = v360
					} else {
						v382 = int32(-132)
					}
					m.G0 = v327 + int32(112)
					v387 = v382
				}
			}
		}
	case 1:
		v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if v10 == int32(0) {
			v222 = int32(-173)
		} else {
			v203, v203__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
			base.Simd_p_v128_store(m, v10, int32(48), v203, v203__h)
			v206, v206__h = 0x67332667ffc00b31, 0x8eb44a8768581511
			base.Simd_p_v128_store(m, v10, int32(32), v206, v206__h)
			v209, v209__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
			base.Simd_p_v128_store(m, v10, int32(16), v209, v209__h)
			v212, v212__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
			v213 = int32(0)
			base.Simd_p_v128_store(m, v10, v213, v212, v212__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 4))) = v213
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 216, 4))) = v198
			v218, v218__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v10, int32(200), v218, v218__h)
			v222 = v213
		}
		if v222 != 0 {
			v387 = v222
		} else {
			v223 = int32(0)
			v225 = F_wc_Sha512Update(m, v10, v223, v223)
			mBase = m.M
			if v225 == v223 {
				v229 = v10 + int32(224)
				v231 = int32(-173)
				if v10 == int32(0) {
					v267 = v231
				} else {
					if v229 == int32(0) {
						v267 = v231
					} else {
						v236 = F_Sha512Final(m, v10)
						mBase = m.M
						if v236 != 0 {
							v267 = v236
						} else {
							v237 = int32(32)
							v241 = int32(16)
							v245 = int32(0)
							v249, v249__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
							v252, v252__h = 0x67332667ffc00b31, 0x8eb44a8768581511
							v255, v255__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
							v258, v258__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
							base.Simd_p_fx290(m, v10, v229, v249, v249__h, v252, v252__h, v255, v255__h, v258, v258__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 4))) = v245
							v264, v264__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v10, int32(200), v264, v264__h)
							v267 = v245
						}
					}
				}
				v268 = v267
			} else {
				v268 = v225
			}
			if v10 != 0 {
				v271 = base.AtomicFence(m)
				v273 = v10 & int32(3)
				if v273 == int32(0) {
					base.MemoryFill(m, v10, int32(0), int32(224))
				} else {
					v280 = int32(4) - v273
					if v280 != 0 {
						base.MemoryFill(m, v10, int32(0), v280)
					} else {
					}
					v283 = v10 + v280
					v284 = int32(0)
					base.MemoryFill(m, v283, v284, int32(220))
					if v273 == v284 {
					} else {
						if v273 == int32(0) {
						} else {
							base.MemoryFill(m, v283+int32(220), int32(0), v273)
						}
					}
				}
				v297 = base.AtomicFence(m)
			} else {
			}
			v303 = v268
			v304 = int32(7)
			v305 = int32(48)
			if v303 != 0 {
				v387 = v303
			} else {
				v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if v306 != int32(4) {
					v387 = int32(-326)
				} else {
					v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
					v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
					v325 = m.G0
					v327 = v325 - int32(112)
					m.G0 = v327
					v330 = int32(13)
					if base.Ui32(v305+int32(17)) <= base.Ui32(int32(111)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 2, 1))) = uint8(v330)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 1, 1))) = uint8(v305)
						v339 = int32(base.Ui32(v305) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 1))) = uint8(v339)
						base.MemoryCopy(m, v327|int32(3), int32(15930920), int32(6))
						base.MemoryCopy(m, int32(9)+v327, int32(15930927), int32(7))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(16)+v327)), 0, 1))) = uint8(v305)
						v355 = int32(17)
						if v305 != 0 {
							if v305 != 0 {
								base.MemoryCopy(m, v355+v327, v10+int32(224), v305)
							} else {
							}
							v359 = v355 + v305
						} else {
							v359 = v355
						}
						v360 = F_wc_HKDF_Expand_ex(m, v304, l2, v305, v327, v359, l1, v305, v318, v321)
						mBase = m.M
						v361 = base.AtomicFence(m)
						if base.Ui32(int32(4)) <= base.Ui32(v359) {
							v365 = v359 & int32(-4)
							if v365 != 0 {
								base.MemoryFill(m, v327, int32(0), v365)
							} else {
							}
							v371 = v359 & int32(3)
							v372 = v365 + v327
						} else {
							v371 = v359
							v372 = v327
						}
						if v371 == int32(0) {
						} else {
							if v371 == int32(0) {
							} else {
								base.MemoryFill(m, v372, int32(0), v371)
							}
						}
						v379 = base.AtomicFence(m)
						v382 = v360
					} else {
						v382 = int32(-132)
					}
					m.G0 = v327 + int32(112)
					v387 = v382
				}
			}
		}
	default:
		v387 = int32(-232)
	}
	m.G0 = v10 + int32(288)
	return v387
}
func F_DoHelloVerifyRequest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	if base.Ui32(l3) < base.Ui32(int32(3)) {
		v43 = int32(-328)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v14 = l1 + v13
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		v18 = v13 + int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
		v20 = int32(-326)
		if v15 != int32(254) {
			v43 = v20
		} else {
			if v16&int32(-3) != int32(253) {
				v43 = v20
			} else {
				v28 = v13 + int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v28
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v18)), 0, 1))))
				if v31 != 0 {
					if base.Ui32(l3) < base.Ui32(v31+int32(3)) {
						v43 = int32(-328)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31 + v28
						v39 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v39)
						v43 = int32(0)
					}
				} else {
					v39 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v39)
					v43 = int32(0)
				}
			}
		}
	}
	return v43
}
func F_DoServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	if base.Ui32(l3) < base.Ui32(int32(35)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v281
L2:
	;
	v281 = int32(-328)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v24 = l1 + v23
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 14, 2))) = uint16(v25)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10, 2))) = uint16(v25)
	v30 = F_CheckVersion(m, l0, v18+int32(10))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if l0 == int32(0) {
		v281 = v30
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v25&int32(255) != int32(3) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v36 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v54 = F_SendAlert_ex(m, l0, int32(2), int32(70))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L16
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v42 = F_SendAlert_ex(m, l0, v36, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v42 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v46 == int32(2) {
		v281 = v30
		goto L1
	} else {
		goto L15
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934662)
	v281 = v30
	goto L1
L16:
	;
	v281 = v30
	goto L1
L17:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v73 = int32(0)
	base.Simd_p_fx504(m, v24, v70)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(34))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 116, 1))) = uint8(v86)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 116, 1))))
	if base.Ui32(int32(33)) <= base.Ui32(v89) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if base.Ui32(v25&int32(65535)) < base.Ui32(int32(1024)) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v64 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 13, 1))) = uint8(v64)
	v68 = F_DoTls13ServerHello(m, l0, l1, l2, l3, v18+int32(13))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v281 = v68
	goto L1
L21:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 116, 1))) = uint8(v92)
	v281 = int32(-328)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v96 = v23 + int32(35)
	if v89 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.Ui32(l3) < base.Ui32(v89+int32(35)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v113 = v96
	goto L26
L26:
	;
	if base.Ui32(l3) < base.Ui32(v113-v23+int32(3)) {
		goto L33
	} else {
		goto L34
	}
L27:
	;
	v281 = int32(-328)
	goto L1
L28:
	;
	goto L29
L29:
	;
	if v89 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	base.MemoryCopy(m, v88+int32(84), l1+v96, v89)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 116, 1))))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v107 | int32(262144)
	v113 = v106 + v96
	goto L26
L33:
	;
	v281 = int32(-328)
	goto L1
L34:
	;
	goto L35
L35:
	;
	v119 = l1 + v113
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(1))), 0, 1))))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v124 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))) = uint8(v123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))) = uint8(v120)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v198 = v196 & int32(134217728)
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(2))), 0, 1))))
	if v201 != 0 {
		goto L57
	} else {
		goto L58
	}
L37:
	;
	v141 = int32(-501)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v142 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L38:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v127 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v130 == int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v133 == int32(16) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v136 = int32(-501)
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	if v137 != v120 {
		v281 = v136
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	if v139 != v123 {
		v281 = v136
		goto L1
	} else {
		goto L43
	}
L43:
	;
	goto L36
L44:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 116, 4)))
	v147 = v146
	goto L46
L45:
	;
	v147 = v142
	goto L46
L46:
	;
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 2))))
	if v148 == int32(0) {
		v281 = v141
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v157 = int32(0)
	goto L48
L48:
	;
	v167 = v157 + v147
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(4))), 0, 1))))
	if v120 == v170 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v281 = v141
	goto L1
L50:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(5))), 0, 1))))
	if v174 == v123 {
		goto L36
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v177 = v157 + int32(2)
	if base.Ui32(v177) < base.Ui32(v148) {
		v157 = v177
		goto L48
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	goto L49
L55:
	;
	v215 = v113 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v215
	v217 = v215 - v23
	if base.Ui32(v217) < base.Ui32(l3) {
		goto L64
	} else {
		goto L65
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v196 & int32(-134217729)
	goto L55
L57:
	;
	if v198 == int32(0) {
		v281 = int32(-502)
		goto L1
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	if v198 == int32(0) {
		goto L55
	} else {
		goto L62
	}
L60:
	;
	if v201 != int32(221) {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L55
L62:
	;
	goto L56
L63:
	;
	v263 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v263)
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v265 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L64:
	;
	if l0 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	goto L66
L66:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v256 & int32(-16385)
	goto L63
L67:
	;
	if v227 != 0 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	v227 = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v222 = F_IsTLS(m, l0)
	mBase = m.M
	if v222 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v227 = int32(1)
	goto L67
L72:
	;
	goto L73
L73:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v227 = base.B2i32(v224 == int32(254))
	goto L67
L74:
	;
	if base.Ui32(l3) < base.Ui32(v217+int32(2)) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l3 + v23
	goto L63
L77:
	;
	v281 = int32(-328)
	goto L1
L78:
	;
	goto L79
L79:
	;
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v215)), 0, 2))))
	v235 = int32(8)
	v241 = (v234<<(uint(v235)%32) | int32(base.Ui32(v234)>>(uint(v235)%32))) & int32(65535)
	v243 = v113 + int32(5)
	if base.Ui32(l3) < base.Ui32(v241+(v243-v23)) {
		v281 = int32(-328)
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v250 = F_TLSX_Parse(m, l0, l1+v243, v241, int32(2), int32(0))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	if v250 != 0 {
		v281 = v250
		goto L1
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v241 + v243
	goto L63
L83:
	;
	v275 = F_CompleteServerHello(m, l0)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L86
	}
L84:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 237, 1))))
	if v268 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v271 + v272
	goto L83
L86:
	;
	v281 = v275
	goto L1
}
func F_decimal2ulonglong(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v112 int32
	_ = v112
	v4 = int64(0)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	return int32(2)
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v16 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v56
	if v14 <= int32(0) {
		v112 = v14
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v56 = v4
	v57 = v15
	goto L4
L6:
	;
	goto L7
L7:
	;
	v21 = v16 + int32(9)
	v24 = v4
	v25 = v15
	goto L8
L8:
	;
	if base.Ui64(v24) <= base.Ui64(int64(18446744072)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v56 = v48
	v57 = v44
	goto L4
L10:
	;
	v44 = v25 + int32(4)
	v48 = base.I64_extend_i32_s(v42) + v24*int64(1000000000)
	v49 = int32(9)
	v50 = v21 - v49
	if v49 < v50 {
		v21 = v50
		v24 = v48
		v25 = v44
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v42 = v31
	goto L10
L12:
	;
	goto L13
L13:
	;
	if v24 == int64(18446744073) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v34 < int32(709551616) {
		v42 = v34
		goto L10
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(-1)
	return int32(2)
L17:
	;
	goto L16
L18:
	;
	goto L9
L19:
	;
	return base.B2i32(int32(0) < v112)
L20:
	;
	v64 = v57
	v69 = v14
	goto L21
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v72 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	switch l2 - int32(1) {
	case 0:
		goto L29
	case 1:
		goto L30
	case 2:
		goto L28
	default:
		v112 = v82
		goto L19
	}
L23:
	;
	v77 = int32(9)
	v80 = v69 - v77
	if v77 < v69 {
		v64 = v64 + int32(4)
		v69 = v80
		goto L21
	} else {
		goto L26
	}
L24:
	;
	v82 = v69
	goto L25
L25:
	;
	goto L22
L26:
	;
	v82 = v80
	goto L25
L27:
	;
	if v56 == int64(-1) {
		goto L34
	} else {
		goto L35
	}
L28:
	;
	if v72 == int32(0) {
		v112 = v82
		goto L19
	} else {
		goto L33
	}
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if (int32(6)-base.I32_wrap_i64(v56)&int32(1))*int32(100000000) <= v89 {
		goto L27
	} else {
		goto L32
	}
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if int32(499999999) < v86 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v112 = v82
	goto L19
L32:
	;
	v112 = v82
	goto L19
L33:
	;
	goto L27
L34:
	;
	return int32(2)
L35:
	;
	goto L36
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v56 + int64(1)
	v112 = v82
	goto L19
}
func F_del_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v60 int64
	_ = v60
	var v68 int64
	_ = v68
	var v74 int64
	_ = v74
	var v82 int64
	_ = v82
	var v92 int64
	_ = v92
	var v103 int64
	_ = v103
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v155 int64
	_ = v155
	var v159 int64
	_ = v159
	var v163 int64
	_ = v163
	var v166 int64
	_ = v166
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v475 int32
	_ = v475
	v17 = m.G0
	v19 = v17 - int32(1264)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1260, 4))) = l6
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v32 = v25 + (l5 + v26<<(uint(int32(8))%32)&int32(32512))
	v35 = F__mi_get_last_key(m, l0, l1, l5, v19+int32(48), v32, v19+int32(1256))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		if v35 == int32(0) {
			v475 = int32(-1)
			m.G0 = v19 + int32(1264)
			return v475
		} else {
			v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
			if int32(0) <= v41 {
				v243 = v35 - l5
				v244 = int32(8)
				v250 = v243<<(uint(v244)%32) | int32(base.Ui32(v243&int32(65280))>>(uint(v244)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v250)
				v252 = F__mi_write_keypage(m, l0, l1, l4, l5)
				mBase = m.M
				v253 = m.ExcPending
				if v253 != 0 {
					return int32(0)
				} else {
					if v252 != 0 {
						v475 = int32(-1)
						m.G0 = v19 + int32(1264)
						return v475
					} else {
						v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
						v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
						v257 = l3 + int32(2)
						v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
						if v257+v258 != l6 {
							v263 = F__mi_get_last_key(m, l0, l1, l3, l8, l6, v19+int32(1256))
							mBase = m.M
							v264 = m.ExcPending
							if v264 != 0 {
								return int32(0)
							} else {
								if v263 == int32(0) {
									v475 = int32(-1)
									m.G0 = v19 + int32(1264)
									return v475
								} else {
									v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
									v268 = v267
									v274 = v254<<(uint(int32(8))%32)&int32(32512) | v255
									v275 = l3 + v274
									if l6 != v275 {
										v277 = l6
									} else {
										v277 = int32(0)
									}
									if l6 != v257+v268 {
										v281 = l8
									} else {
										v281 = int32(0)
									}
									v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
									v285 = m.T0[v284].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v268, v277, v281, v281, v19+int32(48), v19)
									mBase = m.M
									v286 = m.ExcPending
									if v286 != 0 {
										return int32(0)
									} else {
										if int32(0) < v285 {
											v289 = v285 + v275
											v290 = v275 - l6
											if v290 == int32(0) {
											} else {
												if base.Ui32(v290) < base.Ui32(int32(16)) {
													v332 = v289
													v333 = v275
													v337 = v290
													v343 = v337 & int32(3)
													if v343 != 0 {
														v346 = v332
														v347 = v333
														v349 = v343
														for {
															v354 = int32(1)
															v355 = v346 - v354
															v357 = v347 - v354
															v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
															v361 = v349 - v354
															if v361 != 0 {
																v346 = v355
																v347 = v357
																v349 = v361
																continue
															} else {
																break
															}
															break
														}
														v362 = v355
														v363 = v357
														v367 = v337 & int32(-4)
													} else {
														v362 = v332
														v363 = v333
														v367 = v337
													}
													if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v372 = int32(4)
														v379 = v362 - v372
														v380 = v363 - v372
														v381 = v367
														for {
															v384 = int32(3)
															v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
															v390 = int32(2)
															v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
															v396 = int32(1)
															v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
															v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
															v404 = int32(4)
															v409 = v381 - v404
															if v409 != 0 {
																v379 = v379 - v404
																v380 = v380 - v404
																v381 = v409
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													if base.Ui32(int32(-16)) < base.Ui32(v289-v275) {
														v332 = v289
														v333 = v275
														v337 = v290
														v343 = v337 & int32(3)
														if v343 != 0 {
															v346 = v332
															v347 = v333
															v349 = v343
															for {
																v354 = int32(1)
																v355 = v346 - v354
																v357 = v347 - v354
																v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																v361 = v349 - v354
																if v361 != 0 {
																	v346 = v355
																	v347 = v357
																	v349 = v361
																	continue
																} else {
																	break
																}
																break
															}
															v362 = v355
															v363 = v357
															v367 = v337 & int32(-4)
														} else {
															v362 = v332
															v363 = v333
															v367 = v337
														}
														if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v372 = int32(4)
															v379 = v362 - v372
															v380 = v363 - v372
															v381 = v367
															for {
																v384 = int32(3)
																v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																v390 = int32(2)
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																v396 = int32(1)
																v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																v404 = int32(4)
																v409 = v381 - v404
																if v409 != 0 {
																	v379 = v379 - v404
																	v380 = v380 - v404
																	v381 = v409
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														v303 = int32(16)
														v310 = v290 & int32(-16)
														v316 = v275 - v303
														v317 = v289 - v303
														v320 = v310
														for {
															v321 = int32(0)
															v322, v322__h = base.Simd_p_fx119(m, v316, v321, v317)
															v325 = int32(16)
															v330 = v320 - v325
															if v330 != 0 {
																v316 = v316 - v325
																v317 = v317 - v325
																v320 = v330
																continue
															} else {
																break
															}
															break
														}
														if v290 == v310 {
														} else {
															v332 = v289 - v310
															v333 = v275 - v310
															v337 = v290 & int32(15)
															v343 = v337 & int32(3)
															if v343 != 0 {
																v346 = v332
																v347 = v333
																v349 = v343
																for {
																	v354 = int32(1)
																	v355 = v346 - v354
																	v357 = v347 - v354
																	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																	v361 = v349 - v354
																	if v361 != 0 {
																		v346 = v355
																		v347 = v357
																		v349 = v361
																		continue
																	} else {
																		break
																	}
																	break
																}
																v362 = v355
																v363 = v357
																v367 = v337 & int32(-4)
															} else {
																v362 = v332
																v363 = v333
																v367 = v337
															}
															if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v372 = int32(4)
																v379 = v362 - v372
																v380 = v363 - v372
																v381 = v367
																for {
																	v384 = int32(3)
																	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																	v390 = int32(2)
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																	v396 = int32(1)
																	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																	v404 = int32(4)
																	v409 = v381 - v404
																	if v409 != 0 {
																		v379 = v379 - v404
																		v380 = v380 - v404
																		v381 = v409
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														}
													}
												}
											}
										} else {
											v419 = v285 + v275 - l6
											if v419 == int32(0) {
											} else {
												base.MemoryCopy(m, l6, l6-v285, v419)
											}
										}
										v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
										m.T0[v425].(func(*base.Module, int32, int32, int32))(m, l1, l6, v19)
										mBase = m.M
										v427 = m.ExcPending
										if v427 != 0 {
											return int32(0)
										} else {
											v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
											v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
											v432 = m.T0[v431].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v428, v19+int32(1260), l8)
											mBase = m.M
											v433 = m.ExcPending
											if v433 != 0 {
												return int32(0)
											} else {
												if v432 == int32(0) {
													v475 = int32(-1)
													m.G0 = v19 + int32(1264)
													return v475
												} else {
													v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1260, 4)))
													v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
													F__mi_kpointer(m, l0, v436-v437, l7)
													mBase = m.M
													v440 = m.ExcPending
													if v440 != 0 {
														return int32(0)
													} else {
														v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
														v442 = v285 + v274
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v442)
														if v441 != 0 {
															v446 = int32(32768)
														} else {
															v446 = int32(0)
														}
														v448 = int32(8)
														v449 = int32(base.Ui32(v446+v442) >> (uint(v448) % 32))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v449)
														v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
														v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
														v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
														if v459 != 0 {
															v461 = int32(50)
														} else {
															v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
															v461 = v460
														}
														v475 = base.B2i32(base.Ui32(v451|v452<<(uint(v448)%32)&int32(32512)) <= base.Ui32(v461))
														m.G0 = v19 + int32(1264)
														return v475
													}
												}
											}
										}
									}
								}
							}
						} else {
							v268 = v258
							v274 = v254<<(uint(int32(8))%32)&int32(32512) | v255
							v275 = l3 + v274
							if l6 != v275 {
								v277 = l6
							} else {
								v277 = int32(0)
							}
							if l6 != v257+v268 {
								v281 = l8
							} else {
								v281 = int32(0)
							}
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
							v285 = m.T0[v284].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v268, v277, v281, v281, v19+int32(48), v19)
							mBase = m.M
							v286 = m.ExcPending
							if v286 != 0 {
								return int32(0)
							} else {
								if int32(0) < v285 {
									v289 = v285 + v275
									v290 = v275 - l6
									if v290 == int32(0) {
									} else {
										if base.Ui32(v290) < base.Ui32(int32(16)) {
											v332 = v289
											v333 = v275
											v337 = v290
											v343 = v337 & int32(3)
											if v343 != 0 {
												v346 = v332
												v347 = v333
												v349 = v343
												for {
													v354 = int32(1)
													v355 = v346 - v354
													v357 = v347 - v354
													v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
													v361 = v349 - v354
													if v361 != 0 {
														v346 = v355
														v347 = v357
														v349 = v361
														continue
													} else {
														break
													}
													break
												}
												v362 = v355
												v363 = v357
												v367 = v337 & int32(-4)
											} else {
												v362 = v332
												v363 = v333
												v367 = v337
											}
											if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v372 = int32(4)
												v379 = v362 - v372
												v380 = v363 - v372
												v381 = v367
												for {
													v384 = int32(3)
													v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
													v390 = int32(2)
													v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
													v396 = int32(1)
													v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
													v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
													v404 = int32(4)
													v409 = v381 - v404
													if v409 != 0 {
														v379 = v379 - v404
														v380 = v380 - v404
														v381 = v409
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											if base.Ui32(int32(-16)) < base.Ui32(v289-v275) {
												v332 = v289
												v333 = v275
												v337 = v290
												v343 = v337 & int32(3)
												if v343 != 0 {
													v346 = v332
													v347 = v333
													v349 = v343
													for {
														v354 = int32(1)
														v355 = v346 - v354
														v357 = v347 - v354
														v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
														v361 = v349 - v354
														if v361 != 0 {
															v346 = v355
															v347 = v357
															v349 = v361
															continue
														} else {
															break
														}
														break
													}
													v362 = v355
													v363 = v357
													v367 = v337 & int32(-4)
												} else {
													v362 = v332
													v363 = v333
													v367 = v337
												}
												if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v372 = int32(4)
													v379 = v362 - v372
													v380 = v363 - v372
													v381 = v367
													for {
														v384 = int32(3)
														v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
														v390 = int32(2)
														v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
														v396 = int32(1)
														v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
														v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
														v404 = int32(4)
														v409 = v381 - v404
														if v409 != 0 {
															v379 = v379 - v404
															v380 = v380 - v404
															v381 = v409
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												v303 = int32(16)
												v310 = v290 & int32(-16)
												v316 = v275 - v303
												v317 = v289 - v303
												v320 = v310
												for {
													v321 = int32(0)
													v322, v322__h = base.Simd_p_fx119(m, v316, v321, v317)
													v325 = int32(16)
													v330 = v320 - v325
													if v330 != 0 {
														v316 = v316 - v325
														v317 = v317 - v325
														v320 = v330
														continue
													} else {
														break
													}
													break
												}
												if v290 == v310 {
												} else {
													v332 = v289 - v310
													v333 = v275 - v310
													v337 = v290 & int32(15)
													v343 = v337 & int32(3)
													if v343 != 0 {
														v346 = v332
														v347 = v333
														v349 = v343
														for {
															v354 = int32(1)
															v355 = v346 - v354
															v357 = v347 - v354
															v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
															v361 = v349 - v354
															if v361 != 0 {
																v346 = v355
																v347 = v357
																v349 = v361
																continue
															} else {
																break
															}
															break
														}
														v362 = v355
														v363 = v357
														v367 = v337 & int32(-4)
													} else {
														v362 = v332
														v363 = v333
														v367 = v337
													}
													if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v372 = int32(4)
														v379 = v362 - v372
														v380 = v363 - v372
														v381 = v367
														for {
															v384 = int32(3)
															v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
															v390 = int32(2)
															v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
															v396 = int32(1)
															v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
															v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
															v404 = int32(4)
															v409 = v381 - v404
															if v409 != 0 {
																v379 = v379 - v404
																v380 = v380 - v404
																v381 = v409
																continue
															} else {
																break
															}
															break
														}
													}
												}
											}
										}
									}
								} else {
									v419 = v285 + v275 - l6
									if v419 == int32(0) {
									} else {
										base.MemoryCopy(m, l6, l6-v285, v419)
									}
								}
								v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
								m.T0[v425].(func(*base.Module, int32, int32, int32))(m, l1, l6, v19)
								mBase = m.M
								v427 = m.ExcPending
								if v427 != 0 {
									return int32(0)
								} else {
									v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
									v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v432 = m.T0[v431].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v428, v19+int32(1260), l8)
									mBase = m.M
									v433 = m.ExcPending
									if v433 != 0 {
										return int32(0)
									} else {
										if v432 == int32(0) {
											v475 = int32(-1)
											m.G0 = v19 + int32(1264)
											return v475
										} else {
											v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1260, 4)))
											v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
											F__mi_kpointer(m, l0, v436-v437, l7)
											mBase = m.M
											v440 = m.ExcPending
											if v440 != 0 {
												return int32(0)
											} else {
												v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
												v442 = v285 + v274
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v442)
												if v441 != 0 {
													v446 = int32(32768)
												} else {
													v446 = int32(0)
												}
												v448 = int32(8)
												v449 = int32(base.Ui32(v446+v442) >> (uint(v448) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v449)
												v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
												v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
												v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
												if v459 != 0 {
													v461 = int32(50)
												} else {
													v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
													v461 = v460
												}
												v475 = base.B2i32(base.Ui32(v451|v452<<(uint(v448)%32)&int32(32512)) <= base.Ui32(v461))
												m.G0 = v19 + int32(1264)
												return v475
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 300, 4)))
				if v45 == int32(0) {
					v243 = v35 - l5
					v244 = int32(8)
					v250 = v243<<(uint(v244)%32) | int32(base.Ui32(v243&int32(65280))>>(uint(v244)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v250)
					v252 = F__mi_write_keypage(m, l0, l1, l4, l5)
					mBase = m.M
					v253 = m.ExcPending
					if v253 != 0 {
						return int32(0)
					} else {
						if v252 != 0 {
							v475 = int32(-1)
							m.G0 = v19 + int32(1264)
							return v475
						} else {
							v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
							v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
							v257 = l3 + int32(2)
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
							if v257+v258 != l6 {
								v263 = F__mi_get_last_key(m, l0, l1, l3, l8, l6, v19+int32(1256))
								mBase = m.M
								v264 = m.ExcPending
								if v264 != 0 {
									return int32(0)
								} else {
									if v263 == int32(0) {
										v475 = int32(-1)
										m.G0 = v19 + int32(1264)
										return v475
									} else {
										v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
										v268 = v267
										v274 = v254<<(uint(int32(8))%32)&int32(32512) | v255
										v275 = l3 + v274
										if l6 != v275 {
											v277 = l6
										} else {
											v277 = int32(0)
										}
										if l6 != v257+v268 {
											v281 = l8
										} else {
											v281 = int32(0)
										}
										v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
										v285 = m.T0[v284].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v268, v277, v281, v281, v19+int32(48), v19)
										mBase = m.M
										v286 = m.ExcPending
										if v286 != 0 {
											return int32(0)
										} else {
											if int32(0) < v285 {
												v289 = v285 + v275
												v290 = v275 - l6
												if v290 == int32(0) {
												} else {
													if base.Ui32(v290) < base.Ui32(int32(16)) {
														v332 = v289
														v333 = v275
														v337 = v290
														v343 = v337 & int32(3)
														if v343 != 0 {
															v346 = v332
															v347 = v333
															v349 = v343
															for {
																v354 = int32(1)
																v355 = v346 - v354
																v357 = v347 - v354
																v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																v361 = v349 - v354
																if v361 != 0 {
																	v346 = v355
																	v347 = v357
																	v349 = v361
																	continue
																} else {
																	break
																}
																break
															}
															v362 = v355
															v363 = v357
															v367 = v337 & int32(-4)
														} else {
															v362 = v332
															v363 = v333
															v367 = v337
														}
														if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v372 = int32(4)
															v379 = v362 - v372
															v380 = v363 - v372
															v381 = v367
															for {
																v384 = int32(3)
																v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																v390 = int32(2)
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																v396 = int32(1)
																v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																v404 = int32(4)
																v409 = v381 - v404
																if v409 != 0 {
																	v379 = v379 - v404
																	v380 = v380 - v404
																	v381 = v409
																	continue
																} else {
																	break
																}
																break
															}
														}
													} else {
														if base.Ui32(int32(-16)) < base.Ui32(v289-v275) {
															v332 = v289
															v333 = v275
															v337 = v290
															v343 = v337 & int32(3)
															if v343 != 0 {
																v346 = v332
																v347 = v333
																v349 = v343
																for {
																	v354 = int32(1)
																	v355 = v346 - v354
																	v357 = v347 - v354
																	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																	v361 = v349 - v354
																	if v361 != 0 {
																		v346 = v355
																		v347 = v357
																		v349 = v361
																		continue
																	} else {
																		break
																	}
																	break
																}
																v362 = v355
																v363 = v357
																v367 = v337 & int32(-4)
															} else {
																v362 = v332
																v363 = v333
																v367 = v337
															}
															if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
															} else {
																v372 = int32(4)
																v379 = v362 - v372
																v380 = v363 - v372
																v381 = v367
																for {
																	v384 = int32(3)
																	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																	v390 = int32(2)
																	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																	v396 = int32(1)
																	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																	v404 = int32(4)
																	v409 = v381 - v404
																	if v409 != 0 {
																		v379 = v379 - v404
																		v380 = v380 - v404
																		v381 = v409
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v303 = int32(16)
															v310 = v290 & int32(-16)
															v316 = v275 - v303
															v317 = v289 - v303
															v320 = v310
															for {
																v321 = int32(0)
																v322, v322__h = base.Simd_p_fx119(m, v316, v321, v317)
																v325 = int32(16)
																v330 = v320 - v325
																if v330 != 0 {
																	v316 = v316 - v325
																	v317 = v317 - v325
																	v320 = v330
																	continue
																} else {
																	break
																}
																break
															}
															if v290 == v310 {
															} else {
																v332 = v289 - v310
																v333 = v275 - v310
																v337 = v290 & int32(15)
																v343 = v337 & int32(3)
																if v343 != 0 {
																	v346 = v332
																	v347 = v333
																	v349 = v343
																	for {
																		v354 = int32(1)
																		v355 = v346 - v354
																		v357 = v347 - v354
																		v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																		v361 = v349 - v354
																		if v361 != 0 {
																			v346 = v355
																			v347 = v357
																			v349 = v361
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v362 = v355
																	v363 = v357
																	v367 = v337 & int32(-4)
																} else {
																	v362 = v332
																	v363 = v333
																	v367 = v337
																}
																if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
																} else {
																	v372 = int32(4)
																	v379 = v362 - v372
																	v380 = v363 - v372
																	v381 = v367
																	for {
																		v384 = int32(3)
																		v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																		v390 = int32(2)
																		v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																		v396 = int32(1)
																		v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																		v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																		v404 = int32(4)
																		v409 = v381 - v404
																		if v409 != 0 {
																			v379 = v379 - v404
																			v380 = v380 - v404
																			v381 = v409
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
														}
													}
												}
											} else {
												v419 = v285 + v275 - l6
												if v419 == int32(0) {
												} else {
													base.MemoryCopy(m, l6, l6-v285, v419)
												}
											}
											v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
											m.T0[v425].(func(*base.Module, int32, int32, int32))(m, l1, l6, v19)
											mBase = m.M
											v427 = m.ExcPending
											if v427 != 0 {
												return int32(0)
											} else {
												v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
												v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v432 = m.T0[v431].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v428, v19+int32(1260), l8)
												mBase = m.M
												v433 = m.ExcPending
												if v433 != 0 {
													return int32(0)
												} else {
													if v432 == int32(0) {
														v475 = int32(-1)
														m.G0 = v19 + int32(1264)
														return v475
													} else {
														v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1260, 4)))
														v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
														F__mi_kpointer(m, l0, v436-v437, l7)
														mBase = m.M
														v440 = m.ExcPending
														if v440 != 0 {
															return int32(0)
														} else {
															v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
															v442 = v285 + v274
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v442)
															if v441 != 0 {
																v446 = int32(32768)
															} else {
																v446 = int32(0)
															}
															v448 = int32(8)
															v449 = int32(base.Ui32(v446+v442) >> (uint(v448) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v449)
															v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
															v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
															v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
															if v459 != 0 {
																v461 = int32(50)
															} else {
																v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
																v461 = v460
															}
															v475 = base.B2i32(base.Ui32(v451|v452<<(uint(v448)%32)&int32(32512)) <= base.Ui32(v461))
															m.G0 = v19 + int32(1264)
															return v475
														}
													}
												}
											}
										}
									}
								}
							} else {
								v268 = v258
								v274 = v254<<(uint(int32(8))%32)&int32(32512) | v255
								v275 = l3 + v274
								if l6 != v275 {
									v277 = l6
								} else {
									v277 = int32(0)
								}
								if l6 != v257+v268 {
									v281 = l8
								} else {
									v281 = int32(0)
								}
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
								v285 = m.T0[v284].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v268, v277, v281, v281, v19+int32(48), v19)
								mBase = m.M
								v286 = m.ExcPending
								if v286 != 0 {
									return int32(0)
								} else {
									if int32(0) < v285 {
										v289 = v285 + v275
										v290 = v275 - l6
										if v290 == int32(0) {
										} else {
											if base.Ui32(v290) < base.Ui32(int32(16)) {
												v332 = v289
												v333 = v275
												v337 = v290
												v343 = v337 & int32(3)
												if v343 != 0 {
													v346 = v332
													v347 = v333
													v349 = v343
													for {
														v354 = int32(1)
														v355 = v346 - v354
														v357 = v347 - v354
														v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
														v361 = v349 - v354
														if v361 != 0 {
															v346 = v355
															v347 = v357
															v349 = v361
															continue
														} else {
															break
														}
														break
													}
													v362 = v355
													v363 = v357
													v367 = v337 & int32(-4)
												} else {
													v362 = v332
													v363 = v333
													v367 = v337
												}
												if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v372 = int32(4)
													v379 = v362 - v372
													v380 = v363 - v372
													v381 = v367
													for {
														v384 = int32(3)
														v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
														v390 = int32(2)
														v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
														v396 = int32(1)
														v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
														v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
														v404 = int32(4)
														v409 = v381 - v404
														if v409 != 0 {
															v379 = v379 - v404
															v380 = v380 - v404
															v381 = v409
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												if base.Ui32(int32(-16)) < base.Ui32(v289-v275) {
													v332 = v289
													v333 = v275
													v337 = v290
													v343 = v337 & int32(3)
													if v343 != 0 {
														v346 = v332
														v347 = v333
														v349 = v343
														for {
															v354 = int32(1)
															v355 = v346 - v354
															v357 = v347 - v354
															v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
															v361 = v349 - v354
															if v361 != 0 {
																v346 = v355
																v347 = v357
																v349 = v361
																continue
															} else {
																break
															}
															break
														}
														v362 = v355
														v363 = v357
														v367 = v337 & int32(-4)
													} else {
														v362 = v332
														v363 = v333
														v367 = v337
													}
													if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
													} else {
														v372 = int32(4)
														v379 = v362 - v372
														v380 = v363 - v372
														v381 = v367
														for {
															v384 = int32(3)
															v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
															v390 = int32(2)
															v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
															v396 = int32(1)
															v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
															v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
															v404 = int32(4)
															v409 = v381 - v404
															if v409 != 0 {
																v379 = v379 - v404
																v380 = v380 - v404
																v381 = v409
																continue
															} else {
																break
															}
															break
														}
													}
												} else {
													v303 = int32(16)
													v310 = v290 & int32(-16)
													v316 = v275 - v303
													v317 = v289 - v303
													v320 = v310
													for {
														v321 = int32(0)
														v322, v322__h = base.Simd_p_fx119(m, v316, v321, v317)
														v325 = int32(16)
														v330 = v320 - v325
														if v330 != 0 {
															v316 = v316 - v325
															v317 = v317 - v325
															v320 = v330
															continue
														} else {
															break
														}
														break
													}
													if v290 == v310 {
													} else {
														v332 = v289 - v310
														v333 = v275 - v310
														v337 = v290 & int32(15)
														v343 = v337 & int32(3)
														if v343 != 0 {
															v346 = v332
															v347 = v333
															v349 = v343
															for {
																v354 = int32(1)
																v355 = v346 - v354
																v357 = v347 - v354
																v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v358)
																v361 = v349 - v354
																if v361 != 0 {
																	v346 = v355
																	v347 = v357
																	v349 = v361
																	continue
																} else {
																	break
																}
																break
															}
															v362 = v355
															v363 = v357
															v367 = v337 & int32(-4)
														} else {
															v362 = v332
															v363 = v333
															v367 = v337
														}
														if base.Ui32(v337-int32(1)) < base.Ui32(int32(3)) {
														} else {
															v372 = int32(4)
															v379 = v362 - v372
															v380 = v363 - v372
															v381 = v367
															for {
																v384 = int32(3)
																v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v384)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v384)), 0, 1))) = uint8(v388)
																v390 = int32(2)
																v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v390)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v390)), 0, 1))) = uint8(v394)
																v396 = int32(1)
																v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v396)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v396)), 0, 1))) = uint8(v400)
																v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v402)
																v404 = int32(4)
																v409 = v381 - v404
																if v409 != 0 {
																	v379 = v379 - v404
																	v380 = v380 - v404
																	v381 = v409
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
												}
											}
										}
									} else {
										v419 = v285 + v275 - l6
										if v419 == int32(0) {
										} else {
											base.MemoryCopy(m, l6, l6-v285, v419)
										}
									}
									v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
									m.T0[v425].(func(*base.Module, int32, int32, int32))(m, l1, l6, v19)
									mBase = m.M
									v427 = m.ExcPending
									if v427 != 0 {
										return int32(0)
									} else {
										v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
										v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v432 = m.T0[v431].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v428, v19+int32(1260), l8)
										mBase = m.M
										v433 = m.ExcPending
										if v433 != 0 {
											return int32(0)
										} else {
											if v432 == int32(0) {
												v475 = int32(-1)
												m.G0 = v19 + int32(1264)
												return v475
											} else {
												v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1260, 4)))
												v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
												F__mi_kpointer(m, l0, v436-v437, l7)
												mBase = m.M
												v440 = m.ExcPending
												if v440 != 0 {
													return int32(0)
												} else {
													v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 300, 4)))
													v442 = v285 + v274
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v442)
													if v441 != 0 {
														v446 = int32(32768)
													} else {
														v446 = int32(0)
													}
													v448 = int32(8)
													v449 = int32(base.Ui32(v446+v442) >> (uint(v448) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v449)
													v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
													v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
													v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
													if v459 != 0 {
														v461 = int32(50)
													} else {
														v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
														v461 = v460
													}
													v475 = base.B2i32(base.Ui32(v451|v452<<(uint(v448)%32)&int32(32512)) <= base.Ui32(v461))
													m.G0 = v19 + int32(1264)
													return v475
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v49 = v32 - v45
					switch v45 - int32(1) {
					case 0:
						v170 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v173 = v170 << (uint(int64(10)) % 64)
						v176 = v173
					case 1:
						v163 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v166 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
						v176 = v163<<(uint(int64(18))%64) | v166<<(uint(int64(10))%64)
					case 2:
						v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
						v155 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 1))))
						v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v176 = v152<<(uint(int64(18))%64) | v155<<(uint(int64(10))%64) | v159<<(uint(int64(26))%64)
					case 3:
						v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 1))))
						v140 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3, 1))))
						v144 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
						v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v176 = v137<<(uint(int64(18))%64) | v140<<(uint(int64(10))%64) | v144<<(uint(int64(26))%64) | v148<<(uint(int64(34))%64)
					case 4:
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(1))), 0, 4)))
						v125 = int32(8)
						v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
						v176 = base.I64_extend_i32_u(int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32))^base.I32_rotr(v119, v125))<<(uint(int64(10))%64) | v133<<(uint(int64(42))%64)
					case 5:
						v82 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))))
						v92 = int64(8)
						v103 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 2))))
						v176 = (v82<<(uint(int64(40))%64)&int64(280375465082880) | v82<<(uint(int64(24))%64)&int64(1095216660480) | (v82<<(uint(v92)%64)&int64(4278190080) | int64(base.Ui64(v82)>>(uint(v92)%64))&int64(16711680) | (v103<<(uint(v92)%64)&int64(65280) | int64(base.Ui64(v103<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
					case 6:
						v53 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))))
						v60 = int64(16)
						v68 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 2))))
						v74 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 6, 1))))
						v176 = (v53<<(uint(int64(48))%64) | (v53<<(uint(int64(32))%64)&int64(280375465082880) | v53<<(uint(v60)%64)&int64(1095216660480)) | (v53&int64(4278190080) | v68<<(uint(v60)%64)&int64(16711680) | (v74 | v68&int64(65280)))) << (uint(int64(10)) % 64)
					default:
						v173 = int64(-1)
						v176 = v173
					}
					v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
					v182 = v19 - (v177+int32(2431))&int32(131056)
					m.G0 = v182
					v185 = F__mi_fetch_keypage(m, l0, l1, v176, v182, int32(0))
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						return int32(0)
					} else {
						if v185 == int32(0) {
							v475 = int32(-1)
							m.G0 = v19 + int32(1264)
							return v475
						} else {
							v189 = F_del_1(m, l0, l1, l2, l3, v176, v182, l6, l7, l8)
							mBase = m.M
							v190 = m.ExcPending
							if v190 != 0 {
								return int32(0)
							} else {
								if v189 <= int32(0) {
									v237 = v189
									v238 = F__mi_write_keypage(m, l0, l1, l4, l5)
									mBase = m.M
									v239 = m.ExcPending
									if v239 != 0 {
										return int32(0)
									} else {
										if v238 == int32(0) {
											v475 = v237
										} else {
											v475 = int32(-1)
										}
										m.G0 = v19 + int32(1264)
										return v475
									}
								} else {
									v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
									v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
									v200 = v193 + (l5 + v194<<(uint(int32(8))%32)&int32(32512))
									if v189 == int32(1) {
										v203 = F_underflow_1(m, l0, l1, l5, v176, v182, v200)
										mBase = m.M
										v204 = m.ExcPending
										if v204 != 0 {
											return int32(0)
										} else {
											if v203 != 0 {
												v237 = v203
												v238 = F__mi_write_keypage(m, l0, l1, l4, l5)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													return int32(0)
												} else {
													if v238 == int32(0) {
														v475 = v237
													} else {
														v475 = int32(-1)
													}
													m.G0 = v19 + int32(1264)
													return v475
												}
											} else {
												v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
												v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))))
												v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
												if base.Ui32(v207|v208<<(uint(int32(8))%32)&int32(32512)) <= base.Ui32(v206) {
													v237 = int32(0)
													v238 = F__mi_write_keypage(m, l0, l1, l4, l5)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														return int32(0)
													} else {
														if v238 == int32(0) {
															v475 = v237
														} else {
															v475 = int32(-1)
														}
														m.G0 = v19 + int32(1264)
														return v475
													}
												} else {
													v216 = F__mi_split_page(m, l0, l1, l2, l5, l8, int32(0))
													mBase = m.M
													v217 = m.ExcPending
													if v217 != 0 {
														return int32(0)
													} else {
														v237 = v216 | int32(2)
														v238 = F__mi_write_keypage(m, l0, l1, l4, l5)
														mBase = m.M
														v239 = m.ExcPending
														if v239 != 0 {
															return int32(0)
														} else {
															if v238 == int32(0) {
																v475 = v237
															} else {
																v475 = int32(-1)
															}
															m.G0 = v19 + int32(1264)
															return v475
														}
													}
												}
											}
										}
									} else {
										v224 = F__mi_get_last_key(m, l0, l1, l5, v19+int32(48), v200, v19+int32(1256))
										mBase = m.M
										v225 = m.ExcPending
										if v225 != 0 {
											return int32(0)
										} else {
											if v224 == int32(0) {
												v475 = int32(-1)
												m.G0 = v19 + int32(1264)
												return v475
											} else {
												v230 = int32(0)
												v234 = F__mi_insert(m, l0, l1, l2, l5, v200, v19+int32(48), v230, v230, int64(0), v230)
												mBase = m.M
												v235 = m.ExcPending
												if v235 != 0 {
													return int32(0)
												} else {
													v237 = v234
													v238 = F__mi_write_keypage(m, l0, l1, l4, l5)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														return int32(0)
													} else {
														if v238 == int32(0) {
															v475 = v237
														} else {
															v475 = int32(-1)
														}
														m.G0 = v19 + int32(1264)
														return v475
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_delete_dir_entry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	v3 = l2
	v13 = int32(-1)
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	if base.Ui32(v14) <= base.Ui32(v3) {
		v178 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v178
L2:
	;
	if base.Ui32(int32(base.Ui32(l0-int32(13))>>(uint(int32(2))%32))) < base.Ui32(v3) {
		v178 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = l0 + l1
	v23 = v3 << (uint(int32(2)) % 32)
	v24 = v21 - v23
	v26 = v24 - int32(6)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	if v14-int32(1) == v3 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v160
	v178 = v172
	goto L1
L5:
	;
	v153 = v148 + v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))) = uint16(v153)
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	v157 = v155 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v157)
	v160 = v153
	v172 = int32(0)
	goto L4
L6:
	;
	if v3 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v117 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v117)
	v122 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+(int32(-8)-v23))), 0, 1))) = uint8(v122)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(7))), 0, 1))) = uint8(v122)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(5))), 0, 1))) = uint8(v130)
	if v130 != v117 {
		goto L27
	} else {
		goto L28
	}
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v95)
	v148 = v98
	goto L5
L10:
	;
	v34 = int32(4)
	v40 = v3
	v42 = int32(0) - v23
	v45 = v28 + v34
	goto L13
L11:
	;
	goto L12
L12:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v113)
	v160 = l0
	v172 = int32(1)
	goto L4
L13:
	;
	v50 = v42 + (v21 - v34)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v51 != 0 {
		v95 = v40
		v98 = v45
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v95 != 0 {
		goto L9
	} else {
		goto L26
	}
L15:
	;
	goto L14
L16:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(1))), 0, 1))))
	if v54 != 0 {
		v95 = v40
		v98 = v45
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v56 = v50 + int32(2)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v57 == int32(255) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v74 = int32(255)
	v75 = v73 & v74
	if v75 != v74 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v62)
	v73 = v62
	goto L18
L20:
	;
	goto L21
L21:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v57<<(uint(int32(2))%32)-int32(5))), 0, 1))) = uint8(v71)
	v73 = v71
	goto L18
L22:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v75<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v83)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v85 = int32(4)
	v86 = v45 + v85
	v88 = v40 - int32(1)
	if v42-v85 < int32(-8) {
		v40 = v88
		v42 = v42 + v85
		v45 = v86
		goto L13
	} else {
		goto L25
	}
L25:
	;
	v95 = v88
	v98 = v86
	goto L15
L26:
	;
	goto L12
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v130<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v3)
	goto L29
L28:
	;
	goto L29
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v3)
	v148 = v28
	goto L5
}
