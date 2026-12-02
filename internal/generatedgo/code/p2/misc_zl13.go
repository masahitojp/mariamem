package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL13emb_read_rowsP8st_mysqlP14st_mysql_fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4))) = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 548, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v10
	goto L6
L2:
	;
	goto L3
L3:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = int32(0)
	return v6
L4:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 611, 2))) = uint16(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 607, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v46
	F_my_free(m, v6)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	goto L4
L6:
	;
	v18 = l0 + int32(95)
	v19 = v9 + int32(32)
	v20 = int32(511)
	goto L9
L8:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v36)
	goto L5
L9:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v22)
	if v22 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v26 = int32(1)
	v27 = v18 + v26
	v31 = v20 - v26
	if v31 != 0 {
		v18 = v27
		v19 = v19 + v26
		v20 = v31
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	return int32(0)
}
func F__ZL13fix_read_onlyP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v6) {
		v11 = v6 - int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v11
		v13 = v11
	} else {
		v13 = v6
	}
	if v13 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4))) = v13
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
		if v13 == v17 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4))) = v13
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
			if v19 != 0 {
				v27 = int32(0)
				F_my_error(m, int32(1192), v27, v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v57 = int32(1)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v61
					return v57
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
				if v20&int32(1) != 0 {
					v27 = int32(0)
					F_my_error(m, int32(1192), v27, v27)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v57 = int32(1)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v61
						return v57
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10352, 4)))
					if v23 == int32(5) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9940, 4)))
						if v34 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4))) = v13
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v17
							v38 = F___pthread_mutex_unlock(m, int32(27404240))
							mBase = m.M
							v41 = l1 + int32(9940)
							v42 = F__ZN16Global_read_lock21lock_global_read_lockEP3THD(m, v41, l1)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								if v42 == int32(0) {
									v46 = F__ZN16Global_read_lock34make_global_read_lock_block_commitEP3THD(m, v41, l1)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										if v46 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4))) = v13
										} else {
										}
										F__ZN16Global_read_lock23unlock_global_read_lockEP3THD(m, v41, l1)
										mBase = m.M
										v53 = m.ExcPending
										if v53 != 0 {
											return int32(0)
										} else {
											v54 = v46
											v56 = F___pthread_mutex_lock(m, int32(27404240))
											mBase = m.M
											v57 = v54
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v61
											return v57
										}
									}
								} else {
									v54 = int32(1)
									v56 = F___pthread_mutex_lock(m, int32(27404240))
									mBase = m.M
									v57 = v54
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v61
									return v57
								}
							}
						}
					} else {
						v27 = int32(0)
						F_my_error(m, int32(1192), v27, v27)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v57 = int32(1)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395728, 0, 4))) = v61
							return v57
						}
					}
				}
			}
		}
	}
}
func F__ZL13join_read_keyP13st_join_table(m *base.Module, l0 int32) int32 {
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
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 368, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref(m, v3, l0, v4, l0+int32(560))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZL13rr_index_descP11READ_RECORD(m *base.Module, l0 int32) int32 {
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
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v6 = F__ZN7handler13ha_index_prevEPh(m, v4, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			return int32(0)
		} else {
			v14 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v6)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return v14
			}
		}
	}
}
