package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_dynamic_column_get_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(80)
	m.G0 = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8))) = int64(0)
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(56), v20, v20__h)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v23 == v5 {
		v85 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		v95 = v85
		m.G0 = v16 + int32(80)
		return v95
	} else {
		v26 = int32(-1)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
		if base.Ui32(int32(7)) < base.Ui32(v28) {
			v85 = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			v95 = v85
			m.G0 = v16 + int32(80)
			return v95
		} else {
			v32 = base.B2i32(base.Ui32(int32(3)) < base.Ui32(v28))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v32
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32*int32(48))), 16215600, 4)))
			if base.Ui32(v23) < base.Ui32(v36) {
				v85 = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
				v95 = v85
				m.G0 = v16 + int32(80)
				return v95
			} else {
				v40 = v28&int32(3) + v32
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v40 + int32(1)
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v44
				if base.Ui32(int32(4)) <= base.Ui32(v28) {
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 3, 2))))
					v50 = v49
				} else {
					v50 = int32(0)
				}
				v51 = v27 + v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v51
				v54 = v40 + int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v54
				v56 = v54 * v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v56
				v58 = v56 + v51
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v50 + v58
				v64 = v56 + v36 + v50
				if base.Ui32(v23) < base.Ui32(v64) {
					v85 = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
					v95 = v85
					m.G0 = v16 + int32(80)
					return v95
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v23 + v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v23 - v64
					v70 = int32(0)
					if v44 == v70 {
						v85 = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						v95 = v85
						m.G0 = v16 + int32(80)
						return v95
					} else {
						v75 = F_find_column(m, v16+int32(12), l2, l3)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							if v75 != 0 {
								v85 = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								v95 = v85
								m.G0 = v16 + int32(80)
								return v95
							} else {
								v81 = F_dynamic_column_get_value(m, v16+int32(12), l1)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v95 = v81
									m.G0 = v16 + int32(80)
									return v95
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_dynamic_column_time_store(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	v8 = F_dynstr_realloc(m, l0, int32(6))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v102 = int32(-3)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(int32(-3)) <= base.Ui32(v14-int32(1)) {
				v19 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v19)
				v21, v21__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(12), v21, v21__h)
			} else {
			}
			v24 = v12 + v13
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			if v26 != 0 {
				v27 = int32(0)
			} else {
				v27 = l2
			}
			if v27 == int32(0) {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v26)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v32 = int32(8)
				v33 = int32(base.Ui32(v31) >> (uint(v32) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v33)
				v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 2))))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v39 = int32(4)
				v41 = v35&int32(15) | v38<<(uint(v39)%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v51 = int32(base.Ui32(v43)>>(uint(v39)%32))&int32(3) | v48<<(uint(int32(2))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 1))) = uint8(v51)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 1))) = uint8(v53)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
				if v62 != 0 {
					v63 = v39
				} else {
					v63 = int32(0)
				}
				v89 = int32(6)
				v90 = int32(5)
				v91 = int32(base.Ui32(v57)>>(uint(v32)%32)) | v63
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v69 = v65 | v66<<(uint(int32(6))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v69)
				v71 = int32(2)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v73 = int32(4)
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v78 = v72<<(uint(v73)%32) | int32(base.Ui32(v75)>>(uint(v71)%32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v78)
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
				if v86 != 0 {
					v87 = int32(128)
				} else {
					v87 = int32(0)
				}
				v89 = int32(3)
				v90 = v71
				v91 = int32(base.Ui32(v81)>>(uint(v73)%32)) | v87
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v90)), 0, 1))) = uint8(v91)
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v94 + v89
			v102 = int32(0)
		}
		return v102
	}
}
func F_dynamic_column_value_len(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v9 - int32(1) {
	case 0:
		goto L11
	case 1:
		goto L10
	case 2:
		v218 = int32(8)
		goto L1
	case 3:
		goto L9
	case 4:
		goto L8
	case 5:
		goto L5
	case 6:
		goto L4
	case 7:
		goto L3
	case 8:
		goto L2
	default:
		goto L7
	}
L1:
	;
	return v218
L2:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v218 = v215
	goto L1
L3:
	;
	if l1 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L4:
	;
	return int32(3)
L5:
	;
	if l1 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L6:
	;
	v128 = int32(-1)
	if v70 < int32(0) {
		v218 = v128
		goto L1
	} else {
		goto L44
	}
L7:
	;
	return int32(0)
L8:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v72 = v70 + v71
	if v72 != 0 {
		goto L27
	} else {
		goto L28
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if base.Ui32(v52) < base.Ui32(int32(128)) {
		v66 = int32(1)
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	if v33 == int64(0) {
		goto L7
	} else {
		goto L16
	}
L11:
	;
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v14 = v12 << (uint(int64(1)) % 64)
	v16 = v12 >> (uint(int64(63)) % 64)
	if v14 == v16 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v22 = int32(0)
	v23 = v16 ^ v14
	goto L13
L13:
	;
	v28 = v22 + int32(1)
	v30 = int64(base.Ui64(v23) >> (uint(int64(8)) % 64))
	if v30 != int64(0) {
		v22 = v28
		v23 = v30
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v218 = v28
	goto L1
L15:
	;
	goto L14
L16:
	;
	v39 = int32(0)
	v40 = v33
	goto L17
L17:
	;
	v45 = v39 + int32(1)
	v47 = int64(base.Ui64(v40) >> (uint(int64(8)) % 64))
	if v47 != int64(0) {
		v39 = v45
		v40 = v47
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v218 = v45
	goto L1
L19:
	;
	goto L18
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	return v66 + v67
L21:
	;
	if base.Ui32(v52) < base.Ui32(int32(16384)) {
		v66 = int32(2)
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v52) < base.Ui32(int32(2097152)) {
		v66 = int32(3)
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v52) < base.Ui32(int32(268435456)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v65 = int32(4)
	goto L26
L25:
	;
	v65 = int32(5)
	goto L26
L26:
	;
	v66 = v65
	goto L20
L27:
	;
	v74 = l0 + int32(44)
	v75 = int32(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 < v80 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
	goto L7
L30:
	;
	if v115 == int32(0) {
		goto L6
	} else {
		goto L43
	}
L31:
	;
	v83 = int32(8)
	goto L33
L32:
	;
	v83 = v75
	goto L33
L33:
	;
	v86 = base.I32_div_s(v83+v80, int32(9))
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v91 < v92 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v95 = int32(8)
	goto L36
L35:
	;
	v95 = v91
	goto L36
L36:
	;
	v98 = base.I32_div_s(v95+v92, int32(9))
	v103 = v77
	goto L37
L37:
	;
	if base.Ui32(v77+v86<<(uint(int32(2))%32)+v98<<(uint(int32(2))%32)) <= base.Ui32(v103) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v115 = int32(0)
	goto L30
L39:
	;
	v115 = int32(1)
	goto L30
L40:
	;
	goto L41
L41:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v107 == int32(0) {
		v103 = v103 + int32(4)
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	goto L29
L44:
	;
	if v72 <= int32(0) {
		v218 = v128
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v133 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))))
	v137 = int32(0)
	v138 = v133
	goto L46
L46:
	;
	v143 = v137 + int32(1)
	v145 = int64(base.Ui64(v138) >> (uint(int64(7)) % 64))
	if v145 != int64(0) {
		v137 = v143
		v138 = v145
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v148 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))))
	v151 = v143
	v152 = v148
	goto L49
L48:
	;
	goto L47
L49:
	;
	v157 = v151 + int32(1)
	v159 = int64(base.Ui64(v152) >> (uint(int64(7)) % 64))
	if v159 != int64(0) {
		v151 = v157
		v152 = v159
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v162 = int32(65535)
	v165 = v70 & v162
	v167 = v72&v162 - v165
	v168 = int32(9)
	v169 = base.I32_div_s(v167, v168)
	v170 = int32(-36)
	v172 = int32(2)
	v175 = int32(16037232)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169*v170+v167<<(uint(v172)%32)+v175)), 0, 4)))
	v179 = base.I32_div_u_s(v165, v168)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179*v170+v165<<(uint(v172)%32)+v175)), 0, 4)))
	goto L52
L51:
	;
	goto L50
L52:
	;
	return v177 + (v169+v179)<<(uint(v172)%32) + v191 + v157
L53:
	;
	return int32(9)
L54:
	;
	goto L55
L55:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v201 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v202 = int32(9)
	goto L58
L57:
	;
	v202 = int32(6)
	goto L58
L58:
	;
	return v202
L59:
	;
	return int32(6)
L60:
	;
	goto L61
L61:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v212 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v213 = int32(6)
	goto L64
L63:
	;
	v213 = int32(3)
	goto L64
L64:
	;
	return v213
}
func F_set_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v8) <= base.Ui32(l2) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(l2) < base.Ui32(v10) {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v51 = v8
			v52 = v12
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v56 = v54 * (l2 - v51)
			if v56 != 0 {
				base.MemoryFill(m, v52+v51*v54, int32(0), v56)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 + int32(1)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v68 != 0 {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v69+l2*v68, l1, v68)
			} else {
			}
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v14 = v13 + l2
			v15 = base.I32_rem_u_s(v14, v13)
			v16 = v14 - v15
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v18&int32(256) != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v25 = F_my_malloc(m, v21*v16, v18|int32(16))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					if v25 == int32(0) {
						return
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v31 = v29 * v30
						if v31 != 0 {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v25, v32, v31)
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v34 & int32(-257)
						v46 = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v46
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v51 = v50
						v52 = v46
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v56 = v54 * (l2 - v51)
						if v56 != 0 {
							base.MemoryFill(m, v52+v51*v54, int32(0), v56)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 + int32(1)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v68 != 0 {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v69+l2*v68, l1, v68)
						} else {
						}
						return
					}
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v43 = F_my_realloc(m, v38, v39*v16, v18|int32(80))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return
				} else {
					if v43 != 0 {
						v46 = v43
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v46
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v51 = v50
						v52 = v46
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v56 = v54 * (l2 - v51)
						if v56 != 0 {
							base.MemoryFill(m, v52+v51*v54, int32(0), v56)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 + int32(1)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v68 != 0 {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v69+l2*v68, l1, v68)
						} else {
						}
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v68 != 0 {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, v69+l2*v68, l1, v68)
		} else {
		}
		return
	}
}
func F_update_dynamic_record_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int64
	_ = v268
	var v269 int64
	_ = v269
	var v271 int32
	_ = v271
	var v277 int64
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int64
	_ = v286
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v293 int64
	_ = v293
	var v294 int32
	_ = v294
	var v301 int64
	_ = v301
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v329 int32
	_ = v329
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(176)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 4))) = v5
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 224, 8)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 8)))
	if base.Ui64(v23-v25) < base.Ui64(base.I64_extend_i32_u(l3)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(176)
	return v329
L2:
	;
	v329 = int32(1)
	goto L1
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v31 = F__mi_get_block_info(m, v13+int32(80), v30, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if l3 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	return int32(0)
L7:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v31) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(368))), 0, 4)))
	goto L11
L9:
	;
	goto L10
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
	if base.Ui32(l3) <= base.Ui32(v43) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(127)
	goto L2
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = int32(0)
	goto L5
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 224, 8)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 8)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 8)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 8)))
	if base.Ui64(base.I64_extend_i32_u(l3-v43+int32(20))) <= base.Ui64(v50-v52+v54+v56*int64(-20)) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v61 = m.G1
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4)))
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(135)
	goto L2
L16:
	;
	v305 = int32(0)
	if v301 == int64(-1) {
		v329 = v305
		goto L1
	} else {
		goto L68
	}
L17:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	v301 = v74
	goto L16
L18:
	;
	goto L19
L19:
	;
	v76 = l1
	v78 = l3
	goto L20
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 88, 8)))
	if v86 != v76 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v301 = v286
	goto L16
L22:
	;
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	v284 = F__mi_write_part_record(m, l0, v269, v271, v277, v13+int32(164), v13+int32(160), v13+int32(156))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L6
	} else {
		goto L62
	}
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8))) = int64(-1)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v93 = F__mi_get_block_info(m, v13+int32(80), v92, v76)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v265 = F__mi_find_writepos(m, l0, v78, v13+int32(168), v13+int32(152))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L6
	} else {
		goto L60
	}
L26:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v93) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v97 = m.G1
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(368))), 0, 4)))
	goto L30
L28:
	;
	goto L29
L29:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 8)))
	v107 = v103 + base.I32_wrap_i64(v104-v76)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v107
	if base.Ui32(v78) <= base.Ui32(v107) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = int32(127)
	goto L2
L31:
	;
	v269 = v76
	v271 = v107
	goto L22
L32:
	;
	goto L33
L33:
	;
	v111 = v104 + base.I64_extend_i32_u(v103)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 40, 8)))
	if v111 != v113 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(int32(16777191)) < base.Ui32(v107) {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 224, 8)))
	v117 = int32(16777212)
	v126 = (v78+base.B2i32(base.Ui32(int32(65519)) < base.Ui32(v78))-v107+int32(6))&int32(-4) + v107
	if base.Ui32(v117) <= base.Ui32(v126) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v129 = v117
	goto L38
L37:
	;
	v129 = v126
	goto L38
L38:
	;
	v131 = base.I64_extend_i32_u(v129 - v107)
	if base.Ui64(v116-v131) <= base.Ui64(v111) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
	if v111 == v134 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v111 + v131
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 40, 8)))
	v139 = v138
	goto L42
L41:
	;
	v139 = v111
	goto L42
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 40, 8))) = v139 + v131
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v142 | int32(2304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v129
	v269 = v76
	v271 = v129
	goto L22
L43:
	;
	v269 = v76
	v271 = v107
	goto L22
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = int32(0)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v156 = F__mi_get_block_info(m, v13+int32(8), v155, v111)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	if v156&int32(4) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v269 = v76
	v271 = v107
	goto L22
L48:
	;
	goto L49
L49:
	;
	v164 = F_unlink_deleted_block_1(m, l0, v13+int32(8))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L6
	} else {
		goto L50
	}
L50:
	;
	if v164 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	v167 = v166 + v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v167
	if base.Ui32(v167) < base.Ui32(int32(16777213)) {
		v269 = v76
		v271 = v167
		goto L22
	} else {
		goto L52
	}
L52:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 88, 8)))
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
	v175 = int32(20)
	v177 = v167 - int32(16777212)
	if base.Ui32(v177) <= base.Ui32(v175) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v180 = v175
	goto L55
L54:
	;
	v180 = v177
	goto L55
L55:
	;
	v181 = base.I64_extend_i32_u(v180)
	v183 = v173 + (base.I64_extend_i32_u(v166) - v181)
	v184 = F_update_backward_delete_link_1(m, l0, v172, v183)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L6
	} else {
		goto L56
	}
L56:
	;
	if v184 != 0 {
		goto L2
	} else {
		goto L57
	}
L57:
	;
	v186 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))) = uint8(v186)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v180)
	v191 = int32(8)
	v192 = int32(base.Ui32(v180) >> (uint(v191) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10, 1))) = uint8(v192)
	v194 = int32(16)
	v195 = int32(base.Ui32(v180) >> (uint(v194) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 9, 1))) = uint8(v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 88, 8)))
	v218 = base.I32_wrap_i64(v198)
	v221 = int32(4)
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v198) >> (uint(int64(56)) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(48))%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(40))%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v221, int32(base.Ui32(v218)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v218)>>(uint(v194)%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v218)>>(uint(v191)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v218)
	base.Simd_p_v128_store64_lane(m, v13, int32(12), v186, __sv1, __sv1__h)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 536, 4)))
	v241 = m.T0[v240].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v13+v191, int32(20), v183, v221)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L6
	} else {
		goto L58
	}
L58:
	;
	if v241 != 0 {
		goto L2
	} else {
		goto L59
	}
L59:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 88, 8))) = v183
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 80, 8)))
	v247 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 80, 8))) = v246 + v247
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8))) = v251 + v247
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 8))) = v256 + v181
	v259 = v167 - v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4))) = v259
	v269 = v76
	v271 = v259
	goto L22
L60:
	;
	if v265 != 0 {
		goto L2
	} else {
		goto L61
	}
L61:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 152, 4)))
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8)))
	v269 = v268
	v271 = v267
	goto L22
L62:
	;
	if v284 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8))) = v286
	if v286 == int64(-1) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8))) = v291
	v293 = v291
	goto L66
L65:
	;
	v293 = v286
	goto L66
L66:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4)))
	if v294 != 0 {
		v76 = v293
		v78 = v294
		goto L20
	} else {
		goto L67
	}
L67:
	;
	goto L21
L68:
	;
	v308 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = v308
	v311 = F_delete_dynamic_record_1(m, l0, v301, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L6
	} else {
		goto L69
	}
L69:
	;
	if v311 == int32(0) {
		v329 = v305
		goto L1
	} else {
		goto L70
	}
L70:
	;
	goto L2
}
