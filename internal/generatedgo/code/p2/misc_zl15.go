package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL15add_plugin_funcP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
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
	v6 = m.G0
	v8 = v6 - int32(208)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485528, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485424), v11, v12, v8, int32(192))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v22 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v8)), 0, 1))) = uint8(v22)
		v24 = F_strlen(m, v8)
		mBase = m.M
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4)))
		if v27 != 0 {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 288, 4)))
			base.MemoryCopy(m, v28, v29, v27)
		} else {
		}
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
		if v33 != 0 {
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 102, 1))))
			v38 = v34 & (v35 ^ int32(-1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v38)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 116, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v42 = v41
		} else {
			v42 = v32
		}
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
		v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, v8, v24, v44)
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
			v50 = F__Z25schema_table_store_recordP3THDP5TABLE(m, v49, v25)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(208)
				return v50
			}
		}
	}
}
func F__ZL15buf_dump_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = l2
	v12 = F_vsnprintf(m, int32(27736280), int32(4128), l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		if l0&int32(1) == int32(0) {
			v19 = v7 + int32(12)
			base.MemoryFill(m, v19, int32(0), int32(140))
			v25 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v19)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(27736280)
				v31 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v25, v7+int32(156))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					v33 = int32(m.ExcTag)
					v34 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib4infoD2Ev(m, v25)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
					} else {
						{
							m.ExcTag = uint32(v33)
							m.ExcVals[0] = uint64(v34)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN2ib4infoD2Ev(m, v25)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						m.G0 = v7 + int32(160)
						return
					}
				}
			}
		} else {
			v41 = v7 + int32(12)
			base.MemoryFill(m, v41, int32(0), int32(140))
			v47 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(27736280)
				v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v7+int32(156))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v55 = int32(m.ExcTag)
					v56 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib5errorD2Ev(m, v47)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
					} else {
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN2ib5errorD2Ev(m, v47)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return
					} else {
						m.G0 = v7 + int32(160)
						return
					}
				}
			}
		}
	}
}
func F__ZL15check_read_onlyP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v4 != 0 {
		v13 = int32(0)
		F_my_error(m, int32(1192), v13, v13)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v20 = int32(1)
			return v20
		}
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v5&int32(1) != 0 {
			v13 = int32(0)
			F_my_error(m, int32(1192), v13, v13)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v20 = int32(1)
				return v20
			}
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10352, 4)))
			if v9 == int32(5) {
				v20 = int32(0)
				return v20
			} else {
				v13 = int32(0)
				F_my_error(m, int32(1192), v13, v13)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v20 = int32(1)
					return v20
				}
			}
		}
	}
}
func F__ZL15create_func_sumP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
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
	var v40 int64
	_ = v40
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v73 int32
	_ = v73
	v4 = int32(0)
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != int32(18557948) {
			v73 = v4
			return v73
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
			v20 = F_alloc_root(m, v18, int32(344))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v20 == int32(0) {
					v73 = v4
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v33 = F__ZN4ItemC2EP3THD(m, v20, v32)
					mBase = m.M
					v34 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4))) = v34
					v36 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = v36
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 1))) = uint8(v34)
					v40 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 8))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4))) = v31
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 120, 8))) = v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 84, 4))) = v33 + int32(88)
					v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))))
					v52 = v50 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 68, 2))) = uint16(v52)
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 70, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = int32(18522012)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 70, 2))) = uint16(v54)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 144, 4))) = v36
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4))) = v33 + int32(150)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 128, 4))) = v30
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16703960)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 148, 2))) = uint16(v36)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 136, 8))) = int64(824633720832)
					v73 = v33
				}
				return v73
			}
		}
	}
}
func F__ZL15fts_query_cacheP11fts_query_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 340, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v19 = F___pthread_mutex_lock(m, v18)
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 4)))
	if v27 == v3 {
		v44 = v3
		goto L3
	} else {
		goto L4
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824984), int32(8704886), int32(984))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L18
	} else {
		goto L39
	}
L2:
	;
	if v44 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	goto L2
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v32 = v31
	v35 = v27
	goto L5
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v20 != v37 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v44 = v32
	goto L3
L7:
	;
	v41 = v35 - int32(1)
	if v41 != 0 {
		v32 = v32 + v30
		v35 = v41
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
	v44 = v3
	goto L3
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v48 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760918), int32(8704886), int32(1335))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L18
	} else {
		goto L38
	}
L14:
	;
	v131 = F___pthread_mutex_unlock(m, v18)
	mBase = m.M
	m.G0 = v13 + int32(16)
	return
L15:
	;
	v60 = F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t(m, v44, l1)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L18
	} else {
		goto L20
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	switch v51 - int32(16) {
	case 0, 16:
		goto L15
	default:
		goto L17
	}
L17:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	F__ZL23fts_cache_find_wildcardP11fts_query_tPK17fts_index_cache_tPK12fts_string_t(m, l0, v44, v54, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return
L19:
	;
	goto L14
L20:
	;
	if v60 == int32(0) {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v65 = v60 + int32(8)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v66 == int32(0) {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v72 = v69
	v73 = v66
	v76 = v3
	goto L23
L23:
	;
	if v72 != 0 {
		goto L14
	} else {
		goto L25
	}
L24:
	;
	goto L14
L25:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	v83 = v80 + v81*v76
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v84 != int32(2) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v119 = v76 + int32(1)
	if base.Ui32(v119) < base.Ui32(v116) {
		v72 = v115
		v73 = v116
		v76 = v119
		goto L23
	} else {
		goto L37
	}
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 24, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v104 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v101, v13+int32(8), l1)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L18
	} else {
		goto L34
	}
L28:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
	if v87 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	if v93 == int64(0) {
		goto L27
	} else {
		goto L32
	}
L30:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	if base.Ui64(v90) <= base.Ui64(v87) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v115 = int32(0)
	v116 = v73
	goto L26
L32:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 8)))
	if base.Ui64(v93) <= base.Ui64(v96) {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v115 = int32(0)
	v116 = v73
	goto L26
L34:
	;
	if v104 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
	v111 = F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm(m, l0, l1, v106+int32(16), v83, v109, v100, int32(1))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v111
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v115 = v111
	v116 = v114
	goto L26
L37:
	;
	goto L24
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL15fts_query_unionP11fts_query_tP12fts_string_t(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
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
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v3
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v15 = int32(3)
	if v14 != 0 {
		v20 = base.B2i32(base.Ui32(v15) <= base.Ui32(v14-v15))
	} else {
		v20 = v3
	}
	if v20 == int32(0) {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		if v23 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
			v25 = v24
		} else {
			v25 = v3
		}
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v26 == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
			v52 = v29
			m.G0 = v9 + int32(16)
			return v52
		} else {
			F__ZL15fts_query_cacheP11fts_query_tPK12fts_string_t(m, l0, l1)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(12578)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l0
				v41 = F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t(m, v11, v9, l0+int32(56), l1, v9+int32(4))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v41
					} else {
					}
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					F__Z14que_graph_freeP10que_fork_t(m, v44)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
						if v47 != 0 {
							v52 = v47
							m.G0 = v9 + int32(16)
							return v52
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
							if base.Ui32(v50) < base.Ui32(v25) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8500971), int32(8704886), int32(1413))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v52 = int32(0)
								m.G0 = v9 + int32(16)
								return v52
							}
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8767442), int32(8704886), int32(1381))
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL15heap_drop_tableP10handlertonPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v4 = F___pthread_mutex_lock(m, int32(18968716))
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4)))
	if v8 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v83 = F___pthread_mutex_unlock(m, int32(18968716))
	mBase = m.M
	if v81 == int32(44) {
		goto L33
	} else {
		goto L34
	}
L2:
	;
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v25 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v13 = v8
	goto L7
L6:
	;
	v25 = v15
	goto L2
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v17 = F_strcmp(m, l1, v16)
	mBase = m.M
	if v17 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v25 = int32(0)
	goto L2
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v20 != 0 {
		v13 = v20
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 176, 4)))
	if v26 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v75 = m.G1
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(368))), 0, 4)))
	goto L32
L14:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 317, 1))))
	if v29 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v71 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 316, 1))) = uint8(v71)
	v81 = int32(0)
	goto L1
L17:
	;
	v32 = int32(27750472)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4)))
	v36 = v25 + int32(320)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v41 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	F_hp_clear(m, v25)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4))) = v43
	v49 = int32(18968632)
	v50 = F___pthread_mutex_lock(m, v49)
	mBase = m.M
	v51 = int32(18999864)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4)))
	v54 = F_list_delete(m, v53, v25+int32(200))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4))) = v54
	v57 = F___pthread_mutex_unlock(m, v49)
	mBase = m.M
	v60 = F_pthread_mutex_destroy(m, v25+int32(212))
	mBase = m.M
	goto L27
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v40
	v43 = v34
	goto L23
L22:
	;
	v43 = v40
	goto L23
L23:
	;
	if v40 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v44
	goto L26
L25:
	;
	goto L26
L26:
	;
	goto L20
L27:
	;
	goto L19
L28:
	;
	return int32(0)
L29:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 184, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	F_my_free(m, v25)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v81 = int32(0)
	goto L1
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(44)
	v81 = int32(44)
	goto L1
L33:
	;
	v87 = int32(-1)
	goto L35
L34:
	;
	v87 = v81
	goto L35
L35:
	;
	return v87
}
func F__ZL15innobase_commitP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int64
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int64
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	v6 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	if l1 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(1433))), 0, 1))))
	if v17 != 0 {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v12 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v6, int32(112), 4))), uint32(v12))
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v6, int32(112), 4)))))
	switch v11 {
	case 0:
		goto L1
	case 1:
		goto L3
	default:
		goto L2
	}
L6:
	;
	F__Z15sql_print_errorPKcz(m, int32(8613866), int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L1
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1600, 8))) = int64(0)
	v192 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1560, 4))) = v192
	return v192
L9:
	;
	F__Z25lock_unlock_table_autoincP5trx_t(m, v6)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L56
	}
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v24&int32(24) != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1434, 1))))
	if v27 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 8)))
	if v30 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v66 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v34 = v6 + int32(1480)
	v36 = v6 + int32(1476)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397790, 0, 1))))
	if v38 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	F__Z20trx_commit_for_mysqlP5trx_t(m, v6)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L25
	}
L20:
	;
	v58 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1436, 1))) = uint8(v58)
	goto L19
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(0)
	goto L20
L22:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v42 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v44 = F_thd_get_ha_data(m, l0, int32(27471048))
	mBase = m.M
	if v44 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v44 + int32(680)
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v50
	goto L20
L25:
	;
	v62 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1436, 1))) = uint8(v62)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1476, 4))) = v62
	goto L16
L26:
	;
	v109 = m.G0
	v111 = v109 - int32(16)
	m.G0 = v111
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1456, 8)))
	if v113 == int64(0) {
		goto L39
	} else {
		goto L40
	}
L27:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
	if v69 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v72 = int32(0)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 102, 1))))
	if v75 == v72 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L26
L30:
	;
	v78 = F___pthread_mutex_lock(m, v66)
	mBase = m.M
	v79 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 1))) = uint8(v79)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4))) = int32(0)
	v84 = F___pthread_mutex_unlock(m, v66)
	mBase = m.M
	if v81 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v87 = v81
	goto L36
L34:
	;
	goto L35
L35:
	;
	v103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 100, 1))) = uint8(v103)
	goto L32
L36:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4)))
	v90 = F___pthread_mutex_lock(m, v87)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 96, 4))) = v72
	v92 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v87, int32(88), 4))), uint32(v92))
	v97 = F_pthread_cond_signal(m, v87+int32(28))
	mBase = m.M
	v98 = F___pthread_mutex_unlock(m, v87)
	mBase = m.M
	if v89 != 0 {
		v87 = v89
		goto L36
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	goto L37
L39:
	;
	m.G0 = v111 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1456, 8))) = int64(0)
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1435, 1))) = uint8(v174)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1433, 2))) = uint16(v174)
	goto L8
L40:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621272, 0, 4)))
	switch v117 {
	case 0:
		goto L41
	case 1:
		goto L43
	default:
		goto L42
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1456, 8))) = int64(0)
	goto L39
L42:
	;
	v124 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if base.Ui64(v113) <= base.Ui64(v124) {
		goto L41
	} else {
		goto L46
	}
L43:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1434, 1))))
	if v118 != int32(1) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1435, 1))))
	if v121 != 0 {
		goto L39
	} else {
		goto L45
	}
L45:
	;
	goto L42
L46:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
	if v127 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1428, 4))) = int32(8598442)
	F__Z15log_write_up_toybPK19completion_callback(m, v113, v117&int32(1), int32(0))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L55
	}
L48:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1464, 4)))
	v131 = int32(0)
	if v130 == v131 {
		v142 = v131
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 12, 4))) = v142
	if v142 == int32(0) {
		goto L47
	} else {
		goto L53
	}
L50:
	;
	goto L49
L51:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 10348, 4)))
	if v134 != 0 {
		v142 = v131
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v136 = v130 + int32(16404)
	v137 = F___pthread_mutex_lock(m, v136)
	mBase = m.M
	v140 = base.AtomicRmwAdd32(m, v130, int32(16484), int32(1))
	v141 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v142 = v130
	goto L50
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = int32(12565)
	F__Z15log_write_up_toybPK19completion_callback(m, v113, v117&int32(1), v111+int32(8))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	goto L41
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 1428, 4))) = int32(8953159)
	goto L41
L56:
	;
	v180 = F__ZL16end_of_statementP5trx_t(m, v6)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	if v180 == int32(0) {
		goto L8
	} else {
		goto L58
	}
L58:
	;
	return int32(1)
}
func F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int64
	_ = v168
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v199 int64
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int64
	_ = v216
	var v217 int32
	_ = v217
	var v219 int64
	_ = v219
	var v226 int64
	_ = v226
	var v229 int64
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int64
	_ = v237
	var v243 int32
	_ = v243
	var v246 int64
	_ = v246
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v254 int32
	_ = v254
	var v256 int64
	_ = v256
	var v257 int64
	_ = v257
	var v259 int64
	_ = v259
	var v264 int64
	_ = v264
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v277 int64
	_ = v277
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v290 int64
	_ = v290
	var v297 int64
	_ = v297
	var v298 int64
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v435 int64
	_ = v435
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v510 int64
	_ = v510
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int64
	_ = v522
	var v523 int32
	_ = v523
	var v525 int64
	_ = v525
	var v532 int64
	_ = v532
	var v535 int64
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v555 int64
	_ = v555
	var v556 int64
	_ = v556
	var v560 int32
	_ = v560
	var v562 int64
	_ = v562
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v570 int64
	_ = v570
	var v577 int64
	_ = v577
	var v578 int64
	_ = v578
	var v583 int64
	_ = v583
	var v590 int64
	_ = v590
	var v591 int64
	_ = v591
	var v596 int64
	_ = v596
	var v603 int64
	_ = v603
	var v604 int64
	_ = v604
	var v606 int32
	_ = v606
	var v611 int64
	_ = v611
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v632 int64
	_ = v632
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 int64
	_ = v649
	var v650 int32
	_ = v650
	var v652 int64
	_ = v652
	var v659 int64
	_ = v659
	var v662 int64
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int64
	_ = v670
	var v676 int32
	_ = v676
	var v679 int64
	_ = v679
	var v682 int64
	_ = v682
	var v683 int64
	_ = v683
	var v687 int32
	_ = v687
	var v689 int64
	_ = v689
	var v690 int64
	_ = v690
	var v692 int64
	_ = v692
	var v697 int64
	_ = v697
	var v704 int64
	_ = v704
	var v705 int64
	_ = v705
	var v710 int64
	_ = v710
	var v717 int64
	_ = v717
	var v718 int64
	_ = v718
	var v723 int64
	_ = v723
	var v730 int64
	_ = v730
	var v731 int64
	_ = v731
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v738 int64
	_ = v738
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v802 int32
	_ = v802
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v869 int32
	_ = v869
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v942 int32
	_ = v942
	var v943 int64
	_ = v943
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v955 int64
	_ = v955
	var v956 int32
	_ = v956
	var v958 int64
	_ = v958
	var v965 int64
	_ = v965
	var v968 int64
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int64
	_ = v976
	var v982 int32
	_ = v982
	var v985 int64
	_ = v985
	var v988 int64
	_ = v988
	var v989 int64
	_ = v989
	var v993 int32
	_ = v993
	var v995 int64
	_ = v995
	var v996 int64
	_ = v996
	var v998 int64
	_ = v998
	var v1003 int64
	_ = v1003
	var v1010 int64
	_ = v1010
	var v1011 int64
	_ = v1011
	var v1016 int64
	_ = v1016
	var v1023 int64
	_ = v1023
	var v1024 int64
	_ = v1024
	var v1029 int64
	_ = v1029
	var v1036 int64
	_ = v1036
	var v1037 int64
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1044 int64
	_ = v1044
	var v1053 int32
	_ = v1053
	var v1057 int32
	_ = v1057
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1079 int32
	_ = v1079
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	if base.Ui32(v12+v14) <= base.Ui32(v10) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v20 = int32(2)
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if base.Ui32(v21) < base.Ui32(v20) {
		v1079 = v20
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v1079
L5:
	;
	v26 = v10
	v29 = int32(0)
	v30 = v12
	v31 = v14
	goto L7
L6:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	v179 = base.I64_div_u_s(v168+base.I64_extend_i32_u(v26-v10)-v173, v176-int64(12288))
	v181 = int32(1)
	if base.I32_wrap_i64(v179)&v181^v37 != v181 {
		v1079 = int32(2)
		goto L4
	} else {
		goto L43
	}
L7:
	;
	if base.Ui32(int32(1048575)) < base.Ui32(v29) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	return int32(1)
L9:
	;
	return int32(2)
L10:
	;
	goto L11
L11:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if base.Ui32(v37) < base.Ui32(int32(2)) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v41 = v26 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
	v44 = v37 & int32(15)
	if v44 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	v51 = v48 + v50
	if base.Ui32(v51) <= base.Ui32(v41) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v153 = v44
	goto L15
L15:
	;
	v155 = v41 + v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v155
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	if base.Ui32(v155) < base.Ui32(v159+v161) {
		v26 = v155
		v29 = v153 + v29
		v30 = v159
		v31 = v161
		goto L7
	} else {
		goto L42
	}
L16:
	;
	return int32(1)
L17:
	;
	goto L18
L18:
	;
	v55 = int32(1)
	v56 = int32(-1)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v57 == int32(255) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v67 = v56
	goto L21
L20:
	;
	v67 = base.I32_clz((v57^v56)<<(uint(int32(24))%32)) + v55
	goto L21
L21:
	;
	if base.Ui32(v51) <= base.Ui32(v41+v67&int32(255)) {
		v1079 = v55
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v76 = v74 & int32(255)
	if int32(0) <= v74 {
		v142 = v76
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if base.Ui32(int32(1048575)) < base.Ui32(v146) {
		goto L39
	} else {
		goto L40
	}
L24:
	;
	v146 = v142
	goto L23
L25:
	;
	if base.Ui32(v74) <= base.Ui32(int32(-65)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v146 = v81 | v76<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L23
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v74) <= base.Ui32(int32(-33)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v146 = v91 | v76<<(uint(int32(16))%32)&int32(2031616) | v97<<(uint(int32(8))%32) + int32(16512)
	goto L23
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(v74) <= base.Ui32(int32(-17)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v146 = v105 | (v76<<(uint(int32(24))%32)&int32(251658240) | v110<<(uint(int32(16))%32)) | v115<<(uint(int32(8))%32) + int32(2113664)
	goto L23
L33:
	;
	goto L34
L34:
	;
	if v74 != int32(-16) {
		v142 = int32(-1)
		goto L24
	} else {
		goto L35
	}
L35:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 4)))
	v131 = int32(8)
	v135 = int32(base.Ui32((v125^base.I32_rotr(v125, int32(16)))&int32(-16711936))>>(uint(v131)%32)) ^ base.I32_rotr(v125, v131)
	v137 = v135 + int32(270549120)
	if base.Ui32(v137) < base.Ui32(v135) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v139 = int32(-1)
	goto L38
L37:
	;
	v139 = v137
	goto L38
L38:
	;
	v142 = v139
	goto L24
L39:
	;
	return int32(2)
L40:
	;
	goto L41
L41:
	;
	v153 = v146 + int32(15)
	goto L15
L42:
	;
	goto L8
L43:
	;
	if base.Ui32(v30+v31) <= base.Ui32(l1+v26+int32(5)) {
		v1079 = int32(1)
		goto L4
	} else {
		goto L44
	}
L44:
	;
	goto L45
L45:
	;
	v199 = base.I64_extend_i32_u(int32(-1))
	v200 = v10 + (v26 - v10)
	v204 = (v10 + int32(15)) & int32(-16)
	if base.Ui32(v200) < base.Ui32(v204) {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v622 = l1 + v26 + int32(1)
	if l1 != 0 {
		goto L92
	} else {
		goto L93
	}
L48:
	;
	goto L46
L49:
	;
	v308 = v200 - v304
	if int32(16) <= v308 {
		goto L67
	} else {
		goto L68
	}
L50:
	;
	v304 = v10
	v305 = v199
	goto L49
L51:
	;
	goto L52
L52:
	;
	if v10 == v204 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v304 = v10
	v305 = v199
	goto L49
L54:
	;
	goto L55
L55:
	;
	v207 = int32(0)
	v210 = (v207 - v10) & int32(3)
	if v210 == v207 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v10-v204) {
		v304 = v204
		v305 = v237
		goto L49
	} else {
		goto L63
	}
L57:
	;
	v234 = v10
	v237 = v199
	goto L56
L58:
	;
	goto L59
L59:
	;
	v213 = v10
	v216 = v199
	v217 = v210
	goto L60
L60:
	;
	v219 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v219^v216&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v229 = v226 ^ int64(base.Ui64(v216)>>(uint(int64(8))%64))
	v230 = int32(1)
	v231 = v213 + v230
	v233 = v217 - v230
	if v233 != 0 {
		v213 = v231
		v216 = v229
		v217 = v233
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v234 = v231
	v237 = v229
	goto L56
L62:
	;
	goto L61
L63:
	;
	v243 = v234
	v246 = v237
	goto L64
L64:
	;
	v249 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	v250 = int64(255)
	v254 = int32(2)
	v256 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v249^v246&v250)<<(uint(v254)%32))), 16323072, 4))))
	v257 = int64(8)
	v259 = v256 ^ int64(base.Ui64(v246)>>(uint(v257)%64))
	v264 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(1))), 0, 1))))
	v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v264^v259&v250)<<(uint(v254)%32))), 16323072, 4))))
	v272 = int64(base.Ui64(v259)>>(uint(v257)%64)) ^ v271
	v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+v254)), 0, 1))))
	v284 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v277^v272&v250)<<(uint(v254)%32))), 16323072, 4))))
	v285 = int64(base.Ui64(v272)>>(uint(v257)%64)) ^ v284
	v290 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(3))), 0, 1))))
	v297 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v290^v285&v250)<<(uint(v254)%32))), 16323072, 4))))
	v298 = int64(base.Ui64(v285)>>(uint(v257)%64)) ^ v297
	v300 = v243 + int32(4)
	if v300 != v204 {
		v243 = v300
		v246 = v298
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v304 = v204
	v305 = v298
	goto L49
L66:
	;
	goto L65
L67:
	;
	v313 = base.I32_wrap_i64(v305)
	v315 = v304
	v317 = v200 - v304
	goto L70
L68:
	;
	v434 = v304
	v435 = v305
	v436 = v308
	goto L69
L69:
	;
	if int32(8) <= v436 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(12))), 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(8))), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(4))), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v329 = v328 ^ v313
	v330 = int32(6)
	v332 = int32(1020)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v329)>>(uint(v330)%32))&v332)), 16325120, 4)))
	v335 = int32(255)
	v337 = int32(2)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329&v335<<(uint(v337)%32))), 16324096, 4)))
	v341 = int32(14)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v329)>>(uint(v341)%32))&v332)), 16326144, 4)))
	v347 = int32(22)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v329)>>(uint(v347)%32))&v332)), 16323072, 4)))
	v353 = v327 ^ (v334 ^ v339 ^ v345 ^ v351)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v353)>>(uint(v330)%32))&v332)), 16325120, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353&v335<<(uint(v337)%32))), 16324096, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v353)>>(uint(v341)%32))&v332)), 16326144, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v353)>>(uint(v347)%32))&v332)), 16323072, 4)))
	v377 = v324 ^ (v358 ^ v363 ^ v369 ^ v375)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v377)>>(uint(v330)%32))&v332)), 16325120, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377&v335<<(uint(v337)%32))), 16324096, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v377)>>(uint(v341)%32))&v332)), 16326144, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v377)>>(uint(v347)%32))&v332)), 16323072, 4)))
	v401 = v321 ^ (v382 ^ v387 ^ v393 ^ v399)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v401)>>(uint(v330)%32))&v332)), 16325120, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401&v335<<(uint(v337)%32))), 16324096, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v401)>>(uint(v341)%32))&v332)), 16326144, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v401)>>(uint(v347)%32))&v332)), 16323072, 4)))
	v424 = v406 ^ v411 ^ v417 ^ v423
	v425 = int32(16)
	v426 = v315 + v425
	v428 = v317 - v425
	if int32(15) < v428 {
		v313 = v424
		v315 = v426
		v317 = v428
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v434 = v426
	v435 = base.I64_extend_i32_u(v424)
	v436 = v428
	goto L69
L72:
	;
	goto L71
L73:
	;
	v442 = base.I32_wrap_i64(v435)
	v444 = v434
	v446 = v200 - v434
	goto L76
L74:
	;
	v509 = v434
	v510 = v435
	goto L75
L75:
	;
	if v509 == v200 {
		v611 = v510
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+int32(4))), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v452 = v451 ^ v442
	v453 = int32(6)
	v455 = int32(1020)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v453)%32))&v455)), 16325120, 4)))
	v458 = int32(255)
	v460 = int32(2)
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452&v458<<(uint(v460)%32))), 16324096, 4)))
	v464 = int32(14)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v464)%32))&v455)), 16326144, 4)))
	v470 = int32(22)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v470)%32))&v455)), 16323072, 4)))
	v476 = v450 ^ (v457 ^ v462 ^ v468 ^ v474)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v453)%32))&v455)), 16325120, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476&v458<<(uint(v460)%32))), 16324096, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v464)%32))&v455)), 16326144, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v470)%32))&v455)), 16323072, 4)))
	v499 = v481 ^ v486 ^ v492 ^ v498
	v500 = int32(8)
	v501 = v444 + v500
	v503 = v446 - v500
	if int32(7) < v503 {
		v442 = v499
		v444 = v501
		v446 = v503
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v509 = v501
	v510 = base.I64_extend_i32_u(v499)
	goto L75
L78:
	;
	goto L77
L79:
	;
	v616 = base.I32_wrap_i64(v611) ^ int32(-1)
	goto L48
L80:
	;
	v516 = (v200 - v509) & int32(3)
	if v516 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v509-v200) {
		v611 = v543
		goto L79
	} else {
		goto L88
	}
L82:
	;
	v540 = v509
	v543 = v510
	goto L81
L83:
	;
	goto L84
L84:
	;
	v519 = v509
	v522 = v510
	v523 = v516
	goto L85
L85:
	;
	v525 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	v532 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v525^v522&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v535 = v532 ^ int64(base.Ui64(v522)>>(uint(int64(8))%64))
	v536 = int32(1)
	v537 = v519 + v536
	v539 = v523 - v536
	if v539 != 0 {
		v519 = v537
		v522 = v535
		v523 = v539
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v540 = v537
	v543 = v535
	goto L81
L87:
	;
	goto L86
L88:
	;
	v549 = v540
	v552 = v543
	goto L89
L89:
	;
	v555 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
	v556 = int64(255)
	v560 = int32(2)
	v562 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v555^v552&v556)<<(uint(v560)%32))), 16323072, 4))))
	v563 = int64(8)
	v565 = v562 ^ int64(base.Ui64(v552)>>(uint(v563)%64))
	v570 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(1))), 0, 1))))
	v577 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v570^v565&v556)<<(uint(v560)%32))), 16323072, 4))))
	v578 = int64(base.Ui64(v565)>>(uint(v563)%64)) ^ v577
	v583 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+v560)), 0, 1))))
	v590 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v583^v578&v556)<<(uint(v560)%32))), 16323072, 4))))
	v591 = int64(base.Ui64(v578)>>(uint(v563)%64)) ^ v590
	v596 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(3))), 0, 1))))
	v603 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v596^v591&v556)<<(uint(v560)%32))), 16323072, 4))))
	v604 = int64(base.Ui64(v591)>>(uint(v563)%64)) ^ v603
	v606 = v549 + int32(4)
	if v606 != v200 {
		v549 = v606
		v552 = v604
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v611 = v604
	goto L79
L91:
	;
	goto L90
L92:
	;
	goto L95
L93:
	;
	v1053 = v616
	goto L94
L94:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	v1063 = int32(8)
	if v1053 != int32(base.Ui32((v1057^base.I32_rotr(v1057, int32(16)))&int32(-16711936))>>(uint(v1063)%32))^base.I32_rotr(v1057, v1063) {
		goto L142
	} else {
		goto L143
	}
L95:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v625 = v623 + int32(1)
	v632 = base.I64_extend_i32_u(v616 ^ int32(-1))
	v633 = v625 + (v622 - v625)
	v637 = (v623 + int32(16)) & int32(-16)
	if base.Ui32(v633) < base.Ui32(v637) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	v1053 = base.I32_wrap_i64(v1044) ^ int32(-1)
	goto L94
L98:
	;
	goto L96
L99:
	;
	v741 = v633 - v737
	if int32(16) <= v741 {
		goto L117
	} else {
		goto L118
	}
L100:
	;
	v737 = v625
	v738 = v632
	goto L99
L101:
	;
	goto L102
L102:
	;
	if v625 == v637 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v737 = v625
	v738 = v632
	goto L99
L104:
	;
	goto L105
L105:
	;
	v640 = int32(0)
	v643 = (v640 - v625) & int32(3)
	if v643 == v640 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v625-v637) {
		v737 = v637
		v738 = v670
		goto L99
	} else {
		goto L113
	}
L107:
	;
	v667 = v625
	v670 = v632
	goto L106
L108:
	;
	goto L109
L109:
	;
	v646 = v625
	v649 = v632
	v650 = v643
	goto L110
L110:
	;
	v652 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 1))))
	v659 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v652^v649&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v662 = v659 ^ int64(base.Ui64(v649)>>(uint(int64(8))%64))
	v663 = int32(1)
	v664 = v646 + v663
	v666 = v650 - v663
	if v666 != 0 {
		v646 = v664
		v649 = v662
		v650 = v666
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v667 = v664
	v670 = v662
	goto L106
L112:
	;
	goto L111
L113:
	;
	v676 = v667
	v679 = v670
	goto L114
L114:
	;
	v682 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))))
	v683 = int64(255)
	v687 = int32(2)
	v689 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v682^v679&v683)<<(uint(v687)%32))), 16323072, 4))))
	v690 = int64(8)
	v692 = v689 ^ int64(base.Ui64(v679)>>(uint(v690)%64))
	v697 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+int32(1))), 0, 1))))
	v704 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v697^v692&v683)<<(uint(v687)%32))), 16323072, 4))))
	v705 = int64(base.Ui64(v692)>>(uint(v690)%64)) ^ v704
	v710 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+v687)), 0, 1))))
	v717 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v710^v705&v683)<<(uint(v687)%32))), 16323072, 4))))
	v718 = int64(base.Ui64(v705)>>(uint(v690)%64)) ^ v717
	v723 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+int32(3))), 0, 1))))
	v730 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v723^v718&v683)<<(uint(v687)%32))), 16323072, 4))))
	v731 = int64(base.Ui64(v718)>>(uint(v690)%64)) ^ v730
	v733 = v676 + int32(4)
	if v733 != v637 {
		v676 = v733
		v679 = v731
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v737 = v637
	v738 = v731
	goto L99
L116:
	;
	goto L115
L117:
	;
	v746 = base.I32_wrap_i64(v738)
	v748 = v737
	v750 = v633 - v737
	goto L120
L118:
	;
	v867 = v737
	v868 = v738
	v869 = v741
	goto L119
L119:
	;
	if int32(8) <= v869 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(12))), 0, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(8))), 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(4))), 0, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 0, 4)))
	v762 = v761 ^ v746
	v763 = int32(6)
	v765 = int32(1020)
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v762)>>(uint(v763)%32))&v765)), 16325120, 4)))
	v768 = int32(255)
	v770 = int32(2)
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762&v768<<(uint(v770)%32))), 16324096, 4)))
	v774 = int32(14)
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v762)>>(uint(v774)%32))&v765)), 16326144, 4)))
	v780 = int32(22)
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v762)>>(uint(v780)%32))&v765)), 16323072, 4)))
	v786 = v760 ^ (v767 ^ v772 ^ v778 ^ v784)
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v786)>>(uint(v763)%32))&v765)), 16325120, 4)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786&v768<<(uint(v770)%32))), 16324096, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v786)>>(uint(v774)%32))&v765)), 16326144, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v786)>>(uint(v780)%32))&v765)), 16323072, 4)))
	v810 = v757 ^ (v791 ^ v796 ^ v802 ^ v808)
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v810)>>(uint(v763)%32))&v765)), 16325120, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810&v768<<(uint(v770)%32))), 16324096, 4)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v810)>>(uint(v774)%32))&v765)), 16326144, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v810)>>(uint(v780)%32))&v765)), 16323072, 4)))
	v834 = v754 ^ (v815 ^ v820 ^ v826 ^ v832)
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v834)>>(uint(v763)%32))&v765)), 16325120, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834&v768<<(uint(v770)%32))), 16324096, 4)))
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v834)>>(uint(v774)%32))&v765)), 16326144, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v834)>>(uint(v780)%32))&v765)), 16323072, 4)))
	v857 = v839 ^ v844 ^ v850 ^ v856
	v858 = int32(16)
	v859 = v748 + v858
	v861 = v750 - v858
	if int32(15) < v861 {
		v746 = v857
		v748 = v859
		v750 = v861
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v867 = v859
	v868 = base.I64_extend_i32_u(v857)
	v869 = v861
	goto L119
L122:
	;
	goto L121
L123:
	;
	v875 = base.I32_wrap_i64(v868)
	v877 = v867
	v879 = v633 - v867
	goto L126
L124:
	;
	v942 = v867
	v943 = v868
	goto L125
L125:
	;
	if v942 == v633 {
		v1044 = v943
		goto L129
	} else {
		goto L130
	}
L126:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877+int32(4))), 0, 4)))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 4)))
	v885 = v884 ^ v875
	v886 = int32(6)
	v888 = int32(1020)
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v885)>>(uint(v886)%32))&v888)), 16325120, 4)))
	v891 = int32(255)
	v893 = int32(2)
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885&v891<<(uint(v893)%32))), 16324096, 4)))
	v897 = int32(14)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v885)>>(uint(v897)%32))&v888)), 16326144, 4)))
	v903 = int32(22)
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v885)>>(uint(v903)%32))&v888)), 16323072, 4)))
	v909 = v883 ^ (v890 ^ v895 ^ v901 ^ v907)
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v909)>>(uint(v886)%32))&v888)), 16325120, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909&v891<<(uint(v893)%32))), 16324096, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v909)>>(uint(v897)%32))&v888)), 16326144, 4)))
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v909)>>(uint(v903)%32))&v888)), 16323072, 4)))
	v932 = v914 ^ v919 ^ v925 ^ v931
	v933 = int32(8)
	v934 = v877 + v933
	v936 = v879 - v933
	if int32(7) < v936 {
		v875 = v932
		v877 = v934
		v879 = v936
		goto L126
	} else {
		goto L128
	}
L127:
	;
	v942 = v934
	v943 = base.I64_extend_i32_u(v932)
	goto L125
L128:
	;
	goto L127
L129:
	;
	goto L98
L130:
	;
	v949 = (v633 - v942) & int32(3)
	if v949 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v942-v633) {
		v1044 = v976
		goto L129
	} else {
		goto L138
	}
L132:
	;
	v973 = v942
	v976 = v943
	goto L131
L133:
	;
	goto L134
L134:
	;
	v952 = v942
	v955 = v943
	v956 = v949
	goto L135
L135:
	;
	v958 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 1))))
	v965 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v958^v955&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v968 = v965 ^ int64(base.Ui64(v955)>>(uint(int64(8))%64))
	v969 = int32(1)
	v970 = v952 + v969
	v972 = v956 - v969
	if v972 != 0 {
		v952 = v970
		v955 = v968
		v956 = v972
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v973 = v970
	v976 = v968
	goto L131
L137:
	;
	goto L136
L138:
	;
	v982 = v973
	v985 = v976
	goto L139
L139:
	;
	v988 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 1))))
	v989 = int64(255)
	v993 = int32(2)
	v995 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v988^v985&v989)<<(uint(v993)%32))), 16323072, 4))))
	v996 = int64(8)
	v998 = v995 ^ int64(base.Ui64(v985)>>(uint(v996)%64))
	v1003 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982+int32(1))), 0, 1))))
	v1010 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1003^v998&v989)<<(uint(v993)%32))), 16323072, 4))))
	v1011 = int64(base.Ui64(v998)>>(uint(v996)%64)) ^ v1010
	v1016 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982+v993)), 0, 1))))
	v1023 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1016^v1011&v989)<<(uint(v993)%32))), 16323072, 4))))
	v1024 = int64(base.Ui64(v1011)>>(uint(v996)%64)) ^ v1023
	v1029 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982+int32(3))), 0, 1))))
	v1036 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1029^v1024&v989)<<(uint(v993)%32))), 16323072, 4))))
	v1037 = int64(base.Ui64(v1024)>>(uint(v996)%64)) ^ v1036
	v1039 = v982 + int32(4)
	if v1039 != v633 {
		v982 = v1039
		v985 = v1037
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v1044 = v1037
	goto L129
L141:
	;
	goto L140
L142:
	;
	v1069 = int32(2)
	goto L144
L143:
	;
	v1069 = int32(0)
	goto L144
L144:
	;
	v1079 = v1069
	goto L4
}
func F__ZL15page_zip_zallocPvjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(24))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(36))), 0, 4)))
	v14 = l1 * l2
	v18 = (v14 + int32(7)) & int32(-8)
	v19 = v13 + v18
	if base.Ui32(v10) < base.Ui32(v19) {
		v22 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, v14)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 == int32(0) {
				v42 = int32(0)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(36))), 0, 4)))
				v32 = v30 + v18
				v33 = v22
				v34 = v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4))) = v32
				v42 = v33 + v34
			}
			if v14 != 0 {
				base.MemoryFill(m, v42, int32(0), v14)
			} else {
			}
			return v42
		}
	} else {
		v32 = v19
		v33 = v7
		v34 = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4))) = v32
		v42 = v33 + v34
		if v14 != 0 {
			base.MemoryFill(m, v42, int32(0), v14)
		} else {
		}
		return v42
	}
}
func F__ZL15rename_triggersP3THDP16st_ddl_log_entryb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	v13 = m.G0
	v15 = v13 - int32(2768)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 8))) = int64(0)
	if l2 == int32(0) {
		v31 = int32(8)
		v32 = int32(32)
		v33 = l1
		v34 = l1 + int32(24)
	} else {
		v31 = int32(56)
		v32 = int32(24)
		v33 = l1 + int32(8)
		v34 = l1 + int32(32)
	}
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2728, 8))) = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2752, 8))) = v37
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v32)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2736, 8))) = v40
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v31)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2760, 8))) = v43
	v50 = base.I32_wrap_i64(v35)
	v51 = base.I32_wrap_i64(v37)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16842688, 0, 4)))
	v55 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(1680), int32(512), v50, v51, v53, int32(0))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		return
	} else {
		if v55 != 0 {
			v58 = v15 + int32(1680)
			v60 = int32(126)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v55)), 0, 2))) = uint16(v60)
			v65 = F_my_delete(m, v58, int32(0))
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return
			} else {
				v70 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1680)+v55)), 0, 1))) = uint8(v70)
				v76 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(2208), int32(512), base.I32_wrap_i64(v40), base.I32_wrap_i64(v43), v53, v70)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return
				} else {
					if v76 != 0 {
						v79 = v15 + int32(2208)
						v81 = int32(126)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v76)), 0, 2))) = uint16(v81)
						v86 = F_my_delete(m, v79, int32(0))
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return
						} else {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2208)+v76)), 0, 1))) = uint8(v91)
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
							if v94 != 0 {
								v96 = v15 + int32(1152)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 4))) = v96
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
								v110 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v99, v51, base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(int64(32))%64))), v104, v96, int32(512), v15+int32(8))
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2748, 4))) = v110
									v116 = v15 + int32(1152)
									v120 = F_access(m, v15+int32(2208), int32(0))
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return
									} else {
										if v120 == int32(0) {
											v127 = F_my_delete(m, v15+int32(1680), int32(0))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return
											} else {
												m.G0 = v15 + int32(2768)
												return
											}
										} else {
											v132 = F_access(m, v15+int32(1680), int32(0))
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return
											} else {
												if v132 != 0 {
													m.G0 = v15 + int32(2768)
													return
												} else {
													v134 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
													base.MemoryFill(m, v15+int32(8), v134, int32(714))
													v145 = int32(2)
													F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v153 = l0 + int32(296)
														v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
														mBase = m.M
														v158 = m.ExcPending
														if v158 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
															mBase = m.M
															v168 = m.ExcPending
															if v168 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
																mBase = m.M
																v180 = m.ExcPending
																if v180 != 0 {
																	v185 = int32(m.ExcTag)
																	v186 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v185)
																			m.ExcVals[0] = uint64(v186)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
																	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
																	mBase = m.M
																	v183 = m.ExcPending
																	if v183 != 0 {
																		v185 = int32(m.ExcTag)
																		v186 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v15
																		F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																		mBase = m.M
																		v192 = m.ExcPending
																		if v192 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v185)
																				m.ExcVals[0] = uint64(v186)
																				m.ExcPending = 1
																			}
																		}
																		return
																	} else {
																		F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																		mBase = m.M
																		v197 = m.ExcPending
																		if v197 != 0 {
																			m.ExcPending = 0
																			m.G0 = v15
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v203 = m.ExcPending
																			if v203 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																			if v204 != int32(1) {
																				m.G0 = v15 + int32(2768)
																				return
																			} else {
																				v207 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																				v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																				F_my_free(m, v209)
																				mBase = m.M
																				v211 = m.ExcPending
																				if v211 != 0 {
																					m.ExcPending = 0
																					m.G0 = v15
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v217 = m.ExcPending
																					if v217 != 0 {
																						return
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					m.G0 = v15 + int32(2768)
																					return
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
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 8))) = v37
								v116 = v51
								v120 = F_access(m, v15+int32(2208), int32(0))
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									if v120 == int32(0) {
										v127 = F_my_delete(m, v15+int32(1680), int32(0))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return
										} else {
											m.G0 = v15 + int32(2768)
											return
										}
									} else {
										v132 = F_access(m, v15+int32(1680), int32(0))
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return
										} else {
											if v132 != 0 {
												m.G0 = v15 + int32(2768)
												return
											} else {
												v134 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
												base.MemoryFill(m, v15+int32(8), v134, int32(714))
												v145 = int32(2)
												F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v153 = l0 + int32(296)
													v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
													mBase = m.M
													v158 = m.ExcPending
													if v158 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
														mBase = m.M
														v168 = m.ExcPending
														if v168 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
																F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
																mBase = m.M
																v183 = m.ExcPending
																if v183 != 0 {
																	v185 = int32(m.ExcTag)
																	v186 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v185)
																			m.ExcVals[0] = uint64(v186)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																	mBase = m.M
																	v197 = m.ExcPending
																	if v197 != 0 {
																		m.ExcPending = 0
																		m.G0 = v15
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v203 = m.ExcPending
																		if v203 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																		if v204 != int32(1) {
																			m.G0 = v15 + int32(2768)
																			return
																		} else {
																			v207 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																			F_my_free(m, v209)
																			mBase = m.M
																			v211 = m.ExcPending
																			if v211 != 0 {
																				m.ExcPending = 0
																				m.G0 = v15
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					return
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v15 + int32(2768)
																				return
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
					} else {
						v91 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2208)+v76)), 0, 1))) = uint8(v91)
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
						if v94 != 0 {
							v96 = v15 + int32(1152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 4))) = v96
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
							v110 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v99, v51, base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(int64(32))%64))), v104, v96, int32(512), v15+int32(8))
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2748, 4))) = v110
								v116 = v15 + int32(1152)
								v120 = F_access(m, v15+int32(2208), int32(0))
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									if v120 == int32(0) {
										v127 = F_my_delete(m, v15+int32(1680), int32(0))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return
										} else {
											m.G0 = v15 + int32(2768)
											return
										}
									} else {
										v132 = F_access(m, v15+int32(1680), int32(0))
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return
										} else {
											if v132 != 0 {
												m.G0 = v15 + int32(2768)
												return
											} else {
												v134 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
												base.MemoryFill(m, v15+int32(8), v134, int32(714))
												v145 = int32(2)
												F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v153 = l0 + int32(296)
													v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
													mBase = m.M
													v158 = m.ExcPending
													if v158 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
														mBase = m.M
														v168 = m.ExcPending
														if v168 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
																F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
																mBase = m.M
																v183 = m.ExcPending
																if v183 != 0 {
																	v185 = int32(m.ExcTag)
																	v186 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v185)
																			m.ExcVals[0] = uint64(v186)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																	mBase = m.M
																	v197 = m.ExcPending
																	if v197 != 0 {
																		m.ExcPending = 0
																		m.G0 = v15
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v203 = m.ExcPending
																		if v203 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																		if v204 != int32(1) {
																			m.G0 = v15 + int32(2768)
																			return
																		} else {
																			v207 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																			F_my_free(m, v209)
																			mBase = m.M
																			v211 = m.ExcPending
																			if v211 != 0 {
																				m.ExcPending = 0
																				m.G0 = v15
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					return
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v15 + int32(2768)
																				return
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
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 8))) = v37
							v116 = v51
							v120 = F_access(m, v15+int32(2208), int32(0))
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								if v120 == int32(0) {
									v127 = F_my_delete(m, v15+int32(1680), int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return
									} else {
										m.G0 = v15 + int32(2768)
										return
									}
								} else {
									v132 = F_access(m, v15+int32(1680), int32(0))
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return
									} else {
										if v132 != 0 {
											m.G0 = v15 + int32(2768)
											return
										} else {
											v134 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
											base.MemoryFill(m, v15+int32(8), v134, int32(714))
											v145 = int32(2)
											F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												v185 = int32(m.ExcTag)
												v186 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v15
												F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
												mBase = m.M
												v192 = m.ExcPending
												if v192 != 0 {
												} else {
													{
														m.ExcTag = uint32(v185)
														m.ExcVals[0] = uint64(v186)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v153 = l0 + int32(296)
												v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
													mBase = m.M
													v168 = m.ExcPending
													if v168 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
															F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																mBase = m.M
																v197 = m.ExcPending
																if v197 != 0 {
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v203 = m.ExcPending
																	if v203 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																	if v204 != int32(1) {
																		m.G0 = v15 + int32(2768)
																		return
																	} else {
																		v207 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																		v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																		F_my_free(m, v209)
																		mBase = m.M
																		v211 = m.ExcPending
																		if v211 != 0 {
																			m.ExcPending = 0
																			m.G0 = v15
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v217 = m.ExcPending
																			if v217 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			m.G0 = v15 + int32(2768)
																			return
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
		} else {
			v70 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1680)+v55)), 0, 1))) = uint8(v70)
			v76 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(2208), int32(512), base.I32_wrap_i64(v40), base.I32_wrap_i64(v43), v53, v70)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return
			} else {
				if v76 != 0 {
					v79 = v15 + int32(2208)
					v81 = int32(126)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v76)), 0, 2))) = uint16(v81)
					v86 = F_my_delete(m, v79, int32(0))
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						return
					} else {
						v91 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2208)+v76)), 0, 1))) = uint8(v91)
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
						if v94 != 0 {
							v96 = v15 + int32(1152)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 4))) = v96
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
							v110 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v99, v51, base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(int64(32))%64))), v104, v96, int32(512), v15+int32(8))
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2748, 4))) = v110
								v116 = v15 + int32(1152)
								v120 = F_access(m, v15+int32(2208), int32(0))
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									if v120 == int32(0) {
										v127 = F_my_delete(m, v15+int32(1680), int32(0))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return
										} else {
											m.G0 = v15 + int32(2768)
											return
										}
									} else {
										v132 = F_access(m, v15+int32(1680), int32(0))
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return
										} else {
											if v132 != 0 {
												m.G0 = v15 + int32(2768)
												return
											} else {
												v134 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
												base.MemoryFill(m, v15+int32(8), v134, int32(714))
												v145 = int32(2)
												F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v153 = l0 + int32(296)
													v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
													mBase = m.M
													v158 = m.ExcPending
													if v158 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
														mBase = m.M
														v168 = m.ExcPending
														if v168 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
															mBase = m.M
															v180 = m.ExcPending
															if v180 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
																F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
																mBase = m.M
																v183 = m.ExcPending
																if v183 != 0 {
																	v185 = int32(m.ExcTag)
																	v186 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v185)
																			m.ExcVals[0] = uint64(v186)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																	mBase = m.M
																	v197 = m.ExcPending
																	if v197 != 0 {
																		m.ExcPending = 0
																		m.G0 = v15
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v203 = m.ExcPending
																		if v203 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																		if v204 != int32(1) {
																			m.G0 = v15 + int32(2768)
																			return
																		} else {
																			v207 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																			v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																			F_my_free(m, v209)
																			mBase = m.M
																			v211 = m.ExcPending
																			if v211 != 0 {
																				m.ExcPending = 0
																				m.G0 = v15
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					return
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v15 + int32(2768)
																				return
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
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 8))) = v37
							v116 = v51
							v120 = F_access(m, v15+int32(2208), int32(0))
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								if v120 == int32(0) {
									v127 = F_my_delete(m, v15+int32(1680), int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return
									} else {
										m.G0 = v15 + int32(2768)
										return
									}
								} else {
									v132 = F_access(m, v15+int32(1680), int32(0))
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return
									} else {
										if v132 != 0 {
											m.G0 = v15 + int32(2768)
											return
										} else {
											v134 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
											base.MemoryFill(m, v15+int32(8), v134, int32(714))
											v145 = int32(2)
											F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												v185 = int32(m.ExcTag)
												v186 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v15
												F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
												mBase = m.M
												v192 = m.ExcPending
												if v192 != 0 {
												} else {
													{
														m.ExcTag = uint32(v185)
														m.ExcVals[0] = uint64(v186)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v153 = l0 + int32(296)
												v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
													mBase = m.M
													v168 = m.ExcPending
													if v168 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
															F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																mBase = m.M
																v197 = m.ExcPending
																if v197 != 0 {
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v203 = m.ExcPending
																	if v203 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																	if v204 != int32(1) {
																		m.G0 = v15 + int32(2768)
																		return
																	} else {
																		v207 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																		v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																		F_my_free(m, v209)
																		mBase = m.M
																		v211 = m.ExcPending
																		if v211 != 0 {
																			m.ExcPending = 0
																			m.G0 = v15
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v217 = m.ExcPending
																			if v217 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			m.G0 = v15 + int32(2768)
																			return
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
				} else {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(2208)+v76)), 0, 1))) = uint8(v91)
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
					if v94 != 0 {
						v96 = v15 + int32(1152)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 4))) = v96
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
						v110 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v99, v51, base.I32_wrap_i64(int64(base.Ui64(v37)>>(uint(int64(32))%64))), v104, v96, int32(512), v15+int32(8))
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2748, 4))) = v110
							v116 = v15 + int32(1152)
							v120 = F_access(m, v15+int32(2208), int32(0))
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								if v120 == int32(0) {
									v127 = F_my_delete(m, v15+int32(1680), int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return
									} else {
										m.G0 = v15 + int32(2768)
										return
									}
								} else {
									v132 = F_access(m, v15+int32(1680), int32(0))
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return
									} else {
										if v132 != 0 {
											m.G0 = v15 + int32(2768)
											return
										} else {
											v134 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
											base.MemoryFill(m, v15+int32(8), v134, int32(714))
											v145 = int32(2)
											F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												v185 = int32(m.ExcTag)
												v186 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v15
												F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
												mBase = m.M
												v192 = m.ExcPending
												if v192 != 0 {
												} else {
													{
														m.ExcTag = uint32(v185)
														m.ExcVals[0] = uint64(v186)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v153 = l0 + int32(296)
												v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
													mBase = m.M
													v168 = m.ExcPending
													if v168 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
														mBase = m.M
														v180 = m.ExcPending
														if v180 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
															F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
															mBase = m.M
															v183 = m.ExcPending
															if v183 != 0 {
																v185 = int32(m.ExcTag)
																v186 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v15
																F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
																mBase = m.M
																v192 = m.ExcPending
																if v192 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v185)
																		m.ExcVals[0] = uint64(v186)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
																mBase = m.M
																v197 = m.ExcPending
																if v197 != 0 {
																	m.ExcPending = 0
																	m.G0 = v15
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v203 = m.ExcPending
																	if v203 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																	if v204 != int32(1) {
																		m.G0 = v15 + int32(2768)
																		return
																	} else {
																		v207 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																		v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																		F_my_free(m, v209)
																		mBase = m.M
																		v211 = m.ExcPending
																		if v211 != 0 {
																			m.ExcPending = 0
																			m.G0 = v15
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v217 = m.ExcPending
																			if v217 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			m.G0 = v15 + int32(2768)
																			return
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
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2744, 8))) = v37
						v116 = v51
						v120 = F_access(m, v15+int32(2208), int32(0))
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							if v120 == int32(0) {
								v127 = F_my_delete(m, v15+int32(1680), int32(0))
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return
								} else {
									m.G0 = v15 + int32(2768)
									return
								}
							} else {
								v132 = F_access(m, v15+int32(1680), int32(0))
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									return
								} else {
									if v132 != 0 {
										m.G0 = v15 + int32(2768)
										return
									} else {
										v134 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4))) = v134
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = int32(-1)
										base.MemoryFill(m, v15+int32(8), v134, int32(714))
										v145 = int32(2)
										F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v15+int32(728), v145, v50, v116, int32(9), v145, int32(8704605), int32(1264))
										mBase = m.M
										v151 = m.ExcPending
										if v151 != 0 {
											v185 = int32(m.ExcTag)
											v186 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v15
											F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
											mBase = m.M
											v192 = m.ExcPending
											if v192 != 0 {
											} else {
												{
													m.ExcTag = uint32(v185)
													m.ExcVals[0] = uint64(v186)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v153 = l0 + int32(296)
											v157 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v153, v15+int32(728), float64(1))
											mBase = m.M
											v158 = m.ExcPending
											if v158 != 0 {
												v185 = int32(m.ExcTag)
												v186 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v15
												F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
												mBase = m.M
												v192 = m.ExcPending
												if v192 != 0 {
												} else {
													{
														m.ExcTag = uint32(v185)
														m.ExcVals[0] = uint64(v186)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v167 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2744), v15+int32(2736))
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													v185 = int32(m.ExcTag)
													v186 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v15
													F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
													mBase = m.M
													v192 = m.ExcPending
													if v192 != 0 {
													} else {
														{
															m.ExcTag = uint32(v185)
															m.ExcVals[0] = uint64(v186)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v179 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v15+int32(8), v15+int32(2728), v15+int32(2752), v15+int32(2736), v15+int32(2760))
													mBase = m.M
													v180 = m.ExcPending
													if v180 != 0 {
														v185 = int32(m.ExcTag)
														v186 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v15
														F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
														mBase = m.M
														v192 = m.ExcPending
														if v192 != 0 {
														} else {
															{
																m.ExcTag = uint32(v185)
																m.ExcVals[0] = uint64(v186)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 744, 4)))
														F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v153, v181)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															v185 = int32(m.ExcTag)
															v186 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v15
															F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v15+int32(8))
															mBase = m.M
															v192 = m.ExcPending
															if v192 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v185)
																	m.ExcVals[0] = uint64(v186)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v15+int32(8))
															mBase = m.M
															v197 = m.ExcPending
															if v197 != 0 {
																m.ExcPending = 0
																m.G0 = v15
																F__ZSt9terminatev(m)
																mBase = m.M
																v203 = m.ExcPending
																if v203 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))))
																if v204 != int32(1) {
																	m.G0 = v15 + int32(2768)
																	return
																} else {
																	v207 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 1))) = uint8(v207)
																	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4)))
																	F_my_free(m, v209)
																	mBase = m.M
																	v211 = m.ExcPending
																	if v211 != 0 {
																		m.ExcPending = 0
																		m.G0 = v15
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v217 = m.ExcPending
																		if v217 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		m.G0 = v15 + int32(2768)
																		return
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
func F__ZL15test_if_subpartP8st_orderS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = base.B2i32(l1 != v3)
	if l0 == v3 {
		v51 = v12
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v61
L2:
	;
	v61 = v51 ^ int32(1)
	goto L1
L3:
	;
	if l1 == int32(0) {
		v51 = v12
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v17 = l0
	v18 = l1
	goto L5
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v27)
	v29 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 2))) = uint16(v29)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32) int32)(m, v26, v24, v9+int32(13))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v51 = v45
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	if v35 == int32(0) {
		v61 = v3
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v44 = int32(0)
	v45 = base.B2i32(v43 != v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v46 == v44 {
		v51 = v45
		goto L2
	} else {
		goto L10
	}
L10:
	;
	if v43 != 0 {
		v17 = v46
		v18 = v43
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
}
func F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v361 int64
	_ = v361
	var v364 int64
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v403 int32
	_ = v403
	var v407 int64
	_ = v407
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v435 int32
	_ = v435
	var v438 int64
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v486 int32
	_ = v486
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v505 int32
	_ = v505
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(160)
	m.G0 = v16
	goto L5
L1:
	;
	m.G0 = v16 + int32(160)
	return v505
L2:
	;
	v496 = F__ZN2ib4warnD2Ev(m, v71)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L106
	} else {
		goto L108
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v505 = v96
	goto L1
L4:
	;
	v505 = int32(0)
	goto L1
L5:
	;
	v18 = F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m, l2, l0, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L106
	} else {
		goto L107
	}
L8:
	;
	if v18 == int32(0) {
		v505 = v5
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v25 = int32(base.Ui32(v23) >> (uint(int32(4)) % 32))
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v90 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v16+int32(152), v26, int32(2), int32(1), l0)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L7
	} else {
		goto L24
	}
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
	v34 = int32(72)
	v39 = v5
	goto L14
L12:
	;
	goto L13
L13:
	;
	v65 = v16 + int32(12)
	base.MemoryFill(m, v65, int32(0), int32(140))
	v71 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v65)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L7
	} else {
		goto L18
	}
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v34)), 0, 4)))
	if v43 == int32(-1) {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	v49 = v39 + int32(1)
	if v25 != v49 {
		v34 = v34 + int32(4)
		v39 = v49
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8800464)
	goto L19
L19:
	;
	v77 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v71, v16+int32(156))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v79 = int32(m.ExcTag)
	v80 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v83 = F__ZN2ib4warnD2Ev(m, v71)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	goto L2
L23:
	;
	{
		m.ExcTag = uint32(v79)
		m.ExcVals[0] = uint64(v80)
		m.ExcPending = 1
	}
	goto L7
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v90
	if v90 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v96 = F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m, v26, int32(60), l0, l1, int32(1), int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L7
	} else {
		goto L26
	}
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
	if v98 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
	if base.Ui32(v99) < base.Ui32(v98) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	if v96 == int32(0) {
		goto L4
	} else {
		goto L38
	}
L30:
	;
	goto L33
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4))) = v99 - v98
	goto L29
L33:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668956), int32(8595107), int32(487))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L37
	}
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v121) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v195&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L40:
	;
	v124 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v96, int32(16), 8))), uint64(v124))
	goto L39
L41:
	;
	goto L42
L42:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v129 = v127 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v129)
	if v127&int32(3) == int32(1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	goto L39
L44:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v135 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v143 = v140
	v144 = v135 << (uint(int32(3)) % 32)
	goto L46
L46:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v147 != v96 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L43
L48:
	;
	v179 = int32(8)
	v182 = v144 - v179
	if v182 != 0 {
		v143 = v143 + v179
		v144 = v182
		goto L46
	} else {
		goto L56
	}
L49:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(4))), 0, 4)))
	if v151&int32(6) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v151&int32(16) != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(4))), 0, 4))) = v151 | int32(16)
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v163&int32(8) != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v167 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v96, int32(16), 8)))))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v167) < base.Ui64(int64(2)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v175 = int32(8)
	goto L55
L54:
	;
	v175 = int32(0)
	goto L55
L55:
	;
	v176 = v168&int32(247) | v175
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v176)
	goto L39
L56:
	;
	goto L47
L57:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	v201 = int32(1)
	v203 = F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v200, v96, v201, v201)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L7
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v217 = int32(512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 24, 2))) = uint16(v217)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v220 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 38, 2))) = uint16(v220)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v223 = int32(14336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 40, 2))) = uint16(v223)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 40, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 42, 2))) = uint16(v226)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v229 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 44, 4))) = v229
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 48, 2))) = uint16(v220)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 50, 4))) = v229
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 54, 2))) = uint16(v220)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v243 = v241 - int32(94)
	if v243 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v205 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v205)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 516, 4))) = v203 - v207 - int32(7)
	v212 = int32(24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v212)
	goto L59
L61:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	base.MemoryFill(m, v244+int32(86), int32(0), v243)
	goto L63
L62:
	;
	goto L63
L63:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v253 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l0, v96, v249+int32(42), int32(86))
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L7
	} else {
		goto L64
	}
L64:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v259 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l0, v96, v255+int32(58), int32(0))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	F__Z9flst_initRK11buf_block_tPhP5mtr_t(m, v96, v261+int32(70), l0)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L7
	} else {
		goto L66
	}
L66:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
	v269 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v96, int32(70), v96, int32(44), v268, l0)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L7
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v269
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v275 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l0, v18, v272+v34, v274)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L7
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))) = v279 + int32(1)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 72, 8)))
	v285 = F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t(m, v96, v284, l0)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L7
	} else {
		goto L69
	}
L69:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(int32(base.Ui32(v288)>>(uint(int32(4))%32))) <= base.Ui32(v39) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8732413), int32(8703694), int32(1158))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L7
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 72, 8)))
	v300 = F___wrap_malloc(m, int32(216))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L7
	} else {
		goto L74
	}
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	if v300 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v304 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13)
	v505 = v304
	goto L1
L76:
	;
	goto L77
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 8))) = v298
	v310 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v39
	base.MemoryCopy(m, v300+int32(16), v283+int32(1612), int32(140))
	v319 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 184, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 160, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 156, 1))) = uint8(v319)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 172, 2))) = uint16(v285)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 164, 4))) = v297
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 192, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 176, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 168, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 200, 4))) = v319
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 180, 4))) = v297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v300
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 1528, 4)))
	if l2 != v335 {
		v505 = v96
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 1438, 1))))
	if v337 != int32(1) {
		goto L3
	} else {
		goto L79
	}
L79:
	;
	v340 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 156, 1))) = uint8(v340)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v345 = v342 + v285 + int32(21)
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v346&v340 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v464 = F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l0, v96, v459+v285+int32(22), int32(0))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L7
	} else {
		goto L105
	}
L81:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v351 == int32(1) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v354 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))) = uint8(v354)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 168, 4)))
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v361) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L83
L85:
	;
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v435&int32(1) != 0 {
		goto L80
	} else {
		goto L103
	}
L86:
	;
	v364 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v96, int32(16), 8))), uint64(v364))
	goto L85
L87:
	;
	goto L88
L88:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v369 = v367 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v369)
	if v367&int32(3) == int32(1) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	goto L85
L90:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v375 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v383 = v380
	v384 = v375 << (uint(int32(3)) % 32)
	goto L92
L92:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	if v387 != v96 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L89
L94:
	;
	v419 = int32(8)
	v422 = v384 - v419
	if v422 != 0 {
		v383 = v383 + v419
		v384 = v422
		goto L92
	} else {
		goto L102
	}
L95:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+int32(4))), 0, 4)))
	if v391&int32(6) == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	if v391&int32(16) != 0 {
		goto L89
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+int32(4))), 0, 4))) = v391 | int32(16)
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v403&int32(8) != 0 {
		goto L89
	} else {
		goto L98
	}
L98:
	;
	v407 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v96, int32(16), 8)))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v407) < base.Ui64(int64(2)) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v415 = int32(8)
	goto L101
L100:
	;
	v415 = int32(0)
	goto L101
L101:
	;
	v416 = v408&int32(247) | v415
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v416)
	goto L85
L102:
	;
	goto L93
L103:
	;
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	v439 = int32(1)
	v441 = v345 - v356
	v444 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v438, v96, v439, v439, v441&int32(65535))
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L7
	} else {
		goto L104
	}
L104:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))) = uint8(v446)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 516, 4))) = v444 - v448 - int32(7)
	v454 = v441 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v454)
	goto L80
L105:
	;
	goto L3
L106:
	;
	return int32(0)
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(44)
	v505 = int32(0)
	goto L1
}
func F__ZL15update_func_intP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
	return
}
func F__ZL15user_stats_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v6 = F__ZL15send_user_statsP3THDP7st_hashP5TABLE(m, l0, int32(27501328), v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
