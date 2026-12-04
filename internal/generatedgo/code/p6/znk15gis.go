package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string11geom_lengthEPdPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v47 float64
	_ = v47
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v55 int32
	_ = v55
	var v57 float64
	_ = v57
	var v60 int32
	_ = v60
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v67 float64
	_ = v67
	var v70 int32
	_ = v70
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v80 float64
	_ = v80
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v94 float64
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v116 int32
	_ = v116
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v14 = int32(1)
	v16 = v11 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		v116 = v14
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		if v19 == int32(0) {
			v116 = v14
		} else {
			if base.Ui32(int32(base.Ui32(v17-v16)>>(uint(int32(4))%32))) < base.Ui32(v19) {
				v116 = v14
			} else {
				v27 = v11 + int32(20)
				v29 = v19 - int32(1)
				if v29 == int32(0) {
					v100 = v27
				} else {
					v32 = int32(0)
					v33, v33__h = base.Simd_p_v128_load(m, v16, v32)
					if v29&int32(1) == v32 {
						v53 = v27
						v54, v54__h = v33, v33__h
						v55 = v29
						v57 = float64(0)
					} else {
						v39, v39__h, v41, v41__h = base.Simd_p_fx825(m, v11, v33, v33__h)
						v47 = base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v41, v41__h, int32(0)), base.Simd_p_f64x2_extract_lane(v41, v41__h, int32(1))))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v47
						v53 = v11 + int32(36)
						v54, v54__h = v39, v39__h
						v55 = v19 - int32(2)
						v57 = v47
					}
					if v19 == int32(2) {
						v100 = v53
					} else {
						v60 = v53
						v63, v63__h = v54, v54__h
						v64 = v55
						v67 = v57
						for {
							v70 = int32(0)
							v71, v71__h, v73, v73__h = base.Simd_p_fx826(m, v60, v63, v63__h)
							v76 = int32(1)
							v80 = base.F64_add(v67, base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v73, v73__h, v70), base.Simd_p_f64x2_extract_lane(v73, v73__h, v76))))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v80
							v85, v85__h, v87, v87__h = base.Simd_p_fx827(m, v60, v71, v71__h)
							v94 = base.F64_add(v80, base.F64_sqrt(base.F64_add(base.Simd_p_f64x2_extract_lane(v87, v87__h, v70), base.Simd_p_f64x2_extract_lane(v87, v87__h, v76))))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v94
							v97 = v60 + int32(32)
							v99 = v64 - int32(2)
							if v99 != 0 {
								v60 = v97
								v63, v63__h = v85, v85__h
								v64 = v99
								v67 = v94
								continue
							} else {
								break
							}
							break
						}
						v100 = v97
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v100
				v116 = int32(0)
			}
		}
	}
	return v116
}
func F__ZNK15Gis_line_string16get_data_as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int64
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v100 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v100
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v15 == int32(0) {
		v100 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(base.Ui32(v13-v12)>>(uint(int32(4))%32))) < base.Ui32(v15) {
		v100 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = l1 + int32(4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v27 = v24 + v15*int32(74)
	v30 = F__ZN13Binary_string11realloc_rawEm(m, v23, v27+int32(3))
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
		v100 = v9
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v38 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+(v27+int32(2)))), 0, 1))) = uint8(v38)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v43 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v41)), 0, 1))) = uint8(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v45 + int32(1)
	v49 = v15
	v53 = v12
	goto L8
L8:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(8))), 0, 8)))
	F__ZL17append_json_pointP6StringjPKc(m, l1, l2, v57, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v81 = v79 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v85 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81)), 0, 1))) = uint8(v85)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v87 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v76
	v100 = int32(0)
	goto L1
L10:
	;
	goto L12
L11:
	;
	v76 = v53 + int32(16)
	v78 = v49 - int32(1)
	if v78 != 0 {
		v49 = v78
		v53 = v76
		goto L8
	} else {
		goto L15
	}
L12:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	base.MemoryCopy(m, v68+v69, int32(8930938), int32(3))
	goto L14
L14:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v72 + int32(2)
	goto L11
L15:
	;
	goto L9
}
func F__ZNK15Gis_line_string7point_nEjP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	v8 = int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = v9 + int32(4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v12) < base.Ui32(v11) {
		v73 = v8
		return v73
	} else {
		v15 = l1 - int32(1)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		if base.Ui32(v16) <= base.Ui32(v15) {
			v73 = v8
			return v73
		} else {
			if base.Ui32(int32(base.Ui32(v12-v11)>>(uint(int32(4))%32))) < base.Ui32(v16) {
				v73 = v8
				return v73
			} else {
				v24 = v11 + v15<<(uint(int32(4))%32)
				if base.Ui32(v12) < base.Ui32(v24+int32(16)) {
					v73 = v8
					return v73
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v33 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v30+int32(22))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v33 != 0 {
							v73 = v8
						} else {
							v37 = int32(0)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v30+int32(21))), 0, 1))) = uint8(v37)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v45 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v44 + v45
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v48)), 0, 1))) = uint8(v45)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v53)), 0, 4))) = v45
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v59 = v57 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v59
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							base.Simd_p_fx573(m, v24, v61, v59)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v67 + int32(16)
							v73 = v37
						}
						return v73
					}
				}
			}
		}
	}
}
func F__ZNK15Gis_line_string9is_closedEPi(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 float64
	_ = v18
	var v21 int32
	_ = v21
	var v24 float64
	_ = v24
	var v26 float64
	_ = v26
	var v29 float64
	_ = v29
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v8 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) < base.Ui32(v10) {
		v38 = v7
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		switch v13 {
		case 0:
			v38 = v7
		case 1:
			v33 = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v33
			v38 = int32(0)
		default:
			if base.Ui32(int32(base.Ui32(v11-v10)>>(uint(int32(4))%32))) < base.Ui32(v13) {
				v38 = v7
			} else {
				v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8)))
				v21 = v10 + v13<<(uint(int32(4))%32)
				v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-int32(16))), 0, 8)))
				v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8)))
				v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-int32(8))), 0, 8)))
				v33 = base.F64_eq(v18, v24) & base.F64_eq(v26, v29)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v33
				v38 = int32(0)
			}
		}
	}
	return v38
}
func F__ZNK15Gis_multi_point13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	v5 = int32(-1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = v6 + int32(4)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v9) < base.Ui32(v8) {
		v21 = v5
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v14 = base.I32_div_u_s(v9-v8, int32(21))
		if base.Ui32(v14) < base.Ui32(v11) {
			v21 = v5
		} else {
			v21 = v11*int32(21) + int32(4)
		}
	}
	return v21
}
func F__ZNK15Gis_multi_point7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 float64
	_ = v28
	var v29 float64
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 float64
	_ = v38
	var v39 float64
	_ = v39
	var v40 float64
	_ = v40
	var v41 float64
	_ = v41
	var v47 float64
	_ = v47
	var v48 float64
	_ = v48
	var v51 float64
	_ = v51
	var v54 float64
	_ = v54
	var v57 float64
	_ = v57
	var v60 float64
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	v4 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v14 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		v70 = v4
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v22 = base.I32_div_u_s(v17-v16, int32(21))
		if base.Ui32(v22) < base.Ui32(v19) {
			v70 = v4
		} else {
			if v19 == int32(0) {
				v70 = v16
			} else {
				v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v32 = v19
				v35 = v14 + int32(9)
				v38 = v28
				v39 = v29
				v40 = v30
				v41 = v31
				for {
					v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(8))), 0, 8)))
					v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					if base.F64_gt(v41, v48) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v48
						v51 = v48
					} else {
						v51 = v41
					}
					if base.F64_gt(v48, v40) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v48
						v54 = v48
					} else {
						v54 = v40
					}
					if base.F64_lt(v47, v39) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v47
						v57 = v47
					} else {
						v57 = v39
					}
					if base.F64_gt(v47, v38) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v47
						v60 = v47
					} else {
						v60 = v38
					}
					v62 = v35 + int32(21)
					v64 = v32 - int32(1)
					if v64 != 0 {
						v32 = v64
						v35 = v62
						v38 = v60
						v39 = v57
						v40 = v54
						v41 = v51
						continue
					} else {
						break
					}
					break
				}
				v70 = v62 - int32(5)
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v70
	return base.B2i32(v70 == int32(0))
}
