package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Item_cache_datetime11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v9 != 0 {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v18 != 0 {
			v123 = int32(0)
			m.G0 = v7 + int32(80)
			return v123
		} else {
			v21 = m.G1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1884, 1))))
			if v30&int32(4) != 0 {
				v33 = int32(64)
			} else {
				v33 = int32(32)
			}
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v24, l0, v25&int32(58720256)|v33)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				if v37 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(1)
				} else {
				}
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v42
				v45, v45__h, v49, v49__h = base.Simd_p_fx120(m, v7)
				if v42 == int32(1) {
					v55 = v7 + int32(8)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
					v61 = int32(100)
					v67 = base.I64_extend_i32_u(v58 + (v59+v60*v61)*v61)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
					if int32(0) < v68 {
						v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))))
						v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))))
						v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))))
						v74 = int64(100)
						v83 = v71 + (v72+(v73+v67*v74)*v74)*v74
					} else {
						v83 = v67
					}
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
					v91 = F_longlong2decimal(m, v83, l1)
					mBase = m.M
					if v84 != 0 {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v97 = base.I32_div_s(v93-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v97<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v84 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v85&int32(255) != int32(0)))
					v123 = l1
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v114 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v114
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v114)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v123 = v114
				}
				m.G0 = v7 + int32(80)
				return v123
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v18 != 0 {
					v123 = int32(0)
					m.G0 = v7 + int32(80)
					return v123
				} else {
					v21 = m.G1
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1880, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1884, 1))))
					if v30&int32(4) != 0 {
						v33 = int32(64)
					} else {
						v33 = int32(32)
					}
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v24, l0, v25&int32(58720256)|v33)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						if v37 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(1)
						} else {
						}
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v42
						v45, v45__h, v49, v49__h = base.Simd_p_fx120(m, v7)
						if v42 == int32(1) {
							v55 = v7 + int32(8)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v61 = int32(100)
							v67 = base.I64_extend_i32_u(v58 + (v59+v60*v61)*v61)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
							if int32(0) < v68 {
								v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4))))
								v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))))
								v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4))))
								v74 = int64(100)
								v83 = v71 + (v72+(v73+v67*v74)*v74)*v74
							} else {
								v83 = v67
							}
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
							v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
							v91 = F_longlong2decimal(m, v83, l1)
							mBase = m.M
							if v84 != 0 {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v97 = base.I32_div_s(v93-int32(1), int32(9))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v97<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v84 * int32(1000)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v85&int32(255) != int32(0)))
							v123 = l1
						} else {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v114 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v114
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v114)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
							v123 = v114
						}
						m.G0 = v7 + int32(80)
						return v123
					}
				}
			} else {
				v123 = int32(0)
				m.G0 = v7 + int32(80)
				return v123
			}
		}
	}
}
func F__ZN19Item_cache_datetime12make_literalEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461160, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461120, 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(12), l1, l0, v12|v14)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		if v20 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = int32(1)
		} else {
		}
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v27 = F_alloc_root(m, v25, int32(120))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v27 != 0 {
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet(m, v27, l1, v7+int32(12), v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(48)
					return v27
				}
			} else {
				m.G0 = v7 + int32(48)
				return v27
			}
		}
	}
}
func F__ZN19Item_cache_datetime7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int64
	_ = v131
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v10 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v151 = v3
			m.G0 = v8 + int32(80)
			return v151
		} else {
			v20 = m.G1
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1884, 1))))
			if v29&int32(4) != 0 {
				v32 = int32(64)
			} else {
				v32 = int32(32)
			}
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v23, l0, v24&int32(58720256)|v32)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
				if v36 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(1)
				} else {
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v41
				v44, v44__h, v48, v48__h = base.Simd_p_fx120(m, v8)
				if v41 != int32(1) {
					v151 = v3
					m.G0 = v8 + int32(80)
					return v151
				} else {
					v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if base.Ui32(v56) <= base.Ui32(int32(29)) {
						v62 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							if v62 != 0 {
							} else {
								v65 = v8 + int32(8)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
								v70 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v70)
								v72 = int32(100)
								v73 = base.I32_div_u_s(v69, v72)
								v76 = int32(1)
								v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(255)<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v78)
								v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v69-v73*v72)&int32(65535)<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 2))) = uint16(v87)
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 7, 1))) = uint8(v70)
								v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 5, 2))) = uint16(v94)
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))))
								v97 = int32(32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 1))) = uint8(v97)
								v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))) = uint16(v101)
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
								v104 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 13, 1))) = uint8(v104)
								v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 11, 2))) = uint16(v108)
								if v53 == int32(39) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
									if v114 != 0 {
										v115 = int32(6)
									} else {
										v115 = int32(0)
									}
									v116 = v115
								} else {
									v116 = v53
								}
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 1))))
								v118 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 1))) = uint8(v118)
								v120 = int32(1)
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(v120)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 14, 2))) = uint16(v122)
								v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 1))))
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v120)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 17, 2))) = uint16(v127)
								if v116 != 0 {
									v129 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))) = uint8(v129)
									v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))))
									v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v116)<<(uint(int32(3))%32))), 18550368, 8)))
									v137 = base.I64_div_s(v131, v136)
									v141 = F_fmt_usec(m, base.I32_wrap_i64(v137), v66+int32(20), v116)
									mBase = m.M
									v144 = v141
								} else {
									v144 = v66 + int32(19)
								}
								v145 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v144 - v66
							}
							v151 = l1
							m.G0 = v8 + int32(80)
							return v151
						}
					} else {
						v65 = v8 + int32(8)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
						v70 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v70)
						v72 = int32(100)
						v73 = base.I32_div_u_s(v69, v72)
						v76 = int32(1)
						v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(255)<<(uint(v76)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v78)
						v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v69-v73*v72)&int32(65535)<<(uint(v76)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 2))) = uint16(v87)
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 7, 1))) = uint8(v70)
						v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v76)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 5, 2))) = uint16(v94)
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))))
						v97 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 1))) = uint8(v97)
						v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v76)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))) = uint16(v101)
						v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
						v104 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 13, 1))) = uint8(v104)
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103<<(uint(v76)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 11, 2))) = uint16(v108)
						if v53 == int32(39) {
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
							if v114 != 0 {
								v115 = int32(6)
							} else {
								v115 = int32(0)
							}
							v116 = v115
						} else {
							v116 = v53
						}
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 1))))
						v118 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 1))) = uint8(v118)
						v120 = int32(1)
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(v120)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 14, 2))) = uint16(v122)
						v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 1))))
						v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v120)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 17, 2))) = uint16(v127)
						if v116 != 0 {
							v129 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))) = uint8(v129)
							v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))))
							v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v116)<<(uint(int32(3))%32))), 18550368, 8)))
							v137 = base.I64_div_s(v131, v136)
							v141 = F_fmt_usec(m, base.I32_wrap_i64(v137), v66+int32(20), v116)
							mBase = m.M
							v144 = v141
						} else {
							v144 = v66 + int32(19)
						}
						v145 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v144 - v66
						v151 = l1
						m.G0 = v8 + int32(80)
						return v151
					}
				}
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 876, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v151 = v3
					m.G0 = v8 + int32(80)
					return v151
				} else {
					v20 = m.G1
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 4)))
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1884, 1))))
					if v29&int32(4) != 0 {
						v32 = int32(64)
					} else {
						v32 = int32(32)
					}
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v8+int32(44), v23, l0, v24&int32(58720256)|v32)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
						if v36 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4))) = int32(1)
						} else {
						}
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v41
						v44, v44__h, v48, v48__h = base.Simd_p_fx120(m, v8)
						if v41 != int32(1) {
							v151 = v3
							m.G0 = v8 + int32(80)
							return v151
						} else {
							v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v56) <= base.Ui32(int32(29)) {
								v62 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if v62 != 0 {
									} else {
										v65 = v8 + int32(8)
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
										v70 = int32(45)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v70)
										v72 = int32(100)
										v73 = base.I32_div_u_s(v69, v72)
										v76 = int32(1)
										v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(255)<<(uint(v76)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v78)
										v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v69-v73*v72)&int32(65535)<<(uint(v76)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 2))) = uint16(v87)
										v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 7, 1))) = uint8(v70)
										v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v76)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 5, 2))) = uint16(v94)
										v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))))
										v97 = int32(32)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 1))) = uint8(v97)
										v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v76)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))) = uint16(v101)
										v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
										v104 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 13, 1))) = uint8(v104)
										v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103<<(uint(v76)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 11, 2))) = uint16(v108)
										if v53 == int32(39) {
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
											if v114 != 0 {
												v115 = int32(6)
											} else {
												v115 = int32(0)
											}
											v116 = v115
										} else {
											v116 = v53
										}
										v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 1))))
										v118 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 1))) = uint8(v118)
										v120 = int32(1)
										v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(v120)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 14, 2))) = uint16(v122)
										v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 1))))
										v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v120)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 17, 2))) = uint16(v127)
										if v116 != 0 {
											v129 = int32(46)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))) = uint8(v129)
											v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))))
											v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v116)<<(uint(int32(3))%32))), 18550368, 8)))
											v137 = base.I64_div_s(v131, v136)
											v141 = F_fmt_usec(m, base.I32_wrap_i64(v137), v66+int32(20), v116)
											mBase = m.M
											v144 = v141
										} else {
											v144 = v66 + int32(19)
										}
										v145 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v144 - v66
									}
									v151 = l1
									m.G0 = v8 + int32(80)
									return v151
								}
							} else {
								v65 = v8 + int32(8)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
								v70 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 1))) = uint8(v70)
								v72 = int32(100)
								v73 = base.I32_div_u_s(v69, v72)
								v76 = int32(1)
								v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(255)<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))) = uint16(v78)
								v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v69-v73*v72)&int32(65535)<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2, 2))) = uint16(v87)
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 7, 1))) = uint8(v70)
								v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 5, 2))) = uint16(v94)
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))))
								v97 = int32(32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 1))) = uint8(v97)
								v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))) = uint16(v101)
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 1))))
								v104 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 13, 1))) = uint8(v104)
								v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103<<(uint(v76)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 11, 2))) = uint16(v108)
								if v53 == int32(39) {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
									if v114 != 0 {
										v115 = int32(6)
									} else {
										v115 = int32(0)
									}
									v116 = v115
								} else {
									v116 = v53
								}
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 1))))
								v118 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 1))) = uint8(v118)
								v120 = int32(1)
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117<<(uint(v120)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 14, 2))) = uint16(v122)
								v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 1))))
								v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124<<(uint(v120)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 17, 2))) = uint16(v127)
								if v116 != 0 {
									v129 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 19, 1))) = uint8(v129)
									v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4))))
									v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v116)<<(uint(int32(3))%32))), 18550368, 8)))
									v137 = base.I64_div_s(v131, v136)
									v141 = F_fmt_usec(m, base.I32_wrap_i64(v137), v66+int32(20), v116)
									mBase = m.M
									v144 = v141
								} else {
									v144 = v66 + int32(19)
								}
								v145 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v145)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v144 - v66
								v151 = l1
								m.G0 = v8 + int32(80)
								return v151
							}
						}
					}
				}
			} else {
				v151 = v3
				m.G0 = v8 + int32(80)
				return v151
			}
		}
	}
}
func F__ZN19Item_copy_timestamp11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v9 != 0 {
		v92 = int32(0)
		m.G0 = v6 + int32(48)
		return v92
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m, v6+int32(12), l0+int32(88), v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
			if v22 == int32(1) {
				v26 = v6 + int32(12)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v32 = int32(100)
				v38 = base.I64_extend_i32_u(v29 + (v30+v31*v32)*v32)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
				if int32(0) < v39 {
					v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))))
					v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))))
					v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))))
					v45 = int64(100)
					v54 = v42 + (v43+(v44+v38*v45)*v45)*v45
				} else {
					v54 = v38
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
				v62 = F_longlong2decimal(m, v54, l1)
				mBase = m.M
				if v55 != 0 {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v68 = base.I32_div_s(v64-int32(1), int32(9))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v68<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v55 * int32(1000)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v56&int32(255) != int32(0)))
				v92 = l1
			} else {
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v85 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = v85
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v85)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v92 = v85
			}
			m.G0 = v6 + int32(48)
			return v92
		}
	}
}
func F__ZN19Item_copy_timestamp7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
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
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v9 != 0 {
		v122 = v3
		m.G0 = v7 + int32(48)
		return v122
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m, v7+int32(12), l0+int32(88), v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
			if v22 != int32(1) {
				v122 = v3
				m.G0 = v7 + int32(48)
				return v122
			} else {
				v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v28) <= base.Ui32(int32(29)) {
					v34 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						if v34 != 0 {
						} else {
							v37 = v7 + int32(12)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
							v42 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v42)
							v44 = int32(100)
							v45 = base.I32_div_u_s(v41, v44)
							v48 = int32(1)
							v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45&int32(255)<<(uint(v48)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v50)
							v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v41-v45*v44)&int32(65535)<<(uint(v48)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v59)
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7, 1))) = uint8(v42)
							v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(v48)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v66)
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 1))))
							v69 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v69)
							v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(v48)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v73)
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 1))))
							v76 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 13, 1))) = uint8(v76)
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(v48)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 11, 2))) = uint16(v80)
							if v25 == int32(39) {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
								if v86 != 0 {
									v87 = int32(6)
								} else {
									v87 = int32(0)
								}
								v88 = v87
							} else {
								v88 = v25
							}
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 1))))
							v90 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 1))) = uint8(v90)
							v92 = int32(1)
							v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v92)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 14, 2))) = uint16(v94)
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 1))))
							v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v92)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 17, 2))) = uint16(v99)
							if v88 != 0 {
								v101 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 19, 1))) = uint8(v101)
								v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))))
								v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v88)<<(uint(int32(3))%32))), 18550368, 8)))
								v109 = base.I64_div_s(v103, v108)
								v113 = F_fmt_usec(m, base.I32_wrap_i64(v109), v38+int32(20), v88)
								mBase = m.M
								v116 = v113
							} else {
								v116 = v38 + int32(19)
							}
							v117 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v117)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v116 - v38
						}
						v122 = l1
						m.G0 = v7 + int32(48)
						return v122
					}
				} else {
					v37 = v7 + int32(12)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
					v42 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v42)
					v44 = int32(100)
					v45 = base.I32_div_u_s(v41, v44)
					v48 = int32(1)
					v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45&int32(255)<<(uint(v48)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v50)
					v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v41-v45*v44)&int32(65535)<<(uint(v48)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v59)
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7, 1))) = uint8(v42)
					v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(v48)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v66)
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 1))))
					v69 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v69)
					v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68<<(uint(v48)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v73)
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 1))))
					v76 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 13, 1))) = uint8(v76)
					v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(v48)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 11, 2))) = uint16(v80)
					if v25 == int32(39) {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
						if v86 != 0 {
							v87 = int32(6)
						} else {
							v87 = int32(0)
						}
						v88 = v87
					} else {
						v88 = v25
					}
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 1))))
					v90 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 1))) = uint8(v90)
					v92 = int32(1)
					v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(v92)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 14, 2))) = uint16(v94)
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 1))))
					v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(v92)%32))), 16019760, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 17, 2))) = uint16(v99)
					if v88 != 0 {
						v101 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 19, 1))) = uint8(v101)
						v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))))
						v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v88)<<(uint(int32(3))%32))), 18550368, 8)))
						v109 = base.I64_div_s(v103, v108)
						v113 = F_fmt_usec(m, base.I32_wrap_i64(v109), v38+int32(20), v88)
						mBase = m.M
						v116 = v113
					} else {
						v116 = v38 + int32(19)
					}
					v117 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v117)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v116 - v38
					v122 = l1
					m.G0 = v7 + int32(48)
					return v122
				}
			}
		}
	}
}
func F__ZN19Item_func_inet_ntoa18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2500, 4)))
	v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v10
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v15 = v13 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	v19 = v11 * int64(31)
	if base.I32_wrap_i64(int64(base.Ui64(v19)>>(uint(int64(32))%64))) != 0 {
		v24 = int32(-1)
	} else {
		v24 = base.I32_wrap_i64(v19)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
	return int32(0)
}
func F__ZN19Item_func_isnotnull8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 348, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6 ^ int32(1)
	}
}
func F__ZN19Item_func_timestamp18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v7)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 260, 4)))
				v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, v7)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					v29 = v20
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
					v32 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, l1, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
						v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						v40 = v38 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v40)
						if base.Ui32(v32) < base.Ui32(v29) {
							v44 = v29
						} else {
							v44 = v32
						}
						if base.Ui32(int32(6)) <= base.Ui32(v44) {
							v47 = int32(6)
						} else {
							v47 = v44
						}
						v48 = base.I64_extend_i32_u(v47)
						if v44 != 0 {
							v53 = int64(20)
						} else {
							v53 = int64(19)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
						return int32(0)
					}
				}
			}
		} else {
			v22 = int32(6)
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 2))))
			if base.Ui32(v22) <= base.Ui32(v23) {
				v26 = v22
			} else {
				v26 = v23
			}
			v29 = v26
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			v32 = F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m, l1, v31)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v40 = v38 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v40)
				if base.Ui32(v32) < base.Ui32(v29) {
					v44 = v29
				} else {
					v44 = v32
				}
				if base.Ui32(int32(6)) <= base.Ui32(v44) {
					v47 = int32(6)
				} else {
					v47 = v44
				}
				v48 = base.I64_extend_i32_u(v47)
				if v44 != 0 {
					v53 = int64(20)
				} else {
					v53 = int64(19)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v48<<(uint(int64(32))%64) | (v53 + v48)
				return int32(0)
			}
		}
	}
}
func F__ZN19Item_func_timestamp8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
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
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v18&int32(4) != 0 {
		v21 = int32(64)
	} else {
		v21 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v10+int32(60), l1, v15, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
		switch v26 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
			v36 = int32(1)
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v45&int32(4) != 0 {
				v48 = int32(64)
			} else {
				v48 = int32(32)
			}
			v50 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v10+int32(24), l1, v10+int32(8), v36, v31, int32(87649415), v48, int32(6))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
				if v52 != int32(2) {
					v336 = v36
				} else {
					v55 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v55)
					v58 = v10 + int32(60)
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 1))))
					if v61 == v62 {
						v64 = int32(-1)
					} else {
						v64 = int32(1)
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
					if v74 == int32(2) {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
						v91 = v77
						v92 = v78
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						v82 = F_calc_daynr(m, v79, v80, v81)
						mBase = m.M
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
						if v83 == int32(2) {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v91 = v82
							v92 = v86
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v90 = F_calc_daynr(m, v87, v88, v89)
							mBase = m.M
							v91 = v82
							v92 = v90
						}
					}
					v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4))))
					v94 = base.I64_extend_i32_s(v64)
					v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))))
					v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4))))
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
					v100 = int32(60)
					v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4))))
					v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))))
					v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))))
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v126 = int64(1000000)
					v128 = v93 - v94*v95 + (v98+(base.I64_extend_i32_u(v99*v100)+(v103*int64(3600)+base.I64_extend_i32_s(v91-v64*v92)*int64(86400)))+(v114*int64(-3600)-(v117+base.I64_extend_i32_u(v118*v100)))*v94)*v126
					v129 = int64(63)
					v130 = v128 >> (uint(v129) % 64)
					v132 = v128 ^ v130 - v130
					v134 = base.I64_div_u_s(v132, v126)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 8))) = v134
					v138 = v132 - v134*v126
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = uint32(v138)
					v142 = base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(v129) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v142)
					v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
					if v144 == int32(0) {
						v156 = v142
					} else {
						v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						if v147 == int64(0) {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							if v150 == int32(0) {
								v156 = v142
							} else {
								v154 = v142 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v154)
								v156 = v154
							}
						} else {
							v154 = v142 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v154)
							v156 = v154
						}
					}
					if v156 != 0 {
						v336 = v36
					} else {
						v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))))
						if v157&int32(1) != 0 {
							v336 = v36
						} else {
							v160 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v160
							v162, v162__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l2, int32(16), v162, v162__h)
							base.Simd_p_v128_store(m, l2, v160, v7, v7__h)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							v169 = base.I64_rem_u_s(v167, int64(86400))
							v170 = base.I32_wrap_i64(v169)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v171
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v160
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
							v179 = int32(3600)
							v180 = base.I32_div_u_s(v170, v179)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v180
							v184 = v170 - v180*v179
							v185 = int32(65535)
							v187 = int32(60)
							v188 = base.I32_div_u_s(v184&v185, v187)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = (v184 - v188*v187) & v185
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
							v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							v200 = base.I64_div_u_s(v198, int64(86400))
							v201 = base.I32_wrap_i64(v200)
							v203 = l2 + int32(4)
							v205 = l2 + int32(8)
							v216 = base.B2i32(base.Ui32(v201-int32(3652425)) < base.Ui32(int32(-3652059)))
							if v216 == int32(0) {
								v219 = int32(100)
								v222 = base.I32_div_u_s(v201*v219, int32(36525))
								v227 = v222 - int32(1)
								v228 = int32(2)
								v234 = base.I32_div_u_s(v227&int32(65535), v219)
								v235 = int32(3)
								v241 = v222*int32(-365) + v201 - int32(base.Ui32(v227)>>(uint(v228)%32)) + int32(base.Ui32(v234*v235+v235)>>(uint(v228)%32))
								v242 = F_calc_days_in_year(m, v222)
								mBase = m.M
								if base.Ui32(v242) < base.Ui32(v241) {
									v244 = v241
									v248 = v242
									v249 = v222
									for {
										v255 = v244 - v248
										v257 = v249 + int32(1)
										v258 = F_calc_days_in_year(m, v257)
										mBase = m.M
										if base.Ui32(v258) < base.Ui32(v255) {
											v244 = v255
											v248 = v258
											v249 = v257
											continue
										} else {
											break
										}
										break
									}
									v260 = v255
									v264 = v258
									v265 = v257
								} else {
									v260 = v241
									v264 = v242
									v265 = v222
								}
								v271 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v271
								v275 = int32(59)
								v277 = base.B2i32(v264 == int32(366)) & base.B2i32(base.Ui32(v275) < base.Ui32(v260))
								v279 = v260 - v271
								if v277 != 0 {
									v283 = v279
								} else {
									v283 = v260
								}
								v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
								if base.Ui32(v285) < base.Ui32(v283) {
									v288 = int32(1)
									v292 = v283
									v294 = v285
									for {
										v300 = v288 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v300
										v304 = v292 - v294
										v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(18550528))), 0, 1))))
										if base.Ui32(v305) < base.Ui32(v304) {
											v288 = v300
											v292 = v304
											v294 = v305
											continue
										} else {
											break
										}
										break
									}
									v311 = v304
								} else {
									v311 = v283
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v265
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v311 + v277&base.B2i32(v279 == v275)
							} else {
							}
							if base.Ui32(v201-int32(3652425)) < base.Ui32(int32(-3652059)) {
								v336 = v36
							} else {
								v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
								v336 = base.B2i32(v332 == int32(0))
							}
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v336)
				m.G0 = v10 + int32(96)
				return v336
			}
		case 1:
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
			v36 = int32(1)
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
			if v45&int32(4) != 0 {
				v48 = int32(64)
			} else {
				v48 = int32(32)
			}
			v50 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v10+int32(24), l1, v10+int32(8), v36, v31, int32(87649415), v48, int32(6))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
				if v52 != int32(2) {
					v336 = v36
				} else {
					v55 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v55)
					v58 = v10 + int32(60)
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
					v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 1))))
					if v61 == v62 {
						v64 = int32(-1)
					} else {
						v64 = int32(1)
					}
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 32, 4)))
					if v74 == int32(2) {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
						v91 = v77
						v92 = v78
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						v82 = F_calc_daynr(m, v79, v80, v81)
						mBase = m.M
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4)))
						if v83 == int32(2) {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v91 = v82
							v92 = v86
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v90 = F_calc_daynr(m, v87, v88, v89)
							mBase = m.M
							v91 = v82
							v92 = v90
						}
					}
					v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4))))
					v94 = base.I64_extend_i32_s(v64)
					v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 4))))
					v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4))))
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
					v100 = int32(60)
					v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4))))
					v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))))
					v117 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))))
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v126 = int64(1000000)
					v128 = v93 - v94*v95 + (v98+(base.I64_extend_i32_u(v99*v100)+(v103*int64(3600)+base.I64_extend_i32_s(v91-v64*v92)*int64(86400)))+(v114*int64(-3600)-(v117+base.I64_extend_i32_u(v118*v100)))*v94)*v126
					v129 = int64(63)
					v130 = v128 >> (uint(v129) % 64)
					v132 = v128 ^ v130 - v130
					v134 = base.I64_div_u_s(v132, v126)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 8))) = v134
					v138 = v132 - v134*v126
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = uint32(v138)
					v142 = base.I32_wrap_i64(int64(base.Ui64(v128) >> (uint(v129) % 64)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v142)
					v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 1))))
					if v144 == int32(0) {
						v156 = v142
					} else {
						v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						if v147 == int64(0) {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							if v150 == int32(0) {
								v156 = v142
							} else {
								v154 = v142 ^ int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v154)
								v156 = v154
							}
						} else {
							v154 = v142 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))) = uint8(v154)
							v156 = v154
						}
					}
					if v156 != 0 {
						v336 = v36
					} else {
						v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))))
						if v157&int32(1) != 0 {
							v336 = v36
						} else {
							v160 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v160
							v162, v162__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l2, int32(16), v162, v162__h)
							base.Simd_p_v128_store(m, l2, v160, v7, v7__h)
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							v169 = base.I64_rem_u_s(v167, int64(86400))
							v170 = base.I32_wrap_i64(v169)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v171
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v160
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(2)
							v179 = int32(3600)
							v180 = base.I32_div_u_s(v170, v179)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v180
							v184 = v170 - v180*v179
							v185 = int32(65535)
							v187 = int32(60)
							v188 = base.I32_div_u_s(v184&v185, v187)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v188
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = (v184 - v188*v187) & v185
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
							v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
							v200 = base.I64_div_u_s(v198, int64(86400))
							v201 = base.I32_wrap_i64(v200)
							v203 = l2 + int32(4)
							v205 = l2 + int32(8)
							v216 = base.B2i32(base.Ui32(v201-int32(3652425)) < base.Ui32(int32(-3652059)))
							if v216 == int32(0) {
								v219 = int32(100)
								v222 = base.I32_div_u_s(v201*v219, int32(36525))
								v227 = v222 - int32(1)
								v228 = int32(2)
								v234 = base.I32_div_u_s(v227&int32(65535), v219)
								v235 = int32(3)
								v241 = v222*int32(-365) + v201 - int32(base.Ui32(v227)>>(uint(v228)%32)) + int32(base.Ui32(v234*v235+v235)>>(uint(v228)%32))
								v242 = F_calc_days_in_year(m, v222)
								mBase = m.M
								if base.Ui32(v242) < base.Ui32(v241) {
									v244 = v241
									v248 = v242
									v249 = v222
									for {
										v255 = v244 - v248
										v257 = v249 + int32(1)
										v258 = F_calc_days_in_year(m, v257)
										mBase = m.M
										if base.Ui32(v258) < base.Ui32(v255) {
											v244 = v255
											v248 = v258
											v249 = v257
											continue
										} else {
											break
										}
										break
									}
									v260 = v255
									v264 = v258
									v265 = v257
								} else {
									v260 = v241
									v264 = v242
									v265 = v222
								}
								v271 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v271
								v275 = int32(59)
								v277 = base.B2i32(v264 == int32(366)) & base.B2i32(base.Ui32(v275) < base.Ui32(v260))
								v279 = v260 - v271
								if v277 != 0 {
									v283 = v279
								} else {
									v283 = v260
								}
								v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18550528, 0, 1))))
								if base.Ui32(v285) < base.Ui32(v283) {
									v288 = int32(1)
									v292 = v283
									v294 = v285
									for {
										v300 = v288 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v300
										v304 = v292 - v294
										v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(18550528))), 0, 1))))
										if base.Ui32(v305) < base.Ui32(v304) {
											v288 = v300
											v292 = v304
											v294 = v305
											continue
										} else {
											break
										}
										break
									}
									v311 = v304
								} else {
									v311 = v283
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v265
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v311 + v277&base.B2i32(v279 == v275)
							} else {
							}
							if base.Ui32(v201-int32(3652425)) < base.Ui32(int32(-3652059)) {
								v336 = v36
							} else {
								v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
								v336 = base.B2i32(v332 == int32(0))
							}
						}
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v336)
				m.G0 = v10 + int32(96)
				return v336
			}
		default:
			v336 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v336)
			m.G0 = v10 + int32(96)
			return v336
		}
	}
}
func F__ZN19Item_func_to_base6413val_str_asciiEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, v12, l0+int32(152))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			v83 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v83)
			v184 = int32(0)
			m.G0 = v9 + int32(16)
			return v184
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			if base.Ui32(int32(1589695686)) < base.Ui32(v23) {
				v83 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v83)
				v184 = int32(0)
				m.G0 = v9 + int32(16)
				return v184
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				v27 = int32(2)
				v30 = base.I32_div_s(v26+v27, int32(3))
				v32 = v30 << (uint(v27) % 32)
				v33 = int32(1)
				v36 = base.I32_div_s(v32-v33, int32(76))
				v39 = v36 + v32 + v33
				v40 = m.G1
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(372))), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2136, 4)))
				if base.Ui32(v39) <= base.Ui32(v44) {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v46 != 0 {
						v49 = base.B2i32(base.Ui32(v39) <= base.Ui32(v46))
					} else {
						v49 = int32(0)
					}
					if v49 != 0 {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v89 = int32(0)
						if v87 != 0 {
							v98 = v88
							v100 = v89
							v102 = v89
							for {
								if v102 == int32(76) {
									v106 = int32(10)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v106)
									v111 = v98 + int32(1)
									v112 = int32(0)
								} else {
									v111 = v98
									v112 = v102
								}
								v113 = v86 + v100
								v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
								v116 = v114 << (uint(int32(8)) % 32)
								if base.Ui32(v100+int32(1)) < base.Ui32(v87) {
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(1))), 0, 1))))
									v124 = v116 | v122
								} else {
									v124 = v116
								}
								v126 = v124 << (uint(int32(8)) % 32)
								if base.Ui32(v100+int32(2)) < base.Ui32(v87) {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(2))), 0, 1))))
									v134 = v126 | v132
								} else {
									v134 = v126
								}
								v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(18))%32)))), 16006944, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v137)
								v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(12))%32))&int32(63))), 16006944, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 1, 1))) = uint8(v143)
								v145 = int32(61)
								v147 = v100 + int32(3)
								if base.Ui32(v147) <= base.Ui32(v87+int32(1)) {
									v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(6))%32))&int32(63))), 16006944, 1))))
									v154 = v153
								} else {
									v154 = v145
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 2, 1))) = uint8(v154)
								if base.Ui32(v147) <= base.Ui32(v87) {
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134&int32(63))), 16006944, 1))))
									v160 = v159
								} else {
									v160 = v145
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 3, 1))) = uint8(v160)
								v162 = int32(4)
								v165 = v111 + v162
								if base.Ui32(v147) < base.Ui32(v87) {
									v98 = v165
									v100 = v147
									v102 = v112 + v162
									continue
								} else {
									break
								}
								break
							}
							v169 = v165
						} else {
							v169 = v88
						}
						v175 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))) = uint8(v175)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v39 - int32(1)
						v181 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v181)
						v184 = l1
						m.G0 = v9 + int32(16)
						return v184
					} else {
						v52 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v39)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							if v52 == int32(0) {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v89 = int32(0)
								if v87 != 0 {
									v98 = v88
									v100 = v89
									v102 = v89
									for {
										if v102 == int32(76) {
											v106 = int32(10)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v106)
											v111 = v98 + int32(1)
											v112 = int32(0)
										} else {
											v111 = v98
											v112 = v102
										}
										v113 = v86 + v100
										v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
										v116 = v114 << (uint(int32(8)) % 32)
										if base.Ui32(v100+int32(1)) < base.Ui32(v87) {
											v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(1))), 0, 1))))
											v124 = v116 | v122
										} else {
											v124 = v116
										}
										v126 = v124 << (uint(int32(8)) % 32)
										if base.Ui32(v100+int32(2)) < base.Ui32(v87) {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(2))), 0, 1))))
											v134 = v126 | v132
										} else {
											v134 = v126
										}
										v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(18))%32)))), 16006944, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v137)
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(12))%32))&int32(63))), 16006944, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 1, 1))) = uint8(v143)
										v145 = int32(61)
										v147 = v100 + int32(3)
										if base.Ui32(v147) <= base.Ui32(v87+int32(1)) {
											v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v134)>>(uint(int32(6))%32))&int32(63))), 16006944, 1))))
											v154 = v153
										} else {
											v154 = v145
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 2, 1))) = uint8(v154)
										if base.Ui32(v147) <= base.Ui32(v87) {
											v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134&int32(63))), 16006944, 1))))
											v160 = v159
										} else {
											v160 = v145
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 3, 1))) = uint8(v160)
										v162 = int32(4)
										v165 = v111 + v162
										if base.Ui32(v147) < base.Ui32(v87) {
											v98 = v165
											v100 = v147
											v102 = v112 + v162
											continue
										} else {
											break
										}
										break
									}
									v169 = v165
								} else {
									v169 = v88
								}
								v175 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 1))) = uint8(v175)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v39 - int32(1)
								v181 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v181)
								v184 = l1
							} else {
								v56 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v56)
								v184 = int32(0)
							}
							m.G0 = v9 + int32(16)
							return v184
						}
					}
				} else {
					v59 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
					v61 = m.G1
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2516, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1204, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 860, 4)))
					m.T0[v71].(func(*base.Module, int32, int32))(m, v9+int32(8), l0)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2136, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v74
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v64, int32(1), int32(1301), v67, v9)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v184 = int32(0)
							m.G0 = v9 + int32(16)
							return v184
						}
					}
				}
			}
		}
	}
}
func F__ZN19Item_func_trig_cond8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(1)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v5 == v3 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v17 = v12
			return v17
		}
	} else {
		v17 = v3
		return v17
	}
}
func F__ZN19Item_variance_field8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 float64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 float64
	_ = v23
	v4 = float64(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = base.B2i32(base.Ui64(v9) <= base.Ui64(base.I64_extend_i32_u(v10)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
	if v9 == int64(1) {
		v23 = v4
		return v23
	} else {
		if base.Ui64(v9) <= base.Ui64(base.I64_extend_i32_u(v10)) {
			v23 = v4
			return v23
		} else {
			if v10 != 0 {
				return base.F64_div(v8, base.F64_convert_i64_u(v9-int64(1)))
			} else {
				v23 = base.F64_div(v8, base.F64_convert_i64_u(v9))
				return v23
			}
		}
	}
}
