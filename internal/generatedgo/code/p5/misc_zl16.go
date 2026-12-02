package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL16add_schema_tableP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))))
	if v13 != 0 {
		v61 = v4
		m.G0 = v10 + int32(16)
		return v61
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		if v15 == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
			v33 = base.I32_wrap_i64(int64(base.Ui64(v30) >> (uint(int64(32)) % 64)))
			v36 = F_alloc_root(m, v29, v33+int32(9))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v36 != 0 {
					v41 = v36 + int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v41
					if v33 != 0 {
						base.MemoryCopy(m, v41, base.I32_wrap_i64(v30), v33)
					} else {
					}
					v46 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v33)), 0, 1))) = uint8(v46)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v36
					v52 = F_insert_dynamic(m, v14, v10+int32(12))
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						if v52 == int32(0) {
							v61 = v4
						} else {
							v61 = int32(1)
						}
						m.G0 = v10 + int32(16)
						return v61
					}
				} else {
					v61 = int32(1)
					m.G0 = v10 + int32(16)
					return v61
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
			if v19 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v23 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v21, v22, v15)
				mBase = m.M
				if v23 == int32(0) {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
					v33 = base.I32_wrap_i64(int64(base.Ui64(v30) >> (uint(int64(32)) % 64)))
					v36 = F_alloc_root(m, v29, v33+int32(9))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							v41 = v36 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v41
							if v33 != 0 {
								base.MemoryCopy(m, v41, base.I32_wrap_i64(v30), v33)
							} else {
							}
							v46 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v33)), 0, 1))) = uint8(v46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v36
							v52 = F_insert_dynamic(m, v14, v10+int32(12))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 == int32(0) {
									v61 = v4
								} else {
									v61 = int32(1)
								}
								m.G0 = v10 + int32(16)
								return v61
							}
						} else {
							v61 = int32(1)
							m.G0 = v10 + int32(16)
							return v61
						}
					}
				} else {
					v61 = v4
					m.G0 = v10 + int32(16)
					return v61
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
				v28 = F_wild_compare(m, v26, v15, int32(0))
				mBase = m.M
				if v28 != 0 {
					v61 = v4
					m.G0 = v10 + int32(16)
					return v61
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
					v33 = base.I32_wrap_i64(int64(base.Ui64(v30) >> (uint(int64(32)) % 64)))
					v36 = F_alloc_root(m, v29, v33+int32(9))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v36 != 0 {
							v41 = v36 + int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v41
							if v33 != 0 {
								base.MemoryCopy(m, v41, base.I32_wrap_i64(v30), v33)
							} else {
							}
							v46 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v33)), 0, 1))) = uint8(v46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v36
							v52 = F_insert_dynamic(m, v14, v10+int32(12))
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 == int32(0) {
									v61 = v4
								} else {
									v61 = int32(1)
								}
								m.G0 = v10 + int32(16)
								return v61
							}
						} else {
							v61 = int32(1)
							m.G0 = v10 + int32(16)
							return v61
						}
					}
				}
			}
		}
	}
}
func F__ZL16copy_option_listP11st_mem_rootP19st_federated_serverP19engine_option_value(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = int32(0)
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(48)
	return
L4:
	;
	goto L6
L5:
	;
	goto L3
L6:
	;
	v22 = F_alloc_root(m, l0, int32(24))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v30
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v32
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 1))) = uint8(v36)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 21, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 21, 1))) = uint8(v38)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v41
	F_safe_lexcstrdup_root(m, v9+int32(32), l0, v9+int32(8))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v50
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v52
	F_safe_lexcstrdup_root(m, v9+int32(32), l0, v9)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v59
	F__ZN19engine_option_value4linkEPPS_S1_(m, v22, l1+int32(44), v9+int32(44))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v65 != 0 {
		v17 = v65
		goto L4
	} else {
		goto L18
	}
L18:
	;
	goto L5
}
func F__ZL16do_expand_stringPK10Copy_field(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 444, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, v10, v11, v9)
		} else {
		}
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
		m.T0[v20].(func(*base.Module, int32, int32, int32, int32))(m, v7, v13+v14, v16-v13, int32(32))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZL16fake_io_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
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
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	v10 = l0 - int32(-64)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v12 = m.G0
	v14 = v12 - int32(720)
	m.G0 = v14
	v16 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v14 + int32(32)
	v31 = v14 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v31
	v34 = v14 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v31
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v38
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = v38
	v55 = v14 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v55
	v58 = v14 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v55
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v64 = v62 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v64)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v68 = v66 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v68)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(4))), 0, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v70, int32(164), 4))), uint32(v74))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 160, 4))) = v78 + int32(1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v85 = base.AtomicRmwSub32(m, v82, int32(180), int32(1073741823))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if base.Ui32(v88) <= base.Ui32(v87) {
		F__ZN17small_vector_base9grow_by_1EPvm(m, v14+int32(20), v14+int32(32), int32(8))
		mBase = m.M
		v96 = m.ExcPending
		if v96 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v123 = m.ExcPending
			if v123 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
			v98 = v97
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
			v102 = v99 + v98<<(uint(int32(3))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v86
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v106 + int32(1)
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
			v114 = F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m, v110, v14, v111, v113, v11)
			mBase = m.M
			v115 = m.ExcPending
			if v115 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v123 = m.ExcPending
				if v123 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v114 == int32(0) {
					v148 = int32(255)
					base.AtomicStore32_8(m, v111, int32(0), v148)
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
					v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
					F__ZN5mtr_tD2Ev(m, v14)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						m.G0 = v14 + int32(720)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
						F__ZNSt3__25mutex4lockEv(m, v162)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							return
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
							v167 = v165 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
							v178 = base.I32_div_s(v170-v169, int32(80))
							if v178 != v165 {
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
								if v180 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v162)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										return
									}
								} else {
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
									if v181 == int32(0) {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v162)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 4)))
					v129 = v127 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 4))) = v129
					if v129 != 0 {
						v148 = int32(255)
						base.AtomicStore32_8(m, v111, int32(0), v148)
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
						v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
						F__ZN5mtr_tD2Ev(m, v14)
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							return
						} else {
							m.G0 = v14 + int32(720)
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
							F__ZNSt3__25mutex4lockEv(m, v162)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
								return
							} else {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
								v167 = v165 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
								v178 = base.I32_div_s(v170-v169, int32(80))
								if v178 != v165 {
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
									if v180 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									} else {
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
										if v181 == int32(0) {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										} else {
											F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
											mBase = m.M
											v187 = m.ExcPending
											if v187 != 0 {
												return
											} else {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v131 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(164), 4))), uint32(v131))
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(156), 4))), uint32(v131))
						v137 = int32(3)
						v139 = base.AtomicRmwSub32(m, v126, int32(32), v137)
						if v139 == v137 {
							v148 = int32(255)
							base.AtomicStore32_8(m, v111, int32(0), v148)
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
							v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
							F__ZN5mtr_tD2Ev(m, v14)
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
								return
							} else {
								m.G0 = v14 + int32(720)
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
								F__ZNSt3__25mutex4lockEv(m, v162)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									return
								} else {
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
									v167 = v165 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
									v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
									v178 = base.I32_div_s(v170-v169, int32(80))
									if v178 != v165 {
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
										if v180 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										} else {
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
											if v181 == int32(0) {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													return
												}
											} else {
												F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
												mBase = m.M
												v187 = m.ExcPending
												if v187 != 0 {
													return
												} else {
													F__ZNSt3__25mutex6unlockEv(m, v162)
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return
													} else {
														return
													}
												}
											}
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							}
						} else {
							F__ZN14srw_mutex_implILb1EE4wakeEv(m, v126+int32(32))
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return
							} else {
								v148 = int32(255)
								base.AtomicStore32_8(m, v111, int32(0), v148)
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
								v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
								F__ZN5mtr_tD2Ev(m, v14)
								mBase = m.M
								v157 = m.ExcPending
								if v157 != 0 {
									return
								} else {
									m.G0 = v14 + int32(720)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
									F__ZNSt3__25mutex4lockEv(m, v162)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										return
									} else {
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
										v167 = v165 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
										v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
										v178 = base.I32_div_s(v170-v169, int32(80))
										if v178 != v165 {
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
											if v180 != 0 {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													return
												}
											} else {
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
												if v181 == int32(0) {
													F__ZNSt3__25mutex6unlockEv(m, v162)
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return
													} else {
														return
													}
												} else {
													F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														return
													} else {
														F__ZNSt3__25mutex6unlockEv(m, v162)
														mBase = m.M
														v189 = m.ExcPending
														if v189 != 0 {
															return
														} else {
															return
														}
													}
												}
											}
										} else {
											F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
											mBase = m.M
											v187 = m.ExcPending
											if v187 != 0 {
												return
											} else {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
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
	} else {
		v98 = v87
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v102 = v99 + v98<<(uint(int32(3))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4))) = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v86
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v106 + int32(1)
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
		v114 = F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m, v110, v14, v111, v113, v11)
		mBase = m.M
		v115 = m.ExcPending
		if v115 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v123 = m.ExcPending
			if v123 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v114 == int32(0) {
				v148 = int32(255)
				base.AtomicStore32_8(m, v111, int32(0), v148)
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
				v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
				F__ZN5mtr_tD2Ev(m, v14)
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					return
				} else {
					m.G0 = v14 + int32(720)
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
					F__ZNSt3__25mutex4lockEv(m, v162)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return
					} else {
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
						v167 = v165 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
						v178 = base.I32_div_s(v170-v169, int32(80))
						if v178 != v165 {
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
							if v180 != 0 {
								F__ZNSt3__25mutex6unlockEv(m, v162)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return
								} else {
									return
								}
							} else {
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
								if v181 == int32(0) {
									F__ZNSt3__25mutex6unlockEv(m, v162)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										return
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						} else {
							F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
							mBase = m.M
							v187 = m.ExcPending
							if v187 != 0 {
								return
							} else {
								F__ZNSt3__25mutex6unlockEv(m, v162)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 4)))
				v129 = v127 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 160, 4))) = v129
				if v129 != 0 {
					v148 = int32(255)
					base.AtomicStore32_8(m, v111, int32(0), v148)
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
					v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
					F__ZN5mtr_tD2Ev(m, v14)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						m.G0 = v14 + int32(720)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
						F__ZNSt3__25mutex4lockEv(m, v162)
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							return
						} else {
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
							v167 = v165 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
							v178 = base.I32_div_s(v170-v169, int32(80))
							if v178 != v165 {
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
								if v180 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v162)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										return
									}
								} else {
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
									if v181 == int32(0) {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v162)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v131 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(164), 4))), uint32(v131))
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(156), 4))), uint32(v131))
					v137 = int32(3)
					v139 = base.AtomicRmwSub32(m, v126, int32(32), v137)
					if v139 == v137 {
						v148 = int32(255)
						base.AtomicStore32_8(m, v111, int32(0), v148)
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
						v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
						F__ZN5mtr_tD2Ev(m, v14)
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							return
						} else {
							m.G0 = v14 + int32(720)
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
							F__ZNSt3__25mutex4lockEv(m, v162)
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
								return
							} else {
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
								v167 = v165 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
								v178 = base.I32_div_s(v170-v169, int32(80))
								if v178 != v165 {
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
									if v180 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									} else {
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
										if v181 == int32(0) {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										} else {
											F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
											mBase = m.M
											v187 = m.ExcPending
											if v187 != 0 {
												return
											} else {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v162)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v126+int32(32))
						mBase = m.M
						v145 = m.ExcPending
						if v145 != 0 {
							return
						} else {
							v148 = int32(255)
							base.AtomicStore32_8(m, v111, int32(0), v148)
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
							v155 = base.AtomicRmwSub32(m, v152, int32(92), int32(1))
							F__ZN5mtr_tD2Ev(m, v14)
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
								return
							} else {
								m.G0 = v14 + int32(720)
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
								F__ZNSt3__25mutex4lockEv(m, v162)
								mBase = m.M
								v164 = m.ExcPending
								if v164 != 0 {
									return
								} else {
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
									v167 = v165 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4))) = v167
									v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 72, 4)))
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 76, 4)))
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 84, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+v167<<(uint(int32(2))%32))), 0, 4))) = l0
									v178 = base.I32_div_s(v170-v169, int32(80))
									if v178 != v165 {
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 100, 4)))
										if v180 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												return
											}
										} else {
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 96, 4)))
											if v181 == int32(0) {
												F__ZNSt3__25mutex6unlockEv(m, v162)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													return
												}
											} else {
												F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
												mBase = m.M
												v187 = m.ExcPending
												if v187 != 0 {
													return
												} else {
													F__ZNSt3__25mutex6unlockEv(m, v162)
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return
													} else {
														return
													}
												}
											}
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v162+int32(24))
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v162)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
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
func F__ZL16is_upper_key_colP4Item(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v18 int32
	_ = v18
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	v2 = int32(0)
	if l0 == v2 {
		v70 = int32(0)
		return v70
	} else {
		v9 = F___dynamic_cast(m, l0, int32(16263628), int32(16547860), int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v70 = v2
				return v70
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 396, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
					v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v19)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v23 != 0 {
							v70 = int32(0)
							return v70
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
							v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v19)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								if v27 == int32(0) {
									v70 = int32(0)
									return v70
								} else {
									v34 = F___dynamic_cast(m, v27, int32(16950100), int32(16762780), int32(0))
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										return int32(0)
									} else {
										if v34 == int32(0) {
											v70 = int32(0)
										} else {
											v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 152, 4)))
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4)))
											v41 = v39 & int32(16384)
											if v41 != 0 {
												v61 = int32(base.Ui32(v41) >> (uint(int32(14)) % 32))
												if v61&int32(1) != 0 {
													v70 = v16
												} else {
													v70 = int32(0)
												}
											} else {
												v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
												v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 660, 4)))
												if v45 == int32(0) {
													v70 = int32(0)
												} else {
													v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
													v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 2))))
													v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(base.Ui32(v49)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
													v61 = base.I32_wrap_i64(int64(base.Ui64(v55) >> (uint(base.I64_extend_i32_u(v49)) % 64)))
													if v61&int32(1) != 0 {
														v70 = v16
													} else {
														v70 = int32(0)
													}
												}
											}
										}
										return v70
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
func F__ZL16read_error_countP3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 688, 4)))
	v4 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 56, 4))))
	return v4
}
func F__ZL16read_io_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = l0 - int32(-64)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	v19 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v8 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v21
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v8
		F__Z15sql_print_errorPKcz(m, int32(8510588), v11)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v29 = F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m, v16, v28)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m, v31, int32(-2147483647))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v19 == int32(0) {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
						m.G0 = v11 + int32(16)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
						F__ZNSt3__25mutex4lockEv(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
							v72 = v70 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
							v83 = base.I32_div_s(v75-v74, int32(80))
							if v83 != v70 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
								if v85 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
									if v86 == int32(0) {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
						if v45 != 0 {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
							m.G0 = v11 + int32(16)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
							F__ZNSt3__25mutex4lockEv(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
								v72 = v70 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
								v83 = base.I32_div_s(v75-v74, int32(80))
								if v83 != v70 {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
									if v85 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									} else {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
										if v86 == int32(0) {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
												return
											}
										} else {
											F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return
											} else {
												F__ZNSt3__25mutex6unlockEv(m, v67)
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						} else {
							v47 = F___pthread_mutex_lock(m, int32(18737152))
							mBase = m.M
							F__ZN10recv_sys_t14set_corrupt_fsEv(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v51 = F___pthread_mutex_unlock(m, int32(18737152))
								mBase = m.M
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
								m.G0 = v11 + int32(16)
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
								F__ZNSt3__25mutex4lockEv(m, v67)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
									v72 = v70 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
									v83 = base.I32_div_s(v75-v74, int32(80))
									if v83 != v70 {
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
										if v85 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
												return
											}
										} else {
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
											if v86 == int32(0) {
												F__ZNSt3__25mutex6unlockEv(m, v67)
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return
												} else {
													return
												}
											} else {
												F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
													return
												} else {
													F__ZNSt3__25mutex6unlockEv(m, v67)
													mBase = m.M
													v94 = m.ExcPending
													if v94 != 0 {
														return
													} else {
														return
													}
												}
											}
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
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
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v36 = F__ZN10buf_page_t13read_completeERK10fil_node_tb(m, v35, v20, v19)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v36 != 0 {
				if v19 == int32(0) {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
					v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
					m.G0 = v11 + int32(16)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
					F__ZNSt3__25mutex4lockEv(m, v67)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
						v72 = v70 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
						v83 = base.I32_div_s(v75-v74, int32(80))
						if v83 != v70 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
							if v85 != 0 {
								F__ZNSt3__25mutex6unlockEv(m, v67)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return
								} else {
									return
								}
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
								if v86 == int32(0) {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						} else {
							F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return
							} else {
								F__ZNSt3__25mutex6unlockEv(m, v67)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
					if v45 != 0 {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
						m.G0 = v11 + int32(16)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
						F__ZNSt3__25mutex4lockEv(m, v67)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
							v72 = v70 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
							v83 = base.I32_div_s(v75-v74, int32(80))
							if v83 != v70 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
								if v85 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
									if v86 == int32(0) {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									} else {
										F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						v47 = F___pthread_mutex_lock(m, int32(18737152))
						mBase = m.M
						F__ZN10recv_sys_t14set_corrupt_fsEv(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v51 = F___pthread_mutex_unlock(m, int32(18737152))
							mBase = m.M
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
							m.G0 = v11 + int32(16)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
							F__ZNSt3__25mutex4lockEv(m, v67)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
								v72 = v70 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
								v83 = base.I32_div_s(v75-v74, int32(80))
								if v83 != v70 {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
									if v85 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									} else {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
										if v86 == int32(0) {
											F__ZNSt3__25mutex6unlockEv(m, v67)
											mBase = m.M
											v94 = m.ExcPending
											if v94 != 0 {
												return
											} else {
												return
											}
										} else {
											F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return
											} else {
												F__ZNSt3__25mutex6unlockEv(m, v67)
												mBase = m.M
												v94 = m.ExcPending
												if v94 != 0 {
													return
												} else {
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										F__ZNSt3__25mutex6unlockEv(m, v67)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					}
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v41 = base.AtomicRmwSub32(m, v38, int32(180), int32(1))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
				v62 = base.AtomicRmwSub32(m, v59, int32(92), int32(1))
				m.G0 = v11 + int32(16)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
				F__ZNSt3__25mutex4lockEv(m, v67)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
					v72 = v70 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4))) = v72
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 76, 4)))
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+v72<<(uint(int32(2))%32))), 0, 4))) = l0
					v83 = base.I32_div_s(v75-v74, int32(80))
					if v83 != v70 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 100, 4)))
						if v85 != 0 {
							F__ZNSt3__25mutex6unlockEv(m, v67)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return
							} else {
								return
							}
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 96, 4)))
							if v86 == int32(0) {
								F__ZNSt3__25mutex6unlockEv(m, v67)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return
								} else {
									return
								}
							} else {
								F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									return
								} else {
									F__ZNSt3__25mutex6unlockEv(m, v67)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						F__ZNSt3__218condition_variable10notify_allEv(m, v67+int32(24))
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v67)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL16show_open_tablesP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(3)
	v9 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749728, 0, 4)))
	if v15 != 0 {
		v16 = v9
		v17 = v9
		v18 = v9
		for {
			v21 = int32(27749732)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
			v24 = F___pthread_mutex_lock(m, v22+v17)
			mBase = m.M
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
			v27 = v26 + v17
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4)))
			v31 = F___pthread_mutex_unlock(m, v27)
			mBase = m.M
			v34 = v16 + v30
			v36 = v18 + int32(1)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749728, 0, 4)))
			if base.Ui32(v36) < base.Ui32(v38) {
				v16 = v34
				v17 = v17 - int32(-64)
				v18 = v36
				continue
			} else {
				break
			}
			break
		}
		v40 = v34
	} else {
		v40 = v9
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v40
	return int32(0)
}
