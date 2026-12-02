package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8DatetimeC2EP3THDPid11date_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 float64
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v48 int32
	_ = v48
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v14 = v11 + int32(8)
	v16 = v11 + int32(24)
	v19 = base.F64_lt(l3, float64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v19)
	if v19 != 0 {
		v22 = base.F64_neg(l3)
	} else {
		v22 = l3
	}
	v24 = base.F64_gt(v22, float64(9.223372036854776e+18))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 13, 1))) = uint8(v24)
	if v24 != 0 {
		v26 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v26
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(9223372036854775807)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v26
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = base.I64_trunc_sat_f64_u(v22)
		v38 = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(v22, base.F64_floor(v22)), float64(1e+09)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v38
		v40 = int32(1000)
		v41 = base.I32_rem_u_s(v38, v40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v41
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
		v45 = base.I32_div_u_s(v43, v40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v45
	}
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v48&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
		v66 = int32(-2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v66
		v68 = v66
	} else {
		v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
		v60 = F_number_to_datetime_or_date(m, v55, v56, l0, base.I64_extend_i32_u(l4&int32(58720256)), l2)
		mBase = m.M
		if v60 == int64(-1) {
			v66 = int32(-2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v66
			v68 = v66
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v63 != 0 {
				v68 = v63
			} else {
				v66 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v66
				v68 = v66
			}
		}
	}
	v70 = l4 & int32(96)
	if v68 != int32(1) {
		switch int32(base.Ui32(v70)>>(uint(int32(5))%32)) - int32(1) {
		case 0:
			if v68 != int32(1) {
			} else {
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18548192, 4)))
				v105 = base.I32_rem_s(v99, v104)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v99 - v105
			}
			m.G0 = v11 + int32(32)
			return l0
		case 1:
			v108 = v68
			if v108 != int32(1) {
				m.G0 = v11 + int32(32)
				return l0
			} else {
				F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
				mBase = m.M
				v112 = m.ExcPending
				if v112 != 0 {
					return int32(0)
				} else {
					m.G0 = v11 + int32(32)
					return l0
				}
			}
		case 2:
			m.G0 = v11 + int32(32)
			return l0
		default:
			if v68 != int32(1) {
			} else {
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18548192, 4)))
				v94 = base.I32_rem_s(v88, v93)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 - v94
			}
			m.G0 = v11 + int32(32)
			return l0
		}
	} else {
		if v70 != int32(64) {
			switch int32(base.Ui32(v70)>>(uint(int32(5))%32)) - int32(1) {
			case 0:
				if v68 != int32(1) {
				} else {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18548192, 4)))
					v105 = base.I32_rem_s(v99, v104)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v99 - v105
				}
				m.G0 = v11 + int32(32)
				return l0
			case 1:
				v108 = v68
				if v108 != int32(1) {
					m.G0 = v11 + int32(32)
					return l0
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(32)
						return l0
					}
				}
			case 2:
				m.G0 = v11 + int32(32)
				return l0
			default:
				if v68 != int32(1) {
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18548192, 4)))
					v94 = base.I32_rem_s(v88, v93)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 - v94
				}
				m.G0 = v11 + int32(32)
				return l0
			}
		} else {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
			F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim(m, l0, l1, int32(6), l2, v76)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v108 = v81
				if v108 != int32(1) {
					m.G0 = v11 + int32(32)
					return l0
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(32)
						return l0
					}
				}
			}
		}
	}
}
func F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v278 int32
	_ = v278
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = v14 + int32(8)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		v49 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v49
	v57 = int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v59) <= base.Ui32(v58) {
		v121 = v57
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v25 = v18
	goto L3
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34)), 1, 1))))
	if v36&int32(8) == int32(0) {
		v49 = v25
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v49 = v42
	goto L1
L5:
	;
	v42 = v25 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v42
	if v42 != v19 {
		v25 = v42
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	if v121 != 0 {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v61 != int32(95) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v61)), 1, 1))))
	if v67&int32(3) == int32(0) {
		v121 = v57
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v73 = v58 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v73
	if base.Ui32(v59) <= base.Ui32(v73) {
		v106 = v73
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v106 - v113
	v121 = int32(0)
	goto L7
L14:
	;
	v80 = v73
	goto L15
L15:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v87 != int32(95) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v106 = v99
	goto L13
L17:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v87)), 1, 1))))
	if v93&int32(7) == int32(0) {
		v106 = v80
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v99 = v80 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v99
	if base.Ui32(v99) < base.Ui32(v59) {
		v80 = v99
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L16
L22:
	;
	m.G0 = v14 + int32(16)
	return v278
L23:
	;
	F__ZN15Gis_read_stream13set_error_msgEPKc(m, l1, int32(8674430))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v135 = F__ZN8Geometry10find_classEPKcm(m, v133, v134)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L26
	} else {
		goto L28
	}
L26:
	;
	return int32(0)
L27:
	;
	v278 = v5
	goto L22
L28:
	;
	if v135 == int32(0) {
		v278 = v5
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v143 = F__ZN13Binary_string7reserveEmm(m, l2+int32(4), int32(5), int32(512))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	if v143 != 0 {
		v278 = v5
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 20, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v149 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v148 + v149
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v152)), 0, 1))) = uint8(v149)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32) int32)(m, v146)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L26
	} else {
		goto L33
	}
L33:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v161)), 0, 4))) = v163
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v165 + int32(4)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v170) <= base.Ui32(v169) {
		v196 = v169
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(v170) <= base.Ui32(v196) {
		v278 = v5
		goto L22
	} else {
		goto L40
	}
L35:
	;
	v172 = v169
	goto L36
L36:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v185)), 1, 1))))
	if v187&int32(8) == int32(0) {
		v196 = v172
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v196 = v193
	goto L34
L38:
	;
	v193 = v172 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v193
	if v193 != v170 {
		v172 = v193
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if v208 == int32(0) {
		v278 = v5
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v211 = v196
	goto L42
L42:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v224)), 1, 1))))
	if v226&int32(8) != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if base.Ui32(v170) <= base.Ui32(v233) {
		v278 = v5
		goto L22
	} else {
		goto L48
	}
L44:
	;
	v230 = v211 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v230
	if v230 != v170 {
		v211 = v230
		goto L42
	} else {
		goto L47
	}
L45:
	;
	v233 = v211
	goto L46
L46:
	;
	goto L43
L47:
	;
	v233 = v230
	goto L46
L48:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	if v235 == int32(0) {
		v278 = v5
		goto L22
	} else {
		goto L49
	}
L49:
	;
	if v235 == int32(40) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v263 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4))) = v262 + v263
	v278 = v146
	goto L22
L51:
	;
	v241 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(40))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L26
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 16, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32, int32, int32) int32)(m, v146, l1, l2)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L26
	} else {
		goto L64
	}
L54:
	;
	if v241 != 0 {
		v278 = v5
		goto L22
	} else {
		goto L55
	}
L55:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
	v245 = m.T0[v244].(func(*base.Module, int32, int32, int32) int32)(m, v146, l1, l2)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L26
	} else {
		goto L56
	}
L56:
	;
	if v245 != 0 {
		v278 = v5
		goto L22
	} else {
		goto L57
	}
L57:
	;
	v249 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(41))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L26
	} else {
		goto L58
	}
L58:
	;
	if v249 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v251 = int32(0)
	goto L61
L60:
	;
	v251 = v146
	goto L61
L61:
	;
	if v249 != 0 {
		v278 = v251
		goto L22
	} else {
		goto L62
	}
L62:
	;
	if l3 != 0 {
		goto L50
	} else {
		goto L63
	}
L63:
	;
	v278 = v251
	goto L22
L64:
	;
	if v255 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v257 = int32(0)
	goto L67
L66:
	;
	v257 = v146
	goto L67
L67:
	;
	if v255 != 0 {
		v278 = v257
		goto L22
	} else {
		goto L68
	}
L68:
	;
	if l3 == int32(0) {
		v278 = v257
		goto L22
	} else {
		goto L69
	}
L69:
	;
	goto L50
}
func F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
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
	var v84 int32
	_ = v84
	v4 = int32(0)
	v7 = int32(7)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	if v8 == v4 {
		v33 = v7
		v35 = v33
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 1))))
		if v11&int32(1) != 0 {
			v33 = v7
			v35 = v33
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
			switch v15 {
			case 0:
				v23 = int32(1)
				if v8 == v23 {
					v27 = v23
				} else {
					v27 = int32(4)
				}
				v35 = v27
			case 1:
				if v8 == int32(1) {
					v32 = int32(2)
				} else {
					v32 = int32(5)
				}
				v33 = v32
				v35 = v33
			case 2:
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
				if v8-v18 == int32(1) {
					v22 = int32(3)
				} else {
					v22 = int32(6)
				}
				v35 = v22
			default:
				v33 = int32(0)
				v35 = v33
			}
		}
	}
	if base.Ui32(v35-int32(8)) < base.Ui32(int32(-7)) {
		v84 = v4
		return v84
	} else {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35<<(uint(int32(2))%32))), 18559024, 4)))
		if v42 == int32(0) {
			v84 = v4
			return v84
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				if v46 == int32(0) {
					v84 = v4
					return v84
				} else {
					v56 = F__ZN13Binary_string7reserveEmm(m, l1+int32(4), int32(5), int32(512))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						if v56 != 0 {
							v84 = v4
							return v84
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v59 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v58 + v59
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v62)), 0, 1))) = uint8(v59)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67)), 0, 4))) = v35
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v70 + int32(4)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
							v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, v46, l1, v75, v76)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								if v79 != 0 {
									v81 = v46
								} else {
									v81 = int32(0)
								}
								v84 = v81
								return v84
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN8PageBulk10insertPageILNS_6formatE2EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4)+v11<<(uint(int32(1))%32))), 0, 2))))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	v18 = v16 - int32(2)
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))))
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v22 = v20 & int32(8191)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v24 = v22 + v23
	v25 = v24 - v16
	v26 = int32(8)
	v32 = v25<<(uint(v26)%32) | int32(base.Ui32(v25&int32(65280))>>(uint(v26)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v32)
	v36 = v22 + v15&int32(16383)
	if v36 != 0 {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
		base.MemoryCopy(m, v37, l1-v22, v36)
	} else {
	}
	v41 = v24 - int32(5)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v44 = v42 & int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v44)
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
	v47 = int32(2)
	v49 = int32(8)
	v55 = v16 + (v19<<(uint(v49)%32) | int32(base.Ui32(v19)>>(uint(v49)%32))) - v24
	v58 = int32(65280)
	v62 = v55<<(uint(v49)%32) | int32(base.Ui32(v55&v58)>>(uint(v49)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-v47)), 0, 2))) = uint16(v62)
	v65 = v24 - int32(4)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v73 = v66&int32(7) | v46<<(uint(int32(3))%32) + int32(16)
	v80 = v73<<(uint(v49)%32) | int32(base.Ui32(v73&v58)>>(uint(v49)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))) = uint16(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = v24
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v83 + v36
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v87 = int32(1)
	v88 = v86 + v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v90 + int32(base.Ui32(v86<<(uint(v87)%32)+v47)>>(uint(v47)%32)) - (int32(base.Ui32(v88<<(uint(v87)%32)+v47)>>(uint(v47)%32)) + v36)
	return
}
func F__ZN8Protocol12net_send_eofEP3THDjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 572, 1))))
	if v7 == int32(1) {
		v10 = m.G0
		v12 = v10 - int32(16)
		m.G0 = v12
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7195, 1))))
		if v14&int32(1) == int32(0) {
			v33 = l1 + int32(576)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			if v34 == int32(0) {
				v78 = int32(0)
				m.G0 = v12 + int32(16)
				return v78
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
				v39 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 17, 1))) = uint8(v39)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7193, 1))))
				if v41&int32(2) != 0 {
					v44 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))) = uint8(v44)
					v46 = int32(65535)
					if base.Ui32(v46) <= base.Ui32(l3) {
						v49 = v46
					} else {
						v49 = l3
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 2))) = uint16(v49)
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
					if v53 == int32(1) {
						v56 = l2 & int32(-9)
					} else {
						v56 = l2
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v56)
					v61 = F_my_net_write(m, v33, v12+int32(11), int32(5))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						v67 = v61
						if v67 != 0 {
							v73 = int32(1)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
							v78 = v73
							m.G0 = v12 + int32(16)
							return v78
						} else {
							v69 = F_net_flush(m, v33)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								v73 = base.B2i32(v69 != int32(0))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v75 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
								v78 = v73
								m.G0 = v12 + int32(16)
								return v78
							}
						}
					}
				} else {
					v65 = F_my_net_write(m, v33, int32(18559004), int32(1))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v67 = v65
						if v67 != 0 {
							v73 = int32(1)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
							v78 = v73
							m.G0 = v12 + int32(16)
							return v78
						} else {
							v69 = F_net_flush(m, v33)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								v73 = base.B2i32(v69 != int32(0))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v75 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
								v78 = v73
								m.G0 = v12 + int32(16)
								return v78
							}
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7404, 4)))
			if v19 == int32(18) {
				v33 = l1 + int32(576)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				if v34 == int32(0) {
					v78 = int32(0)
					m.G0 = v12 + int32(16)
					return v78
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
					v39 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 17, 1))) = uint8(v39)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7193, 1))))
					if v41&int32(2) != 0 {
						v44 = int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))) = uint8(v44)
						v46 = int32(65535)
						if base.Ui32(v46) <= base.Ui32(l3) {
							v49 = v46
						} else {
							v49 = l3
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 2))) = uint16(v49)
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
						if v53 == int32(1) {
							v56 = l2 & int32(-9)
						} else {
							v56 = l2
						}
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v56)
						v61 = F_my_net_write(m, v33, v12+int32(11), int32(5))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v67 = v61
							if v67 != 0 {
								v73 = int32(1)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v75 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
								v78 = v73
								m.G0 = v12 + int32(16)
								return v78
							} else {
								v69 = F_net_flush(m, v33)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									v73 = base.B2i32(v69 != int32(0))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
									v75 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
									v78 = v73
									m.G0 = v12 + int32(16)
									return v78
								}
							}
						}
					} else {
						v65 = F_my_net_write(m, v33, int32(18559004), int32(1))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v67 = v65
							if v67 != 0 {
								v73 = int32(1)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
								v75 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
								v78 = v73
								m.G0 = v12 + int32(16)
								return v78
							} else {
								v69 = F_net_flush(m, v33)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									v73 = base.B2i32(v69 != int32(0))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
									v75 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 17, 1))) = uint8(v75)
									v78 = v73
									m.G0 = v12 + int32(16)
									return v78
								}
							}
						}
					}
				}
			} else {
				v22 = int64(0)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
				v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32, int64, int64, int32, int32) int32)(m, l0, l1, l2, l3, v22, v22, int32(0), int32(1))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v78 = v28
					m.G0 = v12 + int32(16)
					return v78
				}
			}
		}
	} else {
		v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4)))
		if v83 != 0 {
			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
			if v84 == int32(1) {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v87 & int32(-9)
			} else {
			}
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = l2
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
			v97 = int32(65535)
			if base.Ui32(v97) <= base.Ui32(l3) {
				v100 = v97
			} else {
				v100 = l3
			}
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
			if v101 != 0 {
				v102 = int32(0)
			} else {
				v102 = v100
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v102
		} else {
		}
		v104 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = v104
		return v104
	}
}
func F__ZN8Protocol19wire_net_store_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v33 int64
	_ = v33
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = l2 + v9
	v12 = v10 + int32(9)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v17 = v8 + int32(4)
		v20 = F__ZN13Binary_string11realloc_rawEm(m, v17, v10+int32(10))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v75 = int32(1)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v26 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v12)), 0, 1))) = uint8(v26)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v29 = v28
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
				v32 = v31 + v9
				v33 = base.I64_extend_i32_u(l2)
				if base.Ui64(v33) <= base.Ui64(int64(250)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v33)
					v61 = v32 + int32(1)
				} else {
					if base.Ui64(v33) <= base.Ui64(int64(65535)) {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 2))) = uint16(v33)
						v42 = int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v42)
						v61 = v32 + int32(3)
					} else {
						if base.Ui64(v33) <= base.Ui64(int64(16777215)) {
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 2))) = uint16(v33)
							v49 = int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v49)
							v52 = int64(base.Ui64(v33) >> (uint(int64(16)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 3, 1))) = uint8(v52)
							v61 = v32 + int32(4)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 8))) = v33
							v57 = int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v57)
							v61 = v32 + int32(9)
						}
					}
				}
				if l2 == int32(0) {
				} else {
					if l2 == int32(0) {
					} else {
						base.MemoryCopy(m, v61, l1, l2)
					}
				}
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = l2 + v61 - v69
				v75 = int32(0)
			}
			return v75
		}
	} else {
		v29 = v8
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
		v32 = v31 + v9
		v33 = base.I64_extend_i32_u(l2)
		if base.Ui64(v33) <= base.Ui64(int64(250)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v33)
			v61 = v32 + int32(1)
		} else {
			if base.Ui64(v33) <= base.Ui64(int64(65535)) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 2))) = uint16(v33)
				v42 = int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v42)
				v61 = v32 + int32(3)
			} else {
				if base.Ui64(v33) <= base.Ui64(int64(16777215)) {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 2))) = uint16(v33)
					v49 = int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v49)
					v52 = int64(base.Ui64(v33) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 3, 1))) = uint8(v52)
					v61 = v32 + int32(4)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 8))) = v33
					v57 = int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v57)
					v61 = v32 + int32(9)
				}
			}
		}
		if l2 == int32(0) {
		} else {
			if l2 == int32(0) {
			} else {
				base.MemoryCopy(m, v61, l1, l2)
			}
		}
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = l2 + v61 - v69
		v75 = int32(0)
		return v75
	}
}
func F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if l1 == int32(0) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	} else {
		v10 = F_strlen(m, l1)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2488, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v10, l2, v12)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN8Protocol21net_send_error_packetEP3THDjPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v337 int32
	_ = v337
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(576)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 572, 1))))
	if v14 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(576)
	return v337
L2:
	;
	v17 = m.G0
	v19 = v17 - int32(1072)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 4)))
	if v21 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4)))
	if v236 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L5:
	;
	m.G0 = v19 + int32(1072)
	v337 = v231
	goto L1
L6:
	;
	v24 = int32(0)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10453, 1))))
	if v25 != int32(1) {
		v231 = v24
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 2))) = uint16(v3)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7193, 1))))
	if v38&int32(2) != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v3
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v33 = F_fprintf(m, v31, int32(8934664), v19)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v231 = v24
	goto L5
L12:
	;
	v41 = int32(35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 18, 1))) = uint8(v41)
	v45 = int32(3)
	v46 = v19 + int32(16) | v45
	if (v46^l4)&v45 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v164 = v19 + int32(16) | int32(2)
	goto L14
L14:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2488, 4)))
	v168 = F_strlen(m, l3)
	mBase = m.M
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj(m, v19+int32(544), v167, l3, v168, v170, v19+int32(1068))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L10
	} else {
		goto L48
	}
L15:
	;
	v164 = v159
	goto L14
L16:
	;
	v159 = v154
	goto L15
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v132)
	if v132&int32(255) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L18:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v130 = v46
	v131 = l4
	v132 = v52
	goto L17
L19:
	;
	goto L20
L20:
	;
	if l4&int32(3) == int32(0) {
		v101 = v46
		v102 = l4
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v109 = int32(-2139062144)
	if (int32(16843008)-v106|v106)&v109 != v109 {
		v130 = v101
		v131 = v102
		v132 = v106
		goto L17
	} else {
		goto L38
	}
L22:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))) = uint8(v57)
	if v57 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v159 = v46
	goto L15
L24:
	;
	goto L25
L25:
	;
	v61 = int32(1)
	v62 = v46 + v61
	v64 = l4 + v61
	if v64&int32(3) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v101 = v62
	v102 = v64
	goto L21
L27:
	;
	goto L28
L28:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v69)
	if v69 == int32(0) {
		v154 = v62
		goto L16
	} else {
		goto L29
	}
L29:
	;
	v73 = int32(2)
	v74 = v46 + v73
	v76 = l4 + v73
	if v76&int32(3) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v101 = v74
	v102 = v76
	goto L21
L31:
	;
	goto L32
L32:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v81)
	if v81 == int32(0) {
		v154 = v74
		goto L16
	} else {
		goto L33
	}
L33:
	;
	v85 = int32(3)
	v86 = v46 + v85
	v88 = l4 + v85
	if v88&v85 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v101 = v86
	v102 = v88
	goto L21
L35:
	;
	goto L36
L36:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v93)
	if v93 == int32(0) {
		v154 = v86
		goto L16
	} else {
		goto L37
	}
L37:
	;
	v97 = int32(4)
	v101 = v46 + v97
	v102 = l4 + v97
	goto L21
L38:
	;
	v113 = v101
	v114 = v102
	v115 = v106
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v115
	v118 = int32(4)
	v119 = v113 + v118
	v122 = v114 + v118
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v126 = int32(-2139062144)
	if (int32(16843008)-v123|v123)&v126 == v126 {
		v113 = v119
		v114 = v122
		v115 = v123
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v130 = v119
	v131 = v122
	v132 = v123
	goto L17
L41:
	;
	goto L40
L42:
	;
	v159 = v130
	goto L15
L43:
	;
	goto L44
L44:
	;
	v143 = v131 + int32(1)
	v144 = v130
	goto L45
L45:
	;
	v145 = int32(1)
	v146 = v144 + v145
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v147)
	if v147 != 0 {
		v143 = v143 + v145
		v144 = v146
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v154 = v146
	goto L16
L47:
	;
	goto L46
L48:
	;
	goto L51
L49:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 656, 1))))
	if v203 != 0 {
		goto L58
	} else {
		goto L59
	}
L50:
	;
	goto L49
L51:
	;
	v179 = v164
	v180 = v19 + int32(544)
	v181 = int32(511)
	goto L54
L53:
	;
	v197 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))) = uint8(v197)
	v199 = v188
	goto L50
L54:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v183)
	if v183 == int32(0) {
		v199 = v179
		goto L50
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	v187 = int32(1)
	v188 = v179 + v187
	v192 = v181 - v187
	if v192 != 0 {
		v179 = v188
		v180 = v180 + v187
		v181 = v192
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v204 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 656, 1))) = uint8(v204)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4)))
	if v211 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v225 = F_net_write_command(m, l1+int32(576), int32(255), int32(8951523), int32(0), v19+int32(16), v199-(v19+int32(16)))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L10
	} else {
		goto L67
	}
L62:
	;
	if v3 == int32(1053) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = int32(1)
	goto L61
L64:
	;
	if v3 == int32(1927) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	if v3 != int32(1317) {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L63
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 656, 1))) = uint8(v203)
	v231 = base.B2i32(v225 != int32(0))
	goto L5
L68:
	;
	v337 = base.B2i32(v236 == int32(0))
	goto L1
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v3
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v244 = F_fprintf(m, v242, int32(8934664), v11)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L10
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4)))
	if v246 != 0 {
		v277 = v246
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L68
L73:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 548, 4))) = v3
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2488, 4)))
	v284 = F_strlen(m, l3)
	mBase = m.M
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj(m, v11+int32(48), v283, l3, v284, v286, v11+int32(572))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L10
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 8))) = int64(560)
	v251 = int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v11 + v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v11 + int32(572)
	v261 = F_my_multi_malloc(m, v251, v11+int32(16))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L10
	} else {
		goto L75
	}
L75:
	;
	if v261 == int32(0) {
		v277 = int32(0)
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = v266
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v266
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4))) = v271 + int32(12)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4))) = v271
	v277 = v275
	goto L73
L77:
	;
	goto L80
L78:
	;
	v323 = F___stpcpy(m, v279+int32(552), l4)
	mBase = m.M
	goto L87
L79:
	;
	goto L78
L80:
	;
	v297 = v279 + int32(32)
	v298 = v11 + int32(48)
	v299 = int32(511)
	goto L83
L82:
	;
	v315 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v315)
	goto L79
L83:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v301)
	if v301 == int32(0) {
		goto L79
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	v305 = int32(1)
	v306 = v297 + v305
	v310 = v299 - v305
	if v310 != 0 {
		v297 = v306
		v298 = v298 + v305
		v299 = v310
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = int32(0)
	goto L68
}
func F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v47 int32
	_ = v47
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	v20 = base.I32_div_u_s(v17*l2, v19)
	if base.Ui32(int32(251)) <= base.Ui32(v20) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v27 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v24, l1, l2, l3, l4, v15+int32(12))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v104 = int32(1)
				m.G0 = v15 + int32(16)
				return v104
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, l0, v32, v33)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v104 = v36
					m.G0 = v15 + int32(16)
					return v104
				}
			}
		}
	} else {
		v38 = int32(1)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
		v41 = v40 + v20
		v43 = v41 + v38
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
		if base.Ui32(v44) < base.Ui32(v43) {
			v47 = v39 + int32(4)
			v50 = F__ZN13Binary_string11realloc_rawEm(m, v47, v41+int32(2))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				if v50 != 0 {
					v104 = v38
					m.G0 = v15 + int32(16)
					return v104
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					v54 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v43)), 0, 1))) = uint8(v54)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v57 = v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
					v59 = v58 + v40
					v61 = v59 + int32(1)
					v64 = F_my_convert(m, v61, v20, l4, l1, l2, l3, v15+int32(12))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = base.I64_extend_i32_s(v64)
						if base.Ui64(v66) <= base.Ui64(int64(250)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v66)
						} else {
							if base.Ui64(v66) <= base.Ui64(int64(65535)) {
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 2))) = uint16(v66)
								v75 = int32(252)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v75)
							} else {
								if base.Ui64(v66) <= base.Ui64(int64(16777215)) {
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 2))) = uint16(v66)
									v82 = int32(253)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v82)
									v85 = int64(base.Ui64(v66) >> (uint(int64(16)) % 64))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3, 1))) = uint8(v85)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 8))) = v66
									v90 = int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v90)
								}
							}
						}
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4))) = v64 + v61 - v97
						v104 = int32(0)
						m.G0 = v15 + int32(16)
						return v104
					}
				}
			}
		} else {
			v57 = v39
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
			v59 = v58 + v40
			v61 = v59 + int32(1)
			v64 = F_my_convert(m, v61, v20, l4, l1, l2, l3, v15+int32(12))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				v66 = base.I64_extend_i32_s(v64)
				if base.Ui64(v66) <= base.Ui64(int64(250)) {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v66)
				} else {
					if base.Ui64(v66) <= base.Ui64(int64(65535)) {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 2))) = uint16(v66)
						v75 = int32(252)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v75)
					} else {
						if base.Ui64(v66) <= base.Ui64(int64(16777215)) {
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 2))) = uint16(v66)
							v82 = int32(253)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v82)
							v85 = int64(base.Ui64(v66) >> (uint(int64(16)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 3, 1))) = uint8(v85)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 1, 8))) = v66
							v90 = int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v90)
						}
					}
				}
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4))) = v64 + v61 - v97
				v104 = int32(0)
				m.G0 = v15 + int32(16)
				return v104
			}
		}
	}
}
func F__ZN8Protocol7send_okEjjyyPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32, int64, int64, int32, int32) int32)(m, l0, v7, l1, l2, l3, l4, l5, int32(0))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F__ZN8TR_table6updateEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int64
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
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
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v15 != 0 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1906, 1))))
		if v57&int32(24) == int32(0) {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
			v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7416, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 248, 8))) = v63
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4))) = v65 | int32(4)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 256, 4))) = v69
		} else {
		}
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 116, 4)))
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
		v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 248, 4))))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 256, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v77
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v76
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4)))
		v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v74, v13, int32(6))
		mBase = m.M
		v84 = m.ExcPending
		if v84 != 0 {
			return int32(0)
		} else {
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 116, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
			if v88 != 0 {
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 102, 1))))
				v93 = v89 & (v90 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
			} else {
			}
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7424, 8)))
			if v96 != int64(0) {
				v99 = int64(1000000)
				v100 = base.I64_div_u_s(v96, v99)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = uint32(v100)
				v157 = base.I32_wrap_i64(v96 - v100*v99)
			} else {
				v109 = m.G0
				v110 = int32(16)
				v111 = v109 - v110
				m.G0 = v111
				v114 = F___clock_gettime(m, int32(0), v111)
				mBase = m.M
				v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
				v116 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))))
				m.G0 = v111 + v110
				v123 = base.I64_div_u_s(v116, int64(1000))
				v124 = v115*int64(1000000) + v123
				v125 = int64(1000000)
				v126 = base.I64_div_u_s(v124, v125)
				v130 = base.I32_wrap_i64(v124 - v126*v125)
				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4)))
				v132 = base.I32_wrap_i64(v126)
				if v131 < v132 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
					v154 = v130
					v155 = v132
				} else {
					if v132 == v131 {
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
						if base.Ui32(v135) < base.Ui32(v130) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
							v154 = v130
							v155 = v132
						} else {
							v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
							if base.Ui64(v137) <= base.Ui64(v124) {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
								if base.Ui32(v142) <= base.Ui32(int32(999998)) {
									v146 = v142 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
									v154 = v146
									v155 = v131
								} else {
									v148 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
									v152 = v131 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
									v154 = v148
									v155 = v152
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
								v154 = v130
								v155 = v132
							}
						}
					} else {
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
						if base.Ui64(v137) <= base.Ui64(v124) {
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
							if base.Ui32(v142) <= base.Ui32(int32(999998)) {
								v146 = v142 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
								v154 = v146
								v155 = v131
							} else {
								v148 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
								v152 = v131 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
								v154 = v148
								v155 = v152
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
							v154 = v130
							v155 = v132
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = v155
				v157 = v154
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7420, 4))) = v157
			v166 = m.G0
			v167 = int32(16)
			v168 = v166 - v167
			m.G0 = v168
			v171 = F___clock_gettime(m, int32(1), v168)
			mBase = m.M
			v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
			v173 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))))
			m.G0 = v168 + v167
			v181 = base.I64_div_u_s(v173+v172*int64(1000000000), int64(1000))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7448, 8))) = v181
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7456, 8))) = v181
			v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4))) = v185 | int32(4)
			v189 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7416, 4))))
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7420, 4)))
			v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 116, 4)))
			v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
			v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 72, 4)))
			v197 = m.T0[v196].(func(*base.Module, int32, int64, int32) int32)(m, v193, l1, int32(1))
			mBase = m.M
			v198 = m.ExcPending
			if v198 != 0 {
				return int32(0)
			} else {
				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 116, 4)))
				v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
				if v202 != 0 {
					v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
					v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 102, 1))))
					v207 = v203 & (v204 ^ int32(-1))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v207)
					v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 116, 4)))
					v211 = v210
				} else {
					v211 = v200
				}
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
				v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 4)))
				v216 = m.T0[v215].(func(*base.Module, int32, int64, int32) int32)(m, v212, l2, int32(1))
				mBase = m.M
				v217 = m.ExcPending
				if v217 != 0 {
					return int32(0)
				} else {
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 116, 4)))
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
					if v221 != 0 {
						v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
						v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 102, 1))))
						v226 = v222 & (v223 ^ int32(-1))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v226)
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 116, 4)))
						v230 = v229
					} else {
						v230 = v219
					}
					v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v190
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v189
					v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 84, 4)))
					v237 = m.T0[v236].(func(*base.Module, int32, int32, int32) int32)(m, v231, v13, int32(6))
					mBase = m.M
					v238 = m.ExcPending
					if v238 != 0 {
						return int32(0)
					} else {
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 116, 4)))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4)))
						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
						if v242 != 0 {
							v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
							v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 102, 1))))
							v247 = v243 & (v244 ^ int32(-1))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v247)
							v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 116, 4)))
							v251 = v250
						} else {
							v251 = v240
						}
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 10356, 4)))
						v255 = int32(1)
						v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 72, 4)))
						v261 = m.T0[v260].(func(*base.Module, int32, int64, int32) int32)(m, v252, base.I64_extend_i32_s(v254+v255), v255)
						mBase = m.M
						v262 = m.ExcPending
						if v262 != 0 {
							return int32(0)
						} else {
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 116, 4)))
							v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4)))
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
							if v266 != 0 {
								v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
								v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
								v271 = v267 & (v268 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v271)
								v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								v274 = v273
							} else {
								v274 = v263
							}
							v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
							v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 36, 4)))
							v278 = F__ZN7handler12ha_write_rowEPKh(m, v276, v277)
							mBase = m.M
							v279 = m.ExcPending
							if v279 != 0 {
								return int32(0)
							} else {
								if v278 == int32(0) {
									v292 = int32(0)
									m.G0 = v13 + int32(16)
									return v292
								} else {
									v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
									v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
									v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 40, 4)))
									m.T0[v286].(func(*base.Module, int32, int32, int32))(m, v283, v278, int32(0))
									mBase = m.M
									v288 = m.ExcPending
									if v288 != 0 {
										return int32(0)
									} else {
										v292 = int32(1)
										m.G0 = v13 + int32(16)
										return v292
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v17 = F__Znwm(m, int32(48))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = int32(0)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 212, 4)))
			v26 = F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m, v24, l0, v17)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 212, 4))) = v25
				v30 = int32(1)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4)))
				if v32 == v30 {
					v36 = int32(0)
					v40 = F__ZN8TR_table5checkEb(m, l0, base.B2i32(v26 == v36))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						if v40 != 0 {
							v42 = v36
						} else {
							v42 = int32(2)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v42
						if v40 == int32(0) {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1906, 1))))
							if v57&int32(24) == int32(0) {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
								v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7416, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 248, 8))) = v63
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4))) = v65 | int32(4)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7420, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 256, 4))) = v69
							} else {
							}
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 116, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
							v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 248, 4))))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 256, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v77
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v76
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4)))
							v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v74, v13, int32(6))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 116, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
								if v88 != 0 {
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
									v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 102, 1))))
									v93 = v89 & (v90 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
								} else {
								}
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7424, 8)))
								if v96 != int64(0) {
									v99 = int64(1000000)
									v100 = base.I64_div_u_s(v96, v99)
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = uint32(v100)
									v157 = base.I32_wrap_i64(v96 - v100*v99)
								} else {
									v109 = m.G0
									v110 = int32(16)
									v111 = v109 - v110
									m.G0 = v111
									v114 = F___clock_gettime(m, int32(0), v111)
									mBase = m.M
									v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
									v116 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))))
									m.G0 = v111 + v110
									v123 = base.I64_div_u_s(v116, int64(1000))
									v124 = v115*int64(1000000) + v123
									v125 = int64(1000000)
									v126 = base.I64_div_u_s(v124, v125)
									v130 = base.I32_wrap_i64(v124 - v126*v125)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4)))
									v132 = base.I32_wrap_i64(v126)
									if v131 < v132 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
										v154 = v130
										v155 = v132
									} else {
										if v132 == v131 {
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
											if base.Ui32(v135) < base.Ui32(v130) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
												v154 = v130
												v155 = v132
											} else {
												v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
												if base.Ui64(v137) <= base.Ui64(v124) {
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
													if base.Ui32(v142) <= base.Ui32(int32(999998)) {
														v146 = v142 + int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
														v154 = v146
														v155 = v131
													} else {
														v148 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
														v152 = v131 + int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
														v154 = v148
														v155 = v152
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
													v154 = v130
													v155 = v132
												}
											}
										} else {
											v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
											if base.Ui64(v137) <= base.Ui64(v124) {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
												if base.Ui32(v142) <= base.Ui32(int32(999998)) {
													v146 = v142 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
													v154 = v146
													v155 = v131
												} else {
													v148 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
													v152 = v131 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
													v154 = v148
													v155 = v152
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
												v154 = v130
												v155 = v132
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = v155
									v157 = v154
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7420, 4))) = v157
								v166 = m.G0
								v167 = int32(16)
								v168 = v166 - v167
								m.G0 = v168
								v171 = F___clock_gettime(m, int32(1), v168)
								mBase = m.M
								v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
								v173 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))))
								m.G0 = v168 + v167
								v181 = base.I64_div_u_s(v173+v172*int64(1000000000), int64(1000))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7448, 8))) = v181
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7456, 8))) = v181
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
								v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4))) = v185 | int32(4)
								v189 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7416, 4))))
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7420, 4)))
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 116, 4)))
								v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 72, 4)))
								v197 = m.T0[v196].(func(*base.Module, int32, int64, int32) int32)(m, v193, l1, int32(1))
								mBase = m.M
								v198 = m.ExcPending
								if v198 != 0 {
									return int32(0)
								} else {
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 116, 4)))
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
									if v202 != 0 {
										v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
										v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 102, 1))))
										v207 = v203 & (v204 ^ int32(-1))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v207)
										v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 116, 4)))
										v211 = v210
									} else {
										v211 = v200
									}
									v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 4)))
									v216 = m.T0[v215].(func(*base.Module, int32, int64, int32) int32)(m, v212, l2, int32(1))
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
										return int32(0)
									} else {
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 116, 4)))
										v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
										if v221 != 0 {
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
											v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 102, 1))))
											v226 = v222 & (v223 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v226)
											v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 116, 4)))
											v230 = v229
										} else {
											v230 = v219
										}
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v190
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v189
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
										v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 84, 4)))
										v237 = m.T0[v236].(func(*base.Module, int32, int32, int32) int32)(m, v231, v13, int32(6))
										mBase = m.M
										v238 = m.ExcPending
										if v238 != 0 {
											return int32(0)
										} else {
											v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 116, 4)))
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4)))
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
											if v242 != 0 {
												v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
												v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 102, 1))))
												v247 = v243 & (v244 ^ int32(-1))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v247)
												v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 116, 4)))
												v251 = v250
											} else {
												v251 = v240
											}
											v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
											v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 10356, 4)))
											v255 = int32(1)
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 72, 4)))
											v261 = m.T0[v260].(func(*base.Module, int32, int64, int32) int32)(m, v252, base.I64_extend_i32_s(v254+v255), v255)
											mBase = m.M
											v262 = m.ExcPending
											if v262 != 0 {
												return int32(0)
											} else {
												v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 116, 4)))
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4)))
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
												if v266 != 0 {
													v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
													v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
													v271 = v267 & (v268 ^ int32(-1))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v271)
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													v274 = v273
												} else {
													v274 = v263
												}
												v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
												v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 36, 4)))
												v278 = F__ZN7handler12ha_write_rowEPKh(m, v276, v277)
												mBase = m.M
												v279 = m.ExcPending
												if v279 != 0 {
													return int32(0)
												} else {
													if v278 == int32(0) {
														v292 = int32(0)
														m.G0 = v13 + int32(16)
														return v292
													} else {
														v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
														v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
														v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
														v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 40, 4)))
														m.T0[v286].(func(*base.Module, int32, int32, int32))(m, v283, v278, int32(0))
														mBase = m.M
														v288 = m.ExcPending
														if v288 != 0 {
															return int32(0)
														} else {
															v292 = int32(1)
															m.G0 = v13 + int32(16)
															return v292
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v292 = v30
							m.G0 = v13 + int32(16)
							return v292
						}
					}
				} else {
					if v26 != 0 {
						v49 = int32(2)
					} else {
						v49 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4))) = v49
					if v26 == int32(0) {
						v292 = v30
						m.G0 = v13 + int32(16)
						return v292
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1906, 1))))
						if v57&int32(24) == int32(0) {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
							v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7416, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 248, 8))) = v63
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 180, 4))) = v65 | int32(4)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7420, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 256, 4))) = v69
						} else {
						}
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 116, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 9936, 4)))
						v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 248, 4))))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 256, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v77
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v76
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4)))
						v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v74, v13, int32(6))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 116, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
							if v88 != 0 {
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 102, 1))))
								v93 = v89 & (v90 ^ int32(-1))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
							} else {
							}
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7424, 8)))
							if v96 != int64(0) {
								v99 = int64(1000000)
								v100 = base.I64_div_u_s(v96, v99)
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = uint32(v100)
								v157 = base.I32_wrap_i64(v96 - v100*v99)
							} else {
								v109 = m.G0
								v110 = int32(16)
								v111 = v109 - v110
								m.G0 = v111
								v114 = F___clock_gettime(m, int32(0), v111)
								mBase = m.M
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
								v116 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))))
								m.G0 = v111 + v110
								v123 = base.I64_div_u_s(v116, int64(1000))
								v124 = v115*int64(1000000) + v123
								v125 = int64(1000000)
								v126 = base.I64_div_u_s(v124, v125)
								v130 = base.I32_wrap_i64(v124 - v126*v125)
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4)))
								v132 = base.I32_wrap_i64(v126)
								if v131 < v132 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
									v154 = v130
									v155 = v132
								} else {
									if v132 == v131 {
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
										if base.Ui32(v135) < base.Ui32(v130) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
											v154 = v130
											v155 = v132
										} else {
											v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
											if base.Ui64(v137) <= base.Ui64(v124) {
												v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
												if base.Ui32(v142) <= base.Ui32(int32(999998)) {
													v146 = v142 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
													v154 = v146
													v155 = v131
												} else {
													v148 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
													v152 = v131 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
													v154 = v148
													v155 = v152
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
												v154 = v130
												v155 = v132
											}
										}
									} else {
										v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8)))
										if base.Ui64(v137) <= base.Ui64(v124) {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4)))
											if base.Ui32(v142) <= base.Ui32(int32(999998)) {
												v146 = v142 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v146
												v154 = v146
												v155 = v131
											} else {
												v148 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v148
												v152 = v131 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v152
												v154 = v148
												v155 = v152
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10668, 4))) = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10664, 4))) = v132
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10656, 8))) = v124
											v154 = v130
											v155 = v132
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7416, 4))) = v155
								v157 = v154
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7420, 4))) = v157
							v166 = m.G0
							v167 = int32(16)
							v168 = v166 - v167
							m.G0 = v168
							v171 = F___clock_gettime(m, int32(1), v168)
							mBase = m.M
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
							v173 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))))
							m.G0 = v168 + v167
							v181 = base.I64_div_u_s(v173+v172*int64(1000000000), int64(1000))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7448, 8))) = v181
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 7456, 8))) = v181
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
							v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 180, 4))) = v185 | int32(4)
							v189 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7416, 4))))
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 7420, 4)))
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 116, 4)))
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 72, 4)))
							v197 = m.T0[v196].(func(*base.Module, int32, int64, int32) int32)(m, v193, l1, int32(1))
							mBase = m.M
							v198 = m.ExcPending
							if v198 != 0 {
								return int32(0)
							} else {
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 116, 4)))
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
								if v202 != 0 {
									v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
									v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 102, 1))))
									v207 = v203 & (v204 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))) = uint8(v207)
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 116, 4)))
									v211 = v210
								} else {
									v211 = v200
								}
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4)))
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 72, 4)))
								v216 = m.T0[v215].(func(*base.Module, int32, int64, int32) int32)(m, v212, l2, int32(1))
								mBase = m.M
								v217 = m.ExcPending
								if v217 != 0 {
									return int32(0)
								} else {
									v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 116, 4)))
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
									if v221 != 0 {
										v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
										v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 102, 1))))
										v226 = v222 & (v223 ^ int32(-1))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v226)
										v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 116, 4)))
										v230 = v229
									} else {
										v230 = v219
									}
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v190
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v189
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
									v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 84, 4)))
									v237 = m.T0[v236].(func(*base.Module, int32, int32, int32) int32)(m, v231, v13, int32(6))
									mBase = m.M
									v238 = m.ExcPending
									if v238 != 0 {
										return int32(0)
									} else {
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
										v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 116, 4)))
										v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4)))
										v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
										if v242 != 0 {
											v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))))
											v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 102, 1))))
											v247 = v243 & (v244 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v247)
											v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 116, 4)))
											v251 = v250
										} else {
											v251 = v240
										}
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 16, 4)))
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
										v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 10356, 4)))
										v255 = int32(1)
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 72, 4)))
										v261 = m.T0[v260].(func(*base.Module, int32, int64, int32) int32)(m, v252, base.I64_extend_i32_s(v254+v255), v255)
										mBase = m.M
										v262 = m.ExcPending
										if v262 != 0 {
											return int32(0)
										} else {
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 116, 4)))
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4)))
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
											if v266 != 0 {
												v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
												v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 102, 1))))
												v271 = v267 & (v268 ^ int32(-1))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v271)
												v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
												v274 = v273
											} else {
												v274 = v263
											}
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 4, 4)))
											v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 36, 4)))
											v278 = F__ZN7handler12ha_write_rowEPKh(m, v276, v277)
											mBase = m.M
											v279 = m.ExcPending
											if v279 != 0 {
												return int32(0)
											} else {
												if v278 == int32(0) {
													v292 = int32(0)
													m.G0 = v13 + int32(16)
													return v292
												} else {
													v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
													v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
													v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
													v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 40, 4)))
													m.T0[v286].(func(*base.Module, int32, int32, int32))(m, v283, v278, int32(0))
													mBase = m.M
													v288 = m.ExcPending
													if v288 != 0 {
														return int32(0)
													} else {
														v292 = int32(1)
														m.G0 = v13 + int32(16)
														return v292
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
func F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	v5 = int32(0)
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	if base.Ui32(l3) < base.Ui32(int32(500)) {
		v222 = v5
		m.G0 = v10 + int32(96)
		return v222
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v18 = base.I32_div_u_s(l3+int32(500), int32(1000))
		v19 = v14 + v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v19
		if base.Ui32(v19) < base.Ui32(int32(1000000)) {
			v222 = v5
			m.G0 = v10 + int32(96)
			return v222
		} else {
			v24 = base.I32_rem_u_s(v19, int32(1000000))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if base.Ui32(v26) <= base.Ui32(int32(58)) {
				v32 = v26 + int32(1)
			} else {
				v32 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v32
			if base.Ui32(v26) < base.Ui32(int32(59)) {
				v222 = v5
				m.G0 = v10 + int32(96)
				return v222
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if base.Ui32(v36) <= base.Ui32(int32(58)) {
					v42 = v36 + int32(1)
				} else {
					v42 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v42
				if base.Ui32(v36) < base.Ui32(int32(59)) {
					v222 = v5
					m.G0 = v10 + int32(96)
					return v222
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v46 == int32(9999) {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v49 != int32(12) {
							v64, v64__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v10, int32(48), v64, v64__h)
							base.Simd_p_v128_store(m, v10, int32(80), v7, v7__h)
							base.Simd_p_v128_store(m, v10, int32(64), v7, v7__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = int32(1)
							v86 = int32(0)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v89 == int32(2) {
								v151 = v86
							} else {
								v96 = int32(2)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v97 == int32(0) {
									v143 = v96
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
									v151 = int32(1)
								} else {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v100 == int32(0) {
										v143 = v96
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
										v151 = int32(1)
									} else {
										v104 = int32(2)
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
										if v105 != 0 {
											v143 = v104
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
											v151 = int32(1)
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v110 == int32(0) {
												v151 = v86
											} else {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(18548351))), 0, 1))))
												if base.Ui32(v113) <= base.Ui32(v116) {
													v151 = v86
												} else {
													if v110 != int32(2) {
														v143 = v104
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
														v151 = int32(1)
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v120&int32(3) != 0 {
															v143 = v104
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
															v151 = int32(1)
														} else {
															v124 = base.I32_rem_u_s(v120, int32(100))
															if v124 == int32(0) {
																v128 = base.I32_rem_u_s(v120, int32(400))
																if v113 != int32(29) {
																	v143 = v104
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																	v151 = int32(1)
																} else {
																	if v120 == int32(0) {
																		v143 = v104
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																		v151 = int32(1)
																	} else {
																		if v128 != 0 {
																			v143 = v104
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																			v151 = int32(1)
																		} else {
																			v151 = v86
																		}
																	}
																}
															} else {
																if v113 != int32(29) {
																	v143 = v104
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																	v151 = int32(1)
																} else {
																	v151 = v86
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
							if v151 != 0 {
								v164 = v10 + int32(16)
								v165 = int32(0)
								v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
								v168 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
								v170 = int32(100)
								v171 = base.I32_div_u_s(v167, v170)
								v174 = int32(1)
								v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
								v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
								v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
								v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
								v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
								v212 = int32(1)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
								mBase = m.M
								v216 = m.ExcPending
								if v216 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
									v222 = v212
									m.G0 = v10 + int32(96)
									return v222
								}
							} else {
								v157 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l0, int32(5), v10+int32(48), int32(0))
								mBase = m.M
								v160 = m.ExcPending
								if v160 != 0 {
									return int32(0)
								} else {
									if v157 == int32(0) {
										v222 = v5
										m.G0 = v10 + int32(96)
										return v222
									} else {
										v164 = v10 + int32(16)
										v165 = int32(0)
										v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
										v168 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
										v170 = int32(100)
										v171 = base.I32_div_u_s(v167, v170)
										v174 = int32(1)
										v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
										v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
										v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
										v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
										v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
										v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
										v212 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
										mBase = m.M
										v216 = m.ExcPending
										if v216 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
											v222 = v212
											m.G0 = v10 + int32(96)
											return v222
										}
									}
								}
							}
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v52 != int32(31) {
								v64, v64__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v10, int32(48), v64, v64__h)
								base.Simd_p_v128_store(m, v10, int32(80), v7, v7__h)
								base.Simd_p_v128_store(m, v10, int32(64), v7, v7__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = int32(1)
								v86 = int32(0)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v89 == int32(2) {
									v151 = v86
								} else {
									v96 = int32(2)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v97 == int32(0) {
										v143 = v96
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
										v151 = int32(1)
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v100 == int32(0) {
											v143 = v96
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
											v151 = int32(1)
										} else {
											v104 = int32(2)
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
											if v105 != 0 {
												v143 = v104
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
												v151 = int32(1)
											} else {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if v110 == int32(0) {
													v151 = v86
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(18548351))), 0, 1))))
													if base.Ui32(v113) <= base.Ui32(v116) {
														v151 = v86
													} else {
														if v110 != int32(2) {
															v143 = v104
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
															v151 = int32(1)
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															if v120&int32(3) != 0 {
																v143 = v104
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																v151 = int32(1)
															} else {
																v124 = base.I32_rem_u_s(v120, int32(100))
																if v124 == int32(0) {
																	v128 = base.I32_rem_u_s(v120, int32(400))
																	if v113 != int32(29) {
																		v143 = v104
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																		v151 = int32(1)
																	} else {
																		if v120 == int32(0) {
																			v143 = v104
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																			v151 = int32(1)
																		} else {
																			if v128 != 0 {
																				v143 = v104
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																				v151 = int32(1)
																			} else {
																				v151 = v86
																			}
																		}
																	}
																} else {
																	if v113 != int32(29) {
																		v143 = v104
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																		v151 = int32(1)
																	} else {
																		v151 = v86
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
								if v151 != 0 {
									v164 = v10 + int32(16)
									v165 = int32(0)
									v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
									v168 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
									v170 = int32(100)
									v171 = base.I32_div_u_s(v167, v170)
									v174 = int32(1)
									v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
									v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
									v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
									v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
									v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
									v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
									v212 = int32(1)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
									mBase = m.M
									v216 = m.ExcPending
									if v216 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
										v222 = v212
										m.G0 = v10 + int32(96)
										return v222
									}
								} else {
									v157 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l0, int32(5), v10+int32(48), int32(0))
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										return int32(0)
									} else {
										if v157 == int32(0) {
											v222 = v5
											m.G0 = v10 + int32(96)
											return v222
										} else {
											v164 = v10 + int32(16)
											v165 = int32(0)
											v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
											v168 = int32(45)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
											v170 = int32(100)
											v171 = base.I32_div_u_s(v167, v170)
											v174 = int32(1)
											v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
											v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
											v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
											v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
											v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
											v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
											v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
											v212 = int32(1)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
											mBase = m.M
											v216 = m.ExcPending
											if v216 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
												v222 = v212
												m.G0 = v10 + int32(96)
												return v222
											}
										}
									}
								}
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v55 != int32(23) {
									v64, v64__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v10, int32(48), v64, v64__h)
									base.Simd_p_v128_store(m, v10, int32(80), v7, v7__h)
									base.Simd_p_v128_store(m, v10, int32(64), v7, v7__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = int32(1)
									v86 = int32(0)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									if v89 == int32(2) {
										v151 = v86
									} else {
										v96 = int32(2)
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v97 == int32(0) {
											v143 = v96
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
											v151 = int32(1)
										} else {
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v100 == int32(0) {
												v143 = v96
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
												v151 = int32(1)
											} else {
												v104 = int32(2)
												v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
												if v105 != 0 {
													v143 = v104
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
													v151 = int32(1)
												} else {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v110 == int32(0) {
														v151 = v86
													} else {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(18548351))), 0, 1))))
														if base.Ui32(v113) <= base.Ui32(v116) {
															v151 = v86
														} else {
															if v110 != int32(2) {
																v143 = v104
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																v151 = int32(1)
															} else {
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																if v120&int32(3) != 0 {
																	v143 = v104
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																	v151 = int32(1)
																} else {
																	v124 = base.I32_rem_u_s(v120, int32(100))
																	if v124 == int32(0) {
																		v128 = base.I32_rem_u_s(v120, int32(400))
																		if v113 != int32(29) {
																			v143 = v104
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																			v151 = int32(1)
																		} else {
																			if v120 == int32(0) {
																				v143 = v104
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																				v151 = int32(1)
																			} else {
																				if v128 != 0 {
																					v143 = v104
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																					v151 = int32(1)
																				} else {
																					v151 = v86
																				}
																			}
																		}
																	} else {
																		if v113 != int32(29) {
																			v143 = v104
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																			v151 = int32(1)
																		} else {
																			v151 = v86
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
									if v151 != 0 {
										v164 = v10 + int32(16)
										v165 = int32(0)
										v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
										v168 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
										v170 = int32(100)
										v171 = base.I32_div_u_s(v167, v170)
										v174 = int32(1)
										v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
										v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
										v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
										v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
										v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
										v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
										v212 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
										mBase = m.M
										v216 = m.ExcPending
										if v216 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
											v222 = v212
											m.G0 = v10 + int32(96)
											return v222
										}
									} else {
										v157 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l0, int32(5), v10+int32(48), int32(0))
										mBase = m.M
										v160 = m.ExcPending
										if v160 != 0 {
											return int32(0)
										} else {
											if v157 == int32(0) {
												v222 = v5
												m.G0 = v10 + int32(96)
												return v222
											} else {
												v164 = v10 + int32(16)
												v165 = int32(0)
												v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
												v168 = int32(45)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
												v170 = int32(100)
												v171 = base.I32_div_u_s(v167, v170)
												v174 = int32(1)
												v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
												v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
												v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
												v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
												v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
												v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
												v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
												v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
												v212 = int32(1)
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
												mBase = m.M
												v216 = m.ExcPending
												if v216 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
													v222 = v212
													m.G0 = v10 + int32(96)
													return v222
												}
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(999999)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(253403070523)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
									v222 = v5
									m.G0 = v10 + int32(96)
									return v222
								}
							}
						}
					} else {
						v73, v73__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v10, int32(48), v73, v73__h)
						base.Simd_p_v128_store(m, v10, int32(80), v7, v7__h)
						base.Simd_p_v128_store(m, v10, int32(64), v7, v7__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = int32(1)
						if v46 == int32(0) {
							v164 = v10 + int32(16)
							v165 = int32(0)
							v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
							v168 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
							v170 = int32(100)
							v171 = base.I32_div_u_s(v167, v170)
							v174 = int32(1)
							v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
							v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
							v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
							v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
							v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
							v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
							v212 = int32(1)
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
							mBase = m.M
							v216 = m.ExcPending
							if v216 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
								v222 = v212
								m.G0 = v10 + int32(96)
								return v222
							}
						} else {
							v86 = int32(0)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v89 == int32(2) {
								v151 = v86
							} else {
								v96 = int32(2)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if v97 == int32(0) {
									v143 = v96
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
									v151 = int32(1)
								} else {
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v100 == int32(0) {
										v143 = v96
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
										v151 = int32(1)
									} else {
										v104 = int32(2)
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
										if v105 != 0 {
											v143 = v104
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
											v151 = int32(1)
										} else {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v110 == int32(0) {
												v151 = v86
											} else {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(18548351))), 0, 1))))
												if base.Ui32(v113) <= base.Ui32(v116) {
													v151 = v86
												} else {
													if v110 != int32(2) {
														v143 = v104
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
														v151 = int32(1)
													} else {
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v120&int32(3) != 0 {
															v143 = v104
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
															v151 = int32(1)
														} else {
															v124 = base.I32_rem_u_s(v120, int32(100))
															if v124 == int32(0) {
																v128 = base.I32_rem_u_s(v120, int32(400))
																if v113 != int32(29) {
																	v143 = v104
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																	v151 = int32(1)
																} else {
																	if v120 == int32(0) {
																		v143 = v104
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																		v151 = int32(1)
																	} else {
																		if v128 != 0 {
																			v143 = v104
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																			v151 = int32(1)
																		} else {
																			v151 = v86
																		}
																	}
																}
															} else {
																if v113 != int32(29) {
																	v143 = v104
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v143
																	v151 = int32(1)
																} else {
																	v151 = v86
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
							if v151 != 0 {
								v164 = v10 + int32(16)
								v165 = int32(0)
								v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
								v168 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
								v170 = int32(100)
								v171 = base.I32_div_u_s(v167, v170)
								v174 = int32(1)
								v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
								v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
								v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
								v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
								v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
								v212 = int32(1)
								F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
								mBase = m.M
								v216 = m.ExcPending
								if v216 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
									v222 = v212
									m.G0 = v10 + int32(96)
									return v222
								}
							} else {
								v157 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l0, int32(5), v10+int32(48), int32(0))
								mBase = m.M
								v160 = m.ExcPending
								if v160 != 0 {
									return int32(0)
								} else {
									if v157 == int32(0) {
										v222 = v5
										m.G0 = v10 + int32(96)
										return v222
									} else {
										v164 = v10 + int32(16)
										v165 = int32(0)
										v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
										v168 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 1))) = uint8(v168)
										v170 = int32(100)
										v171 = base.I32_div_u_s(v167, v170)
										v174 = int32(1)
										v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171&int32(255)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))) = uint16(v176)
										v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v167-v171*v170)&int32(65535)<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 2))) = uint16(v185)
										v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7, 1))) = uint8(v168)
										v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 5, 2))) = uint16(v192)
										v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 10, 1))) = uint8(v165)
										v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(v174)%32))), 16017632, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v199)
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1644, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8876986)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8623518)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10 + int32(16)
										v212 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v212, int32(1411), v204, v10)
										mBase = m.M
										v216 = m.ExcPending
										if v216 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
											v222 = v212
											m.G0 = v10 + int32(96)
											return v222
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
func F__ZN8dtuple_t4trimERK12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v13 = int32(base.Ui32(v9)>>(uint(int32(20))%32)) & int32(1023)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v14) <= base.Ui32(v13) {
		v93 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v93)
	return
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = int32(20)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v23 = int32(12)
	v29 = v22 + v14*v23 - v23
	v30 = v14
	v31 = v16 + v14*v17 - v17
	goto L3
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	v38 = int32(1023)
	if v37&v38 == v38 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v93 = v13
	goto L1
L5:
	;
	v89 = v30 - int32(1)
	if base.Ui32(v13) < base.Ui32(v89) {
		v29 = v29 - int32(12)
		v30 = v89
		v31 = v31 - int32(20)
		goto L3
	} else {
		goto L20
	}
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8))), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v44 != v45 {
		v93 = v30
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v44-int32(1)) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	if v51 == v52 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v54 = int32(0)
	if v44 == v54 {
		v78 = v54
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v78 != 0 {
		v93 = v30
		goto L1
	} else {
		goto L19
	}
L11:
	;
	goto L10
L12:
	;
	v59 = v51
	v60 = v52
	v61 = v44
	goto L13
L13:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v65 == v66 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v78 = v65 - v66
	goto L11
L15:
	;
	v68 = int32(1)
	v73 = v61 - v68
	if v73 != 0 {
		v59 = v59 + v68
		v60 = v60 + v68
		v61 = v73
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v78 = v54
	goto L11
L19:
	;
	goto L5
L20:
	;
	goto L4
}
func F__ZN8feedbackL8slept_okEx(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	v2 = int32(0)
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v14 = m.G0
	v16 = v14 - v8
	m.G0 = v16
	v19 = F___clock_gettime(m, v2, v16)
	mBase = m.M
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v21 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
	m.G0 = v16 + v8
	v28 = base.I64_div_u_s(v21, int64(1000))
	goto L1
L1:
	;
	v32 = int64(1000000000)
	v34 = (v20*int64(1000000)+v28)*int64(1000) + l0*v32
	v36 = base.I64_div_u_s(v34, v32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v36
	v40 = v34 - v36*v32
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = uint32(v40)
	v43 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v45 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v77 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v80 != 0 {
		v93 = int32(0)
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v49 = v2
	goto L4
L4:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v53 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	goto L2
L6:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v56 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10404, 4)))
	v60 = base.B2i32(v57 != int32(0))
	goto L9
L8:
	;
	v60 = int32(0)
	goto L9
L9:
	;
	if v49 == int32(73) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v60 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v65 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v9)
	mBase = m.M
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v67 != int32(1) {
		v49 = v65
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	m.G0 = v9 + int32(16)
	return v93
L14:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v83 != 0 {
		v93 = int32(0)
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v86 == int32(0) {
		v93 = int32(1)
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 10404, 4)))
	v93 = base.B2i32(v89 == int32(0))
	goto L13
}
func F__ZN8sp_instr8opt_moveEjP4ListI17sp_instr_opt_metaE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
	return
}
