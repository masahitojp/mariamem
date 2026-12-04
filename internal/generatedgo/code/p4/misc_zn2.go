package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Backward_lifo_buffer5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v2
	return
}
func F__ZN20Explain_quick_select9print_keyEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v9) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v31 = v30
	goto L11
L3:
	;
	if int32(1)<<(uint(v9)%32)&int32(137) == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v19 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v19)
	v24 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = F_strlen(m, v26)
	mBase = m.M
	v28 = F__ZN6String6appendEPKcm(m, l1, v26, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L10
	}
L8:
	;
	return
L9:
	;
	goto L7
L10:
	;
	goto L1
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v35 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	F__ZN20Explain_quick_select9print_keyEP6String(m, v35, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v31 = v40
	goto L11
}
func F__ZN20Sql_cmd_repair_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 324, 4)))
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3172, 4)))
	v23 = F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m, l1, v6, v4+int32(3168), int32(16825224), int32(13), v11, base.B2i32(v12&int32(9) != v3), int32(32), int32(10923), int32(10919), v3, int32(10924), v11)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 324, 4))) = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v6
		return v23
	}
}
func F__ZN20TRIGGER_RENAME_PARAM5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v3 != 0 {
		F__ZN19Table_triggers_listD2Ev(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			v6 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v6
			F_free_root(m, l0+int32(560), v6)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		v6 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v6
		F_free_root(m, l0+int32(560), v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN20cmp_item_sort_string11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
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
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v6 = l0 + int32(96)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, l1, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v12)
		if v9 == int32(0) {
			return
		} else {
			if v9 == v6 {
				return
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v17
				v23 = F__ZN13Binary_string4copyERKS_(m, l0+int32(100), v9+int32(4))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					if v23 != 0 {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
						if v26 == int32(1) {
							v29 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v29)
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							F_my_free(m, v31)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(8953159)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v25
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
								return
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(8953159)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v25
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
						return
					}
				}
			}
		}
	}
}
func F__ZN20trx_mod_table_time_t17start_bulk_insertEP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v10 int32
	_ = v10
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	v4 = int32(0)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v6 | int64(-9223372036854775807-1)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v10&int32(64) == v4 {
		v15 = m.G0
		v17 = F__Znwm(m, int32(64))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			v21 = v4
			v22 = int32(m.ExcTag)
			v23 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v15
			if v21 == int32(0) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v29 == int32(0) {
				} else {
					v33 = F_malloc_usable_size(m, v21)
					mBase = m.M
					v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
				}
			}
			F_dlfree(m, v21)
			mBase = m.M
			{
				m.ExcTag = uint32(v22)
				m.ExcVals[0] = uint64(v23)
				m.ExcPending = 1
			}
			return
		} else {
			v19 = F__ZN16row_merge_bulk_tC2EP12dict_table_tb(m, v17, l1, l2)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				v21 = v17
				v22 = int32(m.ExcTag)
				v23 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v15
				if v21 == int32(0) {
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v29 == int32(0) {
					} else {
						v33 = F_malloc_usable_size(m, v21)
						mBase = m.M
						v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
					}
				}
				F_dlfree(m, v21)
				mBase = m.M
				{
					m.ExcTag = uint32(v22)
					m.ExcVals[0] = uint64(v23)
					m.ExcPending = 1
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v19
				return
			}
		}
	} else {
		return
	}
}
func F__ZN21Discovered_table_list9add_tableEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27460240, 0, 1))))
		v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18551569, 0, 1))))
		v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18551568, 0, 1))))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v14, l1, l1+l2, v12, v16, v18, v20, v22)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v55 = int32(0)
				m.G0 = v10 + int32(16)
				return v55
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
				v34 = F_alloc_root(m, v31, l2+int32(9))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					if v34 == int32(0) {
						v55 = int32(1)
						m.G0 = v10 + int32(16)
						return v55
					} else {
						v40 = v34 + int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v40
						if l2 != 0 {
							base.MemoryCopy(m, v40, l1, l2)
						} else {
						}
						v44 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v40)), 0, 1))) = uint8(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v34
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v51 = F_insert_dynamic(m, v48, v10+int32(12))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v55 = base.B2i32(v51 != int32(0))
							m.G0 = v10 + int32(16)
							return v55
						}
					}
				}
			}
		}
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
		v34 = F_alloc_root(m, v31, l2+int32(9))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 == int32(0) {
				v55 = int32(1)
				m.G0 = v10 + int32(16)
				return v55
			} else {
				v40 = v34 + int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v40
				if l2 != 0 {
					base.MemoryCopy(m, v40, l1, l2)
				} else {
				}
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v40)), 0, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v34
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v51 = F_insert_dynamic(m, v48, v10+int32(12))
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v55 = base.B2i32(v51 != int32(0))
					m.G0 = v10 + int32(16)
					return v55
				}
			}
		}
	}
}
func F__ZN21Gcalc_result_receiver5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = int64(0)
	return
}
func F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v12)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v18 == int32(18770448) {
				v39 = v3
				m.G0 = v8 + int32(16)
				return v39
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v12)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 != 0 {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if v26 == int32(18521900) {
							v39 = v3
							m.G0 = v8 + int32(16)
							return v39
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v29
							F_my_error(m, int32(4079), int32(0), v8)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								return int32(0)
							} else {
								v39 = int32(1)
								m.G0 = v8 + int32(16)
								return v39
							}
						}
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v29
						F_my_error(m, int32(4079), int32(0), v8)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v39 = int32(1)
							m.G0 = v8 + int32(16)
							return v39
						}
					}
				}
			}
		}
	}
}
func F__ZN21Update_rows_log_eventD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = m.G0
	v4 = F__ZN21Update_rows_log_eventD2Ev(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_my_free(m, v4)
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v13 = l3 & int32(58720281)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v16)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v22 == int32(11) {
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
				if v27&int32(4) == int32(0) {
					v33 = int32(16951912)
				} else {
					v33 = int32(16951908)
				}
			} else {
				v33 = int32(16951908)
			}
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 332, 4)))
			v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, l0, v13|(v34|l3&int32(96)))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v41 != 0 {
					v67 = int32(-2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v67
					m.G0 = v10 + int32(48)
					return l0
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v44 != int32(2) {
						v64 = v44
						if v64 != 0 {
						} else {
							v67 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v67
						}
						m.G0 = v10 + int32(48)
						return l0
					} else {
						v49 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, l0, v10+int32(12), v13)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 != 0 {
								v51 = int32(-2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v51
								v64 = v51
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v54
								base.Simd_p_fx116(m, v10, l0)
								v64 = v54
							}
							if v64 != 0 {
							} else {
								v67 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v67
							}
							m.G0 = v10 + int32(48)
							return l0
						}
					}
				}
			}
		}
	}
}
func F__ZN22Set_signal_information5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v3 int32
	_ = v3
	v2, v2__h = 0x0, 0x0
	v3 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v3
	base.Simd_p_v128_store(m, l0, int32(32), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(16), v2, v2__h)
	base.Simd_p_v128_store(m, l0, v3, v2, v2__h)
	return
}
func F__ZN23Frame_positional_cursor14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	var v4 int32
	_ = v4
	F__ZN23Frame_positional_cursor21save_positional_valueEv(m, l0)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__ZN23Frame_positional_cursorD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(17025544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17026440)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v9 != 0 {
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v12 == int32(0) {
				return
			} else {
				F_end_slave_io_cache(m, v12)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					F_my_free(m, v17)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v12 == int32(0) {
			return
		} else {
			F_end_slave_io_cache(m, v12)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				F_my_free(m, v17)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	}
}
func F__ZN23Json_schema_conditional14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v13 != v12 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v17
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v29 = v12
			m.G0 = v10 + int32(16)
			return v29
		}
	} else {
		v27 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, l0+int32(44), l6)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = v27
			m.G0 = v10 + int32(16)
			return v29
		}
	}
}
func F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v147 int32
	_ = v147
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v309 int32
	_ = v309
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v604 int32
	_ = v604
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v658 int32
	_ = v658
	var v670 int32
	_ = v670
	var v690 int32
	_ = v690
	var v710 int32
	_ = v710
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v735 int32
	_ = v735
	var v741 int32
	_ = v741
	var v756 int32
	_ = v756
	var v771 int32
	_ = v771
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v26 = v24 + v25
	v31 = v24
	goto L1
L1:
	;
	if base.Ui32(v26) <= base.Ui32(v31) {
		v80 = v31
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if base.Ui32(v26) <= base.Ui32(v80) {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v49 = v31
	goto L5
L5:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v64 = v62 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v64) {
		v80 = v49
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v80 = v26
	goto L3
L7:
	;
	if int32(1)<<(uint(v64)%32)&int32(4194313) == int32(0) {
		v80 = v49
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v74 = v49 + int32(1)
	if v74 != v26 {
		v49 = v74
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v31 = v741 + int32(1)
	goto L1
L11:
	;
	m.G0 = v20 + int32(16)
	return v771
L12:
	;
	if base.Ui32(v26) <= base.Ui32(v690) {
		v741 = v690
		goto L133
	} else {
		goto L134
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v80
	v690 = v80
	goto L12
L14:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v94 != int32(95) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui32(int32(25)) < base.Ui32((v94&int32(223)-int32(65))&int32(255)) {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v106 = v26 + v80 - v80
	v108 = v80 + int32(1)
	if base.Ui32(v26) <= base.Ui32(v108) {
		v166 = v106
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v166 - v80
	if base.Ui32(v26) <= base.Ui32(v166) {
		v205 = v166
		goto L28
	} else {
		goto L29
	}
L20:
	;
	v115 = v108
	goto L21
L21:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if base.Ui32((v127-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v166 = v106
	goto L19
L23:
	;
	v147 = v115 + int32(1)
	if base.Ui32(v147) < base.Ui32(v26) {
		v115 = v147
		goto L21
	} else {
		goto L27
	}
L24:
	;
	if v127&int32(255) == int32(95) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32((v127&int32(-33)-int32(65))&int32(255)) < base.Ui32(int32(26)) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v166 = v115
	goto L19
L27:
	;
	goto L22
L28:
	;
	v219 = int32(1)
	if base.Ui32(v26) <= base.Ui32(v205) {
		v771 = v219
		goto L11
	} else {
		goto L35
	}
L29:
	;
	v174 = v166
	goto L30
L30:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	v190 = v188 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v190) {
		v205 = v174
		goto L28
	} else {
		goto L32
	}
L31:
	;
	v205 = v106
	goto L28
L32:
	;
	if int32(1)<<(uint(v190)%32)&int32(4194313) == int32(0) {
		v205 = v174
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v200 = v174 + int32(1)
	if v200 != v26 {
		v174 = v200
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	if v221 != int32(61) {
		v771 = v219
		goto L11
	} else {
		goto L36
	}
L36:
	;
	v225 = v205 + int32(1)
	if base.Ui32(v26) <= base.Ui32(v225) {
		v265 = v225
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if base.Ui32(v26) <= base.Ui32(v265) {
		v771 = v219
		goto L11
	} else {
		goto L44
	}
L38:
	;
	v234 = v225
	goto L39
L39:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	v248 = v246 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v248) {
		v265 = v234
		goto L37
	} else {
		goto L41
	}
L40:
	;
	v265 = v26 + v205 - v205
	goto L37
L41:
	;
	if int32(1)<<(uint(v248)%32)&int32(4194313) == int32(0) {
		v265 = v234
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v258 = v234 + int32(1)
	if v258 != v26 {
		v234 = v258
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	if v278 != int32(95) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if base.Ui32(int32(25)) < base.Ui32((v278&int32(223)-int32(65))&int32(255)) {
		v771 = v219
		goto L11
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v290 = v265 + int32(1)
	if base.Ui32(v26) <= base.Ui32(v290) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L47
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v335 - v265
	v351 = m.G0
	v353 = v351 - int32(144)
	m.G0 = v353
	v355 = int32(1)
	v357 = v20 + int32(8)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	if base.Ui32(int32(32)) < base.Ui32(v358) {
		v670 = v355
		goto L60
	} else {
		goto L61
	}
L50:
	;
	v335 = v26
	goto L49
L51:
	;
	goto L52
L52:
	;
	v296 = v290
	goto L53
L53:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	if base.Ui32((v309-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v335 = v26
	goto L49
L55:
	;
	v329 = v296 + int32(1)
	if base.Ui32(v329) < base.Ui32(v26) {
		v296 = v329
		goto L53
	} else {
		goto L59
	}
L56:
	;
	if v309&int32(255) == int32(95) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(int32(26)) <= base.Ui32((v309&int32(-33)-int32(65))&int32(255)) {
		v335 = v296
		goto L49
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	goto L54
L60:
	;
	m.G0 = v353 + int32(144)
	if v670 != 0 {
		v771 = v219
		goto L11
	} else {
		goto L132
	}
L61:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if base.Ui32(int32(64)) < base.Ui32(v361) {
		v670 = v355
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v365 = v353 + int32(96)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v358 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v395 = F_get_charset_by_csname(m, v353+int32(96), int32(32), l2)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	goto L63
L65:
	;
	v368 = v365
	v369 = v366
	v370 = v358
	goto L68
L66:
	;
	v382 = v365
	goto L67
L67:
	;
	v386 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))) = uint8(v386)
	goto L64
L68:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))) = uint8(v372)
	if v372 == int32(0) {
		goto L64
	} else {
		goto L70
	}
L69:
	;
	v382 = v377
	goto L67
L70:
	;
	v376 = int32(1)
	v377 = v368 + v376
	v381 = v370 - v376
	if v381 != 0 {
		v368 = v377
		v369 = v369 + v376
		v370 = v381
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	return int32(0)
L73:
	;
	if v395 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = v353 + int32(96)
	F_my_error(m, int32(1115), int32(0), v353)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v409 = v353 + int32(16)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v411 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v670 = v355
	goto L60
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 8, 4))) = int32(18521900)
	v445 = F__ZN25Lex_extended_collation_st11set_by_nameEPKcm(m, v353+int32(8), v353+int32(16), l2)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L72
	} else {
		goto L87
	}
L79:
	;
	goto L78
L80:
	;
	v413 = v409
	v414 = v410
	v415 = v411
	goto L83
L81:
	;
	v427 = v409
	goto L82
L82:
	;
	v431 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))) = uint8(v431)
	goto L79
L83:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))) = uint8(v417)
	if v417 == int32(0) {
		goto L79
	} else {
		goto L85
	}
L84:
	;
	v427 = v422
	goto L82
L85:
	;
	v421 = int32(1)
	v422 = v413 + v421
	v426 = v415 - v421
	if v426 != 0 {
		v413 = v422
		v414 = v414 + v421
		v415 = v426
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	if v445 != 0 {
		v670 = v355
		goto L60
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4))) = v395
	v448 = m.G0
	v450 = v448 - int32(32)
	m.G0 = v450
	v452 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 24, 1))) = uint8(v452)
	v455 = v353 + int32(4)
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4))) = v456
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 16, 4))) = v452
	v461 = v353 + int32(8)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 4, 4)))
	switch v462 {
	case 0:
		goto L91
	case 1:
		goto L92
	default:
		goto L90
	}
L89:
	;
	m.G0 = v450 + int32(32)
	v670 = v658
	goto L60
L90:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	v489 = int32(0)
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v490 <= v489 {
		goto L99
	} else {
		goto L100
	}
L91:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 28, 4))) = v476
	v482 = F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation(m, v450+int32(20), v450+int32(28))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L72
	} else {
		goto L95
	}
L92:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 28, 4))) = v463
	v471 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v450+int32(20), v450+int32(16), l0, v450+int32(28))
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L72
	} else {
		goto L93
	}
L93:
	;
	if v471 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L94:
	;
	v658 = int32(1)
	goto L89
L95:
	;
	if v482 == int32(0) {
		goto L90
	} else {
		goto L96
	}
L96:
	;
	v658 = int32(1)
	goto L89
L97:
	;
	v658 = int32(0)
	goto L89
L98:
	;
	if base.Ui32(int32(7)) < base.Ui32(v490) {
		v658 = int32(1)
		goto L89
	} else {
		goto L130
	}
L99:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4)))
	v604 = v493
	goto L98
L100:
	;
	goto L101
L101:
	;
	v501 = v489
	v504 = v490 - int32(1)
	goto L103
L102:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4)))
	if v490 <= int32(0) {
		v604 = v549
		goto L98
	} else {
		goto L117
	}
L103:
	;
	v515 = int32(base.Ui32(v501+v504) >> (uint(int32(1)) % 32))
	v518 = l0 + v515<<(uint(int32(3))%32)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	if v488 != v520 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 20, 4)))
	if v530 == v531 {
		goto L102
	} else {
		goto L115
	}
L105:
	;
	v524 = base.B2i32(base.Ui32(v520) < base.Ui32(v488))
	if base.Ui32(v520) < base.Ui32(v488) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	v525 = v515 + int32(1)
	goto L110
L109:
	;
	v525 = v501
	goto L110
L110:
	;
	if base.Ui32(v520) < base.Ui32(v488) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v528 = v504
	goto L113
L112:
	;
	v528 = v515 - int32(1)
	goto L113
L113:
	;
	if v525 <= v528 {
		v501 = v525
		v504 = v528
		goto L103
	} else {
		goto L114
	}
L114:
	;
	goto L102
L115:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 24, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 12, 4))) = v534
	v536 = int32(8953159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 8, 4))) = v536
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 4, 4))) = v533
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = v536
	F_my_error(m, int32(1302), int32(0), v450)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L72
	} else {
		goto L116
	}
L116:
	;
	v658 = int32(1)
	goto L89
L117:
	;
	v560 = v490 - int32(1)
	v563 = int32(0)
	goto L118
L118:
	;
	v574 = int32(base.Ui32(v560+v563) >> (uint(int32(1)) % 32))
	v577 = l0 + v574<<(uint(int32(3))%32)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	if v488 != v579 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 4, 4))) = v549
	goto L97
L120:
	;
	v583 = base.B2i32(base.Ui32(v579) < base.Ui32(v488))
	if base.Ui32(v579) < base.Ui32(v488) {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	v584 = v574 + int32(1)
	goto L125
L124:
	;
	v584 = v563
	goto L125
L125:
	;
	if base.Ui32(v579) < base.Ui32(v488) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v587 = v560
	goto L128
L127:
	;
	v587 = v574 - int32(1)
	goto L128
L128:
	;
	if v584 <= v587 {
		v560 = v587
		v563 = v584
		goto L118
	} else {
		goto L129
	}
L129:
	;
	v604 = v549
	goto L98
L130:
	;
	v612 = l0 + v490<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4))) = v487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 4, 4))) = v604
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v617 = v615 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v617
	F_qsort(m, l0, v617, int32(8), int32(15290))
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L72
	} else {
		goto L131
	}
L131:
	;
	goto L97
L132:
	;
	v690 = v335
	goto L12
L133:
	;
	if base.Ui32(v26) <= base.Ui32(v741) {
		goto L140
	} else {
		goto L141
	}
L134:
	;
	v710 = v690
	goto L135
L135:
	;
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 1))))
	v725 = v723 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v725) {
		v741 = v710
		goto L133
	} else {
		goto L137
	}
L136:
	;
	v741 = v26 + v690 - v690
	goto L133
L137:
	;
	if int32(1)<<(uint(v725)%32)&int32(4194313) == int32(0) {
		v741 = v710
		goto L133
	} else {
		goto L138
	}
L138:
	;
	v735 = v710 + int32(1)
	if v735 != v26 {
		v710 = v735
		goto L135
	} else {
		goto L139
	}
L139:
	;
	goto L136
L140:
	;
	v771 = int32(0)
	goto L11
L141:
	;
	goto L142
L142:
	;
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 0, 1))))
	if v756 == int32(44) {
		goto L10
	} else {
		goto L143
	}
L143:
	;
	v771 = int32(1)
	goto L11
}
func F__ZN24Duplicate_weedout_picker9check_qepEP4JOINjyPK13st_join_tablePdS5_PyP16sj_strategy_enumP8POSITION(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v69 float64
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 float64
	_ = v81
	var v85 float64
	_ = v85
	var v87 int32
	_ = v87
	var v88 float64
	_ = v88
	var v89 float64
	_ = v89
	var v90 int64
	_ = v90
	var v100 int32
	_ = v100
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v109 float64
	_ = v109
	var v111 float64
	_ = v111
	var v112 float64
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 float64
	_ = v124
	var v126 float64
	_ = v126
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 float64
	_ = v154
	var v159 float64
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int64
	_ = v165
	var v166 float64
	_ = v166
	var v167 float64
	_ = v167
	var v168 int32
	_ = v168
	var v170 float64
	_ = v170
	var v174 int32
	_ = v174
	var v186 int64
	_ = v186
	var v189 float64
	_ = v189
	var v191 float64
	_ = v191
	var v192 float64
	_ = v192
	var v194 int32
	_ = v194
	var v200 float64
	_ = v200
	var v202 int32
	_ = v202
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v224 float64
	_ = v224
	var v226 float64
	_ = v226
	var v229 float64
	_ = v229
	var v233 float64
	_ = v233
	var v234 float64
	_ = v234
	var v235 float64
	_ = v235
	var v237 float64
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 float64
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 float64
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int64
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v310 int32
	_ = v310
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 668, 4)))
	if v30 != 0 {
		if v29 == int64(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
		} else {
		}
		v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 8)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 600, 4)))
		v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 8)))
		v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 8)))
		v40 = v34 | v36 | v38 | v29
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v40
		v43 = v40
	} else {
		v43 = v29
	}
	v44 = int32(0)
	if v43 == int64(0) {
		v310 = v44
		m.G0 = v27 + int32(16)
		return v310
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 144, 4)))
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 604, 4)))
		if v49 == int32(0) {
			v60 = v43
			v61 = v47
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 56, 4)))
			if v52 == int32(0) {
				v60 = v43
				v61 = v47
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 600, 4)))
				v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 8)))
				v57 = v56 | v43
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v60 = v57
				v61 = v59
			}
		}
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 440, 8)))
		if l3&v60&(v63^int64(-1)) != int64(0) {
			v310 = v44
			m.G0 = v27 + int32(16)
			return v310
		} else {
			v69 = float64(1)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			if v70 == v71 {
				v87 = int32(0)
				v88 = float64(1)
				v89 = float64(0)
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
				v78 = v75 + v70*int32(296)
				v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78-int32(232))), 0, 8)))
				v85 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78-int32(224))), 0, 8)))
				v87 = int32(8)
				v88 = v81
				v89 = v85
			}
			v90 = int64(0)
			if base.Ui32(l2) < base.Ui32(v70) {
				v186 = v90
				v189 = v89
				v191 = v69
				v192 = float64(1)
				v194 = v87
			} else {
				v100 = v70 * int32(296)
				v106 = v90
				v108 = v70
				v109 = v89
				v111 = v69
				v112 = float64(1)
				v114 = v87
				for {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
					v121 = v120 + v100
					v124 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(48))), 0, 8)))
					v126 = float64(1.7976931348623153e+308)
					v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(24))), 0, 8)))
					v133 = base.F64_div(v126, v132)
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 668, 4)))
					if v136 != 0 {
						v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 440, 8)))
						v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 600, 4)))
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 92, 4)))
						if v140 != 0 {
							v148 = int32(base.Ui32(v140^int32(-1))>>(uint(int32(10))%32)) & int32(1)
						} else {
							v148 = int32(0)
						}
						v149 = v138 | v148
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v149)
						if base.F64_gt(v133, v112) != 0 {
							v154 = base.F64_mul(v112, v132)
						} else {
							v154 = float64(1.7976931348623153e+308)
						}
						v165 = v137 | v106
						v166 = v111
						v167 = v154
						v168 = v114
					} else {
						if base.F64_gt(v133, v111) != 0 {
							v159 = base.F64_mul(v111, v132)
						} else {
							v159 = float64(1.7976931348623153e+308)
						}
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 396, 4)))
						v165 = v106
						v166 = v159
						v167 = v112
						v168 = v161 + v114
					}
					if base.F64_gt(base.F64_sub(v126, v124), v109) != 0 {
						v170 = base.F64_add(v109, v124)
					} else {
						v170 = float64(1.7976931348623153e+308)
					}
					v174 = v108 + int32(1)
					if base.Ui32(v174) <= base.Ui32(l2) {
						v100 = v100 + int32(296)
						v106 = v165
						v108 = v174
						v109 = v170
						v111 = v166
						v112 = v167
						v114 = v168
						continue
					} else {
						break
					}
					break
				}
				v186 = v165
				v189 = v170
				v191 = v166
				v192 = v167
				v194 = v168
			}
			v200 = base.F64_mul(v88, v191)
			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
			v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 1816, 8)))
			v205 = int32(4)
			v207 = v194 + int32(8)
			if base.Ui32(v207) <= base.Ui32(v205) {
				v210 = v205
			} else {
				v210 = v207
			}
			if base.F64_gt(v191, base.F64_div(base.F64_convert_i64_u(v203), base.F64_convert_i32_u(v210&int32(-4)+int32(4)))) == int32(0) {
				v233 = float64(0.025)
				v234 = float64(0.00016097)
			} else {
				v224 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475456, 0, 8)))
				v226 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475504, 0, 8)))
				v229 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475488, 0, 8)))
				v233 = float64(1)
				v234 = base.F64_add(base.F64_add(base.F64_mul(v224, v226), v229), float64(0))
			}
			v235 = base.F64_mul(base.F64_mul(v200, v192), v234)
			v237 = base.F64_add(base.F64_mul(v200, v234), v233)
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = base.F64_add(v235, base.F64_add(v189, v237))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v200
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v186
			v243 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v243
			v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
			v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 10300, 4)))
			if v247 == int32(0) {
				v310 = v243
				m.G0 = v27 + int32(16)
				return v310
			} else {
				v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 36, 4)))
				if v250 != 0 {
					v310 = v243
					m.G0 = v27 + int32(16)
					return v310
				} else {
					v251 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))) = uint8(v251)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(16259480)
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v255
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v255
					if v255 != 0 {
						F__ZN11Json_writer12start_objectEv(m, v255)
						mBase = m.M
						v261 = m.ExcPending
						if v261 != 0 {
							return int32(0)
						} else {
							v264 = F__ZN18Json_writer_object3addEPKcS1_(m, v27, int32(8415121), int32(8434343))
							mBase = m.M
							v265 = m.ExcPending
							if v265 != 0 {
								v292 = int32(m.ExcTag)
								v293 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v27
								v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
								} else {
									{
										m.ExcTag = uint32(v292)
										m.ExcVals[0] = uint64(v293)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v267 = F__ZN18Json_writer_object3addEPKcd(m, v264, int32(8444053), v88)
								mBase = m.M
								v268 = m.ExcPending
								if v268 != 0 {
									v292 = int32(m.ExcTag)
									v293 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v27
									v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
									} else {
										{
											m.ExcTag = uint32(v292)
											m.ExcVals[0] = uint64(v293)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v270 = F__ZN18Json_writer_object3addEPKcd(m, v267, int32(8458396), v191)
									mBase = m.M
									v271 = m.ExcPending
									if v271 != 0 {
										v292 = int32(m.ExcTag)
										v293 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v27
										v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
										mBase = m.M
										v297 = m.ExcPending
										if v297 != 0 {
										} else {
											{
												m.ExcTag = uint32(v292)
												m.ExcVals[0] = uint64(v293)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v273 = F__ZN18Json_writer_object3addEPKcd(m, v270, int32(8433365), v192)
										mBase = m.M
										v274 = m.ExcPending
										if v274 != 0 {
											v292 = int32(m.ExcTag)
											v293 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v27
											v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
											mBase = m.M
											v297 = m.ExcPending
											if v297 != 0 {
											} else {
												{
													m.ExcTag = uint32(v292)
													m.ExcVals[0] = uint64(v293)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
											v277 = F__ZN18Json_writer_object3addEPKcd(m, v273, int32(8458825), v276)
											mBase = m.M
											v278 = m.ExcPending
											if v278 != 0 {
												v292 = int32(m.ExcTag)
												v293 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v27
												v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
												mBase = m.M
												v297 = m.ExcPending
												if v297 != 0 {
												} else {
													{
														m.ExcTag = uint32(v292)
														m.ExcVals[0] = uint64(v293)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v280 = F__ZN18Json_writer_object3addEPKcd(m, v277, int32(8435500), v189)
												mBase = m.M
												v281 = m.ExcPending
												if v281 != 0 {
													v292 = int32(m.ExcTag)
													v293 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v27
													v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
													mBase = m.M
													v297 = m.ExcPending
													if v297 != 0 {
													} else {
														{
															m.ExcTag = uint32(v292)
															m.ExcVals[0] = uint64(v293)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v283 = F__ZN18Json_writer_object3addEPKcd(m, v280, int32(8435954), v237)
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														v292 = int32(m.ExcTag)
														v293 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v27
														v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
														mBase = m.M
														v297 = m.ExcPending
														if v297 != 0 {
														} else {
															{
																m.ExcTag = uint32(v292)
																m.ExcVals[0] = uint64(v293)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v286 = F__ZN18Json_writer_object3addEPKcd(m, v283, int32(8435652), v235)
														mBase = m.M
														v287 = m.ExcPending
														if v287 != 0 {
															v292 = int32(m.ExcTag)
															v293 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v27
															v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
															mBase = m.M
															v297 = m.ExcPending
															if v297 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v292)
																	m.ExcVals[0] = uint64(v293)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v289 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
															v290 = F__ZN18Json_writer_object3addEPKcd(m, v286, int32(8435848), v289)
															mBase = m.M
															v291 = m.ExcPending
															if v291 != 0 {
																v292 = int32(m.ExcTag)
																v293 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v27
																v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
																mBase = m.M
																v297 = m.ExcPending
																if v297 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v292)
																		m.ExcVals[0] = uint64(v293)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v299 = F__ZN18Json_writer_objectD2Ev(m, v27)
																mBase = m.M
																v300 = m.ExcPending
																if v300 != 0 {
																	return int32(0)
																} else {
																	v310 = v243
																	m.G0 = v27 + int32(16)
																	return v310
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
					} else {
						v264 = F__ZN18Json_writer_object3addEPKcS1_(m, v27, int32(8415121), int32(8434343))
						mBase = m.M
						v265 = m.ExcPending
						if v265 != 0 {
							v292 = int32(m.ExcTag)
							v293 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v27
							v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
							} else {
								{
									m.ExcTag = uint32(v292)
									m.ExcVals[0] = uint64(v293)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v267 = F__ZN18Json_writer_object3addEPKcd(m, v264, int32(8444053), v88)
							mBase = m.M
							v268 = m.ExcPending
							if v268 != 0 {
								v292 = int32(m.ExcTag)
								v293 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v27
								v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
								} else {
									{
										m.ExcTag = uint32(v292)
										m.ExcVals[0] = uint64(v293)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v270 = F__ZN18Json_writer_object3addEPKcd(m, v267, int32(8458396), v191)
								mBase = m.M
								v271 = m.ExcPending
								if v271 != 0 {
									v292 = int32(m.ExcTag)
									v293 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v27
									v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
									} else {
										{
											m.ExcTag = uint32(v292)
											m.ExcVals[0] = uint64(v293)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v273 = F__ZN18Json_writer_object3addEPKcd(m, v270, int32(8433365), v192)
									mBase = m.M
									v274 = m.ExcPending
									if v274 != 0 {
										v292 = int32(m.ExcTag)
										v293 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v27
										v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
										mBase = m.M
										v297 = m.ExcPending
										if v297 != 0 {
										} else {
											{
												m.ExcTag = uint32(v292)
												m.ExcVals[0] = uint64(v293)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v276 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
										v277 = F__ZN18Json_writer_object3addEPKcd(m, v273, int32(8458825), v276)
										mBase = m.M
										v278 = m.ExcPending
										if v278 != 0 {
											v292 = int32(m.ExcTag)
											v293 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v27
											v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
											mBase = m.M
											v297 = m.ExcPending
											if v297 != 0 {
											} else {
												{
													m.ExcTag = uint32(v292)
													m.ExcVals[0] = uint64(v293)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v280 = F__ZN18Json_writer_object3addEPKcd(m, v277, int32(8435500), v189)
											mBase = m.M
											v281 = m.ExcPending
											if v281 != 0 {
												v292 = int32(m.ExcTag)
												v293 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v27
												v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
												mBase = m.M
												v297 = m.ExcPending
												if v297 != 0 {
												} else {
													{
														m.ExcTag = uint32(v292)
														m.ExcVals[0] = uint64(v293)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v283 = F__ZN18Json_writer_object3addEPKcd(m, v280, int32(8435954), v237)
												mBase = m.M
												v284 = m.ExcPending
												if v284 != 0 {
													v292 = int32(m.ExcTag)
													v293 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v27
													v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
													mBase = m.M
													v297 = m.ExcPending
													if v297 != 0 {
													} else {
														{
															m.ExcTag = uint32(v292)
															m.ExcVals[0] = uint64(v293)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v286 = F__ZN18Json_writer_object3addEPKcd(m, v283, int32(8435652), v235)
													mBase = m.M
													v287 = m.ExcPending
													if v287 != 0 {
														v292 = int32(m.ExcTag)
														v293 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v27
														v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
														mBase = m.M
														v297 = m.ExcPending
														if v297 != 0 {
														} else {
															{
																m.ExcTag = uint32(v292)
																m.ExcVals[0] = uint64(v293)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v289 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
														v290 = F__ZN18Json_writer_object3addEPKcd(m, v286, int32(8435848), v289)
														mBase = m.M
														v291 = m.ExcPending
														if v291 != 0 {
															v292 = int32(m.ExcTag)
															v293 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v27
															v296 = F__ZN18Json_writer_objectD2Ev(m, v27)
															mBase = m.M
															v297 = m.ExcPending
															if v297 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v292)
																	m.ExcVals[0] = uint64(v293)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v299 = F__ZN18Json_writer_objectD2Ev(m, v27)
															mBase = m.M
															v300 = m.ExcPending
															if v300 != 0 {
																return int32(0)
															} else {
																v310 = v243
																m.G0 = v27 + int32(16)
																return v310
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
func F__ZN24QUICK_INDEX_MERGE_SELECT19read_keys_and_mergeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v8 != 0 {
		v15 = v12
	} else {
		v15 = v6 + int32(4)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v24 = int32(0)
	v28 = F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique(m, v17, v18, v6+int32(4), v21, l0+int32(112), v24, v24, l0+int32(52))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v32 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v32)
		m.G0 = v6 + int32(16)
		return v28
	}
}
func F__ZN24Silence_log_table_errors16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	goto L3
L1:
	;
	return int32(1)
L2:
	;
	goto L1
L3:
	;
	v14 = l0 + int32(8)
	v15 = l5
	v16 = int32(511)
	goto L6
L5:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v32)
	goto L2
L6:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v18)
	if v18 == int32(0) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v22 = int32(1)
	v23 = v14 + v22
	v27 = v16 - v22
	if v27 != 0 {
		v14 = v23
		v15 = v15 + v22
		v16 = v27
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	var v28 int32
	_ = v28
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v4 == v2 {
		v28 = v2
		return v28
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
		if v7 == int32(0) {
			v28 = v2
			return v28
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v7)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 != int32(1) {
					v28 = v2
					return v28
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 872, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v19)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v28 = base.B2i32(v22 == int32(55))
						return v28
					}
				}
			}
		}
	}
}
func F__ZN24ha_partition_inplace_ctxD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16071844)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = v11
	v16 = v2
	v17 = v2
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v16)), 0, 4)))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v27 = v15
	goto L8
L8:
	;
	v31 = v17 + int32(1)
	if base.Ui32(v31) < base.Ui32(v27) {
		v15 = v27
		v16 = v16 + int32(4)
		v17 = v31
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v27 = v26
	goto L8
L11:
	;
	goto L5
}
func F__ZN25Log_to_file_event_handler8log_slowEP3THD11my_hrtime_tPKcmyybS4_m(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int64
	_ = v107
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int64
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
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
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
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
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v226 int64
	_ = v226
	var v229 int64
	_ = v229
	var v239 int64
	_ = v239
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int64
	_ = v269
	var v274 int32
	_ = v274
	var v284 int32
	_ = v284
	var v307 int64
	_ = v307
	var v317 int64
	_ = v317
	var v322 int64
	_ = v322
	var v323 float64
	_ = v323
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int64
	_ = v334
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v352 int64
	_ = v352
	var v353 int64
	_ = v353
	var v356 int64
	_ = v356
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int64
	_ = v423
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v795 int32
	_ = v795
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1079, v1079__h uint64
	_, _ = v1079, v1079__h
	var v1082 int64
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1105 int32
	_ = v1105
	var v1109 int64
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1114 int32
	_ = v1114
	var v1117 int64
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1127 int64
	_ = v1127
	var v1132 int32
	_ = v1132
	var v1138 int64
	_ = v1138
	var v1141 int32
	_ = v1141
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1162 int32
	_ = v1162
	var v1169 int32
	_ = v1169
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1207 int64
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int64
	_ = v1212
	var v1214 int64
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1227 int32
	_ = v1227
	var v1235 int32
	_ = v1235
	var v1239 int64
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1247 int64
	_ = v1247
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1257 int64
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1268 int64
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1292 int32
	_ = v1292
	var v1299 int32
	_ = v1299
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1328 int64
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1335 int32
	_ = v1335
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1345 int32
	_ = v1345
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1414 int32
	_ = v1414
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1435 int32
	_ = v1435
	var v1439 int32
	_ = v1439
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1462 int32
	_ = v1462
	var v1468 int32
	_ = v1468
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1539 int32
	_ = v1539
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	v11 = int32(0)
	v27 = m.G0
	v29 = v27 - int32(528)
	m.G0 = v29
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 1))) = uint8(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = int32(16751936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v11
	v38 = v29 + int32(8)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v40 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = m.G0
	v45 = v43 - int32(1056)
	m.G0 = v45
	v48 = base.I64_div_u_s(l2, int64(1000000))
	v49 = base.I64_extend32_s(v48)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1040, 8))) = v49
	v52 = l0 + int32(960)
	v54 = l0 + int32(964)
	v55 = F___pthread_mutex_lock(m, v54)
	mBase = m.M
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 932, 4)))
	if v56 == int32(1) {
		v1565 = v11
		goto L5
	} else {
		goto L6
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v40
	goto L4
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v38
	goto L1
L5:
	;
	v1566 = F___pthread_mutex_unlock(m, v54)
	mBase = m.M
	m.G0 = v45 + int32(1056)
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v1571
	goto L316
L6:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
	if v60&int32(4) != 0 {
		v1565 = v11
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1928, 8)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 944, 8)))
	if v49 == v64 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v1523 = int32(1)
	v1524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 761, 1))))
	if v1524 != 0 {
		v1565 = v1523
		goto L5
	} else {
		goto L314
	}
L9:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8928360, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 854, 8))) = v142
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8928354, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 848, 8))) = v145
	v148 = l0 + int32(1728)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	if base.Ui32(v150+int32(13)) <= base.Ui32(v149) {
		goto L29
	} else {
		goto L30
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 944, 8))) = v49
	v70 = v45 + int32(328)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(1040))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v72-int64(67908586878892801)) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 328, 8)))
	v96 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(320))), 0, 8))) = base.I64_rotl(v95, v96)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 4)))
	v101 = base.I32_rem_s(v99, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 304, 4))) = v101
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 308, 4))) = v103 + int32(1)
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 336, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 312, 8))) = base.I64_rotl(v107, v96)
	v117 = F_my_snprintf(m, v45+int32(928), int32(80), int32(8939025), v45+int32(304))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v81 = int32(0)
	F___secs_to_zone(m, v45+int32(360), v45+int32(364), v81, v45+int32(368))
	mBase = m.M
	v85 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4))))
	v87 = F___secs_to_tm(m, v72+v85, v70)
	mBase = m.M
	if v81 <= v87 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v90 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(61)
	goto L12
L16:
	;
	goto L15
L17:
	;
	return int32(0)
L18:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	if base.Ui32(v117+v121) <= base.Ui32(v123) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v117 == int32(0) {
		goto L9
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v137 = F__my_b_write(m, l0+int32(1728), v45+int32(928), v117)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L17
	} else {
		goto L26
	}
L22:
	;
	if v117 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	base.MemoryCopy(m, v121, v45+int32(928), v117)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v130 + v117
	goto L9
L26:
	;
	if v137 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L9
L28:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	if base.Ui32(v168+l4) <= base.Ui32(v169) {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8928359, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 5, 8))) = v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = v145
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v160 = v158 + int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v160
	v168 = v160
	goto L28
L30:
	;
	goto L31
L31:
	;
	v165 = F__my_b_write(m, v148, v45+int32(848), int32(13))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	if v165 != 0 {
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v168 = v167
	goto L28
L34:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	if base.Ui32(v181+int32(1)) <= base.Ui32(v182) {
		goto L45
	} else {
		goto L46
	}
L35:
	;
	if l4 == int32(0) {
		v181 = v168
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v178 = F__my_b_write(m, v148, l3, l4)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L17
	} else {
		goto L42
	}
L38:
	;
	if l4 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	base.MemoryCopy(m, v168, l3, l4)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v176 = v175 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v176
	v181 = v176
	goto L34
L42:
	;
	if v178 != 0 {
		goto L8
	} else {
		goto L43
	}
L43:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v181 = v180
	goto L34
L44:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 288, 8))) = base.F64_div(base.F64_convert_i64_u(l5), float64(1e+06))
	v206 = F_snprintf(m, v45+int32(896), int32(29), int32(8610113), v45+int32(288))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L17
	} else {
		goto L50
	}
L45:
	;
	v186 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v186)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v188 + int32(1)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v194 = F__my_b_write(m, v148, int32(8953108), int32(1))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L17
	} else {
		goto L48
	}
L48:
	;
	if v194 != 0 {
		goto L8
	} else {
		goto L49
	}
L49:
	;
	goto L44
L50:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 272, 8))) = base.F64_div(base.F64_convert_i64_u(l6), float64(1e+06))
	v218 = F_snprintf(m, v45+int32(864), int32(29), int32(8610113), v45+int32(272))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L17
	} else {
		goto L51
	}
L51:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10220, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10312, 8)))
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10248, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3792, 8)))
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8)))
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(252))), 0, 4))) = uint32(v229)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(248))), 0, 4))) = uint32(v226)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(244))), 0, 4))) = uint32(v225)
	v239 = v224 - v223
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(256))), 0, 4))) = uint32(v239)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(240))), 0, 4))) = v45 + int32(864)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 224, 4))) = uint32(v222)
	if v221 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v248 = v221
	goto L54
L53:
	;
	v248 = int32(8953159)
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 228, 4))) = v248
	if v220&int32(128) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v254 = int32(8498966)
	goto L57
L56:
	;
	v254 = int32(8544533)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 232, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 236, 4))) = v45 + int32(896)
	v262 = F_my_b_printf(m, v148, int32(8932636), v45+int32(224))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L17
	} else {
		goto L58
	}
L58:
	;
	if v262 != 0 {
		goto L8
	} else {
		goto L59
	}
L59:
	;
	if v63&int64(32) == int64(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v406 = base.B2i32(v269&int64(2) == int64(0))
	if v269&int64(2) == int64(0) {
		goto L76
	} else {
		goto L77
	}
L61:
	;
	v269 = v63
	goto L63
L62:
	;
	v269 = int64(-1)
	goto L63
L63:
	;
	if v269&int64(41) == int64(0) {
		goto L60
	} else {
		goto L64
	}
L64:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5184, 4)))
	if v274 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v284 = int32(0)
	goto L66
L66:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(5112)+v284)), 0, 8)))
	if v284 == int32(64) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v307 == int64(0) {
		goto L60
	} else {
		goto L71
	}
L68:
	;
	goto L67
L69:
	;
	if v307 == int64(0) {
		v284 = v284 + int32(8)
		goto L66
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5136, 8)))
	v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397392, 0, 8)))
	v323 = base.F64_convert_i64_u(v322)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 208, 8))) = base.F64_div(base.F64_mul(base.F64_convert_i64_u(v317), float64(1000)), v323)
	v332 = F_snprintf(m, v45+int32(896), int32(29), int32(8610290), v45+int32(208))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L17
	} else {
		goto L72
	}
L72:
	;
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5160, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 192, 8))) = base.F64_div(base.F64_mul(base.F64_convert_i64_u(v334), float64(1000)), v323)
	v346 = F_snprintf(m, v45+int32(864), int32(29), int32(8610290), v45+int32(192))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L17
	} else {
		goto L73
	}
L73:
	;
	v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(5112))), 0, 8)))
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5128, 8)))
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5144, 8)))
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5120, 8)))
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5152, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(176))), 0, 4))) = uint32(v356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(184))), 0, 4))) = v45 + int32(864)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(180))), 0, 4))) = v45 + int32(896)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 172, 4))) = uint32(v353)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 168, 4))) = uint32(v352)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 164, 4))) = uint32(v351)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 160, 4))) = uint32(v350)
	v375 = F_my_b_printf(m, v148, int32(8935889), v45+int32(160))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L17
	} else {
		goto L74
	}
L74:
	;
	if v375 != 0 {
		goto L8
	} else {
		goto L75
	}
L75:
	;
	goto L60
L76:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v439 != 0 {
		goto L88
	} else {
		goto L89
	}
L77:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10228, 4)))
	if v407 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10232, 4)))
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10240, 8)))
	v411 = v45 + int32(1008)
	v413 = F_longlong10_to_str(m, v409, v411, int32(-10))
	mBase = m.M
	goto L81
L79:
	;
	goto L80
L80:
	;
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10264, 8)))
	if v423 == int64(0) {
		goto L76
	} else {
		goto L84
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 152, 4))) = v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 144, 4))) = v407
	v420 = F_my_b_printf(m, v148, int32(8935312), v45+int32(144))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L17
	} else {
		goto L82
	}
L82:
	;
	if v420 != 0 {
		goto L8
	} else {
		goto L83
	}
L83:
	;
	goto L80
L84:
	;
	v427 = v45 + int32(1008)
	v429 = F_longlong10_to_str(m, v423, v427, int32(-10))
	mBase = m.M
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 128, 4))) = v427
	v434 = F_my_b_printf(m, v148, int32(8936178), v45+int32(128))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L17
	} else {
		goto L86
	}
L86:
	;
	if v434 != 0 {
		goto L8
	} else {
		goto L87
	}
L87:
	;
	goto L76
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 328, 4))) = int32(16437196)
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 12, 4)))
	v443 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 332, 1))) = uint8(v443)
	if v442 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	if v269&int64(2) == int64(0) {
		goto L97
	} else {
		goto L98
	}
L91:
	;
	v448 = v442 + int32(20)
	goto L93
L92:
	;
	v448 = v443
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 844, 4))) = v448
	F__ZNK13ErrConvDQName11lex_cstringEv(m, v45+int32(1048), v45+int32(328))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L17
	} else {
		goto L94
	}
L94:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1048, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4))) = v456
	v461 = F_my_b_printf(m, v148, int32(8935867), v45+int32(112))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L17
	} else {
		goto L95
	}
L95:
	;
	if v461 != 0 {
		goto L8
	} else {
		goto L96
	}
L96:
	;
	goto L90
L97:
	;
	if v269&int64(4) == int64(0) {
		goto L123
	} else {
		goto L124
	}
L98:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10220, 4)))
	if v464&int32(1598) == int32(0) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10228, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10232, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(104))), 0, 4))) = v473
	if v464&int32(8) != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v481 = int32(8498966)
	goto L102
L101:
	;
	v481 = int32(8544533)
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(108))), 0, 4))) = v481
	if v464&int32(4) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v489 = int32(8498966)
	goto L105
L104:
	;
	v489 = int32(8544533)
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(100))), 0, 4))) = v489
	if v464&int32(2) != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v497 = int32(8498966)
	goto L108
L107:
	;
	v497 = int32(8544533)
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(96))), 0, 4))) = v497
	if v470 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v501 = int32(8498966)
	goto L111
L110:
	;
	v501 = int32(8544533)
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 92, 4))) = v501
	if v469 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v505 = int32(8498966)
	goto L114
L113:
	;
	v505 = int32(8544533)
	goto L114
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4))) = v505
	if v464&int32(16) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v511 = int32(8498966)
	goto L117
L116:
	;
	v511 = int32(8544533)
	goto L117
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 84, 4))) = v511
	if v464&int32(32) != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v517 = int32(8498966)
	goto L120
L119:
	;
	v517 = int32(8544533)
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 80, 4))) = v517
	v522 = F_my_b_printf(m, v148, int32(8935710), v45+int32(80))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L17
	} else {
		goto L121
	}
L121:
	;
	if v522 != 0 {
		goto L8
	} else {
		goto L122
	}
L122:
	;
	goto L97
L123:
	;
	if v269&int64(16) == int64(0) {
		goto L189
	} else {
		goto L190
	}
L124:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 2352, 4)))
	if v532 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v535 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 344, 4))) = v535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 328, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 2))) = uint16(v535)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 336, 8))) = int64(549755813888)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 332, 4))) = v45 + int32(350)
	goto L127
L126:
	;
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))))
	if v888 == int32(1) {
		goto L180
	} else {
		goto L181
	}
L127:
	;
	v547 = v45 + int32(328)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 2352, 4)))
	v549 = m.G0
	v551 = v549 - int32(48)
	m.G0 = v551
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 36, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 44, 4))) = int32(0)
	v558 = v551 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 40, 4))) = v558
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4160, 1))))
	F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m, l1, v558, v563, int32(1))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v887 = int32(1)
	goto L126
L129:
	;
	v867 = int32(m.ExcTag)
	v868 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))))
	if v871 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 28, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4))) = int32(16837400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 24, 4))) = v551 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 20, 4))) = int32(18586424)
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 4160, 1))))
	v580 = v551 + int32(12)
	v582 = v551 + int32(36)
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 20, 4))) = v583
	v586 = F__ZN25select_result_text_buffer10append_rowER4ListI4ItemEb(m, v580, v582, int32(1))
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 4160, 1))))
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 4, 4)))
	if v590 != 0 {
		v618 = v590
		goto L134
	} else {
		goto L135
	}
L132:
	;
	m.G0 = v551 + int32(48)
	if v795 != 0 {
		goto L166
	} else {
		goto L167
	}
L133:
	;
	v629 = v551 + int32(12)
	v630 = m.G0
	v632 = v630 - int32(16)
	m.G0 = v632
	v636 = F__ZN6String6appendEPKcm(m, v547, int32(8952481), int32(2))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L129
	} else {
		goto L147
	}
L134:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 8, 4)))
	v624 = m.T0[v623].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v618, v548, v551+int32(12), v589, int32(1))
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L129
	} else {
		goto L146
	}
L135:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 8, 4)))
	if v591 != 0 {
		v618 = v591
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 16, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v592) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v608 = int32(1)
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 8, 4)))
	v614 = m.T0[v613].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v607, v548, v551+int32(12), v589, v608)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L129
	} else {
		goto L144
	}
L138:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4)))
	if v596 != 0 {
		v607 = v596
		goto L137
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v598 = int32(1)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 44, 4)))
	if base.Ui32(v599) < base.Ui32(int32(2)) {
		v795 = v598
		goto L132
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 40, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 4, 4)))
	if v603 == int32(0) {
		v795 = v598
		goto L132
	} else {
		goto L143
	}
L143:
	;
	v607 = v603
	goto L137
L144:
	;
	if v614 == int32(0) {
		goto L133
	} else {
		goto L145
	}
L145:
	;
	v795 = v608
	goto L132
L146:
	;
	goto L133
L147:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 8, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 4, 4)))
	if v639 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v643 = v638
	v658 = v639
	goto L151
L149:
	;
	goto L150
L150:
	;
	v789 = F__ZN6String6appendEPKcm(m, v547, int32(8952481), int32(2))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L129
	} else {
		goto L165
	}
L151:
	;
	v668 = F__ZN6String6appendEPKcm(m, v547, int32(8929036), int32(11))
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L129
	} else {
		goto L153
	}
L152:
	;
	goto L150
L153:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4)))
	if v670 <= int32(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v752 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 14, 1))) = uint8(v752)
	v757 = F__ZN6String6appendEPKcm(m, v547, v632+int32(14), int32(1))
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L129
	} else {
		goto L163
	}
L155:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	v674 = F_strlen(m, v673)
	mBase = m.M
	v675 = F__ZN6String6appendEPKcm(m, v547, v673, v674)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L129
	} else {
		goto L156
	}
L156:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4)))
	if v677 < int32(2) {
		goto L154
	} else {
		goto L157
	}
L157:
	;
	v683 = int32(1)
	v701 = v658 + int32(4)
	goto L158
L158:
	;
	v709 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 15, 1))) = uint8(v709)
	v714 = F__ZN6String6appendEPKcm(m, v547, v632+int32(15), int32(1))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L129
	} else {
		goto L160
	}
L159:
	;
	goto L154
L160:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 4)))
	v717 = F_strlen(m, v716)
	mBase = m.M
	v718 = F__ZN6String6appendEPKcm(m, v547, v716, v717)
	mBase = m.M
	v719 = m.ExcPending
	if v719 != 0 {
		goto L129
	} else {
		goto L161
	}
L161:
	;
	v723 = v683 + int32(1)
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4)))
	if v723 < v724 {
		v683 = v723
		v701 = v701 + int32(4)
		goto L158
	} else {
		goto L162
	}
L162:
	;
	goto L159
L163:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 4, 4)))
	if v760 != 0 {
		v643 = v759
		v658 = v760
		goto L151
	} else {
		goto L164
	}
L164:
	;
	goto L152
L165:
	;
	m.G0 = v632 + int32(16)
	v795 = int32(0)
	goto L132
L166:
	;
	F__ZN11Query_arena10free_itemsEv(m, l1+int32(12))
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L129
	} else {
		goto L171
	}
L167:
	;
	v826 = F__ZN13Binary_string10c_ptr_safeEv(m, v45+int32(332))
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L129
	} else {
		goto L168
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4))) = v826
	v832 = F_my_b_printf(m, v148, int32(8519084), v45-int32(-64))
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L129
	} else {
		goto L169
	}
L169:
	;
	if v832 == int32(0) {
		goto L166
	} else {
		goto L170
	}
L170:
	;
	v887 = int32(0)
	goto L126
L171:
	;
	goto L128
L172:
	;
	v874 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))) = uint8(v874)
	goto L175
L173:
	;
	goto L174
L174:
	;
	{
		m.ExcTag = uint32(v867)
		m.ExcVals[0] = uint64(v868)
		m.ExcPending = 1
	}
	goto L17
L175:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 332, 4)))
	F_my_free(m, v876)
	mBase = m.M
	v878 = m.ExcPending
	if v878 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	goto L174
L177:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L17
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	v891 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 348, 1))) = uint8(v891)
	goto L183
L181:
	;
	goto L182
L182:
	;
	if v887 == int32(0) {
		goto L8
	} else {
		goto L188
	}
L183:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 332, 4)))
	F_my_free(m, v893)
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	goto L182
L185:
	;
	m.ExcPending = 0
	m.G0 = v45
	F__ZSt9terminatev(m)
	mBase = m.M
	v901 = m.ExcPending
	if v901 != 0 {
		goto L17
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L188:
	;
	goto L123
L189:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v1024 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L190:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 552, 4)))
	if v935 == int32(0) {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2312, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 688, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 44, 4)))
	v943 = F_my_b_printf(m, v148, int32(8933967), int32(0))
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L17
	} else {
		goto L192
	}
L192:
	;
	if v940 == int32(0) {
		goto L189
	} else {
		goto L193
	}
L193:
	;
	if v938 == int32(0) {
		goto L189
	} else {
		goto L194
	}
L194:
	;
	v953 = int32(1)
	v954 = v940
	goto L195
L195:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 12, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976<<(uint(int32(3))%32))), 16786176, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 288, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 8, 4)))
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 272, 4)))
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4))) = v983
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 56, 4))) = v982
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 52, 4))) = v981
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4))) = v979
	v991 = F_my_b_printf(m, v148, int32(8935128), v45+int32(48))
	mBase = m.M
	v992 = m.ExcPending
	if v992 != 0 {
		goto L17
	} else {
		goto L197
	}
L196:
	;
	goto L189
L197:
	;
	if v980 == int32(0) {
		goto L189
	} else {
		goto L198
	}
L198:
	;
	if base.Ui32(v953) < base.Ui32(v938) {
		v953 = v953 + int32(1)
		v954 = v980
		goto L195
	} else {
		goto L199
	}
L199:
	;
	goto L196
L200:
	;
	v1071 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10016, 1))))
	if v1071 == int32(1) {
		goto L214
	} else {
		goto L215
	}
L201:
	;
	v1028 = l0 + int32(1528)
	v1031 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 1))))
	v1032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 1))))
	if v1032 == int32(0) {
		v1055 = v1031
		v1056 = v1032
		goto L203
	} else {
		goto L204
	}
L202:
	;
	if v1056-v1055 == int32(0) {
		goto L200
	} else {
		goto L210
	}
L203:
	;
	goto L202
L204:
	;
	if v1031 != v1032 {
		v1055 = v1031
		v1056 = v1032
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v1040 = v1024 + int32(1)
	v1041 = l0 + int32(1529)
	goto L206
L206:
	;
	v1044 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 1))))
	v1045 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 1))))
	if v1045 == int32(0) {
		v1055 = v1044
		v1056 = v1045
		goto L203
	} else {
		goto L208
	}
L207:
	;
	v1055 = v1044
	v1056 = v1045
	goto L203
L208:
	;
	v1048 = int32(1)
	if v1044 == v1045 {
		v1040 = v1040 + v1048
		v1041 = v1041 + v1048
		goto L206
	} else {
		goto L209
	}
L209:
	;
	goto L207
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = v1024
	v1064 = F_my_b_printf(m, v148, int32(8940347), v45+int32(32))
	mBase = m.M
	v1065 = m.ExcPending
	if v1065 != 0 {
		goto L17
	} else {
		goto L211
	}
L211:
	;
	if v1064 != 0 {
		goto L8
	} else {
		goto L212
	}
L212:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	v1067 = F___stpcpy(m, v1028, v1066)
	mBase = m.M
	goto L213
L213:
	;
	goto L200
L214:
	;
	v1075 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8802169, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 944, 1))) = uint8(v1075)
	base.Simd_p_fx664(m, v45)
	v1082 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10000, 8)))
	v1084 = v45 + int32(944)
	v1090 = m.G0
	v1092 = v1090 - int32(80)
	if int64(0) <= v1082 {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v1195 = v45 + int32(928)
	goto L216
L216:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10032, 4)))
	if v1196 == int32(0) {
		v1325 = v1195
		goto L238
	} else {
		goto L239
	}
L217:
	;
	v1195 = v1190
	goto L216
L218:
	;
	goto L217
L219:
	;
	v1111 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 64, 1))) = uint8(v1111)
	v1114 = v1092 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v1109) {
		goto L225
	} else {
		goto L226
	}
L220:
	;
	if v1082 != int64(0) {
		v1109 = v1082
		v1110 = v1084
		goto L219
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v1097 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 1))) = uint8(v1097)
	v1109 = int64(0) - v1082
	v1110 = v45 + int32(945)
	goto L219
L223:
	;
	v1105 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 2))) = uint16(v1105)
	v1190 = v45 + int32(945)
	goto L218
L224:
	;
	v1177 = v1110 - int32(1)
	v1178 = v1169
	goto L235
L225:
	;
	v1117 = v1109
	v1120 = v1114
	goto L228
L226:
	;
	v1138 = v1109
	v1141 = v1114
	goto L227
L227:
	;
	v1148 = base.I32_wrap_i64(v1138)
	v1149 = v1141
	goto L232
L228:
	;
	v1125 = v1120 - int32(1)
	v1127 = base.I64_div_u_s(v1117, int64(10))
	v1132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1117+v1127*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 1))) = uint8(v1132)
	if base.Ui64(int64(21474836479)) < base.Ui64(v1117) {
		v1117 = v1127
		v1120 = v1125
		goto L228
	} else {
		goto L230
	}
L229:
	;
	if base.Ui64(v1117) < base.Ui64(int64(10)) {
		v1169 = v1125
		goto L224
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	v1138 = v1127
	v1141 = v1125
	goto L227
L232:
	;
	v1154 = v1149 - int32(1)
	v1156 = base.I32_div_u_s(v1148, int32(10))
	v1162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1156*int32(246)+v1148)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))) = uint8(v1162)
	if base.Ui32(int32(9)) < base.Ui32(v1148) {
		v1148 = v1156
		v1149 = v1154
		goto L232
	} else {
		goto L234
	}
L233:
	;
	v1169 = v1154
	goto L224
L234:
	;
	goto L233
L235:
	;
	v1182 = int32(1)
	v1183 = v1177 + v1182
	v1184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 1))) = uint8(v1184)
	if v1184 != 0 {
		v1177 = v1183
		v1178 = v1178 + v1182
		goto L235
	} else {
		goto L237
	}
L236:
	;
	v1190 = v1183
	goto L218
L237:
	;
	goto L236
L238:
	;
	v1328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8801857, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 0, 8))) = v1328
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8801865, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 8, 4))) = v1331
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1040, 4)))
	v1335 = v1325 + int32(11)
	v1339 = m.G0
	v1341 = v1339 - int32(80)
	if v1333&int32(10) < int32(0) {
		goto L266
	} else {
		goto L267
	}
L239:
	;
	v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398201, 0, 1))))
	if v1200&int32(4) != 0 {
		v1325 = v1195
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8802178, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 8, 4))) = v1204
	v1207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8802170, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1195)), 0, 8))) = v1207
	v1210 = v1195 + int32(11)
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10020, 4)))
	if v1211 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1211)), 0, 8)))
	v1214 = v1212
	goto L243
L242:
	;
	v1214 = int64(0)
	goto L243
L243:
	;
	v1220 = m.G0
	v1222 = v1220 - int32(80)
	if int64(0) <= v1214 {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	v1325 = v1320
	goto L238
L245:
	;
	goto L244
L246:
	;
	v1241 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 64, 1))) = uint8(v1241)
	v1244 = v1222 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v1239) {
		goto L252
	} else {
		goto L253
	}
L247:
	;
	if v1214 != int64(0) {
		v1239 = v1214
		v1240 = v1210
		goto L246
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v1227 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 0, 1))) = uint8(v1227)
	v1239 = int64(0) - v1214
	v1240 = v1195 + int32(12)
	goto L246
L250:
	;
	v1235 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 0, 2))) = uint16(v1235)
	v1320 = v1195 + int32(12)
	goto L245
L251:
	;
	v1307 = v1240 - int32(1)
	v1308 = v1299
	goto L262
L252:
	;
	v1247 = v1239
	v1250 = v1244
	goto L255
L253:
	;
	v1268 = v1239
	v1271 = v1244
	goto L254
L254:
	;
	v1278 = base.I32_wrap_i64(v1268)
	v1279 = v1271
	goto L259
L255:
	;
	v1255 = v1250 - int32(1)
	v1257 = base.I64_div_u_s(v1247, int64(10))
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1247+v1257*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 1))) = uint8(v1262)
	if base.Ui64(int64(21474836479)) < base.Ui64(v1247) {
		v1247 = v1257
		v1250 = v1255
		goto L255
	} else {
		goto L257
	}
L256:
	;
	if base.Ui64(v1247) < base.Ui64(int64(10)) {
		v1299 = v1255
		goto L251
	} else {
		goto L258
	}
L257:
	;
	goto L256
L258:
	;
	v1268 = v1257
	v1271 = v1255
	goto L254
L259:
	;
	v1284 = v1279 - int32(1)
	v1286 = base.I32_div_u_s(v1278, int32(10))
	v1292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1286*int32(246)+v1278)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 0, 1))) = uint8(v1292)
	if base.Ui32(int32(9)) < base.Ui32(v1278) {
		v1278 = v1286
		v1279 = v1284
		goto L259
	} else {
		goto L261
	}
L260:
	;
	v1299 = v1284
	goto L251
L261:
	;
	goto L260
L262:
	;
	v1312 = int32(1)
	v1313 = v1307 + v1312
	v1314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 0, 1))) = uint8(v1314)
	if v1314 != 0 {
		v1307 = v1313
		v1308 = v1308 + v1312
		goto L262
	} else {
		goto L264
	}
L263:
	;
	v1320 = v1313
	goto L245
L264:
	;
	goto L263
L265:
	;
	if v1397 != v45+int32(928) {
		goto L278
	} else {
		goto L279
	}
L266:
	;
	v1345 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1335)), 0, 1))) = uint8(v1345)
	v1351 = int32(0) - v1333
	v1352 = v1325 + int32(12)
	goto L268
L267:
	;
	v1351 = v1333
	v1352 = v1335
	goto L268
L268:
	;
	v1353 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 64, 1))) = uint8(v1353)
	v1355 = int32(10)
	v1356 = base.I32_div_u_s(v1351, v1355)
	v1361 = v1356*int32(246) + v1351 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 63, 1))) = uint8(v1361)
	v1364 = v1341 + int32(63)
	if base.Ui32(v1355) <= base.Ui32(v1351) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1369 = v1356
	v1370 = v1364
	goto L272
L270:
	;
	v1387 = v1364
	goto L271
L271:
	;
	v1393 = v1352 - int32(1)
	v1394 = v1387
	goto L275
L272:
	;
	v1373 = v1370 - int32(1)
	v1375 = base.I32_div_u_s(v1369, int32(10))
	v1380 = v1375*int32(246) + v1369 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1373)), 0, 1))) = uint8(v1380)
	if base.Ui32(int32(9)) < base.Ui32(v1369) {
		v1369 = v1375
		v1370 = v1373
		goto L272
	} else {
		goto L274
	}
L273:
	;
	v1387 = v1373
	goto L271
L274:
	;
	goto L273
L275:
	;
	v1396 = int32(1)
	v1397 = v1393 + v1396
	v1398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 1))) = uint8(v1398)
	if v1398 != 0 {
		v1393 = v1397
		v1394 = v1394 + v1396
		goto L275
	} else {
		goto L277
	}
L276:
	;
	goto L265
L277:
	;
	goto L276
L278:
	;
	v1405 = int32(2619)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 2))) = uint16(v1405)
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	if base.Ui32(v1408+int32(4)) <= base.Ui32(v1407) {
		goto L282
	} else {
		goto L283
	}
L279:
	;
	goto L280
L280:
	;
	if l7 != 0 {
		goto L289
	} else {
		goto L290
	}
L281:
	;
	v1429 = F__ZL10my_b_writeP11st_io_cachePKhm(m, v148, v45+int32(928)|int32(1), v1397-v45-int32(927))
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		goto L17
	} else {
		goto L287
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1408)), 0, 4))) = int32(542393683)
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v1414 + int32(4)
	goto L281
L283:
	;
	goto L284
L284:
	;
	v1420 = F__my_b_write(m, v148, int32(8927012), int32(4))
	mBase = m.M
	v1421 = m.ExcPending
	if v1421 != 0 {
		goto L17
	} else {
		goto L285
	}
L285:
	;
	if v1420 != 0 {
		goto L8
	} else {
		goto L286
	}
L286:
	;
	goto L281
L287:
	;
	if v1429 != 0 {
		goto L8
	} else {
		goto L288
	}
L288:
	;
	goto L280
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = int32(0)
	v1435 = v45 + int32(928)
	v1439 = int32(16)
	v1443 = m.G0
	v1445 = v1443 - v1439
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 12, 4))) = v45 + v1439
	goto L293
L290:
	;
	goto L291
L291:
	;
	v1475 = F__ZL10my_b_writeP11st_io_cachePKhm(m, v148, l8, l9)
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L17
	} else {
		goto L304
	}
L292:
	;
	v1473 = F__ZL10my_b_writeP11st_io_cachePKhm(m, v148, v1435, v1448-(v45+int32(928)))
	mBase = m.M
	v1474 = m.ExcPending
	if v1474 != 0 {
		goto L17
	} else {
		goto L302
	}
L293:
	;
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 12, 4)))
	v1448 = v1435
	v1449 = int32(8929638)
	v1450 = v1447
	goto L296
L295:
	;
	v1468 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 1))) = uint8(v1468)
	goto L292
L296:
	;
	v1453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1449)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 1))) = uint8(v1453)
	if v1453 != 0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	goto L295
L298:
	;
	v1455 = int32(1)
	v1448 = v1448 + v1455
	v1449 = v1449 + v1455
	goto L296
L299:
	;
	goto L300
L300:
	;
	v1460 = v1450 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1445)), 12, 4))) = v1460
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 0, 4)))
	if v1462 != 0 {
		v1449 = v1462
		v1450 = v1460
		goto L296
	} else {
		goto L301
	}
L301:
	;
	goto L297
L302:
	;
	if v1473 != 0 {
		goto L8
	} else {
		goto L303
	}
L303:
	;
	goto L291
L304:
	;
	if v1475 != 0 {
		goto L8
	} else {
		goto L305
	}
L305:
	;
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	v1478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	if base.Ui32(v1478+int32(2)) <= base.Ui32(v1477) {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	v1493 = F_my_b_flush_io_cache(m, v148, int32(1))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L17
	} else {
		goto L312
	}
L307:
	;
	v1482 = int32(2619)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 0, 2))) = uint16(v1482)
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4))) = v1484 + int32(2)
	goto L306
L308:
	;
	goto L309
L309:
	;
	v1490 = F__my_b_write(m, v148, int32(8946904), int32(2))
	mBase = m.M
	v1491 = m.ExcPending
	if v1491 != 0 {
		goto L17
	} else {
		goto L310
	}
L310:
	;
	if v1490 != 0 {
		goto L8
	} else {
		goto L311
	}
L311:
	;
	goto L306
L312:
	;
	if v1493 == int32(0) {
		v1565 = v11
		goto L5
	} else {
		goto L313
	}
L313:
	;
	goto L8
L314:
	;
	v1525 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 761, 1))) = uint8(v1525)
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
	v1529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1528)), 60, 4)))
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 4, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 4)))
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1531)), 104, 4)))
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v1533
	v1535 = m.G1
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1535)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v1536
	F__Z15sql_print_errorPKcz(m, v1532, v45)
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		goto L17
	} else {
		goto L315
	}
L315:
	;
	v1565 = v1523
	goto L5
L316:
	;
	m.G0 = v29 + int32(528)
	return v1565
}
func F__ZN25Mrr_ordered_rndpos_reader8get_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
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
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	goto L1
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v9 + int32(16)
	return v131
L3:
	;
	goto L2
L4:
	;
	goto L7
L5:
	;
	goto L6
L6:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L31
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 20, 4)))
	v55 = F__ZN7handler10ha_rnd_posEPhS0_(m, v50, v52, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L19
	}
L9:
	;
	return int32(0)
L10:
	;
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v131 = int32(137)
	goto L3
L12:
	;
	goto L13
L13:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	if v34 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32) int32)(m, v41, v39, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L8
L17:
	;
	if v46 != 0 {
		goto L7
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	if v55 != 0 {
		v131 = v55
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v61
	v65 = v9 + int32(8)
	v67 = v9 + int32(12)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32) int32)(m, v57, v9, v65, v67)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L9
	} else {
		goto L23
	}
L22:
	;
	v131 = int32(0)
	goto L3
L23:
	;
	if v70 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	goto L25
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 536, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32) int32)(m, v78, v79, v81)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L9
	} else {
		goto L27
	}
L26:
	;
	goto L22
L27:
	;
	if v84 != 0 {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32) int32)(m, v88, v9, v65, v67)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L9
	} else {
		goto L29
	}
L29:
	;
	if v91 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v108 == v109 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	if v113 != int32(1) {
		v131 = v3
		goto L3
	} else {
		goto L35
	}
L35:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 28, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v119, v117, v121)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L36
	}
L36:
	;
	if v124 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v131 = v3
	goto L3
}
func F__ZN25Sj_materialization_picker13set_from_prevEP8POSITION(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 1))))
	if v3 == int32(1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v14 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v14)
			return
		}
	} else {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v14)
		return
	}
}
func F__ZN25Sj_materialization_picker9mark_usedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v2)
	return
}
func F__ZN25Table_function_json_table17start_nested_pathEP22Json_table_nested_path(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v3
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = l1 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = l1
	return
}
func F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 8))) = int64(0)
	if v9 != 0 {
		v13 = v9
	} else {
		v13 = int32(18485088)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v13
	v15 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v15)
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v21 = F_alloc_root(m, v19, int32(84))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v21 == int32(0) {
			m.G0 = v7 + int32(32)
			return v21
		} else {
			v40 = F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t(m, v21, l0, v7+int32(8), int32(18485088), v7+int32(4), int32(6), int32(255))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v42 = int32(m.ExcTag)
				v43 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v46 == int32(1) {
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v49)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v42)
							m.ExcVals[0] = uint64(v43)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v42)
						m.ExcVals[0] = uint64(v43)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v61 != int32(1) {
					m.G0 = v7 + int32(32)
					return v21
				} else {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 + int32(32)
						return v21
					}
				}
			}
		}
	}
}
func F__ZN26select_singlerow_subselect9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 97, 1))))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2516, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 968, 4)))
	v37 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(372))), 0, 4)))
	goto L12
L4:
	;
	v12 = int32(0)
	v13 = v9
	v15 = v10
	goto L7
L5:
	;
	goto L6
L6:
	;
	v28 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 97, 1))) = uint8(v28)
	return int32(0)
L7:
	;
	F__ZN24Item_singlerow_subselect5storeEjP4Item(m, v5, v12, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		v12 = v12 + int32(1)
		v13 = v22
		v15 = v23
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4058, 4)))
	F_my_message(m, int32(1242), v36, int32(base.Ui32(v42)>>(uint(int32(1))%32))&int32(2048))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	return int32(1)
}
func F__ZN27Field_iterator_natural_join13end_of_fieldsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	return base.B2i32(v2 == int32(0))
}
func F__ZN27Frame_range_current_row_top12pre_next_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(96))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		if v4 < int32(0) {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
			if v9 != int32(1) {
				v15 = int32(0)
			} else {
				v12 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v12)
				v15 = int32(1)
			}
		} else {
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v12)
			v15 = int32(1)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v15)
		return
	}
}
func F__ZN28Predicant_to_list_comparator17alloc_comparatorsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = l2 << (uint(int32(4)) % 32)
	v7 = F_alloc_root(m, v4, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
		} else {
			if v6 == int32(0) {
			} else {
				base.MemoryFill(m, v7, int32(0), v6)
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7
		return base.B2i32(v7 == int32(0))
	}
}
func F__ZN28QUICK_INDEX_INTERSECT_SELECT20add_keys_and_lengthsEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v32 int64
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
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
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v226 int32
	_ = v226
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v360 int64
	_ = v360
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v370 int64
	_ = v370
	var v375 int32
	_ = v375
	var v381 int64
	_ = v381
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(80)
	return
L2:
	;
	v173 = v170 + v168*int32(120)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 56, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 60, 4)))
	v176 = F__ZN6String6appendEPKcm(m, l1, v174, v175)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L7
	} else {
		goto L34
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v27 = v23 + v24*int32(120)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	v30 = F__ZN6String6appendEPKcm(m, l1, v28, v29)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
	v167 = v16
	v168 = v19
	v169 = v15
	v170 = v21
	goto L2
L7:
	;
	return
L8:
	;
	v32 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))))
	v38 = m.G0
	v40 = v38 - int32(80)
	if int64(0) <= v32 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v144 = F__ZN6String6appendEPKcm(m, l2, v10, v138-v10)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L7
	} else {
		goto L30
	}
L10:
	;
	goto L9
L11:
	;
	v59 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 1))) = uint8(v59)
	v62 = v40 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v32) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	if v32 != int64(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L12
L15:
	;
	v53 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v53)
	v138 = v10 + int32(1)
	goto L10
L16:
	;
	v125 = v10 - int32(1)
	v126 = v117
	goto L27
L17:
	;
	v65 = v32
	v68 = v62
	goto L20
L18:
	;
	v86 = v32
	v89 = v62
	goto L19
L19:
	;
	v96 = base.I32_wrap_i64(v86)
	v97 = v89
	goto L24
L20:
	;
	v73 = v68 - int32(1)
	v75 = base.I64_div_u_s(v65, int64(10))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v65+v75*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v80)
	if base.Ui64(int64(21474836479)) < base.Ui64(v65) {
		v65 = v75
		v68 = v73
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if base.Ui64(v65) < base.Ui64(int64(10)) {
		v117 = v73
		goto L16
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	v86 = v75
	v89 = v73
	goto L19
L24:
	;
	v102 = v97 - int32(1)
	v104 = base.I32_div_u_s(v96, int32(10))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v104*int32(246)+v96)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
	if base.Ui32(int32(9)) < base.Ui32(v96) {
		v96 = v104
		v97 = v102
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v117 = v102
	goto L16
L26:
	;
	goto L25
L27:
	;
	v130 = int32(1)
	v131 = v125 + v130
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))) = uint8(v132)
	if v132 != 0 {
		v125 = v131
		v126 = v126 + v130
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v138 = v131
	goto L10
L29:
	;
	goto L28
L30:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	if v147 == int32(0) {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 28, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 24, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 112, 4)))
	v153 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 79, 1))) = uint8(v153)
	v158 = F__ZN6String6appendEPKcm(m, l1, v10+int32(79), int32(1))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v160 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 79, 1))) = uint8(v160)
	v165 = F__ZN6String6appendEPKcm(m, l2, v10+int32(79), int32(1))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v167 = v147
	v168 = v150
	v169 = v146
	v170 = v152
	goto L2
L34:
	;
	v178 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 32, 4))))
	v184 = m.G0
	v186 = v184 - int32(80)
	if int64(0) <= v178 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v290 = F__ZN6String6appendEPKcm(m, l2, v10, v284-v10)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L7
	} else {
		goto L56
	}
L36:
	;
	goto L35
L37:
	;
	v205 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 64, 1))) = uint8(v205)
	v208 = v186 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v178) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	if v178 != int64(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L38
L41:
	;
	v199 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v199)
	v284 = v10 + int32(1)
	goto L36
L42:
	;
	v271 = v10 - int32(1)
	v272 = v263
	goto L53
L43:
	;
	v211 = v178
	v214 = v208
	goto L46
L44:
	;
	v232 = v178
	v235 = v208
	goto L45
L45:
	;
	v242 = base.I32_wrap_i64(v232)
	v243 = v235
	goto L50
L46:
	;
	v219 = v214 - int32(1)
	v221 = base.I64_div_u_s(v211, int64(10))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v211+v221*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))) = uint8(v226)
	if base.Ui64(int64(21474836479)) < base.Ui64(v211) {
		v211 = v221
		v214 = v219
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if base.Ui64(v211) < base.Ui64(int64(10)) {
		v263 = v219
		goto L42
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v232 = v221
	v235 = v219
	goto L45
L50:
	;
	v248 = v243 - int32(1)
	v250 = base.I32_div_u_s(v242, int32(10))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v250*int32(246)+v242)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
	if base.Ui32(int32(9)) < base.Ui32(v242) {
		v242 = v250
		v243 = v248
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v263 = v248
	goto L42
L52:
	;
	goto L51
L53:
	;
	v276 = int32(1)
	v277 = v271 + v276
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v278)
	if v278 != 0 {
		v271 = v277
		v272 = v272 + v276
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v284 = v277
	goto L36
L55:
	;
	goto L54
L56:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	if v293 == int32(0) {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	v296 = v293
	v301 = v292
	goto L58
L58:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 24, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 112, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 28, 4)))
	v306 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 79, 1))) = uint8(v306)
	v311 = F__ZN6String6appendEPKcm(m, l1, v10+int32(79), int32(1))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L7
	} else {
		goto L60
	}
L59:
	;
	goto L1
L60:
	;
	v313 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 79, 1))) = uint8(v313)
	v318 = F__ZN6String6appendEPKcm(m, l2, v10+int32(79), int32(1))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	v322 = v304 + v305*int32(120)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 56, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 60, 4)))
	v325 = F__ZN6String6appendEPKcm(m, l1, v323, v324)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L7
	} else {
		goto L62
	}
L62:
	;
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 32, 4))))
	v333 = m.G0
	v335 = v333 - int32(80)
	if int64(0) <= v327 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v439 = F__ZN6String6appendEPKcm(m, l2, v10, v433-v10)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L7
	} else {
		goto L84
	}
L64:
	;
	goto L63
L65:
	;
	v354 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 64, 1))) = uint8(v354)
	v357 = v335 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v327) {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	if v327 != int64(0) {
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L66
L69:
	;
	v348 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))) = uint16(v348)
	v433 = v10 + int32(1)
	goto L64
L70:
	;
	v420 = v10 - int32(1)
	v421 = v412
	goto L81
L71:
	;
	v360 = v327
	v363 = v357
	goto L74
L72:
	;
	v381 = v327
	v384 = v357
	goto L73
L73:
	;
	v391 = base.I32_wrap_i64(v381)
	v392 = v384
	goto L78
L74:
	;
	v368 = v363 - int32(1)
	v370 = base.I64_div_u_s(v360, int64(10))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v360+v370*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))) = uint8(v375)
	if base.Ui64(int64(21474836479)) < base.Ui64(v360) {
		v360 = v370
		v363 = v368
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if base.Ui64(v360) < base.Ui64(int64(10)) {
		v412 = v368
		goto L70
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v381 = v370
	v384 = v368
	goto L73
L78:
	;
	v397 = v392 - int32(1)
	v399 = base.I32_div_u_s(v391, int32(10))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v399*int32(246)+v391)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))) = uint8(v405)
	if base.Ui32(int32(9)) < base.Ui32(v391) {
		v391 = v399
		v392 = v397
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v412 = v397
	goto L70
L80:
	;
	goto L79
L81:
	;
	v425 = int32(1)
	v426 = v420 + v425
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 1))) = uint8(v427)
	if v427 != 0 {
		v420 = v426
		v421 = v421 + v425
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v433 = v426
	goto L64
L83:
	;
	goto L82
L84:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 4, 4)))
	if v442 != 0 {
		v296 = v442
		v301 = v441
		goto L58
	} else {
		goto L85
	}
L85:
	;
	goto L59
}
func F__ZN28Select_fetch_protocol_binary24send_result_set_metadataER4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1212, 4))) = l0 + int32(28)
	v11 = F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj(m, l0, l1, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1212, 4))) = v7
		return v11
	}
}
func F__ZN28Select_fetch_protocol_binary9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1212, 4))) = l0 + int32(28)
	v10 = F__ZN11select_send9send_dataER4ListI4ItemE(m, l0, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1212, 4))) = v6
		return v10
	}
}
func F__ZN29Create_func_release_all_locks14create_builderEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v110 int64
	_ = v110
	var v117 int64
	_ = v117
	var v122 int32
	_ = v122
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 108, 4))) = v10 | int32(64)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4058, 4))) = v15 & int32(-2049)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2320, 4)))
	if v19 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
	if v69 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	if v22 == int32(0) {
		v51 = v19
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 1))))
	v60 = v58 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 1))) = uint8(v60)
	goto L1
L4:
	;
	v26 = v14 + int32(120)
	if v22 == v26 {
		v51 = v19
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v28 = v19
	v30 = v22
	goto L6
L6:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 1))))
	v36 = int32(4)
	v37 = v35 | v36
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 1))) = uint8(v37)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 1))))
	v41 = v39 | v36
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 1))) = uint8(v41)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	goto L8
L7:
	;
	v51 = v44
	goto L3
L8:
	;
	if v44 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v47 == int32(0) {
		v51 = v44
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v47 != v26 {
		v28 = v44
		v30 = v47
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))))
	v72 = v70 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 1))) = uint8(v72)
	goto L14
L13:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v76 = F_alloc_root(m, v74, int32(128))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v76 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v86 = F__ZN4ItemC2EP3THD(m, v76, l1)
	mBase = m.M
	v87 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 8))) = v87
	v89 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 70, 2))) = uint16(v89)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16363304)
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))))
	v99 = v97 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))) = uint16(v99)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 8))) = v87
	v103 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 1))) = uint8(v103)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 96, 4))) = v89
	v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16413784)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 10, 1))) = uint8(v103)
	v117 = v110 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(int64(32))%64))) != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	return v76
L24:
	;
	v122 = int32(-1)
	goto L26
L25:
	;
	v122 = base.I32_wrap_i64(v117)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v122
	goto L23
}
func F__ZN29Frame_rows_current_row_bottom12pre_next_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = v4
	goto L3
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 900, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v5 = v14
	goto L3
}
func F__ZN29select_materialize_with_statsD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16843020)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9-int32(4))), 0, 4)))
	if v14 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v14 * int32(76)
	goto L4
L4:
	;
	v24 = v19 + v9
	v26 = v24 - int32(12)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v27 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v30)
	goto L9
L7:
	;
	goto L8
L8:
	;
	v44 = v19 - int32(76)
	if v44 != 0 {
		v19 = v44
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(28))), 0, 4)))
	F_my_free(m, v34)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L5
}
func F__ZN2ib4warnD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(4)
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v6+v8, l0+v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
		if v17 < int32(0) {
			v20 = v14
		} else {
			v20 = v6 + int32(4)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v20
		F__Z17sql_print_warningPKcz(m, int32(8517140), v6)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
			if v33 < int32(0) {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				if v37 == int32(0) {
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v41 == int32(0) {
					} else {
						v45 = F_malloc_usable_size(m, v37)
						mBase = m.M
						v48 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v45))
					}
				}
				F_dlfree(m, v37)
				mBase = m.M
			} else {
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51-int32(12))), 0, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v55)), 0, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16856140)
			v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
			if v62 < int32(0) {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v66 == int32(0) {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v70 == int32(0) {
					} else {
						v74 = F_malloc_usable_size(m, v66)
						mBase = m.M
						v77 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v74))
					}
				}
				F_dlfree(m, v66)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16855732)
			v83 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return int32(0)
			} else {
				v87 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					m.G0 = v6 + int32(16)
					return l0
				}
			}
		}
	}
}
func F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	v8 = base.B2i32(v6 < int32(0))
	if v6 < int32(0) {
		v9 = v5
	} else {
		v9 = l1
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v6 < int32(0) {
		v11 = v10
	} else {
		v11 = v6
	}
	v12 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v9, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
