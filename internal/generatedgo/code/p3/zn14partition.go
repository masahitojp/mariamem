package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info13add_max_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	v15 = int32(1)
	v19 = v15
	goto L2
L1:
	;
	return v39
L2:
	;
	v24 = F__ZN14partition_info16add_column_valueEP3THD(m, l0, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v39 = int32(0)
	goto L1
L4:
	;
	return int32(0)
L5:
	;
	if v24 == int32(0) {
		v39 = v15
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v30 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 1))) = uint8(v30)
	if base.B2i32(base.Ui32(v19) < base.Ui32(v11))&(base.B2i32(v8 == int32(3))&base.B2i32(v11 != int32(0))) != 0 {
		v19 = v19 + v30
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L3
}
func F__ZN14partition_info19add_named_partitionEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 836, 4)))
	v17 = F_my_hash_search(m, v14+int32(52), l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 168, 4)))
			if v24 == int32(0) {
				v50 = int32(8953159)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
				F_my_error(m, int32(1735), int32(0), v10)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(16)
					return base.B2i32(v17 == int32(0))
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 184, 1))))
				if v29 == int32(0) {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v28)), 0, 1))))
					if v33 == int32(0) {
						v50 = v24
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
						F_my_error(m, int32(1735), int32(0), v10)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(16)
							return base.B2i32(v17 == int32(0))
						}
					} else {
						v37 = v23 + int32(168)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 176, 4)))
						if base.Ui32(v38) <= base.Ui32(v28) {
							v42 = F__ZN13Binary_string11realloc_rawEm(m, v37, v28+int32(1))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								if v42 != 0 {
								} else {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
									v45 = v44
									v47 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v28)), 0, 1))) = uint8(v47)
								}
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v50 = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
								F_my_error(m, int32(1735), int32(0), v10)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return base.B2i32(v17 == int32(0))
								}
							}
						} else {
							v45 = v24
							v47 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v28)), 0, 1))) = uint8(v47)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v50 = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
							F_my_error(m, int32(1735), int32(0), v10)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return base.B2i32(v17 == int32(0))
							}
						}
					}
				} else {
					v37 = v23 + int32(168)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 176, 4)))
					if base.Ui32(v38) <= base.Ui32(v28) {
						v42 = F__ZN13Binary_string11realloc_rawEm(m, v37, v28+int32(1))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							if v42 != 0 {
							} else {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v45 = v44
								v47 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v28)), 0, 1))) = uint8(v47)
							}
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v50 = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
							F_my_error(m, int32(1735), int32(0), v10)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return base.B2i32(v17 == int32(0))
							}
						}
					} else {
						v45 = v24
						v47 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v28)), 0, 1))) = uint8(v47)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v50 = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
						F_my_error(m, int32(1735), int32(0), v10)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							m.G0 = v10 + int32(16)
							return base.B2i32(v17 == int32(0))
						}
					}
				}
			}
		} else {
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
			if v59 != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				v66 = v60 + int32(base.Ui32(v61)>>(uint(int32(3))%32))&int32(536870904)
				v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v67 | int64(1)<<(uint(base.I64_extend_i32_u(v61))%64)
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
				if v73 != 0 {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					v76 = v74 + v75
					if base.Ui32(v76) <= base.Ui32(v74) {
					} else {
						if v75&int32(1) != 0 {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v85 = v80 + int32(base.Ui32(v74)>>(uint(int32(3))%32))&int32(536870904)
							v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = v86 | int64(1)<<(uint(base.I64_extend_i32_u(v74))%64)
							v94 = v74 + int32(1)
						} else {
							v94 = v74
						}
						if v75 == int32(1) {
						} else {
							v99 = v94
							for {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v106 = int32(3)
								v108 = int32(536870904)
								v110 = v105 + int32(base.Ui32(v99)>>(uint(v106)%32))&v108
								v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
								v112 = int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8))) = v111 | v112<<(uint(base.I64_extend_i32_u(v99))%64)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								v119 = v99 + int32(1)
								v124 = v117 + int32(base.Ui32(v119)>>(uint(v106)%32))&v108
								v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v125 | v112<<(uint(base.I64_extend_i32_u(v119))%64)
								v132 = v99 + int32(2)
								if v76 != v132 {
									v99 = v132
									continue
								} else {
									break
								}
								break
							}
						}
					}
				} else {
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v140 = v134 + int32(base.Ui32(v135)>>(uint(int32(3))%32))&int32(536870904)
					v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8))) = v141 | int64(1)<<(uint(base.I64_extend_i32_u(v135))%64)
				}
			}
			m.G0 = v10 + int32(16)
			return base.B2i32(v17 == int32(0))
		}
	}
}
func F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int64
	_ = v142
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v157 int32
	_ = v157
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v243 int32
	_ = v243
	v11, v11__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v18 - int32(1) {
	case 0:
		v48 = int32(8783398)
		goto L3
	case 1:
		goto L5
	default:
		goto L4
	case 3:
		goto L6
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v243
L2:
	;
	if base.Ui32(int32(8193)) <= base.Ui32(v55) {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v48
	F_my_error(m, int32(1492), int32(0), v15)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L11
	} else {
		goto L15
	}
L4:
	;
	v48 = int32(8724459)
	goto L3
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v30 != 0 {
		v55 = v30
		goto L2
	} else {
		goto L10
	}
L6:
	;
	if l4 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 373, 1))) = uint8(v28)
	goto L5
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 373, 1))))
	if v21&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = int32(2)
	goto L7
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 448, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v33
	if v33 != 0 {
		v55 = v33
		goto L2
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(8471369)
	F_my_error(m, int32(1498), int32(0), v15+int32(16))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v243 = int32(1)
	goto L1
L15:
	;
	v243 = int32(1)
	goto L1
L16:
	;
	v59 = int32(0)
	F_my_error(m, int32(1499), v59, v59)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L11
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v64 = int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v69 = v55<<(uint(int32(3))%32) | v64
	v70 = F_alloc_root(m, v65, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L20
	}
L19:
	;
	v243 = int32(1)
	goto L1
L20:
	;
	if v70 == int32(0) {
		v243 = v64
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v69 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	base.MemoryFill(m, v70, int32(0), v69)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v78 = v70
	v82 = int32(0)
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = l4 + v82
	v95 = F_snprintf(m, v78, int32(9), int32(8428851), v15+int32(32))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L11
	} else {
		goto L27
	}
L26:
	;
	v110 = v70
	v113 = int32(0)
	v116 = base.I64_extend_i32_u(v70)
	goto L30
L27:
	;
	if base.Ui32(int32(8)) < base.Ui32(v95) {
		v243 = v64
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v102 = v82 + int32(1)
	if v55 != v102 {
		v78 = v78 + int32(8)
		v82 = v102
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	goto L32
L31:
	;
	v243 = v133
	goto L1
L32:
	;
	v119 = m.G1
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(372))), 0, 4)))
	goto L35
L33:
	;
	v133 = base.B2i32(v124 == int32(0))
	if v124 == int32(0) {
		v243 = v133
		goto L1
	} else {
		goto L38
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L11
	} else {
		goto L37
	}
L35:
	;
	v124 = F_thd_alloc(m, v122, int32(120))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v136 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4))) = v136
	v138 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4))) = v136
	v142 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 8))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 4))) = v138
	v146, v146__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v124, int32(40), v146, v146__h)
	base.Simd_p_v128_store(m, v124, int32(56), v11, v11__h)
	base.Simd_p_v128_store(m, v124, int32(72), v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 112, 4))) = v136
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 104, 8))) = v142
	v157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 100, 1))) = uint8(v157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 96, 4))) = int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 92, 1))) = uint8(v136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 88, 4))) = int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v124 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4))) = v124 + int32(16)
	goto L39
L39:
	;
	v171 = m.G1
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(372))), 0, 4)))
	goto L42
L40:
	;
	if v176 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L11
	} else {
		goto L44
	}
L42:
	;
	v176 = F_thd_alloc(m, v174, int32(8))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = int32(0)
	v243 = int32(1)
	goto L1
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(18586424)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = v176
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v198 + int32(1)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = v202
	v204 = F_strlen(m, v110)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 96, 4))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 56, 8))) = v116 + base.I64_extend_i32_u(v204)<<(uint(int64(32))%64)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 112, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v213 != int32(4) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v232 = v113 + int32(1)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(v232) < base.Ui32(v233) {
		v110 = v110 + int32(8)
		v113 = v232
		v116 = v116 + int64(8)
		goto L30
	} else {
		goto L55
	}
L49:
	;
	if l4 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 56, 8))) = int64(8598480031)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 104, 4))) = int32(1)
	goto L48
L51:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if base.Ui32(v218-int32(1)) <= base.Ui32(v113) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 104, 4))) = int32(2)
	goto L48
L54:
	;
	goto L53
L55:
	;
	goto L31
}
