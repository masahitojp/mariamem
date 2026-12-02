package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Binary_string10append_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = l1
	v9 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v13)>>(uint(int32(4))%32)))), 9690432, 1))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57&int32(15)+int32(9690432))), 0, 1))))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v63) < base.Ui32(v64) {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v17 + int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v17)), 0, 1))) = uint8(v16)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v27 = v17 + int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v28) <= base.Ui32(int32(4095)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = v28<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v34
	v36 = v34
	goto L12
L11:
	;
	v36 = v28
	goto L12
L12:
	;
	v38 = F__ZN13Binary_string11realloc_rawEm(m, l0, v36+v27)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(1)
L16:
	;
	goto L17
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v27)), 0, 1))) = uint8(v46)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48 + int32(1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v52)), 0, 1))) = uint8(v16)
	goto L6
L18:
	;
	v101 = int32(1)
	v104 = v9 - v101
	if v104 != 0 {
		v8 = v8 + v101
		v9 = v104
		goto L4
	} else {
		goto L29
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v63 + int32(1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v63)), 0, 1))) = uint8(v62)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v73 = v63 + int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v74) <= base.Ui32(int32(4095)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v80 = v74<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v80
	v82 = v80
	goto L24
L23:
	;
	v82 = v74
	goto L24
L24:
	;
	v84 = F__ZN13Binary_string11realloc_rawEm(m, l0, v82+v73)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	if v84 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v73)), 0, 1))) = uint8(v90)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v96)), 0, 1))) = uint8(v62)
	goto L18
L29:
	;
	goto L5
}
func F__ZN13Binary_string18realloc_with_extraEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v10) <= base.Ui32(int32(4095)) {
		v16 = v10<<(uint(int32(1))%32) + int32(128)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v16
		v18 = v16
	} else {
		v18 = v10
	}
	v19 = l1 + v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v19) <= base.Ui32(v20) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v72 = v22
		v79 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v72)), 0, 1))) = uint8(v79)
		v84 = v79
		return v84
	} else {
		v23 = int32(1)
		v27 = v19&int32(-8) + int32(8)
		if base.Ui32(v27) <= base.Ui32(v19) {
			v84 = v23
			return v84
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
			if v31 == int32(1) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v36 = int32(16)
				v40 = F_my_realloc(m, v34, v27, v35<<(uint(v36)%32)|v36)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v40 != 0 {
						v64 = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64
						v72 = v64
						v79 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v72)), 0, 1))) = uint8(v79)
						v84 = v79
					} else {
						v84 = v23
					}
					return v84
				}
			} else {
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v45 = int32(16)
				v49 = F_my_malloc(m, v27, v44<<(uint(v45)%32)|v45)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v49 == int32(0) {
						v84 = v23
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v54 != 0 {
							if v54 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								base.MemoryCopy(m, v49, v55, v54)
							} else {
							}
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v58 = v57
						} else {
							v58 = int32(0)
						}
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v49)), 0, 1))) = uint8(v60)
						v62 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v62)
						v64 = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v64
						v72 = v64
						v79 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v72)), 0, 1))) = uint8(v79)
						v84 = v79
					}
					return v84
				}
			}
		}
	}
}
func F__ZN13Binary_string4copyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v6 != 0 {
		return
	} else {
		v7 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v7
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v11 = v9 + int32(1)
		if v11 == v7 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v44 = v14
			v48 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v9)), 0, 1))) = uint8(v48)
			return
		} else {
			v18 = v11&int32(-8) + int32(8)
			if base.Ui32(v18) <= base.Ui32(v11) {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
				v23 = int32(16)
				v27 = F_my_malloc(m, v18, v22<<(uint(v23)%32)|v23)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					if v27 == int32(0) {
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v31 != 0 {
							if v31 != 0 {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								base.MemoryCopy(m, v27, v32, v31)
							} else {
							}
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v36 = v34
						} else {
							v36 = int32(0)
						}
						v38 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v27)), 0, 1))) = uint8(v38)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
						v42 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v42)
						v44 = v27
						v48 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v9)), 0, 1))) = uint8(v48)
					}
					return
				}
			}
		}
	}
}
func F__ZN13Binary_string7replaceEjjPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	v10 = l1 + l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v11) < base.Ui32(v10) {
		v193 = int32(0)
		return v193
	} else {
		v13 = l4 - l2
		if v13 < int32(0) {
			if l4 != 0 {
				if l4 != 0 {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					base.MemoryCopy(m, v16+l1, l3, l4)
				} else {
				}
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v20 = v19
			} else {
				v20 = v11
			}
			v21 = v20 - v10
			if v21 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v25 = v24 + l1
				base.MemoryCopy(m, v25+l4, v25+l2, v21)
			}
			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 + v13
			v193 = int32(0)
			return v193
		} else {
			if l2 != l4 {
				v30 = v13 + v11
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if base.Ui32(v30) < base.Ui32(v31) {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v30)), 0, 1))) = uint8(v35)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v45 = v43 + v44
					v46 = v45 + v13
					v47 = v43 - v10
					if v47 == int32(0) {
					} else {
						if base.Ui32(v47) < base.Ui32(int32(16)) {
							v89 = v46
							v90 = v45
							v94 = v47
							v100 = v94 & int32(3)
							if v100 != 0 {
								v103 = v89
								v104 = v90
								v106 = v100
								for {
									v111 = int32(1)
									v112 = v103 - v111
									v114 = v104 - v111
									v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
									v118 = v106 - v111
									if v118 != 0 {
										v103 = v112
										v104 = v114
										v106 = v118
										continue
									} else {
										break
									}
									break
								}
								v119 = v112
								v120 = v114
								v124 = v94 & int32(-4)
							} else {
								v119 = v89
								v120 = v90
								v124 = v94
							}
							if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
							} else {
								v129 = int32(4)
								v136 = v119 - v129
								v137 = v120 - v129
								v138 = v124
								for {
									v141 = int32(3)
									v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
									v147 = int32(2)
									v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
									v153 = int32(1)
									v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
									v161 = int32(4)
									v166 = v138 - v161
									if v166 != 0 {
										v136 = v136 - v161
										v137 = v137 - v161
										v138 = v166
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(int32(-16)) < base.Ui32(v46-v45) {
								v89 = v46
								v90 = v45
								v94 = v47
								v100 = v94 & int32(3)
								if v100 != 0 {
									v103 = v89
									v104 = v90
									v106 = v100
									for {
										v111 = int32(1)
										v112 = v103 - v111
										v114 = v104 - v111
										v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
										v118 = v106 - v111
										if v118 != 0 {
											v103 = v112
											v104 = v114
											v106 = v118
											continue
										} else {
											break
										}
										break
									}
									v119 = v112
									v120 = v114
									v124 = v94 & int32(-4)
								} else {
									v119 = v89
									v120 = v90
									v124 = v94
								}
								if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
								} else {
									v129 = int32(4)
									v136 = v119 - v129
									v137 = v120 - v129
									v138 = v124
									for {
										v141 = int32(3)
										v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
										v147 = int32(2)
										v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
										v153 = int32(1)
										v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
										v161 = int32(4)
										v166 = v138 - v161
										if v166 != 0 {
											v136 = v136 - v161
											v137 = v137 - v161
											v138 = v166
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v60 = int32(16)
								v67 = v47 & int32(-16)
								v73 = v45 - v60
								v74 = v46 - v60
								v77 = v67
								for {
									v78 = int32(0)
									v79, v79__h = base.Simd_p_fx119(m, v73, v78, v74)
									v82 = int32(16)
									v87 = v77 - v82
									if v87 != 0 {
										v73 = v73 - v82
										v74 = v74 - v82
										v77 = v87
										continue
									} else {
										break
									}
									break
								}
								if v47 == v67 {
								} else {
									v89 = v46 - v67
									v90 = v45 - v67
									v94 = v47 & int32(15)
									v100 = v94 & int32(3)
									if v100 != 0 {
										v103 = v89
										v104 = v90
										v106 = v100
										for {
											v111 = int32(1)
											v112 = v103 - v111
											v114 = v104 - v111
											v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
											v118 = v106 - v111
											if v118 != 0 {
												v103 = v112
												v104 = v114
												v106 = v118
												continue
											} else {
												break
											}
											break
										}
										v119 = v112
										v120 = v114
										v124 = v94 & int32(-4)
									} else {
										v119 = v89
										v120 = v90
										v124 = v94
									}
									if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v129 = int32(4)
										v136 = v119 - v129
										v137 = v120 - v129
										v138 = v124
										for {
											v141 = int32(3)
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
											v147 = int32(2)
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
											v153 = int32(1)
											v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
											v161 = int32(4)
											v166 = v138 - v161
											if v166 != 0 {
												v136 = v136 - v161
												v137 = v137 - v161
												v138 = v166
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
					if l4 == int32(0) {
					} else {
						if l4 == int32(0) {
						} else {
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							base.MemoryCopy(m, v181+l1, l3, l4)
						}
					}
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 + v13
					v193 = int32(0)
					return v193
				} else {
					v38 = F__ZN13Binary_string18realloc_with_extraEm(m, l0, v30)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v38 != 0 {
							v193 = int32(1)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v45 = v43 + v44
							v46 = v45 + v13
							v47 = v43 - v10
							if v47 == int32(0) {
							} else {
								if base.Ui32(v47) < base.Ui32(int32(16)) {
									v89 = v46
									v90 = v45
									v94 = v47
									v100 = v94 & int32(3)
									if v100 != 0 {
										v103 = v89
										v104 = v90
										v106 = v100
										for {
											v111 = int32(1)
											v112 = v103 - v111
											v114 = v104 - v111
											v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
											v118 = v106 - v111
											if v118 != 0 {
												v103 = v112
												v104 = v114
												v106 = v118
												continue
											} else {
												break
											}
											break
										}
										v119 = v112
										v120 = v114
										v124 = v94 & int32(-4)
									} else {
										v119 = v89
										v120 = v90
										v124 = v94
									}
									if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v129 = int32(4)
										v136 = v119 - v129
										v137 = v120 - v129
										v138 = v124
										for {
											v141 = int32(3)
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
											v147 = int32(2)
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
											v153 = int32(1)
											v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
											v161 = int32(4)
											v166 = v138 - v161
											if v166 != 0 {
												v136 = v136 - v161
												v137 = v137 - v161
												v138 = v166
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v46-v45) {
										v89 = v46
										v90 = v45
										v94 = v47
										v100 = v94 & int32(3)
										if v100 != 0 {
											v103 = v89
											v104 = v90
											v106 = v100
											for {
												v111 = int32(1)
												v112 = v103 - v111
												v114 = v104 - v111
												v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
												v118 = v106 - v111
												if v118 != 0 {
													v103 = v112
													v104 = v114
													v106 = v118
													continue
												} else {
													break
												}
												break
											}
											v119 = v112
											v120 = v114
											v124 = v94 & int32(-4)
										} else {
											v119 = v89
											v120 = v90
											v124 = v94
										}
										if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v129 = int32(4)
											v136 = v119 - v129
											v137 = v120 - v129
											v138 = v124
											for {
												v141 = int32(3)
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
												v147 = int32(2)
												v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
												v153 = int32(1)
												v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
												v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
												v161 = int32(4)
												v166 = v138 - v161
												if v166 != 0 {
													v136 = v136 - v161
													v137 = v137 - v161
													v138 = v166
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v60 = int32(16)
										v67 = v47 & int32(-16)
										v73 = v45 - v60
										v74 = v46 - v60
										v77 = v67
										for {
											v78 = int32(0)
											v79, v79__h = base.Simd_p_fx119(m, v73, v78, v74)
											v82 = int32(16)
											v87 = v77 - v82
											if v87 != 0 {
												v73 = v73 - v82
												v74 = v74 - v82
												v77 = v87
												continue
											} else {
												break
											}
											break
										}
										if v47 == v67 {
										} else {
											v89 = v46 - v67
											v90 = v45 - v67
											v94 = v47 & int32(15)
											v100 = v94 & int32(3)
											if v100 != 0 {
												v103 = v89
												v104 = v90
												v106 = v100
												for {
													v111 = int32(1)
													v112 = v103 - v111
													v114 = v104 - v111
													v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v115)
													v118 = v106 - v111
													if v118 != 0 {
														v103 = v112
														v104 = v114
														v106 = v118
														continue
													} else {
														break
													}
													break
												}
												v119 = v112
												v120 = v114
												v124 = v94 & int32(-4)
											} else {
												v119 = v89
												v120 = v90
												v124 = v94
											}
											if base.Ui32(v94-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v129 = int32(4)
												v136 = v119 - v129
												v137 = v120 - v129
												v138 = v124
												for {
													v141 = int32(3)
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v141)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v141)), 0, 1))) = uint8(v145)
													v147 = int32(2)
													v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v147)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v151)
													v153 = int32(1)
													v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v153)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v153)), 0, 1))) = uint8(v157)
													v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))) = uint8(v159)
													v161 = int32(4)
													v166 = v138 - v161
													if v166 != 0 {
														v136 = v136 - v161
														v137 = v137 - v161
														v138 = v166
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
							if l4 == int32(0) {
							} else {
								if l4 == int32(0) {
								} else {
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									base.MemoryCopy(m, v181+l1, l3, l4)
								}
							}
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 + v13
							v193 = int32(0)
						}
						return v193
					}
				}
			} else {
				if l4 == int32(0) {
				} else {
					if l4 == int32(0) {
					} else {
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						base.MemoryCopy(m, v181+l1, l3, l4)
					}
				}
				v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v187 + v13
				v193 = int32(0)
				return v193
			}
		}
	}
}
func F__ZN13Binary_string7set_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	v11 = int32(1)
	v12 = int32(2147483632)
	if base.Ui32(v12) <= base.Ui32(l2) {
		v15 = v12
	} else {
		v15 = l2
	}
	v17 = v15 << (uint(int32(1)) % 32)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v18 != 0 {
		v21 = base.B2i32(base.Ui32(v17) <= base.Ui32(v18))
	} else {
		v21 = int32(0)
	}
	if v21 == int32(0) {
		v27 = v17&int32(-8) + int32(8)
		if base.Ui32(v27) <= base.Ui32(v17) {
			v117 = v11
			return v117
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			if base.Ui32(v27) <= base.Ui32(v18) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v58 = v32
				v61 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v61)
				v67 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
				if l2 != 0 {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v74 = l1
					v75 = v72
					for {
						v83 = int32(1)
						v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85&int32(15))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v83)), 0, 1))) = uint8(v88)
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v85)>>(uint(int32(4))%32)))), 9690384, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v92)
						v97 = v74 + v83
						if base.Ui32(v97) < base.Ui32(l1+v15) {
							v74 = v97
							v75 = v75 + int32(2)
							continue
						} else {
							break
						}
						break
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v110 = v99
				} else {
					v110 = v67
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + v17
				v117 = v67
				return v117
			} else {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v33 == int32(1) {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v36)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					F_my_free(m, v38)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
						v46 = int32(16)
						v50 = F_my_malloc(m, v27, v45<<(uint(v46)%32)|v46)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
							if v50 == int32(0) {
								v117 = v11
							} else {
								v55 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v55)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27
								v58 = v50
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v61)
								v67 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
								if l2 != 0 {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v74 = l1
									v75 = v72
									for {
										v83 = int32(1)
										v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85&int32(15))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v83)), 0, 1))) = uint8(v88)
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v85)>>(uint(int32(4))%32)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v92)
										v97 = v74 + v83
										if base.Ui32(v97) < base.Ui32(l1+v15) {
											v74 = v97
											v75 = v75 + int32(2)
											continue
										} else {
											break
										}
										break
									}
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v110 = v99
								} else {
									v110 = v67
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + v17
								v117 = v67
							}
							return v117
						}
					}
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v46 = int32(16)
					v50 = F_my_malloc(m, v27, v45<<(uint(v46)%32)|v46)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
						if v50 == int32(0) {
							v117 = v11
						} else {
							v55 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v55)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27
							v58 = v50
							v61 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v61)
							v67 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
							if l2 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v74 = l1
								v75 = v72
								for {
									v83 = int32(1)
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
									v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85&int32(15))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v83)), 0, 1))) = uint8(v88)
									v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v85)>>(uint(int32(4))%32)))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v92)
									v97 = v74 + v83
									if base.Ui32(v97) < base.Ui32(l1+v15) {
										v74 = v97
										v75 = v75 + int32(2)
										continue
									} else {
										break
									}
									break
								}
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v110 = v99
							} else {
								v110 = v67
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + v17
							v117 = v67
						}
						return v117
					}
				}
			}
		}
	} else {
		v67 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67
		if l2 != 0 {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v74 = l1
			v75 = v72
			for {
				v83 = int32(1)
				v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85&int32(15))), 9690384, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v83)), 0, 1))) = uint8(v88)
				v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v85)>>(uint(int32(4))%32)))), 9690384, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v92)
				v97 = v74 + v83
				if base.Ui32(v97) < base.Ui32(l1+v15) {
					v74 = v97
					v75 = v75 + int32(2)
					continue
				} else {
					break
				}
				break
			}
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v110 = v99
		} else {
			v110 = v67
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v110 + v17
		v117 = v67
		return v117
	}
}
