package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string10num_pointsEPj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v6+int32(4)) <= base.Ui32(v5) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
		v13 = int32(0)
	} else {
		v13 = int32(1)
	}
	return v13
}
func F__ZNK15Gis_line_string12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v46 int32
	_ = v46
	var v47 float64
	_ = v47
	var v48 float64
	_ = v48
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v74 float64
	_ = v74
	var v75 float64
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	v5 = float64(0)
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = v12 + int32(4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v15) < base.Ui32(v14) {
		v121 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v121
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v17 == int32(0) {
		v121 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(base.Ui32(v15-v14)>>(uint(int32(4))%32))) < base.Ui32(v17) {
		v121 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	v31 = v17
	v33 = v14
	v34 = int32(0)
	v37 = v5
	v38 = v5
	goto L7
L7:
	;
	if v31 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v121 = v111
	goto L1
L9:
	;
	v111 = int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, float64, float64) int32)(m, l1, v106, v107)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L5
	} else {
		goto L23
	}
L10:
	;
	v102 = v33 + int32(16)
	v106 = v48
	v107 = v47
	v110 = v46
	goto L9
L11:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L5
	} else {
		goto L22
	}
L12:
	;
	v46 = v31 - int32(1)
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 8)))
	v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	if v34&base.F64_eq(v48, v37) == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if base.F64_ne(v47, v38) != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v46 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v62 = v33 + int32(32)
	v63 = int32(2) - v31
	goto L16
L16:
	;
	v71 = v62 - int32(16)
	v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(8))), 0, 8)))
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
	if base.F64_ne(v75, v37) != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v102 = v62
	v106 = v75
	v107 = v74
	v110 = int32(0) - v63
	goto L9
L18:
	;
	goto L17
L19:
	;
	if base.F64_ne(v74, v38) != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v80 = int32(1)
	v81 = v63 + v80
	if v81 != v80 {
		v62 = v62 + int32(16)
		v63 = v81
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L11
L22:
	;
	v121 = v98
	goto L1
L23:
	;
	if v114 == int32(0) {
		v31 = v110
		v33 = v102
		v34 = v111
		v37 = v106
		v38 = v107
		goto L7
	} else {
		goto L24
	}
L24:
	;
	goto L8
}
func F__ZNK15Gis_line_string9end_pointEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v8 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) < base.Ui32(v10) {
		v73 = v7
		return v73
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		if v13 == int32(0) {
			v73 = v7
			return v73
		} else {
			if base.Ui32(int32(base.Ui32(v11-v10)>>(uint(int32(4))%32))) < base.Ui32(v13) {
				v73 = v7
				return v73
			} else {
				v20 = int32(4)
				v22 = v8 + v13<<(uint(v20)%32)
				if base.Ui32(v11) < base.Ui32(v22+v20) {
					v73 = v7
					return v73
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v31 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v28+int32(22))
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v31 != 0 {
							v73 = v7
						} else {
							v35 = int32(0)
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v28+int32(21))), 0, 1))) = uint8(v35)
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v43 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v42 + v43
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v46)), 0, 1))) = uint8(v43)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v51)), 0, 4))) = v43
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v57 = v55 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							base.Simd_p_fx573(m, v22-int32(12), v59, v57)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v67 + int32(16)
							v73 = v35
						}
						return v73
					}
				}
			}
		}
	}
}
func F__ZNK15Gis_multi_point10geometry_nEjP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) < base.Ui32(v8+int32(4)) {
		v56 = v7
		return v56
	} else {
		v15 = v8 + l1*int32(21)
		if base.Ui32(v11) < base.Ui32(v15+int32(4)) {
			v56 = v7
			return v56
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			if base.Ui32(v19) <= base.Ui32(l1-int32(1)) {
				v56 = v7
				return v56
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v28 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v25+int32(22))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v28 != 0 {
						v56 = v7
					} else {
						v32 = int32(0)
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v35 = int32(21)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v25+v35)), 0, 1))) = uint8(v32)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v41 = v39 + v40
						v43 = v15 - int32(17)
						v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 13, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 13, 8))) = v44
						base.Simd_p_fx0(m, v43, v41)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v50 + v35
						v56 = v32
					}
					return v56
				}
			}
		}
	}
}
