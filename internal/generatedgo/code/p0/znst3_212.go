package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v200 int32
	_ = v200
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v5
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v16 < v5 {
		v19 = v15
	} else {
		v19 = l1
	}
	v20 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(0)
	v26 = F_strtol(m, v19, v11+int32(12), l3)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v21
		if v30 == int32(68) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v35 < int32(0) {
				v38 = v34
			} else {
				v38 = v35
			}
			v40 = v38 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v40) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v200 = m.ExcPending
				if v200 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v40) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v40)
					v67 = v11 + int32(16)
					if v38 == int32(0) {
						v76 = v67
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v35 < int32(0) {
							v74 = v71
						} else {
							v74 = l0
						}
						base.MemoryCopy(m, v67, v74, v38)
						v76 = v67
					}
					v78 = v38 + v76
					v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v80
					v82 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 14, 1))) = uint8(v82)
					v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(6))), 0, 8))) = v87
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
					v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
					if v92 < int32(0) {
						v95 = v89
					} else {
						v95 = v11 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v95)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						v98 = int32(m.ExcTag)
						v99 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v103 = v11 + int32(16)
						v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 11, 1))))
						if v104 < int32(0) {
							v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
							F___wrap_free(m, v108)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v98)
							m.ExcVals[0] = uint64(v99)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v55 = v40 | int32(7)
					v58 = F__Znwm(m, v55+int32(1))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v40
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v55 - int32(2147483647)
						if v38 == int32(0) {
							v76 = v58
						} else {
							v67 = v58
							if v38 == int32(0) {
								v76 = v67
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v35 < int32(0) {
									v74 = v71
								} else {
									v74 = l0
								}
								base.MemoryCopy(m, v67, v74, v38)
								v76 = v67
							}
						}
						v78 = v38 + v76
						v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v80
						v82 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 14, 1))) = uint8(v82)
						v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(6))), 0, 8))) = v87
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
						v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
						if v92 < int32(0) {
							v95 = v89
						} else {
							v95 = v11 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v95)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							v98 = int32(m.ExcTag)
							v99 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v103 = v11 + int32(16)
							v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 11, 1))))
							if v104 < int32(0) {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
								F___wrap_free(m, v108)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v98)
								m.ExcVals[0] = uint64(v99)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
			if v19 == v111 {
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v114 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v114 < int32(0) {
					v117 = v113
				} else {
					v117 = v114
				}
				v119 = v117 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v119) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v200 = m.ExcPending
					if v200 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v119) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))) = uint8(v119)
						v146 = v11 + int32(16)
						if v117 == int32(0) {
							v155 = v146
						} else {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v114 < int32(0) {
								v153 = v150
							} else {
								v153 = l0
							}
							base.MemoryCopy(m, v146, v153, v117)
							v155 = v146
						}
						v157 = v117 + v155
						v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8))) = v159
						v161 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 15, 1))) = uint8(v161)
						v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(7))), 0, 8))) = v166
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
						v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
						if v171 < int32(0) {
							v174 = v168
						} else {
							v174 = v11 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v174)
						mBase = m.M
						v176 = m.ExcPending
						if v176 != 0 {
							v177 = int32(m.ExcTag)
							v178 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v182 = v11 + int32(16)
							v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 11, 1))))
							if v183 < int32(0) {
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
								F___wrap_free(m, v187)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v177)
								m.ExcVals[0] = uint64(v178)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v134 = v119 | int32(7)
						v137 = F__Znwm(m, v134+int32(1))
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v119
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v134 - int32(2147483647)
							if v117 == int32(0) {
								v155 = v137
							} else {
								v146 = v137
								if v117 == int32(0) {
									v155 = v146
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v114 < int32(0) {
										v153 = v150
									} else {
										v153 = l0
									}
									base.MemoryCopy(m, v146, v153, v117)
									v155 = v146
								}
							}
							v157 = v117 + v155
							v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8))) = v159
							v161 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 15, 1))) = uint8(v161)
							v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(7))), 0, 8))) = v166
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
							v171 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 27, 1))))
							if v171 < int32(0) {
								v174 = v168
							} else {
								v174 = v11 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v174)
							mBase = m.M
							v176 = m.ExcPending
							if v176 != 0 {
								v177 = int32(m.ExcTag)
								v178 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v182 = v11 + int32(16)
								v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 11, 1))))
								if v183 < int32(0) {
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
									F___wrap_free(m, v187)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v177)
									m.ExcVals[0] = uint64(v178)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			} else {
				if l2 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v111 - v19
				} else {
				}
				m.G0 = v11 + int32(32)
				return v26
			}
		}
	}
}
func F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int64
	_ = v169
	var v171 int32
	_ = v171
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int64
	_ = v248
	var v250 int32
	_ = v250
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int64
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v291 int32
	_ = v291
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v5
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v19 < v5 {
		v22 = v18
	} else {
		v22 = l1
	}
	v23 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v25
	v28 = v14 + int32(12)
	v29 = m.G0
	v31 = v29 - int32(208)
	m.G0 = v31
	base.MemoryFill(m, v31+int32(8), v25, int32(136))
	v40 = int32(4)
	v41 = v31 + int32(144) | v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 52, 4))) = int32(60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 36, 4))) = int32(64)
	v60 = v22 - v40
	for {
		v65 = v60 + int32(4)
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
		if v66 == int32(0) {
			v73 = int32(0)
		} else {
			v70 = F_wcschr(m, v66)
			mBase = m.M
			v73 = base.B2i32(v70 != int32(0))
		}
		if v73 != 0 {
			v60 = v65
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = v65
	v76 = v31 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 104, 8))) = int64(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 112, 8))) = base.I64_extend_i32_s(v81 - v82)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 100, 4))) = v86
	v100 = F___intscan(m, v31+int32(8), l3, int32(1), int64(2147483648))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		return int32(0)
	} else {
		if v28 != 0 {
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 120, 4)))
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 48, 4)))
			v108 = v104 + (v105 - v106)
			if v108 != 0 {
				v112 = v65 + v108<<(uint(int32(2))%32)
			} else {
				v112 = v22
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v112
		} else {
		}
		m.G0 = v31 + int32(208)
		v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
		if v119 == int32(68) {
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v124 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			if v124 < int32(0) {
				v127 = v123
			} else {
				v127 = v124
			}
			v129 = v127 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v129) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v291 = m.ExcPending
				if v291 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v129) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v129)
					v156 = v14 + int32(16)
					if v127 == int32(0) {
						v165 = v156
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v124 < int32(0) {
							v163 = v160
						} else {
							v163 = l0
						}
						base.MemoryCopy(m, v156, v163, v127)
						v165 = v156
					}
					v167 = v127 + v165
					v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v169
					v171 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 14, 1))) = uint8(v171)
					v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(6))), 0, 8))) = v176
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
					v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
					if v181 < int32(0) {
						v184 = v178
					} else {
						v184 = v14 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v184)
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						v187 = int32(m.ExcTag)
						v188 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v14
						v192 = v14 + int32(16)
						v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 11, 1))))
						if v193 < int32(0) {
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
							F___wrap_free(m, v197)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v187)
							m.ExcVals[0] = uint64(v188)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v144 = v129 | int32(7)
					v147 = F__Znwm(m, v144+int32(1))
					mBase = m.M
					v148 = m.ExcPending
					if v148 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v129
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v147
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v144 - int32(2147483647)
						if v127 == int32(0) {
							v165 = v147
						} else {
							v156 = v147
							if v127 == int32(0) {
								v165 = v156
							} else {
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v124 < int32(0) {
									v163 = v160
								} else {
									v163 = l0
								}
								base.MemoryCopy(m, v156, v163, v127)
								v165 = v156
							}
						}
						v167 = v127 + v165
						v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652387, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v169
						v171 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 14, 1))) = uint8(v171)
						v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652393, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(6))), 0, 8))) = v176
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v181 < int32(0) {
							v184 = v178
						} else {
							v184 = v14 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v184)
						mBase = m.M
						v186 = m.ExcPending
						if v186 != 0 {
							v187 = int32(m.ExcTag)
							v188 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v192 = v14 + int32(16)
							v193 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 11, 1))))
							if v193 < int32(0) {
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
								F___wrap_free(m, v197)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v187)
								m.ExcVals[0] = uint64(v188)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
			if v22 == v200 {
				v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v203 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
				if v203 < int32(0) {
					v206 = v202
				} else {
					v206 = v203
				}
				v208 = v206 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v208) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v291 = m.ExcPending
					if v291 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v208) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v208)
						v235 = v14 + int32(16)
						if v206 == int32(0) {
							v244 = v235
						} else {
							v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v203 < int32(0) {
								v242 = v239
							} else {
								v242 = l0
							}
							base.MemoryCopy(m, v235, v242, v206)
							v244 = v235
						}
						v246 = v206 + v244
						v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v248
						v250 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 15, 1))) = uint8(v250)
						v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(7))), 0, 8))) = v255
						v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
						v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
						if v260 < int32(0) {
							v263 = v257
						} else {
							v263 = v14 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v263)
						mBase = m.M
						v265 = m.ExcPending
						if v265 != 0 {
							v266 = int32(m.ExcTag)
							v267 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v271 = v14 + int32(16)
							v272 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 11, 1))))
							if v272 < int32(0) {
								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4)))
								v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
								F___wrap_free(m, v276)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v266)
								m.ExcVals[0] = uint64(v267)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v223 = v208 | int32(7)
						v226 = F__Znwm(m, v223+int32(1))
						mBase = m.M
						v227 = m.ExcPending
						if v227 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v208
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v226
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v223 - int32(2147483647)
							if v206 == int32(0) {
								v244 = v226
							} else {
								v235 = v226
								if v206 == int32(0) {
									v244 = v235
								} else {
									v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v203 < int32(0) {
										v242 = v239
									} else {
										v242 = l0
									}
									base.MemoryCopy(m, v235, v242, v206)
									v244 = v235
								}
							}
							v246 = v206 + v244
							v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559966, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 8))) = v248
							v250 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 15, 1))) = uint8(v250)
							v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559973, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(7))), 0, 8))) = v255
							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
							v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
							if v260 < int32(0) {
								v263 = v257
							} else {
								v263 = v14 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v263)
							mBase = m.M
							v265 = m.ExcPending
							if v265 != 0 {
								v266 = int32(m.ExcTag)
								v267 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v14
								v271 = v14 + int32(16)
								v272 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 11, 1))))
								if v272 < int32(0) {
									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4)))
									v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
									F___wrap_free(m, v276)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v266)
									m.ExcVals[0] = uint64(v267)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			} else {
				if l2 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = (v200 - v22) >> (uint(int32(2)) % 32)
				} else {
				}
				m.G0 = v14 + int32(32)
				return base.I32_wrap_i64(v100)
			}
		}
	}
}
