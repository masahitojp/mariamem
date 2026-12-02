package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Field_longstr25make_packed_sort_key_partEPhPK15SORT_FIELD_ATTR(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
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
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 484, 4)))
		if v9 == int32(0) {
			v28 = l1
			v30 = m.G0
			v32 = v30 - int32(48)
			m.G0 = v32
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(18519724)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 2))) = uint16(v34)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = int64(94489280512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v32 + int32(26)
			v46 = v32 + int32(4)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
			v51 = m.T0[v50].(func(*base.Module, int32, int32, int32) int32)(m, l0, v46, v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v32
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v32
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v56 = F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m, l2, v28, v32+int32(8), v55)
				mBase = m.M
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
				if v78 == int32(1) {
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v81)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					F_my_free(m, v83)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v32
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v32 + int32(48)
						return v56 + v28 - v28
					}
				} else {
					m.G0 = v32 + int32(48)
					return v56 + v28 - v28
				}
			}
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 506, 1))))
			v17 = v12
			if v17&int32(255) != 0 {
				v20 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v20)
				return v20
			} else {
				v24 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v24)
				v28 = l1 + v24
				v30 = m.G0
				v32 = v30 - int32(48)
				m.G0 = v32
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(18519724)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 2))) = uint16(v34)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = int64(94489280512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v32 + int32(26)
				v46 = v32 + int32(4)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
				v51 = m.T0[v50].(func(*base.Module, int32, int32, int32) int32)(m, l0, v46, v46)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v32
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
					if v61 == int32(1) {
						v64 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v64)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
						F_my_free(m, v66)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							m.ExcPending = 0
							m.G0 = v32
							F__ZSt9terminatev(m)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
					v56 = F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m, l2, v28, v32+int32(8), v55)
					mBase = m.M
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
					if v78 == int32(1) {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v32
							F__ZSt9terminatev(m)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v32 + int32(48)
							return v56 + v28 - v28
						}
					} else {
						m.G0 = v32 + int32(48)
						return v56 + v28 - v28
					}
				}
			}
		}
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
		v17 = v13 & v14
		if v17&int32(255) != 0 {
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v20)
			return v20
		} else {
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v24)
			v28 = l1 + v24
			v30 = m.G0
			v32 = v30 - int32(48)
			m.G0 = v32
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(18519724)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 2))) = uint16(v34)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = int64(94489280512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v32 + int32(26)
			v46 = v32 + int32(4)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4)))
			v51 = m.T0[v50].(func(*base.Module, int32, int32, int32) int32)(m, l0, v46, v46)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v32
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v32
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				v56 = F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m, l2, v28, v32+int32(8), v55)
				mBase = m.M
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))))
				if v78 == int32(1) {
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 1))) = uint8(v81)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					F_my_free(m, v83)
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						m.ExcPending = 0
						m.G0 = v32
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v32 + int32(48)
						return v56 + v28 - v28
					}
				} else {
					m.G0 = v32 + int32(48)
					return v56 + v28 - v28
				}
			}
		}
	}
}
func F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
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
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v20 = F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m, v15+int32(4), v19, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v20
	v25 = l4 + l5
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v15 + int32(48)
	return v195
L4:
	;
	v28 = v26
	goto L6
L5:
	;
	v28 = v27
	goto L6
L6:
	;
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v29 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v188 = F__ZN13Field_longstr24report_if_important_dataEPKcS1_b(m, l0, v187, v25, l7)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L54
	}
L10:
	;
	v36 = int32(2)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 10364, 4)))
	if v37 < v36 {
		v195 = v36
		goto L3
	} else {
		goto L15
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v35 = v30
	goto L10
L12:
	;
	goto L13
L13:
	;
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(372))), 0, 4)))
	goto L14
L14:
	;
	v35 = v34
	goto L10
L15:
	;
	v41 = v15 + int32(16)
	v42 = v25 - v28
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v43 = int32(6)
	if base.Ui32(v43) <= base.Ui32(v42) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v134 = m.G0
	v136 = v134 - int32(32)
	m.G0 = v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v138 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L19:
	;
	if base.Ui32(v107) < base.Ui32(v28+v42) {
		goto L37
	} else {
		goto L38
	}
L20:
	;
	v46 = v43
	goto L22
L21:
	;
	v46 = v42
	goto L22
L22:
	;
	if v46 == int32(0) {
		v100 = v41
		v101 = v41
		v107 = v28
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v50 = v15 + int32(47)
	v53 = v41
	v54 = v41
	v60 = v28
	goto L24
L24:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v64 < int32(32) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v100 = v90
	v101 = v94
	v107 = v96
	goto L19
L26:
	;
	if int32(2) < v50-v90 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if v50-v53 < int32(4) {
		v100 = v53
		v101 = v54
		v107 = v60
		goto L19
	} else {
		goto L30
	}
L28:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	if v67 != int32(1) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v64)
	v90 = v53 + int32(1)
	goto L26
L30:
	;
	v76 = int32(30812)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))) = uint16(v76)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78&int32(15))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 3, 1))) = uint8(v81)
	v83 = int32(4)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v78)>>(uint(v83)%32)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 1))) = uint8(v85)
	v90 = v53 + v83
	goto L26
L31:
	;
	v94 = v90
	goto L33
L32:
	;
	v94 = v54
	goto L33
L33:
	;
	v96 = v60 + int32(1)
	if base.Ui32(v50) <= base.Ui32(v90) {
		v100 = v90
		v101 = v94
		v107 = v96
		goto L19
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v96) < base.Ui32(v46+v28) {
		v53 = v90
		v54 = v94
		v60 = v96
		goto L24
	} else {
		goto L35
	}
L35:
	;
	goto L25
L36:
	;
	goto L18
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(3026478)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v115)
	goto L36
L40:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 2516, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1464, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 16248, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(20))), 0, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+int32(16))), 0, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v15 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(8602784)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v159, int32(1), int32(1366), v164, v136)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L53
	}
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 352, 4)))
	if v152 != 0 {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	v141 = m.G1
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(372))), 0, 4)))
	goto L45
L43:
	;
	goto L44
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 32, 4)))
	v149 = v138
	v150 = v148
	goto L41
L45:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v145 != 0 {
		v149 = v145
		v150 = v144
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v146 = int32(8951523)
	v159 = v144
	v160 = v146
	v161 = v146
	goto L40
L47:
	;
	v154 = v152
	goto L49
L48:
	;
	v154 = int32(8951523)
	goto L49
L49:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 344, 4)))
	if v155 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v157 = v155
	goto L52
L51:
	;
	v157 = int32(8951523)
	goto L52
L52:
	;
	v159 = v150
	v160 = v154
	v161 = v157
	goto L40
L53:
	;
	m.G0 = v136 + int32(32)
	v195 = v36
	goto L3
L54:
	;
	v195 = v188
	goto L3
}
func F__ZN13Field_longstr8val_boolEv(m *base.Module, l0 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 float64
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v104 float64
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	v8 = m.G0
	v10 = v8 - int32(160)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
		v18 = v13
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = v17
	}
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 2))) = uint16(v19)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v10 + int32(74)
	v31 = v10 + int32(52)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, l0, v31, v31)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		v83 = int32(m.ExcTag)
		v84 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
		if v87 == int32(1) {
			v90 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v90)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
			F_my_free(m, v92)
			mBase = m.M
			v94 = m.ExcPending
			if v94 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v83)
					m.ExcVals[0] = uint64(v84)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v83)
				m.ExcVals[0] = uint64(v84)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10447, 1))))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 444, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			v83 = int32(m.ExcTag)
			v84 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
			if v87 == int32(1) {
				v90 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v90)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
				F_my_free(m, v92)
				mBase = m.M
				v94 = m.ExcPending
				if v94 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v83)
						m.ExcVals[0] = uint64(v84)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v83)
					m.ExcVals[0] = uint64(v84)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
			v46 = v10 + int32(16)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
			v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v41, v43, v44, v46, v46|int32(4))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v83 = int32(m.ExcTag)
				v84 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
				if v87 == int32(1) {
					v90 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v90)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
					F_my_free(m, v92)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v83)
							m.ExcVals[0] = uint64(v84)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v83)
						m.ExcVals[0] = uint64(v84)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v53
				v56 = int32(8757124)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v56
				v61 = (v38 ^ int32(1)) * int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 158, 2))) = uint16(v61)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
				v68 = base.B2i32(v43 == v63) | base.B2i32(v65 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v68)
				v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 158, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v70)
				F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v10+int32(16), v18, v10+int32(14), v56, v41, v43, v44)
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					v83 = int32(m.ExcTag)
					v84 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
					if v87 == int32(1) {
						v90 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v90)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
						F_my_free(m, v92)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v83)
								m.ExcVals[0] = uint64(v84)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v83)
							m.ExcVals[0] = uint64(v84)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v104 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
					v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))))
					if v105 == int32(1) {
						v108 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 1))) = uint8(v108)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
						F_my_free(m, v110)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(160)
							return base.F64_ne(v104, float64(0))
						}
					} else {
						m.G0 = v10 + int32(160)
						return base.F64_ne(v104, float64(0))
					}
				}
			}
		}
	}
}
func F__ZN13Field_newdate7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v8 = v6 + int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v9 != 0 {
		v12 = base.B2i32(base.Ui32(v8) <= base.Ui32(v9))
	} else {
		v12 = int32(0)
	}
	if v12 != 0 {
		v20 = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v20
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v24 = int32(2)
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v24)), 0, 1))))
		v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
		v30 = v26<<(uint(int32(16))%32) | v29
		v32 = base.I32_div_u_s(v30, int32(512000))
		v33 = int32(48)
		v34 = v32 + v33
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v34)
		v37 = base.I32_div_u_s(v30, int32(5120))
		v38 = int32(10)
		v39 = base.I32_rem_u_s(v37, v38)
		v41 = v39 | v33
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))) = uint8(v41)
		v44 = base.I32_div_u_s(v30, int32(51200))
		v46 = base.I32_rem_u_s(v44, v38)
		v48 = v46 | v33
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v48)
		v51 = int32(9)
		v54 = base.I32_rem_u_s(int32(base.Ui32(v30)>>(uint(v51)%32)), v38)
		v60 = int32(base.Ui32(v29)>>(uint(int32(5))%32)) & int32(15)
		if base.Ui32(v60) < base.Ui32(v38) {
			v69 = v60
		} else {
			v69 = v60 + int32(246)
		}
		v70 = int32(3)
		v73 = v29 & int32(31)
		v74 = int32(10)
		v75 = base.I32_div_u_s(v73, v74)
		v86 = int32(0)
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(0x0, 0x0, int32(0), v54)
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, v24, base.B2i32(base.Ui32(v51) < base.Ui32(v60)))
		__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v70, v69)
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), v75)
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), v73-v75*v74)
		__sv1, __sv1__h = base.Simd_p_v128_or(__sv2, __sv2__h, 0x30302d30302d30, 0x0)
		base.Simd_p_v128_store64_lane(m, v22, v70, v86, __sv1, __sv1__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
		return l1
	} else {
		v15 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v8)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v20 = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v20
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v24 = int32(2)
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v24)), 0, 1))))
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
			v30 = v26<<(uint(int32(16))%32) | v29
			v32 = base.I32_div_u_s(v30, int32(512000))
			v33 = int32(48)
			v34 = v32 + v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v34)
			v37 = base.I32_div_u_s(v30, int32(5120))
			v38 = int32(10)
			v39 = base.I32_rem_u_s(v37, v38)
			v41 = v39 | v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 1))) = uint8(v41)
			v44 = base.I32_div_u_s(v30, int32(51200))
			v46 = base.I32_rem_u_s(v44, v38)
			v48 = v46 | v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))) = uint8(v48)
			v51 = int32(9)
			v54 = base.I32_rem_u_s(int32(base.Ui32(v30)>>(uint(v51)%32)), v38)
			v60 = int32(base.Ui32(v29)>>(uint(int32(5))%32)) & int32(15)
			if base.Ui32(v60) < base.Ui32(v38) {
				v69 = v60
			} else {
				v69 = v60 + int32(246)
			}
			v70 = int32(3)
			v73 = v29 & int32(31)
			v74 = int32(10)
			v75 = base.I32_div_u_s(v73, v74)
			v86 = int32(0)
			__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(0x0, 0x0, int32(0), v54)
			__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v24, base.B2i32(base.Ui32(v51) < base.Ui32(v60)))
			__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, v70, v69)
			__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(5), v75)
			__sv8, __sv8__h = base.Simd_p_i8x16_replace_lane(__sv9, __sv9__h, int32(6), v73-v75*v74)
			__sv7, __sv7__h = base.Simd_p_v128_or(__sv8, __sv8__h, 0x30302d30302d30, 0x0)
			base.Simd_p_v128_store64_lane(m, v22, v70, v86, __sv7, __sv7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			return l1
		}
	}
}
func F__ZN13Field_xmltype15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	F__ZN13Field_longstr15make_send_fieldEP10Send_field(m, l0, l1)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16939012, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v6
		return
	}
}
func F__ZN13field_decimal12get_opt_typeEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(848)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 800, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 808, 4))) = v9 + int32(812)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 812, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 804, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 792, 8))) = int64(1)
	v23 = v9 + int32(792)
	v25 = l0 + int32(384)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 1))))
	if v28 == v29 {
		v32 = F_do_sub(m, v23, v25, int32(0))
		mBase = m.M
		v39 = v32
	} else {
		if base.I32_extend8_s(v29) < base.I32_extend8_s(v28) {
			v38 = int32(-1)
		} else {
			v38 = int32(1)
		}
		v39 = v38
	}
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40 - base.B2i32(v42 != int32(0))
	v52 = F_snprintf(m, v9+int32(16), int32(766), int32(8882626), v9)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		return
	} else {
		if int32(0) <= v39 {
			v60 = v9 + int32(16) + v52
			v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8792931, 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))) = uint16(v62)
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8792923, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v65
			v70 = v52 + int32(9)
		} else {
			v70 = v52
		}
		v71 = F__ZN6String6appendEPKcm(m, l1, v9+int32(16), v70)
		mBase = m.M
		v72 = m.ExcPending
		if v72 != 0 {
			return
		} else {
			m.G0 = v9 + int32(848)
			return
		}
	}
}
