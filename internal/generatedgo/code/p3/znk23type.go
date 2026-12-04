package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK23Type_handler_hex_hybrid22Item_decimal_precisionEPK4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v4) <= base.Ui32(int32(7)) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16994888, 1))))
		v8 = v7
	} else {
		v8 = int32(20)
	}
	return v8
}
func F__ZNK23Type_handler_hex_hybrid36Item_func_int_val_fix_length_and_decEP17Item_func_int_val(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18522012)
		v15 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v7
		if base.Ui32(v7) < base.Ui32(int32(10)) {
			v22 = int32(18769788)
		} else {
			v22 = int32(18769812)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v22
		return int32(0)
	}
}
func F__ZNK23Type_handler_hex_hybrid39Item_func_hybrid_field_type_val_decimalEP27Item_func_hybrid_field_typeP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v130 int64
	_ = v130
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	v5 = F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv(m, l1)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		if v10 != 0 {
			v168 = int32(0)
			return v168
		} else {
			v11 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v11)
			if v5 != int64(0) {
				v21 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v5) {
					v27 = v21
					v28 = v5
					for {
						v33 = base.I64_div_u_s(v28, int64(1000000000))
						v35 = v27 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v28) {
							v27 = v35
							v28 = v33
							continue
						} else {
							break
						}
						break
					}
					v41 = v35
					v42 = v33
				} else {
					v41 = v21
					v42 = v5
				}
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if v46 < v41 {
					v49 = v46
					v50 = int32(2)
				} else {
					v49 = v41
					v50 = v11
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
				v53 = int32(9)
				v56 = v49*v53 - v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v56
				if v42 != int64(0) {
					v62 = v56
					v64 = v42
					for {
						v69 = v62 + int32(1)
						v73 = base.I64_div_u_s(v64, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v64) {
							v62 = v69
							v64 = v73
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
				} else {
				}
				if v49 == int32(0) {
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
					v88 = v85 + v49<<(uint(int32(2))%32)
					if v49&int32(1) == int32(0) {
						v103 = v88
						v104 = v5
						v105 = v49
					} else {
						v94 = v88 - int32(4)
						v96 = base.I64_div_u_s(v5, int64(1000000000))
						v99 = v96*int64(3294967296) + v5
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = uint32(v99)
						v103 = v94
						v104 = v96
						v105 = v49 - int32(1)
					}
					if v49 == int32(1) {
					} else {
						v112 = v103 - int32(8)
						v114 = v104
						v115 = v105
						for {
							v119 = base.I64_div_u_s(v114, int64(1000000000))
							v121 = base.I64_div_u_s(v114, int64(1000000000000000000))
							v122 = int64(3294967296)
							v124 = v119 + v121*v122
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = uint32(v124)
							v130 = v119*v122 + v114
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(4))), 0, 4))) = uint32(v130)
							v135 = v115 - int32(2)
							if v135 != 0 {
								v112 = v112 - int32(8)
								v114 = v121
								v115 = v135
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v160 = v50
			} else {
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v145 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v145
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v145)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
				v160 = v145
			}
			if v160&int32(30) != 0 {
				v165 = F__Z25decimal_operation_resultsiPKcS0_(m, v160, int32(8953159), int32(8763149))
				mBase = m.M
				v166 = m.ExcPending
				if v166 != 0 {
					return int32(0)
				} else {
					v168 = l2
					return v168
				}
			} else {
				v168 = l2
				return v168
			}
		}
	}
}
func F__ZNK23Type_handler_int_result13Item_eq_valueEP3THDPK19Type_cmp_attributesP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, l4)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = int32(0)
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 74, 1))))
			if v19 != 0 {
				v30 = v18
			} else {
				if v10 != v16 {
					v30 = v18
				} else {
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 74, 1))))
					if v21&int32(1) != 0 {
						v30 = v18
					} else {
						if int64(0) <= v10 {
							v30 = int32(1)
						} else {
							v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
							v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 10, 1))))
							v30 = base.B2i32(v27 == v28)
						}
					}
				}
			}
			return v30
		}
	}
}
func F__ZNK23Type_handler_int_result19set_comparator_funcEP3THDP14Arg_comparator(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v13 int32
	_ = v13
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
	var v33 int32
	_ = v33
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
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
	var v106 int32
	_ = v106
	var v116 int32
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
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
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
	var v153 int32
	_ = v153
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
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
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
	var v191 int32
	_ = v191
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
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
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
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v10 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 872, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v26 = int32(3357)
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v26
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L12
	}
L6:
	;
	if v21 == int32(2) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v25 = int32(3358)
	goto L9
L8:
	;
	v25 = int32(3357)
	goto L9
L9:
	;
	v26 = v25
	goto L5
L10:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4162, 1))))
	if v136&int32(11) != 0 {
		v174 = v132
		goto L38
	} else {
		goto L39
	}
L11:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v79 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v87 = base.B2i32(v78 == v79) | base.B2i32(v81|v78&int32(1) == v79)
	if v81 != int32(3357) {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v38 != int32(13) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v50 != int32(13) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 112, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v58 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 872, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	v72 = int32(3353)
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v72
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v132 = v76
	goto L10
L22:
	;
	if v67 == int32(2) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v71 = int32(3354)
	goto L25
L24:
	;
	v71 = int32(3353)
	goto L25
L25:
	;
	v72 = v71
	goto L21
L26:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v87^int32(1)|base.B2i32(v81 != int32(3358)) != 0 {
		v132 = v116
		goto L10
	} else {
		goto L36
	}
L27:
	;
	if v87 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 10, 1))))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 10, 1))))
	if v97 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	if v94&int32(1) != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if v94&int32(1) == int32(0) {
		v132 = v95
		goto L10
	} else {
		goto L35
	}
L32:
	;
	v106 = int32(3359)
	goto L34
L33:
	;
	v106 = int32(3360)
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v106
	v132 = v95
	goto L10
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(3361)
	v132 = v95
	goto L10
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 10, 1))))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 10, 1))))
	if v123 == v126 {
		v132 = v116
		goto L10
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(3362)
	v132 = v116
	goto L10
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v174
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4162, 1))))
	if v180&int32(11) != 0 {
		goto L49
	} else {
		goto L50
	}
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 284, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v140)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	if v143 == int32(0) {
		v174 = v132
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 116, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32) int32)(m, v139)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 92, 4)))
	v154 = m.T0[v153].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 116, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	if v149 == v158 {
		v174 = v132
		goto L38
	} else {
		goto L45
	}
L45:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 508, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32, int32) int32)(m, v139, l1, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 860, 4)))
	v169 = m.T0[v168].(func(*base.Module, int32, int32, int32) int32)(m, v164, l1, v166)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v172 = l2 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v164
	v174 = v172
	goto L38
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v218
	return int32(0)
L49:
	;
	v218 = v178
	goto L48
L50:
	;
	goto L51
L51:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 284, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32) int32)(m, v184)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	if v187 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v218 = v178
	goto L48
L54:
	;
	goto L55
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 116, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v183)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 92, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32) int32)(m, v195)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 116, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v198)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v193 == v202 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v218 = v178
	goto L48
L60:
	;
	goto L61
L61:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 508, 4)))
	v208 = m.T0[v207].(func(*base.Module, int32, int32, int32) int32)(m, v183, l1, v205)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 860, 4)))
	v213 = m.T0[v212].(func(*base.Module, int32, int32, int32) int32)(m, v208, l1, v210)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v216 = l2 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v208
	v218 = v216
	goto L48
}
func F__ZNK23Type_handler_int_result25Item_func_between_val_intEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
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
	var v34 int64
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
	var v58 int32
	_ = v58
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v158 int64
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int64
	_ = v172
	v3 = int64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int64(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 1))))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v22)
		if v22 != 0 {
			v158 = v3
			v172 = v158
			return v172
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int64)(m, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int64(0)
			} else {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 10, 1))))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32) int64)(m, v31)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int64(0)
				} else {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10, 1))))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 74, 1))))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 74, 1))))
					if v41 == int32(0) {
						if v39&int32(1) != 0 {
							if v19 == v29 {
								if v19&int32(1) == int32(0) {
									v148 = base.B2i32(v27 <= v15)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v148)
									if v27 <= v15 {
										v158 = v3
									} else {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									}
								} else {
									v125 = base.B2i32(base.Ui64(v27) <= base.Ui64(v15))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v125)
									if v125 == int32(0) {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									} else {
										v158 = v3
									}
								}
								v172 = v158
							} else {
								if int64(0) <= v15 {
									v144 = (v29 ^ int32(1) | base.B2i32(int64(0) <= v27)) & base.B2i32(v27 <= v15)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v144)
									if v144 == int32(0) {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									} else {
										v158 = v3
									}
									v172 = v158
								} else {
									if v19&int32(1) == int32(0) {
										v144 = (v29 ^ int32(1) | base.B2i32(int64(0) <= v27)) & base.B2i32(v27 <= v15)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v144)
										if v144 == int32(0) {
											v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
											v158 = v151
										} else {
											v158 = v3
										}
										v172 = v158
									} else {
										v135 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v135)
										v172 = int64(0)
									}
								}
							}
						} else {
							if v19 == v29 {
								if v19&int32(1) == int32(0) {
									if v27 <= v15 {
										if v19 != v36 {
											v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
										} else {
											v161 = base.B2i32(v15 <= v34)
										}
									} else {
										v161 = int32(0)
									}
								} else {
									if base.Ui64(v27) <= base.Ui64(v15) {
										if v19 == v36 {
											v161 = base.B2i32(base.Ui64(v15) <= base.Ui64(v34))
										} else {
											if int64(0) <= v15 {
												v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
											} else {
												if v19&int32(1) != 0 {
													v161 = int32(0)
												} else {
													v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
												}
											}
										}
									} else {
										v161 = int32(0)
									}
								}
							} else {
								if v19&int32(1)&base.B2i32(v15 < int64(0)) != 0 {
									if v36 == int32(0) {
										if int64(0) <= v15 {
											v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
										} else {
											if v19&int32(1) != 0 {
												v161 = int32(0)
											} else {
												v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
											}
										}
									} else {
										v161 = base.B2i32(base.Ui64(v15) <= base.Ui64(v34))
									}
								} else {
									v58 = int32(0)
									if v15 < v27 {
										v161 = v58
									} else {
										if base.B2i32(v27 < int64(0))&v29 != 0 {
											v161 = v58
										} else {
											if v19 != v36 {
												if int64(0) <= v15 {
													v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
												} else {
													if v19&int32(1) != 0 {
														v161 = int32(0)
													} else {
														v161 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
													}
												}
											} else {
												if v19&int32(1) != 0 {
													v161 = base.B2i32(base.Ui64(v15) <= base.Ui64(v34))
												} else {
													v161 = base.B2i32(v15 <= v34)
												}
											}
										}
									}
								}
							}
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
							v172 = base.I64_extend_i32_u(base.B2i32(v161 != v162))
						}
					} else {
						if v39&int32(1) != 0 {
							v88 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v88)
							v172 = int64(0)
						} else {
							if v19 == v36 {
								if v19&int32(1) == int32(0) {
									v116 = base.B2i32(v15 <= v34)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v116)
									if v116 == int32(0) {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									} else {
										v158 = v3
									}
								} else {
									v96 = base.B2i32(base.Ui64(v15) <= base.Ui64(v34))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v96)
									if v96 == int32(0) {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									} else {
										v158 = v3
									}
								}
							} else {
								if int64(0) <= v15 {
									v112 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v112)
									if v112 == int32(0) {
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									} else {
										v158 = v3
									}
								} else {
									if v19&int32(1) == int32(0) {
										v112 = base.B2i32(v34 < int64(0))&v36 | base.B2i32(v15 <= v34)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v112)
										if v112 == int32(0) {
											v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
											v158 = v151
										} else {
											v158 = v3
										}
									} else {
										v106 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v106)
										v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
										v158 = v151
									}
								}
							}
							v172 = v158
						}
					}
					return v172
				}
			}
		}
	}
}
func F__ZNK23Type_handler_int_result27Item_func_hex_val_str_asciiEP13Item_func_hexP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v15)
		if v15 != 0 {
			v30 = int32(0)
			v31 = v30
			return v31
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
			v22 = F__ZN13Binary_string7set_hexEy(m, l2+int32(4), v9)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					v31 = l2
					return v31
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 880, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, l1, l2)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = v28
						v31 = v30
						return v31
					}
				}
			}
		}
	}
}
func F__ZNK23Type_handler_int_result33Item_func_plus_fix_length_and_decEP14Item_func_plus(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10, 1))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))))
	v8 = v5 | v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 912, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v16)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4)))
		v23 = base.I32_div_u_s(v20, v22)
		v25 = base.B2i32(base.Ui32(v23) < base.Ui32(int32(10)))
		if base.Ui32(v23) < base.Ui32(int32(10)) {
			v26 = int32(18769788)
		} else {
			v26 = int32(18769812)
		}
		if base.Ui32(v23) < base.Ui32(int32(10)) {
			v29 = int32(18769716)
		} else {
			v29 = int32(18769752)
		}
		v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		if v30 != 0 {
			v31 = v26
		} else {
			v31 = v29
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v31
		return int32(0)
	}
}
func F__ZNK23Type_handler_int_result36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v171 int64
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int64
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v194 int32
	_ = v194
	var v200 int64
	_ = v200
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l4 == int32(0) {
		m.G0 = v11 + int32(16)
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 880, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int64)(m, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))))
			if v19 == int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))) = uint8(v25)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v25
				v30 = v17 >> (uint(int64(63)) % 64)
				if v24&int32(1) != 0 {
					v35 = v17
				} else {
					v35 = v17 ^ v30 - v30
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v35
				v41 = (v24 ^ int32(1)) & base.B2i32(v17 < int64(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v41)
				v44 = l3 + int32(512)
				if l3 != 0 {
					v46 = v44
				} else {
					v46 = int32(0)
				}
				if l5&int32(24) != 0 {
					v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
					v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
					if base.Ui64(int64(98991231239999)) < base.Ui64(v52-int64(999999995960)) {
						if base.Ui64(int64(876494160000)) <= base.Ui64(v52) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(2)
							v115 = int32(1)
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v69 = F_number_to_time_only(m, v51, v52, v67, int32(87649415), l4, v46)
							mBase = m.M
							v115 = base.B2i32(v69 != int32(0))
						}
					} else {
						if v51 != 0 {
							if base.Ui64(int64(876494160000)) <= base.Ui64(v52) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(2)
								v115 = int32(1)
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v69 = F_number_to_time_only(m, v51, v52, v67, int32(87649415), l4, v46)
								mBase = m.M
								v115 = base.B2i32(v69 != int32(0))
							}
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v59 = F_number_to_datetime_or_date(m, v52, v57, l4, int64(33554432), v46)
							mBase = m.M
							v115 = base.B2i32(v59 == int64(-1))
						}
					}
				} else {
					if l5&int32(4) != 0 {
						v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
						if base.Ui64(v74) <= base.Ui64(int64(9999999)) {
							v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
							v105 = v77
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v109 = F_number_to_time_only(m, base.I32_extend8_s(v105), v74, v107, int32(838), l4, v46)
							mBase = m.M
							v111 = v109
						} else {
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
							if base.Ui64(int64(99991231235959)) < base.Ui64(v74) {
								v105 = v78
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v109 = F_number_to_time_only(m, base.I32_extend8_s(v105), v74, v107, int32(838), l4, v46)
								mBase = m.M
								v111 = v109
							} else {
								if v78&int32(1) != 0 {
									v105 = v78
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v109 = F_number_to_time_only(m, base.I32_extend8_s(v105), v74, v107, int32(838), l4, v46)
									mBase = m.M
									v111 = v109
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v87 = F_number_to_datetime_or_date(m, v74, v83, l4, base.I64_extend_i32_u(l5&int32(58720256)), v46)
									mBase = m.M
									v111 = base.I32_wrap_i64(int64(base.Ui64(v87) >> (uint(int64(63)) % 64)))
								}
							}
						}
						v115 = base.B2i32(v111 != int32(0))
					} else {
						v91 = int32(1)
						v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
						if v92 == v91 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(2)
							v115 = v91
						} else {
							v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v102 = F_number_to_datetime_or_date(m, v97, v98, l4, base.I64_extend_i32_u(l5&int32(58720256)), v46)
							mBase = m.M
							v115 = base.B2i32(v102 == int64(-1))
						}
					}
				}
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 13, 1))))
				if v117 == int32(1) {
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v120 | int32(1)
				} else {
				}
				if v115 != 0 {
					if l5&int32(4) != 0 {
						v128 = int32(2)
					} else {
						v128 = int32(1)
					}
					if l5&int32(1) != 0 {
						v132 = v128
					} else {
						v132 = int32(-2)
					}
					v133, v133__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l4, int32(16), v133, v133__h)
					base.Simd_p_v128_store(m, l4, int32(0), v133, v133__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = v132
				} else {
				}
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				if v140 == int32(0) {
				} else {
					if v24&int32(1) != 0 {
						v147 = int32(10)
					} else {
						v147 = int32(-10)
					}
					v152 = m.G0
					v154 = v152 - int32(80)
					if int64(0) <= v17 {
						if v17 != int64(0) {
							v171 = v17
							v172 = l3
							v173 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 1))) = uint8(v173)
							v176 = v154 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(v171) {
								v179 = v171
								v182 = v176
								for {
									v187 = v182 - int32(1)
									v189 = base.I64_div_u_s(v179, int64(10))
									v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v179+v189*int64(4294967286)))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v194)
									if base.Ui64(int64(21474836479)) < base.Ui64(v179) {
										v179 = v189
										v182 = v187
										continue
									} else {
										break
									}
									break
								}
								if base.Ui64(v179) < base.Ui64(int64(10)) {
									v231 = v187
								} else {
									v200 = v189
									v203 = v187
									v210 = base.I32_wrap_i64(v200)
									v211 = v203
									for {
										v216 = v211 - int32(1)
										v218 = base.I32_div_u_s(v210, int32(10))
										v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
										if base.Ui32(int32(9)) < base.Ui32(v210) {
											v210 = v218
											v211 = v216
											continue
										} else {
											break
										}
										break
									}
									v231 = v216
								}
							} else {
								v200 = v171
								v203 = v176
								v210 = base.I32_wrap_i64(v200)
								v211 = v203
								for {
									v216 = v211 - int32(1)
									v218 = base.I32_div_u_s(v210, int32(10))
									v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
									if base.Ui32(int32(9)) < base.Ui32(v210) {
										v210 = v218
										v211 = v216
										continue
									} else {
										break
									}
									break
								}
								v231 = v216
							}
							v239 = v172 - int32(1)
							v240 = v231
							for {
								v244 = int32(1)
								v245 = v239 + v244
								v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v246)
								if v246 != 0 {
									v239 = v245
									v240 = v240 + v244
									continue
								} else {
									break
								}
								break
							}
						} else {
							v167 = int32(48)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v167)
						}
					} else {
						if int32(0) <= v147 {
							if v17 != int64(0) {
								v171 = v17
								v172 = l3
								v173 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 1))) = uint8(v173)
								v176 = v154 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v171) {
									v179 = v171
									v182 = v176
									for {
										v187 = v182 - int32(1)
										v189 = base.I64_div_u_s(v179, int64(10))
										v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v179+v189*int64(4294967286)))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v194)
										if base.Ui64(int64(21474836479)) < base.Ui64(v179) {
											v179 = v189
											v182 = v187
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v179) < base.Ui64(int64(10)) {
										v231 = v187
									} else {
										v200 = v189
										v203 = v187
										v210 = base.I32_wrap_i64(v200)
										v211 = v203
										for {
											v216 = v211 - int32(1)
											v218 = base.I32_div_u_s(v210, int32(10))
											v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
											if base.Ui32(int32(9)) < base.Ui32(v210) {
												v210 = v218
												v211 = v216
												continue
											} else {
												break
											}
											break
										}
										v231 = v216
									}
								} else {
									v200 = v171
									v203 = v176
									v210 = base.I32_wrap_i64(v200)
									v211 = v203
									for {
										v216 = v211 - int32(1)
										v218 = base.I32_div_u_s(v210, int32(10))
										v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
										if base.Ui32(int32(9)) < base.Ui32(v210) {
											v210 = v218
											v211 = v216
											continue
										} else {
											break
										}
										break
									}
									v231 = v216
								}
								v239 = v172 - int32(1)
								v240 = v231
								for {
									v244 = int32(1)
									v245 = v239 + v244
									v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v246)
									if v246 != 0 {
										v239 = v245
										v240 = v240 + v244
										continue
									} else {
										break
									}
									break
								}
							} else {
								v167 = int32(48)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v167)
							}
						} else {
							v159 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v159)
							v171 = int64(0) - v17
							v172 = l3 + int32(1)
							v173 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 64, 1))) = uint8(v173)
							v176 = v154 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(v171) {
								v179 = v171
								v182 = v176
								for {
									v187 = v182 - int32(1)
									v189 = base.I64_div_u_s(v179, int64(10))
									v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v179+v189*int64(4294967286)))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v194)
									if base.Ui64(int64(21474836479)) < base.Ui64(v179) {
										v179 = v189
										v182 = v187
										continue
									} else {
										break
									}
									break
								}
								if base.Ui64(v179) < base.Ui64(int64(10)) {
									v231 = v187
								} else {
									v200 = v189
									v203 = v187
									v210 = base.I32_wrap_i64(v200)
									v211 = v203
									for {
										v216 = v211 - int32(1)
										v218 = base.I32_div_u_s(v210, int32(10))
										v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
										if base.Ui32(int32(9)) < base.Ui32(v210) {
											v210 = v218
											v211 = v216
											continue
										} else {
											break
										}
										break
									}
									v231 = v216
								}
							} else {
								v200 = v171
								v203 = v176
								v210 = base.I32_wrap_i64(v200)
								v211 = v203
								for {
									v216 = v211 - int32(1)
									v218 = base.I32_div_u_s(v210, int32(10))
									v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v218*int32(246)+v210)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v224)
									if base.Ui32(int32(9)) < base.Ui32(v210) {
										v210 = v218
										v211 = v216
										continue
									} else {
										break
									}
									break
								}
								v231 = v216
							}
							v239 = v172 - int32(1)
							v240 = v231
							for {
								v244 = int32(1)
								v245 = v239 + v244
								v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v246)
								if v246 != 0 {
									v239 = v245
									v240 = v240 + v244
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
			m.G0 = v11 + int32(16)
			return
		}
	}
}
func F__ZNK23Type_handler_newdecimal10field_typeEv(m *base.Module, l0 int32) int32 {
	return int32(246)
}
func F__ZNK23Type_handler_newdecimal27make_conversion_table_fieldEP11st_mem_rootP5TABLEjPK5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v51 int64
	_ = v51
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	v6 = m.G0
	v8 = F_alloc_root(m, l1, int32(152))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
			v19 = int32(65)
			v23 = int32(base.Ui32(l3)>>(uint(int32(8))%32)) & int32(65535)
			if base.Ui32(v19) <= base.Ui32(v23) {
				v26 = v19
			} else {
				v26 = v23
			}
			v28 = l3 & int32(255)
			v29 = int32(0)
			v36 = (v26 + base.B2i32(v28 != v29) + base.B2i32(v23 != v29)) & int32(65535)
			v38 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16040584)
			v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v51
			v53, v53__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(40), v53, v53__h)
			base.Simd_p_v128_store(m, v8, int32(56), v53, v53__h)
			base.Simd_p_v128_store(m, v8, int32(72), v53, v53__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 103, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 102, 1))) = uint8(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = v36
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 89, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 1))) = uint8(v29)
			base.Simd_p_v128_store(m, v8, int32(116), v53, v53__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 139, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 138, 1))) = uint8(v29)
			v79 = int32(38)
			if base.Ui32(v79) <= base.Ui32(v28) {
				v82 = v79
			} else {
				v82 = v28
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 2))) = uint16(v82)
			v84 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4))) = v84
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 2))) = uint16(v84)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v84
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16949432)
			v106 = int32(1)
			v114 = v36&int32(65535) - base.B2i32(v28 != int32(0)) - v106
			if v114 <= v106 {
				v117 = v106
			} else {
				v117 = v114
			}
			v119 = v117 & int32(65535)
			if base.Ui32(int32(65)) <= base.Ui32(v119) {
				v122 = int32(65)
			} else {
				v122 = v119
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 2))) = uint16(v122)
			v124 = F_decimal_bin_size(m, v122, v82)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = v124
		} else {
		}
		return v8
	}
}
