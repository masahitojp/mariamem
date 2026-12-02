package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Field_blob13set_key_imageEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v8 = F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m, l0, l1+int32(2), v6, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__ZN10Field_blob7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v8)), 0, 4)))
	if v10 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 444, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
			if v19 == int32(1) {
				v22 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v22)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				F_my_free(m, v24)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8951523)
					v58 = v15
					v60 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
					return l2
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(8951523)
				v58 = v15
				v60 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
				return l2
			}
		}
	} else {
		switch v8 - int32(1) {
		case 0:
			v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
			v43 = v32
		case 1:
			v33 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
			v43 = v33
		case 2:
			v34 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))))
			v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(2))), 0, 1))))
			v43 = v34 | v37<<(uint(int64(16))%64)
		case 3:
			v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))))
			v43 = v41
		default:
			v43 = int64(0)
		case 7:
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			v43 = v42
		}
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 444, 4)))
		v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
			if v48 == int32(1) {
				v51 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))) = uint8(v51)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				F_my_free(m, v53)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v10
					v58 = v46
					v60 = base.I32_wrap_i64(v43)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
					return l2
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v10
				v58 = v46
				v60 = base.I32_wrap_i64(v43)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v60
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v58
				return l2
			}
		}
	}
}
func F__ZN10Field_enum7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v5 - int32(1) {
	case 0:
		v8 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return v8
	case 1:
		v10 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		return v10
	case 2:
		v12 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(2))), 0, 1))))
		return v12 | v15<<(uint(int64(16))%64)
	case 3:
		v20 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		return v20
	default:
		v23 = int64(0)
		return v23
	case 7:
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
		v23 = v22
		return v23
	}
}
func F__ZN10Field_enum8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	switch v5 - int32(1) {
	case 0:
		v8 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
		return base.F64_convert_i64_s(v8)
	case 1:
		v11 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		return base.F64_convert_i64_s(v11)
	case 2:
		v14 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
		v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(2))), 0, 1))))
		return base.F64_convert_i64_s(v14 | v17<<(uint(int64(16))%64))
	case 3:
		v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))))
		return base.F64_convert_i64_s(v23)
	default:
		v27 = int64(0)
		return base.F64_convert_i64_s(v27)
	case 7:
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 8)))
		v27 = v26
		return base.F64_convert_i64_s(v27)
	}
}
func F__ZN10Field_geom18load_data_set_nullEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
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
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v55 int32
	_ = v55
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v11 = v9 + int32(4)
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryFill(m, v12, int32(0), v11)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v15 == int32(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 484, 4)))
		if v19 != 0 {
			v38 = v18
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
			v45 = v39 + int32(base.Ui32(v40)>>(uint(int32(3))%32))&int32(8184)
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v46 | int64(1)<<(uint(base.I64_extend_i32_u(v40))%64)
			v55 = int32(0)
			m.G0 = v7 + int32(16)
			return v55
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v20
			F_my_error(m, int32(1263), int32(0), v7)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v55 = int32(1)
				m.G0 = v7 + int32(16)
				return v55
			}
		}
	} else {
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v35 = v33 | v34
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v35)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v38 = v37
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 352, 4)))
		v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
		v45 = v39 + int32(base.Ui32(v40)>>(uint(int32(3))%32))&int32(8184)
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v46 | int64(1)<<(uint(base.I64_extend_i32_u(v40))%64)
		v55 = int32(0)
		m.G0 = v7 + int32(16)
		return v55
	}
}
func F__ZN10Field_geom5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v6 = v4 + int32(4)
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryFill(m, v7, int32(0), v6)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 != 0 {
		v15 = int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 484, 4)))
		v15 = base.B2i32(v12 == int32(0))
	}
	return v15
}
func F__ZN10Field_geom5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v237 int32
	_ = v237
	v3 = l2
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	if base.Ui32(v3) < base.Ui32(int32(13)) {
		v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v203 != 0 {
			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
			v209 = v204
		} else {
			v205 = m.G1
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
			v209 = v208
		}
		v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
		v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
		v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
		F_my_message(m, int32(1416), v212, int32(0))
		mBase = m.M
		v215 = m.ExcPending
		if v215 != 0 {
			return int32(0)
		} else {
			v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v224 = v222 + int32(8)
			if v224 != 0 {
				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				base.MemoryFill(m, v225, int32(0), v224)
			} else {
			}
			v237 = int32(-1)
			m.G0 = v13 + int32(144)
			return v237
		}
	} else {
		v19 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v13+int32(128), l1, v3)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v203 != 0 {
					v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
					v209 = v204
				} else {
					v205 = m.G1
					v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
					v209 = v208
				}
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
				F_my_message(m, int32(1416), v212, int32(0))
				mBase = m.M
				v215 = m.ExcPending
				if v215 != 0 {
					return int32(0)
				} else {
					v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v224 = v222 + int32(8)
					if v224 != 0 {
						v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryFill(m, v225, int32(0), v224)
					} else {
					}
					v237 = int32(-1)
					m.G0 = v13 + int32(144)
					return v237
				}
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v19)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 == int32(-1) {
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v203 != 0 {
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
							v209 = v204
						} else {
							v205 = m.G1
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
							v209 = v208
						}
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
						F_my_message(m, int32(1416), v212, int32(0))
						mBase = m.M
						v215 = m.ExcPending
						if v215 != 0 {
							return int32(0)
						} else {
							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v224 = v222 + int32(8)
							if v224 != 0 {
								v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								base.MemoryFill(m, v225, int32(0), v224)
							} else {
							}
							v237 = int32(-1)
							m.G0 = v13 + int32(144)
							return v237
						}
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
						if base.Ui32(v31) < base.Ui32(v32+v27) {
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v203 != 0 {
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
								v209 = v204
							} else {
								v205 = m.G1
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
								v209 = v208
							}
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
							v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
							F_my_message(m, int32(1416), v212, int32(0))
							mBase = m.M
							v215 = m.ExcPending
							if v215 != 0 {
								return int32(0)
							} else {
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								v224 = v222 + int32(8)
								if v224 != 0 {
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryFill(m, v225, int32(0), v224)
								} else {
								}
								v237 = int32(-1)
								m.G0 = v13 + int32(144)
								return v237
							}
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 764, 4)))
							v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v35)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								if v38 == int32(0) {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									switch v143 - int32(1) {
									case 0:
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v3)
									case 1:
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
									case 2:
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
										v150 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2, 1))) = uint8(v150)
									case 3:
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v3
									default:
									case 7:
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = base.I64_extend_i32_u(v3)
									}
									if base.Ui32(int32(767)) <= base.Ui32(v3) {
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 504, 1))))
										if v158&int32(1) == int32(0) {
											v171 = l1
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
											v237 = int32(0)
											m.G0 = v13 + int32(144)
											return v237
										} else {
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
											if l1 == v163 {
												v171 = l1
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
												v237 = int32(0)
												m.G0 = v13 + int32(144)
												return v237
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
												v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
												mBase = m.M
												v169 = m.ExcPending
												if v169 != 0 {
													return int32(0)
												} else {
													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
													v171 = v170
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
													v237 = int32(0)
													m.G0 = v13 + int32(144)
													return v237
												}
											}
										}
									} else {
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
										if l1 == v163 {
											v171 = l1
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
											v237 = int32(0)
											m.G0 = v13 + int32(144)
											return v237
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
											v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
												v171 = v170
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
												v237 = int32(0)
												m.G0 = v13 + int32(144)
												return v237
											}
										}
									}
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 764, 4)))
									v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v42)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										if v45 == int32(7) {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											switch v143 - int32(1) {
											case 0:
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v3)
											case 1:
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
											case 2:
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
												v150 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2, 1))) = uint8(v150)
											case 3:
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v3
											default:
											case 7:
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = base.I64_extend_i32_u(v3)
											}
											if base.Ui32(int32(767)) <= base.Ui32(v3) {
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 504, 1))))
												if v158&int32(1) == int32(0) {
													v171 = l1
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
													v237 = int32(0)
													m.G0 = v13 + int32(144)
													return v237
												} else {
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
													if l1 == v163 {
														v171 = l1
														v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
														v237 = int32(0)
														m.G0 = v13 + int32(144)
														return v237
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
														v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return int32(0)
														} else {
															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
															v171 = v170
															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
															v237 = int32(0)
															m.G0 = v13 + int32(144)
															return v237
														}
													}
												}
											} else {
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
												if l1 == v163 {
													v171 = l1
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
													v237 = int32(0)
													m.G0 = v13 + int32(144)
													return v237
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
													v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
													mBase = m.M
													v169 = m.ExcPending
													if v169 != 0 {
														return int32(0)
													} else {
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
														v171 = v170
														v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
														v237 = int32(0)
														m.G0 = v13 + int32(144)
														return v237
													}
												}
											}
										} else {
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
											v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 764, 4)))
											v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
											mBase = m.M
											v53 = m.ExcPending
											if v53 != 0 {
												return int32(0)
											} else {
												v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
												v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
												v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v19)
												mBase = m.M
												v57 = m.ExcPending
												if v57 != 0 {
													return int32(0)
												} else {
													v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
													if v52 == v58 {
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
														switch v143 - int32(1) {
														case 0:
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v3)
														case 1:
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
														case 2:
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 2))) = uint16(v3)
															v150 = int32(base.Ui32(v3) >> (uint(int32(16)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2, 1))) = uint8(v150)
														case 3:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v3
														default:
														case 7:
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = base.I64_extend_i32_u(v3)
														}
														if base.Ui32(int32(767)) <= base.Ui32(v3) {
															v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 504, 1))))
															if v158&int32(1) == int32(0) {
																v171 = l1
																v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
																v237 = int32(0)
																m.G0 = v13 + int32(144)
																return v237
															} else {
																v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
																if l1 == v163 {
																	v171 = l1
																	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
																	v237 = int32(0)
																	m.G0 = v13 + int32(144)
																	return v237
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
																	v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
																	mBase = m.M
																	v169 = m.ExcPending
																	if v169 != 0 {
																		return int32(0)
																	} else {
																		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
																		v171 = v170
																		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
																		v237 = int32(0)
																		m.G0 = v13 + int32(144)
																		return v237
																	}
																}
															}
														} else {
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
															if l1 == v163 {
																v171 = l1
																v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
																v237 = int32(0)
																m.G0 = v13 + int32(144)
																return v237
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l3
																v168 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(156), l1, v3)
																mBase = m.M
																v169 = m.ExcPending
																if v169 != 0 {
																	return int32(0)
																} else {
																	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
																	v171 = v170
																	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v173)), 0, 4))) = v171
																	v237 = int32(0)
																	m.G0 = v13 + int32(144)
																	return v237
																}
															}
														}
													} else {
														v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
														v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
														v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 344, 4)))
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 352, 4)))
														v64 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v64
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v13 + int32(46)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = int32(18519836)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 2))) = uint16(v64)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = int64(343597383680)
														v79 = F__ZN8Geometry6as_wktEP6StringPPKc(m, v19, v13+int32(24), v13+int32(140))
														mBase = m.M
														v80 = m.ExcPending
														if v80 != 0 {
															v122 = int32(m.ExcTag)
															v123 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v13
															v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
															if v126 == int32(1) {
																v129 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v129)
																v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																F_my_free(m, v131)
																mBase = m.M
																v133 = m.ExcPending
																if v133 != 0 {
																	m.ExcPending = 0
																	m.G0 = v13
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v139 = m.ExcPending
																	if v139 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v122)
																		m.ExcVals[0] = uint64(v123)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v122)
																	m.ExcVals[0] = uint64(v123)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															if v79 != 0 {
																v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
																if v180 == int32(1) {
																	v183 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v183)
																	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																	F_my_free(m, v185)
																	mBase = m.M
																	v187 = m.ExcPending
																	if v187 != 0 {
																		m.ExcPending = 0
																		m.G0 = v13
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v193 = m.ExcPending
																		if v193 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v79 == int32(0) {
																			v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																			v224 = v222 + int32(8)
																			if v224 != 0 {
																				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				base.MemoryFill(m, v225, int32(0), v224)
																			} else {
																			}
																			v237 = int32(-1)
																			m.G0 = v13 + int32(144)
																			return v237
																		} else {
																			v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																			if v203 != 0 {
																				v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
																				v209 = v204
																			} else {
																				v205 = m.G1
																				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
																				v209 = v208
																			}
																			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
																			v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
																			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
																			F_my_message(m, int32(1416), v212, int32(0))
																			mBase = m.M
																			v215 = m.ExcPending
																			if v215 != 0 {
																				return int32(0)
																			} else {
																				v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																				v224 = v222 + int32(8)
																				if v224 != 0 {
																					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																					base.MemoryFill(m, v225, int32(0), v224)
																				} else {
																				}
																				v237 = int32(-1)
																				m.G0 = v13 + int32(144)
																				return v237
																			}
																		}
																	}
																} else {
																	if v79 == int32(0) {
																		v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																		v224 = v222 + int32(8)
																		if v224 != 0 {
																			v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																			base.MemoryFill(m, v225, int32(0), v224)
																		} else {
																		}
																		v237 = int32(-1)
																		m.G0 = v13 + int32(144)
																		return v237
																	} else {
																		v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																		if v203 != 0 {
																			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
																			v209 = v204
																		} else {
																			v205 = m.G1
																			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
																			v209 = v208
																		}
																		v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
																		v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
																		v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
																		F_my_message(m, int32(1416), v212, int32(0))
																		mBase = m.M
																		v215 = m.ExcPending
																		if v215 != 0 {
																			return int32(0)
																		} else {
																			v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																			v224 = v222 + int32(8)
																			if v224 != 0 {
																				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																				base.MemoryFill(m, v225, int32(0), v224)
																			} else {
																			}
																			v237 = int32(-1)
																			m.G0 = v13 + int32(144)
																			return v237
																		}
																	}
																}
															} else {
																v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 764, 4)))
																v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, v81)
																mBase = m.M
																v85 = m.ExcPending
																if v85 != 0 {
																	v122 = int32(m.ExcTag)
																	v123 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v13
																	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
																	if v126 == int32(1) {
																		v129 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v129)
																		v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																		F_my_free(m, v131)
																		mBase = m.M
																		v133 = m.ExcPending
																		if v133 != 0 {
																			m.ExcPending = 0
																			m.G0 = v13
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v139 = m.ExcPending
																			if v139 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v122)
																				m.ExcVals[0] = uint64(v123)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v122)
																			m.ExcVals[0] = uint64(v123)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(int32(2))%32))), 18559024, 4)))
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
																	v92 = F__ZN13Binary_string10c_ptr_safeEv(m, v13+int32(28))
																	mBase = m.M
																	v93 = m.ExcPending
																	if v93 != 0 {
																		v122 = int32(m.ExcTag)
																		v123 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v13
																		v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
																		if v126 == int32(1) {
																			v129 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v129)
																			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																			F_my_free(m, v131)
																			mBase = m.M
																			v133 = m.ExcPending
																			if v133 != 0 {
																				m.ExcPending = 0
																				m.G0 = v13
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v139 = m.ExcPending
																				if v139 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v122)
																					m.ExcVals[0] = uint64(v123)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v122)
																				m.ExcVals[0] = uint64(v123)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 32, 4)))
																		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16248, 4)))
																		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 688, 4)))
																		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 64, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(20))), 0, 4))) = v101
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 4))) = v94
																		if v63 != 0 {
																			v107 = v63
																		} else {
																			v107 = int32(8951523)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v107
																		if v62 != 0 {
																			v110 = v62
																		} else {
																			v110 = int32(8951523)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v110
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v92
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v89
																		F_my_error(m, int32(1366), int32(0), v13)
																		mBase = m.M
																		v117 = m.ExcPending
																		if v117 != 0 {
																			v122 = int32(m.ExcTag)
																			v123 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v13
																			v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
																			if v126 == int32(1) {
																				v129 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v129)
																				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																				F_my_free(m, v131)
																				mBase = m.M
																				v133 = m.ExcPending
																				if v133 != 0 {
																					m.ExcPending = 0
																					m.G0 = v13
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v139 = m.ExcPending
																					if v139 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v122)
																						m.ExcVals[0] = uint64(v123)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v122)
																					m.ExcVals[0] = uint64(v123)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))))
																			if v180 == int32(1) {
																				v183 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 1))) = uint8(v183)
																				v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
																				F_my_free(m, v185)
																				mBase = m.M
																				v187 = m.ExcPending
																				if v187 != 0 {
																					m.ExcPending = 0
																					m.G0 = v13
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v193 = m.ExcPending
																					if v193 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					if v79 == int32(0) {
																						v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																						v224 = v222 + int32(8)
																						if v224 != 0 {
																							v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																							base.MemoryFill(m, v225, int32(0), v224)
																						} else {
																						}
																						v237 = int32(-1)
																						m.G0 = v13 + int32(144)
																						return v237
																					} else {
																						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																						if v203 != 0 {
																							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
																							v209 = v204
																						} else {
																							v205 = m.G1
																							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
																							v209 = v208
																						}
																						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
																						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
																						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
																						F_my_message(m, int32(1416), v212, int32(0))
																						mBase = m.M
																						v215 = m.ExcPending
																						if v215 != 0 {
																							return int32(0)
																						} else {
																							v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																							v224 = v222 + int32(8)
																							if v224 != 0 {
																								v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																								base.MemoryFill(m, v225, int32(0), v224)
																							} else {
																							}
																							v237 = int32(-1)
																							m.G0 = v13 + int32(144)
																							return v237
																						}
																					}
																				}
																			} else {
																				if v79 == int32(0) {
																					v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																					v224 = v222 + int32(8)
																					if v224 != 0 {
																						v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																						base.MemoryFill(m, v225, int32(0), v224)
																					} else {
																					}
																					v237 = int32(-1)
																					m.G0 = v13 + int32(144)
																					return v237
																				} else {
																					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																					if v203 != 0 {
																						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 32, 4)))
																						v209 = v204
																					} else {
																						v205 = m.G1
																						v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(372))), 0, 4)))
																						v209 = v208
																					}
																					v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 2516, 4)))
																					v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
																					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1664, 4)))
																					F_my_message(m, int32(1416), v212, int32(0))
																					mBase = m.M
																					v215 = m.ExcPending
																					if v215 != 0 {
																						return int32(0)
																					} else {
																						v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
																						v224 = v222 + int32(8)
																						if v224 != 0 {
																							v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																							base.MemoryFill(m, v225, int32(0), v224)
																						} else {
																						}
																						v237 = int32(-1)
																						m.G0 = v13 + int32(144)
																						return v237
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
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10Field_geom5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
		v10 = v5
	} else {
		v6 = m.G1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
		v10 = v9
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2516, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1664, 4)))
	F_my_message(m, int32(1416), v13, int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return int32(-1)
	}
}
func F__ZN10Field_long5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 3, 1))) = uint8(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))) = uint8(v3)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))) = uint8(v3)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v3)
	return v3
}
func F__ZN10Field_null8val_realEv(m *base.Module, l0 int32) float64 {
	return float64(0)
}
func F__ZN10Field_real11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 112, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = F_double2decimal(m, v5, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v9&int32(30) != 0 {
				v15 = F__Z25decimal_operation_resultsiPKcS0_(m, v9, int32(8951523), int32(8762854))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					if v9&int32(2) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
						v23 = int32(65)
						v24 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v24)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v39 = int32(9)
						v40 = base.I32_div_u_s(v23, v39)
						v43 = v23 - v40*v39
						if v43&int32(65535) != 0 {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v50 - int32(1)
							v56 = v34 + int32(4)
						} else {
							v56 = v34
						}
						v62 = v40 - int32(1)
						if base.Ui32(v62) < base.Ui32(int32(3)) {
							v91 = v56
							v95 = v40
							v99 = v91
							v103 = v95
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(999999999)
								v112 = v103 - int32(1)
								if v112&int32(65535) != 0 {
									v99 = v99 + int32(4)
									v103 = v112
									continue
								} else {
									break
								}
								break
							}
						} else {
							v68 = v62&int32(65535) + int32(1)
							v70 = v68 & int32(131068)
							v78 = v56
							v80 = v70
							for {
								v83, v83__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
								base.Simd_p_v128_store(m, v78, int32(0), v83, v83__h)
								v89 = v80 - int32(4)
								if v89 != 0 {
									v78 = v78 + int32(16)
									v80 = v89
									continue
								} else {
									break
								}
								break
							}
							if v70 == v68 {
							} else {
								v91 = v56 + v70<<(uint(int32(2))%32)
								v95 = v40 - v70
								v99 = v91
								v103 = v95
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(999999999)
									v112 = v103 - int32(1)
									if v112&int32(65535) != 0 {
										v99 = v99 + int32(4)
										v103 = v112
										continue
									} else {
										break
									}
									break
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v22 != int32(0)))
					} else {
					}
					return l1
				}
			} else {
				if v9&int32(2) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
					v23 = int32(65)
					v24 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v24)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v39 = int32(9)
					v40 = base.I32_div_u_s(v23, v39)
					v43 = v23 - v40*v39
					if v43&int32(65535) != 0 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v50 - int32(1)
						v56 = v34 + int32(4)
					} else {
						v56 = v34
					}
					v62 = v40 - int32(1)
					if base.Ui32(v62) < base.Ui32(int32(3)) {
						v91 = v56
						v95 = v40
						v99 = v91
						v103 = v95
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(999999999)
							v112 = v103 - int32(1)
							if v112&int32(65535) != 0 {
								v99 = v99 + int32(4)
								v103 = v112
								continue
							} else {
								break
							}
							break
						}
					} else {
						v68 = v62&int32(65535) + int32(1)
						v70 = v68 & int32(131068)
						v78 = v56
						v80 = v70
						for {
							v83, v83__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v78, int32(0), v83, v83__h)
							v89 = v80 - int32(4)
							if v89 != 0 {
								v78 = v78 + int32(16)
								v80 = v89
								continue
							} else {
								break
							}
							break
						}
						if v70 == v68 {
						} else {
							v91 = v56 + v70<<(uint(int32(2))%32)
							v95 = v40 - v70
							v99 = v91
							v103 = v95
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = int32(999999999)
								v112 = v103 - int32(1)
								if v112&int32(65535) != 0 {
									v99 = v99 + int32(4)
									v103 = v112
									continue
								} else {
									break
								}
								break
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v22 != int32(0)))
				} else {
				}
				return l1
			}
		}
	}
}
func F__ZN10Field_real13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 112, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32, float64) int32)(m, l1, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZN10Field_time20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int64
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int64
	_ = v110
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v285, v285__h uint64
	_, _ = v285, v285__h
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v319 int32
	_ = v319
	var v329 int32
	_ = v329
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	v16 = int32(4)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
	if v17&v16 != 0 {
		v20 = int32(3)
	} else {
		v20 = v16
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v21 {
	case 0:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v24)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 == int32(11) {
					v329 = l3
					m.G0 = v13 + int32(80)
					return v329
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v34 != 0 {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
						v40 = v35
					} else {
						v36 = m.G1
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(372))), 0, 4)))
						v40 = v39
					}
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
					if v43&int32(4) != 0 {
						v46 = int32(64)
					} else {
						v46 = int32(32)
					}
					v53 = base.I64_extend_i32_u(v46|int32(33554437)) | base.I64_extend_i32_u(v20)<<(uint(int64(32))%64)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = v53
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v53
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v13+int32(28), v40, v13+int32(76), l3, v13+int32(8))
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v64 = int32(0)
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
						if v65 != int32(2) {
							v329 = v64
							m.G0 = v13 + int32(80)
							return v329
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v70 = F_alloc_root(m, v68, int32(120))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								m.ExcPending = 0
								m.G0 = v13
								F__ZSt9terminatev(m)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v70 == int32(0) {
									v329 = v64
								} else {
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
									v299 = F__ZN4ItemC2EP3THD(m, v70, l1)
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4))) = int32(18519836)
									if v298 != 0 {
										v306 = int32(6)
									} else {
										v306 = int32(0)
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 2))) = uint16(v306)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = int32(16286792)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 80, 4))) = int32(16287668)
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
									v314, v314__h = base.Simd_p_v128_load_rng(m, v13, int32(44), int32(28), int32(32))
									v316, v316__h = base.Simd_p_v128_load_nc(m, v13, int32(28))
									if v298 != 0 {
										v319 = int32(17)
									} else {
										v319 = int32(10)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v319
									base.Simd_p_v128_store(m, v299, int32(84), v316, v316__h)
									base.Simd_p_v128_store(m, v299, int32(100), v314, v314__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 116, 4))) = v312
									v329 = v299
								}
								m.G0 = v13 + int32(80)
								return v329
							}
						}
					}
				}
			}
		}
	case 1:
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 92, 4)))
		v80 = m.T0[v79].(func(*base.Module, int32) int32)(m, l3)
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 28, 4)))
			v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, v80)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				return int32(0)
			} else {
				if v84 == int32(11) {
					v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 304, 4)))
					v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v92 = m.ExcPending
					if v92 != 0 {
						return int32(0)
					} else {
						if v88 == v91 {
							v329 = l3
							m.G0 = v13 + int32(80)
							return v329
						} else {
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
							if v96&int32(4) != 0 {
								v99 = int32(64)
							} else {
								v99 = int32(32)
							}
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 304, 4)))
							v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v110 = base.I64_extend_i32_u(v99|int32(4)) | base.I64_extend_i32_u(v20)<<(uint(int64(32))%64)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v110
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = v110
								F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v13+int32(28), l1, v13+int32(76), l3, v13+int32(16))
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									v121 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v121
									v125 = v13 + int32(28)
									v127 = v99 & int32(96)
									v129 = v13 - int32(-64)
									if v127 != int32(64) {
										if v127 != int32(32) {
											if v127 != 0 {
											} else {
												v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
												if v134 != int32(2) {
												} else {
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
													v143 = base.I32_rem_s(v137, v142)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v137 - v143
													if v143 != v137 {
													} else {
														v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
														if v147 == int32(0) {
														} else {
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
															if v150 != 0 {
															} else {
																v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
																if v151 != 0 {
																} else {
																	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
																	if v152 != 0 {
																	} else {
																		v153 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v153)
																	}
																}
															}
														}
													}
												}
											}
										} else {
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
											if v155 != int32(2) {
											} else {
												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
												v164 = base.I32_rem_s(v158, v163)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v158 - v164
												if v164 != v158 {
												} else {
													v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
													if v168 == int32(0) {
													} else {
														v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
														if v171 != 0 {
														} else {
															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
															if v172 != 0 {
															} else {
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
																if v173 != 0 {
																} else {
																	v174 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v174)
																}
															}
														}
													}
												}
											}
										}
									} else {
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
										if v176 != int32(2) {
										} else {
											if v102 == int32(6) {
											} else {
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
												v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(int32(2))%32))), 16949776, 4)))
												v188 = base.I32_div_u_s(v184+int32(500), int32(1000))
												v189 = v181 + v188
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v189
												if base.Ui32(v189) < base.Ui32(int32(1000000)) {
												} else {
													v194 = base.I32_rem_u_s(v189, int32(1000000))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v194
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
													if base.Ui32(v196) <= base.Ui32(int32(58)) {
														v202 = v196 + int32(1)
													} else {
														v202 = int32(0)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4))) = v202
													if base.Ui32(v196) < base.Ui32(int32(59)) {
													} else {
														v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
														if base.Ui32(v206) <= base.Ui32(int32(58)) {
															v212 = v206 + int32(1)
														} else {
															v212 = int32(0)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v212
														if base.Ui32(v206) < base.Ui32(int32(59)) {
														} else {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
															v218 = v216 + int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v218
															if base.Ui32(v218) < base.Ui32(int32(839)) {
															} else {
																v222, v222__h = 0x3b00000346, 0xf423f0000003b
																base.Simd_p_v128_store(m, v125, int32(12), v222, v222__h)
																v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v225 | int32(2)
															}
														}
													}
												}
											}
											v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
											v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
											v236 = base.I32_rem_s(v230, v235)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v230 - v236
											if v236 != v230 {
											} else {
												v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
												if v240 == int32(0) {
												} else {
													v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
													if v243 != 0 {
													} else {
														v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
														if v244 != 0 {
														} else {
															v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
															if v245 != 0 {
															} else {
																v246 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v246)
															}
														}
													}
												}
											}
										}
									}
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
									if v252 != int32(2) {
										v329 = v121
										m.G0 = v13 + int32(80)
										return v329
									} else {
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v257 = F_alloc_root(m, v255, int32(120))
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											m.ExcPending = 0
											m.G0 = v13
											F__ZSt9terminatev(m)
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v257 == int32(0) {
												v329 = v121
												m.G0 = v13 + int32(80)
												return v329
											} else {
												v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 304, 4)))
												v269 = m.T0[v268].(func(*base.Module, int32) int32)(m, l0)
												mBase = m.M
												v270 = m.ExcPending
												if v270 != 0 {
													return int32(0)
												} else {
													v271 = F__ZN4ItemC2EP3THD(m, v257, l1)
													mBase = m.M
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 12, 4))) = int32(18519836)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 2))) = uint16(v269)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = int32(16286792)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 80, 4))) = int32(16287668)
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
													v283, v283__h = base.Simd_p_v128_load_rng(m, v13, int32(44), int32(28), int32(32))
													v285, v285__h = base.Simd_p_v128_load_nc(m, v13, int32(28))
													if v269 != 0 {
														v289 = v269 + int32(11)
													} else {
														v289 = int32(10)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4))) = v289
													base.Simd_p_v128_store(m, v271, int32(84), v285, v285__h)
													base.Simd_p_v128_store(m, v271, int32(100), v283, v283__h)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 116, 4))) = v281
													v329 = v271
													m.G0 = v13 + int32(80)
													return v329
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
					if v96&int32(4) != 0 {
						v99 = int32(64)
					} else {
						v99 = int32(32)
					}
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 304, 4)))
					v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						v110 = base.I64_extend_i32_u(v99|int32(4)) | base.I64_extend_i32_u(v20)<<(uint(int64(32))%64)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v110
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = v110
						F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v13+int32(28), l1, v13+int32(76), l3, v13+int32(16))
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							v121 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v121
							v125 = v13 + int32(28)
							v127 = v99 & int32(96)
							v129 = v13 - int32(-64)
							if v127 != int32(64) {
								if v127 != int32(32) {
									if v127 != 0 {
									} else {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
										if v134 != int32(2) {
										} else {
											v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
											v143 = base.I32_rem_s(v137, v142)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v137 - v143
											if v143 != v137 {
											} else {
												v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
												if v147 == int32(0) {
												} else {
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
													if v150 != 0 {
													} else {
														v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
														if v151 != 0 {
														} else {
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
															if v152 != 0 {
															} else {
																v153 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v153)
															}
														}
													}
												}
											}
										}
									}
								} else {
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
									if v155 != int32(2) {
									} else {
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
										v164 = base.I32_rem_s(v158, v163)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v158 - v164
										if v164 != v158 {
										} else {
											v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
											if v168 == int32(0) {
											} else {
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
												if v171 != 0 {
												} else {
													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
													if v172 != 0 {
													} else {
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
														if v173 != 0 {
														} else {
															v174 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v174)
														}
													}
												}
											}
										}
									}
								}
							} else {
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 4)))
								if v176 != int32(2) {
								} else {
									if v102 == int32(6) {
									} else {
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
										v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(int32(2))%32))), 16949776, 4)))
										v188 = base.I32_div_u_s(v184+int32(500), int32(1000))
										v189 = v181 + v188
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v189
										if base.Ui32(v189) < base.Ui32(int32(1000000)) {
										} else {
											v194 = base.I32_rem_u_s(v189, int32(1000000))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v194
											v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
											if base.Ui32(v196) <= base.Ui32(int32(58)) {
												v202 = v196 + int32(1)
											} else {
												v202 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4))) = v202
											if base.Ui32(v196) < base.Ui32(int32(59)) {
											} else {
												v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
												if base.Ui32(v206) <= base.Ui32(int32(58)) {
													v212 = v206 + int32(1)
												} else {
													v212 = int32(0)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v212
												if base.Ui32(v206) < base.Ui32(int32(59)) {
												} else {
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
													v218 = v216 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v218
													if base.Ui32(v218) < base.Ui32(int32(839)) {
													} else {
														v222, v222__h = 0x3b00000346, 0xf423f0000003b
														base.Simd_p_v128_store(m, v125, int32(12), v222, v222__h)
														v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v225 | int32(2)
													}
												}
											}
										}
									}
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v102)<<(uint(int32(3))%32))), 18548192, 4)))
									v236 = base.I32_rem_s(v230, v235)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v230 - v236
									if v236 != v230 {
									} else {
										v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))))
										if v240 == int32(0) {
										} else {
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4)))
											if v243 != 0 {
											} else {
												v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
												if v244 != 0 {
												} else {
													v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
													if v245 != 0 {
													} else {
														v246 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 1))) = uint8(v246)
													}
												}
											}
										}
									}
								}
							}
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
							if v252 != int32(2) {
								v329 = v121
								m.G0 = v13 + int32(80)
								return v329
							} else {
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v257 = F_alloc_root(m, v255, int32(120))
								mBase = m.M
								v258 = m.ExcPending
								if v258 != 0 {
									m.ExcPending = 0
									m.G0 = v13
									F__ZSt9terminatev(m)
									mBase = m.M
									v264 = m.ExcPending
									if v264 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v257 == int32(0) {
										v329 = v121
										m.G0 = v13 + int32(80)
										return v329
									} else {
										v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 304, 4)))
										v269 = m.T0[v268].(func(*base.Module, int32) int32)(m, l0)
										mBase = m.M
										v270 = m.ExcPending
										if v270 != 0 {
											return int32(0)
										} else {
											v271 = F__ZN4ItemC2EP3THD(m, v257, l1)
											mBase = m.M
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 12, 4))) = int32(18519836)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 2))) = uint16(v269)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4))) = int32(16286792)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 80, 4))) = int32(16287668)
											v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
											v283, v283__h = base.Simd_p_v128_load_rng(m, v13, int32(44), int32(28), int32(32))
											v285, v285__h = base.Simd_p_v128_load_nc(m, v13, int32(28))
											if v269 != 0 {
												v289 = v269 + int32(11)
											} else {
												v289 = int32(10)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4, 4))) = v289
											base.Simd_p_v128_store(m, v271, int32(84), v285, v285__h)
											base.Simd_p_v128_store(m, v271, int32(100), v283, v283__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 116, 4))) = v281
											v329 = v271
											m.G0 = v13 + int32(80)
											return v329
										}
									}
								}
							}
						}
					}
				}
			}
		}
	default:
		v329 = l3
		m.G0 = v13 + int32(80)
		return v329
	}
}
func F__ZN10Field_time4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
		v17 = v12
	} else {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
		v17 = v16
	}
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1884, 1))))
	if v20&int32(4) != 0 {
		v23 = int32(64)
	} else {
		v23 = int32(32)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 428, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(12), v23|int32(4))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 304, 4)))
		v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, l1, v7+int32(12), v36)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(48)
				return v40
			}
		}
	}
}
func F__ZN10Field_tiny5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))) = uint8(v3)
	return v3
}
func F__ZN10Field_tiny5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v15 = F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m, l0, l3, l1, l2, v8+int32(8), int64(255), int64(-128), int64(127))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v20)
		m.G0 = v8 + int32(16)
		return v15
	}
}
func F__ZN10Field_year4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	if l1 == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		if v21 != int32(4) {
			v27 = base.I32_rem_u_s(v20&int32(255), int32(100))
			v38 = base.I64_extend_i32_u(v27)
		} else {
			if v20&int32(255) != 0 {
				v37 = base.I64_extend_i32_u(v20)&int64(255) + int64(1900)
			} else {
				v37 = int64(0)
			}
			v38 = v37
		}
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32, int64) int32)(m, l1, v38)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			return v41
		}
	} else {
		v9 = F___dynamic_cast(m, l1, int32(16007828), int32(16007984), int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				if v21 != int32(4) {
					v27 = base.I32_rem_u_s(v20&int32(255), int32(100))
					v38 = base.I64_extend_i32_u(v27)
				} else {
					if v20&int32(255) != 0 {
						v37 = base.I64_extend_i32_u(v20)&int64(255) + int64(1900)
					} else {
						v37 = int64(0)
					}
					v38 = v37
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int64) int32)(m, l1, v38)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					return v41
				}
			} else {
				v15 = F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m, l0, v9)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return v15
				}
			}
		}
	}
}
func F__ZN10Field_year5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v149 int64
	_ = v149
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v19 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = v18
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, l3, l1, l2, int32(0), v11+int32(28), v11+int32(24))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 < int64(0) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v44 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v44)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v46 != 0 {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
				v52 = v47
			} else {
				v48 = m.G1
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
				v52 = v51
			}
			v53 = int32(1)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10364, 4)))
			if v54 < int32(2) {
				v159 = v53
				m.G0 = v11 + int32(32)
				return v159
			} else {
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8))) = v57 + int64(1)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2516, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1056, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16248, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v67
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v64
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v52, int32(1), int32(1264), v63, v11)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v159 = v53
					m.G0 = v11 + int32(32)
					return v159
				}
			}
		} else {
			if base.Ui64(int64(2155)) < base.Ui64(v27) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v44)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v46 != 0 {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
					v52 = v47
				} else {
					v48 = m.G1
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
					v52 = v51
				}
				v53 = int32(1)
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10364, 4)))
				if v54 < int32(2) {
					v159 = v53
					m.G0 = v11 + int32(32)
					return v159
				} else {
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8))) = v57 + int64(1)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2516, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1056, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16248, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v67
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v64
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v52, int32(1), int32(1264), v63, v11)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v159 = v53
						m.G0 = v11 + int32(32)
						return v159
					}
				}
			} else {
				if base.Ui64(v27-int64(100)) < base.Ui64(int64(1801)) {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v44)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v46 != 0 {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
						v52 = v47
					} else {
						v48 = m.G1
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
						v52 = v51
					}
					v53 = int32(1)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10364, 4)))
					if v54 < int32(2) {
						v159 = v53
						m.G0 = v11 + int32(32)
						return v159
					} else {
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8))) = v57 + int64(1)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2516, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1056, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16248, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v64
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v52, int32(1), int32(1264), v63, v11)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							v159 = v53
							m.G0 = v11 + int32(32)
							return v159
						}
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
					if v39 != int32(34) {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4)))
						if int32(1) < v74 {
							if v74 < int32(2) {
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if l2 == int32(4) {
									v142 = int64(0)
									if v27 == v142 {
										v154 = v142
									} else {
										if base.Ui64(v27) <= base.Ui64(int64(69)) {
											v154 = v27 + int64(100)
										} else {
											v149 = int64(1900)
											if base.Ui64(v149) < base.Ui64(v27) {
												v153 = v27 - v149
											} else {
												v153 = v27
											}
											v154 = v153
										}
									}
								} else {
									if base.Ui64(v27) <= base.Ui64(int64(69)) {
										v154 = v27 + int64(100)
									} else {
										v149 = int64(1900)
										if base.Ui64(v149) < base.Ui64(v27) {
											v153 = v27 - v149
										} else {
											v153 = v27
										}
										v154 = v153
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
								v159 = v156
								m.G0 = v11 + int32(32)
								return v159
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
								v91 = F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m, l0, int32(8533677), base.B2i32(v39 == int32(33))|base.B2i32(l1 == v88), l3, l1, l2, v88)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return int32(0)
								} else {
									if v91 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v91
										switch v91 {
										case 0:
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if l2 == int32(4) {
												v142 = int64(0)
												if v27 == v142 {
													v154 = v142
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
											} else {
												if base.Ui64(v27) <= base.Ui64(int64(69)) {
													v154 = v27 + int64(100)
												} else {
													v149 = int64(1900)
													if base.Ui64(v149) < base.Ui64(v27) {
														v153 = v27 - v149
													} else {
														v153 = v27
													}
													v154 = v153
												}
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
											v159 = v156
										case 1:
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v109 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
											v159 = int32(1)
										default:
											v132 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if l2 == int32(4) {
												v142 = int64(0)
												if v27 == v142 {
													v154 = v142
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
											} else {
												if base.Ui64(v27) <= base.Ui64(int64(69)) {
													v154 = v27 + int64(100)
												} else {
													v149 = int64(1900)
													if base.Ui64(v149) < base.Ui64(v27) {
														v153 = v27 - v149
													} else {
														v153 = v27
													}
													v154 = v153
												}
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
											v159 = v156
										}
										m.G0 = v11 + int32(32)
										return v159
									} else {
										if base.Ui32(l1+l2) <= base.Ui32(v88) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v91
											switch v91 {
											case 0:
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 == int32(4) {
													v142 = int64(0)
													if v27 == v142 {
														v154 = v142
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												v159 = v156
											case 1:
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
												v159 = int32(1)
											default:
												v132 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 == int32(4) {
													v142 = int64(0)
													if v27 == v142 {
														v154 = v142
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												v159 = v156
											}
											m.G0 = v11 + int32(32)
											return v159
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v95 != 0 {
												v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 4)))
												v101 = v96
											} else {
												v97 = m.G1
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(372))), 0, 4)))
												v101 = v100
											}
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10364, 4)))
											if int32(2) <= v102 {
												v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10072, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10072, 8))) = v112 + int64(1)
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2516, 4)))
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1060, 4)))
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16248, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 688, 4)))
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v122
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v119
												v125 = int32(0)
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v101, v125, int32(1265), v118, v11+int32(16))
												mBase = m.M
												v131 = m.ExcPending
												if v131 != 0 {
													return int32(0)
												} else {
													v132 = v125
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if l2 == int32(4) {
														v142 = int64(0)
														if v27 == v142 {
															v154 = v142
														} else {
															if base.Ui64(v27) <= base.Ui64(int64(69)) {
																v154 = v27 + int64(100)
															} else {
																v149 = int64(1900)
																if base.Ui64(v149) < base.Ui64(v27) {
																	v153 = v27 - v149
																} else {
																	v153 = v27
																}
																v154 = v153
															}
														}
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													v159 = v156
													m.G0 = v11 + int32(32)
													return v159
												}
											} else {
												v132 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 == int32(4) {
													v142 = int64(0)
													if v27 == v142 {
														v154 = v142
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												v159 = v156
												m.G0 = v11 + int32(32)
												return v159
											}
										}
									}
								}
							}
						} else {
							if v39 != int32(33) {
								if v74 < int32(2) {
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if l2 == int32(4) {
										v142 = int64(0)
										if v27 == v142 {
											v154 = v142
										} else {
											if base.Ui64(v27) <= base.Ui64(int64(69)) {
												v154 = v27 + int64(100)
											} else {
												v149 = int64(1900)
												if base.Ui64(v149) < base.Ui64(v27) {
													v153 = v27 - v149
												} else {
													v153 = v27
												}
												v154 = v153
											}
										}
									} else {
										if base.Ui64(v27) <= base.Ui64(int64(69)) {
											v154 = v27 + int64(100)
										} else {
											v149 = int64(1900)
											if base.Ui64(v149) < base.Ui64(v27) {
												v153 = v27 - v149
											} else {
												v153 = v27
											}
											v154 = v153
										}
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
									v159 = v156
									m.G0 = v11 + int32(32)
									return v159
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
									v91 = F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m, l0, int32(8533677), base.B2i32(v39 == int32(33))|base.B2i32(l1 == v88), l3, l1, l2, v88)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										if v91 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v91
											switch v91 {
											case 0:
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 == int32(4) {
													v142 = int64(0)
													if v27 == v142 {
														v154 = v142
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												v159 = v156
											case 1:
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
												v159 = int32(1)
											default:
												v132 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l2 == int32(4) {
													v142 = int64(0)
													if v27 == v142 {
														v154 = v142
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
												} else {
													if base.Ui64(v27) <= base.Ui64(int64(69)) {
														v154 = v27 + int64(100)
													} else {
														v149 = int64(1900)
														if base.Ui64(v149) < base.Ui64(v27) {
															v153 = v27 - v149
														} else {
															v153 = v27
														}
														v154 = v153
													}
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												v159 = v156
											}
											m.G0 = v11 + int32(32)
											return v159
										} else {
											if base.Ui32(l1+l2) <= base.Ui32(v88) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v91
												switch v91 {
												case 0:
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if l2 == int32(4) {
														v142 = int64(0)
														if v27 == v142 {
															v154 = v142
														} else {
															if base.Ui64(v27) <= base.Ui64(int64(69)) {
																v154 = v27 + int64(100)
															} else {
																v149 = int64(1900)
																if base.Ui64(v149) < base.Ui64(v27) {
																	v153 = v27 - v149
																} else {
																	v153 = v27
																}
																v154 = v153
															}
														}
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													v159 = v156
												case 1:
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v109 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))) = uint8(v109)
													v159 = int32(1)
												default:
													v132 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if l2 == int32(4) {
														v142 = int64(0)
														if v27 == v142 {
															v154 = v142
														} else {
															if base.Ui64(v27) <= base.Ui64(int64(69)) {
																v154 = v27 + int64(100)
															} else {
																v149 = int64(1900)
																if base.Ui64(v149) < base.Ui64(v27) {
																	v153 = v27 - v149
																} else {
																	v153 = v27
																}
																v154 = v153
															}
														}
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													v159 = v156
												}
												m.G0 = v11 + int32(32)
												return v159
											} else {
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
												if v95 != 0 {
													v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 32, 4)))
													v101 = v96
												} else {
													v97 = m.G1
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(372))), 0, 4)))
													v101 = v100
												}
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10364, 4)))
												if int32(2) <= v102 {
													v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10072, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 10072, 8))) = v112 + int64(1)
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2516, 4)))
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1060, 4)))
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16248, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 688, 4)))
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v122
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v119
													v125 = int32(0)
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v101, v125, int32(1265), v118, v11+int32(16))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v132 = v125
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if l2 == int32(4) {
															v142 = int64(0)
															if v27 == v142 {
																v154 = v142
															} else {
																if base.Ui64(v27) <= base.Ui64(int64(69)) {
																	v154 = v27 + int64(100)
																} else {
																	v149 = int64(1900)
																	if base.Ui64(v149) < base.Ui64(v27) {
																		v153 = v27 - v149
																	} else {
																		v153 = v27
																	}
																	v154 = v153
																}
															}
														} else {
															if base.Ui64(v27) <= base.Ui64(int64(69)) {
																v154 = v27 + int64(100)
															} else {
																v149 = int64(1900)
																if base.Ui64(v149) < base.Ui64(v27) {
																	v153 = v27 - v149
																} else {
																	v153 = v27
																}
																v154 = v153
															}
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
														v159 = v156
														m.G0 = v11 + int32(32)
														return v159
													}
												} else {
													v132 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v132
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if l2 == int32(4) {
														v142 = int64(0)
														if v27 == v142 {
															v154 = v142
														} else {
															if base.Ui64(v27) <= base.Ui64(int64(69)) {
																v154 = v27 + int64(100)
															} else {
																v149 = int64(1900)
																if base.Ui64(v149) < base.Ui64(v27) {
																	v153 = v27 - v149
																} else {
																	v153 = v27
																}
																v154 = v153
															}
														}
													} else {
														if base.Ui64(v27) <= base.Ui64(int64(69)) {
															v154 = v27 + int64(100)
														} else {
															v149 = int64(1900)
															if base.Ui64(v149) < base.Ui64(v27) {
																v153 = v27 - v149
															} else {
																v153 = v27
															}
															v154 = v153
														}
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v154)
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													v159 = v156
													m.G0 = v11 + int32(32)
													return v159
												}
											}
										}
									}
								}
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v80 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v80)
								v159 = int32(1)
								m.G0 = v11 + int32(32)
								return v159
							}
						}
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v44 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v44)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v46 != 0 {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
							v52 = v47
						} else {
							v48 = m.G1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
							v52 = v51
						}
						v53 = int32(1)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10364, 4)))
						if v54 < int32(2) {
							v159 = v53
							m.G0 = v11 + int32(32)
							return v159
						} else {
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 10072, 8))) = v57 + int64(1)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2516, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1056, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16248, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v64
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v52, int32(1), int32(1264), v63, v11)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v159 = v53
								m.G0 = v11 + int32(32)
								return v159
							}
						}
					}
				}
			}
		}
	}
}
