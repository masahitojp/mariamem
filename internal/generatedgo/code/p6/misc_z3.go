package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30btr_page_get_split_rec_to_leftPK9btr_cur_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(48))), 0, 2))))
	v13 = int32(8)
	v20 = v9 + (v12<<(uint(v13)%32)|int32(base.Ui32(v12)>>(uint(v13)%32)))&int32(65535)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-int32(2))), 0, 2))))
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 42, 1))))
	if v25 < int32(0) {
		if v24&int32(65535) == int32(0) {
			return int32(0)
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v38 = v36 - int32(1)
			v39 = int32(8)
			v49 = v38 & (v21 + (v24<<(uint(v39)%32)|int32(base.Ui32(v24&int32(65280))>>(uint(v39)%32)))&int32(65535))
			if base.Ui32(v49) < base.Ui32(int32(112)) {
				v153 = int32(0)
				return v153
			} else {
				v52 = int32(0)
				v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(40))), 0, 2))))
				v58 = int32(8)
				v64 = (v57<<(uint(v58)%32) | int32(base.Ui32(v57)>>(uint(v58)%32))) & int32(65535)
				if base.Ui32(v49) <= base.Ui32(v64) {
					v66 = v49 + v9
				} else {
					v66 = v52
				}
				if v20 != v66 {
					v153 = v52
					return v153
				} else {
					v69 = v9 + int32(99)
					if v69 == v21 {
						return v66
					} else {
						v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 97, 2))))
						if v72 == int32(0) {
							return v21
						} else {
							v76 = int32(8)
							v84 = v38 & (v69 + (v72<<(uint(v76)%32)|int32(base.Ui32(v72)>>(uint(v76)%32)))&int32(65535))
							if base.Ui32(v84) < base.Ui32(int32(112)) {
								return v21
							} else {
								if base.Ui32(v84) <= base.Ui32(v64) {
									v91 = v9 + v84
								} else {
									v91 = int32(0)
								}
								if v21 != v91 {
									v153 = v21
									return v153
								} else {
									return v66
								}
							}
						}
					}
				}
			}
		}
	} else {
		v94 = int32(8)
		v100 = v24<<(uint(v94)%32) | int32(base.Ui32(v24&int32(65280))>>(uint(v94)%32))
		if base.Ui32(v100&int32(65535)) < base.Ui32(int32(116)) {
			return int32(0)
		} else {
			v107 = int32(0)
			v108 = int32(65535)
			v109 = v100 & v108
			v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(40))), 0, 2))))
			v115 = int32(8)
			v119 = v114<<(uint(v115)%32) | int32(base.Ui32(v114)>>(uint(v115)%32))
			if base.Ui32(v109) <= base.Ui32(v119&v108) {
				v123 = v9 + v109
			} else {
				v123 = v107
			}
			if v20 != v123 {
				v153 = v107
				return v153
			} else {
				if v9+int32(101) != v21 {
					v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 99, 2))))
					v129 = int32(8)
					v135 = (v128<<(uint(v129)%32) | int32(base.Ui32(v128)>>(uint(v129)%32))) & int32(65535)
					if base.Ui32(v135) < base.Ui32(int32(116)) {
						return v21
					} else {
						if base.Ui32(v135) <= base.Ui32(v119&int32(65535)) {
							v144 = v9 + v135
						} else {
							v144 = int32(0)
						}
						if v21 != v144 {
							v153 = v21
						} else {
							v153 = v123
						}
						return v153
					}
				} else {
					v153 = v123
					return v153
				}
			}
		}
	}
}
func F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v65 int32
	_ = v65
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	if v13 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v16
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825544), int32(8702545), int32(368))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L15
	} else {
		goto L21
	}
L4:
	;
	v19 = l1 + int32(8)
	v20 = v16
	v23 = v3
	goto L7
L5:
	;
	goto L6
L6:
	;
	m.G0 = v9 + int32(16)
	return
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	if v26&int32(16320) == int32(2048) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v31) <= base.Ui32(v23) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v48 = v23
	goto L11
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v50
	if v50 != 0 {
		v20 = v50
		v23 = v48
		goto L7
	} else {
		goto L20
	}
L12:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v36 = v23
	goto L14
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	return
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v36 = v35
	goto L14
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	base.MemoryCopy(m, v38+v36*v37, v9+int32(12), v37)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v46 = v44 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v46
	v48 = v46
	goto L11
L20:
	;
	goto L8
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z30innobase_create_background_thdPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	v7 = m.G0
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v13 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4))) = int32(0)
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(368))), 0, 4)))
	v22 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(368))), 0, 4))) = int32(0)
	v26 = F_my_thread_init(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = m.G1
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(368))), 0, 4)))
		v36 = F_my_malloc(m, int32(16552), int32(4120))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v36 != 0 {
				v46 = F__ZN3THDC2Eybb(m, v36, int64(0), int32(0))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v48 = int32(m.ExcTag)
					v49 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F_my_free(m, v36)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v48)
							m.ExcVals[0] = uint64(v49)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v61 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4))) = v20
					v65 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v36, int32(7172), 4))), uint32(v65))
					v68 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(372))), 0, 4))) = v11
					v72 = int32(0)
					v75 = base.AtomicRmwSub32(m, v72, int32(27397984), int32(1))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10348, 4))) = int32(128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7404, 4))) = int32(29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7396, 4))) = v33
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1688, 4))) = int32(8953159)
					v84 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10312, 8))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10308, 4))) = v72
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10192, 8))) = v84
					if v36 == v72 {
						v95 = F__current_thd(m)
						mBase = m.M
						v96 = v95
					} else {
						v96 = v36
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7168, 4))) = int32(0)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7164, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7164, 4))) = l0
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755692, 0, 4)))
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755700, 0, 4)))
					v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v36, v102)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						v107 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v107)
						return v36
					}
				}
			} else {
				v61 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(368))), 0, 4))) = v20
				v65 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v36, int32(7172), 4))), uint32(v65))
				v68 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(372))), 0, 4))) = v11
				v72 = int32(0)
				v75 = base.AtomicRmwSub32(m, v72, int32(27397984), int32(1))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10348, 4))) = int32(128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7404, 4))) = int32(29)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7396, 4))) = v33
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7160, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1688, 4))) = int32(8953159)
				v84 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10312, 8))) = v84
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10308, 4))) = v72
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10192, 8))) = v84
				if v36 == v72 {
					v95 = F__current_thd(m)
					mBase = m.M
					v96 = v95
				} else {
					v96 = v36
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7168, 4))) = int32(0)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7164, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 7164, 4))) = l0
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755692, 0, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755700, 0, 4)))
				v105 = m.T0[v104].(func(*base.Module, int32, int32) int32)(m, v36, v102)
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					v107 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v107)
					return v36
				}
			}
		}
	}
}
func F__Z31btr_page_get_split_rec_to_rightPK9btr_cur_tPPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	v3 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4)))
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(48))), 0, 2))))
	v16 = int32(8)
	v23 = v12 + (v15<<(uint(v16)%32)|int32(base.Ui32(v15)>>(uint(v16)%32)))&int32(65535)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v23 == v24 {
		v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(2))), 0, 2))))
		v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 42, 1))))
		if v29 < int32(0) {
			if v28&int32(65535) == int32(0) {
				v150 = v3
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				v39 = v37 - int32(1)
				v40 = int32(8)
				v50 = v39 & (v24 + (v28<<(uint(v40)%32)|int32(base.Ui32(v28&int32(65280))>>(uint(v40)%32)))&int32(65535))
				if base.Ui32(v50) < base.Ui32(int32(112)) {
					v150 = v3
				} else {
					v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(40))), 0, 2))))
					v56 = int32(8)
					v62 = (v55<<(uint(v56)%32) | int32(base.Ui32(v55)>>(uint(v56)%32))) & int32(65535)
					v63 = base.B2i32(base.Ui32(v62) < base.Ui32(v50))
					if base.Ui32(v62) < base.Ui32(v50) {
						v150 = v3
					} else {
						v65 = v50 + v12
						if base.Ui32(v62) < base.Ui32(v50) {
							v66 = int32(0)
						} else {
							v66 = v65
						}
						v68 = v12 + int32(112)
						if v66 == v68 {
							v150 = v3
						} else {
							v70 = int32(0)
							v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(2))), 0, 2))))
							if v73 == v70 {
								v93 = v70
							} else {
								v77 = int32(8)
								v85 = v39 & (v66 + (v73<<(uint(v77)%32)|int32(base.Ui32(v73)>>(uint(v77)%32)))&int32(65535))
								if base.Ui32(v85) < base.Ui32(int32(112)) {
									v93 = int32(0)
								} else {
									if base.Ui32(v85) <= base.Ui32(v62) {
										v91 = v85 + v12
									} else {
										v91 = int32(0)
									}
									v93 = v91
								}
							}
							if v93 != v68 {
								v96 = v93
							} else {
								v96 = int32(0)
							}
							v150 = v96
						}
					}
				}
			}
		} else {
			v97 = int32(8)
			v103 = v28<<(uint(v97)%32) | int32(base.Ui32(v28&int32(65280))>>(uint(v97)%32))
			if base.Ui32(v103&int32(65535)) < base.Ui32(int32(116)) {
				v150 = v3
			} else {
				if v28&int32(65535) == int32(29696) {
					v150 = v3
				} else {
					v112 = int32(65535)
					v113 = v103 & v112
					v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(40))), 0, 2))))
					v117 = int32(8)
					v123 = (v116<<(uint(v117)%32) | int32(base.Ui32(v116)>>(uint(v117)%32))) & v112
					if base.Ui32(v123) < base.Ui32(v113) {
						v150 = v3
					} else {
						v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v113-int32(2))), 0, 2))))
						v129 = int32(8)
						v135 = (v128<<(uint(v129)%32) | int32(base.Ui32(v128)>>(uint(v129)%32))) & int32(65535)
						if base.Ui32(v135) <= base.Ui32(v123) {
							v139 = v12 + v135
						} else {
							v139 = int32(0)
						}
						if base.Ui32(int32(116)) <= base.Ui32(v135) {
							v143 = v139
						} else {
							v143 = int32(0)
						}
						if v143 != v12+int32(116) {
							v148 = v143
						} else {
							v148 = int32(0)
						}
						v150 = v148
					}
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v150
	} else {
	}
	return base.B2i32(v24 == v23)
}
func F__Z31push_table_function_arg_contextP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v7 = m.G0
	v12 = l0 + int32(2792)
	goto L1
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	goto L8
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v18 == int32(0) {
		v12 = v16
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	if v17 != v18+int32(44) {
		v12 = v16
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L5
L8:
	;
	v26 = F_alloc_root(m, l1, int32(44))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v34 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 8))) = v34
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 1))) = uint8(v36)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = v34
	v40, v40__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, v36, v40, v40__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = int32(4229)
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8))) = v47
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v51
	base.Simd_p_fx0(m, v17, v26)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = v57
	v59 = F__ZN3LEX12push_contextEP23Name_resolution_context(m, l0, v26)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L14
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	return
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	return
}
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	if base.Ui32(int32(19)) < base.Ui32(l3) {
		v17 = l3 - int32(20)
		v18 = l1 + v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(24))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
		v31 = int32(8)
		v35 = int32(base.Ui32((v25^base.I32_rotr(v25, int32(16)))&int32(-16711936))>>(uint(v31)%32)) ^ base.I32_rotr(v25, v31)
		v36 = v35 + v17
		v40 = (v36 + int32(7)) & int32(-8)
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
		v44 = v40 + v43
		if base.Ui32(v24) < base.Ui32(v44) {
			v47 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v36)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 == int32(0) {
					v67 = int32(0)
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(36))), 0, 4)))
					v57 = v47
					v58 = v55
					v59 = v55 + v40
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4))) = v59
					v67 = v57 + v58
				}
				if v17 != 0 {
					base.MemoryCopy(m, v67, l1, v17)
				} else {
				}
				v70 = int64(56)
				v72 = int64(65280)
				v74 = int64(40)
				v77 = int64(16711680)
				v79 = int64(24)
				v81 = int64(4278190080)
				v83 = int64(8)
				v110 = int32(8)
				v115 = F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m, v17+v67, v35, l2, v20<<(uint(v70)%64)|v20&v72<<(uint(v74)%64)|(v20&v77<<(uint(v79)%64)|v20&v81<<(uint(v83)%64))|(int64(base.Ui64(v20)>>(uint(v83)%64))&v81|int64(base.Ui64(v20)>>(uint(v79)%64))&v77|(int64(base.Ui64(v20)>>(uint(v74)%64))&v72|int64(base.Ui64(v20)>>(uint(v70)%64)))), int32(base.Ui32((v19^base.I32_rotr(v19, int32(16)))&int32(-16711936))>>(uint(v110)%32))^base.I32_rotr(v19, v110))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v115 + v17
					return v67
				}
			}
		} else {
			v57 = v21
			v58 = v43
			v59 = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4))) = v59
			v67 = v57 + v58
			if v17 != 0 {
				base.MemoryCopy(m, v67, l1, v17)
			} else {
			}
			v70 = int64(56)
			v72 = int64(65280)
			v74 = int64(40)
			v77 = int64(16711680)
			v79 = int64(24)
			v81 = int64(4278190080)
			v83 = int64(8)
			v110 = int32(8)
			v115 = F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m, v17+v67, v35, l2, v20<<(uint(v70)%64)|v20&v72<<(uint(v74)%64)|(v20&v77<<(uint(v79)%64)|v20&v81<<(uint(v83)%64))|(int64(base.Ui64(v20)>>(uint(v83)%64))&v81|int64(base.Ui64(v20)>>(uint(v79)%64))&v77|(int64(base.Ui64(v20)>>(uint(v74)%64))&v72|int64(base.Ui64(v20)>>(uint(v70)%64)))), int32(base.Ui32((v19^base.I32_rotr(v19, int32(16)))&int32(-16711936))>>(uint(v110)%32))^base.I32_rotr(v19, v110))
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v115 + v17
				return v67
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771125), int32(8703158), int32(6743))
		mBase = m.M
		v124 = m.ExcPending
		if v124 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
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
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v257 int32
	_ = v257
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v575 int64
	_ = v575
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v666 int64
	_ = v666
	var v668 int64
	_ = v668
	var v671 int64
	_ = v671
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int64
	_ = v736
	var v738 int64
	_ = v738
	var v741 int64
	_ = v741
	v18 = m.G0
	v20 = v18 - int32(512)
	m.G0 = v20
	v24 = base.AtomicLoad32_8u(m, int32(18673664), int32(0))
	if v24 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(512)
	return
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v29 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v27, int32(216), 4)))))
	if v29 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v32 != v29 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, v27, int32(0), v20)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v38 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v27, int32(208), 4)))))
	v40 = v38 & int32(2147483647)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 168, 4)))
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
	if v44 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	return
L8:
	;
	goto L1
L9:
	;
	goto L15
L10:
	;
	v47 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v41, v29, v40)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L7
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v50 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v41, v49, v40)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	v52 = v47
	goto L9
L14:
	;
	v52 = v50
	goto L9
L15:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4))))
	v56 = base.I64_rem_u_s(v53, v55)
	v59 = base.I32_wrap_i64(v56) << (uint(int32(7)) % 32)
	v61 = v59 + int32(18673728)
	goto L21
L16:
	;
	if v82 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	goto L16
L19:
	;
	v82 = v80
	goto L18
L20:
	;
	v80 = int32(10)
	goto L19
L21:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	switch v68&int32(2147483647) - int32(2147483646) {
	case 0:
		v80 = int32(6)
		goto L19
	case 1:
		goto L20
	default:
		goto L23
	}
L22:
	;
	v82 = int32(0)
	goto L18
L23:
	;
	v76 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v68, v68+int32(1))
	if v76 != v68 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v61)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L7
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v89 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v27, int32(216), 4)))))
	if v89 != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	goto L27
L29:
	;
	v728 = int32(0)
	v729 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v729&int32(256) == v728 {
		goto L1
	} else {
		goto L196
	}
L30:
	;
	goto L180
L31:
	;
	if v641 != 0 {
		goto L29
	} else {
		goto L177
	}
L32:
	;
	if v440 != 0 {
		goto L139
	} else {
		goto L140
	}
L33:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v93 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(32), 4)))))
	v94 = base.I32_rem_u_s(v52, v93)
	v95 = int32(2)
	v99 = base.I32_div_u_s(v94, int32(15))
	v104 = v91 + v94<<(uint(v95)%32) + v99<<(uint(v95)%32) + int32(4)
	v106 = v104 & int32(-64)
	v107 = int32(0)
	v110 = base.AtomicRmwCmpxchg32(m, v106, v107, v107, int32(-2147483648))
	if v110 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	goto L123
L36:
	;
	if v432 != int32(-1) {
		v641 = v432
		goto L31
	} else {
		goto L115
	}
L37:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v106)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L7
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v113 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L39
L41:
	;
	v432 = v400
	goto L36
L42:
	;
	if base.Ui32(int32(-3)) < base.Ui32(v282-int32(1)) {
		v400 = v282
		goto L41
	} else {
		goto L113
	}
L43:
	;
	v354 = base.AtomicRmwSub32(m, v106, int32(0), int32(-2147483648))
	goto L97
L44:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	if v41 != v116 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v119 = v113
	goto L48
L46:
	;
	v143 = v113
	v148 = v104
	goto L47
L47:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v159
	goto L52
L48:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v135 == int32(0) {
		goto L43
	} else {
		goto L50
	}
L49:
	;
	v143 = v135
	v148 = v119 + int32(4)
	goto L47
L50:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	if v138 != v41 {
		v119 = v135
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v163 = v59 + int32(18673768)
	v164 = F___pthread_mutex_lock(m, v163)
	mBase = m.M
	goto L53
L53:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4)))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 10, 2))))
	v173 = v169 + v170 - int32(12)
	if v143 == v173 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v282 == int32(-1) {
		goto L78
	} else {
		goto L79
	}
L56:
	;
	v275 = F__ZN7btr_sea9partition26cleanup_after_erase_finishEv(m, v61)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L7
	} else {
		goto L77
	}
L57:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v178 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(32), 4)))))
	v179 = base.I32_rem_u_s(v176, v178)
	v180 = int32(2)
	v184 = base.I32_div_u_s(v179, int32(15))
	v189 = v175 + v179<<(uint(v180)%32) + v184<<(uint(v180)%32) + int32(4)
	v191 = v189 & int32(-64)
	if v191 == v106 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = v248
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v143
	if v198 == int32(0) {
		goto L56
	} else {
		goto L76
	}
L59:
	;
	goto L73
L60:
	;
	v214 = v189
	goto L65
L61:
	;
	v198 = int32(0)
	goto L60
L62:
	;
	goto L63
L63:
	;
	v194 = int32(0)
	v197 = base.AtomicRmwCmpxchg32(m, v191, v194, v194, int32(-2147483648))
	if v197 != 0 {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v198 = v191
	goto L60
L65:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	if v216 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v216 != 0 {
		goto L58
	} else {
		goto L71
	}
L67:
	;
	if v216 != v173 {
		v214 = v216 + int32(4)
		goto L65
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	goto L66
L70:
	;
	goto L69
L71:
	;
	if v198 == int32(0) {
		goto L59
	} else {
		goto L72
	}
L72:
	;
	v225 = base.AtomicRmwSub32(m, v198, int32(0), int32(-2147483648))
	goto L59
L73:
	;
	v244 = F___pthread_mutex_unlock(m, v163)
	mBase = m.M
	v282 = int32(-1)
	goto L55
L76:
	;
	v257 = base.AtomicRmwSub32(m, v198, int32(0), int32(-2147483648))
	goto L56
L77:
	;
	v282 = v275
	goto L55
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v143
	goto L80
L79:
	;
	goto L80
L80:
	;
	v299 = base.AtomicRmwSub32(m, v106, int32(0), int32(-2147483648))
	goto L81
L81:
	;
	goto L85
L84:
	;
	goto L42
L85:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v311 = int32(1)
	v315 = v310 & int32(2147483647)
	if v315 != v311 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v322 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	v318 = v310 - v311
	goto L89
L88:
	;
	v318 = int32(0)
	goto L89
L89:
	;
	if v315 != int32(2147483647) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v322 = v318
	goto L92
L91:
	;
	v322 = int32(0)
	goto L92
L92:
	;
	v324 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v310, v322)
	if v324 != v310 {
		goto L85
	} else {
		goto L93
	}
L93:
	;
	goto L86
L94:
	;
	goto L84
L95:
	;
	v326 = int32(0)
	if base.B2i32(v309 == v326)&base.B2i32(v326 <= v310) != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v315)
	mBase = m.M
	goto L94
L97:
	;
	goto L101
L100:
	;
	v400 = int32(1)
	goto L41
L101:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v367 = int32(1)
	v371 = v366 & int32(2147483647)
	if v371 != v367 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v378 != 0 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v374 = v366 - v367
	goto L105
L104:
	;
	v374 = int32(0)
	goto L105
L105:
	;
	if v371 != int32(2147483647) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v378 = v374
	goto L108
L107:
	;
	v378 = int32(0)
	goto L108
L108:
	;
	v380 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v366, v378)
	if v380 != v366 {
		goto L101
	} else {
		goto L109
	}
L109:
	;
	goto L102
L110:
	;
	goto L100
L111:
	;
	v382 = int32(0)
	if base.B2i32(v365 == v382)&base.B2i32(v382 <= v366) != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v371)
	mBase = m.M
	goto L110
L113:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v282)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L7
	} else {
		goto L114
	}
L114:
	;
	v432 = int32(0)
	goto L36
L115:
	;
	goto L116
L116:
	;
	v436 = int32(0)
	v440 = base.AtomicRmwCmpxchg32(m, v61, v436, v436, int32(2147483647))
	goto L120
L119:
	;
	goto L32
L120:
	;
	goto L122
L122:
	;
	goto L119
L123:
	;
	goto L127
L126:
	;
	goto L1
L127:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v456 = int32(1)
	v460 = v455 & int32(2147483647)
	if v460 != v456 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v467 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v463 = v455 - v456
	goto L131
L130:
	;
	v463 = int32(0)
	goto L131
L131:
	;
	if v460 != int32(2147483647) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v467 = v463
	goto L134
L133:
	;
	v467 = int32(0)
	goto L134
L134:
	;
	v469 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v455, v467)
	if v469 != v455 {
		goto L127
	} else {
		goto L135
	}
L135:
	;
	goto L128
L136:
	;
	goto L126
L137:
	;
	v471 = int32(0)
	if base.B2i32(v454 == v471)&base.B2i32(v471 <= v455) != 0 {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v460)
	mBase = m.M
	goto L136
L139:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v61)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L7
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v484 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(32), 4)))))
	v485 = base.I32_rem_u_s(v52, v484)
	v486 = int32(2)
	v490 = base.I32_div_u_s(v485, int32(15))
	v495 = v482 + v485<<(uint(v486)%32) + v490<<(uint(v486)%32) + int32(4)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	if v496 == int32(0) {
		goto L30
	} else {
		goto L143
	}
L142:
	;
	goto L141
L143:
	;
	v500 = v495
	goto L144
L144:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	v519 = v517 + int32(4)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4)))
	if v520 != v41 {
		v500 = v519
		goto L144
	} else {
		goto L146
	}
L145:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4))) = v522
	goto L147
L146:
	;
	goto L145
L147:
	;
	v526 = F___pthread_mutex_lock(m, v59+int32(18673768))
	mBase = m.M
	goto L148
L148:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 168, 4)))
	v532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 10, 2))))
	v535 = v531 + v532 - int32(12)
	if v535 != v517 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	v540 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v61, int32(32), 4)))))
	v541 = base.I32_rem_u_s(v538, v540)
	v542 = int32(2)
	v546 = base.I32_div_u_s(v541, int32(15))
	v552 = v537 + v541<<(uint(v542)%32) + v546<<(uint(v542)%32) + int32(4)
	goto L153
L151:
	;
	goto L152
L152:
	;
	v595 = F__ZN7btr_sea9partition26cleanup_after_erase_finishEv(m, v61)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L7
	} else {
		goto L156
	}
L153:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	if v569 != v535 {
		v552 = v569 + int32(4)
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4))) = v573
	v575 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 8))) = v575
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))) = v517
	goto L152
L155:
	;
	goto L154
L156:
	;
	goto L157
L157:
	;
	goto L161
L158:
	;
	if base.Ui32(v595-int32(1)) <= base.Ui32(int32(-3)) {
		goto L173
	} else {
		goto L174
	}
L160:
	;
	goto L158
L161:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v608 = int32(1)
	v612 = v607 & int32(2147483647)
	if v612 != v608 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	if v619 != 0 {
		goto L170
	} else {
		goto L171
	}
L163:
	;
	v615 = v607 - v608
	goto L165
L164:
	;
	v615 = int32(0)
	goto L165
L165:
	;
	if v612 != int32(2147483647) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v619 = v615
	goto L168
L167:
	;
	v619 = int32(0)
	goto L168
L168:
	;
	v621 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v607, v619)
	if v621 != v607 {
		goto L161
	} else {
		goto L169
	}
L169:
	;
	goto L162
L170:
	;
	goto L160
L171:
	;
	v623 = int32(0)
	if base.B2i32(v606 == v623)&base.B2i32(v623 <= v607) != 0 {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v612)
	mBase = m.M
	goto L170
L173:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v595)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L7
	} else {
		goto L176
	}
L174:
	;
	v639 = v595
	goto L175
L175:
	;
	v641 = v639
	goto L31
L176:
	;
	v639 = int32(0)
	goto L175
L177:
	;
	v658 = int32(0)
	v659 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v659&int32(128) == v658 {
		goto L1
	} else {
		goto L178
	}
L178:
	;
	v664 = int32(27566696)
	v666 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566696, 0, 8)))
	v668 = v666 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566696, 0, 8))) = v668
	v671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566704, 0, 8)))
	if v666 < v671 {
		goto L1
	} else {
		goto L179
	}
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566704, 0, 8))) = v668
	goto L1
L180:
	;
	goto L184
L181:
	;
	goto L29
L183:
	;
	goto L181
L184:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v686 = int32(1)
	v690 = v685 & int32(2147483647)
	if v690 != v686 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	if v697 != 0 {
		goto L193
	} else {
		goto L194
	}
L186:
	;
	v693 = v685 - v686
	goto L188
L187:
	;
	v693 = int32(0)
	goto L188
L188:
	;
	if v690 != int32(2147483647) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v697 = v693
	goto L191
L190:
	;
	v697 = int32(0)
	goto L191
L191:
	;
	v699 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v685, v697)
	if v699 != v685 {
		goto L184
	} else {
		goto L192
	}
L192:
	;
	goto L185
L193:
	;
	goto L183
L194:
	;
	v701 = int32(0)
	if base.B2i32(v684 == v701)&base.B2i32(v701 <= v685) != 0 {
		goto L193
	} else {
		goto L195
	}
L195:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v690)
	mBase = m.M
	goto L193
L196:
	;
	v734 = int32(27566792)
	v736 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566792, 0, 8)))
	v738 = v736 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566792, 0, 8))) = v738
	v741 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566800, 0, 8)))
	if v736 < v741 {
		goto L1
	} else {
		goto L197
	}
L197:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566800, 0, 8))) = v738
	goto L1
}
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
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
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v15 + int32(4)
	v25 = int32(1)
	v27 = F__Z19check_stack_overrunP3THDlPh(m, l0, int32(16000))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v185
L2:
	;
	return int32(0)
L3:
	;
	if v27 != 0 {
		v185 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v31 = F_json_scan_next(m, l2)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	F__Z26add_schema_interdependenceP3THDP4ListI19Json_schema_keywordES4_(m, l0, v15+int32(4), l3)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L2
	} else {
		goto L46
	}
L6:
	;
	if v31 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	goto L8
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v45 < v17 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L5
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v47 != int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v153 = F_json_scan_next(m, l2)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L2
	} else {
		goto L44
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L13
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v64 = F_json_read_keyname_chr(m, l2)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L15
	}
L14:
	;
	v68 = F_json_read_value(m, l2)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L2
	} else {
		goto L17
	}
L15:
	;
	if v64 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	if v68 != 0 {
		v185 = v25
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v72 = F_my_hash_search(m, int32(27466464), v50, v63-v50)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	if v72 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v75 = v72
	goto L22
L21:
	;
	v75 = int32(18560448)
	goto L22
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v75
	if l4 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v77, l0, l1, l2, v50, v63, l4)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L2
	} else {
		goto L34
	}
L25:
	;
	goto L26
L26:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = F_alloc_root(m, v82, int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v84 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L2
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(0)
	goto L24
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(18586424)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v84
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v105 + int32(1)
	goto L24
L34:
	;
	if v112 != 0 {
		v185 = v25
		goto L1
	} else {
		goto L35
	}
L35:
	;
	goto L36
L36:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = F_alloc_root(m, v114, int32(8))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v116 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L2
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = int32(0)
	goto L11
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(18586424)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v116
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v137 + int32(1)
	goto L11
L44:
	;
	if v153 == int32(0) {
		goto L8
	} else {
		goto L45
	}
L45:
	;
	goto L9
L46:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v185 = base.B2i32(v173 != int32(0))
	goto L1
}
func F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v63 int32
	_ = v63
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v78 int32
	_ = v78
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v97 int32
	_ = v97
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v110 int32
	_ = v110
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v196 int32
	_ = v196
	var v201 int64
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v213 int64
	_ = v213
	var v215 int32
	_ = v215
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v232 int64
	_ = v232
	var v239 int32
	_ = v239
	var v241 int64
	_ = v241
	var v246 int64
	_ = v246
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v275, v275__h uint64
	_, _ = v275, v275__h
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v281, v281__h uint64
	_, _ = v281, v281__h
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v284 int32
	_ = v284
	var v289, v289__h uint64
	_, _ = v289, v289__h
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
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
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v681 int64
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1147 int32
	_ = v1147
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1247 int32
	_ = v1247
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1451 int64
	_ = v1451
	var v1453 int64
	_ = v1453
	var v1456 int64
	_ = v1456
	var v1457 int64
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1460 int64
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1490 int32
	_ = v1490
	var v1496 int32
	_ = v1496
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1511 int32
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1524 int32
	_ = v1524
	var v1534 int32
	_ = v1534
	var v1535 int64
	_ = v1535
	var v1538 int64
	_ = v1538
	var v1541 int64
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1558 int32
	_ = v1558
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1579 int32
	_ = v1579
	var v1581 int64
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1587 int64
	_ = v1587
	var v1589 int64
	_ = v1589
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1613 int32
	_ = v1613
	var v1617 int32
	_ = v1617
	var v1621 int32
	_ = v1621
	var v1625 int32
	_ = v1625
	var v1627 int32
	_ = v1627
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1660 int32
	_ = v1660
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1695 int32
	_ = v1695
	var v1699 int32
	_ = v1699
	var v1703 int32
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1712 int32
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1730 int32
	_ = v1730
	var v1734 int32
	_ = v1734
	var v1738 int32
	_ = v1738
	var v1742 int32
	_ = v1742
	var v1744 int32
	_ = v1744
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1769 int32
	_ = v1769
	var v1773 int32
	_ = v1773
	var v1777 int32
	_ = v1777
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1803 int32
	_ = v1803
	var v1804 int32
	_ = v1804
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1816 int32
	_ = v1816
	var v1820 int32
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1847 int32
	_ = v1847
	var v1851 int32
	_ = v1851
	var v1855 int32
	_ = v1855
	var v1859 int32
	_ = v1859
	var v1861 int32
	_ = v1861
	var v1864 int64
	_ = v1864
	var v1866 int64
	_ = v1866
	var v1871 int32
	_ = v1871
	var v1874 int64
	_ = v1874
	var v1879 int32
	_ = v1879
	var v1884 int32
	_ = v1884
	var v1891 int64
	_ = v1891
	var v1905 int32
	_ = v1905
	var v1906 int64
	_ = v1906
	var v1914 int32
	_ = v1914
	var v1922 int32
	_ = v1922
	var v1924 int32
	_ = v1924
	var v1925 int64
	_ = v1925
	var v1927 int64
	_ = v1927
	var v1931 int32
	_ = v1931
	var v1935 int32
	_ = v1935
	var v1937 int32
	_ = v1937
	var v1943 int32
	_ = v1943
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1954 int32
	_ = v1954
	var v1957 int32
	_ = v1957
	var v1958 int64
	_ = v1958
	var v1961 int64
	_ = v1961
	var v1967 int32
	_ = v1967
	var v1968 int64
	_ = v1968
	var v1969 int64
	_ = v1969
	var v1970 int64
	_ = v1970
	var v1973 int64
	_ = v1973
	var v1975 int64
	_ = v1975
	var v1985 int32
	_ = v1985
	v4 = int32(0)
	v7, v7__h = 0x0, 0x0
	if l0 < int32(196) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	switch l1 - int32(1) {
	case 0:
		goto L171
	case 1:
		goto L170
	case 2:
		goto L168
	default:
		goto L167
	case 4:
		goto L169
	}
L2:
	;
	v1891 = v1538&int64(8589934591) + v1535 - v1541
	goto L1
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8767355), int32(8703740), int32(1262))
	mBase = m.M
	v1884 = m.ExcPending
	if v1884 != 0 {
		goto L76
	} else {
		goto L166
	}
L4:
	;
	v18 = l0 * int32(24)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 18634748, 1))))
	if v19&int32(2) == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8739486), int32(8703740), int32(1062))
	mBase = m.M
	v1879 = m.ExcPending
	if v1879 != 0 {
		goto L76
	} else {
		goto L165
	}
L7:
	;
	switch l0 - int32(4) {
	case 0:
		goto L11
	case 1:
		goto L10
	default:
		goto L9
	case 11:
		goto L37
	case 12:
		goto L36
	case 13:
		goto L35
	case 14:
		goto L33
	case 15:
		goto L34
	case 17, 24:
		goto L61
	case 18:
		goto L67
	case 19:
		goto L66
	case 20:
		goto L65
	case 21:
		goto L64
	case 22:
		goto L63
	case 23:
		goto L62
	case 25:
		goto L60
	case 26:
		goto L59
	case 27:
		goto L58
	case 28:
		goto L57
	case 29:
		goto L56
	case 30:
		goto L55
	case 31:
		goto L54
	case 32:
		goto L53
	case 33:
		goto L50
	case 34:
		goto L49
	case 35:
		goto L48
	case 67:
		goto L52
	case 68:
		goto L51
	case 102:
		goto L47
	case 103:
		goto L46
	case 104:
		goto L45
	case 107:
		goto L44
	case 115:
		goto L32
	case 116:
		goto L29
	case 117:
		goto L28
	case 118:
		goto L31
	case 124:
		goto L30
	case 128:
		goto L23
	case 129:
		goto L25
	case 130:
		goto L20
	case 131:
		goto L24
	case 132:
		goto L22
	case 133:
		goto L21
	case 134:
		goto L19
	case 135:
		goto L43
	case 136:
		goto L42
	case 137:
		goto L41
	case 143:
		goto L18
	case 144:
		goto L17
	case 145:
		goto L16
	case 146:
		goto L15
	case 147:
		goto L14
	case 148:
		goto L13
	case 149:
		goto L12
	case 151:
		goto L8
	case 158:
		goto L68
	case 159:
		goto L69
	case 167:
		goto L27
	case 170:
		goto L26
	case 177:
		goto L40
	case 178:
		goto L39
	case 179:
		goto L38
	}
L8:
	;
	v1874 = base.AtomicLoad64_32u(m, int32(18742496), int32(0))
	v1891 = v1874
	goto L1
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8703740), int32(1559))
	mBase = m.M
	v1871 = m.ExcPending
	if v1871 != 0 {
		goto L76
	} else {
		goto L164
	}
L10:
	;
	v1866 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27587772, 0, 4))))
	v1891 = v1866
	goto L1
L11:
	;
	v1864 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27587768, 0, 4))))
	v1891 = v1864
	goto L1
L12:
	;
	v1829 = int32(-8192)
	v1830 = v4
	goto L161
L13:
	;
	v1790 = int32(-8192)
	v1791 = v4
	goto L158
L14:
	;
	v1751 = int32(-8192)
	v1752 = v4
	goto L155
L15:
	;
	v1712 = int32(-8192)
	v1713 = v4
	goto L152
L16:
	;
	v1673 = int32(-8192)
	v1674 = v4
	goto L149
L17:
	;
	v1634 = int32(-8192)
	v1635 = v4
	goto L146
L18:
	;
	v1595 = int32(-8192)
	v1596 = v4
	goto L143
L19:
	;
	v1589 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746424, 0, 8)))
	v1891 = v1589
	goto L1
L20:
	;
	v1587 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v1891 = v1587
	goto L1
L21:
	;
	v1579 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v1581 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v1582 = m.ExcPending
	if v1582 != 0 {
		goto L76
	} else {
		goto L142
	}
L22:
	;
	goto L98
L23:
	;
	v1460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746205, 0, 1))))
	v1891 = v1460
	goto L1
L24:
	;
	v1457 = F__Z11log_get_lsnv(m)
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		goto L76
	} else {
		goto L97
	}
L25:
	;
	v1456 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	v1891 = v1456
	goto L1
L26:
	;
	v1453 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18743232, 0, 4))))
	v1891 = v1453
	goto L1
L27:
	;
	v1451 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18741632, 0, 4))))
	v1891 = v1451
	goto L1
L28:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672912, 0, 4)))
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672784, 0, 4)))
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672656, 0, 4)))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672528, 0, 4)))
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672400, 0, 4)))
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672272, 0, 4)))
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672144, 0, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672016, 0, 4)))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671888, 0, 4)))
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671760, 0, 4)))
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671632, 0, 4)))
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671504, 0, 4)))
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671376, 0, 4)))
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671248, 0, 4)))
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671120, 0, 4)))
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670992, 0, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670864, 0, 4)))
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670736, 0, 4)))
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670608, 0, 4)))
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670480, 0, 4)))
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670352, 0, 4)))
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670224, 0, 4)))
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670096, 0, 4)))
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669968, 0, 4)))
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669840, 0, 4)))
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669712, 0, 4)))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669584, 0, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669456, 0, 4)))
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669328, 0, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669200, 0, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669072, 0, 4)))
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668944, 0, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668816, 0, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668688, 0, 4)))
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668560, 0, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668432, 0, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668304, 0, 4)))
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668176, 0, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668048, 0, 4)))
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667920, 0, 4)))
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667792, 0, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667664, 0, 4)))
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667536, 0, 4)))
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667408, 0, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667280, 0, 4)))
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667152, 0, 4)))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667024, 0, 4)))
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666896, 0, 4)))
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666768, 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666640, 0, 4)))
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666512, 0, 4)))
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666384, 0, 4)))
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666256, 0, 4)))
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666128, 0, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666000, 0, 4)))
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665872, 0, 4)))
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665744, 0, 4)))
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665616, 0, 4)))
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665488, 0, 4)))
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665360, 0, 4)))
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665232, 0, 4)))
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665104, 0, 4)))
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664976, 0, 4)))
	v1193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664848, 0, 4)))
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664720, 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664592, 0, 4)))
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664464, 0, 4)))
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664336, 0, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664208, 0, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664080, 0, 4)))
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663952, 0, 4)))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663824, 0, 4)))
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663696, 0, 4)))
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663568, 0, 4)))
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663440, 0, 4)))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663312, 0, 4)))
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663184, 0, 4)))
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663056, 0, 4)))
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662928, 0, 4)))
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662800, 0, 4)))
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662672, 0, 4)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662544, 0, 4)))
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662416, 0, 4)))
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662288, 0, 4)))
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662160, 0, 4)))
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662032, 0, 4)))
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661904, 0, 4)))
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661776, 0, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661648, 0, 4)))
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661520, 0, 4)))
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661392, 0, 4)))
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661264, 0, 4)))
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661136, 0, 4)))
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661008, 0, 4)))
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660880, 0, 4)))
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660752, 0, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660624, 0, 4)))
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660496, 0, 4)))
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660368, 0, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660240, 0, 4)))
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660112, 0, 4)))
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659984, 0, 4)))
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659856, 0, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659728, 0, 4)))
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659600, 0, 4)))
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659472, 0, 4)))
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659344, 0, 4)))
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659216, 0, 4)))
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659088, 0, 4)))
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658960, 0, 4)))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658832, 0, 4)))
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658704, 0, 4)))
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658576, 0, 4)))
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658448, 0, 4)))
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658320, 0, 4)))
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658192, 0, 4)))
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658064, 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657936, 0, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657808, 0, 4)))
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657680, 0, 4)))
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657552, 0, 4)))
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657424, 0, 4)))
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657296, 0, 4)))
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657168, 0, 4)))
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657040, 0, 4)))
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656912, 0, 4)))
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656784, 0, 4)))
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656656, 0, 4)))
	v1891 = base.I64_extend_i32_u(v1067 + (v1069 + (v1071 + (v1073 + (v1075 + (v1077 + (v1079 + (v1081 + (v1083 + (v1085 + (v1087 + (v1089 + (v1091 + (v1093 + (v1095 + (v1097 + (v1099 + (v1101 + (v1103 + (v1105 + (v1107 + (v1109 + (v1111 + (v1113 + (v1115 + (v1117 + (v1119 + (v1121 + (v1123 + (v1125 + (v1127 + (v1129 + (v1131 + (v1133 + (v1135 + (v1137 + (v1139 + (v1141 + (v1143 + (v1145 + (v1147 + (v1149 + (v1151 + (v1153 + (v1155 + (v1157 + (v1159 + (v1161 + (v1163 + (v1165 + (v1167 + (v1169 + (v1171 + (v1173 + (v1175 + (v1177 + (v1179 + (v1181 + (v1183 + (v1185 + (v1187 + (v1189 + (v1191 + (v1193 + (v1195 + (v1197 + (v1199 + (v1201 + (v1203 + (v1205 + (v1207 + (v1209 + (v1211 + (v1213 + (v1215 + (v1217 + (v1219 + (v1221 + (v1223 + (v1225 + (v1227 + (v1229 + (v1231 + (v1233 + (v1235 + (v1237 + (v1239 + (v1241 + (v1243 + (v1245 + (v1247 + (v1249 + (v1251 + (v1253 + (v1255 + (v1257 + (v1259 + (v1261 + (v1263 + (v1265 + (v1267 + (v1269 + (v1271 + (v1273 + (v1275 + (v1277 + (v1279 + (v1281 + (v1283 + (v1285 + (v1287 + (v1289 + (v1291 + (v1293 + (v1295 + (v1297 + (v1299 + (v1301 + (v1303 + (v1305 + (v1307 + (v1309 + (v1311 + (v1313 + (v1315 + (v1317 + (v1319 + v1321)))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))
	goto L1
L29:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672896, 0, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672768, 0, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672640, 0, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672512, 0, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672384, 0, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672256, 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672128, 0, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672000, 0, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671872, 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671744, 0, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671616, 0, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671488, 0, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671360, 0, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671232, 0, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671104, 0, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670976, 0, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670848, 0, 4)))
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670720, 0, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670592, 0, 4)))
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670464, 0, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670336, 0, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670208, 0, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670080, 0, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669952, 0, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669824, 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669696, 0, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669568, 0, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669440, 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669312, 0, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669184, 0, 4)))
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669056, 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668928, 0, 4)))
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668800, 0, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668672, 0, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668544, 0, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668416, 0, 4)))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668288, 0, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668160, 0, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668032, 0, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667904, 0, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667776, 0, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667648, 0, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667520, 0, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667392, 0, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667264, 0, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667136, 0, 4)))
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667008, 0, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666880, 0, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666752, 0, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666624, 0, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666496, 0, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666368, 0, 4)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666240, 0, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666112, 0, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665984, 0, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665856, 0, 4)))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665728, 0, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665600, 0, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665472, 0, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665344, 0, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665216, 0, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665088, 0, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664960, 0, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664832, 0, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664704, 0, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664576, 0, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664448, 0, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664320, 0, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664192, 0, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664064, 0, 4)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663936, 0, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663808, 0, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663680, 0, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663552, 0, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663424, 0, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663296, 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663168, 0, 4)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663040, 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662912, 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662784, 0, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662656, 0, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662528, 0, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662400, 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662272, 0, 4)))
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662144, 0, 4)))
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662016, 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661888, 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661760, 0, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661632, 0, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661504, 0, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661376, 0, 4)))
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661248, 0, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661120, 0, 4)))
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660992, 0, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660864, 0, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660736, 0, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660608, 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660480, 0, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660352, 0, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660224, 0, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660096, 0, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659968, 0, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659840, 0, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659712, 0, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659584, 0, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659456, 0, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659328, 0, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659200, 0, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659072, 0, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658944, 0, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658816, 0, 4)))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658688, 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658560, 0, 4)))
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658432, 0, 4)))
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658304, 0, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658176, 0, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658048, 0, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657920, 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657792, 0, 4)))
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657664, 0, 4)))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657536, 0, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657408, 0, 4)))
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657280, 0, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657152, 0, 4)))
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657024, 0, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656896, 0, 4)))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656768, 0, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656640, 0, 4)))
	v1891 = base.I64_extend_i32_u(v683 + (v685 + (v687 + (v689 + (v691 + (v693 + (v695 + (v697 + (v699 + (v701 + (v703 + (v705 + (v707 + (v709 + (v711 + (v713 + (v715 + (v717 + (v719 + (v721 + (v723 + (v725 + (v727 + (v729 + (v731 + (v733 + (v735 + (v737 + (v739 + (v741 + (v743 + (v745 + (v747 + (v749 + (v751 + (v753 + (v755 + (v757 + (v759 + (v761 + (v763 + (v765 + (v767 + (v769 + (v771 + (v773 + (v775 + (v777 + (v779 + (v781 + (v783 + (v785 + (v787 + (v789 + (v791 + (v793 + (v795 + (v797 + (v799 + (v801 + (v803 + (v805 + (v807 + (v809 + (v811 + (v813 + (v815 + (v817 + (v819 + (v821 + (v823 + (v825 + (v827 + (v829 + (v831 + (v833 + (v835 + (v837 + (v839 + (v841 + (v843 + (v845 + (v847 + (v849 + (v851 + (v853 + (v855 + (v857 + (v859 + (v861 + (v863 + (v865 + (v867 + (v869 + (v871 + (v873 + (v875 + (v877 + (v879 + (v881 + (v883 + (v885 + (v887 + (v889 + (v891 + (v893 + (v895 + (v897 + (v899 + (v901 + (v903 + (v905 + (v907 + (v909 + (v911 + (v913 + (v915 + (v917 + (v919 + (v921 + (v923 + (v925 + (v927 + (v929 + (v931 + (v933 + (v935 + v937)))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))
	goto L1
L30:
	;
	v681 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27586964, 0, 4))))
	v1891 = v681
	goto L1
L31:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672892, 0, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672764, 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672636, 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672508, 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672380, 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672252, 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18672124, 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671996, 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671868, 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671740, 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671612, 0, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671484, 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671356, 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671228, 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18671100, 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670972, 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670844, 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670716, 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670588, 0, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670460, 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670332, 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670204, 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18670076, 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669948, 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669820, 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669692, 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669564, 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669436, 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669308, 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669180, 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18669052, 0, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668924, 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668796, 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668668, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668540, 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668412, 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668284, 0, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668156, 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18668028, 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667900, 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667772, 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667644, 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667516, 0, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667388, 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667260, 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667132, 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18667004, 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666876, 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666748, 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666620, 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666492, 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666364, 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666236, 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18666108, 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665980, 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665852, 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665724, 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665596, 0, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665468, 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665340, 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665212, 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18665084, 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664956, 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664828, 0, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664700, 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664572, 0, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664444, 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664316, 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664188, 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18664060, 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663932, 0, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663804, 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663676, 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663548, 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663420, 0, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663292, 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663164, 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18663036, 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662908, 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662780, 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662652, 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662524, 0, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662396, 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662268, 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662140, 0, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18662012, 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661884, 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661756, 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661628, 0, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661500, 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661372, 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661244, 0, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18661116, 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660988, 0, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660860, 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660732, 0, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660604, 0, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660476, 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660348, 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660220, 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18660092, 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659964, 0, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659836, 0, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659708, 0, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659580, 0, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659452, 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659324, 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659196, 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18659068, 0, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658940, 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658812, 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658684, 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658556, 0, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658428, 0, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658300, 0, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658172, 0, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18658044, 0, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657916, 0, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657788, 0, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657660, 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657532, 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657404, 0, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657276, 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657148, 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18657020, 0, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656892, 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656764, 0, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656636, 0, 4)))
	v1891 = base.I64_extend_i32_u(v297 + (v299 + (v301 + (v303 + (v305 + (v307 + (v309 + (v311 + (v313 + (v315 + (v317 + (v319 + (v321 + (v323 + (v325 + (v327 + (v329 + (v331 + (v333 + (v335 + (v337 + (v339 + (v341 + (v343 + (v345 + (v347 + (v349 + (v351 + (v353 + (v355 + (v357 + (v359 + (v361 + (v363 + (v365 + (v367 + (v369 + (v371 + (v373 + (v375 + (v377 + (v379 + (v381 + (v383 + (v385 + (v387 + (v389 + (v391 + (v393 + (v395 + (v397 + (v399 + (v401 + (v403 + (v405 + (v407 + (v409 + (v411 + (v413 + (v415 + (v417 + (v419 + (v421 + (v423 + (v425 + (v427 + (v429 + (v431 + (v433 + (v435 + (v437 + (v439 + (v441 + (v443 + (v445 + (v447 + (v449 + (v451 + (v453 + (v455 + (v457 + (v459 + (v461 + (v463 + (v465 + (v467 + (v469 + (v471 + (v473 + (v475 + (v477 + (v479 + (v481 + (v483 + (v485 + (v487 + (v489 + (v491 + (v493 + (v495 + (v497 + (v499 + (v501 + (v503 + (v505 + (v507 + (v509 + (v511 + (v513 + (v515 + (v517 + (v519 + (v521 + (v523 + (v525 + (v527 + (v529 + (v531 + (v533 + (v535 + (v537 + (v539 + (v541 + (v543 + (v545 + (v547 + (v549 + v551)))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))))
	goto L1
L32:
	;
	v258, v258__h = 0x0, 0x0
	v260 = int32(0)
	goto L94
L33:
	;
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587744, 0, 8)))
	v1891 = int64(base.Ui64(v250)>>(uint(int64(19))%64)) & int64(4294967295)
	goto L1
L34:
	;
	v230 = F___pthread_mutex_lock(m, int32(27587712))
	mBase = m.M
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587744, 0, 8)))
	if v232&int64(2251799813160960) == int64(0) {
		goto L90
	} else {
		goto L91
	}
L35:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587760, 0, 8)))
	v1891 = v228
	goto L1
L36:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587752, 0, 8)))
	v1891 = v226
	goto L1
L37:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587744, 0, 8)))
	v1891 = v222 & int64(524287)
	goto L1
L38:
	;
	v220 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4))))
	v1891 = v220
	goto L1
L39:
	;
	goto L84
L40:
	;
	goto L78
L41:
	;
	v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27746312, 0, 4))))
	v1891 = v194
	goto L1
L42:
	;
	v192 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27746308, 0, 4))))
	v1891 = v192
	goto L1
L43:
	;
	v190 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27746448, 0, 4))))
	v1891 = v190
	goto L1
L44:
	;
	v184 = F__Z11log_get_lsnv(m)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L76
	} else {
		goto L77
	}
L45:
	;
	v183 = base.AtomicLoad64_32u(m, int32(27618872), int32(0))
	v1891 = v183
	goto L1
L46:
	;
	v180 = base.AtomicLoad64_32u(m, int32(27618868), int32(0))
	v1891 = v180
	goto L1
L47:
	;
	v177 = base.AtomicLoad64_32u(m, int32(27618864), int32(0))
	v1891 = v177
	goto L1
L48:
	;
	v174 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27621376, 0, 4))))
	v1891 = v174
	goto L1
L49:
	;
	v172 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27711552, 0, 4))))
	v1891 = v172
	goto L1
L50:
	;
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742056, 0, 4))))
	v1891 = v170
	goto L1
L51:
	;
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27618912, 0, 4))))
	v1891 = v168
	goto L1
L52:
	;
	v166 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27618908, 0, 4))))
	v1891 = v166
	goto L1
L53:
	;
	v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4))))
	v1891 = v164
	goto L1
L54:
	;
	v162 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742064, 0, 4))))
	v1891 = v162
	goto L1
L55:
	;
	v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4))))
	v1891 = v160
	goto L1
L56:
	;
	v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4))))
	v1891 = v158
	goto L1
L57:
	;
	v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))))
	v1891 = v156
	goto L1
L58:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742876, 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v1891 = base.I64_extend_i32_u(v147 + v149<<(uint(v151)%32))
	goto L1
L59:
	;
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4))))
	v1891 = v145
	goto L1
L60:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742772, 0, 4)))
	v1891 = base.I64_extend_i32_u(v136 - (v138 + v140))
	goto L1
L61:
	;
	v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4))))
	v1891 = v134
	goto L1
L62:
	;
	v132 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742076, 0, 4))))
	v1891 = v132
	goto L1
L63:
	;
	v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742072, 0, 4))))
	v1891 = v130
	goto L1
L64:
	;
	v128 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742088, 0, 4))))
	v1891 = v128
	goto L1
L65:
	;
	v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742584, 0, 4))))
	v1891 = v126
	goto L1
L66:
	;
	v124 = base.AtomicLoad64_32u(m, int32(18742052), int32(0))
	v1891 = v124
	goto L1
L67:
	;
	v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18742056, 0, 4))))
	v1891 = v121
	goto L1
L68:
	;
	v78 = int32(-8192)
	v80, v80__h = v7, v7__h
	goto L73
L69:
	;
	v31 = int32(-8192)
	v33, v33__h = v7, v7__h
	goto L70
L70:
	;
	v50 = int32(0)
	v61, v61__h = base.Simd_p_fx192(m, v31+int32(27570368)-int32(-8192), v31, v33, v33__h)
	v63 = v31 + int32(256)
	if v63 != 0 {
		v31 = v63
		v33, v33__h = v61, v61__h
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v66, v66__h = base.Simd_p_fx96(m, v61, v61__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v66, v66__h)
	v1891 = base.I64_extend_i32_u(base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0)))
	goto L1
L72:
	;
	goto L71
L73:
	;
	v97 = int32(0)
	v108, v108__h = base.Simd_p_fx191(m, v78+int32(27578624)-int32(-8192), v78, v80, v80__h)
	v110 = v78 + int32(256)
	if v110 != 0 {
		v78 = v110
		v80, v80__h = v108, v108__h
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v113, v113__h = base.Simd_p_fx96(m, v108, v108__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v113, v113__h)
	v1891 = base.I64_extend_i32_u(base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0)))
	goto L1
L75:
	;
	goto L74
L76:
	;
	return
L77:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v1891 = v184 - v187
	goto L1
L78:
	;
	v196 = F___pthread_mutex_lock(m, int32(27588888))
	mBase = m.M
	goto L79
L79:
	;
	v201 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27588972, 0, 4))))
	goto L81
L81:
	;
	v203 = F___pthread_mutex_unlock(m, int32(27588888))
	mBase = m.M
	v1891 = v201
	goto L1
L84:
	;
	v208 = F___pthread_mutex_lock(m, int32(27588888))
	mBase = m.M
	goto L85
L85:
	;
	v213 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27588976, 0, 4))))
	goto L87
L87:
	;
	v215 = F___pthread_mutex_unlock(m, int32(27588888))
	mBase = m.M
	v1891 = v213
	goto L1
L90:
	;
	v239 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	v1891 = int64(0)
	goto L1
L91:
	;
	goto L92
L92:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587752, 0, 8)))
	v246 = base.I64_div_u_s(v241, int64(base.Ui64(v232)>>(uint(int64(19))%64))&int64(4294967295))
	v248 = F___pthread_mutex_unlock(m, int32(27587712))
	mBase = m.M
	v1891 = v246
	goto L1
L93:
	;
	__sv3, __sv3__h = base.Simd_p_fx97(m, v289, v289__h)
	v1891 = base.I64_extend_i32_u(base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0)))
	goto L1
L94:
	;
	v271 = int32(0)
	v282, v282__h = base.Simd_p_fx194(m, v260, v258, v258__h)
	v284 = v260 + int32(512)
	if v284 != int32(16384) {
		v258, v258__h = v282, v282__h
		v260 = v284
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v289, v289__h = base.Simd_p_fx96(m, v282, v282__h)
	goto L93
L96:
	;
	goto L95
L97:
	;
	v1891 = v1457
	goto L1
L98:
	;
	v1461 = int32(27746216)
	v1464 = F___pthread_rwlock_trywrlock(m, v1461)
	mBase = m.M
	if v1464 != int32(10) {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	v1534 = int32(0)
	v1535 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v1538 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v1541 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	goto L126
L101:
	;
	goto L99
L102:
	;
	goto L101
L103:
	;
	v1469 = int32(-100)
	goto L104
L104:
	;
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1471 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v1484 = F___pthread_rwlock_trywrlock(m, v1461)
	mBase = m.M
	if v1484 != int32(10) {
		goto L102
	} else {
		goto L112
	}
L106:
	;
	goto L105
L107:
	;
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v1474 != 0 {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v1475 = base.AtomicFence(m)
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1476 == int32(0) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v1479 != 0 {
		goto L106
	} else {
		goto L110
	}
L110:
	;
	v1480 = base.AtomicFence(m)
	v1482 = v1469 + int32(2)
	if v1482 != 0 {
		v1469 = v1482
		goto L104
	} else {
		goto L111
	}
L111:
	;
	goto L106
L112:
	;
	goto L113
L113:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v1490 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L102
L115:
	;
	v1524 = F___pthread_rwlock_trywrlock(m, v1461)
	mBase = m.M
	if v1524 == int32(10) {
		goto L113
	} else {
		goto L125
	}
L116:
	;
	goto L117
L117:
	;
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1500 = base.AtomicRmwCmpxchg32(m, v1461, int32(4), v1496, v1496+int32(1))
	if v1496 != v1500 {
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v1503 = v1490 | int32(-2147483648)
	v1505 = base.AtomicRmwCmpxchg32(m, v1461, int32(0), v1490, v1503)
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v1507 = F___timedwait(m, v1461, v1503)
	mBase = m.M
	goto L120
L119:
	;
	goto L118
L120:
	;
	v1511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1515 = base.AtomicRmwCmpxchg32(m, v1461, int32(4), v1511, v1511-int32(1))
	if v1511 != v1515 {
		goto L120
	} else {
		goto L122
	}
L121:
	;
	if v1507 == int32(0) {
		goto L115
	} else {
		goto L123
	}
L122:
	;
	goto L121
L123:
	;
	if v1507 != int32(27) {
		goto L102
	} else {
		goto L124
	}
L124:
	;
	goto L115
L125:
	;
	goto L114
L126:
	;
	v1542 = int32(27746216)
	goto L130
L129:
	;
	goto L2
L130:
	;
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v1554 = int32(1)
	v1558 = v1553 & int32(2147483647)
	if v1558 != v1554 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if v1565 != 0 {
		goto L139
	} else {
		goto L140
	}
L132:
	;
	v1561 = v1553 - v1554
	goto L134
L133:
	;
	v1561 = int32(0)
	goto L134
L134:
	;
	if v1558 != int32(2147483647) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v1565 = v1561
	goto L137
L136:
	;
	v1565 = int32(0)
	goto L137
L137:
	;
	v1567 = base.AtomicRmwCmpxchg32(m, v1542, int32(0), v1553, v1565)
	if v1567 != v1553 {
		goto L130
	} else {
		goto L138
	}
L138:
	;
	goto L131
L139:
	;
	goto L129
L140:
	;
	v1569 = int32(0)
	if base.B2i32(v1552 == v1569)&base.B2i32(v1569 <= v1553) != 0 {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	F___wasilibc_futex_wake_wasix(m, v1542, v1558)
	mBase = m.M
	goto L139
L142:
	;
	v1584 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v1891 = v1581
	goto L1
L143:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1608 = int32(0)
	v1609 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1595+int32(27629632), int32(0), 4)))))
	v1613 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1595+int32(27629696), int32(0), 4)))))
	v1617 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1595+int32(27629760), int32(0), 4)))))
	v1621 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1595+int32(27629824), int32(0), 4)))))
	v1625 = v1621 + (v1617 + (v1613 + (v1596 + v1609)))
	v1627 = v1595 + int32(256)
	if v1627 != 0 {
		v1595 = v1627
		v1596 = v1625
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v1891 = base.I64_extend_i32_u(v1625)
	goto L1
L145:
	;
	goto L144
L146:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1647 = int32(0)
	v1648 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1634+int32(27637824), int32(0), 4)))))
	v1652 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1634+int32(27637888), int32(0), 4)))))
	v1656 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1634+int32(27637952), int32(0), 4)))))
	v1660 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1634+int32(27638016), int32(0), 4)))))
	v1664 = v1660 + (v1656 + (v1652 + (v1635 + v1648)))
	v1666 = v1634 + int32(256)
	if v1666 != 0 {
		v1634 = v1666
		v1635 = v1664
		goto L146
	} else {
		goto L148
	}
L147:
	;
	v1891 = base.I64_extend_i32_u(v1664)
	goto L1
L148:
	;
	goto L147
L149:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1686 = int32(0)
	v1687 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1673+int32(27646016), int32(0), 4)))))
	v1691 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1673+int32(27646080), int32(0), 4)))))
	v1695 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1673+int32(27646144), int32(0), 4)))))
	v1699 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1673+int32(27646208), int32(0), 4)))))
	v1703 = v1699 + (v1695 + (v1691 + (v1674 + v1687)))
	v1705 = v1673 + int32(256)
	if v1705 != 0 {
		v1673 = v1705
		v1674 = v1703
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v1891 = base.I64_extend_i32_u(v1703)
	goto L1
L151:
	;
	goto L150
L152:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1725 = int32(0)
	v1726 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1712+int32(27654208), int32(0), 4)))))
	v1730 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1712+int32(27654272), int32(0), 4)))))
	v1734 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1712+int32(27654336), int32(0), 4)))))
	v1738 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1712+int32(27654400), int32(0), 4)))))
	v1742 = v1738 + (v1734 + (v1730 + (v1713 + v1726)))
	v1744 = v1712 + int32(256)
	if v1744 != 0 {
		v1712 = v1744
		v1713 = v1742
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v1891 = base.I64_extend_i32_u(v1742)
	goto L1
L154:
	;
	goto L153
L155:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1764 = int32(0)
	v1765 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1751+int32(27662400), int32(0), 4)))))
	v1769 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1751+int32(27662464), int32(0), 4)))))
	v1773 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1751+int32(27662528), int32(0), 4)))))
	v1777 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1751+int32(27662592), int32(0), 4)))))
	v1781 = v1777 + (v1773 + (v1769 + (v1752 + v1765)))
	v1783 = v1751 + int32(256)
	if v1783 != 0 {
		v1751 = v1783
		v1752 = v1781
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v1891 = base.I64_extend_i32_u(v1781)
	goto L1
L157:
	;
	goto L156
L158:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1803 = int32(0)
	v1804 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1790+int32(27670592), int32(0), 4)))))
	v1808 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1790+int32(27670656), int32(0), 4)))))
	v1812 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1790+int32(27670720), int32(0), 4)))))
	v1816 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1790+int32(27670784), int32(0), 4)))))
	v1820 = v1816 + (v1812 + (v1808 + (v1791 + v1804)))
	v1822 = v1790 + int32(256)
	if v1822 != 0 {
		v1790 = v1822
		v1791 = v1820
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v1891 = base.I64_extend_i32_u(v1820)
	goto L1
L160:
	;
	goto L159
L161:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v1842 = int32(0)
	v1843 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1829+int32(27678784), int32(0), 4)))))
	v1847 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1829+int32(27678848), int32(0), 4)))))
	v1851 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1829+int32(27678912), int32(0), 4)))))
	v1855 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1829+int32(27678976), int32(0), 4)))))
	v1859 = v1855 + (v1851 + (v1847 + (v1830 + v1843)))
	v1861 = v1829 + int32(256)
	if v1861 != 0 {
		v1829 = v1861
		v1830 = v1859
		goto L161
	} else {
		goto L163
	}
L162:
	;
	v1891 = base.I64_extend_i32_u(v1859)
	goto L1
L163:
	;
	goto L162
L164:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L165:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L167:
	;
	return
L168:
	;
	v1985 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(l0)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v1985)>>(uint(l0)%32))&int32(1) != 0 {
		goto L167
	} else {
		goto L185
	}
L169:
	;
	v1931 = int32(1) << (uint(l0) % 32)
	v1935 = int32(base.Ui32(l0)>>(uint(int32(3))%32)) & int32(536870908)
	v1937 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1935, int32(27569456), 4)))))
	if v1931&v1937 == int32(0) {
		goto L167
	} else {
		goto L174
	}
L170:
	;
	v1914 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(base.Ui32(l0)>>(uint(int32(3))%32))&int32(536870908), int32(27569456), 4)))))
	if int32(base.Ui32(v1914)>>(uint(l0)%32))&int32(1) == int32(0) {
		goto L167
	} else {
		goto L172
	}
L171:
	;
	v1905 = l0 * int32(96)
	v1906 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 27550688, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 27550712, 8))) = v1891 - v1906
	return
L172:
	;
	F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m, l0, int32(5))
	mBase = m.M
	v1922 = m.ExcPending
	if v1922 != 0 {
		goto L76
	} else {
		goto L173
	}
L173:
	;
	v1924 = l0 * int32(96)
	v1925 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 27550664, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 27550720, 8))) = v1925
	v1927 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 27550712, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1924)), 27550712, 8))) = v1925 + v1927
	return
L174:
	;
	v1943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18634736))), 12, 4)))
	v1947 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1935+int32(27569456), int32(0), 4)))))
	v1948 = v1947 & v1931
	if v1943&int32(8) != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	if v1948 == int32(0) {
		goto L167
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if v1948 == int32(0) {
		goto L167
	} else {
		goto L183
	}
L178:
	;
	v1954 = l0 * int32(96)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 27550664, 8))) = v1891
	v1957 = v1954 + int32(27550640)
	v1958 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 27550672, 8)))
	if v1958 < v1891 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 32, 8))) = v1891
	goto L181
L180:
	;
	goto L181
L181:
	;
	v1961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 40, 8)))
	if v1961 <= v1891 {
		goto L167
	} else {
		goto L182
	}
L182:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 40, 8))) = v1891
	return
L183:
	;
	v1967 = l0 * int32(96)
	v1968 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 27550720, 8)))
	v1969 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 27550688, 8)))
	v1970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 27550712, 8)))
	v1973 = v1968 + (v1891 - (v1969 + v1970))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 27550664, 8))) = v1973
	v1975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967)), 27550672, 8)))
	if v1973 <= v1975 {
		goto L167
	} else {
		goto L184
	}
L184:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1967+int32(27550640))), 32, 8))) = v1973
	return
L185:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0*int32(96))), 27550720, 8))) = int64(0)
	goto L167
}
func F__Z33check_and_do_in_subquery_rewritesP4JOIN(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15 int32
	_ = v15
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v44 int32
	_ = v44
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
	var v58 int32
	_ = v58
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
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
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
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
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
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int64
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int64
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	v2 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1432, 4)))
	if v19 == v21 {
		v704 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(48)
	return v704
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4162, 1))))
	if v25&int32(2) != 0 {
		v704 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1408, 4)))
	if v28 == int32(0) {
		v704 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 856, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v661 = int32(0)
	if v655 == v661 {
		v704 = v661
		goto L1
	} else {
		goto L209
	}
L6:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 684, 4)))
	v165 = m.T0[v164].(func(*base.Module, int32) int32)(m, v162)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L11
	} else {
		goto L48
	}
L7:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 4)))
	if v97 != 0 {
		goto L28
	} else {
		goto L29
	}
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 436, 4)))
	if v54 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v44 = int32(0)
	if base.Ui32(int32(3)) < base.Ui32(v33-int32(2)) {
		v95 = v44
		goto L7
	} else {
		goto L14
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 356, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L11
	} else {
		goto L13
	}
L11:
	;
	return int32(0)
L12:
	;
	switch v33 - int32(3) {
	case 0:
		goto L10
	case 1, 2:
		v51 = v2
		v52 = v2
		v53 = v28
		goto L8
	default:
		goto L9
	}
L13:
	;
	v51 = v2
	v52 = v41
	v53 = int32(0)
	goto L8
L14:
	;
	v51 = base.B2i32(v33 == int32(2))
	v52 = v2
	v53 = v44
	goto L8
L15:
	;
	if v52 == int32(0) {
		v95 = v53
		goto L7
	} else {
		goto L21
	}
L16:
	;
	if v51 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 760, 4))) = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 144, 4)))
	v62 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 609, 1))) = uint8(v62)
	goto L15
L19:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 440, 4)))
	if v57 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2320, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1380, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2320, 4))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7180, 4))) = int32(2)
	v75 = v52 + int32(264)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 264, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 1))))
	if v77&int32(4) != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2320, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7180, 4))) = v71
	goto L6
L23:
	;
	goto L24
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 44, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32) int32)(m, v76, v23, v75)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L11
	} else {
		goto L25
	}
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 2320, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7180, 4))) = v71
	if v85 == int32(0) {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v704 = int32(-1)
	goto L1
L27:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 868, 4)))
	v156 = m.T0[v155].(func(*base.Module, int32, int32) int32)(m, v28, l0)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L11
	} else {
		goto L46
	}
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 144, 4)))
	if v99 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	goto L27
L31:
	;
	goto L27
L32:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 136, 4)))
	if v100 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 1))))
	if v101&int32(128) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	goto L31
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 140, 4)))
	if v130 == int32(0) {
		goto L31
	} else {
		goto L45
	}
L37:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752444, 0, 1))))
	if v107 != int32(1) {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	v121 = v97
	goto L39
L39:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 1))))
	if v123&int32(128) != 0 {
		goto L31
	} else {
		goto L44
	}
L40:
	;
	v112 = v97
	goto L41
L41:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4)))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 1))))
	if v114&int32(128) == int32(0) {
		v112 = v113
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v121 = v113
	goto L39
L43:
	;
	goto L42
L44:
	;
	goto L36
L45:
	;
	goto L35
L46:
	;
	if v156 == int32(0) {
		v655 = v95
		goto L5
	} else {
		goto L47
	}
L47:
	;
	v704 = int32(-1)
	goto L1
L48:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 368, 4)))
	if v165 != v167 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v165
	F_my_error(m, int32(1241), int32(0), v17)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L11
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 684, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, v175)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L11
	} else {
		goto L54
	}
L52:
	;
	v704 = int32(-1)
	goto L1
L53:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 4)))
	if v237 != 0 {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	if v178 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v182 = int32(0)
	v185 = v182
	v191 = v182
	goto L56
L56:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 500, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v185)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 688, 4)))
	v204 = m.T0[v203].(func(*base.Module, int32, int32) int32)(m, v201, v191)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L11
	} else {
		goto L58
	}
L57:
	;
	v704 = int32(-1)
	goto L1
L58:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 684, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32) int32)(m, v204)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 696, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32, int32) int32)(m, v200, v208)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L11
	} else {
		goto L60
	}
L60:
	;
	if v212 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v219 = v191 + int32(1)
	if v219 != v178 {
		v185 = v185 + int32(4)
		v191 = v219
		goto L56
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	goto L57
L64:
	;
	goto L53
L65:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 868, 4)))
	v481 = m.T0[v480].(func(*base.Module, int32, int32) int32)(m, v28, l0)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L11
	} else {
		goto L150
	}
L66:
	;
	if v293 == int32(0) {
		goto L65
	} else {
		goto L85
	}
L67:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 144, 4)))
	if v239 != 0 {
		v284 = int32(0)
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	v293 = int32(base.Ui32(v285&int32(32)) >> (uint(int32(5)) % 32))
	goto L66
L70:
	;
	v293 = v284
	goto L66
L71:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 136, 4)))
	if v240 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 24, 1))))
	if v241&int32(128) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	v284 = int32(base.Ui32(v276&int32(32)) >> (uint(int32(5)) % 32))
	goto L70
L75:
	;
	v269 = int32(0)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 140, 4)))
	if v270 == v269 {
		v284 = v269
		goto L70
	} else {
		goto L84
	}
L76:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752444, 0, 1))))
	if v247 != int32(1) {
		goto L75
	} else {
		goto L79
	}
L77:
	;
	v261 = v237
	goto L78
L78:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 1))))
	if v263&int32(128) != 0 {
		v284 = int32(1)
		goto L70
	} else {
		goto L83
	}
L79:
	;
	v252 = v237
	goto L80
L80:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 12, 4)))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 1))))
	if v254&int32(128) == int32(0) {
		v252 = v253
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v261 = v253
	goto L78
L82:
	;
	goto L81
L83:
	;
	goto L75
L84:
	;
	goto L74
L85:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 12, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	if v298 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 332, 4)))
	if v305 != 0 {
		goto L65
	} else {
		goto L92
	}
L87:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 24, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v299-int32(1)) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 152, 4)))
	if v304 != 0 {
		goto L65
	} else {
		goto L91
	}
L90:
	;
	goto L65
L91:
	;
	goto L86
L92:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v306 != 0 {
		goto L65
	} else {
		goto L93
	}
L93:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v307 != 0 {
		goto L65
	} else {
		goto L94
	}
L94:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 496, 1))))
	if v308&int32(8) != 0 {
		goto L65
	} else {
		goto L95
	}
L95:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 4)))
	if v311 == int32(0) {
		goto L65
	} else {
		goto L96
	}
L96:
	;
	v314 = int32(0)
	v316 = F__ZN13st_select_lex12outer_selectEv(m, v19)
	mBase = m.M
	v317 = F__ZN13st_select_lex12outer_selectEv(m, v316)
	mBase = m.M
	if v317 != 0 {
		v328 = v314
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v333 != 0 {
		goto L65
	} else {
		goto L104
	}
L98:
	;
	v333 = v328
	goto L97
L99:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4072, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	switch v320 - int32(4) {
	case 0:
		goto L101
	default:
		v328 = v314
		goto L98
	case 3:
		goto L100
	}
L100:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 49, 1))))
	if v325 != 0 {
		v328 = v314
		goto L98
	} else {
		goto L103
	}
L101:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 57, 1))))
	if v323 != 0 {
		v328 = v314
		goto L98
	} else {
		goto L102
	}
L102:
	;
	v324 = F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD(m, v23)
	mBase = m.M
	v333 = v324
	goto L97
L103:
	;
	v326 = F__ZN14Sql_cmd_delete42processing_as_multitable_delete_prohibitedEP3THD(m, v23)
	mBase = m.M
	v328 = v326
	goto L98
L104:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 288, 4)))
	if v335 == int32(0) {
		goto L65
	} else {
		goto L105
	}
L105:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))))
	if v338 != 0 {
		goto L65
	} else {
		goto L106
	}
L106:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	goto L107
L107:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 324, 4)))
	if v341 == int32(0) {
		goto L65
	} else {
		goto L108
	}
L108:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 8, 4)))
	goto L109
L109:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 144, 4)))
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 416, 8)))
	if (v344|v348)&int64(2) != int64(0) {
		goto L65
	} else {
		goto L110
	}
L110:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 497, 1))))
	if v354&int32(64) == int32(0) {
		goto L65
	} else {
		goto L111
	}
L111:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))))
	if v359&int32(2) != 0 {
		goto L65
	} else {
		goto L112
	}
L112:
	;
	v362 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 298, 1))) = uint8(v362)
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 299, 1))))
	if v364 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(16782440)
	v371 = int32(0)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	if v373 == int32(5) {
		v385 = v371
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L115
L115:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10300, 4)))
	if v411 != 0 {
		goto L129
	} else {
		goto L130
	}
L116:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4)))
	goto L121
L117:
	;
	goto L116
L118:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 9964, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 12, 4)))
	if v377 == int32(3) {
		v385 = v371
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 8, 4)))
	if v380 == v381 {
		v385 = v371
		goto L117
	} else {
		goto L120
	}
L120:
	;
	F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m, v23, v376, v17+int32(28))
	mBase = m.M
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 9964, 4)))
	v385 = v384
	goto L117
L121:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v392 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, v388+int32(256), v52, v391)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L11
	} else {
		goto L122
	}
L122:
	;
	if v385 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v395 = v17 + int32(28)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 8, 4))) = v396
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 4, 4))) = v398
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 12, 4))) = v400
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v402
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v404
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v406
	goto L126
L124:
	;
	goto L125
L125:
	;
	v408 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 299, 1))) = uint8(v408)
	goto L115
L126:
	;
	goto L125
L127:
	;
	goto L135
L128:
	;
	v421 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 1))) = uint8(v421)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(16259480)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v425
	if v425 == v421 {
		goto L127
	} else {
		goto L133
	}
L129:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 36, 4)))
	if v412 == int32(0) {
		goto L128
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v415 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 1))) = uint8(v415)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(16259480)
	goto L127
L132:
	;
	goto L131
L133:
	;
	F__ZN11Json_writer12start_objectEv(m, v425)
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L11
	} else {
		goto L134
	}
L134:
	;
	goto L127
L135:
	;
	v436 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v17+int32(12), v23, int32(8556207))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v470 = F__ZN18Json_writer_objectD2Ev(m, v436)
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L11
	} else {
		goto L148
	}
L137:
	;
	v461 = int32(m.ExcTag)
	v462 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v467 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(28))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L11
	} else {
		goto L147
	}
L138:
	;
	goto L139
L139:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 588, 4)))
	v439 = F__ZN18Json_writer_object17add_select_numberEj(m, v436, v438)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L136
L141:
	;
	v453 = int32(m.ExcTag)
	v454 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v457 = F__ZN18Json_writer_objectD2Ev(m, v436)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L137
	} else {
		goto L146
	}
L142:
	;
	v443 = F__ZN18Json_writer_object3addEPKcS1_(m, v439, int32(8571366), int32(8885728))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v447 = F__ZN18Json_writer_object3addEPKcS1_(m, v443, int32(8542048), int32(8562716))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L141
	} else {
		goto L144
	}
L144:
	;
	v451 = F__ZN18Json_writer_object3addEPKcb(m, v436, int32(8567998), int32(1))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L141
	} else {
		goto L145
	}
L145:
	;
	goto L140
L146:
	;
	{
		m.ExcTag = uint32(v453)
		m.ExcVals[0] = uint64(v454)
		m.ExcPending = 1
	}
	goto L137
L147:
	;
	{
		m.ExcTag = uint32(v461)
		m.ExcVals[0] = uint64(v462)
		m.ExcPending = 1
	}
	goto L11
L148:
	;
	v474 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(28))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L11
	} else {
		goto L149
	}
L149:
	;
	v704 = int32(0)
	goto L1
L150:
	;
	if v481 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v704 = int32(-1)
	goto L1
L152:
	;
	goto L153
L153:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))))
	if v484 != 0 {
		v655 = v53
		goto L5
	} else {
		goto L154
	}
L154:
	;
	v485 = int32(0)
	v487 = F__ZN13st_select_lex12outer_selectEv(m, v19)
	mBase = m.M
	v488 = F__ZN13st_select_lex12outer_selectEv(m, v487)
	mBase = m.M
	if v488 != 0 {
		v499 = v485
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 4)))
	if v623 != 0 {
		goto L201
	} else {
		goto L202
	}
L156:
	;
	if v504 != 0 {
		goto L155
	} else {
		goto L163
	}
L157:
	;
	v504 = v499
	goto L156
L158:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4072, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 4)))
	switch v491 - int32(4) {
	case 0:
		goto L160
	default:
		v499 = v485
		goto L157
	case 3:
		goto L159
	}
L159:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 49, 1))))
	if v496 != 0 {
		v499 = v485
		goto L157
	} else {
		goto L162
	}
L160:
	;
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 57, 1))))
	if v494 != 0 {
		v499 = v485
		goto L157
	} else {
		goto L161
	}
L161:
	;
	v495 = F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD(m, v23)
	mBase = m.M
	v504 = v495
	goto L156
L162:
	;
	v497 = F__ZN14Sql_cmd_delete42processing_as_multitable_delete_prohibitedEP3THD(m, v23)
	mBase = m.M
	v499 = v497
	goto L157
L163:
	;
	v505 = F__Z29is_materialization_applicableP3THDP17Item_in_subselectP13st_select_lex(m, v23, v52, v19)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L11
	} else {
		goto L164
	}
L164:
	;
	if v505 == int32(0) {
		goto L155
	} else {
		goto L165
	}
L165:
	;
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))))
	v511 = v509 | int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))) = uint8(v511)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 4)))
	if v513 != int32(1) {
		goto L155
	} else {
		goto L166
	}
L166:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 4)))
	if v517 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if v573 == int32(0) {
		goto L155
	} else {
		goto L186
	}
L168:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 144, 4)))
	if v519 != 0 {
		v564 = int32(0)
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L170
L170:
	;
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	v573 = int32(base.Ui32(v565&int32(32)) >> (uint(int32(5)) % 32))
	goto L167
L171:
	;
	v573 = v564
	goto L167
L172:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 136, 4)))
	if v520 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 24, 1))))
	if v521&int32(128) == int32(0) {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	goto L175
L175:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1865, 1))))
	v564 = int32(base.Ui32(v556&int32(32)) >> (uint(int32(5)) % 32))
	goto L171
L176:
	;
	v549 = int32(0)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 140, 4)))
	if v550 == v549 {
		v564 = v549
		goto L171
	} else {
		goto L185
	}
L177:
	;
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27752444, 0, 1))))
	if v527 != int32(1) {
		goto L176
	} else {
		goto L180
	}
L178:
	;
	v541 = v517
	goto L179
L179:
	;
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 16, 1))))
	if v543&int32(128) != 0 {
		v564 = int32(1)
		goto L171
	} else {
		goto L184
	}
L180:
	;
	v532 = v517
	goto L181
L181:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 12, 4)))
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 24, 1))))
	if v534&int32(128) == int32(0) {
		v532 = v533
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v541 = v533
	goto L179
L183:
	;
	goto L182
L184:
	;
	goto L176
L185:
	;
	goto L175
L186:
	;
	v576 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 298, 1))) = uint8(v576)
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 299, 1))))
	if v578 != 0 {
		goto L155
	} else {
		goto L187
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = int32(16782440)
	v583 = int32(0)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	if v585 == int32(5) {
		v597 = v583
		goto L189
	} else {
		goto L190
	}
L188:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 8, 4)))
	goto L193
L189:
	;
	goto L188
L190:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 9964, 4)))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 12, 4)))
	if v589 == int32(3) {
		v597 = v583
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 8, 4)))
	if v592 == v593 {
		v597 = v583
		goto L189
	} else {
		goto L192
	}
L192:
	;
	F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m, v23, v588, v17+int32(28))
	mBase = m.M
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 9964, 4)))
	v597 = v596
	goto L189
L193:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v604 = F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m, v600+int32(256), v52, v603)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L11
	} else {
		goto L194
	}
L194:
	;
	if v597 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v607 = v17 + int32(28)
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 8, 4))) = v608
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 4, 4))) = v610
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 12, 4))) = v612
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = v614
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v616
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v618
	goto L198
L196:
	;
	goto L197
L197:
	;
	v620 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 299, 1))) = uint8(v620)
	goto L155
L198:
	;
	goto L197
L199:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))))
	if v640 != 0 {
		goto L205
	} else {
		goto L206
	}
L200:
	;
	goto L199
L201:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 148, 4)))
	if v624 != 0 {
		v636 = v624
		goto L200
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1864, 4)))
	v627 = int32(8)
	v636 = int32(base.Ui32(v626)>>(uint(v627)%32))&v627 | int32(base.Ui32(v626)>>(uint(int32(10))%32))&int32(4)
	goto L200
L204:
	;
	goto L203
L205:
	;
	v641 = v636 & int32(4)
	goto L207
L206:
	;
	v641 = int32(1)
	goto L207
L207:
	;
	if v641 == int32(0) {
		v655 = v53
		goto L5
	} else {
		goto L208
	}
L208:
	;
	v645 = v640 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 249, 1))) = uint8(v645)
	v655 = v53
	goto L5
L209:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 249, 1))))
	if v664&int32(1) != 0 {
		v704 = v661
		goto L1
	} else {
		goto L210
	}
L210:
	;
	v667 = int32(0)
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 68, 1))))
	if v668&int32(64) == v667 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 249, 1))))
	if v695 != 0 {
		goto L219
	} else {
		goto L220
	}
L212:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 312, 4)))
	if v673 == int32(0) {
		v695 = v667
		goto L211
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 8, 4)))
	v684 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 40, 1))))
	if v684&int32(247) != 0 {
		v695 = v667
		goto L211
	} else {
		goto L217
	}
L215:
	;
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 68, 1))))
	if v676&int32(64) == int32(0) {
		v695 = v667
		goto L211
	} else {
		goto L216
	}
L216:
	;
	goto L214
L217:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 260, 4)))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 20, 4)))
	v690 = m.T0[v689].(func(*base.Module, int32) int32)(m, v687)
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L11
	} else {
		goto L218
	}
L218:
	;
	v695 = v690 ^ int32(1)
	goto L211
L219:
	;
	v700 = int32(-64)
	goto L221
L220:
	;
	v700 = int32(4)
	goto L221
L221:
	;
	v701 = v697 | v700
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 249, 1))) = uint8(v701)
	v704 = v661
	goto L1
}
func F__Z33db_name_is_in_ignore_db_dirs_listPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v2 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18625620, 0, 1))))
	if v9 == v2 {
		v13 = F__Z21tablename_to_filenamePKcPcm(m, l0, v6)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = F_my_hash_search(m, int32(27479456), v6, v13)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v21 = base.B2i32(v17 != int32(0))
				m.G0 = v6 + int32(512)
				return v21
			}
		}
	} else {
		v21 = v2
		m.G0 = v6 + int32(512)
		return v21
	}
}
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32) {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if v4 == int32(0) {
		v7 = m.G0
		v9 = F_alloc_root(m, l1, int32(120))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v9 != 0 {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				F__ZN13Explain_queryC2EP3THDP11st_mem_root(m, v9, v17, l1)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4))) = v9
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4))) = v9
				return
			}
		}
	} else {
		return
	}
}
func F__Z35get_partition_id_range_for_endpointP14partition_infobb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	v3 = l2
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))) = uint8(v3)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int64)(m, v20, l1, v15+int32(15))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v30 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10, 1))))
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
		if v31 != int32(1) {
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))))
			v47 = int32(1)
			v54 = base.I64_extend_i32_u(l1&(v46^v47)) + (v30<<(uint(int64(63))%64) ^ v25)
			v56 = v18 - v47
			if v56 == int32(0) {
				v88 = int32(0)
			} else {
				v63 = v56
				v64 = int32(0)
				for {
					v75 = int32(base.Ui32(v63+v64) >> (uint(int32(1)) % 32))
					v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v75<<(uint(int32(3))%32))), 0, 8)))
					v80 = base.B2i32(v79 < v54)
					if v79 < v54 {
						v81 = v63
					} else {
						v81 = v75
					}
					if v79 < v54 {
						v84 = v75 + int32(1)
					} else {
						v84 = v64
					}
					if base.Ui32(v84) < base.Ui32(v81) {
						v63 = v81
						v64 = v84
						continue
					} else {
						break
					}
					break
				}
				v88 = v81
			}
			v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v88<<(uint(int32(3))%32))), 0, 8)))
			if l1 != 0 {
				if v54 < v101 {
					v107 = v88
				} else {
					if base.Ui32(v56) <= base.Ui32(v88) {
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
						if v104 != 0 {
							v107 = v88
						} else {
							v107 = v88 + int32(1)
						}
					} else {
						v107 = v88 + int32(1)
					}
				}
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
				if v108 != int32(4) {
					v127 = v107
				} else {
					if int64(2147483646) < v54 {
						v127 = v107
					} else {
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 80, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 96, 4)))
						if base.Ui32(v107) < base.Ui32(v115) {
							v117 = v107
						} else {
							v117 = v115
						}
						v127 = v117
					}
				}
			} else {
				v127 = v88 + v46&base.B2i32(base.Ui32(v88) < base.Ui32(v56))&base.B2i32(v54 == v101) + int32(1)
			}
			m.G0 = v15 + int32(16)
			return v127
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 120, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v29)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v39 = v36 - int32(2)
				switch v39 {
				case 0, 2:
					v43 = v20
				default:
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))))
					if l1 != 0 {
						v42 = int32(0)
					} else {
						v42 = v41
					}
					v43 = v42
				}
				switch v39 {
				case 0, 2:
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))))
					v47 = int32(1)
					v54 = base.I64_extend_i32_u(l1&(v46^v47)) + (v30<<(uint(int64(63))%64) ^ v25)
					v56 = v18 - v47
					if v56 == int32(0) {
						v88 = int32(0)
					} else {
						v63 = v56
						v64 = int32(0)
						for {
							v75 = int32(base.Ui32(v63+v64) >> (uint(int32(1)) % 32))
							v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v75<<(uint(int32(3))%32))), 0, 8)))
							v80 = base.B2i32(v79 < v54)
							if v79 < v54 {
								v81 = v63
							} else {
								v81 = v75
							}
							if v79 < v54 {
								v84 = v75 + int32(1)
							} else {
								v84 = v64
							}
							if base.Ui32(v84) < base.Ui32(v81) {
								v63 = v81
								v64 = v84
								continue
							} else {
								break
							}
							break
						}
						v88 = v81
					}
					v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v88<<(uint(int32(3))%32))), 0, 8)))
					if l1 != 0 {
						if v54 < v101 {
							v107 = v88
						} else {
							if base.Ui32(v56) <= base.Ui32(v88) {
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
								if v104 != 0 {
									v107 = v88
								} else {
									v107 = v88 + int32(1)
								}
							} else {
								v107 = v88 + int32(1)
							}
						}
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
						if v108 != int32(4) {
							v127 = v107
						} else {
							if int64(2147483646) < v54 {
								v127 = v107
							} else {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 80, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 96, 4)))
								if base.Ui32(v107) < base.Ui32(v115) {
									v117 = v107
								} else {
									v117 = v115
								}
								v127 = v117
							}
						}
					} else {
						v127 = v88 + v46&base.B2i32(base.Ui32(v88) < base.Ui32(v56))&base.B2i32(v54 == v101) + int32(1)
					}
				default:
					v127 = v43
				}
				m.G0 = v15 + int32(16)
				return v127
			}
		}
	}
}
func F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v452 int32
	_ = v452
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v567 int32
	_ = v567
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = int64(0)
	v22 = v17 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v22
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_(m, v17+int32(4), v26, l0+int32(184))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v22 != v44 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	v31 = int32(m.ExcTag)
	v32 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v36 = v17 + int32(4)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v37 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L2
L5:
	;
	{
		m.ExcTag = uint32(v31)
		m.ExcVals[0] = uint64(v32)
		m.ExcPending = 1
	}
	goto L9
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v36, v38)
	mBase = m.M
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v36, v40)
	mBase = m.M
	F___wrap_free(m, v37)
	mBase = m.M
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	return
L10:
	;
	v46 = v44
	v48 = v17
	v57 = v22
	goto L13
L11:
	;
	v567 = v17
	goto L12
L12:
	;
	v580 = v567 + int32(4)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 8, 4)))
	if v581 != 0 {
		goto L114
	} else {
		goto L115
	}
L13:
	;
	goto L15
L14:
	;
	v567 = v48
	goto L12
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	v62 = m.G0
	v64 = v62 - int32(16)
	m.G0 = v64
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))))
	if base.Ui32(v66) < base.Ui32(int32(1024)) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v517 != 0 {
		goto L103
	} else {
		goto L104
	}
L17:
	;
	v504 = int32(m.ExcTag)
	v505 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v48
	v509 = v48 + int32(4)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	if v510 != 0 {
		goto L99
	} else {
		goto L100
	}
L18:
	;
	m.G0 = v64 + int32(16)
	goto L16
L19:
	;
	if v66&int32(1023) == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v74 = v60 + int32(52)
	v82 = int32(0)
	goto L21
L21:
	;
	v90 = v82 << (uint(int32(2)) % 32)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v91)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 44, 4)))
	if v95&int32(1072693248) != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L18
L23:
	;
	v102 = v95
	v109 = int32(0)
	goto L26
L24:
	;
	v342 = v93
	v347 = v94
	goto L25
L25:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(92))), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 60, 4)))
	if v351 != 0 {
		goto L72
	} else {
		goto L73
	}
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 56, 4)))
	v116 = v113 + v109<<(uint(int32(5))%32)
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 9, 1))))
	if v117&int32(4) == int32(0) {
		v311 = v102
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v90)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	v342 = v331
	v347 = v332
	goto L25
L28:
	;
	v323 = v109 + int32(1)
	if base.Ui32(v323) < base.Ui32(int32(base.Ui32(v311)>>(uint(int32(20))%32))&int32(1023)) {
		v102 = v311
		v109 = v323
		goto L26
	} else {
		goto L71
	}
L29:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 2))))
	if v122&int32(1023) == int32(0) {
		v311 = v102
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v129 = int32(0)
	goto L31
L31:
	;
	v143 = v64 + int32(8)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 52, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v129<<(uint(int32(2))%32))), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4)))
	v155 = v144 + v150&int32(1023)*int32(20)
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 1, 1))))
	if v160&int32(32) != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 44, 4)))
	v311 = v307
	goto L28
L33:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v240 == int32(0) {
		v263 = v239
		v264 = v240
		goto L57
	} else {
		goto L58
	}
L34:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 4)))
	if v163 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 52, 4)))
	v199 = base.I32_div_s(v155-v196, int32(20))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 68, 4)))
	if v200 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = int64(0)
	goto L33
L38:
	;
	goto L39
L39:
	;
	v168 = F_strlen(m, v163)
	mBase = m.M
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 56, 4)))
	if v169 != v155 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v177 = v163
	v178 = v168
	v179 = (v155 - v169) >> (uint(int32(5)) % 32)
	goto L43
L41:
	;
	v190 = v163
	v191 = v168
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v191
	goto L33
L43:
	;
	v182 = int32(1)
	v183 = v177 + v178 + v182
	v184 = F_strlen(m, v183)
	mBase = m.M
	v186 = v179 - v182
	if v186 != 0 {
		v177 = v183
		v178 = v184
		v179 = v186
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v190 = v183
	v191 = v184
	goto L42
L45:
	;
	goto L44
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 8))) = int64(0)
	goto L33
L47:
	;
	goto L48
L48:
	;
	v205 = F_strlen(m, v200)
	mBase = m.M
	if v155 != v196 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v210 = v200
	v211 = v205
	v212 = v199
	goto L52
L50:
	;
	v223 = v200
	v224 = v205
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = v224
	goto L33
L52:
	;
	v215 = int32(1)
	v216 = v210 + v211 + v215
	v217 = F_strlen(m, v216)
	mBase = m.M
	v219 = v212 - v215
	if v219 != 0 {
		v210 = v216
		v211 = v217
		v212 = v219
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v223 = v216
	v224 = v217
	goto L51
L54:
	;
	goto L53
L55:
	;
	v302 = v129 + int32(1)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4)))
	if base.Ui32(v302) < base.Ui32(v303&int32(1023)) {
		v129 = v302
		goto L31
	} else {
		goto L70
	}
L56:
	;
	if v264-v263 != 0 {
		goto L55
	} else {
		goto L64
	}
L57:
	;
	goto L56
L58:
	;
	if v239 != v240 {
		v263 = v239
		v264 = v240
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v244 = int32(1)
	v248 = v93 + v244
	v249 = v236 + v244
	goto L60
L60:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))))
	if v253 == int32(0) {
		v263 = v252
		v264 = v253
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v263 = v252
	v264 = v253
	goto L57
L62:
	;
	v256 = int32(1)
	if v252 == v253 {
		v248 = v248 + v256
		v249 = v249 + v256
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 28, 4)))
	if v266 == int32(0) {
		goto L55
	} else {
		goto L65
	}
L65:
	;
	v272 = v266
	goto L66
L66:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	F__ZL28dict_mem_fill_vcol_has_indexPK12dict_index_tPPNSt3__23setIP12dict_v_col_tNS2_4lessIS5_EE12ut_allocatorIS5_Lb1EEEE(m, v283, v74)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L17
	} else {
		goto L68
	}
L67:
	;
	goto L55
L68:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	if v286 != 0 {
		v272 = v286
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	goto L32
L71:
	;
	goto L27
L72:
	;
	v353 = v351
	goto L75
L73:
	;
	goto L74
L74:
	;
	v468 = v82 + int32(1)
	v469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))))
	if base.Ui32(v468) < base.Ui32(v469&int32(1023)) {
		v82 = v468
		goto L21
	} else {
		goto L97
	}
L75:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 25, 1))))
	if v366&int32(32) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L74
L77:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 60, 4)))
	if v452 != 0 {
		v353 = v452
		goto L75
	} else {
		goto L96
	}
L78:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 48, 4)))
	if v371 != 0 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 32, 4)))
	if v372&int32(1023) == int32(0) {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v382 = int32(4)
	v383 = v372
	v385 = int32(0)
	goto L81
L81:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 40, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v382)), 0, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 1))))
	if v399 == int32(0) {
		v422 = v398
		v423 = v399
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L77
L83:
	;
	if v423-v422 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L84:
	;
	goto L83
L85:
	;
	if v398 != v399 {
		v422 = v398
		v423 = v399
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v403 = int32(1)
	v407 = v395 + v403
	v408 = v342 + v403
	goto L87
L87:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
	if v412 == int32(0) {
		v422 = v411
		v423 = v412
		goto L84
	} else {
		goto L89
	}
L88:
	;
	v422 = v411
	v423 = v412
	goto L84
L89:
	;
	v415 = int32(1)
	if v411 == v412 {
		v407 = v407 + v415
		v408 = v408 + v415
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	F__ZL28dict_mem_fill_vcol_has_indexPK12dict_index_tPPNSt3__23setIP12dict_v_col_tNS2_4lessIS5_EE12ut_allocatorIS5_Lb1EEEE(m, v353, v74)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L17
	} else {
		goto L94
	}
L92:
	;
	v430 = v383
	goto L93
L93:
	;
	v434 = v385 + int32(1)
	if base.Ui32(v434) < base.Ui32(v430&int32(1023)) {
		v382 = v382 + int32(12)
		v383 = v430
		v385 = v434
		goto L81
	} else {
		goto L95
	}
L94:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 32, 4)))
	v430 = v429
	goto L93
L95:
	;
	goto L82
L96:
	;
	goto L76
L97:
	;
	goto L22
L98:
	;
	{
		m.ExcTag = uint32(v504)
		m.ExcVals[0] = uint64(v505)
		m.ExcPending = 1
	}
	goto L9
L99:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v509, v511)
	mBase = m.M
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v509, v513)
	mBase = m.M
	F___wrap_free(m, v510)
	mBase = m.M
	goto L101
L100:
	;
	goto L101
L101:
	;
	goto L98
L102:
	;
	if v550 != v57 {
		v46 = v550
		goto L13
	} else {
		goto L112
	}
L103:
	;
	v519 = v517
	goto L106
L104:
	;
	goto L105
L105:
	;
	v533 = v46
	goto L109
L106:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	if v532 != 0 {
		v519 = v532
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v550 = v519
	goto L102
L109:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 8, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	if v533 != v548 {
		v533 = v547
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v550 = v547
	goto L102
L111:
	;
	goto L110
L112:
	;
	goto L14
L113:
	;
	m.G0 = v567 + int32(16)
	return
L114:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v580, v582)
	mBase = m.M
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v580, v584)
	mBase = m.M
	F___wrap_free(m, v581)
	mBase = m.M
	goto L116
L115:
	;
	goto L116
L116:
	;
	goto L113
}
func F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v278 int32
	_ = v278
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v320 int32
	_ = v320
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	v7 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(160)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 1))))
	if v29 != int32(8) {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8756832), int32(8704266), int32(2631))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L46
	} else {
		goto L74
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568440), int32(8704266), int32(2781))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L46
	} else {
		goto L73
	}
L3:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v320)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v320)
	m.G0 = v26 + int32(160)
	return
L4:
	;
	if base.Ui32(l1+l2) < base.Ui32(v294) {
		goto L2
	} else {
		goto L72
	}
L5:
	;
	v42 = l4 + l5
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v58 = v28
	v59 = l4
	v62 = v43
	v63 = l1
	v64 = v7
	goto L11
L6:
	;
	if l5 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if l5 != int32(6) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v294 = l1
	v295 = v7
	goto L4
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = int32(6)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))))
	v39 = v37 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))) = uint8(v39)
	v320 = int32(1)
	goto L3
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(16))), 0, 4)))
	v76 = v74 & int32(255)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))))
	if v76 == v78 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v294 = v166
	v295 = v278
	goto L4
L13:
	;
	v278 = v64 + int32(1)
	if base.Ui32(v168) < base.Ui32(v42) {
		v58 = v58 + int32(20)
		v59 = v168
		v62 = v62 + int32(12)
		v63 = v166
		v64 = v278
		goto L11
	} else {
		goto L71
	}
L14:
	;
	v250 = F__ZN2ib4warnD2Ev(m, v177)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L46
	} else {
		goto L67
	}
L15:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(12))), 0, 4)))
	if v82&int32(256) != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8631773), int32(8704266), int32(2643))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L46
	} else {
		goto L66
	}
L18:
	;
	switch v76 - int32(5) {
	case 0, 9:
		goto L28
	default:
		goto L27
	}
L19:
	;
	v107 = int32(1)
	v108 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v87 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v90 = int32(1)
	v107 = v90
	v108 = v90
	goto L18
L23:
	;
	goto L24
L24:
	;
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(8))), 0, 4))) = int32(-1)
	v100 = v58 + int32(4)
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v103 = v101 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v103)
	v107 = v92
	v108 = int32(1)
	goto L18
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824363), int32(8704266), int32(2674))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L46
	} else {
		goto L65
	}
L26:
	;
	v150 = base.B2i32(v82&int32(255) == int32(15)) & base.B2i32(v76 != int32(6))
	if v150 != 0 {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(8))), 0, 2))))
	v131 = v129 & int32(4095)
	if v131 != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 25, 1))))
	if v111&int32(16) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v138 = l5
	v139 = v108
	v140 = l5 + v108
	goto L26
L30:
	;
	goto L31
L31:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(8))), 0, 2))))
	v119 = v117 & int32(4095)
	if v119 == int32(0) {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v123 = v108 | int32(2)
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v59)), 0, 2))))
	v138 = v126
	v139 = v123
	v140 = v123 + v119
	goto L26
L33:
	;
	v138 = v131
	v139 = v108
	v140 = v131 + v108
	goto L26
L34:
	;
	goto L35
L35:
	;
	v136 = int32(base.Ui32(v74)>>(uint(int32(8))%32)) & int32(65535)
	v138 = v136
	v139 = v108
	v140 = v136 + v108
	goto L26
L36:
	;
	v151 = v140 + int32(2)
	goto L38
L37:
	;
	v151 = v140
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4))) = v151
	if v107 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568440), int32(8704266), int32(2742))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L46
	} else {
		goto L64
	}
L40:
	;
	if v150 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v166 = v63
	v167 = v151
	goto L42
L42:
	;
	v168 = v167 + v59
	if base.Ui32(v168) <= base.Ui32(v42) {
		goto L13
	} else {
		goto L49
	}
L43:
	;
	v157 = v138 + int32(2)
	goto L45
L44:
	;
	v157 = v138
	goto L45
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 36, 4)))
	v162 = F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m, v58, v63, int32(0), v139+v59, v157, v159&int32(1))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	return
L47:
	;
	if base.Ui32(l1+l2) < base.Ui32(v162) {
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4)))
	v166 = v162
	v167 = v165
	goto L42
L49:
	;
	v171 = v26 + int32(12)
	base.MemoryFill(m, v171, int32(0), int32(140))
	v177 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v171)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 156, 4))) = int32(8917666)
	goto L51
L51:
	;
	v183 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v177, v26+int32(156))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v228 = int32(m.ExcTag)
	v229 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v232 = F__ZN2ib4warnD2Ev(m, v177)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L46
	} else {
		goto L63
	}
L54:
	;
	v185 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v183, l3+int32(12))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 156, 4))) = int32(8924826)
	v191 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v185, v26+int32(156))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v196 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v191, v193+int32(12))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 156, 4))) = int32(8922277)
	v202 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v196, v26+int32(156))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v206 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v202, v26+int32(152))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L53
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 156, 4))) = int32(8917124)
	v212 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v206, v26+int32(156))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L53
	} else {
		goto L60
	}
L60:
	;
	v214 = v168 - v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v214
	v218 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v212, v26+int32(8))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 156, 4))) = int32(8808467)
	v224 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v218, v26+int32(156))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L53
	} else {
		goto L62
	}
L62:
	;
	goto L14
L63:
	;
	{
		m.ExcTag = uint32(v228)
		m.ExcVals[0] = uint64(v229)
		m.ExcPending = 1
	}
	goto L46
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, v48, l4, l5)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L46
	} else {
		goto L68
	}
L68:
	;
	F_fputc(m, int32(10), v48)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L46
	} else {
		goto L69
	}
L69:
	;
	if v107 == int32(0) {
		goto L13
	} else {
		goto L70
	}
L70:
	;
	v260 = v58 + int32(8)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v261 - v214
	v265 = v58 + int32(4)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	v268 = v266 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))) = uint8(v268)
	goto L13
L71:
	;
	goto L12
L72:
	;
	v320 = v295
	goto L3
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	v7 = m.G0
	v9 = v7 - int32(512)
	m.G0 = v9
	v13 = base.AtomicLoad32_8u(m, int32(18673664), int32(0))
	if v13 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(512)
	return
L2:
	;
	v16 = int32(216)
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	v19 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, l1, int32(0), v9)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L19
	} else {
		goto L77
	}
L4:
	;
	if v17 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L6
L6:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4))))
	v25 = base.I64_rem_u_s(v22, v24)
	v30 = base.I32_wrap_i64(v25)<<(uint(int32(7))%32) + int32(18673728)
	goto L12
L7:
	;
	if v51 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	goto L7
L10:
	;
	v51 = v49
	goto L9
L11:
	;
	v49 = int32(10)
	goto L10
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	switch v37&int32(2147483647) - int32(2147483646) {
	case 0:
		v49 = int32(6)
		goto L10
	case 1:
		goto L11
	default:
		goto L14
	}
L13:
	;
	v51 = int32(0)
	goto L9
L14:
	;
	v45 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v37, v37+int32(1))
	if v45 != v37 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v30)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v57 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	return
L20:
	;
	goto L18
L21:
	;
	goto L24
L22:
	;
	goto L23
L23:
	;
	v96 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if v96 != 0 {
		goto L41
	} else {
		goto L42
	}
L24:
	;
	goto L28
L27:
	;
	goto L3
L28:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v71 = int32(1)
	v75 = v70 & int32(2147483647)
	if v75 != v71 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v82 != 0 {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v78 = v70 - v71
	goto L32
L31:
	;
	v78 = int32(0)
	goto L32
L32:
	;
	if v75 != int32(2147483647) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v82 = v78
	goto L35
L34:
	;
	v82 = int32(0)
	goto L35
L35:
	;
	v84 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v70, v82)
	if v84 != v70 {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	goto L29
L37:
	;
	goto L27
L38:
	;
	v86 = int32(0)
	if base.B2i32(v69 == v86)&base.B2i32(v86 <= v70) != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	F___wasilibc_futex_wake_wasix(m, v30, v75)
	mBase = m.M
	goto L37
L40:
	;
	F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj(m, v17, l0, v30, v98)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L19
	} else {
		goto L76
	}
L41:
	;
	v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(208), 4)))))
	goto L44
L42:
	;
	goto L43
L43:
	;
	goto L60
L44:
	;
	goto L48
L47:
	;
	goto L40
L48:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v110 = int32(1)
	v114 = v109 & int32(2147483647)
	if v114 != v110 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v121 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v117 = v109 - v110
	goto L52
L51:
	;
	v117 = int32(0)
	goto L52
L52:
	;
	if v114 != int32(2147483647) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v121 = v117
	goto L55
L54:
	;
	v121 = int32(0)
	goto L55
L55:
	;
	v123 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v109, v121)
	if v123 != v109 {
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	goto L47
L58:
	;
	v125 = int32(0)
	if base.B2i32(v108 == v125)&base.B2i32(v125 <= v109) != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	F___wasilibc_futex_wake_wasix(m, v30, v114)
	mBase = m.M
	goto L57
L60:
	;
	goto L64
L63:
	;
	goto L1
L64:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v145 = int32(1)
	v149 = v144 & int32(2147483647)
	if v149 != v145 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v156 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v152 = v144 - v145
	goto L68
L67:
	;
	v152 = int32(0)
	goto L68
L68:
	;
	if v149 != int32(2147483647) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v156 = v152
	goto L71
L70:
	;
	v156 = int32(0)
	goto L71
L71:
	;
	v158 = base.AtomicRmwCmpxchg32(m, v30, int32(0), v144, v156)
	if v158 != v144 {
		goto L64
	} else {
		goto L72
	}
L72:
	;
	goto L65
L73:
	;
	goto L63
L74:
	;
	v160 = int32(0)
	if base.B2i32(v143 == v160)&base.B2i32(v160 <= v144) != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	F___wasilibc_futex_wake_wasix(m, v30, v149)
	mBase = m.M
	goto L73
L76:
	;
	goto L1
L77:
	;
	goto L1
}
