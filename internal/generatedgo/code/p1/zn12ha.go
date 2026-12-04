package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg10index_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == int32(0) {
		v43 = int32(120)
		return v43
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = F_mi_rnext(m, v11, int32(0), v5)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				if v13 != int32(137) {
					v41 = v13
					v43 = v41
					return v43
				} else {
					v22 = F_queue_remove(m, v7+int32(84), int32(1))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
						if v25 != 0 {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v36
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = F__myrg_mi_read_record(m, v38, l1)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v41 = v39
								v43 = v41
								return v43
							}
						} else {
							v41 = int32(137)
							v43 = v41
							return v43
						}
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v27
				F__downheap(m, v7+int32(84), int32(1))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v36
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v39 = F__myrg_mi_read_record(m, v38, l1)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = v39
						v43 = v41
						return v43
					}
				}
			}
		}
	}
}
func F__ZN12ha_myisammrg18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = F_myrg_rkey(m, v7, l1, l2, l3, l4, l5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZN12ha_myisammrg37register_query_cache_dependant_tablesEP3THDP11Query_cachePP23Query_cache_block_tablePj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	v13 = m.G0
	v15 = v13 - int32(416)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v18 == v19 {
		v195 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(416)
	return v195
L2:
	;
	v21 = v18
	goto L3
L3:
	;
	v34 = v15 + int32(16)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 160, 4)))
	v39 = m.G0
	v41 = v39 - int32(528)
	m.G0 = v41
	v43 = int32(12079)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v43)
	v45 = int32(2)
	v46 = v41 | v45
	v47 = int32(8953159)
	v50 = F_fn_format(m, v46, v36, v47, v47, v45)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v195 = v183
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v60 = v46
	v61 = v46 - int32(1)
	goto L8
L7:
	;
	v72 = v61 - v46 + int32(1) + v41
	v75 = int32(0)
	goto L15
L8:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v63 != int32(47) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v60 = v60 + int32(1)
	v61 = v69
	goto L8
L11:
	;
	if v63 != 0 {
		v69 = v61
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v69 = v60
	goto L10
L14:
	;
	goto L7
L15:
	;
	v87 = v75 - int32(1)
	v88 = v87 + v72
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v89 != int32(47) {
		v75 = v87
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v93 = int32(0) - v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(12))), 0, 4))) = v93
	v97 = int32(192)
	if base.Ui32(v97) <= base.Ui32(v93) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v100 = v97
	goto L20
L19:
	;
	v100 = v93
	goto L20
L20:
	;
	if v100 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L32
L22:
	;
	goto L21
L23:
	;
	v102 = v34
	v103 = v88 + int32(1)
	v104 = v100
	goto L26
L24:
	;
	v116 = v34
	goto L25
L25:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v120)
	v122 = v116
	goto L22
L26:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v106)
	if v106 == int32(0) {
		v122 = v102
		goto L22
	} else {
		goto L28
	}
L27:
	;
	v116 = v111
	goto L25
L28:
	;
	v110 = int32(1)
	v111 = v102 + v110
	v115 = v104 - v110
	if v115 != 0 {
		v102 = v111
		v103 = v103 + v110
		v104 = v115
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	m.G0 = v41 + int32(528)
	v160 = int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v164 = v162 + v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v164
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v167 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v166 + v167
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 16, 4))) = v164
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v175 = int32(0)
	v180 = F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m, l2, v152-v34+v160, v15+v167, v173, v174, v175, v175, v175, int64(0), v160)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L39
	}
L31:
	;
	goto L30
L32:
	;
	v132 = v122 + int32(1)
	v133 = v72 + int32(2)
	v134 = int32(192)
	goto L35
L34:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v150)
	v152 = v141
	goto L31
L35:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v136)
	if v136 == int32(0) {
		v152 = v132
		goto L31
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	v140 = int32(1)
	v141 = v132 + v140
	v145 = v134 - v140
	if v145 != 0 {
		v132 = v141
		v133 = v133 + v140
		v134 = v145
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v183 = base.B2i32(v180 == int32(0))
	if v180 == int32(0) {
		v195 = v183
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v187 = v21 + int32(16)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v187 != v188 {
		v21 = v187
		goto L3
	} else {
		goto L41
	}
L41:
	;
	goto L4
}
func F__ZN12ha_myisammrg5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v64 int32
	_ = v64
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
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 1))))
	if v3 == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
		if v11 == int32(0) {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			if v14 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
				v17 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 772, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 148, 4))) = v17
				v22 = v14 + int32(4)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
				if v22 != v23 {
					v26 = v22
					for {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v31 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 772, 4))) = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 4))) = v31
						v36 = v30 + int32(4)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
						if v36 != v37 {
							v26 = v36
							continue
						} else {
							break
						}
						break
					}
					v41 = v37
				} else {
					v41 = v23
				}
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
				if v45 == int32(0) {
					v54 = v41
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					if v48 == int32(0) {
						v54 = v41
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v51
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
						v54 = v53
					}
				}
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
				if v55 != 0 {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4))) = v57
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
					v60 = v59
				} else {
					v60 = v54
				}
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
				if v60 == v62 {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v65
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
					v69 = v68
					v70 = v67
				} else {
					v69 = v61
					v70 = v60
				}
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
				if v70 == v71 {
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = v74
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
					v77 = v76
				} else {
					v77 = v70
				}
				v78 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v78
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v78
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = int64(0)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v87 = v85
			} else {
				v87 = v10
			}
			v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 69, 1))))
			if v91 == int32(0) {
			} else {
				v95 = v87 + int32(124)
				v96 = F___pthread_mutex_lock(m, v95)
				mBase = m.M
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 48, 4)))
				if v97 == int32(0) {
				} else {
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 69, 1))) = uint8(v100)
					v103 = v97 << (uint(int32(4)) % 32)
					if v103 == v100 {
					} else {
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
						base.MemoryFill(m, v106, int32(0), v103)
					}
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 52, 4))) = int32(0)
				v114, v114__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v87, int32(24), v114, v114__h)
				v117 = F___pthread_mutex_unlock(m, v95)
				mBase = m.M
			}
		}
	} else {
	}
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v124 = F_myrg_close(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(0)
		return v124
	}
}
func F__ZN12ha_myisammrg8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = F_myrg_reset(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN12ha_myisammrg9scan_timeEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int64
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 float64
	_ = v33
	v4 = int64(0)
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1240, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v5), float64(0.000244140625)), base.F64_convert_i32_u(v10))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v16 != v17 {
		v20 = v4
		v21 = v16
		for {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
			v25 = v24 + v20
			v27 = v21 + int32(16)
			if v27 != v17 {
				v20 = v25
				v21 = v27
				continue
			} else {
				break
			}
			break
		}
		v30 = v25
	} else {
		v30 = v4
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_mul(v33, base.F64_convert_i64_u(v30))
	return
}
func F__ZN12ha_partition10start_stmtEP3THD13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v13 = v11 + int32(192)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(v17) <= base.Ui32(v18) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v178
L2:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v45) < base.Ui32(v46) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v21 = int32(0)
	v22 = v17
	goto L6
L4:
	;
	goto L5
L5:
	;
	v45 = int32(-1)
	goto L2
L6:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if v25 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v45 = base.I32_wrap_i64(base.I64_ctz(v25)) + v21
	goto L2
L9:
	;
	goto L10
L10:
	;
	v34 = v22 + int32(8)
	if base.Ui32(v34) <= base.Ui32(v18) {
		v21 = v21 - int32(-64)
		v22 = v34
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v51 = v45
	goto L15
L13:
	;
	goto L14
L14:
	;
	v157 = int32(0)
	if l2 < int32(7) {
		v178 = v157
		goto L1
	} else {
		goto L34
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v51<<(uint(int32(2))%32))), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 364, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v58, l1, l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	return int32(0)
L18:
	;
	if v61 != 0 {
		v178 = v61
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 4)))
	v70 = v65 + int32(base.Ui32(v51)>>(uint(int32(3))%32))&int32(536870904)
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8))) = v71 | int64(1)<<(uint(base.I64_extend_i32_u(v51))%64)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v79 = v77 + int32(192)
	v84 = int32(-1)
	v86 = v51 + int32(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4)))
	if base.Ui32(v87) <= base.Ui32(v86) {
		v139 = v84
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v148) < base.Ui32(v149) {
		v51 = v148
		goto L15
	} else {
		goto L33
	}
L21:
	;
	v148 = v139
	goto L20
L22:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v94 = v89 + int32(base.Ui32(v86)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8)))
	v99 = v95 & (int64(-1) << (uint(base.I64_extend_i32_u(v86)) % 64))
	if v99 == int64(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v105 = v94 + int32(8)
	v106 = v86
	goto L26
L24:
	;
	goto L25
L25:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v99)>>(uint(base.I64_extend_i32_u(v86&int32(63)))%64)))&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	if base.Ui32(v102) < base.Ui32(v105) {
		v139 = v84
		goto L21
	} else {
		goto L28
	}
L27:
	;
	v148 = base.I32_wrap_i64(base.I64_ctz(v114)) | v113&int32(-64)
	goto L20
L28:
	;
	v113 = v106 - int32(-64)
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	if v114 == int64(0) {
		v105 = v105 + int32(8)
		v106 = v113
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v148 = v86
	goto L20
L31:
	;
	goto L32
L32:
	;
	v139 = base.I32_wrap_i64(base.I64_ctz(v99)) | v86&int32(-64)
	goto L21
L33:
	;
	goto L16
L34:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 152, 4)))
	if v161 == int32(0) {
		v178 = v157
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v164 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v164
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v164
	v172 = m.T0[v167].(func(*base.Module, int32, int32, int32, int32) int32)(m, v161, v9, int32(0), int32(1))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L17
	} else {
		goto L36
	}
L36:
	;
	v178 = v157
	goto L1
}
func F__ZN12ha_partition10unlock_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+v3<<(uint(int32(2))%32))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 360, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		return
	}
}
func F__ZN12ha_partition11engine_nameEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 112, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32))), 27460256, 4)))
	return v8
}
func F__ZN12ha_partition11pre_ft_readEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v13 int32
	_ = v13
	v2 = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1549, 1))) = uint8(v2)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v6)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	v10 = F__ZN12ha_partition7ft_readEPh(m, l0, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v5)
		return v10
	}
}
func F__ZN12ha_partition11print_errorEim(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39 int32
	_ = v39
	var v55 int32
	_ = v55
	var v59 int64
	_ = v59
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
	var v150 int32
	_ = v150
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	v8 = m.G0
	v10 = v8 - int32(3248)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l1 != int32(186) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	goto L1
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	if v13 != 0 {
		v16 = v13
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v15 = F__current_thd(m)
	mBase = m.M
	v16 = v15
	goto L2
L6:
	;
	goto L5
L7:
	;
	m.G0 = v10 + int32(3248)
	return
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(0)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))))
	if v405 != int32(1) {
		goto L7
	} else {
		goto L102
	}
L9:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v380 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L10:
	;
	if l1 != int32(160) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	if v224 == int32(0) {
		goto L9
	} else {
		goto L48
	}
L13:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 == int32(3) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4281, 1))))
	if v25&int32(8) != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v30 = m.G0
	v32 = v30 - int32(1424)
	m.G0 = v32
	v34 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 528, 8))) = v34
	v36, v36__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v32, int32(512), v36, v36__h)
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 696, 4))) = v39
	base.Simd_p_v128_store(m, v32, int32(28), v36, v36__h)
	base.Simd_p_v128_store(m, v32, int32(44), v36, v36__h)
	base.Simd_p_v128_store(m, v32, int32(388), v36, v36__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 708, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 692, 4))) = v32 + int32(688)
	v55 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 688, 4))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1276, 8))) = v34
	v59 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1268, 8))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1260, 8))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1228, 8))) = v34
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1220, 8))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1212, 8))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 780, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 764, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 704, 4))) = v32 + int32(700)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 700, 4))) = v55
	v78 = m.G1
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(372))), 0, 4)))
	goto L18
L17:
	;
	goto L16
L18:
	;
	base.MemoryFill(m, v32+int32(8), int32(0), int32(1304))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	base.Simd_p_fx282(m, v87, v32)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 384, 1))))
	if v93 != 0 {
		v216 = int32(8437230)
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v216
	F_my_error(m, int32(1526), l2, v32)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L46
	} else {
		goto L47
	}
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 152, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 74, 1))))
	if v96 != 0 {
		v216 = int32(8761110)
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 240, 8)))
	v99 = v32 + int32(1312)
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10, 1))))
	if v102 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v103 = int32(10)
	goto L24
L23:
	;
	v103 = int32(-10)
	goto L24
L24:
	;
	v108 = m.G0
	v110 = v108 - int32(80)
	if int64(0) <= v97 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v216 = v32 + int32(1312)
	goto L19
L26:
	;
	goto L25
L27:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 1))) = uint8(v129)
	v132 = v110 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v127) {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	if v97 != int64(0) {
		v127 = v97
		v128 = v99
		goto L27
	} else {
		goto L31
	}
L29:
	;
	if int32(0) <= v103 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v115 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))) = uint8(v115)
	v127 = int64(0) - v97
	v128 = v32 + int32(1313)
	goto L27
L31:
	;
	v123 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))) = uint16(v123)
	goto L26
L32:
	;
	v195 = v128 - int32(1)
	v196 = v187
	goto L43
L33:
	;
	v135 = v127
	v138 = v132
	goto L36
L34:
	;
	v156 = v127
	v159 = v132
	goto L35
L35:
	;
	v166 = base.I32_wrap_i64(v156)
	v167 = v159
	goto L40
L36:
	;
	v143 = v138 - int32(1)
	v145 = base.I64_div_u_s(v135, int64(10))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v135+v145*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v150)
	if base.Ui64(int64(21474836479)) < base.Ui64(v135) {
		v135 = v145
		v138 = v143
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if base.Ui64(v135) < base.Ui64(int64(10)) {
		v187 = v143
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v156 = v145
	v159 = v143
	goto L35
L40:
	;
	v172 = v167 - int32(1)
	v174 = base.I32_div_u_s(v166, int32(10))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v174*int32(246)+v166)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v180)
	if base.Ui32(int32(9)) < base.Ui32(v166) {
		v166 = v174
		v167 = v172
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v187 = v172
	goto L32
L42:
	;
	goto L41
L43:
	;
	v200 = int32(1)
	v201 = v195 + v200
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))) = uint8(v202)
	if v202 != 0 {
		v195 = v201
		v196 = v196 + v200
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L26
L45:
	;
	goto L44
L46:
	;
	return
L47:
	;
	m.G0 = v32 + int32(1424)
	goto L7
L48:
	;
	v227 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v227
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = int64(13606456393728)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v232
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 2))) = uint16(v227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10 - int32(-64)
	v239 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3247, 1))) = uint8(v239)
	goto L49
L49:
	;
	v246 = F__ZN6String6appendEPKcm(m, v10+int32(40), v10+int32(3247), int32(1))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v360 = int32(m.ExcTag)
	v361 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))))
	if v364 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L52:
	;
	v249 = v10 + int32(44)
	v250 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))))
	v251 = F__ZN13Binary_string16append_ulonglongEy(m, v249, v250)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v257 = F__ZN6String6appendEPKcm(m, v10+int32(40), int32(8928165), int32(4))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 36, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v265 = F__Z16get_part_for_bufPKhS0_P14partition_infoPj(m, v259, v261, v262, v10+int32(36))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L51
	} else {
		goto L56
	}
L55:
	;
	v279 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3247, 1))) = uint8(v279)
	v286 = F__ZN6String6appendEPKcm(m, v10+int32(40), v10+int32(3247), int32(1))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L51
	} else {
		goto L62
	}
L56:
	;
	if v265 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v267 = int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3247, 1))) = uint8(v267)
	v274 = F__ZN6String6appendEPKcm(m, v10+int32(40), v10+int32(3247), int32(1))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v276 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))))
	v277 = F__ZN13Binary_string16append_ulonglongEy(m, v249, v276)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L51
	} else {
		goto L61
	}
L60:
	;
	goto L55
L61:
	;
	goto L55
L62:
	;
	F__ZN12ha_partition17append_row_to_strER6String(m, l0, v10+int32(40))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L51
	} else {
		goto L63
	}
L63:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 352, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if v296 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v294
	F__Z15sql_print_errorPKcz(m, int32(8915662), v10+int32(16))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L51
	} else {
		goto L72
	}
L65:
	;
	v306 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+v304)), 0, 1))) = uint8(v306)
	goto L64
L66:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
	if base.Ui32(v295) < base.Ui32(v297) {
		v304 = v296
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v301 = F__ZN13Binary_string11realloc_rawEm(m, v249, v295+int32(1))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L51
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	if v301 != 0 {
		goto L64
	} else {
		goto L71
	}
L71:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v304 = v303
	goto L65
L72:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2516, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 3452, 4)))
	v322 = F_strlen(m, v321)
	mBase = m.M
	if base.Ui32(int32(512)-v322) <= base.Ui32(v317) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = int32(508) - v322
	v332 = F__ZN6String6appendEPKcm(m, v10+int32(40), int32(8861548), int32(3))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L51
	} else {
		goto L76
	}
L74:
	;
	v335 = v317
	goto L75
L75:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	if v336 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	v335 = v334
	goto L75
L77:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v349
	F_my_error(m, int32(1863), int32(0), v10)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L51
	} else {
		goto L85
	}
L78:
	;
	v346 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+v344)), 0, 1))) = uint8(v346)
	goto L77
L79:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
	if base.Ui32(v335) < base.Ui32(v337) {
		v344 = v336
		goto L78
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v341 = F__ZN13Binary_string11realloc_rawEm(m, v249, v335+int32(1))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L51
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	if v341 != 0 {
		goto L77
	} else {
		goto L84
	}
L84:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v344 = v343
	goto L78
L85:
	;
	goto L8
L86:
	;
	v367 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v367)
	goto L89
L87:
	;
	goto L88
L88:
	;
	{
		m.ExcTag = uint32(v360)
		m.ExcVals[0] = uint64(v361)
		m.ExcPending = 1
	}
	goto L46
L89:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	F_my_free(m, v369)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L46
	} else {
		goto L93
	}
L92:
	;
	goto L90
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L94:
	;
	F__ZN7handler11print_errorEim(m, l0, l1, l2)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L46
	} else {
		goto L101
	}
L95:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	if v383 != int32(-1) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v387) <= base.Ui32(v386) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v389 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v389
	v392 = v389
	goto L99
L98:
	;
	v392 = v386
	goto L99
L99:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v392<<(uint(int32(2))%32))), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 40, 4)))
	m.T0[v398].(func(*base.Module, int32, int32, int32))(m, v396, l1, l2)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L46
	} else {
		goto L100
	}
L100:
	;
	goto L7
L101:
	;
	goto L7
L102:
	;
	v408 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 1))) = uint8(v408)
	goto L103
L103:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	F_my_free(m, v410)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L7
L105:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L46
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12ha_partition12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN12ha_partition13del_ren_tableEPKcS1_(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN12ha_partition13read_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(512)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v18 != 0 {
		v200 = int32(0)
		m.G0 = v16 + int32(512)
		return v200
	} else {
		v23 = F_fn_format(m, v16, l1, int32(8953159), int32(8536183), int32(256))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v29 = F_my_open(m, v16, int32(67108864), int32(0))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 < int32(0) {
					v200 = int32(1)
					m.G0 = v16 + int32(512)
					return v200
				} else {
					v34 = int32(2)
					v35 = int32(4)
					v37 = F_my_read(m, v29, v16, v35, v35)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 != 0 {
							v184 = v34
							v197 = F_my_close(m, v29, int32(0))
							mBase = m.M
							v198 = m.ExcPending
							if v198 != 0 {
								return int32(0)
							} else {
								v200 = v184
								m.G0 = v16 + int32(512)
								return v200
							}
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v41 = int32(0)
							v43 = F_my_seek(m, v29, int64(0), v41, v41)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return int32(0)
							} else {
								if v43 == int64(-1) {
									v184 = v34
									v197 = F_my_close(m, v29, int32(0))
									mBase = m.M
									v198 = m.ExcPending
									if v198 != 0 {
										return int32(0)
									} else {
										v200 = v184
										m.G0 = v16 + int32(512)
										return v200
									}
								} else {
									v50 = v39 << (uint(int32(2)) % 32)
									v51 = F_alloc_root(m, l0+int32(1256), v50)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										if v51 == int32(0) {
											v184 = v34
											v197 = F_my_close(m, v29, int32(0))
											mBase = m.M
											v198 = m.ExcPending
											if v198 != 0 {
												return int32(0)
											} else {
												v200 = v184
												m.G0 = v16 + int32(512)
												return v200
											}
										} else {
											v56 = F_my_read(m, v29, v51, v50, int32(4))
											mBase = m.M
											v57 = m.ExcPending
											if v57 != 0 {
												return int32(0)
											} else {
												if v56 != 0 {
													v184 = v34
												} else {
													if v39 != 0 {
														v59 = v39 & int32(3)
														if base.Ui32(int32(4)) <= base.Ui32(v39) {
															v66 = v51
															v70 = v3
															v72 = v3
															for {
																v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(12))), 0, 4)))
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(8))), 0, 4)))
																v83 = int32(4)
																v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v83)), 0, 4)))
																v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
																v89 = v82 ^ (v85 ^ (v86 ^ v70))
																v90 = v79 ^ v89
																v94 = v72 + v83
																if v39&int32(-4) != v94 {
																	v66 = v66 + int32(16)
																	v70 = v90
																	v72 = v94
																	continue
																} else {
																	break
																}
																break
															}
															if v59 == int32(0) {
																v143 = v79
																v144 = v89
															} else {
																v104 = v90
																v106 = v94
																v116 = v51 + v106<<(uint(int32(2))%32)
																v120 = v104
																v123 = v59
																for {
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
																	v132 = v123 - int32(1)
																	if v132 != 0 {
																		v116 = v116 + int32(4)
																		v120 = v127 ^ v120
																		v123 = v132
																		continue
																	} else {
																		break
																	}
																	break
																}
																v143 = v127
																v144 = v120
															}
														} else {
															v104 = v3
															v106 = v3
															v116 = v51 + v106<<(uint(int32(2))%32)
															v120 = v104
															v123 = v59
															for {
																v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
																v132 = v123 - int32(1)
																if v132 != 0 {
																	v116 = v116 + int32(4)
																	v120 = v127 ^ v120
																	v123 = v132
																	continue
																} else {
																	break
																}
																break
															}
															v143 = v127
															v144 = v120
														}
														if v143 != v144 {
															v184 = v34
														} else {
															v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4))) = v160
															v162 = int32(3)
															v163 = v160 + v162
															v164 = int32(2)
															v168 = v51 + v163&int32(-4)
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
															if v39 != int32(base.Ui32(v163)>>(uint(v164)%32))+int32(base.Ui32(v169+v162)>>(uint(v164)%32))+int32(4) {
																v184 = v34
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v51
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = v168 + int32(16)
																v184 = int32(0)
															}
														}
													} else {
														v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4))) = v160
														v162 = int32(3)
														v163 = v160 + v162
														v164 = int32(2)
														v168 = v51 + v163&int32(-4)
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
														if v39 != int32(base.Ui32(v163)>>(uint(v164)%32))+int32(base.Ui32(v169+v162)>>(uint(v164)%32))+int32(4) {
															v184 = v34
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v51
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4))) = v168 + int32(16)
															v184 = int32(0)
														}
													}
												}
												v197 = F_my_close(m, v29, int32(0))
												mBase = m.M
												v198 = m.ExcPending
												if v198 != 0 {
													return int32(0)
												} else {
													v200 = v184
													m.G0 = v16 + int32(512)
													return v200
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
func F__ZN12ha_partition16exec_bulk_updateEPy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = v8
	v11 = v5 + int32(4)
	goto L1
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v9, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v15
L3:
	;
	return int32(0)
L4:
	;
	if v15 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v21 != 0 {
		v9 = v21
		v11 = v11 + int32(4)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L2
L8:
	;
	goto L7
}
func F__ZN12ha_partition17append_row_to_strER6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 684, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	v26 = base.B2i32(v21 == int32(0)) | base.B2i32(v21 == v24)
	if v26 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return
L2:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 104, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v120 != 0 {
		goto L27
	} else {
		goto L28
	}
L3:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 104, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v113, v21, v24)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L12
	} else {
		goto L26
	}
L4:
	;
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	if v20 == int32(64) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if v20 == int32(64) {
		goto L3
	} else {
		goto L11
	}
L8:
	;
	v116 = v24
	goto L2
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v32 = v29 + v20*int32(120)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v51 = v34
	v52 = v33
	v53 = v24
	v54 = v32
	v55 = v33 + v34*int32(28)
	goto L4
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v43 = v40 + v20*int32(120)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	F__Z17set_key_field_ptrP6st_keyPKhS2_(m, v43, v21, v24)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v51 = v45
	v52 = v44
	v53 = v21
	v54 = v43
	v55 = v44 + v45*int32(28)
	goto L4
L14:
	;
	v59 = v52
	goto L17
L15:
	;
	goto L16
L16:
	;
	if v26 != 0 {
		goto L1
	} else {
		goto L24
	}
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v70 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v70)
	v75 = F__ZN6String6appendEPKcm(m, l1, v16+int32(12), int32(1))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L12
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4)))
	v79 = F__ZN6String6appendEPKcm(m, l1, v77, v78)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v81 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 13, 1))) = uint8(v81)
	v86 = F__ZN6String6appendEPKcm(m, l1, v16+int32(13), int32(1))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	v88 = int32(0)
	F__Z12field_unpackP6StringP5FieldPKhjb(m, l1, v69, v88, v88)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v93 = v59 + int32(28)
	if v93 != v55 {
		v59 = v93
		goto L17
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 36, 4)))
	F__Z17set_key_field_ptrP6st_keyPKhS2_(m, v54, v109, v53)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	goto L1
L26:
	;
	v116 = v21
	goto L2
L27:
	;
	v125 = v120
	v126 = v119 + int32(4)
	goto L30
L28:
	;
	goto L29
L29:
	;
	if v26 != 0 {
		goto L1
	} else {
		goto L37
	}
L30:
	;
	v136 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 14, 1))) = uint8(v136)
	v141 = F__ZN6String6appendEPKcm(m, l1, v16+int32(14), int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L12
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 4)))
	v145 = F__ZN6String6appendEPKcm(m, l1, v143, v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L12
	} else {
		goto L33
	}
L33:
	;
	v147 = int32(58)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 15, 1))) = uint8(v147)
	v152 = F__ZN6String6appendEPKcm(m, l1, v16+int32(15), int32(1))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L12
	} else {
		goto L34
	}
L34:
	;
	v154 = int32(0)
	F__Z12field_unpackP6StringP5FieldPKhjb(m, l1, v125, v154, v154)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L12
	} else {
		goto L35
	}
L35:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v158 != 0 {
		v125 = v158
		v126 = v126 + int32(4)
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 36, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v176, v177, v116)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L12
	} else {
		goto L38
	}
L38:
	;
	goto L1
}
func F__ZN12ha_partition17rnd_pos_by_recordEPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v8 = F__Z16get_part_for_bufPKhS0_P14partition_infoPj(m, l1, v4, v5, l0+int32(1412))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			return int32(1)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v15<<(uint(int32(2))%32))), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 296, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v19, l1)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				return v22
			}
		}
	}
}
func F__ZN12ha_partition17start_bulk_insertEyj(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 8))) = int64(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1520, 4)))
	v12 = int32(base.Ui32(v6+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
		base.MemoryFill(m, v13, int32(0), v12)
	} else {
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1504, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v22 = v16 + int32(base.Ui32(v17)>>(uint(int32(3))%32))&int32(536870904)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v23 | int64(1)<<(uint(base.I64_extend_i32_u(v17))%64)
	return
}
func F__ZN12ha_partition21cleanup_new_partitionEj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v7 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	if l1 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	goto L4
L6:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	if v8 != 0 {
		v11 = v8
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v10 = F__current_thd(m)
	mBase = m.M
	v11 = v10
	goto L5
L9:
	;
	goto L8
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4))) = int32(0)
	goto L3
L11:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	v16 = l1
	v17 = v14
	goto L12
L12:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L13:
	;
	goto L10
L14:
	;
	v24 = F__ZN7handler16ha_external_lockEP3THDi(m, v20, v11, int32(2))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v27 = F__ZN7handler8ha_closeEv(m, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v32 = v16 - int32(1)
	if v32 != 0 {
		v16 = v32
		v17 = v17 + int32(4)
		goto L12
	} else {
		goto L18
	}
L18:
	;
	goto L13
}
func F__ZN12ha_partition21column_bitmaps_signalEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	v7 = l0 + int32(1656)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v39) < base.Ui32(v40) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v15 = int32(0)
	v16 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	v39 = int32(-1)
	goto L1
L5:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	if v19 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v39 = base.I32_wrap_i64(base.I64_ctz(v19)) + v15
	goto L1
L8:
	;
	goto L9
L9:
	;
	v28 = v16 + int32(8)
	if base.Ui32(v28) <= base.Ui32(v12) {
		v15 = v15 - int32(-64)
		v16 = v28
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v44 = v39
	goto L14
L12:
	;
	goto L13
L13:
	;
	return
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v44<<(uint(int32(2))%32))), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 120, 4)))
	m.T0[v53].(func(*base.Module, int32, int32))(m, v51, l1)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return
L17:
	;
	v60 = int32(-1)
	v62 = v44 + int32(1)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if base.Ui32(v63) <= base.Ui32(v62) {
		v115 = v60
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v124) < base.Ui32(v125) {
		v44 = v124
		goto L14
	} else {
		goto L31
	}
L19:
	;
	v124 = v115
	goto L18
L20:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v70 = v65 + int32(base.Ui32(v62)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	v75 = v71 & (int64(-1) << (uint(base.I64_extend_i32_u(v62)) % 64))
	if v75 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v81 = v70 + int32(8)
	v82 = v62
	goto L24
L22:
	;
	goto L23
L23:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v75)>>(uint(base.I64_extend_i32_u(v62&int32(63)))%64)))&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	if base.Ui32(v78) < base.Ui32(v81) {
		v115 = v60
		goto L19
	} else {
		goto L26
	}
L25:
	;
	v124 = base.I32_wrap_i64(base.I64_ctz(v90)) | v89&int32(-64)
	goto L18
L26:
	;
	v89 = v82 - int32(-64)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	if v90 == int64(0) {
		v81 = v81 + int32(8)
		v82 = v89
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v124 = v62
	goto L18
L29:
	;
	goto L30
L30:
	;
	v115 = base.I32_wrap_i64(base.I64_ctz(v75)) | v62&int32(-64)
	goto L19
L31:
	;
	goto L15
}
func F__ZN12ha_partition21multi_range_read_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
	if v3 == int32(0) {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
		if v6 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
			if v27 == int32(1) {
				v31 = F__ZN12ha_partition25handle_ordered_index_scanEPhb(m, l0, v26, int32(0))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v73 = v31
					} else {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
						if v33 != 0 {
						} else {
							v34 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v34)
						}
						v68 = l0 + int32(1764)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
						v73 = int32(0)
					}
					return v73
				}
			} else {
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
				v37 = F__ZN12ha_partition19handle_ordered_nextEPhb(m, l0, v26, v36)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v37 != 0 {
						v73 = v37
					} else {
						v68 = l0 + int32(1764)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
						v73 = int32(0)
					}
					return v73
				}
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
			if v45 == int32(1) {
				v49 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, v44, int32(0))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v49 != 0 {
						v73 = v49
					} else {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
						if v51 != 0 {
						} else {
							v52 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v52)
						}
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
						if v59&int32(4) != 0 {
							v73 = int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
							v68 = v62 + v63<<(uint(int32(2))%32)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
							v73 = int32(0)
						}
					}
					return v73
				}
			} else {
				v55 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, v44, int32(0))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					if v55 != 0 {
						v73 = v55
					} else {
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
						if v59&int32(4) != 0 {
							v73 = int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
							v68 = v62 + v63<<(uint(int32(2))%32)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
							v73 = int32(0)
						}
					}
					return v73
				}
			}
		}
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 4)))
		v9 = v7 & int32(8)
		v11 = int32(base.Ui32(v9) >> (uint(int32(3)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v11)
		if v9 == int32(0) {
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v15)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
			if v45 == int32(1) {
				v49 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, v44, int32(0))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v49 != 0 {
						v73 = v49
					} else {
						v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
						if v51 != 0 {
						} else {
							v52 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v52)
						}
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
						if v59&int32(4) != 0 {
							v73 = int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
							v68 = v62 + v63<<(uint(int32(2))%32)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
							v73 = int32(0)
						}
					}
					return v73
				}
			} else {
				v55 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, v44, int32(0))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					if v55 != 0 {
						v73 = v55
					} else {
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
						if v59&int32(4) != 0 {
							v73 = int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
							v68 = v62 + v63<<(uint(int32(2))%32)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
							v73 = int32(0)
						}
					}
					return v73
				}
			}
		} else {
			v17 = F__ZN12ha_partition22can_skip_merging_scansEv(m, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v22 = v17 ^ int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v22)
				if v17 != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
					if v45 == int32(1) {
						v49 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, v44, int32(0))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 != 0 {
								v73 = v49
							} else {
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
								if v51 != 0 {
								} else {
									v52 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v52)
								}
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
								if v59&int32(4) != 0 {
									v73 = int32(0)
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
									v68 = v62 + v63<<(uint(int32(2))%32)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
									v73 = int32(0)
								}
							}
							return v73
						}
					} else {
						v55 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, v44, int32(0))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							if v55 != 0 {
								v73 = v55
							} else {
								v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 1))))
								if v59&int32(4) != 0 {
									v73 = int32(0)
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
									v68 = v62 + v63<<(uint(int32(2))%32)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
									v73 = int32(0)
								}
							}
							return v73
						}
					}
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))))
					if v27 == int32(1) {
						v31 = F__ZN12ha_partition25handle_ordered_index_scanEPhb(m, l0, v26, int32(0))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v31 != 0 {
								v73 = v31
							} else {
								v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
								if v33 != 0 {
								} else {
									v34 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v34)
								}
								v68 = l0 + int32(1764)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
								v73 = int32(0)
							}
							return v73
						}
					} else {
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
						v37 = F__ZN12ha_partition19handle_ordered_nextEPhb(m, l0, v26, v36)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 != 0 {
								v73 = v37
							} else {
								v68 = l0 + int32(1764)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
								v73 = int32(0)
							}
							return v73
						}
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition21prepare_new_partitionEP5TABLEP14HA_CREATE_INFOP7handlerPKcP17partition_element(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v125 int64
	_ = v125
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 376, 8)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 72, 4)))
	if v11 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 76, 4)))
	if v43 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	goto L1
L3:
	;
	v16 = F_strrchr(m, v11, int32(47))
	mBase = m.M
	if v16 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = F_strchr(m, v16, int32(35))
	mBase = m.M
	if v20 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = v20
	goto L6
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	if v25|int32(32) != int32(112) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L2
L8:
	;
	v38 = F_strchr(m, v23+int32(1), int32(35))
	mBase = m.M
	if v38 != 0 {
		v23 = v38
		goto L6
	} else {
		goto L11
	}
L9:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	if v30 != int32(35) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v33)
	goto L1
L11:
	;
	goto L7
L12:
	;
	v75 = F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element(m, l0, l1, l4, l2, l5)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L13:
	;
	goto L12
L14:
	;
	v48 = F_strrchr(m, v43, int32(47))
	mBase = m.M
	if v48 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v52 = F_strchr(m, v48, int32(35))
	mBase = m.M
	if v52 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v55 = v52
	goto L17
L17:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	if v57|int32(32) != int32(112) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L13
L19:
	;
	v70 = F_strchr(m, v55+int32(1), int32(35))
	mBase = m.M
	if v70 != 0 {
		v55 = v70
		goto L17
	} else {
		goto L22
	}
L20:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))))
	if v62 != int32(35) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))) = uint8(v65)
	goto L12
L22:
	;
	goto L18
L23:
	;
	return int32(0)
L24:
	;
	if v75 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(1)
L26:
	;
	goto L27
L27:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4))) = v81 | int32(8)
	v85 = F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO(m, l3, l4, l1, l2)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	if v85 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v85 == int32(121) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v96 = int32(0)
	v98 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, l3, l1, l4, v92, v93|int32(5120), v96, v96)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L23
	} else {
		goto L35
	}
L32:
	;
	v90 = int32(156)
	goto L34
L33:
	;
	v90 = v85
	goto L34
L34:
	;
	return v90
L35:
	;
	if v98 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v102 != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v144 = v98
	goto L38
L38:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 620, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32) int32)(m, l3, l4)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L23
	} else {
		goto L62
	}
L39:
	;
	v108 = F__ZN7handler16ha_external_lockEP3THDi(m, l3, v106, int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L23
	} else {
		goto L45
	}
L40:
	;
	goto L39
L41:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 32, 4)))
	if v103 != 0 {
		v106 = v103
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v105 = F__current_thd(m)
	mBase = m.M
	v106 = v105
	goto L40
L44:
	;
	goto L43
L45:
	;
	if v108 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 644, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v114) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	goto L48
L48:
	;
	v142 = F__ZN7handler8ha_closeEv(m, l3)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L23
	} else {
		goto L61
	}
L49:
	;
	v138 = F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m, l3, v10, int32(1))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L23
	} else {
		goto L60
	}
L50:
	;
	if v10 != int64(0) {
		goto L49
	} else {
		goto L59
	}
L51:
	;
	v125 = int64(-1)
	if v10^v125<<(uint(base.I64_extend_i32_u(v114))%64) != v125 {
		goto L49
	} else {
		goto L58
	}
L52:
	;
	if v10 != int64(-1) {
		goto L49
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if v114 == int32(0) {
		goto L50
	} else {
		goto L57
	}
L55:
	;
	if v114&int32(63) != 0 {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	return int32(0)
L57:
	;
	goto L51
L58:
	;
	return int32(0)
L59:
	;
	return int32(0)
L60:
	;
	return int32(0)
L61:
	;
	v144 = v108
	goto L38
L62:
	;
	return v144
}
func F__ZN12ha_partition22can_skip_merging_scansEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v247 int32
	_ = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 4))) = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v247
L2:
	;
	v247 = int32(0)
	goto L1
L3:
	;
	if int32(1)<<(uint(v11)%32)&int32(171) == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 316, 4)))
	if v21 != int32(1) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v24 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 152, 4)))
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v33 = v20
	goto L9
L9:
	;
	v34 = int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v36 == int32(0) {
		v247 = v34
		goto L1
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v28 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v33 = v32
	goto L9
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if v40 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v94 != 0 {
		goto L2
	} else {
		goto L25
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v44 != v36 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 2))))
	v50 = int32(base.Ui32(v46&int32(128)) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))) = uint8(v50)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	if v53 == int32(0) {
		v247 = v34
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if base.Ui32(v56) < base.Ui32(int32(2)) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	v65 = v61 + int32(52)
	v67 = int32(1)
	v68 = v52 + int32(8)
	v70 = v53
	goto L19
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(24))), 0, 4)))
	if v75 != v70 {
		goto L2
	} else {
		goto L21
	}
L20:
	;
	goto L2
L21:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
	if int32(base.Ui32(v77)>>(uint(int32(7))%32))&int32(1) != v50 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v83 == int32(0) {
		v247 = v34
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v91 = v67 + int32(1)
	if base.Ui32(v91) < base.Ui32(v56) {
		v65 = v65 + int32(28)
		v67 = v91
		v68 = v68 + int32(4)
		v70 = v83
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	switch v96 - int32(1) {
	case 0, 2:
		v247 = int32(0)
		goto L1
	default:
		goto L26
	}
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if base.Ui32(v102) < base.Ui32(int32(2)) {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v108 = int32(52)
	v110 = v100
	v111 = int32(1)
	goto L28
L28:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4)))
	v116 = v115 + v108
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116-int32(24))), 0, 4)))
	if v36 == v119 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L2
L30:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))))
	v125 = int32(base.Ui32(v121&int32(128)) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1452, 1))) = uint8(v125)
	v128 = int32(-1) << (uint(v111) % 32)
	switch v96 {
	case 0:
		goto L35
	default:
		goto L33
	case 5:
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116-int32(8))), 0, 4)))
	v229 = v110 + v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 4))) = v229
	v234 = v111 + int32(1)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if base.Ui32(v234) < base.Ui32(v235) {
		v108 = v108 + int32(28)
		v110 = v229
		v111 = v234
		goto L28
	} else {
		goto L61
	}
L33:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 28, 4)))
	if v185|v128 != int32(-1) {
		goto L2
	} else {
		goto L50
	}
L34:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	if v138 == int32(0) {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	v129 = int32(0)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	if v130 == v129 {
		v247 = v129
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	return base.B2i32(v133|v128 == int32(-1))
L37:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	if v141|v128 != int32(-1) {
		goto L2
	} else {
		goto L38
	}
L38:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	if v145 == int32(0) {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v149|v128 != int32(-1) {
		v247 = int32(0)
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v154 = int32(0)
	if v110 == v154 {
		v178 = v154
		goto L42
	} else {
		goto L43
	}
L41:
	;
	return base.B2i32(v178 == int32(0))
L42:
	;
	goto L41
L43:
	;
	v159 = v138
	v160 = v153
	v161 = v110
	goto L44
L44:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	if v165 == v166 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v178 = v165 - v166
	goto L42
L46:
	;
	v168 = int32(1)
	v173 = v161 - v168
	if v173 != 0 {
		v159 = v159 + v168
		v160 = v160 + v168
		v161 = v173
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	v178 = v154
	goto L42
L50:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 44, 4)))
	if v190|v128 != int32(-1) {
		v247 = int32(0)
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 4)))
	v196 = int32(0)
	if v110 == v196 {
		v220 = v196
		goto L53
	} else {
		goto L54
	}
L52:
	;
	return base.B2i32(v220 == int32(0))
L53:
	;
	goto L52
L54:
	;
	v201 = v194
	v202 = v195
	v203 = v110
	goto L55
L55:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v207 == v208 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v220 = v207 - v208
	goto L53
L57:
	;
	v210 = int32(1)
	v215 = v203 - v210
	if v215 != 0 {
		v201 = v201 + v210
		v202 = v202 + v210
		v203 = v215
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v220 = v196
	goto L53
L61:
	;
	goto L29
}
func F__ZN12ha_partition22need_info_for_auto_incEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	v2 = int32(0)
	v7 = l0 + int32(1552)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v137
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v40) <= base.Ui32(v39) {
		v137 = v2
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v15 = int32(0)
	v16 = v11
	goto L6
L4:
	;
	goto L5
L5:
	;
	v39 = int32(-1)
	goto L2
L6:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	if v19 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v39 = base.I32_wrap_i64(base.I64_ctz(v19)) + v15
	goto L2
L9:
	;
	goto L10
L10:
	;
	v28 = v16 + int32(8)
	if base.Ui32(v28) <= base.Ui32(v12) {
		v15 = v15 - int32(-64)
		v16 = v28
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v43 = v39
	goto L13
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v43<<(uint(int32(2))%32))), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 368, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v132 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 1))) = uint8(v132)
	v137 = int32(1)
	goto L1
L15:
	;
	return int32(0)
L16:
	;
	if v54 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v64 = int32(-1)
	v66 = v43 + int32(1)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if base.Ui32(v67) <= base.Ui32(v66) {
		v119 = v64
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	goto L14
L20:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v128) < base.Ui32(v129) {
		v43 = v128
		goto L13
	} else {
		goto L33
	}
L21:
	;
	v128 = v119
	goto L20
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v74 = v69 + int32(base.Ui32(v66)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8)))
	v79 = v75 & (int64(-1) << (uint(base.I64_extend_i32_u(v66)) % 64))
	if v79 == int64(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v85 = v74 + int32(8)
	v86 = v66
	goto L26
L24:
	;
	goto L25
L25:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v79)>>(uint(base.I64_extend_i32_u(v66&int32(63)))%64)))&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	if base.Ui32(v82) < base.Ui32(v85) {
		v119 = v64
		goto L21
	} else {
		goto L28
	}
L27:
	;
	v128 = base.I32_wrap_i64(base.I64_ctz(v94)) | v93&int32(-64)
	goto L20
L28:
	;
	v93 = v86 - int32(-64)
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	if v94 == int64(0) {
		v85 = v85 + int32(8)
		v86 = v93
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v128 = v66
	goto L20
L31:
	;
	goto L32
L32:
	;
	v119 = base.I32_wrap_i64(base.I64_ctz(v79)) | v66&int32(-64)
	goto L21
L33:
	;
	v137 = v2
	goto L1
}
func F__ZN12ha_partition25estimate_rows_upper_boundEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int64
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int64
	_ = v57
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v10 = int64(0)
	v11 = v8
	v12 = v8
	goto L1
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 168, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v21 = (v12 - v18) >> (uint(int32(2)) % 32)
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(base.Ui32(v21)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v27)>>(uint(base.I64_extend_i32_u(v21))%64))&int64(1)) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	return v57
L3:
	;
	goto L2
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 108, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int64)(m, v34)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v44 = v10
	goto L6
L6:
	;
	v48 = int32(4)
	v51 = v11 + v48
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v52 != 0 {
		v10 = v44
		v11 = v51
		v12 = v12 + v48
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int64(0)
L8:
	;
	if v37 == int64(-1) {
		v57 = int64(-1)
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v44 = v10 + v37
	goto L6
L10:
	;
	v57 = v44
	goto L3
}
func F__ZN12ha_partition26commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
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
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	v5 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
	if v9 != int32(32) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if l3 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v97 = v5
	goto L3
L3:
	;
	return v97 & int32(1)
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v12
	v97 = v89
	goto L3
L5:
	;
	v64 = int32(0)
	v65 = v5
	v66 = v5
	goto L19
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v15 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v17
	v19 = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v23 = F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m, v21, l1, l2, v19)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v89 = v5
	goto L4
L10:
	;
	return int32(0)
L11:
	;
	if v23 != 0 {
		v89 = v19
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v27 = int32(0)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v28 == v27 {
		v89 = v27
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v31) < base.Ui32(int32(2)) {
		v89 = v27
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v39 = int32(4)
	v40 = v27
	v41 = int32(1)
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39)), 0, 4)))
	v51 = F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m, v49, l1, l2, int32(1))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L17
	}
L16:
	;
	v89 = v53
	goto L4
L17:
	;
	v53 = v51 | v40
	v57 = v41 + int32(1)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v57) < base.Ui32(v58) {
		v39 = v39 + int32(4)
		v40 = v53
		v41 = v57
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v64)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v64)), 0, 4)))
	v76 = F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m, v74, l1, l2, int32(0))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L10
	} else {
		goto L21
	}
L20:
	;
	v89 = v78
	goto L4
L21:
	;
	v78 = v76 | v65
	v82 = v66 + int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v82) < base.Ui32(v83) {
		v64 = v64 + int32(4)
		v65 = v78
		v66 = v82
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
}
func F__ZN12ha_partition27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int64
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int64
	_ = v92
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 float64
	_ = v112
	var v113 float64
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v134 int32
	_ = v134
	var v137 float64
	_ = v137
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v141 int32
	_ = v141
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146 float64
	_ = v146
	var v147 float64
	_ = v147
	var v150 float64
	_ = v150
	var v151 float64
	_ = v151
	var v155, v155__h uint64
	_, _ = v155, v155__h
	var v156 int32
	_ = v156
	var v157, v157__h uint64
	_, _ = v157, v157__h
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v163 int32
	_ = v163
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v198 int64
	_ = v198
	var v235 int64
	_ = v235
	v10 = int64(0)
	v11 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(96)
	m.G0 = v20
	v25 = int32(80)
	base.MemoryFill(m, v20+int32(16), v11, v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4))) = v11
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8)))
	base.MemoryFill(m, l8, v11, v25)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32) int32)(m, l3, l4, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v20 + int32(96)
	return v235
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8))) = v29
	v235 = int64(-1)
	goto L1
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8))) = v29
	v235 = v198
	goto L1
L4:
	;
	return int64(0)
L5:
	;
	v39 = F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv(m, l0, l2, v35)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if v39 == int32(137) {
		v198 = v10
		goto L3
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1800, 4))) = int32(3019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1796, 4))) = int32(3020)
	if v43 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L2
L11:
	;
	v50 = int32(3021)
	goto L13
L12:
	;
	v50 = int32(0)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1792, 4))) = v50
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v54 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v55 = int32(3022)
	goto L16
L15:
	;
	v55 = int32(0)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4))) = v55
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v59 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v60 = int32(3023)
	goto L19
L18:
	;
	v60 = int32(0)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 4))) = v60
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v67 = v64
	v68 = v64
	v74 = v10
	v75 = v11
	goto L20
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v86 = (v67 - v83) >> (uint(int32(2)) % 32)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(base.Ui32(v86)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v92)>>(uint(base.I64_extend_i32_u(v86))%64))&int64(1)) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v179
	v198 = v178
	goto L3
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98-v83+v67)), 0, 4))) = v101
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v105 = v20 + int32(16)
	base.MemoryFill(m, v105, v101, int32(80))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 120, 4)))
	v112 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
	v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = base.F64_mul(v112, v113)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4)))
	v117 = int32(12)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1768, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120-v83+v67)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 232, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int64, int32) int64)(m, v103, l1, l0+int32(1792), v116+v86*v117, v123, v124-v83+v67, v20+v117, l7, v105)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L25
	}
L23:
	;
	v178 = v74
	v179 = v75
	goto L24
L24:
	;
	v183 = int32(4)
	v186 = v68 + v183
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	if v187 != 0 {
		v67 = v67 + v183
		v68 = v186
		v74 = v178
		v75 = v179
		goto L20
	} else {
		goto L27
	}
L25:
	;
	if v133 == int64(-1) {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v137 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v137
	v141 = int32(56)
	base.Simd_p_fx280(m, v20, l8)
	v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 8)))
	v147 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 72, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 72, 8))) = base.F64_add(v146, v147)
	v150 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 8)))
	v151 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 24, 8))) = base.F64_add(v150, v151)
	v156 = int32(8)
	v163 = int32(40)
	base.Simd_p_fx281(m, v20, l8)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169-v83+v67)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4))) = v168 + v172
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v178 = v74 + v133
	v179 = v175 | v75
	goto L24
L27:
	;
	goto L21
}
func F__ZN12ha_partition8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v6<<(uint(int32(2))%32))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v6)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(base.Ui32(v15)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(base.I64_extend_i32_u(v15))%64))&int64(1)) != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 4)))
		m.T0[v28].(func(*base.Module, int32, int32))(m, v10, l1)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
			if v31 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4)))
				base.MemoryCopy(m, v32+int32(2), v35, v31)
			} else {
			}
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
			v46 = v37 - v38 - int32(2)
			if v46 == int32(0) {
			} else {
				if v46 == int32(0) {
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
					base.MemoryFill(m, v51+v52+int32(2), int32(0), v46)
				}
			}
			return
		}
	} else {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
		v46 = v42 - int32(2)
		if v46 == int32(0) {
		} else {
			if v46 == int32(0) {
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4)))
				base.MemoryFill(m, v51+v52+int32(2), int32(0), v46)
			}
		}
		return
	}
}
func F__ZN12ha_partition9extra_optE17ha_extra_functionm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int64
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	switch l1 - int32(3) {
	case 0:
		goto L2
	default:
		v215 = int32(1)
		goto L1
	case 4:
		goto L3
	}
L1:
	;
	return v215
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4))) = l2
	v154 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))) = uint8(v154)
	v156 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v157 == int32(-1) {
		v215 = v156
		goto L1
	} else {
		goto L39
	}
L3:
	;
	v10 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v13 = v11 + int32(168)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(v17) <= base.Ui32(v18) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v46) <= base.Ui32(v45) {
		v215 = v10
		goto L1
	} else {
		goto L14
	}
L5:
	;
	v21 = int32(0)
	v22 = v17
	goto L8
L6:
	;
	goto L7
L7:
	;
	v45 = int32(-1)
	goto L4
L8:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if v25 != int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v45 = base.I32_wrap_i64(base.I64_ctz(v25)) + v21
	goto L4
L11:
	;
	goto L12
L12:
	;
	v34 = v22 + int32(8)
	if base.Ui32(v34) <= base.Ui32(v18) {
		v21 = v21 - int32(-64)
		v22 = v34
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v49 = v45
	v52 = v10
	goto L15
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(base.Ui32(v49)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(base.I64_extend_i32_u(v49))%64))&int64(1)) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v215 = v81
	goto L1
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v49<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 392, 4))) = l2
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 344, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, v70, int32(7), l2)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v81 = v52
	goto L19
L19:
	;
	v86 = int32(-1)
	v88 = v49 + int32(1)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if base.Ui32(v89) <= base.Ui32(v88) {
		v141 = v86
		goto L26
	} else {
		goto L27
	}
L20:
	;
	return int32(0)
L21:
	;
	if v75 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v79 = v75
	goto L24
L23:
	;
	v79 = v52
	goto L24
L24:
	;
	v81 = v79
	goto L19
L25:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v150) < base.Ui32(v151) {
		v49 = v150
		v52 = v81
		goto L15
	} else {
		goto L38
	}
L26:
	;
	v150 = v141
	goto L25
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v96 = v91 + int32(base.Ui32(v88)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	v101 = v97 & (int64(-1) << (uint(base.I64_extend_i32_u(v88)) % 64))
	if v101 == int64(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v107 = v96 + int32(8)
	v108 = v88
	goto L31
L29:
	;
	goto L30
L30:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v101)>>(uint(base.I64_extend_i32_u(v88&int32(63)))%64)))&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(v104) < base.Ui32(v107) {
		v141 = v86
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v150 = base.I32_wrap_i64(base.I64_ctz(v116)) | v115&int32(-64)
	goto L25
L33:
	;
	v115 = v108 - int32(-64)
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 8)))
	if v116 == int64(0) {
		v107 = v107 + int32(8)
		v108 = v115
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v150 = v88
	goto L25
L36:
	;
	goto L37
L37:
	;
	v141 = base.I32_wrap_i64(base.I64_ctz(v101)) | v88&int32(-64)
	goto L26
L38:
	;
	goto L16
L39:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 4)))
	v165 = v160 + int32(base.Ui32(v157)>>(uint(int32(3))%32))&int32(536870904)
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8))) = v166 | int64(1)<<(uint(base.I64_extend_i32_u(v157))%64)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v173 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v176&int32(1) == int32(0) {
		v215 = v156
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v172<<(uint(int32(2))%32))), 0, 4)))
	if v173 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L42
L44:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v202 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4)))
	if v189 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 340, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32) int32)(m, v185, int32(3))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L20
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 344, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32, int32) int32)(m, v185, int32(3), v189)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L20
	} else {
		goto L50
	}
L49:
	;
	goto L44
L50:
	;
	goto L44
L51:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 340, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int32) int32)(m, v185, int32(28))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L20
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v172
	v215 = v156
	goto L1
L54:
	;
	goto L53
}
func F__ZN12ha_partition9write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int64
	_ = v49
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	if v14 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
		v18 = base.B2i32(l1 == v15)
	} else {
		v18 = int32(0)
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v19 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
		if v20 != 0 {
			v23 = v20
		} else {
			v22 = F__current_thd(m)
			mBase = m.M
			v23 = v22
		}
	} else {
		v22 = F__current_thd(m)
		mBase = m.M
		v23 = v22
	}
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 524, 1))))
	if v18 != 0 {
		v27 = F__ZN7handler21update_auto_incrementEv(m, l0)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v27 != 0 {
				v80 = v27
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
				m.G0 = v11 + int32(16)
				return v80
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v32, v11+int32(12), v11)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v36 != 0 {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
						v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 240, 8))) = v39
						v80 = v36
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
						m.G0 = v11 + int32(16)
						return v80
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(base.Ui32(v43)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
						if int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v43))%64))&int64(1) == int64(0) {
							v80 = int32(178)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
							m.G0 = v11 + int32(16)
							return v80
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v43
							F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m, l0, v23, v43)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61<<(uint(int32(2))%32))), 0, 4)))
								v66 = F__ZN7handler12ha_write_rowEPKh(m, v65, l1)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = int32(0)
									if base.B2i32(v66 == v68)&v18 == v68 {
										v80 = v66
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
										m.G0 = v11 + int32(16)
										return v80
									} else {
										v73 = int32(0)
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 696, 4)))
										if v76 != 0 {
											v80 = v73
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
											m.G0 = v11 + int32(16)
											return v80
										} else {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 128, 4)))
											F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m, l0, v77)
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int32(0)
											} else {
												v80 = v73
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
												m.G0 = v11 + int32(16)
												return v80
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
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4)))
		v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v32, v11+int32(12), v11)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v36 != 0 {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 240, 8))) = v39
				v80 = v36
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
				m.G0 = v11 + int32(16)
				return v80
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 192, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(base.Ui32(v43)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
				if int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v43))%64))&int64(1) == int64(0) {
					v80 = int32(178)
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
					m.G0 = v11 + int32(16)
					return v80
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v43
					F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m, l0, v23, v43)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61<<(uint(int32(2))%32))), 0, 4)))
						v66 = F__ZN7handler12ha_write_rowEPKh(m, v65, l1)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v68 = int32(0)
							if base.B2i32(v66 == v68)&v18 == v68 {
								v80 = v66
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
								m.G0 = v11 + int32(16)
								return v80
							} else {
								v73 = int32(0)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 696, 4)))
								if v76 != 0 {
									v80 = v73
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
									m.G0 = v11 + int32(16)
									return v80
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 128, 4)))
									F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m, l0, v77)
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										v80 = v73
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 524, 1))) = uint8(v26)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 8))) = v24
										m.G0 = v11 + int32(16)
										return v80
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
