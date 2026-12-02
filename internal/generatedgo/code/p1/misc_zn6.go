package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	v11 = base.I32_rem_u_s(l2, v10)
	if v11 == int32(0) {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				v85 = int32(0)
				v89 = int32(12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
			v85 = int32(0)
			v89 = int32(12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
			return
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v28 = v10 - v11
		v29 = v28 + l2
		v31 = v29 + int32(1)
		if base.Ui32(v31) <= base.Ui32(v26) {
			v33 = v26
		} else {
			v33 = int32(0)
		}
		if v33 == int32(0) {
			v39 = v31&int32(-8) + int32(8)
			if base.Ui32(v39) <= base.Ui32(v31) {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				if base.Ui32(v39) <= base.Ui32(v26) {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v68 = v44
					v69 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v69)
					if v28 != 0 {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryFill(m, v73, int32(0), v28)
					} else {
					}
					if l2 != 0 {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryCopy(m, v76+v28, l1, l2)
					} else {
					}
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v29)), 0, 1))) = uint8(v81)
					v85 = v29
					v89 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
					return
				} else {
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
					if v45 == int32(1) {
						v48 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v48)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						F_my_free(m, v50)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
							v56 = int32(16)
							v60 = F_my_malloc(m, v39, v55<<(uint(v56)%32)|v56)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v60
								if v60 == int32(0) {
								} else {
									v65 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v65)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v39
									v68 = v60
									v69 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v69)
									if v28 != 0 {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										base.MemoryFill(m, v73, int32(0), v28)
									} else {
									}
									if l2 != 0 {
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										base.MemoryCopy(m, v76+v28, l1, l2)
									} else {
									}
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v29)), 0, 1))) = uint8(v81)
									v85 = v29
									v89 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
								}
								return
							}
						}
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
						v56 = int32(16)
						v60 = F_my_malloc(m, v39, v55<<(uint(v56)%32)|v56)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v60
							if v60 == int32(0) {
							} else {
								v65 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v65)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v39
								v68 = v60
								v69 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v69)
								if v28 != 0 {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryFill(m, v73, int32(0), v28)
								} else {
								}
								if l2 != 0 {
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryCopy(m, v76+v28, l1, l2)
								} else {
								}
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v29)), 0, 1))) = uint8(v81)
								v85 = v29
								v89 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
							}
							return
						}
					}
				}
			}
		} else {
			if v28 != 0 {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				base.MemoryFill(m, v73, int32(0), v28)
			} else {
			}
			if l2 != 0 {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				base.MemoryCopy(m, v76+v28, l1, l2)
			} else {
			}
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v81 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v29)), 0, 1))) = uint8(v81)
			v85 = v29
			v89 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89)), 0, 4))) = v85
			return
		}
	}
}
func F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = l1 + l2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v10+int32(12), l1, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return
L2:
	;
	return
L3:
	;
	if v17 <= int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = l1
	v26 = v17
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	switch v28 {
	case 0:
		goto L14
	case 1, 2, 3, 4, 5, 6, 7, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto L15
	case 8:
		goto L13
	case 9:
		goto L12
	case 10:
		goto L11
	case 13:
		goto L10
	case 26:
		goto L9
	case 39:
		v41 = v28
		goto L8
	default:
		goto L16
	}
L6:
	;
	goto L1
L7:
	;
	v50 = v22 + v26
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v10+int32(12), v50, v14)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L24
	}
L8:
	;
	v43 = F__ZN6String9append_wcEm(m, l0, int32(92))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L20
	}
L9:
	;
	v41 = int32(90)
	goto L8
L10:
	;
	v41 = int32(114)
	goto L8
L11:
	;
	v41 = int32(110)
	goto L8
L12:
	;
	v41 = int32(116)
	goto L8
L13:
	;
	v41 = int32(98)
	goto L8
L14:
	;
	v41 = int32(48)
	goto L8
L15:
	;
	v31 = F__ZN6String9append_wcEm(m, l0, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	if v28 == int32(92) {
		v41 = v28
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	if v31 == int32(0) {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	if v43 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v45 = F__ZN6String9append_wcEm(m, l0, v41)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if v45 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	goto L7
L24:
	;
	if int32(0) < v53 {
		v22 = v50
		v26 = v53
		goto L5
	} else {
		goto L25
	}
L25:
	;
	goto L6
}
func F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	if l3 == l4 {
		v34 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v34
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
		v37 = int32(1)
		v39 = l2 + v37
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v40 != 0 {
			v43 = base.B2i32(base.Ui32(v39) <= base.Ui32(v40))
		} else {
			v43 = v34
		}
		if v43 == int32(0) {
			v49 = v39&int32(-8) + int32(8)
			if base.Ui32(v49) <= base.Ui32(v39) {
				v235 = v37
				return v235
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				if base.Ui32(v49) <= base.Ui32(v40) {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v80 = v54
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if l1 == v89 {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if l2 == v91 {
							v98 = v89
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
							if l2 == int32(0) {
								v98 = v89
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v89, l1, l2)
								} else {
								}
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v98 = v97
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
						if l2 == int32(0) {
							v98 = v89
						} else {
							if l2 != 0 {
								base.MemoryCopy(m, v89, l1, l2)
							} else {
							}
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v98 = v97
						}
					}
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
					return v100
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
					if v55 == int32(1) {
						v58 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v58)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						F_my_free(m, v60)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
							v68 = int32(16)
							v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
								if v72 == int32(0) {
									v235 = v37
									return v235
								} else {
									v77 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
									v80 = v72
									v83 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if l1 == v89 {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if l2 == v91 {
											v98 = v89
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
											if l2 == int32(0) {
												v98 = v89
											} else {
												if l2 != 0 {
													base.MemoryCopy(m, v89, l1, l2)
												} else {
												}
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v98 = v97
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
										if l2 == int32(0) {
											v98 = v89
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v89, l1, l2)
											} else {
											}
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v98 = v97
										}
									}
									v100 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
									return v100
								}
							}
						}
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
						v68 = int32(16)
						v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
							if v72 == int32(0) {
								v235 = v37
								return v235
							} else {
								v77 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
								v80 = v72
								v83 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if l1 == v89 {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if l2 == v91 {
										v98 = v89
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
										if l2 == int32(0) {
											v98 = v89
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v89, l1, l2)
											} else {
											}
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v98 = v97
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
									if l2 == int32(0) {
										v98 = v89
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v89, l1, l2)
										} else {
										}
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v98 = v97
									}
								}
								v100 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
								return v100
							}
						}
					}
				}
			}
		} else {
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if l1 == v89 {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if l2 == v91 {
					v98 = v89
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
					if l2 == int32(0) {
						v98 = v89
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, v89, l1, l2)
						} else {
						}
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v98 = v97
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
				if l2 == int32(0) {
					v98 = v89
				} else {
					if l2 != 0 {
						base.MemoryCopy(m, v89, l1, l2)
					} else {
					}
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v98 = v97
				}
			}
			v100 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
			return v100
		}
	} else {
		if l4 == int32(0) {
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
			v37 = int32(1)
			v39 = l2 + v37
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v40 != 0 {
				v43 = base.B2i32(base.Ui32(v39) <= base.Ui32(v40))
			} else {
				v43 = v34
			}
			if v43 == int32(0) {
				v49 = v39&int32(-8) + int32(8)
				if base.Ui32(v49) <= base.Ui32(v39) {
					v235 = v37
					return v235
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					if base.Ui32(v49) <= base.Ui32(v40) {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v80 = v54
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if l1 == v89 {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if l2 == v91 {
								v98 = v89
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
								if l2 == int32(0) {
									v98 = v89
								} else {
									if l2 != 0 {
										base.MemoryCopy(m, v89, l1, l2)
									} else {
									}
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v98 = v97
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
							if l2 == int32(0) {
								v98 = v89
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v89, l1, l2)
								} else {
								}
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v98 = v97
							}
						}
						v100 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
						return v100
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
						if v55 == int32(1) {
							v58 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v58)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							F_my_free(m, v60)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
								v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
								v68 = int32(16)
								v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
									if v72 == int32(0) {
										v235 = v37
										return v235
									} else {
										v77 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
										v80 = v72
										v83 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if l1 == v89 {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if l2 == v91 {
												v98 = v89
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
												if l2 == int32(0) {
													v98 = v89
												} else {
													if l2 != 0 {
														base.MemoryCopy(m, v89, l1, l2)
													} else {
													}
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v98 = v97
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
											if l2 == int32(0) {
												v98 = v89
											} else {
												if l2 != 0 {
													base.MemoryCopy(m, v89, l1, l2)
												} else {
												}
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v98 = v97
											}
										}
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
										return v100
									}
								}
							}
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
							v68 = int32(16)
							v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
								if v72 == int32(0) {
									v235 = v37
									return v235
								} else {
									v77 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
									v80 = v72
									v83 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if l1 == v89 {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if l2 == v91 {
											v98 = v89
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
											if l2 == int32(0) {
												v98 = v89
											} else {
												if l2 != 0 {
													base.MemoryCopy(m, v89, l1, l2)
												} else {
												}
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v98 = v97
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
										if l2 == int32(0) {
											v98 = v89
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v89, l1, l2)
											} else {
											}
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v98 = v97
										}
									}
									v100 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
									return v100
								}
							}
						}
					}
				}
			} else {
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if l1 == v89 {
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if l2 == v91 {
						v98 = v89
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
						if l2 == int32(0) {
							v98 = v89
						} else {
							if l2 != 0 {
								base.MemoryCopy(m, v89, l1, l2)
							} else {
							}
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v98 = v97
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
					if l2 == int32(0) {
						v98 = v89
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, v89, l1, l2)
						} else {
						}
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v98 = v97
					}
				}
				v100 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
				return v100
			}
		} else {
			if l4 == int32(18519724) {
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
				v37 = int32(1)
				v39 = l2 + v37
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v40 != 0 {
					v43 = base.B2i32(base.Ui32(v39) <= base.Ui32(v40))
				} else {
					v43 = v34
				}
				if v43 == int32(0) {
					v49 = v39&int32(-8) + int32(8)
					if base.Ui32(v49) <= base.Ui32(v39) {
						v235 = v37
						return v235
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
						if base.Ui32(v49) <= base.Ui32(v40) {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v80 = v54
							v83 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if l1 == v89 {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if l2 == v91 {
									v98 = v89
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
									if l2 == int32(0) {
										v98 = v89
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v89, l1, l2)
										} else {
										}
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v98 = v97
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
								if l2 == int32(0) {
									v98 = v89
								} else {
									if l2 != 0 {
										base.MemoryCopy(m, v89, l1, l2)
									} else {
									}
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v98 = v97
								}
							}
							v100 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
							return v100
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
							if v55 == int32(1) {
								v58 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v58)
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								F_my_free(m, v60)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
									v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v68 = int32(16)
									v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
										if v72 == int32(0) {
											v235 = v37
											return v235
										} else {
											v77 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
											v80 = v72
											v83 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if l1 == v89 {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if l2 == v91 {
													v98 = v89
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
													if l2 == int32(0) {
														v98 = v89
													} else {
														if l2 != 0 {
															base.MemoryCopy(m, v89, l1, l2)
														} else {
														}
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v98 = v97
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
												if l2 == int32(0) {
													v98 = v89
												} else {
													if l2 != 0 {
														base.MemoryCopy(m, v89, l1, l2)
													} else {
													}
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v98 = v97
												}
											}
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
											return v100
										}
									}
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
								v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
								v68 = int32(16)
								v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
									if v72 == int32(0) {
										v235 = v37
										return v235
									} else {
										v77 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
										v80 = v72
										v83 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if l1 == v89 {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if l2 == v91 {
												v98 = v89
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
												if l2 == int32(0) {
													v98 = v89
												} else {
													if l2 != 0 {
														base.MemoryCopy(m, v89, l1, l2)
													} else {
													}
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v98 = v97
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
											if l2 == int32(0) {
												v98 = v89
											} else {
												if l2 != 0 {
													base.MemoryCopy(m, v89, l1, l2)
												} else {
												}
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v98 = v97
											}
										}
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
										return v100
									}
								}
							}
						}
					}
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if l1 == v89 {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if l2 == v91 {
							v98 = v89
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
							if l2 == int32(0) {
								v98 = v89
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v89, l1, l2)
								} else {
								}
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v98 = v97
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
						if l2 == int32(0) {
							v98 = v89
						} else {
							if l2 != 0 {
								base.MemoryCopy(m, v89, l1, l2)
							} else {
							}
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v98 = v97
						}
					}
					v100 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
					return v100
				}
			} else {
				v22 = int32(16)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v22)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v22)), 0, 4)))
				if v24 == v27 {
					v34 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
					v37 = int32(1)
					v39 = l2 + v37
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v40 != 0 {
						v43 = base.B2i32(base.Ui32(v39) <= base.Ui32(v40))
					} else {
						v43 = v34
					}
					if v43 == int32(0) {
						v49 = v39&int32(-8) + int32(8)
						if base.Ui32(v49) <= base.Ui32(v39) {
							v235 = v37
							return v235
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							if base.Ui32(v49) <= base.Ui32(v40) {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v80 = v54
								v83 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if l1 == v89 {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if l2 == v91 {
										v98 = v89
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
										if l2 == int32(0) {
											v98 = v89
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v89, l1, l2)
											} else {
											}
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v98 = v97
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
									if l2 == int32(0) {
										v98 = v89
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v89, l1, l2)
										} else {
										}
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v98 = v97
									}
								}
								v100 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
								return v100
							} else {
								v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
								if v55 == int32(1) {
									v58 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v58)
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									F_my_free(m, v60)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v68 = int32(16)
										v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
											if v72 == int32(0) {
												v235 = v37
												return v235
											} else {
												v77 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
												v80 = v72
												v83 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if l1 == v89 {
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													if l2 == v91 {
														v98 = v89
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
														if l2 == int32(0) {
															v98 = v89
														} else {
															if l2 != 0 {
																base.MemoryCopy(m, v89, l1, l2)
															} else {
															}
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v98 = v97
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
													if l2 == int32(0) {
														v98 = v89
													} else {
														if l2 != 0 {
															base.MemoryCopy(m, v89, l1, l2)
														} else {
														}
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v98 = v97
													}
												}
												v100 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
												return v100
											}
										}
									}
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
									v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
									v68 = int32(16)
									v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
										if v72 == int32(0) {
											v235 = v37
											return v235
										} else {
											v77 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
											v80 = v72
											v83 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if l1 == v89 {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if l2 == v91 {
													v98 = v89
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
													if l2 == int32(0) {
														v98 = v89
													} else {
														if l2 != 0 {
															base.MemoryCopy(m, v89, l1, l2)
														} else {
														}
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v98 = v97
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
												if l2 == int32(0) {
													v98 = v89
												} else {
													if l2 != 0 {
														base.MemoryCopy(m, v89, l1, l2)
													} else {
													}
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v98 = v97
												}
											}
											v100 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
											return v100
										}
									}
								}
							}
						}
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if l1 == v89 {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if l2 == v91 {
								v98 = v89
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
								if l2 == int32(0) {
									v98 = v89
								} else {
									if l2 != 0 {
										base.MemoryCopy(m, v89, l1, l2)
									} else {
									}
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v98 = v97
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
							if l2 == int32(0) {
								v98 = v89
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v89, l1, l2)
								} else {
								}
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v98 = v97
							}
						}
						v100 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
						return v100
					}
				} else {
					if l3 != int32(18519724) {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4)))
						v174 = v173 * l2
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v175 != 0 {
							v178 = base.B2i32(base.Ui32(v174) <= base.Ui32(v175))
						} else {
							v178 = int32(0)
						}
						if v178 == int32(0) {
							v181 = int32(1)
							v185 = v174&int32(-8) + int32(8)
							if base.Ui32(v185) <= base.Ui32(v174) {
								v235 = v181
								return v235
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
								if base.Ui32(v185) <= base.Ui32(v175) {
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v214 = v190
									v217 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v217)
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v225 = F_my_convert(m, v224, v174, l4, l1, l2, l3, l5)
									mBase = m.M
									v226 = m.ExcPending
									if v226 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v225
										v235 = int32(0)
										return v235
									}
								} else {
									v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
									if v191 == int32(1) {
										v194 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v194)
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										F_my_free(m, v196)
										mBase = m.M
										v198 = m.ExcPending
										if v198 != 0 {
											return int32(0)
										} else {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v202 = int32(16)
											v206 = F_my_malloc(m, v185, v201<<(uint(v202)%32)|v202)
											mBase = m.M
											v207 = m.ExcPending
											if v207 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v206
												if v206 == int32(0) {
													v235 = v181
													return v235
												} else {
													v211 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v211)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v185
													v214 = v206
													v217 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v217)
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v225 = F_my_convert(m, v224, v174, l4, l1, l2, l3, l5)
													mBase = m.M
													v226 = m.ExcPending
													if v226 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v225
														v235 = int32(0)
														return v235
													}
												}
											}
										}
									} else {
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
										v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
										v202 = int32(16)
										v206 = F_my_malloc(m, v185, v201<<(uint(v202)%32)|v202)
										mBase = m.M
										v207 = m.ExcPending
										if v207 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v206
											if v206 == int32(0) {
												v235 = v181
												return v235
											} else {
												v211 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v211)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v185
												v214 = v206
												v217 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v217)
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v225 = F_my_convert(m, v224, v174, l4, l1, l2, l3, l5)
												mBase = m.M
												v226 = m.ExcPending
												if v226 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v225
													v235 = int32(0)
													return v235
												}
											}
										}
									}
								}
							}
						} else {
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v225 = F_my_convert(m, v224, v174, l4, l1, l2, l3, l5)
							mBase = m.M
							v226 = m.ExcPending
							if v226 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v225
								v235 = int32(0)
								return v235
							}
						}
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
						v32 = base.I32_rem_u_s(l2, v31)
						if v32 != 0 {
							v104 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v104
							v106 = int32(1)
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
							v110 = v109 - v32
							v111 = v110 + l2
							v113 = v111 + v106
							if base.Ui32(v113) <= base.Ui32(v107) {
								v115 = v107
							} else {
								v115 = v104
							}
							if v115 == int32(0) {
								v121 = v113&int32(-8) + int32(8)
								if base.Ui32(v121) <= base.Ui32(v113) {
									v235 = v106
									return v235
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									if base.Ui32(v121) <= base.Ui32(v107) {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v150 = v126
										v153 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v153)
										if v110 != 0 {
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											base.MemoryFill(m, v159, int32(0), v110)
										} else {
										}
										if l2 != 0 {
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											base.MemoryCopy(m, v162+v110, l1, l2)
										} else {
										}
										v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v167 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v111)), 0, 1))) = uint8(v167)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
										return v167
									} else {
										v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
										if v127 == int32(1) {
											v130 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v130)
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											F_my_free(m, v132)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												return int32(0)
											} else {
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v138 = int32(16)
												v142 = F_my_malloc(m, v121, v137<<(uint(v138)%32)|v138)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v142
													if v142 == int32(0) {
														v235 = v106
														return v235
													} else {
														v147 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v147)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v121
														v150 = v142
														v153 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v153)
														if v110 != 0 {
															v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															base.MemoryFill(m, v159, int32(0), v110)
														} else {
														}
														if l2 != 0 {
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															base.MemoryCopy(m, v162+v110, l1, l2)
														} else {
														}
														v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v167 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v111)), 0, 1))) = uint8(v167)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
														return v167
													}
												}
											}
										} else {
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v138 = int32(16)
											v142 = F_my_malloc(m, v121, v137<<(uint(v138)%32)|v138)
											mBase = m.M
											v143 = m.ExcPending
											if v143 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v142
												if v142 == int32(0) {
													v235 = v106
													return v235
												} else {
													v147 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v147)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v121
													v150 = v142
													v153 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v153)
													if v110 != 0 {
														v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														base.MemoryFill(m, v159, int32(0), v110)
													} else {
													}
													if l2 != 0 {
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														base.MemoryCopy(m, v162+v110, l1, l2)
													} else {
													}
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v167 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v111)), 0, 1))) = uint8(v167)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
													return v167
												}
											}
										}
									}
								}
							} else {
								if v110 != 0 {
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryFill(m, v159, int32(0), v110)
								} else {
								}
								if l2 != 0 {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									base.MemoryCopy(m, v162+v110, l1, l2)
								} else {
								}
								v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v167 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v111)), 0, 1))) = uint8(v167)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v111
								return v167
							}
						} else {
							v34 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v34
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l4
							v37 = int32(1)
							v39 = l2 + v37
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v40 != 0 {
								v43 = base.B2i32(base.Ui32(v39) <= base.Ui32(v40))
							} else {
								v43 = v34
							}
							if v43 == int32(0) {
								v49 = v39&int32(-8) + int32(8)
								if base.Ui32(v49) <= base.Ui32(v39) {
									v235 = v37
									return v235
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
									if base.Ui32(v49) <= base.Ui32(v40) {
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v80 = v54
										v83 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if l1 == v89 {
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if l2 == v91 {
												v98 = v89
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
												if l2 == int32(0) {
													v98 = v89
												} else {
													if l2 != 0 {
														base.MemoryCopy(m, v89, l1, l2)
													} else {
													}
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v98 = v97
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
											if l2 == int32(0) {
												v98 = v89
											} else {
												if l2 != 0 {
													base.MemoryCopy(m, v89, l1, l2)
												} else {
												}
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v98 = v97
											}
										}
										v100 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
										return v100
									} else {
										v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
										if v55 == int32(1) {
											v58 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v58)
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											F_my_free(m, v60)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return int32(0)
											} else {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
												v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
												v68 = int32(16)
												v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
													if v72 == int32(0) {
														v235 = v37
														return v235
													} else {
														v77 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
														v80 = v72
														v83 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
														v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if l1 == v89 {
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
															if l2 == v91 {
																v98 = v89
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
																if l2 == int32(0) {
																	v98 = v89
																} else {
																	if l2 != 0 {
																		base.MemoryCopy(m, v89, l1, l2)
																	} else {
																	}
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v98 = v97
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
															if l2 == int32(0) {
																v98 = v89
															} else {
																if l2 != 0 {
																	base.MemoryCopy(m, v89, l1, l2)
																} else {
																}
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v98 = v97
															}
														}
														v100 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
														return v100
													}
												}
											}
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
											v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
											v68 = int32(16)
											v72 = F_my_malloc(m, v49, v67<<(uint(v68)%32)|v68)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
												if v72 == int32(0) {
													v235 = v37
													return v235
												} else {
													v77 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v77)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v49
													v80 = v72
													v83 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v83)
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if l1 == v89 {
														v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if l2 == v91 {
															v98 = v89
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
															if l2 == int32(0) {
																v98 = v89
															} else {
																if l2 != 0 {
																	base.MemoryCopy(m, v89, l1, l2)
																} else {
																}
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																v98 = v97
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
														if l2 == int32(0) {
															v98 = v89
														} else {
															if l2 != 0 {
																base.MemoryCopy(m, v89, l1, l2)
															} else {
															}
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v98 = v97
														}
													}
													v100 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
													return v100
												}
											}
										}
									}
								}
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								if l1 == v89 {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if l2 == v91 {
										v98 = v89
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
										if l2 == int32(0) {
											v98 = v89
										} else {
											if l2 != 0 {
												base.MemoryCopy(m, v89, l1, l2)
											} else {
											}
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v98 = v97
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
									if l2 == int32(0) {
										v98 = v89
									} else {
										if l2 != 0 {
											base.MemoryCopy(m, v89, l1, l2)
										} else {
										}
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v98 = v97
									}
								}
								v100 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v98)), 0, 1))) = uint8(v100)
								return v100
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) float64 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 float64
	_ = v35
	var v37 float64
	_ = v37
	var v40 float64
	_ = v40
	var v44 float64
	_ = v44
	var v49 float64
	_ = v49
	var v50 float64
	_ = v50
	var v51 int32
	_ = v51
	var v57 float64
	_ = v57
	var v60 float64
	_ = v60
	var v64 float64
	_ = v64
	var v72 float64
	_ = v72
	var v75 float64
	_ = v75
	var v78 float64
	_ = v78
	var v81 float64
	_ = v81
	var v84 float64
	_ = v84
	var v96 int32
	_ = v96
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v188 int32
	_ = v188
	var v250 float64
	_ = v250
	var v260 int32
	_ = v260
	var v261 float64
	_ = v261
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 float64
	_ = v299
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v340 float64
	_ = v340
	var v341 float64
	_ = v341
	var v346 float64
	_ = v346
	var v352 float64
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 float64
	_ = v375
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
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
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v435, v435__h uint64
	_, _ = v435, v435__h
	var v439 int32
	_ = v439
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v507 int32
	_ = v507
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 float64
	_ = v532
	var v537 int32
	_ = v537
	var v546 int32
	_ = v546
	var v548 float64
	_ = v548
	var v549 float64
	_ = v549
	var v554 float64
	_ = v554
	var v562 float64
	_ = v562
	var v566 float64
	_ = v566
	var v577 int32
	_ = v577
	var v578 float64
	_ = v578
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v628, v628__h uint64
	_, _ = v628, v628__h
	var v642, v642__h uint64
	_, _ = v642, v642__h
	var v643, v643__h uint64
	_, _ = v643, v643__h
	var v647 int32
	_ = v647
	var v650, v650__h uint64
	_, _ = v650, v650__h
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v735 float64
	_ = v735
	var v737 float64
	_ = v737
	var v739 float64
	_ = v739
	var v743 float64
	_ = v743
	var v744 float64
	_ = v744
	var v749 float64
	_ = v749
	var v780 float64
	_ = v780
	v28 = (l2 + int32(19)) & int32(-8)
	v29 = base.I32_div_u_s(l3, v28)
	if base.Ui32(l3) < base.Ui32(v28) {
		v31 = int32(1)
	} else {
		v31 = v29
	}
	v32 = base.I32_div_u_s(l1, v31)
	v34 = l1 - v32*v31
	v35 = base.F64_convert_i32_u(v34)
	v37 = base.F64_add(v35, float64(1))
	v40 = F_log(m, base.F64_div(v37, float64(2.718281828459045)))
	mBase = m.M
	v44 = F_log(m, base.F64_mul(v37, float64(6.283185307179586)))
	mBase = m.M
	v49 = base.F64_div(base.F64_add(base.F64_mul(v37, v40), base.F64_mul(v44, float64(0.5))), float64(0.6931471805599453))
	v50 = base.F64_add(v49, v49)
	v51 = base.B2i32(base.Ui32(l1) < base.Ui32(v31))
	if v51 == int32(0) {
		v57 = base.F64_add(base.F64_convert_i32_u(v31), float64(1))
		v60 = F_log(m, base.F64_div(v57, float64(2.718281828459045)))
		mBase = m.M
		v64 = F_log(m, base.F64_mul(v57, float64(6.283185307179586)))
		mBase = m.M
		v72 = base.F64_add(base.F64_mul(base.F64_convert_i32_u(v32), base.F64_div(base.F64_add(base.F64_mul(v57, v60), base.F64_mul(v64, float64(0.5))), float64(0.6931471805599453))), v50)
	} else {
		v72 = v50
	}
	if l6 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v51)
	} else {
	}
	v75 = base.F64_mul(l4, v72)
	if base.Ui32(l1) < base.Ui32(v31) {
		v780 = v75
	} else {
		v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
		v81 = base.F64_convert_i32_u(l2)
		v84 = float64(1.52587890625e-05)
		if l5 != 0 {
			v96 = l2 + int32(4)
		} else {
			v96 = l2
		}
		if int32(0) < v32 {
			if base.Ui32(int32(4)) <= base.Ui32(v32) {
				v101, v101__h = base.Simd_p_i32x4_splat(v31)
				v103 = v32 & int32(2147483644)
				v106 = l0
				v107 = v103
				for {
					base.Simd_p_v128_store(m, v106, int32(0), v101, v101__h)
					v132 = v107 - int32(4)
					if v132 != 0 {
						v106 = v106 + int32(16)
						v107 = v132
						continue
					} else {
						break
					}
					break
				}
				if v103 == v32 {
				} else {
					v140 = v103
					v163 = l0 + v140<<(uint(int32(2))%32)
					v164 = v32 - v140
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v31
						v188 = v164 - int32(1)
						if v188 != 0 {
							v163 = v163 + int32(4)
							v164 = v188
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v140 = int32(0)
				v163 = l0 + v140<<(uint(int32(2))%32)
				v164 = v32 - v140
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v31
					v188 = v164 - int32(1)
					if v188 != 0 {
						v163 = v163 + int32(4)
						v164 = v188
						continue
					} else {
						break
					}
					break
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v32<<(uint(int32(2))%32))), 0, 4))) = v34
			if base.Ui32(int32(15)) <= base.Ui32(v32) {
				v250 = base.F64_convert_i32_u(v96)
				v260 = v32
				v261 = float64(0)
				for {
					if v260 <= int32(9) {
						v278 = v260 << (uint(int32(2)) % 32)
						v280 = int32(0)
						v369 = v280
						v371 = l0 + v278
						v375 = v261
						v380 = v278
						v382 = v280
						v389 = l0 + v369
						v391 = v369 + (l0 + int32(4))
						v393 = v371 + int32(1)
						if base.Ui32(v393) < base.Ui32(v391) {
							v395 = v391
						} else {
							v395 = v393
						}
						v397 = v395 + (l0 ^ int32(-1)) - v369
						if base.Ui32(v397) < base.Ui32(int32(12)) {
							v451 = v389
							v456 = int32(0)
							v474 = v451
							v479 = v456
							for {
								v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
								v496 = v495 + v479
								v498 = v474 + int32(4)
								if base.Ui32(v498) <= base.Ui32(v371) {
									v474 = v498
									v479 = v496
									continue
								} else {
									break
								}
								break
							}
							v507 = v496
						} else {
							v400 = int32(2)
							v403 = int32(base.Ui32(v397)>>(uint(v400)%32)) + int32(1)
							v405 = v403 & int32(2147483644)
							v416 = v389
							v417 = v405
							v420, v420__h = 0x0, 0x0
							for {
								v434, v434__h, v435, v435__h = base.Simd_p_fx325(m, v416, v420, v420__h)
								v439 = v417 - int32(4)
								if v439 != 0 {
									v416 = v416 + int32(16)
									v417 = v439
									v420, v420__h = v435, v435__h
									continue
								} else {
									break
								}
								break
							}
							v442, v442__h = base.Simd_p_fx96(m, v435, v435__h)
							__sv1, __sv1__h = base.Simd_p_fx97(m, v442, v442__h)
							v447 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
							if v405 == v403 {
								v507 = v447
							} else {
								v451 = v389 + v405<<(uint(v400)%32)
								v456 = v447
								v474 = v451
								v479 = v456
								for {
									v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
									v496 = v495 + v479
									v498 = v474 + int32(4)
									if base.Ui32(v498) <= base.Ui32(v371) {
										v474 = v498
										v479 = v496
										continue
									} else {
										break
									}
									break
								}
								v507 = v496
							}
						}
						v526 = v369
						v528 = v371
						v530 = v507
						v532 = v375
						v537 = v380
						v546 = v382
					} else {
						v285 = base.I32_div_u_s(v260-int32(10), int32(7))
						v288 = int32(0)
						v293 = v288
						v296 = v285 + int32(1)
						v297 = v288
						v299 = v261
						for {
							v313 = l0 + v293
							v315 = v313 + int32(24)
							v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
							v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(20))), 0, 4)))
							v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(16))), 0, 4)))
							v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(12))), 0, 4)))
							v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(8))), 0, 4)))
							v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(4))), 0, 4)))
							v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
							v338 = v316 + (v319 + (v322 + (v325 + (v328 + (v331 + v332)))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = v338
							v340 = base.F64_convert_i32_u(v338)
							v341 = base.F64_mul(v250, v340)
							v346 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
							v352 = base.F64_add(v299, base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v341, v341), float64(0.000244140625)), v346), base.F64_mul(l4, base.F64_mul(v340, float64(2.807354922057604)))))
							v354 = v293 + int32(28)
							v356 = v297 + int32(7)
							v358 = v296 - int32(1)
							if v358 != 0 {
								v293 = v354
								v296 = v358
								v297 = v356
								v299 = v352
								continue
							} else {
								break
							}
							break
						}
						v360 = v260 << (uint(int32(2)) % 32)
						v361 = l0 + v360
						v365 = v285 + int32(1)
						if base.Ui32(v260) < base.Ui32(v356) {
							v526 = v354
							v528 = v361
							v530 = int32(0)
							v532 = v352
							v537 = v360
							v546 = v365
						} else {
							v369 = v354
							v371 = v361
							v375 = v352
							v380 = v360
							v382 = v365
							v389 = l0 + v369
							v391 = v369 + (l0 + int32(4))
							v393 = v371 + int32(1)
							if base.Ui32(v393) < base.Ui32(v391) {
								v395 = v391
							} else {
								v395 = v393
							}
							v397 = v395 + (l0 ^ int32(-1)) - v369
							if base.Ui32(v397) < base.Ui32(int32(12)) {
								v451 = v389
								v456 = int32(0)
								v474 = v451
								v479 = v456
								for {
									v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
									v496 = v495 + v479
									v498 = v474 + int32(4)
									if base.Ui32(v498) <= base.Ui32(v371) {
										v474 = v498
										v479 = v496
										continue
									} else {
										break
									}
									break
								}
								v507 = v496
							} else {
								v400 = int32(2)
								v403 = int32(base.Ui32(v397)>>(uint(v400)%32)) + int32(1)
								v405 = v403 & int32(2147483644)
								v416 = v389
								v417 = v405
								v420, v420__h = 0x0, 0x0
								for {
									v434, v434__h, v435, v435__h = base.Simd_p_fx325(m, v416, v420, v420__h)
									v439 = v417 - int32(4)
									if v439 != 0 {
										v416 = v416 + int32(16)
										v417 = v439
										v420, v420__h = v435, v435__h
										continue
									} else {
										break
									}
									break
								}
								v442, v442__h = base.Simd_p_fx96(m, v435, v435__h)
								__sv2, __sv2__h = base.Simd_p_fx97(m, v442, v442__h)
								v447 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
								if v405 == v403 {
									v507 = v447
								} else {
									v451 = v389 + v405<<(uint(v400)%32)
									v456 = v447
									v474 = v451
									v479 = v456
									for {
										v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
										v496 = v495 + v479
										v498 = v474 + int32(4)
										if base.Ui32(v498) <= base.Ui32(v371) {
											v474 = v498
											v479 = v496
											continue
										} else {
											break
										}
										break
									}
									v507 = v496
								}
							}
							v526 = v369
							v528 = v371
							v530 = v507
							v532 = v375
							v537 = v380
							v546 = v382
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v530
					v548 = base.F64_convert_i32_u(v530)
					v549 = base.F64_mul(v250, v548)
					v554 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
					v562 = F_log2(m, base.F64_convert_i32_u((v537-v526)>>(uint(int32(2))%32)+int32(1)))
					mBase = m.M
					v566 = base.F64_add(v532, base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v549, v549), float64(0.000244140625)), v554), base.F64_mul(l4, base.F64_mul(v562, v548))))
					if base.Ui32(int32(14)) < base.Ui32(v546) {
						v260 = v546
						v261 = v566
						continue
					} else {
						break
					}
					break
				}
				v577 = v546
				v578 = v566
			} else {
				v577 = v32
				v578 = float64(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v32<<(uint(int32(2))%32))), 0, 4))) = v34
			v250 = base.F64_convert_i32_u(v96)
			v260 = v32
			v261 = float64(0)
			for {
				if v260 <= int32(9) {
					v278 = v260 << (uint(int32(2)) % 32)
					v280 = int32(0)
					v369 = v280
					v371 = l0 + v278
					v375 = v261
					v380 = v278
					v382 = v280
					v389 = l0 + v369
					v391 = v369 + (l0 + int32(4))
					v393 = v371 + int32(1)
					if base.Ui32(v393) < base.Ui32(v391) {
						v395 = v391
					} else {
						v395 = v393
					}
					v397 = v395 + (l0 ^ int32(-1)) - v369
					if base.Ui32(v397) < base.Ui32(int32(12)) {
						v451 = v389
						v456 = int32(0)
						v474 = v451
						v479 = v456
						for {
							v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
							v496 = v495 + v479
							v498 = v474 + int32(4)
							if base.Ui32(v498) <= base.Ui32(v371) {
								v474 = v498
								v479 = v496
								continue
							} else {
								break
							}
							break
						}
						v507 = v496
					} else {
						v400 = int32(2)
						v403 = int32(base.Ui32(v397)>>(uint(v400)%32)) + int32(1)
						v405 = v403 & int32(2147483644)
						v416 = v389
						v417 = v405
						v420, v420__h = 0x0, 0x0
						for {
							v434, v434__h, v435, v435__h = base.Simd_p_fx325(m, v416, v420, v420__h)
							v439 = v417 - int32(4)
							if v439 != 0 {
								v416 = v416 + int32(16)
								v417 = v439
								v420, v420__h = v435, v435__h
								continue
							} else {
								break
							}
							break
						}
						v442, v442__h = base.Simd_p_fx96(m, v435, v435__h)
						__sv3, __sv3__h = base.Simd_p_fx97(m, v442, v442__h)
						v447 = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
						if v405 == v403 {
							v507 = v447
						} else {
							v451 = v389 + v405<<(uint(v400)%32)
							v456 = v447
							v474 = v451
							v479 = v456
							for {
								v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
								v496 = v495 + v479
								v498 = v474 + int32(4)
								if base.Ui32(v498) <= base.Ui32(v371) {
									v474 = v498
									v479 = v496
									continue
								} else {
									break
								}
								break
							}
							v507 = v496
						}
					}
					v526 = v369
					v528 = v371
					v530 = v507
					v532 = v375
					v537 = v380
					v546 = v382
				} else {
					v285 = base.I32_div_u_s(v260-int32(10), int32(7))
					v288 = int32(0)
					v293 = v288
					v296 = v285 + int32(1)
					v297 = v288
					v299 = v261
					for {
						v313 = l0 + v293
						v315 = v313 + int32(24)
						v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
						v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(20))), 0, 4)))
						v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(16))), 0, 4)))
						v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(12))), 0, 4)))
						v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(8))), 0, 4)))
						v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313+int32(4))), 0, 4)))
						v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
						v338 = v316 + (v319 + (v322 + (v325 + (v328 + (v331 + v332)))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = v338
						v340 = base.F64_convert_i32_u(v338)
						v341 = base.F64_mul(v250, v340)
						v346 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
						v352 = base.F64_add(v299, base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v341, v341), float64(0.000244140625)), v346), base.F64_mul(l4, base.F64_mul(v340, float64(2.807354922057604)))))
						v354 = v293 + int32(28)
						v356 = v297 + int32(7)
						v358 = v296 - int32(1)
						if v358 != 0 {
							v293 = v354
							v296 = v358
							v297 = v356
							v299 = v352
							continue
						} else {
							break
						}
						break
					}
					v360 = v260 << (uint(int32(2)) % 32)
					v361 = l0 + v360
					v365 = v285 + int32(1)
					if base.Ui32(v260) < base.Ui32(v356) {
						v526 = v354
						v528 = v361
						v530 = int32(0)
						v532 = v352
						v537 = v360
						v546 = v365
					} else {
						v369 = v354
						v371 = v361
						v375 = v352
						v380 = v360
						v382 = v365
						v389 = l0 + v369
						v391 = v369 + (l0 + int32(4))
						v393 = v371 + int32(1)
						if base.Ui32(v393) < base.Ui32(v391) {
							v395 = v391
						} else {
							v395 = v393
						}
						v397 = v395 + (l0 ^ int32(-1)) - v369
						if base.Ui32(v397) < base.Ui32(int32(12)) {
							v451 = v389
							v456 = int32(0)
							v474 = v451
							v479 = v456
							for {
								v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
								v496 = v495 + v479
								v498 = v474 + int32(4)
								if base.Ui32(v498) <= base.Ui32(v371) {
									v474 = v498
									v479 = v496
									continue
								} else {
									break
								}
								break
							}
							v507 = v496
						} else {
							v400 = int32(2)
							v403 = int32(base.Ui32(v397)>>(uint(v400)%32)) + int32(1)
							v405 = v403 & int32(2147483644)
							v416 = v389
							v417 = v405
							v420, v420__h = 0x0, 0x0
							for {
								v434, v434__h, v435, v435__h = base.Simd_p_fx325(m, v416, v420, v420__h)
								v439 = v417 - int32(4)
								if v439 != 0 {
									v416 = v416 + int32(16)
									v417 = v439
									v420, v420__h = v435, v435__h
									continue
								} else {
									break
								}
								break
							}
							v442, v442__h = base.Simd_p_fx96(m, v435, v435__h)
							__sv4, __sv4__h = base.Simd_p_fx97(m, v442, v442__h)
							v447 = base.Simd_p_i32x4_extract_lane(__sv4, __sv4__h, int32(0))
							if v405 == v403 {
								v507 = v447
							} else {
								v451 = v389 + v405<<(uint(v400)%32)
								v456 = v447
								v474 = v451
								v479 = v456
								for {
									v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
									v496 = v495 + v479
									v498 = v474 + int32(4)
									if base.Ui32(v498) <= base.Ui32(v371) {
										v474 = v498
										v479 = v496
										continue
									} else {
										break
									}
									break
								}
								v507 = v496
							}
						}
						v526 = v369
						v528 = v371
						v530 = v507
						v532 = v375
						v537 = v380
						v546 = v382
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v530
				v548 = base.F64_convert_i32_u(v530)
				v549 = base.F64_mul(v250, v548)
				v554 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
				v562 = F_log2(m, base.F64_convert_i32_u((v537-v526)>>(uint(int32(2))%32)+int32(1)))
				mBase = m.M
				v566 = base.F64_add(v532, base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v549, v549), float64(0.000244140625)), v554), base.F64_mul(l4, base.F64_mul(v562, v548))))
				if base.Ui32(int32(14)) < base.Ui32(v546) {
					v260 = v546
					v261 = v566
					continue
				} else {
					break
				}
				break
			}
			v577 = v546
			v578 = v566
		}
		v598 = l0 + v577<<(uint(int32(2))%32)
		v600 = v598 + int32(1)
		v602 = l0 + int32(4)
		if base.Ui32(v602) < base.Ui32(v600) {
			v604 = v600
		} else {
			v604 = v602
		}
		v605 = l0 ^ int32(-1) + v604
		if base.Ui32(v605) < base.Ui32(int32(12)) {
			v659 = l0
			v660 = int32(0)
			v682 = v659
			v683 = v660
			for {
				v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 0, 4)))
				v704 = v703 + v683
				v706 = v682 + int32(4)
				if base.Ui32(v706) <= base.Ui32(v598) {
					v682 = v706
					v683 = v704
					continue
				} else {
					break
				}
				break
			}
			v711 = v704
		} else {
			v608 = int32(2)
			v611 = int32(base.Ui32(v605)>>(uint(v608)%32)) + int32(1)
			v613 = v611 & int32(2147483644)
			v618 = l0
			v621 = v613
			v628, v628__h = 0x0, 0x0
			for {
				v643, v643__h = base.Simd_p_fx316(m, v618, v628, v628__h)
				v647 = v621 - int32(4)
				if v647 != 0 {
					v618 = v618 + int32(16)
					v621 = v647
					v628, v628__h = v643, v643__h
					continue
				} else {
					break
				}
				break
			}
			v650, v650__h = base.Simd_p_fx96(m, v643, v643__h)
			__sv5, __sv5__h = base.Simd_p_fx97(m, v650, v650__h)
			v655 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
			if v611 == v613 {
				v711 = v655
			} else {
				v659 = l0 + v613<<(uint(v608)%32)
				v660 = v655
				v682 = v659
				v683 = v660
				for {
					v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 0, 4)))
					v704 = v703 + v683
					v706 = v682 + int32(4)
					if base.Ui32(v706) <= base.Ui32(v598) {
						v682 = v706
						v683 = v704
						continue
					} else {
						break
					}
					break
				}
				v711 = v704
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4))) = v711
		v735 = F_log2(m, base.F64_convert_i32_u(v577+int32(1)))
		mBase = m.M
		v737 = base.F64_convert_i32_u(v96)
		v739 = float64(0.000244140625)
		v743 = base.F64_convert_i32_u(v711)
		v744 = base.F64_mul(v737, v743)
		v749 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18584144, 0, 8)))
		v780 = base.F64_add(base.F64_mul(base.F64_ceil(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(l1), v737), v739)), v78), base.F64_add(base.F64_add(base.F64_mul(v78, base.F64_ceil(base.F64_mul(base.F64_mul(v81, v35), v84))), base.F64_add(base.F64_mul(base.F64_mul(v78, base.F64_convert_i32_u(v32)), base.F64_ceil(base.F64_mul(base.F64_mul(v81, base.F64_convert_i32_u(v31)), v84))), v75)), base.F64_add(v578, base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v744, v744), v739), v749), base.F64_mul(l4, base.F64_mul(v735, v743))))))
	}
	return v780
}
