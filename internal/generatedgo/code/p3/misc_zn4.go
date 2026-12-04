package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v11 {
	case 0:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
		v122 = v5
		m.G0 = v9 + int32(32)
		return v122
	case 1:
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v16)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v18
		v22 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v9+int32(24), l1, l2, l3)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v122 = v22
				m.G0 = v9 + int32(32)
				return v122
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v28 != 0 {
					v38 = int32(3)
					v39 = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
					v122 = v22
					m.G0 = v9 + int32(32)
					return v122
				} else {
					v29 = int32(1)
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))))
					if v30&int32(32) != 0 {
						v38 = v29
						v39 = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
						v122 = v22
						m.G0 = v9 + int32(32)
						return v122
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
						v36 = F_get_charset_by_csname(m, v33, int32(32), int32(16))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v38 = v29
							v39 = v36
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v39
							v122 = v22
							m.G0 = v9 + int32(32)
							return v122
						}
					}
				}
			}
		}
	case 2, 3:
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v42
		v47 = F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb(m, v9+int32(24), l3, int32(0))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			v122 = v47
			m.G0 = v9 + int32(32)
			return v122
		}
	case 4:
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		if v49 == v50 {
			v122 = v5
			m.G0 = v9 + int32(32)
			return v122
		} else {
			if v49 == int32(18969036) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(7)
				v58 = int32(8728568)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v58
				v77 = v50
				v78 = v58
				if v49 == int32(18968924) {
					v81 = int32(8953159)
				} else {
					v81 = int32(8927693)
				}
				if v77 == int32(18968924) {
					v86 = int32(8953159)
				} else {
					v86 = int32(8927693)
				}
				if v77 == int32(18969036) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(7)
					v91 = int32(8728568)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v91
					v109 = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
					F_my_error(m, int32(1302), int32(0), v9)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						v122 = int32(1)
						m.G0 = v9 + int32(32)
						return v122
					}
				} else {
					if v77 == int32(18968924) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(6)
						v98 = int32(8718399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v98
						v109 = v98
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
						F_my_error(m, int32(1302), int32(0), v9)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v122 = int32(1)
							m.G0 = v9 + int32(32)
							return v122
						}
					} else {
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 108, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 4)))
						m.T0[v105].(func(*base.Module, int32, int32, int32))(m, v9+int32(16), v77, int32(1))
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							v109 = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
							F_my_error(m, int32(1302), int32(0), v9)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v122 = int32(1)
								m.G0 = v9 + int32(32)
								return v122
							}
						}
					}
				}
			} else {
				if v49 == int32(18968924) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(6)
					v65 = int32(8718399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v65
					v77 = v50
					v78 = v65
					if v49 == int32(18968924) {
						v81 = int32(8953159)
					} else {
						v81 = int32(8927693)
					}
					if v77 == int32(18968924) {
						v86 = int32(8953159)
					} else {
						v86 = int32(8927693)
					}
					if v77 == int32(18969036) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(7)
						v91 = int32(8728568)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v91
						v109 = v91
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
						F_my_error(m, int32(1302), int32(0), v9)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							v122 = int32(1)
							m.G0 = v9 + int32(32)
							return v122
						}
					} else {
						if v77 == int32(18968924) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(6)
							v98 = int32(8718399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v98
							v109 = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
							F_my_error(m, int32(1302), int32(0), v9)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v122 = int32(1)
								m.G0 = v9 + int32(32)
								return v122
							}
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 108, 4)))
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 4)))
							m.T0[v105].(func(*base.Module, int32, int32, int32))(m, v9+int32(16), v77, int32(1))
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
								v109 = v108
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
								F_my_error(m, int32(1302), int32(0), v9)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									v122 = int32(1)
									m.G0 = v9 + int32(32)
									return v122
								}
							}
						}
					}
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 108, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 56, 4)))
					m.T0[v72].(func(*base.Module, int32, int32, int32))(m, v9+int32(24), v49, int32(1))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						v77 = v75
						v78 = v76
						if v49 == int32(18968924) {
							v81 = int32(8953159)
						} else {
							v81 = int32(8927693)
						}
						if v77 == int32(18968924) {
							v86 = int32(8953159)
						} else {
							v86 = int32(8927693)
						}
						if v77 == int32(18969036) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(7)
							v91 = int32(8728568)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v91
							v109 = v91
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
							F_my_error(m, int32(1302), int32(0), v9)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v122 = int32(1)
								m.G0 = v9 + int32(32)
								return v122
							}
						} else {
							if v77 == int32(18968924) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(6)
								v98 = int32(8718399)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v98
								v109 = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
								F_my_error(m, int32(1302), int32(0), v9)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									v122 = int32(1)
									m.G0 = v9 + int32(32)
									return v122
								}
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 108, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 56, 4)))
								m.T0[v105].(func(*base.Module, int32, int32, int32))(m, v9+int32(16), v77, int32(1))
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return int32(0)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
									v109 = v108
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v109
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v86
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v78
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v81
									F_my_error(m, int32(1302), int32(0), v9)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										v122 = int32(1)
										m.G0 = v9 + int32(32)
										return v122
									}
								}
							}
						}
					}
				}
			}
		}
	default:
		v122 = v5
		m.G0 = v9 + int32(32)
		return v122
	}
}
func F__ZN4Item10val_resultEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 float64
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 128, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return float64(0)
	} else {
		return v4
	}
}
func F__ZN4Item12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func F__ZN4Item13traverse_condEPFvPKS_PvES2_NS_14traverse_orderE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v6 int32
	_ = v6
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0, l2)
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZN4Item14is_null_resultEv(m *base.Module, l0 int32) int32 {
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
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 348, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN4Item17build_equal_itemsEP3THDP10COND_EQUALbPS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 300, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZN4Item19val_datetime_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v50 int64
	_ = v50
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396872, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396896, 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v18&int32(4) != 0 {
		v21 = int32(64)
	} else {
		v21 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(12), l1, l0, v12|v14|v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int64(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		switch v27 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = int32(1)
			v31 = v7 + int32(12)
			v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))))
			v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))))
			v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))))
			v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))))
			v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))))
			v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))))
			v40 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))))
			v50 = int64(60)
			v58 = v34 + (v35+(v36+(v37+(v38+(v39+v40*int64(13))<<(uint(int64(5))%64))*int64(24))*v50)*v50)*int64(1000000)
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 1))))
			if v60 != 0 {
				v61 = int64(0) - v58
			} else {
				v61 = v58
			}
			v62 = v61
		case 1:
			v31 = v7 + int32(12)
			v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))))
			v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4))))
			v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))))
			v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))))
			v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))))
			v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))))
			v40 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))))
			v50 = int64(60)
			v58 = v34 + (v35+(v36+(v37+(v38+(v39+v40*int64(13))<<(uint(int64(5))%64))*int64(24))*v50)*v50)*int64(1000000)
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 1))))
			if v60 != 0 {
				v61 = int64(0) - v58
			} else {
				v61 = v58
			}
			v62 = v61
		default:
			v62 = int64(0)
		}
		m.G0 = v7 + int32(48)
		return v62
	}
}
func F__ZN4Item20val_decimal_from_intEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int64
	_ = v66
	var v71 int32
	_ = v71
	var v75 int64
	_ = v75
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v132 int64
	_ = v132
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v172 int64
	_ = v172
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v211 int32
	_ = v211
	var v214 int64
	_ = v214
	var v215 int32
	_ = v215
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v231 int64
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int64
	_ = v243
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v257 int64
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v290 int64
	_ = v290
	var v297 int32
	_ = v297
	var v301 int64
	_ = v301
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int64
	_ = v324
	var v327 int64
	_ = v327
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v343 int64
	_ = v343
	var v344 int32
	_ = v344
	var v349 int64
	_ = v349
	var v351 int64
	_ = v351
	var v352 int64
	_ = v352
	var v354 int64
	_ = v354
	var v360 int64
	_ = v360
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v382 int64
	_ = v382
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v415 int64
	_ = v415
	var v422 int32
	_ = v422
	var v426 int64
	_ = v426
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v451 int64
	_ = v451
	var v454 int64
	_ = v454
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v469 int64
	_ = v469
	var v471 int32
	_ = v471
	var v476 int64
	_ = v476
	var v478 int64
	_ = v478
	var v479 int64
	_ = v479
	var v481 int64
	_ = v481
	var v487 int64
	_ = v487
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v516 int64
	_ = v516
	var v524 int64
	_ = v524
	var v527 int64
	_ = v527
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v548 = int32(0)
			return v548
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			if v12 != 0 {
				v13 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v13)
				if v7 != int64(0) {
					v23 = int32(1)
					if base.Ui64(int64(1000000000)) <= base.Ui64(v7) {
						v29 = v23
						v30 = v7
						for {
							v35 = base.I64_div_u_s(v30, int64(1000000000))
							v37 = v29 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v30) {
								v29 = v37
								v30 = v35
								continue
							} else {
								break
							}
							break
						}
						v43 = v37
						v44 = v35
					} else {
						v43 = v23
						v44 = v7
					}
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v48 < v43 {
						v51 = v48
						v52 = int32(2)
					} else {
						v51 = v43
						v52 = v13
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v55 = int32(9)
					v58 = v51*v55 - v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v58
					if v44 != int64(0) {
						v64 = v58
						v66 = v44
						for {
							v71 = v64 + int32(1)
							v75 = base.I64_div_u_s(v66, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v66) {
								v64 = v71
								v66 = v75
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v71
					} else {
					}
					if v51 == int32(0) {
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v90 = v87 + v51<<(uint(int32(2))%32)
						if v51&int32(1) == int32(0) {
							v105 = v90
							v106 = v7
							v107 = v51
						} else {
							v96 = v90 - int32(4)
							v98 = base.I64_div_u_s(v7, int64(1000000000))
							v101 = v98*int64(3294967296) + v7
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = uint32(v101)
							v105 = v96
							v106 = v98
							v107 = v51 - int32(1)
						}
						if v51 == int32(1) {
						} else {
							v114 = v105 - int32(8)
							v116 = v106
							v117 = v107
							for {
								v121 = base.I64_div_u_s(v116, int64(1000000000))
								v123 = base.I64_div_u_s(v116, int64(1000000000000000000))
								v124 = int64(3294967296)
								v126 = v121 + v123*v124
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = uint32(v126)
								v132 = v121*v124 + v116
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(4))), 0, 4))) = uint32(v132)
								v137 = v117 - int32(2)
								if v137 != 0 {
									v114 = v114 - int32(8)
									v116 = v123
									v117 = v137
									continue
								} else {
									break
								}
								break
							}
						}
					}
					v162 = v52
				} else {
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v147 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v147
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v147)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v162 = v147
				}
				v540 = v162
			} else {
				v163 = int32(0)
				v172 = int64(base.Ui64(v7) >> (uint(int64(63)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v172)
				if v7 < int64(0) {
					if v7 == int64(-9223372036854775807-1) {
						v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v179 <= int32(2) {
							v183 = v179
							v184 = int32(2)
						} else {
							v183 = int32(3)
							v184 = v163
						}
						v185 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v185
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v183*int32(9) - int32(8)
						if v183 == v185 {
							v500 = v184
							v539 = v500
						} else {
							v195 = v183 << (uint(int32(2)) % 32)
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v183 == int32(1) {
								v513 = v196 + v195
								v516 = int64(-9223372036854775807 - 1)
								v524 = base.I64_div_u_s(v516, int64(1000000000))
								v527 = v524*int64(3294967296) + v516
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513-int32(4))), 0, 4))) = uint32(v527)
								v539 = v184
							} else {
								v211 = v196 + v195 - int32(8)
								v214 = int64(-9223372036854775807 - 1)
								v215 = v183 & int32(-2)
								for {
									v220 = base.I64_div_u_s(v214, int64(1000000000000000000))
									v221 = int64(3294967296)
									v224 = base.I64_div_u_s(v214, int64(1000000000))
									v225 = v220*v221 + v224
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = uint32(v225)
									v231 = v214 + v224*v221
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4))) = uint32(v231)
									v234 = v211 - int32(8)
									v236 = v215 - int32(2)
									if v236 != 0 {
										v211 = v234
										v214 = v220
										v215 = v236
										continue
									} else {
										break
									}
									break
								}
								if v183&int32(1) == int32(0) {
									v500 = v184
									v539 = v500
								} else {
									v513 = v234 + int32(8)
									v516 = v220
									v524 = base.I64_div_u_s(v516, int64(1000000000))
									v527 = v524*int64(3294967296) + v516
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513-int32(4))), 0, 4))) = uint32(v527)
									v539 = v184
								}
							}
						}
					} else {
						v241 = int32(1)
						v243 = int64(0) - v7
						if base.Ui64(int64(1000000000)) <= base.Ui64(v243) {
							v249 = v241
							v250 = v243
							for {
								v257 = base.I64_div_u_s(v250, int64(1000000000))
								v259 = v249 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v250) {
									v249 = v259
									v250 = v257
									continue
								} else {
									break
								}
								break
							}
							v265 = v259
							v266 = v257
						} else {
							v265 = v241
							v266 = v243
						}
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v272 < v265 {
							v275 = v272
							v276 = int32(2)
						} else {
							v275 = v265
							v276 = v163
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v279 = int32(9)
						v282 = v275*v279 - v279
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v282
						if v266 != int64(0) {
							v288 = v282
							v290 = v266
							for {
								v297 = v288 + int32(1)
								v301 = base.I64_div_u_s(v290, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v290) {
									v288 = v297
									v290 = v301
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v297
						} else {
						}
						if v275 == int32(0) {
							v500 = v276
						} else {
							v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v318 = v315 + v275<<(uint(int32(2))%32)
							if v275&int32(1) != 0 {
								v322 = v318 - int32(4)
								v324 = base.I64_div_u_s(v243, int64(1000000000))
								v327 = v324*int64(3294967296) - v7
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = uint32(v327)
								v331 = v322
								v332 = v324
								v333 = v275 - int32(1)
							} else {
								v331 = v318
								v332 = v243
								v333 = v275
							}
							if v275 == int32(1) {
								v500 = v276
							} else {
								v340 = v331 - int32(8)
								v343 = v332
								v344 = v333
								for {
									v349 = base.I64_div_u_s(v343, int64(1000000000))
									v351 = base.I64_div_u_s(v343, int64(1000000000000000000))
									v352 = int64(3294967296)
									v354 = v349 + v351*v352
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = uint32(v354)
									v360 = v349*v352 + v343
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(4))), 0, 4))) = uint32(v360)
									v365 = v344 - int32(2)
									if v365 != 0 {
										v340 = v340 - int32(8)
										v343 = v351
										v344 = v365
										continue
									} else {
										break
									}
									break
								}
								v500 = v276
							}
						}
						v539 = v500
					}
				} else {
					if v7 == int64(0) {
						v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v504 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4))) = v504
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v504)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
						v539 = v504
					} else {
						v368 = int32(1)
						if base.Ui64(int64(1000000000)) <= base.Ui64(v7) {
							v374 = v368
							v375 = v7
							for {
								v382 = base.I64_div_u_s(v375, int64(1000000000))
								v384 = v374 + int32(1)
								if base.Ui64(int64(999999999999999999)) < base.Ui64(v375) {
									v374 = v384
									v375 = v382
									continue
								} else {
									break
								}
								break
							}
							v390 = v384
							v391 = v382
						} else {
							v390 = v368
							v391 = v7
						}
						v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v397 < v390 {
							v400 = v397
							v401 = int32(2)
						} else {
							v400 = v390
							v401 = v163
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						v404 = int32(9)
						v407 = v400*v404 - v404
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v407
						if v391 != int64(0) {
							v413 = v407
							v415 = v391
							for {
								v422 = v413 + int32(1)
								v426 = base.I64_div_u_s(v415, int64(10))
								if base.Ui64(int64(9)) < base.Ui64(v415) {
									v413 = v422
									v415 = v426
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v422
						} else {
						}
						if v400 == int32(0) {
							v500 = v401
						} else {
							v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v443 = v440 + v400<<(uint(int32(2))%32)
							if v400&int32(1) == int32(0) {
								v458 = v443
								v459 = v7
								v460 = v400
							} else {
								v449 = v443 - int32(4)
								v451 = base.I64_div_u_s(v7, int64(1000000000))
								v454 = v451*int64(3294967296) + v7
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = uint32(v454)
								v458 = v449
								v459 = v451
								v460 = v400 - int32(1)
							}
							if v400 == int32(1) {
								v500 = v401
							} else {
								v467 = v458 - int32(8)
								v469 = v459
								v471 = v460
								for {
									v476 = base.I64_div_u_s(v469, int64(1000000000))
									v478 = base.I64_div_u_s(v469, int64(1000000000000000000))
									v479 = int64(3294967296)
									v481 = v476 + v478*v479
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4))) = uint32(v481)
									v487 = v476*v479 + v469
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(4))), 0, 4))) = uint32(v487)
									v492 = v471 - int32(2)
									if v492 != 0 {
										v467 = v467 - int32(8)
										v469 = v478
										v471 = v492
										continue
									} else {
										break
									}
									break
								}
								v500 = v401
							}
						}
						v539 = v500
					}
				}
				v540 = v539
			}
			if v540&int32(30) != 0 {
				v545 = F__Z25decimal_operation_resultsiPKcS0_(m, v540, int32(8953159), int32(8763149))
				mBase = m.M
				v546 = m.ExcPending
				if v546 != 0 {
					return int32(0)
				} else {
					v548 = l1
					return v548
				}
			} else {
				v548 = l1
				return v548
			}
		}
	}
}
func F__ZN4Item8save_valEP5Field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 72, 4)))
	m.T0[v5].(func(*base.Module, int32, int32, int32))(m, l0, l1, int32(0))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN4Item8val_jsonEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 148, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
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
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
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
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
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
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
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
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v321 int32
	_ = v321
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = v25
	v32 = v27
	v33 = v26
	goto L4
L2:
	;
	v79 = v25
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v79
	v97 = int32(1)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v98 == v97 {
		goto L19
	} else {
		goto L20
	}
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 112, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v79 = v72
	goto L3
L6:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v75 != 0 {
		v31 = v72
		v32 = v75
		v33 = v74
		goto L4
	} else {
		goto L16
	}
L7:
	;
	return int32(0)
L8:
	;
	if v50 != int32(2) {
		v72 = v31
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 284, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v58 != 0 {
		v72 = v31
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 140, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 141, 1))))
	if v60 == v61 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
	v72 = v31 + int32(4)
	goto L6
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 136, 4)))
	if v63 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v63 != v66 {
		v72 = v31
		goto L6
	} else {
		goto L15
	}
L15:
	;
	goto L12
L16:
	;
	goto L5
L17:
	;
	m.G0 = v23 + int32(16)
	return v561
L18:
	;
	v554 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4))) = v554
	v561 = v554
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4))) = int32(2)
	v104 = v23 + int32(12)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v105 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v503 = int32(0)
	switch v98 {
	case 0:
		goto L80
	default:
		v537 = v79
		goto L18
	case 2:
		v561 = v503
		goto L17
	}
L22:
	;
	if v501 != 0 {
		v561 = v97
		goto L17
	} else {
		goto L79
	}
L23:
	;
	v106 = m.G0
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	v110 = l0 + int32(764)
	v111 = v105
	v123 = v4
	v124 = v4
	v125 = v4
	goto L26
L24:
	;
	goto L25
L25:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v478
	v501 = int32(0)
	goto L22
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v132 = v111 - v125
	v133 = int32(1)
	v134 = v132 - v133
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v134<<(uint(int32(3))%32))), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+v132<<(uint(int32(2))%32))), 0, 4))) = v145
	v147 = v111 + v124
	if base.Ui32(int32(7)) <= base.Ui32(v147-v133) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	if v255 != 0 {
		goto L39
	} else {
		goto L40
	}
L29:
	;
	v157 = v110
	v158 = v147 & int32(-8)
	goto L32
L30:
	;
	v189 = v110
	goto L31
L31:
	;
	v212 = v189
	v213 = (v111 + v123) & int32(7)
	goto L36
L32:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v185 = v158 - int32(8)
	if v185 != 0 {
		v157 = v183
		v158 = v185
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v147&int32(7) == int32(0) {
		v235 = v183
		goto L28
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v189 = v183
	goto L31
L36:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v233 = v213 - int32(1)
	if v233 != 0 {
		v212 = v231
		v213 = v233
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v235 = v231
	goto L28
L38:
	;
	goto L37
L39:
	;
	v262 = v255
	v268 = v139 - int32(1)
	v271 = int32(0)
	v272 = v254
	v278 = v140 + v134*int32(12)
	goto L42
L40:
	;
	goto L41
L41:
	;
	v451 = int32(1)
	v454 = v125 + v451
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v454) < base.Ui32(v455) {
		v111 = v455
		v123 = v123 + int32(7)
		v124 = v124 - v451
		v125 = v454
		goto L26
	} else {
		goto L78
	}
L42:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 112, 4)))
	v284 = m.T0[v283].(func(*base.Module, int32) int32)(m, v262)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L7
	} else {
		goto L46
	}
L43:
	;
	goto L41
L44:
	;
	v411 = base.B2i32(v262 == v108)
	if v262 == v108 {
		goto L71
	} else {
		goto L72
	}
L45:
	;
	if v235 == int32(0) {
		v392 = v262
		goto L44
	} else {
		goto L56
	}
L46:
	;
	if v284 != int32(2) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 284, 4)))
	v290 = m.T0[v289].(func(*base.Module, int32) int32)(m, v262)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	if v290 != 0 {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 140, 1))))
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 141, 1))))
	if v292 == v293 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 388, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32) int32)(m, v262, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L7
	} else {
		goto L54
	}
L51:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 136, 4)))
	if v295 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v295 != v298 {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	goto L50
L54:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 884, 4)))
	m.T0[v307].(func(*base.Module, int32))(m, v304)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))) = v304
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = v312 + int32(4)
	v392 = v304
	goto L44
L56:
	;
	v321 = v235
	goto L58
L57:
	;
	if v345 == int32(0) {
		v501 = int32(1)
		goto L22
	} else {
		goto L69
	}
L58:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v262 == v340 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v392 = v262
	goto L44
L60:
	;
	goto L63
L61:
	;
	goto L62
L62:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v353 != 0 {
		v321 = v353
		goto L58
	} else {
		goto L68
	}
L63:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 20, 4)))
	v345 = F_alloc_root(m, v343, int32(88))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	m.ExcPending = 0
	m.G0 = v106
	F__ZSt9terminatev(m)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L7
	} else {
		goto L67
	}
L66:
	;
	goto L57
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	goto L59
L69:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v358 = F__ZN4ItemC2EP3THD(m, v345, v357)
	mBase = m.M
	v359 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 74, 1))) = uint8(v359)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 52, 4))) = int32(8761110)
	v365 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4))) = v365
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 84, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 80, 4))) = int32(16835284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = int32(16834408)
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 68, 2))))
	v379 = v377 | v359
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 68, 2))) = uint16(v379)
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 68, 2))))
	v383 = v381 | v359
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 68, 2))) = uint16(v383)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 196, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, v262)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L7
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 84, 4))) = v387
	v392 = v358
	goto L44
L71:
	;
	v412 = int32(0)
	goto L73
L72:
	;
	v412 = v268
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v412<<(uint(int32(2))%32))), 0, 4))) = v392
	v417 = v271 | v411
	if v417&int32(1) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4))) = v392
	v424 = v420
	v425 = int32(1)
	goto L76
L75:
	;
	v424 = v278
	v425 = int32(-1)
	goto L76
L76:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 4, 4)))
	if v428 != 0 {
		v262 = v428
		v268 = v425 + v412
		v271 = v417
		v272 = v427
		v278 = v424
		goto L42
	} else {
		goto L77
	}
L77:
	;
	goto L43
L78:
	;
	goto L27
L79:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v537 = v502
	goto L18
L80:
	;
	v509 = v503
	v510 = int32(0)
	goto L81
L81:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525+v509)), 0, 4))) = v79
	v531 = v510 + int32(1)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if base.Ui32(v531) <= base.Ui32(v532) {
		v509 = v509 + int32(4)
		v510 = v531
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v537 = v79
	goto L18
L83:
	;
	goto L82
}
func F__ZN4JOIN22free_pushdown_handlersER4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v6
	v10 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 600, 4)))
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	F__ZN4JOIN22free_pushdown_handlersER4ListI10TABLE_LISTE(m, l0, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 220, 4)))
	if v14 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	return
L10:
	;
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 220, 4))) = int32(0)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	m.T0[v19].(func(*base.Module, int32))(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v25 != 0 {
		v8 = v25
		v10 = v24
		goto L4
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	goto L5
}
func F__ZN4JOIN31optimize_unflattened_subqueriesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v4 = F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m, v2, int32(0))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN4JOIN42handle_implicit_grouping_with_window_funcsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 704, 4)))
	if v4 == int32(0) {
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))))
		if v7&int32(1) == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 576, 4)))
			if v12 != int32(2) {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 933, 1))))
				if v15 != int32(1) {
				} else {
					v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 598, 1))))
					if v18&int32(1) != 0 {
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
						if v21 != int32(3) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
						} else {
						}
					}
				}
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
				if v24 == int32(3) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
				}
			}
		}
	}
	return
}
func F__ZN4ShowL26get_geometry_column_recordEP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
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
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	v7 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v10 != 0 {
		v185 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v185
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v14 = v12 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 340, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 336, 4))) = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, v18, int32(0))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v27 = v12
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 424, 4)))
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return int32(0)
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v27 = v26
	goto L5
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 288, 4)))
	base.MemoryCopy(m, v29, v30, v28)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v32 == int32(0) {
		v185 = v7
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v38 = v32
	v40 = v17 + int32(4)
	goto L12
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 240, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	v185 = int32(0)
	goto L1
L14:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v176 != 0 {
		v38 = v176
		v40 = v40 + int32(4)
		goto L12
	} else {
		goto L39
	}
L15:
	;
	if v48 != int32(255) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v55 = F___dynamic_cast(m, v38, int32(16042980), int32(17003000), int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	if v55 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 424, 4)))
	if v60 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 288, 4)))
	base.MemoryCopy(m, v61, v62, v60)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 204, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 48, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, int32(8609852), int32(3), v70)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 48, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32) int32)(m, v76, v77, v78, v70)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32, int32) int32)(m, v84, v85, v86, v70)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 48, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32) int32)(m, v92, int32(8609852), int32(3), v70)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 48, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32, int32, int32, int32) int32)(m, v100, v101, v102, v70)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 48, 4)))
	v113 = m.T0[v112].(func(*base.Module, int32, int32, int32, int32) int32)(m, v108, v109, v110, v70)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 28, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, v116, v117, v118, v70)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32, int64, int32) int32)(m, v124, int64(1), int32(1))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 36, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 764, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L6
	} else {
		goto L30
	}
L30:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 72, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int64, int32) int32)(m, v132, base.I64_extend_i32_u(v135), int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 40, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int64, int32) int32)(m, v144, int64(2), int32(1))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 44, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 4)))
	if v153 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 102, 1))))
	v156 = v154 | v155
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v156)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v159 = v158
	goto L35
L34:
	;
	v159 = v151
	goto L35
L35:
	;
	v160 = int32(1)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4)))
	v162 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 200, 4))))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 72, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int64, int32) int32)(m, v161, v162, v160)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v168 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	if v168 != 0 {
		v185 = v160
		goto L1
	} else {
		goto L38
	}
L38:
	;
	goto L14
L39:
	;
	goto L13
}
