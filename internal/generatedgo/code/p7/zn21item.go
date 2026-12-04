package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Item_datetime_literal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v4&int32(1) != 0 {
		v7 = m.G1
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1880, 4)))
		v16 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, v10, l0+int32(84), v13&int32(58720256))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v16)
			if v16 != 0 {
				v95 = int32(0)
				return v95
			} else {
				v24 = l0 + int32(84)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				if v25 == int32(1) {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v33 = int32(100)
					v39 = base.I64_extend_i32_u(v30 + (v31+v32*v33)*v33)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
					if int32(0) < v40 {
						v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))))
						v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))))
						v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))))
						v46 = int64(100)
						v55 = v43 + (v44+(v45+v39*v46)*v46)*v46
					} else {
						v55 = v39
					}
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
					v63 = F_longlong2decimal(m, v55, l1)
					mBase = m.M
					if v56 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v69 = base.I32_div_s(v65-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v69<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v56 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v57&int32(255) != int32(0)))
					return l1
				} else {
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v87 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v87
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v87)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v95 = v87
					return v95
				}
			}
		}
	} else {
		v24 = l0 + int32(84)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v25 == int32(1) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v33 = int32(100)
			v39 = base.I64_extend_i32_u(v30 + (v31+v32*v33)*v33)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
			if int32(0) < v40 {
				v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))))
				v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))))
				v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))))
				v46 = int64(100)
				v55 = v43 + (v44+(v45+v39*v46)*v46)*v46
			} else {
				v55 = v39
			}
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
			v63 = F_longlong2decimal(m, v55, l1)
			mBase = m.M
			if v56 != 0 {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v69 = base.I32_div_s(v65-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v69<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v56 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v57&int32(255) != int32(0)))
			return l1
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v87 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v87
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v87)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
			v95 = v87
			return v95
		}
	}
}
func F__ZN21Item_datetime_literal19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v42 int64
	_ = v42
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v3&int32(1) != 0 {
		v6 = m.G1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1880, 4)))
		v15 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, v9, l0+int32(84), v12&int32(58720256))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int64(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			if v15 != 0 {
				v55 = int64(0)
			} else {
				v23 = l0 + int32(84)
				v26 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))))
				v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))))
				v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))))
				v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))))
				v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))))
				v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))))
				v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))))
				v42 = int64(60)
				v50 = v26 + (v27+(v28+(v29+(v30+(v31+v32*int64(13))<<(uint(int64(5))%64))*int64(24))*v42)*v42)*int64(1000000)
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))))
				if v52 != 0 {
					v53 = int64(0) - v50
				} else {
					v53 = v50
				}
				v55 = v53
			}
			return v55
		}
	} else {
		v23 = l0 + int32(84)
		v26 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))))
		v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))))
		v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))))
		v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))))
		v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))))
		v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))))
		v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))))
		v42 = int64(60)
		v50 = v26 + (v27+(v28+(v29+(v30+(v31+v32*int64(13))<<(uint(int64(5))%64))*int64(24))*v42)*v42)*int64(1000000)
		v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))))
		if v52 != 0 {
			v53 = int64(0) - v50
		} else {
			v53 = v50
		}
		v55 = v53
		return v55
	}
}
func F__ZN21Item_datetime_literal8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v65 float64
	_ = v65
	var v67 float64
	_ = v67
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v5&int32(1) == int32(0) {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v29 != int32(1) {
			return float64(0)
		} else {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			v36 = l0 + int32(84)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
			v39 = int32(100)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
			v42 = int32(10000)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v65 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v60), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v37+(v38*v39+v41*v42))+base.I64_extend_i32_u(v47+(v48*v39+v51*v42))*int64(1000000)))
			if v34 != 0 {
				v67 = base.F64_neg(v65)
			} else {
				v67 = v65
			}
			return v67
		}
	} else {
		v10 = m.G1
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1880, 4)))
		v19 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, v13, l0+int32(84), v16&int32(58720256))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return float64(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v19)
			if v19 == int32(0) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				if v29 != int32(1) {
					return float64(0)
				} else {
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
					v36 = l0 + int32(84)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
					v39 = int32(100)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
					v42 = int32(10000)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v65 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v60), float64(1e+06)), base.F64_convert_i64_u(base.I64_extend_i32_u(v37+(v38*v39+v41*v42))+base.I64_extend_i32_u(v47+(v48*v39+v51*v42))*int64(1000000)))
					if v34 != 0 {
						v67 = base.F64_neg(v65)
					} else {
						v67 = v65
					}
					return v67
				}
			} else {
				return float64(0)
			}
		}
	}
}
func F__ZN21Item_exists_subselect11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v26 int64
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v111 int64
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v151 int32
	_ = v151
	var v155 int64
	_ = v155
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v208 int64
	_ = v208
	var v214 int64
	_ = v214
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v269 int64
	_ = v269
	var v276 int32
	_ = v276
	var v280 int64
	_ = v280
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v305 int64
	_ = v305
	var v308 int64
	_ = v308
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v323 int64
	_ = v323
	var v325 int32
	_ = v325
	var v330 int64
	_ = v330
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v335 int64
	_ = v335
	var v341 int64
	_ = v341
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v378 int64
	_ = v378
	var v381 int64
	_ = v381
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v3 != 0 {
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
		v17 = int32(0)
		v26 = int64(base.Ui64(v16) >> (uint(int64(63)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v26)
		if v16 < int64(0) {
			if v16 == int64(-9223372036854775807-1) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v33 <= int32(2) {
					v37 = v33
					v38 = int32(2)
				} else {
					v37 = int32(3)
					v38 = v17
				}
				v39 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37*int32(9) - int32(8)
				if v37 == v39 {
					v354 = v38
					v393 = v354
				} else {
					v49 = v37 << (uint(int32(2)) % 32)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v37 == int32(1) {
						v367 = v50 + v49
						v370 = int64(-9223372036854775807 - 1)
						v378 = base.I64_div_u_s(v370, int64(1000000000))
						v381 = v378*int64(3294967296) + v370
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
						v393 = v38
					} else {
						v65 = v50 + v49 - int32(8)
						v68 = int64(-9223372036854775807 - 1)
						v69 = v37 & int32(-2)
						for {
							v74 = base.I64_div_u_s(v68, int64(1000000000000000000))
							v75 = int64(3294967296)
							v78 = base.I64_div_u_s(v68, int64(1000000000))
							v79 = v74*v75 + v78
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = uint32(v79)
							v85 = v68 + v78*v75
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4))) = uint32(v85)
							v88 = v65 - int32(8)
							v90 = v69 - int32(2)
							if v90 != 0 {
								v65 = v88
								v68 = v74
								v69 = v90
								continue
							} else {
								break
							}
							break
						}
						if v37&int32(1) == int32(0) {
							v354 = v38
							v393 = v354
						} else {
							v367 = v88 + int32(8)
							v370 = v74
							v378 = base.I64_div_u_s(v370, int64(1000000000))
							v381 = v378*int64(3294967296) + v370
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
							v393 = v38
						}
					}
				}
			} else {
				v95 = int32(1)
				v97 = int64(0) - v16
				if base.Ui64(int64(1000000000)) <= base.Ui64(v97) {
					v103 = v95
					v104 = v97
					for {
						v111 = base.I64_div_u_s(v104, int64(1000000000))
						v113 = v103 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v104) {
							v103 = v113
							v104 = v111
							continue
						} else {
							break
						}
						break
					}
					v119 = v113
					v120 = v111
				} else {
					v119 = v95
					v120 = v97
				}
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v126 < v119 {
					v129 = v126
					v130 = int32(2)
				} else {
					v129 = v119
					v130 = v17
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v133 = int32(9)
				v136 = v129*v133 - v133
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v136
				if v120 != int64(0) {
					v142 = v136
					v144 = v120
					for {
						v151 = v142 + int32(1)
						v155 = base.I64_div_u_s(v144, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v144) {
							v142 = v151
							v144 = v155
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v151
				} else {
				}
				if v129 == int32(0) {
					v354 = v130
				} else {
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v172 = v169 + v129<<(uint(int32(2))%32)
					if v129&int32(1) != 0 {
						v176 = v172 - int32(4)
						v178 = base.I64_div_u_s(v97, int64(1000000000))
						v181 = v178*int64(3294967296) - v16
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = uint32(v181)
						v185 = v176
						v186 = v178
						v187 = v129 - int32(1)
					} else {
						v185 = v172
						v186 = v97
						v187 = v129
					}
					if v129 == int32(1) {
						v354 = v130
					} else {
						v194 = v185 - int32(8)
						v197 = v186
						v198 = v187
						for {
							v203 = base.I64_div_u_s(v197, int64(1000000000))
							v205 = base.I64_div_u_s(v197, int64(1000000000000000000))
							v206 = int64(3294967296)
							v208 = v203 + v205*v206
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = uint32(v208)
							v214 = v203*v206 + v197
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(4))), 0, 4))) = uint32(v214)
							v219 = v198 - int32(2)
							if v219 != 0 {
								v194 = v194 - int32(8)
								v197 = v205
								v198 = v219
								continue
							} else {
								break
							}
							break
						}
						v354 = v130
					}
				}
				v393 = v354
			}
		} else {
			if v16 == int64(0) {
				v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v358 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v358
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v358)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v393 = v358
			} else {
				v222 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v16) {
					v228 = v222
					v229 = v16
					for {
						v236 = base.I64_div_u_s(v229, int64(1000000000))
						v238 = v228 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v229) {
							v228 = v238
							v229 = v236
							continue
						} else {
							break
						}
						break
					}
					v244 = v238
					v245 = v236
				} else {
					v244 = v222
					v245 = v16
				}
				v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v251 < v244 {
					v254 = v251
					v255 = int32(2)
				} else {
					v254 = v244
					v255 = v17
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v258 = int32(9)
				v261 = v254*v258 - v258
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v261
				if v245 != int64(0) {
					v267 = v261
					v269 = v245
					for {
						v276 = v267 + int32(1)
						v280 = base.I64_div_u_s(v269, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v269) {
							v267 = v276
							v269 = v280
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v276
				} else {
				}
				if v254 == int32(0) {
					v354 = v255
				} else {
					v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v297 = v294 + v254<<(uint(int32(2))%32)
					if v254&int32(1) == int32(0) {
						v312 = v297
						v313 = v16
						v314 = v254
					} else {
						v303 = v297 - int32(4)
						v305 = base.I64_div_u_s(v16, int64(1000000000))
						v308 = v305*int64(3294967296) + v16
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = uint32(v308)
						v312 = v303
						v313 = v305
						v314 = v254 - int32(1)
					}
					if v254 == int32(1) {
						v354 = v255
					} else {
						v321 = v312 - int32(8)
						v323 = v313
						v325 = v314
						for {
							v330 = base.I64_div_u_s(v323, int64(1000000000))
							v332 = base.I64_div_u_s(v323, int64(1000000000000000000))
							v333 = int64(3294967296)
							v335 = v330 + v332*v333
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = uint32(v335)
							v341 = v330*v333 + v323
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 4))) = uint32(v341)
							v346 = v325 - int32(2)
							if v346 != 0 {
								v321 = v321 - int32(8)
								v323 = v332
								v325 = v346
								continue
							} else {
								break
							}
							break
						}
						v354 = v255
					}
				}
				v393 = v354
			}
		}
		if v393&int32(30) != 0 {
			v398 = F__Z25decimal_operation_resultsiPKcS0_(m, v393, int32(8953159), int32(8763149))
			mBase = m.M
			v399 = m.ExcPending
			if v399 != 0 {
				return int32(0)
			} else {
				return l1
			}
		} else {
			return l1
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 872, 4)))
		v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 == int32(0) {
				v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
				v17 = int32(0)
				v26 = int64(base.Ui64(v16) >> (uint(int64(63)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v26)
				if v16 < int64(0) {
					if v16 == int64(-9223372036854775807-1) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v33 <= int32(2) {
							v37 = v33
							v38 = int32(2)
						} else {
							v37 = int32(3)
							v38 = v17
						}
						v39 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v39
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37*int32(9) - int32(8)
						if v37 == v39 {
							v354 = v38
							v393 = v354
						} else {
							v49 = v37 << (uint(int32(2)) % 32)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v37 == int32(1) {
								v367 = v50 + v49
								v370 = int64(-9223372036854775807 - 1)
								v378 = base.I64_div_u_s(v370, int64(1000000000))
								v381 = v378*int64(3294967296) + v370
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
								v393 = v38
							} else {
								v65 = v50 + v49 - int32(8)
								v68 = int64(-9223372036854775807 - 1)
								v69 = v37 & int32(-2)
								for {
									v74 = base.I64_div_u_s(v68, int64(1000000000000000000))
									v75 = int64(3294967296)
									v78 = base.I64_div_u_s(v68, int64(1000000000))
									v79 = v74*v75 + v78
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = uint32(v79)
									v85 = v68 + v78*v75
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4))) = uint32(v85)
									v88 = v65 - int32(8)
									v90 = v69 - int32(2)
									if v90 != 0 {
										v65 = v88
										v68 = v74
										v69 = v90
										continue
									} else {
										break
									}
									break
								}
								if v37&int32(1) == int32(0) {
									v354 = v38
									v393 = v354
								} else {
									v367 = v88 + int32(8)
									v370 = v74
									v378 = base.I64_div_u_s(v370, int64(1000000000))
									v381 = v378*int64(3294967296) + v370
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
									v393 = v38
								}
							}
						}
					} else {
						v95 = int32(1)
						v97 = int64(0) - v16
						if base.Ui64(int64(1000000000)) <= base.Ui64(v97) {
							v103 = v95
							v104 = v97
							for {
								v111 = base.I64_div_u_s(v104, int64(1000000000))
								v113 = v103 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v104) {
									v103 = v113
									v104 = v111
									continue
								} else {
									break
								}
								break
							}
							v119 = v113
							v120 = v111
						} else {
							v119 = v95
							v120 = v97
						}
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v126 < v119 {
							v129 = v126
							v130 = int32(2)
						} else {
							v129 = v119
							v130 = v17
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v133 = int32(9)
						v136 = v129*v133 - v133
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v136
						if v120 != int64(0) {
							v142 = v136
							v144 = v120
							for {
								v151 = v142 + int32(1)
								v155 = base.I64_div_u_s(v144, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v144) {
									v142 = v151
									v144 = v155
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v151
						} else {
						}
						if v129 == int32(0) {
							v354 = v130
						} else {
							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v172 = v169 + v129<<(uint(int32(2))%32)
							if v129&int32(1) != 0 {
								v176 = v172 - int32(4)
								v178 = base.I64_div_u_s(v97, int64(1000000000))
								v181 = v178*int64(3294967296) - v16
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = uint32(v181)
								v185 = v176
								v186 = v178
								v187 = v129 - int32(1)
							} else {
								v185 = v172
								v186 = v97
								v187 = v129
							}
							if v129 == int32(1) {
								v354 = v130
							} else {
								v194 = v185 - int32(8)
								v197 = v186
								v198 = v187
								for {
									v203 = base.I64_div_u_s(v197, int64(1000000000))
									v205 = base.I64_div_u_s(v197, int64(1000000000000000000))
									v206 = int64(3294967296)
									v208 = v203 + v205*v206
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = uint32(v208)
									v214 = v203*v206 + v197
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(4))), 0, 4))) = uint32(v214)
									v219 = v198 - int32(2)
									if v219 != 0 {
										v194 = v194 - int32(8)
										v197 = v205
										v198 = v219
										continue
									} else {
										break
									}
									break
								}
								v354 = v130
							}
						}
						v393 = v354
					}
				} else {
					if v16 == int64(0) {
						v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v358 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v358
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v358)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
						v393 = v358
					} else {
						v222 = int32(1)
						if base.Ui64(int64(1000000000)) <= base.Ui64(v16) {
							v228 = v222
							v229 = v16
							for {
								v236 = base.I64_div_u_s(v229, int64(1000000000))
								v238 = v228 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v229) {
									v228 = v238
									v229 = v236
									continue
								} else {
									break
								}
								break
							}
							v244 = v238
							v245 = v236
						} else {
							v244 = v222
							v245 = v16
						}
						v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v251 < v244 {
							v254 = v251
							v255 = int32(2)
						} else {
							v254 = v244
							v255 = v17
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v258 = int32(9)
						v261 = v254*v258 - v258
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v261
						if v245 != int64(0) {
							v267 = v261
							v269 = v245
							for {
								v276 = v267 + int32(1)
								v280 = base.I64_div_u_s(v269, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v269) {
									v267 = v276
									v269 = v280
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v276
						} else {
						}
						if v254 == int32(0) {
							v354 = v255
						} else {
							v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v297 = v294 + v254<<(uint(int32(2))%32)
							if v254&int32(1) == int32(0) {
								v312 = v297
								v313 = v16
								v314 = v254
							} else {
								v303 = v297 - int32(4)
								v305 = base.I64_div_u_s(v16, int64(1000000000))
								v308 = v305*int64(3294967296) + v16
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = uint32(v308)
								v312 = v303
								v313 = v305
								v314 = v254 - int32(1)
							}
							if v254 == int32(1) {
								v354 = v255
							} else {
								v321 = v312 - int32(8)
								v323 = v313
								v325 = v314
								for {
									v330 = base.I64_div_u_s(v323, int64(1000000000))
									v332 = base.I64_div_u_s(v323, int64(1000000000000000000))
									v333 = int64(3294967296)
									v335 = v330 + v332*v333
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = uint32(v335)
									v341 = v330*v333 + v323
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 4))) = uint32(v341)
									v346 = v325 - int32(2)
									if v346 != 0 {
										v321 = v321 - int32(8)
										v323 = v332
										v325 = v346
										continue
									} else {
										break
									}
									break
								}
								v354 = v255
							}
						}
						v393 = v354
					}
				}
				if v393&int32(30) != 0 {
					v398 = F__Z25decimal_operation_resultsiPKcS0_(m, v393, int32(8953159), int32(8763149))
					mBase = m.M
					v399 = m.ExcPending
					if v399 != 0 {
						return int32(0)
					} else {
						return l1
					}
				} else {
					return l1
				}
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 864, 4)))
				m.T0[v13].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
					v17 = int32(0)
					v26 = int64(base.Ui64(v16) >> (uint(int64(63)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v26)
					if v16 < int64(0) {
						if v16 == int64(-9223372036854775807-1) {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v33 <= int32(2) {
								v37 = v33
								v38 = int32(2)
							} else {
								v37 = int32(3)
								v38 = v17
							}
							v39 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v39
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v37*int32(9) - int32(8)
							if v37 == v39 {
								v354 = v38
								v393 = v354
							} else {
								v49 = v37 << (uint(int32(2)) % 32)
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								if v37 == int32(1) {
									v367 = v50 + v49
									v370 = int64(-9223372036854775807 - 1)
									v378 = base.I64_div_u_s(v370, int64(1000000000))
									v381 = v378*int64(3294967296) + v370
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
									v393 = v38
								} else {
									v65 = v50 + v49 - int32(8)
									v68 = int64(-9223372036854775807 - 1)
									v69 = v37 & int32(-2)
									for {
										v74 = base.I64_div_u_s(v68, int64(1000000000000000000))
										v75 = int64(3294967296)
										v78 = base.I64_div_u_s(v68, int64(1000000000))
										v79 = v74*v75 + v78
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = uint32(v79)
										v85 = v68 + v78*v75
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4))) = uint32(v85)
										v88 = v65 - int32(8)
										v90 = v69 - int32(2)
										if v90 != 0 {
											v65 = v88
											v68 = v74
											v69 = v90
											continue
										} else {
											break
										}
										break
									}
									if v37&int32(1) == int32(0) {
										v354 = v38
										v393 = v354
									} else {
										v367 = v88 + int32(8)
										v370 = v74
										v378 = base.I64_div_u_s(v370, int64(1000000000))
										v381 = v378*int64(3294967296) + v370
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367-int32(4))), 0, 4))) = uint32(v381)
										v393 = v38
									}
								}
							}
						} else {
							v95 = int32(1)
							v97 = int64(0) - v16
							if base.Ui64(int64(1000000000)) <= base.Ui64(v97) {
								v103 = v95
								v104 = v97
								for {
									v111 = base.I64_div_u_s(v104, int64(1000000000))
									v113 = v103 + int32(1)
									if base.Ui64(int64(999999999999999999)) < base.Ui64(v104) {
										v103 = v113
										v104 = v111
										continue
									} else {
										break
									}
									break
								}
								v119 = v113
								v120 = v111
							} else {
								v119 = v95
								v120 = v97
							}
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v126 < v119 {
								v129 = v126
								v130 = int32(2)
							} else {
								v129 = v119
								v130 = v17
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
							v133 = int32(9)
							v136 = v129*v133 - v133
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v136
							if v120 != int64(0) {
								v142 = v136
								v144 = v120
								for {
									v151 = v142 + int32(1)
									v155 = base.I64_div_u_s(v144, int64(10))
									if base.Ui64(int64(9)) < base.Ui64(v144) {
										v142 = v151
										v144 = v155
										continue
									} else {
										break
									}
									break
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v151
							} else {
							}
							if v129 == int32(0) {
								v354 = v130
							} else {
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v172 = v169 + v129<<(uint(int32(2))%32)
								if v129&int32(1) != 0 {
									v176 = v172 - int32(4)
									v178 = base.I64_div_u_s(v97, int64(1000000000))
									v181 = v178*int64(3294967296) - v16
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = uint32(v181)
									v185 = v176
									v186 = v178
									v187 = v129 - int32(1)
								} else {
									v185 = v172
									v186 = v97
									v187 = v129
								}
								if v129 == int32(1) {
									v354 = v130
								} else {
									v194 = v185 - int32(8)
									v197 = v186
									v198 = v187
									for {
										v203 = base.I64_div_u_s(v197, int64(1000000000))
										v205 = base.I64_div_u_s(v197, int64(1000000000000000000))
										v206 = int64(3294967296)
										v208 = v203 + v205*v206
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = uint32(v208)
										v214 = v203*v206 + v197
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+int32(4))), 0, 4))) = uint32(v214)
										v219 = v198 - int32(2)
										if v219 != 0 {
											v194 = v194 - int32(8)
											v197 = v205
											v198 = v219
											continue
										} else {
											break
										}
										break
									}
									v354 = v130
								}
							}
							v393 = v354
						}
					} else {
						if v16 == int64(0) {
							v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v358 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v358
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v358)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
							v393 = v358
						} else {
							v222 = int32(1)
							if base.Ui64(int64(1000000000)) <= base.Ui64(v16) {
								v228 = v222
								v229 = v16
								for {
									v236 = base.I64_div_u_s(v229, int64(1000000000))
									v238 = v228 + int32(1)
									if base.Ui64(int64(999999999999999999)) < base.Ui64(v229) {
										v228 = v238
										v229 = v236
										continue
									} else {
										break
									}
									break
								}
								v244 = v238
								v245 = v236
							} else {
								v244 = v222
								v245 = v16
							}
							v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v251 < v244 {
								v254 = v251
								v255 = int32(2)
							} else {
								v254 = v244
								v255 = v17
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
							v258 = int32(9)
							v261 = v254*v258 - v258
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v261
							if v245 != int64(0) {
								v267 = v261
								v269 = v245
								for {
									v276 = v267 + int32(1)
									v280 = base.I64_div_u_s(v269, int64(10))
									if base.Ui64(int64(9)) < base.Ui64(v269) {
										v267 = v276
										v269 = v280
										continue
									} else {
										break
									}
									break
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v276
							} else {
							}
							if v254 == int32(0) {
								v354 = v255
							} else {
								v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v297 = v294 + v254<<(uint(int32(2))%32)
								if v254&int32(1) == int32(0) {
									v312 = v297
									v313 = v16
									v314 = v254
								} else {
									v303 = v297 - int32(4)
									v305 = base.I64_div_u_s(v16, int64(1000000000))
									v308 = v305*int64(3294967296) + v16
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = uint32(v308)
									v312 = v303
									v313 = v305
									v314 = v254 - int32(1)
								}
								if v254 == int32(1) {
									v354 = v255
								} else {
									v321 = v312 - int32(8)
									v323 = v313
									v325 = v314
									for {
										v330 = base.I64_div_u_s(v323, int64(1000000000))
										v332 = base.I64_div_u_s(v323, int64(1000000000000000000))
										v333 = int64(3294967296)
										v335 = v330 + v332*v333
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))) = uint32(v335)
										v341 = v330*v333 + v323
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 4))) = uint32(v341)
										v346 = v325 - int32(2)
										if v346 != 0 {
											v321 = v321 - int32(8)
											v323 = v332
											v325 = v346
											continue
										} else {
											break
										}
										break
									}
									v354 = v255
								}
							}
							v393 = v354
						}
					}
					if v393&int32(30) != 0 {
						v398 = F__Z25decimal_operation_resultsiPKcS0_(m, v393, int32(8953159), int32(8763149))
						mBase = m.M
						v399 = m.ExcPending
						if v399 != 0 {
							return int32(0)
						} else {
							return l1
						}
					} else {
						return l1
					}
				}
			}
		}
	}
}
func F__ZN21Item_exists_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v6 = F__ZN6String6appendEPKcm(m, l1, int32(8461091), int32(6))
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		F__ZN14Item_subselect5printEP6String15enum_query_type(m, l0, l1, l2)
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN21Item_exists_subselect7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v2 != 0 {
		v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
		return v17
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 872, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int64(0)
		} else {
			if v5 == int32(0) {
				v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
				return v17
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 864, 4)))
				m.T0[v12].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int64(0)
				} else {
					return int64(0)
				}
			}
		}
	}
}
func F__ZN21Item_exists_subselect7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v3 != 0 {
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
		v19 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v16, int32(1), int32(18521900))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return l1
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 872, 4)))
		v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 == int32(0) {
				v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
				v19 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v16, int32(1), int32(18521900))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					return l1
				}
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 864, 4)))
				m.T0[v13].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
					v19 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v16, int32(1), int32(18521900))
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						return l1
					}
				}
			}
		}
	}
}
func F__ZN21Item_exists_subselect9under_notEP13Item_func_not(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l1
	return
}
func F__ZN21Item_func_additive_op16result_precisionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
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
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 264, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v11, v8)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 264, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v21, v18)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					if base.Ui32(v15) <= base.Ui32(v25) {
						v31 = int32(4)
					} else {
						v31 = int32(0)
					}
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v31)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, v36, v33)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v40)
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
							v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v44)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 92, 4)))
								v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v50)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 264, 4)))
									v57 = m.T0[v56].(func(*base.Module, int32, int32) int32)(m, v53, v50)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v60)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 92, 4)))
											v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												return
											} else {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
												v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 264, 4)))
												v73 = m.T0[v72].(func(*base.Module, int32, int32) int32)(m, v69, v66)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													return
												} else {
													v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
													v76 = v47 - v57
													v77 = v63 - v73
													if v77 < v76 {
														v79 = v76
													} else {
														v79 = v77
													}
													v81 = int32(1)
													v82 = v75 + v79 + v81
													v83 = int32(0)
													v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
													v89 = int32(65535)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v82 + base.B2i32(v75 != v83) + (v86^v81)&base.B2i32(v82&v89 != v83)) & v89
													return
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
func F__ZN21Item_func_aes_decrypt18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v9 = v7 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
	return int32(0)
}
func F__ZN21Item_func_json_existsD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16719060)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16718160)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZN21Item_func_json_insert7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v760 int32
	_ = v760
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v808 int32
	_ = v808
	var v816 int32
	_ = v816
	var v831 int32
	_ = v831
	var v836 int32
	_ = v836
	v20 = m.G0
	v22 = v20 - int32(48)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v27 = l0 + int32(140)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 164, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v25, v27)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v38)
	if v38 == v34 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v836 + int32(48)
	return v831
L4:
	;
	v42 = m.G1
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(372))), 0, 4)))
	goto L7
L5:
	;
	v816 = v22
	goto L6
L6:
	;
	v831 = int32(0)
	v836 = v816
	goto L3
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v46
	v50 = v22 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v46
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 104, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))) = v55
	goto L8
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v57) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v808 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v808)
	v816 = v22
	goto L6
L10:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 4, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 860, 4)))
	m.T0[v779].(func(*base.Module, int32, int32))(m, v22+int32(40), l0)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L1
	} else {
		goto L220
	}
L11:
	;
	v61 = l0 + int32(164)
	v67 = l0 + int32(192)
	v70 = l1
	v73 = v30
	v81 = int32(0)
	v82 = int32(1)
	goto L14
L12:
	;
	v705 = l1
	v708 = v30
	goto L13
L13:
	;
	v724 = l0 + int32(192)
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	v729 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4))) = v729
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 20, 4))) = v725
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 104, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4))) = v726 + v727
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 24, 4))) = v733
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 32, 4))) = v729
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 96, 4))) = v729
	goto L217
L14:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v91 = v88 + v81*int32(80)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 73, 1))))
	if v92 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v705 = v680
	v708 = v683
	goto L13
L16:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v82<<(uint(int32(2))%32))), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 148, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32) int32)(m, v99, v100+v81*int32(24))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v150 = v82 << (uint(int32(2)) % 32)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v151)), 0, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 74, 1))))
	if v154 != 0 {
		goto L9
	} else {
		goto L35
	}
L19:
	;
	if v106 == int32(0) {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v111 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 72, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 73, 1))) = uint8(v140)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 60, 4))) = v142 - int32(1)
	goto L18
L22:
	;
	v113 = v111
	goto L24
L23:
	;
	v113 = int32(18486768)
	goto L24
L24:
	;
	if v110 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v114 = v110
	goto L27
L26:
	;
	v114 = v113
	goto L27
L27:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	v118 = F_json_path_setup(m, v91, v114, v115, v115+v116)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v118 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 68, 1))))
	if v122&int32(44) == int32(0) {
		goto L21
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 860, 4)))
	m.T0[v133].(func(*base.Module, int32, int32))(m, v22+int32(40), l0)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4))) = int32(1)
	goto L31
L33:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v129, v91, v136, v82, int32(1))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	goto L9
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v159 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = v155
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v156 + v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4))) = v163
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4))) = v159
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = v45 + int32(10404)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 60, 4)))
	if v178 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v701 = v82 + int32(2)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v701) < base.Ui32(v702) {
		v70 = v680
		v73 = v683
		v81 = v81 + int32(1)
		v82 = v701
		goto L14
	} else {
		goto L216
	}
L38:
	;
	v676 = base.B2i32(v70 == v27)
	if v70 == v27 {
		goto L210
	} else {
		goto L211
	}
L39:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 189, 1))))
	if v563 != int32(1) {
		goto L176
	} else {
		goto L177
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 76, 4))) = v91 + int32(28)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v184
	v188 = F_json_find_path(m, v67, v91, v22+int32(36), l0+int32(296))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	if v188 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v190 == int32(0) {
		v680 = v70
		v683 = v73
		goto L37
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v193 = F_json_read_value(m, v67)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L46
	}
L45:
	;
	v760 = v73
	goto L10
L46:
	;
	if v193 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L47
	}
L47:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 32, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 60, 4)))
	v198 = int32(20)
	v200 = v196 + v197*v198
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v198)), 0, 1))))
	if v203&int32(2) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	if v195 != int32(2) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	if v195 != int32(1) {
		goto L136
	} else {
		goto L137
	}
L51:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v209 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(32))), 0, 4)))
	if v316 < int32(0) {
		goto L102
	} else {
		goto L103
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(0)
	v232 = v70 + int32(4)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v234 = v208 - v233
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	if base.Ui32(v235) <= base.Ui32(v234) {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(32))), 0, 4)))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 189, 1))))
	if v217 == int32(1) {
		v228 = base.B2i32(v214 <= int32(0))
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(32))), 0, 4)))
	if v225 != 0 {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	if v214 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v680 = v70
	v683 = v73
	goto L37
L60:
	;
	goto L61
L61:
	;
	v228 = int32(0)
	goto L54
L62:
	;
	v680 = v70
	v683 = v73
	goto L37
L63:
	;
	goto L64
L64:
	;
	v228 = int32(1)
	goto L54
L65:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if base.Ui32(v237) <= base.Ui32(int32(4095)) {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v252 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+v234)), 0, 1))) = uint8(v252)
	if v208 == v233 {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v243 = v237<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v243
	v245 = v243
	goto L70
L69:
	;
	v245 = v237
	goto L70
L70:
	;
	v247 = F__ZN13Binary_string11realloc_rawEm(m, v232, v234+v245)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	if v247 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L72
	}
L72:
	;
	goto L67
L73:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v261 + v234
	if v228 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	if v234 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	base.MemoryCopy(m, v257+v258, v233, v234)
	goto L73
L76:
	;
	v266 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 1))) = uint8(v266)
	v271 = F__ZN6String6appendEPKcm(m, v70, v22+int32(40), int32(1))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L1
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if v273 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	if v271 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	v277 = F_json_skip_to_level(m, v67, v276)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L1
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	if v228 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	if v277 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L85
	}
L85:
	;
	goto L83
L86:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v283 = F__ZL13append_simpleP6StringPKcm(m, v70, v208, v281-v208)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L1
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v150+int32(4))), 0, 4)))
	v294 = F__ZL17append_json_valueP6StringP4ItemS0_(m, v70, v293, v61)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L1
	} else {
		goto L93
	}
L89:
	;
	if v283 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L90
	}
L90:
	;
	v287 = F__ZN6String6appendEPKcm(m, v70, int32(8930938), int32(2))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L1
	} else {
		goto L91
	}
L91:
	;
	if v287 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L92
	}
L92:
	;
	goto L88
L93:
	;
	if v294 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L94
	}
L94:
	;
	if v228 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v298 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 1))) = uint8(v298)
	v303 = F__ZN6String6appendEPKcm(m, v70, v22+int32(40), int32(1))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L1
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v310 = F__ZL13append_simpleP6StringPKcm(m, v70, v305, v306+v307-v305)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L1
	} else {
		goto L100
	}
L98:
	;
	if v303 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	if v310 == int32(0) {
		goto L38
	} else {
		goto L101
	}
L101:
	;
	v760 = v73
	goto L10
L102:
	;
	v321 = F_json_skip_array_and_count(m, v67, v22+int32(40))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L1
	} else {
		goto L105
	}
L103:
	;
	v325 = v316
	goto L104
L104:
	;
	v326 = int32(0)
	v327 = F_json_scan_next(m, v67)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L1
	} else {
		goto L107
	}
L105:
	;
	if v321 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L106
	}
L106:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	v325 = v323 + v316
	goto L104
L107:
	;
	if v327 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v332 = v326
	goto L111
L109:
	;
	v365 = v326
	goto L110
L110:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v383 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L121
	}
L111:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	switch v350 {
	case 0:
		goto L115
	default:
		v356 = v332
		goto L114
	case 5:
		v361 = v332
		goto L113
	}
L112:
	;
	v365 = base.B2i32(int32(0) < v361)
	goto L110
L113:
	;
	goto L112
L114:
	;
	v357 = F_json_scan_next(m, v67)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L1
	} else {
		goto L119
	}
L115:
	;
	if v332 == v325 {
		goto L39
	} else {
		goto L116
	}
L116:
	;
	v352 = F_json_skip_key(m, v67)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	if v352 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L118
	}
L118:
	;
	v356 = v332 + int32(1)
	goto L114
L119:
	;
	if v357 == int32(0) {
		v332 = v356
		goto L111
	} else {
		goto L120
	}
L120:
	;
	v361 = v356
	goto L113
L121:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v384 != int32(1) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v680 = v70
	v683 = v73
	goto L37
L123:
	;
	goto L124
L124:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(0)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v392 = v388 - v387
	v394 = F__ZL13append_simpleP6StringPKcm(m, v70, v391, v392-v391)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L1
	} else {
		goto L125
	}
L125:
	;
	if v394 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L126
	}
L126:
	;
	if v365 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v398 = F__ZN6String6appendEPKcm(m, v70, int32(8930938), int32(2))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L1
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v150+int32(4))), 0, 4)))
	v405 = F__ZL17append_json_valueP6StringP4ItemS0_(m, v70, v404, v61)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L1
	} else {
		goto L132
	}
L130:
	;
	if v398 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	if v405 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L133
	}
L133:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v411 = F__ZL13append_simpleP6StringPKcm(m, v70, v392, v407+v408-v392)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L1
	} else {
		goto L134
	}
L134:
	;
	if v411 == int32(0) {
		goto L38
	} else {
		goto L135
	}
L135:
	;
	v760 = v73
	goto L10
L136:
	;
	v680 = v70
	v683 = v73
	goto L37
L137:
	;
	goto L138
L138:
	;
	v418 = F_json_scan_next(m, v67)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L1
	} else {
		goto L139
	}
L139:
	;
	if v418 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v428 = int32(0)
	goto L143
L141:
	;
	v474 = int32(1)
	goto L142
L142:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v490 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L155
	}
L143:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	switch v444 - int32(1) {
	case 0:
		goto L147
	default:
		v463 = v428
		goto L146
	case 2:
		v468 = v428
		goto L145
	}
L144:
	;
	v474 = base.B2i32(v468 == int32(0))
	goto L142
L145:
	;
	goto L144
L146:
	;
	v464 = F_json_scan_next(m, v67)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L1
	} else {
		goto L153
	}
L147:
	;
	v448 = v22 + int32(8)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(24))), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4))) = v449
	goto L148
L148:
	;
	v457 = F_json_key_matches(m, v67, v22+int32(8))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L1
	} else {
		goto L149
	}
L149:
	;
	if v457 != 0 {
		goto L39
	} else {
		goto L150
	}
L150:
	;
	v459 = F_json_skip_key(m, v67)
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L1
	} else {
		goto L151
	}
L151:
	;
	if v459 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L152
	}
L152:
	;
	v463 = v428 + int32(1)
	goto L146
L153:
	;
	if v464 == int32(0) {
		v428 = v463
		goto L143
	} else {
		goto L154
	}
L154:
	;
	v468 = v463
	goto L145
L155:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v491 != int32(1) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v680 = v70
	v683 = v73
	goto L37
L157:
	;
	goto L158
L158:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = int32(0)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v499 = v495 - v494
	v501 = F__ZL13append_simpleP6StringPKcm(m, v70, v498, v499-v498)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L1
	} else {
		goto L159
	}
L159:
	;
	if v501 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L160
	}
L160:
	;
	if v474 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v507 = F__ZN6String6appendEPKcm(m, v70, int32(8930938), int32(2))
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L1
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v509 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 1))) = uint8(v509)
	v514 = F__ZN6String6appendEPKcm(m, v70, v22+int32(40), int32(1))
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L1
	} else {
		goto L166
	}
L164:
	;
	if v507 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L165
	}
L165:
	;
	goto L163
L166:
	;
	if v514 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L167
	}
L167:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(24))), 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(28))), 0, 4)))
	v523 = F__ZL13append_simpleP6StringPKcm(m, v70, v518, v521-v518)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L1
	} else {
		goto L168
	}
L168:
	;
	if v523 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L169
	}
L169:
	;
	v527 = F__ZN6String6appendEPKcm(m, v70, int32(8809480), int32(2))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L1
	} else {
		goto L170
	}
L170:
	;
	if v527 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L171
	}
L171:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+v150+int32(4))), 0, 4)))
	v534 = F__ZL17append_json_valueP6StringP4ItemS0_(m, v70, v533, v61)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L1
	} else {
		goto L172
	}
L172:
	;
	if v534 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L173
	}
L173:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v540 = F__ZL13append_simpleP6StringPKcm(m, v70, v499, v536+v537-v499)
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L1
	} else {
		goto L174
	}
L174:
	;
	if v540 == int32(0) {
		goto L38
	} else {
		goto L175
	}
L175:
	;
	v760 = v73
	goto L10
L176:
	;
	v680 = v70
	v683 = v73
	goto L37
L177:
	;
	goto L178
L178:
	;
	v566 = F_json_read_value(m, v67)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L1
	} else {
		goto L179
	}
L179:
	;
	if v566 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L180
	}
L180:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v569 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v569
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if v572 <= int32(2) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	v576 = F_json_skip_to_level(m, v67, v575)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L1
	} else {
		goto L184
	}
L182:
	;
	v579 = v569
	goto L183
L183:
	;
	v581 = v70 + int32(4)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v583 = v568 - v582
	v584 = v583 + v579
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	if base.Ui32(v585) <= base.Ui32(v584) {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	if v576 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L185
	}
L185:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v579 = v578
	goto L183
L186:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if base.Ui32(v587) <= base.Ui32(int32(4095)) {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	goto L188
L188:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	v602 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+v584)), 0, 1))) = uint8(v602)
	if v568 == v582 {
		goto L194
	} else {
		goto L195
	}
L189:
	;
	v593 = v587<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v593
	v595 = v593
	goto L191
L190:
	;
	v595 = v587
	goto L191
L191:
	;
	v597 = F__ZN13Binary_string11realloc_rawEm(m, v581, v584+v595)
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L1
	} else {
		goto L192
	}
L192:
	;
	if v597 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L193
	}
L193:
	;
	goto L188
L194:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v611 + v583
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+v150+int32(4))), 0, 4)))
	v619 = F__ZL17append_json_valueP6StringP4ItemS0_(m, v70, v618, v61)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L1
	} else {
		goto L197
	}
L195:
	;
	if v583 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	base.MemoryCopy(m, v607+v608, v582, v583)
	goto L194
L197:
	;
	if v619 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L198
	}
L198:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	v623 = v621 + v622
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v625 = v623 - v624
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v627 = v625 + v626
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	if base.Ui32(v628) <= base.Ui32(v627) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if base.Ui32(v630) <= base.Ui32(int32(4095)) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	v645 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643+v627)), 0, 1))) = uint8(v645)
	if v624 == v623 {
		goto L207
	} else {
		goto L208
	}
L202:
	;
	v636 = v630<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v636
	v638 = v636
	goto L204
L203:
	;
	v638 = v630
	goto L204
L204:
	;
	v640 = F__ZN13Binary_string11realloc_rawEm(m, v581, v627+v638)
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L1
	} else {
		goto L205
	}
L205:
	;
	if v640 != 0 {
		v760 = v73
		goto L10
	} else {
		goto L206
	}
L206:
	;
	goto L201
L207:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v654 + v625
	goto L38
L208:
	;
	if v625 == int32(0) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	base.MemoryCopy(m, v650+v651, v624, v625)
	goto L207
L210:
	;
	v677 = v73
	goto L212
L211:
	;
	v677 = v27
	goto L212
L212:
	;
	if v70 == v27 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v678 = v27
	goto L215
L214:
	;
	v678 = v70
	goto L215
L215:
	;
	v680 = v677
	v683 = v678
	goto L37
L216:
	;
	goto L15
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = v45 + int32(10404)
	v752 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v724, v705, int32(2), int32(4))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L1
	} else {
		goto L218
	}
L218:
	;
	if v752 == int32(0) {
		v831 = v705
		v836 = v22
		goto L3
	} else {
		goto L219
	}
L219:
	;
	v760 = v708
	goto L10
L220:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v775, l0+int32(192), v784, int32(0), int32(1))
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L1
	} else {
		goto L221
	}
L221:
	;
	goto L9
}
func F__ZN21Item_func_json_insertD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN21Item_func_json_insertD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN21Item_func_json_remove7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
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
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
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
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v24 = l0 + int32(140)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 164, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v22, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v31
	v33 = int32(1)
	if v27 == v31 {
		v510 = v3
		v511 = v33
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v511)
	m.G0 = v19 + int32(48)
	return v510
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	if v38 != 0 {
		v510 = v3
		v511 = v33
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
	goto L6
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43
	v46 = v19 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v43
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v51
	goto L7
L7:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v53) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 4, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 860, 4)))
	m.T0[v495].(func(*base.Module, int32, int32))(m, v19+int32(40), l0)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L1
	} else {
		goto L125
	}
L9:
	;
	v61 = l0 + int32(164)
	v64 = l1
	v68 = v27
	v72 = int32(1)
	v73 = v3
	goto L12
L10:
	;
	v428 = l1
	v432 = v27
	goto L11
L11:
	;
	v444 = l0 + int32(164)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4)))
	v449 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 20, 4))) = v445
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 104, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v446 + v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 24, 4))) = v453
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 32, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 96, 4))) = v449
	goto L122
L12:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v82 = v79 + v73*int32(80)
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 73, 1))))
	if v83 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v428 = v406
	v432 = v410
	goto L11
L14:
	;
	v86 = int32(0)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v72<<(uint(int32(2))%32))), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 148, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32) int32)(m, v91, v92+v73*int32(24))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v72<<(uint(int32(2))%32))), 0, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 74, 1))))
	if v165 != 0 {
		goto L40
	} else {
		goto L41
	}
L17:
	;
	if v98 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v510 = v86
	v511 = int32(1)
	goto L3
L19:
	;
	goto L20
L20:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v104 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 60, 4))) = v134 - int32(1)
	if v134 <= int32(0) {
		goto L35
	} else {
		goto L36
	}
L22:
	;
	v106 = v104
	goto L24
L23:
	;
	v106 = int32(18486768)
	goto L24
L24:
	;
	if v103 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v107 = v103
	goto L27
L26:
	;
	v107 = v106
	goto L27
L27:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
	v111 = F_json_path_setup(m, v82, v107, v108, v108+v109)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v111 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 68, 1))))
	if v115&int32(44) == int32(0) {
		goto L21
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 860, 4)))
	m.T0[v126].(func(*base.Module, int32, int32))(m, v19+int32(40), l0)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L1
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = int32(1)
	goto L31
L33:
	;
	v129 = int32(1)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v122, v82, v130, v72, v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v510 = v86
	v511 = v129
	goto L3
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = int32(3)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 860, 4)))
	m.T0[v146].(func(*base.Module, int32, int32))(m, v19+int32(40), l0)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 72, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 73, 1))) = uint8(v154)
	goto L16
L38:
	;
	v149 = int32(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v142, v82, v150, v72, v149)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v510 = v86
	v511 = v149
	goto L3
L40:
	;
	v510 = int32(0)
	v511 = int32(1)
	goto L3
L41:
	;
	goto L42
L42:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v172 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4))) = v168
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 104, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v169 + v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))) = v176
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 96, 4))) = v172
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v42 + int32(10404)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 76, 4))) = v82 + int32(28)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v194
	v198 = F_json_find_path(m, v61, v82, v19+int32(36), l0+int32(268))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L1
	} else {
		goto L45
	}
L44:
	;
	v421 = int32(1)
	v424 = v72 + v421
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v424) < base.Ui32(v425) {
		v64 = v406
		v68 = v410
		v72 = v424
		v73 = v73 + v421
		goto L12
	} else {
		goto L121
	}
L45:
	;
	if v198 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v200 == int32(0) {
		v406 = v64
		v410 = v68
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v203 = F_json_read_value(m, v61)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	v480 = v68
	goto L8
L50:
	;
	if v203 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L51
	}
L51:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 32, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 60, 4)))
	v208 = int32(20)
	v210 = v206 + v207*v208
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v208)), 0, 1))))
	if v213&int32(2) != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v371 = F_json_skip_key(m, v61)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L1
	} else {
		goto L99
	}
L53:
	;
	if v205 != int32(2) {
		v406 = v64
		v410 = v68
		goto L44
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v205 != int32(1) {
		v406 = v64
		v410 = v68
		goto L44
	} else {
		goto L80
	}
L56:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(32))), 0, 4)))
	if v220 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v225 = F_json_skip_array_and_count(m, v61, v19+int32(40))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L60
	}
L58:
	;
	v229 = v220
	goto L59
L59:
	;
	v230 = F_json_scan_next(m, v61)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L1
	} else {
		goto L65
	}
L60:
	;
	if v225 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L61
	}
L61:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v229 = v227 + v220
	goto L59
L62:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v357 = v229
	v361 = v280 - v279
	goto L52
L63:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v279 = v278
	goto L62
L64:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v277 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L79
	}
L65:
	;
	if v230 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v236 = int32(0)
	goto L67
L67:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	switch v249 {
	case 0:
		goto L70
	default:
		v256 = v236
		goto L69
	case 5:
		goto L64
	}
L68:
	;
	goto L64
L69:
	;
	v257 = F_json_scan_next(m, v61)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L1
	} else {
		goto L77
	}
L70:
	;
	if v229 == v236 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	if v229 != 0 {
		goto L63
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v252 = F_json_skip_key(m, v61)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L1
	} else {
		goto L75
	}
L74:
	;
	v279 = int32(0)
	goto L62
L75:
	;
	if v252 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L76
	}
L76:
	;
	v256 = v236 + int32(1)
	goto L69
L77:
	;
	if v257 == int32(0) {
		v236 = v256
		goto L67
	} else {
		goto L78
	}
L78:
	;
	goto L68
L79:
	;
	v406 = v64
	v410 = v68
	goto L44
L80:
	;
	v284 = F_json_scan_next(m, v61)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L1
	} else {
		goto L82
	}
L81:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v354 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L98
	}
L82:
	;
	if v284 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v286 = int32(0)
	v292 = v286
	v296 = v286
	goto L84
L84:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	switch v306 - int32(1) {
	case 0:
		goto L87
	default:
		v332 = v292
		v333 = v296
		goto L86
	case 2:
		goto L81
	}
L85:
	;
	goto L81
L86:
	;
	v334 = F_json_scan_next(m, v61)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L1
	} else {
		goto L96
	}
L87:
	;
	if v292 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v314 = v311 - v312
	goto L90
L89:
	;
	v314 = v296
	goto L90
L90:
	;
	v316 = v19 + int32(8)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(24))), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4))) = v320
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v317
	goto L91
L91:
	;
	v325 = F_json_key_matches(m, v61, v19+int32(8))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L1
	} else {
		goto L92
	}
L92:
	;
	if v325 != 0 {
		v357 = v292
		v361 = v314
		goto L52
	} else {
		goto L93
	}
L93:
	;
	v327 = F_json_skip_key(m, v61)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L1
	} else {
		goto L94
	}
L94:
	;
	if v327 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L95
	}
L95:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v332 = v292 + int32(1)
	v333 = v331
	goto L86
L96:
	;
	if v334 == int32(0) {
		v292 = v332
		v296 = v333
		goto L84
	} else {
		goto L97
	}
L97:
	;
	goto L85
L98:
	;
	v406 = v64
	v410 = v68
	goto L44
L99:
	;
	if v371 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L100
	}
L100:
	;
	v373 = F_json_scan_next(m, v61)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	if v373 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L102
	}
L102:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v376|v357 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v380 = v375 - v378
	goto L105
L104:
	;
	v380 = v375
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = int32(0)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v385 = F__ZL13append_simpleP6StringPKcm(m, v64, v383, v361-v383)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L1
	} else {
		goto L106
	}
L106:
	;
	if v385 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L107
	}
L107:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v387 != int32(1) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
	v400 = F__ZL13append_simpleP6StringPKcm(m, v64, v380, v396+v397-v380)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L1
	} else {
		goto L113
	}
L109:
	;
	if v357 <= int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v394 = F__ZN6String6appendEPKcm(m, v64, int32(8864757), int32(1))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L1
	} else {
		goto L111
	}
L111:
	;
	if v394 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L112
	}
L112:
	;
	goto L108
L113:
	;
	if v400 != 0 {
		v480 = v68
		goto L8
	} else {
		goto L114
	}
L114:
	;
	v402 = base.B2i32(v64 == v24)
	if v64 == v24 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v403 = v68
	goto L117
L116:
	;
	v403 = v24
	goto L117
L117:
	;
	if v64 == v24 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v404 = v24
	goto L120
L119:
	;
	v404 = v64
	goto L120
L120:
	;
	v406 = v403
	v410 = v404
	goto L44
L121:
	;
	goto L13
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v42 + int32(10404)
	v472 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v444, v428, int32(2), int32(4))
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L1
	} else {
		goto L123
	}
L123:
	;
	if v472 != 0 {
		v480 = v432
		goto L8
	} else {
		goto L124
	}
L124:
	;
	v510 = v428
	v511 = int32(0)
	goto L3
L125:
	;
	v498 = int32(1)
	v499 = int32(0)
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v491, l0+int32(164), v502, v499, v498)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v510 = v499
	v511 = v498
	goto L3
}
func F__ZN21Item_func_json_removeD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16736176)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v10 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v13)
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16713492)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F_my_free(m, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v75 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v29 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v38 = v29
	v39 = v29*int32(24) - int32(4)
	goto L13
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v43 = v42 + v39
	v45 = v43 - int32(16)
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v46 == int32(1) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v49)
	goto L18
L16:
	;
	goto L17
L17:
	;
	v60, v60__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v45, int32(0), v60, v60__h)
	v66 = v38 - int32(1)
	if v66 != 0 {
		v38 = v66
		v39 = v39 - int32(24)
		goto L13
	} else {
		goto L23
	}
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	F_my_free(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	goto L14
L24:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v78)
	goto L27
L25:
	;
	goto L26
L26:
	;
	return
L27:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L8
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN21Item_func_lpad_oracle5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l2&int32(8192) != 0 {
		v13 = F__ZN6String6appendEPKcm(m, l1, int32(8642241), int32(11))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			v25 = int32(40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v25)
			v30 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(0), l2)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					v35 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v35)
					v40 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						m.G0 = v7 + int32(16)
						return
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4)))
		m.T0[v18].(func(*base.Module, int32, int32))(m, v7+int32(4), l0)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string(m, l0, l1, v7+int32(4))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v25)
				v30 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(0), l2)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						v35 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v35)
						v40 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN21Item_func_period_diff7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v10 int64
	_ = v10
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
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 132, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int64)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int64(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
			if v22 == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
				if v26 != 0 {
					v86 = int64(0)
				} else {
					v28 = base.I32_wrap_i64(v10)
					if base.Ui32(int32(-999912)) <= base.Ui32(v28-int32(999913)) {
						v34 = int32(100)
						v35 = base.I32_div_u_s(v28, v34)
						if base.Ui32(v28) < base.Ui32(int32(10000)) {
							v45 = v35 + int32(1900)
						} else {
							v45 = v35
						}
						if base.Ui32(v28) < base.Ui32(int32(7000)) {
							v48 = v35 + int32(2000)
						} else {
							v48 = v45
						}
						v55 = v28 - v35*v34 + v48*int32(12) - int32(1)
					} else {
						v55 = int32(0)
					}
					v56 = base.I32_wrap_i64(v18)
					if base.Ui32(int32(-999912)) <= base.Ui32(v56-int32(999913)) {
						v62 = int32(100)
						v63 = base.I32_div_u_s(v56, v62)
						if base.Ui32(v56) < base.Ui32(int32(10000)) {
							v73 = v63 + int32(1900)
						} else {
							v73 = v63
						}
						if base.Ui32(v56) < base.Ui32(int32(7000)) {
							v76 = v63 + int32(2000)
						} else {
							v76 = v73
						}
						v83 = v56 - v63*v62 + v76*int32(12) - int32(1)
					} else {
						v83 = int32(0)
					}
					v86 = base.I64_extend_i32_s(v55 - v83)
				}
				return v86
			} else {
				v88 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
				return int64(0)
			}
		}
	}
}
func F__ZN21Item_func_spatial_relD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16455512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16454604)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v40 == int32(1) {
						v43 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v45)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v40 == int32(1) {
					v43 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v40 == int32(1) {
					v43 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v40 == int32(1) {
				v43 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN21Item_master_gtid_waitD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16416568)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN21Item_sum_percent_rank7cleanupEv(m *base.Module, l0 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v44 int32
	_ = v44
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 != int32(18586424) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__ZN8Item_sum7cleanupEv(m, l0)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L19
	}
L4:
	;
	v10 = v6
	goto L7
L5:
	;
	goto L6
L6:
	;
	if v5 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	m.T0[v16].(func(*base.Module, int32))(m, v13)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if v14 != int32(18586424) {
		v10 = v14
		goto L7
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
	goto L8
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = int32(0)
	goto L3
L16:
	;
	F_dlfree(m, v5)
	mBase = m.M
	goto L15
L17:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v28 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v32 = F_malloc_usable_size(m, v5)
	mBase = m.M
	v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
	goto L16
L19:
	;
	return
}
