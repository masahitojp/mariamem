package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13st_join_table16make_scan_filterEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
		v11 = v7
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
		v11 = v8 + int32(772)
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v12 == int32(0) {
		v56 = int32(0)
		return v56
	} else {
		v15 = int32(1)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 440, 8)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
		v26 = F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m, v17, v12, v12, v19|v20, v19, int32(-1), int32(0), v15, v15)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 368, 4)))
			if v26 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v35 = F_memdup_root(m, v32, v33, int32(296))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v35
					if v35 == int32(0) {
						v56 = v15
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v26
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
						v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 272, 8))) = v43
						v56 = int32(0)
					}
					return v56
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16248, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 556, 4)))
				if v46 == int32(5) {
					v56 = v15
				} else {
					v56 = int32(0)
				}
				return v56
			}
		}
	}
}
func F__ZN13st_join_table24build_range_rowid_filterEv(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v38 int64
	_ = v38
	var v41 int64
	_ = v41
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1064, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1064, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 368, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v15 + int64(1)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v19 == int32(1) {
		v24 = m.G0
		v26 = v24 - int32(16)
		m.G0 = v26
		v29 = F_gettimeofday(m, v26)
		mBase = m.M
		if v29 == int32(0) {
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
			v41 = v32 + v33*int64(1000000)
		} else {
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
			v41 = v38 + int64(1)
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v41
		m.G0 = v26 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v41
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10640, 4)))
		if v48 != 0 {
			v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10648, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8))) = v49 + (v41 - v50)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10640, 4))) = int32(0)
		} else {
		}
	} else {
	}
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		return int32(0)
	} else {
		if v60 != 0 {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
			if v64 != 0 {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
				m.T0[v66].(func(*base.Module, int32))(m, v64)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8))) = int64(0)
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 1))) = uint8(v72)
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
					if v74 == int32(1) {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 368, 4)))
						v80 = F_my_timer_microseconds(m)
						mBase = m.M
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v80 - v81 + v83
						F__Z24process_gap_time_trackerP3THDy(m, v78, v80)
						mBase = m.M
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
						if v87 != 0 {
							F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v78, v87, v80)
							mBase = m.M
						} else {
						}
					} else {
					}
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1064, 4))) = v9
					return base.B2i32(v60 == int32(2))
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8))) = int64(0)
				v72 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 1))) = uint8(v72)
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
				if v74 == int32(1) {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 368, 4)))
					v80 = F_my_timer_microseconds(m)
					mBase = m.M
					v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v80 - v81 + v83
					F__Z24process_gap_time_trackerP3THDy(m, v78, v80)
					mBase = m.M
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
					if v87 != 0 {
						F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v78, v87, v80)
						mBase = m.M
					} else {
					}
				} else {
				}
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1064, 4))) = v9
				return base.B2i32(v60 == int32(2))
			}
		} else {
			v72 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 1))) = uint8(v72)
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
			if v74 == int32(1) {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 368, 4)))
				v80 = F_my_timer_microseconds(m)
				mBase = m.M
				v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8)))
				v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v80 - v81 + v83
				F__Z24process_gap_time_trackerP3THDy(m, v78, v80)
				mBase = m.M
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
				if v87 != 0 {
					F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v78, v87, v80)
					mBase = m.M
				} else {
				}
			} else {
			}
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1064, 4))) = v9
			return base.B2i32(v60 == int32(2))
		}
	}
}
func F__ZN13st_select_lex14add_index_hintEP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(16))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l2
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v21
		} else {
		}
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v31 = F_alloc_root(m, v29, int32(8))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v31 != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v39
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				if v10 == v42 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v31
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v31
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v46 + int32(1)
			} else {
			}
			return
		}
	}
}
func F__ZN13st_select_lex14nest_last_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v184 int32
	_ = v184
	v3 = int32(0)
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 600, 4)))
	if v13 == v3 {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v38 = F_alloc_root(m, v36, int32(1400))
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			if v38 == int32(0) {
				return int32(0)
			} else {
				base.MemoryFill(m, v38, int32(0), int32(1400))
				v50 = v38 + int32(1304)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 600, 4))) = v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 604, 4))) = v52
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = int32(8876627)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 608, 4))) = v54
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 8))) = int64(4294967296)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v50
				v63 = int32(18586424)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = v63
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
				if v66 == v63 {
					v184 = v3
					return v184
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
					v73 = v71 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v73
					if v73 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v65
					} else {
					}
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
					if v78 == int32(0) {
						v184 = v3
						return v184
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 604, 4))) = v38
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 608, 4))) = v50
						v83 = m.G1
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
						v88 = F_thd_alloc(m, v86, int32(8))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v88 == int32(0) {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v78
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(18586424)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v88
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v101
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4))) = v103 + int32(1)
							}
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 120, 4)))
							if v107 == int32(0) {
							} else {
								v110 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 1))) = uint8(v110)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
								if v112 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v112
								}
							}
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
							if v118 == int32(18586424) {
								v184 = v3
								return v184
							} else {
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v121
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
								v125 = v123 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v125
								if v125 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v117
								} else {
								}
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
								if v130 == int32(0) {
									v184 = v3
									return v184
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 604, 4))) = v38
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 608, 4))) = v50
									v135 = m.G1
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
									v140 = F_thd_alloc(m, v138, int32(8))
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v140 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))) = v130
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(18586424)
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v140
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v157
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4))) = v159 + int32(1)
										} else {
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = int32(0)
										}
										v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 120, 4)))
										if v166 == int32(0) {
										} else {
											v169 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 1))) = uint8(v169)
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
											if v171 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v171
											}
										}
										v176, v176__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v38, int32(1320), v176, v176__h)
										v184 = v38
										return v184
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
		if v16&int32(2) == int32(0) {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v38 = F_alloc_root(m, v36, int32(1400))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v38 == int32(0) {
					return int32(0)
				} else {
					base.MemoryFill(m, v38, int32(0), int32(1400))
					v50 = v38 + int32(1304)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 600, 4))) = v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 604, 4))) = v52
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = int32(8876627)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 608, 4))) = v54
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 8))) = int64(4294967296)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v50
					v63 = int32(18586424)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					if v66 == v63 {
						v184 = v3
						return v184
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v69
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
						v73 = v71 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4))) = v73
						if v73 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v65
						} else {
						}
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
						if v78 == int32(0) {
							v184 = v3
							return v184
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 604, 4))) = v38
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 608, 4))) = v50
							v83 = m.G1
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
							v88 = F_thd_alloc(m, v86, int32(8))
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v88 == int32(0) {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v78
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(18586424)
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v88
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v101
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4))) = v103 + int32(1)
								}
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 120, 4)))
								if v107 == int32(0) {
								} else {
									v110 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 1))) = uint8(v110)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
									if v112 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v112
									}
								}
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								if v118 == int32(18586424) {
									v184 = v3
									return v184
								} else {
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v121
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
									v125 = v123 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v125
									if v125 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v117
									} else {
									}
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
									if v130 == int32(0) {
										v184 = v3
										return v184
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 604, 4))) = v38
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 608, 4))) = v50
										v135 = m.G1
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(372))), 0, 4)))
										v140 = F_thd_alloc(m, v138, int32(8))
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v140 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4))) = v130
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(18586424)
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v140
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v157
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4))) = v159 + int32(1)
											} else {
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = int32(0)
											}
											v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 120, 4)))
											if v166 == int32(0) {
											} else {
												v169 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 1))) = uint8(v169)
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
												if v171 == int32(0) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v171
												}
											}
											v176, v176__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v38, int32(1320), v176, v176__h)
											v184 = v38
											return v184
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			if v11 == int32(18586424) {
				return int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v25
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				v29 = v27 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v29
				if v29 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v10
				} else {
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				return v34
			}
		}
	}
}
func F__ZN13st_select_lex14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	if int32(64) <= l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = int32(0)
	F_my_error(m, int32(1473), v7, v7)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4))) = l1
	v20 = l0 + int32(12)
	goto L6
L4:
	;
	return int32(0)
L5:
	;
	return int32(1)
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = int32(0)
	if v23 == v24 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return base.B2i32(v23 != v24)
L8:
	;
	goto L7
L9:
	;
	v28 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, v23, l1+int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	if v28 == int32(0) {
		v20 = v23
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L8
}
func F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v19 != int32(3) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(16782440)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v35 == int32(5) {
		v60 = int32(0)
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v22 = int32(1)
	if v22 < v19 {
		v31 = v22
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4162, 1))))
	v31 = int32(base.Ui32(v26&int32(2)) >> (uint(int32(1)) % 32))
	goto L1
L5:
	;
	goto L4
L6:
	;
	if l2 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	if v19 == int32(3) {
		v60 = int32(0)
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v42 == v43 {
		v60 = int32(0)
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v46 = v16 + int32(12)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v57
	goto L10
L10:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v60 = v59
	goto L6
L11:
	;
	m.G0 = v16 + int32(32)
	return v245
L12:
	;
	v230 = v16 + int32(12)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v233
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v235
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v237
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v241
	goto L64
L13:
	;
	v65 = l2
	v66 = v4
	goto L16
L14:
	;
	v164 = v4
	goto L15
L15:
	;
	if v31 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L16:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 148, 4)))
	if v76 == int32(0) {
		v155 = v66
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v164 = v155
	goto L15
L18:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v160 != 0 {
		v65 = v160
		v66 = v155
		goto L16
	} else {
		goto L48
	}
L19:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 812, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1272, 4)))
	if v82 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if v31 != 0 {
		v155 = v66
		goto L18
	} else {
		goto L34
	}
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v109
	F_my_error(m, int32(4156), int32(0), v16)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L29
	} else {
		goto L32
	}
L22:
	;
	v83 = v80
	goto L24
L23:
	;
	v83 = int32(0)
	goto L24
L24:
	;
	if v83 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v82 != v80 {
		goto L21
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 808, 8)))
	v90 = int64(32)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1268, 8)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v88), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(v90)%64))), base.I32_wrap_i64(v93), base.I32_wrap_i64(int64(base.Ui64(v93)>>(uint(v90)%64))), int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L20
L29:
	;
	return int32(0)
L30:
	;
	if v102 == int32(0) {
		goto L20
	} else {
		goto L31
	}
L31:
	;
	goto L21
L32:
	;
	v115 = int32(-1)
	if v60 != 0 {
		v218 = v115
		goto L12
	} else {
		goto L33
	}
L33:
	;
	v245 = v115
	goto L11
L34:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 148, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1284, 4))) = v118 + int32(804)
	v125 = F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb(m, l1, v65, l0, v65+int32(1240), int32(1))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	if v66 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v155 = v125
	goto L18
L37:
	;
	goto L38
L38:
	;
	goto L39
L39:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v131 = F_alloc_root(m, v129, int32(176))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v131 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L29
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	v155 = int32(0)
	goto L18
L45:
	;
	goto L46
L46:
	;
	v142 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v131, l1, v66, v125)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L29
	} else {
		goto L47
	}
L47:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 168, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 156, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 164, 4))) = v142 + int32(160)
	v155 = v142
	goto L18
L48:
	;
	goto L17
L49:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v176 == int32(0) {
		v208 = v164
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	v213 = int32(0)
	if v60 == v213 {
		v245 = v213
		goto L11
	} else {
		goto L63
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v208
	goto L51
L53:
	;
	goto L54
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v181 = F_alloc_root(m, v179, int32(176))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v181 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L29
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v208 = int32(0)
	goto L52
L60:
	;
	goto L61
L61:
	;
	v192 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v181, l1, v176, v164)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L29
	} else {
		goto L62
	}
L62:
	;
	v194 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 168, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 156, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 164, 4))) = v192 + int32(160)
	v208 = v192
	goto L52
L63:
	;
	v218 = v213
	goto L12
L64:
	;
	v245 = v218
	goto L11
}
func F__ZN13st_select_lex24increase_derived_recordsEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1420, 4)))
	if v9 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1372, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v38 - int32(2) {
	case 0:
		goto L13
	case 1:
		goto L1
	default:
		goto L12
	}
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 1))))
	if v12 != int32(1) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4)))
	v20 = v8 + int32(12)
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v26 = base.B2i32(v25 == v17)
	if v26 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v25 == v17 {
		goto L1
	} else {
		goto L11
	}
L7:
	;
	if l0 != v25 {
		v20 = v25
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
	goto L9
L11:
	;
	goto L2
L12:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8)))
	if base.Ui64(v44) < base.Ui64(l1^int64(-1)) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8)))
	if base.Ui64(v41) <= base.Ui64(l1) {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = l1
	return
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = l1 + v44
	return
L16:
	;
	goto L17
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = int64(-1)
	goto L1
}
