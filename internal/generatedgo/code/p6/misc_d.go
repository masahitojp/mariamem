package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_DecodeAsymKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	v9 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v9
	if l3 == v9 {
		v89 = int32(-173)
	} else {
		v26 = int32(0)
		v38 = F_DecodeAsymKey_Assign(m, l0, l1, l2, v26, v26, v12+int32(24), v12+int32(16), v12+int32(20), v12+int32(12), v12+int32(28))
		mBase = m.M
		if v38 != 0 {
			v89 = v38
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if base.Ui32(v42) < base.Ui32(v41) {
				v44 = int32(-132)
			} else {
				v44 = int32(0)
			}
			if l6 == int32(0) {
				v54 = v44
			} else {
				if base.Ui32(v42) < base.Ui32(v41) {
					v54 = v44
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
					if base.Ui32(v51) < base.Ui32(v50) {
						v53 = int32(-132)
					} else {
						v53 = int32(0)
					}
					v54 = v53
				}
			}
			v56 = base.B2i32(v54 == int32(0))
			if v54 != 0 {
				v64 = v56
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
				if v57 == int32(0) {
					v64 = v56
				} else {
					if v41 != 0 {
						base.MemoryCopy(m, l3, v57, v41)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v41
					v64 = int32(1)
				}
			}
			if l5 == int32(0) {
			} else {
				if v64 == int32(0) {
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
					if v69 == int32(0) {
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v72 == int32(0) {
						} else {
							base.MemoryCopy(m, l5, v69, v72)
						}
					}
				}
			}
			if base.B2i32(l6 == int32(0))|(v64^int32(1)) != 0 {
				v89 = v54
			} else {
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v83
				v89 = v54
			}
		}
	}
	m.G0 = v12 + int32(32)
	return v89
}
func F_DecodeAsymKeyPublic_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = int32(-173)
	if l5 == v7 {
		v91 = v16
	} else {
		if l4 == int32(0) {
			v91 = v16
		} else {
			if l3 == int32(0) {
				v91 = v16
			} else {
				if l1 == int32(0) {
					v91 = v16
				} else {
					if l0 == int32(0) {
						v91 = v16
					} else {
						if l2 == int32(0) {
							v91 = v16
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							base.MemoryFill(m, v14, int32(0), int32(112))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							if v33 <= int32(2058777634) {
								switch v33 - int32(2025223203) {
								case 0:
									v55 = int32(15937980)
									v57 = v55
									v58 = int32(9)
								case 1, 2, 3, 4:
									v57 = v7
									v58 = v7
								case 5:
									v55 = int32(15937989)
									v57 = v55
									v58 = int32(9)
								default:
									if v33 != int32(826901527) {
										v57 = v7
										v58 = v7
									} else {
										v57 = int32(15937998)
										v58 = int32(7)
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v58
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v57
								v61 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v61)
							} else {
								if v33 == int32(2058777635) {
									v55 = int32(15938008)
									v57 = v55
									v58 = int32(9)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v58
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v57
									v61 = int32(6)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v61)
								} else {
									if v33 == int32(2140104148) {
										v57 = int32(15938005)
										v58 = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v58
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v57
										v61 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v61)
									} else {
										if v33 != int32(2147483647) {
											v57 = v7
											v58 = v7
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v58
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v57
											v61 = int32(6)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v61)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = int32(2)
										}
									}
								}
							}
							v68 = F_GetASN_Items(m, int32(15938592), v14, int32(4), int32(1), l0, l1, l2)
							mBase = m.M
							v69 = int32(-140)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v70 != l2 {
								v91 = v69
							} else {
								if v68 != 0 {
									v91 = v69
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									if v73 == int32(2147483647) {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v76
									} else {
									}
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									if v78+v79-(v81+l0) != l2-v29 {
										v91 = v69
									} else {
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v85
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v87
										v91 = int32(0)
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v14 + int32(112)
	return v91
}
func F_DoVerifyCallback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return v351
L2:
	;
	v351 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l1 + int32(144)
	goto L7
L6:
	;
	v28 = l0 + int32(44)
	goto L7
L7:
	;
	if l1 == int32(0) {
		v38 = v5
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v40 != 0 {
		v256 = l2
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if l2 == int32(0) {
		v38 = v5
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 805, 1))))
	v38 = base.B2i32(v33&int32(8) == int32(0))
	goto L8
L11:
	;
	if l1 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L12:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))))
	if v41&int32(4) == int32(0) {
		v256 = l2
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if l1 == int32(0) {
		v256 = l2
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v48 == int32(0) {
		v256 = l2
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 4)))
	if v51 == int32(0) {
		v177 = l2
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 904, 4)))
	if v178 == int32(0) {
		v256 = v177
		goto L11
	} else {
		goto L70
	}
L17:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 1))))
	if v54 == int32(0) {
		v177 = l2
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v58 = v51 + int32(24)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4)))
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = F_strlen(m, v58)
	mBase = m.M
	v62 = int32(0)
	if v48 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
	if v165 == int32(0) {
		v177 = l2
		goto L16
	} else {
		goto L66
	}
L22:
	;
	if v160 != int32(1) {
		goto L60
	} else {
		goto L61
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4)))
	v69 = v67
	goto L25
L24:
	;
	v69 = int32(0)
	goto L25
L25:
	;
	goto L27
L27:
	;
	goto L28
L28:
	;
	if v69 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v160 = int32(0)
	goto L22
L30:
	;
	goto L31
L31:
	;
	goto L35
L32:
	;
	v160 = v150
	goto L22
L33:
	;
	v150 = int32(1)
	goto L32
L35:
	;
	goto L36
L36:
	;
	v103 = v69
	v109 = v62
	goto L48
L48:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v111 == int32(7) {
		v127 = v109
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v150 = v127
	goto L32
L50:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v129 != 0 {
		v103 = v129
		v109 = v127
		goto L48
	} else {
		goto L58
	}
L51:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
	v116 = F_MatchDomainName(m, v114, v115, v58, v61, v62)
	mBase = m.M
	if v116 != 0 {
		goto L33
	} else {
		goto L52
	}
L52:
	;
	if v114 == int32(0) {
		v127 = v109
		goto L50
	} else {
		goto L53
	}
L53:
	;
	if v115 == int32(0) {
		v127 = v109
		goto L50
	} else {
		goto L54
	}
L54:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v122 == int32(42) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v125 = int32(-1)
	goto L57
L56:
	;
	v125 = v109
	goto L57
L57:
	;
	v127 = v125
	goto L50
L58:
	;
	goto L49
L60:
	;
	v163 = int32(-322)
	goto L62
L61:
	;
	v163 = l2
	goto L62
L62:
	;
	if l2 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v164 = l2
	goto L65
L64:
	;
	v164 = v163
	goto L65
L65:
	;
	v177 = v164
	goto L16
L66:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 112, 4)))
	v170 = F_strlen(m, v58)
	mBase = m.M
	v172 = F_MatchDomainName(m, v165, v169, v58, v170, int32(0))
	mBase = m.M
	if v172|l2 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v174 = l2
	goto L69
L68:
	;
	v174 = int32(-322)
	goto L69
L69:
	;
	v177 = v174
	goto L16
L70:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 284, 1))))
	if v181 == int32(0) {
		v256 = v177
		goto L11
	} else {
		goto L71
	}
L71:
	;
	v185 = v178 + int32(284)
	v186 = F_strlen(m, v185)
	mBase = m.M
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4)))
	if v187 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v243 != 0 {
		goto L87
	} else {
		goto L88
	}
L73:
	;
	v192 = v187
	v198 = v5
	goto L76
L74:
	;
	goto L75
L75:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 112, 4)))
	v228 = int32(0)
	v229 = F_MatchDomainName(m, v226, v227, v185, v186, v228)
	mBase = m.M
	v243 = base.B2i32(v229 == v228)
	goto L72
L76:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v204 != int32(7) {
		v222 = v198
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v243 = base.B2i32(v222 != int32(1))
	goto L72
L78:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v223 != 0 {
		v192 = v223
		v198 = v222
		goto L76
	} else {
		goto L86
	}
L79:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	v210 = F_MatchDomainName(m, v207, v208, v185, v186, int32(0))
	mBase = m.M
	if v210 != 0 {
		v243 = v5
		goto L72
	} else {
		goto L80
	}
L80:
	;
	if v207 == int32(0) {
		v222 = v198
		goto L78
	} else {
		goto L81
	}
L81:
	;
	if v208 == int32(0) {
		v222 = v198
		goto L78
	} else {
		goto L82
	}
L82:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v216 == int32(42) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v219 = int32(-1)
	goto L85
L84:
	;
	v219 = v198
	goto L85
L85:
	;
	v222 = v219
	goto L78
L86:
	;
	goto L77
L87:
	;
	v249 = int32(-325)
	goto L89
L88:
	;
	v249 = v177
	goto L89
L89:
	;
	if l2 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v250 = v177
	goto L92
L91:
	;
	v250 = v249
	goto L92
L92:
	;
	v256 = v250
	goto L11
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = int32(0)
	v284 = F_SetupStoreCtxCallback(m, v19+int32(12), l1, l0, l3, l2, v39, v19+int32(8))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L99
	} else {
		goto L100
	}
L94:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v277 != 0 {
		goto L93
	} else {
		goto L98
	}
L95:
	;
	v269 = int32(0)
	if (base.B2i32(v269 <= v40)|v38)&int32(1) == v269 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v276 != 0 {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	goto L94
L98:
	;
	v351 = v256
	goto L1
L99:
	;
	return int32(0)
L100:
	;
	if v284 != 0 {
		v351 = v284
		goto L1
	} else {
		goto L101
	}
L101:
	;
	v289 = base.B2i32(l2 == int32(0))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v290 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 32, 4))) = l0
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v295 = m.T0[v294].(func(*base.Module, int32, int32) int32)(m, v289, v291)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L99
	} else {
		goto L105
	}
L103:
	;
	v304 = v256
	v305 = int32(1)
	goto L104
L104:
	;
	if l1 == int32(0) {
		v319 = v304
		goto L114
	} else {
		goto L115
	}
L105:
	;
	if v295 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v297 = int32(0)
	goto L108
L107:
	;
	v297 = v256
	goto L108
L108:
	;
	if l2 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v298 = v297
	goto L111
L110:
	;
	v298 = v256
	goto L111
L111:
	;
	v304 = v298
	v305 = base.B2i32(v295 != int32(0))
	goto L104
L112:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 24, 4)))
	if v333 != 0 {
		goto L128
	} else {
		goto L129
	}
L113:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))))
	v324 = v322 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))) = uint8(v324)
	if l2 != 0 {
		goto L125
	} else {
		goto L126
	}
L114:
	;
	if v305 != 0 {
		v330 = v319
		goto L112
	} else {
		goto L124
	}
L115:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v308 == int32(0) {
		v319 = v304
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v312 = m.T0[v308].(func(*base.Module, int32, int32) int32)(m, v289, v311)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L99
	} else {
		goto L117
	}
L117:
	;
	if v312 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v321 = v304
	goto L113
L119:
	;
	goto L120
L120:
	;
	if l2 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v317 = int32(0)
	goto L123
L122:
	;
	v317 = v304
	goto L123
L123:
	;
	v319 = v317
	goto L114
L124:
	;
	v321 = v319
	goto L113
L125:
	;
	v327 = v321
	goto L127
L126:
	;
	v327 = int32(-329)
	goto L127
L127:
	;
	v330 = v327
	goto L112
L128:
	;
	F_wolfSSL_Free(m, v333)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L99
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 24, 4))) = int32(0)
	if v331 != 0 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	goto L130
L132:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4)))
	F_wolfSSL_X509_free(m, v338)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L99
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4))) = int32(0)
	F_wolfSSL_X509_STORE_CTX_free(m, v332)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L99
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	v351 = v330
	goto L1
}
func F_d2i_ASN1_STRING(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v236 int32
	_ = v236
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293, v293__h uint64
	_, _ = v293, v293__h
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	v5 = int32(0)
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v5
	if l1 == v5 {
		v332 = v5
		m.G0 = v12 + int32(16)
		return v332
	} else {
		if l2 == int32(0) {
			v332 = v5
			m.G0 = v12 + int32(16)
			return v332
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v24 == int32(0) {
				v332 = v5
				m.G0 = v12 + int32(16)
				return v332
			} else {
				v28 = v12 + int32(12)
				v30 = v12 + int32(11)
				v33 = int32(-173)
				if v24 == int32(0) {
					v51 = v33
				} else {
					if v28 == int32(0) {
						v51 = v33
					} else {
						if v30 == int32(0) {
							v51 = v33
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							v43 = v41 + int32(1)
							if base.Ui32(l2) < base.Ui32(v43) {
								v51 = int32(-132)
							} else {
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v41)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v43
								v51 = int32(0)
							}
						}
					}
				}
				if v51 < int32(0) {
					v332 = v5
					m.G0 = v12 + int32(16)
					return v332
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
					if v55 != l3 {
						v332 = v5
						m.G0 = v12 + int32(16)
						return v332
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v59 = v12 + int32(12)
						v61 = v12 + int32(4)
						v62 = int32(0)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v62
						v73 = int32(-132)
						v75 = v70 + int32(1)
						if base.Ui32(l2) < base.Ui32(v75) {
							v236 = v73
							v254 = v236
						} else {
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v70)), 0, 1))))
							v79 = base.I32_extend8_s(v78)
							if int32(0) <= v79 {
								v214 = v78
								v217 = v75
								if base.Ui32(l2) < base.Ui32(v214+v217) {
									v236 = int32(-132)
									v254 = v236
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
									if v214 == int32(0) {
										v254 = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
										v236 = v214
										v254 = v236
									}
								}
							} else {
								v83 = v78 & int32(127)
								if v79 != int32(-128) {
									if v83 == int32(1) {
										v103 = v70 + int32(2)
										if base.Ui32(l2) < base.Ui32(v103) {
											v236 = v73
											v254 = v236
										} else {
											v105 = int32(128)
											v106 = v103
											v107 = int32(3)
											v108 = v78 & v107
											if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
												v115 = v78 & int32(124)
												v118 = v70 + v115 + int32(1)
												v123 = v115
												for {
													v132 = v123 - int32(4)
													if v132 != 0 {
														v123 = v132
														continue
													} else {
														break
													}
													break
												}
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
												v142 = int32(8)
												v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
												if v108 == int32(0) {
													v186 = v146
												} else {
													v153 = v146
													v156 = v118
													v166 = v153
													v167 = v57 + v156
													v168 = v108
													for {
														v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
														v177 = v174 | v166<<(uint(int32(8))%32)
														v178 = int32(1)
														v181 = v168 - v178
														if v181 != 0 {
															v166 = v177
															v167 = v167 + v178
															v168 = v181
															continue
														} else {
															break
														}
														break
													}
													v186 = v177
												}
											} else {
												v153 = int32(0)
												v156 = v75
												v166 = v153
												v167 = v57 + v156
												v168 = v108
												for {
													v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
													v177 = v174 | v166<<(uint(int32(8))%32)
													v178 = int32(1)
													v181 = v168 - v178
													if v181 != 0 {
														v166 = v177
														v167 = v167 + v178
														v168 = v181
														continue
													} else {
														break
													}
													break
												}
												v186 = v177
											}
											v198 = v186
											v201 = v106
											v204 = v105
											v206 = int32(-140)
											if v198 < int32(0) {
												v236 = v206
												v254 = v236
											} else {
												if base.Ui32(v198) < base.Ui32(v204) {
													v236 = v206
													v254 = v236
												} else {
													v214 = v198
													v217 = v201
													if base.Ui32(l2) < base.Ui32(v214+v217) {
														v236 = int32(-132)
														v254 = v236
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
														if v214 == int32(0) {
															v254 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
															v236 = v214
															v254 = v236
														}
													}
												}
											}
										}
									} else {
										if base.Ui32(int32(4)) < base.Ui32(v83) {
											v254 = int32(-140)
										} else {
											v97 = int32(1) << (uint(v83<<(uint(int32(3))%32)-int32(8)) % 32)
											v98 = v75 + v83
											if base.Ui32(l2) < base.Ui32(v98) {
												v236 = v73
												v254 = v236
											} else {
												if v83 != 0 {
													v105 = v97
													v106 = v98
													v107 = int32(3)
													v108 = v78 & v107
													if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
														v115 = v78 & int32(124)
														v118 = v70 + v115 + int32(1)
														v123 = v115
														for {
															v132 = v123 - int32(4)
															if v132 != 0 {
																v123 = v132
																continue
															} else {
																break
															}
															break
														}
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
														v142 = int32(8)
														v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
														if v108 == int32(0) {
															v186 = v146
														} else {
															v153 = v146
															v156 = v118
															v166 = v153
															v167 = v57 + v156
															v168 = v108
															for {
																v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
																v177 = v174 | v166<<(uint(int32(8))%32)
																v178 = int32(1)
																v181 = v168 - v178
																if v181 != 0 {
																	v166 = v177
																	v167 = v167 + v178
																	v168 = v181
																	continue
																} else {
																	break
																}
																break
															}
															v186 = v177
														}
													} else {
														v153 = int32(0)
														v156 = v75
														v166 = v153
														v167 = v57 + v156
														v168 = v108
														for {
															v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
															v177 = v174 | v166<<(uint(int32(8))%32)
															v178 = int32(1)
															v181 = v168 - v178
															if v181 != 0 {
																v166 = v177
																v167 = v167 + v178
																v168 = v181
																continue
															} else {
																break
															}
															break
														}
														v186 = v177
													}
													v198 = v186
													v201 = v106
													v204 = v105
												} else {
													v198 = int32(0)
													v201 = v75
													v204 = v97
												}
												v206 = int32(-140)
												if v198 < int32(0) {
													v236 = v206
													v254 = v236
												} else {
													if base.Ui32(v198) < base.Ui32(v204) {
														v236 = v206
														v254 = v236
													} else {
														v214 = v198
														v217 = v201
														if base.Ui32(l2) < base.Ui32(v214+v217) {
															v236 = int32(-132)
															v254 = v236
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
															if v214 == int32(0) {
																v254 = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
																v236 = v214
																v254 = v236
															}
														}
													}
												}
											}
										}
									}
								} else {
									v97 = v62
									v98 = v75 + v83
									if base.Ui32(l2) < base.Ui32(v98) {
										v236 = v73
										v254 = v236
									} else {
										if v83 != 0 {
											v105 = v97
											v106 = v98
											v107 = int32(3)
											v108 = v78 & v107
											if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
												v115 = v78 & int32(124)
												v118 = v70 + v115 + int32(1)
												v123 = v115
												for {
													v132 = v123 - int32(4)
													if v132 != 0 {
														v123 = v132
														continue
													} else {
														break
													}
													break
												}
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
												v142 = int32(8)
												v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
												if v108 == int32(0) {
													v186 = v146
												} else {
													v153 = v146
													v156 = v118
													v166 = v153
													v167 = v57 + v156
													v168 = v108
													for {
														v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
														v177 = v174 | v166<<(uint(int32(8))%32)
														v178 = int32(1)
														v181 = v168 - v178
														if v181 != 0 {
															v166 = v177
															v167 = v167 + v178
															v168 = v181
															continue
														} else {
															break
														}
														break
													}
													v186 = v177
												}
											} else {
												v153 = int32(0)
												v156 = v75
												v166 = v153
												v167 = v57 + v156
												v168 = v108
												for {
													v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
													v177 = v174 | v166<<(uint(int32(8))%32)
													v178 = int32(1)
													v181 = v168 - v178
													if v181 != 0 {
														v166 = v177
														v167 = v167 + v178
														v168 = v181
														continue
													} else {
														break
													}
													break
												}
												v186 = v177
											}
											v198 = v186
											v201 = v106
											v204 = v105
										} else {
											v198 = int32(0)
											v201 = v75
											v204 = v97
										}
										v206 = int32(-140)
										if v198 < int32(0) {
											v236 = v206
											v254 = v236
										} else {
											if base.Ui32(v198) < base.Ui32(v204) {
												v236 = v206
												v254 = v236
											} else {
												v214 = v198
												v217 = v201
												if base.Ui32(l2) < base.Ui32(v214+v217) {
													v236 = int32(-132)
													v254 = v236
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
													if v214 == int32(0) {
														v254 = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
														v236 = v214
														v254 = v236
													}
												}
											}
										}
									}
								}
							}
						}
						if v254 < int32(0) {
							v332 = v5
							m.G0 = v12 + int32(16)
							return v332
						} else {
							v258 = F_wolfSSL_Malloc(m, int32(88))
							mBase = m.M
							v261 = m.ExcPending
							if v261 != 0 {
								return int32(0)
							} else {
								if v258 == int32(0) {
									v332 = v5
									m.G0 = v12 + int32(16)
									return v332
								} else {
									base.MemoryFill(m, v258, int32(0), int32(88))
									v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									if v270 != 0 {
										v271 = v268
									} else {
										v271 = int32(1)
									}
									if v271 == int32(0) {
										F_wolfSSL_Free(m, v258)
										mBase = m.M
										v328 = m.ExcPending
										if v328 != 0 {
											return int32(0)
										} else {
											v332 = int32(0)
											m.G0 = v12 + int32(16)
											return v332
										}
									} else {
										v274 = v268 + v267
										if v270 < int32(0) {
											v277 = F_strlen(m, v274)
											mBase = m.M
											if v277 < int32(0) {
												F_wolfSSL_Free(m, v258)
												mBase = m.M
												v328 = m.ExcPending
												if v328 != 0 {
													return int32(0)
												} else {
													v332 = int32(0)
													m.G0 = v12 + int32(16)
													return v332
												}
											} else {
												v280 = v277
												if base.Ui32(int32(64)) <= base.Ui32(v280) {
													v285 = F_wolfSSL_Malloc(m, v280+int32(1))
													mBase = m.M
													v286 = m.ExcPending
													if v286 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4))) = v285
														if v285 == int32(0) {
															F_wolfSSL_Free(m, v258)
															mBase = m.M
															v328 = m.ExcPending
															if v328 != 0 {
																return int32(0)
															} else {
																v332 = int32(0)
																m.G0 = v12 + int32(16)
																return v332
															}
														} else {
															v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))))
															v304 = v285
															v305 = v290 | int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))) = uint8(v305)
															if v268 != 0 {
																if v280 != 0 {
																	base.MemoryCopy(m, v304, v274, v280)
																} else {
																}
																v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4)))
																v310 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v280)), 0, 1))) = uint8(v310)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 64, 4))) = v280
															if l0 != 0 {
																v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																if v313 != 0 {
																	F_wolfSSL_ASN1_STRING_free(m, v313)
																	mBase = m.M
																	v315 = m.ExcPending
																	if v315 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
																		v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																		v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																		v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																		v332 = v258
																		m.G0 = v12 + int32(16)
																		return v332
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
																	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																	v332 = v258
																	m.G0 = v12 + int32(16)
																	return v332
																}
															} else {
																v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																v332 = v258
																m.G0 = v12 + int32(16)
																return v332
															}
														}
													}
												} else {
													v293, v293__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v258, int32(48), v293, v293__h)
													base.Simd_p_v128_store(m, v258, int32(32), v9, v9__h)
													base.Simd_p_v128_store(m, v258, int32(16), v9, v9__h)
													v300 = int32(0)
													base.Simd_p_v128_store(m, v258, v300, v9, v9__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4))) = v258
													v304 = v258
													v305 = v300
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))) = uint8(v305)
													if v268 != 0 {
														if v280 != 0 {
															base.MemoryCopy(m, v304, v274, v280)
														} else {
														}
														v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4)))
														v310 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v280)), 0, 1))) = uint8(v310)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 64, 4))) = v280
													if l0 != 0 {
														v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v313 != 0 {
															F_wolfSSL_ASN1_STRING_free(m, v313)
															mBase = m.M
															v315 = m.ExcPending
															if v315 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
																v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																v332 = v258
																m.G0 = v12 + int32(16)
																return v332
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
															v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
															v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
															v332 = v258
															m.G0 = v12 + int32(16)
															return v332
														}
													} else {
														v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
														v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
														v332 = v258
														m.G0 = v12 + int32(16)
														return v332
													}
												}
											}
										} else {
											v280 = v270
											if base.Ui32(int32(64)) <= base.Ui32(v280) {
												v285 = F_wolfSSL_Malloc(m, v280+int32(1))
												mBase = m.M
												v286 = m.ExcPending
												if v286 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4))) = v285
													if v285 == int32(0) {
														F_wolfSSL_Free(m, v258)
														mBase = m.M
														v328 = m.ExcPending
														if v328 != 0 {
															return int32(0)
														} else {
															v332 = int32(0)
															m.G0 = v12 + int32(16)
															return v332
														}
													} else {
														v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))))
														v304 = v285
														v305 = v290 | int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))) = uint8(v305)
														if v268 != 0 {
															if v280 != 0 {
																base.MemoryCopy(m, v304, v274, v280)
															} else {
															}
															v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4)))
															v310 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v280)), 0, 1))) = uint8(v310)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 64, 4))) = v280
														if l0 != 0 {
															v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															if v313 != 0 {
																F_wolfSSL_ASN1_STRING_free(m, v313)
																mBase = m.M
																v315 = m.ExcPending
																if v315 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
																	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																	v332 = v258
																	m.G0 = v12 + int32(16)
																	return v332
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
																v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
																v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
																v332 = v258
																m.G0 = v12 + int32(16)
																return v332
															}
														} else {
															v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
															v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
															v332 = v258
															m.G0 = v12 + int32(16)
															return v332
														}
													}
												}
											} else {
												v293, v293__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v258, int32(48), v293, v293__h)
												base.Simd_p_v128_store(m, v258, int32(32), v9, v9__h)
												base.Simd_p_v128_store(m, v258, int32(16), v9, v9__h)
												v300 = int32(0)
												base.Simd_p_v128_store(m, v258, v300, v9, v9__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4))) = v258
												v304 = v258
												v305 = v300
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 1))) = uint8(v305)
												if v268 != 0 {
													if v280 != 0 {
														base.MemoryCopy(m, v304, v274, v280)
													} else {
													}
													v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 76, 4)))
													v310 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v280)), 0, 1))) = uint8(v310)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 64, 4))) = v280
												if l0 != 0 {
													v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if v313 != 0 {
														F_wolfSSL_ASN1_STRING_free(m, v313)
														mBase = m.M
														v315 = m.ExcPending
														if v315 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
															v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
															v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
															v332 = v258
															m.G0 = v12 + int32(16)
															return v332
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v258
														v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
														v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
														v332 = v258
														m.G0 = v12 + int32(16)
														return v332
													}
												} else {
													v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v318 + (v319 + v320)
													v332 = v258
													m.G0 = v12 + int32(16)
													return v332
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
func F_dlfree(m *base.Module, l0 int32) {
	if base.DeferThreadAllocationFree(m, l0) {
		return
	}
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var __phi113 int32
	_ = __phi113
	var v116 int32
	_ = v116
	var __phi116 int32
	_ = __phi116
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var __phi278 int32
	_ = __phi278
	var v281 int32
	_ = v281
	var __phi281 int32
	_ = __phi281
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v364 int32
	_ = v364
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = l0 - int32(8)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v15&int32(2) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 4)))
	v66 = v64 & int32(-8)
	v67 = v13 + v66
	if v64&int32(1) != 0 {
		v189 = v13
		v190 = v66
		goto L16
	} else {
		goto L17
	}
L4:
	;
	v20 = int32(0)
	v23 = base.AtomicRmwXchg32(m, v20, int32(18771852), int32(1))
	if v23 == v20 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v30 = int32(1)
	goto L6
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771852, 0, 4)))
	if v37 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v40 = int32(0)
	v43 = base.AtomicRmwXchg32(m, v40, int32(18771852), int32(1))
	if v43 == v40 {
		goto L3
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v30&int32(63) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L14
L13:
	;
	goto L14
L14:
	;
	v30 = v30 + int32(1)
	goto L6
L15:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v543&int32(2) == int32(0) {
		goto L1
	} else {
		goto L132
	}
L16:
	;
	if base.Ui32(v67) <= base.Ui32(v189) {
		goto L15
	} else {
		goto L57
	}
L17:
	;
	if v64&int32(2) == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v75 = v13 - v74
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771420, 0, 4)))
	if base.Ui32(v75) < base.Ui32(v77) {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v79 = v74 + v66
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v81 != v75 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	if v97 == int32(0) {
		v189 = v75
		v190 = v79
		goto L16
	} else {
		goto L42
	}
L21:
	;
	v146 = int32(0)
	goto L20
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = v83
	v189 = v75
	v190 = v79
	goto L16
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	if base.Ui32(v74) <= base.Ui32(int32(255)) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v130 = int32(3)
	if v129&v130 != v130 {
		v189 = v75
		v190 = v79
		goto L16
	} else {
		goto L41
	}
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	if v83 != v86 {
		goto L22
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	if v83 != v75 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v88 = int32(18771404)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v90 & base.I32_rotl(int32(-2), int32(base.Ui32(v74)>>(uint(int32(3))%32)))
	v189 = v75
	v190 = v79
	goto L16
L30:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v99
	v146 = v83
	goto L20
L31:
	;
	goto L32
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	if v102 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v110 = v102
	v111 = v75 + int32(20)
	goto L35
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if v105 == int32(0) {
		goto L21
	} else {
		goto L36
	}
L35:
	;
	__phi113 = v110
	__phi116 = v111
	v113 = __phi113
	v116 = __phi116
	goto L37
L36:
	;
	v110 = v105
	v111 = v75 + int32(16)
	goto L35
L37:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 20, 4)))
	if v123 != 0 {
		__phi113 = v123
		__phi116 = v113 + int32(20)
		v113 = __phi113
		v116 = __phi116
		goto L37
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(0)
	v146 = v113
	goto L20
L39:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
	if v126 != 0 {
		__phi113 = v126
		__phi116 = v113 + int32(16)
		v113 = __phi113
		v116 = __phi116
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v129 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v79 | int32(1)
	goto L15
L42:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
	v159 = v157 << (uint(int32(2)) % 32)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 18771708, 4)))
	if v160 == v75 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 24, 4))) = v97
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if v179 != 0 {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(18771708))), 0, 4))) = v146
	if v146 != 0 {
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
	if v75 == v172 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v165 = int32(18771408)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v167 & base.I32_rotl(int32(-2), v157)
	v189 = v75
	v190 = v79
	goto L16
L48:
	;
	if v146 == int32(0) {
		v189 = v75
		v190 = v79
		goto L16
	} else {
		goto L52
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4))) = v146
	goto L48
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4))) = v146
	goto L48
L52:
	;
	goto L43
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4))) = v146
	goto L55
L54:
	;
	goto L55
L55:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	if v182 == int32(0) {
		v189 = v75
		v190 = v79
		goto L16
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 20, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 24, 4))) = v146
	v189 = v75
	v190 = v79
	goto L16
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v197&int32(1) == int32(0) {
		goto L15
	} else {
		goto L58
	}
L58:
	;
	if v197&int32(2) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	if base.Ui32(v364) <= base.Ui32(int32(255)) {
		goto L106
	} else {
		goto L107
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v245)), 0, 4))) = v245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v245 | int32(1)
	if v189 != v229 {
		v364 = v245
		goto L59
	} else {
		goto L105
	}
L61:
	;
	if v262 == int32(0) {
		goto L60
	} else {
		goto L90
	}
L62:
	;
	v303 = int32(0)
	goto L61
L63:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v207 == v67 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v197 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v190)), 0, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v190 | int32(1)
	v364 = v190
	goto L59
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v189
	v211 = int32(18771416)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v214 = v213 + v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v214 | int32(1)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v189 != v220 {
		goto L15
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v229 == v67 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v223 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v223
	goto L15
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v189
	v233 = int32(18771412)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	v236 = v235 + v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v236 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v236)), 0, 4))) = v236
	goto L15
L71:
	;
	goto L72
L72:
	;
	v245 = v197&int32(-8) + v190
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4)))
	if base.Ui32(v197) <= base.Ui32(int32(255)) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	if v249 == v246 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	if v246 != v67 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v251 = int32(18771404)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v253 & base.I32_rotl(int32(-2), int32(base.Ui32(v197)>>(uint(int32(3))%32)))
	goto L60
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4))) = v246
	goto L60
L79:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = v264
	v303 = v246
	goto L61
L80:
	;
	goto L81
L81:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4)))
	if v267 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v275 = v267
	v276 = v67 + int32(20)
	goto L84
L83:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v270 == int32(0) {
		goto L62
	} else {
		goto L85
	}
L84:
	;
	__phi278 = v275
	__phi281 = v276
	v278 = __phi278
	v281 = __phi281
	goto L86
L85:
	;
	v275 = v270
	v276 = v67 + int32(16)
	goto L84
L86:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 20, 4)))
	if v288 != 0 {
		__phi278 = v288
		__phi281 = v278 + int32(20)
		v278 = __phi278
		v281 = __phi281
		goto L86
	} else {
		goto L88
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = int32(0)
	v303 = v278
	goto L61
L88:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4)))
	if v291 != 0 {
		__phi278 = v291
		__phi281 = v278 + int32(16)
		v278 = __phi278
		v281 = __phi281
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4)))
	v316 = v314 << (uint(int32(2)) % 32)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 18771708, 4)))
	if v317 == v67 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 24, 4))) = v262
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v336 != 0 {
		goto L101
	} else {
		goto L102
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+int32(18771708))), 0, 4))) = v303
	if v303 != 0 {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4)))
	if v67 == v329 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v322 = int32(18771408)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v324 & base.I32_rotl(int32(-2), v314)
	goto L60
L96:
	;
	if v303 == int32(0) {
		goto L60
	} else {
		goto L100
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 16, 4))) = v303
	goto L96
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 20, 4))) = v303
	goto L96
L100:
	;
	goto L91
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 16, 4))) = v336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 24, 4))) = v303
	goto L103
L102:
	;
	goto L103
L103:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4)))
	if v339 == int32(0) {
		goto L60
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 20, 4))) = v339
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 24, 4))) = v303
	goto L60
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v245
	goto L15
L106:
	;
	v375 = v364&int32(-8) + int32(18771444)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v381 = int32(1) << (uint(int32(base.Ui32(v364)>>(uint(int32(3))%32))) % 32)
	if v377&v381 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v364) <= base.Ui32(int32(16777215)) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 12, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 12, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4))) = v389
	goto L15
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v377 | v381
	v389 = v375
	goto L109
L111:
	;
	goto L112
L112:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4)))
	v389 = v388
	goto L109
L113:
	;
	v397 = int32(8)
	v398 = int32(base.Ui32(v364) >> (uint(v397) % 32))
	v401 = int32(16)
	v404 = int32(base.Ui32(v398+int32(1048320))>>(uint(v401)%32)) & v397
	v405 = v398 << (uint(v404) % 32)
	v411 = int32(base.Ui32(v405+int32(520192))>>(uint(v401)%32)) & int32(4)
	v412 = v405 << (uint(v411) % 32)
	v418 = int32(base.Ui32(v412+int32(245760))>>(uint(v401)%32)) & int32(2)
	v424 = int32(base.Ui32(v412<<(uint(v418)%32))>>(uint(int32(15))%32)) - (v404 | v411 | v418)
	v425 = int32(1)
	v435 = v424<<(uint(v425)%32) | int32(base.Ui32(v364)>>(uint(v424+int32(21))%32))&v425 + int32(28)
	goto L115
L114:
	;
	v435 = int32(31)
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 28, 4))) = v435
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 8))) = int64(0)
	v444 = v435<<(uint(int32(2))%32) + int32(18771708)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	v448 = int32(1) << (uint(v435) % 32)
	if v446&v448 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+v189)), 0, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 12, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+v513)), 0, 4))) = v519
	v525 = int32(18771436)
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771436, 0, 4)))
	v529 = v527 - int32(1)
	if v529 != 0 {
		goto L129
	} else {
		goto L130
	}
L117:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 12, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 8, 4))) = v189
	v510 = int32(8)
	v511 = v472
	v513 = int32(24)
	v514 = v504
	v519 = int32(0)
	goto L116
L118:
	;
	v510 = v503
	v511 = v189
	v513 = v497
	v514 = v498
	v519 = v189
	goto L116
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v446 | v448
	v497 = int32(8)
	v498 = v444
	v503 = int32(24)
	goto L118
L120:
	;
	goto L121
L121:
	;
	if v435 != int32(31) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v465 = int32(25) - int32(base.Ui32(v435)>>(uint(int32(1))%32))
	goto L124
L123:
	;
	v465 = int32(0)
	goto L124
L124:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v468 = v364 << (uint(v465) % 32)
	v472 = v467
	goto L125
L125:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	if v477&int32(-8) == v364 {
		goto L117
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+int32(16))), 0, 4))) = v189
	v497 = int32(8)
	v498 = v472
	v503 = int32(24)
	goto L118
L127:
	;
	v487 = v472 + int32(base.Ui32(v468)>>(uint(int32(29))%32))&int32(4)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 16, 4)))
	if v488 != 0 {
		v468 = v468 << (uint(int32(1)) % 32)
		v472 = v488
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v531 = v529
	goto L131
L130:
	;
	v531 = int32(-1)
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771436, 0, 4))) = v531
	goto L15
L132:
	;
	v549 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771852), int32(0), 4))), uint32(v549))
	goto L1
}
func F_double2decimal(m *base.Module, l0 float64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	v4 = m.G0
	v6 = v4 - int32(368)
	m.G0 = v6
	v13 = F_my_gcvt(m, l0, int32(1), int32(349), v6+int32(16), int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v18 = v6 + int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v13 + v18
		v25 = F_internal_str2dec(m, v18, l1, v6+int32(12))
		mBase = m.M
		m.G0 = v6 + int32(368)
		return v25
	}
}
