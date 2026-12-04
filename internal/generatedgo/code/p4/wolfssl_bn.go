package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_CTX_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = v4
	goto L7
L5:
	;
	goto L6
L6:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L12
	} else {
		goto L16
	}
L7:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v10 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	F_wolfSSL_Free(m, v10)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L12
	} else {
		goto L14
	}
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v16 != 0 {
		v6 = v16
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	goto L3
}
func F_wolfSSL_BN_MONT_CTX_new(m *base.Module) int32 {
	return int32(18997880)
}
func F_wolfSSL_BN_add_word(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	v3 = int32(0)
	if l0 == v3 {
		v274 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v274
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		v274 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = int32(0)
	v14 = int32(-98)
	if v6 == v9 {
		v258 = v14
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v274 = base.B2i32(v270 == int32(0))
	goto L1
L5:
	;
	v270 = v258
	goto L4
L6:
	;
	if v6 == int32(0) {
		v258 = v14
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))))
	switch v20 {
	case 0:
		goto L10
	case 1:
		goto L9
	default:
		goto L8
	}
L8:
	;
	if base.Ui32(v19&int32(65535)) <= base.Ui32(int32(1)) {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v122) < base.Ui32(v19&int32(65535)) {
		v258 = v14
		goto L5
	} else {
		goto L30
	}
L10:
	;
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v21) <= base.Ui32(v19&int32(65535)) {
		v258 = v14
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v27 == v25 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
	v31 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(base.B2i32(l1 != v31))
	v270 = v31
	goto L4
L13:
	;
	goto L14
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v27)
	v37 = l1 + v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v37
	if base.Ui32(v35) <= base.Ui32(v37) {
		v92 = v9
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v94 = int32(0)
	if v6 == v6 {
		v258 = v94
		goto L5
	} else {
		goto L25
	}
L16:
	;
	v40 = int32(1)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v41) < base.Ui32(int32(2)) {
		v70 = v41
		v71 = v40
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v70 != v71 {
		v92 = v71
		goto L15
	} else {
		goto L23
	}
L18:
	;
	v48 = int32(12)
	v51 = v40
	goto L19
L19:
	;
	v53 = v6 + v48
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v57 = v55 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v57
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v57 != 0 {
		v70 = v59
		v71 = v51
		goto L17
	} else {
		goto L21
	}
L20:
	;
	v70 = v59
	v71 = v63
	goto L17
L21:
	;
	v63 = v51 + int32(1)
	if base.Ui32(v63) < base.Ui32(v59) {
		v48 = v48 + int32(4)
		v51 = v63
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v74) <= base.Ui32(v71) {
		v258 = v14
		goto L5
	} else {
		goto L24
	}
L24:
	;
	v76 = int32(1)
	v77 = v27 + v76
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8)+v71<<(uint(int32(2))%32))), 0, 4))) = v76
	v92 = v71
	goto L15
L25:
	;
	v97 = v92 + int32(1)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v98) <= base.Ui32(v97) {
		v258 = v94
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v107 = v92<<(uint(int32(2))%32) + int32(12)
	v109 = v97
	goto L27
L27:
	;
	v112 = v6 + v107
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v114
	v119 = v109 + int32(1)
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v119) < base.Ui32(v120) {
		v107 = v107 + int32(4)
		v109 = v119
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v258 = v94
	goto L5
L29:
	;
	goto L28
L30:
	;
	goto L8
L31:
	;
	v246 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v246)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(base.B2i32(l1 != v249))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1 - v249
	v258 = v246
	goto L5
L32:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	if base.Ui32(v130) <= base.Ui32(l1) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v132 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v132)
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v134)
	if v134 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	v138 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v138
	v270 = v138
	goto L4
L37:
	;
	goto L38
L38:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v141 - l1
	if base.Ui32(l1) <= base.Ui32(v141) {
		v184 = int32(1)
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v6 == v6 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v146 = int32(2)
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v147) < base.Ui32(v146) {
		v184 = v146
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v156 = int32(12)
	v157 = int32(1)
	goto L42
L42:
	;
	v160 = v6 + v156
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v162 - int32(1)
	if v162 != 0 {
		v173 = v157
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v184 = v173 + int32(1)
	goto L39
L44:
	;
	goto L43
L45:
	;
	v169 = v157 + int32(1)
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v169) < base.Ui32(v170) {
		v156 = v156 + int32(4)
		v157 = v169
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v173 = v169
	goto L44
L47:
	;
	v223 = v134<<(uint(int32(2))%32) + v6 + int32(4)
	v226 = v134
	goto L54
L48:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v186) <= base.Ui32(v184) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v196 = v184<<(uint(int32(2))%32) + int32(8)
	v197 = v184
	goto L50
L50:
	;
	v200 = v6 + v196
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v202
	v207 = v197 + int32(1)
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v207) < base.Ui32(v208) {
		v196 = v196 + int32(4)
		v197 = v207
		goto L50
	} else {
		goto L52
	}
L51:
	;
	goto L47
L52:
	;
	goto L51
L53:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v242)
	v270 = int32(0)
	goto L4
L54:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	if v231 != 0 {
		v242 = v226
		goto L53
	} else {
		goto L56
	}
L55:
	;
	v242 = int32(0)
	goto L53
L56:
	;
	if base.B2i32(v226 < int32(2)) == int32(0) {
		v223 = v223 - int32(4)
		v226 = v226 - int32(1)
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
}
func F_wolfSSL_BN_clear(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	if l0 == int32(0) {
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v4 == int32(0) {
		} else {
			if v4 != 0 {
				v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 2))))
				v12 = v10 << (uint(int32(2)) % 32)
				v13 = base.AtomicFence(m)
				v15 = v4 + int32(8)
				if v15&int32(3) == int32(0) {
					v58 = v12
					v59 = v15
					if base.Ui32(int32(4)) <= base.Ui32(v58) {
						v63 = v58 & int32(-4)
						if v63 != 0 {
							base.MemoryFill(m, v59, int32(0), v63)
						} else {
						}
						v69 = v58 & int32(3)
						v70 = v59 + v63
					} else {
						v69 = v58
						v70 = v59
					}
					if v69 == int32(0) {
					} else {
						if v69 == int32(0) {
						} else {
							base.MemoryFill(m, v70, int32(0), v69)
						}
					}
					v78 = base.AtomicFence(m)
				} else {
					if v10 == int32(0) {
					} else {
						v22 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 1))) = uint8(v22)
						v25 = v4 + int32(9)
						if v25&int32(3) == v22 {
							v58 = v12 - int32(1)
							v59 = v25
						} else {
							v32 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 9, 1))) = uint8(v32)
							v35 = v4 + int32(10)
							if v35&int32(3) == v32 {
								v58 = v12 - int32(2)
								v59 = v35
							} else {
								v42 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10, 1))) = uint8(v42)
								v45 = v4 + int32(11)
								if v45&int32(3) == v42 {
									v58 = v12 - int32(3)
									v59 = v45
								} else {
									v52 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 11, 1))) = uint8(v52)
									v58 = v12 - int32(4)
									v59 = v4 + int32(12)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v58) {
							v63 = v58 & int32(-4)
							if v63 != 0 {
								base.MemoryFill(m, v59, int32(0), v63)
							} else {
							}
							v69 = v58 & int32(3)
							v70 = v59 + v63
						} else {
							v69 = v58
							v70 = v59
						}
						if v69 == int32(0) {
						} else {
							if v69 == int32(0) {
							} else {
								base.MemoryFill(m, v70, int32(0), v69)
							}
						}
						v78 = base.AtomicFence(m)
					}
				}
				v82 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))) = uint16(v82)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v82
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 1))) = uint8(v82)
			} else {
			}
		}
	}
	return
}
func F_wolfSSL_BN_clear_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v3 == int32(0) {
		} else {
			if v3 != 0 {
				v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2, 2))))
				v11 = v9 << (uint(int32(2)) % 32)
				v12 = base.AtomicFence(m)
				v14 = v3 + int32(8)
				if v14&int32(3) == int32(0) {
					v57 = v11
					v58 = v14
					if base.Ui32(int32(4)) <= base.Ui32(v57) {
						v62 = v57 & int32(-4)
						if v62 != 0 {
							base.MemoryFill(m, v58, int32(0), v62)
						} else {
						}
						v68 = v57 & int32(3)
						v69 = v58 + v62
					} else {
						v68 = v57
						v69 = v58
					}
					if v68 == int32(0) {
					} else {
						if v68 == int32(0) {
						} else {
							base.MemoryFill(m, v69, int32(0), v68)
						}
					}
					v77 = base.AtomicFence(m)
				} else {
					if v9 == int32(0) {
					} else {
						v21 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 1))) = uint8(v21)
						v24 = v3 + int32(9)
						if v24&int32(3) == v21 {
							v57 = v11 - int32(1)
							v58 = v24
						} else {
							v31 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 9, 1))) = uint8(v31)
							v34 = v3 + int32(10)
							if v34&int32(3) == v31 {
								v57 = v11 - int32(2)
								v58 = v34
							} else {
								v41 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 10, 1))) = uint8(v41)
								v44 = v3 + int32(11)
								if v44&int32(3) == v41 {
									v57 = v11 - int32(3)
									v58 = v44
								} else {
									v51 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 11, 1))) = uint8(v51)
									v57 = v11 - int32(4)
									v58 = v3 + int32(12)
								}
							}
						}
						if base.Ui32(int32(4)) <= base.Ui32(v57) {
							v62 = v57 & int32(-4)
							if v62 != 0 {
								base.MemoryFill(m, v58, int32(0), v62)
							} else {
							}
							v68 = v57 & int32(3)
							v69 = v58 + v62
						} else {
							v68 = v57
							v69 = v58
						}
						if v68 == int32(0) {
						} else {
							if v68 == int32(0) {
							} else {
								base.MemoryFill(m, v69, int32(0), v68)
							}
						}
						v77 = base.AtomicFence(m)
					}
				}
				v81 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v81)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))) = v81
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v81)
			} else {
			}
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		}
		F_wolfSSL_Free(m, l0)
		mBase = m.M
		v94 = m.ExcPending
		if v94 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_BN_get_word(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	v2 = int32(0)
	if l0 == v2 {
		v77 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v77
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		v77 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = int32(0)
	if v6 == v10 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if int32(4) < v70 {
		v77 = int32(-1)
		goto L1
	} else {
		goto L24
	}
L5:
	;
	v70 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v16 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v70 = (v60 + int32(7)) >> (uint(int32(3)) % 32)
	goto L4
L9:
	;
	v60 = v10
	goto L8
L10:
	;
	goto L11
L11:
	;
	v28 = v16<<(uint(int32(2))%32) + v6 + int32(4)
	v30 = v16 << (uint(int32(5)) % 32)
	v31 = v16 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v32) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v32 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v60 = int32(0)
	goto L8
L15:
	;
	v38 = v31 - int32(1)
	if int32(2) <= v38 {
		v28 = v28 - int32(4)
		v30 = v30 - int32(32)
		v31 = v38
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v60 = v30 - base.I32_clz(v32)
	goto L8
L18:
	;
	goto L19
L19:
	;
	if v32 < int32(0) {
		v60 = v30
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v49 = v32
	v50 = v30
	goto L21
L21:
	;
	v52 = int32(1)
	v53 = v50 - v52
	v55 = v49 << (uint(v52) % 32)
	if int32(0) <= v55 {
		v49 = v55
		v50 = v53
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v60 = v53
	goto L8
L23:
	;
	goto L22
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(8))), 0, 4)))
	v77 = v76
	goto L1
}
func F_wolfSSL_BN_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	if l0 != 0 {
		v3 = int32(0)
		base.MemoryFill(m, l0, v3, int32(2068))
		v7 = l0 + int32(8)
		if v7 == v3 {
		} else {
			v11 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v11)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v11
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))) = uint8(v11)
			v17 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))) = uint16(v17)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v7
	} else {
	}
	return
}
func F_wolfSSL_BN_mod_exp_mont_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v9 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			return int32(0)
		} else {
			v17 = int32(0)
			base.MemoryFill(m, v9, v17, int32(2068))
			v22 = v9 + int32(8)
			if v22 == v17 {
			} else {
				v26 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v26)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v26
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v26)
				v32 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v32)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
			if v22 == int32(0) {
				v47 = int32(-98)
			} else {
				v40 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v40)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = l1
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(base.B2i32(l1 != v40))
				v47 = v40
			}
			if l0 == int32(0) {
				v85 = v17
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v91 = v85
			} else {
				if v47 != 0 {
					v85 = v17
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v91 = v85
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v50 == int32(0) {
						v85 = v17
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v91 = v85
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						if l2 == int32(0) {
							v91 = v17
						} else {
							if v53 == int32(0) {
								v91 = v17
							} else {
								if l3 == int32(0) {
									v85 = v17
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									if v60 == int32(0) {
										v85 = v17
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
										if v63 == int32(0) {
											v85 = v17
										} else {
											v67 = int32(-98)
											if v53 == int32(0) {
												v78 = v67
											} else {
												if v60 == int32(0) {
													v78 = v67
												} else {
													if v63 == int32(0) {
														v78 = v67
													} else {
														if v50 == int32(0) {
															v78 = v67
														} else {
															v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
															v77 = F_sp_exptmod_ex(m, v53, v60, v76, v63, v50)
															mBase = m.M
															v78 = v77
														}
													}
												}
											}
											v85 = base.B2i32(v78 == int32(0))
										}
									}
								}
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								v91 = v85
							}
						}
					}
				}
			}
			F_wolfSSL_Free(m, v9)
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return int32(0)
			} else {
				return v91
			}
		}
	}
}
func F_wolfSSL_BN_mod_word(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73 int32
	_ = v73
	var v78 int64
	_ = v78
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v115 int32
	_ = v115
	var v122 int64
	_ = v122
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int64
	_ = v169
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v227 int32
	_ = v227
	var v230 int64
	_ = v230
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int64
	_ = v279
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v328 int64
	_ = v328
	var v337 int32
	_ = v337
	var v340 int64
	_ = v340
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v362 int64
	_ = v362
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	var v373 int64
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v388 int64
	_ = v388
	var v399 int64
	_ = v399
	var v403 int64
	_ = v403
	var v410 int64
	_ = v410
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(-1)
	if l0 == int32(0) {
		v468 = v9
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v12 == int32(0) {
			v468 = v9
		} else {
			v16 = v7 + int32(12)
			v17 = int32(0)
			v20 = int64(0)
			v26 = int32(-98)
			if l1 == v17 {
				v455 = v26
			} else {
				if v12 == int32(0) {
					v455 = v26
				} else {
					if v16 == int32(0) {
						v455 = v26
					} else {
						v34 = l1 - int32(1)
						if l1&v34 == int32(0) {
							v38 = int32(0)
							v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
							if v39 == v38 {
								v449 = v38
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v449
								v455 = int32(0)
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
								v421 = v42 & v34
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v421
								v430 = int32(0)
								v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))))
								if v431 != int32(1) {
									v455 = v430
								} else {
									if v421 == int32(0) {
										v455 = v430
									} else {
										v449 = l1 - v421
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v449
										v455 = int32(0)
									}
								}
							}
						} else {
							switch l1 - int32(3) {
							case 0:
								v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
								if v46 == int32(0) {
									v122 = v20
								} else {
									if v46 == int32(1) {
										v86 = v20
										v87 = v17
										v101 = v87<<(uint(int32(2))%32) + v12 + int32(8)
										v102 = v46 - v87
										v104 = v86
										for {
											v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))))
											v111 = v104 + v110
											v115 = v102 - int32(1)
											if v115 != 0 {
												v101 = v101 + int32(4)
												v102 = v115
												v104 = v111
												continue
											} else {
												break
											}
											break
										}
										v122 = v111
									} else {
										v54 = v46 & int32(65534)
										v58 = v12 + int32(8)
										v59 = v54
										v63, v63__h = 0x0, 0x0
										for {
											v68, v68__h = base.Simd_p_v128_load32x2_u(m, v58, int32(0))
											v69, v69__h = base.Simd_p_i64x2_add(v63, v63__h, v68, v68__h)
											v73 = v59 - int32(2)
											if v73 != 0 {
												v58 = v58 + int32(8)
												v59 = v73
												v63, v63__h = v69, v69__h
												continue
											} else {
												break
											}
											break
										}
										__sv1, __sv1__h = base.Simd_p_fx62(m, v69, v69__h)
										v78 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
										if v46 == v54 {
											v122 = v78
										} else {
											v86 = v78
											v87 = v54
											v101 = v87<<(uint(int32(2))%32) + v12 + int32(8)
											v102 = v46 - v87
											v104 = v86
											for {
												v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))))
												v111 = v104 + v110
												v115 = v102 - int32(1)
												if v115 != 0 {
													v101 = v101 + int32(4)
													v102 = v115
													v104 = v111
													continue
												} else {
													break
												}
												break
											}
											v122 = v111
										}
									}
								}
								v130 = int64(32)
								v132 = v122&int64(4294967295) + int64(base.Ui64(v122)>>(uint(v130)%64))
								v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v132*int64(1431655765))>>(uint(v130)%64))*int64(4294967293)+v132)+int32(15991014))), 0, 1))))
								v421 = v143
							default:
								v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
								if base.Ui32(l1) <= base.Ui32(int32(65535)) {
									if v243 == int32(0) {
										v421 = v17
									} else {
										v249 = base.I32_div_u_s(int32(-1), l1)
										v250 = base.I64_extend_i32_u(v249)
										if v243 != int32(1) {
											v263 = v243
											v264 = v17
											v265 = v12 + v243<<(uint(int32(2))%32)
											v267 = v243 & int32(65534)
											for {
												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
												v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(4))), 0, 4)))
												v279 = int64(32)
												v288 = base.I32_rem_u_s(v276-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v276)|base.I64_extend_i32_u(v264)<<(uint(v279)%64))*v250)>>(uint(v279)%64))), l1)
												v299 = base.I32_rem_u_s(v272-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v272)|base.I64_extend_i32_u(v288)<<(uint(v279)%64))*v250)>>(uint(v279)%64))), l1)
												v302 = int32(2)
												v303 = v263 - v302
												v305 = v267 - v302
												if v305 != 0 {
													v263 = v303
													v264 = v299
													v265 = v265 - int32(8)
													v267 = v305
													continue
												} else {
													break
												}
												break
											}
											if v243&int32(1) == int32(0) {
												v421 = v299
											} else {
												v311 = v303
												v312 = v299
												v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311<<(uint(int32(2))%32)+v12+int32(4))), 0, 4)))
												v328 = int64(32)
												v337 = base.I32_rem_u_s(v325-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v325)|base.I64_extend_i32_u(v312)<<(uint(v328)%64))*v250)>>(uint(v328)%64))), l1)
												v421 = v337
											}
										} else {
											v311 = v243
											v312 = v17
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311<<(uint(int32(2))%32)+v12+int32(4))), 0, 4)))
											v328 = int64(32)
											v337 = base.I32_rem_u_s(v325-l1*base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v325)|base.I64_extend_i32_u(v312)<<(uint(v328)%64))*v250)>>(uint(v328)%64))), l1)
											v421 = v337
										}
									}
								} else {
									if v243 == int32(0) {
										v421 = v17
									} else {
										v340 = base.I64_extend_i32_u(l1)
										if v243 != int32(1) {
											v353 = v243
											v354 = v12 + v243<<(uint(int32(2))%32)
											v355 = v243 & int32(65534)
											v356 = v20
											for {
												v362 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))))
												v365 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(4))), 0, 4))))
												v366 = int64(32)
												v369 = base.I64_rem_u_s(v365|v356<<(uint(v366)%64), v340)
												v373 = base.I64_rem_u_s(v362|v369<<(uint(v366)%64), v340)
												v376 = int32(2)
												v377 = v353 - v376
												v379 = v355 - v376
												if v379 != 0 {
													v353 = v377
													v354 = v354 - int32(8)
													v355 = v379
													v356 = v373
													continue
												} else {
													break
												}
												break
											}
											if v243&int32(1) == int32(0) {
												v410 = v373
											} else {
												v385 = v377
												v388 = v373
												v399 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(int32(2))%32)+v12+int32(4))), 0, 4))))
												v403 = base.I64_rem_u_s(v399|v388<<(uint(int64(32))%64), v340)
												v410 = v403
											}
										} else {
											v385 = v243
											v388 = v20
											v399 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385<<(uint(int32(2))%32)+v12+int32(4))), 0, 4))))
											v403 = base.I64_rem_u_s(v399|v388<<(uint(int64(32))%64), v340)
											v410 = v403
										}
										v421 = base.I32_wrap_i64(v410)
									}
								}
							case 7:
								v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))))
								if v144 == int32(0) {
									v421 = v17
								} else {
									if v144 != int32(1) {
										v159 = v12 + v144<<(uint(int32(2))%32)
										v160 = v17
										v161 = v144
										v163 = v144 & int32(65534)
										for {
											v169 = int64(32)
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(4))), 0, 4)))
											v176 = int64(429496729)
											v181 = int32(-10)
											v184 = int32(10)
											v185 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v160)<<(uint(v169)%64)|base.I64_extend_i32_u(v173))*v176)>>(uint(v169)%64)))*v181+v173, v184)
											v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
											v201 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v185)<<(uint(v169)%64)|base.I64_extend_i32_u(v189))*v176)>>(uint(v169)%64)))*v181+v189, v184)
											v204 = int32(2)
											v205 = v161 - v204
											v207 = v163 - v204
											if v207 != 0 {
												v159 = v159 - int32(8)
												v160 = v201
												v161 = v205
												v163 = v207
												continue
											} else {
												break
											}
											break
										}
										if v144&int32(1) == int32(0) {
											v421 = v201
										} else {
											v214 = v201
											v215 = v205
											v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215<<(uint(int32(2))%32)+v12+int32(4))), 0, 4)))
											v230 = int64(32)
											v242 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v227)|base.I64_extend_i32_u(v214)<<(uint(v230)%64))*int64(429496729))>>(uint(v230)%64)))*int32(-10)+v227, int32(10))
											v421 = v242
										}
									} else {
										v214 = v17
										v215 = v144
										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215<<(uint(int32(2))%32)+v12+int32(4))), 0, 4)))
										v230 = int64(32)
										v242 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64((base.I64_extend_i32_u(v227)|base.I64_extend_i32_u(v214)<<(uint(v230)%64))*int64(429496729))>>(uint(v230)%64)))*int32(-10)+v227, int32(10))
										v421 = v242
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v421
							v430 = int32(0)
							v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))))
							if v431 != int32(1) {
								v455 = v430
							} else {
								if v421 == int32(0) {
									v455 = v430
								} else {
									v449 = l1 - v421
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v449
									v455 = int32(0)
								}
							}
						}
					}
				}
			}
			v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			if v455 != 0 {
				v466 = int32(-1)
			} else {
				v466 = v465
			}
			v468 = v466
		}
	}
	m.G0 = v7 + int32(16)
	return v468
}
func F_wolfSSL_BN_mul(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	v5 = int32(0)
	if l0 == v5 {
		v67 = v5
	} else {
		if l1 == int32(0) {
			v67 = v5
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v67 = v5
			} else {
				if l2 == int32(0) {
					v67 = v5
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v15 == int32(0) {
						v67 = v5
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						if v18 == int32(0) {
							v67 = v5
						} else {
							v24 = int32(-98)
							if v15 == int32(0) {
								v59 = v24
							} else {
								if v18 == int32(0) {
									v59 = v24
								} else {
									if v10 == int32(0) {
										v59 = v24
									} else {
										v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
										v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))))
										v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
										if base.Ui32(v31) < base.Ui32(v32+v33) {
											v59 = v24
										} else {
											if v32 != 0 {
												v37 = v33
											} else {
												v37 = int32(0)
											}
											if v37 == int32(0) {
												v40 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v40)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v40
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v40)
												v56 = v40
											} else {
												v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
												v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))))
												F__sp_mul(m, v15, v18, v10)
												mBase = m.M
												v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
												if v52 != 0 {
													v53 = v47 ^ v48
												} else {
													v53 = int32(0)
												}
												v56 = v53
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v56)
											v59 = int32(0)
										}
									}
								}
							}
							v67 = base.B2i32(v59 == int32(0))
						}
					}
				}
			}
		}
	}
	return v67
}
func F_wolfSSL_BN_new(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	v4 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8 = int32(0)
			base.MemoryFill(m, v4, v8, int32(2068))
			v12 = v4 + int32(8)
			if v12 == v8 {
			} else {
				v16 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v16
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))) = uint8(v16)
				v22 = int32(513)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 2))) = uint16(v22)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v12
		} else {
		}
		return v4
	}
}
func F_wolfSSL_BN_rand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int64
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v577 int32
	_ = v577
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v599 int32
	_ = v599
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v654 int32
	_ = v654
	var v662 int32
	_ = v662
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v676 int32
	_ = v676
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	v5 = int32(0)
	v11 = base.I32_div_s(l1+int32(7), int32(8))
	if l0 == v5 {
		v690 = v5
		return v690
	} else {
		if l1 < int32(0) {
			v690 = v5
			return v690
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v16 == int32(0) {
				v690 = v5
				return v690
			} else {
				if l1 != 0 {
					if base.B2i32(l1 == int32(1))&base.B2i32(int32(0) < l2) != 0 {
						v690 = v5
						return v690
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
						if v25 == int32(0) {
							v31 = F___pthread_mutex_lock(m, int32(18998020))
							mBase = m.M
							if v31 != 0 {
								v32 = int32(-106)
							} else {
								v32 = int32(0)
							}
							if v32 == int32(0) {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v36 != 0 {
									v48 = F___pthread_mutex_unlock(m, int32(18998020))
									mBase = m.M
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
									if v51 == int32(0) {
										v690 = v5
										return v690
									} else {
										v54 = F_wolfSSL_Malloc(m, v11)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											if v54 == int32(0) {
												v690 = v5
												return v690
											} else {
												v59 = F_wc_RNG_GenerateBlock(m, int32(18997860), v54, v11)
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													return int32(0)
												} else {
													if v59 == int32(0) {
														v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v84 = m.G0
														v86 = v84 - int32(16)
														v87 = int32(-98)
														if v77 == int32(0) {
															v270 = v87
														} else {
															if v11 != 0 {
																v91 = v54
															} else {
																v91 = int32(1)
															}
															if v91 == int32(0) {
																v270 = v87
															} else {
																v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))))
																if base.Ui32(v94<<(uint(int32(2))%32)) < base.Ui32(v11) {
																	v270 = v87
																} else {
																	v99 = v11 + int32(3)
																	v101 = int32(base.Ui32(v99) >> (uint(int32(2)) % 32))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v101)
																	v104 = v11 - int32(1)
																	if base.Ui32(int32(4)) <= base.Ui32(v11) {
																		v112 = v99
																		v116 = v77 + int32(8)
																		for {
																			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v112-int32(7))), 0, 4)))
																			v127 = int32(8)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, int32(16)))&int32(-16711936))>>(uint(v127)%32)) ^ base.I32_rotr(v121, v127)
																			v133 = int32(4)
																			v136 = v112 - v133
																			if base.Ui32(int32(6)) < base.Ui32(v136) {
																				v112 = v136
																				v116 = v116 + v133
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v146 = v136 - int32(4)
																	} else {
																		v146 = v104
																	}
																	v150 = int32(0)
																	if v150 <= v146 {
																		v154 = v77 + int32(8)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v101<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
																		switch v146 - int32(1) {
																		case 0:
																			v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																		case 1:
																			v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(3))), 0, 1))) = uint8(v167)
																			v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																		default:
																		}
																		v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v104)), 0, 1))) = uint8(v175)
																		v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))))
																		v179 = v177
																	} else {
																		v179 = v101
																	}
																	v180 = int32(65535)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v180)
																	v183 = v179 & v180
																	if v183 == int32(0) {
																		v263 = v150
																	} else {
																		if v179&int32(1) != 0 {
																			v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v192 = v183 - int32(1)
																			v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(8)+v192<<(uint(int32(2))%32))), 0, 4))))
																			v202 = v188 & base.I32_wrap_i64(int64(base.Ui64(v196-int64(1))>>(uint(int64(32))%64)))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v202)
																			v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v206 = v192
																			v207 = v204 + v179
																		} else {
																			v206 = v183
																			v207 = v179
																		}
																		if v179&int32(65535) == int32(1) {
																			v263 = v207
																		} else {
																			v212 = int32(2)
																			v220 = v77 + v206<<(uint(v212)%32)
																			v222 = v206 + v212
																			v224 = v207
																			for {
																				v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v229 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4))))
																				v230 = int64(1)
																				v232 = int64(32)
																				v235 = v226 & base.I32_wrap_i64(int64(base.Ui64(v229-v230)>>(uint(v232)%64)))
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v235)
																				v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))))
																				v245 = v238 & base.I32_wrap_i64(int64(base.Ui64(v239-v230)>>(uint(v232)%64)))
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v245)
																				v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v251 = v249 + (v237 + v224)
																				v252 = int32(2)
																				v253 = v222 - v252
																				if v252 < v253 {
																					v220 = v220 - int32(8)
																					v222 = v253
																					v224 = v251
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v263 = v251
																		}
																	}
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v263)
																	v270 = int32(0)
																}
															}
														}
														F_wolfSSL_Free(m, v54)
														mBase = m.M
														v277 = m.ExcPending
														if v277 != 0 {
															return int32(0)
														} else {
															if v270 == int32(0) {
																v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v284 = int32(8) - l1&int32(7)
																v285 = int32(0)
																if v280 == v285 {
																} else {
																	if v284 < int32(0) {
																	} else {
																		v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																		v300 = int32(base.Ui32(v284) >> (uint(int32(5)) % 32))
																		v302 = v300 & int32(65535)
																		if base.Ui32(v298) <= base.Ui32(v302) {
																			v304 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v304)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4))) = v304
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v304)
																		} else {
																			v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2, 2))))
																			if base.Ui32(v311) < base.Ui32(v298-v302) {
																			} else {
																				v315 = v284 & int32(31)
																				if v315 != 0 {
																					if (v300+int32(1))&int32(65535) != v298 {
																						v322 = int32(-1)
																						v324 = int32(8)
																						v336 = v280 + v324
																						v337 = v280 + v302<<(uint(int32(2))%32) + v324
																						v340 = v285
																						for {
																							v344 = int32(4)
																							v345 = v337 + v344
																							v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
																							v347 = int32(1)
																							v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v346<<(uint(v347)%32)<<(uint(v284^v322)%32) | int32(base.Ui32(v350)>>(uint(v284)%32))
																							v357 = v340 + v347
																							v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																							if base.Ui32(v357) < base.Ui32((v358+(v300^v322))&int32(65535)) {
																								v336 = v336 + v344
																								v337 = v345
																								v340 = v357
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v366 = v357
																						v370 = v357
																					} else {
																						v366 = int32(0)
																						v370 = v285
																					}
																					v374 = int32(2)
																					v375 = v370 << (uint(v374) % 32)
																					v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v302<<(uint(v374)%32)+v375)), 8, 4)))
																					v382 = int32(base.Ui32(v381) >> (uint(v315) % 32))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v375)), 8, 4))) = v382
																					v386 = v366 + base.B2i32(v382 != int32(0))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v386)
																					v418 = v386
																				} else {
																					v388 = v298 - v300
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v388)
																					v391 = v280 + int32(8)
																					if v280 == v280 {
																						v396 = v388 & int32(65535) << (uint(int32(2)) % 32)
																						if v396 == int32(0) {
																							v418 = v388
																						} else {
																							base.MemoryCopy(m, v391, v391+v302<<(uint(int32(2))%32), v396)
																							v418 = v388
																						}
																					} else {
																						v406 = v388 & int32(65535) << (uint(int32(2)) % 32)
																						if v406 == int32(0) {
																							v418 = v388
																						} else {
																							base.MemoryCopy(m, v391, v280+v302<<(uint(int32(2))%32)+int32(8), v406)
																							v418 = v388
																						}
																					}
																				}
																				if v418&int32(65535) == int32(0) {
																					v430 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v430)
																				} else {
																					v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v433)
																				}
																			}
																		}
																	}
																}
																if l2 < int32(0) {
																	v613 = int32(1)
																} else {
																	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v464 = l1 - int32(1)
																	v470 = int32(-98)
																	if v462 == int32(0) {
																		v521 = v470
																		v532 = v521
																	} else {
																		if v464 < int32(0) {
																			v521 = v470
																			v532 = v521
																		} else {
																			v476 = int32(base.Ui32(v464) >> (uint(int32(5)) % 32))
																			v478 = v476 & int32(65535)
																			v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 2, 2))))
																			if base.Ui32(v479) <= base.Ui32(v478) {
																				v521 = v470
																				v532 = v521
																			} else {
																				v482 = v464 & int32(31)
																				v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))))
																				if base.Ui32(v478) < base.Ui32(v483) {
																					v487 = v462 + v478<<(uint(int32(2))%32)
																					v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4))) = v488 | int32(1)<<(uint(v482)%32)
																					v532 = int32(0)
																				} else {
																					v499 = (v478-v483)<<(uint(int32(2))%32) + int32(4)
																					if v499 != 0 {
																						base.MemoryFill(m, v462+v483<<(uint(int32(2))%32)+int32(8), int32(0), v499)
																					} else {
																					}
																					v507 = int32(1)
																					v508 = v476 + v507
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))) = uint16(v508)
																					v512 = v462 + v478<<(uint(int32(2))%32)
																					v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4))) = v513 | v507<<(uint(v482)%32)
																					v521 = int32(0)
																					v532 = v521
																				}
																			}
																		}
																	}
																	v535 = base.B2i32(v532 == int32(0))
																	if l2 <= int32(0) {
																		v613 = v535
																	} else {
																		if v535 == int32(0) {
																			v613 = v535
																		} else {
																			v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			v542 = l1 - int32(2)
																			v548 = int32(-98)
																			if v540 == int32(0) {
																				v599 = v548
																				v610 = v599
																			} else {
																				if v542 < int32(0) {
																					v599 = v548
																					v610 = v599
																				} else {
																					v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																					v556 = v554 & int32(65535)
																					v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																					if base.Ui32(v557) <= base.Ui32(v556) {
																						v599 = v548
																						v610 = v599
																					} else {
																						v560 = v542 & int32(31)
																						v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																						if base.Ui32(v556) < base.Ui32(v561) {
																							v565 = v540 + v556<<(uint(int32(2))%32)
																							v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																							v610 = int32(0)
																						} else {
																							v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																							if v577 != 0 {
																								base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																							} else {
																							}
																							v585 = int32(1)
																							v586 = v554 + v585
																							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																							v590 = v540 + v556<<(uint(int32(2))%32)
																							v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																							v599 = int32(0)
																							v610 = v599
																						}
																					}
																				}
																			}
																			v613 = base.B2i32(v610 == int32(0))
																		}
																	}
																}
															} else {
																v535 = v5
																if l2 <= int32(0) {
																	v613 = v535
																} else {
																	if v535 == int32(0) {
																		v613 = v535
																	} else {
																		v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v542 = l1 - int32(2)
																		v548 = int32(-98)
																		if v540 == int32(0) {
																			v599 = v548
																			v610 = v599
																		} else {
																			if v542 < int32(0) {
																				v599 = v548
																				v610 = v599
																			} else {
																				v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																				v556 = v554 & int32(65535)
																				v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																				if base.Ui32(v557) <= base.Ui32(v556) {
																					v599 = v548
																					v610 = v599
																				} else {
																					v560 = v542 & int32(31)
																					v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																					if base.Ui32(v556) < base.Ui32(v561) {
																						v565 = v540 + v556<<(uint(int32(2))%32)
																						v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																						v610 = int32(0)
																					} else {
																						v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																						if v577 != 0 {
																							base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																						} else {
																						}
																						v585 = int32(1)
																						v586 = v554 + v585
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																						v590 = v540 + v556<<(uint(int32(2))%32)
																						v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																						v599 = int32(0)
																						v610 = v599
																					}
																				}
																			}
																		}
																		v613 = base.B2i32(v610 == int32(0))
																	}
																}
															}
															if l3 != int32(1) {
																v690 = v613
															} else {
																if v613 == int32(0) {
																	v690 = v613
																} else {
																	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v625 = int32(-98)
																	if v618 == int32(0) {
																		v676 = v625
																		v687 = v676
																	} else {
																		v631 = int32(0)
																		v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 2, 2))))
																		if base.Ui32(v634) <= base.Ui32(v631) {
																			v676 = v625
																			v687 = v676
																		} else {
																			v638 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))))
																			if base.Ui32(v631) < base.Ui32(v638) {
																				v641 = int32(0)
																				v642 = v618 + v641
																				v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4))) = v643 | int32(1)
																				v687 = v641
																			} else {
																				v654 = (v631-v638)<<(uint(int32(2))%32) + int32(4)
																				if v654 != 0 {
																					base.MemoryFill(m, v618+v638<<(uint(int32(2))%32)+int32(8), int32(0), v654)
																				} else {
																				}
																				v662 = int32(1)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))) = uint16(v662)
																				v667 = v618 + int32(0)
																				v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4))) = v668 | v662
																				v676 = int32(0)
																				v687 = v676
																			}
																		}
																	}
																	v690 = base.B2i32(v687 == int32(0))
																}
															}
															return v690
														}
													} else {
														F_wolfSSL_Free(m, v54)
														mBase = m.M
														v64 = m.ExcPending
														if v64 != 0 {
															return int32(0)
														} else {
															return int32(0)
														}
													}
												}
											}
										}
									}
								} else {
									v38 = F_wc_InitRng(m, int32(18997860))
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										if v38 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
										}
										v48 = F___pthread_mutex_unlock(m, int32(18998020))
										mBase = m.M
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
										if v51 == int32(0) {
											v690 = v5
											return v690
										} else {
											v54 = F_wolfSSL_Malloc(m, v11)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return int32(0)
											} else {
												if v54 == int32(0) {
													v690 = v5
													return v690
												} else {
													v59 = F_wc_RNG_GenerateBlock(m, int32(18997860), v54, v11)
													mBase = m.M
													v60 = m.ExcPending
													if v60 != 0 {
														return int32(0)
													} else {
														if v59 == int32(0) {
															v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v84 = m.G0
															v86 = v84 - int32(16)
															v87 = int32(-98)
															if v77 == int32(0) {
																v270 = v87
															} else {
																if v11 != 0 {
																	v91 = v54
																} else {
																	v91 = int32(1)
																}
																if v91 == int32(0) {
																	v270 = v87
																} else {
																	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))))
																	if base.Ui32(v94<<(uint(int32(2))%32)) < base.Ui32(v11) {
																		v270 = v87
																	} else {
																		v99 = v11 + int32(3)
																		v101 = int32(base.Ui32(v99) >> (uint(int32(2)) % 32))
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v101)
																		v104 = v11 - int32(1)
																		if base.Ui32(int32(4)) <= base.Ui32(v11) {
																			v112 = v99
																			v116 = v77 + int32(8)
																			for {
																				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v112-int32(7))), 0, 4)))
																				v127 = int32(8)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, int32(16)))&int32(-16711936))>>(uint(v127)%32)) ^ base.I32_rotr(v121, v127)
																				v133 = int32(4)
																				v136 = v112 - v133
																				if base.Ui32(int32(6)) < base.Ui32(v136) {
																					v112 = v136
																					v116 = v116 + v133
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v146 = v136 - int32(4)
																		} else {
																			v146 = v104
																		}
																		v150 = int32(0)
																		if v150 <= v146 {
																			v154 = v77 + int32(8)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v101<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
																			switch v146 - int32(1) {
																			case 0:
																				v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																			case 1:
																				v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(3))), 0, 1))) = uint8(v167)
																				v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																			default:
																			}
																			v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v104)), 0, 1))) = uint8(v175)
																			v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))))
																			v179 = v177
																		} else {
																			v179 = v101
																		}
																		v180 = int32(65535)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v180)
																		v183 = v179 & v180
																		if v183 == int32(0) {
																			v263 = v150
																		} else {
																			if v179&int32(1) != 0 {
																				v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v192 = v183 - int32(1)
																				v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(8)+v192<<(uint(int32(2))%32))), 0, 4))))
																				v202 = v188 & base.I32_wrap_i64(int64(base.Ui64(v196-int64(1))>>(uint(int64(32))%64)))
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v202)
																				v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																				v206 = v192
																				v207 = v204 + v179
																			} else {
																				v206 = v183
																				v207 = v179
																			}
																			if v179&int32(65535) == int32(1) {
																				v263 = v207
																			} else {
																				v212 = int32(2)
																				v220 = v77 + v206<<(uint(v212)%32)
																				v222 = v206 + v212
																				v224 = v207
																				for {
																					v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																					v229 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4))))
																					v230 = int64(1)
																					v232 = int64(32)
																					v235 = v226 & base.I32_wrap_i64(int64(base.Ui64(v229-v230)>>(uint(v232)%64)))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v235)
																					v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																					v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																					v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))))
																					v245 = v238 & base.I32_wrap_i64(int64(base.Ui64(v239-v230)>>(uint(v232)%64)))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v245)
																					v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																					v251 = v249 + (v237 + v224)
																					v252 = int32(2)
																					v253 = v222 - v252
																					if v252 < v253 {
																						v220 = v220 - int32(8)
																						v222 = v253
																						v224 = v251
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v263 = v251
																			}
																		}
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v263)
																		v270 = int32(0)
																	}
																}
															}
															F_wolfSSL_Free(m, v54)
															mBase = m.M
															v277 = m.ExcPending
															if v277 != 0 {
																return int32(0)
															} else {
																if v270 == int32(0) {
																	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v284 = int32(8) - l1&int32(7)
																	v285 = int32(0)
																	if v280 == v285 {
																	} else {
																		if v284 < int32(0) {
																		} else {
																			v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																			v300 = int32(base.Ui32(v284) >> (uint(int32(5)) % 32))
																			v302 = v300 & int32(65535)
																			if base.Ui32(v298) <= base.Ui32(v302) {
																				v304 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v304)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4))) = v304
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v304)
																			} else {
																				v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2, 2))))
																				if base.Ui32(v311) < base.Ui32(v298-v302) {
																				} else {
																					v315 = v284 & int32(31)
																					if v315 != 0 {
																						if (v300+int32(1))&int32(65535) != v298 {
																							v322 = int32(-1)
																							v324 = int32(8)
																							v336 = v280 + v324
																							v337 = v280 + v302<<(uint(int32(2))%32) + v324
																							v340 = v285
																							for {
																								v344 = int32(4)
																								v345 = v337 + v344
																								v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
																								v347 = int32(1)
																								v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v346<<(uint(v347)%32)<<(uint(v284^v322)%32) | int32(base.Ui32(v350)>>(uint(v284)%32))
																								v357 = v340 + v347
																								v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																								if base.Ui32(v357) < base.Ui32((v358+(v300^v322))&int32(65535)) {
																									v336 = v336 + v344
																									v337 = v345
																									v340 = v357
																									continue
																								} else {
																									break
																								}
																								break
																							}
																							v366 = v357
																							v370 = v357
																						} else {
																							v366 = int32(0)
																							v370 = v285
																						}
																						v374 = int32(2)
																						v375 = v370 << (uint(v374) % 32)
																						v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v302<<(uint(v374)%32)+v375)), 8, 4)))
																						v382 = int32(base.Ui32(v381) >> (uint(v315) % 32))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v375)), 8, 4))) = v382
																						v386 = v366 + base.B2i32(v382 != int32(0))
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v386)
																						v418 = v386
																					} else {
																						v388 = v298 - v300
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v388)
																						v391 = v280 + int32(8)
																						if v280 == v280 {
																							v396 = v388 & int32(65535) << (uint(int32(2)) % 32)
																							if v396 == int32(0) {
																								v418 = v388
																							} else {
																								base.MemoryCopy(m, v391, v391+v302<<(uint(int32(2))%32), v396)
																								v418 = v388
																							}
																						} else {
																							v406 = v388 & int32(65535) << (uint(int32(2)) % 32)
																							if v406 == int32(0) {
																								v418 = v388
																							} else {
																								base.MemoryCopy(m, v391, v280+v302<<(uint(int32(2))%32)+int32(8), v406)
																								v418 = v388
																							}
																						}
																					}
																					if v418&int32(65535) == int32(0) {
																						v430 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v430)
																					} else {
																						v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v433)
																					}
																				}
																			}
																		}
																	}
																	if l2 < int32(0) {
																		v613 = int32(1)
																	} else {
																		v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v464 = l1 - int32(1)
																		v470 = int32(-98)
																		if v462 == int32(0) {
																			v521 = v470
																			v532 = v521
																		} else {
																			if v464 < int32(0) {
																				v521 = v470
																				v532 = v521
																			} else {
																				v476 = int32(base.Ui32(v464) >> (uint(int32(5)) % 32))
																				v478 = v476 & int32(65535)
																				v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 2, 2))))
																				if base.Ui32(v479) <= base.Ui32(v478) {
																					v521 = v470
																					v532 = v521
																				} else {
																					v482 = v464 & int32(31)
																					v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))))
																					if base.Ui32(v478) < base.Ui32(v483) {
																						v487 = v462 + v478<<(uint(int32(2))%32)
																						v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4))) = v488 | int32(1)<<(uint(v482)%32)
																						v532 = int32(0)
																					} else {
																						v499 = (v478-v483)<<(uint(int32(2))%32) + int32(4)
																						if v499 != 0 {
																							base.MemoryFill(m, v462+v483<<(uint(int32(2))%32)+int32(8), int32(0), v499)
																						} else {
																						}
																						v507 = int32(1)
																						v508 = v476 + v507
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))) = uint16(v508)
																						v512 = v462 + v478<<(uint(int32(2))%32)
																						v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4))) = v513 | v507<<(uint(v482)%32)
																						v521 = int32(0)
																						v532 = v521
																					}
																				}
																			}
																		}
																		v535 = base.B2i32(v532 == int32(0))
																		if l2 <= int32(0) {
																			v613 = v535
																		} else {
																			if v535 == int32(0) {
																				v613 = v535
																			} else {
																				v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				v542 = l1 - int32(2)
																				v548 = int32(-98)
																				if v540 == int32(0) {
																					v599 = v548
																					v610 = v599
																				} else {
																					if v542 < int32(0) {
																						v599 = v548
																						v610 = v599
																					} else {
																						v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																						v556 = v554 & int32(65535)
																						v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																						if base.Ui32(v557) <= base.Ui32(v556) {
																							v599 = v548
																							v610 = v599
																						} else {
																							v560 = v542 & int32(31)
																							v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																							if base.Ui32(v556) < base.Ui32(v561) {
																								v565 = v540 + v556<<(uint(int32(2))%32)
																								v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																								v610 = int32(0)
																							} else {
																								v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																								if v577 != 0 {
																									base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																								} else {
																								}
																								v585 = int32(1)
																								v586 = v554 + v585
																								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																								v590 = v540 + v556<<(uint(int32(2))%32)
																								v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																								v599 = int32(0)
																								v610 = v599
																							}
																						}
																					}
																				}
																				v613 = base.B2i32(v610 == int32(0))
																			}
																		}
																	}
																} else {
																	v535 = v5
																	if l2 <= int32(0) {
																		v613 = v535
																	} else {
																		if v535 == int32(0) {
																			v613 = v535
																		} else {
																			v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			v542 = l1 - int32(2)
																			v548 = int32(-98)
																			if v540 == int32(0) {
																				v599 = v548
																				v610 = v599
																			} else {
																				if v542 < int32(0) {
																					v599 = v548
																					v610 = v599
																				} else {
																					v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																					v556 = v554 & int32(65535)
																					v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																					if base.Ui32(v557) <= base.Ui32(v556) {
																						v599 = v548
																						v610 = v599
																					} else {
																						v560 = v542 & int32(31)
																						v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																						if base.Ui32(v556) < base.Ui32(v561) {
																							v565 = v540 + v556<<(uint(int32(2))%32)
																							v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																							v610 = int32(0)
																						} else {
																							v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																							if v577 != 0 {
																								base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																							} else {
																							}
																							v585 = int32(1)
																							v586 = v554 + v585
																							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																							v590 = v540 + v556<<(uint(int32(2))%32)
																							v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																							v599 = int32(0)
																							v610 = v599
																						}
																					}
																				}
																			}
																			v613 = base.B2i32(v610 == int32(0))
																		}
																	}
																}
																if l3 != int32(1) {
																	v690 = v613
																} else {
																	if v613 == int32(0) {
																		v690 = v613
																	} else {
																		v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v625 = int32(-98)
																		if v618 == int32(0) {
																			v676 = v625
																			v687 = v676
																		} else {
																			v631 = int32(0)
																			v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 2, 2))))
																			if base.Ui32(v634) <= base.Ui32(v631) {
																				v676 = v625
																				v687 = v676
																			} else {
																				v638 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))))
																				if base.Ui32(v631) < base.Ui32(v638) {
																					v641 = int32(0)
																					v642 = v618 + v641
																					v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4))) = v643 | int32(1)
																					v687 = v641
																				} else {
																					v654 = (v631-v638)<<(uint(int32(2))%32) + int32(4)
																					if v654 != 0 {
																						base.MemoryFill(m, v618+v638<<(uint(int32(2))%32)+int32(8), int32(0), v654)
																					} else {
																					}
																					v662 = int32(1)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))) = uint16(v662)
																					v667 = v618 + int32(0)
																					v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4))) = v668 | v662
																					v676 = int32(0)
																					v687 = v676
																				}
																			}
																		}
																		v690 = base.B2i32(v687 == int32(0))
																	}
																}
																return v690
															}
														} else {
															F_wolfSSL_Free(m, v54)
															mBase = m.M
															v64 = m.ExcPending
															if v64 != 0 {
																return int32(0)
															} else {
																return int32(0)
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v51 == int32(0) {
									v690 = v5
									return v690
								} else {
									v54 = F_wolfSSL_Malloc(m, v11)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										if v54 == int32(0) {
											v690 = v5
											return v690
										} else {
											v59 = F_wc_RNG_GenerateBlock(m, int32(18997860), v54, v11)
											mBase = m.M
											v60 = m.ExcPending
											if v60 != 0 {
												return int32(0)
											} else {
												if v59 == int32(0) {
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v84 = m.G0
													v86 = v84 - int32(16)
													v87 = int32(-98)
													if v77 == int32(0) {
														v270 = v87
													} else {
														if v11 != 0 {
															v91 = v54
														} else {
															v91 = int32(1)
														}
														if v91 == int32(0) {
															v270 = v87
														} else {
															v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))))
															if base.Ui32(v94<<(uint(int32(2))%32)) < base.Ui32(v11) {
																v270 = v87
															} else {
																v99 = v11 + int32(3)
																v101 = int32(base.Ui32(v99) >> (uint(int32(2)) % 32))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v101)
																v104 = v11 - int32(1)
																if base.Ui32(int32(4)) <= base.Ui32(v11) {
																	v112 = v99
																	v116 = v77 + int32(8)
																	for {
																		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v112-int32(7))), 0, 4)))
																		v127 = int32(8)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, int32(16)))&int32(-16711936))>>(uint(v127)%32)) ^ base.I32_rotr(v121, v127)
																		v133 = int32(4)
																		v136 = v112 - v133
																		if base.Ui32(int32(6)) < base.Ui32(v136) {
																			v112 = v136
																			v116 = v116 + v133
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v146 = v136 - int32(4)
																} else {
																	v146 = v104
																}
																v150 = int32(0)
																if v150 <= v146 {
																	v154 = v77 + int32(8)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v101<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
																	switch v146 - int32(1) {
																	case 0:
																		v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																	case 1:
																		v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(3))), 0, 1))) = uint8(v167)
																		v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
																	default:
																	}
																	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v104)), 0, 1))) = uint8(v175)
																	v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))))
																	v179 = v177
																} else {
																	v179 = v101
																}
																v180 = int32(65535)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v180)
																v183 = v179 & v180
																if v183 == int32(0) {
																	v263 = v150
																} else {
																	if v179&int32(1) != 0 {
																		v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																		v192 = v183 - int32(1)
																		v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(8)+v192<<(uint(int32(2))%32))), 0, 4))))
																		v202 = v188 & base.I32_wrap_i64(int64(base.Ui64(v196-int64(1))>>(uint(int64(32))%64)))
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v202)
																		v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																		v206 = v192
																		v207 = v204 + v179
																	} else {
																		v206 = v183
																		v207 = v179
																	}
																	if v179&int32(65535) == int32(1) {
																		v263 = v207
																	} else {
																		v212 = int32(2)
																		v220 = v77 + v206<<(uint(v212)%32)
																		v222 = v206 + v212
																		v224 = v207
																		for {
																			v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v229 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4))))
																			v230 = int64(1)
																			v232 = int64(32)
																			v235 = v226 & base.I32_wrap_i64(int64(base.Ui64(v229-v230)>>(uint(v232)%64)))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v235)
																			v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))))
																			v245 = v238 & base.I32_wrap_i64(int64(base.Ui64(v239-v230)>>(uint(v232)%64)))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v245)
																			v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																			v251 = v249 + (v237 + v224)
																			v252 = int32(2)
																			v253 = v222 - v252
																			if v252 < v253 {
																				v220 = v220 - int32(8)
																				v222 = v253
																				v224 = v251
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v263 = v251
																	}
																}
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v263)
																v270 = int32(0)
															}
														}
													}
													F_wolfSSL_Free(m, v54)
													mBase = m.M
													v277 = m.ExcPending
													if v277 != 0 {
														return int32(0)
													} else {
														if v270 == int32(0) {
															v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v284 = int32(8) - l1&int32(7)
															v285 = int32(0)
															if v280 == v285 {
															} else {
																if v284 < int32(0) {
																} else {
																	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																	v300 = int32(base.Ui32(v284) >> (uint(int32(5)) % 32))
																	v302 = v300 & int32(65535)
																	if base.Ui32(v298) <= base.Ui32(v302) {
																		v304 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v304)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4))) = v304
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v304)
																	} else {
																		v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2, 2))))
																		if base.Ui32(v311) < base.Ui32(v298-v302) {
																		} else {
																			v315 = v284 & int32(31)
																			if v315 != 0 {
																				if (v300+int32(1))&int32(65535) != v298 {
																					v322 = int32(-1)
																					v324 = int32(8)
																					v336 = v280 + v324
																					v337 = v280 + v302<<(uint(int32(2))%32) + v324
																					v340 = v285
																					for {
																						v344 = int32(4)
																						v345 = v337 + v344
																						v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
																						v347 = int32(1)
																						v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v346<<(uint(v347)%32)<<(uint(v284^v322)%32) | int32(base.Ui32(v350)>>(uint(v284)%32))
																						v357 = v340 + v347
																						v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																						if base.Ui32(v357) < base.Ui32((v358+(v300^v322))&int32(65535)) {
																							v336 = v336 + v344
																							v337 = v345
																							v340 = v357
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v366 = v357
																					v370 = v357
																				} else {
																					v366 = int32(0)
																					v370 = v285
																				}
																				v374 = int32(2)
																				v375 = v370 << (uint(v374) % 32)
																				v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v302<<(uint(v374)%32)+v375)), 8, 4)))
																				v382 = int32(base.Ui32(v381) >> (uint(v315) % 32))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v375)), 8, 4))) = v382
																				v386 = v366 + base.B2i32(v382 != int32(0))
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v386)
																				v418 = v386
																			} else {
																				v388 = v298 - v300
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v388)
																				v391 = v280 + int32(8)
																				if v280 == v280 {
																					v396 = v388 & int32(65535) << (uint(int32(2)) % 32)
																					if v396 == int32(0) {
																						v418 = v388
																					} else {
																						base.MemoryCopy(m, v391, v391+v302<<(uint(int32(2))%32), v396)
																						v418 = v388
																					}
																				} else {
																					v406 = v388 & int32(65535) << (uint(int32(2)) % 32)
																					if v406 == int32(0) {
																						v418 = v388
																					} else {
																						base.MemoryCopy(m, v391, v280+v302<<(uint(int32(2))%32)+int32(8), v406)
																						v418 = v388
																					}
																				}
																			}
																			if v418&int32(65535) == int32(0) {
																				v430 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v430)
																			} else {
																				v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v433)
																			}
																		}
																	}
																}
															}
															if l2 < int32(0) {
																v613 = int32(1)
															} else {
																v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v464 = l1 - int32(1)
																v470 = int32(-98)
																if v462 == int32(0) {
																	v521 = v470
																	v532 = v521
																} else {
																	if v464 < int32(0) {
																		v521 = v470
																		v532 = v521
																	} else {
																		v476 = int32(base.Ui32(v464) >> (uint(int32(5)) % 32))
																		v478 = v476 & int32(65535)
																		v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 2, 2))))
																		if base.Ui32(v479) <= base.Ui32(v478) {
																			v521 = v470
																			v532 = v521
																		} else {
																			v482 = v464 & int32(31)
																			v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))))
																			if base.Ui32(v478) < base.Ui32(v483) {
																				v487 = v462 + v478<<(uint(int32(2))%32)
																				v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4))) = v488 | int32(1)<<(uint(v482)%32)
																				v532 = int32(0)
																			} else {
																				v499 = (v478-v483)<<(uint(int32(2))%32) + int32(4)
																				if v499 != 0 {
																					base.MemoryFill(m, v462+v483<<(uint(int32(2))%32)+int32(8), int32(0), v499)
																				} else {
																				}
																				v507 = int32(1)
																				v508 = v476 + v507
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))) = uint16(v508)
																				v512 = v462 + v478<<(uint(int32(2))%32)
																				v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4))) = v513 | v507<<(uint(v482)%32)
																				v521 = int32(0)
																				v532 = v521
																			}
																		}
																	}
																}
																v535 = base.B2i32(v532 == int32(0))
																if l2 <= int32(0) {
																	v613 = v535
																} else {
																	if v535 == int32(0) {
																		v613 = v535
																	} else {
																		v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v542 = l1 - int32(2)
																		v548 = int32(-98)
																		if v540 == int32(0) {
																			v599 = v548
																			v610 = v599
																		} else {
																			if v542 < int32(0) {
																				v599 = v548
																				v610 = v599
																			} else {
																				v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																				v556 = v554 & int32(65535)
																				v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																				if base.Ui32(v557) <= base.Ui32(v556) {
																					v599 = v548
																					v610 = v599
																				} else {
																					v560 = v542 & int32(31)
																					v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																					if base.Ui32(v556) < base.Ui32(v561) {
																						v565 = v540 + v556<<(uint(int32(2))%32)
																						v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																						v610 = int32(0)
																					} else {
																						v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																						if v577 != 0 {
																							base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																						} else {
																						}
																						v585 = int32(1)
																						v586 = v554 + v585
																						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																						v590 = v540 + v556<<(uint(int32(2))%32)
																						v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																						v599 = int32(0)
																						v610 = v599
																					}
																				}
																			}
																		}
																		v613 = base.B2i32(v610 == int32(0))
																	}
																}
															}
														} else {
															v535 = v5
															if l2 <= int32(0) {
																v613 = v535
															} else {
																if v535 == int32(0) {
																	v613 = v535
																} else {
																	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v542 = l1 - int32(2)
																	v548 = int32(-98)
																	if v540 == int32(0) {
																		v599 = v548
																		v610 = v599
																	} else {
																		if v542 < int32(0) {
																			v599 = v548
																			v610 = v599
																		} else {
																			v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																			v556 = v554 & int32(65535)
																			v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																			if base.Ui32(v557) <= base.Ui32(v556) {
																				v599 = v548
																				v610 = v599
																			} else {
																				v560 = v542 & int32(31)
																				v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																				if base.Ui32(v556) < base.Ui32(v561) {
																					v565 = v540 + v556<<(uint(int32(2))%32)
																					v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																					v610 = int32(0)
																				} else {
																					v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																					if v577 != 0 {
																						base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																					} else {
																					}
																					v585 = int32(1)
																					v586 = v554 + v585
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																					v590 = v540 + v556<<(uint(int32(2))%32)
																					v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																					v599 = int32(0)
																					v610 = v599
																				}
																			}
																		}
																	}
																	v613 = base.B2i32(v610 == int32(0))
																}
															}
														}
														if l3 != int32(1) {
															v690 = v613
														} else {
															if v613 == int32(0) {
																v690 = v613
															} else {
																v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v625 = int32(-98)
																if v618 == int32(0) {
																	v676 = v625
																	v687 = v676
																} else {
																	v631 = int32(0)
																	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 2, 2))))
																	if base.Ui32(v634) <= base.Ui32(v631) {
																		v676 = v625
																		v687 = v676
																	} else {
																		v638 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))))
																		if base.Ui32(v631) < base.Ui32(v638) {
																			v641 = int32(0)
																			v642 = v618 + v641
																			v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4))) = v643 | int32(1)
																			v687 = v641
																		} else {
																			v654 = (v631-v638)<<(uint(int32(2))%32) + int32(4)
																			if v654 != 0 {
																				base.MemoryFill(m, v618+v638<<(uint(int32(2))%32)+int32(8), int32(0), v654)
																			} else {
																			}
																			v662 = int32(1)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))) = uint16(v662)
																			v667 = v618 + int32(0)
																			v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4))) = v668 | v662
																			v676 = int32(0)
																			v687 = v676
																		}
																	}
																}
																v690 = base.B2i32(v687 == int32(0))
															}
														}
														return v690
													}
												} else {
													F_wolfSSL_Free(m, v54)
													mBase = m.M
													v64 = m.ExcPending
													if v64 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										}
									}
								}
							}
						} else {
							v54 = F_wolfSSL_Malloc(m, v11)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								if v54 == int32(0) {
									v690 = v5
									return v690
								} else {
									v59 = F_wc_RNG_GenerateBlock(m, int32(18997860), v54, v11)
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										if v59 == int32(0) {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v84 = m.G0
											v86 = v84 - int32(16)
											v87 = int32(-98)
											if v77 == int32(0) {
												v270 = v87
											} else {
												if v11 != 0 {
													v91 = v54
												} else {
													v91 = int32(1)
												}
												if v91 == int32(0) {
													v270 = v87
												} else {
													v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))))
													if base.Ui32(v94<<(uint(int32(2))%32)) < base.Ui32(v11) {
														v270 = v87
													} else {
														v99 = v11 + int32(3)
														v101 = int32(base.Ui32(v99) >> (uint(int32(2)) % 32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v101)
														v104 = v11 - int32(1)
														if base.Ui32(int32(4)) <= base.Ui32(v11) {
															v112 = v99
															v116 = v77 + int32(8)
															for {
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v112-int32(7))), 0, 4)))
																v127 = int32(8)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, int32(16)))&int32(-16711936))>>(uint(v127)%32)) ^ base.I32_rotr(v121, v127)
																v133 = int32(4)
																v136 = v112 - v133
																if base.Ui32(int32(6)) < base.Ui32(v136) {
																	v112 = v136
																	v116 = v116 + v133
																	continue
																} else {
																	break
																}
																break
															}
															v146 = v136 - int32(4)
														} else {
															v146 = v104
														}
														v150 = int32(0)
														if v150 <= v146 {
															v154 = v77 + int32(8)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v101<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
															switch v146 - int32(1) {
															case 0:
																v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
															case 1:
																v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(3))), 0, 1))) = uint8(v167)
																v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v154-int32(2))), 0, 1))) = uint8(v172)
															default:
															}
															v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v104)), 0, 1))) = uint8(v175)
															v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))))
															v179 = v177
														} else {
															v179 = v101
														}
														v180 = int32(65535)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v180)
														v183 = v179 & v180
														if v183 == int32(0) {
															v263 = v150
														} else {
															if v179&int32(1) != 0 {
																v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																v192 = v183 - int32(1)
																v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(8)+v192<<(uint(int32(2))%32))), 0, 4))))
																v202 = v188 & base.I32_wrap_i64(int64(base.Ui64(v196-int64(1))>>(uint(int64(32))%64)))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v202)
																v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																v206 = v192
																v207 = v204 + v179
															} else {
																v206 = v183
																v207 = v179
															}
															if v179&int32(65535) == int32(1) {
																v263 = v207
															} else {
																v212 = int32(2)
																v220 = v77 + v206<<(uint(v212)%32)
																v222 = v206 + v212
																v224 = v207
																for {
																	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																	v229 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4))))
																	v230 = int64(1)
																	v232 = int64(32)
																	v235 = v226 & base.I32_wrap_i64(int64(base.Ui64(v229-v230)>>(uint(v232)%64)))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v235)
																	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																	v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																	v239 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))))
																	v245 = v238 & base.I32_wrap_i64(int64(base.Ui64(v239-v230)>>(uint(v232)%64)))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))) = uint16(v245)
																	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 14, 2))))
																	v251 = v249 + (v237 + v224)
																	v252 = int32(2)
																	v253 = v222 - v252
																	if v252 < v253 {
																		v220 = v220 - int32(8)
																		v222 = v253
																		v224 = v251
																		continue
																	} else {
																		break
																	}
																	break
																}
																v263 = v251
															}
														}
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v263)
														v270 = int32(0)
													}
												}
											}
											F_wolfSSL_Free(m, v54)
											mBase = m.M
											v277 = m.ExcPending
											if v277 != 0 {
												return int32(0)
											} else {
												if v270 == int32(0) {
													v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v284 = int32(8) - l1&int32(7)
													v285 = int32(0)
													if v280 == v285 {
													} else {
														if v284 < int32(0) {
														} else {
															v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
															v300 = int32(base.Ui32(v284) >> (uint(int32(5)) % 32))
															v302 = v300 & int32(65535)
															if base.Ui32(v298) <= base.Ui32(v302) {
																v304 = int32(0)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v304)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 8, 4))) = v304
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v304)
															} else {
																v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 2, 2))))
																if base.Ui32(v311) < base.Ui32(v298-v302) {
																} else {
																	v315 = v284 & int32(31)
																	if v315 != 0 {
																		if (v300+int32(1))&int32(65535) != v298 {
																			v322 = int32(-1)
																			v324 = int32(8)
																			v336 = v280 + v324
																			v337 = v280 + v302<<(uint(int32(2))%32) + v324
																			v340 = v285
																			for {
																				v344 = int32(4)
																				v345 = v337 + v344
																				v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
																				v347 = int32(1)
																				v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v346<<(uint(v347)%32)<<(uint(v284^v322)%32) | int32(base.Ui32(v350)>>(uint(v284)%32))
																				v357 = v340 + v347
																				v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))))
																				if base.Ui32(v357) < base.Ui32((v358+(v300^v322))&int32(65535)) {
																					v336 = v336 + v344
																					v337 = v345
																					v340 = v357
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v366 = v357
																			v370 = v357
																		} else {
																			v366 = int32(0)
																			v370 = v285
																		}
																		v374 = int32(2)
																		v375 = v370 << (uint(v374) % 32)
																		v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v302<<(uint(v374)%32)+v375)), 8, 4)))
																		v382 = int32(base.Ui32(v381) >> (uint(v315) % 32))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v375)), 8, 4))) = v382
																		v386 = v366 + base.B2i32(v382 != int32(0))
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v386)
																		v418 = v386
																	} else {
																		v388 = v298 - v300
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 2))) = uint16(v388)
																		v391 = v280 + int32(8)
																		if v280 == v280 {
																			v396 = v388 & int32(65535) << (uint(int32(2)) % 32)
																			if v396 == int32(0) {
																				v418 = v388
																			} else {
																				base.MemoryCopy(m, v391, v391+v302<<(uint(int32(2))%32), v396)
																				v418 = v388
																			}
																		} else {
																			v406 = v388 & int32(65535) << (uint(int32(2)) % 32)
																			if v406 == int32(0) {
																				v418 = v388
																			} else {
																				base.MemoryCopy(m, v391, v280+v302<<(uint(int32(2))%32)+int32(8), v406)
																				v418 = v388
																			}
																		}
																	}
																	if v418&int32(65535) == int32(0) {
																		v430 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v430)
																	} else {
																		v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 1))) = uint8(v433)
																	}
																}
															}
														}
													}
													if l2 < int32(0) {
														v613 = int32(1)
													} else {
														v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v464 = l1 - int32(1)
														v470 = int32(-98)
														if v462 == int32(0) {
															v521 = v470
															v532 = v521
														} else {
															if v464 < int32(0) {
																v521 = v470
																v532 = v521
															} else {
																v476 = int32(base.Ui32(v464) >> (uint(int32(5)) % 32))
																v478 = v476 & int32(65535)
																v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 2, 2))))
																if base.Ui32(v479) <= base.Ui32(v478) {
																	v521 = v470
																	v532 = v521
																} else {
																	v482 = v464 & int32(31)
																	v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))))
																	if base.Ui32(v478) < base.Ui32(v483) {
																		v487 = v462 + v478<<(uint(int32(2))%32)
																		v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 8, 4))) = v488 | int32(1)<<(uint(v482)%32)
																		v532 = int32(0)
																	} else {
																		v499 = (v478-v483)<<(uint(int32(2))%32) + int32(4)
																		if v499 != 0 {
																			base.MemoryFill(m, v462+v483<<(uint(int32(2))%32)+int32(8), int32(0), v499)
																		} else {
																		}
																		v507 = int32(1)
																		v508 = v476 + v507
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 2))) = uint16(v508)
																		v512 = v462 + v478<<(uint(int32(2))%32)
																		v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 8, 4))) = v513 | v507<<(uint(v482)%32)
																		v521 = int32(0)
																		v532 = v521
																	}
																}
															}
														}
														v535 = base.B2i32(v532 == int32(0))
														if l2 <= int32(0) {
															v613 = v535
														} else {
															if v535 == int32(0) {
																v613 = v535
															} else {
																v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v542 = l1 - int32(2)
																v548 = int32(-98)
																if v540 == int32(0) {
																	v599 = v548
																	v610 = v599
																} else {
																	if v542 < int32(0) {
																		v599 = v548
																		v610 = v599
																	} else {
																		v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																		v556 = v554 & int32(65535)
																		v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																		if base.Ui32(v557) <= base.Ui32(v556) {
																			v599 = v548
																			v610 = v599
																		} else {
																			v560 = v542 & int32(31)
																			v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																			if base.Ui32(v556) < base.Ui32(v561) {
																				v565 = v540 + v556<<(uint(int32(2))%32)
																				v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																				v610 = int32(0)
																			} else {
																				v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																				if v577 != 0 {
																					base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																				} else {
																				}
																				v585 = int32(1)
																				v586 = v554 + v585
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																				v590 = v540 + v556<<(uint(int32(2))%32)
																				v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																				v599 = int32(0)
																				v610 = v599
																			}
																		}
																	}
																}
																v613 = base.B2i32(v610 == int32(0))
															}
														}
													}
												} else {
													v535 = v5
													if l2 <= int32(0) {
														v613 = v535
													} else {
														if v535 == int32(0) {
															v613 = v535
														} else {
															v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v542 = l1 - int32(2)
															v548 = int32(-98)
															if v540 == int32(0) {
																v599 = v548
																v610 = v599
															} else {
																if v542 < int32(0) {
																	v599 = v548
																	v610 = v599
																} else {
																	v554 = int32(base.Ui32(v542) >> (uint(int32(5)) % 32))
																	v556 = v554 & int32(65535)
																	v557 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 2, 2))))
																	if base.Ui32(v557) <= base.Ui32(v556) {
																		v599 = v548
																		v610 = v599
																	} else {
																		v560 = v542 & int32(31)
																		v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))))
																		if base.Ui32(v556) < base.Ui32(v561) {
																			v565 = v540 + v556<<(uint(int32(2))%32)
																			v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = v566 | int32(1)<<(uint(v560)%32)
																			v610 = int32(0)
																		} else {
																			v577 = (v556-v561)<<(uint(int32(2))%32) + int32(4)
																			if v577 != 0 {
																				base.MemoryFill(m, v540+v561<<(uint(int32(2))%32)+int32(8), int32(0), v577)
																			} else {
																			}
																			v585 = int32(1)
																			v586 = v554 + v585
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 2))) = uint16(v586)
																			v590 = v540 + v556<<(uint(int32(2))%32)
																			v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v591 | v585<<(uint(v560)%32)
																			v599 = int32(0)
																			v610 = v599
																		}
																	}
																}
															}
															v613 = base.B2i32(v610 == int32(0))
														}
													}
												}
												if l3 != int32(1) {
													v690 = v613
												} else {
													if v613 == int32(0) {
														v690 = v613
													} else {
														v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v625 = int32(-98)
														if v618 == int32(0) {
															v676 = v625
															v687 = v676
														} else {
															v631 = int32(0)
															v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 2, 2))))
															if base.Ui32(v634) <= base.Ui32(v631) {
																v676 = v625
																v687 = v676
															} else {
																v638 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))))
																if base.Ui32(v631) < base.Ui32(v638) {
																	v641 = int32(0)
																	v642 = v618 + v641
																	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 8, 4))) = v643 | int32(1)
																	v687 = v641
																} else {
																	v654 = (v631-v638)<<(uint(int32(2))%32) + int32(4)
																	if v654 != 0 {
																		base.MemoryFill(m, v618+v638<<(uint(int32(2))%32)+int32(8), int32(0), v654)
																	} else {
																	}
																	v662 = int32(1)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 2))) = uint16(v662)
																	v667 = v618 + int32(0)
																	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 8, 4))) = v668 | v662
																	v676 = int32(0)
																	v687 = v676
																}
															}
														}
														v690 = base.B2i32(v687 == int32(0))
													}
												}
												return v690
											}
										} else {
											F_wolfSSL_Free(m, v54)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								}
							}
						}
					}
				} else {
					if l2 != int32(-1) {
						v690 = v5
						return v690
					} else {
						if l3 != 0 {
							v690 = v5
							return v690
						} else {
							if v16 != 0 {
								v69 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v69)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v69
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v69)
							} else {
							}
							return int32(1)
						}
					}
				}
			}
		}
	}
}
func F_wolfssl_bn_get_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	v4 = int32(-1)
	if l0 == int32(0) {
		v55 = v4
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v7 == int32(0) {
			v55 = v4
		} else {
			if l1 == int32(0) {
				v55 = v4
			} else {
				v14 = int32(0)
				v23 = base.B2i32(v7 == v14) | base.B2i32(l1 == v14)
				if v23 != 0 {
					v24 = int32(-98)
				} else {
					v24 = v14
				}
				v26 = base.B2i32(v7 == l1)
				if v7 == l1 {
					v27 = v24
				} else {
					v27 = int32(-98)
				}
				if v7 == l1 {
					v51 = v27
				} else {
					if v23 != 0 {
						v51 = v27
					} else {
						v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
						v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
						if base.Ui32(v30) < base.Ui32(v29) {
							v51 = int32(-98)
						} else {
							if v29 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
							} else {
								v37 = v29 << (uint(int32(2)) % 32)
								if v37 == int32(0) {
								} else {
									v40 = int32(8)
									base.MemoryCopy(m, l1+v40, v7+v40, v37)
								}
							}
							v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v46)
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v48)
							v51 = int32(0)
						}
					}
				}
				if v51 != 0 {
					v53 = int32(-1)
				} else {
					v53 = int32(1)
				}
				v55 = v53
			}
		}
	}
	return v55
}
