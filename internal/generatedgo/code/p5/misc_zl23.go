package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	if l1 == int32(-1) {
		v282 = int32(0)
		v284 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
		m.G0 = v19 + int32(16)
		return v282
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v28 = int32(0)
		v30 = F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m, v26, l1, int32(2), l3, v28, v28)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v30 == int32(0) {
				v282 = int32(0)
				v284 = v5
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
				m.G0 = v19 + int32(16)
				return v282
			} else {
				v37 = int32(0)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
				v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
				v45 = base.B2i32(v37 <= v43)
				if v37 <= v43 {
					v46 = int32(-137)
				} else {
					v46 = int32(-132)
				}
				v47 = v39 + v46
				if v37 <= v43 {
					v50 = int32(-125)
				} else {
					v50 = int32(-120)
				}
				v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
				v54 = int32(8)
				v58 = v53<<(uint(v54)%32) | int32(base.Ui32(v53)>>(uint(v54)%32))
				v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(46))), 0, 2))))
				v69 = int32(65535)
				v70 = (v50 + v58 - (v62<<(uint(v54)%32) | int32(base.Ui32(v62)>>(uint(v54)%32)))) & v69
				v71 = int32(54)
				v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v71)), 0, 2))))
				v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v71)), 0, 2))))
				v90 = (v83<<(uint(v54)%32) | int32(base.Ui32(v83)>>(uint(v54)%32))) & v69
				v94 = int32(2)
				v99 = v47 - (v70 + int32(base.Ui32(((v73<<(uint(v54)%32)|int32(base.Ui32(v73)>>(uint(v54)%32)))&v69+v90)<<(uint(int32(1))%32)+v94)>>(uint(v94)%32)))
				if base.Ui32(v99) <= base.Ui32(v47) {
					v102 = v99
				} else {
					v102 = int32(0)
				}
				v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(40))), 0, 2))))
				v106 = int32(8)
				v113 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 42, 1))))
				if int32(0) <= v113 {
					v116 = int32(-125)
				} else {
					v116 = int32(-120)
				}
				v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(46))), 0, 2))))
				v121 = int32(8)
				v128 = (v105<<(uint(v106)%32) | int32(base.Ui32(v105)>>(uint(v106)%32)) + v116 - (v120<<(uint(v121)%32) | int32(base.Ui32(v120)>>(uint(v121)%32)))) & int32(65535)
				if base.Ui32(v102) < base.Ui32(v128) {
					v282 = v37
					v284 = v5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
					m.G0 = v19 + int32(16)
					return v282
				} else {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
					if v130 == int32(0) {
						v172 = v39
						v173 = v43
						v174 = v58
						v178 = base.B2i32(int32(0) <= v173)
						if int32(0) <= v173 {
							v179 = int32(-137)
						} else {
							v179 = int32(-132)
						}
						v180 = v172 + v179
						if int32(0) <= v173 {
							v185 = int32(-125)
						} else {
							v185 = int32(-120)
						}
						v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
						v188 = int32(8)
						v198 = int32(2)
						v203 = v180 - (v174&int32(65535) + v185 + int32(base.Ui32(((v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v198)>>(uint(v198)%32)))
						if base.Ui32(v203) <= base.Ui32(v180) {
							v206 = v203
						} else {
							v206 = int32(0)
						}
						if base.Ui32(v206) < base.Ui32(v128) {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
							if v208 != 0 {
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
								v212 = F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m, v30, v26, v210, l3, int32(1))
								mBase = m.M
								v213 = m.ExcPending
								if v213 != 0 {
									return int32(0)
								} else {
									v228 = v212
									v229 = int32(0)
									if v228 != 0 {
										v282 = v229
										v284 = v229
									} else {
										v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
										v237 = base.B2i32(int32(0) <= v235)
										if int32(0) <= v235 {
											v238 = int32(-137)
										} else {
											v238 = int32(-132)
										}
										v239 = v232 + v238
										if int32(0) <= v235 {
											v242 = int32(-125)
										} else {
											v242 = int32(-120)
										}
										v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
										v246 = int32(8)
										v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
										v265 = int32(2)
										v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
										if base.Ui32(v270) <= base.Ui32(v239) {
											v273 = v270
										} else {
											v273 = int32(0)
										}
										if base.Ui32(v273) < base.Ui32(v128) {
											v282 = v229
											v284 = v229
										} else {
											v282 = int32(1)
											v284 = v30
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
									m.G0 = v19 + int32(16)
									return v282
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v26
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v30
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
								v219 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 42, 1))))
								if int32(0) <= v219 {
									v222 = int32(101)
								} else {
									v222 = int32(99)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v216 + v222
								v225 = F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m, v19, l3)
								mBase = m.M
								v226 = m.ExcPending
								if v226 != 0 {
									return int32(0)
								} else {
									v228 = v225
									v229 = int32(0)
									if v228 != 0 {
										v282 = v229
										v284 = v229
									} else {
										v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
										v237 = base.B2i32(int32(0) <= v235)
										if int32(0) <= v235 {
											v238 = int32(-137)
										} else {
											v238 = int32(-132)
										}
										v239 = v232 + v238
										if int32(0) <= v235 {
											v242 = int32(-125)
										} else {
											v242 = int32(-120)
										}
										v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
										v246 = int32(8)
										v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
										v265 = int32(2)
										v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
										if base.Ui32(v270) <= base.Ui32(v239) {
											v273 = v270
										} else {
											v273 = int32(0)
										}
										if base.Ui32(v273) < base.Ui32(v128) {
											v282 = v229
											v284 = v229
										} else {
											v282 = int32(1)
											v284 = v30
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
									m.G0 = v19 + int32(16)
									return v282
								}
							}
						} else {
							v282 = int32(1)
							v284 = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
							m.G0 = v19 + int32(16)
							return v282
						}
					} else {
						v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 2))))
						if v133 != 0 {
							v172 = v39
							v173 = v43
							v174 = v58
							v178 = base.B2i32(int32(0) <= v173)
							if int32(0) <= v173 {
								v179 = int32(-137)
							} else {
								v179 = int32(-132)
							}
							v180 = v172 + v179
							if int32(0) <= v173 {
								v185 = int32(-125)
							} else {
								v185 = int32(-120)
							}
							v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
							v188 = int32(8)
							v198 = int32(2)
							v203 = v180 - (v174&int32(65535) + v185 + int32(base.Ui32(((v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v198)>>(uint(v198)%32)))
							if base.Ui32(v203) <= base.Ui32(v180) {
								v206 = v203
							} else {
								v206 = int32(0)
							}
							if base.Ui32(v206) < base.Ui32(v128) {
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
								if v208 != 0 {
									v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
									v212 = F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m, v30, v26, v210, l3, int32(1))
									mBase = m.M
									v213 = m.ExcPending
									if v213 != 0 {
										return int32(0)
									} else {
										v228 = v212
										v229 = int32(0)
										if v228 != 0 {
											v282 = v229
											v284 = v229
										} else {
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
											v237 = base.B2i32(int32(0) <= v235)
											if int32(0) <= v235 {
												v238 = int32(-137)
											} else {
												v238 = int32(-132)
											}
											v239 = v232 + v238
											if int32(0) <= v235 {
												v242 = int32(-125)
											} else {
												v242 = int32(-120)
											}
											v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
											v246 = int32(8)
											v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
											v265 = int32(2)
											v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
											if base.Ui32(v270) <= base.Ui32(v239) {
												v273 = v270
											} else {
												v273 = int32(0)
											}
											if base.Ui32(v273) < base.Ui32(v128) {
												v282 = v229
												v284 = v229
											} else {
												v282 = int32(1)
												v284 = v30
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
										m.G0 = v19 + int32(16)
										return v282
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v26
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v30
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
									v219 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 42, 1))))
									if int32(0) <= v219 {
										v222 = int32(101)
									} else {
										v222 = int32(99)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v216 + v222
									v225 = F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m, v19, l3)
									mBase = m.M
									v226 = m.ExcPending
									if v226 != 0 {
										return int32(0)
									} else {
										v228 = v225
										v229 = int32(0)
										if v228 != 0 {
											v282 = v229
											v284 = v229
										} else {
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
											v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
											v237 = base.B2i32(int32(0) <= v235)
											if int32(0) <= v235 {
												v238 = int32(-137)
											} else {
												v238 = int32(-132)
											}
											v239 = v232 + v238
											if int32(0) <= v235 {
												v242 = int32(-125)
											} else {
												v242 = int32(-120)
											}
											v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
											v246 = int32(8)
											v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
											v265 = int32(2)
											v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
											if base.Ui32(v270) <= base.Ui32(v239) {
												v273 = v270
											} else {
												v273 = int32(0)
											}
											if base.Ui32(v273) < base.Ui32(v128) {
												v282 = v229
												v284 = v229
											} else {
												v282 = int32(1)
												v284 = v30
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
										m.G0 = v19 + int32(16)
										return v282
									}
								}
							} else {
								v282 = int32(1)
								v284 = v30
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
								m.G0 = v19 + int32(16)
								return v282
							}
						} else {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741952, 0, 4)))
							if v136 == int32(0) {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								v157 = v140
							} else {
								v142 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(144), 4)))))
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								v145 = v144 - v142
								v146 = int32(100)
								v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741956, 0, 4)))
								v152 = base.I32_div_u_s((v146-v148)*v144, v146)
								if base.Ui32(v152) < base.Ui32(v145) {
									v154 = v145
								} else {
									v154 = v152
								}
								v157 = v154
							}
							if base.Ui32(v157) <= base.Ui32(v128+v70) {
								v282 = v37
								v284 = v5
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
								m.G0 = v19 + int32(16)
								return v282
							} else {
								v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
								v163 = int32(8)
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
								v172 = v169
								v173 = v170
								v174 = v162<<(uint(v163)%32) | int32(base.Ui32(v162)>>(uint(v163)%32))
								v178 = base.B2i32(int32(0) <= v173)
								if int32(0) <= v173 {
									v179 = int32(-137)
								} else {
									v179 = int32(-132)
								}
								v180 = v172 + v179
								if int32(0) <= v173 {
									v185 = int32(-125)
								} else {
									v185 = int32(-120)
								}
								v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
								v188 = int32(8)
								v198 = int32(2)
								v203 = v180 - (v174&int32(65535) + v185 + int32(base.Ui32(((v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v198)>>(uint(v198)%32)))
								if base.Ui32(v203) <= base.Ui32(v180) {
									v206 = v203
								} else {
									v206 = int32(0)
								}
								if base.Ui32(v206) < base.Ui32(v128) {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
									if v208 != 0 {
										v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
										v212 = F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m, v30, v26, v210, l3, int32(1))
										mBase = m.M
										v213 = m.ExcPending
										if v213 != 0 {
											return int32(0)
										} else {
											v228 = v212
											v229 = int32(0)
											if v228 != 0 {
												v282 = v229
												v284 = v229
											} else {
												v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
												v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
												v237 = base.B2i32(int32(0) <= v235)
												if int32(0) <= v235 {
													v238 = int32(-137)
												} else {
													v238 = int32(-132)
												}
												v239 = v232 + v238
												if int32(0) <= v235 {
													v242 = int32(-125)
												} else {
													v242 = int32(-120)
												}
												v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
												v246 = int32(8)
												v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
												v265 = int32(2)
												v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
												if base.Ui32(v270) <= base.Ui32(v239) {
													v273 = v270
												} else {
													v273 = int32(0)
												}
												if base.Ui32(v273) < base.Ui32(v128) {
													v282 = v229
													v284 = v229
												} else {
													v282 = int32(1)
													v284 = v30
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
											m.G0 = v19 + int32(16)
											return v282
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v26
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v30
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
										v219 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 42, 1))))
										if int32(0) <= v219 {
											v222 = int32(101)
										} else {
											v222 = int32(99)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v216 + v222
										v225 = F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m, v19, l3)
										mBase = m.M
										v226 = m.ExcPending
										if v226 != 0 {
											return int32(0)
										} else {
											v228 = v225
											v229 = int32(0)
											if v228 != 0 {
												v282 = v229
												v284 = v229
											} else {
												v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
												v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 1))))
												v237 = base.B2i32(int32(0) <= v235)
												if int32(0) <= v235 {
													v238 = int32(-137)
												} else {
													v238 = int32(-132)
												}
												v239 = v232 + v238
												if int32(0) <= v235 {
													v242 = int32(-125)
												} else {
													v242 = int32(-120)
												}
												v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(40))), 0, 2))))
												v246 = int32(8)
												v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 42, 2))))
												v265 = int32(2)
												v270 = v239 - (v242 + (v245<<(uint(v246)%32)|int32(base.Ui32(v245)>>(uint(v246)%32)))&int32(65535) + int32(base.Ui32(((v254<<(uint(v246)%32)|int32(base.Ui32(v254)>>(uint(v246)%32)))&int32(32767)+v90)<<(uint(int32(1))%32)-v265)>>(uint(v265)%32)))
												if base.Ui32(v270) <= base.Ui32(v239) {
													v273 = v270
												} else {
													v273 = int32(0)
												}
												if base.Ui32(v273) < base.Ui32(v128) {
													v282 = v229
													v284 = v229
												} else {
													v282 = int32(1)
													v284 = v30
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
											m.G0 = v19 + int32(16)
											return v282
										}
									}
								} else {
									v282 = int32(1)
									v284 = v30
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v284
									m.G0 = v19 + int32(16)
									return v282
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL23dict_table_is_partitionPK12dict_table_t(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = F_strstr(m, l0, int32(8913506))
	if v5 != 0 {
		v10 = int32(1)
	} else {
		v7 = F_strstr(m, l0, int32(8913547))
		v10 = base.B2i32(v7 != int32(0))
	}
	return v10
}
func F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v270 int32
	_ = v270
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	v16 = F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m, l0, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(144)
	return v270
L2:
	;
	return int32(0)
L3:
	;
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v22 = int32(47)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
	if v24 != 0 {
		v270 = v22
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 38, 1))))
	if v47&int32(128) != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	if l0 == int32(16873196) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v39)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v41
	v45 = F_snprintf(m, l1, int32(512), int32(8853405), v13)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L14
	}
L9:
	;
	v27 = int32(27586905)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586905, 0, 1))))
	if v29 == int32(0) {
		v38 = v27
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586906, 0, 1))))
	if v33 != 0 {
		v270 = v22
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v270 = v22
	goto L1
L13:
	;
	v35 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586904, 0, 1))) = uint8(v35)
	v38 = int32(27586906)
	goto L8
L14:
	;
	v270 = v22
	goto L1
L15:
	;
	v270 = int32(11)
	goto L1
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4))) = v50
	v56 = F_snprintf(m, l1, int32(512), int32(8851496), v13+int32(128))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L2
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v58 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L15
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v61
	v67 = F_snprintf(m, l1, int32(512), int32(8845734), v13+int32(16))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L2
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v74 = v70&int32(1023) - int32(3)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v74 == v75 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v270 = int32(31)
	goto L1
L24:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 188, 4)))
	if v231 != 0 {
		goto L56
	} else {
		goto L57
	}
L25:
	;
	v96 = l0 + int32(16)
	v97 = int32(0)
	goto L31
L26:
	;
	if v74 == int32(0) {
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v82
	v90 = F_snprintf(m, l1, int32(512), int32(8831079), v13+int32(112))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L2
	} else {
		goto L30
	}
L29:
	;
	goto L25
L30:
	;
	goto L15
L31:
	;
	v102 = F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm(m, v16, v96, v97)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L33
	}
L32:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v164
	v168 = int32(11)
	v173 = F_snprintf(m, l1, int32(512), int32(8918651), v13+int32(80))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L2
	} else {
		goto L50
	}
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v102 == v104&int32(1023) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v108
	v116 = F_snprintf(m, l1, int32(512), int32(8838794), v13-int32(-64))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(16))), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v124 = v121 + v102*int32(20)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v120 != int32(base.Ui32(v125)>>(uint(int32(8))%32))&int32(65535) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L15
L38:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v131
	v139 = F_snprintf(m, l1, int32(512), int32(8781900), v13+int32(96))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L2
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(8))), 0, 4)))
	v145 = v125 & int32(255)
	if v143 != v145 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L15
L42:
	;
	goto L32
L43:
	;
	if v145 != int32(3) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(12))), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v153&(v154^int32(-1)) != 0 {
		goto L42
	} else {
		goto L48
	}
L46:
	;
	if v143 != int32(6) {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v161 = v97 + int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v162) <= base.Ui32(v161) {
		goto L24
	} else {
		goto L49
	}
L49:
	;
	v96 = v96 + int32(20)
	v97 = v161
	goto L31
L50:
	;
	if base.Ui32(int32(511)) < base.Ui32(v173) {
		v270 = v168
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v180 = v177 + v102*int32(20)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v189 = v173 + l1
	v191 = int32(512) - v173
	v192 = F__ZL14dtype_sql_namejjjPcm(m, v181&int32(255), v184, int32(base.Ui32(v181)>>(uint(int32(8))%32))&int32(65535), v189, v191)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	if v192 < int32(0) {
		v270 = v168
		goto L1
	} else {
		goto L53
	}
L53:
	;
	if base.Ui32(v191) <= base.Ui32(v192+int32(16)) {
		v270 = v168
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v199 = v192 + v189
	v201 = int32(0)
	base.Simd_p_fx771(m, v199)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(8))), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(12))), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(16))), 0, 4)))
	v219 = F__ZL14dtype_sql_namejjjPcm(m, v207, v210, v213, v199+int32(15), int32(497)-(v173+v192))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	v270 = v168
	goto L1
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v232
	v239 = F_snprintf(m, l1, int32(512), int32(8860903), v13+int32(48))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L2
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 200, 4)))
	if v241 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L15
L60:
	;
	v270 = int32(0)
	goto L1
L61:
	;
	goto L62
L62:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v241
	v252 = F_snprintf(m, l1, int32(512), int32(8860981), v13+int32(32))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	goto L15
}
func F__ZL23emb_read_prepare_resultP8st_mysqlP13st_mysql_stmt(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 532, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16248, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 688, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4)))
	if v17 == v3 {
		v62 = v3
		return v62
	} else {
		v21 = F__ZL21emb_read_query_resultP8st_mysql(m, l0)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v62 = int32(1)
				return v62
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v25
				v27 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v27
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 552, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 552, 4))) = v27
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
				if v33&int32(2) == v27 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v33 | int32(1)
				} else {
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v41
				F_free_root(m, l1, int32(0))
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v46
					v54 = int32(0)
					base.Simd_p_fx129(m, v30, l1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v54
					F_my_free(m, v30)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v62 = v27
						return v62
					}
				}
			}
		}
	}
}
func F__ZL23get_schema_views_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v52 int32
	_ = v52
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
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
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int64
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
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
	var v298 int32
	_ = v298
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int64
	_ = v348
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v391 int32
	_ = v391
	v12 = m.G0
	v14 = v12 - int32(672)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(672)
	return v391
L2:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 556, 4)))
	if v345 == int32(5) {
		goto L102
	} else {
		goto L103
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 1))))
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if l3 == int32(0) {
		v391 = int32(0)
		goto L1
	} else {
		goto L101
	}
L6:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 424, 4)))
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v25 = F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m, v20, l1+int32(404), l1+int32(412))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v25 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 1))) = uint8(v31)
	goto L6
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 288, 4)))
	base.MemoryCopy(m, v35, v36, v34)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32) int32)(m, v39, int32(8609852), int32(3), v18)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, v47, v48, v49, v18)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 48, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int32)(m, v55, v56, v57, v18)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 1))))
	if v62 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 724, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 728, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, v66, v67, v68, v18)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L8
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 472, 8)))
	if base.Ui64(v78) <= base.Ui64(int64(1)) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L19
L21:
	;
	if l3 != 0 {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	v94 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, int32(8776696), int32(4), v18)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L8
	} else {
		goto L29
	}
L23:
	;
	if base.I32_wrap_i64(v78)-int32(1) != 0 {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v90 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, int32(8794802), int32(8), v18)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L8
	} else {
		goto L28
	}
L26:
	;
	v86 = m.T0[v77].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, int32(8763185), int32(5), v18)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L21
L28:
	;
	goto L21
L29:
	;
	goto L21
L30:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 404, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8800462)
	v222 = int32(16)
	v223 = v14 + v222
	v226 = m.G0
	v228 = v226 - v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4))) = v14
	if v215 != 0 {
		goto L73
	} else {
		goto L74
	}
L31:
	;
	v96 = int32(2)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 744, 1))))
	if v98&v96 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v103 = int32(8749080)
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 456, 8)))
	if v104 == int64(9) {
		v193 = v96
		v194 = v103
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 48, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int32, int32, int32) int32)(m, v197, v194, v193, v199)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L8
	} else {
		goto L71
	}
L34:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 132, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 360, 4)))
	v115 = v109
	goto L35
L35:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v121 == int32(0) {
		v193 = v96
		v194 = v103
		goto L33
	} else {
		goto L37
	}
L36:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	v143 = int32(0)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 132, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v146 != 0 {
		v179 = v143
		goto L45
	} else {
		goto L46
	}
L37:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 712, 4)))
	v126 = m.T0[v125].(func(*base.Module, int32) int32)(m, v121)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L8
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v115 = v139
	goto L35
L40:
	;
	if v126 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 152, 4)))
	if v130 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 144, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 224, 4)))
	if v135 == int32(0) {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	if v179 != 0 {
		goto L65
	} else {
		goto L66
	}
L45:
	;
	goto L44
L46:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 1))))
	if v147&int32(2) != 0 {
		v179 = v143
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 1))))
	if v150&int32(1) != 0 {
		v179 = v143
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 332, 4)))
	if v153 != 0 {
		v179 = v143
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 108, 4)))
	if v154 != 0 {
		v179 = v143
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 496, 1))))
	if v155&int32(8) != 0 {
		v179 = v143
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 320, 4)))
	if v158 == int32(0) {
		v179 = v143
		goto L45
	} else {
		goto L52
	}
L52:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 436, 4)))
	if v161 != 0 {
		v179 = v143
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 440, 4)))
	if v162 != 0 {
		v179 = v143
		goto L45
	} else {
		goto L54
	}
L54:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	if v163 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v164 = v163
	goto L58
L56:
	;
	goto L57
L57:
	;
	v179 = int32(1)
	goto L45
L58:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 1408, 4)))
	if v167 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 112, 4)))
	v169 = int32(2)
	if base.Ui32(v169) < base.Ui32(v168-v169) {
		v179 = v143
		goto L45
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v173 != 0 {
		v164 = v173
		goto L58
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	goto L59
L65:
	;
	v181 = int32(3)
	goto L67
L66:
	;
	v181 = int32(2)
	goto L67
L67:
	;
	if v179 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v184 = int32(8736420)
	goto L70
L69:
	;
	v184 = int32(8749080)
	goto L70
L70:
	;
	v193 = v181
	v194 = v184
	goto L33
L71:
	;
	goto L30
L72:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 4)))
	v256 = v14 + int32(16)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 48, 4)))
	v262 = m.T0[v261].(func(*base.Module, int32, int32, int32, int32) int32)(m, v254, v256, v246-v256, v18)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L8
	} else {
		goto L82
	}
L73:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	v231 = v223
	v232 = v215
	v233 = v230
	goto L76
L74:
	;
	v246 = v223
	goto L75
L75:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v251)
	goto L72
L76:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))) = uint8(v236)
	if v236 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v246 = v231
	goto L75
L78:
	;
	v238 = int32(1)
	v231 = v231 + v238
	v232 = v232 + v238
	goto L76
L79:
	;
	goto L80
L80:
	;
	v243 = v233 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4))) = v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	if v245 != 0 {
		v232 = v245
		v233 = v243
		goto L76
	} else {
		goto L81
	}
L81:
	;
	goto L77
L82:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 28, 4)))
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 464, 8)))
	if v268 == int64(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v271 = int32(8744328)
	goto L85
L84:
	;
	v271 = int32(8744110)
	goto L85
L85:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 48, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32, int32, int32, int32) int32)(m, v265, v271, int32(7), v18)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L8
	} else {
		goto L86
	}
L86:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 32, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 704, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 16, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 20, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 48, 4)))
	v285 = m.T0[v284].(func(*base.Module, int32, int32, int32, int32) int32)(m, v278, v281, v282, v18)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L8
	} else {
		goto L87
	}
L87:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 36, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 704, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 8, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 24, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 28, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 48, 4)))
	v295 = m.T0[v294].(func(*base.Module, int32, int32, int32, int32) int32)(m, v288, v291, v292, v18)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L8
	} else {
		goto L88
	}
L88:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 40, 4)))
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(456))), 0, 8)))
	if v304 == int64(5) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v307 = int32(16837760)
	goto L91
L90:
	;
	v307 = int32(16837752)
	goto L91
L91:
	;
	if v304 == int64(9) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v310 = int32(16837768)
	goto L94
L93:
	;
	v310 = v307
	goto L94
L94:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 48, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32, int32, int32) int32)(m, v298, v311, v312, v18)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L8
	} else {
		goto L95
	}
L95:
	;
	v317 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L8
	} else {
		goto L96
	}
L96:
	;
	if v317 != 0 {
		v391 = v317
		goto L1
	} else {
		goto L97
	}
L97:
	;
	if l3 == int32(0) {
		v391 = v317
		goto L1
	} else {
		goto L98
	}
L98:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 556, 4)))
	if v322 != int32(5) {
		goto L2
	} else {
		goto L99
	}
L99:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), v326, v321+int32(18))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L8
	} else {
		goto L100
	}
L100:
	;
	goto L2
L101:
	;
	goto L2
L102:
	;
	v348 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 544, 8))) = v348
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 8, 8))) = v348
	v352 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 17, 2))) = uint16(v352)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 564, 1))))
	if v354 == v352 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	v371 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v371)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v374 == int32(2) {
		goto L112
	} else {
		goto L113
	}
L105:
	;
	goto L104
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 536, 8))) = int64(0)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 688, 4)))
	v362 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 80, 4))) = v362
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 16, 1))) = uint8(v362)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 560, 4)))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 564, 1))))
	if v368 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v369 = v366
	goto L111
L110:
	;
	v369 = v362
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 556, 4))) = v369
	goto L105
L112:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L8
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v379 = m.G1
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+int32(368))), 0, 4)))
	goto L116
L115:
	;
	goto L114
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4))) = int32(0)
	v391 = v371
	goto L1
}
func F__ZL23mysql_change_partitionsP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v10 = m.G0
	v12 = v10 - int32(528)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v23 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v12, int32(512), v19, v20, int32(8953159), int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if l1 != 0 {
			v29 = F__Z21ha_enable_transactionP3THDb(m, v14, int32(0))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v100 = int32(1)
					m.G0 = v12 + int32(528)
					return v100
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 369, 1))))
					if v39 == int32(0) {
						v42 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 369, 1))) = uint8(v42)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
						if v47 != 0 {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
							if v48 != 0 {
								v51 = v48
							} else {
								v50 = F__current_thd(m)
								mBase = m.M
								v51 = v50
							}
						} else {
							v50 = F__current_thd(m)
							mBase = m.M
							v51 = v50
						}
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						v56 = v51 + v53<<(uint(int32(5))%32)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7560, 4)))
						if v57 == int32(0) {
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
							if v60 != 0 {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 552, 4)))
								if v61 != 0 {
									v67 = v52
								} else {
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
									v64 = v62 | int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v64)
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
									v67 = v66
								}
							} else {
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
								v64 = v62 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v64)
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
								v67 = v66
							}
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))))
							if v68&int32(1) == int32(0) {
							} else {
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
								v75 = v73 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v75)
							}
						}
					} else {
					}
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 792, 4)))
					v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v16, v32, v12, l0+int32(8), l0+int32(16), v37, v38)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						if v81 != 0 {
							if v81 == int32(1037) {
								v87 = int32(4096)
							} else {
								v87 = int32(0)
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 4)))
							m.T0[v89].(func(*base.Module, int32, int32, int32))(m, v16, v81, v87)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return int32(0)
							} else {
								if l1 != 0 {
									v93 = F__Z34mysql_trans_commit_alter_copy_dataP3THD(m, v14)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										if v93 != 0 {
											v95 = int32(1)
										} else {
											v95 = v81
										}
										v96 = v95
										v100 = base.B2i32(v96 != int32(0))
										m.G0 = v12 + int32(528)
										return v100
									}
								} else {
									v96 = v81
									v100 = base.B2i32(v96 != int32(0))
									m.G0 = v12 + int32(528)
									return v100
								}
							}
						} else {
							if l1 != 0 {
								v93 = F__Z34mysql_trans_commit_alter_copy_dataP3THD(m, v14)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									if v93 != 0 {
										v95 = int32(1)
									} else {
										v95 = v81
									}
									v96 = v95
									v100 = base.B2i32(v96 != int32(0))
									m.G0 = v12 + int32(528)
									return v100
								}
							} else {
								v96 = v81
								v100 = base.B2i32(v96 != int32(0))
								m.G0 = v12 + int32(528)
								return v100
							}
						}
					}
				}
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 369, 1))))
			if v39 == int32(0) {
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 369, 1))) = uint8(v42)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				if v47 != 0 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
					if v48 != 0 {
						v51 = v48
					} else {
						v50 = F__current_thd(m)
						mBase = m.M
						v51 = v50
					}
				} else {
					v50 = F__current_thd(m)
					mBase = m.M
					v51 = v50
				}
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				v56 = v51 + v53<<(uint(int32(5))%32)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7560, 4)))
				if v57 == int32(0) {
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
					if v60 != 0 {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 552, 4)))
						if v61 != 0 {
							v67 = v52
						} else {
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
							v64 = v62 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v64)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
							v67 = v66
						}
					} else {
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
						v64 = v62 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v64)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
						v67 = v66
					}
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10, 1))))
					if v68&int32(1) == int32(0) {
					} else {
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))))
						v75 = v73 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 7564, 1))) = uint8(v75)
					}
				}
			} else {
			}
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 792, 4)))
			v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v16, v32, v12, l0+int32(8), l0+int32(16), v37, v38)
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				if v81 != 0 {
					if v81 == int32(1037) {
						v87 = int32(4096)
					} else {
						v87 = int32(0)
					}
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 4)))
					m.T0[v89].(func(*base.Module, int32, int32, int32))(m, v16, v81, v87)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						if l1 != 0 {
							v93 = F__Z34mysql_trans_commit_alter_copy_dataP3THD(m, v14)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								if v93 != 0 {
									v95 = int32(1)
								} else {
									v95 = v81
								}
								v96 = v95
								v100 = base.B2i32(v96 != int32(0))
								m.G0 = v12 + int32(528)
								return v100
							}
						} else {
							v96 = v81
							v100 = base.B2i32(v96 != int32(0))
							m.G0 = v12 + int32(528)
							return v100
						}
					}
				} else {
					if l1 != 0 {
						v93 = F__Z34mysql_trans_commit_alter_copy_dataP3THD(m, v14)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							if v93 != 0 {
								v95 = int32(1)
							} else {
								v95 = v81
							}
							v96 = v95
							v100 = base.B2i32(v96 != int32(0))
							m.G0 = v12 + int32(528)
							return v100
						}
					} else {
						v96 = v81
						v100 = base.B2i32(v96 != int32(0))
						m.G0 = v12 + int32(528)
						return v100
					}
				}
			}
		}
	}
}
func F__ZL23srv_open_tmp_tablespaceb(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v204, v204__h uint64
	_, _ = v204, v204__h
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v208, v208__h uint64
	_, _ = v208, v208__h
	var v212 int32
	_ = v212
	var v215, v215__h uint64
	_, _ = v215, v215__h
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int64
	_ = v345
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v357 int64
	_ = v357
	var v361 int64
	_ = v361
	var v365 int64
	_ = v365
	var v369 int64
	_ = v369
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v388 int64
	_ = v388
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v414 int32
	_ = v414
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	v12 = m.G0
	v14 = v12 - int32(736)
	m.G0 = v14
	v17 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550062, 0, 1))) = uint8(v17)
	F__ZN10Tablespace12delete_filesEv(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27550052, 0, 1))) = uint8(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550032, 0, 4))) = int32(-2)
	v33 = F__ZN13SysTablespace15check_file_specEPbm(m, int32(27550016), v14+int32(727), int32(12582912))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L7
	}
L3:
	;
	m.G0 = v14 + int32(736)
	return v478
L4:
	;
	v478 = int32(11)
	goto L3
L5:
	;
	F__ZN2ib5errorD2Ev(m, v40)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L1
	} else {
		goto L94
	}
L6:
	;
	F__ZN2ib5errorD2Ev(m, v58)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L1
	} else {
		goto L93
	}
L7:
	;
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if v33 == int32(1000) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v77 = F__ZN13SysTablespace14open_or_createEbbPm(m, int32(27550016), int32(1), l0, v14+int32(728))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L1
	} else {
		goto L27
	}
L11:
	;
	base.MemoryFill(m, v14, int32(0), int32(140))
	v40 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	base.MemoryFill(m, v14, int32(0), int32(140))
	v58 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L20
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 732, 4))) = int32(8915613)
	goto L15
L15:
	;
	v46 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v40, v14+int32(732))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v48 = int32(m.ExcTag)
	v49 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v40)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L19
	}
L18:
	;
	goto L5
L19:
	;
	{
		m.ExcTag = uint32(v48)
		m.ExcVals[0] = uint64(v49)
		m.ExcPending = 1
	}
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 732, 4))) = int32(8828647)
	goto L21
L21:
	;
	v64 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v58, v14+int32(732))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v58)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L6
L25:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L1
L26:
	;
	F__ZN2ib5errorD2Ev(m, v82)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L1
	} else {
		goto L92
	}
L27:
	;
	if v77 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	base.MemoryFill(m, v14, int32(0), int32(140))
	v82 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	v100 = F__ZN11fil_space_t4openEb(m, v98, int32(1))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L38
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 732, 4))) = int32(8412073)
	goto L32
L32:
	;
	v88 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v82, v14+int32(732))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v90 = int32(m.ExcTag)
	v91 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v82)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L1
	} else {
		goto L36
	}
L35:
	;
	goto L26
L36:
	;
	{
		m.ExcTag = uint32(v90)
		m.ExcVals[0] = uint64(v91)
		m.ExcPending = 1
	}
	goto L1
L37:
	;
	F__ZN5mtr_tD2Ev(m, v14)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L1
	} else {
		goto L91
	}
L38:
	;
	if v100 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v102 = int32(0)
	goto L42
L40:
	;
	goto L41
L41:
	;
	base.MemoryFill(m, v14, int32(0), int32(140))
	v439 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v14)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L1
	} else {
		goto L84
	}
L42:
	;
	goto L45
L44:
	;
	v429 = int32(m.ExcTag)
	v430 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN5mtr_tD2Ev(m, v14)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L1
	} else {
		goto L83
	}
L45:
	;
	v103 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v103
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v103
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v14 + int32(32)
	v118 = v14 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v118
	v121 = v14 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v118
	goto L48
L46:
	;
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v125
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = v125
	v142 = v14 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v142
	v145 = v14 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v142
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v151 = v149 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v151)
	goto L49
L48:
	;
	goto L46
L49:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v155 = v153 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v155)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550020, 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550024, 0, 4)))
	if v160 == v162 {
		v252 = v102
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v262 = F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m, v158, v252, v14)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L44
	} else {
		goto L62
	}
L51:
	;
	v165 = int32(208)
	v166 = v162 - v160 - v165
	v168 = base.I32_div_u_s(v166, v165)
	if base.Ui32(int32(624)) <= base.Ui32(v166) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v174 = v168 + int32(1)
	v176 = v174 & int32(67108860)
	v181 = v160 + int32(644)
	v185 = v176
	v186, v186__h = 0x0, 0x0
	goto L55
L53:
	;
	v222 = v160
	v223 = v102
	goto L54
L54:
	;
	v233 = v222
	v234 = v223
	goto L59
L55:
	;
	v197 = int32(0)
	v208, v208__h = base.Simd_p_fx176(m, v181-int32(624), v181-int32(416), v181-int32(208), v181, v186, v186__h)
	v212 = v185 - int32(4)
	if v212 != 0 {
		v181 = v181 + int32(832)
		v185 = v212
		v186, v186__h = v208, v208__h
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v215, v215__h = base.Simd_p_fx96(m, v208, v208__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v215, v215__h)
	v220 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v176 == v174 {
		v252 = v220
		goto L50
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	v222 = v160 + v176*int32(208)
	v223 = v220
	goto L54
L59:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(20))), 0, 4)))
	v247 = v246 + v234
	v249 = v233 + int32(208)
	if v249 != v162 {
		v233 = v249
		v234 = v247
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v252 = v247
	goto L50
L61:
	;
	goto L60
L62:
	;
	F__ZN5mtr_t6commitEv(m, v14)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L44
	} else {
		goto L63
	}
L63:
	;
	if v262 != 0 {
		v457 = v262
		goto L37
	} else {
		goto L64
	}
L64:
	;
	v267 = m.G0
	v269 = v267 - int32(16)
	m.G0 = v269
	v272 = int32(0)
	goto L66
L65:
	;
	m.G0 = v269 + int32(16)
	v457 = v414
	goto L37
L66:
	;
	v282 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v282
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v282)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v282
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = v282
	v299 = v14 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v299
	v302 = v14 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v299
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v308 = v306 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v308)
	goto L68
L67:
	;
	v414 = int32(0)
	goto L65
L68:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
	v312 = v310 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v312)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v14, v315)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L44
	} else {
		goto L69
	}
L69:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	v323 = F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m, v319, int64(0), v14, v269+int32(12))
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L44
	} else {
		goto L71
	}
L70:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640228))), 0, 4))) = uint32(v331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v333
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640284))), 0, 8))) = int64(-4294967092)
	v388 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640276))), 0, 8))) = v388
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640268))), 0, 8))) = int64(204)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640260))), 0, 8))) = v388
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640252))), 0, 8))) = int64(1)
	F__ZN5mtr_t6commitEv(m, v14)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L44
	} else {
		goto L81
	}
L71:
	;
	if v323 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v328 = v272 + int32(18640192)
	F__ZN10trx_rseg_t7destroyEv(m, v328)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L44
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	F__ZN5mtr_t6commitEv(m, v14)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L44
	} else {
		goto L80
	}
L75:
	;
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 8)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741604, 0, 4)))
	goto L76
L76:
	;
	v340 = m.G0
	v342 = v340 - int32(32)
	v344 = v342 + int32(8)
	v345 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8))) = v345
	v348 = v342 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 8))) = v345
	v352 = v342 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 8))) = v345
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 8))) = v345
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640196))), 0, 8))) = v357
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640204))), 0, 8))) = v361
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640212))), 0, 8))) = v365
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(18640220))), 0, 8))) = v369
	goto L79
L79:
	;
	goto L70
L80:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 12, 4)))
	v414 = v377
	goto L65
L81:
	;
	v405 = v272 + int32(128)
	if v405 != int32(16384) {
		v272 = v405
		goto L66
	} else {
		goto L82
	}
L82:
	;
	goto L67
L83:
	;
	{
		m.ExcTag = uint32(v429)
		m.ExcVals[0] = uint64(v430)
		m.ExcPending = 1
	}
	goto L1
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 732, 4))) = int32(8916271)
	goto L85
L85:
	;
	v445 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v439, v14+int32(732))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	F__ZN2ib5errorD2Ev(m, v439)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L1
	} else {
		goto L90
	}
L87:
	;
	v447 = int32(m.ExcTag)
	v448 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN2ib5errorD2Ev(m, v439)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L1
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	{
		m.ExcTag = uint32(v447)
		m.ExcVals[0] = uint64(v448)
		m.ExcPending = 1
	}
	goto L1
L90:
	;
	goto L4
L91:
	;
	v478 = v457
	goto L3
L92:
	;
	v478 = v77
	goto L3
L93:
	;
	v478 = v33
	goto L3
L94:
	;
	goto L4
}
