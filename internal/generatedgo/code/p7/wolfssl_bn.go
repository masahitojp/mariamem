package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BN_copy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	v3 = int32(0)
	if l0 == v3 {
		v57 = v3
	} else {
		if l1 == int32(0) {
			v57 = v3
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 == int32(0) {
				v57 = v3
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v13 == int32(0) {
					v57 = v3
				} else {
					v16 = int32(0)
					v25 = base.B2i32(v13 == v16) | base.B2i32(v10 == v16)
					if v25 != 0 {
						v26 = int32(-98)
					} else {
						v26 = v16
					}
					v28 = base.B2i32(v13 == v10)
					if v13 == v10 {
						v29 = v26
					} else {
						v29 = int32(-98)
					}
					if v13 == v10 {
						v53 = v29
					} else {
						if v25 != 0 {
							v53 = v29
						} else {
							v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
							v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2, 2))))
							if base.Ui32(v32) < base.Ui32(v31) {
								v53 = int32(-98)
							} else {
								if v31 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(0)
								} else {
									v39 = v31 << (uint(int32(2)) % 32)
									if v39 == int32(0) {
									} else {
										v42 = int32(8)
										base.MemoryCopy(m, v10+v42, v13+v42, v39)
									}
								}
								v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v48)
								v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v50)
								v53 = int32(0)
							}
						}
					}
					if v53 != 0 {
						v57 = v3
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v55
						v57 = l0
					}
				}
			}
		}
	}
	return v57
}
func F_wolfSSL_BN_pseudo_rand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_BN_rand(m, l0, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_BN_sub_word(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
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
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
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
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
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
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v265 int32
	_ = v265
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	v3 = int32(0)
	if l0 == v3 {
		v281 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v281
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 == int32(0) {
		v281 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = int32(-98)
	if v6 == int32(0) {
		v265 = v14
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v281 = base.B2i32(v277 == int32(0))
	goto L1
L5:
	;
	v277 = v265
	goto L4
L6:
	;
	if v6 == int32(0) {
		v265 = v14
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
		goto L11
	default:
		goto L9
	}
L8:
	;
	v265 = int32(0)
	goto L5
L9:
	;
	if base.Ui32(v19&int32(65535)) <= base.Ui32(int32(1)) {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v122) < base.Ui32(v19&int32(65535)) {
		v265 = v14
		goto L5
	} else {
		goto L31
	}
L11:
	;
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v21) <= base.Ui32(v19&int32(65535)) {
		v265 = v14
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v25 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v27 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1
	v31 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(base.B2i32(l1 != v31))
	v277 = v31
	goto L4
L14:
	;
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v27)
	v37 = l1 + v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v37
	if base.Ui32(v35) <= base.Ui32(v37) {
		v90 = int32(0)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v6 == v6 {
		goto L8
	} else {
		goto L26
	}
L17:
	;
	v41 = int32(1)
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v42) < base.Ui32(int32(2)) {
		v69 = v41
		v71 = v42
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if v69 != v71 {
		v90 = v69
		goto L16
	} else {
		goto L24
	}
L19:
	;
	v47 = int32(12)
	v49 = v41
	goto L20
L20:
	;
	v54 = v47 + v6
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = v56 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v58
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if v58 != 0 {
		v69 = v49
		v71 = v60
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v69 = v64
	v71 = v60
	goto L18
L22:
	;
	v64 = v49 + int32(1)
	if base.Ui32(v64) < base.Ui32(v60) {
		v47 = v47 + int32(4)
		v49 = v64
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))))
	if base.Ui32(v75) <= base.Ui32(v69) {
		v265 = v14
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v77 = int32(1)
	v78 = v27 + v77
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8)+v69<<(uint(int32(2))%32))), 0, 4))) = v77
	v90 = v69
	goto L16
L26:
	;
	v97 = v90 + int32(1)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v98) <= base.Ui32(v97) {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	v105 = v97
	v108 = v90<<(uint(int32(2))%32) + int32(12)
	goto L28
L28:
	;
	v112 = v6 + v108
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v114
	v119 = v105 + int32(1)
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v119) < base.Ui32(v120) {
		v105 = v119
		v108 = v108 + int32(4)
		goto L28
	} else {
		goto L30
	}
L29:
	;
	goto L8
L30:
	;
	goto L29
L31:
	;
	goto L9
L32:
	;
	v245 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v245)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v245)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l1 - v247
	goto L8
L33:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	if base.Ui32(v130) < base.Ui32(l1) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v132 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v132)
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v134)
	if v134 == v132 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L35
L37:
	;
	v138 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v138
	v277 = v138
	goto L4
L38:
	;
	goto L39
L39:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v141 - l1
	if base.Ui32(l1) <= base.Ui32(v141) {
		v184 = int32(1)
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v6 == v6 {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	v146 = int32(2)
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v147) < base.Ui32(v146) {
		v184 = v146
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v153 = int32(12)
	v155 = int32(1)
	goto L43
L43:
	;
	v160 = v153 + v6
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v162 - int32(1)
	if v162 != 0 {
		v173 = v155
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v184 = v173 + int32(1)
	goto L40
L45:
	;
	goto L44
L46:
	;
	v169 = v155 + int32(1)
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v169) < base.Ui32(v170) {
		v153 = v153 + int32(4)
		v155 = v169
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v173 = v169
	goto L45
L48:
	;
	v223 = v134<<(uint(int32(2))%32) + v6 + int32(4)
	v227 = v134
	goto L55
L49:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v186) <= base.Ui32(v184) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v193 = v184<<(uint(int32(2))%32) + int32(8)
	v195 = v184
	goto L51
L51:
	;
	v200 = v193 + v6
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v202
	v207 = v195 + int32(1)
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))))
	if base.Ui32(v207) < base.Ui32(v208) {
		v193 = v193 + int32(4)
		v195 = v207
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	goto L52
L54:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v243)
	goto L8
L55:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	if v231 != 0 {
		v243 = v227
		goto L54
	} else {
		goto L57
	}
L56:
	;
	v243 = int32(0)
	goto L54
L57:
	;
	if base.B2i32(v227 < int32(2)) == int32(0) {
		v223 = v223 - int32(4)
		v227 = v227 - int32(1)
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
}
