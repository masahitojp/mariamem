package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(40))), 0, 4)))
	v11 = v9 + int32(12)
	v12 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 480, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 456, 4))) = v11
	v16 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v18 = l1 + int32(448)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 216, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l0, v11, v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v27 = F___pthread_mutex_unlock(m, int32(27468704))
		mBase = m.M
		if v22 != 0 {
			v34 = int32(1)
			v36 = l1 + int32(272)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
			if v38 != 0 {
				F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v36)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1208, 4))) = l1 + int32(1204)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1200, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 8))) = int64(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4))) = l1
					v55 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v55)
					v57 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v57)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v57)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
					return v34
				}
			} else {
				F__ZN17binlog_cache_data5resetEv(m, v36)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v53 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 1))) = uint8(v53)
					v55 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v55)
					v57 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v57)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v57)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
					return v34
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 220, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, l0, v11, v18)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = v32
				v36 = l1 + int32(272)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
				if v38 != 0 {
					F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v36)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1208, 4))) = l1 + int32(1204)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1200, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 8))) = int64(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4))) = l1
						v55 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v55)
						v57 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v57)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v57)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
						return v34
					}
				} else {
					F__ZN17binlog_cache_data5resetEv(m, v36)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 1))) = uint8(v53)
						v55 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1227, 1))) = uint8(v55)
						v57 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v57)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v57)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
						return v34
					}
				}
			}
		}
	}
}
func F__ZL25change_to_partiton_enginePP13st_plugin_int(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16842632, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v9
	v14 = F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi(m, v6+int32(8), int32(1))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8548105)
			F_my_error(m, int32(1290), int32(0), v6)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				m.G0 = v6 + int32(16)
				return v14 ^ int32(1)
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
				v33 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v33
					m.G0 = v6 + int32(16)
					return v14 ^ int32(1)
				}
			}
		}
	}
}
func F__ZL25find_unit_handler_for_lexP3THDP13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 784, 4)))
	if v11 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v69
L5:
	;
	v15 = v11
	goto L8
L6:
	;
	goto L7
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v40 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	if v17 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v34 != 0 {
		v15 = v34
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	if v20 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 812, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 272, 4)))
	if v28 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v31 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	if v31 != 0 {
		v69 = v31
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	goto L9
L19:
	;
	return int32(0)
L20:
	;
	goto L21
L21:
	;
	v46 = v40
	goto L22
L22:
	;
	v55 = v46 + int32(12)
	goto L24
L23:
	;
	return int32(0)
L24:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v57 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v62 != 0 {
		v46 = v62
		goto L22
	} else {
		goto L31
	}
L26:
	;
	v58 = F__ZL25find_unit_handler_for_lexP3THDP13st_select_lexP18st_select_lex_unit(m, l0, v57, l2)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L13
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	if v58 == int32(0) {
		v55 = v57
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v69 = v58
	goto L4
L31:
	;
	goto L23
}
func F__ZL25get_partition_id_list_colP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v79 int32
	_ = v79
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
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	v4 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v18 = v16 - int32(1)
	if v18 < v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v174
	return int32(0)
L2:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v150*int32(20))), 12, 4)))
	v174 = v158
	goto L1
L3:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v132 != int32(1) {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v22 == int32(0) {
		v150 = v4
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v33 = v18
	v34 = v4
	goto L6
L6:
	;
	v44 = int32(base.Ui32(v33+v34) >> (uint(int32(1)) % 32))
	v45 = v44 * v22
	v48 = v21 + v45*int32(20)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 88, 4)))
	v53 = v22 << (uint(int32(2)) % 32)
	v55 = v48
	v60 = v50
	goto L11
L7:
	;
	goto L3
L8:
	;
	if v114 <= v113 {
		v33 = v113
		v34 = v114
		goto L6
	} else {
		goto L31
	}
L9:
	;
	if v44 == int32(0) {
		goto L3
	} else {
		goto L30
	}
L10:
	;
	v113 = v33
	v114 = v44 + int32(1)
	goto L8
L11:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(16))), 0, 1))))
	if v68 != 0 {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	if v88 <= int32(0) {
		goto L9
	} else {
		goto L29
	}
L13:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	if v70 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(17))), 0, 1))))
	if v76 != 0 {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 102, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v76 = v71 & v72
	goto L14
L16:
	;
	goto L17
L17:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 506, 1))))
	v76 = v75
	goto L14
L18:
	;
	goto L12
L19:
	;
	v95 = int32(4)
	v98 = v53 - v95
	if v98 != 0 {
		v53 = v98
		v55 = v55 + int32(20)
		v60 = v60 + v95
		goto L11
	} else {
		goto L28
	}
L20:
	;
	if v79&int32(1) != 0 {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v79&int32(1) != 0 {
		goto L10
	} else {
		goto L24
	}
L23:
	;
	goto L9
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 268, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32, int32) int32)(m, v69, v84, v85)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(0)
L26:
	;
	if v88 != 0 {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	goto L19
L28:
	;
	v150 = v45
	goto L2
L29:
	;
	goto L10
L30:
	;
	v113 = v44 - int32(1)
	v114 = v34
	goto L8
L31:
	;
	goto L7
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	return int32(160)
L33:
	;
	goto L34
L34:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v174 = v139
	goto L1
}
func F__ZL25innodb_doublewrite_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v6 == int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v10 = int32(27586712)
		v11 = F___pthread_mutex_lock(m, v10)
		mBase = m.M
		v12 = int32(27586844)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586844, 0, 4))) = v9
		v14 = F___pthread_mutex_unlock(m, v10)
		mBase = m.M
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739440, 0, 1))))
		v18 = int32(0)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586844, 0, 4)))
		v24 = base.B2i32(v17 == v18) & base.B2i32(base.Ui32(v21) < base.Ui32(int32(2)))
		base.AtomicStore32_8(m, int32(18739442), v18, v24)
	} else {
	}
	return
}
func F__ZL25long_unique_fields_differP6st_keyPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
	v16 = v8 + v13*int32(-28)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	v20 = l1 - v19
	v23 = v16
	goto L2
L1:
	;
	return v91
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v29 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v91 = int32(0)
	goto L1
L4:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(20))), 0, 2))))
	if v49&int32(1026) != int32(1024) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 506, 1))))
	if v33 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v38 = int32(1)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 102, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v39&v40 != 0 {
		v91 = v38
		goto L1
	} else {
		goto L9
	}
L8:
	;
	return int32(1)
L9:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v20)), 0, 1))))
	if v39&v43 != 0 {
		v91 = v38
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L4
L11:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if base.Ui32(v23) < base.Ui32(v82) {
		v23 = v23 + int32(28)
		goto L2
	} else {
		goto L20
	}
L12:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 276, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32) int32)(m, v28, v20)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L18
	}
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(12))), 0, 4)))
	if v56 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 264, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, v59, v20+v59, v56)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v63 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	return int32(1)
L18:
	;
	if v74 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	return int32(1)
L20:
	;
	goto L3
}
func F__ZL25scheduler_wait_lock_beginv(m *base.Module) {
	var v4 int32
	_ = v4
	F_thd_wait_begin(m, int32(0), int32(6))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
