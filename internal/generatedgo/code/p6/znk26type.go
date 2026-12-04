package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK26Type_handler_string_result16print_item_valueEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZNK12Type_handler22print_item_value_csstrEP3THDP4ItemP6String(m, l1, l2, l3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK26Type_handler_string_result18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v21 int32
	_ = v21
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
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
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
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v18&int32(1) != 0 {
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v21)
		v25 = l1 + v21
	} else {
		v25 = l1
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 216, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, l2, l4)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return
	} else {
		if v28 == int32(0) {
			if v18&int32(1) != 0 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v36 = v34 + int32(1)
				if v36 == int32(0) {
				} else {
					base.MemoryFill(m, v25-int32(1), int32(0), v36)
				}
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				if v43 == int32(0) {
				} else {
					base.MemoryFill(m, v25, int32(0), v43)
				}
			}
			m.G0 = v15 + int32(16)
			return
		} else {
			v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
			if v48&int32(64) != 0 {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4)))
				v58 = base.I32_div_u_s(v55, v57)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
				m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v15+int32(4), v17, v25, v53, v54*v58, v60, v61, int32(192))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return
				} else {
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
					if v67&int32(2) == int32(0) {
					} else {
						v72 = m.G1
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(372))), 0, 4)))
						v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16536, 8))) = v76 + int64(1)
					}
					m.G0 = v15 + int32(16)
					return
				}
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v82 = v80 - v81
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				if base.Ui32(v82) < base.Ui32(v83) {
					v85 = v82
				} else {
					v85 = v83
				}
				v86 = v82 - v83
				if v81 != 0 {
					v88 = v25 + v82
					v90 = int32(8)
					switch v81 - int32(1) {
					case 0:
						v109 = v85
					case 1:
						v103 = v90
						v104 = v85
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v104)
						v109 = int32(base.Ui32(v85) >> (uint(v103) % 32))
					case 2:
						v98 = v90
						v99 = v85
						v100 = int32(16)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 1))) = uint8(v99)
						v103 = v100
						v104 = int32(base.Ui32(v85) >> (uint(v98) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v104)
						v109 = int32(base.Ui32(v85) >> (uint(v103) % 32))
					default:
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 3, 1))) = uint8(v85)
						v98 = int32(16)
						v99 = int32(base.Ui32(v85) >> (uint(int32(8)) % 32))
						v100 = int32(24)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 1))) = uint8(v99)
						v103 = v100
						v104 = int32(base.Ui32(v85) >> (uint(v98) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))) = uint8(v104)
						v109 = int32(base.Ui32(v85) >> (uint(v103) % 32))
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v109)
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
					v113 = v112
				} else {
					v113 = v83
				}
				if base.Ui32(v82) < base.Ui32(v86) {
					v118 = int32(0)
				} else {
					v118 = v86
				}
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
				m.T0[v124].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v15+int32(4), v17, v25, v85, v85, v121, v113, int32(64))
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return
				} else {
					v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
					if v127&int32(2) != 0 {
						v130 = m.G1
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(372))), 0, 4)))
						v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16536, 8))) = v134 + int64(1)
					} else {
					}
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4)))
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 52, 4)))
					m.T0[v148].(func(*base.Module, int32, int32, int32, int32))(m, v17, v25+v85, v118, (v140^int32(-1))<<(uint(int32(1))%32)&int32(32))
					mBase = m.M
					v150 = m.ExcPending
					if v150 != 0 {
						return
					} else {
						m.G0 = v15 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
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
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(192)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4))) = v10 + int32(118)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, l1, v10+int32(96))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v64 = int32(m.ExcTag)
		v65 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
		if v68 == int32(1) {
			v71 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v71)
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
			F_my_free(m, v73)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v64)
					m.ExcVals[0] = uint64(v65)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v64)
				m.ExcVals[0] = uint64(v65)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v27 == int32(0) {
			v99 = int32(6)
			v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
			if base.Ui32(v99) <= base.Ui32(v100) {
				v103 = v99
			} else {
				v103 = v100
			}
			v107 = v103
			v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
			if v108 == int32(1) {
				v111 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v111)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
				F_my_free(m, v113)
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(192)
					return v107 & int32(65535)
				}
			} else {
				m.G0 = v10 + int32(192)
				return v107 & int32(65535)
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
			if l2 != 0 {
				v39 = F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, v10+int32(48), l0, v10+int32(84), v33, v32, v31, int32(36))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v39 != 0 {
						v99 = int32(6)
						v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
						if base.Ui32(v99) <= base.Ui32(v100) {
							v103 = v99
						} else {
							v103 = v100
						}
						v107 = v103
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
						if v108 == int32(1) {
							v111 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v111)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
							F_my_free(m, v113)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(192)
								return v107 & int32(65535)
							}
						} else {
							m.G0 = v10 + int32(192)
							return v107 & int32(65535)
						}
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 8))) = int64(8589934628)
						v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v43
						F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, v10+int32(48), l0, v10+int32(84), v10)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							v64 = int32(m.ExcTag)
							v65 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
							if v68 == int32(1) {
								v71 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v71)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
								F_my_free(m, v73)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4)))
							if v51 == int32(2) {
								v91 = int32(6)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
								if base.Ui32(v91) <= base.Ui32(v92) {
									v95 = v91
								} else {
									v95 = v92
								}
								v107 = v95
							} else {
								v99 = int32(6)
								v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
								if base.Ui32(v99) <= base.Ui32(v100) {
									v103 = v99
								} else {
									v103 = v100
								}
								v107 = v103
							}
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
							if v108 == int32(1) {
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v111)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
								F_my_free(m, v113)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(192)
									return v107 & int32(65535)
								}
							} else {
								m.G0 = v10 + int32(192)
								return v107 & int32(65535)
							}
						}
					}
				}
			} else {
				v59 = F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, v10+int32(12), l0, v10+int32(84), v33, v32, v31, int32(33))
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v59 != 0 {
						v99 = int32(6)
						v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
						if base.Ui32(v99) <= base.Ui32(v100) {
							v103 = v99
						} else {
							v103 = v100
						}
						v107 = v103
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
						if v85 == int32(0) {
							v91 = int32(6)
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
							if base.Ui32(v91) <= base.Ui32(v92) {
								v95 = v91
							} else {
								v95 = v92
							}
							v107 = v95
						} else {
							if v85 != int32(1) {
								v99 = int32(6)
								v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
								if base.Ui32(v99) <= base.Ui32(v100) {
									v103 = v99
								} else {
									v103 = v100
								}
								v107 = v103
							} else {
								v91 = int32(6)
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
								if base.Ui32(v91) <= base.Ui32(v92) {
									v95 = v91
								} else {
									v95 = v92
								}
								v107 = v95
							}
						}
					}
					v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))))
					if v108 == int32(1) {
						v111 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v111)
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
						F_my_free(m, v113)
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(192)
							return v107 & int32(65535)
						}
					} else {
						m.G0 = v10 + int32(192)
						return v107 & int32(65535)
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result24stored_field_cmp_to_itemEP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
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
	var v41 int32
	_ = v41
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
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(1584)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 812, 4))) = v5
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 796, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 2))) = uint16(v5)
	v17 = int64(3289944948736)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 804, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4))) = v8 + int32(818)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v17
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, l3, v8+int32(796))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v64 = int32(m.ExcTag)
		v65 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v68 == int32(1) {
			v71 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v71)
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v73)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
				if v84 == int32(1) {
					v87 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
					F_my_free(m, v89)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
					return int32(0)
				}
			}
		} else {
			v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
			if v84 == int32(1) {
				v87 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
				F_my_free(m, v89)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v64)
						m.ExcVals[0] = uint64(v65)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v64)
					m.ExcVals[0] = uint64(v65)
					m.ExcPending = 1
				}
				return int32(0)
			}
		}
	} else {
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 74, 1))))
		if v39 != 0 {
			v99 = v5
			v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v101 == int32(1) {
				v104 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v104)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v106)
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
					if v115 == int32(1) {
						v118 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v118)
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
						F_my_free(m, v120)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(1584)
							return v99
						}
					} else {
						m.G0 = v8 + int32(1584)
						return v99
					}
				}
			} else {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
				if v115 == int32(1) {
					v118 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v118)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
					F_my_free(m, v120)
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(1584)
						return v99
					}
				} else {
					m.G0 = v8 + int32(1584)
					return v99
				}
			}
		} else {
			v41 = v8 + int32(8)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, l2, v41, v41)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v64 = int32(m.ExcTag)
				v65 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
				if v68 == int32(1) {
					v71 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v71)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					F_my_free(m, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
						if v84 == int32(1) {
							v87 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
							F_my_free(m, v89)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
					if v84 == int32(1) {
						v87 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
						F_my_free(m, v89)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v64)
							m.ExcVals[0] = uint64(v65)
							m.ExcPending = 1
						}
						return int32(0)
					}
				}
			} else {
				if v46 != 0 {
					v51 = v46 + int32(4)
				} else {
					v51 = int32(0)
				}
				if v37 != 0 {
					v55 = v37 + int32(4)
				} else {
					v55 = int32(0)
				}
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 444, 4)))
				v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, l2)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v64 = int32(m.ExcTag)
					v65 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v68 == int32(1) {
						v71 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v71)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v73)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
							if v84 == int32(1) {
								v87 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
								F_my_free(m, v89)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
						if v84 == int32(1) {
							v87 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
							F_my_free(m, v89)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v64)
								m.ExcVals[0] = uint64(v65)
								m.ExcPending = 1
							}
							return int32(0)
						}
					}
				} else {
					v60 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v51, v55, v58)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						v64 = int32(m.ExcTag)
						v65 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v68 == int32(1) {
							v71 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v71)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v73)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
								if v84 == int32(1) {
									v87 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
									F_my_free(m, v89)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v64)
											m.ExcVals[0] = uint64(v65)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							}
						} else {
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
							if v84 == int32(1) {
								v87 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v87)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
								F_my_free(m, v89)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v64)
										m.ExcVals[0] = uint64(v65)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v64)
									m.ExcVals[0] = uint64(v65)
									m.ExcPending = 1
								}
								return int32(0)
							}
						}
					} else {
						v99 = v60
						v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v101 == int32(1) {
							v104 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v104)
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v106)
							mBase = m.M
							v108 = m.ExcPending
							if v108 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
								if v115 == int32(1) {
									v118 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v118)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
									F_my_free(m, v120)
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 + int32(1584)
										return v99
									}
								} else {
									m.G0 = v8 + int32(1584)
									return v99
								}
							}
						} else {
							v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))))
							if v115 == int32(1) {
								v118 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 816, 1))) = uint8(v118)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 800, 4)))
								F_my_free(m, v120)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(1584)
									return v99
								}
							} else {
								m.G0 = v8 + int32(1584)
								return v99
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v8&int32(1) != 0 {
		v11 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v15 = l1 + v11
	} else {
		v15 = l1
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 216, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l2, l4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(0) {
			if v8&int32(1) != 0 {
				v28 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15-int32(1))), 0, 1))) = uint8(v28)
				return v28
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				if v32 != 0 {
					base.MemoryFill(m, v15, int32(0), v32)
				} else {
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				return v35
			}
		} else {
			v39 = F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m, l3, v15, v18+int32(4), v7)
			mBase = m.M
			return v39
		}
	}
}
func F__ZNK26Type_handler_string_result28Item_val_int_signed_typecastEP4Item(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = F__ZN4Item16val_int_from_strEPi(m, l1, v6+int32(12))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int64(0)
	} else {
		if int64(0) <= v10 {
			m.G0 = v6 + int32(16)
			return v10
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
			if v16&int32(1) != 0 {
				m.G0 = v6 + int32(16)
				return v10
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				if v19 != 0 {
					m.G0 = v6 + int32(16)
					return v10
				} else {
					v20 = m.G1
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v23, int32(0), int32(1105), int32(8448513))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int64(0)
					} else {
						m.G0 = v6 + int32(16)
						return v10
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_string_result34Item_sum_hybrid_fix_length_and_decEP15Item_sum_hybrid(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 396, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v12
		v14 = int32(4)
		base.Simd_p_fx113(m, v5, l1)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v5)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v45 = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v45
					return int32(0)
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4)))
				v32 = base.I32_div_u_s(v29, v31)
				if base.Ui32(v32) < base.Ui32(int32(513)) {
					v44 = int32(18770064)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v29) {
						v44 = int32(18770124)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v29) {
							v43 = int32(18770112)
						} else {
							v43 = int32(18770136)
						}
						v44 = v43
					}
				}
				v45 = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v45
				return int32(0)
			}
		}
	}
}
func F__ZNK26Type_handler_sys_refcursor18Item_save_in_fieldEP4ItemP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l2 == int32(0) {
		v43 = F__ZN4Item17save_int_in_fieldEP5Fieldb(m, l1, l2, l3)
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			v47 = v43
			m.G0 = v7 + int32(16)
			return v47
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v11 != int32(16902692) {
			v43 = F__ZN4Item17save_int_in_fieldEP5Fieldb(m, l1, l2, l3)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v47 = v43
				m.G0 = v7 + int32(16)
				return v47
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if v14 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
				v20 = v15
			} else {
				v16 = m.G1
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
				v20 = v19
			}
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4)))
			m.T0[v22].(func(*base.Module, int32, int32, int32))(m, v7, l1, v20)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
				if v27 == int32(1) {
					v30 = F__ZN19Field_sys_refcursor14update_to_nullEb(m, l2)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v35 = v30
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 180, 4)))
						m.T0[v38].(func(*base.Module, int32, int32, int32))(m, l1, v20, int32(4))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v47 = base.B2i32(v35 != int32(0))
							m.G0 = v7 + int32(16)
							return v47
						}
					}
				} else {
					v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
					v33 = F__ZN19Field_sys_refcursor22update_to_not_null_refEy(m, l2, v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v35 = v33
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 180, 4)))
						m.T0[v38].(func(*base.Module, int32, int32, int32))(m, l1, v20, int32(4))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v47 = base.B2i32(v35 != int32(0))
							m.G0 = v7 + int32(16)
							return v47
						}
					}
				}
			}
		}
	}
}
func F__ZNK26Type_handler_sys_refcursor21partition_field_checkERK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12Type_handler33partition_field_check_result_typeEP4Item11Item_result(m, l2, int32(2))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK26Type_handler_sys_refcursor25Item_param_set_param_funcEP10Item_paramPPhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v5 = int32(18769776)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769776, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 460, 4)))
	m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, v5, l1, l2, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK26Type_handler_sys_refcursor32Column_definition_set_attributesEP3THDP17Column_definitionRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	switch l4 {
	case 0:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(8782234)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(8519893)
		F_my_error(m, int32(4079), int32(0), v8+int32(16))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v52 = int32(1)
			m.G0 = v8 + int32(32)
			return v52
		}
	default:
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v29 = v10
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4396, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 248, 4)))
		if v31 != int32(2) {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
			v49 = F__ZN17Column_definition18fix_attributes_intEj(m, l2, v42<<(uint(int32(26))%32)>>(uint(int32(31))%32)+int32(6))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v52 = v49
				m.G0 = v8 + int32(32)
				return v52
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8519893)
			F_my_error(m, int32(4172), int32(0), v8)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v52 = int32(1)
				m.G0 = v8 + int32(32)
				return v52
			}
		}
	case 2:
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4444, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 252, 4)))
		if v26 == int32(2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8519893)
			F_my_error(m, int32(4172), int32(0), v8)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v52 = int32(1)
				m.G0 = v8 + int32(32)
				return v52
			}
		} else {
			v29 = v24
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4396, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 248, 4)))
			if v31 != int32(2) {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
				v49 = F__ZN17Column_definition18fix_attributes_intEj(m, l2, v42<<(uint(int32(26))%32)>>(uint(int32(31))%32)+int32(6))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v52 = v49
					m.G0 = v8 + int32(32)
					return v52
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8519893)
				F_my_error(m, int32(4172), int32(0), v8)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v52 = int32(1)
					m.G0 = v8 + int32(32)
					return v52
				}
			}
		}
	}
}
func F__ZNK26Type_handler_sys_refcursor36Item_sum_variance_fix_length_and_decEP17Item_sum_variance(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
