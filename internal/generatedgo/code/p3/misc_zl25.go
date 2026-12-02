package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25add_found_match_trig_condP3THDP13st_join_tableP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v37 int64
	_ = v37
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v65 int64
	_ = v65
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v5 = int32(0)
	if l1 == l3 {
		return l2
	} else {
		v10 = m.G0
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v12 = F__ZL25add_found_match_trig_condP3THDP13st_join_tableP4ItemS2_(m, l0, v11, l2, l3)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				v85 = v5
				return v85
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v20 = F_alloc_root(m, v18, int32(136))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					m.ExcPending = 0
					m.G0 = v10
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
						v85 = v5
						return v85
					} else {
						v30 = F__ZN4ItemC2EP3THD(m, v20, l0)
						mBase = m.M
						v31 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 96, 4))) = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 1))) = uint8(v31)
						v37 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 104, 8))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4))) = v12
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16360184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 4))) = v30 + int32(88)
						v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))))
						v49 = v47 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))) = uint16(v49)
						v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16361128)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))) = uint16(v51)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 132, 4))) = l1 + int32(48)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 4))) = int32(16830828)
						v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16829928)
						v70 = v65 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v70)>>(uint(int64(32))%64))) != 0 {
							v75 = int32(-1)
						} else {
							v75 = base.I32_wrap_i64(v70)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v75
						F__ZN9Item_func15quick_fix_fieldEv(m, v30)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 300, 4)))
							m.T0[v80].(func(*base.Module, int32))(m, v30)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								v85 = v30
								return v85
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL25bka_range_seq_skip_recordPvS_Ph(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v6 == int32(1))
	}
}
func F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v11 = v9 << (uint(int64(32)) % 64)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v8 == int32(-1) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v20 = int32(8)
	v28 = int32(0)
	goto L3
L3:
	;
	v38 = base.AtomicRmwCmpxchg32(m, l1, int32(92), v28, v28+int32(1))
	if v28 != v38 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v44 = v42 & int32(-536870912)
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	if base.Ui32(v38) < base.Ui32(int32(536870912)) {
		v28 = v38
		goto L3
	} else {
		goto L8
	}
L6:
	;
	v42 = v28
	goto L7
L7:
	;
	goto L4
L8:
	;
	v42 = v38
	goto L7
L9:
	;
	if v44 != int32(536870912) {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t(m, v11|base.I64_extend_i32_u(int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v20)%32))^base.I32_rotr(v12, v20)), l1, l2)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L13
	} else {
		goto L16
	}
L12:
	;
	v47 = F__ZN11fil_space_t19acquire_and_prepareEv(m, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	if v47 == int32(0) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	goto L1
L17:
	;
	return
L18:
	;
	v67 = int32(8)
	v75 = int32(0)
	goto L19
L19:
	;
	v85 = base.AtomicRmwCmpxchg32(m, l1, int32(92), v75, v75+int32(1))
	if v75 != v85 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v91 = v89 & int32(-536870912)
	if v91 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	if base.Ui32(v85) < base.Ui32(int32(536870912)) {
		v75 = v85
		goto L19
	} else {
		goto L24
	}
L22:
	;
	v89 = v75
	goto L23
L23:
	;
	goto L20
L24:
	;
	v89 = v85
	goto L23
L25:
	;
	if v91 != int32(536870912) {
		goto L17
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t(m, v11|base.I64_extend_i32_u(int32(base.Ui32((v8^base.I32_rotr(v8, int32(16)))&int32(-16711936))>>(uint(v67)%32))^base.I32_rotr(v8, v67)), l1, l2)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L13
	} else {
		goto L31
	}
L28:
	;
	v94 = F__ZN11fil_space_t19acquire_and_prepareEv(m, l1)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	if v94 == int32(0) {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	goto L17
}
func F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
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
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 556, 4)))
	switch v10 - int32(1) {
	case 0:
		v13 = int32(3)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
		if v15 == int32(1) {
			v86 = v13
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2453, 1))))
			if v18 == int32(0) {
				v86 = v13
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
				if v21 == int32(2) {
					v86 = v13
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					switch v26 - int32(5) {
					case 0, 3:
						v86 = v13
					default:
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(2))%32))), 27473744, 4)))
						if v32&int32(1) != 0 {
							v86 = int32(6)
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
							if v35 != 0 {
								v86 = int32(6)
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
								if v36 < int32(2) {
									v86 = v13
								} else {
									v86 = int32(6)
								}
							}
						}
					}
				}
			}
		}
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
		v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 364, 4)))
		v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v88, l0, v86)
		mBase = m.M
		v92 = m.ExcPending
		if v92 != 0 {
			return int32(0)
		} else {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
			if v91 != 0 {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
				m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v94, v91, int32(0))
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					v119 = int32(1)
					m.G0 = v8 + int32(16)
					return v119
				}
			} else {
				v101 = int32(0)
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
				if v102 == v101 {
					v119 = v101
					m.G0 = v8 + int32(16)
					return v119
				} else {
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
					if v105 == int32(0) {
						v119 = v101
						m.G0 = v8 + int32(16)
						return v119
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
						v111 = F__ZN7handler16ha_external_lockEP3THDi(m, v108, v109, int32(2))
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
							return int32(0)
						} else {
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4))) = int32(0)
							v119 = v101
							m.G0 = v8 + int32(16)
							return v119
						}
					}
				}
			}
		}
	default:
		v41 = v10
		if v41 < int32(7) {
			v86 = v41
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 364, 4)))
			v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v88, l0, v86)
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int32(0)
			} else {
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
				if v91 != 0 {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
					m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v94, v91, int32(0))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						v119 = int32(1)
						m.G0 = v8 + int32(16)
						return v119
					}
				} else {
					v101 = int32(0)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
					if v102 == v101 {
						v119 = v101
						m.G0 = v8 + int32(16)
						return v119
					} else {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
						if v105 == int32(0) {
							v119 = v101
							m.G0 = v8 + int32(16)
							return v119
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
							v111 = F__ZN7handler16ha_external_lockEP3THDi(m, v108, v109, int32(2))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4))) = int32(0)
								v119 = v101
								m.G0 = v8 + int32(16)
								return v119
							}
						}
					}
				}
			}
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 552, 4)))
			if int32(6) < v45 {
				v86 = v41
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 364, 4)))
				v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v88, l0, v86)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
					if v91 != 0 {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
						m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v94, v91, int32(0))
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							v119 = int32(1)
							m.G0 = v8 + int32(16)
							return v119
						}
					} else {
						v101 = int32(0)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
						if v102 == v101 {
							v119 = v101
							m.G0 = v8 + int32(16)
							return v119
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
							if v105 == int32(0) {
								v119 = v101
								m.G0 = v8 + int32(16)
								return v119
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
								v111 = F__ZN7handler16ha_external_lockEP3THDi(m, v108, v109, int32(2))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4))) = int32(0)
									v119 = v101
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						}
					}
				}
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4)))
				if v48 == int32(0) {
					v77 = int32(8951523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
					F_my_error(m, int32(1099), int32(0), v8)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v119 = int32(1)
						m.G0 = v8 + int32(16)
						return v119
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 184, 1))))
					if v53 == int32(0) {
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v52)), 0, 1))))
						if v57 == int32(0) {
							v77 = v48
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
							F_my_error(m, int32(1099), int32(0), v8)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v119 = int32(1)
								m.G0 = v8 + int32(16)
								return v119
							}
						} else {
							v61 = v44 + int32(168)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4)))
							if base.Ui32(v62) <= base.Ui32(v52) {
								v66 = F__ZN13Binary_string11realloc_rawEm(m, v61, v52+int32(1))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									if v66 != 0 {
									} else {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										v71 = v70
										v73 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
									}
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v77 = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
									F_my_error(m, int32(1099), int32(0), v8)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										v119 = int32(1)
										m.G0 = v8 + int32(16)
										return v119
									}
								}
							} else {
								v71 = v48
								v73 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v77 = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
								F_my_error(m, int32(1099), int32(0), v8)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v119 = int32(1)
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						}
					} else {
						v61 = v44 + int32(168)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4)))
						if base.Ui32(v62) <= base.Ui32(v52) {
							v66 = F__ZN13Binary_string11realloc_rawEm(m, v61, v52+int32(1))
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								if v66 != 0 {
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v71 = v70
									v73 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
								}
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v77 = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
								F_my_error(m, int32(1099), int32(0), v8)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v119 = int32(1)
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						} else {
							v71 = v48
							v73 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v77 = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
							F_my_error(m, int32(1099), int32(0), v8)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v119 = int32(1)
								m.G0 = v8 + int32(16)
								return v119
							}
						}
					}
				}
			}
		}
	case 9:
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7528, 4)))
		v41 = v40
		if v41 < int32(7) {
			v86 = v41
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 364, 4)))
			v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v88, l0, v86)
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int32(0)
			} else {
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
				if v91 != 0 {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
					m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v94, v91, int32(0))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						v119 = int32(1)
						m.G0 = v8 + int32(16)
						return v119
					}
				} else {
					v101 = int32(0)
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
					if v102 == v101 {
						v119 = v101
						m.G0 = v8 + int32(16)
						return v119
					} else {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
						if v105 == int32(0) {
							v119 = v101
							m.G0 = v8 + int32(16)
							return v119
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
							v111 = F__ZN7handler16ha_external_lockEP3THDi(m, v108, v109, int32(2))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4))) = int32(0)
								v119 = v101
								m.G0 = v8 + int32(16)
								return v119
							}
						}
					}
				}
			}
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 552, 4)))
			if int32(6) < v45 {
				v86 = v41
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 364, 4)))
				v91 = m.T0[v90].(func(*base.Module, int32, int32, int32) int32)(m, v88, l0, v86)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
					if v91 != 0 {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
						m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v94, v91, int32(0))
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							return int32(0)
						} else {
							v119 = int32(1)
							m.G0 = v8 + int32(16)
							return v119
						}
					} else {
						v101 = int32(0)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
						if v102 == v101 {
							v119 = v101
							m.G0 = v8 + int32(16)
							return v119
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
							if v105 == int32(0) {
								v119 = v101
								m.G0 = v8 + int32(16)
								return v119
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 32, 4)))
								v111 = F__ZN7handler16ha_external_lockEP3THDi(m, v108, v109, int32(2))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 156, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 32, 4))) = int32(0)
									v119 = v101
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						}
					}
				}
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 168, 4)))
				if v48 == int32(0) {
					v77 = int32(8951523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
					F_my_error(m, int32(1099), int32(0), v8)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v119 = int32(1)
						m.G0 = v8 + int32(16)
						return v119
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 184, 1))))
					if v53 == int32(0) {
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v52)), 0, 1))))
						if v57 == int32(0) {
							v77 = v48
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
							F_my_error(m, int32(1099), int32(0), v8)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v119 = int32(1)
								m.G0 = v8 + int32(16)
								return v119
							}
						} else {
							v61 = v44 + int32(168)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4)))
							if base.Ui32(v62) <= base.Ui32(v52) {
								v66 = F__ZN13Binary_string11realloc_rawEm(m, v61, v52+int32(1))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									if v66 != 0 {
									} else {
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										v71 = v70
										v73 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
									}
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v77 = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
									F_my_error(m, int32(1099), int32(0), v8)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										v119 = int32(1)
										m.G0 = v8 + int32(16)
										return v119
									}
								}
							} else {
								v71 = v48
								v73 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v77 = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
								F_my_error(m, int32(1099), int32(0), v8)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v119 = int32(1)
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						}
					} else {
						v61 = v44 + int32(168)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 176, 4)))
						if base.Ui32(v62) <= base.Ui32(v52) {
							v66 = F__ZN13Binary_string11realloc_rawEm(m, v61, v52+int32(1))
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								if v66 != 0 {
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v71 = v70
									v73 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
								}
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v77 = v75
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
								F_my_error(m, int32(1099), int32(0), v8)
								mBase = m.M
								v83 = m.ExcPending
								if v83 != 0 {
									return int32(0)
								} else {
									v119 = int32(1)
									m.G0 = v8 + int32(16)
									return v119
								}
							}
						} else {
							v71 = v48
							v73 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v52)), 0, 1))) = uint8(v73)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v77 = v75
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v77
							F_my_error(m, int32(1099), int32(0), v8)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v119 = int32(1)
								m.G0 = v8 + int32(16)
								return v119
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL25eliminate_tables_for_listP4JOINP4ListI10TABLE_LISTEyP4ItemyP17Json_writer_array(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v104
	v108 = int32(0)
	if l3 == v108 {
		v126 = v108
		goto L33
	} else {
		goto L34
	}
L2:
	;
	v100 = v19
	v103 = int32(1)
	v104 = l1
	goto L1
L3:
	;
	goto L4
L4:
	;
	v31 = v20
	v32 = v19
	v35 = int32(1)
	v37 = int64(0)
	goto L5
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v100 = v91
	v103 = v89
	v104 = v32
	goto L1
L7:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 != 0 {
		v31 = v92
		v32 = v91
		v35 = v89
		v37 = v90
		goto L5
	} else {
		goto L32
	}
L8:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 236, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int64)(m, v77)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L15
	} else {
		goto L31
	}
L9:
	;
	v39 = l4 | v37
	if l3 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 68, 4)))
	if v74 == int32(0) {
		v89 = v35
		v90 = v37
		goto L7
	} else {
		goto L30
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 236, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int64)(m, l3)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v47 = v39
	goto L14
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 600, 4)))
	if v48 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	return int32(0)
L16:
	;
	v47 = v42 | v39
	goto L14
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	v77 = v73
	v80 = v71
	goto L8
L18:
	;
	F__ZL18mark_as_eliminatedP4JOINP10TABLE_LISTP17Json_writer_array(m, l0, v31, l5)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L29
	}
L19:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	v51 = F__ZL25eliminate_tables_for_listP4JOINP4ListI10TABLE_LISTEyP4ItemyP17Json_writer_array(m, l0, v48, v49, v50, v47, l5)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L15
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 440, 8)))
	if v47&v55 != int64(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	if v51 != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v71 = int32(0)
	goto L17
L24:
	;
	v71 = int32(0)
	goto L17
L25:
	;
	goto L26
L26:
	;
	v60 = int32(0)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	v63 = F__ZL21check_func_dependencyP4JOINyP13List_iteratorI10TABLE_LISTEPS2_P4Item(m, l0, v55, v60, v31, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L15
	} else {
		goto L27
	}
L27:
	;
	if v63 == int32(0) {
		v71 = v60
		goto L17
	} else {
		goto L28
	}
L28:
	;
	goto L18
L29:
	;
	v71 = v35
	goto L17
L30:
	;
	v77 = v74
	v80 = v35
	goto L8
L31:
	;
	v89 = v80
	v90 = v83 | v37
	goto L7
L32:
	;
	goto L6
L33:
	;
	m.G0 = v16 + int32(16)
	return v126
L34:
	;
	if l2&l4 != int64(0) {
		v126 = v108
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if v103&int32(1) == int32(0) {
		v126 = v108
		goto L33
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = l1
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v124 = F__ZL21check_func_dependencyP4JOINyP13List_iteratorI10TABLE_LISTEPS2_P4Item(m, l0, l2&(v119^int64(-1)), v16, int32(0), l3)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	v126 = v124
	goto L33
}
func F__ZL25ibb_file_hash_initializerP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v4
	v6 = int32(8)
	v7 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(8), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 8))), uint64(v7))
	v10 = int32(16)
	v11 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v11))
	v14 = int32(24)
	v15 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(24), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(24), 8))), uint64(v15))
	v18 = int32(32)
	v19 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(32), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(32), 8))), uint64(v19))
	return
}
func F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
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
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int64
	_ = v119
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v151 int32
	_ = v151
	var v174 int32
	_ = v174
	if l4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v174
L2:
	;
	v174 = int32(0)
	goto L1
L3:
	;
	v18 = l4 << (uint(int32(2)) % 32)
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = l3
	v25 = v18
	goto L7
L5:
	;
	goto L6
L6:
	;
	v50 = l3
	goto L11
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v38 = l2 + v35*int32(120)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
	if v39 != int32(2) {
		v174 = v38
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v42 = int32(4)
	v45 = v25 - v42
	if v45 != 0 {
		v24 = v24 + v42
		v25 = v45
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v64 = l2 + v61*int32(120)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
	if base.Ui32(v65) < base.Ui32(l1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L2
L13:
	;
	v151 = v50 + int32(4)
	if v151 != l3+v18 {
		v50 = v151
		goto L11
	} else {
		goto L35
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 64, 4)))
	if v67 == int32(2) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v79 = int32(0)
	v80 = l0
	v81 = l1
	goto L16
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 72, 4)))
	v86 = v85 + v79
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 152, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v174 = v64
	goto L1
L18:
	;
	return int32(0)
L19:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 124, 4)))
	if v95 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v96 != int32(1) {
		goto L13
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 240, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	if v101 == int32(15) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 148, 4)))
	v108 = v90 - v106
	goto L27
L26:
	;
	v108 = v90
	goto L27
L27:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(12))), 0, 4)))
	if base.Ui32(v111) < base.Ui32(v108) {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v114 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v115 = F_strlen(m, v114)
	mBase = m.M
	v117 = v115
	goto L31
L30:
	;
	v117 = int32(0)
	goto L31
L31:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 8)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v119), base.I32_wrap_i64(int64(base.Ui64(v119)>>(uint(int64(32))%64))), v114, v117, int32(0))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L18
	} else {
		goto L32
	}
L32:
	;
	if v128 != 0 {
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v135 = v81 - int32(1)
	if v135 != 0 {
		v79 = v79 + int32(28)
		v80 = v80 + int32(4)
		v81 = v135
		goto L16
	} else {
		goto L34
	}
L34:
	;
	goto L17
L35:
	;
	goto L12
}
func F__ZL25list_open_tables_callbackPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	if l0 != 0 {
		v8 = F_strlen(m, l0)
		mBase = m.M
		v10 = v8
	} else {
		v10 = int32(0)
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v13, base.I32_wrap_i64(v14), base.I32_wrap_i64(int64(base.Ui64(v14)>>(uint(int64(32))%64))), l0, v10, int32(0))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				return int32(0)
			} else {
				v30 = l0 + v10 + int32(1)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if v31 != 0 {
					v33 = F_wild_compare(m, v30, v31, int32(0))
					mBase = m.M
					if v33 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v10
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l0
						v36 = F_strlen(m, v30)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = base.I64_extend_i32_u(v30) | base.I64_extend_i32_u(v36)<<(uint(int64(32))%64)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
						v50 = F_alloc_root(m, v46, v47+int32(20))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v50
							if v50 == int32(0) {
								return int32(1)
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								v61 = v59 + int32(20)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v61
								if (v61^l0)&int32(3) != 0 {
									v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									v146 = v61
									v147 = l0
									v148 = v68
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
									if v148&int32(255) == int32(0) {
										v175 = v146
									} else {
										v159 = v147 + int32(1)
										v160 = v146
										for {
											v161 = int32(1)
											v162 = v160 + v161
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
											if v163 != 0 {
												v159 = v159 + v161
												v160 = v162
												continue
											} else {
												break
											}
											break
										}
										v170 = v162
										v175 = v170
									}
								} else {
									if l0&int32(3) == int32(0) {
										v117 = v61
										v118 = l0
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
										v125 = int32(-2139062144)
										if (int32(16843008)-v122|v122)&v125 != v125 {
											v146 = v117
											v147 = v118
											v148 = v122
										} else {
											v129 = v117
											v130 = v118
											v131 = v122
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
												v134 = int32(4)
												v135 = v129 + v134
												v138 = v130 + v134
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
												v142 = int32(-2139062144)
												if (int32(16843008)-v139|v139)&v142 == v142 {
													v129 = v135
													v130 = v138
													v131 = v139
													continue
												} else {
													break
												}
												break
											}
											v146 = v135
											v147 = v138
											v148 = v139
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
										if v148&int32(255) == int32(0) {
											v175 = v146
										} else {
											v159 = v147 + int32(1)
											v160 = v146
											for {
												v161 = int32(1)
												v162 = v160 + v161
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
												if v163 != 0 {
													v159 = v159 + v161
													v160 = v162
													continue
												} else {
													break
												}
												break
											}
											v170 = v162
											v175 = v170
										}
									} else {
										v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v73)
										if v73 == int32(0) {
											v175 = v61
										} else {
											v78 = v59 + int32(21)
											v80 = l0 + int32(1)
											if v80&int32(3) == int32(0) {
												v117 = v78
												v118 = v80
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
												v125 = int32(-2139062144)
												if (int32(16843008)-v122|v122)&v125 != v125 {
													v146 = v117
													v147 = v118
													v148 = v122
												} else {
													v129 = v117
													v130 = v118
													v131 = v122
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
														v134 = int32(4)
														v135 = v129 + v134
														v138 = v130 + v134
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
														v142 = int32(-2139062144)
														if (int32(16843008)-v139|v139)&v142 == v142 {
															v129 = v135
															v130 = v138
															v131 = v139
															continue
														} else {
															break
														}
														break
													}
													v146 = v135
													v147 = v138
													v148 = v139
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
												if v148&int32(255) == int32(0) {
													v175 = v146
												} else {
													v159 = v147 + int32(1)
													v160 = v146
													for {
														v161 = int32(1)
														v162 = v160 + v161
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
														if v163 != 0 {
															v159 = v159 + v161
															v160 = v162
															continue
														} else {
															break
														}
														break
													}
													v170 = v162
													v175 = v170
												}
											} else {
												v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v85)
												if v85 == int32(0) {
													v170 = v78
													v175 = v170
												} else {
													v90 = v59 + int32(22)
													v92 = l0 + int32(2)
													if v92&int32(3) == int32(0) {
														v117 = v90
														v118 = v92
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
														v125 = int32(-2139062144)
														if (int32(16843008)-v122|v122)&v125 != v125 {
															v146 = v117
															v147 = v118
															v148 = v122
														} else {
															v129 = v117
															v130 = v118
															v131 = v122
															for {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																v134 = int32(4)
																v135 = v129 + v134
																v138 = v130 + v134
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																v142 = int32(-2139062144)
																if (int32(16843008)-v139|v139)&v142 == v142 {
																	v129 = v135
																	v130 = v138
																	v131 = v139
																	continue
																} else {
																	break
																}
																break
															}
															v146 = v135
															v147 = v138
															v148 = v139
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
														if v148&int32(255) == int32(0) {
															v175 = v146
														} else {
															v159 = v147 + int32(1)
															v160 = v146
															for {
																v161 = int32(1)
																v162 = v160 + v161
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																if v163 != 0 {
																	v159 = v159 + v161
																	v160 = v162
																	continue
																} else {
																	break
																}
																break
															}
															v170 = v162
															v175 = v170
														}
													} else {
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
														if v97 == int32(0) {
															v170 = v90
															v175 = v170
														} else {
															v101 = int32(3)
															v102 = v59 + int32(23)
															v104 = l0 + v101
															if v104&v101 == int32(0) {
																v117 = v102
																v118 = v104
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
																v125 = int32(-2139062144)
																if (int32(16843008)-v122|v122)&v125 != v125 {
																	v146 = v117
																	v147 = v118
																	v148 = v122
																} else {
																	v129 = v117
																	v130 = v118
																	v131 = v122
																	for {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																		v134 = int32(4)
																		v135 = v129 + v134
																		v138 = v130 + v134
																		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																		v142 = int32(-2139062144)
																		if (int32(16843008)-v139|v139)&v142 == v142 {
																			v129 = v135
																			v130 = v138
																			v131 = v139
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v146 = v135
																	v147 = v138
																	v148 = v139
																}
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
																if v148&int32(255) == int32(0) {
																	v175 = v146
																} else {
																	v159 = v147 + int32(1)
																	v160 = v146
																	for {
																		v161 = int32(1)
																		v162 = v160 + v161
																		v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																		if v163 != 0 {
																			v159 = v159 + v161
																			v160 = v162
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v170 = v162
																	v175 = v170
																}
															} else {
																v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v109)
																if v109 == int32(0) {
																	v170 = v102
																	v175 = v170
																} else {
																	v117 = v59 + int32(24)
																	v118 = l0 + int32(4)
																	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
																	v125 = int32(-2139062144)
																	if (int32(16843008)-v122|v122)&v125 != v125 {
																		v146 = v117
																		v147 = v118
																		v148 = v122
																	} else {
																		v129 = v117
																		v130 = v118
																		v131 = v122
																		for {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																			v134 = int32(4)
																			v135 = v129 + v134
																			v138 = v130 + v134
																			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																			v142 = int32(-2139062144)
																			if (int32(16843008)-v139|v139)&v142 == v142 {
																				v129 = v135
																				v130 = v138
																				v131 = v139
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v146 = v135
																		v147 = v138
																		v148 = v139
																	}
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
																	if v148&int32(255) == int32(0) {
																		v175 = v146
																	} else {
																		v159 = v147 + int32(1)
																		v160 = v146
																		for {
																			v161 = int32(1)
																			v162 = v160 + v161
																			v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																			if v163 != 0 {
																				v159 = v159 + v161
																				v160 = v162
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v170 = v162
																		v175 = v170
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
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
								v179 = v175 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v179
								v181 = F___stpcpy(m, v179, v30)
								mBase = m.M
								v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4))) = int32(0)
								v187 = l0 + int32(400)
								v188 = F___pthread_mutex_lock(m, v187)
								mBase = m.M
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
								if v189 != 0 {
									v190 = v189
									for {
										v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 4)))
										if v198 != 0 {
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v201 + int32(1)
										} else {
										}
										if v197 != 0 {
											v190 = v197
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v213 = F___pthread_mutex_unlock(m, v187)
								mBase = m.M
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
								v216 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 16, 4))) = v216
								v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4))) = v219
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v216
								return int32(0)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v10
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l0
					v36 = F_strlen(m, v30)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = base.I64_extend_i32_u(v30) | base.I64_extend_i32_u(v36)<<(uint(int64(32))%64)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
					v50 = F_alloc_root(m, v46, v47+int32(20))
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v50
						if v50 == int32(0) {
							return int32(1)
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v61 = v59 + int32(20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v61
							if (v61^l0)&int32(3) != 0 {
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								v146 = v61
								v147 = l0
								v148 = v68
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
								if v148&int32(255) == int32(0) {
									v175 = v146
								} else {
									v159 = v147 + int32(1)
									v160 = v146
									for {
										v161 = int32(1)
										v162 = v160 + v161
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
										if v163 != 0 {
											v159 = v159 + v161
											v160 = v162
											continue
										} else {
											break
										}
										break
									}
									v170 = v162
									v175 = v170
								}
							} else {
								if l0&int32(3) == int32(0) {
									v117 = v61
									v118 = l0
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v125 = int32(-2139062144)
									if (int32(16843008)-v122|v122)&v125 != v125 {
										v146 = v117
										v147 = v118
										v148 = v122
									} else {
										v129 = v117
										v130 = v118
										v131 = v122
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
											v134 = int32(4)
											v135 = v129 + v134
											v138 = v130 + v134
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
											v142 = int32(-2139062144)
											if (int32(16843008)-v139|v139)&v142 == v142 {
												v129 = v135
												v130 = v138
												v131 = v139
												continue
											} else {
												break
											}
											break
										}
										v146 = v135
										v147 = v138
										v148 = v139
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
									if v148&int32(255) == int32(0) {
										v175 = v146
									} else {
										v159 = v147 + int32(1)
										v160 = v146
										for {
											v161 = int32(1)
											v162 = v160 + v161
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
											if v163 != 0 {
												v159 = v159 + v161
												v160 = v162
												continue
											} else {
												break
											}
											break
										}
										v170 = v162
										v175 = v170
									}
								} else {
									v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v73)
									if v73 == int32(0) {
										v175 = v61
									} else {
										v78 = v59 + int32(21)
										v80 = l0 + int32(1)
										if v80&int32(3) == int32(0) {
											v117 = v78
											v118 = v80
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
											v125 = int32(-2139062144)
											if (int32(16843008)-v122|v122)&v125 != v125 {
												v146 = v117
												v147 = v118
												v148 = v122
											} else {
												v129 = v117
												v130 = v118
												v131 = v122
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
													v134 = int32(4)
													v135 = v129 + v134
													v138 = v130 + v134
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
													v142 = int32(-2139062144)
													if (int32(16843008)-v139|v139)&v142 == v142 {
														v129 = v135
														v130 = v138
														v131 = v139
														continue
													} else {
														break
													}
													break
												}
												v146 = v135
												v147 = v138
												v148 = v139
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
											if v148&int32(255) == int32(0) {
												v175 = v146
											} else {
												v159 = v147 + int32(1)
												v160 = v146
												for {
													v161 = int32(1)
													v162 = v160 + v161
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
													if v163 != 0 {
														v159 = v159 + v161
														v160 = v162
														continue
													} else {
														break
													}
													break
												}
												v170 = v162
												v175 = v170
											}
										} else {
											v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v85)
											if v85 == int32(0) {
												v170 = v78
												v175 = v170
											} else {
												v90 = v59 + int32(22)
												v92 = l0 + int32(2)
												if v92&int32(3) == int32(0) {
													v117 = v90
													v118 = v92
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
													v125 = int32(-2139062144)
													if (int32(16843008)-v122|v122)&v125 != v125 {
														v146 = v117
														v147 = v118
														v148 = v122
													} else {
														v129 = v117
														v130 = v118
														v131 = v122
														for {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
															v134 = int32(4)
															v135 = v129 + v134
															v138 = v130 + v134
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
															v142 = int32(-2139062144)
															if (int32(16843008)-v139|v139)&v142 == v142 {
																v129 = v135
																v130 = v138
																v131 = v139
																continue
															} else {
																break
															}
															break
														}
														v146 = v135
														v147 = v138
														v148 = v139
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
													if v148&int32(255) == int32(0) {
														v175 = v146
													} else {
														v159 = v147 + int32(1)
														v160 = v146
														for {
															v161 = int32(1)
															v162 = v160 + v161
															v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
															if v163 != 0 {
																v159 = v159 + v161
																v160 = v162
																continue
															} else {
																break
															}
															break
														}
														v170 = v162
														v175 = v170
													}
												} else {
													v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
													if v97 == int32(0) {
														v170 = v90
														v175 = v170
													} else {
														v101 = int32(3)
														v102 = v59 + int32(23)
														v104 = l0 + v101
														if v104&v101 == int32(0) {
															v117 = v102
															v118 = v104
															v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
															v125 = int32(-2139062144)
															if (int32(16843008)-v122|v122)&v125 != v125 {
																v146 = v117
																v147 = v118
																v148 = v122
															} else {
																v129 = v117
																v130 = v118
																v131 = v122
																for {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																	v134 = int32(4)
																	v135 = v129 + v134
																	v138 = v130 + v134
																	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																	v142 = int32(-2139062144)
																	if (int32(16843008)-v139|v139)&v142 == v142 {
																		v129 = v135
																		v130 = v138
																		v131 = v139
																		continue
																	} else {
																		break
																	}
																	break
																}
																v146 = v135
																v147 = v138
																v148 = v139
															}
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
															if v148&int32(255) == int32(0) {
																v175 = v146
															} else {
																v159 = v147 + int32(1)
																v160 = v146
																for {
																	v161 = int32(1)
																	v162 = v160 + v161
																	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																	if v163 != 0 {
																		v159 = v159 + v161
																		v160 = v162
																		continue
																	} else {
																		break
																	}
																	break
																}
																v170 = v162
																v175 = v170
															}
														} else {
															v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v109)
															if v109 == int32(0) {
																v170 = v102
																v175 = v170
															} else {
																v117 = v59 + int32(24)
																v118 = l0 + int32(4)
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
																v125 = int32(-2139062144)
																if (int32(16843008)-v122|v122)&v125 != v125 {
																	v146 = v117
																	v147 = v118
																	v148 = v122
																} else {
																	v129 = v117
																	v130 = v118
																	v131 = v122
																	for {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																		v134 = int32(4)
																		v135 = v129 + v134
																		v138 = v130 + v134
																		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																		v142 = int32(-2139062144)
																		if (int32(16843008)-v139|v139)&v142 == v142 {
																			v129 = v135
																			v130 = v138
																			v131 = v139
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v146 = v135
																	v147 = v138
																	v148 = v139
																}
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
																if v148&int32(255) == int32(0) {
																	v175 = v146
																} else {
																	v159 = v147 + int32(1)
																	v160 = v146
																	for {
																		v161 = int32(1)
																		v162 = v160 + v161
																		v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																		if v163 != 0 {
																			v159 = v159 + v161
																			v160 = v162
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v170 = v162
																	v175 = v170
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
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
							v179 = v175 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v179
							v181 = F___stpcpy(m, v179, v30)
							mBase = m.M
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4))) = int32(0)
							v187 = l0 + int32(400)
							v188 = F___pthread_mutex_lock(m, v187)
							mBase = m.M
							v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
							if v189 != 0 {
								v190 = v189
								for {
									v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 4)))
									if v198 != 0 {
										v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v201 + int32(1)
									} else {
									}
									if v197 != 0 {
										v190 = v197
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v213 = F___pthread_mutex_unlock(m, v187)
							mBase = m.M
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
							v216 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 16, 4))) = v216
							v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4))) = v219
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v216
							return int32(0)
						}
					}
				}
			}
		}
	} else {
		v30 = l0 + v10 + int32(1)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		if v31 != 0 {
			v33 = F_wild_compare(m, v30, v31, int32(0))
			mBase = m.M
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v10
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l0
				v36 = F_strlen(m, v30)
				mBase = m.M
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = base.I64_extend_i32_u(v30) | base.I64_extend_i32_u(v36)<<(uint(int64(32))%64)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
				v50 = F_alloc_root(m, v46, v47+int32(20))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v50
					if v50 == int32(0) {
						return int32(1)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v61 = v59 + int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v61
						if (v61^l0)&int32(3) != 0 {
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							v146 = v61
							v147 = l0
							v148 = v68
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
							if v148&int32(255) == int32(0) {
								v175 = v146
							} else {
								v159 = v147 + int32(1)
								v160 = v146
								for {
									v161 = int32(1)
									v162 = v160 + v161
									v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
									if v163 != 0 {
										v159 = v159 + v161
										v160 = v162
										continue
									} else {
										break
									}
									break
								}
								v170 = v162
								v175 = v170
							}
						} else {
							if l0&int32(3) == int32(0) {
								v117 = v61
								v118 = l0
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								v125 = int32(-2139062144)
								if (int32(16843008)-v122|v122)&v125 != v125 {
									v146 = v117
									v147 = v118
									v148 = v122
								} else {
									v129 = v117
									v130 = v118
									v131 = v122
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
										v134 = int32(4)
										v135 = v129 + v134
										v138 = v130 + v134
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
										v142 = int32(-2139062144)
										if (int32(16843008)-v139|v139)&v142 == v142 {
											v129 = v135
											v130 = v138
											v131 = v139
											continue
										} else {
											break
										}
										break
									}
									v146 = v135
									v147 = v138
									v148 = v139
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
								if v148&int32(255) == int32(0) {
									v175 = v146
								} else {
									v159 = v147 + int32(1)
									v160 = v146
									for {
										v161 = int32(1)
										v162 = v160 + v161
										v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
										if v163 != 0 {
											v159 = v159 + v161
											v160 = v162
											continue
										} else {
											break
										}
										break
									}
									v170 = v162
									v175 = v170
								}
							} else {
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v73)
								if v73 == int32(0) {
									v175 = v61
								} else {
									v78 = v59 + int32(21)
									v80 = l0 + int32(1)
									if v80&int32(3) == int32(0) {
										v117 = v78
										v118 = v80
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
										v125 = int32(-2139062144)
										if (int32(16843008)-v122|v122)&v125 != v125 {
											v146 = v117
											v147 = v118
											v148 = v122
										} else {
											v129 = v117
											v130 = v118
											v131 = v122
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
												v134 = int32(4)
												v135 = v129 + v134
												v138 = v130 + v134
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
												v142 = int32(-2139062144)
												if (int32(16843008)-v139|v139)&v142 == v142 {
													v129 = v135
													v130 = v138
													v131 = v139
													continue
												} else {
													break
												}
												break
											}
											v146 = v135
											v147 = v138
											v148 = v139
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
										if v148&int32(255) == int32(0) {
											v175 = v146
										} else {
											v159 = v147 + int32(1)
											v160 = v146
											for {
												v161 = int32(1)
												v162 = v160 + v161
												v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
												if v163 != 0 {
													v159 = v159 + v161
													v160 = v162
													continue
												} else {
													break
												}
												break
											}
											v170 = v162
											v175 = v170
										}
									} else {
										v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v85)
										if v85 == int32(0) {
											v170 = v78
											v175 = v170
										} else {
											v90 = v59 + int32(22)
											v92 = l0 + int32(2)
											if v92&int32(3) == int32(0) {
												v117 = v90
												v118 = v92
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
												v125 = int32(-2139062144)
												if (int32(16843008)-v122|v122)&v125 != v125 {
													v146 = v117
													v147 = v118
													v148 = v122
												} else {
													v129 = v117
													v130 = v118
													v131 = v122
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
														v134 = int32(4)
														v135 = v129 + v134
														v138 = v130 + v134
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
														v142 = int32(-2139062144)
														if (int32(16843008)-v139|v139)&v142 == v142 {
															v129 = v135
															v130 = v138
															v131 = v139
															continue
														} else {
															break
														}
														break
													}
													v146 = v135
													v147 = v138
													v148 = v139
												}
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
												if v148&int32(255) == int32(0) {
													v175 = v146
												} else {
													v159 = v147 + int32(1)
													v160 = v146
													for {
														v161 = int32(1)
														v162 = v160 + v161
														v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
														if v163 != 0 {
															v159 = v159 + v161
															v160 = v162
															continue
														} else {
															break
														}
														break
													}
													v170 = v162
													v175 = v170
												}
											} else {
												v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
												if v97 == int32(0) {
													v170 = v90
													v175 = v170
												} else {
													v101 = int32(3)
													v102 = v59 + int32(23)
													v104 = l0 + v101
													if v104&v101 == int32(0) {
														v117 = v102
														v118 = v104
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
														v125 = int32(-2139062144)
														if (int32(16843008)-v122|v122)&v125 != v125 {
															v146 = v117
															v147 = v118
															v148 = v122
														} else {
															v129 = v117
															v130 = v118
															v131 = v122
															for {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																v134 = int32(4)
																v135 = v129 + v134
																v138 = v130 + v134
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																v142 = int32(-2139062144)
																if (int32(16843008)-v139|v139)&v142 == v142 {
																	v129 = v135
																	v130 = v138
																	v131 = v139
																	continue
																} else {
																	break
																}
																break
															}
															v146 = v135
															v147 = v138
															v148 = v139
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
														if v148&int32(255) == int32(0) {
															v175 = v146
														} else {
															v159 = v147 + int32(1)
															v160 = v146
															for {
																v161 = int32(1)
																v162 = v160 + v161
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																if v163 != 0 {
																	v159 = v159 + v161
																	v160 = v162
																	continue
																} else {
																	break
																}
																break
															}
															v170 = v162
															v175 = v170
														}
													} else {
														v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v109)
														if v109 == int32(0) {
															v170 = v102
															v175 = v170
														} else {
															v117 = v59 + int32(24)
															v118 = l0 + int32(4)
															v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
															v125 = int32(-2139062144)
															if (int32(16843008)-v122|v122)&v125 != v125 {
																v146 = v117
																v147 = v118
																v148 = v122
															} else {
																v129 = v117
																v130 = v118
																v131 = v122
																for {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																	v134 = int32(4)
																	v135 = v129 + v134
																	v138 = v130 + v134
																	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																	v142 = int32(-2139062144)
																	if (int32(16843008)-v139|v139)&v142 == v142 {
																		v129 = v135
																		v130 = v138
																		v131 = v139
																		continue
																	} else {
																		break
																	}
																	break
																}
																v146 = v135
																v147 = v138
																v148 = v139
															}
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
															if v148&int32(255) == int32(0) {
																v175 = v146
															} else {
																v159 = v147 + int32(1)
																v160 = v146
																for {
																	v161 = int32(1)
																	v162 = v160 + v161
																	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																	if v163 != 0 {
																		v159 = v159 + v161
																		v160 = v162
																		continue
																	} else {
																		break
																	}
																	break
																}
																v170 = v162
																v175 = v170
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
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
						v179 = v175 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v179
						v181 = F___stpcpy(m, v179, v30)
						mBase = m.M
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4))) = int32(0)
						v187 = l0 + int32(400)
						v188 = F___pthread_mutex_lock(m, v187)
						mBase = m.M
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
						if v189 != 0 {
							v190 = v189
							for {
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 4)))
								if v198 != 0 {
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v201 + int32(1)
								} else {
								}
								if v197 != 0 {
									v190 = v197
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v213 = F___pthread_mutex_unlock(m, v187)
						mBase = m.M
						v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
						v216 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 16, 4))) = v216
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4))) = v219
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v216
						return int32(0)
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v10
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = l0
			v36 = F_strlen(m, v30)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 520, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = base.I64_extend_i32_u(v30) | base.I64_extend_i32_u(v36)<<(uint(int64(32))%64)
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
			v50 = F_alloc_root(m, v46, v47+int32(20))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v50
				if v50 == int32(0) {
					return int32(1)
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
					v61 = v59 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v61
					if (v61^l0)&int32(3) != 0 {
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
						v146 = v61
						v147 = l0
						v148 = v68
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
						if v148&int32(255) == int32(0) {
							v175 = v146
						} else {
							v159 = v147 + int32(1)
							v160 = v146
							for {
								v161 = int32(1)
								v162 = v160 + v161
								v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
								if v163 != 0 {
									v159 = v159 + v161
									v160 = v162
									continue
								} else {
									break
								}
								break
							}
							v170 = v162
							v175 = v170
						}
					} else {
						if l0&int32(3) == int32(0) {
							v117 = v61
							v118 = l0
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							v125 = int32(-2139062144)
							if (int32(16843008)-v122|v122)&v125 != v125 {
								v146 = v117
								v147 = v118
								v148 = v122
							} else {
								v129 = v117
								v130 = v118
								v131 = v122
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
									v134 = int32(4)
									v135 = v129 + v134
									v138 = v130 + v134
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
									v142 = int32(-2139062144)
									if (int32(16843008)-v139|v139)&v142 == v142 {
										v129 = v135
										v130 = v138
										v131 = v139
										continue
									} else {
										break
									}
									break
								}
								v146 = v135
								v147 = v138
								v148 = v139
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
							if v148&int32(255) == int32(0) {
								v175 = v146
							} else {
								v159 = v147 + int32(1)
								v160 = v146
								for {
									v161 = int32(1)
									v162 = v160 + v161
									v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
									if v163 != 0 {
										v159 = v159 + v161
										v160 = v162
										continue
									} else {
										break
									}
									break
								}
								v170 = v162
								v175 = v170
							}
						} else {
							v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v73)
							if v73 == int32(0) {
								v175 = v61
							} else {
								v78 = v59 + int32(21)
								v80 = l0 + int32(1)
								if v80&int32(3) == int32(0) {
									v117 = v78
									v118 = v80
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									v125 = int32(-2139062144)
									if (int32(16843008)-v122|v122)&v125 != v125 {
										v146 = v117
										v147 = v118
										v148 = v122
									} else {
										v129 = v117
										v130 = v118
										v131 = v122
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
											v134 = int32(4)
											v135 = v129 + v134
											v138 = v130 + v134
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
											v142 = int32(-2139062144)
											if (int32(16843008)-v139|v139)&v142 == v142 {
												v129 = v135
												v130 = v138
												v131 = v139
												continue
											} else {
												break
											}
											break
										}
										v146 = v135
										v147 = v138
										v148 = v139
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
									if v148&int32(255) == int32(0) {
										v175 = v146
									} else {
										v159 = v147 + int32(1)
										v160 = v146
										for {
											v161 = int32(1)
											v162 = v160 + v161
											v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
											if v163 != 0 {
												v159 = v159 + v161
												v160 = v162
												continue
											} else {
												break
											}
											break
										}
										v170 = v162
										v175 = v170
									}
								} else {
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v85)
									if v85 == int32(0) {
										v170 = v78
										v175 = v170
									} else {
										v90 = v59 + int32(22)
										v92 = l0 + int32(2)
										if v92&int32(3) == int32(0) {
											v117 = v90
											v118 = v92
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
											v125 = int32(-2139062144)
											if (int32(16843008)-v122|v122)&v125 != v125 {
												v146 = v117
												v147 = v118
												v148 = v122
											} else {
												v129 = v117
												v130 = v118
												v131 = v122
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
													v134 = int32(4)
													v135 = v129 + v134
													v138 = v130 + v134
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
													v142 = int32(-2139062144)
													if (int32(16843008)-v139|v139)&v142 == v142 {
														v129 = v135
														v130 = v138
														v131 = v139
														continue
													} else {
														break
													}
													break
												}
												v146 = v135
												v147 = v138
												v148 = v139
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
											if v148&int32(255) == int32(0) {
												v175 = v146
											} else {
												v159 = v147 + int32(1)
												v160 = v146
												for {
													v161 = int32(1)
													v162 = v160 + v161
													v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
													if v163 != 0 {
														v159 = v159 + v161
														v160 = v162
														continue
													} else {
														break
													}
													break
												}
												v170 = v162
												v175 = v170
											}
										} else {
											v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
											if v97 == int32(0) {
												v170 = v90
												v175 = v170
											} else {
												v101 = int32(3)
												v102 = v59 + int32(23)
												v104 = l0 + v101
												if v104&v101 == int32(0) {
													v117 = v102
													v118 = v104
													v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
													v125 = int32(-2139062144)
													if (int32(16843008)-v122|v122)&v125 != v125 {
														v146 = v117
														v147 = v118
														v148 = v122
													} else {
														v129 = v117
														v130 = v118
														v131 = v122
														for {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
															v134 = int32(4)
															v135 = v129 + v134
															v138 = v130 + v134
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
															v142 = int32(-2139062144)
															if (int32(16843008)-v139|v139)&v142 == v142 {
																v129 = v135
																v130 = v138
																v131 = v139
																continue
															} else {
																break
															}
															break
														}
														v146 = v135
														v147 = v138
														v148 = v139
													}
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
													if v148&int32(255) == int32(0) {
														v175 = v146
													} else {
														v159 = v147 + int32(1)
														v160 = v146
														for {
															v161 = int32(1)
															v162 = v160 + v161
															v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
															if v163 != 0 {
																v159 = v159 + v161
																v160 = v162
																continue
															} else {
																break
															}
															break
														}
														v170 = v162
														v175 = v170
													}
												} else {
													v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v109)
													if v109 == int32(0) {
														v170 = v102
														v175 = v170
													} else {
														v117 = v59 + int32(24)
														v118 = l0 + int32(4)
														v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
														v125 = int32(-2139062144)
														if (int32(16843008)-v122|v122)&v125 != v125 {
															v146 = v117
															v147 = v118
															v148 = v122
														} else {
															v129 = v117
															v130 = v118
															v131 = v122
															for {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v131
																v134 = int32(4)
																v135 = v129 + v134
																v138 = v130 + v134
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
																v142 = int32(-2139062144)
																if (int32(16843008)-v139|v139)&v142 == v142 {
																	v129 = v135
																	v130 = v138
																	v131 = v139
																	continue
																} else {
																	break
																}
																break
															}
															v146 = v135
															v147 = v138
															v148 = v139
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v148)
														if v148&int32(255) == int32(0) {
															v175 = v146
														} else {
															v159 = v147 + int32(1)
															v160 = v146
															for {
																v161 = int32(1)
																v162 = v160 + v161
																v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))) = uint8(v163)
																if v163 != 0 {
																	v159 = v159 + v161
																	v160 = v162
																	continue
																} else {
																	break
																}
																break
															}
															v170 = v162
															v175 = v170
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
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
					v179 = v175 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v179
					v181 = F___stpcpy(m, v179, v30)
					mBase = m.M
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4))) = int32(0)
					v187 = l0 + int32(400)
					v188 = F___pthread_mutex_lock(m, v187)
					mBase = m.M
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
					if v189 != 0 {
						v190 = v189
						for {
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 32, 4)))
							if v198 != 0 {
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v201 + int32(1)
							} else {
							}
							if v197 != 0 {
								v190 = v197
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v213 = F___pthread_mutex_unlock(m, v187)
					mBase = m.M
					v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
					v216 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 16, 4))) = v216
					v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4)))
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1320, 4))) = v219
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v216
					return int32(0)
				}
			}
		}
	}
}
func F__ZL25mysql_stmt_execute_commonP3THDmPhS1_mbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v142 int32
	_ = v142
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v833 int32
	_ = v833
	var v844 int32
	_ = v844
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v860 int32
	_ = v860
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v910 int32
	_ = v910
	var v911 int64
	_ = v911
	var v914 int32
	_ = v914
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v991 int32
	_ = v991
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1040 int32
	_ = v1040
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1077 int32
	_ = v1077
	var v1078 int64
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1098 int64
	_ = v1098
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1131 int32
	_ = v1131
	v7 = l6
	v9 = int32(0)
	v19 = m.G0
	v21 = v19 + int32(-64)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = int32(18519724)
	v25, v25__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(44), v25, v25__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 2))) = uint16(v9)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	goto L2
L1:
	;
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 1))))
	if v1118 == int32(1) {
		goto L241
	} else {
		goto L242
	}
L2:
	;
	F__ZN3THD22reset_for_next_commandEb(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v1096
	v1098 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v1098
	goto L1
L4:
	;
	v1077 = int32(m.ExcTag)
	v1078 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 1))))
	if v1081 == int32(1) {
		goto L232
	} else {
		goto L233
	}
L5:
	;
	if l1 == int32(-1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v51 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4)))
	v51 = v35
	goto L6
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = l1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4)))
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
	if l1 == v38 {
		v51 = v37
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v45 = F_my_hash_search(m, l0+int32(5272), v19+int32(-48), int32(4))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
	if v48 != 0 {
		v51 = int32(0)
		goto L6
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5416, 4))) = v45
	v51 = v45
	goto L6
L18:
	;
	goto L17
L19:
	;
	v1055 = int32(0)
	F_my_error(m, int32(1835), v1055, v1055)
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		goto L4
	} else {
		goto L231
	}
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 806, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4))) = l0 + int32(1624)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4))) = v51
	if l5 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L21:
	;
	if l1 == int32(-1) {
		goto L19
	} else {
		goto L62
	}
L22:
	;
	v91 = v19 + int32(-48)
	v92 = base.I64_extend_i32_u(l1)
	v100 = m.G0
	v102 = v100 - int32(80)
	if int64(0) <= v92 {
		goto L39
	} else {
		goto L40
	}
L23:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	if v57 != int32(1) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(280))), 0, 4)))
	if v63 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v70 = int32(base.Ui32(v63+int32(7)) >> (uint(int32(3)) % 32))
	if l5 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v73 = int32(0)
	goto L29
L28:
	;
	v73 = v70 + int32(1)
	goto L29
L29:
	;
	v74 = l3 - l2
	if l5 != 0 {
		v83 = v7
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if v83 == int32(0) {
		goto L21
	} else {
		goto L34
	}
L31:
	;
	if base.Ui32(v74) < base.Ui32(v73) {
		v83 = v7
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v70)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v77) {
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v83 = base.B2i32(v77 != int32(0))
	goto L30
L34:
	;
	if base.Ui32(v73+v63<<(uint(int32(1))%32)) <= base.Ui32(v74) {
		goto L20
	} else {
		goto L35
	}
L35:
	;
	goto L19
L36:
	;
	v207 = v200 - (v19 + int32(-48))
	v210 = F__Z11alloc_queryP3THDPKcm(m, l0, v91, v207+int32(1))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L4
	} else {
		goto L57
	}
L37:
	;
	goto L36
L38:
	;
	v121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 64, 1))) = uint8(v121)
	v124 = v102 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v92) {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	if v92 != int64(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L39
L42:
	;
	v115 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))) = uint16(v115)
	v200 = v19 + int32(-47)
	goto L37
L43:
	;
	v187 = v91 - int32(1)
	v188 = v179
	goto L54
L44:
	;
	v127 = v92
	v130 = v124
	goto L47
L45:
	;
	v148 = v92
	v151 = v124
	goto L46
L46:
	;
	v158 = base.I32_wrap_i64(v148)
	v159 = v151
	goto L51
L47:
	;
	v135 = v130 - int32(1)
	v137 = base.I64_div_u_s(v127, int64(10))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v127+v137*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v142)
	if base.Ui64(int64(21474836479)) < base.Ui64(v127) {
		v127 = v137
		v130 = v135
		goto L47
	} else {
		goto L49
	}
L48:
	;
	if base.Ui64(v127) < base.Ui64(int64(10)) {
		v179 = v135
		goto L43
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v148 = v137
	v151 = v135
	goto L46
L51:
	;
	v164 = v159 - int32(1)
	v166 = base.I32_div_u_s(v158, int32(10))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v166*int32(246)+v158)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v172)
	if base.Ui32(int32(9)) < base.Ui32(v158) {
		v158 = v166
		v159 = v164
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v179 = v164
	goto L43
L53:
	;
	goto L52
L54:
	;
	v192 = int32(1)
	v193 = v187 + v192
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v194)
	if v194 != 0 {
		v187 = v193
		v188 = v188 + v192
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v200 = v193
	goto L37
L56:
	;
	goto L55
L57:
	;
	if v210 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v214 = l0 + int32(5216)
	v215 = F___pthread_mutex_lock(m, v214)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v212
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
	v219 = F___pthread_mutex_unlock(m, v214)
	mBase = m.M
	goto L60
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = int32(8619134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v19 + int32(-48)
	F_my_error(m, int32(1243), int32(0), v21)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	goto L1
L62:
	;
	goto L20
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5424, 4))) = v241
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v1033, v1035)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L4
	} else {
		goto L227
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(0)
	v257 = F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m, v51, v19+int32(-24), l4&int32(1), v51+int32(192), v51+int32(268), v19+int32(-48), l2, l3)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L4
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v261 = int32(1)
	v263 = int32(0)
	v264 = m.G0
	v266 = v264 - int32(32)
	m.G0 = v266
	v268 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 804, 2))) = uint16(v268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 276, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 272, 4))) = l2
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 9968, 4))) = v51
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 560, 4))) = v263
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 564, 1))) = uint8(v261)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 28, 4))) = v263
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 24, 1))) = uint8(v263)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
	if v283 == int32(-1) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	goto L63
L68:
	;
	m.G0 = v266 + int32(32)
	goto L63
L69:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v852 != 0 {
		goto L201
	} else {
		goto L202
	}
L70:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
	F_my_message(m, v286, v51+int32(292), int32(0))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v292 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v844 = v263
	goto L69
L74:
	;
	v296 = int32(0)
	F_my_error(m, int32(1295), v296, v296)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L4
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4)))
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301<<(uint(int32(2))%32)+int32(27473744))), 2, 1))))
	if v306&int32(16) == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v844 = v263
	goto L69
L78:
	;
	v312 = int32(0)
	F_my_error(m, int32(1295), v312, v312)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L4
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 2356, 1))))
	if v316 != int32(1) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v844 = v263
	goto L69
L82:
	;
	if l7 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	v319 = F__ZN18Prepared_statement9reprepareEv(m, v51)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	if v319 == int32(0) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v844 = v263
	goto L69
L86:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v324 = int32(0)
	v325 = m.G0
	v327 = v325 - int32(32)
	m.G0 = v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 16548, 4)))
	if v329 != 0 {
		v360 = v324
		goto L89
	} else {
		goto L90
	}
L87:
	;
	goto L88
L88:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4)))
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369<<(uint(int32(2))%32)+int32(27473744))), 2, 1))))
	if v374&int32(32) != 0 {
		goto L105
	} else {
		goto L106
	}
L89:
	;
	m.G0 = v327 + int32(32)
	if v360 != 0 {
		goto L68
	} else {
		goto L101
	}
L90:
	;
	v331 = v323 + int32(16548)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4))) = v331
	v333 = int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4))) = v333
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 12, 8))) = int64(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4))) = v327 + v333
	v341 = F_my_multi_malloc(m, int32(16), v327)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L4
	} else {
		goto L91
	}
L91:
	;
	if v341 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v345 = int32(16)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 28, 4)))
	v350 = F_init_dynamic_array2(m, int32(0), v344, v345, v346, int32(10), int32(100), v345)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L4
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v354 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	if v350 == int32(0) {
		v360 = v324
		goto L89
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	F_my_free(m, v354)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L4
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
	v360 = int32(1)
	goto L89
L100:
	;
	goto L99
L101:
	;
	goto L88
L102:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 572, 1))))
	if v415 != int32(1) {
		goto L113
	} else {
		goto L114
	}
L103:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4644, 1))))
	if v398 != int32(1) {
		v412 = v397
		v413 = v263
		goto L102
	} else {
		goto L110
	}
L104:
	;
	v390 = base.B2i32(v377&int32(1048576) == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 807, 1))) = uint8(v390)
	v393 = v51 + int32(807)
	if v377&int32(1048576) == int32(0) {
		v412 = v393
		v413 = v263
		goto L102
	} else {
		goto L109
	}
L105:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4058, 4)))
	if v377&int32(524288) == int32(0) {
		goto L104
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v383 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 807, 1))) = uint8(v383)
	v397 = v51 + int32(807)
	goto L103
L108:
	;
	goto L107
L109:
	;
	v397 = v393
	goto L103
L110:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 580, 4)))
	v405 = F__Z23net_allocate_new_packetP6st_netPvj(m, v401+int32(576))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L4
	} else {
		goto L111
	}
L111:
	;
	if v405 == int32(0) {
		v412 = v397
		v413 = v402
		goto L102
	} else {
		goto L112
	}
L112:
	;
	v844 = int32(0)
	goto L69
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4))) = int32(8619154)
	F_my_error(m, int32(1210), int32(0), v266+int32(16))
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L4
	} else {
		goto L200
	}
L114:
	;
	v419 = v51 + int32(272)
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 806, 1))))
	if v420 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 272, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v422 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	v530 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 806, 1))) = uint8(v530)
	v540 = v530
	goto L138
L118:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4)))
	v429 = v423
	v433 = v421
	goto L121
L119:
	;
	v499 = v421
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = v499
	goto L117
L121:
	;
	v445 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 2))))
	if v445&int32(32512) != 0 {
		goto L113
	} else {
		goto L123
	}
L122:
	;
	v499 = v481
	goto L120
L123:
	;
	if base.Ui32((v445-int32(17))&int32(255)) < base.Ui32(int32(229)) {
		goto L113
	} else {
		goto L124
	}
L124:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	v456 = int32(base.Ui32(v445) >> (uint(int32(15)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 10, 1))) = uint8(v456)
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	v459 = int32(255)
	v460 = v445 & v459
	if base.Ui32(v460) <= base.Ui32(v459) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v481 = v433 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 104, 4))) = v479
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 456, 4)))
	m.T0[v484].(func(*base.Module, int32, int32, int32))(m, v479, v414, v458)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L4
	} else {
		goto L135
	}
L126:
	;
	if v468 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460<<(uint(int32(2))%32))), 16990664, 4)))
	v468 = v467
	goto L129
L128:
	;
	v468 = int32(18767864)
	goto L129
L129:
	;
	goto L126
L130:
	;
	v479 = int32(18767864)
	goto L125
L131:
	;
	goto L132
L132:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 10, 1))))
	if v472 != int32(1) {
		v479 = v468
		goto L125
	} else {
		goto L133
	}
L133:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 140, 4)))
	v477 = m.T0[v476].(func(*base.Module, int32) int32)(m, v468)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L4
	} else {
		goto L134
	}
L134:
	;
	v479 = v477
	goto L125
L135:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v487)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L4
	} else {
		goto L136
	}
L136:
	;
	v491 = v429 + int32(4)
	if base.Ui32(v491) < base.Ui32(v423+v422<<(uint(int32(2))%32)) {
		v429 = v491
		v433 = v481
		goto L121
	} else {
		goto L137
	}
L137:
	;
	goto L122
L138:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 804, 1))))
	if v555 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 16248, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 556, 4)))
	if v570 == int32(5) {
		v844 = v413
		goto L69
	} else {
		goto L146
	}
L141:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 805, 1))))
	v559 = int32(0)
	if (v540|base.B2i32(v558 == v559))&int32(1) == v559 {
		goto L140
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	if v540&int32(1) != 0 {
		v844 = v413
		goto L69
	} else {
		goto L145
	}
L144:
	;
	v844 = v413
	goto L69
L145:
	;
	goto L140
L146:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	if v574 != 0 {
		v647 = int32(0)
		goto L147
	} else {
		goto L148
	}
L147:
	;
	goto L166
L148:
	;
	if v555 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v632 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 805, 1))) = uint8(v632)
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 16248, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 60, 4))) = v632
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 16248, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 556, 4)))
	if v642 == v632 {
		v647 = v632
		goto L147
	} else {
		goto L165
	}
L150:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 572, 1))))
	if v577 == int32(1) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 272, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 276, 4)))
	if base.Ui32(v627) < base.Ui32(v628) {
		goto L149
	} else {
		goto L164
	}
L152:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 276, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 812, 4)))
	v583 = m.T0[v582].(func(*base.Module, int32, int32, int32, int32) int32)(m, v51, v419, v580, int32(1))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L4
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = int32(8619154)
	F_my_error(m, int32(1210), int32(0), v266)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	if v583 == int32(0) {
		goto L151
	} else {
		goto L156
	}
L156:
	;
	goto L154
L157:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v593 == int32(0) {
		v844 = v413
		goto L69
	} else {
		goto L158
	}
L158:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4)))
	v603 = v596
	goto L159
L159:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	F__ZN10Item_param5resetEv(m, v618)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L4
	} else {
		goto L161
	}
L160:
	;
	v844 = v413
	goto L69
L161:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v621)
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L4
	} else {
		goto L162
	}
L162:
	;
	v625 = v603 + int32(4)
	if base.Ui32(v625) < base.Ui32(v596+v593<<(uint(int32(2))%32)) {
		v603 = v625
		goto L159
	} else {
		goto L163
	}
L163:
	;
	goto L160
L164:
	;
	v630 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 804, 1))) = uint8(v630)
	goto L149
L165:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 552, 4)))
	v647 = v645
	goto L147
L166:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 4)))
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667<<(uint(int32(2))%32))), 27473744, 1))))
	if v670&int32(32) != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v540 = v763
	goto L138
L168:
	;
	v673 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 24, 1))) = uint8(v673)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 204, 4))) = v266 + int32(24)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	if v679 != int32(1) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v753 = F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor(m, v51, v19+int32(-24), l4&v261, v51+int32(192), v51+int32(268))
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L4
	} else {
		goto L184
	}
L172:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v682 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v685 = int32(0)
	v689 = v685
	v690 = v685
	goto L174
L174:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705+v690)), 0, 4)))
	v708 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 113, 1))) = uint8(v708)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 292, 4)))
	if v711 != 0 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L171
L176:
	;
	v732 = v689 + int32(1)
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if base.Ui32(v732) < base.Ui32(v733) {
		v689 = v732
		v690 = v690 + int32(4)
		goto L174
	} else {
		goto L183
	}
L177:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 288, 4)))
	v715 = v712
	goto L180
L178:
	;
	goto L179
L179:
	;
	goto L176
L180:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 113, 1))) = uint8(v708)
	v719 = v715 + int32(4)
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 288, 4)))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 292, 4)))
	if base.Ui32(v719) < base.Ui32(v720+v721<<(uint(int32(2))%32)) {
		v715 = v719
		goto L180
	} else {
		goto L182
	}
L181:
	;
	goto L179
L182:
	;
	goto L181
L183:
	;
	goto L175
L184:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	if v753 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 16248, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 556, 4)))
	v763 = base.B2i32(v760 == int32(5))
	goto L187
L186:
	;
	v763 = int32(1)
	goto L187
L187:
	;
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	if v764 != 0 {
		v776 = v755
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v778 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 204, 4))) = v778
	if v763 == v778 {
		v540 = v763
		goto L138
	} else {
		goto L191
	}
L189:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 16248, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 556, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v766-int32(3)) {
		v776 = v755
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 688, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 552, 4))) = v772 + v647
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v776 = v775
	goto L188
L191:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 48, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783<<(uint(int32(2))%32))), 27473744, 1))))
	if v786&int32(32) == int32(0) {
		v540 = v763
		goto L138
	} else {
		goto L192
	}
L192:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 10448, 1))))
	if v792 != 0 {
		v540 = v763
		goto L138
	} else {
		goto L193
	}
L193:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 10404, 4)))
	if v793 != 0 {
		v540 = v763
		goto L138
	} else {
		goto L194
	}
L194:
	;
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 24, 1))))
	if v794&int32(1) == int32(0) {
		v540 = v763
		goto L138
	} else {
		goto L195
	}
L195:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 28, 4)))
	if int32(3) < v799 {
		v540 = v763
		goto L138
	} else {
		goto L196
	}
L196:
	;
	F__ZN3THD11clear_errorEb(m, v791)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L4
	} else {
		goto L197
	}
L197:
	;
	v804 = F__ZN18Prepared_statement9reprepareEv(m, v51)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L4
	} else {
		goto L198
	}
L198:
	;
	if v804 == int32(0) {
		goto L166
	} else {
		goto L199
	}
L199:
	;
	goto L167
L200:
	;
	v844 = v413
	goto L69
L201:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4)))
	v860 = v853
	goto L204
L202:
	;
	goto L203
L203:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v903 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 9968, 4))) = v903
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 16248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 560, 4))) = v903
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 564, 1))) = uint8(v903)
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 180, 4)))
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 10008, 8)))
	if v911 != int64(0) {
		goto L209
	} else {
		goto L210
	}
L204:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 4)))
	F__ZN10Item_param5resetEv(m, v875)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L4
	} else {
		goto L206
	}
L205:
	;
	goto L203
L206:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 4)))
	F__ZN10Item_param11sync_clonesEv(m, v878)
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L4
	} else {
		goto L207
	}
L207:
	;
	v882 = v860 + int32(4)
	if base.Ui32(v882) < base.Ui32(v853+v852<<(uint(int32(2))%32)) {
		v860 = v882
		goto L204
	} else {
		goto L208
	}
L208:
	;
	goto L205
L209:
	;
	v914 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 10451, 1))) = uint8(v914)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 10008, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 9992, 8))) = v911
	goto L211
L210:
	;
	goto L211
L211:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if v919 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v920 = int32(0)
	v924 = v920
	v925 = v920
	goto L215
L213:
	;
	goto L214
L214:
	;
	if v844 == int32(0) {
		goto L68
	} else {
		goto L225
	}
L215:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 264, 4)))
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940+v925)), 0, 4)))
	v943 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 113, 1))) = uint8(v943)
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 292, 4)))
	if v946 != 0 {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	goto L214
L217:
	;
	v967 = v924 + int32(1)
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 280, 4)))
	if base.Ui32(v967) < base.Ui32(v968) {
		v924 = v967
		v925 = v925 + int32(4)
		goto L215
	} else {
		goto L224
	}
L218:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 288, 4)))
	v950 = v947
	goto L221
L219:
	;
	goto L220
L220:
	;
	goto L217
L221:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 113, 1))) = uint8(v943)
	v954 = v950 + int32(4)
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 288, 4)))
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 292, 4)))
	if base.Ui32(v954) < base.Ui32(v955+v956<<(uint(int32(2))%32)) {
		v950 = v954
		goto L221
	} else {
		goto L223
	}
L222:
	;
	goto L220
L223:
	;
	goto L222
L224:
	;
	goto L216
L225:
	;
	F_my_free(m, v844)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L4
	} else {
		goto L226
	}
L226:
	;
	goto L68
L227:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v1038, v1040)
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L4
	} else {
		goto L228
	}
L228:
	;
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v1043, v1045)
	mBase = m.M
	v1047 = m.ExcPending
	if v1047 != 0 {
		goto L4
	} else {
		goto L229
	}
L229:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v1048, v1050)
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L4
	} else {
		goto L230
	}
L230:
	;
	goto L1
L231:
	;
	goto L3
L232:
	;
	v1084 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 1))) = uint8(v1084)
	goto L235
L233:
	;
	goto L234
L234:
	;
	{
		m.ExcTag = uint32(v1077)
		m.ExcVals[0] = uint64(v1078)
		m.ExcPending = 1
	}
	goto L239
L235:
	;
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	F_my_free(m, v1086)
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	goto L234
L237:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L236
L239:
	;
	return
L240:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L241:
	;
	v1121 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 1))) = uint8(v1121)
	goto L244
L242:
	;
	goto L243
L243:
	;
	m.G0 = v21 - int32(-64)
	return
L244:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	F_my_free(m, v1123)
	mBase = m.M
	v1125 = m.ExcPending
	if v1125 != 0 {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	goto L243
L246:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v1131 = m.ExcPending
	if v1131 != 0 {
		goto L239
	} else {
		goto L248
	}
L247:
	;
	goto L245
L248:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
