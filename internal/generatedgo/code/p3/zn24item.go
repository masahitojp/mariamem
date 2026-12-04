package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Item_bool_rowready_func27cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v2 = int32(0)
	v5 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v2)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v18)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v10
	goto L4
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v16 = v14 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v16)
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(0)
	return
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(4))), 0, 4)))
	if v27 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v30 = int32(304)
	v36 = v27*v30 + v22 - v30
	goto L8
L8:
	;
	v39 = F__ZN14Arg_comparatorD2Ev(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	return
L11:
	;
	if v22 != v39 {
		v36 = v36 - int32(304)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
func F__ZN24Item_func_json_key_value18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = int32(14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = int32(8616648)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 1))))
	if v17 == int32(1) {
		v20 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 1))) = uint8(v20)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
		F_my_free(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v28 = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = base.I32_wrap_i64(v12)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35 << (uint(int32(1)) % 32)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 284, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v39)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 205, 1))) = uint8(v44)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v42)
				v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v49 = v47 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v49)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				F_mem_root_dynamic_array_init(m, v51, v44, l0+int32(212), int32(4), v44)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v60 = int32(0)
					v62 = l0 + int32(160)
					F_mem_root_dynamic_array_init(m, v59, v60, v62, int32(20), v60)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v68 = int32(0)
						F_mem_root_dynamic_array_init(m, v67, v68, l0+int32(508), int32(4), v68)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v76 = int32(0)
							F_mem_root_dynamic_array_init(m, v75, v76, l0+int32(612), int32(4), v76)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								v83 = m.G1
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
								v88 = int32(0)
								F_mem_root_dynamic_array_init(m, v87, v88, l0+int32(356), int32(4), v88)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									v95 = int32(0)
									F_mem_root_dynamic_array_init(m, v87, v95, v62, int32(20), v95)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										return int32(0)
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v28 = v10
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = int32(8953159)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = base.I32_wrap_i64(v12)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35 << (uint(int32(1)) % 32)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 284, 4)))
		v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v39)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return int32(0)
		} else {
			v44 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 205, 1))) = uint8(v44)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v42)
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v49 = v47 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v49)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			F_mem_root_dynamic_array_init(m, v51, v44, l0+int32(212), int32(4), v44)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v60 = int32(0)
				v62 = l0 + int32(160)
				F_mem_root_dynamic_array_init(m, v59, v60, v62, int32(20), v60)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v68 = int32(0)
					F_mem_root_dynamic_array_init(m, v67, v68, l0+int32(508), int32(4), v68)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v76 = int32(0)
						F_mem_root_dynamic_array_init(m, v75, v76, l0+int32(612), int32(4), v76)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							v83 = m.G1
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(372))), 0, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
							v88 = int32(0)
							F_mem_root_dynamic_array_init(m, v87, v88, l0+int32(356), int32(4), v88)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v95 = int32(0)
								F_mem_root_dynamic_array_init(m, v87, v95, v62, int32(20), v95)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN24Item_func_json_key_value7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v291 int32
	_ = v291
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v338
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v23)
	v25 = int32(0)
	if v23 != 0 {
		v338 = v25
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v331 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v331)
	v338 = int32(0)
	goto L1
L5:
	;
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(372))), 0, 4)))
	goto L6
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	v42 = F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb(m, l0+int32(128), l0+int32(396), v35, v36, v37, l0+int32(212), v40, int32(1))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
	if v42 != 0 {
		v338 = v25
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v48 = l0 + int32(444)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = v49
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v50 + v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = v57
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 100, 4))) = int32(15991112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 96, 4))) = v53
	goto L10
L10:
	;
	v71 = F_json_read_value(m, v48)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 860, 4)))
	m.T0[v320].(func(*base.Module, int32, int32))(m, v15+int32(8), l0)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L7
	} else {
		goto L78
	}
L12:
	;
	if v71 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v75 = m.G0
	v77 = v75 - int32(16)
	m.G0 = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 96, 4)))
	v80 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v80)
	v85 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	m.G0 = v77 + int32(16)
	if v291 != 0 {
		goto L11
	} else {
		goto L77
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v291 = int32(1)
	goto L14
L16:
	;
	if v85 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L18
L18:
	;
	v101 = F_json_scan_next(m, v48)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L21
	}
L19:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v226 != 0 {
		goto L15
	} else {
		goto L69
	}
L20:
	;
	goto L19
L21:
	;
	if v101 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 96, 4)))
	if v103 < v79 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4)))
	if v105 != int32(1) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	goto L25
L25:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v122 = F_json_read_keyname_chr(m, v48)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L7
	} else {
		goto L27
	}
L26:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v126 != 0 {
		goto L15
	} else {
		goto L29
	}
L27:
	;
	if v122 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v127 = F_json_read_value(m, v48)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	if v127 != 0 {
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 44, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	if v130 <= int32(2) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 96, 4)))
	v134 = F_json_skip_to_level(m, v48, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L7
	} else {
		goto L35
	}
L33:
	;
	v136 = l0 + int32(500)
	goto L34
L34:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v138 = int32(123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v138)
	v143 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	if v134 != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v136 = v48
	goto L34
L37:
	;
	if v143 != 0 {
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v145 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v145)
	v150 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L39
	}
L39:
	;
	if v150 != 0 {
		goto L15
	} else {
		goto L40
	}
L40:
	;
	v154 = F__ZN6String6appendEPKcm(m, l1, int32(8416957), int32(3))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L7
	} else {
		goto L41
	}
L41:
	;
	if v154 != 0 {
		goto L15
	} else {
		goto L42
	}
L42:
	;
	v156 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v156)
	v161 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L7
	} else {
		goto L43
	}
L43:
	;
	if v161 != 0 {
		goto L15
	} else {
		goto L44
	}
L44:
	;
	v165 = F__ZN6String6appendEPKcm(m, l1, int32(8929880), int32(2))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L7
	} else {
		goto L45
	}
L45:
	;
	if v165 != 0 {
		goto L15
	} else {
		goto L46
	}
L46:
	;
	v167 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v167)
	v172 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	if v172 != 0 {
		goto L15
	} else {
		goto L48
	}
L48:
	;
	v175 = F__ZN6String6appendEPKcm(m, l1, v108, v121-v108)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L49
	}
L49:
	;
	if v175 != 0 {
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v177 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v177)
	v182 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	if v182 != 0 {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	v186 = F__ZN6String6appendEPKcm(m, l1, int32(8930938), int32(2))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	if v186 != 0 {
		goto L15
	} else {
		goto L54
	}
L54:
	;
	v188 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v188)
	v193 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L7
	} else {
		goto L55
	}
L55:
	;
	if v193 != 0 {
		goto L15
	} else {
		goto L56
	}
L56:
	;
	v197 = F__ZN6String6appendEPKcm(m, l1, int32(8618693), int32(5))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L7
	} else {
		goto L57
	}
L57:
	;
	if v197 != 0 {
		goto L15
	} else {
		goto L58
	}
L58:
	;
	v199 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v199)
	v204 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	if v204 != 0 {
		goto L15
	} else {
		goto L60
	}
L60:
	;
	v208 = F__ZN6String6appendEPKcm(m, l1, int32(8929880), int32(2))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	if v208 != 0 {
		goto L15
	} else {
		goto L62
	}
L62:
	;
	v211 = F__ZN6String6appendEPKcm(m, l1, v129, v137-v129)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L7
	} else {
		goto L63
	}
L63:
	;
	if v211 != 0 {
		goto L15
	} else {
		goto L64
	}
L64:
	;
	v213 = int32(125)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v213)
	v218 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	if v218 != 0 {
		goto L15
	} else {
		goto L66
	}
L66:
	;
	v222 = F__ZN6String6appendEPKcm(m, l1, int32(8930938), int32(2))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L7
	} else {
		goto L67
	}
L67:
	;
	if v222 == int32(0) {
		goto L18
	} else {
		goto L68
	}
L68:
	;
	goto L15
L69:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v227) < base.Ui32(int32(2)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v264 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v264)
	v270 = F__ZN6String6appendEPKcm(m, l1, v77+int32(4), int32(1))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L7
	} else {
		goto L75
	}
L71:
	;
	v231 = v227 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 104, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 92, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v233, v234, v234+v231, v231, v77+int32(4))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	v243 = v242 - v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v243
	if v234 == v242 {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v247 = v243 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v247
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 104, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 92, 4)))
	v256 = m.T0[v255].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v249, v250, v247+v250, v247, v77+int32(4))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L7
	} else {
		goto L74
	}
L74:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v258 - v250
	goto L70
L75:
	;
	if v270 == int32(0) {
		v291 = int32(0)
		goto L14
	} else {
		goto L76
	}
L76:
	;
	goto L15
L77:
	;
	v338 = l1
	goto L1
L78:
	;
	v323 = int32(0)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v316, v48, v324, v323, int32(1))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L7
	} else {
		goto L79
	}
L79:
	;
	v329 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v329)
	v338 = v323
	goto L1
}
func F__ZN24Item_func_json_objectagg12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(200))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v7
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
		if v11 != 0 {
			v21 = F__ZN8Item_sumC2EP3THDPS_(m, v11, l1, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16715308)
				v25, v25__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v21, int32(176), v25, v25__h)
				v28 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 2))) = uint16(v28)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 1))) = uint8(v28)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4))) = v32
				v34 = int32(123)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v34)
				v37 = v21 + int32(172)
				v41 = F__ZN6String6appendEPKcm(m, v37, v7+int32(15), int32(1))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					v43 = int32(m.ExcTag)
					v44 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN6StringD2Ev(m, v37)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
					} else {
						v49 = F__ZN16Item_basic_valueD2Ev(m, v21)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
						} else {
							{
								m.ExcTag = uint32(v43)
								m.ExcVals[0] = uint64(v44)
								m.ExcPending = 1
							}
						}
					}
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v11
				}
			}
		} else {
			m.G0 = v7 + int32(16)
			return v11
		}
	}
}
func F__ZN24Item_func_json_objectaggD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16715308)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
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
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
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
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN24Item_func_last_insert_id10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4058, 4))) = v8 & int32(-2049)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2320, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	if v59 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v15 == int32(0) {
		v45 = v12
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 1))))
	v51 = v49 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 1))) = uint8(v51)
	goto L1
L4:
	;
	v19 = v7 + int32(120)
	if v15 == v19 {
		v45 = v12
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v23 = v12
	v24 = v15
	goto L6
L6:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))))
	v28 = int32(4)
	v29 = v27 | v28
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 1))) = uint8(v29)
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 1))))
	v33 = v31 | v28
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 1))) = uint8(v33)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	goto L8
L7:
	;
	v45 = v36
	goto L3
L8:
	;
	if v36 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v39 == int32(0) {
		v45 = v36
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v39 != v19 {
		v23 = v36
		v24 = v39
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 1))))
	v62 = v60 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 1))) = uint8(v62)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v64 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, v59)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	return v64
}
func F__ZN24Item_func_pointonsurface7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 float64
	_ = v5
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 float64
	_ = v74
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v77 float64
	_ = v77
	var v79 float64
	_ = v79
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v83 float64
	_ = v83
	var v84 float64
	_ = v84
	var v85 float64
	_ = v85
	var v87 float64
	_ = v87
	var v89 float64
	_ = v89
	var v97 float64
	_ = v97
	var v99 float64
	_ = v99
	var v106 float64
	_ = v106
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
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var __phi425 int32
	_ = __phi425
	var v426 int32
	_ = v426
	var __phi426 int32
	_ = __phi426
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var __phi476 int32
	_ = __phi476
	var v477 int32
	_ = v477
	var __phi477 int32
	_ = __phi477
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v517 int32
	_ = v517
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v560 int32
	_ = v560
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v642 float64
	_ = v642
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 float64
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 float64
	_ = v660
	var v661 int32
	_ = v661
	var v662 float64
	_ = v662
	var v663 int32
	_ = v663
	var v664 float64
	_ = v664
	var v666 int32
	_ = v666
	var v667 float64
	_ = v667
	var v668 float64
	_ = v668
	var v669 float64
	_ = v669
	var v671 float64
	_ = v671
	var v673 float64
	_ = v673
	var v674 float64
	_ = v674
	var v677 int32
	_ = v677
	var v678 float64
	_ = v678
	var v681 float64
	_ = v681
	var v682 float64
	_ = v682
	var v685 float64
	_ = v685
	var v693 float64
	_ = v693
	var v697 float64
	_ = v697
	var v707 float64
	_ = v707
	var v712 float64
	_ = v712
	var v713 float64
	_ = v713
	var v714 int32
	_ = v714
	var v721 float64
	_ = v721
	var v722 int32
	_ = v722
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v753 float64
	_ = v753
	var v754 int32
	_ = v754
	var v755 float64
	_ = v755
	var v756 int32
	_ = v756
	var v757 float64
	_ = v757
	var v759 int32
	_ = v759
	var v760 float64
	_ = v760
	var v761 float64
	_ = v761
	var v762 float64
	_ = v762
	var v764 float64
	_ = v764
	var v766 float64
	_ = v766
	var v767 float64
	_ = v767
	var v770 int32
	_ = v770
	var v771 float64
	_ = v771
	var v772 float64
	_ = v772
	var v774 float64
	_ = v774
	var v775 float64
	_ = v775
	var v778 float64
	_ = v778
	var v786 float64
	_ = v786
	var v791 int32
	_ = v791
	var v792 float64
	_ = v792
	var v795 float64
	_ = v795
	var v797 float64
	_ = v797
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v820 int32
	_ = v820
	var v823 float64
	_ = v823
	var v824 int32
	_ = v824
	var v825 float64
	_ = v825
	var v826 int32
	_ = v826
	var v827 float64
	_ = v827
	var v829 int32
	_ = v829
	var v830 float64
	_ = v830
	var v831 float64
	_ = v831
	var v832 float64
	_ = v832
	var v834 float64
	_ = v834
	var v836 float64
	_ = v836
	var v837 float64
	_ = v837
	var v840 int32
	_ = v840
	var v841 float64
	_ = v841
	var v842 float64
	_ = v842
	var v844 float64
	_ = v844
	var v845 float64
	_ = v845
	var v848 float64
	_ = v848
	var v856 float64
	_ = v856
	var v861 int32
	_ = v861
	var v862 float64
	_ = v862
	var v865 float64
	_ = v865
	var v867 float64
	_ = v867
	var v877 float64
	_ = v877
	var v878 float64
	_ = v878
	var v879 float64
	_ = v879
	var v880 float64
	_ = v880
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v894 int32
	_ = v894
	var v897 float64
	_ = v897
	var v898 int32
	_ = v898
	var v899 float64
	_ = v899
	var v900 int32
	_ = v900
	var v901 float64
	_ = v901
	var v903 int32
	_ = v903
	var v904 float64
	_ = v904
	var v905 float64
	_ = v905
	var v906 float64
	_ = v906
	var v908 float64
	_ = v908
	var v910 float64
	_ = v910
	var v911 float64
	_ = v911
	var v914 int32
	_ = v914
	var v915 float64
	_ = v915
	var v916 float64
	_ = v916
	var v918 float64
	_ = v918
	var v919 float64
	_ = v919
	var v922 float64
	_ = v922
	var v930 float64
	_ = v930
	var v935 int32
	_ = v935
	var v936 float64
	_ = v936
	var v939 float64
	_ = v939
	var v941 float64
	_ = v941
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v964 int32
	_ = v964
	var v967 float64
	_ = v967
	var v968 int32
	_ = v968
	var v969 float64
	_ = v969
	var v970 int32
	_ = v970
	var v971 float64
	_ = v971
	var v973 int32
	_ = v973
	var v974 float64
	_ = v974
	var v975 float64
	_ = v975
	var v976 float64
	_ = v976
	var v978 float64
	_ = v978
	var v980 float64
	_ = v980
	var v981 float64
	_ = v981
	var v984 int32
	_ = v984
	var v985 float64
	_ = v985
	var v986 float64
	_ = v986
	var v988 float64
	_ = v988
	var v989 float64
	_ = v989
	var v992 float64
	_ = v992
	var v1000 float64
	_ = v1000
	var v1005 int32
	_ = v1005
	var v1006 float64
	_ = v1006
	var v1009 float64
	_ = v1009
	var v1011 float64
	_ = v1011
	var v1022 float64
	_ = v1022
	var v1023 float64
	_ = v1023
	var v1025 float64
	_ = v1025
	var v1028 float64
	_ = v1028
	var v1031 float64
	_ = v1031
	var v1037 float64
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1042 float64
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1053 float64
	_ = v1053
	var v1062 float64
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1074 float64
	_ = v1074
	var v1083 float64
	_ = v1083
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1103 float64
	_ = v1103
	var v1112 float64
	_ = v1112
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1163 int32
	_ = v1163
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1171 int32
	_ = v1171
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1187 int32
	_ = v1187
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1244 int32
	_ = v1244
	var v1251 int32
	_ = v1251
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1289 int32
	_ = v1289
	var v1292 int32
	_ = v1292
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1299 int32
	_ = v1299
	var v1310 int32
	_ = v1310
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1341 int32
	_ = v1341
	v3 = int32(0)
	v5 = float64(0)
	v21 = m.G0
	v22 = int32(128)
	v23 = v21 - v22
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 124, 4))) = v3
	v30 = l0 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 116, 4))) = v30
	v33 = l0 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 120, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 96, 4))) = int32(16844016)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v38, l0+v22)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v47, v47__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v23, int32(64), v47, v47__h)
	v50, v50__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v23, int32(48), v50, v50__h)
	v53 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v53)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 74, 1))))
	if v57 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v23 + int32(128)
	return v1341
L4:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	if v1275 != 0 {
		goto L288
	} else {
		goto L289
	}
L5:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	v62 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v23+int32(84), v60, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if v62 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 40, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32) int32)(m, v62, v23+int32(48), v23+int32(44))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v72 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 8)))
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 64, 8)))
	v76 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 8)))
	v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 8)))
	v79 = float64(0.01)
	v80 = base.F64_abs(v74)
	v81 = base.F64_abs(v75)
	if base.F64_gt(v80, v81) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 116, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32) int32)(m, v62, v23+int32(96))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L1
	} else {
		goto L26
	}
L11:
	;
	v83 = v80
	goto L13
L12:
	;
	v83 = v81
	goto L13
L13:
	;
	v84 = base.F64_abs(v76)
	v85 = base.F64_abs(v77)
	if base.F64_gt(v84, v85) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v87 = v84
	goto L16
L15:
	;
	v87 = v85
	goto L16
L16:
	;
	if base.F64_gt(v83, v87) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v89 = v83
	goto L19
L18:
	;
	v89 = v87
	goto L19
L19:
	;
	if base.F64_gt(v89, float64(0.01)) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v97 = v79
	goto L23
L21:
	;
	v106 = v79
	goto L22
L22:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v106), float64(10))
	goto L10
L23:
	;
	v99 = base.F64_mul(v97, float64(10))
	if base.F64_lt(v99, v89) != 0 {
		v97 = v99
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v106 = v99
	goto L22
L25:
	;
	goto L24
L26:
	;
	if v116 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v118 = int32(0)
	v130 = m.G0
	v132 = v130 - int32(768)
	m.G0 = v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = v118
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	if v140 < int32(2) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v616 = l0 + int32(272)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 36, 4))) = v618
	if v618 != 0 {
		goto L201
	} else {
		goto L202
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = v560
	if v560 != 0 {
		goto L182
	} else {
		goto L183
	}
L30:
	;
	v560 = v139
	goto L29
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v140
	v147 = v132
	v148 = v139
	v151 = v140
	goto L33
L33:
	;
	if int32(4) <= v151 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v162 = v147
	v166 = v151
	goto L38
L36:
	;
	v192 = v147
	v196 = v151
	goto L37
L37:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 48, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 48, 4)))
	if v206 != v207 {
		v223 = v207
		v224 = v206
		goto L45
	} else {
		goto L46
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(20))), 0, 4))) = int32(0)
	v181 = int32(base.Ui32(v166) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(16))), 0, 4))) = v181
	v183 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v183)), 0, 4))) = v166 - v181
	v188 = v162 + int32(12)
	if v183 <= v181 {
		v162 = v188
		v166 = v181
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v192 = v188
	v196 = v181
	goto L37
L40:
	;
	goto L39
L41:
	;
	if v196 == int32(2) {
		goto L61
	} else {
		goto L62
	}
L42:
	;
	v240 = v204
	v241 = v148
	goto L41
L43:
	;
	v240 = v148
	v241 = v204
	goto L41
L44:
	;
	if int32(0) <= v213 {
		goto L42
	} else {
		goto L59
	}
L45:
	;
	if base.Ui32(v223) < base.Ui32(v224) {
		goto L54
	} else {
		goto L55
	}
L46:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 52, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 52, 4)))
	if v209 != v210 {
		v223 = v210
		v224 = v209
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 40, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 40, 4)))
	if v212 == v213 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 44, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 44, 4)))
	if v215 == v216 {
		goto L42
	} else {
		goto L51
	}
L49:
	;
	v218 = v213
	v219 = v212
	goto L50
L50:
	;
	if base.Ui32(v219) <= base.Ui32(v218) {
		goto L44
	} else {
		goto L52
	}
L51:
	;
	v218 = v216
	v219 = v215
	goto L50
L52:
	;
	if v212 < int32(0) {
		goto L42
	} else {
		goto L53
	}
L53:
	;
	goto L43
L54:
	;
	if v206 < int32(0) {
		goto L42
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v207 < int32(0) {
		goto L43
	} else {
		goto L58
	}
L57:
	;
	goto L43
L58:
	;
	goto L42
L59:
	;
	goto L43
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = int32(0)
	v336 = v192
	v342 = v330
	goto L101
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4))) = v240
	v325 = v240
	v330 = v241
	v332 = v205
	goto L60
L62:
	;
	goto L63
L63:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 48, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 48, 4)))
	if v248 != v249 {
		v265 = v248
		v266 = v249
		goto L68
	} else {
		goto L69
	}
L64:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v315
	v325 = v315
	v330 = v320
	v332 = v322
	goto L60
L65:
	;
	v315 = v205
	v316 = v240
	v320 = v241
	goto L64
L66:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 48, 4)))
	if v278 != v249 {
		v294 = v278
		v295 = v249
		goto L86
	} else {
		goto L87
	}
L67:
	;
	if int32(0) <= v255 {
		goto L65
	} else {
		goto L82
	}
L68:
	;
	if base.Ui32(v266) < base.Ui32(v265) {
		goto L77
	} else {
		goto L78
	}
L69:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 52, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 52, 4)))
	if v251 != v252 {
		v265 = v251
		v266 = v252
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 40, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 40, 4)))
	if v254 == v255 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 44, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 44, 4)))
	if v257 == v258 {
		goto L65
	} else {
		goto L74
	}
L72:
	;
	v260 = v255
	v261 = v254
	goto L73
L73:
	;
	if base.Ui32(v261) <= base.Ui32(v260) {
		goto L67
	} else {
		goto L75
	}
L74:
	;
	v260 = v258
	v261 = v257
	goto L73
L75:
	;
	if v254 < int32(0) {
		goto L65
	} else {
		goto L76
	}
L76:
	;
	goto L66
L77:
	;
	if v248 < int32(0) {
		goto L65
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	if v249 < int32(0) {
		goto L66
	} else {
		goto L81
	}
L80:
	;
	goto L66
L81:
	;
	goto L65
L82:
	;
	goto L66
L83:
	;
	v315 = v240
	v316 = v205
	v320 = v241
	goto L64
L84:
	;
	v315 = v240
	v316 = v241
	v320 = v205
	goto L64
L85:
	;
	if int32(0) <= v284 {
		goto L83
	} else {
		goto L100
	}
L86:
	;
	if base.Ui32(v295) < base.Ui32(v294) {
		goto L95
	} else {
		goto L96
	}
L87:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 52, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 52, 4)))
	if v280 != v281 {
		v294 = v280
		v295 = v281
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 40, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 40, 4)))
	if v284 == v283 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 44, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 44, 4)))
	if v286 == v287 {
		goto L83
	} else {
		goto L92
	}
L90:
	;
	v289 = v283
	v290 = v284
	goto L91
L91:
	;
	if base.Ui32(v289) <= base.Ui32(v290) {
		goto L85
	} else {
		goto L93
	}
L92:
	;
	v289 = v286
	v290 = v287
	goto L91
L93:
	;
	if v283 < int32(0) {
		goto L83
	} else {
		goto L94
	}
L94:
	;
	goto L84
L95:
	;
	if v278 < int32(0) {
		goto L83
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	if v249 < int32(0) {
		goto L84
	} else {
		goto L99
	}
L98:
	;
	goto L84
L99:
	;
	goto L83
L100:
	;
	goto L84
L101:
	;
	v349 = v336 - int32(12)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	if v350 != int32(1) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	if v350 != 0 {
		v560 = v342
		goto L29
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 48, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 48, 4)))
	if v361 != v362 {
		v381 = v361
		v382 = v362
		goto L109
	} else {
		goto L110
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))) = int32(1)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 4))) = v358
	v147 = v336
	v148 = v332
	v151 = v358
	goto L33
L107:
	;
	v404 = base.B2i32(v402 <= int32(0))
	if v402 <= int32(0) {
		goto L124
	} else {
		goto L125
	}
L108:
	;
	if int32(0) <= v368 {
		goto L121
	} else {
		goto L122
	}
L109:
	;
	if base.Ui32(v382) < base.Ui32(v381) {
		v402 = v361>>(uint(int32(31))%32) | int32(1)
		goto L107
	} else {
		goto L117
	}
L110:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 52, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 52, 4)))
	if v364 != v365 {
		v381 = v364
		v382 = v365
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 40, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 40, 4)))
	if v368 == v367 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 44, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 44, 4)))
	if v371 == v372 {
		v402 = int32(0)
		goto L107
	} else {
		goto L115
	}
L113:
	;
	v374 = v367
	v375 = v368
	goto L114
L114:
	;
	if base.Ui32(v374) <= base.Ui32(v375) {
		goto L108
	} else {
		goto L116
	}
L115:
	;
	v374 = v371
	v375 = v372
	goto L114
L116:
	;
	v402 = v367>>(uint(int32(31))%32) | int32(1)
	goto L107
L117:
	;
	if int32(0) <= v362 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v392 = int32(-1)
	goto L120
L119:
	;
	v392 = int32(1)
	goto L120
L120:
	;
	v402 = v392
	goto L107
L121:
	;
	v397 = int32(-1)
	goto L123
L122:
	;
	v397 = int32(1)
	goto L123
L123:
	;
	v402 = v397
	goto L107
L124:
	;
	v405 = v342
	goto L126
L125:
	;
	v405 = v360
	goto L126
L126:
	;
	if v402 <= int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v406 = v360
	goto L129
L128:
	;
	v406 = v342
	goto L129
L129:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	if v407 == int32(0) {
		v540 = v406
		v542 = v405
		goto L130
	} else {
		goto L131
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4))) = v542
	v336 = v349
	v342 = v406
	goto L101
L131:
	;
	v411 = v406
	v412 = v407
	v413 = v405
	goto L132
L132:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 48, 4)))
	__phi425 = v411
	__phi426 = v412
	v425 = __phi425
	v426 = __phi426
	goto L134
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4))) = v426
	v336 = v349
	v342 = v406
	goto L101
L134:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 48, 4)))
	if v437 == v423 {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v413
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	if v472 != 0 {
		goto L158
	} else {
		goto L159
	}
L136:
	;
	goto L135
L137:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	if v466 != 0 {
		__phi425 = v426
		__phi426 = v466
		v425 = __phi425
		v426 = __phi426
		goto L134
	} else {
		goto L157
	}
L138:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 40, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 40, 4)))
	if v449 == v450 {
		goto L148
	} else {
		goto L149
	}
L139:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 52, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 52, 4)))
	if v439 == v440 {
		goto L138
	} else {
		goto L142
	}
L140:
	;
	v442 = v423
	v443 = v437
	goto L141
L141:
	;
	if base.Ui32(v443) < base.Ui32(v442) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v442 = v439
	v443 = v440
	goto L141
L143:
	;
	if int32(0) <= v423 {
		goto L137
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	if v437 < int32(0) {
		goto L137
	} else {
		goto L147
	}
L146:
	;
	goto L136
L147:
	;
	goto L136
L148:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 44, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 44, 4)))
	if v452 == v453 {
		goto L136
	} else {
		goto L151
	}
L149:
	;
	v455 = v449
	v456 = v450
	goto L150
L150:
	;
	if base.Ui32(v456) < base.Ui32(v455) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v455 = v452
	v456 = v453
	goto L150
L152:
	;
	if int32(0) <= v449 {
		goto L137
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	if int32(0) <= v450 {
		goto L136
	} else {
		goto L156
	}
L155:
	;
	goto L136
L156:
	;
	goto L137
L157:
	;
	v540 = v426
	v542 = v413
	goto L130
L158:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 48, 4)))
	__phi476 = v472
	__phi477 = v413
	v476 = __phi476
	v477 = __phi477
	goto L161
L159:
	;
	v528 = v413
	goto L160
L160:
	;
	goto L133
L161:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 48, 4)))
	if v487 != v473 {
		v503 = v473
		v504 = v487
		goto L167
	} else {
		goto L168
	}
L162:
	;
	v528 = v476
	goto L160
L163:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	if v524 != 0 {
		__phi476 = v524
		__phi477 = v476
		v476 = __phi476
		v477 = __phi477
		goto L161
	} else {
		goto L181
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v426
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	if v517 == int32(0) {
		v540 = v426
		v542 = v476
		goto L130
	} else {
		goto L180
	}
L165:
	;
	if v487 < int32(0) {
		goto L163
	} else {
		goto L179
	}
L166:
	;
	if int32(0) <= v493 {
		goto L164
	} else {
		goto L178
	}
L167:
	;
	if base.Ui32(v503) <= base.Ui32(v504) {
		goto L165
	} else {
		goto L176
	}
L168:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 52, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 52, 4)))
	if v489 != v490 {
		v503 = v489
		v504 = v490
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 40, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 40, 4)))
	if v492 == v493 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 44, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 44, 4)))
	if v495 == v496 {
		goto L164
	} else {
		goto L173
	}
L171:
	;
	v498 = v492
	v499 = v493
	goto L172
L172:
	;
	if base.Ui32(v498) <= base.Ui32(v499) {
		goto L166
	} else {
		goto L174
	}
L173:
	;
	v498 = v495
	v499 = v496
	goto L172
L174:
	;
	if int32(0) <= v492 {
		goto L163
	} else {
		goto L175
	}
L175:
	;
	goto L164
L176:
	;
	if int32(0) <= v473 {
		goto L163
	} else {
		goto L177
	}
L177:
	;
	goto L164
L178:
	;
	goto L163
L179:
	;
	goto L164
L180:
	;
	v411 = v426
	v412 = v517
	v413 = v476
	goto L132
L181:
	;
	goto L162
L182:
	;
	v574 = v560
	goto L185
L183:
	;
	goto L184
L184:
	;
	m.G0 = v132 + int32(768)
	goto L28
L185:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 12, 4)))
	if v580 != 0 {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	goto L184
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 56, 4))) = int32(0)
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 12, 4)))
	if v574 == v583 {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L189
L189:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 16, 4)))
	if v589 != 0 {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 12, 4))) = v585
	goto L192
L191:
	;
	goto L192
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 16, 4))) = int32(0)
	goto L189
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 56, 4))) = int32(0)
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 12, 4)))
	if v574 == v592 {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	goto L195
L195:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	if v598 != 0 {
		v574 = v598
		goto L185
	} else {
		goto L199
	}
L196:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 12, 4))) = v594
	goto L198
L197:
	;
	goto L198
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 16, 4))) = int32(0)
	goto L195
L199:
	;
	goto L186
L200:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	if v628 != 0 {
		goto L207
	} else {
		goto L208
	}
L201:
	;
	v620 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 48, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 32, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 28, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 44, 4))) = l0 + int32(312)
	goto L203
L202:
	;
	goto L203
L203:
	;
	goto L200
L204:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	if v1209 != 0 {
		goto L272
	} else {
		goto L273
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
	v1123 = int32(4)
	v1127 = F__ZN13Binary_string7reserveEmm(m, l1+v1123, v1123, int32(512))
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L1
	} else {
		goto L264
	}
L206:
	;
	v1094 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1094)
	v1103 = base.F64_mul(base.F64_add(v1037, v1031), float64(0.5))
	v1112 = v713
	goto L205
L207:
	;
	v642 = v5
	v643 = v3
	goto L210
L208:
	;
	v1074 = v5
	v1083 = v5
	goto L209
L209:
	;
	v1090 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v1090 == int32(0) {
		v1103 = v1074
		v1112 = v1083
		goto L205
	} else {
		goto L263
	}
L210:
	;
	v649 = F__ZN19Gcalc_scan_iterator4stepEv(m, v616)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L1
	} else {
		goto L212
	}
L211:
	;
	v1074 = v1053
	v1083 = v1062
	goto L209
L212:
	;
	if v649 != 0 {
		goto L4
	} else {
		goto L213
	}
L213:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	if v651 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v1187 = int32(0)
	goto L204
L215:
	;
	goto L216
L216:
	;
	v655 = F__ZNK19Gcalc_scan_iterator5get_yEv(m, v616)
	mBase = m.M
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 36, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4, 4)))
	if v657 == int32(1) {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	if v1069 != 0 {
		v642 = v1062
		v643 = v1063
		goto L210
	} else {
		goto L262
	}
L218:
	;
	if base.F64_le(v707, float64(1e-11)) != 0 {
		v1053 = v707
		v1062 = v642
		v1063 = v643
		goto L217
	} else {
		goto L225
	}
L219:
	;
	v660 = float64(0)
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 16, 4)))
	v662 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 24, 8)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 8, 4)))
	v664 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 24, 8)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 20, 4)))
	v667 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 32, 8)))
	v668 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 32, 8)))
	v669 = base.F64_sub(v667, v668)
	v671 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 32, 8)))
	v673 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 24, 8)))
	v674 = base.F64_sub(v673, v662)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 12, 4)))
	v678 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 24, 8)))
	v681 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 32, 8)))
	v682 = base.F64_sub(v681, v671)
	v685 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v662, v664), v669), base.F64_mul(base.F64_sub(v668, v671), v674)), base.F64_sub(base.F64_mul(base.F64_sub(v678, v664), v669), base.F64_mul(v682, v674)))
	if base.F64_lt(v685, v660) != 0 {
		v693 = v660
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	v697 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 32, 8)))
	v707 = base.F64_sub(v697, v655)
	goto L218
L222:
	;
	v707 = base.F64_sub(base.F64_add(base.F64_mul(v682, v693), v671), v655)
	goto L218
L223:
	;
	if base.F64_gt(v685, float64(1)) == int32(0) {
		v693 = v685
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v693 = float64(1)
	goto L222
L225:
	;
	v712 = F__ZNK19Gcalc_scan_iterator5get_yEv(m, v616)
	mBase = m.M
	v713 = base.F64_add(base.F64_mul(v707, float64(0.5)), v712)
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if v714 == int32(0) {
		v1053 = v707
		v1062 = v713
		v1063 = v643
		goto L217
	} else {
		goto L226
	}
L226:
	;
	v721 = v707
	v722 = v714
	v731 = v643
	goto L227
L227:
	;
	if v731 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v1053 = v1042
	v1062 = v713
	v1063 = v1041
	goto L217
L229:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 20, 4)))
	v739 = v23 + int32(32)
	v741 = v23 + int32(24)
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 4, 4)))
	if v750 == int32(1) {
		goto L233
	} else {
		goto L234
	}
L230:
	;
	v1041 = v722
	v1042 = v721
	goto L231
L231:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	if v1048 != 0 {
		v721 = v1042
		v722 = v1048
		v731 = v1041
		goto L227
	} else {
		goto L261
	}
L232:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 24, 4)))
	v809 = v23 + int32(16)
	v811 = v23 + int32(8)
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 4, 4)))
	if v820 == int32(1) {
		goto L240
	} else {
		goto L241
	}
L233:
	;
	v753 = float64(0)
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 16, 4)))
	v755 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 24, 8)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 8, 4)))
	v757 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 24, 8)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 20, 4)))
	v760 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 32, 8)))
	v761 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 32, 8)))
	v762 = base.F64_sub(v760, v761)
	v764 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 32, 8)))
	v766 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 24, 8)))
	v767 = base.F64_sub(v766, v755)
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 12, 4)))
	v771 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 24, 8)))
	v772 = base.F64_sub(v771, v757)
	v774 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 32, 8)))
	v775 = base.F64_sub(v774, v764)
	v778 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v755, v757), v762), base.F64_mul(base.F64_sub(v761, v764), v767)), base.F64_sub(base.F64_mul(v772, v762), base.F64_mul(v775, v767)))
	if base.F64_lt(v778, v753) != 0 {
		v786 = v753
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L235
L235:
	;
	v795 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 8))) = v795
	v797 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 0, 8))) = v797
	goto L232
L236:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 8))) = base.F64_add(base.F64_mul(v772, v786), v757)
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 8, 4)))
	v792 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 0, 8))) = base.F64_add(base.F64_mul(v775, v786), v792)
	goto L232
L237:
	;
	if base.F64_gt(v778, float64(1)) == int32(0) {
		v786 = v778
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v786 = float64(1)
	goto L236
L239:
	;
	v877 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	v878 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v879 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	v880 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 20, 4)))
	v883 = v23 + int32(32)
	v885 = v23 + int32(24)
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 4, 4)))
	if v894 == int32(1) {
		goto L247
	} else {
		goto L248
	}
L240:
	;
	v823 = float64(0)
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 16, 4)))
	v825 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 24, 8)))
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 8, 4)))
	v827 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 24, 8)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 20, 4)))
	v830 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 32, 8)))
	v831 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 32, 8)))
	v832 = base.F64_sub(v830, v831)
	v834 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 32, 8)))
	v836 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 24, 8)))
	v837 = base.F64_sub(v836, v825)
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 12, 4)))
	v841 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 24, 8)))
	v842 = base.F64_sub(v841, v827)
	v844 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 32, 8)))
	v845 = base.F64_sub(v844, v834)
	v848 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v825, v827), v832), base.F64_mul(base.F64_sub(v831, v834), v837)), base.F64_sub(base.F64_mul(v842, v832), base.F64_mul(v845, v837)))
	if base.F64_lt(v848, v823) != 0 {
		v856 = v823
		goto L243
	} else {
		goto L244
	}
L241:
	;
	goto L242
L242:
	;
	v865 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 8))) = v865
	v867 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 8))) = v867
	goto L239
L243:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809)), 0, 8))) = base.F64_add(base.F64_mul(v842, v856), v827)
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 8, 4)))
	v862 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 8))) = base.F64_add(base.F64_mul(v845, v856), v862)
	goto L239
L244:
	;
	if base.F64_gt(v848, float64(1)) == int32(0) {
		v856 = v848
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v856 = float64(1)
	goto L243
L246:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 24, 4)))
	v953 = v23 + int32(16)
	v955 = v23 + int32(8)
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 4, 4)))
	if v964 == int32(1) {
		goto L254
	} else {
		goto L255
	}
L247:
	;
	v897 = float64(0)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 16, 4)))
	v899 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 24, 8)))
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 8, 4)))
	v901 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 24, 8)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 20, 4)))
	v904 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 32, 8)))
	v905 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 32, 8)))
	v906 = base.F64_sub(v904, v905)
	v908 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 32, 8)))
	v910 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 24, 8)))
	v911 = base.F64_sub(v910, v899)
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 12, 4)))
	v915 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 24, 8)))
	v916 = base.F64_sub(v915, v901)
	v918 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 32, 8)))
	v919 = base.F64_sub(v918, v908)
	v922 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v899, v901), v906), base.F64_mul(base.F64_sub(v905, v908), v911)), base.F64_sub(base.F64_mul(v916, v906), base.F64_mul(v919, v911)))
	if base.F64_lt(v922, v897) != 0 {
		v930 = v897
		goto L250
	} else {
		goto L251
	}
L248:
	;
	goto L249
L249:
	;
	v939 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 8))) = v939
	v941 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 8))) = v941
	goto L246
L250:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 8))) = base.F64_add(base.F64_mul(v916, v930), v901)
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 8, 4)))
	v936 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 8))) = base.F64_add(base.F64_mul(v919, v930), v936)
	goto L246
L251:
	;
	if base.F64_gt(v922, float64(1)) == int32(0) {
		v930 = v922
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v930 = float64(1)
	goto L250
L253:
	;
	v1022 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8)))
	v1023 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v1025 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	v1028 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	v1031 = base.F64_add(v1022, base.F64_div(base.F64_mul(base.F64_sub(v713, v1023), base.F64_sub(v1025, v1022)), base.F64_sub(v1028, v1023)))
	v1037 = base.F64_add(v880, base.F64_div(base.F64_mul(base.F64_sub(v713, v878), base.F64_sub(v879, v880)), base.F64_sub(v877, v878)))
	if base.F64_gt(base.F64_sub(v1031, v1037), float64(1e-11)) != 0 {
		goto L206
	} else {
		goto L260
	}
L254:
	;
	v967 = float64(0)
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 16, 4)))
	v969 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 24, 8)))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 8, 4)))
	v971 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 24, 8)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 20, 4)))
	v974 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 32, 8)))
	v975 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 32, 8)))
	v976 = base.F64_sub(v974, v975)
	v978 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 32, 8)))
	v980 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 24, 8)))
	v981 = base.F64_sub(v980, v969)
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 12, 4)))
	v985 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 24, 8)))
	v986 = base.F64_sub(v985, v971)
	v988 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 32, 8)))
	v989 = base.F64_sub(v988, v978)
	v992 = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(v969, v971), v976), base.F64_mul(base.F64_sub(v975, v978), v981)), base.F64_sub(base.F64_mul(v986, v976), base.F64_mul(v989, v981)))
	if base.F64_lt(v992, v967) != 0 {
		v1000 = v967
		goto L257
	} else {
		goto L258
	}
L255:
	;
	goto L256
L256:
	;
	v1009 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 8))) = v1009
	v1011 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 8))) = v1011
	goto L253
L257:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 8))) = base.F64_add(base.F64_mul(v986, v1000), v971)
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 8, 4)))
	v1006 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 8))) = base.F64_add(base.F64_mul(v989, v1000), v1006)
	goto L253
L258:
	;
	if base.F64_gt(v992, float64(1)) == int32(0) {
		v1000 = v992
		goto L257
	} else {
		goto L259
	}
L259:
	;
	v1000 = float64(1)
	goto L257
L260:
	;
	v1041 = int32(0)
	v1042 = v1037
	goto L231
L261:
	;
	goto L228
L262:
	;
	goto L211
L263:
	;
	v1187 = int32(0)
	goto L204
L264:
	;
	if v1127 != 0 {
		goto L4
	} else {
		goto L265
	}
L265:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129+v1130)), 0, 4))) = v1133
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1136 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1135 + v1136
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1144 = F__ZN13Binary_string11realloc_rawEm(m, l1+v1136, v1141+int32(22))
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L1
	} else {
		goto L266
	}
L266:
	;
	if v1144 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1148+v1141+int32(21))), 0, 1))) = uint8(v1152)
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1155 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1154 + v1155
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154+v1158)), 0, 1))) = uint8(v1155)
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1162+v1163)), 0, 4))) = v1155
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1169 = v1167 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1169
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171+v1169)), 0, 8))) = v1103
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1175 = int32(8)
	v1176 = v1174 + v1175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1176
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178+v1176)), 0, 8))) = v1112
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1181 + v1175
	goto L269
L268:
	;
	goto L269
L269:
	;
	if v1144 != 0 {
		goto L4
	} else {
		goto L270
	}
L270:
	;
	v1187 = l1
	goto L204
L271:
	;
	v1244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 60, 4))) = v1244
	goto L285
L272:
	;
	v1210 = m.G0
	v1212 = v1210 - int32(16)
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	if v1213 != 0 {
		goto L275
	} else {
		goto L276
	}
L273:
	;
	goto L274
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = l0 + int32(192)
	goto L271
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 0, 4))) = int32(0)
	goto L277
L276:
	;
	goto L277
L277:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 12, 4))) = v1216
	if v1216 == int32(0) {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 0, 4))) = v1231
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v1233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = int32(0)
	goto L274
L279:
	;
	v1230 = v1212 + int32(12)
	goto L278
L280:
	;
	goto L281
L281:
	;
	v1223 = v1216
	goto L282
L282:
	;
	v1226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 0, 4)))
	if v1226 != 0 {
		v1223 = v1226
		goto L282
	} else {
		goto L284
	}
L283:
	;
	v1230 = v1223
	goto L278
L284:
	;
	goto L283
L285:
	;
	F__ZN19Gcalc_scan_iterator5resetEv(m, v616)
	mBase = m.M
	v1251 = m.ExcPending
	if v1251 != 0 {
		goto L1
	} else {
		goto L286
	}
L286:
	;
	v1341 = v1187
	goto L3
L287:
	;
	v1310 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v1310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v1310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 60, 4))) = v1310
	goto L301
L288:
	;
	v1276 = m.G0
	v1278 = v1276 - int32(16)
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	if v1279 != 0 {
		goto L291
	} else {
		goto L292
	}
L289:
	;
	goto L290
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = l0 + int32(192)
	goto L287
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279)), 0, 4))) = int32(0)
	goto L293
L292:
	;
	goto L293
L293:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 12, 4))) = v1282
	if v1282 == int32(0) {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 0, 4))) = v1297
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v1299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = int32(0)
	goto L290
L295:
	;
	v1296 = v1278 + int32(12)
	goto L294
L296:
	;
	goto L297
L297:
	;
	v1289 = v1282
	goto L298
L298:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4)))
	if v1292 != 0 {
		v1289 = v1292
		goto L298
	} else {
		goto L300
	}
L299:
	;
	v1296 = v1289
	goto L294
L300:
	;
	goto L299
L301:
	;
	F__ZN19Gcalc_scan_iterator5resetEv(m, l0+int32(272))
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L1
	} else {
		goto L302
	}
L302:
	;
	v1320 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1320)
	v1341 = v3
	goto L3
}
func F__ZN24Item_func_pointonsurfaceD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN24Item_func_pointonsurfaceD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN24Item_func_regexp_replace7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb(m, l0, l1, int32(0))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v6, v6__h = 0x0, 0x0
	v7 = int32(0)
	v8 = m.G0
	v9 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))))
	v18 = v16 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))) = uint16(v18)
	v21 = F_thd_alloc(m, l1, int32(12))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v23 = int32(m.ExcTag)
		v24 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v27 = F__ZN16Item_basic_valueD2Ev(m, v9)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
		} else {
			{
				m.ExcTag = uint32(v23)
				m.ExcVals[0] = uint64(v24)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v21
		if v21 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = l2
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = l3
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = l4
		} else {
		}
		v40 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v40)
		v42 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v42
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
		v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 70, 2))))
		v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
		v51 = int32(39)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 2))) = uint16(v51)
		v53 = int32(18521900)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v53
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = int32(18486656)
		v57 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v57
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 2))) = uint16(v40)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 8))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16544520)
		v65, v65__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(152), v65, v65__h)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 2))) = uint16(v57)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 180, 4))) = v53
		base.Simd_p_v128_store(m, v9, int32(184), v6, v6__h)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 200, 2))) = uint16(v57)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 224, 2))) = uint16(v57)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = v53
		base.Simd_p_v128_store(m, v9, int32(208), v6, v6__h)
		v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 70, 2))))
		v85 = v82 | (v48 | (v50 | v49))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 70, 2))) = uint16(v85)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 228, 4))) = v53
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 248, 2))) = uint16(v57)
		base.Simd_p_v128_store(m, v9, int32(232), v6, v6__h)
		return v9
	}
}
func F__ZN24Item_func_unix_timestamp31check_valid_arguments_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v5 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v12 = v3
	v13 = v3
	goto L4
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v12)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(1)
L6:
	;
	v42 = v13 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v42) < base.Ui32(v43) {
		v12 = v12 + int32(4)
		v13 = v42
		goto L4
	} else {
		goto L13
	}
L7:
	;
	return int32(0)
L8:
	;
	if v19 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v12)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	if v32 != int32(7) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	return int32(0)
L13:
	;
	goto L5
}
func F__ZN24Item_sum_percentile_cont17setup_window_funcEP3THDP11Window_spec(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v40 int32
	_ = v40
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 508, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, v12, l1, v8)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v16
			if v16 == int32(0) {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
				v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, v21)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 868, 4)))
					m.T0[v29].(func(*base.Module, int32, int32))(m, v26, v27)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 92, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v32)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 508, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, v35, l1, v32)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v39
								if v39 == int32(0) {
									return
								} else {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 860, 4)))
									v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, v39, l1, v44)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 868, 4)))
										m.T0[v52].(func(*base.Module, int32, int32))(m, v49, v50)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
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
func F__ZN24Item_sum_percentile_cont5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v15 int32
	_ = v15
	var v17, v17__h uint64
	_, _ = v17, v17__h
	v3 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v3)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 880, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 880, 4)))
		m.T0[v12].(func(*base.Module, int32))(m, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			v15 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 2))) = uint16(v15)
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(176), v17, v17__h)
			return
		}
	}
}
func F__ZN24Item_sum_percentile_disc11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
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
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	if v4 != int64(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 == int32(0) {
				v22 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v24, l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return v27
				}
			} else {
				v18 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
				return int32(0)
			}
		}
	} else {
		v18 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
		return int32(0)
	}
}
func F__ZN24Item_sum_percentile_disc8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	if v6 != int64(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 348, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				v24 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, v26, l1, l2, l3)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					return v29
				}
			} else {
				v20 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
				return v20
			}
		}
	} else {
		v20 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
		return v20
	}
}
