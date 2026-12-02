package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_datetimef8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(1))), 0, 4)))
	v18 = int32(8)
	v24 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
	v29 = base.I64_extend_i32_u(int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v18)%32))^base.I32_rotr(v12, v18)) | v24<<(uint(int64(32))%64) - int64(549755813888)
	if base.Ui32(v6) <= base.Ui32(int32(6)) {
		if int32(1)<<(uint(v6)%32)&int32(6) != 0 {
			v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 1))))
			v78 = v45 * int32(10000)
			v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
		} else {
			v37 = int32(1) << (uint(v6) % 32)
			if v37&int32(24) != 0 {
				v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 2))))
				v49 = int32(8)
				v78 = base.I32_extend16_s(v48<<(uint(v49)%32)|int32(base.Ui32(v48)>>(uint(v49)%32))) * int32(100)
				v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
			} else {
				if v37&int32(96) != 0 {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 6, 1))))
					v59 = v57 << (uint(int32(8)) % 32)
					v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 1))))
					v64 = v60 & int32(255) << (uint(int32(16)) % 32)
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 7, 1))))
					if v60 < int32(0) {
						v78 = v65 | v59 | v64 | int32(-16777216)
					} else {
						v78 = v65 | v64 | v59
					}
					v87 = base.I64_extend_i32_s(v78) + v29<<(uint(int64(24))%64)
				} else {
					v87 = v29 << (uint(int64(24)) % 64)
				}
			}
		}
	} else {
		v87 = v29 << (uint(int64(24)) % 64)
	}
	v90 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v90
	v92 = int64(63)
	v93 = int64(base.Ui64(v87) >> (uint(v92) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v93)
	v96 = v87 >> (uint(v92) % 64)
	v98 = v87 ^ v96 - v96
	v100 = base.I64_div_u_s(v98, int64(914793674309632))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v100)
	v102 = base.I32_wrap_i64(v98)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v102 & int32(16777215)
	v110 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(46))%64))), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v110
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(int64(base.Ui64(v98) >> (uint(int64(41)) % 64))))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v90, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(36))%64))))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(int64(30))%64))))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v102)>>(uint(int32(24))%32)))
	base.Simd_p_fx279(m, l1, __sv1, __sv1__h, 0x1f0000001f, 0x3f0000003f)
	if v87 == int64(0) {
		return int32(base.Ui32(l2&int32(16777216)) >> (uint(int32(24)) % 32))
	} else {
		v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v141 != 0 {
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v143 != 0 {
				v148 = int32(0)
			} else {
				v148 = int32(base.Ui32(l2&int32(8388608)) >> (uint(int32(23)) % 32))
			}
		} else {
			v148 = int32(base.Ui32(l2&int32(8388608)) >> (uint(int32(23)) % 32))
		}
		return v148
	}
}
func F__ZN15Field_timestamp5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	v10 = m.G0
	v12 = v10 - int32(576)
	m.G0 = v12
	base.MemoryFill(m, v12+int32(52), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 572, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 568, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 564, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = int32(16058220)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v24 != 0 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
		v30 = v25
	} else {
		v26 = m.G1
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
		v30 = v29
	}
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1880, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1884, 1))))
	if v34&int32(4) != 0 {
		v37 = int32(64)
	} else {
		v37 = int32(32)
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 304, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		return int32(0)
	} else {
		v51 = F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, v12, v30, v12+int32(36), l1, l2, l3, v37|v31&int32(16777216)|int32(8388608))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if v51 != 0 {
				v57 = int32(-2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v57
				v59 = v57
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
				if v54 != 0 {
					v59 = v54
				} else {
					v57 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v57
					v59 = v57
				}
			}
			switch int32(base.Ui32(v37)>>(uint(int32(5))%32))&int32(3) - int32(1) {
			case 0:
				if v59 != int32(1) {
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v40)<<(uint(int32(3))%32))), 18548192, 4)))
					v85 = base.I32_rem_s(v79, v84)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v79 - v85
				}
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
				v98 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v30, v12, v12+int32(48), v97)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(576)
					return v98
				}
			case 1:
				if v59 != int32(1) {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
					v98 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v30, v12, v12+int32(48), v97)
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(576)
						return v98
					}
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, v12, v30, v40, v12+int32(36))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
						v98 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v30, v12, v12+int32(48), v97)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							m.G0 = v12 + int32(576)
							return v98
						}
					}
				}
			case 2:
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
				v98 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v30, v12, v12+int32(48), v97)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(576)
					return v98
				}
			default:
				if v59 != int32(1) {
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v40)<<(uint(int32(3))%32))), 18548192, 4)))
					v74 = base.I32_rem_s(v68, v73)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v68 - v74
				}
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
				v98 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v30, v12, v12+int32(48), v97)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					m.G0 = v12 + int32(576)
					return v98
				}
			}
		}
	}
}
func F__ZN15Field_timestamp5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(40), int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 560, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(16058324)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v18 != 0 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v24 = v19
	} else {
		v20 = m.G1
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
		v24 = v23
	}
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
	v26 = int32(4)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1884, 1))))
	if v32&v26 != 0 {
		v35 = int32(64)
	} else {
		v35 = int32(32)
	}
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 304, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		return int32(0)
	} else {
		v47 = F__ZN8DatetimeC2EP3THDPid11date_mode_tj(m, v8+v26, v24, v8+int32(572), l1, v35|v25&int32(16777216)|int32(8388608), v43)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 572, 4)))
			v52 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v24, v47, v8+int32(40), v51)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(576)
				return v52
			}
		}
	}
}
func F__ZN15Field_timestamp7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v15 int32
	_ = v15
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
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int64
	_ = v47
	var v50 int64
	_ = v50
	var v58 int64
	_ = v58
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v15 = v10
	} else {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
		v15 = v14
	}
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1884, 1))))
	if v20&int32(4) != 0 {
		v23 = int32(64)
	} else {
		v23 = int32(32)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 428, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(12), v23|int32(16777216))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int64(0)
	} else {
		if v28 == int32(0) {
			v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))))
			v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))))
			v58 = v34 + (base.I64_extend_i32_u(v35*int32(100)) + (base.I64_extend_i32_u(v39*int32(10000)) + (base.I64_extend_i32_u(v43*int32(1000000)) + (v47*int64(100000000) + v50*int64(10000000000)))))
		} else {
			v58 = int64(0)
		}
		m.G0 = v7 + int32(48)
		return v58
	}
}
func F__ZN15field_ulonglong11get_min_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	v7 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v3, int32(1), v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
