package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_datetimef19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v159 int64
	_ = v159
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v9 = v6 + int32(12)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(1))), 0, 4)))
	v23 = int32(8)
	v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v34 = base.I64_extend_i32_u(int32(base.Ui32((v17^base.I32_rotr(v17, int32(16)))&int32(-16711936))>>(uint(v23)%32))^base.I32_rotr(v17, v23)) | v29<<(uint(int64(32))%64) - int64(549755813888)
	if base.Ui32(v11) <= base.Ui32(int32(6)) {
		if int32(1)<<(uint(v11)%32)&int32(6) != 0 {
			v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))))
			v83 = v50 * int32(10000)
			v92 = base.I64_extend_i32_s(v83) + v34<<(uint(int64(24))%64)
		} else {
			v42 = int32(1) << (uint(v11) % 32)
			if v42&int32(24) != 0 {
				v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 2))))
				v54 = int32(8)
				v83 = base.I32_extend16_s(v53<<(uint(v54)%32)|int32(base.Ui32(v53)>>(uint(v54)%32))) * int32(100)
				v92 = base.I64_extend_i32_s(v83) + v34<<(uint(int64(24))%64)
			} else {
				if v42&int32(96) != 0 {
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))))
					v64 = v62 << (uint(int32(8)) % 32)
					v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))))
					v69 = v65 & int32(255) << (uint(int32(16)) % 32)
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))))
					if v65 < int32(0) {
						v83 = v70 | v64 | v69 | int32(-16777216)
					} else {
						v83 = v70 | v69 | v64
					}
					v92 = base.I64_extend_i32_s(v83) + v34<<(uint(int64(24))%64)
				} else {
					v92 = v34 << (uint(int64(24)) % 64)
				}
			}
		}
	} else {
		v92 = v34 << (uint(int64(24)) % 64)
	}
	v95 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v95
	v97 = int64(63)
	v98 = int64(base.Ui64(v92) >> (uint(v97) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v98)
	v101 = v92 >> (uint(v97) % 64)
	v103 = v92 ^ v101 - v101
	v105 = base.I64_div_u_s(v103, int64(914793674309632))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = uint32(v105)
	v107 = base.I32_wrap_i64(v103)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v107 & int32(16777215)
	v115 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v103)>>(uint(int64(46))%64))), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v115
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(int64(base.Ui64(v103) >> (uint(int64(41)) % 64))))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v95, base.I32_wrap_i64(int64(base.Ui64(v103)>>(uint(int64(36))%64))))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v103)>>(uint(int64(30))%64))))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v107)>>(uint(int32(24))%32)))
	base.Simd_p_fx279(m, v9, __sv1, __sv1__h, 0x1f0000001f, 0x3f0000003f)
	v140 = v6 + int32(12)
	v143 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 24, 4))))
	v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 4))))
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))))
	v146 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4))))
	v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 4))))
	v148 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))))
	v149 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))))
	v159 = int64(60)
	v167 = v143 + (v144+(v145+(v146+(v147+(v148+v149*int64(13))<<(uint(int64(5))%64))*int64(24))*v159)*v159)*int64(1000000)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 1))))
	if v169 != 0 {
		v170 = int64(0) - v167
	} else {
		v170 = v167
	}
	m.G0 = v6 + int32(48)
	return v170
}
func F__ZN15Field_timestamp14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(560)
	m.G0 = v10
	base.MemoryFill(m, v10+int32(40), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 552, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(16060500)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v20 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
		v26 = v21
	} else {
		v22 = m.G1
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
		v26 = v25
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1880, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1884, 1))))
	if v30&int32(4) != 0 {
		v33 = int32(64)
	} else {
		v33 = int32(32)
	}
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 304, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		return int32(0)
	} else {
		v49 = F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m, v10, v26, v10+int32(556), l1, v27&int32(16777216)|v33&int32(50331673)|int32(8388608))
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			switch int32(base.Ui32(v33)>>(uint(int32(5))%32))&int32(3) - int32(1) {
			case 0:
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				if v69 != int32(1) {
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v36)<<(uint(int32(3))%32))), 18550368, 4)))
					v78 = base.I32_rem_s(v72, v77)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v72 - v78
				}
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v92 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v26, v49, v10+int32(36), v91)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(560)
					return v92
				}
			case 1:
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				if v81 != int32(1) {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
					v92 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v26, v49, v10+int32(36), v91)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(560)
						return v92
					}
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, v49, v26, v36, v10+int32(556))
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						return int32(0)
					} else {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
						v92 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v26, v49, v10+int32(36), v91)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(560)
							return v92
						}
					}
				}
			case 2:
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v92 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v26, v49, v10+int32(36), v91)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(560)
					return v92
				}
			default:
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				if v57 != int32(1) {
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v36)<<(uint(int32(3))%32))), 18550368, 4)))
					v66 = base.I32_rem_s(v60, v65)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4))) = v60 - v66
				}
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v92 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v26, v49, v10+int32(36), v91)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(560)
					return v92
				}
			}
		}
	}
}
