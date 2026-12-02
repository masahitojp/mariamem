package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7handler10row_blocksEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	return int64(base.Ui64(v2+int64(4095)) >> (uint(int64(12)) % 64))
}
func F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v6 == int32(0) {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v9)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v14 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
			if v15 != 0 {
				v18 = v15
			} else {
				v17 = F__current_thd(m)
				mBase = m.M
				v18 = v17
			}
		} else {
			v17 = F__current_thd(m)
			mBase = m.M
			v18 = v17
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v23 = v18 + v20<<(uint(int32(5))%32)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7560, 4)))
		if v24 == int32(0) {
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v27 != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
				if v28 != 0 {
					v34 = v19
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))))
					v31 = v29 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))) = uint8(v31)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v34 = v33
				}
			} else {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))))
				v31 = v29 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))) = uint8(v31)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v34 = v33
			}
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10, 1))))
			if v35&int32(1) == int32(0) {
			} else {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))))
				v42 = v40 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7564, 1))) = uint8(v42)
			}
		}
	} else {
	}
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 648, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 644, 4)))
	if v49 == v50 {
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 756, 4)))
		v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return int32(0)
		} else {
			v58 = v54
			return v58
		}
	} else {
		v58 = int32(-7)
		return v58
	}
}
func F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
	var v24 float64
	_ = v24
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 float64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 float64
	_ = v68
	var v69 float64
	_ = v69
	var v70 int64
	_ = v70
	var v75 float64
	_ = v75
	var v79 int32
	_ = v79
	var v80 float64
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v87 float64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 float64
	_ = v96
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v106 float64
	_ = v106
	var v113 float64
	_ = v113
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 float64
	_ = v121
	var v123 int64
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v128 float64
	_ = v128
	var v130 float64
	_ = v130
	var v134 int32
	_ = v134
	var v135 float64
	_ = v135
	v10 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	base.MemoryFill(m, l1, v10, int32(80))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.F64_mul(v23, v24)
	v28 = l1 + int32(48)
	v30 = l6 + base.I64_extend_i32_u(l4)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+l2*int32(120))), 9, 1))))
	if v36&int32(2) == v10 {
		F__ZN7handler15ha_keyread_timeEjmyy(m, v17, l0, l2, l3, v30, l7)
		mBase = m.M
		v42 = int32(0)
		base.Simd_p_fx0(m, v17, v28)
		if l5&int32(16) == v42 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 80, 4)))
			m.T0[v51].(func(*base.Module, int32, int32, int64))(m, v17, l0, l6)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32) int64)(m, l0)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					if base.F64_gt(v54, base.F64_convert_i64_u(v57)) != 0 {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 60, 4)))
						v63 = m.T0[v62].(func(*base.Module, int32) int64)(m, l0)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = base.F64_convert_i64_u(v63)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 8)))
							v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 8)))
							v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v70
							v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(l6), base.F64_add(v69, v68)), v75)
							v79 = l1 - int32(-64)
							v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 60, 4)))
							v83 = m.T0[v82].(func(*base.Module, int32) int64)(m, l0)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return
							} else {
								if base.F64_lt(v80, base.F64_convert_i64_u(v83)) != 0 {
									v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = v87
									v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
									v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
									v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
									mBase = m.M
									if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
										v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
										v128 = v121
									} else {
										v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
										v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
										mBase = m.M
										v128 = base.F64_convert_i64_u(v126)
									}
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
									v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
									v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
									m.G0 = v17 + int32(16)
									return
								} else {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 60, 4)))
									v91 = m.T0[v90].(func(*base.Module, int32) int64)(m, l0)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = base.F64_convert_i64_u(v91)
										v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
										v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
										v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
										mBase = m.M
										if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
											v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
											v128 = v121
										} else {
											v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
											v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
											mBase = m.M
											v128 = base.F64_convert_i64_u(v126)
										}
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
										v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
										v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
										m.G0 = v17 + int32(16)
										return
									}
								}
							}
						}
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 8)))
						v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 64, 8)))
						v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v70
						v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(l6), base.F64_add(v69, v68)), v75)
						v79 = l1 - int32(-64)
						v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 60, 4)))
						v83 = m.T0[v82].(func(*base.Module, int32) int64)(m, l0)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							if base.F64_lt(v80, base.F64_convert_i64_u(v83)) != 0 {
								v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = v87
								v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
								v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
								mBase = m.M
								if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
									v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
									v128 = v121
								} else {
									v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
									v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
									mBase = m.M
									v128 = base.F64_convert_i64_u(v126)
								}
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
								v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
								m.G0 = v17 + int32(16)
								return
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 60, 4)))
								v91 = m.T0[v90].(func(*base.Module, int32) int64)(m, l0)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8))) = base.F64_convert_i64_u(v91)
									v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
									v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
									v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
									mBase = m.M
									if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
										v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
										v128 = v121
									} else {
										v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
										v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
										mBase = m.M
										v128 = base.F64_convert_i64_u(v126)
									}
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
									v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
									v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
									m.G0 = v17 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		} else {
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = base.F64_mul(v96, base.F64_convert_i64_u(l6))
			v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
			v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
			mBase = m.M
			if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
				v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
				v128 = v121
			} else {
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
				v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
				mBase = m.M
				v128 = base.F64_convert_i64_u(v126)
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
			v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
			m.G0 = v17 + int32(16)
			return
		}
	} else {
		F__ZN7handler25ha_keyread_clustered_timeEjmyy(m, v17, l0, l2, l3, v30, l8)
		mBase = m.M
		v101 = int32(0)
		base.Simd_p_fx0(m, v17, v28)
		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v106 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = base.F64_mul(v106, base.F64_convert_i64_u(l6))
		v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
		v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4)))
		v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v115)
		mBase = m.M
		if base.F64_lt(v113, base.F64_convert_i64_u(v118)) != 0 {
			v121 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			v128 = v121
		} else {
			v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
			v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 64, 4)))
			v126 = m.T0[v125].(func(*base.Module, int32, int32, int32, int64) int64)(m, l0, l2, int32(1), v123)
			mBase = m.M
			v128 = base.F64_convert_i64_u(v126)
		}
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v128
		v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_mul(v130, base.F64_convert_i64_u(l6))
		v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v135 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 32, 8)))
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v135
		m.G0 = v17 + int32(16)
		return
	}
}
func F__ZN7handler15vers_can_nativeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 9, 1))))
	return int32(base.Ui32(v4&int32(8)) >> (uint(int32(3)) % 32))
}
func F__ZN7handler16set_ha_share_ptrEP13Handler_share(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = l1
	return
}
func F__ZN7handler17alter_table_flagsEy(m *base.Module, l0 int32, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int64
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 140, 4)))
	if v4 == int32(0) {
		return int64(0)
	} else {
		v9 = m.T0[v4].(func(*base.Module, int64) int64)(m, l1)
		mBase = m.M
		return v9
	}
}
func F__ZN7handler17ha_check_overlapsEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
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
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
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
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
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
	var v224 int32
	_ = v224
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
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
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
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v406 int32
	_ = v406
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	v4 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 824, 4)))
	if v18 == v4 {
		v508 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v508
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 776, 4)))
	if v23 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 116, 4)))
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 782, 2))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25<<(uint(int32(2))%32))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v29, l2+(v30-v32))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = v17
	goto L5
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 664, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 604, 4)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v53 = base.B2i32(v49&int64(4611686018427387904) == int64(0))
	v56 = v53 & base.B2i32(l1 != int32(0))
	if v56 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return int32(0)
L7:
	;
	if v37 == int32(0) {
		v508 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v45 = v43
	goto L5
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 316, 4)))
	m.T0[v58].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	v62 = v45
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = int32(-1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 644, 4)))
	if v65 == int32(0) {
		v508 = v4
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v62 = v61
	goto L11
L13:
	;
	v69 = v46 + v47 + v48
	v76 = v62
	v80 = v4
	goto L14
L14:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 4)))
	v90 = v87 + v80*int32(120)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 33, 1))))
	if v91 != int32(1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v508 = v486
	goto L1
L16:
	;
	v500 = v80 + int32(1)
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 644, 4)))
	if base.Ui32(v501) <= base.Ui32(v500) {
		v508 = v486
		goto L1
	} else {
		goto L109
	}
L17:
	;
	v486 = int32(0)
	v489 = v76
	goto L16
L18:
	;
	goto L19
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	if v56 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v95 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 632, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32, int32, int32) int32)(m, v165, v80, int32(0))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L6
	} else {
		goto L32
	}
L23:
	;
	v486 = int32(0)
	v489 = v76
	goto L16
L24:
	;
	goto L25
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 340, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v106 = int32(1)
	v108 = v99 + int32(22)
	goto L26
L26:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 2))))
	v123 = v121 - int32(1)
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(base.Ui32(v123)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	v132 = base.I32_wrap_i64(int64(base.Ui64(v129) >> (uint(base.I64_extend_i32_u(v123)) % 64)))
	if base.Ui32(v95) <= base.Ui32(v106) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v144 = int32(0)
	if v132&int32(1) == v144 {
		v486 = v144
		v489 = v76
		goto L16
	} else {
		goto L31
	}
L28:
	;
	goto L27
L29:
	;
	v136 = int32(1)
	if v132&v136 == int32(0) {
		v106 = v106 + v136
		v108 = v108 + int32(28)
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L22
L32:
	;
	if v169 != 0 {
		v508 = v169
		goto L1
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 388, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 404, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 352, 4))) = int32(0)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 392, 4))) = v80
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 344, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32, int32) int32)(m, v176, int32(7), v80)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v95*int32(28)-int32(16))), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v192 = int32(0)
	F__Z8key_copyPhPKhPK6st_keyjb(m, v191, l2, v90, v192, v192)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	if v189 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v200 = v196 + (v190 - v189<<(uint(int32(1))%32))
	base.MemoryCopy(m, v200, v200+v189, v189)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v206 = int32(-1)
	v213 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v204, v69, v205, v206<<(uint(v95-int32(1))%32)^v206, int32(3))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L6
	} else {
		goto L40
	}
L39:
	;
	if v431 != int32(137) {
		goto L89
	} else {
		goto L90
	}
L40:
	;
	if v213 != 0 {
		v431 = v213
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if v56 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v259 = int32(0)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	v264 = v262 - int32(2)
	if v264 != 0 {
		goto L63
	} else {
		goto L64
	}
L43:
	;
	v255 = F__ZN7handler13ha_index_nextEPh(m, v254, v69)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L6
	} else {
		goto L59
	}
L44:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 316, 4)))
	m.T0[v217].(func(*base.Module, int32, int32))(m, v215, v69)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L6
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v49&int64(4611686018427387904) == int64(0) {
		goto L42
	} else {
		goto L58
	}
L47:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 124, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v224 = int32(0)
	if v223 == v224 {
		v248 = v224
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v248 == int32(0) {
		v254 = v221
		goto L43
	} else {
		goto L57
	}
L49:
	;
	goto L48
L50:
	;
	v229 = v220
	v230 = v222
	v231 = v223
	goto L51
L51:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	if v235 == v236 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v248 = v235 - v236
	goto L49
L53:
	;
	v238 = int32(1)
	v243 = v231 - v238
	if v243 != 0 {
		v229 = v229 + v238
		v230 = v230 + v238
		v231 = v243
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v248 = v224
	goto L49
L57:
	;
	goto L42
L58:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v254 = v253
	goto L43
L59:
	;
	if v255 != 0 {
		v431 = v255
		goto L39
	} else {
		goto L60
	}
L60:
	;
	goto L42
L61:
	;
	if v426 != 0 {
		goto L86
	} else {
		goto L87
	}
L62:
	;
	v426 = v406
	goto L61
L63:
	;
	v273 = v259
	v278 = v264
	goto L67
L64:
	;
	v350 = int32(2)
	goto L65
L65:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v353 = int32(28)
	v355 = v352 + v350*v353
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355-v353)), 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355-int32(56))), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 4, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 12, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 36, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 36, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 268, 4)))
	v374 = m.T0[v373].(func(*base.Module, int32, int32, int32) int32)(m, v358, l2+(v362-v364), v69+(v367-v369))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L6
	} else {
		goto L83
	}
L66:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	v350 = v332
	goto L65
L67:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 72, 4)))
	v282 = v281 + v273
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 36, 4)))
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(27))), 0, 1))))
	if v288 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v426 = int32(0)
	goto L61
L69:
	;
	v307 = v305 - v285
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282+int32(12))), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 444, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v283)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L6
	} else {
		goto L77
	}
L70:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	v305 = v291
	goto L69
L71:
	;
	goto L72
L72:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4)))
	if base.Ui32(v293) < base.Ui32(v285) {
		v305 = v292
		goto L69
	} else {
		goto L73
	}
L73:
	;
	if base.Ui32(v292) < base.Ui32(v293) {
		v305 = v292
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 102, 1))))
	v297 = v293 - v285
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v297)), 0, 1))))
	if v296&v299 != 0 {
		v406 = v259
		goto L62
	} else {
		goto L75
	}
L75:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v69)), 0, 1))))
	if v296&v302 != 0 {
		v406 = v259
		goto L62
	} else {
		goto L76
	}
L76:
	;
	v305 = v292
	goto L69
L77:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 88, 4)))
	v318 = base.I32_div_u_s(v312, v317)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 264, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32, int32, int32, int32) int32)(m, v283, l2+v307, v307+v69, v318)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L6
	} else {
		goto L78
	}
L78:
	;
	if v321 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v328 = v278 - int32(1)
	if v328 == int32(0) {
		goto L66
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L68
L82:
	;
	v273 = v273 + int32(28)
	v278 = v328
	goto L67
L83:
	;
	if v374 <= int32(0) {
		v426 = int32(0)
		goto L61
	} else {
		goto L84
	}
L84:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 36, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 4, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 12, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 36, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 268, 4)))
	v390 = m.T0[v389].(func(*base.Module, int32, int32, int32) int32)(m, v358, l2+(v378-v380), v69+(v383-v385))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L6
	} else {
		goto L85
	}
L85:
	;
	v406 = int32(base.Ui32(v390) >> (uint(int32(31)) % 32))
	goto L62
L86:
	;
	v427 = int32(121)
	goto L88
L87:
	;
	v427 = v259
	goto L88
L88:
	;
	v431 = v427
	goto L39
L89:
	;
	v447 = v431
	goto L91
L90:
	;
	v447 = int32(0)
	goto L91
L91:
	;
	if v431 != int32(120) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v451 = v447
	goto L94
L93:
	;
	v451 = int32(0)
	goto L94
L94:
	;
	if v451 == int32(121) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = v80
	goto L97
L96:
	;
	goto L97
L97:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 392, 4)))
	if base.Ui32(v456) <= base.Ui32(int32(63)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 392, 4))) = int32(64)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 340, 4)))
	v464 = m.T0[v463].(func(*base.Module, int32, int32) int32)(m, v455, int32(8))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L6
	} else {
		goto L101
	}
L99:
	;
	v467 = v455
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 388, 4))) = int32(64)
	v470 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 404, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 352, 4))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 332, 4))) = v470
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 636, 4)))
	v478 = m.T0[v477].(func(*base.Module, int32) int32)(m, v467)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L6
	} else {
		goto L102
	}
L101:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v467 = v466
	goto L100
L102:
	;
	if v478 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v480 = v478
	goto L105
L104:
	;
	v480 = v451
	goto L105
L105:
	;
	if v451 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v481 = v451
	goto L108
L107:
	;
	v481 = v480
	goto L108
L108:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v486 = v481
	v489 = v482
	goto L16
L109:
	;
	if v486 == int32(0) {
		v76 = v489
		v80 = v500
		goto L14
	} else {
		goto L110
	}
L110:
	;
	goto L15
}
func F__ZN7handler18ha_end_bulk_insertEv(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 728, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN7handler19ha_index_or_rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	switch v3 - int32(1) {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
		v8 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v8
		v20 = int32(636)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21)), 0, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v24
			return v28
		}
	case 1:
		v15 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v15
		v20 = int32(644)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21)), 0, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v24
			return v28
		}
	default:
		v28 = int32(0)
		return v28
	}
}
func F__ZN7handler22cancel_pushed_idx_condEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 8))) = int64(274877906944)
	return
}
func F__ZN7handler27disable_pushed_rowid_filterEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v3
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = int32(0)
	if v5 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 576, 4)))
		m.T0[v14].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))))
	if v4 == int32(0) {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 369, 1))) = uint8(v7)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
			if v13 != 0 {
				v16 = v13
			} else {
				v15 = F__current_thd(m)
				mBase = m.M
				v16 = v15
			}
		} else {
			v15 = F__current_thd(m)
			mBase = m.M
			v16 = v15
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v21 = v16 + v18<<(uint(int32(5))%32)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7560, 4)))
		if v22 == int32(0) {
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v25 != 0 {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 552, 4)))
				if v26 != 0 {
					v32 = v17
				} else {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
					v29 = v27 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
					v32 = v31
				}
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v29 = v27 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
				v32 = v31
			}
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
			if v33&int32(1) == int32(0) {
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))))
				v40 = v38 | int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7564, 1))) = uint8(v40)
			}
		}
	} else {
	}
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 592, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		return v46
	}
}
func F__ZN7handler32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	v6 = int32(6)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 776, 4)))
	if v8 == int32(1) {
		v45 = v6
		return v45
	} else {
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
		if v11&int64(-5278852082781131169) != int64(0) {
			v45 = v6
			return v45
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 2))))
			if v17&int32(9120) != 0 {
				v45 = v6
				return v45
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 544, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 144, 4)))
				if v22 != v23 {
					v45 = v6
					return v45
				} else {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 169, 1))))
					if v25 != 0 {
						v45 = v6
						return v45
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						if v11&int64(562949953421312) == int64(0) {
							v35 = int32(1)
						} else {
							v35 = int32(2)
						}
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 584, 4)))
						v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, v28, v16, v35)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v38 != 0 {
								v42 = int32(6)
							} else {
								v42 = int32(9)
							}
							v45 = v42
							return v45
						}
					}
				}
			}
		}
	}
}
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v9 + int32(440)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 328, 4)))
	m.T0[v14].(func(*base.Module, int32, int32))(m, l0, l6)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = int32(base.Ui32(l4)>>(uint(int32(9))%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 367, 1))) = uint8(v22)
	if l4&int32(516) == int32(4) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v28 = m.G1
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(372))), 0, 4)))
	goto L6
L4:
	;
	v36 = l4
	goto L5
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 628, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10446, 1))))
	v36 = v32<<(uint(int32(14))%32) | l4
	goto L5
L7:
	;
	if v36&int32(1024) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	if v39 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if l3 != int32(335544320) {
		v68 = v39
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L16
L11:
	;
	if base.B2i32(v39 == int32(2))|base.B2i32(v39 == int32(69)) == int32(0) {
		v68 = v39
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4)))
	if v53&int32(32) == int32(0) {
		v68 = v39
		goto L10
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4))) = v53 | int32(16)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 628, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, int32(67108864), v36)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v64 == int32(0) {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v68 = v64
	goto L10
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v68
	return v68
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4))) = int32(0)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 674, 1))))
	if v87&int32(1) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 476, 4))) = v91 | int32(16)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 340, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, l0, int32(5))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if l5 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v104 = l5
	goto L26
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v104 = v101 + int32(560)
	goto L26
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v112 = F_alloc_root(m, v104, (v105<<(uint(int32(1))%32)+int32(14))&int32(-16))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v112
	if v112 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 700, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L36
	}
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4)))
	if v118 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v112 + (v134+int32(7))&int32(-8)
	v143 = int32(0)
	goto L28
L32:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3816, 8)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 3816, 8))) = v119 + v120
	goto L34
L33:
	;
	goto L34
L34:
	;
	v123 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v123
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 228, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v143 = int32(128)
	goto L28
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v146
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 644, 4)))
	if v150 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v157 = int32(8)
	v158 = int32(0)
	goto L40
L38:
	;
	v178 = v149
	goto L39
L39:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 735, 1))))
	if v184 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 468, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v158, int32(0), int32(1))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L42
	}
L41:
	;
	v178 = v174
	goto L39
L42:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v157)), 0, 4))) = v164
	v173 = v158 + int32(1)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 644, 4)))
	if base.Ui32(v173) < base.Ui32(v175) {
		v157 = v157 + int32(120)
		v158 = v173
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v187 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 735, 1))) = uint8(v187)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 812, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L1
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	base.MemoryFill(m, l0+int32(432), int32(0), int32(632))
	return v143
L47:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 72, 4)))
	m.T0[v217].(func(*base.Module, int32, int32))(m, l0, v213+int32(440))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L1
	} else {
		goto L52
	}
L48:
	;
	base.MemoryFill(m, v189+int32(440), int32(0), int32(104))
	goto L47
L49:
	;
	if v192 == int32(1) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 1))))
	if v196&int32(8) != 0 {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v199 = int32(27404576)
	v200 = F___pthread_mutex_lock(m, v199)
	mBase = m.M
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 156, 4)))
	base.MemoryCopy(m, v189+int32(440), v203, int32(104))
	v207 = F___pthread_mutex_unlock(m, v199)
	mBase = m.M
	goto L47
L52:
	;
	goto L46
}
func F__ZN7in_time9get_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 340, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32) int64)(m, l1, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v10
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v15 != 0 {
			v20 = int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(1)
			v20 = l0 + int32(32)
		}
		return v20
	}
}
