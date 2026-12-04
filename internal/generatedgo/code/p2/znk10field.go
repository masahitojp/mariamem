package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Field_blob10cmp_prefixEPKhS1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v10)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v10)), 0, 4)))
	switch v10 - int32(1) {
	case 0:
		v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v39 = v17
		v40 = v18
	case 1:
		v19 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v39 = v19
		v40 = v20
	case 2:
		v21 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v22 = int32(2)
		v24 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v22)), 0, 1))))
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v22)), 0, 1))))
		v39 = v21 | v24<<(uint(int64(16))%64)
		v40 = v28 | v31<<(uint(int32(16))%32)
	case 3:
		v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v37 = v35
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v39 = v37
		v40 = v38
	default:
		v39 = int64(0)
		v40 = int32(0)
	case 7:
		v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v37 = v36
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v39 = v37
		v40 = v38
	}
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 108, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v41, v14, v40, v12, base.I32_wrap_i64(v39), l3, int32(0))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		return int32(0)
	} else {
		return v46
	}
}
func F__ZNK10Field_blob27update_data_type_statisticsEP20Data_type_statistics(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v3 + int32(1)
	return
}
func F__ZNK10Field_enum16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 236, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 244, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v27)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v13)
						v30 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v30)
						v34 = v17 + v21<<(uint(int32(8))%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v34)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(8589934592)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v25
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39
						return
					}
				}
			}
		}
	}
}
func F__ZNK10Field_enum24can_optimize_keypart_refEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v35 int32
	_ = v35
	v4 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			switch v13 {
			case 0:
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 444, 4)))
				v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 888, 4)))
					v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v17 == v21 {
							v35 = v4
							return v35
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4)))
							v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v17, v21)
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								if v28 != 0 {
									v30 = int32(0)
								} else {
									v30 = int32(2)
								}
								return v30
							}
						}
					}
				}
			case 1, 2, 4:
				v35 = v4
				return v35
			default:
				v35 = int32(1)
				return v35
			}
		}
	}
}
func F__ZNK10Field_enum4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v4 != 0 {
		base.MemoryCopy(m, l1, l2, v4)
	} else {
	}
	return v4 + l1
}
func F__ZNK10Field_enum6eq_defEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	v3 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 244, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v84
L2:
	;
	return int32(0)
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 244, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if v10 != v16 {
		v84 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 444, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	if v21 != v25 {
		v84 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 152, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v30 != v34 {
		v84 = v3
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v38 != v40 {
		v84 = v3
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v38 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L15
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v48 = int32(0)
	v53 = v3
	goto L16
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v48)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v48)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v48)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v48)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 108, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v46, v57, v60, v63, v66, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L2
	} else {
		goto L18
	}
L17:
	;
	v84 = v73
	goto L1
L18:
	;
	v73 = base.B2i32(v70 == int32(0))
	if v70 != 0 {
		v84 = v73
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v77 = v53 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if base.Ui32(v77) < base.Ui32(v78) {
		v48 = v48 + int32(4)
		v53 = v77
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
}
func F__ZNK10Field_enum8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(288)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(1095216660735)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v3)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
	goto L2
L1:
	;
	m.G0 = v10 + int32(288)
	return
L2:
	;
	v27 = F__ZN6String6appendEPKcm(m, l1, int32(8897337), int32(5))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v101 = int32(m.ExcTag)
	v102 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v105 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v35 = v31
	v36 = v30
	v37 = v3
	goto L6
L6:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v39 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v42 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v42)
	v47 = F__ZN6String6appendEPKcm(m, l1, v10+int32(4), int32(1))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	if v37 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v49 != int32(1) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v52)
	goto L13
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	goto L1
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v65 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v65)
	v70 = F__ZN6String6appendEPKcm(m, l1, v10+int32(4), int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	v73 = v39
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 444, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L22
	}
L21:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v73 = v72
	goto L20
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v82 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v10+int32(8), v73, v74, v77, v79, v10+int32(4))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l1, v84, v85, int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v89 = int32(4)
	v35 = v35 + v89
	v36 = v36 + v89
	v37 = int32(1)
	goto L6
L25:
	;
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v108)
	goto L28
L26:
	;
	goto L27
L27:
	;
	{
		m.ExcTag = uint32(v101)
		m.ExcVals[0] = uint64(v102)
		m.ExcPending = 1
	}
	goto L32
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	return
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK10Field_geom13get_key_imageEPhjPKhN5Field9imagetypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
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
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v186 int32
	_ = v186
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l4 == int32(1) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v14)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v16
		switch v14 - int32(1) {
		case 0:
			v21 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
			v39 = base.I32_wrap_i64(v21)
		case 1:
			v23 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			v39 = base.I32_wrap_i64(v23)
		case 2:
			v25 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(2))), 0, 1))))
			v39 = base.I32_wrap_i64(v25 | v28<<(uint(int64(16))%64))
		case 3:
			v33 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
			v39 = base.I32_wrap_i64(v33)
		default:
			v36 = int64(0)
			v39 = base.I32_wrap_i64(v36)
		case 7:
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			v36 = v35
			v39 = base.I32_wrap_i64(v36)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v39
		v41 = m.G0
		v43 = v41 + int32(-64)
		m.G0 = v43
		v45, v45__h = 0xffefffffffffffff, 0xffefffffffffffff
		base.Simd_p_v128_store(m, v43, int32(40), v45, v45__h)
		v48, v48__h = 0x7fefffffffffffff, 0x7fefffffffffffff
		base.Simd_p_v128_store(m, v43, int32(24), v48, v48__h)
		v52 = v10 + int32(8)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
		if base.Ui32(v53) <= base.Ui32(int32(3)) {
			v56, v56__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l1, int32(16), v56, v56__h)
			base.Simd_p_v128_store(m, l1, int32(0), v56, v56__h)
			m.G0 = v43 - int32(-64)
			v186 = int32(32)
			m.G0 = v10 + int32(16)
			return v186
		} else {
			if base.Ui32(v53) < base.Ui32(int32(9)) {
				v101, v101__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(16), v101, v101__h)
				base.Simd_p_v128_store(m, l1, int32(0), v101, v101__h)
				m.G0 = v43 - int32(-64)
				v186 = int32(32)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 5, 4)))
				if base.Ui32(v65-int32(8)) < base.Ui32(int32(-7)) {
					v101, v101__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l1, int32(16), v101, v101__h)
					base.Simd_p_v128_store(m, l1, int32(0), v101, v101__h)
					m.G0 = v43 - int32(-64)
					v186 = int32(32)
					m.G0 = v10 + int32(16)
					return v186
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(int32(2))%32))), 18561200, 4)))
					if v72 == int32(0) {
						v101, v101__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l1, int32(16), v101, v101__h)
						base.Simd_p_v128_store(m, l1, int32(0), v101, v101__h)
						m.G0 = v43 - int32(-64)
						v186 = int32(32)
						m.G0 = v10 + int32(16)
						return v186
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
						v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v41+int32(-52))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							if v78 == int32(0) {
								v101, v101__h = 0x0, 0x0
								base.Simd_p_v128_store(m, l1, int32(16), v101, v101__h)
								base.Simd_p_v128_store(m, l1, int32(0), v101, v101__h)
								m.G0 = v43 - int32(-64)
								v186 = int32(32)
								m.G0 = v10 + int32(16)
								return v186
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v64 + v53
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v64 + int32(9)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 40, 4)))
								v95 = m.T0[v94].(func(*base.Module, int32, int32, int32) int32)(m, v78, v41+int32(-40), v41+int32(-4))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									if v95 == int32(0) {
										v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v107
										v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 40, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v109
										v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v111
										v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v113
									} else {
										v101, v101__h = 0x0, 0x0
										base.Simd_p_v128_store(m, l1, int32(16), v101, v101__h)
										base.Simd_p_v128_store(m, l1, int32(0), v101, v101__h)
									}
									m.G0 = v43 - int32(-64)
									v186 = int32(32)
									m.G0 = v10 + int32(16)
									return v186
								}
							}
						}
					}
				}
			}
		}
	} else {
		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		switch v121 - int32(1) {
		case 0:
			v127 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
			v138 = v127
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v141 = int32(0)
			v142 = base.I32_wrap_i64(v138)
			if v142 == v141 {
				v157 = v140
				v159 = v141
				if base.Ui32(l2) <= base.Ui32(v159) {
					v170 = l2
				} else {
					v161 = l2 - v159
					if v161 == int32(0) {
						v170 = v159
					} else {
						base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
						v170 = v159
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
				if v170 == int32(0) {
				} else {
					if v170 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v157, v170)
					}
				}
				v186 = v170 + int32(2)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
				v148 = base.I32_div_u_s(l2, v147)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
				v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, v140, v142+v140, v148)
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v151) < base.Ui32(v142) {
						v154 = v151
					} else {
						v154 = v142
					}
					v157 = v140
					v159 = v154
					if base.Ui32(l2) <= base.Ui32(v159) {
						v170 = l2
					} else {
						v161 = l2 - v159
						if v161 == int32(0) {
							v170 = v159
						} else {
							base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
							v170 = v159
						}
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
					if v170 == int32(0) {
					} else {
						if v170 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+int32(2), v157, v170)
						}
					}
					v186 = v170 + int32(2)
					m.G0 = v10 + int32(16)
					return v186
				}
			}
		case 1:
			v128 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			v138 = v128
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v141 = int32(0)
			v142 = base.I32_wrap_i64(v138)
			if v142 == v141 {
				v157 = v140
				v159 = v141
				if base.Ui32(l2) <= base.Ui32(v159) {
					v170 = l2
				} else {
					v161 = l2 - v159
					if v161 == int32(0) {
						v170 = v159
					} else {
						base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
						v170 = v159
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
				if v170 == int32(0) {
				} else {
					if v170 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v157, v170)
					}
				}
				v186 = v170 + int32(2)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
				v148 = base.I32_div_u_s(l2, v147)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
				v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, v140, v142+v140, v148)
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v151) < base.Ui32(v142) {
						v154 = v151
					} else {
						v154 = v142
					}
					v157 = v140
					v159 = v154
					if base.Ui32(l2) <= base.Ui32(v159) {
						v170 = l2
					} else {
						v161 = l2 - v159
						if v161 == int32(0) {
							v170 = v159
						} else {
							base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
							v170 = v159
						}
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
					if v170 == int32(0) {
					} else {
						if v170 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+int32(2), v157, v170)
						}
					}
					v186 = v170 + int32(2)
					m.G0 = v10 + int32(16)
					return v186
				}
			}
		case 2:
			v129 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			v132 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(2))), 0, 1))))
			v138 = v129 | v132<<(uint(int64(16))%64)
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v141 = int32(0)
			v142 = base.I32_wrap_i64(v138)
			if v142 == v141 {
				v157 = v140
				v159 = v141
				if base.Ui32(l2) <= base.Ui32(v159) {
					v170 = l2
				} else {
					v161 = l2 - v159
					if v161 == int32(0) {
						v170 = v159
					} else {
						base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
						v170 = v159
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
				if v170 == int32(0) {
				} else {
					if v170 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v157, v170)
					}
				}
				v186 = v170 + int32(2)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
				v148 = base.I32_div_u_s(l2, v147)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
				v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, v140, v142+v140, v148)
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v151) < base.Ui32(v142) {
						v154 = v151
					} else {
						v154 = v142
					}
					v157 = v140
					v159 = v154
					if base.Ui32(l2) <= base.Ui32(v159) {
						v170 = l2
					} else {
						v161 = l2 - v159
						if v161 == int32(0) {
							v170 = v159
						} else {
							base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
							v170 = v159
						}
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
					if v170 == int32(0) {
					} else {
						if v170 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+int32(2), v157, v170)
						}
					}
					v186 = v170 + int32(2)
					m.G0 = v10 + int32(16)
					return v186
				}
			}
		case 3:
			v136 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
			v138 = v136
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v141 = int32(0)
			v142 = base.I32_wrap_i64(v138)
			if v142 == v141 {
				v157 = v140
				v159 = v141
				if base.Ui32(l2) <= base.Ui32(v159) {
					v170 = l2
				} else {
					v161 = l2 - v159
					if v161 == int32(0) {
						v170 = v159
					} else {
						base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
						v170 = v159
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
				if v170 == int32(0) {
				} else {
					if v170 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v157, v170)
					}
				}
				v186 = v170 + int32(2)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
				v148 = base.I32_div_u_s(l2, v147)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
				v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, v140, v142+v140, v148)
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v151) < base.Ui32(v142) {
						v154 = v151
					} else {
						v154 = v142
					}
					v157 = v140
					v159 = v154
					if base.Ui32(l2) <= base.Ui32(v159) {
						v170 = l2
					} else {
						v161 = l2 - v159
						if v161 == int32(0) {
							v170 = v159
						} else {
							base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
							v170 = v159
						}
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
					if v170 == int32(0) {
					} else {
						if v170 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+int32(2), v157, v170)
						}
					}
					v186 = v170 + int32(2)
					m.G0 = v10 + int32(16)
					return v186
				}
			}
		default:
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v157 = v125
			v159 = int32(0)
			if base.Ui32(l2) <= base.Ui32(v159) {
				v170 = l2
			} else {
				v161 = l2 - v159
				if v161 == int32(0) {
					v170 = v159
				} else {
					base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
					v170 = v159
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
			if v170 == int32(0) {
			} else {
				if v170 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v157, v170)
				}
			}
			v186 = v170 + int32(2)
			m.G0 = v10 + int32(16)
			return v186
		case 7:
			v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			v138 = v137
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v121)), 0, 4)))
			v141 = int32(0)
			v142 = base.I32_wrap_i64(v138)
			if v142 == v141 {
				v157 = v140
				v159 = v141
				if base.Ui32(l2) <= base.Ui32(v159) {
					v170 = l2
				} else {
					v161 = l2 - v159
					if v161 == int32(0) {
						v170 = v159
					} else {
						base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
						v170 = v159
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
				if v170 == int32(0) {
				} else {
					if v170 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v157, v170)
					}
				}
				v186 = v170 + int32(2)
				m.G0 = v10 + int32(16)
				return v186
			} else {
				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
				v148 = base.I32_div_u_s(l2, v147)
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4)))
				v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
				v151 = m.T0[v150].(func(*base.Module, int32, int32, int32, int32) int32)(m, v145, v140, v142+v140, v148)
				mBase = m.M
				v152 = m.ExcPending
				if v152 != 0 {
					return int32(0)
				} else {
					if base.Ui32(v151) < base.Ui32(v142) {
						v154 = v151
					} else {
						v154 = v142
					}
					v157 = v140
					v159 = v154
					if base.Ui32(l2) <= base.Ui32(v159) {
						v170 = l2
					} else {
						v161 = l2 - v159
						if v161 == int32(0) {
							v170 = v159
						} else {
							base.MemoryFill(m, l1+v159+int32(2), int32(0), v161)
							v170 = v159
						}
					}
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v170)
					if v170 == int32(0) {
					} else {
						if v170 == int32(0) {
						} else {
							base.MemoryCopy(m, l1+int32(2), v157, v170)
						}
					}
					v186 = v170 + int32(2)
					m.G0 = v10 + int32(16)
					return v186
				}
			}
		}
	}
}
func F__ZNK10Field_geom21type_extra_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	return
}
func F__ZNK10Field_geom8is_equalERK17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v5 == v6 {
		v37 = int32(1)
		return v37
	} else {
		v8 = int32(0)
		if v5 == v8 {
			v37 = v8
			return v37
		} else {
			v14 = F___dynamic_cast(m, v5, int32(16952276), int32(17002368), int32(0))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v14 == int32(0) {
					v37 = v8
					return v37
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 764, 4)))
					v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v14)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v23 == int32(0) {
							v37 = int32(1)
							return v37
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 764, 4)))
							v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v14)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 764, 4)))
								v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v6)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									v37 = base.B2i32(v29 == v33)
									return v37
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK10Field_null8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
	var v6 int32
	_ = v6
	F__ZN6String9set_asciiEPKcm(m, l1, int32(8575189), int32(4))
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK10Field_time18rpl_conv_type_fromERK11Conv_sourcePK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v13 int32
	_ = v13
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
	var v23 int32
	_ = v23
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	var v59 int32
	_ = v59
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 248, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v13 == v20 {
				v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
				if v23 == int32(0) {
					v59 = int32(0)
					m.G0 = v9 + int32(16)
					return v59
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
					v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 4)))
					v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v23, l2, v30, v9+int32(12))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v35 == int32(0) {
							v59 = int32(4)
						} else {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							if v41 < int32(0) {
								v44 = int32(2)
							} else {
								v44 = int32(3)
							}
							if v41 != 0 {
								v46 = v44
							} else {
								v46 = int32(0)
							}
							v59 = v46
						}
						m.G0 = v9 + int32(16)
						return v59
					}
				}
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 304, 4)))
				v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
					if v49 != v51 {
						v59 = int32(4)
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v53 != int32(18769980) {
							v59 = int32(4)
						} else {
							v59 = int32(1)
						}
					}
					m.G0 = v9 + int32(16)
					return v59
				}
			}
		}
	}
}
func F__ZNK10Field_tiny12type_handlerEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v4&int32(32) != 0 {
		v7 = int32(18769764)
	} else {
		v7 = int32(18769692)
	}
	return v7
}
