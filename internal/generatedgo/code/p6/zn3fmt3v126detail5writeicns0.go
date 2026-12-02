package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEiTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v22 int64
	_ = v22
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	v11 = int32(31)
	v12 = l1 >> (uint(v11) % 32)
	v14 = l1 ^ v12 - v12
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.I32_clz(v14|int32(1))^v11)<<(uint(int32(3))%32))), 16599024, 8)))
	v27 = base.I32_wrap_i64(int64(base.Ui64(v22+base.I64_extend_i32_u(v14)) >> (uint(int64(32)) % 64)))
	v30 = v27 + int32(base.Ui32(l1)>>(uint(v11)%32))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = v30 + v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v33) < base.Ui32(v32) {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		m.T0[v35].(func(*base.Module, int32, int32))(m, l0, v32)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v40 = v38 + v30
			if base.Ui32(v39) < base.Ui32(v40) {
				v117 = v38
				v118 = v39
				if l1 < int32(0) {
					v122 = v117 + int32(1)
					if base.Ui32(v118) < base.Ui32(v122) {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						m.T0[v124].(func(*base.Module, int32, int32))(m, l0, v122)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v130 = v127
							v131 = v127 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
							v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v130 = v117
						v131 = v122
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
						v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v42 = v38
				v43 = v40
				v45 = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v47 == int32(0) {
					v117 = v43
					v118 = v45
					if l1 < int32(0) {
						v122 = v117 + int32(1)
						if base.Ui32(v118) < base.Ui32(v122) {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							m.T0[v124].(func(*base.Module, int32, int32))(m, l0, v122)
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								return
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v130 = v127
								v131 = v127 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v135 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
								v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v130 = v117
							v131 = v122
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
							v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v50 = v42 + v47
					if l1 < int32(0) {
						v53 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v53)
						v57 = v50 + int32(1)
					} else {
						v57 = v50
					}
					if base.Ui32(int32(100)) <= base.Ui32(v14) {
						v64 = v14
						v67 = v27
						for {
							v75 = base.I64_extend_i32_u(v64) * int64(5497558139)
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(31))%64)))&int32(254))), 16599280, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(2)+v67)), 0, 2))) = uint16(v81)
							v84 = v67 - int32(2)
							v89 = base.I32_wrap_i64(int64(base.Ui64(v75) >> (uint(int64(39)) % 64)))
							if base.Ui32(int32(9999)) < base.Ui32(v64) {
								v64 = v89
								v67 = v84
								continue
							} else {
								break
							}
							break
						}
						v92 = v89
						v95 = v84
					} else {
						v92 = v14
						v95 = v27
					}
					if base.Ui32(int32(10)) <= base.Ui32(v92) {
						v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(int32(1))%32))), 16599538, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v95-int32(2))), 0, 2))) = uint16(v107)
						return
					} else {
						v113 = v92 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v95-int32(1))), 0, 1))) = uint8(v113)
						return
					}
				}
			}
		}
	} else {
		v42 = v31
		v43 = v32
		v45 = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v47 == int32(0) {
			v117 = v43
			v118 = v45
			if l1 < int32(0) {
				v122 = v117 + int32(1)
				if base.Ui32(v118) < base.Ui32(v122) {
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					m.T0[v124].(func(*base.Module, int32, int32))(m, l0, v122)
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						return
					} else {
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v130 = v127
						v131 = v127 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
						v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v130 = v117
					v131 = v122
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v131
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v135 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v130)), 0, 1))) = uint8(v135)
					v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v139 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v14, v27)
				mBase = m.M
				v140 = m.ExcPending
				if v140 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v50 = v42 + v47
			if l1 < int32(0) {
				v53 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v53)
				v57 = v50 + int32(1)
			} else {
				v57 = v50
			}
			if base.Ui32(int32(100)) <= base.Ui32(v14) {
				v64 = v14
				v67 = v27
				for {
					v75 = base.I64_extend_i32_u(v64) * int64(5497558139)
					v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(int64(31))%64)))&int32(254))), 16599280, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(2)+v67)), 0, 2))) = uint16(v81)
					v84 = v67 - int32(2)
					v89 = base.I32_wrap_i64(int64(base.Ui64(v75) >> (uint(int64(39)) % 64)))
					if base.Ui32(int32(9999)) < base.Ui32(v64) {
						v64 = v89
						v67 = v84
						continue
					} else {
						break
					}
					break
				}
				v92 = v89
				v95 = v84
			} else {
				v92 = v14
				v95 = v27
			}
			if base.Ui32(int32(10)) <= base.Ui32(v92) {
				v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92<<(uint(int32(1))%32))), 16599538, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v95-int32(2))), 0, 2))) = uint16(v107)
				return
			} else {
				v113 = v92 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v95-int32(1))), 0, 1))) = uint8(v113)
				return
			}
		}
	}
}
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEExTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	v10 = int64(63)
	v11 = l1 >> (uint(v10) % 64)
	v13 = l1 ^ v11 - v11
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(base.I64_clz(v13|int64(1)))^int32(63))), 16599744, 1))))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(3))%32))), 16599808, 8)))
	v25 = v20 - base.B2i32(base.Ui64(v13) < base.Ui64(v23))
	v29 = v25 + base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(v10)%64)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = v29 + v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v32) < base.Ui32(v31) {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		m.T0[v34].(func(*base.Module, int32, int32))(m, l0, v31)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v39 = v37 + v29
			if base.Ui32(v38) < base.Ui32(v39) {
				v113 = v37
				v114 = v38
				if l1 < int64(0) {
					v118 = v113 + int32(1)
					if base.Ui32(v114) < base.Ui32(v118) {
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						m.T0[v120].(func(*base.Module, int32, int32))(m, l0, v118)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return
						} else {
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v126 = v123
							v127 = v123 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v131 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
							v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v126 = v113
						v127 = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v131 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
						v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v41 = v37
				v42 = v39
				v44 = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v42
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v46 == int32(0) {
					v113 = v42
					v114 = v44
					if l1 < int64(0) {
						v118 = v113 + int32(1)
						if base.Ui32(v114) < base.Ui32(v118) {
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							m.T0[v120].(func(*base.Module, int32, int32))(m, l0, v118)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return
							} else {
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v126 = v123
								v127 = v123 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v131 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
								v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v126 = v113
							v127 = v118
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v131 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
							v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v49 = v41 + v46
					if l1 < int64(0) {
						v52 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v52)
						v56 = v49 + int32(1)
					} else {
						v56 = v49
					}
					if base.Ui64(int64(100)) <= base.Ui64(v13) {
						v63 = v13
						v66 = v25
						for {
							v71 = int64(100)
							v72 = base.I64_div_u_s(v63, v71)
							v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v63-v72*v71)<<(uint(int32(1))%32))), 16599538, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56-int32(2)+v66)), 0, 2))) = uint16(v79)
							v82 = v66 - int32(2)
							if base.Ui64(int64(9999)) < base.Ui64(v63) {
								v63 = v72
								v66 = v82
								continue
							} else {
								break
							}
							break
						}
						v87 = v72
						v90 = v82
					} else {
						v87 = v13
						v90 = v25
					}
					if base.Ui64(int64(10)) <= base.Ui64(v87) {
						v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v87)<<(uint(int32(1))%32))), 16599538, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v90-int32(2))), 0, 2))) = uint16(v102)
						return
					} else {
						v109 = base.I32_wrap_i64(v87) | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v90-int32(1))), 0, 1))) = uint8(v109)
						return
					}
				}
			}
		}
	} else {
		v41 = v30
		v42 = v31
		v44 = v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v42
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v46 == int32(0) {
			v113 = v42
			v114 = v44
			if l1 < int64(0) {
				v118 = v113 + int32(1)
				if base.Ui32(v114) < base.Ui32(v118) {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					m.T0[v120].(func(*base.Module, int32, int32))(m, l0, v118)
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						return
					} else {
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v126 = v123
						v127 = v123 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v131 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
						v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					v126 = v113
					v127 = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v127
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v131 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v126)), 0, 1))) = uint8(v131)
					v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v135 = F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, v13, v25)
				mBase = m.M
				v136 = m.ExcPending
				if v136 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v49 = v41 + v46
			if l1 < int64(0) {
				v52 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v52)
				v56 = v49 + int32(1)
			} else {
				v56 = v49
			}
			if base.Ui64(int64(100)) <= base.Ui64(v13) {
				v63 = v13
				v66 = v25
				for {
					v71 = int64(100)
					v72 = base.I64_div_u_s(v63, v71)
					v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v63-v72*v71)<<(uint(int32(1))%32))), 16599538, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56-int32(2)+v66)), 0, 2))) = uint16(v79)
					v82 = v66 - int32(2)
					if base.Ui64(int64(9999)) < base.Ui64(v63) {
						v63 = v72
						v66 = v82
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
				v90 = v82
			} else {
				v87 = v13
				v90 = v25
			}
			if base.Ui64(int64(10)) <= base.Ui64(v87) {
				v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v87)<<(uint(int32(1))%32))), 16599538, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v90-int32(2))), 0, 2))) = uint16(v102)
				return
			} else {
				v109 = base.I32_wrap_i64(v87) | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v90-int32(1))), 0, 1))) = uint8(v109)
				return
			}
		}
	}
}
