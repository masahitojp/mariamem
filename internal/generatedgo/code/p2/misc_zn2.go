package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Backward_lifo_buffer5writeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v5 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v10 = v8 - v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v10
		if v9 == int32(0) {
		} else {
			base.MemoryCopy(m, v10, v5, v9)
		}
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = v17 - v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v19
	if v18 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		base.MemoryCopy(m, v19, v21, v18)
	} else {
	}
	return
}
func F__ZN20Frame_range_n_bottom18pre_next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v5)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v6
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v14 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = l1
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v21 = v17 + v18*base.I32_wrap_i64(l1)
			if base.Ui32(v16) < base.Ui32(v21) {
				v23 = v16
			} else {
				v23 = v21
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v23
		}
		v29 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(80))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			if v29 < int32(0) {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
				if v33 != int32(1) {
				} else {
					v36 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v36)
				}
			} else {
				v36 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v36)
			}
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v38)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))) = uint8(v38)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v38)
			return
		}
	}
}
func F__ZN20Show_explain_request21call_in_target_threadEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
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
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(16780264)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))) = uint8(v2)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v20 != 0 {
		v24 = v20 + int32(12)
	} else {
		v24 = v2
	}
	v26 = v13 + int32(12)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v37
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	v46 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(24), v41, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return
	} else {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		v52 = v13 + int32(11)
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 48, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
		if v55 == int32(0) {
			v122 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v122)
			v128 = v122
			if v128 != 0 {
				v129 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
			} else {
			}
			v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
			if v131 == int32(0) {
				v134 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
			} else {
			}
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v137 != 0 {
				v141 = v137 + int32(12)
			} else {
				v141 = int32(0)
			}
			v143 = v13 + int32(12)
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
			v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
			v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
			v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
			m.G0 = v13 + int32(32)
			return
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
			if v58|v59 == int32(0) {
				v63 = int32(1)
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
				if base.Ui32(v63) < base.Ui32(v65) {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(4))), 0, 4)))
					if v71 != 0 {
						v81 = v71
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
						if base.Ui32(v74) <= base.Ui32(v63) {
							v81 = int32(0)
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4)))
							v81 = v80
						}
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 44, 4)))
					if base.Ui32(v74) <= base.Ui32(v63) {
						v81 = int32(0)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(4))), 0, 4)))
						v81 = v80
					}
				}
				if v81 == int32(0) {
					v122 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v122)
					v128 = v122
					if v128 != 0 {
						v129 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
					} else {
					}
					v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
					if v131 == int32(0) {
						v134 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
					} else {
					}
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v137 != 0 {
						v141 = v137 + int32(12)
					} else {
						v141 = int32(0)
					}
					v143 = v13 + int32(12)
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
					m.G0 = v13 + int32(32)
					return
				} else {
					if v50 != 0 {
						v87 = m.G0
						v88 = int32(16)
						v89 = v87 - v88
						m.G0 = v89
						v92 = F___clock_gettime(m, int32(1), v89)
						mBase = m.M
						v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
						v94 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))))
						m.G0 = v89 + v88
						v102 = base.I64_div_u_s(v94+v93*int64(1000000000), int64(1000))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2420, 4)))
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 7448, 8)))
						if base.Ui64(v102) <= base.Ui64(v104) {
							v110 = int64(0)
						} else {
							v109 = base.I64_div_u_s(v102-v104, int64(1000))
							v110 = v109
						}
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
						v112 = F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m, v111, v48, v49, v110)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							return
						} else {
							v114 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v114)
							v128 = v112
							if v128 != 0 {
								v129 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
							} else {
							}
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v131 == int32(0) {
								v134 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
							} else {
							}
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v137 != 0 {
								v141 = v137 + int32(12)
							} else {
								v141 = int32(0)
							}
							v143 = v13 + int32(12)
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
							m.G0 = v13 + int32(32)
							return
						}
					} else {
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
						v118 = F__ZN13Explain_query13print_explainEP18select_result_sinkhb(m, v116, v48, int32(0), v49)
						mBase = m.M
						v119 = m.ExcPending
						if v119 != 0 {
							return
						} else {
							v120 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v120)
							v128 = v118
							if v128 != 0 {
								v129 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
							} else {
							}
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
							if v131 == int32(0) {
								v134 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
							} else {
							}
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v137 != 0 {
								v141 = v137 + int32(12)
							} else {
								v141 = int32(0)
							}
							v143 = v13 + int32(12)
							v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
							m.G0 = v13 + int32(32)
							return
						}
					}
				}
			} else {
				if v50 != 0 {
					v87 = m.G0
					v88 = int32(16)
					v89 = v87 - v88
					m.G0 = v89
					v92 = F___clock_gettime(m, int32(1), v89)
					mBase = m.M
					v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
					v94 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))))
					m.G0 = v89 + v88
					v102 = base.I64_div_u_s(v94+v93*int64(1000000000), int64(1000))
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2420, 4)))
					v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 7448, 8)))
					if base.Ui64(v102) <= base.Ui64(v104) {
						v110 = int64(0)
					} else {
						v109 = base.I64_div_u_s(v102-v104, int64(1000))
						v110 = v109
					}
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
					v112 = F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m, v111, v48, v49, v110)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return
					} else {
						v114 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v114)
						v128 = v112
						if v128 != 0 {
							v129 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
						} else {
						}
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v131 == int32(0) {
							v134 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
						} else {
						}
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v137 != 0 {
							v141 = v137 + int32(12)
						} else {
							v141 = int32(0)
						}
						v143 = v13 + int32(12)
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
						m.G0 = v13 + int32(32)
						return
					}
				} else {
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2352, 4)))
					v118 = F__ZN13Explain_query13print_explainEP18select_result_sinkhb(m, v116, v48, int32(0), v49)
					mBase = m.M
					v119 = m.ExcPending
					if v119 != 0 {
						return
					} else {
						v120 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))) = uint8(v120)
						v128 = v118
						if v128 != 0 {
							v129 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v129)
						} else {
						}
						v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
						if v131 == int32(0) {
							v134 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v134)
						} else {
						}
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v137 != 0 {
							v141 = v137 + int32(12)
						} else {
							v141 = int32(0)
						}
						v143 = v13 + int32(12)
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v144
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v146
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 12, 4))) = v148
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 20, 4))) = v150
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4))) = v152
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 4))) = v154
						m.G0 = v13 + int32(32)
						return
					}
				}
			}
		}
	}
}
func F__ZN20Trigger_creation_ctx5cloneEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = F_alloc_root(m, l1, int32(16))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16841940)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16840692)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v16
		} else {
		}
		return v6
	}
}
func F__ZN20XA_prepare_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))) = uint8(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v19
	v25 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v19+v17+int32(13))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		if v25 != 0 {
			v94 = int32(1)
			m.G0 = v10 + int32(16)
			return v94
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v29 != 0 {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v34 = F_crc32_z(m, v30, v10+int32(3), int32(13))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v34
			} else {
			}
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v37 = int32(1)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v41 = l1 + v38>>(uint(v37)%32)
			if v38&v37 != 0 {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v36)), 0, 4)))
				v50 = v49
			} else {
				v50 = v36
			}
			v51 = m.T0[v50].(func(*base.Module, int32, int32, int32) int32)(m, v41, v10+int32(3), int32(13))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				if v51 != 0 {
					v94 = v37
					m.G0 = v10 + int32(16)
					return v94
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
					v56 = v54 + v55
					if v56 == int32(0) {
						v85 = F__ZN16Log_event_writer12write_footerEv(m, l1)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int32(0)
						} else {
							v94 = base.B2i32(v85 != int32(0))
							m.G0 = v10 + int32(16)
							return v94
						}
					} else {
						v60 = v53 + int32(12)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						if v61 != 0 {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
							v63 = F_crc32_z(m, v62, v60, v56)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v63
						} else {
						}
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v67 = int32(1)
						v69 = l1 + v66>>(uint(v67)%32)
						if v66&v67 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v65)), 0, 4)))
							v75 = v74
						} else {
							v75 = v65
						}
						v76 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, v69, v60, v56)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							if v76 == int32(0) {
								v85 = F__ZN16Log_event_writer12write_footerEv(m, l1)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									v94 = base.B2i32(v85 != int32(0))
									m.G0 = v10 + int32(16)
									return v94
								}
							} else {
								v94 = int32(1)
								m.G0 = v10 + int32(16)
								return v94
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN20cmp_item_sort_string3cmpEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v3)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(32)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 148, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l1, v8+int32(8))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v45 = int32(m.ExcTag)
		v46 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
		if v49 == int32(1) {
			v52 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v52)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			F_my_free(m, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v45)
					m.ExcVals[0] = uint64(v46)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v45)
				m.ExcVals[0] = uint64(v46)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v27 = int32(-1)
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
		if v28 != 0 {
			v72 = v27
			v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
			if v73 == int32(1) {
				v76 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				F_my_free(m, v78)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(112)
					return v72
				}
			} else {
				m.G0 = v8 + int32(112)
				return v72
			}
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
			if v29 != 0 {
				v72 = v27
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
				if v73 == int32(1) {
					v76 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					F_my_free(m, v78)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(112)
						return v72
					}
				} else {
					m.G0 = v8 + int32(112)
					return v72
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v25 == int32(0) {
					v72 = base.B2i32(v30|v25 != int32(0))
					v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
					if v73 == int32(1) {
						v76 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F_my_free(m, v78)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(112)
							return v72
						}
					} else {
						m.G0 = v8 + int32(112)
						return v72
					}
				} else {
					if v30 == int32(0) {
						v72 = base.B2i32(v30|v25 != int32(0))
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v73 == int32(1) {
							v76 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v78)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 + int32(112)
								return v72
							}
						} else {
							m.G0 = v8 + int32(112)
							return v72
						}
					} else {
						v35 = int32(4)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v40 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v30+v35, v25+v35, v39)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							v45 = int32(m.ExcTag)
							v46 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v49 == int32(1) {
								v52 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v52)
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v54)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v45)
										m.ExcVals[0] = uint64(v46)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v45)
									m.ExcVals[0] = uint64(v46)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v72 = base.B2i32(v40 != int32(0))
							v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v73 == int32(1) {
								v76 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v76)
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v78)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 + int32(112)
									return v72
								}
							} else {
								m.G0 = v8 + int32(112)
								return v72
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v15 int32
	_ = v15
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	v3 = l2
	v5 = int32(0)
	v6, v6__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16948812)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	v15 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v15
	base.Simd_p_v128_store(m, l0, int32(32), v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))) = uint8(v3)
	base.Simd_p_v128_store(m, l0, int32(72), v6, v6__h)
	base.Simd_p_v128_store(m, l0, int32(88), v6, v6__h)
	base.Simd_p_v128_store(m, l0, int32(104), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 119, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l0 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l0 + int32(20)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v43 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v44 = m.G0
	v49 = v43
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = l0 + int32(32)
	return l0
L4:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	goto L6
L5:
	;
	goto L3
L6:
	;
	v56 = F_alloc_root(m, l1, int32(8))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v56 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L16
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(18584248)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v56
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79 + int32(1)
	goto L12
L16:
	;
	v84 = F_alloc_root(m, l1, int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v84 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L10
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v111 != 0 {
		v49 = v111
		goto L4
	} else {
		goto L25
	}
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(0)
	goto L21
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v49 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(18584248)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v84
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v107 + int32(1)
	goto L21
L25:
	;
	goto L5
}
func F__ZN21Gcalc_result_receiver12single_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v10 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(8), int32(512))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			v32 = int32(1)
			return v32
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = l1
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1)
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l2
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = l2
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v24 + int32(4)
			v29 = F__ZN21Gcalc_result_receiver14complete_shapeEv(m, l0)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v32 = v29
				return v32
			}
		}
	}
}
func F__ZN21Gcalc_result_receiver14complete_shapeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 float64
	_ = v26
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v41 int32
	_ = v41
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v47 float64
	_ = v47
	var v48 float64
	_ = v48
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 float64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 float64
	_ = v95
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v7 {
	case 0:
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v8
		return int32(0)
	case 1:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		switch v12 {
		case 0:
			v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
			mBase = m.M
			v83 = m.ExcPending
			if v83 != 0 {
				return int32(0)
			} else {
				if v80 != 0 {
					v134 = int32(1)
					return v134
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v90 = int32(8)
					v91 = v89 + v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if v110 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
						return int32(0)
					} else {
						if v114 == int32(3) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
							return int32(0)
						} else {
							v128 = int32(0)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v129 != 0 {
								v134 = v128
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v114 == v130 {
									v134 = v128
								} else {
									v132 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
									v134 = v128
								}
							}
							return v134
						}
					}
				}
			}
		default:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v19 - int32(4)
			v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
			mBase = m.M
			v83 = m.ExcPending
			if v83 != 0 {
				return int32(0)
			} else {
				if v80 != 0 {
					v134 = int32(1)
					return v134
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v90 = int32(8)
					v91 = v89 + v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if v110 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
						return int32(0)
					} else {
						if v114 == int32(3) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
							return int32(0)
						} else {
							v128 = int32(0)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v129 != 0 {
								v134 = v128
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v114 == v130 {
									v134 = v128
								} else {
									v132 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
									v134 = v128
								}
							}
							return v134
						}
					}
				}
			}
		case 3:
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v13
			return int32(0)
		}
	default:
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		switch v23 - int32(2) {
		case 0:
			v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
			v46 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			v47 = v46
			v48 = v45
			if base.F64_ne(v47, v48) != 0 {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67+int32(4))), 0, 4))) = v7
				v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					if v80 != 0 {
						v134 = int32(1)
						return v134
					} else {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v90 = int32(8)
						v91 = v89 + v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						if v110 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
							return int32(0)
						} else {
							if v114 == int32(3) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
								return int32(0)
							} else {
								v128 = int32(0)
								v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
								if v129 != 0 {
									v134 = v128
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v114 == v130 {
										v134 = v128
									} else {
										v132 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
										v134 = v128
									}
								}
								return v134
							}
						}
					}
				}
			} else {
				v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
				v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
				if base.F64_ne(v51, v52) != 0 {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67+int32(4))), 0, 4))) = v7
					v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						if v80 != 0 {
							v134 = int32(1)
							return v134
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v90 = int32(8)
							v91 = v89 + v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							if v110 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
								return int32(0)
							} else {
								if v114 == int32(3) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
									return int32(0)
								} else {
									v128 = int32(0)
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
									if v129 != 0 {
										v134 = v128
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										if v114 == v130 {
											v134 = v128
										} else {
											v132 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
											v134 = v128
										}
									}
									return v134
								}
							}
						}
					}
				} else {
					v55 = v7 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v55
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v58+int32(4))), 0, 4))) = v55
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if v110 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
						return int32(0)
					} else {
						if v114 == int32(3) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
							return int32(0)
						} else {
							v128 = int32(0)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v129 != 0 {
								v134 = v128
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v114 == v130 {
									v134 = v128
								} else {
									v132 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
									v134 = v128
								}
							}
							return v134
						}
					}
				}
			}
		case 1:
			v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
			v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
			v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
			v34 = base.F64_add(v26, base.F64_sub(base.F64_mul(v27, v28), base.F64_mul(v30, v31)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v34
			if base.F64_lt(base.F64_abs(v34), float64(1e-08)) == int32(0) {
				v47 = v27
				v48 = v31
				if base.F64_ne(v47, v48) != 0 {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67+int32(4))), 0, 4))) = v7
					v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						if v80 != 0 {
							v134 = int32(1)
							return v134
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v90 = int32(8)
							v91 = v89 + v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							if v110 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
								return int32(0)
							} else {
								if v114 == int32(3) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
									return int32(0)
								} else {
									v128 = int32(0)
									v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
									if v129 != 0 {
										v134 = v128
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										if v114 == v130 {
											v134 = v128
										} else {
											v132 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
											v134 = v128
										}
									}
									return v134
								}
							}
						}
					}
				} else {
					v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
					if base.F64_ne(v51, v52) != 0 {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67+int32(4))), 0, 4))) = v7
						v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							if v80 != 0 {
								v134 = int32(1)
								return v134
							} else {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v90 = int32(8)
								v91 = v89 + v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
								if v110 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
									return int32(0)
								} else {
									if v114 == int32(3) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
										return int32(0)
									} else {
										v128 = int32(0)
										v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
										if v129 != 0 {
											v134 = v128
										} else {
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											if v114 == v130 {
												v134 = v128
											} else {
												v132 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
												v134 = v128
											}
										}
										return v134
									}
								}
							}
						}
					} else {
						v55 = v7 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v55
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v58+int32(4))), 0, 4))) = v55
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						if v110 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
							return int32(0)
						} else {
							if v114 == int32(3) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
								return int32(0)
							} else {
								v128 = int32(0)
								v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
								if v129 != 0 {
									v134 = v128
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									if v114 == v130 {
										v134 = v128
									} else {
										v132 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
										v134 = v128
									}
								}
								return v134
							}
						}
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v41
				return int32(0)
			}
		default:
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67+int32(4))), 0, 4))) = v7
			v80 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(16), int32(512))
			mBase = m.M
			v83 = m.ExcPending
			if v83 != 0 {
				return int32(0)
			} else {
				if v80 != 0 {
					v134 = int32(1)
					return v134
				} else {
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85)), 0, 8))) = v87
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v90 = int32(8)
					v91 = v89 + v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v91
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v91)), 0, 8))) = v95
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v97 + v90
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v106)), 0, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v110 + int32(1)
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					if v110 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v114
						return int32(0)
					} else {
						if v114 == int32(3) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v122 + int32(1)
							return int32(0)
						} else {
							v128 = int32(0)
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v129 != 0 {
								v134 = v128
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								if v114 == v130 {
									v134 = v128
								} else {
									v132 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v132)
									v134 = v128
								}
							}
							return v134
						}
					}
				}
			}
		}
	}
}
func F__ZN21Gis_multi_line_string14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v120 int32
	_ = v120
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v9 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v120 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v120
	return v120
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v13 = int32(1)
	v14 = int32(4)
	v15 = l3 + v14
	v18 = F__ZN13Binary_string7reserveEmm(m, v15, v14, int32(512))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v103
L4:
	;
	return int32(0)
L5:
	;
	if v18 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v22 + int32(4)
	v26 = F_json_scan_next(m, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v12)), 0, 4))) = v77
	v103 = int32(0)
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(5)
	return int32(1)
L9:
	;
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v83 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L31
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v80 != 0 {
		v103 = int32(1)
		goto L3
	} else {
		goto L29
	}
L15:
	;
	goto L14
L16:
	;
	if v38 != int32(5) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v41 = int32(1)
	v42 = F_json_read_value(m, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v77 = v34
	goto L15
L20:
	;
	if v42 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v44 != int32(2) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v49 = F__ZN13Binary_string7reserveEmm(m, v15, int32(5), int32(512))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v49 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v52 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v51 + v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v55)), 0, 1))) = uint8(v52)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v60)), 0, 4))) = int32(2)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v64 + int32(4)
	v68 = F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String(m, l3, l1, l2, l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v68 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v71 = v34 + int32(1)
	v72 = F_json_scan_next(m, l1)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v72 == int32(0) {
		v34 = v71
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v77 = v71
	goto L15
L29:
	;
	if v77 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v94 = l1 + int32(16)
	goto L8
L31:
	;
	v94 = l1 + int32(16)
	goto L8
}
func F__ZN21Json_schema_min_items8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 float64
	_ = v64
	var v65 float64
	_ = v65
	var v70 int32
	_ = v70
	v6 = float64(0)
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	base.MemoryCopy(m, v9+int32(8), l1, int32(104))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v16 != int32(2) {
		v70 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(112)
	return v70
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v22 = F_json_scan_next(m, v9+int32(8))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v70 = base.F64_gt(v65, v64)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	if v22 != 0 {
		v64 = v6
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	if v26 < v19 {
		v64 = v6
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v29 = int32(1)
	v31 = int32(0)
	goto L8
L8:
	;
	v38 = F_json_read_value(m, v9+int32(8))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v64 = base.F64_convert_i32_u(v49)
	goto L3
L10:
	;
	if v38 != 0 {
		v70 = v29
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v40 <= int32(2) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v46 = F_json_skip_to_level(m, v9+int32(8), v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v49 = v31 + int32(1)
	v52 = F_json_scan_next(m, v9+int32(8))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	if v46 != 0 {
		v70 = v29
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	if v52 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	if v19 <= v56 {
		v31 = v49
		goto L8
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L9
L21:
	;
	goto L20
}
func F__ZN21Partition_read_cursorD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023216)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v8 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023368)
	goto L13
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v18].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v16 != int32(18584248) {
		v12 = v16
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	return l0
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v38 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v38)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F_my_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN21ddl_log_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	v10 = int32(8)
	v12 = int32(1)
	if l2 <= int32(1145) {
		switch l2 - int32(29) {
		case 0, 15:
			v32 = v12
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
			v32 = int32(0)
		default:
			switch l2 - int32(138) {
			case 0, 17:
				v32 = v12
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
				v32 = int32(0)
			default:
				if l2 != int32(6) {
					v32 = int32(0)
				} else {
					v27 = F__my_thread_var(m)
					mBase = m.M
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					if v28 == int32(44) {
						v32 = v12
					} else {
						v32 = int32(0)
					}
				}
			}
		}
	} else {
		if l2 == int32(1146) {
			v32 = v12
		} else {
			if l2 == int32(1347) {
				v32 = v12
			} else {
				if l2 != int32(1932) {
					v32 = int32(0)
				} else {
					v32 = v12
				}
			}
		}
	}
	if v32 != 0 {
		v55 = int32(1)
		v56 = v10
		v57 = l0 + v56
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v58 + int32(1)
		v63 = v55
	} else {
		v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v34 == int32(0) {
			if base.Ui32(l2-int32(6)) < base.Ui32(int32(2)) {
				v55 = int32(1)
				v56 = v10
				v57 = l0 + v56
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v58 + int32(1)
				v63 = v55
			} else {
				if l2 == int32(1454) {
					v55 = int32(1)
					v56 = v10
					v57 = l0 + v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v58 + int32(1)
					v63 = v55
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v46 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
					} else {
					}
					v50 = int32(0)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					if v52 != int32(2) {
						v63 = v50
					} else {
						v55 = v50
						v56 = int32(12)
						v57 = l0 + v56
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v58 + int32(1)
						v63 = v55
					}
				}
			}
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v46 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
			} else {
			}
			v50 = int32(0)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if v52 != int32(2) {
				v63 = v50
			} else {
				v55 = v50
				v56 = int32(12)
				v57 = l0 + v56
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v58 + int32(1)
				v63 = v55
			}
		}
	}
	return v63
}
func F__ZN21sp_instr_copen_by_ref12get_psi_infoEv(m *base.Module, l0 int32) int32 {
	return int32(18769336)
}
func F__ZN21sp_instr_copen_by_ref5printEP6String(m *base.Module, l0 int32, l1 int32) {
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
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m, l0, l1, int32(17029208), v7, v9, int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN21sp_instr_copen_by_ref9exec_coreEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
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
	var v108 int32
	_ = v108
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
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4376, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		v23 = v21 - v22
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4396, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2352, 4)))
		if base.Ui32(v26) <= base.Ui32(v23) {
			v63 = v4
			v65 = l0 + int32(100)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4)))
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
			if base.Ui32(v69) < base.Ui32(v70) {
				v73 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(1))
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					if v73 == int32(0) {
						v159 = int32(-1)
						m.G0 = v11 + int32(16)
						return v159
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4)))
						if v78 != 0 {
							v79 = F__ZN9sp_cursor5closeEP3THD(m, v73, l1)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
								v83, v83__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
								v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
									v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
									v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
										v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
										v108 = v106 & int32(65531)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
										if v20 == int32(0) {
											v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												v118 = v113
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
												v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
													v159 = v118
													m.G0 = v11 + int32(16)
													return v159
												}
											}
										} else {
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
											v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
											mBase = m.M
											v117 = m.ExcPending
											if v117 != 0 {
												return int32(0)
											} else {
												v118 = v116
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
												v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
													v159 = v118
													m.G0 = v11 + int32(16)
													return v159
												}
											}
										}
									}
								}
							}
						} else {
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
							v83, v83__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
							v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
								return int32(0)
							} else {
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
								v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
								v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
									v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
									v108 = v106 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
									if v20 == int32(0) {
										v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											v118 = v113
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
											v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
												v159 = v118
												m.G0 = v11 + int32(16)
												return v159
											}
										}
									} else {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
										v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
										mBase = m.M
										v117 = m.ExcPending
										if v117 != 0 {
											return int32(0)
										} else {
											v118 = v116
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
											v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
												v159 = v118
												m.G0 = v11 + int32(16)
												return v159
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v127 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(0))
				mBase = m.M
				v128 = m.ExcPending
				if v128 != 0 {
					return int32(0)
				} else {
					if v127 != 0 {
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4)))
						if v129 != 0 {
							v137 = F__ZN9sp_cursor5closeEP3THD(m, v127, l1)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								return int32(0)
							} else {
								v139 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 1))) = uint8(v139)
								v141, v141__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v127, int32(8), v141, v141__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4))) = v139
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 1))) = uint8(v139)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 40, 4))) = v139
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4))) = l1
								if v20 == v139 {
									v154 = F__ZN9sp_cursor4openEP3THDb(m, v127, l1, int32(0))
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return int32(0)
									} else {
										v159 = v154
										m.G0 = v11 + int32(16)
										return v159
									}
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
									v157 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v127, l1, v63, v156)
									mBase = m.M
									v158 = m.ExcPending
									if v158 != 0 {
										return int32(0)
									} else {
										v159 = v157
										m.G0 = v11 + int32(16)
										return v159
									}
								}
							}
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
							F_my_error(m, int32(4210), int32(0), v11)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return int32(0)
							} else {
								v159 = int32(-1)
								m.G0 = v11 + int32(16)
								return v159
							}
						}
					} else {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
						F_my_error(m, int32(4210), int32(0), v11)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							return int32(0)
						} else {
							v159 = int32(-1)
							m.G0 = v11 + int32(16)
							return v159
						}
					}
				}
			}
		} else {
			v29 = v25 + int32(2348)
			v31 = v11 + int32(12)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
			if base.Ui32(v33) <= base.Ui32(v23) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
				if v35 == int32(0) {
				} else {
					base.MemoryFill(m, v31, int32(0), v35)
				}
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
				if v40 == int32(0) {
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					base.MemoryCopy(m, v31, v43+v23*v40, v40)
				}
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
			if v51 == int32(0) {
				v63 = v4
				v65 = l0 + int32(100)
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
				if base.Ui32(v69) < base.Ui32(v70) {
					v73 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(1))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 == int32(0) {
							v159 = int32(-1)
							m.G0 = v11 + int32(16)
							return v159
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4)))
							if v78 != 0 {
								v79 = F__ZN9sp_cursor5closeEP3THD(m, v73, l1)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
									v83, v83__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
									v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
										v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
										v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
											v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
											v108 = v106 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
											if v20 == int32(0) {
												v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
												mBase = m.M
												v114 = m.ExcPending
												if v114 != 0 {
													return int32(0)
												} else {
													v118 = v113
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
													v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
														v159 = v118
														m.G0 = v11 + int32(16)
														return v159
													}
												}
											} else {
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
												v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
												mBase = m.M
												v117 = m.ExcPending
												if v117 != 0 {
													return int32(0)
												} else {
													v118 = v116
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
													v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
														v159 = v118
														m.G0 = v11 + int32(16)
														return v159
													}
												}
											}
										}
									}
								}
							} else {
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
								v83, v83__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
								v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
									v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
									v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
										v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
										v108 = v106 & int32(65531)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
										if v20 == int32(0) {
											v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												v118 = v113
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
												v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
													v159 = v118
													m.G0 = v11 + int32(16)
													return v159
												}
											}
										} else {
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
											v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
											mBase = m.M
											v117 = m.ExcPending
											if v117 != 0 {
												return int32(0)
											} else {
												v118 = v116
												v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
												v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
													v159 = v118
													m.G0 = v11 + int32(16)
													return v159
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v127 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(0))
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						if v127 != 0 {
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4)))
							if v129 != 0 {
								v137 = F__ZN9sp_cursor5closeEP3THD(m, v127, l1)
								mBase = m.M
								v138 = m.ExcPending
								if v138 != 0 {
									return int32(0)
								} else {
									v139 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 1))) = uint8(v139)
									v141, v141__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v127, int32(8), v141, v141__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4))) = v139
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 1))) = uint8(v139)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 40, 4))) = v139
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4))) = l1
									if v20 == v139 {
										v154 = F__ZN9sp_cursor4openEP3THDb(m, v127, l1, int32(0))
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											return int32(0)
										} else {
											v159 = v154
											m.G0 = v11 + int32(16)
											return v159
										}
									} else {
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
										v157 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v127, l1, v63, v156)
										mBase = m.M
										v158 = m.ExcPending
										if v158 != 0 {
											return int32(0)
										} else {
											v159 = v157
											m.G0 = v11 + int32(16)
											return v159
										}
									}
								}
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
								F_my_error(m, int32(4210), int32(0), v11)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									v159 = int32(-1)
									m.G0 = v11 + int32(16)
									return v159
								}
							}
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
							F_my_error(m, int32(4210), int32(0), v11)
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
								return int32(0)
							} else {
								v159 = int32(-1)
								m.G0 = v11 + int32(16)
								return v159
							}
						}
					}
				}
			} else {
				v57 = F___dynamic_cast(m, v51, int32(17029048), int32(17029092), int32(0))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v57 == int32(0) {
						v63 = v4
					} else {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 4)))
						v63 = v61
					}
					v65 = l0 + int32(100)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
					if base.Ui32(v69) < base.Ui32(v70) {
						v73 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(1))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 == int32(0) {
								v159 = int32(-1)
								m.G0 = v11 + int32(16)
								return v159
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4)))
								if v78 != 0 {
									v79 = F__ZN9sp_cursor5closeEP3THD(m, v73, l1)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										v81 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
										v83, v83__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
										v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
											v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
											v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
												v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
												v108 = v106 & int32(65531)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
												if v20 == int32(0) {
													v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
													mBase = m.M
													v114 = m.ExcPending
													if v114 != 0 {
														return int32(0)
													} else {
														v118 = v113
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
														v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
															v159 = v118
															m.G0 = v11 + int32(16)
															return v159
														}
													}
												} else {
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
													v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
													mBase = m.M
													v117 = m.ExcPending
													if v117 != 0 {
														return int32(0)
													} else {
														v118 = v116
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
														v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
															v159 = v118
															m.G0 = v11 + int32(16)
															return v159
														}
													}
												}
											}
										}
									}
								} else {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 24, 1))) = uint8(v81)
									v83, v83__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v73, int32(8), v83, v83__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 72, 4))) = v81
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 1))) = uint8(v81)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4))) = v81
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4))) = l1
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
									v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
										v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 26, 2))))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
										v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
											v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))))
											v108 = v106 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 26, 2))) = uint16(v108)
											if v20 == int32(0) {
												v113 = F__ZN9sp_cursor4openEP3THDb(m, v73, l1, int32(1))
												mBase = m.M
												v114 = m.ExcPending
												if v114 != 0 {
													return int32(0)
												} else {
													v118 = v113
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
													v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
														v159 = v118
														m.G0 = v11 + int32(16)
														return v159
													}
												}
											} else {
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
												v116 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v73, l1, v63, v115)
												mBase = m.M
												v117 = m.ExcPending
												if v117 != 0 {
													return int32(0)
												} else {
													v118 = v116
													v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
													v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v119)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 26, 2))) = uint16(v99)
														v159 = v118
														m.G0 = v11 + int32(16)
														return v159
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v127 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, l1, v65, int32(0))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							return int32(0)
						} else {
							if v127 != 0 {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4)))
								if v129 != 0 {
									v137 = F__ZN9sp_cursor5closeEP3THD(m, v127, l1)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return int32(0)
									} else {
										v139 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 24, 1))) = uint8(v139)
										v141, v141__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v127, int32(8), v141, v141__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 72, 4))) = v139
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 56, 1))) = uint8(v139)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 40, 4))) = v139
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4))) = l1
										if v20 == v139 {
											v154 = F__ZN9sp_cursor4openEP3THDb(m, v127, l1, int32(0))
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												return int32(0)
											} else {
												v159 = v154
												m.G0 = v11 + int32(16)
												return v159
											}
										} else {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
											v157 = F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m, v127, l1, v63, v156)
											mBase = m.M
											v158 = m.ExcPending
											if v158 != 0 {
												return int32(0)
											} else {
												v159 = v157
												m.G0 = v11 + int32(16)
												return v159
											}
										}
									}
								} else {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
									F_my_error(m, int32(4210), int32(0), v11)
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
										return int32(0)
									} else {
										v159 = int32(-1)
										m.G0 = v11 + int32(16)
										return v159
									}
								}
							} else {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2436, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
								F_my_error(m, int32(4210), int32(0), v11)
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
									return int32(0)
								} else {
									v159 = int32(-1)
									m.G0 = v11 + int32(16)
									return v159
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN22Query_cache_wait_stateD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 != 0 {
		v7 = l0 + int32(4)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v4 == int32(0) {
			v14 = F__current_thd(m)
			mBase = m.M
			v15 = v14
		} else {
			v15 = v4
		}
		if v7 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7168, 4))) = v20
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7164, 4))) = v22
		} else {
		}
	} else {
	}
	return
}
func F__ZN22Sql_cmd_truncate_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int64
	_ = v350
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int64
	_ = v359
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v384 int32
	_ = v384
	v3 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 324, 4)))
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v3
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 244, 4)))
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v19 + int32(16)
	if v341 != 0 {
		goto L105
	} else {
		goto L106
	}
L2:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v325 != 0 {
		goto L101
	} else {
		goto L102
	}
L3:
	;
	v307 = int32(0)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v312 = F__Z13write_bin_logP3THDbPKcmb(m, l1, base.B2i32(v298 == v307), v309, v310, v307)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L13
	} else {
		goto L100
	}
L4:
	;
	v51 = m.G0
	v53 = v51 - int32(32)
	m.G0 = v53
	v56 = v19 + int32(15)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 224, 4)))
	if v24 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	if v25 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v28 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 552, 4)))
	if v31 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	if v34 != int32(2) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 636, 4)))
	v40 = base.B2i32(v37 == int32(1))
	goto L12
L11:
	;
	v40 = v3
	goto L12
L12:
	;
	F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST(m, l1, v16)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v46 = F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb(m, l1, v16, int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v40 == int32(0) {
		v324 = v46
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v298 = v46
	goto L3
L17:
	;
	m.G0 = v53 + int32(32)
	if v181 != 0 {
		goto L61
	} else {
		goto L62
	}
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v147)
	if v143 != 0 {
		goto L47
	} else {
		goto L48
	}
L19:
	;
	v142 = v136
	v143 = v137
	v147 = int32(0)
	goto L18
L20:
	;
	if v126 == int32(0) {
		v136 = v124
		v137 = v125
		goto L19
	} else {
		goto L46
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v61 = F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m, l1, v58, v59, int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v74 = int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v78 = int32(0)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v81 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, l1, v75+int32(3528), v16, v78, v79, v78)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L13
	} else {
		goto L28
	}
L24:
	;
	if v61 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v181 = int32(1)
	goto L17
L26:
	;
	goto L27
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 776, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 772, 4))) = v70
	v124 = v61
	v125 = base.B2i32(v69 != int32(0))
	v126 = v67
	goto L20
L28:
	;
	if v81 != 0 {
		v181 = v74
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v85 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l1, v16, int32(3), int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	if v85 == int32(0) {
		v181 = v74
		goto L17
	} else {
		goto L31
	}
L31:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 776, 4)))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 727, 1))))
	if v91 != 0 {
		v100 = int32(1)
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 548, 4)))
	if v89 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v92 = int32(0)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 432, 4)))
	if v93 == v92 {
		v100 = v92
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(36))), 0, 4)))
	v100 = v98
	goto L32
L35:
	;
	v108 = int32(1)
	if v100 == v108 {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE(m, v85)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L13
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v85)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L13
	} else {
		goto L40
	}
L39:
	;
	goto L35
L40:
	;
	goto L35
L41:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v111
	F_my_error(m, int32(1146), int32(0), v53)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L13
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v119 = int32(0)
	v120 = base.B2i32(v89 != v119)
	if v101 == int32(2) {
		v136 = v119
		v137 = v120
		goto L19
	} else {
		goto L45
	}
L44:
	;
	v181 = v108
	goto L17
L45:
	;
	v124 = v119
	v125 = v120
	v126 = v100
	goto L20
L46:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v142 = v124
	v143 = v125
	v147 = int32(base.Ui32(v131&int32(4)) >> (uint(int32(2)) % 32))
	goto L18
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4))) = int32(8781779)
	F_my_error(m, int32(4137), int32(0), v53+int32(16))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L13
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v158 = int32(0)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v159 == v158 {
		v181 = v158
		goto L17
	} else {
		goto L51
	}
L50:
	;
	v181 = int32(1)
	goto L17
L51:
	;
	if v147 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v164 = int32(27)
	goto L54
L53:
	;
	v164 = int32(2)
	goto L54
L54:
	;
	v165 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l1, v142, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L13
	} else {
		goto L55
	}
L55:
	;
	if v165 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v181 = int32(1)
	goto L17
L57:
	;
	goto L58
L58:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v168
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v170 != int32(1) {
		v181 = v158
		goto L17
	} else {
		goto L59
	}
L59:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l1, v173, int32(2), int32(0))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L13
	} else {
		goto L60
	}
L60:
	;
	v181 = v158
	goto L17
L61:
	;
	v341 = int32(1)
	goto L1
L62:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v188 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 15, 1))))
	if v189 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v324 = int32(2)
	goto L2
L65:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v194 = F__Z17dd_recreate_tableP3THDPKcS2_(m, l1, v192, v193)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L13
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v225 = F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb(m, l1, v16, int32(0))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L13
	} else {
		goto L77
	}
L68:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v196 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v216 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v216
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v16, v216)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L13
	} else {
		goto L75
	}
L70:
	;
	v200 = l1 + int32(10564)
	v202 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v200, l1, int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L13
	} else {
		goto L71
	}
L71:
	;
	if v202 == int32(0) {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v206 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, v200, l1, v206, v206)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L13
	} else {
		goto L73
	}
L73:
	;
	v210 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v210
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v16, v210)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L13
	} else {
		goto L74
	}
L74:
	;
	goto L64
L75:
	;
	if v194 == int32(0) {
		v298 = v216
		goto L3
	} else {
		goto L76
	}
L76:
	;
	goto L64
L77:
	;
	if v225 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v229 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v286 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v286
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v16, v286)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L13
	} else {
		goto L98
	}
L81:
	;
	v280 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = v280
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v16, v280)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L13
	} else {
		goto L97
	}
L82:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 112, 4)))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 10, 1))))
	if v235&int32(12) == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v241 = l1 + int32(10564)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 36, 4)))
	if v245 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v270 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v241, l1, int32(0))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L13
	} else {
		goto L94
	}
L85:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v249 = v245
	goto L88
L86:
	;
	goto L87
L87:
	;
	v267 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 527, 1))) = uint8(v267)
	goto L84
L88:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 148, 4)))
	if v252 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	if v261 != 0 {
		v249 = v261
		goto L88
	} else {
		goto L93
	}
L91:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	if v255 != v246 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v257 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 527, 1))) = uint8(v257)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 52, 1))) = uint8(v257)
	goto L90
L93:
	;
	goto L89
L94:
	;
	if v270 == int32(0) {
		goto L81
	} else {
		goto L95
	}
L95:
	;
	v274 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, v241, l1, v274, v274)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L13
	} else {
		goto L96
	}
L96:
	;
	goto L81
L97:
	;
	v298 = v280
	goto L3
L98:
	;
	v291 = int32(1)
	if v225 == v291 {
		v298 = v291
		goto L3
	} else {
		goto L99
	}
L99:
	;
	goto L64
L100:
	;
	v324 = v312 | v298
	goto L2
L101:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v325, int32(8))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L13
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v341 = base.B2i32(v324 != int32(0))
	goto L1
L104:
	;
	goto L103
L105:
	;
	return v341
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v348 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 564, 1))))
	if v349 != 0 {
		goto L105
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v350 = int64(0)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 556, 4)))
	switch v354 - int32(3) {
	case 0:
		goto L115
	default:
		goto L114
	case 2, 3:
		goto L112
	}
L110:
	;
	goto L109
L111:
	;
	goto L105
L112:
	;
	goto L111
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 544, 8))) = v350
	goto L121
L114:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 688, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 552, 4))) = v366
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 536, 8))) = v350
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 564, 1))))
	if v371 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 688, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 60, 4)))
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 536, 8))) = v359 + v350
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 552, 4))) = v358 + v362
	goto L113
L116:
	;
	v372 = int32(3)
	goto L118
L117:
	;
	v372 = int32(1)
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 556, 4))) = v372
	if v371 == int32(0) {
		goto L113
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 560, 4))) = int32(3)
	goto L113
L121:
	;
	goto L122
L122:
	;
	v384 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(18))), 0, 1))) = uint8(v384)
	goto L112
}
func F__ZN22select_union_recursive9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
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
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10364, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10460, 1))))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	switch v18 - int32(1) {
	case 0, 5:
		v28 = v14
	default:
		v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 8)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10460, 1))) = uint8(base.B2i32(v21&int64(6291456) != int64(0)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v28 = v27
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10364, 4))) = int32(2)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16248, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v35 = v33 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 688, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4))) = v35
	v40 = F__ZN11select_unit9send_dataER4ListI4ItemE(m, l0, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		return int32(0)
	} else {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16248, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 688, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 64, 4))) = v38
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10364, 4))) = v15
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10460, 1))) = uint8(v16)
		if v40 != 0 {
			v159 = v40
			m.G0 = v12 + int32(16)
			return v159
		} else {
			v52 = int32(0)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			if v53 == int32(121) {
				v159 = v52
				m.G0 = v12 + int32(16)
				return v159
			} else {
				if v53 == int32(141) {
					v159 = v52
					m.G0 = v12 + int32(16)
					return v159
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 36, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 3568, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 3568, 4))) = v64 + int32(1)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 32, 4)))
					v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10112, 8)))
					v72 = v70 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10112, 8))) = v72
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
					v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4544, 8)))
					if base.Ui64(v75) < base.Ui64(v72) {
						F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v69)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1064, 4)))
							if v79 == int32(0) {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 648, 4)))
								v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, v61, v59)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v143 = v84
									if v143 == int32(0) {
										v159 = v52
										m.G0 = v12 + int32(16)
										return v159
									} else {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
										v156 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v148, v149, v150, l0+int32(84), v143, int32(1), v12+int32(15))
										mBase = m.M
										v157 = m.ExcPending
										if v157 != 0 {
											return int32(0)
										} else {
											v159 = v156
											m.G0 = v12 + int32(16)
											return v159
										}
									}
								}
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
								v90 = m.G0
								v92 = v90 - int32(16)
								m.G0 = v92
								v95 = F_gettimeofday(m, v92)
								mBase = m.M
								if v95 == int32(0) {
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 8)))
									v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
									v107 = v98 + v99*int64(1000000)
								} else {
									v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
									v107 = v104 + int64(1)
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v107
								m.G0 = v92 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v107
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10640, 4)))
								if v114 != 0 {
									v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
									v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10648, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8))) = v115 + (v107 - v116)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10640, 4))) = int32(0)
								} else {
								}
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 648, 4)))
								v124 = m.T0[v123].(func(*base.Module, int32, int32) int32)(m, v61, v59)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									return int32(0)
								} else {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1064, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4)))
									v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v130 + int64(1)
									v134 = F_my_timer_microseconds(m)
									mBase = m.M
									v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
									v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8))) = v134 - v135 + v137
									F__Z24process_gap_time_trackerP3THDy(m, v128, v134)
									mBase = m.M
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 24, 4)))
									if v141 != 0 {
										F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v128, v141, v134)
										mBase = m.M
									} else {
									}
									v143 = v124
									if v143 == int32(0) {
										v159 = v52
										m.G0 = v12 + int32(16)
										return v159
									} else {
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
										v156 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v148, v149, v150, l0+int32(84), v143, int32(1), v12+int32(15))
										mBase = m.M
										v157 = m.ExcPending
										if v157 != 0 {
											return int32(0)
										} else {
											v159 = v156
											m.G0 = v12 + int32(16)
											return v159
										}
									}
								}
							}
						}
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1064, 4)))
						if v79 == int32(0) {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 648, 4)))
							v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, v61, v59)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								v143 = v84
								if v143 == int32(0) {
									v159 = v52
									m.G0 = v12 + int32(16)
									return v159
								} else {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
									v156 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v148, v149, v150, l0+int32(84), v143, int32(1), v12+int32(15))
									mBase = m.M
									v157 = m.ExcPending
									if v157 != 0 {
										return int32(0)
									} else {
										v159 = v156
										m.G0 = v12 + int32(16)
										return v159
									}
								}
							}
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 32, 4)))
							v90 = m.G0
							v92 = v90 - int32(16)
							m.G0 = v92
							v95 = F_gettimeofday(m, v92)
							mBase = m.M
							if v95 == int32(0) {
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 8)))
								v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
								v107 = v98 + v99*int64(1000000)
							} else {
								v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
								v107 = v104 + int64(1)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v107
							m.G0 = v92 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8))) = v107
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10640, 4)))
							if v114 != 0 {
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
								v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10648, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8))) = v115 + (v107 - v116)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10640, 4))) = int32(0)
							} else {
							}
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 648, 4)))
							v124 = m.T0[v123].(func(*base.Module, int32, int32) int32)(m, v61, v59)
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								return int32(0)
							} else {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1064, 4)))
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 32, 4)))
								v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v130 + int64(1)
								v134 = F_my_timer_microseconds(m)
								mBase = m.M
								v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8)))
								v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8))) = v134 - v135 + v137
								F__Z24process_gap_time_trackerP3THDy(m, v128, v134)
								mBase = m.M
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 24, 4)))
								if v141 != 0 {
									F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v128, v141, v134)
									mBase = m.M
								} else {
								}
								v143 = v124
								if v143 == int32(0) {
									v159 = v52
									m.G0 = v12 + int32(16)
									return v159
								} else {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
									v156 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v148, v149, v150, l0+int32(84), v143, int32(1), v12+int32(15))
									mBase = m.M
									v157 = m.ExcPending
									if v157 != 0 {
										return int32(0)
									} else {
										v159 = v156
										m.G0 = v12 + int32(16)
										return v159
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
func F__ZN23Field_datetime_with_dec4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(12), int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l1, v6+int32(12), v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(48)
			return v22
		}
	}
}
func F__ZN23Gis_geometry_collection13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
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
	var v42 int32
	_ = v42
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v19 = int32(1)
	v20 = int32(4)
	v21 = l2 + v20
	v24 = F__ZN13Binary_string7reserveEmm(m, v21, v20, int32(512))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v331
L2:
	;
	return int32(0)
L3:
	;
	if v24 != 0 {
		v331 = v19
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v28 + int32(4)
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L5
L5:
	;
	v37 = F__Z19check_stack_overrunP3THDlPh(m, v35, int32(16000))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if v37 != 0 {
		v331 = v19
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v40) <= base.Ui32(v39) {
		v68 = v39
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(v40) <= base.Ui32(v68) {
		v331 = v19
		goto L1
	} else {
		goto L14
	}
L9:
	;
	v42 = v39
	goto L10
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v57)), 1, 1))))
	if v59&int32(8) == int32(0) {
		v68 = v42
		goto L8
	} else {
		goto L12
	}
L11:
	;
	v68 = v65
	goto L8
L12:
	;
	v65 = v42 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	if v65 != v40 {
		v42 = v65
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v82 == int32(0) {
		v331 = v19
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v82 == int32(41) {
		v317 = v4
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v18)), 0, 4))) = v317
	v331 = int32(0)
	goto L1
L17:
	;
	v88 = v16 + int32(12)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v90) <= base.Ui32(v89) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v89
	v132 = int32(1)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v133) <= base.Ui32(v89) {
		v192 = v132
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v92 = v89
	goto L20
L20:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v107)), 1, 1))))
	if v109&int32(8) == int32(0) {
		goto L18
	} else {
		goto L22
	}
L21:
	;
	goto L18
L22:
	;
	v115 = v92 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v115
	if v115 != v90 {
		v92 = v115
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	if v192 != 0 {
		v331 = v19
		goto L1
	} else {
		goto L40
	}
L25:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v138 = v136 + int32(1)
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v139 != int32(95) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v138)), 0, 1))))
	if v143&int32(3) == int32(0) {
		v192 = v132
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v149 = v89 + int32(1)
	if base.Ui32(v133) <= base.Ui32(v149) {
		v179 = v133
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v179 - v89
	v192 = int32(0)
	goto L24
L31:
	;
	v151 = v149
	goto L32
L32:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v164 != int32(95) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v179 = v151
	goto L30
L34:
	;
	goto L33
L35:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v138)), 0, 1))))
	if v168&int32(7) == int32(0) {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v174 = v151 + int32(1)
	if base.Ui32(v174) < base.Ui32(v133) {
		v151 = v174
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v179 = v133
	goto L30
L40:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v205 == int32(5) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v210 = int32(5)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), int32(8407966), v210, v211, v210, int32(0))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L2
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v224 = F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb(m, v16+int32(20), l1, l2, int32(1))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L2
	} else {
		goto L46
	}
L44:
	;
	if v217 == int32(0) {
		v317 = v4
		goto L16
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	if v224 == int32(0) {
		v331 = v19
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v228 = v224
	v238 = v4
	goto L48
L48:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 8, 4)))
	v243 = m.T0[v242].(func(*base.Module, int32) int32)(m, v228)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L2
	} else {
		goto L50
	}
L49:
	;
	v331 = v19
	goto L1
L50:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
	if v245 == int32(7) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	F__ZN15Gis_read_stream13set_error_msgEPKc(m, l1, int32(8752182))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L2
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v252) <= base.Ui32(v251) {
		v280 = v251
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v331 = v19
	goto L1
L55:
	;
	v294 = v238 + int32(1)
	if base.Ui32(v252) <= base.Ui32(v280) {
		v317 = v294
		goto L16
	} else {
		goto L61
	}
L56:
	;
	v254 = v251
	goto L57
L57:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v269)), 1, 1))))
	if v271&int32(8) == int32(0) {
		v280 = v254
		goto L55
	} else {
		goto L59
	}
L58:
	;
	v280 = v277
	goto L55
L59:
	;
	v277 = v254 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v277
	if v277 != v252 {
		v254 = v277
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 1))))
	if v296 != int32(44) {
		v317 = v294
		goto L16
	} else {
		goto L62
	}
L62:
	;
	v299 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v280 + v299
	v305 = F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb(m, v16+int32(20), l1, l2, v299)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	if v305 != 0 {
		v228 = v305
		v238 = v294
		goto L48
	} else {
		goto L64
	}
L64:
	;
	goto L49
}
func F__ZN23Json_schema_conditional8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v21 int32
	_ = v21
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v6, l1, l2, v11)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v17 == int32(0) {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					if v21 == int32(0) {
						return int32(0)
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
						v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v21)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
							v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v21, l1, l2, v26)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								if v30 == int32(0) {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v36 == int32(0) {
						return int32(0)
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v36)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
							v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32) int32)(m, v36, l1, l2, v41)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								if v45 == int32(0) {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN23Json_schema_multiple_of8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v13 != int32(4) {
		v39 = v10
		m.G0 = v8 + int32(16)
		return v39
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
		if v17&int32(2) != 0 {
			v39 = int32(1)
			m.G0 = v8 + int32(16)
			return v39
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v20, v21, v22, int32(10), v8+int32(8), v8+int32(12))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
				v35 = base.I64_rem_s(v30, v34)
				v39 = base.B2i32(v35 != int64(0))
				m.G0 = v8 + int32(16)
				return v39
			}
		}
	}
}
func F__ZN23Mrr_simple_index_reader13refill_bufferEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(0)
	} else {
		v5 = int32(137)
	}
	return v5
}
func F__ZN23Sql_cmd_get_diagnostics7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int64
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	v7 = m.G0
	v9 = v7 - int32(720)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	v13 = F__ZN16Diagnostics_areaC2Eybb(m, v9, v11, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
		v19 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 86, 1))) = uint8(v19)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4))) = v13
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v22, l1, v17)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			v180 = int32(m.ExcTag)
			v181 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN12Warning_infoD2Ev(m, v13+int32(568))
			mBase = m.M
			v187 = m.ExcPending
			if v187 != 0 {
			} else {
				{
					m.ExcTag = uint32(v180)
					m.ExcVals[0] = uint64(v181)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4))) = v17
			if v25 == int32(0) {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
				if v30 == int32(0) {
					v38 = int64(0)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4)))
					switch v42 - int32(3) {
					case 0:
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8))) = v47 + v38
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4))) = v46 + v50
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 544, 8))) = v38
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(18))), 0, 1))) = uint8(v72)
					default:
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4))) = v54
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8))) = v38
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 1))))
						if v59 != 0 {
							v60 = int32(3)
						} else {
							v60 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4))) = v60
						if v59 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 560, 4))) = int32(3)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 544, 8))) = v38
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(18))), 0, 1))) = uint8(v72)
					case 2, 3:
					}
					v190 = int32(0)
				} else {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 1))))
					if v33 == int32(0) {
						v38 = int64(0)
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4)))
						switch v42 - int32(3) {
						case 0:
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
							v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8))) = v47 + v38
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4))) = v46 + v50
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 544, 8))) = v38
							v72 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(18))), 0, 1))) = uint8(v72)
						default:
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 552, 4))) = v54
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 536, 8))) = v38
							v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 1))))
							if v59 != 0 {
								v60 = int32(3)
							} else {
								v60 = int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4))) = v60
							if v59 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 560, 4))) = int32(3)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 544, 8))) = v38
							v72 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(18))), 0, 1))) = uint8(v72)
						case 2, 3:
						}
						v190 = int32(0)
					} else {
						v190 = int32(0)
					}
				}
				F__ZN12Warning_infoD2Ev(m, v13+int32(568))
				mBase = m.M
				v196 = m.ExcPending
				if v196 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(720)
					return v190
				}
			} else {
				v79 = v13 + int32(18)
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
				if v81 == int32(1) {
					v84 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4))) = v84
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4)))
					if v89 != int32(6) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v80
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v93
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))) = uint8(v95)
						v97 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 5, 1))) = uint8(v97)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(700))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v99
						v104 = F_strmake(m, v17+int32(18), v79, int32(511))
						mBase = m.M
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4))) = int32(5)
					} else {
					}
					v190 = int32(1)
					F__ZN12Warning_infoD2Ev(m, v13+int32(568))
					mBase = m.M
					v196 = m.ExcPending
					if v196 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(720)
						return v190
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 8))) = int64(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 708, 4))) = v80
					v113 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 705, 1))) = uint8(v113)
					v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 704, 1))) = uint8(v115)
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4))) = v117
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4)))
					v123 = F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m, v119, l1, v9+int32(700), v79, v113)
					mBase = m.M
					v124 = m.ExcPending
					if v124 != 0 {
						v180 = int32(m.ExcTag)
						v181 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN12Warning_infoD2Ev(m, v13+int32(568))
						mBase = m.M
						v187 = m.ExcPending
						if v187 != 0 {
						} else {
							{
								m.ExcTag = uint32(v180)
								m.ExcVals[0] = uint64(v181)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
						v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 556, 4)))
						if v126 == int32(5) {
							v190 = int32(1)
						} else {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
							if v130 == int32(0) {
								v138 = int64(0)
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 556, 4)))
								switch v142 - int32(3) {
								case 0:
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 60, 4)))
									v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8))) = v147 + v138
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4))) = v146 + v150
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 544, 8))) = v138
									v172 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(18))), 0, 1))) = uint8(v172)
								default:
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4))) = v154
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8))) = v138
									v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 564, 1))))
									if v159 != 0 {
										v160 = int32(3)
									} else {
										v160 = int32(1)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 556, 4))) = v160
									if v159 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 560, 4))) = int32(3)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 544, 8))) = v138
									v172 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(18))), 0, 1))) = uint8(v172)
								case 2, 3:
								}
								v190 = int32(0)
							} else {
								v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 564, 1))))
								if v133 == int32(0) {
									v138 = int64(0)
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 556, 4)))
									switch v142 - int32(3) {
									case 0:
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 60, 4)))
										v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8))) = v147 + v138
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4))) = v146 + v150
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 544, 8))) = v138
										v172 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(18))), 0, 1))) = uint8(v172)
									default:
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 60, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 552, 4))) = v154
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 536, 8))) = v138
										v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 564, 1))))
										if v159 != 0 {
											v160 = int32(3)
										} else {
											v160 = int32(1)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 556, 4))) = v160
										if v159 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 560, 4))) = int32(3)
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 544, 8))) = v138
										v172 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(18))), 0, 1))) = uint8(v172)
									case 2, 3:
									}
									v190 = int32(0)
								} else {
									v190 = int32(0)
								}
							}
						}
						F__ZN12Warning_infoD2Ev(m, v13+int32(568))
						mBase = m.M
						v196 = m.ExcPending
						if v196 != 0 {
							return int32(0)
						} else {
							m.G0 = v9 + int32(720)
							return v190
						}
					}
				}
			}
		}
	}
}
func F__ZN23Sys_var_session_special14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN24set_var_collation_client6updateEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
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
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 8))) = v4
	v8 = int32(0)
	v9 = m.G0
	v10 = int32(16)
	v11 = v9 - v10
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v18 = v11 + int32(12)
	v19 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v8, v14, v16, v18)
	mBase = m.M
	v20 = int32(1)
	v21 = v19 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10456, 1))) = uint8(v21)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
	v28 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v8, v24, v25, v18)
	mBase = m.M
	v30 = v28 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10457, 1))) = uint8(v30)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2480, 4)))
	v37 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v8, v33, v34, v18)
	mBase = m.M
	v39 = v37 ^ v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10458, 1))) = uint8(v39)
	m.G0 = v11 + v10
	v45 = l1 + int32(1216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = l1 + int32(1752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = l1 + int32(1728)
	v54 = l1 + int32(1624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = l1 + int32(1752)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = l1 + int32(1728)
	return int32(0)
}
func F__ZN25Explain_aggr_window_funcs18print_json_membersEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(16762568)
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v18 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8461354))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v25 = v9 + int32(4)
	goto L7
L4:
	;
	return
L5:
	;
	F__ZN11Json_writer11start_arrayEv(m, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v26 = l0 + int32(8)
	goto L10
L9:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L4
	} else {
		goto L60
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if l1 != 0 {
		goto L50
	} else {
		goto L51
	}
L13:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16257352)
	goto L16
L14:
	;
	goto L15
L15:
	;
	if l1 != 0 {
		goto L42
	} else {
		goto L43
	}
L16:
	;
	goto L19
L18:
	;
	v79 = int32(m.ExcTag)
	v80 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v85 = F__ZN17Json_writer_arrayD2Ev(m, v9+int32(32))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L9
	} else {
		goto L38
	}
L19:
	;
	if l1 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v70 = int32(m.ExcTag)
	v71 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v76 = F__ZN18Json_writer_objectD2Ev(m, v9+int32(16))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L18
	} else {
		goto L37
	}
L22:
	;
	goto L32
L23:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 1))) = uint8(v42)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16257352)
	goto L22
L24:
	;
	goto L25
L25:
	;
	goto L26
L26:
	;
	F__ZN11Json_writer12start_objectEv(m, l1)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))) = uint8(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16257352)
	v57 = F__ZN11Json_writer10add_memberEPKc(m, l1, int32(8441106))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L21
	} else {
		goto L30
	}
L28:
	;
	goto L18
L29:
	;
	goto L27
L30:
	;
	F__ZN11Json_writer12start_objectEv(m, l1)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L21
	} else {
		goto L31
	}
L31:
	;
	goto L22
L32:
	;
	F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m, v33, l1, l2)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v63 = int32(m.ExcTag)
	v64 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v67 = F__ZN18Json_writer_objectD2Ev(m, v9)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L21
	} else {
		goto L36
	}
L35:
	;
	goto L12
L36:
	;
	{
		m.ExcTag = uint32(v63)
		m.ExcVals[0] = uint64(v64)
		m.ExcPending = 1
	}
	goto L21
L37:
	;
	{
		m.ExcTag = uint32(v70)
		m.ExcVals[0] = uint64(v71)
		m.ExcPending = 1
	}
	goto L18
L38:
	;
	goto L39
L39:
	;
	{
		m.ExcTag = uint32(v79)
		m.ExcVals[0] = uint64(v80)
		m.ExcPending = 1
	}
	goto L41
L41:
	;
	goto L9
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	m.G0 = v9 + int32(48)
	return
L45:
	;
	F__ZN11Json_writer9end_arrayEv(m, l1)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L9
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	goto L53
L51:
	;
	goto L52
L52:
	;
	if l1 == int32(0) {
		v26 = v32
		goto L10
	} else {
		goto L58
	}
L53:
	;
	F__ZN11Json_writer10end_objectEv(m, l1)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	F__ZN11Json_writer10end_objectEv(m, l1)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L9
	} else {
		goto L59
	}
L59:
	;
	v26 = v32
	goto L10
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN25Sql_cmd_create_table_like26option_storage_engine_nameEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(12)
}
func F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4)))
	m.T0[v8].(func(*base.Module, int32, int32, int32, int32))(m, v5, l2, l0, int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 236, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int64)(m, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 584, 8))) = v14
			return
		}
	}
}
func F__ZN27Create_func_master_pos_wait13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v128 int64
	_ = v128
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int64
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v260 int32
	_ = v260
	var v264 int64
	_ = v264
	var v266 int64
	_ = v266
	var v271 int32
	_ = v271
	var v277, v277__h uint64
	_, _ = v277, v277__h
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int64
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int64
	_ = v317
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int64
	_ = v338
	var v343 int64
	_ = v343
	var v348 int32
	_ = v348
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4))) = v17 | int32(64)
	if l3 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if base.Ui32(int32(-4)) < base.Ui32(v21-int32(5)) {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4058, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4058, 4))) = v37 & int32(-2049)
			v41 = int32(18584248)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v42 == v41 {
				v68 = v41
				v69 = int32(0)
				v70 = v5
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v46
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v50 = v48 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v50
				if v50 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				} else {
				}
				v55 = int32(18584248)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
				if v46 == v55 {
					v68 = v55
					v69 = v56
					v70 = v5
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v61 = v48 - int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
					if v61 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					} else {
					}
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
					v68 = v59
					v69 = v56
					v70 = v67
				}
			}
			switch v21 - int32(3) {
			case 0:
				if v68 == int32(18584248) {
					v154 = int32(0)
				} else {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v143
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					v147 = v145 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v147
					if v147 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					} else {
					}
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
					v154 = v152
				}
				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v157 = F_alloc_root(m, v155, int32(152))
				mBase = m.M
				v158 = m.ExcPending
				if v158 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v157 == int32(0) {
						v362 = int32(0)
						m.G0 = v14 + int32(16)
						return v362
					} else {
						v285 = m.G0
						v286 = F__ZN4ItemC2EP3THD(m, v157, l1)
						mBase = m.M
						v287 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 96, 4))) = v287
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 80, 4))) = v287
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16277044)
						v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 68, 2))))
						v295 = v293 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 68, 2))) = uint16(v295)
						v298 = F_thd_alloc(m, l1, int32(12))
						mBase = m.M
						v299 = m.ExcPending
						if v299 != 0 {
							v300 = int32(m.ExcTag)
							v301 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v285
							v304 = F__ZN16Item_basic_valueD2Ev(m, v286)
							mBase = m.M
							v305 = m.ExcPending
							if v305 != 0 {
							} else {
								{
									m.ExcTag = uint32(v300)
									m.ExcVals[0] = uint64(v301)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 84, 4))) = v298
							if v298 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 96, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4))) = v69
								v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4))) = v70
								v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 8, 4))) = v154
							} else {
							}
							v315 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 112, 1))) = uint8(v315)
							v317 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 104, 8))) = v317
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 120, 8))) = v317
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16360184)
							v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 70, 2))))
							v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))))
							v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16361128)
							v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 70, 2))))
							v335 = v332 | (v323 | (v324 | v325))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 70, 2))) = uint16(v335)
							v338 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16338876)
							v343 = v338 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v343)>>(uint(int64(32))%64))) != 0 {
								v348 = int32(-1)
							} else {
								v348 = base.I32_wrap_i64(v343)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v348
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 128, 4))) = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(16413468)
							v354, v354__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v286, int32(132), v354, v354__h)
							v357 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 148, 2))) = uint16(v357)
							v362 = v286
							m.G0 = v14 + int32(16)
							return v362
						}
					}
				}
			case 1:
				v165 = int32(0)
				if v68 == int32(18584248) {
					v190 = int32(0)
					v191 = v165
				} else {
					v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v169
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					v173 = v171 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v173
					if v173 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					} else {
					}
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
					if v169 == int32(18584248) {
						v190 = v178
						v191 = v165
					} else {
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
						v183 = v171 - int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v183
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v181
						if v183 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						} else {
						}
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
						v190 = v178
						v191 = v189
					}
				}
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v197 = F_alloc_root(m, v195, int32(152))
				mBase = m.M
				v198 = m.ExcPending
				if v198 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v204 = m.ExcPending
					if v204 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v197 == int32(0) {
						v362 = int32(0)
						m.G0 = v14 + int32(16)
						return v362
					} else {
						v208 = m.G0
						v209 = F__ZN4ItemC2EP3THD(m, v197, l1)
						mBase = m.M
						v210 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 96, 4))) = v210
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 80, 4))) = v210
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(16277044)
						v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 68, 2))))
						v218 = v216 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 68, 2))) = uint16(v218)
						v221 = F_thd_alloc(m, l1, int32(16))
						mBase = m.M
						v222 = m.ExcPending
						if v222 != 0 {
							v223 = int32(m.ExcTag)
							v224 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v208
							v227 = F__ZN16Item_basic_valueD2Ev(m, v209)
							mBase = m.M
							v228 = m.ExcPending
							if v228 != 0 {
							} else {
								{
									m.ExcTag = uint32(v223)
									m.ExcVals[0] = uint64(v224)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4))) = v221
							if v221 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 96, 4))) = int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v69
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4))) = v70
								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v190
								v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 12, 4))) = v191
							} else {
							}
							v240 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 112, 1))) = uint8(v240)
							v242 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 104, 8))) = v242
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 120, 8))) = v242
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(16360184)
							v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 70, 2))))
							v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 70, 2))))
							v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))))
							v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(16361128)
							v260 = v248 | (v249 | (v250 | v251))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 70, 2))) = uint16(v260)
							v264 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							v266 = v264 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v266)>>(uint(int64(32))%64))) != 0 {
								v271 = int32(-1)
							} else {
								v271 = base.I32_wrap_i64(v266)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4))) = v271
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 128, 4))) = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = int32(16413468)
							v277, v277__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v209, int32(132), v277, v277__h)
							v280 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 148, 2))) = uint16(v280)
							v362 = v209
							m.G0 = v14 + int32(16)
							return v362
						}
					}
				}
			default:
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v77 = F_alloc_root(m, v75, int32(152))
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v77 == int32(0) {
						v362 = int32(0)
					} else {
						v88 = F__ZN4ItemC2EP3THD(m, v77, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 96, 4))) = int32(2)
						v91 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 80, 4))) = v91
						v93 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 112, 1))) = uint8(v93)
						v95 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 8))) = v95
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 92, 4))) = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 88, 4))) = v69
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 120, 8))) = v95
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(16360184)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 84, 4))) = v88 + int32(88)
						v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 2))))
						v108 = v106 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 2))) = uint16(v108)
						v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))))
						v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(16361128)
						v118 = v111 | v110
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 70, 2))) = uint16(v118)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 128, 4))) = int32(18519724)
						v122, v122__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v88, int32(132), v122, v122__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 148, 2))) = uint16(v91)
						v128 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = int32(16413468)
						v133 = v128 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v133)>>(uint(int64(32))%64))) != 0 {
							v138 = int32(-1)
						} else {
							v138 = base.I32_wrap_i64(v133)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v138
						v362 = v88
					}
					m.G0 = v14 + int32(16)
					return v362
				}
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v27
			v29 = int32(0)
			F_my_error(m, int32(1582), v29, v14)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v362 = v29
				m.G0 = v14 + int32(16)
				return v362
			}
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v27
		v29 = int32(0)
		F_my_error(m, int32(1582), v29, v14)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			v362 = v29
			m.G0 = v14 + int32(16)
			return v362
		}
	}
}
func F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 14, 1))))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 11, 1))))
	v14 = v10 | v11<<(uint(int32(8))%32)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 420, 4)))
	if base.Ui32(v15-int32(50300)) <= base.Ui32(int32(99)) {
		goto L9
	} else {
		goto L10
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return v85
L2:
	;
	v50 = int32(0)
	v52 = F_get_charset(m, v49, v50)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	if v14 != 0 {
		v49 = v14
		goto L2
	} else {
		goto L17
	}
L4:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4))) = v44 | int32(256)
	v49 = v43
	goto L2
L5:
	;
	v43 = int32(608)
	goto L4
L6:
	;
	v43 = int32(672)
	goto L4
L7:
	;
	v43 = int32(736)
	goto L4
L8:
	;
	v43 = int32(576)
	goto L4
L9:
	;
	if v14 == int32(149) {
		v43 = int32(640)
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if base.B2i32(base.Ui32(int32(5)) < base.Ui32(v15-int32(100000)))&base.B2i32(base.Ui32(int32(100)) <= base.Ui32(v15-int32(50500))) != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	if v14 == int32(213) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	switch v14 - int32(213) {
	case 0:
		goto L8
	case 1:
		goto L7
	case 2:
		goto L6
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto L3
	case 32:
		goto L5
	default:
		goto L15
	}
L15:
	;
	if v14 != int32(149) {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v43 = int32(640)
	goto L4
L17:
	;
	v85 = int32(0)
	goto L1
L18:
	;
	return int32(0)
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v52
	if v52 != 0 {
		v85 = v50
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v57 = F_get_charset_name(m, v49)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L22
	}
L21:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v73
	F_my_printf_error(m, int32(1273), int32(8549027), int32(0), v8)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L18
	} else {
		goto L28
	}
L22:
	;
	if v57 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v59 != int32(63) {
		v73 = v57
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v49
	v69 = F_my_snprintf(m, v8+int32(22), int32(10), int32(8429349), v8+int32(16))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L18
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v73 = v8 + int32(22)
	goto L21
L28:
	;
	v85 = int32(1)
	goto L1
}
func F__ZN28Create_func_pointfromgeohash12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v53 int32
	_ = v53
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(152))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = int32(2)
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			v23 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v23)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v38 = v36 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v38)
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v42 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16476992)
			v48, v48__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v48, v48__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			v53 = v41 | v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v53)
		} else {
		}
		return v8
	}
}
func F__ZN28Create_func_xml_extractvalue12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(216))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = F__ZN4ItemC2EP3THD(m, v10, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = int32(2)
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v23
			v25 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 1))) = uint8(v25)
			v27 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v20 + int32(88)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
			v40 = v38 & int32(-5)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v40)
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v44
			v46 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 2))) = uint16(v46)
			v48, v48__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v20, int32(132), v48, v48__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4))) = v44
			base.Simd_p_v128_store(m, v20, int32(168), v6, v6__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 184, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4))) = v44
			base.Simd_p_v128_store(m, v20, int32(192), v6, v6__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 208, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 160, 4))) = v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 156, 1))) = uint8(v23)
			v70 = v40 | v25
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v70)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16690464)
			v74 = v43 | v42
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))) = uint16(v74)
		} else {
		}
		return v10
	}
}
func F__ZN28Format_description_log_event14get_header_lenEy(m *base.Module, l0 int32, l1 int64) int64 {
	return int64(19)
}
func F__ZN29Binlog_type_info_fixed_stringC2EhjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	v2 = l1
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v2)
	v7 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18519724)
	v22 = int32(base.Ui32(l2)>>(uint(int32(4))%32))&int32(48) ^ v2 | l2<<(uint(int32(8))%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v22)
	return
}
func F__ZN29Create_func_json_array_append13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
		v21 = int32(0)
		F_my_error(m, int32(1582), v21, v9)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v65 = v21
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
			m.G0 = v9 + int32(16)
			return v65
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v13 < int32(3) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
			v21 = int32(0)
			F_my_error(m, int32(1582), v21, v9)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v65 = v21
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
				m.G0 = v9 + int32(16)
				return v65
			}
		} else {
			if v13&int32(1) != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v30 = F_alloc_root(m, v28, int32(360))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v30 == int32(0) {
						v65 = int32(0)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
						m.G0 = v9 + int32(16)
						return v65
					} else {
						v41 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v30, l1, l3)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 136, 4))) = v43
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 128, 8))) = int64(0)
							v47 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))) = uint16(v47)
							v49 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16723748)
							v53, v53__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v41, int32(176), v53, v53__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 2))) = uint16(v43)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 196, 4))) = v49
							base.Simd_p_v128_store(m, v41, int32(200), v6, v6__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 216, 2))) = uint16(v43)
							v65 = v41
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
							m.G0 = v9 + int32(16)
							return v65
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
				v21 = int32(0)
				F_my_error(m, int32(1582), v21, v9)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v65 = v21
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v67 + int32(1)
					m.G0 = v9 + int32(16)
					return v65
				}
			}
		}
	}
}
func F__ZN29Json_schema_dependent_schemas8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v116 int32
	_ = v116
	v10 = m.G0
	v12 = v10 - int32(112)
	m.G0 = v12
	base.MemoryCopy(m, v12+int32(8), l1, int32(104))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if v18 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(112)
	return v116
L2:
	;
	v116 = int32(0)
	goto L1
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	v24 = F_json_scan_next(m, v12+int32(8))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v24 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	if v28 < v21 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L8
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	if v41 != int32(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v95 = F_json_scan_next(m, v12+int32(8))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L4
	} else {
		goto L25
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	goto L12
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v57 = F_json_read_keyname_chr(m, v12+int32(8))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	v61 = int32(1)
	v64 = F_json_read_value(m, v12+int32(8))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	if v57 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	if v64 != 0 {
		v116 = v61
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v67 = F_my_hash_search(m, l0+int32(32), v44, v54-v44)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if v67 == int32(0) {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v74 != 0 {
		v116 = v61
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if int32(2) < v76 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	v82 = F_json_skip_to_level(m, v12+int32(8), v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v82 != 0 {
		v116 = v61
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L10
L25:
	;
	if v95 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4)))
	if v21 <= v97 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L9
}
func F__ZN29Json_schema_dependent_schemasD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16746312)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		F_my_hash_free(m, l0+int32(32))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN29Sys_var_charset_collation_map19global_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27401520, 0, 8))) = int64(0)
	return
}
func F__ZN29Sys_var_charset_collation_map20session_save_defaultEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(0)
	return
}
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v3 = F__Z9ut_strerr7dberr_t(m, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v7 = F_strlen(m, v3)
		v8 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v3, v7)
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v7 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, int32(8801659), int32(16))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v14 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v7, base.I32_wrap_i64(int64(base.Ui64(v4)>>(uint(int64(32))%64))))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v18 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v14, int32(8801339), int32(14))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v21 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v18, base.I32_wrap_i64(v4))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v25 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v21, int32(8716872), int32(1))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						return l0
					}
				}
			}
		}
	}
}
func F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l1
	v11 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, l0, v6+int32(12))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		m.G0 = v6 + int32(16)
		return
	}
}
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = F_strlen(m, v3)
	mBase = m.M
	v5 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, l0, v3, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
