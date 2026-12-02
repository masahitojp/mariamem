package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10648, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10640, 4))) = l1
	return
}
func F__Z23fts_get_doc_id_from_recPKhPK12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v11 = int32(base.Ui32(v7)>>(uint(int32(20))%32)) & int32(1023)
	if v11 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69)), 0, 8)))
	v72 = int64(56)
	v74 = int64(65280)
	v76 = int64(40)
	v79 = int64(16711680)
	v81 = int64(24)
	v83 = int64(4278190080)
	v85 = int64(8)
	return v71<<(uint(v72)%64) | v71&v74<<(uint(v76)%64) | (v71&v79<<(uint(v81)%64) | v71&v83<<(uint(v85)%64)) | (int64(base.Ui64(v71)>>(uint(v85)%64))&v83 | int64(base.Ui64(v71)>>(uint(v81)%64))&v79 | (int64(base.Ui64(v71)>>(uint(v76)%64))&v74 | int64(base.Ui64(v71)>>(uint(v72)%64))))
L2:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v51<<(uint(int32(1))%32))), 4, 2))))
	v69 = v60 & int32(16383)
	goto L1
L3:
	;
	v51 = int32(-1)
	goto L2
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 340, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v23 = int32(0)
	v24 = v21
	goto L5
L5:
	;
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(8))), 0, 2))))
	if v31&int32(4095) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	if v23 != 0 {
		v51 = v23
		goto L2
	} else {
		goto L13
	}
L7:
	;
	goto L6
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v36 == v15+v17*int32(20) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v41 = v23 + int32(1)
	if v41 != v11 {
		v23 = v41
		v24 = v24 + int32(12)
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	goto L3
L13:
	;
	v69 = int32(0)
	goto L1
}
func F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int64
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	v2 = l1
	v3 = l2
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v12 = F_lf_pinbox_get_pins(m, int32(27587452))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v19 = int32(0)
			F_my_error(m, int32(1041), v19, v19)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v55 = int32(1)
				m.G0 = v9 - int32(-64)
				return v55
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = l0
			v25 = int64(0)
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(32), 8))), uint64(v25))
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(40), 8))), uint64(v25))
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(48), 8))), uint64(v2))
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(56), 8))), uint64(v3))
			v38 = F_lf_hash_insert(m, int32(27587432), v12, v7+int32(-40))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = l0
					if v38 < int32(0) {
						v45 = int32(8410030)
					} else {
						v45 = int32(8522308)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v45
					F__Z15sql_print_errorPKcz(m, int32(8518476), v9)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						F_lf_pinbox_put_pins(m, v12)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v55 = base.B2i32(v38 != int32(0))
							m.G0 = v9 - int32(-64)
							return v55
						}
					}
				} else {
					F_lf_pinbox_put_pins(m, v12)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						v55 = base.B2i32(v38 != int32(0))
						m.G0 = v9 - int32(-64)
						return v55
					}
				}
			}
		}
	}
}
func F__Z23lock_update_split_rightPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v17 = v15 + int32(99)
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 42, 1))))
	if v18 < int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 97, 2))))
		v26 = int32(8)
		if v25 != 0 {
			v36 = (v22 - int32(1)) & (v17 + (v25<<(uint(v26)%32)|int32(base.Ui32(v25)>>(uint(v26)%32)))&int32(65535))
		} else {
			v36 = int32(0)
		}
		v47 = v36
		v49 = int32(-4)
	} else {
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
		v39 = int32(8)
		v47 = (v38<<(uint(v39)%32) | int32(base.Ui32(v38)>>(uint(v39)%32))) & int32(65535)
		v49 = int32(-5)
	}
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v47+v15))), 0, 2))))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v58 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v11+int32(8), int32(27585512), v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		v83 = v15
		v85 = int32(m.ExcTag)
		v86 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		F__ZN14LockMultiGuardD2Ev(m, v83)
		mBase = m.M
		v90 = m.ExcPending
		if v90 != 0 {
		} else {
			{
				m.ExcTag = uint32(v85)
				m.ExcVals[0] = uint64(v86)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
		v63 = int32(1)
		F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m, v60, l0, v57, v62, v56, v63, v63)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			v83 = v58
			v85 = int32(m.ExcTag)
			v86 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN14LockMultiGuardD2Ev(m, v83)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
			} else {
				{
					m.ExcTag = uint32(v85)
					m.ExcVals[0] = uint64(v86)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
			v69 = int32(8)
			F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v61, v56, v67, v57, v68, int32(base.Ui32((v52<<(uint(v69)%32)|int32(base.Ui32(v52&int32(63488))>>(uint(v69)%32)))&int32(65528))>>(uint(int32(3))%32)))
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				v83 = v58
				v85 = int32(m.ExcTag)
				v86 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN14LockMultiGuardD2Ev(m, v83)
				mBase = m.M
				v90 = m.ExcPending
				if v90 != 0 {
				} else {
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZN14LockMultiGuardD2Ev(m, v58)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return
				} else {
					m.G0 = v11 + int32(16)
					return
				}
			}
		}
	}
}
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4)))
	v18 = v12
	goto L14
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v192
	m.G0 = v10 + int32(160)
	return v194
L2:
	;
	v183 = int32(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4)))
	if v184 == v183 {
		v192 = v18
		v194 = v183
		goto L1
	} else {
		goto L65
	}
L3:
	;
	if l3 != 0 {
		goto L57
	} else {
		goto L58
	}
L4:
	;
	F__ZN2ib5errorD2Ev(m, v41)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L20
	} else {
		goto L56
	}
L5:
	;
	F__ZN2ib5errorD2Ev(m, v66)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L20
	} else {
		goto L55
	}
L6:
	;
	F__ZN2ib5errorD2Ev(m, v101)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L20
	} else {
		goto L54
	}
L7:
	;
	F__ZN2ib5fatalD2Ev(m, v123)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L20
	} else {
		goto L53
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733415), int32(8703928), int32(645))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L20
	} else {
		goto L52
	}
L9:
	;
	v140 = F__ZN5trx_t8rollbackEPKy(m, l1, int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L20
	} else {
		goto L51
	}
L10:
	;
	v117 = v10 + int32(16)
	base.MemoryFill(m, v117, int32(0), int32(140))
	v123 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v117)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L20
	} else {
		goto L44
	}
L11:
	;
	v95 = v10 + int32(16)
	base.MemoryFill(m, v95, int32(0), int32(140))
	v101 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v95)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L20
	} else {
		goto L38
	}
L12:
	;
	v60 = v10 + int32(16)
	base.MemoryFill(m, v60, int32(0), int32(140))
	v66 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v60)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L20
	} else {
		goto L30
	}
L13:
	;
	v35 = v10 + int32(16)
	base.MemoryFill(m, v35, int32(0), int32(140))
	v41 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v35)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L20
	} else {
		goto L23
	}
L14:
	;
	if v18 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v192 = int32(0)
	v194 = int32(1)
	goto L1
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = int32(0)
	switch v18 - int32(10) {
	case 0, 6, 32, 49:
		goto L9
	default:
		goto L10
	case 2, 4, 7, 21, 22, 24, 25, 26, 33, 34, 43, 44, 45, 50, 53, 93:
		goto L3
	case 5:
		goto L17
	case 23:
		goto L18
	case 27, 90, 92, 96:
		goto L13
	case 35:
		goto L11
	case 38:
		goto L12
	}
L17:
	;
	v28 = F__Z9lock_waitP9que_thr_t(m, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744488, 0, 1))))
	if v27 != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	goto L3
L20:
	;
	return int32(0)
L21:
	;
	if v28 != 0 {
		v18 = v28
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8928369)
	goto L24
L24:
	;
	v47 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v41, v10+int32(156))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v52 = int32(m.ExcTag)
	v53 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v41)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L20
	} else {
		goto L29
	}
L27:
	;
	v50 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, int32(18754356))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	goto L4
L29:
	;
	{
		m.ExcTag = uint32(v52)
		m.ExcVals[0] = uint64(v53)
		m.ExcPending = 1
	}
	goto L20
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8920855)
	goto L31
L31:
	;
	v72 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v66, v10+int32(156))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v87 = int32(m.ExcTag)
	v88 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v66)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L20
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(15)
	v78 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v72, v10+int32(12))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8566028)
	v84 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v78, v10+int32(156))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L5
L37:
	;
	{
		m.ExcTag = uint32(v87)
		m.ExcVals[0] = uint64(v88)
		m.ExcPending = 1
	}
	goto L20
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8565930)
	goto L39
L39:
	;
	v107 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v101, v10+int32(156))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v109 = int32(m.ExcTag)
	v110 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5errorD2Ev(m, v101)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L20
	} else {
		goto L43
	}
L42:
	;
	goto L6
L43:
	;
	{
		m.ExcTag = uint32(v109)
		m.ExcVals[0] = uint64(v110)
		m.ExcPending = 1
	}
	goto L20
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 4))) = int32(8917717)
	goto L45
L45:
	;
	v129 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v123, v10+int32(156))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZN2ib5fatalD2Ev(m, v123)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L20
	} else {
		goto L50
	}
L48:
	;
	v131 = F__ZN2ib6loggerlsE7dberr_t(m, v129, v18)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	goto L7
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	goto L2
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	goto L3
L55:
	;
	goto L3
L56:
	;
	goto L3
L57:
	;
	v157 = F__ZN5trx_t8rollbackEPKy(m, l1, l3)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L20
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 1))))
	if v159&int32(96) == int32(0) {
		goto L2
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1520, 8))) = int64(0)
	v171 = int32(base.Ui32(v159) >> (uint(int32(5)) % 32))
	if v171&int32(1) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v174 = int32(3)
	goto L64
L63:
	;
	v174 = int32(0)
	goto L64
L64:
	;
	v178 = v159&int32(159) | v174&v171<<(uint(int32(5))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 1))) = uint8(v178)
	goto L2
L65:
	;
	v187 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1496, 4))) = v187
	v192 = v184
	v194 = v187
	goto L1
}
func F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v218 int32
	_ = v218
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v308 int64
	_ = v308
	var v309 int64
	_ = v309
	var v310 int32
	_ = v310
	var v316 int64
	_ = v316
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int64
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v472 int64
	_ = v472
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 float64
	_ = v504
	var v506 float64
	_ = v506
	var v508 float64
	_ = v508
	var v510 float64
	_ = v510
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v741 int32
	_ = v741
	var v748 int32
	_ = v748
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v838 int32
	_ = v838
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int64
	_ = v860
	var v866 int32
	_ = v866
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v903 int32
	_ = v903
	var v919 int32
	_ = v919
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1046 int32
	_ = v1046
	var v1061 int32
	_ = v1061
	var v1072 int32
	_ = v1072
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1120 int32
	_ = v1120
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1181 int32
	_ = v1181
	var v1185 int32
	_ = v1185
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1223 int32
	_ = v1223
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1305 int32
	_ = v1305
	var v1310 int32
	_ = v1310
	var v1316 int32
	_ = v1316
	var v1343 int32
	_ = v1343
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1371 int32
	_ = v1371
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1454 int32
	_ = v1454
	var v1456 int32
	_ = v1456
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1466 int32
	_ = v1466
	var v1472 int32
	_ = v1472
	var v1480 int64
	_ = v1480
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1520 int32
	_ = v1520
	var v1524 int32
	_ = v1524
	var v1528 int32
	_ = v1528
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1543 int64
	_ = v1543
	var v1546 int32
	_ = v1546
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1606 int32
	_ = v1606
	var v1621 int32
	_ = v1621
	var v1631 int32
	_ = v1631
	var v1651 int32
	_ = v1651
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1698 int32
	_ = v1698
	var v1713 int32
	_ = v1713
	var v1716 int32
	_ = v1716
	var v1727 int32
	_ = v1727
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	v8 = int32(0)
	v43 = m.G0
	v45 = v43 - int32(640)
	m.G0 = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 636, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8
	v52 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 2))) = uint16(v52)
	v55 = l3 & int32(16)
	v56 = int32(2)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v60 = l3 & int32(-497)
	switch v60 - int32(10) {
	case 0:
		goto L3
	default:
		goto L2
	case 4:
		v265 = v56
		v266 = v58
		v273 = int32(8)
		goto L1
	}
L1:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 28, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 192, 4)))
	if v293&int32(16) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L2:
	;
	if v55 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	v64 = v47 + int32(160)
	v65 = m.G1
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4)))
	goto L5
L4:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	if base.Ui32(v95) <= base.Ui32(v94) {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v70 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(292), 4)))))
	if v68 == v70 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 288, 4))) = v72 + int32(1)
	goto L4
L7:
	;
	goto L8
L8:
	;
	v76 = int32(0)
	v79 = base.AtomicRmwCmpxchg32(m, v64, v76, v76, int32(3))
	if v79 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v64)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v86 = base.AtomicRmwOr32(m, v47, int32(284), int32(-2147483648))
	if v86 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L11
L14:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v64, v86)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(292), 4))), uint32(v68))
	goto L4
L17:
	;
	goto L16
L18:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l4+int32(20), l4+int32(32), int32(8))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L12
	} else {
		goto L21
	}
L19:
	;
	v105 = v94
	goto L20
L20:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v109 = v106 + v105<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v64
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v115 = v113 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v115
	v265 = v56
	v266 = v115
	v273 = int32(2)
	goto L1
L21:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v105 = v104
	goto L20
L22:
	;
	v127 = v8
	goto L25
L23:
	;
	v218 = v58
	goto L24
L24:
	;
	v243 = int32(1)
	v244 = int32(2)
	if v60 == v244 {
		goto L39
	} else {
		goto L40
	}
L25:
	;
	v165 = base.AtomicRmwCmpxchg32(m, v47, int32(284), v127, v127+int32(1))
	v166 = base.B2i32(v165 == v127)
	if v166 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v173 = v47 + int32(160)
	if v166 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if int32(0) <= v165 {
		v127 = v165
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
	goto L29
L31:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v173)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L12
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	if base.Ui32(v179) <= base.Ui32(v178) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L33
L35:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l4+int32(20), l4+int32(32), int32(8))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L12
	} else {
		goto L38
	}
L36:
	;
	v189 = v178
	goto L37
L37:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v193 = v190 + v189<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v173
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v199 = v197 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v199
	v218 = v199
	goto L24
L38:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v189 = v188
	goto L37
L39:
	;
	v248 = v244
	goto L41
L40:
	;
	v248 = v243
	goto L41
L41:
	;
	v265 = v243
	v266 = v218
	v273 = v248
	goto L1
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	v308 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))))
	v309 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 32, 4))))
	v310 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 30, 2))) = uint16(v310)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 2))) = uint16(v310)
	v316 = v308 | v309<<(uint(int64(32))%64)
	switch l5 - int32(1) {
	case 0:
		goto L50
	case 1:
		v321 = int32(3)
		goto L48
	default:
		goto L49
	}
L45:
	;
	goto L47
L47:
	;
	goto L44
L48:
	;
	if l6 != int32(-1) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v321 = l5
	goto L48
L50:
	;
	v321 = int32(4)
	goto L48
L51:
	;
	v1713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 636, 4)))
	if v1713 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L52:
	;
	F__Z15btr_read_failed7dberr_tRK12dict_index_t(m, v1631, v47)
	mBase = m.M
	v1667 = m.ExcPending
	if v1667 != 0 {
		goto L12
	} else {
		goto L332
	}
L53:
	;
	v325 = int32(8)
	goto L55
L54:
	;
	v325 = v265
	goto L55
L55:
	;
	v327 = base.B2i32(v60 != int32(10))
	if v60 != int32(10) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v328 = v265
	goto L58
L57:
	;
	v328 = v325
	goto L58
L58:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 4)))
	v333 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v316, v328, v329, int32(10), l4, v45+int32(24))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L12
	} else {
		goto L59
	}
L59:
	;
	if v333 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if l6 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v1606 = v8
	goto L62
L62:
	;
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
	if v1621 == int32(0) {
		v1698 = v1606
		goto L51
	} else {
		goto L331
	}
L63:
	;
	v337 = int32(14)
	goto L65
L64:
	;
	v337 = int32(4)
	goto L65
L65:
	;
	if int32(3) <= v60 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v348 = int32(8)
	goto L68
L67:
	;
	v348 = v60
	goto L68
L68:
	;
	v355 = int32(10)
	v356 = v60 - v355
	v357 = int32(27585408)
	v364 = int32(-1)
	v368 = v328
	v369 = v266
	v372 = v333
	v375 = v321
	v377 = v265
	v378 = v266
	v379 = v316
	v380 = v328
	v382 = v8
	v386 = v45 + int32(32)
	v388 = v8
	goto L69
L69:
	;
	v407 = base.AtomicLoad32_16u(m, v372, int32(30))
	if v407 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v1606 = v1552
	goto L62
L71:
	;
	if v364 == int32(-1) {
		goto L87
	} else {
		goto L88
	}
L72:
	;
	v412 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	base.AtomicStore32_16(m, v372, int32(30), v412)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v416 = base.AtomicLoad32_16u(m, v372, int32(178))
	if v416&int32(16) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	goto L71
L76:
	;
	v421 = base.AtomicLoad32_16u(m, int32(18740034), int32(0))
	if v421 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v423 = base.AtomicLoad32_16u(m, v372, int32(30))
	if v423 == int32(0) {
		goto L75
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v436 = base.AtomicRmwOr32_16u(m, v372, int32(178), int32(16))
	goto L75
L80:
	;
	v428 = base.AtomicLoad32_16u(m, int32(18740032), int32(0))
	if base.Ui32((v428-v423)&int32(65535)) <= base.Ui32(v421) {
		goto L75
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v1528 != l6 {
		goto L320
	} else {
		goto L321
	}
L83:
	;
	if v513 != l6 {
		goto L260
	} else {
		goto L261
	}
L84:
	;
	if v682 != 0 {
		goto L160
	} else {
		goto L161
	}
L85:
	;
	v691 = int32(37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4))) = v691
	v1631 = v691
	v1651 = v388
	goto L52
L86:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8877473), int32(8706235), int32(1929))
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L12
	} else {
		goto L159
	}
L87:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 168, 4)))
	v444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 64, 2))))
	if v368 == v273 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	v513 = v364
	goto L89
L89:
	;
	if v513 != 0 {
		v592 = v375
		v593 = v378
		goto L99
	} else {
		goto L100
	}
L90:
	;
	v454 = int32(8)
	v462 = (v444<<(uint(v454)%32) | int32(base.Ui32(v444&int32(65280))>>(uint(v454)%32))) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v462 + int32(1)
	v467 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(104), 4)))))
	if v467 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	if v368 == int32(8) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	if v444&int32(65535) != 0 {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v369, v450)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	v1528 = int32(-1)
	v1539 = v375
	v1541 = v273
	v1542 = v378
	v1543 = v379
	v1546 = v382
	v1550 = v386
	v1552 = v388
	goto L82
L95:
	;
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443+int32(26))), 0, 8)))
	v492 = base.I32_wrap_i64(int64(base.Ui64(v472)>>(uint(int64(8))%64))&int64(4278190080)|int64(base.Ui64(v472)>>(uint(int64(24))%64))&int64(16711680)|(int64(base.Ui64(v472)>>(uint(int64(40))%64))&int64(65280)|int64(base.Ui64(v472)>>(uint(int64(56))%64)))) + int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(104), 4))), uint32(v492))
	goto L97
L96:
	;
	goto L97
L97:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 72, 4))) = l1
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 8, 4)))
	if base.Ui32(v499) <= base.Ui32(int32(31)) {
		goto L86
	} else {
		goto L98
	}
L98:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v504 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 40, 8))) = v504
	v506 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 48, 8))) = v506
	v508 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 56, 8))) = v508
	v510 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 64, 8))) = v510
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 4))) = v372
	v513 = v462
	goto L89
L99:
	;
	v595 = base.B2i32(v592 != int32(12))
	if v595 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L100:
	;
	if v380 == int32(8) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v592 = l5
	v593 = v588
	goto L99
L102:
	;
	if v55 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L103:
	;
	switch v60 - int32(1) {
	case 0, 1:
		goto L106
	default:
		goto L102
	case 9:
		goto L107
	case 13:
		v592 = l5
		v593 = v378
		goto L99
	}
L104:
	;
	goto L105
L105:
	;
	switch v356 {
	case 0, 4:
		v592 = l5
		v593 = v378
		goto L99
	default:
		goto L102
	}
L106:
	;
	F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m, l4, v369, v60)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L12
	} else {
		goto L115
	}
L107:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521+v369<<(uint(int32(3))%32))), 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 168, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 4)))
	if v527 != int32(-1) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v536 = int32(8)
	v542 = int32(0)
	v544 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v530, int32(base.Ui32((v527^base.I32_rotr(v527, int32(16)))&int32(-16711936))>>(uint(v536)%32))^base.I32_rotr(v527, v536), int32(2), l4, v542, v542)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L12
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m, l4, v369, int32(2))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L12
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 168, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 12, 4)))
	if v550 == int32(-1) {
		v588 = v378
		goto L101
	} else {
		goto L113
	}
L113:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v559 = int32(8)
	v565 = int32(0)
	v567 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v553, int32(base.Ui32((v550^base.I32_rotr(v550, int32(16)))&int32(-16711936))>>(uint(v559)%32))^base.I32_rotr(v550, v559), int32(2), l4, v565, v565)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L12
	} else {
		goto L114
	}
L114:
	;
	v588 = v378
	goto L101
L115:
	;
	goto L105
L116:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v58, v58+int32(1))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L12
	} else {
		goto L119
	}
L117:
	;
	v580 = v369
	v581 = v378
	goto L118
L118:
	;
	if base.Ui32(v580) <= base.Ui32(v58) {
		v588 = v581
		goto L101
	} else {
		goto L120
	}
L119:
	;
	v576 = int32(1)
	v580 = v369 - v576
	v581 = v378 - v576
	goto L118
L120:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v58, v580)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L12
	} else {
		goto L121
	}
L121:
	;
	v588 = v581
	goto L101
L122:
	;
	v608 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 2))) = uint16(v608)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 30, 2))) = uint16(v608)
	switch v356 {
	case 0, 4:
		goto L134
	default:
		goto L133
	}
L123:
	;
	if v513 == l6 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	if v592 != int32(13) {
		v607 = v592
		goto L122
	} else {
		goto L129
	}
L126:
	;
	v601 = int32(4)
	goto L128
L127:
	;
	v601 = int32(12)
	goto L128
L128:
	;
	v607 = v601
	goto L122
L129:
	;
	if v513 != l6 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v606 = int32(13)
	goto L132
L131:
	;
	v606 = v337
	goto L132
L132:
	;
	v607 = v606
	goto L122
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v372
	if int32(7) <= v607 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v613 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 85, 1))) = uint8(v613)
	goto L133
L135:
	;
	if base.B2i32(base.Ui32(l5-int32(14)) < base.Ui32(int32(-2)))&base.B2i32(int32(6) < l5) == int32(0) {
		goto L83
	} else {
		goto L147
	}
L136:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v619 = F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m, v372, v47, l2, v607, l0, v618)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L12
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v644 = F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m, l2, v607, v45+int32(30), v45+int32(28), l0)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L12
	} else {
		goto L145
	}
L139:
	;
	if v592 != int32(12) {
		v631 = v388
		goto L140
	} else {
		goto L141
	}
L140:
	;
	if v619^int32(1)|base.B2i32(v607 != int32(14)) != 0 {
		v647 = v619
		v648 = v631
		goto L135
	} else {
		goto L144
	}
L141:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 87, 1))))
	if v622 != int32(1) {
		v631 = v388
		goto L140
	} else {
		goto L142
	}
L142:
	;
	if l3&int32(8) == int32(0) {
		v1698 = v388
		goto L51
	} else {
		goto L143
	}
L143:
	;
	v627 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 87, 1))) = uint8(v627)
	v631 = int32(1)
	goto L140
L144:
	;
	v637 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v637)
	v647 = int32(1)
	v648 = v631
	goto L135
L145:
	;
	if v644 != 0 {
		goto L85
	} else {
		goto L146
	}
L146:
	;
	v647 = v382
	v648 = v388
	goto L135
L147:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 84, 1))))
	if v652 != int32(1) {
		goto L83
	} else {
		goto L148
	}
L148:
	;
	v655 = int32(40)
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v655)), 0, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+v655)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v660
	goto L149
L149:
	;
	goto L155
L152:
	;
	goto L84
L153:
	;
	v682 = v680
	goto L152
L154:
	;
	v680 = int32(10)
	goto L153
L155:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	switch v668&int32(2147483647) - int32(2147483646) {
	case 0:
		v680 = int32(6)
		goto L153
	case 1:
		goto L154
	default:
		goto L157
	}
L156:
	;
	v682 = int32(0)
	goto L152
L157:
	;
	v676 = base.AtomicRmwCmpxchg32(m, v357, int32(0), v668, v668+int32(1))
	if v676 != v668 {
		goto L155
	} else {
		goto L158
	}
L158:
	;
	goto L156
L159:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L160:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v357)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L12
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	goto L164
L163:
	;
	goto L162
L164:
	;
	v697 = v660 + int32(88)
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))))
	if v704&int32(15) == int32(0) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	if v845 != 0 {
		goto L214
	} else {
		goto L215
	}
L167:
	;
	goto L165
L168:
	;
	v710 = int32(10)
	v712 = base.AtomicRmwCmpxchg32(m, v697, int32(4), int32(0), v710)
	v845 = v712 & v710
	goto L167
L169:
	;
	goto L170
L170:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 4, 4)))
	v718 = v716 & int32(1073741823)
	v719 = m.G1
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+int32(4))), 0, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 20, 4)))
	if v718 != v723 {
		goto L175
	} else {
		goto L176
	}
L171:
	;
	v845 = v838
	goto L167
L172:
	;
	v838 = v832
	goto L171
L173:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 16, 4))) = v808
	v811 = v722 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 12, 4))) = v811
	v814 = v660 + int32(104)
	if v808 != v811 {
		goto L210
	} else {
		goto L211
	}
L174:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 8, 4)))
	if v795 == int32(0) {
		v805 = v792
		goto L173
	} else {
		goto L206
	}
L175:
	;
	v748 = int32(56)
	if v718 == int32(1073741822) {
		v832 = v748
		goto L172
	} else {
		goto L182
	}
L176:
	;
	if v715&int32(8) == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	if v715&int32(3) != int32(1) {
		goto L175
	} else {
		goto L180
	}
L178:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 20, 4)))
	if int32(0) <= v729 {
		goto L177
	} else {
		goto L179
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 20, 4))) = int32(0)
	v792 = v716 & int32(1073741824)
	goto L174
L180:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v741) {
		v832 = int32(6)
		goto L172
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 20, 4))) = v741 + int32(1)
	v838 = int32(0)
	goto L171
L182:
	;
	if v718 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v715&int32(128) != 0 {
		goto L189
	} else {
		goto L190
	}
L184:
	;
	if v716 == int32(0) {
		goto L183
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	v838 = int32(10)
	goto L171
L187:
	;
	if v715&int32(4) != 0 {
		goto L183
	} else {
		goto L188
	}
L188:
	;
	goto L186
L189:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 76, 4)))
	if v760 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v773 = v723
	goto L191
L191:
	;
	v778 = base.AtomicRmwCmpxchg32(m, v697, int32(4), v716, v773|v716&int32(1073741824))
	if v716 != v778 {
		goto L198
	} else {
		goto L199
	}
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 76, 4))) = int32(-12)
	goto L194
L193:
	;
	goto L194
L194:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 80, 4))) = v660 + int32(104)
	if v765 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v771 = v723 | int32(-2147483648)
	goto L197
L196:
	;
	v771 = v723
	goto L197
L197:
	;
	v773 = v771
	goto L191
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 80, 4))) = int32(0)
	v782 = int32(12)
	if v715&v782 == v782 {
		goto L201
	} else {
		goto L202
	}
L199:
	;
	goto L200
L200:
	;
	if v715&int32(8) == int32(0) {
		v805 = v716
		goto L173
	} else {
		goto L205
	}
L201:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 8, 4)))
	if v786 != 0 {
		v832 = v748
		goto L172
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v838 = int32(10)
	goto L171
L204:
	;
	goto L203
L205:
	;
	v792 = v716
	goto L174
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 80, 4))) = int32(0)
	if v715&int32(4) != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v804 = int32(56)
	goto L209
L208:
	;
	v804 = int32(10)
	goto L209
L209:
	;
	v838 = v804
	goto L171
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808-int32(4))), 0, 4))) = v814
	goto L212
L211:
	;
	goto L212
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 72, 4))) = v814
	v820 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 80, 4))) = v820
	if v805 == v820 {
		v832 = v820
		goto L172
	} else {
		goto L213
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 20, 4))) = int32(0)
	v832 = int32(62)
	goto L172
L214:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v697)
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L12
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	goto L218
L217:
	;
	goto L216
L218:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 1280, 4)))
	F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t(m, v45+int32(16), v853+int32(40), l5, v856)
	mBase = m.M
	v858 = m.ExcPending
	if v858 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	goto L223
L220:
	;
	v859 = int32(m.ExcTag)
	v860 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v45
	F__ZN14TMLockTrxGuardD2Ev(m, v45+int32(12))
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L12
	} else {
		goto L222
	}
L221:
	;
	goto L219
L222:
	;
	{
		m.ExcTag = uint32(v859)
		m.ExcVals[0] = uint64(v860)
		m.ExcPending = 1
	}
	goto L12
L223:
	;
	goto L227
L224:
	;
	goto L239
L226:
	;
	goto L224
L227:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v879 = int32(1)
	v883 = v878 & int32(2147483647)
	if v883 != v879 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	if v890 != 0 {
		goto L236
	} else {
		goto L237
	}
L229:
	;
	v886 = v878 - v879
	goto L231
L230:
	;
	v886 = int32(0)
	goto L231
L231:
	;
	if v883 != int32(2147483647) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v890 = v886
	goto L234
L233:
	;
	v890 = int32(0)
	goto L234
L234:
	;
	v892 = base.AtomicRmwCmpxchg32(m, v357, int32(0), v878, v890)
	if v892 != v878 {
		goto L227
	} else {
		goto L235
	}
L235:
	;
	goto L228
L236:
	;
	goto L226
L237:
	;
	v894 = int32(0)
	if base.B2i32(v877 == v894)&base.B2i32(v894 <= v878) != 0 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	F___wasilibc_futex_wake_wasix(m, v357, v883)
	mBase = m.M
	goto L236
L239:
	;
	v903 = F___pthread_mutex_unlock(m, v697)
	mBase = m.M
	goto L240
L240:
	;
	if v380 != int32(8) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m, v372, v45+int32(16), v47, l1)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L12
	} else {
		goto L258
	}
L243:
	;
	if v513 == int32(0) {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	v919 = int32(0)
	goto L245
L245:
	;
	v957 = base.AtomicRmwCmpxchg32(m, v372, int32(156), v919, v919+int32(1))
	v958 = base.B2i32(v957 == v919)
	if v958 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v965 = v372 + int32(32)
	if v958 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L247:
	;
	if int32(0) <= v957 {
		v919 = v957
		goto L245
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	goto L246
L250:
	;
	goto L249
L251:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v965)
	mBase = m.M
	v969 = m.ExcPending
	if v969 != 0 {
		goto L12
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m, v372, v45+int32(16), v47, l1)
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L12
	} else {
		goto L255
	}
L254:
	;
	goto L253
L255:
	;
	v976 = base.AtomicRmwSub32(m, v372, int32(156), int32(1))
	if v976 != int32(-2147483647) {
		goto L83
	} else {
		goto L256
	}
L256:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v965)
	mBase = m.M
	v980 = m.ExcPending
	if v980 != 0 {
		goto L12
	} else {
		goto L257
	}
L257:
	;
	goto L83
L258:
	;
	goto L83
L259:
	;
	v1524 = F___pthread_mutex_unlock(m, v1284+int32(12))
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L260:
	;
	v1028 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 4))) = v1028
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1035 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1030, v47, v386, v1028, int32(-1), v45+int32(636))
	mBase = m.M
	v1036 = m.ExcPending
	if v1036 != 0 {
		goto L12
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	if l6 != 0 {
		goto L312
	} else {
		goto L313
	}
L263:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v1030&(v1038-int32(1))&int32(65531) == int32(112) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1046 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v1046)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v1046)
	v1698 = v648
	goto L51
L265:
	;
	goto L266
L266:
	;
	if v607 != int32(12) {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	v1360 = v513 - int32(1)
	if v60 != int32(10) {
		goto L297
	} else {
		goto L298
	}
L268:
	;
	if base.B2i32(v592 == int32(13))&base.B2i32(v60 != int32(2)) == int32(0) {
		v1343 = v1030
		goto L267
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	v1061 = base.B2i32(v60 == v355) & base.B2i32(v380 == int32(8))
	if v1061 == int32(0) {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L270
L272:
	;
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 4, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 4, 4)))
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 0, 4)))
	if v1165 == v1166 {
		goto L282
	} else {
		goto L283
	}
L273:
	;
	v1072 = int32(0)
	goto L274
L274:
	;
	v1110 = base.AtomicRmwCmpxchg32(m, v372, int32(156), v1072, v1072+int32(1))
	v1111 = base.B2i32(v1110 == v1072)
	if v1111 == int32(0) {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	if v1110 == v1072 {
		goto L272
	} else {
		goto L280
	}
L276:
	;
	if int32(0) <= v1110 {
		v1072 = v1110
		goto L274
	} else {
		goto L279
	}
L277:
	;
	goto L278
L278:
	;
	goto L275
L279:
	;
	goto L278
L280:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v372+int32(32))
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L12
	} else {
		goto L281
	}
L281:
	;
	goto L272
L282:
	;
	if v607 == int32(12) {
		goto L290
	} else {
		goto L291
	}
L283:
	;
	v1168 = v1165 - v1166
	v1181 = v1168 - int32(24)
	v1185 = v1168 >> (uint(int32(5)) % 32)
	goto L284
L284:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 4, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 4)))
	v1218 = v1217 + v1181
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218)), 0, 4)))
	if base.Ui32(v513) < base.Ui32(v1219) {
		goto L282
	} else {
		goto L286
	}
L285:
	;
	goto L282
L286:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 44, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 80, 4))) = int32(3)
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 12, 4)))
	if v1227 != v372 {
		goto L282
	} else {
		goto L287
	}
L287:
	;
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v1223)
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L12
	} else {
		goto L288
	}
L288:
	;
	v1234 = v1185 - int32(1)
	if v1234 != 0 {
		v1181 = v1181 - int32(32)
		v1185 = v1234
		goto L284
	} else {
		goto L289
	}
L289:
	;
	goto L285
L290:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1283 = F___pthread_mutex_lock(m, v1280+int32(12))
	mBase = m.M
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 4, 4)))
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 4, 4)))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 4)))
	if v1286 == v1287 {
		goto L259
	} else {
		goto L293
	}
L291:
	;
	v1305 = v1030
	goto L292
L292:
	;
	if v1061 == int32(0) {
		v1343 = v1305
		goto L267
	} else {
		goto L294
	}
L293:
	;
	v1291 = F___pthread_mutex_unlock(m, v1284+int32(12))
	mBase = m.M
	v1292 = int32(5)
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1287+v1279<<(uint(v1292)%32)+(v513^int32(-1))<<(uint(v1292)%32))), 16, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 4, 4)))
	v1305 = v1301
	goto L292
L294:
	;
	v1310 = base.AtomicRmwSub32(m, v372, int32(156), int32(1))
	if v1310 != int32(-2147483647) {
		v1343 = v1305
		goto L267
	} else {
		goto L295
	}
L295:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v372+int32(32))
	mBase = m.M
	v1316 = m.ExcPending
	if v1316 != 0 {
		goto L12
	} else {
		goto L296
	}
L296:
	;
	v1343 = v1305
	goto L267
L297:
	;
	v1454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 2, 2))))
	v1456 = v1454 - int32(1)
	if v1456 != 0 {
		goto L305
	} else {
		goto L306
	}
L298:
	;
	if v1360 != l6 {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if base.Ui32(v1362) <= base.Ui32(v593) {
		goto L297
	} else {
		goto L300
	}
L300:
	;
	v1371 = v593
	goto L301
L301:
	;
	F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m, l4, v1371, int32(2))
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		goto L12
	} else {
		goto L303
	}
L302:
	;
	goto L297
L303:
	;
	v1410 = v1371 + int32(1)
	if v1362 != v1410 {
		v1371 = v1410
		goto L301
	} else {
		goto L304
	}
L304:
	;
	goto L302
L305:
	;
	v1460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035+v1456<<(uint(int32(1))%32))), 4, 2))))
	v1464 = v1460 & int32(16383)
	goto L307
L306:
	;
	v1464 = int32(0)
	goto L307
L307:
	;
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464+v1343)), 0, 4)))
	v1472 = int32(8)
	v1480 = base.I64_extend_i32_u(int32(base.Ui32((v1466^base.I32_rotr(v1466, int32(16)))&int32(-16711936))>>(uint(v1472)%32))^base.I32_rotr(v1466, v1472)) | v379&int64(-4294967296)
	if v592 < int32(7) {
		v1528 = v1360
		v1539 = v592
		v1541 = v377
		v1542 = v593
		v1543 = v1480
		v1546 = v647
		v1550 = v1035
		v1552 = v648
		goto L82
	} else {
		goto L308
	}
L308:
	;
	if v592 == int32(12) {
		v1528 = v1360
		v1539 = v592
		v1541 = v377
		v1542 = v593
		v1543 = v1480
		v1546 = v647
		v1550 = v1035
		v1552 = v648
		goto L82
	} else {
		goto L309
	}
L309:
	;
	v1487 = int32(0)
	if v647&int32(1) == v1487 {
		v1528 = v1360
		v1539 = v592
		v1541 = v377
		v1542 = v593
		v1543 = v1480
		v1546 = v1487
		v1550 = v1035
		v1552 = v648
		goto L82
	} else {
		goto L310
	}
L310:
	;
	v1490 = int32(1)
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 0, 4)))
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 0, 4)))
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 4, 4)))
	if v1493 == v1494 {
		v1528 = v1360
		v1539 = v592
		v1541 = v377
		v1542 = v593
		v1543 = v1480
		v1546 = v1490
		v1550 = v1035
		v1552 = v648
		goto L82
	} else {
		goto L311
	}
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 4, 4))) = v1494 - int32(32)
	v1528 = v1360
	v1539 = v592
	v1541 = v377
	v1542 = v593
	v1543 = v1480
	v1546 = v1490
	v1550 = v1035
	v1552 = v648
	goto L82
L312:
	;
	if v377 == int32(8) {
		goto L315
	} else {
		goto L316
	}
L313:
	;
	goto L314
L314:
	;
	v1514 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 2))) = uint16(v1514)
	v1516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v1516)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))) = uint16(v1514)
	v1520 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 30, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v1520)
	v1698 = v648
	goto L51
L315:
	;
	v1506 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v47, base.I32_wrap_i64(v379), int32(2), l4, v45+int32(24), int32(0))
	mBase = m.M
	v1507 = m.ExcPending
	if v1507 != 0 {
		goto L12
	} else {
		goto L318
	}
L316:
	;
	goto L317
L317:
	;
	if int32(4) < v607 {
		v1698 = v648
		goto L51
	} else {
		goto L319
	}
L318:
	;
	goto L317
L319:
	;
	v1510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v1510)
	v1512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 30, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v1512)
	v1698 = v648
	goto L51
L320:
	;
	v1570 = int32(8)
	goto L322
L321:
	;
	v1570 = v1541
	goto L322
L322:
	;
	if v60 != int32(10) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1571 = v1541
	goto L325
L324:
	;
	v1571 = v1570
	goto L325
L325:
	;
	if v1528 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1572 = v1571
	goto L328
L327:
	;
	v1572 = v348
	goto L328
L328:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 64, 4)))
	v1577 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v1543, v1572, v1573, int32(10), l4, v45+int32(24))
	mBase = m.M
	v1578 = m.ExcPending
	if v1578 != 0 {
		goto L12
	} else {
		goto L329
	}
L329:
	;
	if v1577 != 0 {
		v364 = v1528
		v368 = v1571
		v369 = v1567
		v372 = v1577
		v375 = v1539
		v377 = v1541
		v378 = v1542
		v379 = v1543
		v380 = v1572
		v382 = v1546
		v386 = v1550
		v388 = v1552
		goto L69
	} else {
		goto L330
	}
L330:
	;
	goto L70
L331:
	;
	v1631 = v1621
	v1651 = v1606
	goto L52
L332:
	;
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l4, v58, v1668)
	mBase = m.M
	v1670 = m.ExcPending
	if v1670 != 0 {
		goto L12
	} else {
		goto L333
	}
L333:
	;
	v1698 = v1651
	goto L51
L334:
	;
	if v1698 != 0 {
		goto L341
	} else {
		goto L342
	}
L335:
	;
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1713)), 8, 4)))
	if v1716 == int32(0) {
		goto L334
	} else {
		goto L336
	}
L336:
	;
	v1727 = v1716
	goto L337
L337:
	;
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1713, v1727)
	mBase = m.M
	v1763 = m.ExcPending
	if v1763 != 0 {
		goto L12
	} else {
		goto L339
	}
L338:
	;
	goto L334
L339:
	;
	if v1761 != 0 {
		v1727 = v1761
		goto L337
	} else {
		goto L340
	}
L340:
	;
	goto L338
L341:
	;
	v1806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1807 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1806)), 87, 1))) = uint8(v1807)
	goto L343
L342:
	;
	goto L343
L343:
	;
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
	m.G0 = v45 + int32(640)
	return v1809
}
