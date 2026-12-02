package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z14compare_recordPK5TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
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
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int64
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
	if v8&int32(2) == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v2
L2:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 728, 1))))
	if v85 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 731, 1))))
	if v14 != int32(1) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L5
L7:
	;
	v25 = v19
	v26 = v18 + int32(4)
	goto L8
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 352, 4)))
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 2))))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(base.Ui32(v32)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(base.I64_extend_i32_u(v32))%64)))&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v84 != 0 {
		v25 = v84
		v26 = v26 + int32(4)
		goto L8
	} else {
		goto L19
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4)))
	if v46 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	if v47 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 640, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 280, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32) int32)(m, v25, v69)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 102, 1))))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v54 = (v47 - v51) & int32(255)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v55)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v51)), 0, 1))))
	if v50&(v57^v59) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	return int32(1)
L16:
	;
	return int32(0)
L17:
	;
	if v72 == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	return int32(1)
L19:
	;
	goto L9
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 424, 4)))
	v91 = int32(0)
	if v90 == v91 {
		v115 = v91
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L22
L22:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 640, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 584, 4)))
	v125 = int32(0)
	if v124 == v125 {
		v149 = v125
		goto L33
	} else {
		goto L34
	}
L23:
	;
	return base.B2i32(v115 != int32(0))
L24:
	;
	goto L23
L25:
	;
	v96 = v88
	v97 = v89
	v98 = v90
	goto L26
L26:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v102 == v103 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v115 = v102 - v103
	goto L24
L28:
	;
	v105 = int32(1)
	v110 = v98 - v105
	if v110 != 0 {
		v96 = v96 + v105
		v97 = v97 + v105
		v98 = v110
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L27
L31:
	;
	v115 = v91
	goto L24
L32:
	;
	if v149 != 0 {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	goto L32
L34:
	;
	v130 = v121
	v131 = v121 + v122
	v132 = v124
	goto L35
L35:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if v136 == v137 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v149 = v136 - v137
	goto L33
L37:
	;
	v139 = int32(1)
	v144 = v132 - v139
	if v144 != 0 {
		v130 = v130 + v139
		v131 = v131 + v139
		v132 = v144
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
	v149 = v125
	goto L33
L41:
	;
	return int32(1)
L42:
	;
	goto L43
L43:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v155 == int32(0) {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v161 = v155
	v162 = v154 + int32(4)
	goto L45
L45:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 352, 4)))
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 100, 2))))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(base.Ui32(v168)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v174)>>(uint(base.I64_extend_i32_u(v168))%64)))&int32(1) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L1
L47:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if v195 != 0 {
		v161 = v195
		v162 = v162 + int32(4)
		goto L45
	} else {
		goto L52
	}
L48:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 124, 4)))
	if v182 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 640, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 280, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32) int32)(m, v161, v184)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L16
	} else {
		goto L50
	}
L50:
	;
	if v187 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	return int32(1)
L52:
	;
	goto L46
}
func F__Z14compr_int_readPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v51 int32
	_ = v51
	var v61 int64
	_ = v61
	v11 = l1 & int32(-8)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	v13 = int32(7)
	v14 = l1 & v13
	v15 = int32(3)
	v16 = v14 << (uint(v15) % 32)
	v21 = base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(base.I64_extend_i32_u(v16))%64))) & v13
	v23 = v21 + int32(1)
	v26 = int32(base.Ui32(v23)>>(uint(v15)%32)) + v23
	v27 = v26 + v14
	if base.Ui32(int32(9)) <= base.Ui32(v27) {
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8)))
		v33 = int32(3)
		v61 = v30&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v27<<(uint(v33)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v16))%64) | int64(base.Ui64(v12)>>(uint(base.I64_extend_i32_u(v16|v33))%64))
	} else {
		v51 = int32(3)
		v61 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v14+v21)<<(uint(v51)%32)))%64))&v12) >> (uint(base.I64_extend_i32_u(v16|v51)) % 64))
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1 + v26
	return
}
func F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 != 0 {
		v14 = F___pthread_mutex_lock(m, int32(27498744))
		mBase = m.M
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v15 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			F__ZL29ddl_log_execute_entry_no_lockP3THDj(m, l0, v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v24)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
				v36 = F_my_pwrite(m, v27, v10+int32(15), int32(1), base.I64_extend_i32_u(v23*v32), int32(20))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
					v41 = F_my_sync(m, v39, int32(16))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v44 != 0 {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
							v47 = v44
							v52 = v46
							for {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v47
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
								if v59 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v54
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
									v65 = v62
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v54
									v65 = v47
								}
								if v54 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v59
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = int32(1)
								if v58 != 0 {
									v47 = v58
									v52 = v65
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v78 != 0 {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
							v80 = int32(27498776)
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v81
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v78
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
							if v85 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v79
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v79
							}
							if v79 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v85
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
						} else {
						}
						v97 = F___pthread_mutex_unlock(m, int32(27498744))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						m.G0 = v10 + int32(16)
						return int32(0)
					}
				}
			}
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v44 != 0 {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
				v47 = v44
				v52 = v46
				for {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v47
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
					if v59 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4))) = v54
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
						v65 = v62
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v54
						v65 = v47
					}
					if v54 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v59
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = int32(1)
					if v58 != 0 {
						v47 = v58
						v52 = v65
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v78 != 0 {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
				v80 = int32(27498776)
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v78
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
				if v85 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4))) = v79
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v79
				}
				if v79 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v85
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			} else {
			}
			v97 = F___pthread_mutex_unlock(m, int32(27498744))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
			m.G0 = v10 + int32(16)
			return int32(0)
		}
	} else {
		m.G0 = v10 + int32(16)
		return int32(0)
	}
}
func F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int64
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v24 = F__Z12find_sys_varP3THDPKcmbb(m, l0, v19, v22, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v17 = l3
	v18 = l2
	v19 = v15
	goto L1
L3:
	;
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v17 = l2
	v18 = l3
	v19 = v16
	goto L1
L5:
	;
	m.G0 = v13 + int32(16)
	return v187
L6:
	;
	return int32(0)
L7:
	;
	if v24 == int32(0) {
		v187 = v21
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v30 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4058, 4))) = v42 & int32(-2049)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2320, 4)))
	if v46 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 1))))
	if v33&int32(128) != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v19
	F_my_error(m, int32(1272), int32(0), v13)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v187 = v21
	goto L5
L13:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 132, 4)))
	if v105 != 0 {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v49 == int32(0) {
		v84 = v46
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 1))))
	v93 = v91 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 1))) = uint8(v93)
	goto L13
L16:
	;
	v53 = v41 + int32(120)
	if v49 == v53 {
		v84 = v46
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v57 = v49
	v58 = v46
	goto L18
L18:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 40, 1))))
	v66 = int32(4)
	v67 = v65 | v66
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 40, 1))) = uint8(v67)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 1))))
	v71 = v69 | v66
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 1))) = uint8(v71)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	goto L20
L19:
	;
	v84 = v74
	goto L15
L20:
	;
	if v74 == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if v77 == int32(0) {
		v84 = v74
		goto L15
	} else {
		goto L22
	}
L22:
	;
	if v77 != v53 {
		v57 = v77
		v58 = v74
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 40, 1))))
	v108 = v106 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 40, 1))) = uint8(v108)
	goto L26
L25:
	;
	goto L26
L26:
	;
	goto L27
L27:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v112 = F_alloc_root(m, v110, int32(216))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v112 == int32(0) {
		v187 = v21
		goto L5
	} else {
		goto L32
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L6
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v122 = F__ZN4ItemC2EP3THD(m, v112, l0)
	mBase = m.M
	v123 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 120, 8))) = v123
	v125 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 112, 1))) = uint8(v125)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 104, 8))) = v123
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = v129
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 80, 8))) = v123
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 70, 2))) = uint16(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 168, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 136, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 132, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 128, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(16357384)
	v142, v142__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v122, int32(172), v142, v142__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 188, 2))) = uint16(v129)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 208, 1))) = uint8(v129)
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))))
	v151 = v149 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 68, 2))) = uint16(v151)
	v155 = int32(32)
	v158 = base.I32_wrap_i64(int64(base.Ui64(v20) >> (uint(int64(32)) % 64)))
	if base.Ui32(v155) <= base.Ui32(v158) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v161 = v155
	goto L35
L34:
	;
	v161 = v158
	goto L35
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 8))) = v20&int64(4294967295) | base.I64_extend_i32_u(v161)<<(uint(int64(32))%64)
	goto L36
L36:
	;
	v169 = int32(0)
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v122, l0, v169, v169, int32(18483136))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v187 = v122
	goto L5
L38:
	;
	v174 = int32(m.ExcTag)
	v175 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN6StringD2Ev(m, v122+int32(168))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L6
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	v180 = F__ZN16Item_basic_valueD2Ev(m, v122)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	{
		m.ExcTag = uint32(v174)
		m.ExcVals[0] = uint64(v175)
		m.ExcPending = 1
	}
	goto L6
}
func F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v103 int32
	_ = v103
	var v109 int64
	_ = v109
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v147 int32
	_ = v147
	var v153 int64
	_ = v153
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	if l1 == int32(64) {
		v171 = l3
		return v171 & int32(1)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1184, 4)))
		if v10 == int32(0) {
			v171 = l3
			return v171 & int32(1)
		} else {
			if base.Ui32(int32(5)) <= base.Ui32(l2-int32(16)) {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
				if v17 != 0 {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750185, 1))))
					if v20 != 0 {
						v171 = l3
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+l1<<(uint(int32(2))%32))), 0, 4)))
						if v25 == int32(0) {
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750184, 1))))
							if v43 != int32(1) {
								v171 = l3
							} else {
								v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
								v47 = base.I64_extend_i32_u(l2)
								if base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(v47)%64)))&int32(1) == int32(0) {
									v171 = l3
								} else {
									v54 = v10
									v55 = v47
									v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8)))
									v171 = base.I32_wrap_i64(int64(base.Ui64(v56) >> (uint(v55) % 64)))
								}
							}
						} else {
							v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 8)))
							v29 = base.I64_extend_i32_u(l2)
							if base.I32_wrap_i64(int64(base.Ui64(v28)>>(uint(v29)%64)))&int32(1) == int32(0) {
								v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750184, 1))))
								if v43 != int32(1) {
									v171 = l3
								} else {
									v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
									v47 = base.I64_extend_i32_u(l2)
									if base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(v47)%64)))&int32(1) == int32(0) {
										v171 = l3
									} else {
										v54 = v10
										v55 = v47
										v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8)))
										v171 = base.I32_wrap_i64(int64(base.Ui64(v56) >> (uint(v55) % 64)))
									}
								}
							} else {
								v54 = v25
								v55 = v29
								v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8)))
								v171 = base.I32_wrap_i64(int64(base.Ui64(v56) >> (uint(v55) % 64)))
							}
						}
					}
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750185, 1))))
					if v38 != 0 {
						v171 = l3
					} else {
						v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750184, 1))))
						if v43 != int32(1) {
							v171 = l3
						} else {
							v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v47 = base.I64_extend_i32_u(l2)
							if base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(v47)%64)))&int32(1) == int32(0) {
								v171 = l3
							} else {
								v54 = v10
								v55 = v47
								v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8)))
								v171 = base.I32_wrap_i64(int64(base.Ui64(v56) >> (uint(v55) % 64)))
							}
						}
					}
				}
				return v171 & int32(1)
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
				v61 = m.T0[v60].(func(*base.Module, int32, int32) int32)(m, v10, l2)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if v61 == int32(0) {
						v171 = l3
					} else {
						v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+l2<<(uint(int32(4))%32)-int32(176))), 0, 8)))
						if v72 == int64(0) {
							v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v76 = base.I64_extend_i32_u(l2)
							if base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(v76)%64)))&int32(1) == int32(0) {
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750184, 1))))
								if v86 != int32(1) {
									v171 = int32(0)
								} else {
									v89 = v10
									for {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
										v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 8)))
										if base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(v76)%64)))&int32(1) == int32(0) {
											v89 = v95
											continue
										} else {
											break
										}
										break
									}
									v103 = v95
									v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 8)))
									v171 = base.I32_wrap_i64(int64(base.Ui64(v109)>>(uint(v76)%64))) & int32(1)
								}
							} else {
								v103 = v10
								v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 8)))
								v171 = base.I32_wrap_i64(int64(base.Ui64(v109)>>(uint(v76)%64))) & int32(1)
							}
						} else {
							v117 = v72 & (int64(1) << (uint(base.I64_extend_i32_u(l1)) % 64))
							v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8)))
							v119 = base.I64_extend_i32_u(l2)
							if base.I32_wrap_i64(int64(base.Ui64(v118)>>(uint(v119)%64)))&int32(1) == int32(0) {
								v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(12))), 27750184, 1))))
								if v130 != int32(1) {
									v165 = base.B2i32(v117 != int64(0))
								} else {
									v133 = v10
									for {
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
										v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 24, 8)))
										if base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v119)%64)))&int32(1) == int32(0) {
											v133 = v139
											continue
										} else {
											break
										}
										break
									}
									v147 = v139
									v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 8)))
									v165 = base.I32_wrap_i64(int64(base.Ui64(v153)>>(uint(v119)%64))) ^ base.B2i32(v117 != int64(0))
								}
							} else {
								v147 = v10
								v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 8)))
								v165 = base.I32_wrap_i64(int64(base.Ui64(v153)>>(uint(v119)%64))) ^ base.B2i32(v117 != int64(0))
							}
							v171 = v165 ^ int32(1)
						}
					}
					return v171 & int32(1)
				}
			}
		}
	}
}
func F__Z14log_free_checkv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v223 int32
	_ = v223
	v7 = base.AtomicLoad32_8u(m, int32(27744028), int32(0))
	if v7 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = m.G0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	F_thd_wait_begin(m, int32(0), int32(2))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L81
	} else {
		goto L82
	}
L7:
	;
	F_tpool_wait_begin(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	goto L10
L9:
	;
	F_tpool_wait_end(m)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L6
	} else {
		goto L79
	}
L10:
	;
	v23 = base.AtomicLoad32_8u(m, int32(27744028), int32(0))
	if v23 != int32(1) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	goto L63
L12:
	;
	goto L13
L13:
	;
	v26 = int32(27744040)
	v29 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v29 != int32(10) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v99 = int32(0)
	v100 = base.AtomicLoad32_8u(m, int32(27744028), v99)
	if v100 == v99 {
		goto L41
	} else {
		goto L42
	}
L16:
	;
	goto L14
L17:
	;
	goto L16
L18:
	;
	v34 = int32(-100)
	goto L19
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v36 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v49 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v49 != int32(10) {
		goto L17
	} else {
		goto L27
	}
L21:
	;
	goto L20
L22:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v39 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v40 = base.AtomicFence(m)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v41 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v44 != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v45 = base.AtomicFence(m)
	v47 = v34 + int32(2)
	if v47 != 0 {
		v34 = v47
		goto L19
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	goto L28
L28:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v55 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L17
L30:
	;
	v89 = F___pthread_rwlock_trywrlock(m, v26)
	mBase = m.M
	if v89 == int32(10) {
		goto L28
	} else {
		goto L40
	}
L31:
	;
	goto L32
L32:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v65 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v61, v61+int32(1))
	if v61 != v65 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v68 = v55 | int32(-2147483648)
	v70 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v55, v68)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v72 = F___timedwait(m, v26, v68)
	mBase = m.M
	goto L35
L34:
	;
	goto L33
L35:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v80 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v76, v76-int32(1))
	if v76 != v80 {
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v72 == int32(0) {
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v72 != int32(27) {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	goto L30
L40:
	;
	goto L29
L41:
	;
	goto L11
L42:
	;
	v104 = int32(0)
	v105 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744256, 0, 8)))
	v110 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v113 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v116 = v110 + v113&int64(8589934591)
	if base.Ui64(v116-v105) <= base.Ui64(v107) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = int32(0)
	base.AtomicStore32_8(m, int32(27744028), v120, v120)
	goto L41
L44:
	;
	goto L45
L45:
	;
	v124 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	F__Z14buf_flush_waityb(m, v116-v107, int32(0))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	goto L47
L47:
	;
	v129 = int32(27744040)
	goto L51
L48:
	;
	v166 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L10
L50:
	;
	goto L48
L51:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v141 = int32(1)
	v145 = v140 & int32(2147483647)
	if v145 != v141 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v152 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	v148 = v140 - v141
	goto L55
L54:
	;
	v148 = int32(0)
	goto L55
L55:
	;
	if v145 != int32(2147483647) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v152 = v148
	goto L58
L57:
	;
	v152 = int32(0)
	goto L58
L58:
	;
	v154 = base.AtomicRmwCmpxchg32(m, v129, int32(0), v140, v152)
	if v154 != v140 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L52
L60:
	;
	goto L50
L61:
	;
	v156 = int32(0)
	if base.B2i32(v139 == v156)&base.B2i32(v156 <= v140) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	F___wasilibc_futex_wake_wasix(m, v129, v145)
	mBase = m.M
	goto L60
L63:
	;
	v170 = int32(27744040)
	goto L67
L64:
	;
	goto L9
L66:
	;
	goto L64
L67:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v182 = int32(1)
	v186 = v181 & int32(2147483647)
	if v186 != v182 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v193 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v189 = v181 - v182
	goto L71
L70:
	;
	v189 = int32(0)
	goto L71
L71:
	;
	if v186 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v193 = v189
	goto L74
L73:
	;
	v193 = int32(0)
	goto L74
L74:
	;
	v195 = base.AtomicRmwCmpxchg32(m, v170, int32(0), v181, v193)
	if v195 != v181 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	goto L66
L77:
	;
	v197 = int32(0)
	if base.B2i32(v180 == v197)&base.B2i32(v197 <= v181) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v170, v186)
	mBase = m.M
	goto L76
L79:
	;
	F_thd_wait_end(m, int32(0))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L6
	} else {
		goto L80
	}
L80:
	;
	goto L5
L81:
	;
	return
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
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
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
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
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	v13 = m.G0
	v15 = v13 - int32(1408)
	m.G0 = v15
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	v20 = int32(512) - v19
	if l5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l4&int32(8) != 0 {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v21
	v24 = v15 + int32(32)
	v25 = int32(16)
	v28 = m.G0
	v30 = v28 - v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v15 + v25
	if l5 == v21 {
		v60 = v24
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v75 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v15+int32(32), v20, v72, v73, int32(8951523), l4)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v77 = v60 - (v15 + int32(32))
	goto L1
L6:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v65)
	goto L5
L7:
	;
	v34 = v24 + v20
	v35 = v24
	v37 = l5
	goto L8
L8:
	;
	if v35 == v34 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v60 = v41
	goto L6
L10:
	;
	v60 = v34
	goto L6
L11:
	;
	goto L12
L12:
	;
	v41 = v35
	v43 = v37
	goto L14
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v55 + int32(4)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v59 != 0 {
		v35 = v41
		v37 = v59
		goto L8
	} else {
		goto L18
	}
L14:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v46)
	if v46 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v60 = v34
	goto L6
L16:
	;
	v50 = int32(1)
	v53 = v41 + v50
	if v53 != v34 {
		v41 = v53
		v43 = v43 + v50
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L9
L19:
	;
	return
L20:
	;
	v77 = v75
	goto L1
L21:
	;
	m.G0 = v15 + int32(1408)
	return
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v82 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, int32(0), v81, l1)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L19
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if l4&int32(16) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	if v82 == int32(0) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v89 = int32(1)
	v91 = F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m, v82, v15+int32(32), int32(0), v89, v89)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	m.T0[v94].(func(*base.Module, int32))(m, v82)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	if l4&int32(4) != 0 {
		goto L78
	} else {
		goto L79
	}
L30:
	;
	v103, v103__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(1344), v103, v103__h)
	base.Simd_p_v128_store(m, v15, int32(1368), v103, v103__h)
	base.Simd_p_v128_store(m, v15, int32(904), v103, v103__h)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v15+int32(560), v115, int32(0), v117, v15+int32(32), int32(1))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v126 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, l0, v15+int32(560), int32(9))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1208, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1204, 4)))
	F__ZN11TABLE_SHARE7destroyEv(m, v15+int32(560))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v137 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, l1, v15+int32(32), l2, l3, int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L19
	} else {
		goto L34
	}
L34:
	;
	if v126 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v142 = v15 + int32(560)
	v144 = v15 + int32(32)
	if (v142^v144)&int32(3) != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	if base.Ui32(v128) <= base.Ui32(v129) {
		goto L29
	} else {
		goto L69
	}
L37:
	;
	v257 = v252
	goto L36
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))) = uint8(v230)
	if v230&int32(255) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L39:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	v228 = v142
	v229 = v144
	v230 = v150
	goto L38
L40:
	;
	goto L41
L41:
	;
	if v144&int32(3) == int32(0) {
		v199 = v142
		v200 = v144
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v207 = int32(-2139062144)
	if (int32(16843008)-v204|v204)&v207 != v207 {
		v228 = v199
		v229 = v200
		v230 = v204
		goto L38
	} else {
		goto L59
	}
L43:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v155)
	if v155 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v257 = v142
	goto L36
L45:
	;
	goto L46
L46:
	;
	v160 = v15 + int32(561)
	v162 = v15 + int32(33)
	if v162&int32(3) == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v199 = v160
	v200 = v162
	goto L42
L48:
	;
	goto L49
L49:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v167)
	if v167 == int32(0) {
		v252 = v160
		goto L37
	} else {
		goto L50
	}
L50:
	;
	v172 = v15 + int32(562)
	v174 = v15 + int32(34)
	if v174&int32(3) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v199 = v172
	v200 = v174
	goto L42
L52:
	;
	goto L53
L53:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v179)
	if v179 == int32(0) {
		v252 = v172
		goto L37
	} else {
		goto L54
	}
L54:
	;
	v184 = v15 + int32(563)
	v186 = v15 + int32(35)
	if v186&int32(3) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v199 = v184
	v200 = v186
	goto L42
L56:
	;
	goto L57
L57:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))) = uint8(v191)
	if v191 == int32(0) {
		v252 = v184
		goto L37
	} else {
		goto L58
	}
L58:
	;
	v199 = v15 + int32(564)
	v200 = v15 + int32(36)
	goto L42
L59:
	;
	v211 = v199
	v212 = v200
	v213 = v204
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v213
	v216 = int32(4)
	v217 = v211 + v216
	v220 = v212 + v216
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v224 = int32(-2139062144)
	if (int32(16843008)-v221|v221)&v224 == v224 {
		v211 = v217
		v212 = v220
		v213 = v221
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v228 = v217
	v229 = v220
	v230 = v221
	goto L38
L62:
	;
	goto L61
L63:
	;
	v257 = v228
	goto L36
L64:
	;
	goto L65
L65:
	;
	v241 = v229 + int32(1)
	v242 = v228
	goto L66
L66:
	;
	v243 = int32(1)
	v244 = v242 + v243
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v245)
	if v245 != 0 {
		v241 = v241 + v243
		v242 = v244
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v252 = v244
	goto L37
L68:
	;
	goto L67
L69:
	;
	v266 = v129
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v266
	v274 = F_my_snprintf(m, v257, int32(16), int32(8428829), v15)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L19
	} else {
		goto L72
	}
L71:
	;
	goto L29
L72:
	;
	v280 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, l1, v15+int32(560), l2, l3, int32(0))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L19
	} else {
		goto L73
	}
L73:
	;
	goto L74
L74:
	;
	goto L76
L76:
	;
	v284 = v266 + int32(1)
	if v128 != v284 {
		v266 = v284
		goto L70
	} else {
		goto L77
	}
L77:
	;
	goto L71
L78:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	v303 = v301 + int32(1)
	if v303 != 0 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	goto L21
L81:
	;
	base.MemoryCopy(m, v15+int32(32)+v77, int32(27399392), v303)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v312 = F_my_delete(m, v15+int32(32), int32(0))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L19
	} else {
		goto L84
	}
L84:
	;
	goto L80
}
func F__Z14ut_list_insertI12ut_list_baseI11buf_block_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeES9_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = l2 + v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
	v9 = l1 + v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v10
	if v10 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v12)), 0, 4))) = l2
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l2
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if l1 == v16 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
	} else {
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19 + int32(1)
	return
}
func F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32) {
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
	var v10 int32
	_ = v10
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
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v7 = l1 + v6
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		if v8 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v6)), 0, 4))) = v10
			v14 = v10
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
			v14 = v12
		}
		if v14 != 0 {
			v16 = v14 + v6
		} else {
			v16 = l0
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v17
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = int64(0)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21 - int32(1)
		return
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
