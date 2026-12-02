package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ec_point_convert_to_affine(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(2064)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2060, 4))) = v3
	v12 = int32(1)
	if v8 == v3 {
		v25 = int32(-98)
	} else {
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v16
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v16)
		v22 = int32(513)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v22)
		v25 = v16
	}
	if v25 == int32(0) {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28*int32(52)+int32(18535264))), 12, 4)))
		v35 = F_sp_read_radix(m, v8, v33, int32(16))
		mBase = m.M
		if v35 != 0 {
			v88 = v3
			v89 = v12
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 1))) = uint8(v88)
			if v8 != 0 {
				v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
				if v92 == int32(0) {
				} else {
					v96 = v92 << (uint(int32(2)) % 32)
					if v96 == int32(0) {
					} else {
						base.MemoryFill(m, v8+int32(8), int32(0), v96)
					}
				}
				v104 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v104)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v104
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v104)
			} else {
			}
			v112 = v89
			m.G0 = v8 + int32(2064)
			return v112
		} else {
			v37 = v8 + int32(2060)
			v39 = int32(-98)
			if v8 == int32(0) {
				v75 = v39
			} else {
				if v37 == int32(0) {
					v75 = v39
				} else {
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
					if v44 == int32(0) {
						v75 = v39
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4)))
						if v49&int32(1) == int32(0) {
							v75 = v39
						} else {
							v54 = int32(2)
							v58 = v49*int32(3) ^ v54
							v59 = v58 * v49
							v62 = int32(1)
							v63 = v62 - v59
							v64 = v63 * v63
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = (v54 - v59) * v58 * (v64 | v62) * (v64*v64 ^ int32(-1))
							v75 = int32(0)
						}
					}
				}
			}
			if v75 != 0 {
				v88 = v3
				v89 = v12
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 1))) = uint8(v88)
				if v8 != 0 {
					v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
					if v92 == int32(0) {
					} else {
						v96 = v92 << (uint(int32(2)) % 32)
						if v96 == int32(0) {
						} else {
							base.MemoryFill(m, v8+int32(8), int32(0), v96)
						}
					}
					v104 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v104)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v104
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v104)
				} else {
				}
				v112 = v89
				m.G0 = v8 + int32(2064)
				return v112
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2060, 4)))
				v78 = F_ecc_map(m, v76, v8, v77)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					if v78 != 0 {
						v88 = v3
						v89 = v12
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 1))) = uint8(v88)
						if v8 != 0 {
							v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
							if v92 == int32(0) {
							} else {
								v96 = v92 << (uint(int32(2)) % 32)
								if v96 == int32(0) {
								} else {
									base.MemoryFill(m, v8+int32(8), int32(0), v96)
								}
							}
							v104 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v104)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v104
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v104)
						} else {
						}
						v112 = v89
						m.G0 = v8 + int32(2064)
						return v112
					} else {
						v82 = F_ec_point_external_set(m, l1)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v84 = int32(1)
							v88 = base.B2i32(v82 == v84)
							v89 = base.B2i32(v82 != v84)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 17, 1))) = uint8(v88)
							if v8 != 0 {
								v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
								if v92 == int32(0) {
								} else {
									v96 = v92 << (uint(int32(2)) % 32)
									if v96 == int32(0) {
									} else {
										base.MemoryFill(m, v8+int32(8), int32(0), v96)
									}
								}
								v104 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v104)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v104
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))) = uint8(v104)
							} else {
							}
							v112 = v89
							m.G0 = v8 + int32(2064)
							return v112
						}
					}
				}
			}
		}
	} else {
		v112 = v12
		m.G0 = v8 + int32(2064)
		return v112
	}
}
func F_ec_point_external_set(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	v2 = int32(0)
	v6 = int32(-1)
	if l0 == v2 {
		v277 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v277
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 == int32(0) {
		v277 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(base.B2i32(v271 == int32(1)))
	v277 = v271
	goto L1
L5:
	;
	v97 = int32(-1)
	if v82 != 0 {
		v271 = v97
		goto L4
	} else {
		goto L36
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v271 = int32(-1)
	goto L4
L7:
	;
	v16 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v42 = v2
	v43 = v12
	goto L9
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v45 = int32(0)
	v54 = base.B2i32(v9 == v45) | base.B2i32(v44 == v45)
	if v54 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	return int32(0)
L11:
	;
	if v16 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v22 = int32(0)
	base.MemoryFill(m, v16, v22, int32(2068))
	v26 = v16 + int32(8)
	if v26 == v22 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
	v42 = v16
	v43 = v16
	goto L9
L14:
	;
	goto L13
L15:
	;
	goto L16
L16:
	;
	v30 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v30
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v30)
	v36 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 2))) = uint16(v36)
	goto L13
L17:
	;
	if v42 == int32(0) {
		goto L5
	} else {
		goto L33
	}
L18:
	;
	v55 = int32(-98)
	goto L20
L19:
	;
	v55 = v45
	goto L20
L20:
	;
	v57 = base.B2i32(v9 == v44)
	if v9 == v44 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v58 = v55
	goto L23
L22:
	;
	v58 = int32(-98)
	goto L23
L23:
	;
	if v9 == v44 {
		v82 = v58
		goto L24
	} else {
		goto L25
	}
L24:
	;
	goto L17
L25:
	;
	if v54 != 0 {
		v82 = v58
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))))
	if base.Ui32(v61) < base.Ui32(v60) {
		v82 = int32(-98)
		goto L24
	} else {
		goto L27
	}
L27:
	;
	if v60 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v77)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))) = uint8(v79)
	v82 = int32(0)
	goto L24
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v68 = v60 << (uint(int32(2)) % 32)
	if v68 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v71 = int32(8)
	base.MemoryCopy(m, v44+v71, v9+v71, v68)
	goto L28
L33:
	;
	if v82 == int32(0) {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L10
	} else {
		goto L35
	}
L35:
	;
	goto L6
L36:
	;
	v98 = int32(0)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v99 == v98 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	if v169 != 0 {
		v271 = v97
		goto L4
	} else {
		goto L67
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v271 = v97
	goto L4
L39:
	;
	v103 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L10
	} else {
		goto L42
	}
L40:
	;
	v127 = v99
	v128 = v98
	goto L41
L41:
	;
	v130 = v9 + int32(2060)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v132 = int32(0)
	v141 = base.B2i32(v130 == v132) | base.B2i32(v131 == v132)
	if v141 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	if v103 == int32(0) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v107 = int32(0)
	base.MemoryFill(m, v103, v107, int32(2068))
	v111 = v103 + int32(8)
	if v111 == v107 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v111
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v103
	v127 = v103
	v128 = v103
	goto L41
L45:
	;
	goto L44
L46:
	;
	goto L47
L47:
	;
	v115 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 2))) = uint16(v115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 1))) = uint8(v115)
	v121 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 2, 2))) = uint16(v121)
	goto L44
L48:
	;
	if v128 == int32(0) {
		goto L37
	} else {
		goto L64
	}
L49:
	;
	v142 = int32(-98)
	goto L51
L50:
	;
	v142 = v132
	goto L51
L51:
	;
	v144 = base.B2i32(v130 == v131)
	if v130 == v131 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v145 = v142
	goto L54
L53:
	;
	v145 = int32(-98)
	goto L54
L54:
	;
	if v130 == v131 {
		v169 = v145
		goto L55
	} else {
		goto L56
	}
L55:
	;
	goto L48
L56:
	;
	if v141 != 0 {
		v169 = v145
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2, 2))))
	if base.Ui32(v148) < base.Ui32(v147) {
		v169 = int32(-98)
		goto L55
	} else {
		goto L58
	}
L58:
	;
	if v147 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 2))) = uint16(v164)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 1))) = uint8(v166)
	v169 = int32(0)
	goto L55
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4))) = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v155 = v147 << (uint(int32(2)) % 32)
	if v155 == int32(0) {
		goto L59
	} else {
		goto L63
	}
L63:
	;
	base.MemoryCopy(m, v131+int32(8), v9+int32(2068), v155)
	goto L59
L64:
	;
	if v169 == int32(0) {
		goto L37
	} else {
		goto L65
	}
L65:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	F_wolfSSL_Free(m, v128)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L10
	} else {
		goto L66
	}
L66:
	;
	goto L38
L67:
	;
	v182 = int32(0)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v183 == v182 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	if v253 != 0 {
		goto L98
	} else {
		goto L99
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v271 = v97
	goto L4
L70:
	;
	v187 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L10
	} else {
		goto L73
	}
L71:
	;
	v211 = v183
	v212 = v182
	goto L72
L72:
	;
	v214 = v9 + int32(4120)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
	v216 = int32(0)
	v225 = base.B2i32(v214 == v216) | base.B2i32(v215 == v216)
	if v225 != 0 {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	if v187 == int32(0) {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v191 = int32(0)
	base.MemoryFill(m, v187, v191, int32(2068))
	v195 = v187 + int32(8)
	if v195 == v191 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v187
	v211 = v187
	v212 = v187
	goto L72
L76:
	;
	goto L75
L77:
	;
	goto L78
L78:
	;
	v199 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v199)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v199
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 1))) = uint8(v199)
	v205 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 2))) = uint16(v205)
	goto L75
L79:
	;
	if v212 == int32(0) {
		goto L68
	} else {
		goto L95
	}
L80:
	;
	v226 = int32(-98)
	goto L82
L81:
	;
	v226 = v216
	goto L82
L82:
	;
	v228 = base.B2i32(v214 == v215)
	if v214 == v215 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v229 = v226
	goto L85
L84:
	;
	v229 = int32(-98)
	goto L85
L85:
	;
	if v214 == v215 {
		v253 = v229
		goto L86
	} else {
		goto L87
	}
L86:
	;
	goto L79
L87:
	;
	if v225 != 0 {
		v253 = v229
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 2, 2))))
	if base.Ui32(v232) < base.Ui32(v231) {
		v253 = int32(-98)
		goto L86
	} else {
		goto L89
	}
L89:
	;
	if v231 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))) = uint16(v248)
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 1))) = uint8(v250)
	v253 = int32(0)
	goto L86
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4))) = int32(0)
	goto L90
L92:
	;
	goto L93
L93:
	;
	v239 = v231 << (uint(int32(2)) % 32)
	if v239 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	base.MemoryCopy(m, v215+int32(8), v9+int32(4128), v239)
	goto L90
L95:
	;
	if v253 == int32(0) {
		goto L68
	} else {
		goto L96
	}
L96:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	F_wolfSSL_Free(m, v212)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L10
	} else {
		goto L97
	}
L97:
	;
	goto L69
L98:
	;
	v268 = int32(-1)
	goto L100
L99:
	;
	v268 = int32(1)
	goto L100
L100:
	;
	v271 = v268
	goto L4
}
func F_execute(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v11 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 9, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v15
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 944, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v10, int32(23), v8+int32(4), int32(9), l1, l2, v11, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 748, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v30
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 704, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v32
			v47 = int32(1)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v48 == int32(0) {
				v71 = v47
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v51
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))))
				if v53 != 0 {
					v58 = F___stpcpy(m, l0+int32(184), v10+int32(95))
					mBase = m.M
				} else {
				}
				v63 = F___stpcpy(m, l0+int32(696), v10+int32(607))
				mBase = m.M
				v71 = v47
			}
			m.G0 = v8 + int32(16)
			return v71
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 944, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v10)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 748, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v40
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 704, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v42
				if v36 == int32(0) {
					v64 = int32(0)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 896, 4)))
					if v65 != int32(1) {
						v71 = v64
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 896, 4))) = int32(3)
						v71 = v64
					}
				} else {
					v47 = int32(1)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					if v48 == int32(0) {
						v71 = v47
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v51
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))))
						if v53 != 0 {
							v58 = F___stpcpy(m, l0+int32(184), v10+int32(95))
							mBase = m.M
						} else {
						}
						v63 = F___stpcpy(m, l0+int32(696), v10+int32(607))
						mBase = m.M
						v71 = v47
					}
				}
				m.G0 = v8 + int32(16)
				return v71
			}
		}
	}
}
func F_extend_directory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v285 int32
	_ = v285
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v361 int64
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v542 int32
	_ = v542
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v653 int32
	_ = v653
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v670 int32
	_ = v670
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v691 int32
	_ = v691
	var v701 int32
	_ = v701
	var v708 int32
	_ = v708
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v727 int32
	_ = v727
	var __phi727 int32
	_ = __phi727
	var v733 int32
	_ = v733
	var __phi733 int32
	_ = __phi733
	var v734 int32
	_ = v734
	var __phi734 int32
	_ = __phi734
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v767 int32
	_ = v767
	var v793 int32
	_ = v793
	v4 = l3
	v16 = l1 + l2
	v17 = int32(2)
	v18 = v4 << (uint(v17) % 32)
	v19 = v16 - v18
	v20 = int32(4)
	v21 = v19 - v20
	v22 = l4 - v4
	v26 = v22<<(uint(v17)%32) + v20
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		v32 = v19 - int32(2)
		v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
		v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
		v35 = v33 + v34
		if base.Ui32(v35+v26) <= base.Ui32(l2-v18-int32(4)) {
			v592 = v35
			v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v596 - v26
			v600 = l4 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v600)
			v606 = v21 + (v22^int32(-1))<<(uint(int32(2))%32)
			v608 = v606 - (l1 + v592)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 2, 2))) = uint16(v608)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 2))) = uint16(v592)
			v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v611 - v608
			v614 = int32(0)
			if base.Ui32(l4) <= base.Ui32(v4) {
				v793 = v614
			} else {
				v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
				v618 = l4 - int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v618)
				v620 = int32(3)
				v621 = v22 & v620
				if base.Ui32(v620) <= base.Ui32(v618-v4) {
					v635 = int32(255)
					v639 = l4
					v642 = l2 - l4<<(uint(int32(2))%32) + l1 - int32(12)
					v643 = v22 & int32(-4)
					for {
						v653 = v639 - int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(11))), 0, 1))) = uint8(v653)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(10))), 0, 1))) = uint8(v635)
						v660 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(8))), 0, 2))) = uint16(v660)
						v665 = v639 - int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(15))), 0, 1))) = uint8(v665)
						v670 = v639 - int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(14))), 0, 1))) = uint8(v670)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(12))), 0, 2))) = uint16(v660)
						v678 = int32(4)
						v679 = v639 - v678
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(19))), 0, 1))) = uint8(v679)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(18))), 0, 1))) = uint8(v653)
						v685 = v642 + int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 2))) = uint16(v660)
						v691 = v639 - int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(23))), 0, 1))) = uint8(v691)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(22))), 0, 1))) = uint8(v665)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(20))), 0, 2))) = uint16(v660)
						v701 = v643 - v678
						if v701 != 0 {
							v635 = v679
							v639 = v679
							v642 = v685
							v643 = v701
							continue
						} else {
							break
						}
						break
					}
					if v621 == int32(0) {
						v767 = v685
					} else {
						v708 = v642 + int32(20)
						v715 = v679
						v716 = v679 - int32(1)
						__phi727 = int32(0)
						__phi733 = v715
						__phi734 = v716
						v727 = __phi727
						v733 = __phi733
						v734 = __phi734
						for {
							v741 = v708 + v727
							v745 = v734 - int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
							v750 = int32(4)
							v752 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
							v755 = v727 + v750
							if v621<<(uint(int32(2))%32) != v755 {
								__phi727 = v755
								__phi733 = v734
								__phi734 = v745
								v727 = __phi727
								v733 = __phi733
								v734 = __phi734
								continue
							} else {
								break
							}
							break
						}
						v767 = v708 + v755 - int32(4)
					}
				} else {
					v708 = v606
					v715 = int32(255)
					v716 = v618
					__phi727 = int32(0)
					__phi733 = v715
					__phi734 = v716
					v727 = __phi727
					v733 = __phi733
					v734 = __phi734
					for {
						v741 = v708 + v727
						v745 = v734 - int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
						v750 = int32(4)
						v752 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
						v755 = v727 + v750
						if v621<<(uint(int32(2))%32) != v755 {
							__phi727 = v755
							__phi733 = v734
							__phi734 = v745
							v727 = __phi727
							v733 = __phi733
							v734 = __phi734
							continue
						} else {
							break
						}
						break
					}
					v767 = v708 + v755 - int32(4)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 7, 1))) = uint8(v616)
				if v616 == int32(255) {
					v793 = v614
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-v616<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v4)
					v793 = v614
				}
			}
		} else {
			v39 = v4 - int32(1)
			if l6 == int32(0) {
				v46 = int64(0)
				v47 = int32(0)
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 8)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 852, 4)))
				v46 = v44
				v47 = v45
			}
			v48 = int32(0)
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1464, 4)))
			v66 = l1 + v65
			v68 = v39 << (uint(int32(2)) % 32)
			v70 = int32(8)
			v71 = v66 - v68 - v70
			v73 = v66 - v70
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			if v48 < v48-v68 {
				v302 = v73
				v305 = v48
			} else {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2128, 4)))
				v81 = v79 + int32(12)
				if v46 != int64(0) {
					v90 = v81
					v91 = v81
					v92 = v81
					v94 = v48
					v95 = v73
					v98 = v48
					for {
						v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
						if v106 == int32(0) {
							v178 = v90
							v179 = v91
							v180 = v92
							v182 = v94
							v184 = v98
						} else {
							v110 = v95 + int32(2)
							v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))))
							if v111 == int32(0) {
								v140 = v106
								v141 = int32(0)
								v143 = v98
							} else {
								v115 = v106 + l1
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
								if v116&int32(1) == int32(0) {
									v140 = v106
									v141 = v111
									v143 = v98
								} else {
									v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1, 4))))
									v124 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(5))), 0, 2))))
									if base.Ui64(v46) <= base.Ui64(v121|v124<<(uint(int64(32))%64)) {
										v140 = v106
										v141 = v111
										v143 = v98
									} else {
										v129 = int32(6)
										v130 = v106 + v129
										v133 = v116 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v130)), 0, 1))) = uint8(v133)
										v136 = v111 - v129
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))) = uint16(v136)
										v140 = v130
										v141 = v136
										v143 = v98 + v129
									}
								}
							}
							if v140 != v90 {
								v146 = v90 - v92
								if v91 == v92 {
								} else {
									if v146 == int32(0) {
									} else {
										base.MemoryCopy(m, l1+v91, l1+v92, v146)
									}
								}
								v153 = v146 + v91
								v156 = v153
								v157 = v140
								v158 = v140 - v153
							} else {
								v156 = v91
								v157 = v92
								v158 = v94
							}
							v159 = v140 - v158
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))) = uint16(v159)
							v161 = v140 + v141
							if base.Ui32(v47) <= base.Ui32(v141) {
								v178 = v161
								v179 = v156
								v180 = v157
								v182 = v158
								v184 = v143
							} else {
								if v141 == int32(0) {
									v178 = v161
									v179 = v156
									v180 = v157
									v182 = v158
									v184 = v143
								} else {
									v165 = l1 + v156
									v166 = v161 - v157
									if v166 != 0 {
										base.MemoryCopy(m, v165, l1+v157, v166)
									} else {
									}
									v170 = v47 - v141
									if v170 != 0 {
										base.MemoryFill(m, v166+v165, int32(0), v170)
									} else {
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))) = uint16(v47)
									v176 = v47 + v156
									v178 = v176
									v179 = v176
									v180 = v176
									v182 = int32(0)
									v184 = v143 - v170
								}
							}
						}
						v188 = v95 - int32(4)
						if base.Ui32(v71) <= base.Ui32(v188) {
							v90 = v178
							v91 = v179
							v92 = v180
							v94 = v182
							v95 = v188
							v98 = v184
							continue
						} else {
							break
						}
						break
					}
					v268 = v178
					v269 = v179
					v270 = v180
					v273 = v188
					v276 = v184
				} else {
					v196 = v81
					v197 = v81
					v198 = v81
					v200 = v48
					v201 = v73
					v204 = v48
					for {
						v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))))
						if v212 == int32(0) {
							v251 = v196
							v252 = v197
							v253 = v198
							v255 = v200
							v257 = v204
						} else {
							v216 = v201 + int32(2)
							v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))))
							if v212 != v196 {
								v219 = v196 - v198
								if v197 == v198 {
								} else {
									if v219 == int32(0) {
									} else {
										base.MemoryCopy(m, l1+v197, l1+v198, v219)
									}
								}
								v226 = v219 + v197
								v229 = v226
								v230 = v212
								v231 = v212 - v226
							} else {
								v229 = v197
								v230 = v198
								v231 = v200
							}
							v232 = v212 - v231
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))) = uint16(v232)
							v234 = v212 + v217
							if base.Ui32(v47) <= base.Ui32(v217) {
								v251 = v234
								v252 = v229
								v253 = v230
								v255 = v231
								v257 = v204
							} else {
								if v217 == int32(0) {
									v251 = v234
									v252 = v229
									v253 = v230
									v255 = v231
									v257 = v204
								} else {
									v238 = l1 + v229
									v239 = v234 - v230
									if v239 != 0 {
										base.MemoryCopy(m, v238, l1+v230, v239)
									} else {
									}
									v243 = v47 - v217
									if v243 != 0 {
										base.MemoryFill(m, v239+v238, int32(0), v243)
									} else {
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))) = uint16(v47)
									v249 = v47 + v229
									v251 = v249
									v252 = v249
									v253 = v249
									v255 = int32(0)
									v257 = v204 - v243
								}
							}
						}
						v260 = v201 - int32(4)
						if base.Ui32(v71) <= base.Ui32(v260) {
							v196 = v251
							v197 = v252
							v198 = v253
							v200 = v255
							v201 = v260
							v204 = v257
							continue
						} else {
							break
						}
						break
					}
					v268 = v251
					v269 = v252
					v270 = v253
					v273 = v260
					v276 = v257
				}
				if v269 == v270 {
					v302 = v273
					v305 = v276
				} else {
					v285 = v268 - v270
					if v285 == int32(0) {
						v302 = v273
						v305 = v276
					} else {
						base.MemoryCopy(m, l1+v269, l1+v270, v285)
						v302 = v273
						v305 = v276
					}
				}
			}
			v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
			if v74-int32(1) != v39 {
				v321 = v65 - v74<<(uint(int32(2))%32) - int32(4)
				v322 = l1 + v321
				if base.Ui32(v302) < base.Ui32(v322) {
					v520 = v322
					v527 = v321
				} else {
					if v46 != int64(0) {
						v327 = v322
						v334 = v321
						v335 = v321
						v336 = v321
						v342 = int32(0)
						for {
							v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 2))))
							if v349 != 0 {
								v351 = v327 + int32(2)
								v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))))
								v353 = v352 + v349
								v354 = l1 + v349
								v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
								if v355&int32(1) != 0 {
									v358 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1, 4))))
									v361 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(5))), 0, 2))))
									if base.Ui64(v358|v361<<(uint(int64(32))%64)) < base.Ui64(v46) {
										v366 = int32(6)
										v367 = v349 + v366
										v370 = v355 & int32(254)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v367)), 0, 1))) = uint8(v370)
										v373 = v352 - v366
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))) = uint16(v373)
										v375 = v367
										v376 = v373
									} else {
										v375 = v349
										v376 = v352
									}
									if base.Ui32(v376) < base.Ui32(v47) {
										v378 = v47 - v376
										if base.Ui32(v336) < base.Ui32(v378+v353) {
											v382 = v378 + (v353 - v336)
											if v376 != 0 {
												v383 = l1 + v375
												base.MemoryCopy(m, v383-v382, v383, v376)
											} else {
											}
											v388 = v375 - v382
										} else {
											v388 = v375
										}
										if v378 != 0 {
											base.MemoryFill(m, l1+v336-v378, int32(0), v378)
										} else {
										}
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))) = uint16(v47)
										v397 = v388
										v398 = v336 - v378
									} else {
										v397 = v375
										v398 = v336
									}
									v403 = v397
									v404 = v398
									v407 = v397 + v376
								} else {
									v403 = v349
									v404 = v336
									v407 = v353
								}
								if v404 != v407 {
									v410 = v335 - v404
									if v334 == v335 {
									} else {
										if v410 == int32(0) {
										} else {
											base.MemoryCopy(m, l1+v334-v410, l1+v404, v410)
										}
									}
									v418 = v334 - v410
									v420 = v418
									v421 = v407
									v423 = v418 - v407
								} else {
									v420 = v334
									v421 = v335
									v423 = v342
								}
								v424 = v403 + v423
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 2))) = uint16(v424)
								v427 = v420
								v428 = v421
								v429 = v403
								v434 = v423
							} else {
								v427 = v334
								v428 = v335
								v429 = v336
								v434 = v342
							}
							v437 = v327 + int32(4)
							if base.Ui32(v437) <= base.Ui32(v302) {
								v327 = v437
								v334 = v427
								v335 = v428
								v336 = v429
								v342 = v434
								continue
							} else {
								break
							}
							break
						}
						v491 = v437
						v498 = v427
						v499 = v428
						v500 = v429
					} else {
						v440 = v322
						v445 = int32(0)
						v447 = v321
						v448 = v321
						v449 = v321
						for {
							v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))))
							if v462 != 0 {
								v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+int32(2))), 0, 2))))
								v466 = v465 + v462
								if v449 != v466 {
									v468 = v448 - v449
									if v447 == v448 {
									} else {
										if v468 == int32(0) {
										} else {
											base.MemoryCopy(m, l1+v447-v468, l1+v449, v468)
										}
									}
									v476 = v447 - v468
									v478 = v476 - v466
									v479 = v476
									v480 = v466
								} else {
									v478 = v445
									v479 = v447
									v480 = v448
								}
								v481 = v478 + v462
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))) = uint16(v481)
								v483 = v478
								v484 = v479
								v485 = v480
								v486 = v462
							} else {
								v483 = v445
								v484 = v447
								v485 = v448
								v486 = v449
							}
							v489 = v440 + int32(4)
							if base.Ui32(v489) <= base.Ui32(v302) {
								v440 = v489
								v445 = v483
								v447 = v484
								v448 = v485
								v449 = v486
								continue
							} else {
								break
							}
							break
						}
						v491 = v489
						v498 = v484
						v499 = v485
						v500 = v486
					}
					if v498 == v499 {
						v520 = v491
						v527 = v500
					} else {
						v514 = v499 - v500
						if v514 != 0 {
							base.MemoryCopy(m, l1+v498-v514, l1+v500, v514)
						} else {
						}
						v520 = v491
						v527 = v498 - v514
					}
				}
				v542 = v527 - v313
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 2, 2))) = uint16(v542)
			} else {
				v551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
				v552 = v551 + v305
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))) = uint16(v552)
				v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
				v556 = v554 & int32(127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v556)
			}
			v580 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))))
			v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
			v582 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v582
			if base.Ui32(v582) < base.Ui32(v26) {
				v793 = int32(1)
			} else {
				v592 = v580 + v581
				v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v596 - v26
				v600 = l4 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v600)
				v606 = v21 + (v22^int32(-1))<<(uint(int32(2))%32)
				v608 = v606 - (l1 + v592)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 2, 2))) = uint16(v608)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 2))) = uint16(v592)
				v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v611 - v608
				v614 = int32(0)
				if base.Ui32(l4) <= base.Ui32(v4) {
					v793 = v614
				} else {
					v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
					v618 = l4 - int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v618)
					v620 = int32(3)
					v621 = v22 & v620
					if base.Ui32(v620) <= base.Ui32(v618-v4) {
						v635 = int32(255)
						v639 = l4
						v642 = l2 - l4<<(uint(int32(2))%32) + l1 - int32(12)
						v643 = v22 & int32(-4)
						for {
							v653 = v639 - int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(11))), 0, 1))) = uint8(v653)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(10))), 0, 1))) = uint8(v635)
							v660 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(8))), 0, 2))) = uint16(v660)
							v665 = v639 - int32(3)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(15))), 0, 1))) = uint8(v665)
							v670 = v639 - int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(14))), 0, 1))) = uint8(v670)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(12))), 0, 2))) = uint16(v660)
							v678 = int32(4)
							v679 = v639 - v678
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(19))), 0, 1))) = uint8(v679)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(18))), 0, 1))) = uint8(v653)
							v685 = v642 + int32(16)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 2))) = uint16(v660)
							v691 = v639 - int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(23))), 0, 1))) = uint8(v691)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(22))), 0, 1))) = uint8(v665)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(20))), 0, 2))) = uint16(v660)
							v701 = v643 - v678
							if v701 != 0 {
								v635 = v679
								v639 = v679
								v642 = v685
								v643 = v701
								continue
							} else {
								break
							}
							break
						}
						if v621 == int32(0) {
							v767 = v685
						} else {
							v708 = v642 + int32(20)
							v715 = v679
							v716 = v679 - int32(1)
							__phi727 = int32(0)
							__phi733 = v715
							__phi734 = v716
							v727 = __phi727
							v733 = __phi733
							v734 = __phi734
							for {
								v741 = v708 + v727
								v745 = v734 - int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
								v750 = int32(4)
								v752 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
								v755 = v727 + v750
								if v621<<(uint(int32(2))%32) != v755 {
									__phi727 = v755
									__phi733 = v734
									__phi734 = v745
									v727 = __phi727
									v733 = __phi733
									v734 = __phi734
									continue
								} else {
									break
								}
								break
							}
							v767 = v708 + v755 - int32(4)
						}
					} else {
						v708 = v606
						v715 = int32(255)
						v716 = v618
						__phi727 = int32(0)
						__phi733 = v715
						__phi734 = v716
						v727 = __phi727
						v733 = __phi733
						v734 = __phi734
						for {
							v741 = v708 + v727
							v745 = v734 - int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
							v750 = int32(4)
							v752 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
							v755 = v727 + v750
							if v621<<(uint(int32(2))%32) != v755 {
								__phi727 = v755
								__phi733 = v734
								__phi734 = v745
								v727 = __phi727
								v733 = __phi733
								v734 = __phi734
								continue
							} else {
								break
							}
							break
						}
						v767 = v708 + v755 - int32(4)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 7, 1))) = uint8(v616)
					if v616 == int32(255) {
						v793 = v614
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-v616<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v4)
						v793 = v614
					}
				}
			}
		}
	} else {
		v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2128, 4)))
		v592 = v587 + int32(12)
		v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v596 - v26
		v600 = l4 + int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v600)
		v606 = v21 + (v22^int32(-1))<<(uint(int32(2))%32)
		v608 = v606 - (l1 + v592)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 2, 2))) = uint16(v608)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 2))) = uint16(v592)
		v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v611 - v608
		v614 = int32(0)
		if base.Ui32(l4) <= base.Ui32(v4) {
			v793 = v614
		} else {
			v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
			v618 = l4 - int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v618)
			v620 = int32(3)
			v621 = v22 & v620
			if base.Ui32(v620) <= base.Ui32(v618-v4) {
				v635 = int32(255)
				v639 = l4
				v642 = l2 - l4<<(uint(int32(2))%32) + l1 - int32(12)
				v643 = v22 & int32(-4)
				for {
					v653 = v639 - int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(11))), 0, 1))) = uint8(v653)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(10))), 0, 1))) = uint8(v635)
					v660 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(8))), 0, 2))) = uint16(v660)
					v665 = v639 - int32(3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(15))), 0, 1))) = uint8(v665)
					v670 = v639 - int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(14))), 0, 1))) = uint8(v670)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(12))), 0, 2))) = uint16(v660)
					v678 = int32(4)
					v679 = v639 - v678
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(19))), 0, 1))) = uint8(v679)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(18))), 0, 1))) = uint8(v653)
					v685 = v642 + int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 2))) = uint16(v660)
					v691 = v639 - int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(23))), 0, 1))) = uint8(v691)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(22))), 0, 1))) = uint8(v665)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(20))), 0, 2))) = uint16(v660)
					v701 = v643 - v678
					if v701 != 0 {
						v635 = v679
						v639 = v679
						v642 = v685
						v643 = v701
						continue
					} else {
						break
					}
					break
				}
				if v621 == int32(0) {
					v767 = v685
				} else {
					v708 = v642 + int32(20)
					v715 = v679
					v716 = v679 - int32(1)
					__phi727 = int32(0)
					__phi733 = v715
					__phi734 = v716
					v727 = __phi727
					v733 = __phi733
					v734 = __phi734
					for {
						v741 = v708 + v727
						v745 = v734 - int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
						v750 = int32(4)
						v752 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
						v755 = v727 + v750
						if v621<<(uint(int32(2))%32) != v755 {
							__phi727 = v755
							__phi733 = v734
							__phi734 = v745
							v727 = __phi727
							v733 = __phi733
							v734 = __phi734
							continue
						} else {
							break
						}
						break
					}
					v767 = v708 + v755 - int32(4)
				}
			} else {
				v708 = v606
				v715 = int32(255)
				v716 = v618
				__phi727 = int32(0)
				__phi733 = v715
				__phi734 = v716
				v727 = __phi727
				v733 = __phi733
				v734 = __phi734
				for {
					v741 = v708 + v727
					v745 = v734 - int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(7))), 0, 1))) = uint8(v745)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+int32(6))), 0, 1))) = uint8(v733)
					v750 = int32(4)
					v752 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741+v750)), 0, 2))) = uint16(v752)
					v755 = v727 + v750
					if v621<<(uint(int32(2))%32) != v755 {
						__phi727 = v755
						__phi733 = v734
						__phi734 = v745
						v727 = __phi727
						v733 = __phi733
						v734 = __phi734
						continue
					} else {
						break
					}
					break
				}
				v767 = v708 + v755 - int32(4)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 7, 1))) = uint8(v616)
			if v616 == int32(255) {
				v793 = v614
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-v616<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v4)
				v793 = v614
			}
		}
	}
	return v793
}
