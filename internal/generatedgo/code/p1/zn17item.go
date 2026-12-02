package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Item_date_literal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
				if v25 == int32(0) {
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
		if v25 == int32(0) {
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
func F__ZN17Item_datetimefunc7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1880, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v15, l0, v16&int32(58720256)|v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
		if v30 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(1)
		} else {
		}
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v35
		base.Simd_p_fx128(m, v8)
		if v35 == int32(1) {
			v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v51) <= base.Ui32(int32(29)) {
				v57 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v57 != 0 {
					} else {
						v60 = v8 + int32(8)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
						v65 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v65)
						v67 = int32(100)
						v68 = base.I32_div_u_s(v64, v67)
						v71 = int32(1)
						v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68&int32(255)<<(uint(v71)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v73)
						v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v64-v68*v67)&int32(65535)<<(uint(v71)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))) = uint16(v82)
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v65)
						v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v71)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 5, 2))) = uint16(v89)
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 1))))
						v92 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10, 1))) = uint8(v92)
						v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v71)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v96)
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))))
						v99 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 13, 1))) = uint8(v99)
						v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(v71)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 11, 2))) = uint16(v103)
						if v48 == int32(39) {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
							if v109 != 0 {
								v110 = int32(6)
							} else {
								v110 = int32(0)
							}
							v111 = v110
						} else {
							v111 = v48
						}
						v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
						v113 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))) = uint8(v113)
						v115 = int32(1)
						v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(v115)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 14, 2))) = uint16(v117)
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 1))))
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(v115)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 17, 2))) = uint16(v122)
						if v111 != 0 {
							v124 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))) = uint8(v124)
							v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
							v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v111)<<(uint(int32(3))%32))), 18548192, 8)))
							v132 = base.I64_div_s(v126, v131)
							v136 = F_fmt_usec(m, base.I32_wrap_i64(v132), v61+int32(20), v111)
							mBase = m.M
							v139 = v136
						} else {
							v139 = v61 + int32(19)
						}
						v140 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v139 - v61
					}
					v144 = l1
					m.G0 = v8 + int32(80)
					return v144
				}
			} else {
				v60 = v8 + int32(8)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 2))))
				v65 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v65)
				v67 = int32(100)
				v68 = base.I32_div_u_s(v64, v67)
				v71 = int32(1)
				v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68&int32(255)<<(uint(v71)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v73)
				v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v64-v68*v67)&int32(65535)<<(uint(v71)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))) = uint16(v82)
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v65)
				v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v71)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 5, 2))) = uint16(v89)
				v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 1))))
				v92 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10, 1))) = uint8(v92)
				v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v71)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v96)
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 1))))
				v99 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 13, 1))) = uint8(v99)
				v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(v71)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 11, 2))) = uint16(v103)
				if v48 == int32(39) {
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
					if v109 != 0 {
						v110 = int32(6)
					} else {
						v110 = int32(0)
					}
					v111 = v110
				} else {
					v111 = v48
				}
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
				v113 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))) = uint8(v113)
				v115 = int32(1)
				v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(v115)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 14, 2))) = uint16(v117)
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 1))))
				v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(v115)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 17, 2))) = uint16(v122)
				if v111 != 0 {
					v124 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))) = uint8(v124)
					v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
					v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v111)<<(uint(int32(3))%32))), 18548192, 8)))
					v132 = base.I64_div_s(v126, v131)
					v136 = F_fmt_usec(m, base.I32_wrap_i64(v132), v61+int32(20), v111)
					mBase = m.M
					v139 = v136
				} else {
					v139 = v61 + int32(19)
				}
				v140 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v139 - v61
				v144 = l1
				m.G0 = v8 + int32(80)
				return v144
			}
		} else {
			v144 = int32(0)
			m.G0 = v8 + int32(80)
			return v144
		}
	}
}
func F__ZN17Item_func_between16get_func_mm_treeEP15RANGE_OPT_PARAMP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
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
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if l3 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		if v7&int32(1) != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v16 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), v11)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v16 == int32(0) {
					return int32(0)
				} else {
					v25 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(7), v14)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v27 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v16, v25)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							return v27
						}
					}
				}
			}
		} else {
			v31 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(6), v11)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if v31 == int32(0) {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
					v40 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(5), v39)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v42 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v31, v40)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							return v42
						}
					}
				}
			}
		}
	} else {
		v48 = base.B2i32(l3 == int32(1))
		if l3 == int32(1) {
			v49 = int32(7)
		} else {
			v49 = int32(4)
		}
		if l3 == int32(1) {
			v52 = int32(5)
		} else {
			v52 = int32(6)
		}
		if v7&int32(1) != 0 {
			v55 = v49
		} else {
			v55 = v52
		}
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
		v58 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, v55, v57)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return int32(0)
		} else {
			return v58
		}
	}
}
func F__ZN17Item_func_between18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v31 int64
	_ = v31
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
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 == int32(0) {
		v54 = v11
		m.G0 = v9 + int32(32)
		return v54
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		if v18 == int32(0) {
			v54 = v11
			m.G0 = v9 + int32(32)
			return v54
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			if v21 == int32(0) {
				v54 = v11
				m.G0 = v9 + int32(32)
				return v54
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v9 + int32(20)
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549688, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v31
				v39 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m, l0+int32(132), v9+int32(8), v14, int32(3), int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v39 != 0 {
						v54 = v11
						m.G0 = v9 + int32(32)
						return v54
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 664, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v43, l0)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							if v46 != 0 {
								v54 = v11
								m.G0 = v9 + int32(32)
								return v54
							} else {
								F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m, l0, l1, v9+int32(16))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									v54 = int32(0)
									m.G0 = v9 + int32(32)
									return v54
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN17Item_func_between22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 888, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v10
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
		F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m, l0+int32(84), l1, v8+int32(4), l3)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZN17Item_func_between5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 292, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v5, l1, l2, v8+int32(1))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v14 == int32(1) {
				v19 = F__ZN6String6appendEPKcm(m, l1, int32(8443968), int32(4))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					v23 = F__ZN6String6appendEPKcm(m, l1, int32(8920274), int32(9))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4)))
						v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v26, l1, l2, v29)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								v35 = F__ZN6String6appendEPKcm(m, l1, int32(8924554), int32(5))
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 292, 4)))
									v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l0)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return
									} else {
										F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v38, l1, l2, v41)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v23 = F__ZN6String6appendEPKcm(m, l1, int32(8920274), int32(9))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 292, 4)))
					v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v26, l1, l2, v29)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							v35 = F__ZN6String6appendEPKcm(m, l1, int32(8924554), int32(5))
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 292, 4)))
								v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l0)
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return
								} else {
									F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v38, l1, l2, v41)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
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
func F__ZN17Item_func_ceiling7time_opEP3THDP13st_mysql_time(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = int32(1)
	v15 = base.AtomicLoad32_8u(m, int32(27461960), int32(0))
	if v15&v12 != 0 {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27461952, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v34
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v34
		F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, l2, l1, v10+int32(28), v32, v10+int32(8))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
			if v45 != int32(2) {
				v139 = v12
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
				if v49 != 0 {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548240, 0, 4)))
					v52 = base.I32_rem_s(v48, v51)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v48 - v52
					v55 = int32(0)
					if v48 != v52 {
						v139 = v55
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						if v57 != 0 {
							v139 = v55
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							if v58 != 0 {
								v139 = v55
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
								if v59 != 0 {
									v139 = v55
								} else {
									v60 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v60)
									v139 = v55
								}
							}
						}
					}
				} else {
					if v48 == int32(0) {
						v139 = int32(0)
					} else {
						v67 = v10 + int32(16)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
						v75 = base.I32_div_u_s(int32(1000000499), int32(1000))
						v76 = v71 + v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v76
						if base.Ui32(v76) < base.Ui32(int32(1000000)) {
						} else {
							v81 = base.I32_rem_u_s(v76, int32(1000000))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v81
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
							if base.Ui32(v83) <= base.Ui32(int32(58)) {
								v89 = v83 + int32(1)
							} else {
								v89 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v89
							if base.Ui32(v83) < base.Ui32(int32(59)) {
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								if base.Ui32(v93) <= base.Ui32(int32(58)) {
									v99 = v93 + int32(1)
								} else {
									v99 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v99
								if base.Ui32(v93) < base.Ui32(int32(59)) {
								} else {
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									v105 = v103 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v105
									if base.Ui32(v105) < base.Ui32(int32(839)) {
									} else {
										v109, v109__h = 0x3b00000346, 0xf423f0000003b
										base.Simd_p_v128_store(m, l2, int32(12), v109, v109__h)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v112 | int32(2)
									}
								}
							}
						}
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 48, 18548192, 4)))
						v123 = base.I32_rem_s(v117, v122)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v117 - v123
						if v123 != v117 {
						} else {
							v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
							if v127 == int32(0) {
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
								if v130 != 0 {
								} else {
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									if v131 != 0 {
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if v132 != 0 {
										} else {
											v133 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v133)
										}
									}
								}
							}
						}
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
						v139 = base.B2i32(v135 != int32(2))
					}
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v139)
			m.G0 = v10 + int32(32)
			return v139
		}
	} else {
		v19 = F___cxa_guard_acquire(m, int32(27461960))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27461952, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v34
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v34
				F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, l2, l1, v10+int32(28), v32, v10+int32(8))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					if v45 != int32(2) {
						v139 = v12
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
						if v49 != 0 {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548240, 0, 4)))
							v52 = base.I32_rem_s(v48, v51)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v48 - v52
							v55 = int32(0)
							if v48 != v52 {
								v139 = v55
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
								if v57 != 0 {
									v139 = v55
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
									if v58 != 0 {
										v139 = v55
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if v59 != 0 {
											v139 = v55
										} else {
											v60 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v60)
											v139 = v55
										}
									}
								}
							}
						} else {
							if v48 == int32(0) {
								v139 = int32(0)
							} else {
								v67 = v10 + int32(16)
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
								v75 = base.I32_div_u_s(int32(1000000499), int32(1000))
								v76 = v71 + v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v76
								if base.Ui32(v76) < base.Ui32(int32(1000000)) {
								} else {
									v81 = base.I32_rem_u_s(v76, int32(1000000))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v81
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									if base.Ui32(v83) <= base.Ui32(int32(58)) {
										v89 = v83 + int32(1)
									} else {
										v89 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v89
									if base.Ui32(v83) < base.Ui32(int32(59)) {
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										if base.Ui32(v93) <= base.Ui32(int32(58)) {
											v99 = v93 + int32(1)
										} else {
											v99 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v99
										if base.Ui32(v93) < base.Ui32(int32(59)) {
										} else {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
											v105 = v103 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v105
											if base.Ui32(v105) < base.Ui32(int32(839)) {
											} else {
												v109, v109__h = 0x3b00000346, 0xf423f0000003b
												base.Simd_p_v128_store(m, l2, int32(12), v109, v109__h)
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v112 | int32(2)
											}
										}
									}
								}
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 48, 18548192, 4)))
								v123 = base.I32_rem_s(v117, v122)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v117 - v123
								if v123 != v117 {
								} else {
									v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
									if v127 == int32(0) {
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
										if v130 != 0 {
										} else {
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											if v131 != 0 {
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
												if v132 != 0 {
												} else {
													v133 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v133)
												}
											}
										}
									}
								}
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
								v139 = base.B2i32(v135 != int32(2))
							}
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v139)
					m.G0 = v10 + int32(32)
					return v139
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27461952, 0, 8))) = int64(33554468)
				F___cxa_guard_release(m, int32(27461960))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27461952, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v34
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v34
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, l2, l1, v10+int32(28), v32, v10+int32(8))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
						if v45 != int32(2) {
							v139 = v12
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
							if v49 != 0 {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548240, 0, 4)))
								v52 = base.I32_rem_s(v48, v51)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v48 - v52
								v55 = int32(0)
								if v48 != v52 {
									v139 = v55
								} else {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
									if v57 != 0 {
										v139 = v55
									} else {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										if v58 != 0 {
											v139 = v55
										} else {
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
											if v59 != 0 {
												v139 = v55
											} else {
												v60 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v60)
												v139 = v55
											}
										}
									}
								}
							} else {
								if v48 == int32(0) {
									v139 = int32(0)
								} else {
									v67 = v10 + int32(16)
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
									v75 = base.I32_div_u_s(int32(1000000499), int32(1000))
									v76 = v71 + v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v76
									if base.Ui32(v76) < base.Ui32(int32(1000000)) {
									} else {
										v81 = base.I32_rem_u_s(v76, int32(1000000))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v81
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
										if base.Ui32(v83) <= base.Ui32(int32(58)) {
											v89 = v83 + int32(1)
										} else {
											v89 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v89
										if base.Ui32(v83) < base.Ui32(int32(59)) {
										} else {
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											if base.Ui32(v93) <= base.Ui32(int32(58)) {
												v99 = v93 + int32(1)
											} else {
												v99 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v99
											if base.Ui32(v93) < base.Ui32(int32(59)) {
											} else {
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
												v105 = v103 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v105
												if base.Ui32(v105) < base.Ui32(int32(839)) {
												} else {
													v109, v109__h = 0x3b00000346, 0xf423f0000003b
													base.Simd_p_v128_store(m, l2, int32(12), v109, v109__h)
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v112 | int32(2)
												}
											}
										}
									}
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 48, 18548192, 4)))
									v123 = base.I32_rem_s(v117, v122)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v117 - v123
									if v123 != v117 {
									} else {
										v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))))
										if v127 == int32(0) {
										} else {
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
											if v130 != 0 {
											} else {
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
												if v131 != 0 {
												} else {
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
													if v132 != 0 {
													} else {
														v133 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v133)
													}
												}
											}
										}
									}
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
									v139 = base.B2i32(v135 != int32(2))
								}
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v139)
						m.G0 = v10 + int32(32)
						return v139
					}
				}
			}
		}
	}
}
func F__ZN17Item_func_charset18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(3)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403932, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v11&int32(4096) != 0 {
		v14 = int32(223)
	} else {
		v14 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v19 = v17 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16 << (uint(int32(6)) % 32)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 168, 4)))
		v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, v28, v25)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v36
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 92, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v39)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v42, v39)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v48
					return int32(0)
				}
			}
		}
	}
}
func F__ZN17Item_func_curtime10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v6 = F__ZNK16Item_func_or_sum18check_fsp_or_errorEv(m, l0)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v12 = int32(1)
			return v12
		} else {
			v10 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v12 = v10
				return v12
			}
		}
	}
}
func F__ZN17Item_func_curtime18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v18 int64
	_ = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	v8 = int32(6)
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	if base.Ui32(v8) <= base.Ui32(v9) {
		v12 = v8
	} else {
		v12 = v9
	}
	v13 = base.I64_extend_i32_u(v12)
	if v9 != 0 {
		v18 = int64(11)
	} else {
		v18 = int64(10)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v13<<(uint(int64(32))%64) | (v18 + v13)
	return int32(0)
}
func F__ZN17Item_func_history5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 860, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v7+int32(4), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v17 = F__ZN6String6appendEPKcm(m, l1, v15, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v19)
			v24 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 296, 4)))
				m.T0[v29].(func(*base.Module, int32, int32, int32))(m, v27, l1, l2)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					v32 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v32)
					v37 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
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
func F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v50 int64
	_ = v50
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	v4 = l3
	v6 = l5
	v7 = int64(0)
	v8 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v9 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v9
	v11 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 1))) = uint8(v9)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 8))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v8 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 70, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4))) = int32(16744432)
	v41, v41__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(136), v41, v41__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 2))) = uint16(v11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 161, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = l4
	v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16743532)
	v55 = v50 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))) != 0 {
		v60 = int32(-1)
	} else {
		v60 = base.I32_wrap_i64(v55)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v60
	return v8
}
func F__ZN17Item_func_isvalidD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16463044)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16483060)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16483060)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
func F__ZN17Item_func_nextval7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int64
	_ = v232
	var v233 int64
	_ = v233
	var v234 int32
	_ = v234
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v248 int64
	_ = v248
	var v250 int64
	_ = v250
	var v254 int64
	_ = v254
	var v257 int64
	_ = v257
	var v263 int64
	_ = v263
	var v265 int64
	_ = v265
	var v267 int64
	_ = v267
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v273 int64
	_ = v273
	var v275 int64
	_ = v275
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v281 int64
	_ = v281
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v287 int64
	_ = v287
	var v289 int64
	_ = v289
	var v291 int64
	_ = v291
	var v293 int64
	_ = v293
	var v296 int64
	_ = v296
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v300 int64
	_ = v300
	var v303 int64
	_ = v303
	var v304 int64
	_ = v304
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v316 int64
	_ = v316
	var v318 int64
	_ = v318
	var v319 int64
	_ = v319
	var v322 int64
	_ = v322
	var v324 int64
	_ = v324
	var v326 int64
	_ = v326
	var v329 int64
	_ = v329
	var v332 int64
	_ = v332
	var v338 int64
	_ = v338
	var v340 int64
	_ = v340
	var v341 int64
	_ = v341
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v358 int32
	_ = v358
	var v373 int32
	_ = v373
	var v379 int64
	_ = v379
	var v383 int64
	_ = v383
	var v386 int64
	_ = v386
	var v390 int32
	_ = v390
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int64
	_ = v405
	var v409 int64
	_ = v409
	var v415 int64
	_ = v415
	var v417 int64
	_ = v417
	var v422 int64
	_ = v422
	var v424 int64
	_ = v424
	var v426 int64
	_ = v426
	var v432 int64
	_ = v432
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v571 int64
	_ = v571
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587, v587__h uint64
	_, _ = v587, v587__h
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v619 int32
	_ = v619
	var v620 int64
	_ = v620
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v650 int64
	_ = v650
	var v652 int32
	_ = v652
	var v667 int64
	_ = v667
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v700 int64
	_ = v700
	v2 = int64(0)
	v20 = m.G0
	v22 = v20 - int32(128)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v22 + int32(128)
	return v700
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(116))), 0, 4))) = v24 + int32(785)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 776, 2))))
	v46 = v44 - int32(1)
	goto L9
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 564, 4)))
	if v26&int32(8) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v31
	F_my_error(m, int32(4090), int32(0), v22)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return int64(0)
L8:
	;
	v700 = v2
	goto L1
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(18519724)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 2))) = uint16(v52)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v22 + int32(32)
	if v59 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))))
	if v673 != int32(1) {
		v700 = v667
		goto L1
	} else {
		goto L245
	}
L11:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v65)
	v667 = v2
	goto L10
L12:
	;
	goto L13
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	goto L15
L14:
	;
	if v101 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 552, 4)))
	if v69 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v638 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v638)
	v667 = v2
	goto L10
L17:
	;
	v619 = int32(m.ExcTag)
	v620 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))))
	if v623 == int32(1) {
		goto L233
	} else {
		goto L234
	}
L18:
	;
	v72 = F__ZN13Binary_string4copyEPKcm(m, v22+int32(12), v67, v46)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	v87 = v46
	v88 = v67
	goto L20
L20:
	;
	v90 = v58 + int32(7332)
	v91 = F_my_hash_search(m, v90, v88, v87)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L17
	} else {
		goto L25
	}
L21:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 127, 1))) = uint8(v74)
	v81 = F__ZN6String6appendEPKcm(m, v22+int32(8), v22+int32(127), int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4))) = v83
	v87 = v46 + int32(1)
	v88 = v83
	goto L20
L23:
	;
	F_my_free(m, int32(0))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L17
	} else {
		goto L232
	}
L24:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 1))) = uint8(v120)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 752, 4)))
	v128 = v22 + int32(120)
	v129 = m.G0
	v131 = v129 - int32(16)
	m.G0 = v131
	v134 = v126 + int32(168)
	v152 = int32(0)
	goto L40
L25:
	;
	if v91 != 0 {
		v118 = v91
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v95 = F_my_memdup(m, v93, v87, int32(16))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4))) = v95
	if v95 == int32(0) {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v101 = F__Znwm(m, int32(40))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L17
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v95
	v105 = F_my_hash_insert(m, v90, v101)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	if v105 == int32(0) {
		v118 = v101
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	F_my_free(m, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L17
	} else {
		goto L36
	}
L35:
	;
	goto L14
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	m.G0 = v131 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 8))) = v571
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 236, 4)))
	v586 = int32(0)
	base.Simd_p_fx136(m, v585, v118)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
	if v590 == v586 {
		v667 = v571
		goto L10
	} else {
		goto L231
	}
L38:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v536 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 1248, 1))) = uint8(v536)
	goto L219
L39:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v484 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 1248, 1))) = uint8(v484)
	goto L205
L40:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 4)))
	v155 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v155
	if v152&int32(1) == v155 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 2324, 4)))
	v438 = F__ZN19sequence_definition5writeEP5TABLEb(m, v126, v124, base.B2i32(v435 != int32(0)))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L17
	} else {
		goto L187
	}
L42:
	;
	v163 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v163 != int32(10) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 144, 8)))
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 140, 1))))
	if v234 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L45:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v230 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 1248, 1))) = uint8(v230)
	goto L44
L46:
	;
	goto L45
L47:
	;
	v168 = int32(-100)
	goto L48
L48:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v170 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v183 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v183 != int32(10) {
		goto L46
	} else {
		goto L56
	}
L50:
	;
	goto L49
L51:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v173 != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v174 = base.AtomicFence(m)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v175 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v178 != 0 {
		goto L50
	} else {
		goto L54
	}
L54:
	;
	v179 = base.AtomicFence(m)
	v181 = v168 + int32(2)
	if v181 != 0 {
		v168 = v181
		goto L48
	} else {
		goto L55
	}
L55:
	;
	goto L50
L56:
	;
	goto L57
L57:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v189 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L46
L59:
	;
	v223 = F___pthread_rwlock_trywrlock(m, v134)
	mBase = m.M
	if v223 == int32(10) {
		goto L57
	} else {
		goto L69
	}
L60:
	;
	goto L61
L61:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v199 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v195, v195+int32(1))
	if v195 != v199 {
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v202 = v189 | int32(-2147483648)
	v204 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v189, v202)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v206 = F___timedwait(m, v134, v202)
	mBase = m.M
	goto L64
L63:
	;
	goto L62
L64:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v214 = base.AtomicRmwCmpxchg32(m, v134, int32(4), v210, v210-int32(1))
	if v210 != v214 {
		goto L64
	} else {
		goto L66
	}
L65:
	;
	if v206 == int32(0) {
		goto L59
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	if v206 != int32(27) {
		goto L46
	} else {
		goto L68
	}
L68:
	;
	goto L59
L69:
	;
	goto L58
L70:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 1))))
	if v298 != 0 {
		goto L39
	} else {
		goto L111
	}
L71:
	;
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v283 = v281 - int64(1)
	v284 = v233 + v232
	if base.Ui64(v233) < base.Ui64(v281-v232) {
		goto L101
	} else {
		goto L102
	}
L72:
	;
	if v232 <= int64(0) {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if int64(0) < v232 {
		goto L82
	} else {
		goto L83
	}
L75:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
	if base.Ui64(v239-v232) < base.Ui64(v233) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v248
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if base.Ui64(v233) < base.Ui64(v250) {
		goto L38
	} else {
		goto L81
	}
L77:
	;
	v248 = v239 + int64(1)
	goto L76
L78:
	;
	v242 = v233 + v232
	if base.Ui64(v239) < base.Ui64(v242) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	if base.Ui64(v233) <= base.Ui64(v239) {
		v248 = v242
		goto L76
	} else {
		goto L80
	}
L80:
	;
	goto L77
L81:
	;
	v296 = v250
	goto L70
L82:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
	if v254-v232 < v233 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v269 = v267 - int64(1)
	v270 = v233 + v232
	if v233 < v267-v232 {
		goto L91
	} else {
		goto L92
	}
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v263
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if v233 < v265 {
		goto L38
	} else {
		goto L90
	}
L86:
	;
	v263 = v254 + int64(1)
	goto L85
L87:
	;
	v257 = v233 + v232
	if v254 < v257 {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if v233 <= v254 {
		v263 = v257
		goto L85
	} else {
		goto L89
	}
L89:
	;
	goto L86
L90:
	;
	v296 = v265
	goto L70
L91:
	;
	v273 = v269
	goto L93
L92:
	;
	v273 = v270
	goto L93
L93:
	;
	if v270 < v267 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v275 = v269
	goto L96
L95:
	;
	v275 = v273
	goto L96
L96:
	;
	if v233 < v267 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v277 = v269
	goto L99
L98:
	;
	v277 = v275
	goto L99
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v277
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if v233 <= v279 {
		v296 = v279
		goto L70
	} else {
		goto L100
	}
L100:
	;
	goto L38
L101:
	;
	v287 = v283
	goto L103
L102:
	;
	v287 = v284
	goto L103
L103:
	;
	if base.Ui64(v284) < base.Ui64(v281) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v289 = v283
	goto L106
L105:
	;
	v289 = v287
	goto L106
L106:
	;
	if base.Ui64(v233) < base.Ui64(v281) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v291 = v283
	goto L109
L108:
	;
	v291 = v289
	goto L109
L109:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v291
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
	if base.Ui64(v293) < base.Ui64(v233) {
		goto L38
	} else {
		goto L110
	}
L110:
	;
	v296 = v293
	goto L70
L111:
	;
	v299 = int64(1)
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 88, 8)))
	if base.Ui64(v300) <= base.Ui64(v299) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v303 = v299
	goto L114
L113:
	;
	v303 = v300
	goto L114
L114:
	;
	v304 = v303 * v232
	if v234 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v349
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
	v355 = v353 + int64(1)
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v358 = base.B2i32(v304 <= int64(0))
	if v304 <= int64(0) {
		goto L152
	} else {
		goto L153
	}
L116:
	;
	if int64(0) < v304 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	goto L118
L118:
	;
	if int64(0) < v304 {
		goto L135
	} else {
		goto L136
	}
L119:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
	if base.Ui64(v307-v304) < base.Ui64(v296) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v318 = v316 - int64(1)
	v319 = v304 + v296
	if base.Ui64(v296) < base.Ui64(v316-v304) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v349 = v307 + int64(1)
	goto L115
L123:
	;
	v310 = v304 + v296
	if base.Ui64(v307) < base.Ui64(v310) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	if base.Ui64(v296) <= base.Ui64(v307) {
		v349 = v310
		goto L115
	} else {
		goto L125
	}
L125:
	;
	goto L122
L126:
	;
	v322 = v318
	goto L128
L127:
	;
	v322 = v319
	goto L128
L128:
	;
	if base.Ui64(v319) < base.Ui64(v316) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v324 = v318
	goto L131
L130:
	;
	v324 = v322
	goto L131
L131:
	;
	if base.Ui64(v296) < base.Ui64(v316) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v326 = v318
	goto L134
L133:
	;
	v326 = v324
	goto L134
L134:
	;
	v349 = v326
	goto L115
L135:
	;
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
	if v329-v304 < v296 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	goto L137
L137:
	;
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
	v340 = v338 - int64(1)
	v341 = v304 + v296
	if v296 < v338-v304 {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	v349 = v329 + int64(1)
	goto L115
L139:
	;
	v332 = v304 + v296
	if v329 < v332 {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	if v296 <= v329 {
		v349 = v332
		goto L115
	} else {
		goto L141
	}
L141:
	;
	goto L138
L142:
	;
	v344 = v340
	goto L144
L143:
	;
	v344 = v341
	goto L144
L144:
	;
	if v341 < v338 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v346 = v340
	goto L147
L146:
	;
	v346 = v344
	goto L147
L147:
	;
	if v296 < v338 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v348 = v340
	goto L150
L149:
	;
	v348 = v346
	goto L150
L150:
	;
	v349 = v348
	goto L115
L151:
	;
	goto L41
L152:
	;
	if base.Ui64(v233) <= base.Ui64(v356-int64(1)) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	if base.Ui64(v355) <= base.Ui64(v233) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	if v234 != 0 {
		goto L151
	} else {
		goto L155
	}
L155:
	;
	goto L152
L156:
	;
	if v304 <= int64(0) {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	if int64(0) < v304 {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	if v234 != 0 {
		goto L151
	} else {
		goto L159
	}
L159:
	;
	goto L156
L160:
	;
	if int64(0) < v304 {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	if v353 < v233 {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	if v234 == int32(0) {
		goto L151
	} else {
		goto L163
	}
L163:
	;
	goto L160
L164:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 128, 1))))
	if (v152|(v373^int32(-1)))&int32(1) != 0 {
		goto L39
	} else {
		goto L168
	}
L165:
	;
	if v233 < v356 {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	if v234 == int32(0) {
		goto L151
	} else {
		goto L167
	}
L167:
	;
	goto L164
L168:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 144, 8))) = v379
	if int64(0) < v232 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v383 = v356
	goto L171
L170:
	;
	v383 = v353
	goto L171
L171:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v383
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v383
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 96, 8))) = v386 + int64(1)
	v390 = int32(1)
	if v379 != int64(0) {
		v152 = v390
		goto L40
	} else {
		goto L172
	}
L172:
	;
	v394 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 144, 8))) = v394
	if v394 != int64(1) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401000, 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400996, 0, 4)))
	v403 = base.I32_rem_u_s(v400, v402)
	v405 = base.I64_extend_i32_u(v403)
	goto L175
L174:
	;
	v405 = int64(0)
	goto L175
L175:
	;
	if v234 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L176:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v432
	v152 = v390
	goto L40
L177:
	;
	v432 = v355
	goto L176
L178:
	;
	v409 = base.I64_rem_s(v383, v394)
	v415 = base.I64_rem_s(v394+v405-(v409+v409>>(uint(int64(63))%64)&v394), v394)
	if v353 < v383 {
		goto L177
	} else {
		goto L181
	}
L179:
	;
	goto L180
L180:
	;
	v422 = base.I64_rem_u_s(v383, v394)
	v424 = base.I64_rem_s(v394+v405-v422, v394)
	if base.Ui64(v353) < base.Ui64(v383) {
		goto L177
	} else {
		goto L184
	}
L181:
	;
	v417 = v383 + v415
	if v353 < v417 {
		goto L177
	} else {
		goto L182
	}
L182:
	;
	if v353-v415 < v383 {
		goto L177
	} else {
		goto L183
	}
L183:
	;
	v432 = v417
	goto L176
L184:
	;
	v426 = v383 + v424
	if base.Ui64(v353) < base.Ui64(v426) {
		goto L177
	} else {
		goto L185
	}
L185:
	;
	if base.Ui64(v383) <= base.Ui64(v353-v424) {
		v432 = v426
		goto L176
	} else {
		goto L186
	}
L186:
	;
	goto L177
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v438
	if v438 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 8))) = v233
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v296
	goto L190
L189:
	;
	goto L190
L190:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v444 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 1248, 1))) = uint8(v444)
	goto L192
L191:
	;
	v571 = v233
	goto L37
L192:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v457 = int32(1)
	v461 = v456 & int32(2147483647)
	if v461 != v457 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	if v468 != 0 {
		goto L201
	} else {
		goto L202
	}
L194:
	;
	v464 = v456 - v457
	goto L196
L195:
	;
	v464 = int32(0)
	goto L196
L196:
	;
	if v461 != int32(2147483647) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v468 = v464
	goto L199
L198:
	;
	v468 = int32(0)
	goto L199
L199:
	;
	v470 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v456, v468)
	if v470 != v456 {
		goto L192
	} else {
		goto L200
	}
L200:
	;
	goto L193
L201:
	;
	goto L191
L202:
	;
	v472 = int32(0)
	if base.B2i32(v455 == v472)&base.B2i32(v472 <= v456) != 0 {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v461)
	mBase = m.M
	goto L201
L204:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 344, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v519
	F_my_error(m, int32(4084), int32(0), v131)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L17
	} else {
		goto L217
	}
L205:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v497 = int32(1)
	v501 = v496 & int32(2147483647)
	if v501 != v497 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v508 != 0 {
		goto L214
	} else {
		goto L215
	}
L207:
	;
	v504 = v496 - v497
	goto L209
L208:
	;
	v504 = int32(0)
	goto L209
L209:
	;
	if v501 != int32(2147483647) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v508 = v504
	goto L212
L211:
	;
	v508 = int32(0)
	goto L212
L212:
	;
	v510 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v496, v508)
	if v510 != v496 {
		goto L205
	} else {
		goto L213
	}
L213:
	;
	goto L206
L214:
	;
	goto L204
L215:
	;
	v512 = int32(0)
	if base.B2i32(v495 == v512)&base.B2i32(v512 <= v496) != 0 {
		goto L214
	} else {
		goto L216
	}
L216:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v501)
	mBase = m.M
	goto L214
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = int32(4084)
	v529 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 1))) = uint8(v529)
	v571 = int64(0)
	goto L37
L218:
	;
	v571 = v233
	goto L37
L219:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v549 = int32(1)
	v553 = v548 & int32(2147483647)
	if v553 != v549 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	if v560 != 0 {
		goto L228
	} else {
		goto L229
	}
L221:
	;
	v556 = v548 - v549
	goto L223
L222:
	;
	v556 = int32(0)
	goto L223
L223:
	;
	if v553 != int32(2147483647) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v560 = v556
	goto L226
L225:
	;
	v560 = int32(0)
	goto L226
L226:
	;
	v562 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v548, v560)
	if v562 != v548 {
		goto L219
	} else {
		goto L227
	}
L227:
	;
	goto L220
L228:
	;
	goto L218
L229:
	;
	v564 = int32(0)
	if base.B2i32(v547 == v564)&base.B2i32(v564 <= v548) != 0 {
		goto L228
	} else {
		goto L230
	}
L230:
	;
	F___wasilibc_futex_wake_wasix(m, v134, v553)
	mBase = m.M
	goto L228
L231:
	;
	v593 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v593)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 1))) = uint8(v593)
	v667 = v571
	goto L10
L232:
	;
	goto L16
L233:
	;
	v626 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))) = uint8(v626)
	goto L236
L234:
	;
	goto L235
L235:
	;
	{
		m.ExcTag = uint32(v619)
		m.ExcVals[0] = uint64(v620)
		m.ExcPending = 1
	}
	goto L7
L236:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	F_my_free(m, v628)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	goto L235
L238:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L7
	} else {
		goto L240
	}
L239:
	;
	goto L237
L240:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L241:
	;
	v652 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v652)
	v667 = v2
	goto L10
L242:
	;
	F_dlfree(m, v101)
	mBase = m.M
	goto L241
L243:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v643 == int32(0) {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	v647 = F_malloc_usable_size(m, v101)
	mBase = m.M
	v650 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v647))
	goto L242
L245:
	;
	v676 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 1))) = uint8(v676)
	goto L246
L246:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	F_my_free(m, v678)
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	v700 = v667
	goto L1
L248:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L7
	} else {
		goto L250
	}
L249:
	;
	goto L247
L250:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Item_func_not_all15neg_transformerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v57 int64
	_ = v57
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(144))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = F__ZN4ItemC2EP3THD(m, v9, l1)
			mBase = m.M
			v22 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v22
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v22)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v21 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v40 = v38 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v42)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 132, 8))) = v28
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16227376)
			v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16226476)
			v62 = v57 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v62)>>(uint(int64(32))%64))) != 0 {
				v67 = int32(-1)
			} else {
				v67 = base.I32_wrap_i64(v62)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v67
		} else {
		}
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
		v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 324, 1))))
		v75 = int32(1)
		v76 = v74 ^ v75
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 324, 1))) = uint8(v76)
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 320, 4)))
		v80 = m.T0[v79].(func(*base.Module, int32) int32)(m, v75)
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 312, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 260, 4))) = v80
			return v9
		}
	}
}
func F__ZN17Item_func_replace7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN17Item_func_replace16val_str_internalEP6Stringb(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN17Item_func_reverseD0Ev(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16540496)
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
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
func F__ZN17Item_func_soundex7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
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
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = l0 + int32(128)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
	if v30 != 0 {
		v351 = int32(0)
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v15 + int32(16)
	return v351
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v36 = v34 << (uint(int32(2)) % 32)
	if base.Ui32(v36) < base.Ui32(v33) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v38 = v33
	goto L7
L6:
	;
	v38 = v36
	goto L7
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v56 = v54 + v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v15+int32(12), v54, v56)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L17
	}
L9:
	;
	if base.Ui32(v38) <= base.Ui32(v39) {
		v48 = v39
		v49 = v27
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v43 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v38)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	if v43 != 0 {
		v351 = v20
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v48 = v45
	v49 = v46
	goto L8
L15:
	;
	v196 = int32(1)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 20, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v15+int32(12), v192, v56)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L1
	} else {
		goto L55
	}
L16:
	;
	v192 = v114
	v194 = v150
	v195 = v153 + v51
	goto L15
L17:
	;
	if int32(0) < v59 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v63 = v48 + v51
	v66 = v59
	v67 = v54
	goto L21
L19:
	;
	goto L20
L20:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 880, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L53
	}
L21:
	;
	if v66 != int32(1) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	goto L20
L23:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v15+int32(12), v164, v56)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L51
	}
L24:
	;
	v164 = v67 + int32(1)
	goto L23
L25:
	;
	v114 = v66 + v67
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v115 <= int32(191) {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	if v78 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v81)), 1, 1))))
	if v83&int32(3) == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v89 = base.I32_extend8_s(v81)
	if base.Ui32(v89-int32(97)) < base.Ui32(int32(26)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v96 = v89 - int32(32)
	goto L31
L30:
	;
	v96 = v89
	goto L31
L31:
	;
	if base.Ui32(int32(-26)) <= base.Ui32(v96-int32(91)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126876, 0, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v96-int32(65))), 0, 1))))
	v107 = v106
	goto L34
L33:
	;
	v107 = int32(48)
	goto L34
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v96)
	v109 = int32(1)
	v192 = v67 + v109
	v194 = v107
	v195 = v51 + v109
	goto L15
L35:
	;
	if base.Ui32(int32(25)) < base.Ui32(v115&int32(-33)-int32(65)) {
		v164 = v114
		goto L23
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	if base.Ui32(v115-int32(97)) < base.Ui32(int32(26)) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	v130 = v115 - int32(32)
	goto L41
L40:
	;
	v130 = v115
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v130
	if base.Ui32(v130-int32(97)) < base.Ui32(int32(26)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v139 = v130 - int32(32)
	goto L44
L43:
	;
	v139 = v130
	goto L44
L44:
	;
	if base.Ui32(int32(-26)) <= base.Ui32(v139-int32(91)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126876, 0, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v139-int32(65))), 0, 1))))
	v150 = v149
	goto L47
L46:
	;
	v150 = int32(48)
	goto L47
L47:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v130, v51, v63)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	if int32(0) < v153 {
		goto L16
	} else {
		goto L49
	}
L49:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 880, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v351 = v159
	goto L3
L51:
	;
	if int32(0) < v170 {
		v66 = v170
		v67 = v164
		goto L21
	} else {
		goto L52
	}
L52:
	;
	goto L22
L53:
	;
	v351 = v188
	goto L3
L54:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v339 - v345
	v351 = l1
	goto L3
L55:
	;
	if int32(0) < v201 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v207 = v201
	v208 = v192
	v211 = v195
	v212 = v196
	v215 = v194
	goto L59
L57:
	;
	v317 = v195
	v318 = v196
	goto L58
L58:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v326 = v323 * (int32(4) - v318)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 52, 4)))
	m.T0[v329].(func(*base.Module, int32, int32, int32, int32))(m, v27, v317, v326, int32(48))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L1
	} else {
		goto L85
	}
L59:
	;
	if v207 != int32(1) {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	if base.Ui32(int32(3)) < base.Ui32(v306) {
		v339 = v305
		goto L54
	} else {
		goto L84
	}
L61:
	;
	goto L60
L62:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 20, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v15+int32(12), v292, v56)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L1
	} else {
		goto L82
	}
L63:
	;
	if base.Ui32(v242-int32(97)) < base.Ui32(int32(26)) {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v242 = v240
	v243 = v223
	goto L63
L65:
	;
	v230 = v207 + v208
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if int32(191) < v231 {
		v242 = v231
		v243 = v230
		goto L63
	} else {
		goto L69
	}
L66:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4)))
	if v219 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v223 = v208 + int32(1)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v224)), 1, 1))))
	if v226&int32(3) != 0 {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v292 = v223
	goto L62
L69:
	;
	if base.Ui32(int32(25)) < base.Ui32(v231&int32(-33)-int32(65)) {
		v292 = v230
		goto L62
	} else {
		goto L70
	}
L70:
	;
	v242 = v231
	v243 = v230
	goto L63
L71:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 20, 4)))
	v286 = m.T0[v285].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, v15+int32(12), v243, v56)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L1
	} else {
		goto L80
	}
L72:
	;
	v251 = v242 - int32(32)
	goto L74
L73:
	;
	v251 = v242
	goto L74
L74:
	;
	if base.Ui32(v251-int32(91)) < base.Ui32(int32(-26)) {
		v279 = v211
		v280 = v212
		v281 = v215
		goto L71
	} else {
		goto L75
	}
L75:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126876, 0, 4)))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+v251-int32(65))), 0, 1))))
	if v261 == int32(48) {
		v279 = v211
		v280 = v212
		v281 = v215
		goto L71
	} else {
		goto L76
	}
L76:
	;
	if v261 == v215&int32(255) {
		v279 = v211
		v280 = v212
		v281 = v215
		goto L71
	} else {
		goto L77
	}
L77:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 24, 4)))
	v270 = m.T0[v269].(func(*base.Module, int32, int32, int32, int32) int32)(m, v27, base.I32_extend8_s(v261), v211, v63)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L1
	} else {
		goto L78
	}
L78:
	;
	if v270 <= int32(0) {
		v305 = v211
		v306 = v212
		goto L61
	} else {
		goto L79
	}
L79:
	;
	v279 = v270 + v211
	v280 = v212 + int32(1)
	v281 = v261
	goto L71
L80:
	;
	if int32(0) < v286 {
		v207 = v286
		v208 = v243
		v211 = v279
		v212 = v280
		v215 = v281
		goto L59
	} else {
		goto L81
	}
L81:
	;
	v305 = v279
	v306 = v280
	goto L61
L82:
	;
	if int32(0) < v298 {
		v207 = v298
		v208 = v292
		goto L59
	} else {
		goto L83
	}
L83:
	;
	v305 = v211
	v306 = v212
	goto L61
L84:
	;
	v317 = v305
	v318 = v306
	goto L58
L85:
	;
	v339 = v326 + v317
	goto L54
}
func F__ZN17Item_func_sqlcode18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(11)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v9 = v7 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
	return v3
}
func F__ZN17Item_func_uuid_vxI6UUIDv1E10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v54 int64
	_ = v54
	var v59 float64
	_ = v59
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v82 int64
	_ = v82
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v140 int32
	_ = v140
	var v144 int64
	_ = v144
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v4) <= base.Ui32(int32(15)) {
		v8 = F__ZN13Binary_string10real_allocEm(m, l2, int32(16))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(16)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v20 = F___pthread_mutex_lock(m, int32(18999128))
			mBase = m.M
			v21 = F_my_interval_timer(m)
			mBase = m.M
			v23 = base.I64_div_u_s(v21, int64(100))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4)))
			v30 = v23 + v25 + base.I64_extend_i32_u(v28)
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999160, 0, 8)))
			if base.Ui64(v32) < base.Ui64(v30) {
				if v28 == int32(0) {
					v94 = v30
				} else {
					v39 = base.I32_wrap_i64(v30 + (v32 ^ int64(-1)))
					if base.Ui32(v28) < base.Ui32(v39) {
						v41 = v28
					} else {
						v41 = v39
					}
					v89 = v28 - v41
					v91 = v30 - base.I64_extend_i32_u(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v89
					v94 = v91
				}
			} else {
				if v30 == v32 {
					v48 = v28 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v48
					v54 = v30 + base.I64_extend_i32_u(base.B2i32(v48 != int32(0)))
				} else {
					v54 = v30
				}
				if base.Ui64(v32) < base.Ui64(v54) {
					v94 = v54
				} else {
					v59 = F_my_rnd(m, int32(18999104))
					mBase = m.M
					v62 = base.I32_trunc_sat_f64_u(base.F64_mul(v59, float64(16383)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999073, 0, 1))) = uint8(v62)
					v68 = int32(base.Ui32(v62)>>(uint(int32(8))%32)) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999072, 0, 1))) = uint8(v68)
					v70 = int32(18999088)
					v71 = F_my_hrtime(m)
					mBase = m.M
					v74 = F_my_interval_timer(m)
					mBase = m.M
					v75 = int64(100)
					v76 = base.I64_div_u_s(v74, v75)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8))) = v71*int64(10) - v76 + int64(122192928000000000)
					v82 = F_my_interval_timer(m)
					mBase = m.M
					v84 = base.I64_div_u_s(v82, v75)
					v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8)))
					v89 = int32(0)
					v91 = v84 + v86
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v89
					v94 = v91
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999160, 0, 8))) = v94
			v100 = F___pthread_mutex_unlock(m, int32(18999128))
			mBase = m.M
			v140 = int32(0)
			__sv9, __sv9__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v94) >> (uint(int64(24)) % 64))))
			__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(16))%64))))
			__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(8))%64))))
			__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(3), base.I32_wrap_i64(v94))
			__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(4), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(40))%64))))
			__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(5), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(32))%64))))
			__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(6), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(56))%64))))
			__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(7), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(48))%64))))
			__sv1, __sv1__h = base.Simd_p_v128_or(__sv2, __sv2__h, 0x10000000000000, 0x0)
			base.Simd_p_v128_store64_lane(m, v14, v140, v140, __sv1, __sv1__h)
			v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999072, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v144
			return int32(0)
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(16)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v20 = F___pthread_mutex_lock(m, int32(18999128))
		mBase = m.M
		v21 = F_my_interval_timer(m)
		mBase = m.M
		v23 = base.I64_div_u_s(v21, int64(100))
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4)))
		v30 = v23 + v25 + base.I64_extend_i32_u(v28)
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999160, 0, 8)))
		if base.Ui64(v32) < base.Ui64(v30) {
			if v28 == int32(0) {
				v94 = v30
			} else {
				v39 = base.I32_wrap_i64(v30 + (v32 ^ int64(-1)))
				if base.Ui32(v28) < base.Ui32(v39) {
					v41 = v28
				} else {
					v41 = v39
				}
				v89 = v28 - v41
				v91 = v30 - base.I64_extend_i32_u(v41)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v89
				v94 = v91
			}
		} else {
			if v30 == v32 {
				v48 = v28 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v48
				v54 = v30 + base.I64_extend_i32_u(base.B2i32(v48 != int32(0)))
			} else {
				v54 = v30
			}
			if base.Ui64(v32) < base.Ui64(v54) {
				v94 = v54
			} else {
				v59 = F_my_rnd(m, int32(18999104))
				mBase = m.M
				v62 = base.I32_trunc_sat_f64_u(base.F64_mul(v59, float64(16383)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999073, 0, 1))) = uint8(v62)
				v68 = int32(base.Ui32(v62)>>(uint(int32(8))%32)) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999072, 0, 1))) = uint8(v68)
				v70 = int32(18999088)
				v71 = F_my_hrtime(m)
				mBase = m.M
				v74 = F_my_interval_timer(m)
				mBase = m.M
				v75 = int64(100)
				v76 = base.I64_div_u_s(v74, v75)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8))) = v71*int64(10) - v76 + int64(122192928000000000)
				v82 = F_my_interval_timer(m)
				mBase = m.M
				v84 = base.I64_div_u_s(v82, v75)
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999088, 0, 8)))
				v89 = int32(0)
				v91 = v84 + v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999096, 0, 4))) = v89
				v94 = v91
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999160, 0, 8))) = v94
		v100 = F___pthread_mutex_unlock(m, int32(18999128))
		mBase = m.M
		v140 = int32(0)
		__sv18, __sv18__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v94) >> (uint(int64(24)) % 64))))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(16))%64))))
		__sv16, __sv16__h = base.Simd_p_i8x16_replace_lane(__sv17, __sv17__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(8))%64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(3), base.I32_wrap_i64(v94))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(4), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(40))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(5), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(32))%64))))
		__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(6), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(56))%64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(7), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(int64(48))%64))))
		__sv10, __sv10__h = base.Simd_p_v128_or(__sv11, __sv11__h, 0x10000000000000, 0x0)
		base.Simd_p_v128_store64_lane(m, v14, v140, v140, __sv10, __sv10__h)
		v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999072, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v144
		return int32(0)
	}
}
func F__ZN17Item_in_optimizer17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	F__ZN9Item_func17fix_after_pulloutEP13st_select_lexPP4Itemb(m, l0, l1, l2, l3)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 532, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, l0, int32(0))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN17Item_in_optimizer7is_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 172, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		return v8
	}
}
func F__ZN17Item_in_subselect18fix_length_and_decEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v9
		return int32(0)
	}
}
func F__ZN17Item_in_subselect18select_transformerEP4JOIN(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZN17Item_in_subselect7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v3 != 0 {
		v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
		v31 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v28, int32(1), int32(18519724))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return l1
		}
	} else {
		v4 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v4)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v4)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 872, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 864, 4)))
				m.T0[v15].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))))
				if v20 != int32(1) {
					v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
					v31 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v28, int32(1), int32(18519724))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						return l1
					}
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
					if v23 != 0 {
						v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
						v31 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v28, int32(1), int32(18519724))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return l1
						}
					} else {
						v24 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN17Item_insert_value5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = F__ZN6String6appendEPKcm(m, l1, int32(8895669), int32(6))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 296, 4)))
		m.T0[v15].(func(*base.Module, int32, int32, int32))(m, v13, l1, l2)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = int32(41)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v18)
			v23 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				m.G0 = v7 + int32(16)
				return
			}
		}
	}
}
func F__ZN17Item_nodeset_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v13 + v15
	v19 = base.I32_div_s(v15, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v19
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, l0, v24, l0+int32(340))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return int32(0)
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v33 + v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
	v40, v40__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(12), v40, v40__h)
	v43 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v43)
	goto L5
L4:
	;
	m.G0 = v10 + int32(32)
	return l1
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v48 = F__ZN13Binary_string10real_allocEm(m, v10+int32(12), v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v179 = int32(m.ExcTag)
	v180 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v183 == int32(1) {
		goto L47
	} else {
		goto L48
	}
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v50 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	base.MemoryFill(m, v51, int32(0), v50)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v55) <= base.Ui32(v54) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v118
	v120 = int32(0)
	v125 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), int32(8951523), v120)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L7
	} else {
		goto L27
	}
L13:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v57 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v63 = int32(1)
	v65 = v55
	v66 = v57
	v67 = v54
	goto L15
L15:
	;
	if v63 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L12
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v74 = v68 + int32(4)
	v76 = int32(0)
	v77 = v66
	goto L20
L18:
	;
	v104 = v65
	v105 = v66
	v107 = int32(0)
	goto L19
L19:
	;
	v109 = v67 + int32(12)
	if base.Ui32(v109) < base.Ui32(v104) {
		v63 = v107
		v65 = v104
		v66 = v105
		v67 = v109
		goto L15
	} else {
		goto L26
	}
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v79 != int32(2) {
		v92 = v77
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v104 = v98
	v105 = v92
	v107 = v92
	goto L19
L22:
	;
	v96 = v76 + int32(1)
	if base.Ui32(v96) < base.Ui32(v92) {
		v74 = v74 + int32(24)
		v76 = v96
		v77 = v92
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v84 != v85 {
		v92 = v77
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v89 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v76)), 0, 1))) = uint8(v89)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v92 = v91
	goto L22
L25:
	;
	goto L21
L26:
	;
	goto L16
L27:
	;
	v129 = v120
	goto L28
L28:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if base.Ui32(v134) <= base.Ui32(v129) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v136 != int32(1) {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v129)), 0, 1))))
	if v152 != 0 {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v139)
	goto L34
L34:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L7
	} else {
		goto L38
	}
L37:
	;
	goto L4
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v153 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v129 = v129 + int32(1)
	goto L28
L42:
	;
	v157 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(8929410), int32(1), int32(18519836))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L7
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v162 = v159 + v129*int32(24)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 12, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
	v166 = F__ZN6String6appendEPKcm(m, l1, v163, v164-v163)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L7
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	goto L41
L47:
	;
	v186 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v186)
	goto L50
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v179)
		m.ExcVals[0] = uint64(v180)
		m.ExcPending = 1
	}
	goto L2
L50:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L2
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Item_sum_variance5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = int64(0)
	v4, v4__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(176), v4, v4__h)
	return
}
func F__ZN17Item_time_literal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v3 == int32(2) {
		v7 = l0 + int32(84)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v13 = int32(100)
		v19 = base.I64_extend_i32_u(v10 + (v11+v12*v13)*v13)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
		if int32(0) < v20 {
			v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))))
			v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))))
			v25 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))))
			v26 = int64(100)
			v35 = v23 + (v24+(v25+v19*v26)*v26)*v26
		} else {
			v35 = v19
		}
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
		v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
		v43 = F_longlong2decimal(m, v35, l1)
		mBase = m.M
		if v36 != 0 {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v49 = base.I32_div_s(v45-int32(1), int32(9))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v49<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v36 * int32(1000)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
		} else {
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v37&int32(255) != int32(0)))
		return l1
	} else {
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v67 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v67
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v67)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
		return v67
	}
}
func F__ZN17Item_xml_str_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v132 int64
	_ = v132
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int64
	_ = v207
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
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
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
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	v8 = m.G0
	v10 = v8 - int32(128)
	m.G0 = v10
	v12 = F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v279 = int32(1)
			m.G0 = v10 + int32(128)
			return v279
		} else {
			v18 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3728, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3728, 4))) = v22 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(0)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4)))
			if base.Ui32(int32(2)) <= base.Ui32(v29) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v32
				F_my_printf_error(m, int32(1105), int32(8765178), int32(0), v10)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v279 = int32(1)
					m.G0 = v10 + int32(128)
					return v279
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 284, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v40)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v43 == int32(0) {
						v49 = int32(0)
						F_my_printf_error(m, int32(1105), int32(8670916), v49, v49)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v279 = int32(1)
							m.G0 = v10 + int32(128)
							return v279
						}
					} else {
						v54 = int32(0)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
						v58 = l0 + int32(128)
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 148, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v56, v58)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 == int32(0) {
								v279 = v54
								m.G0 = v10 + int32(128)
								return v279
							} else {
								if v61 != v58 {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v66
									v72 = F__ZN13Binary_string4copyERKS_(m, l0+int32(132), v61+int32(4))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										if v72 != 0 {
											v279 = v54
											m.G0 = v10 + int32(128)
											return v279
										} else {
											v76 = int32(0)
											base.MemoryFill(m, v10+int32(52), v76, int32(76))
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v79
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4))) = l0 + int32(188)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 4))) = v79
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v76
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v89
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v89
											v92 = v89 + v88
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v92
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v92
											v98 = v10 - int32(-64)
											F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, v10+int32(44), v98, v89, v92)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												return int32(0)
											} else {
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
												v104 = F_alloc_root(m, v102, int32(792))
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v104 != 0 {
														v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4)))
														v113 = F__ZN4ItemC2EP3THD(m, v104, v101)
														mBase = m.M
														v114 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 120, 8))) = v114
														v116 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 112, 1))) = uint8(v116)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 104, 8))) = v114
														v120 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 96, 4))) = v120
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 80, 8))) = v114
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))) = uint16(v120)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 140, 4))) = v120
														v128 = int32(39)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 2))) = uint16(v128)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 144, 2))) = uint16(v120)
														v132 = int64(192)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 348, 8))) = v132
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 132, 8))) = int64(824633720832)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 356, 2))) = uint16(v120)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 584, 8))) = v132
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 593, 1))) = uint8(v120)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 572, 4))) = v112
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 344, 4))) = v120
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 128, 4))) = v113 + int32(146)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 340, 4))) = v113 + int32(358)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 576, 4))) = v113 + int32(594)
														v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 2))))
														v156 = v154 & int32(65531)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 2))) = uint16(v156)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 580, 4))) = v120
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 592, 1))) = uint8(v120)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(16692328)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = v104
													v169 = F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m, v10+int32(44))
													mBase = m.M
													v170 = m.ExcPending
													if v170 != 0 {
														return int32(0)
													} else {
														if v169 == int32(0) {
															v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
															v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
															v181 = v179 - v180
															if base.Ui32(v181) <= base.Ui32(int32(32)) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
																F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																	return int32(0)
																} else {
																	v279 = int32(1)
																	m.G0 = v10 + int32(128)
																	return v279
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
																F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
																mBase = m.M
																v201 = m.ExcPending
																if v201 != 0 {
																	return int32(0)
																} else {
																	v279 = int32(1)
																	m.G0 = v10 + int32(128)
																	return v279
																}
															}
														} else {
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
															if v173 != int32(66) {
																v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
																v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
																v181 = v179 - v180
																if base.Ui32(v181) <= base.Ui32(int32(32)) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
																	F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																		return int32(0)
																	} else {
																		v279 = int32(1)
																		m.G0 = v10 + int32(128)
																		return v279
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
																	F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
																	mBase = m.M
																	v201 = m.ExcPending
																	if v201 != 0 {
																		return int32(0)
																	} else {
																		v279 = int32(1)
																		m.G0 = v10 + int32(128)
																		return v279
																	}
																}
															} else {
																v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4)))
																if v176 == int32(0) {
																	v204 = v10 + int32(76)
																	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v205
																	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8))) = v207
																	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
																	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
																	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, v10+int32(44), v98, v211, v212)
																	mBase = m.M
																	v214 = m.ExcPending
																	if v214 != 0 {
																		return int32(0)
																	} else {
																		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
																		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
																		v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 284, 4)))
																		v219 = m.T0[v218].(func(*base.Module, int32) int32)(m, v216)
																		mBase = m.M
																		v220 = m.ExcPending
																		if v220 != 0 {
																			return int32(0)
																		} else {
																			if v219 == int32(0) {
																				v268 = l0 + int32(152)
																				v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																				if v269 == int32(0) {
																					v279 = int32(0)
																					m.G0 = v10 + int32(128)
																					return v279
																				} else {
																					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																					v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																					v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																					mBase = m.M
																					v277 = m.ExcPending
																					if v277 != 0 {
																						return int32(0)
																					} else {
																						v279 = v276
																						m.G0 = v10 + int32(128)
																						return v279
																					}
																				}
																			} else {
																				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																				v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
																				v226 = l0 + int32(156)
																				v228 = l0 + int32(164)
																				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
																				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 148, 4)))
																				v231 = m.T0[v230].(func(*base.Module, int32, int32) int32)(m, v224, v228)
																				mBase = m.M
																				v232 = m.ExcPending
																				if v232 != 0 {
																					return int32(0)
																				} else {
																					if v231 == int32(0) {
																						v235 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v235)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = int32(0)
																						v260 = v235
																						if v260 == int32(0) {
																							v268 = l0 + int32(152)
																							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																							if v269 == int32(0) {
																								v279 = int32(0)
																								m.G0 = v10 + int32(128)
																								return v279
																							} else {
																								v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																								v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																								mBase = m.M
																								v277 = m.ExcPending
																								if v277 != 0 {
																									return int32(0)
																								} else {
																									v279 = v276
																									m.G0 = v10 + int32(128)
																									return v279
																								}
																							}
																						} else {
																							v279 = int32(0)
																							m.G0 = v10 + int32(128)
																							return v279
																						}
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v231
																						v241 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v241)
																						if v231 == v228 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v228
																							v258 = F__ZN17Item_xml_str_func3XML5parseEv(m, v226)
																							mBase = m.M
																							v259 = m.ExcPending
																							if v259 != 0 {
																								return int32(0)
																							} else {
																								v260 = v258
																								if v260 == int32(0) {
																									v268 = l0 + int32(152)
																									v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																									if v269 == int32(0) {
																										v279 = int32(0)
																										m.G0 = v10 + int32(128)
																										return v279
																									} else {
																										v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																										v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																										v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																										mBase = m.M
																										v277 = m.ExcPending
																										if v277 != 0 {
																											return int32(0)
																										} else {
																											v279 = v276
																											m.G0 = v10 + int32(128)
																											return v279
																										}
																									}
																								} else {
																									v279 = int32(0)
																									m.G0 = v10 + int32(128)
																									return v279
																								}
																							}
																						} else {
																							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v244
																							v250 = F__ZN13Binary_string4copyERKS_(m, l0+int32(168), v231+int32(4))
																							mBase = m.M
																							v251 = m.ExcPending
																							if v251 != 0 {
																								return int32(0)
																							} else {
																								if v250 == int32(0) {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v228
																									v258 = F__ZN17Item_xml_str_func3XML5parseEv(m, v226)
																									mBase = m.M
																									v259 = m.ExcPending
																									if v259 != 0 {
																										return int32(0)
																									} else {
																										v260 = v258
																										if v260 == int32(0) {
																											v268 = l0 + int32(152)
																											v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																											if v269 == int32(0) {
																												v279 = int32(0)
																												m.G0 = v10 + int32(128)
																												return v279
																											} else {
																												v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																												v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																												v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																												mBase = m.M
																												v277 = m.ExcPending
																												if v277 != 0 {
																													return int32(0)
																												} else {
																													v279 = v276
																													m.G0 = v10 + int32(128)
																													return v279
																												}
																											}
																										} else {
																											v279 = int32(0)
																											m.G0 = v10 + int32(128)
																											return v279
																										}
																									}
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = int32(0)
																									v260 = int32(1)
																									if v260 == int32(0) {
																										v268 = l0 + int32(152)
																										v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																										if v269 == int32(0) {
																											v279 = int32(0)
																											m.G0 = v10 + int32(128)
																											return v279
																										} else {
																											v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																											v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																											v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																											mBase = m.M
																											v277 = m.ExcPending
																											if v277 != 0 {
																												return int32(0)
																											} else {
																												v279 = v276
																												m.G0 = v10 + int32(128)
																												return v279
																											}
																										}
																									} else {
																										v279 = int32(0)
																										m.G0 = v10 + int32(128)
																										return v279
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
																	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
																	v181 = v179 - v180
																	if base.Ui32(v181) <= base.Ui32(int32(32)) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
																		F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
																		mBase = m.M
																		v192 = m.ExcPending
																		if v192 != 0 {
																			return int32(0)
																		} else {
																			v279 = int32(1)
																			m.G0 = v10 + int32(128)
																			return v279
																		}
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
																		F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
																		mBase = m.M
																		v201 = m.ExcPending
																		if v201 != 0 {
																			return int32(0)
																		} else {
																			v279 = int32(1)
																			m.G0 = v10 + int32(128)
																			return v279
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
								} else {
									v76 = int32(0)
									base.MemoryFill(m, v10+int32(52), v76, int32(76))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v79
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4))) = l0 + int32(188)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 4))) = v79
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v76
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v89
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v89
									v92 = v89 + v88
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v92
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v92
									v98 = v10 - int32(-64)
									F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, v10+int32(44), v98, v89, v92)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
										v104 = F_alloc_root(m, v102, int32(792))
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v104 != 0 {
												v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 4)))
												v113 = F__ZN4ItemC2EP3THD(m, v104, v101)
												mBase = m.M
												v114 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 120, 8))) = v114
												v116 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 112, 1))) = uint8(v116)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 104, 8))) = v114
												v120 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 96, 4))) = v120
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 80, 8))) = v114
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))) = uint16(v120)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 140, 4))) = v120
												v128 = int32(39)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 2))) = uint16(v128)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 144, 2))) = uint16(v120)
												v132 = int64(192)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 348, 8))) = v132
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 132, 8))) = int64(824633720832)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 356, 2))) = uint16(v120)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 584, 8))) = v132
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 593, 1))) = uint8(v120)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 572, 4))) = v112
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 344, 4))) = v120
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 128, 4))) = v113 + int32(146)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 340, 4))) = v113 + int32(358)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 576, 4))) = v113 + int32(594)
												v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 2))))
												v156 = v154 & int32(65531)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 68, 2))) = uint16(v156)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 580, 4))) = v120
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 592, 1))) = uint8(v120)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(16692328)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = v104
											v169 = F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m, v10+int32(44))
											mBase = m.M
											v170 = m.ExcPending
											if v170 != 0 {
												return int32(0)
											} else {
												if v169 == int32(0) {
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
													v181 = v179 - v180
													if base.Ui32(v181) <= base.Ui32(int32(32)) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
														F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
															return int32(0)
														} else {
															v279 = int32(1)
															m.G0 = v10 + int32(128)
															return v279
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
														F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
														mBase = m.M
														v201 = m.ExcPending
														if v201 != 0 {
															return int32(0)
														} else {
															v279 = int32(1)
															m.G0 = v10 + int32(128)
															return v279
														}
													}
												} else {
													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
													if v173 != int32(66) {
														v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
														v181 = v179 - v180
														if base.Ui32(v181) <= base.Ui32(int32(32)) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
															F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
																return int32(0)
															} else {
																v279 = int32(1)
																m.G0 = v10 + int32(128)
																return v279
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
															F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
															mBase = m.M
															v201 = m.ExcPending
															if v201 != 0 {
																return int32(0)
															} else {
																v279 = int32(1)
																m.G0 = v10 + int32(128)
																return v279
															}
														}
													} else {
														v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4)))
														if v176 == int32(0) {
															v204 = v10 + int32(76)
															v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v205
															v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8))) = v207
															v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
															v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
															F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, v10+int32(44), v98, v211, v212)
															mBase = m.M
															v214 = m.ExcPending
															if v214 != 0 {
																return int32(0)
															} else {
																v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
																v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
																v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 284, 4)))
																v219 = m.T0[v218].(func(*base.Module, int32) int32)(m, v216)
																mBase = m.M
																v220 = m.ExcPending
																if v220 != 0 {
																	return int32(0)
																} else {
																	if v219 == int32(0) {
																		v268 = l0 + int32(152)
																		v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																		if v269 == int32(0) {
																			v279 = int32(0)
																			m.G0 = v10 + int32(128)
																			return v279
																		} else {
																			v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																			v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																			v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																			mBase = m.M
																			v277 = m.ExcPending
																			if v277 != 0 {
																				return int32(0)
																			} else {
																				v279 = v276
																				m.G0 = v10 + int32(128)
																				return v279
																			}
																		}
																	} else {
																		v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
																		v226 = l0 + int32(156)
																		v228 = l0 + int32(164)
																		v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
																		v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 148, 4)))
																		v231 = m.T0[v230].(func(*base.Module, int32, int32) int32)(m, v224, v228)
																		mBase = m.M
																		v232 = m.ExcPending
																		if v232 != 0 {
																			return int32(0)
																		} else {
																			if v231 == int32(0) {
																				v235 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v235)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = int32(0)
																				v260 = v235
																				if v260 == int32(0) {
																					v268 = l0 + int32(152)
																					v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																					if v269 == int32(0) {
																						v279 = int32(0)
																						m.G0 = v10 + int32(128)
																						return v279
																					} else {
																						v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																						v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																						mBase = m.M
																						v277 = m.ExcPending
																						if v277 != 0 {
																							return int32(0)
																						} else {
																							v279 = v276
																							m.G0 = v10 + int32(128)
																							return v279
																						}
																					}
																				} else {
																					v279 = int32(0)
																					m.G0 = v10 + int32(128)
																					return v279
																				}
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v231
																				v241 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v241)
																				if v231 == v228 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v228
																					v258 = F__ZN17Item_xml_str_func3XML5parseEv(m, v226)
																					mBase = m.M
																					v259 = m.ExcPending
																					if v259 != 0 {
																						return int32(0)
																					} else {
																						v260 = v258
																						if v260 == int32(0) {
																							v268 = l0 + int32(152)
																							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																							if v269 == int32(0) {
																								v279 = int32(0)
																								m.G0 = v10 + int32(128)
																								return v279
																							} else {
																								v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																								v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																								mBase = m.M
																								v277 = m.ExcPending
																								if v277 != 0 {
																									return int32(0)
																								} else {
																									v279 = v276
																									m.G0 = v10 + int32(128)
																									return v279
																								}
																							}
																						} else {
																							v279 = int32(0)
																							m.G0 = v10 + int32(128)
																							return v279
																						}
																					}
																				} else {
																					v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v244
																					v250 = F__ZN13Binary_string4copyERKS_(m, l0+int32(168), v231+int32(4))
																					mBase = m.M
																					v251 = m.ExcPending
																					if v251 != 0 {
																						return int32(0)
																					} else {
																						if v250 == int32(0) {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v228
																							v258 = F__ZN17Item_xml_str_func3XML5parseEv(m, v226)
																							mBase = m.M
																							v259 = m.ExcPending
																							if v259 != 0 {
																								return int32(0)
																							} else {
																								v260 = v258
																								if v260 == int32(0) {
																									v268 = l0 + int32(152)
																									v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																									if v269 == int32(0) {
																										v279 = int32(0)
																										m.G0 = v10 + int32(128)
																										return v279
																									} else {
																										v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																										v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																										v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																										mBase = m.M
																										v277 = m.ExcPending
																										if v277 != 0 {
																											return int32(0)
																										} else {
																											v279 = v276
																											m.G0 = v10 + int32(128)
																											return v279
																										}
																									}
																								} else {
																									v279 = int32(0)
																									m.G0 = v10 + int32(128)
																									return v279
																								}
																							}
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = int32(0)
																							v260 = int32(1)
																							if v260 == int32(0) {
																								v268 = l0 + int32(152)
																								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v269
																								if v269 == int32(0) {
																									v279 = int32(0)
																									m.G0 = v10 + int32(128)
																									return v279
																								} else {
																									v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
																									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 44, 4)))
																									v276 = m.T0[v275].(func(*base.Module, int32, int32, int32) int32)(m, v269, l1, v268)
																									mBase = m.M
																									v277 = m.ExcPending
																									if v277 != 0 {
																										return int32(0)
																									} else {
																										v279 = v276
																										m.G0 = v10 + int32(128)
																										return v279
																									}
																								}
																							} else {
																								v279 = int32(0)
																								m.G0 = v10 + int32(128)
																								return v279
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
															v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
															v181 = v179 - v180
															if base.Ui32(v181) <= base.Ui32(int32(32)) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v180
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v181
																F_my_printf_error(m, int32(1105), int32(8902308), int32(0), v10+int32(16))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																	return int32(0)
																} else {
																	v279 = int32(1)
																	m.G0 = v10 + int32(128)
																	return v279
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v180
																F_my_printf_error(m, int32(1105), int32(8909113), int32(0), v10+int32(32))
																mBase = m.M
																v201 = m.ExcPending
																if v201 != 0 {
																	return int32(0)
																} else {
																	v279 = int32(1)
																	m.G0 = v10 + int32(128)
																	return v279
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
