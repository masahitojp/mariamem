package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_GROUP_get_order(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return int32(0)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v8 == int32(0) {
				return int32(0)
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v11 < int32(0) {
					return int32(0)
				} else {
					if base.B2i32(base.Ui32(v11+int32(1)) < base.Ui32(int32(6))) == int32(0) {
						return int32(0)
					} else {
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v20 == int32(0) {
							v33 = int32(-98)
						} else {
							v24 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v24)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v24
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))) = uint8(v24)
							v30 = int32(513)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 2))) = uint16(v30)
							v33 = v24
						}
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34*int32(52)+int32(18537440))), 24, 4)))
							v41 = F_sp_read_radix(m, v20, v39, int32(16))
							mBase = m.M
							if v41 == int32(0) {
								return int32(1)
							} else {
								if v20 != 0 {
									v46 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v46
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))) = uint8(v46)
								} else {
								}
								return int32(0)
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_EC_KEY_set_group(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v86 int32
	_ = v86
	v3 = int32(0)
	if l0 == v3 {
		v86 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v86
L2:
	;
	if l1 == int32(0) {
		v86 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	F_wolfSSL_Free(m, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L7
	} else {
		goto L9
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L6
L9:
	;
	if v15 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(0)
	v25 = v13 - int32(1)
	if base.Ui32(v25) <= base.Ui32(int32(26)) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
	v86 = base.B2i32(v15 != int32(0))
	goto L1
L13:
	;
	goto L12
L14:
	;
	goto L13
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537440, 0, 4)))
	if v44 == int32(0) {
		goto L14
	} else {
		goto L20
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(-1)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v34
	v42 = v13
	goto L15
L17:
	;
	goto L18
L18:
	;
	v36 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v13
	v39 = F_NIDToEccEnum(m, v13)
	mBase = m.M
	if v39 == v36 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v42 = v39
	goto L15
L20:
	;
	v50 = int32(44)
	v51 = int32(0)
	goto L21
L21:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18537400))), 0, 4)))
	if v42 == v56 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L14
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v51
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v61
	goto L13
L24:
	;
	goto L25
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(18537448))), 0, 4)))
	if v71 != 0 {
		v50 = v50 + int32(52)
		v51 = v51 + int32(1)
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
}
func F_wolfSSL_EC_KEY_set_private_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	v3 = int32(0)
	if l1 == v3 {
		v261 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v261
L2:
	;
	v8 = int32(0)
	v12 = base.B2i32(l0 == v8) | base.B2i32(l1 == v8)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v54 != 0 {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	if v14 == int32(1) {
		v261 = v3
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v12 != 0 {
		v261 = v3
		goto L1
	} else {
		goto L27
	}
L7:
	;
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if v17 == int32(0) {
		v261 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v20 = int32(1)
	v22 = int32(-1)
	if v13 == int32(0) {
		v45 = v22
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v49 = int32(0)
	if v12|base.B2i32(v48 == v49) == v49 {
		goto L3
	} else {
		goto L26
	}
L10:
	;
	v48 = v45
	goto L9
L11:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	if v25 == int32(1) {
		v45 = v22
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v28) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = int32(1)
	goto L9
L14:
	;
	goto L15
L15:
	;
	if v28 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if base.Ui32(v20) < base.Ui32(v38) {
		v45 = int32(1)
		goto L10
	} else {
		goto L22
	}
L19:
	;
	goto L21
L21:
	;
	v48 = int32(-1)
	goto L9
L22:
	;
	if base.Ui32(v38) < base.Ui32(v20) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v43 = int32(-1)
	goto L25
L24:
	;
	v43 = int32(0)
	goto L25
L25:
	;
	v45 = v43
	goto L10
L26:
	;
	v261 = v3
	goto L1
L27:
	;
	goto L3
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	F_wolfSSL_Free(m, v54)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v60 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	return int32(0)
L32:
	;
	goto L30
L33:
	;
	v258 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v258
	v261 = v258
	goto L1
L34:
	;
	v64 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	if v64 == int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v68 = int32(0)
	base.MemoryFill(m, v64, v68, int32(2068))
	v72 = v64 + int32(8)
	if v72 == v68 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4))) = v72
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v87 != 0 {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	goto L37
L39:
	;
	goto L40
L40:
	;
	v76 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v76
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v76)
	v82 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 2))) = uint16(v82)
	goto L37
L41:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v64
	v138 = int32(0)
	v144 = int32(-1)
	if l0 == v138 {
		v248 = v144
		goto L66
	} else {
		goto L67
	}
L42:
	;
	v88 = int32(0)
	v97 = base.B2i32(v87 == v88) | base.B2i32(v72 == v88)
	if v97 != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	goto L44
L44:
	;
	F_wolfSSL_Free(m, v64)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L31
	} else {
		goto L64
	}
L45:
	;
	goto L44
L46:
	;
	if v125 == int32(0) {
		goto L41
	} else {
		goto L62
	}
L47:
	;
	v98 = int32(-98)
	goto L49
L48:
	;
	v98 = v88
	goto L49
L49:
	;
	v100 = base.B2i32(v87 == v72)
	if v87 == v72 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v101 = v98
	goto L52
L51:
	;
	v101 = int32(-98)
	goto L52
L52:
	;
	if v87 == v72 {
		v125 = v101
		goto L53
	} else {
		goto L54
	}
L53:
	;
	goto L46
L54:
	;
	if v97 != 0 {
		v125 = v101
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))))
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 2))))
	if base.Ui32(v104) < base.Ui32(v103) {
		v125 = int32(-98)
		goto L53
	} else {
		goto L56
	}
L56:
	;
	if v103 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v120)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v122)
	v125 = int32(0)
	goto L53
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = int32(0)
	goto L57
L59:
	;
	goto L60
L60:
	;
	v111 = v103 << (uint(int32(2)) % 32)
	if v111 == int32(0) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	base.MemoryCopy(m, v64+int32(16), v87+int32(8), v111)
	goto L57
L62:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	goto L45
L64:
	;
	goto L33
L65:
	;
	if v248 == int32(1) {
		v261 = int32(1)
		goto L1
	} else {
		goto L101
	}
L66:
	;
	goto L65
L67:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v147 == int32(0) {
		v248 = v144
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v150 == int32(0) {
		v248 = v144
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v153 < int32(0) {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v242 = v239&int32(254) | v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v242)
	v248 = v237
	goto L66
L71:
	;
	v156 = F_wc_ecc_is_valid_idx(m, v153)
	mBase = m.M
	if v156 == int32(0) {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4))) = v162*int32(52) + int32(18537440)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v168 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
	if v169 == int32(0) {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v212 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L76:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v172 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 1))) = uint8(v201)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	v207 = F_wc_ecc_copy_point(m, v204, v147+int32(24))
	mBase = m.M
	if v207 != 0 {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L92
	}
L78:
	;
	v198 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 1))) = uint8(v198)
	v237 = v144
	v238 = v138
	goto L70
L79:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	if v173 == int32(0) {
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v178 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v176 = F_sp_copy(m, v173, v169)
	mBase = m.M
	if v176 != 0 {
		goto L78
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if v179 == int32(0) {
		goto L78
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4)))
	if v186 == int32(0) {
		goto L77
	} else {
		goto L89
	}
L87:
	;
	v184 = F_sp_copy(m, v179, v169+int32(2060))
	mBase = m.M
	if v184 != 0 {
		goto L78
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v189 == int32(0) {
		goto L78
	} else {
		goto L90
	}
L90:
	;
	v194 = F_sp_copy(m, v189, v169+int32(4120))
	mBase = m.M
	if v194 == int32(0) {
		goto L77
	} else {
		goto L91
	}
L91:
	;
	goto L78
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(1)
	goto L75
L93:
	;
	v232 = int32(1)
	v237 = v232
	v238 = v232
	goto L70
L94:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v215 == int32(0) {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L95
	}
L95:
	;
	v219 = v147 + int32(6208)
	v220 = F_sp_copy(m, v215, v219)
	mBase = m.M
	if v220 != 0 {
		v237 = v144
		v238 = v138
		goto L70
	} else {
		goto L96
	}
L96:
	;
	v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	if v221 == int32(0) {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	if v168 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(2)
	goto L93
L99:
	;
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(3)
	v228 = int32(1)
	v237 = v228
	v238 = v228
	goto L70
L101:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_wolfSSL_BN_free(m, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L31
	} else {
		goto L102
	}
L102:
	;
	goto L33
}
func F_wolfSSL_EC_POINT_invert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(2064)
	m.G0 = v9
	if l0 == v4 {
		v242 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(2064)
	return v242
L2:
	;
	if l1 == int32(0) {
		v242 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v15 == int32(0) {
		v242 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v237 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v237)
	v242 = v4
	goto L1
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v21 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v160 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v65 != 0 {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	v25 = int32(0)
	v34 = base.B2i32(v22 == v25) | base.B2i32(v15 == v25)
	if v34 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v62 != 0 {
		goto L5
	} else {
		goto L29
	}
L14:
	;
	v35 = int32(-98)
	goto L16
L15:
	;
	v35 = v25
	goto L16
L16:
	;
	v37 = base.B2i32(v22 == v15)
	if v22 == v15 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v38 = v35
	goto L19
L18:
	;
	v38 = int32(-98)
	goto L19
L19:
	;
	if v22 == v15 {
		v62 = v38
		goto L20
	} else {
		goto L21
	}
L20:
	;
	goto L13
L21:
	;
	if v34 != 0 {
		v62 = v38
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))))
	if base.Ui32(v41) < base.Ui32(v40) {
		v62 = int32(-98)
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if v40 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v57)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v59)
	v62 = int32(0)
	goto L20
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v48 = v40 << (uint(int32(2)) % 32)
	if v48 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v51 = int32(8)
	base.MemoryCopy(m, v15+v51, v22+v51, v48)
	goto L24
L29:
	;
	goto L11
L30:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v66 == int32(0) {
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v111 != 0 {
		goto L51
	} else {
		goto L52
	}
L33:
	;
	v70 = v15 + int32(2060)
	v71 = int32(0)
	v80 = base.B2i32(v66 == v71) | base.B2i32(v70 == v71)
	if v80 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v108 != 0 {
		goto L5
	} else {
		goto L50
	}
L35:
	;
	v81 = int32(-98)
	goto L37
L36:
	;
	v81 = v71
	goto L37
L37:
	;
	v83 = base.B2i32(v66 == v70)
	if v66 == v70 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v84 = v81
	goto L40
L39:
	;
	v84 = int32(-98)
	goto L40
L40:
	;
	if v66 == v70 {
		v108 = v84
		goto L41
	} else {
		goto L42
	}
L41:
	;
	goto L34
L42:
	;
	if v80 != 0 {
		v108 = v84
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))))
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 2, 2))))
	if base.Ui32(v87) < base.Ui32(v86) {
		v108 = int32(-98)
		goto L41
	} else {
		goto L44
	}
L44:
	;
	if v86 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))) = uint16(v103)
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 1))) = uint8(v105)
	v108 = int32(0)
	goto L41
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(0)
	goto L45
L47:
	;
	goto L48
L48:
	;
	v94 = v86 << (uint(int32(2)) % 32)
	if v94 == int32(0) {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	base.MemoryCopy(m, v15+int32(2068), v66+int32(8), v94)
	goto L45
L50:
	;
	goto L32
L51:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	if v112 == int32(0) {
		goto L5
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v157)
	goto L8
L54:
	;
	v116 = v15 + int32(4120)
	v117 = int32(0)
	v126 = base.B2i32(v112 == v117) | base.B2i32(v116 == v117)
	if v126 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v154 != 0 {
		goto L5
	} else {
		goto L71
	}
L56:
	;
	v127 = int32(-98)
	goto L58
L57:
	;
	v127 = v117
	goto L58
L58:
	;
	v129 = base.B2i32(v112 == v116)
	if v112 == v116 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v130 = v127
	goto L61
L60:
	;
	v130 = int32(-98)
	goto L61
L61:
	;
	if v112 == v116 {
		v154 = v130
		goto L62
	} else {
		goto L63
	}
L62:
	;
	goto L55
L63:
	;
	if v126 != 0 {
		v154 = v130
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2, 2))))
	if base.Ui32(v133) < base.Ui32(v132) {
		v154 = int32(-98)
		goto L62
	} else {
		goto L65
	}
L65:
	;
	if v132 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))) = uint16(v149)
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 1))) = uint8(v151)
	v154 = int32(0)
	goto L62
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v140 = v132 << (uint(int32(2)) % 32)
	if v140 == int32(0) {
		goto L66
	} else {
		goto L70
	}
L70:
	;
	base.MemoryCopy(m, v15+int32(4128), v112+int32(8), v140)
	goto L66
L71:
	;
	goto L53
L72:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L73:
	;
	v198 = F_ec_point_convert_to_affine(m, l0, l1)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L94
	} else {
		goto L95
	}
L74:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v163 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v166 = int32(1)
	v168 = int32(-1)
	if v163 == int32(0) {
		v191 = v168
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v194 == int32(0) {
		goto L72
	} else {
		goto L93
	}
L77:
	;
	v194 = v191
	goto L76
L78:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 1))))
	if v171 == int32(1) {
		v191 = v168
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v174) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v194 = int32(1)
	goto L76
L81:
	;
	goto L82
L82:
	;
	if v174 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	goto L86
L84:
	;
	goto L85
L85:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
	if base.Ui32(v166) < base.Ui32(v184) {
		v191 = int32(1)
		goto L77
	} else {
		goto L89
	}
L86:
	;
	goto L88
L88:
	;
	v194 = int32(-1)
	goto L76
L89:
	;
	if base.Ui32(v184) < base.Ui32(v166) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v189 = int32(-1)
	goto L92
L91:
	;
	v189 = int32(0)
	goto L92
L92:
	;
	v191 = v189
	goto L77
L93:
	;
	goto L73
L94:
	;
	return int32(0)
L95:
	;
	if v198 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L96
	}
L96:
	;
	goto L72
L97:
	;
	if v217 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L101
	}
L98:
	;
	v217 = int32(-98)
	goto L97
L99:
	;
	goto L100
L100:
	;
	v208 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v208
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v208)
	v214 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))) = uint16(v214)
	v217 = v208
	goto L97
L101:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204*int32(52)+int32(18537440))), 12, 4)))
	v224 = F_sp_read_radix(m, v9, v222, int32(16))
	mBase = m.M
	if v224 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 2060, 2))))
	if v225 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v232 = F_ec_point_external_set(m, l1)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L94
	} else {
		goto L108
	}
L104:
	;
	goto L103
L105:
	;
	goto L106
L106:
	;
	v229 = v203 + int32(2060)
	v230 = F_sp_sub(m, v9, v229, v229)
	mBase = m.M
	if v230 != 0 {
		v242 = v4
		goto L1
	} else {
		goto L107
	}
L107:
	;
	goto L103
L108:
	;
	v242 = base.B2i32(v232 == int32(1))
	goto L1
}
