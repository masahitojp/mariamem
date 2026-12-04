package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN15Item_cache_real11cache_valueEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v18 float64
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v6 != 0 {
		v7 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v7)
		v9 = m.G1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 208, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v18
			if v14 == int32(5) {
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16248, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 556, 4)))
				if v26 != int32(5) {
				} else {
					v29 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v29)
				}
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
			return base.B2i32(v6 != int32(0))
		}
	} else {
		return base.B2i32(v6 != int32(0))
	}
}
func F__ZN15Item_cache_time7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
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
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v11 != 0 {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v18 != 0 {
			v133 = v3
			m.G0 = v9 - int32(-64)
			return v133
		} else {
			v19 = m.G1
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461148, 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461128, 0, 4)))
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1884, 1))))
			if v30&int32(4) != 0 {
				v33 = int32(64)
			} else {
				v33 = int32(32)
			}
			v37 = base.I64_extend_i32_u(v24|v26|v33) | int64(4294967296)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = v37
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v37
			F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v7+int32(-52), v22, v7+int32(-4), l0, v9)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
				if v46 != int32(2) {
					v133 = v3
					m.G0 = v9 - int32(-64)
					return v133
				} else {
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if base.Ui32(v52) <= base.Ui32(int32(29)) {
						v58 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							if v58 != 0 {
							} else {
								v61 = v7 + int32(-52)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v63 = int32(0)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								if v65 != 0 {
									v70 = v63
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
									if v66 != 0 {
										v70 = v63
									} else {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										v70 = v67 * int32(24)
									}
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
								v72 = v71 + v70
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 1))))
								if v73 != 0 {
									v74 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v74)
									v78 = v62 + int32(1)
								} else {
									v78 = v62
								}
								if base.Ui32(int32(100)) <= base.Ui32(v72) {
									v83 = F_longlong10_to_str(m, base.I64_extend_i32_u(v72), v78, int32(10))
									mBase = m.M
									v90 = v83
								} else {
									v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(1))%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v86)
									v90 = v78 + int32(2)
								}
								v91 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v91)
								if v49 == int32(39) {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
									if v97 != 0 {
										v98 = int32(6)
									} else {
										v98 = int32(0)
									}
									v99 = v98
								} else {
									v99 = v49
								}
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))))
								v101 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 3, 1))) = uint8(v101)
								v103 = int32(1)
								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v103)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 2))) = uint16(v105)
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))))
								v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107<<(uint(v103)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 2))) = uint16(v110)
								if v99 != 0 {
									v112 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 1))) = uint8(v112)
									v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
									v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v99)<<(uint(int32(3))%32))), 18550368, 8)))
									v120 = base.I64_div_s(v114, v119)
									v124 = F_fmt_usec(m, base.I32_wrap_i64(v120), v90+int32(7), v99)
									mBase = m.M
									v127 = v124
								} else {
									v127 = v90 + int32(6)
								}
								v128 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 - v62
							}
							v133 = l1
							m.G0 = v9 - int32(-64)
							return v133
						}
					} else {
						v61 = v7 + int32(-52)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v63 = int32(0)
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
						if v65 != 0 {
							v70 = v63
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
							if v66 != 0 {
								v70 = v63
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
								v70 = v67 * int32(24)
							}
						}
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
						v72 = v71 + v70
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 1))))
						if v73 != 0 {
							v74 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v74)
							v78 = v62 + int32(1)
						} else {
							v78 = v62
						}
						if base.Ui32(int32(100)) <= base.Ui32(v72) {
							v83 = F_longlong10_to_str(m, base.I64_extend_i32_u(v72), v78, int32(10))
							mBase = m.M
							v90 = v83
						} else {
							v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(1))%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v86)
							v90 = v78 + int32(2)
						}
						v91 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v91)
						if v49 == int32(39) {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
							if v97 != 0 {
								v98 = int32(6)
							} else {
								v98 = int32(0)
							}
							v99 = v98
						} else {
							v99 = v49
						}
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))))
						v101 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 3, 1))) = uint8(v101)
						v103 = int32(1)
						v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v103)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 2))) = uint16(v105)
						v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))))
						v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107<<(uint(v103)%32))), 16019760, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 2))) = uint16(v110)
						if v99 != 0 {
							v112 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 1))) = uint8(v112)
							v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
							v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v99)<<(uint(int32(3))%32))), 18550368, 8)))
							v120 = base.I64_div_s(v114, v119)
							v124 = F_fmt_usec(m, base.I32_wrap_i64(v120), v90+int32(7), v99)
							mBase = m.M
							v127 = v124
						} else {
							v127 = v90 + int32(6)
						}
						v128 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 - v62
						v133 = l1
						m.G0 = v9 - int32(-64)
						return v133
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 876, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v18 != 0 {
					v133 = v3
					m.G0 = v9 - int32(-64)
					return v133
				} else {
					v19 = m.G1
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461148, 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461128, 0, 4)))
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1884, 1))))
					if v30&int32(4) != 0 {
						v33 = int32(64)
					} else {
						v33 = int32(32)
					}
					v37 = base.I64_extend_i32_u(v24|v26|v33) | int64(4294967296)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = v37
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v37
					F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m, v7+int32(-52), v22, v7+int32(-4), l0, v9)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						if v46 != int32(2) {
							v133 = v3
							m.G0 = v9 - int32(-64)
							return v133
						} else {
							v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if base.Ui32(v52) <= base.Ui32(int32(29)) {
								v58 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									if v58 != 0 {
									} else {
										v61 = v7 + int32(-52)
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v63 = int32(0)
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										if v65 != 0 {
											v70 = v63
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
											if v66 != 0 {
												v70 = v63
											} else {
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
												v70 = v67 * int32(24)
											}
										}
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
										v72 = v71 + v70
										v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 1))))
										if v73 != 0 {
											v74 = int32(45)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v74)
											v78 = v62 + int32(1)
										} else {
											v78 = v62
										}
										if base.Ui32(int32(100)) <= base.Ui32(v72) {
											v83 = F_longlong10_to_str(m, base.I64_extend_i32_u(v72), v78, int32(10))
											mBase = m.M
											v90 = v83
										} else {
											v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(1))%32))), 16019760, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v86)
											v90 = v78 + int32(2)
										}
										v91 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v91)
										if v49 == int32(39) {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
											if v97 != 0 {
												v98 = int32(6)
											} else {
												v98 = int32(0)
											}
											v99 = v98
										} else {
											v99 = v49
										}
										v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))))
										v101 = int32(58)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 3, 1))) = uint8(v101)
										v103 = int32(1)
										v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v103)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 2))) = uint16(v105)
										v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))))
										v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107<<(uint(v103)%32))), 16019760, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 2))) = uint16(v110)
										if v99 != 0 {
											v112 = int32(46)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 1))) = uint8(v112)
											v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
											v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v99)<<(uint(int32(3))%32))), 18550368, 8)))
											v120 = base.I64_div_s(v114, v119)
											v124 = F_fmt_usec(m, base.I32_wrap_i64(v120), v90+int32(7), v99)
											mBase = m.M
											v127 = v124
										} else {
											v127 = v90 + int32(6)
										}
										v128 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v128)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 - v62
									}
									v133 = l1
									m.G0 = v9 - int32(-64)
									return v133
								}
							} else {
								v61 = v7 + int32(-52)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v63 = int32(0)
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								if v65 != 0 {
									v70 = v63
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
									if v66 != 0 {
										v70 = v63
									} else {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										v70 = v67 * int32(24)
									}
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
								v72 = v71 + v70
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 1))))
								if v73 != 0 {
									v74 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v74)
									v78 = v62 + int32(1)
								} else {
									v78 = v62
								}
								if base.Ui32(int32(100)) <= base.Ui32(v72) {
									v83 = F_longlong10_to_str(m, base.I64_extend_i32_u(v72), v78, int32(10))
									mBase = m.M
									v90 = v83
								} else {
									v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(int32(1))%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v86)
									v90 = v78 + int32(2)
								}
								v91 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v91)
								if v49 == int32(39) {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
									if v97 != 0 {
										v98 = int32(6)
									} else {
										v98 = int32(0)
									}
									v99 = v98
								} else {
									v99 = v49
								}
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))))
								v101 = int32(58)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 3, 1))) = uint8(v101)
								v103 = int32(1)
								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v103)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 2))) = uint16(v105)
								v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))))
								v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107<<(uint(v103)%32))), 16019760, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 2))) = uint16(v110)
								if v99 != 0 {
									v112 = int32(46)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 1))) = uint8(v112)
									v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4))))
									v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v99)<<(uint(int32(3))%32))), 18550368, 8)))
									v120 = base.I64_div_s(v114, v119)
									v124 = F_fmt_usec(m, base.I32_wrap_i64(v120), v90+int32(7), v99)
									mBase = m.M
									v127 = v124
								} else {
									v127 = v90 + int32(6)
								}
								v128 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v127 - v62
								v133 = l1
								m.G0 = v9 - int32(-64)
								return v133
							}
						}
					}
				}
			} else {
				v133 = v3
				m.G0 = v9 - int32(-64)
				return v133
			}
		}
	}
}
func F__ZN15Item_direct_ref7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int64(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v8
	}
}
func F__ZN15Item_direct_ref8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, v6, l1, l2, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
		return v9
	}
}
func F__ZN15Item_dyncol_get7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 float64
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
	var v51 int32
	_ = v51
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
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v441 int32
	_ = v441
	var v451 int32
	_ = v451
	var v460 int32
	_ = v460
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v729 int32
	_ = v729
	var v737 int32
	_ = v737
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v948 int32
	_ = v948
	var v958 int32
	_ = v958
	var v968 int32
	_ = v968
	var v977 int32
	_ = v977
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1008 int32
	_ = v1008
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1020 int32
	_ = v1020
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1108 int32
	_ = v1108
	var v1112 int32
	_ = v1112
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1200 int32
	_ = v1200
	var v1201 int64
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1219 int32
	_ = v1219
	var v1229 int32
	_ = v1229
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1247 int32
	_ = v1247
	var v1253 int32
	_ = v1253
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(240)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v9 + int32(94)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 8))) = int64(343597383680)
	goto L4
L1:
	;
	v1240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 1))))
	if v1240 == int32(1) {
		goto L303
	} else {
		goto L304
	}
L2:
	;
	v1236 = int32(0)
	goto L1
L3:
	;
	v1229 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1229)
	goto L2
L4:
	;
	v22 = m.G1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
	goto L7
L5:
	;
	if v1195 == int32(0) {
		goto L3
	} else {
		goto L302
	}
L6:
	;
	v1200 = int32(m.ExcTag)
	v1201 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v1204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 1))))
	if v1204 == int32(1) {
		goto L293
	} else {
		goto L294
	}
L7:
	;
	v30 = F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m, l0, v25, v9+int32(176), v9+int32(72))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if v30 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4)))
	switch v32 {
	case 0:
		goto L3
	case 1, 2:
		goto L14
	case 3:
		goto L13
	case 4, 9:
		goto L12
	case 5:
		goto L11
	case 6, 7, 8:
		goto L10
	default:
		v1236 = l1
		goto L1
	}
L10:
	;
	v1138 = l1 + int32(4)
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v1139) <= base.Ui32(int32(29)) {
		goto L282
	} else {
		goto L283
	}
L11:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 4)))
	v73 = int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 220, 4)))
	if base.Ui32(v74) <= base.Ui32(v73) {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
	if base.Ui32(v46) < base.Ui32(v45) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v39 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8)))
	v43 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v39, int32(39), int32(18522012), int32(1))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L16
	}
L14:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 8)))
	v37 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v33, base.B2i32(v32 == int32(2)), int32(18522012))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v1236 = l1
	goto L1
L16:
	;
	v1236 = l1
	goto L1
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 188, 4)))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v60 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4)))
	if base.Ui32(v45+v48) < base.Ui32(v46) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v51
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 188, 4)))
	v56 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v46, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v1236 = l1
	goto L1
L21:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v63)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v58
	v1236 = l1
	goto L1
L24:
	;
	goto L23
L25:
	;
	v77 = v73
	goto L27
L26:
	;
	v77 = v74
	goto L27
L27:
	;
	v79 = int32(0)
	v83 = v72 + v77 + base.B2i32(v79 < v72) + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v83
	v86 = l1 + int32(4)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v83) <= base.Ui32(v87) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v90 = v87
	goto L30
L29:
	;
	v90 = v79
	goto L30
L30:
	;
	if v90 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v93 = F__ZN13Binary_string10real_allocEm(m, v86, v83)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L6
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v96 = v9 + int32(220)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v99 = v9 + int32(68)
	v102 = int32(32)
	v111 = m.G0
	v113 = v111 - int32(16)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))))
	v119 = base.I32_rem_s(v115-int32(1), int32(9))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(236))), 0, 4)))
	if v115 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if v93 != 0 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	if v315 != 0 {
		goto L157
	} else {
		goto L158
	}
L37:
	;
	v245 = v234 & int32(65535)
	if int32(0)-v245 == v114 {
		goto L62
	} else {
		goto L63
	}
L38:
	;
	v234 = int32(0)
	v239 = v122
	goto L37
L39:
	;
	goto L40
L40:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v126 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v185 = base.I32_rem_u_s((v172-int32(1))&int32(65535), int32(9))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185<<(uint(int32(2))%32))), 16037152, 4)))
	if v176 < v188 {
		goto L56
	} else {
		goto L57
	}
L42:
	;
	v172 = v115
	v174 = v122
	v176 = v126
	goto L41
L43:
	;
	goto L44
L44:
	;
	v128 = v122 + int32(4)
	v131 = v115 + (v119 ^ int32(-1))
	v133 = v131 & int32(65535)
	if v133 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v234 = int32(0)
	v239 = v128
	goto L37
L46:
	;
	goto L47
L47:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v137 != 0 {
		v172 = v131
		v174 = v128
		v176 = v137
		goto L41
	} else {
		goto L48
	}
L48:
	;
	v147 = v133
	v151 = v122 + int32(8)
	goto L50
L49:
	;
	v172 = v155
	v174 = v160 - int32(4)
	v176 = v158
	goto L41
L50:
	;
	v155 = v147 - int32(9)
	v157 = v155 & int32(65535)
	if v157 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v234 = int32(0)
	v239 = v151
	goto L37
L52:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v160 = v151 + int32(4)
	if v158 == int32(0) {
		v147 = v157
		v151 = v160
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	goto L49
L56:
	;
	v196 = v172
	v197 = v185
	goto L59
L57:
	;
	v220 = v172
	goto L58
L58:
	;
	v234 = v220
	v239 = v174
	goto L37
L59:
	;
	v204 = int32(1)
	v205 = v196 - v204
	v207 = v197 - v204
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v176 < v212 {
		v196 = v205
		v197 = v207
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v220 = v205
	goto L58
L61:
	;
	goto L60
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 4))) = int32(0)
	v253 = int32(1)
	v254 = v113 + int32(12)
	goto L64
L63:
	;
	v253 = v245
	v254 = v239
	goto L64
L64:
	;
	v256 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	goto L66
L66:
	;
	goto L67
L67:
	;
	if base.Ui32(v253) <= base.Ui32(int32(1)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v261 = int32(1)
	goto L70
L69:
	;
	v261 = v253
	goto L70
L70:
	;
	goto L72
L72:
	;
	goto L73
L73:
	;
	v267 = v256 + (v261 + (base.B2i32(v114 != int32(0)) + v114))
	goto L76
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v310
	v318 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v310)), 0, 1))) = uint8(v318)
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	if v320 != 0 {
		goto L102
	} else {
		goto L103
	}
L76:
	;
	goto L77
L77:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v278 = v276 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v278
	if v267 < v276 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v309 = v114
	v310 = v267
	v312 = v253
	v313 = v114
	v315 = int32(0)
	goto L74
L88:
	;
	goto L89
L89:
	;
	v281 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	v282 = int32(0)
	v283 = v267 - v278
	v288 = v283 - base.B2i32(v114 != v282)&base.B2i32(v114 < v283)
	v289 = v114 - v288
	v290 = base.B2i32(v114 < v288)
	if v114 < v288 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v291 = v282
	goto L92
L91:
	;
	v291 = v289
	goto L92
L92:
	;
	v293 = int32(0)
	if v114 < v288 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v298 = v289
	goto L95
L94:
	;
	v298 = v293
	goto L95
L95:
	;
	v300 = int32(1)
	if v283 <= v114+v300 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v305 = v300
	goto L98
L97:
	;
	v305 = int32(2)
	goto L98
L98:
	;
	if v114 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v307 = v305
	goto L101
L100:
	;
	v307 = int32(2)
	goto L101
L101:
	;
	v309 = v291
	v310 = v281 + (v291 + v261 + base.B2i32(v291 != v293))
	v312 = v298 + v253
	v313 = v291
	v315 = v307
	goto L74
L102:
	;
	v321 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v321)
	v325 = v97 + int32(1)
	goto L104
L103:
	;
	v325 = v97
	goto L104
L104:
	;
	if v313 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v481 = v261 - v312 - base.B2i32(v312 == int32(0))
	if v481 != 0 {
		goto L130
	} else {
		goto L131
	}
L106:
	;
	v328 = v325 + v261
	v329 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v329)
	v332 = v328 + int32(1)
	if int32(0) < v313 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v336 = int32(0)
	if v336 < v312 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v451 = v332
	goto L109
L109:
	;
	if v309 == v313 {
		goto L105
	} else {
		goto L128
	}
L110:
	;
	v339 = int32(8)
	goto L112
L111:
	;
	v339 = v336
	goto L112
L112:
	;
	v342 = base.I32_div_s(v339+v312, int32(9))
	v348 = v254 + v342<<(uint(int32(2))%32)
	v349 = v313
	v352 = v332
	goto L113
L113:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v361 = int32(9)
	if base.Ui32(v361) <= base.Ui32(v349) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v451 = v431
	goto L109
L115:
	;
	v364 = v361
	goto L117
L116:
	;
	v364 = v349
	goto L117
L117:
	;
	if v364&int32(1) != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v368 = base.I32_div_s(v360, int32(100000000))
	v370 = v368 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 1))) = uint8(v370)
	v372 = int32(1)
	v382 = v352 + v372
	v383 = (v368*int32(-100000000) + v360) * int32(10)
	v384 = v364 - v372
	goto L120
L119:
	;
	v382 = v352
	v383 = v360
	v384 = v364
	goto L120
L120:
	;
	if v349 != int32(1) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v393 = v382
	v394 = v383
	v397 = v384
	goto L124
L122:
	;
	v431 = v382
	goto L123
L123:
	;
	v441 = int32(9)
	if v441 < v349 {
		v348 = v348 + int32(4)
		v349 = v349 - v441
		v352 = v431
		goto L113
	} else {
		goto L127
	}
L124:
	;
	v402 = base.I32_div_s(v394, int32(100000000))
	v403 = int32(48)
	v404 = v402 + v403
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))) = uint8(v404)
	v410 = v402*int32(-100000000) + v394
	v412 = base.I32_div_s(v410, int32(10000000))
	v414 = v412 + v403
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+int32(1))), 0, 1))) = uint8(v414)
	v421 = int32(2)
	v422 = v393 + v421
	v424 = v397 - v421
	if v424 != 0 {
		v393 = v422
		v394 = v412*int32(-1000000000) + v410*int32(100)
		v397 = v424
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v431 = v422
	goto L123
L126:
	;
	goto L125
L127:
	;
	goto L114
L128:
	;
	v460 = v309 - v313
	if v460 == int32(0) {
		goto L105
	} else {
		goto L129
	}
L129:
	;
	base.MemoryFill(m, v451, v102, v460)
	goto L105
L130:
	;
	if v481 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v484 = v325
	goto L132
L132:
	;
	if v312 != 0 {
		goto L137
	} else {
		goto L138
	}
L133:
	;
	base.MemoryFill(m, v325, v102, v481)
	goto L135
L134:
	;
	goto L135
L135:
	;
	v484 = v325 + v481
	goto L132
L136:
	;
	goto L36
L137:
	;
	if v312 <= int32(0) {
		goto L136
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v595 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v595)
	goto L136
L140:
	;
	v491 = base.I32_div_u_s(v312+int32(8), int32(9))
	v495 = v484 + v312
	v497 = v254 + v491<<(uint(int32(2))%32)
	v503 = v312
	goto L141
L141:
	;
	v510 = v497 - int32(4)
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	v512 = int32(9)
	if base.Ui32(v512) <= base.Ui32(v503) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L136
L143:
	;
	if v503 != int32(1) {
		goto L150
	} else {
		goto L151
	}
L144:
	;
	v515 = v512
	goto L146
L145:
	;
	v515 = v503
	goto L146
L146:
	;
	if v515&int32(1) == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v532 = v495
	v533 = v511
	v534 = v515
	goto L143
L148:
	;
	goto L149
L149:
	;
	v520 = int32(1)
	v521 = v495 - v520
	v523 = base.I32_div_s(v511, int32(10))
	v528 = v523*int32(246) + v511 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))) = uint8(v528)
	v532 = v521
	v533 = v523
	v534 = v515 - v520
	goto L143
L150:
	;
	v545 = v533
	v546 = v532 - int32(2)
	v549 = v534
	goto L153
L151:
	;
	v577 = v532
	goto L152
L152:
	;
	v591 = int32(9)
	if v591 < v503 {
		v495 = v577
		v497 = v510
		v503 = v503 - v591
		goto L141
	} else {
		goto L156
	}
L153:
	;
	v554 = base.I32_div_s(v545, int32(10))
	v556 = base.I32_div_s(v545, int32(100))
	v557 = int32(246)
	v560 = int32(48)
	v561 = v554 + v556*v557 + v560
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 1))) = uint8(v561)
	v569 = v554*v557 + v545 + v560
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546+int32(1))), 0, 1))) = uint8(v569)
	v571 = int32(2)
	v572 = v546 - v571
	v574 = v549 - v571
	if v574 != 0 {
		v545 = v556
		v546 = v572
		v549 = v574
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v577 = v572 + int32(2)
	goto L152
L155:
	;
	goto L154
L156:
	;
	goto L142
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(40)
	v613 = int32(16)
	v614 = v9 + v613
	v616 = v9 + int32(12)
	v619 = int32(32)
	v628 = m.G0
	v630 = v628 - v613
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v632 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))))
	v636 = base.I32_rem_s(v632-int32(1), int32(9))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(236))), 0, 4)))
	if v632 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L158:
	;
	goto L159
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1135
	v1236 = l1
	goto L1
L160:
	;
	v1131 = F__Z25decimal_operation_resultsiPKcS0_(m, v315, v9+int32(16), int32(8745393))
	mBase = m.M
	v1132 = m.ExcPending
	if v1132 != 0 {
		goto L6
	} else {
		goto L281
	}
L161:
	;
	v762 = v751 & int32(65535)
	if int32(0)-v762 == v631 {
		goto L186
	} else {
		goto L187
	}
L162:
	;
	v751 = int32(0)
	v756 = v639
	goto L161
L163:
	;
	goto L164
L164:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	if v643 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v702 = base.I32_rem_u_s((v689-int32(1))&int32(65535), int32(9))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702<<(uint(int32(2))%32))), 16037152, 4)))
	if v693 < v705 {
		goto L180
	} else {
		goto L181
	}
L166:
	;
	v689 = v632
	v691 = v639
	v693 = v643
	goto L165
L167:
	;
	goto L168
L168:
	;
	v645 = v639 + int32(4)
	v648 = v632 + (v636 ^ int32(-1))
	v650 = v648 & int32(65535)
	if v650 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v751 = int32(0)
	v756 = v645
	goto L161
L170:
	;
	goto L171
L171:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	if v654 != 0 {
		v689 = v648
		v691 = v645
		v693 = v654
		goto L165
	} else {
		goto L172
	}
L172:
	;
	v664 = v650
	v668 = v639 + int32(8)
	goto L174
L173:
	;
	v689 = v672
	v691 = v677 - int32(4)
	v693 = v675
	goto L165
L174:
	;
	v672 = v664 - int32(9)
	v674 = v672 & int32(65535)
	if v674 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v751 = int32(0)
	v756 = v668
	goto L161
L176:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 0, 4)))
	v677 = v668 + int32(4)
	if v675 == int32(0) {
		v664 = v674
		v668 = v677
		goto L174
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	goto L175
L179:
	;
	goto L173
L180:
	;
	v713 = v689
	v714 = v702
	goto L183
L181:
	;
	v737 = v689
	goto L182
L182:
	;
	v751 = v737
	v756 = v691
	goto L161
L183:
	;
	v721 = int32(1)
	v722 = v713 - v721
	v724 = v714 - v721
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v693 < v729 {
		v713 = v722
		v714 = v724
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v737 = v722
	goto L182
L185:
	;
	goto L184
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 12, 4))) = int32(0)
	v770 = int32(1)
	v771 = v630 + int32(12)
	goto L188
L187:
	;
	v770 = v762
	v771 = v756
	goto L188
L188:
	;
	v773 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	goto L190
L190:
	;
	goto L191
L191:
	;
	if base.Ui32(v770) <= base.Ui32(int32(1)) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v778 = int32(1)
	goto L194
L193:
	;
	v778 = v770
	goto L194
L194:
	;
	goto L196
L196:
	;
	goto L197
L197:
	;
	v784 = v773 + (v778 + (base.B2i32(v631 != int32(0)) + v631))
	goto L200
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4))) = v827
	v835 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+v827)), 0, 1))) = uint8(v835)
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	if v837 != 0 {
		goto L226
	} else {
		goto L227
	}
L200:
	;
	goto L201
L201:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	v795 = v793 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4))) = v795
	if v784 < v793 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v826 = v631
	v827 = v784
	v829 = v770
	v830 = v631
	goto L198
L212:
	;
	goto L213
L213:
	;
	v798 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	v799 = int32(0)
	v800 = v784 - v795
	v805 = v800 - base.B2i32(v631 != v799)&base.B2i32(v631 < v800)
	v806 = v631 - v805
	v807 = base.B2i32(v631 < v805)
	if v631 < v805 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v808 = v799
	goto L216
L215:
	;
	v808 = v806
	goto L216
L216:
	;
	v810 = int32(0)
	if v631 < v805 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v815 = v806
	goto L219
L218:
	;
	v815 = v810
	goto L219
L219:
	;
	goto L220
L220:
	;
	goto L222
L222:
	;
	goto L223
L223:
	;
	goto L225
L225:
	;
	v826 = v808
	v827 = v798 + (v808 + v778 + base.B2i32(v808 != v810))
	v829 = v815 + v770
	v830 = v808
	goto L198
L226:
	;
	v838 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 1))) = uint8(v838)
	v842 = v9 + int32(17)
	goto L228
L227:
	;
	v842 = v614
	goto L228
L228:
	;
	if v830 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v998 = v778 - v829 - base.B2i32(v829 == int32(0))
	if v998 != 0 {
		goto L254
	} else {
		goto L255
	}
L230:
	;
	v845 = v842 + v778
	v846 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 0, 1))) = uint8(v846)
	v849 = v845 + int32(1)
	if int32(0) < v830 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v853 = int32(0)
	if v853 < v829 {
		goto L234
	} else {
		goto L235
	}
L232:
	;
	v968 = v849
	goto L233
L233:
	;
	if v826 == v830 {
		goto L229
	} else {
		goto L252
	}
L234:
	;
	v856 = int32(8)
	goto L236
L235:
	;
	v856 = v853
	goto L236
L236:
	;
	v859 = base.I32_div_s(v856+v829, int32(9))
	v865 = v771 + v859<<(uint(int32(2))%32)
	v866 = v830
	v869 = v849
	goto L237
L237:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	v878 = int32(9)
	if base.Ui32(v878) <= base.Ui32(v866) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v968 = v948
	goto L233
L239:
	;
	v881 = v878
	goto L241
L240:
	;
	v881 = v866
	goto L241
L241:
	;
	if v881&int32(1) != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v885 = base.I32_div_s(v877, int32(100000000))
	v887 = v885 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 1))) = uint8(v887)
	v889 = int32(1)
	v899 = v869 + v889
	v900 = (v885*int32(-100000000) + v877) * int32(10)
	v901 = v881 - v889
	goto L244
L243:
	;
	v899 = v869
	v900 = v877
	v901 = v881
	goto L244
L244:
	;
	if v866 != int32(1) {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	v910 = v899
	v911 = v900
	v914 = v901
	goto L248
L246:
	;
	v948 = v899
	goto L247
L247:
	;
	v958 = int32(9)
	if v958 < v866 {
		v865 = v865 + int32(4)
		v866 = v866 - v958
		v869 = v948
		goto L237
	} else {
		goto L251
	}
L248:
	;
	v919 = base.I32_div_s(v911, int32(100000000))
	v920 = int32(48)
	v921 = v919 + v920
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))) = uint8(v921)
	v927 = v919*int32(-100000000) + v911
	v929 = base.I32_div_s(v927, int32(10000000))
	v931 = v929 + v920
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910+int32(1))), 0, 1))) = uint8(v931)
	v938 = int32(2)
	v939 = v910 + v938
	v941 = v914 - v938
	if v941 != 0 {
		v910 = v939
		v911 = v929*int32(-1000000000) + v927*int32(100)
		v914 = v941
		goto L248
	} else {
		goto L250
	}
L249:
	;
	v948 = v939
	goto L247
L250:
	;
	goto L249
L251:
	;
	goto L238
L252:
	;
	v977 = v826 - v830
	if v977 == int32(0) {
		goto L229
	} else {
		goto L253
	}
L253:
	;
	base.MemoryFill(m, v968, v619, v977)
	goto L229
L254:
	;
	if v998 != 0 {
		goto L257
	} else {
		goto L258
	}
L255:
	;
	v1001 = v842
	goto L256
L256:
	;
	if v829 != 0 {
		goto L261
	} else {
		goto L262
	}
L257:
	;
	base.MemoryFill(m, v842, v619, v998)
	goto L259
L258:
	;
	goto L259
L259:
	;
	v1001 = v842 + v998
	goto L256
L260:
	;
	goto L160
L261:
	;
	if v829 <= int32(0) {
		goto L260
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1112 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 1))) = uint8(v1112)
	goto L260
L264:
	;
	v1008 = base.I32_div_u_s(v829+int32(8), int32(9))
	v1012 = v1001 + v829
	v1014 = v771 + v1008<<(uint(int32(2))%32)
	v1020 = v829
	goto L265
L265:
	;
	v1027 = v1014 - int32(4)
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4)))
	v1029 = int32(9)
	if base.Ui32(v1029) <= base.Ui32(v1020) {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	goto L260
L267:
	;
	if v1020 != int32(1) {
		goto L274
	} else {
		goto L275
	}
L268:
	;
	v1032 = v1029
	goto L270
L269:
	;
	v1032 = v1020
	goto L270
L270:
	;
	if v1032&int32(1) == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1049 = v1012
	v1050 = v1028
	v1051 = v1032
	goto L267
L272:
	;
	goto L273
L273:
	;
	v1037 = int32(1)
	v1038 = v1012 - v1037
	v1040 = base.I32_div_s(v1028, int32(10))
	v1045 = v1040*int32(246) + v1028 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 1))) = uint8(v1045)
	v1049 = v1038
	v1050 = v1040
	v1051 = v1032 - v1037
	goto L267
L274:
	;
	v1062 = v1050
	v1063 = v1049 - int32(2)
	v1066 = v1051
	goto L277
L275:
	;
	v1094 = v1049
	goto L276
L276:
	;
	v1108 = int32(9)
	if v1108 < v1020 {
		v1012 = v1094
		v1014 = v1027
		v1020 = v1020 - v1108
		goto L265
	} else {
		goto L280
	}
L277:
	;
	v1071 = base.I32_div_s(v1062, int32(10))
	v1073 = base.I32_div_s(v1062, int32(100))
	v1074 = int32(246)
	v1077 = int32(48)
	v1078 = v1071 + v1073*v1074 + v1077
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 1))) = uint8(v1078)
	v1086 = v1071*v1074 + v1062 + v1077
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063+int32(1))), 0, 1))) = uint8(v1086)
	v1088 = int32(2)
	v1089 = v1063 - v1088
	v1091 = v1066 - v1088
	if v1091 != 0 {
		v1062 = v1073
		v1063 = v1089
		v1066 = v1091
		goto L277
	} else {
		goto L279
	}
L278:
	;
	v1094 = v1089 + int32(2)
	goto L276
L279:
	;
	goto L278
L280:
	;
	goto L266
L281:
	;
	goto L159
L282:
	;
	v1143 = F__ZN13Binary_string10real_allocEm(m, v1138, int32(30))
	mBase = m.M
	v1144 = m.ExcPending
	if v1144 != 0 {
		goto L6
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	v1146 = v9 + int32(184)
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	v1148 = int32(39)
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 32, 4)))
	switch v1150 + int32(2) {
	case 0, 1:
		goto L289
	case 2:
		goto L291
	case 3:
		goto L292
	case 4:
		goto L290
	default:
		goto L288
	}
L285:
	;
	if v1143 != 0 {
		goto L3
	} else {
		goto L286
	}
L286:
	;
	goto L284
L287:
	;
	goto L5
L288:
	;
	v1195 = int32(0)
	goto L287
L289:
	;
	v1190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 1))) = uint8(v1190)
	goto L288
L290:
	;
	v1189 = F_my_time_to_str(m, v1146, v1147, v1148)
	mBase = m.M
	v1195 = v1189
	goto L287
L291:
	;
	v1154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 2))))
	v1155 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 4, 1))) = uint8(v1155)
	v1157 = int32(100)
	v1158 = base.I32_div_u_s(v1154, v1157)
	v1161 = int32(1)
	v1163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158&int32(255)<<(uint(v1161)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 2))) = uint16(v1163)
	v1172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1154-v1158*v1157)&int32(65535)<<(uint(v1161)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 2, 2))) = uint16(v1172)
	v1174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 7, 1))) = uint8(v1155)
	v1179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174<<(uint(v1161)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 5, 2))) = uint16(v1179)
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 8, 1))))
	v1182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 10, 1))) = uint8(v1182)
	v1186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181<<(uint(v1161)%32))), 16019760, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 8, 2))) = uint16(v1186)
	v1195 = int32(10)
	goto L287
L292:
	;
	v1153 = F_my_datetime_to_str(m, v1146, v1147, v1148)
	mBase = m.M
	v1195 = v1153
	goto L287
L293:
	;
	v1207 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 1))) = uint8(v1207)
	goto L296
L294:
	;
	goto L295
L295:
	;
	{
		m.ExcTag = uint32(v1200)
		m.ExcVals[0] = uint64(v1201)
		m.ExcPending = 1
	}
	goto L300
L296:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	F_my_free(m, v1209)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L295
L298:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v1219 = m.ExcPending
	if v1219 != 0 {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	goto L297
L300:
	;
	return int32(0)
L301:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18522012)
	v1236 = l1
	goto L1
L303:
	;
	v1243 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 1))) = uint8(v1243)
	goto L306
L304:
	;
	goto L305
L305:
	;
	m.G0 = v9 + int32(240)
	return v1236
L306:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4)))
	F_my_free(m, v1245)
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	goto L305
L308:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v1253 = m.ExcPending
	if v1253 != 0 {
		goto L300
	} else {
		goto L310
	}
L309:
	;
	goto L307
L310:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_dyncol_get8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 float64
	_ = v43
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 float64
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v108 int32
	_ = v108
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
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(192)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v16 + int32(46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(343597383680)
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(372))), 0, 4)))
	v37 = F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m, l0, v32, v16+int32(128), v16+int32(24))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v172 = int32(m.ExcTag)
		v173 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v16
		v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
		if v176 == int32(1) {
			v179 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
			F_my_free(m, v181)
			mBase = m.M
			v183 = m.ExcPending
			if v183 != 0 {
				m.ExcPending = 0
				m.G0 = v16
				F__ZSt9terminatev(m)
				mBase = m.M
				v191 = m.ExcPending
				if v191 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v172)
					m.ExcVals[0] = uint64(v173)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v172)
				m.ExcVals[0] = uint64(v173)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v39 = int32(1)
		if v37 != 0 {
			v224 = v39
			v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
			if v232 == int32(1) {
				v235 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
				v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
				F_my_free(m, v237)
				mBase = m.M
				v239 = m.ExcPending
				if v239 != 0 {
					m.ExcPending = 0
					m.G0 = v16
					F__ZSt9terminatev(m)
					mBase = m.M
					v245 = m.ExcPending
					if v245 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v16 + int32(192)
					return v224
				}
			} else {
				m.G0 = v16 + int32(192)
				return v224
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
			switch v40 - int32(1) {
			case 0:
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8)))
				v49 = int32(0)
				v50 = v45
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))) = uint8(v49)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v50
				v53 = int32(0)
				v58 = F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v16+int32(8), l2, l3, v53, v53)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v172 = int32(m.ExcTag)
					v173 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v16
					v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v176 == int32(1) {
						v179 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v181)
						mBase = m.M
						v183 = m.ExcPending
						if v183 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v172)
							m.ExcVals[0] = uint64(v173)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v58 != 0 {
						v218 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
						v224 = v218
					} else {
						v224 = v53
					}
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v232 == int32(1) {
						v235 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v237)
						mBase = m.M
						v239 = m.ExcPending
						if v239 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v245 = m.ExcPending
							if v245 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					} else {
						m.G0 = v16 + int32(192)
						return v224
					}
				}
			case 1:
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8)))
				if v46 < int64(0) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8))) = int64(4895412794951729152)
					v64 = float64(1.8446744073709552e+19)
					v65 = int32(0)
					v68 = F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v64, l2, l3, v65, v65)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						v172 = int32(m.ExcTag)
						v173 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
						if v176 == int32(1) {
							v179 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							F_my_free(m, v181)
							mBase = m.M
							v183 = m.ExcPending
							if v183 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v172)
									m.ExcVals[0] = uint64(v173)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v68 != 0 {
							v218 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
							v224 = v218
						} else {
							v224 = v65
						}
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
						if v232 == int32(1) {
							v235 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							F_my_free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v16 + int32(192)
								return v224
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					}
				} else {
					v49 = v39
					v50 = v46
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 1))) = uint8(v49)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v50
					v53 = int32(0)
					v58 = F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v16+int32(8), l2, l3, v53, v53)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						v172 = int32(m.ExcTag)
						v173 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
						if v176 == int32(1) {
							v179 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							F_my_free(m, v181)
							mBase = m.M
							v183 = m.ExcPending
							if v183 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v172)
									m.ExcVals[0] = uint64(v173)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v58 != 0 {
							v218 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
							v224 = v218
						} else {
							v224 = v53
						}
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
						if v232 == int32(1) {
							v235 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							F_my_free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v16 + int32(192)
								return v224
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					}
				}
			case 2:
				v43 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 8)))
				v64 = v43
				v65 = int32(0)
				v68 = F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v64, l2, l3, v65, v65)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					v172 = int32(m.ExcTag)
					v173 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v16
					v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v176 == int32(1) {
						v179 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v181)
						mBase = m.M
						v183 = m.ExcPending
						if v183 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v172)
							m.ExcVals[0] = uint64(v173)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v68 != 0 {
						v218 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
						v224 = v218
					} else {
						v224 = v65
					}
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v232 == int32(1) {
						v235 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v237)
						mBase = m.M
						v239 = m.ExcPending
						if v239 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v245 = m.ExcPending
							if v245 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					} else {
						m.G0 = v16 + int32(192)
						return v224
					}
				}
			case 3:
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
				v79 = m.G0
				v81 = v79 - int32(560)
				m.G0 = v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 556, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 552, 4))) = l2
				v85 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 548, 4))) = v85
				v87 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 540, 8))) = v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 536, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 532, 4))) = v85
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 524, 8))) = v87
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 1))) = uint8(v85)
				F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m, l2, l1, v81+int32(12), v77, v78, int32(18522012), l3)
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					v101 = int32(m.ExcTag)
					v102 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v81
					F__ZN8Temporal9Warn_pushD2Ev(m, v81+int32(12))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
					} else {
						{
							m.ExcTag = uint32(v101)
							m.ExcVals[0] = uint64(v102)
							m.ExcPending = 1
						}
					}
					v172 = int32(m.ExcTag)
					v173 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v16
					v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v176 == int32(1) {
						v179 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v181)
						mBase = m.M
						v183 = m.ExcPending
						if v183 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v172)
							m.ExcVals[0] = uint64(v173)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 524, 4)))
					if v111 != 0 {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 548, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 544, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 540, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 536, 4)))
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 552, 4)))
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4)))
						if int32(0) <= v117 {
							if v117 == int32(2) {
								v124 = int32(8635969)
							} else {
								v124 = int32(8634795)
							}
							if v117 != 0 {
								v126 = v124
							} else {
								v126 = int32(8623537)
							}
							v137 = v126
						} else {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 556, 4)))
							if v128&int32(24) != 0 {
								v137 = int32(8577824)
							} else {
								if v128&int32(4) != 0 {
									v135 = int32(8635969)
								} else {
									v135 = int32(8634795)
								}
								v137 = v135
							}
						}
						F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v115, int32(base.Ui32(v117)>>(uint(int32(31))%32)), v111, v137, v114, v113, v112, v81+int32(12))
						mBase = m.M
						v143 = m.ExcPending
						if v143 != 0 {
							m.ExcPending = 0
							m.G0 = v81
							F__ZSt9terminatev(m)
							mBase = m.M
							v149 = m.ExcPending
							if v149 != 0 {
								v172 = int32(m.ExcTag)
								v173 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v16
								v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
								if v176 == int32(1) {
									v179 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
									F_my_free(m, v181)
									mBase = m.M
									v183 = m.ExcPending
									if v183 != 0 {
										m.ExcPending = 0
										m.G0 = v16
										F__ZSt9terminatev(m)
										mBase = m.M
										v191 = m.ExcPending
										if v191 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v172)
											m.ExcVals[0] = uint64(v173)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v172)
										m.ExcVals[0] = uint64(v173)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v81 + int32(560)
							v204 = int32(0)
							if base.B2i32(v110 == int32(-2)) == v204 {
								v224 = v204
							} else {
								v218 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
								v224 = v218
							}
							v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
							if v232 == int32(1) {
								v235 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
								v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
								F_my_free(m, v237)
								mBase = m.M
								v239 = m.ExcPending
								if v239 != 0 {
									m.ExcPending = 0
									m.G0 = v16
									F__ZSt9terminatev(m)
									mBase = m.M
									v245 = m.ExcPending
									if v245 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v16 + int32(192)
									return v224
								}
							} else {
								m.G0 = v16 + int32(192)
								return v224
							}
						}
					} else {
						m.G0 = v81 + int32(560)
						v204 = int32(0)
						if base.B2i32(v110 == int32(-2)) == v204 {
							v224 = v204
						} else {
							v218 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
							v224 = v218
						}
						v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
						if v232 == int32(1) {
							v235 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
							F_my_free(m, v237)
							mBase = m.M
							v239 = m.ExcPending
							if v239 != 0 {
								m.ExcPending = 0
								m.G0 = v16
								F__ZSt9terminatev(m)
								mBase = m.M
								v245 = m.ExcPending
								if v245 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v16 + int32(192)
								return v224
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					}
				}
			case 4:
				v70 = int32(0)
				v75 = F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v16+int32(172), l2, l3, v70, v70)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					v172 = int32(m.ExcTag)
					v173 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v16
					v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v176 == int32(1) {
						v179 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v179)
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v181)
						mBase = m.M
						v183 = m.ExcPending
						if v183 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v172)
							m.ExcVals[0] = uint64(v173)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v75 != 0 {
						v218 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
						v224 = v218
					} else {
						v224 = v70
					}
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
					if v232 == int32(1) {
						v235 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						F_my_free(m, v237)
						mBase = m.M
						v239 = m.ExcPending
						if v239 != 0 {
							m.ExcPending = 0
							m.G0 = v16
							F__ZSt9terminatev(m)
							mBase = m.M
							v245 = m.ExcPending
							if v245 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v16 + int32(192)
							return v224
						}
					} else {
						m.G0 = v16 + int32(192)
						return v224
					}
				}
			case 5, 6, 7:
				v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v193
				v196, v196__h = base.Simd_p_v128_load(m, v16, int32(152))
				base.Simd_p_v128_store(m, l2, int32(16), v196, v196__h)
				v200, v200__h = base.Simd_p_v128_load(m, v16, int32(136))
				v201 = int32(0)
				base.Simd_p_v128_store(m, l2, v201, v200, v200__h)
				v224 = v201
				v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
				if v232 == int32(1) {
					v235 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
					v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
					F_my_free(m, v237)
					mBase = m.M
					v239 = m.ExcPending
					if v239 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v245 = m.ExcPending
						if v245 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v16 + int32(192)
						return v224
					}
				} else {
					m.G0 = v16 + int32(192)
					return v224
				}
			default:
				v218 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v218)
				v224 = v218
				v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))))
				if v232 == int32(1) {
					v235 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 1))) = uint8(v235)
					v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
					F_my_free(m, v237)
					mBase = m.M
					v239 = m.ExcPending
					if v239 != 0 {
						m.ExcPending = 0
						m.G0 = v16
						F__ZSt9terminatev(m)
						mBase = m.M
						v245 = m.ExcPending
						if v245 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v16 + int32(192)
						return v224
					}
				} else {
					m.G0 = v16 + int32(192)
					return v224
				}
			}
		}
	}
}
func F__ZN15Item_func_equalC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88, v88__h uint64
	_, _ = v88, v88__h
	v5 = int64(0)
	v6, v6__h = 0x0, 0x0
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v10
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16362360)
	v23 = v7 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v23
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16363304)
	v37 = v30 | v29
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v37)
	v39 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 200, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 192, 4))) = v7 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 184, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 168, 4))) = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 164, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = v7 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 136, 4))) = v23
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 208, 2))) = uint16(v10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 300, 8))) = v39
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 309, 1))) = uint8(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 292, 4))) = v7 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 196, 4))) = v10
	v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v73 = v71 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v73)>>(uint(int64(32))%64))) != 0 {
		v78 = int32(-1)
	} else {
		v78 = base.I32_wrap_i64(v73)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v78
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 308, 1))) = uint8(v80)
	v82 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 392, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 296, 4))) = v80
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 412, 2))) = uint16(v80)
	v88, v88__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(396), v88, v88__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 416, 4))) = v82
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 436, 2))) = uint16(v80)
	base.Simd_p_v128_store(m, v7, int32(420), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = int32(16231428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16230516)
	return v7
}
func F__ZN15Item_func_fieldD0Ev(m *base.Module, l0 int32) {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16402668)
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
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v20 == int32(1) {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v23)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v25)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v36 == int32(1) {
						v39 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v41)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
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
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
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
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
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
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v36 == int32(1) {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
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
func F__ZN15Item_func_ltrim7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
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
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(800)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v13 + int32(32)
	goto L3
L1:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v247 == int32(1) {
		goto L72
	} else {
		goto L73
	}
L2:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v235
	v239 = v184
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 148, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v28, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v214 = int32(m.ExcTag)
	v215 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v218 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
	if v35 != 0 {
		v239 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v37 != int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if base.Ui32(v55) <= base.Ui32(v56-int32(1)) {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v53 = l0 + int32(152)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v42, v13+int32(8))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v51)
	if v51 != 0 {
		v239 = v3
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v53 = v47
	goto L8
L14:
	;
	v61 = l0 + int32(128)
	if v55 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v83 = v82 + v55
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v56 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 880, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32) int32)(m, l0, v61)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v69
	v73 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v68, v55)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L5
	} else {
		goto L21
	}
L20:
	;
	v239 = v66
	goto L1
L21:
	;
	if v73 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v75 = int32(0)
	F_my_error(m, int32(1037), v55, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v80
	v239 = v61
	goto L1
L25:
	;
	v239 = v75
	goto L1
L26:
	;
	v184 = l0 + int32(128)
	if v148 == v83 {
		goto L56
	} else {
		goto L57
	}
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v168
	v172 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v82, v55)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L5
	} else {
		goto L51
	}
L28:
	;
	if v148 != v82 {
		goto L26
	} else {
		goto L50
	}
L29:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v89 = v82
	v90 = v55
	goto L32
L30:
	;
	goto L31
L31:
	;
	if v55-v56 < int32(0) {
		goto L27
	} else {
		goto L36
	}
L32:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v98 != v87 {
		v148 = v89
		goto L28
	} else {
		goto L34
	}
L33:
	;
	v148 = v83
	goto L28
L34:
	;
	v100 = int32(1)
	v103 = v90 - v100
	if v103 != 0 {
		v89 = v89 + v100
		v90 = v103
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v109 = v82
	goto L37
L37:
	;
	v118 = int32(0)
	if v56 == v118 {
		v142 = v118
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v148 = v145
	goto L28
L39:
	;
	if v142 != 0 {
		v148 = v109
		goto L28
	} else {
		goto L48
	}
L40:
	;
	goto L39
L41:
	;
	v123 = v109
	v124 = v84
	v125 = v56
	goto L42
L42:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v129 == v130 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v142 = v129 - v130
	goto L40
L44:
	;
	v132 = int32(1)
	v137 = v125 - v132
	if v137 != 0 {
		v123 = v123 + v132
		v124 = v124 + v132
		v125 = v137
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	v142 = v118
	goto L40
L48:
	;
	v145 = v109 + v56
	if base.Ui32(v145) <= base.Ui32(v83-v56) {
		v109 = v145
		goto L37
	} else {
		goto L49
	}
L49:
	;
	goto L38
L50:
	;
	goto L27
L51:
	;
	if v172 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v174 = int32(0)
	F_my_error(m, int32(1037), v55, v174)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L5
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v181
	v239 = l0 + int32(128)
	goto L1
L55:
	;
	v239 = v174
	goto L1
L56:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 880, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32) int32)(m, l0, v184)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L5
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v190
	v194 = v83 - v148
	v195 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v148, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L5
	} else {
		goto L60
	}
L59:
	;
	v239 = v188
	goto L1
L60:
	;
	if v195 == int32(0) {
		goto L2
	} else {
		goto L61
	}
L61:
	;
	v199 = int32(0)
	F_my_error(m, int32(1037), v194, v199)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	v239 = v199
	goto L1
L63:
	;
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v221)
	goto L66
L64:
	;
	goto L65
L65:
	;
	{
		m.ExcTag = uint32(v214)
		m.ExcVals[0] = uint64(v215)
		m.ExcPending = 1
	}
	goto L70
L66:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v223)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L65
L68:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L67
L70:
	;
	return int32(0)
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v250 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v250)
	goto L75
L73:
	;
	goto L74
L74:
	;
	m.G0 = v13 + int32(800)
	return v239
L75:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L70
	} else {
		goto L79
	}
L78:
	;
	goto L76
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN15Item_func_month7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1884, 1))))
	if v19&int32(4) != 0 {
		v22 = int32(64)
	} else {
		v22 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(12), v14, v16, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int64(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		if v27 == int32(0) {
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
			v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))))
			v39 = v37
		} else {
			v33 = base.B2i32(v27 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
			if v27 != int32(1) {
				v39 = int64(0)
			} else {
				v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))))
				v39 = v37
			}
		}
		m.G0 = v7 + int32(48)
		return v39
	}
}
func F__ZN15Item_func_rightD2Ev(m *base.Module, l0 int32) int32 {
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
	var v21 int32
	_ = v21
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
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16551000)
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
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN15Item_func_round18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 100, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 684, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v7, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__ZN15Item_func_round7real_opEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 float64
	_ = v2
	var v10 int32
	_ = v10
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
	var v18 float64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v48 float64
	_ = v48
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v57 int32
	_ = v57
	var v67 float64
	_ = v67
	var v75 float64
	_ = v75
	var v89 float64
	_ = v89
	var v98 float64
	_ = v98
	var v101 float64
	_ = v101
	var v104 float64
	_ = v104
	var v107 float64
	_ = v107
	var v111 float64
	_ = v111
	v2 = float64(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return float64(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
		if v24 != 0 {
			v111 = v2
			m.G0 = v12 + int32(32)
			return v111
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32) int64)(m, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return float64(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
				if v33 != 0 {
					v111 = v2
				} else {
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
					v37 = v29 >> (uint(int64(63)) % 64)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 10, 1))))
					if v41 != 0 {
						v42 = v29
					} else {
						v42 = v29 ^ v37 - v37
					}
					if base.Ui64(v42) <= base.Ui64(int64(308)) {
						v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v42)<<(uint(int32(3))%32))), 16007296, 8)))
						v52 = v48
					} else {
						v51 = F_pow(m, float64(10), base.F64_convert_i64_u(v42))
						mBase = m.M
						v52 = v51
					}
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = base.F64_div(v18, v52)
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = base.F64_mul(v18, v52)
					v57 = int32(0)
					if base.B2i32(v41 == v57)&base.B2i32(v29 < int64(0)) == v57 {
						if base.F64_eq(base.F64_abs(v52), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
							v111 = v18
						} else {
							v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
							if base.F64_eq(base.F64_abs(v67), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
								v104 = v18
							} else {
								if v35&int32(1) == int32(0) {
									v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
									v104 = base.F64_div(base.F64_nearest(v101), v52)
								} else {
									v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
									if base.F64_ge(v18, float64(0)) == int32(0) {
										v104 = base.F64_div(base.F64_ceil(v75), v52)
									} else {
										v104 = base.F64_div(base.F64_floor(v75), v52)
									}
								}
							}
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v104
							v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
							v111 = v107
						}
					} else {
						if base.F64_eq(base.F64_abs(v52), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
							v111 = v2
						} else {
							if v35&int32(1) == int32(0) {
								v98 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
								v104 = base.F64_mul(v52, base.F64_nearest(v98))
							} else {
								v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
								if base.F64_ge(v18, float64(0)) != 0 {
									v104 = base.F64_mul(v52, base.F64_floor(v89))
								} else {
									v104 = base.F64_mul(v52, base.F64_ceil(v89))
								}
							}
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v104
							v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
							v111 = v107
						}
					}
				}
				m.G0 = v12 + int32(32)
				return v111
			}
		}
	}
}
func F__ZN15Item_func_truth20count_sargable_condsEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4))) = v3 + int32(1)
	return int32(0)
}
func F__ZN15Item_hex_hybrid8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v4 == int32(0) {
		return float64(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v11 = int32(8)
		if base.Ui32(v11) <= base.Ui32(v4) {
			v14 = v11
		} else {
			v14 = v4
		}
		v15 = v9 + v4 - v14
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		if v4 == int32(1) {
			v60 = v16
		} else {
			v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
			v22 = v19 | v16<<(uint(int64(8))%64)
			if v4 == int32(2) {
				v60 = v22
			} else {
				v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
				v28 = v25 | v22<<(uint(int64(8))%64)
				if v4 == int32(3) {
					v60 = v28
				} else {
					v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
					v34 = v31 | v28<<(uint(int64(8))%64)
					if v4 == int32(4) {
						v60 = v34
					} else {
						v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
						v40 = v37 | v34<<(uint(int64(8))%64)
						if v4 == int32(5) {
							v60 = v40
						} else {
							v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
							v46 = v43 | v40<<(uint(int64(8))%64)
							if v4 == int32(6) {
								v60 = v46
							} else {
								v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
								v52 = v49 | v46<<(uint(int64(8))%64)
								if v4 == int32(7) {
									v60 = v52
								} else {
									v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
									v60 = v55 | v52<<(uint(int64(8))%64)
								}
							}
						}
					}
				}
			}
		}
		return base.F64_convert_i64_u(v60)
	}
}
func F__ZN15Item_name_const10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 152, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v7)
		return v7
	}
}
func F__ZN15Item_name_const7is_nullEv(m *base.Module, l0 int32) int32 {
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
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 348, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
