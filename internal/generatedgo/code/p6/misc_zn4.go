package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN45Lex_exact_charset_extended_collation_attrs_st46merge_column_collate_clause_and_collate_clauseEP8Sql_usedRK24Charset_collation_map_stRKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	switch v11 - int32(2) {
	case 0:
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
		v18 = F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation(m, l0, v9+int32(12))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v28 = v18
			m.G0 = v9 + int32(16)
			return v28
		}
	default:
		v28 = int32(0)
		m.G0 = v9 + int32(16)
		return v28
	case 2:
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v22
		v26 = F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, l0, l1, l2, v9+int32(8))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v26
			m.G0 = v9 + int32(16)
			return v28
		}
	}
}
func F__ZN4Item14split_sum_funcEP3THD20Bounds_checked_arrayIPS_ER4ListIS_Ej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	return
}
func F__ZN4Item15eq_by_collationEPS_bPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v3 = l2
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l3 != v13 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l3
		v16 = v13
	} else {
		v16 = v5
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if l3 != v17 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = l3
		v20 = v17
	} else {
		v20 = v5
	}
	v21 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v21)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))) = uint8(v3)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v11+int32(13))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v16
		} else {
		}
		if v20 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v20
		} else {
		}
		m.G0 = v11 + int32(16)
		return v28
	}
}
func F__ZN4Item15get_date_resultEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 332, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN4Item17save_org_in_fieldEP5FieldPFiS1_S1_E(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 64, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(1))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN4Item18get_date_from_realEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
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
	var v20 int32
	_ = v20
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
	var v42 int32
	_ = v42
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v14 != 0 {
			v42 = int32(1)
			return v42
		} else {
			v15 = int32(0)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 396, 4)))
			v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v18)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						v27 = v15
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v27 = v26
					}
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 396, 4)))
					v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							if v34 != 0 {
								v37 = v15
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
								v37 = v36
							}
							v38 = F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m, l1, v9, l2, l3, v27, v37)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v42 = v38
								return v42
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN4Item18get_tmp_table_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 388, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN4Item19top_level_transformEP3THDMS_FPS_S1_PhES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 412, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v11
	v16 = m.T0[v14].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v9, l3)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		m.G0 = v9 + int32(16)
		return v16
	}
}
func F__ZN4Item21val_decimal_from_realEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v221 int32
	_ = v221
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v221 = int32(0)
			return v221
		} else {
			v12 = F_double2decimal(m, v7, l1)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v12&int32(30) != 0 {
					v18 = F__Z25decimal_operation_resultsiPKcS0_(m, v12, int32(8953159), int32(8763149))
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						if v12&int32(2) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
							v26 = int32(65)
							v27 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v27)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v26
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v42 = int32(9)
							v43 = base.I32_div_u_s(v26, v42)
							v46 = v26 - v43*v42
							if v46&int32(65535) != 0 {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v53 - int32(1)
								v59 = v37 + int32(4)
							} else {
								v59 = v37
							}
							v65 = v43 - int32(1)
							if base.Ui32(v65) < base.Ui32(int32(3)) {
								v94 = v59
								v98 = v43
								v102 = v94
								v106 = v98
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(999999999)
									v115 = v106 - int32(1)
									if v115&int32(65535) != 0 {
										v102 = v102 + int32(4)
										v106 = v115
										continue
									} else {
										break
									}
									break
								}
							} else {
								v71 = v65&int32(65535) + int32(1)
								v73 = v71 & int32(131068)
								v81 = v59
								v83 = v73
								for {
									v86, v86__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v81, int32(0), v86, v86__h)
									v92 = v83 - int32(4)
									if v92 != 0 {
										v81 = v81 + int32(16)
										v83 = v92
										continue
									} else {
										break
									}
									break
								}
								if v73 == v71 {
								} else {
									v94 = v59 + v73<<(uint(int32(2))%32)
									v98 = v43 - v73
									v102 = v94
									v106 = v98
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(999999999)
										v115 = v106 - int32(1)
										if v115&int32(65535) != 0 {
											v102 = v102 + int32(4)
											v106 = v115
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v27
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v25 != int32(0)))
						} else {
						}
						v221 = l1
						return v221
					}
				} else {
					if v12&int32(2) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
						v26 = int32(65)
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v27)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v26
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v42 = int32(9)
						v43 = base.I32_div_u_s(v26, v42)
						v46 = v26 - v43*v42
						if v46&int32(65535) != 0 {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v53 - int32(1)
							v59 = v37 + int32(4)
						} else {
							v59 = v37
						}
						v65 = v43 - int32(1)
						if base.Ui32(v65) < base.Ui32(int32(3)) {
							v94 = v59
							v98 = v43
							v102 = v94
							v106 = v98
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(999999999)
								v115 = v106 - int32(1)
								if v115&int32(65535) != 0 {
									v102 = v102 + int32(4)
									v106 = v115
									continue
								} else {
									break
								}
								break
							}
						} else {
							v71 = v65&int32(65535) + int32(1)
							v73 = v71 & int32(131068)
							v81 = v59
							v83 = v73
							for {
								v86, v86__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
								base.Simd_p_v128_store(m, v81, int32(0), v86, v86__h)
								v92 = v83 - int32(4)
								if v92 != 0 {
									v81 = v81 + int32(16)
									v83 = v92
									continue
								} else {
									break
								}
								break
							}
							if v73 == v71 {
							} else {
								v94 = v59 + v73<<(uint(int32(2))%32)
								v98 = v43 - v73
								v102 = v94
								v106 = v98
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(999999999)
									v115 = v106 - int32(1)
									if v115&int32(65535) != 0 {
										v102 = v102 + int32(4)
										v106 = v115
										continue
									} else {
										break
									}
									break
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v27
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v25 != int32(0)))
					} else {
					}
					v221 = l1
					return v221
				}
			}
		}
	}
}
func F__ZN4Item23val_int_signed_typecastEv(m *base.Module, l0 int32) int64 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 100, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int64(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 608, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32, int32) int64)(m, v11, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int64(0)
			} else {
				return v15
			}
		}
	}
}
func F__ZN4Item25cache_const_expr_analyzerEPPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v51 int32
	_ = v51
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
	if v6 != 0 {
		return base.B2i32(v6 == int32(0))
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 396, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					return base.B2i32(v6 == int32(0))
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 248, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v21 != 0 {
							return base.B2i32(v6 == int32(0))
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 248, 4)))
							v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v9)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								if v25 != 0 {
									return base.B2i32(v6 == int32(0))
								} else {
									v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
									v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
									v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v9)
									mBase = m.M
									v30 = m.ExcPending
									if v30 != 0 {
										return int32(0)
									} else {
										if v29 == int32(5) {
											return base.B2i32(v6 == int32(0))
										} else {
											v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
											v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 4)))
											v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v9)
											mBase = m.M
											v36 = m.ExcPending
											if v36 != 0 {
												return int32(0)
											} else {
												if v35 == int32(0) {
													return base.B2i32(v6 == int32(0))
												} else {
													v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
													v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 112, 4)))
													v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v9)
													mBase = m.M
													v42 = m.ExcPending
													if v42 != 0 {
														return int32(0)
													} else {
														if v41 == int32(16) {
															return base.B2i32(v6 == int32(0))
														} else {
															v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
															v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
															v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v9)
															mBase = m.M
															v48 = m.ExcPending
															if v48 != 0 {
																return int32(0)
															} else {
																if v47 == int32(18) {
																	return base.B2i32(v6 == int32(0))
																} else {
																	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
																	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 112, 4)))
																	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v9)
																	mBase = m.M
																	v54 = m.ExcPending
																	if v54 != 0 {
																		return int32(0)
																	} else {
																		if v53 == int32(1) {
																			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
																			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 872, 4)))
																			v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, v9)
																			mBase = m.M
																			v60 = m.ExcPending
																			if v60 != 0 {
																				return int32(0)
																			} else {
																				if v59 == int32(44) {
																				} else {
																					v63 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v63)
																				}
																				return base.B2i32(v6 == int32(0))
																			}
																		} else {
																			v63 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v63)
																			return base.B2i32(v6 == int32(0))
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
	}
}
func F__ZN4Item29multiple_equality_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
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
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			v14 = int32(512)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 30, 2))) = uint16(v14)
			v16 = int64(4294967868)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 8))) = v16
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 408, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v16
			v27 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v6+int32(8), v6+int32(30), int32(0))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				m.G0 = v6 + int32(32)
				return l0
			}
		} else {
			m.G0 = v6 + int32(32)
			return l0
		}
	}
}
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(224)
	m.G0 = v12
	if l3 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v159
	m.G0 = v12 + int32(224)
	return
L2:
	;
	if l2 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v18 = int32(18552156)
	goto L7
L6:
	;
	v18 = int32(18552152)
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v19
	v159 = v6
	goto L1
L8:
	;
	if l2 == v64 {
		goto L20
	} else {
		goto L21
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 84, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l2+l3, int32(2))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v24) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v33 = l3
	v35 = l2
	goto L12
L12:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(1)+v39)), 0, 1))))
	if v41&int32(23) != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v60 = int32(0)
	v64 = l2 + l3
	goto L8
L14:
	;
	v60 = v33
	v64 = v35
	goto L8
L15:
	;
	goto L16
L16:
	;
	v44 = int32(1)
	v47 = v33 - v44
	if v47 != 0 {
		v33 = v47
		v35 = v35 + v44
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	return
L19:
	;
	v60 = l3 - v53
	v64 = l2 + v53
	goto L8
L20:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(20))), 0, 4)))
	v126 = int32(255)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 88, 4)))
	v130 = v129 * v60
	if base.Ui32(v126) <= base.Ui32(v130) {
		goto L42
	} else {
		goto L43
	}
L21:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v67&int32(8) == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v73 = v12 + int32(16)
	v74 = int32(200)
	v76 = v60 - l2 + v64
	if base.Ui32(v74) <= base.Ui32(v76) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v79 = v74
	goto L25
L24:
	;
	v79 = v76
	goto L25
L25:
	;
	if v79 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v60 != 0 {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	goto L26
L28:
	;
	v81 = v73
	v82 = l2
	v83 = v79
	goto L31
L29:
	;
	v95 = v73
	goto L30
L30:
	;
	v99 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v99)
	goto L27
L31:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v85)
	if v85 == int32(0) {
		goto L27
	} else {
		goto L33
	}
L32:
	;
	v95 = v90
	goto L30
L33:
	;
	v89 = int32(1)
	v90 = v81 + v89
	v94 = v83 - v89
	if v94 != 0 {
		v81 = v90
		v82 = v82 + v89
		v83 = v94
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v109 = int32(1864)
	goto L37
L36:
	;
	v109 = int32(1896)
	goto L37
L37:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(16)
	if v60 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v118 = int32(1466)
	goto L40
L39:
	;
	v118 = int32(1474)
	goto L40
L40:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), v118, v111, v12)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L18
	} else {
		goto L41
	}
L41:
	;
	goto L20
L42:
	;
	v133 = v126
	goto L44
L43:
	;
	v133 = v130
	goto L44
L44:
	;
	v136 = F_alloc_root(m, v125, v133+int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L18
	} else {
		goto L45
	}
L45:
	;
	if v136 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	if l4 == int32(18521900) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v152 = int32(0)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v136
	v159 = v152
	goto L1
L49:
	;
	v143 = v139
	goto L51
L50:
	;
	v143 = l4
	goto L51
L51:
	;
	v147 = F_my_convert_using_func(m, v136, v133, v139, int32(4227), v64, v60, v143, int32(4228), v12+int32(16))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L18
	} else {
		goto L52
	}
L52:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v147)), 0, 1))) = uint8(v150)
	v152 = v147
	goto L48
}
func F__ZN4JOIN18restore_query_planEPNS_15Join_plan_stateE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v86 int32
	_ = v86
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
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	v3 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	base.Simd_p_fx319(m, l1, l0)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v11
	v27 = m.G0
	v29 = v27 - int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v20
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v34 != 0 {
		v39 = int32(216)
		v40 = int32(0)
		v41 = v3
		v45 = v3
		for {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v40)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39-int32(208))), 0, 4))) = v53
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v41)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v39)), 0, 8))) = v59
			v68 = v45 + int32(1)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if base.Ui32(v68) < base.Ui32(v69) {
				v39 = v39 + int32(824)
				v40 = v40 + int32(4)
				v41 = v41 + int32(8)
				v45 = v68
				continue
			} else {
				break
			}
			break
		}
		v71 = int32(296)
		v86 = v69*v71 + v71
	} else {
		v86 = int32(296)
	}
	if v86 != 0 {
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		base.MemoryCopy(m, v87, v88, v86)
	} else {
	}
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 244, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 != 0 {
		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v94 = v91
		v96 = v93
		v97 = v92
		for {
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 108, 4))) = v104
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
			if v109 != 0 {
				v94 = v108
				v96 = v96 + int32(4)
				v97 = v109
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZN4ShowL28plugin_init_geometry_columnsEPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(786432)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8))) = int64(8589934593)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(13680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(11505)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18763872)
	return int32(0)
}
func F__ZN4UUIDILb1EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765840, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765848, 0, 4)))
	if v11 == v3 {
		v36 = v3
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v171
L2:
	;
	if v36 != 0 {
		v171 = v36
		goto L1
	} else {
		goto L11
	}
L3:
	;
	goto L2
L4:
	;
	v17 = v4 + v6
	v18 = v6 + v8
	v19 = v11
	goto L5
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v23 == v24 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v36 = v23 - v24
	goto L3
L7:
	;
	v26 = int32(1)
	v31 = v19 - v26
	if v31 != 0 {
		v17 = v17 + v26
		v18 = v18 + v26
		v19 = v31
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v36 = v3
	goto L3
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765828, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765836, 0, 4)))
	v45 = int32(0)
	if v44 == v45 {
		v69 = v45
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v69 != 0 {
		v171 = v69
		goto L1
	} else {
		goto L21
	}
L13:
	;
	goto L12
L14:
	;
	v50 = v4 + v40
	v51 = v8 + v40
	v52 = v44
	goto L15
L15:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v56 == v57 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v69 = v56 - v57
	goto L13
L17:
	;
	v59 = int32(1)
	v64 = v52 - v59
	if v64 != 0 {
		v50 = v50 + v59
		v51 = v51 + v59
		v52 = v64
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	v69 = v45
	goto L13
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765816, 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765824, 0, 4)))
	v78 = int32(0)
	if v77 == v78 {
		v102 = v78
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v102 != 0 {
		v171 = v102
		goto L1
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	v83 = v4 + v73
	v84 = v8 + v73
	v85 = v77
	goto L25
L25:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v89 == v90 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v102 = v89 - v90
	goto L23
L27:
	;
	v92 = int32(1)
	v97 = v85 - v92
	if v97 != 0 {
		v83 = v83 + v92
		v84 = v84 + v92
		v85 = v97
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v102 = v78
	goto L23
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765804, 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765812, 0, 4)))
	v111 = int32(0)
	if v110 == v111 {
		v135 = v111
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v135 != 0 {
		v171 = v135
		goto L1
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	v116 = v4 + v106
	v117 = v8 + v106
	v118 = v110
	goto L35
L35:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v122 == v123 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v135 = v122 - v123
	goto L33
L37:
	;
	v125 = int32(1)
	v130 = v118 - v125
	if v130 != 0 {
		v116 = v116 + v125
		v117 = v117 + v125
		v118 = v130
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v135 = v111
	goto L33
L41:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765792, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18765800, 0, 4)))
	v144 = int32(0)
	if v143 == v144 {
		v168 = v144
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v171 = v168
	goto L1
L43:
	;
	goto L42
L44:
	;
	v149 = v4 + v139
	v150 = v8 + v139
	v151 = v143
	goto L45
L45:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v155 == v156 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v168 = v155 - v156
	goto L43
L47:
	;
	v158 = int32(1)
	v163 = v151 - v158
	if v163 != 0 {
		v149 = v149 + v158
		v150 = v150 + v158
		v151 = v163
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	v168 = v144
	goto L43
}
