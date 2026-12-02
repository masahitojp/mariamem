package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	v2 = int32(0)
	if l0 != 0 {
		v8 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			v10 = int32(27585032)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4))) = v8
			if v11 != 0 {
				if v11 == int32(0) {
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v17 == int32(0) {
					} else {
						v21 = F_malloc_usable_size(m, v11)
						mBase = m.M
						v24 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v21))
					}
				}
				F_dlfree(m, v11)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585036, 0, 4))) = l0
			v29 = l0 & int32(3)
			if base.Ui32(int32(4)) <= base.Ui32(l0) {
				v37 = int32(12)
				v39 = v2
				for {
					v42 = int32(27585032)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					v47 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v37-int32(12))), 0, 4))) = v47
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v37-int32(8))), 0, 4))) = v47
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					v59 = int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v37-v59)), 0, 4))) = v47
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v37)), 0, 4))) = v47
					v71 = v39 + v59
					if l0&int32(-4) != v71 {
						v37 = v37 + int32(16)
						v39 = v71
						continue
					} else {
						break
					}
					break
				}
				if v29 == int32(0) {
				} else {
					v79 = v71
					v85 = v29
					v86 = v79 << (uint(int32(2)) % 32)
					for {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v86)), 0, 4))) = int32(0)
						v99 = v85 - int32(1)
						if v99 != 0 {
							v85 = v99
							v86 = v86 + int32(4)
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v79 = v2
				v85 = v29
				v86 = v79 << (uint(int32(2)) % 32)
				for {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v86)), 0, 4))) = int32(0)
					v99 = v85 - int32(1)
					if v99 != 0 {
						v85 = v99
						v86 = v86 + int32(4)
						continue
					} else {
						break
					}
					break
				}
			}
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585040, 0, 4)))
			if v108 == int32(0) {
			} else {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
				v113 = l0 - int32(1)
				if l0&v113 == int32(0) {
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					v184 = v111 & v113
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v184<<(uint(int32(2))%32))), 0, 4))) = int32(27585040)
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
					if v190 == int32(0) {
					} else {
						v196 = v190
						v197 = v108
						v198 = v184
						for {
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
							v203 = v202 & (l0 - int32(1))
							if v198 == v203 {
								v226 = v196
								v227 = v198
							} else {
								v206 = v203 << (uint(int32(2)) % 32)
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
								v209 = v206 + v208
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
								if v210 != 0 {
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v211
									v213 = int32(27585032)
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v206)), 0, 4)))
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v217
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+v206)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4))) = v196
									v226 = v197
									v227 = v198
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v197
									v226 = v196
									v227 = v203
								}
							}
							v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
							if v229 != 0 {
								v196 = v229
								v197 = v226
								v198 = v227
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					if base.Ui32(l0) <= base.Ui32(v111) {
						v118 = base.I32_rem_u_s(v111, l0)
						v119 = v118
					} else {
						v119 = v111
					}
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v119<<(uint(int32(2))%32))), 0, 4))) = int32(27585040)
					v129 = v108
					v130 = v119
					for {
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
						if v134 == int32(0) {
							break
						} else {
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
							if base.Ui32(l0) <= base.Ui32(v137) {
								v139 = base.I32_rem_u_s(v137, l0)
								v140 = v139
							} else {
								v140 = v137
							}
							if v140 == v130 {
								v129 = v134
								continue
							} else {
								v143 = v140 << (uint(int32(2)) % 32)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
								v146 = v143 + v145
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
								if v147 != 0 {
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v148
									v150 = int32(27585032)
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+v143)), 0, 4)))
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v154
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+v143)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v134
									continue
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v129
									v129 = v134
									v130 = v140
									continue
								}
								continue
							}
							continue
						}
						break
					}
				}
			}
			return
		}
	} else {
		v162 = int32(27585032)
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585032, 0, 4))) = int32(0)
		if v163 != 0 {
			if v163 == int32(0) {
			} else {
				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v170 == int32(0) {
				} else {
					v174 = F_malloc_usable_size(m, v163)
					mBase = m.M
					v177 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v174))
				}
			}
			F_dlfree(m, v163)
			mBase = m.M
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585036, 0, 4))) = int32(0)
		return
	}
}
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 float32
	_ = v144
	var v145 int32
	_ = v145
	var v148 float32
	_ = v148
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 float32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	v6 = int32(0)
	v15 = m.G0
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v18 = int32(1540483477)
	v19 = base.I32_wrap_i64(v16) * v18
	v20 = int32(24)
	v33 = base.I32_wrap_i64(int64(base.Ui64(v16)>>(uint(int64(32))%64))) * v18
	v39 = ((int32(base.Ui32(v19)>>(uint(v20)%32))^v19)*v18^int32(-561034072))*v18 ^ (int32(base.Ui32(v33)>>(uint(v20)%32))^v33)*v18
	v44 = (int32(base.Ui32(v39)>>(uint(int32(13))%32)) ^ v39) * v18
	v47 = int32(base.Ui32(v44)>>(uint(int32(15))%32)) ^ v44
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v48 == v6 {
		v128 = v6
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v294
	return
L2:
	;
	v135 = F__Znwm(m, int32(24))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L33
	} else {
		goto L34
	}
L3:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v52 = int32(1)
	v55 = base.I32_popcnt(v48)
	if base.Ui32(v55) <= base.Ui32(v52) {
		v60 = v47 & (v48 - v52)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v60<<(uint(int32(2))%32))), 0, 4)))
	if v64 == int32(0) {
		v128 = v60
		goto L2
	} else {
		goto L7
	}
L5:
	;
	if base.Ui32(v47) < base.Ui32(v48) {
		v60 = v47
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v59 = base.I32_rem_u_s(v47, v48)
	v60 = v59
	goto L4
L7:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v67 == int32(0) {
		v128 = v60
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(v55) < base.Ui32(int32(2)) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v76 = v67
	goto L12
L10:
	;
	goto L11
L11:
	;
	v98 = v67
	goto L21
L12:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v47 != v88 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v128 = v60
	goto L2
L14:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v95 != 0 {
		v76 = v95
		goto L12
	} else {
		goto L20
	}
L15:
	;
	if v88&(v48-int32(1)) != v60 {
		v128 = v60
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8)))
	if v92 != v16 {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	v294 = v76
	v306 = int32(0)
	goto L1
L20:
	;
	goto L13
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v47 != v110 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v128 = v60
	goto L2
L23:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v119 != 0 {
		v98 = v119
		goto L21
	} else {
		goto L32
	}
L24:
	;
	if base.Ui32(v48) <= base.Ui32(v110) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
	if v116 != v16 {
		goto L23
	} else {
		goto L31
	}
L27:
	;
	v113 = base.I32_rem_u_s(v110, v48)
	v114 = v113
	goto L29
L28:
	;
	v114 = v110
	goto L29
L29:
	;
	if v114 != v60 {
		v128 = v60
		goto L2
	} else {
		goto L30
	}
L30:
	;
	goto L23
L31:
	;
	v294 = v98
	v306 = int32(0)
	goto L1
L32:
	;
	goto L22
L33:
	;
	return
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(0)
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 8))) = v140
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 8))) = v142
	v144 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v148 = base.F32_convert_i32_u(v145 + int32(1))
	if v48 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v254 = v251 + v250<<(uint(int32(2))%32)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v255 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L36:
	;
	if base.F32_lt(base.F32_mul(v144, base.F32_convert_i32_u(v48)), v148) == int32(0) {
		v248 = v48
		v250 = v128
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L41
L39:
	;
	goto L38
L40:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v240 = v238 - int32(1)
	if v238&v240 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L41:
	;
	v155 = int32(1)
	v165 = base.B2i32(v48&(v48-v155) != int32(0)) | base.B2i32(base.Ui32(v48) < base.Ui32(int32(3))) | v48<<(uint(v155)%32)
	v168 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(v148, v144)))
	if base.Ui32(v168) < base.Ui32(v165) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L40
L43:
	;
	v219 = int32(m.ExcTag)
	v220 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v135 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L44:
	;
	if base.Ui32(v182) <= base.Ui32(v181) {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v170 = v165
	goto L47
L46:
	;
	v170 = v168
	goto L47
L47:
	;
	if v170 == int32(1) {
		v181 = v48
		v182 = int32(2)
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v170&(v170-int32(1)) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v181 = v48
	v182 = v170
	goto L44
L50:
	;
	goto L51
L51:
	;
	v178 = F__ZNSt3__212__next_primeEm(m, v170)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v181 = v180
	v182 = v178
	goto L44
L53:
	;
	if base.Ui32(v181) <= base.Ui32(v182) {
		goto L40
	} else {
		goto L56
	}
L54:
	;
	v213 = v182
	goto L55
L55:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m, l1, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L43
	} else {
		goto L69
	}
L56:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v187 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v190 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(v185), v187)))
	if base.Ui32(v181) < base.Ui32(int32(3)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if base.Ui32(v208) < base.Ui32(v182) {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v206 = F__ZNSt3__212__next_primeEm(m, v190)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L43
	} else {
		goto L64
	}
L59:
	;
	if base.Ui32(int32(1)) < base.Ui32(base.I32_popcnt(v181)) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v196 = int32(1)
	if base.Ui32(v190) < base.Ui32(int32(2)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v205 = v190
	goto L63
L62:
	;
	v205 = v196 << (uint(int32(32)-base.I32_clz(v190-v196)) % 32)
	goto L63
L63:
	;
	v208 = v205
	goto L57
L64:
	;
	v208 = v206
	goto L57
L65:
	;
	v210 = v182
	goto L67
L66:
	;
	v210 = v208
	goto L67
L67:
	;
	if base.Ui32(v181) <= base.Ui32(v210) {
		goto L40
	} else {
		goto L68
	}
L68:
	;
	v213 = v210
	goto L55
L69:
	;
	goto L42
L70:
	;
	{
		m.ExcTag = uint32(v219)
		m.ExcVals[0] = uint64(v220)
		m.ExcPending = 1
	}
	goto L33
L71:
	;
	F_dlfree(m, v135)
	mBase = m.M
	goto L70
L72:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v226 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v230 = F_malloc_usable_size(m, v135)
	mBase = m.M
	v233 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v230))
	goto L71
L74:
	;
	v248 = v238
	v250 = v47 & v240
	goto L35
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v47) < base.Ui32(v238) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v248 = v238
	v250 = v47
	goto L35
L78:
	;
	goto L79
L79:
	;
	v246 = base.I32_rem_u_s(v47, v238)
	v248 = v238
	v250 = v246
	goto L35
L80:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v288 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v287 + v288
	v294 = v135
	v306 = v288
	goto L1
L81:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v258
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = l1 + int32(8)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	if v264 == int32(0) {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v135
	goto L80
L84:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4)))
	v269 = v248 - int32(1)
	if v248&v269 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v276<<(uint(int32(2))%32))), 0, 4))) = v135
	goto L80
L86:
	;
	v276 = v267 & v269
	goto L85
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(v267) < base.Ui32(v248) {
		v276 = v267
		goto L85
	} else {
		goto L89
	}
L89:
	;
	v275 = base.I32_rem_u_s(v267, v248)
	v276 = v275
	goto L85
}
