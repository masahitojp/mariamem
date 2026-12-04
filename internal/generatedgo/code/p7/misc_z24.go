package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v26 = int32(1023)
	v32 = v23 + int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = (v23+int32(1))&v26 | v23&int32(-1048576) | v32&int32(1047552)
	v40 = int32(base.Ui32(v23)>>(uint(int32(10))%32)) & v26
	if l2 != 0 {
		v42 = int32(base.Ui32(v32) >> (uint(int32(10)) % 32))
		if (v42^int32(base.Ui32(v23)>>(uint(int32(20))%32)))&int32(1023) == int32(0) {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v51 = v50
		} else {
			v51 = l1
		}
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v40 != 0 {
			if v52 != 0 {
				v96 = v52
				v107 = v96
				v108 = v40
				for {
					v117 = F_strlen(m, v107)
					mBase = m.M
					v119 = int32(1)
					v120 = v117 + v107 + v119
					v122 = v108 - v119
					if v122 != 0 {
						v107 = v120
						v108 = v122
						continue
					} else {
						break
					}
					break
				}
				v131 = v120
				v133 = v96
				v150 = v131 - v133
				v152 = v133
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(24))), 0, 4)))
				v164 = F_strlen(m, l2)
				mBase = m.M
				v166 = v164 + int32(1)
				v167 = v166 + v150
				v171 = (v167 + int32(7)) & int32(-8)
				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
				v175 = v171 + v174
				if base.Ui32(v163) < base.Ui32(v175) {
					v178 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v51, v167)
					mBase = m.M
					v179 = m.ExcPending
					if v179 != 0 {
						return
					} else {
						if v178 == int32(0) {
							v196 = int32(0)
						} else {
							v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(36))), 0, 4)))
							v186 = v178
							v187 = v184
							v188 = v184 + v171
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
							v196 = v186 + v187
						}
						if v150 == int32(0) {
						} else {
							if v150 == int32(0) {
							} else {
								base.MemoryCopy(m, v196, v152, v150)
							}
						}
						if v166 != 0 {
							base.MemoryCopy(m, v150+v196, l2, v166)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
						v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v226 = v223 + v40<<(uint(int32(5))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
						v235 = int32(8)
						v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
						F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
						mBase = m.M
						v252 = m.ExcPending
						if v252 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
							v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
							v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
							if l7 != 0 {
								v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
								v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
								v287 = l7 << (uint(int32(2)) % 32)
								v291 = (v287 + int32(4)) & int32(-8)
								v292 = v285 + v291
								if base.Ui32(v282) < base.Ui32(v292) {
									v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
									mBase = m.M
									v296 = m.ExcPending
									if v296 != 0 {
										return
									} else {
										if v295 == int32(0) {
											v313 = int32(0)
										} else {
											v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
											v303 = v301 + v291
											v304 = v295
											v305 = v301
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
											v313 = v304 + v305
										}
										if v287 != 0 {
											base.MemoryFill(m, v313, int32(0), v287)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
										v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
										v324 = v317
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
										m.G0 = v21 + int32(16)
										return
									}
								} else {
									v303 = v292
									v304 = v279
									v305 = v285
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
									v313 = v304 + v305
									if v287 != 0 {
										base.MemoryFill(m, v313, int32(0), v287)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
									v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
									v324 = v317
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
								v324 = v276
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
								m.G0 = v21 + int32(16)
								return
							}
						}
					}
				} else {
					v186 = v160
					v187 = v174
					v188 = v175
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
					v196 = v186 + v187
					if v150 == int32(0) {
					} else {
						if v150 == int32(0) {
						} else {
							base.MemoryCopy(m, v196, v152, v150)
						}
					}
					if v166 != 0 {
						base.MemoryCopy(m, v150+v196, l2, v166)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
					v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					v226 = v223 + v40<<(uint(int32(5))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
					v235 = int32(8)
					v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
					F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
					mBase = m.M
					v252 = m.ExcPending
					if v252 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
						v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
						v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
						if l7 != 0 {
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
							v287 = l7 << (uint(int32(2)) % 32)
							v291 = (v287 + int32(4)) & int32(-8)
							v292 = v285 + v291
							if base.Ui32(v282) < base.Ui32(v292) {
								v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
								mBase = m.M
								v296 = m.ExcPending
								if v296 != 0 {
									return
								} else {
									if v295 == int32(0) {
										v313 = int32(0)
									} else {
										v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
										v303 = v301 + v291
										v304 = v295
										v305 = v301
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
										v313 = v304 + v305
									}
									if v287 != 0 {
										base.MemoryFill(m, v313, int32(0), v287)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
									v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
									v324 = v317
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							} else {
								v303 = v292
								v304 = v279
								v305 = v285
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
								v313 = v304 + v305
								if v287 != 0 {
									base.MemoryFill(m, v313, int32(0), v287)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
								v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
								v324 = v317
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
								m.G0 = v21 + int32(16)
								return
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
							v324 = v276
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
							m.G0 = v21 + int32(16)
							return
						}
					}
				}
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(24))), 0, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(36))), 0, 4)))
				v61 = v42 & int32(1023)
				v65 = (v61 + int32(7)) & int32(2040)
				v66 = v59 + v65
				if base.Ui32(v56) < base.Ui32(v66) {
					v68 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v51, v61)
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return
					} else {
						if v68 == int32(0) {
							v72 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v72
							v150 = v72
							v152 = v72
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(36))), 0, 4)))
							v80 = v78
							v81 = v78 + v65
							v82 = v68
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4))) = v81
							v86 = v80 + v82
							if v61 != 0 {
								base.MemoryFill(m, v86, int32(0), v61)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v86
							if v82 != 0 {
								v96 = v86
								v107 = v96
								v108 = v40
								for {
									v117 = F_strlen(m, v107)
									mBase = m.M
									v119 = int32(1)
									v120 = v117 + v107 + v119
									v122 = v108 - v119
									if v122 != 0 {
										v107 = v120
										v108 = v122
										continue
									} else {
										break
									}
									break
								}
								v131 = v120
								v133 = v96
								v150 = v131 - v133
								v152 = v133
							} else {
								v150 = int32(0)
								v152 = int32(0)
							}
						}
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(24))), 0, 4)))
						v164 = F_strlen(m, l2)
						mBase = m.M
						v166 = v164 + int32(1)
						v167 = v166 + v150
						v171 = (v167 + int32(7)) & int32(-8)
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
						v175 = v171 + v174
						if base.Ui32(v163) < base.Ui32(v175) {
							v178 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v51, v167)
							mBase = m.M
							v179 = m.ExcPending
							if v179 != 0 {
								return
							} else {
								if v178 == int32(0) {
									v196 = int32(0)
								} else {
									v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(36))), 0, 4)))
									v186 = v178
									v187 = v184
									v188 = v184 + v171
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
									v196 = v186 + v187
								}
								if v150 == int32(0) {
								} else {
									if v150 == int32(0) {
									} else {
										base.MemoryCopy(m, v196, v152, v150)
									}
								}
								if v166 != 0 {
									base.MemoryCopy(m, v150+v196, l2, v166)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								v226 = v223 + v40<<(uint(int32(5))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
								v235 = int32(8)
								v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
								F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
								mBase = m.M
								v252 = m.ExcPending
								if v252 != 0 {
									return
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
									v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
									v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
									if l7 != 0 {
										v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
										v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
										v287 = l7 << (uint(int32(2)) % 32)
										v291 = (v287 + int32(4)) & int32(-8)
										v292 = v285 + v291
										if base.Ui32(v282) < base.Ui32(v292) {
											v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
											mBase = m.M
											v296 = m.ExcPending
											if v296 != 0 {
												return
											} else {
												if v295 == int32(0) {
													v313 = int32(0)
												} else {
													v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
													v303 = v301 + v291
													v304 = v295
													v305 = v301
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
													v313 = v304 + v305
												}
												if v287 != 0 {
													base.MemoryFill(m, v313, int32(0), v287)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
												v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
												v324 = v317
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
												m.G0 = v21 + int32(16)
												return
											}
										} else {
											v303 = v292
											v304 = v279
											v305 = v285
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
											v313 = v304 + v305
											if v287 != 0 {
												base.MemoryFill(m, v313, int32(0), v287)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
											v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
											v324 = v317
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
											m.G0 = v21 + int32(16)
											return
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
										v324 = v276
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
										m.G0 = v21 + int32(16)
										return
									}
								}
							}
						} else {
							v186 = v160
							v187 = v174
							v188 = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
							v196 = v186 + v187
							if v150 == int32(0) {
							} else {
								if v150 == int32(0) {
								} else {
									base.MemoryCopy(m, v196, v152, v150)
								}
							}
							if v166 != 0 {
								base.MemoryCopy(m, v150+v196, l2, v166)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
							v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							v226 = v223 + v40<<(uint(int32(5))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
							v235 = int32(8)
							v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
							F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
							mBase = m.M
							v252 = m.ExcPending
							if v252 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
								v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
								v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
								if l7 != 0 {
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
									v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
									v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
									v287 = l7 << (uint(int32(2)) % 32)
									v291 = (v287 + int32(4)) & int32(-8)
									v292 = v285 + v291
									if base.Ui32(v282) < base.Ui32(v292) {
										v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
										mBase = m.M
										v296 = m.ExcPending
										if v296 != 0 {
											return
										} else {
											if v295 == int32(0) {
												v313 = int32(0)
											} else {
												v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
												v303 = v301 + v291
												v304 = v295
												v305 = v301
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
												v313 = v304 + v305
											}
											if v287 != 0 {
												base.MemoryFill(m, v313, int32(0), v287)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
											v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
											v324 = v317
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
											m.G0 = v21 + int32(16)
											return
										}
									} else {
										v303 = v292
										v304 = v279
										v305 = v285
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
										v313 = v304 + v305
										if v287 != 0 {
											base.MemoryFill(m, v313, int32(0), v287)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
										v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
										v324 = v317
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
										m.G0 = v21 + int32(16)
										return
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
									v324 = v276
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							}
						}
					}
				} else {
					v80 = v59
					v81 = v66
					v82 = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(36))), 0, 4))) = v81
					v86 = v80 + v82
					if v61 != 0 {
						base.MemoryFill(m, v86, int32(0), v61)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v86
					if v82 != 0 {
						v96 = v86
						v107 = v96
						v108 = v40
						for {
							v117 = F_strlen(m, v107)
							mBase = m.M
							v119 = int32(1)
							v120 = v117 + v107 + v119
							v122 = v108 - v119
							if v122 != 0 {
								v107 = v120
								v108 = v122
								continue
							} else {
								break
							}
							break
						}
						v131 = v120
						v133 = v96
						v150 = v131 - v133
						v152 = v133
					} else {
						v150 = int32(0)
						v152 = int32(0)
					}
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
					v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(24))), 0, 4)))
					v164 = F_strlen(m, l2)
					mBase = m.M
					v166 = v164 + int32(1)
					v167 = v166 + v150
					v171 = (v167 + int32(7)) & int32(-8)
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
					v175 = v171 + v174
					if base.Ui32(v163) < base.Ui32(v175) {
						v178 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v51, v167)
						mBase = m.M
						v179 = m.ExcPending
						if v179 != 0 {
							return
						} else {
							if v178 == int32(0) {
								v196 = int32(0)
							} else {
								v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(36))), 0, 4)))
								v186 = v178
								v187 = v184
								v188 = v184 + v171
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
								v196 = v186 + v187
							}
							if v150 == int32(0) {
							} else {
								if v150 == int32(0) {
								} else {
									base.MemoryCopy(m, v196, v152, v150)
								}
							}
							if v166 != 0 {
								base.MemoryCopy(m, v150+v196, l2, v166)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
							v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							v226 = v223 + v40<<(uint(int32(5))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
							v235 = int32(8)
							v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
							F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
							mBase = m.M
							v252 = m.ExcPending
							if v252 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
								v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
								v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
								v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
								if l7 != 0 {
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
									v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
									v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
									v287 = l7 << (uint(int32(2)) % 32)
									v291 = (v287 + int32(4)) & int32(-8)
									v292 = v285 + v291
									if base.Ui32(v282) < base.Ui32(v292) {
										v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
										mBase = m.M
										v296 = m.ExcPending
										if v296 != 0 {
											return
										} else {
											if v295 == int32(0) {
												v313 = int32(0)
											} else {
												v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
												v303 = v301 + v291
												v304 = v295
												v305 = v301
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
												v313 = v304 + v305
											}
											if v287 != 0 {
												base.MemoryFill(m, v313, int32(0), v287)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
											v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
											v324 = v317
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
											m.G0 = v21 + int32(16)
											return
										}
									} else {
										v303 = v292
										v304 = v279
										v305 = v285
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
										v313 = v304 + v305
										if v287 != 0 {
											base.MemoryFill(m, v313, int32(0), v287)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
										v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
										v324 = v317
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
										m.G0 = v21 + int32(16)
										return
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
									v324 = v276
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							}
						}
					} else {
						v186 = v160
						v187 = v174
						v188 = v175
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
						v196 = v186 + v187
						if v150 == int32(0) {
						} else {
							if v150 == int32(0) {
							} else {
								base.MemoryCopy(m, v196, v152, v150)
							}
						}
						if v166 != 0 {
							base.MemoryCopy(m, v150+v196, l2, v166)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
						v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v226 = v223 + v40<<(uint(int32(5))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
						v235 = int32(8)
						v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
						F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
						mBase = m.M
						v252 = m.ExcPending
						if v252 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
							v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
							v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
							if l7 != 0 {
								v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
								v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
								v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
								v287 = l7 << (uint(int32(2)) % 32)
								v291 = (v287 + int32(4)) & int32(-8)
								v292 = v285 + v291
								if base.Ui32(v282) < base.Ui32(v292) {
									v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
									mBase = m.M
									v296 = m.ExcPending
									if v296 != 0 {
										return
									} else {
										if v295 == int32(0) {
											v313 = int32(0)
										} else {
											v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
											v303 = v301 + v291
											v304 = v295
											v305 = v301
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
											v313 = v304 + v305
										}
										if v287 != 0 {
											base.MemoryFill(m, v313, int32(0), v287)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
										v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
										v324 = v317
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
										m.G0 = v21 + int32(16)
										return
									}
								} else {
									v303 = v292
									v304 = v279
									v305 = v285
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
									v313 = v304 + v305
									if v287 != 0 {
										base.MemoryFill(m, v313, int32(0), v287)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
									v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
									v324 = v317
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
								v324 = v276
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
								m.G0 = v21 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			if v52 != 0 {
				v131 = v52
				v133 = v52
				v150 = v131 - v133
				v152 = v133
			} else {
				v92 = int32(0)
				v150 = v92
				v152 = v92
			}
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(24))), 0, 4)))
			v164 = F_strlen(m, l2)
			mBase = m.M
			v166 = v164 + int32(1)
			v167 = v166 + v150
			v171 = (v167 + int32(7)) & int32(-8)
			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(36))), 0, 4)))
			v175 = v171 + v174
			if base.Ui32(v163) < base.Ui32(v175) {
				v178 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v51, v167)
				mBase = m.M
				v179 = m.ExcPending
				if v179 != 0 {
					return
				} else {
					if v178 == int32(0) {
						v196 = int32(0)
					} else {
						v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(36))), 0, 4)))
						v186 = v178
						v187 = v184
						v188 = v184 + v171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
						v196 = v186 + v187
					}
					if v150 == int32(0) {
					} else {
						if v150 == int32(0) {
						} else {
							base.MemoryCopy(m, v196, v152, v150)
						}
					}
					if v166 != 0 {
						base.MemoryCopy(m, v150+v196, l2, v166)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
					v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					v226 = v223 + v40<<(uint(int32(5))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
					v235 = int32(8)
					v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
					F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
					mBase = m.M
					v252 = m.ExcPending
					if v252 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
						v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
						v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
						if l7 != 0 {
							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
							v287 = l7 << (uint(int32(2)) % 32)
							v291 = (v287 + int32(4)) & int32(-8)
							v292 = v285 + v291
							if base.Ui32(v282) < base.Ui32(v292) {
								v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
								mBase = m.M
								v296 = m.ExcPending
								if v296 != 0 {
									return
								} else {
									if v295 == int32(0) {
										v313 = int32(0)
									} else {
										v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
										v303 = v301 + v291
										v304 = v295
										v305 = v301
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
										v313 = v304 + v305
									}
									if v287 != 0 {
										base.MemoryFill(m, v313, int32(0), v287)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
									v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
									v324 = v317
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
									m.G0 = v21 + int32(16)
									return
								}
							} else {
								v303 = v292
								v304 = v279
								v305 = v285
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
								v313 = v304 + v305
								if v287 != 0 {
									base.MemoryFill(m, v313, int32(0), v287)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
								v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
								v324 = v317
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
								m.G0 = v21 + int32(16)
								return
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
							v324 = v276
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
							m.G0 = v21 + int32(16)
							return
						}
					}
				}
			} else {
				v186 = v160
				v187 = v174
				v188 = v175
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+int32(36))), 0, 4))) = v188
				v196 = v186 + v187
				if v150 == int32(0) {
				} else {
					if v150 == int32(0) {
					} else {
						base.MemoryCopy(m, v196, v152, v150)
					}
				}
				if v166 != 0 {
					base.MemoryCopy(m, v150+v196, l2, v166)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v196
				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				v226 = v223 + v40<<(uint(int32(5))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
				v235 = int32(8)
				v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
				F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
				mBase = m.M
				v252 = m.ExcPending
				if v252 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
					v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
					v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
					v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
					v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
					v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
					if l7 != 0 {
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
						v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
						v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
						v287 = l7 << (uint(int32(2)) % 32)
						v291 = (v287 + int32(4)) & int32(-8)
						v292 = v285 + v291
						if base.Ui32(v282) < base.Ui32(v292) {
							v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
							mBase = m.M
							v296 = m.ExcPending
							if v296 != 0 {
								return
							} else {
								if v295 == int32(0) {
									v313 = int32(0)
								} else {
									v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
									v303 = v301 + v291
									v304 = v295
									v305 = v301
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
									v313 = v304 + v305
								}
								if v287 != 0 {
									base.MemoryFill(m, v313, int32(0), v287)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
								v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
								v324 = v317
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
								m.G0 = v21 + int32(16)
								return
							}
						} else {
							v303 = v292
							v304 = v279
							v305 = v285
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
							v313 = v304 + v305
							if v287 != 0 {
								base.MemoryFill(m, v313, int32(0), v287)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
							v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
							v324 = v317
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
							m.G0 = v21 + int32(16)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
						v324 = v276
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
						m.G0 = v21 + int32(16)
						return
					}
				}
			}
		}
	} else {
		v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v226 = v223 + v40<<(uint(int32(5))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = l4
		v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = v228&int32(-8388608) | l6&int32(1023)
		v235 = int32(8)
		v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 7, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = l5<<(uint(v235)%32)&int32(16776960) | l3&int32(255) | v242<<(uint(int32(24))%32)
		F__Z15dtype_get_mblenmmPjS_(m, l3, l4, v21+int32(12), v21+v235)
		mBase = m.M
		v252 = m.ExcPending
		if v252 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 8))) = int64(-8589934592)
			v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
			v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
			v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4))) = v255<<(uint(int32(27))%32)&int32(939524096) | (v260&int32(-1056964609) | v263<<(uint(int32(24))%32)&int32(117440512))
			v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
			v276 = v271&int32(-1047553) | v40<<(uint(int32(10))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v276
			if l7 != 0 {
				v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
				v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(24))), 0, 4)))
				v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
				v287 = l7 << (uint(int32(2)) % 32)
				v291 = (v287 + int32(4)) & int32(-8)
				v292 = v285 + v291
				if base.Ui32(v282) < base.Ui32(v292) {
					v295 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v278, v287)
					mBase = m.M
					v296 = m.ExcPending
					if v296 != 0 {
						return
					} else {
						if v295 == int32(0) {
							v313 = int32(0)
						} else {
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(36))), 0, 4)))
							v303 = v301 + v291
							v304 = v295
							v305 = v301
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
							v313 = v304 + v305
						}
						if v287 != 0 {
							base.MemoryFill(m, v313, int32(0), v287)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
						v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
						v324 = v317
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
						m.G0 = v21 + int32(16)
						return
					}
				} else {
					v303 = v292
					v304 = v279
					v305 = v285
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4))) = v303
					v313 = v304 + v305
					if v287 != 0 {
						base.MemoryFill(m, v313, int32(0), v287)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = v313
					v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
					v324 = v317
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
					m.G0 = v21 + int32(16)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4))) = int32(0)
				v324 = v276
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4))) = v324&int32(-1024) | l7&int32(1023)
				m.G0 = v21 + int32(16)
				return
			}
		}
	}
}
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v66 int64
	_ = v66
	var v70 int64
	_ = v70
	var v74 int64
	_ = v74
	var v78 int64
	_ = v78
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v168 int64
	_ = v168
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v188 int64
	_ = v188
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v207 int32
	_ = v207
	var v212 int64
	_ = v212
	var v216 int64
	_ = v216
	var v220 int64
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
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
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int64
	_ = v372
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v390 int64
	_ = v390
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v418 int64
	_ = v418
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v447 int64
	_ = v447
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v506 int32
	_ = v506
	var v507 int64
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v649 int32
	_ = v649
	v13 = m.G0
	v15 = v13 - int32(160)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = l0
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(160)
	return
L2:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))))
	if v21 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v25 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v237 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if base.Ui32(v239) < base.Ui32(l0) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v33 = m.G0
	v35 = v33 - int32(48)
	v37 = v35 + int32(8)
	v38 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v38
	v41 = v35 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v38
	v45 = v35 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8))) = v38
	v49 = v35 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v38
	v53 = v35 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = v38
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589252, 0, 8))) = v58
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589260, 0, 8))) = v62
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589268, 0, 8))) = v66
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589276, 0, 8))) = v70
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589284, 0, 8))) = v74
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589292, 0, 8))) = v78
	goto L7
L7:
	;
	v88 = m.G0
	v90 = v88 - int32(48)
	v92 = v90 + int32(8)
	v93 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = v93
	v96 = v90 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v93
	v100 = v90 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8))) = v93
	v104 = v90 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8))) = v93
	v108 = v90 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8))) = v93
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8))) = v93
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 8))) = v113
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 8))) = v117
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589092, 0, 8))) = v121
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589100, 0, 8))) = v125
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589108, 0, 8))) = v129
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589116, 0, 8))) = v133
	goto L8
L8:
	;
	v143 = m.G0
	v145 = v143 - int32(48)
	v147 = v145 + int32(8)
	v148 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8))) = v148
	v151 = v145 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8))) = v148
	v155 = v145 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8))) = v148
	v159 = v145 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8))) = v148
	v163 = v145 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8))) = v148
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v148
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 8))) = v168
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 8))) = v172
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589220, 0, 8))) = v176
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589228, 0, 8))) = v180
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589236, 0, 8))) = v184
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589244, 0, 8))) = v188
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589072, 0, 4))) = int32(0)
	v199 = m.G0
	v201 = v199 - int32(32)
	v203 = v201 + int32(16)
	v204 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 8))) = v204
	v207 = v201 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8))) = v204
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 8))) = v204
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589048, 0, 8))) = v212
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589056, 0, 8))) = v216
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589064, 0, 8))) = v220
	goto L12
L10:
	;
	v226 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))) = uint8(v226)
	v228 = int32(27589028)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4))) = int32(0)
	F__Z24fil_crypt_set_thread_cntj(m, v229)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	return
L15:
	;
	goto L5
L16:
	;
	v530 = int32(27589076)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 4)))
	if v532 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4))) = l0
	v245 = int32(0)
	goto L20
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v239) <= base.Ui32(l0) {
		goto L16
	} else {
		goto L100
	}
L20:
	;
	if base.Ui32(l0-v239) <= base.Ui32(v245) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v261 = F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m, v15+int32(148), int32(12466))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	base.MemoryFill(m, v15+int32(8), int32(0), int32(140))
	goto L24
L24:
	;
	v270 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v15+int32(8))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v513 = F__ZNSt3__26threadD2Ev(m, v261)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L14
	} else {
		goto L99
	}
L26:
	;
	v506 = int32(m.ExcTag)
	v507 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v510 = F__ZNSt3__26threadD2Ev(m, v261)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L14
	} else {
		goto L98
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8913746)
	goto L28
L28:
	;
	v276 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v270, v15+int32(156))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	F__ZN2ib4infoD2Ev(m, v270)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L26
	} else {
		goto L96
	}
L30:
	;
	v486 = int32(m.ExcTag)
	v487 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN2ib4infoD2Ev(m, v270)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L26
	} else {
		goto L95
	}
L31:
	;
	v279 = v245 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v279
	v283 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v276, v15+int32(4))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8926412)
	v289 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v283, v15+int32(156))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v291
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v294 = m.G0
	v296 = v294 - int32(160)
	m.G0 = v296
	v300 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v296+int32(16))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302-int32(12))), 0, 4)))
	goto L35
L35:
	;
	v306 = F__ZNSt3__26locale7classicEv(m)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v403 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 11, 1))))
	if v403 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L37:
	;
	v396 = int32(m.ExcTag)
	v397 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v296
	v400 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m, v300)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L30
	} else {
		goto L75
	}
L38:
	;
	v310 = v305 + v300
	v313 = F__ZNSt3__26localeC1ERKS0_(m, v296+int32(12), v310+int32(28))
	mBase = m.M
	goto L39
L39:
	;
	goto L41
L40:
	;
	v354 = F__ZNSt3__26localeD1Ev(m, v296+int32(12))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L37
	} else {
		goto L55
	}
L41:
	;
	F__ZNSt3__28ios_base5imbueERKNS_6localeE(m, v296, v310, v306)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v336 = v296 + int32(156)
	v338 = v318 + int32(4)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4))) = v339
	if v339 != int32(27464528) {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	v326 = int32(m.ExcTag)
	v327 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v296
	v332 = F__ZNSt3__26localeD1Ev(m, v296+int32(12))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L37
	} else {
		goto L48
	}
L44:
	;
	v316 = F__ZNSt3__26localeD1Ev(m, v296)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 24, 4)))
	if v318 == int32(0) {
		goto L40
	} else {
		goto L46
	}
L46:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	m.T0[v322].(func(*base.Module, int32, int32))(m, v318, v306)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	{
		m.ExcTag = uint32(v326)
		m.ExcVals[0] = uint64(v327)
		m.ExcPending = 1
	}
	goto L37
L49:
	;
	v346 = F__ZNSt3__26localeaSERKS0_(m, v338, v306)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L37
	} else {
		goto L53
	}
L50:
	;
	v345 = base.AtomicRmwAdd32(m, v339, int32(4), int32(1))
	goto L52
L51:
	;
	goto L52
L52:
	;
	goto L49
L53:
	;
	v348 = F__ZNSt3__26localeD1Ev(m, v336)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L37
	} else {
		goto L54
	}
L54:
	;
	goto L40
L55:
	;
	v356 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, v300, v293)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L37
	} else {
		goto L56
	}
L56:
	;
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v296, v300+int32(4))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L37
	} else {
		goto L57
	}
L57:
	;
	goto L58
L58:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	v363 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 11, 1))))
	v365 = base.B2i32(v363 < int32(0))
	if v363 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L36
L60:
	;
	v371 = int32(m.ExcTag)
	v372 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v296
	v375 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 11, 1))))
	if v375 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	v366 = v362
	goto L63
L62:
	;
	v366 = v296
	goto L63
L63:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 4, 4)))
	if v363 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v368 = v367
	goto L66
L65:
	;
	v368 = v363
	goto L66
L66:
	;
	v369 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v289, v366, v368)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L60
	} else {
		goto L67
	}
L67:
	;
	goto L59
L68:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	if v379 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	{
		m.ExcTag = uint32(v371)
		m.ExcVals[0] = uint64(v372)
		m.ExcPending = 1
	}
	goto L37
L71:
	;
	goto L70
L72:
	;
	F_dlfree(m, v379)
	mBase = m.M
	goto L71
L73:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v383 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v387 = F_malloc_usable_size(m, v379)
	mBase = m.M
	v390 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v387))
	goto L72
L75:
	;
	{
		m.ExcTag = uint32(v396)
		m.ExcVals[0] = uint64(v397)
		m.ExcPending = 1
	}
	goto L30
L76:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	if v407 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v421
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421-int32(12))), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+v425)), 0, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4))) = int32(16856140)
	v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 47, 1))))
	if v432 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v407)
	mBase = m.M
	goto L79
L81:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v411 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v415 = F_malloc_usable_size(m, v407)
	mBase = m.M
	v418 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v415))
	goto L80
L83:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 44, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 36, 4)))
	if v436 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4))) = int32(16855732)
	v453 = F__ZNSt3__26localeD1Ev(m, v300+int32(8))
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L30
	} else {
		goto L90
	}
L86:
	;
	goto L85
L87:
	;
	F_dlfree(m, v436)
	mBase = m.M
	goto L86
L88:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v440 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v444 = F_malloc_usable_size(m, v436)
	mBase = m.M
	v447 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v444))
	goto L87
L90:
	;
	v457 = F__ZNSt3__28ios_baseD2Ev(m, v300+int32(56))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L30
	} else {
		goto L91
	}
L91:
	;
	m.G0 = v296 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8919135)
	v466 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v289, v15+int32(156))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L30
	} else {
		goto L92
	}
L92:
	;
	v470 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v466, v15+int32(152))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L30
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 156, 4))) = int32(8863664)
	v476 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v470, v15+int32(156))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L30
	} else {
		goto L94
	}
L94:
	;
	goto L29
L95:
	;
	{
		m.ExcTag = uint32(v486)
		m.ExcVals[0] = uint64(v487)
		m.ExcPending = 1
	}
	goto L26
L96:
	;
	F__ZNSt3__26thread6detachEv(m, v261)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L26
	} else {
		goto L97
	}
L97:
	;
	goto L25
L98:
	;
	{
		m.ExcTag = uint32(v506)
		m.ExcVals[0] = uint64(v507)
		m.ExcPending = 1
	}
	goto L14
L99:
	;
	v245 = v279
	goto L20
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4))) = l0
	goto L16
L101:
	;
	v556 = int32(27589204)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v558 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L102:
	;
	v536 = F___private_cond_signal(m, v530, int32(-1))
	mBase = m.M
	goto L101
L103:
	;
	goto L104
L104:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 12, 4)))
	if v537 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v539 = int32(27589084)
	goto L108
L106:
	;
	goto L107
L107:
	;
	goto L101
L108:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 4)))
	v546 = base.AtomicRmwCmpxchg32(m, v539, int32(0), v542, v542+int32(1))
	if v542 != v546 {
		goto L108
	} else {
		goto L110
	}
L109:
	;
	F___wasilibc_futex_wake_wasix(m, v539, int32(2147483647))
	mBase = m.M
	goto L107
L110:
	;
	goto L109
L111:
	;
	v584 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if v584 != v586 {
		goto L121
	} else {
		goto L122
	}
L112:
	;
	v562 = F___private_cond_signal(m, v556, int32(-1))
	mBase = m.M
	goto L111
L113:
	;
	goto L114
L114:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
	if v563 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v565 = int32(27589212)
	goto L118
L116:
	;
	goto L117
L117:
	;
	goto L111
L118:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
	v572 = base.AtomicRmwCmpxchg32(m, v565, int32(0), v568, v568+int32(1))
	if v568 != v572 {
		goto L118
	} else {
		goto L120
	}
L119:
	;
	F___wasilibc_futex_wake_wasix(m, v565, int32(2147483647))
	mBase = m.M
	goto L117
L120:
	;
	goto L119
L121:
	;
	goto L124
L122:
	;
	goto L123
L123:
	;
	v622 = int32(27589076)
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 0, 4)))
	if v624 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L124:
	;
	v603 = F___pthread_cond_timedwait(m, int32(27589252), int32(27589048), int32(0))
	mBase = m.M
	goto L126
L125:
	;
	goto L123
L126:
	;
	v606 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589032), int32(0), 4)))))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589028, 0, 4)))
	if v606 != v608 {
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v649 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	goto L1
L129:
	;
	v628 = F___private_cond_signal(m, v622, int32(-1))
	mBase = m.M
	goto L128
L130:
	;
	goto L131
L131:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589076, 12, 4)))
	if v629 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v631 = int32(27589084)
	goto L135
L133:
	;
	goto L134
L134:
	;
	goto L128
L135:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589084, 0, 4)))
	v638 = base.AtomicRmwCmpxchg32(m, v631, int32(0), v634, v634+int32(1))
	if v634 != v638 {
		goto L135
	} else {
		goto L137
	}
L136:
	;
	F___wasilibc_futex_wake_wasix(m, v631, int32(2147483647))
	mBase = m.M
	goto L134
L137:
	;
	goto L136
}
func F__Z24fsp_apply_init_file_pageP11buf_block_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		base.MemoryFill(m, v7, int32(0), v6)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v12 = base.I32_wrap_i64(v11)
	v13 = int32(16)
	v16 = int32(-16711936)
	v18 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(base.Ui32((v12^base.I32_rotr(v12, v13))&v16)>>(uint(v18)%32)) ^ base.I32_rotr(v12, v18)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = int64(-1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v30 = base.I32_wrap_i64(int64(base.Ui64(v11) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 34, 4))) = int32(base.Ui32((v30^base.I32_rotr(v30, v13))&v16)>>(uint(v18)%32)) ^ base.I32_rotr(v30, v18)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v42 != 0 {
		v45 = base.AtomicLoad32_16u(m, l0, int32(178))
		v47 = v45 & int32(7)
		if v47 != 0 {
			v50 = int32(512) << (uint(v47) % 32)
		} else {
			v50 = int32(0)
		}
		if v50 != 0 {
			base.MemoryFill(m, v42, int32(0), v50)
		} else {
		}
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v55
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8))) = int64(-1)
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 34, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 34, 4))) = v62
	} else {
	}
	return
}
func F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v199 int32
	_ = v199
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v302, v302__h uint64
	_, _ = v302, v302__h
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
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
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v526 int32
	_ = v526
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 588, 4)))
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = v4
	v35 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v21 + int32(16)
	return
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v35<<(uint(int32(2))%32))), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 192, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 124, 4)))
	if v52 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v68 = v21 + int32(12)
	if v68 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	v63 = int32(0)
	v64 = v35 - v34
	v65 = v34
	goto L8
L10:
	;
	goto L11
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v60 = base.B2i32(v58 != int32(1))
	if v58 != int32(1) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v61 = v34
	goto L14
L13:
	;
	v61 = v35 - v34
	goto L14
L14:
	;
	v63 = v60
	v64 = v61
	v65 = v60 + v34
	goto L8
L15:
	;
	v526 = v35 + int32(1)
	if v526 != v24 {
		v34 = v65
		v35 = v526
		goto L4
	} else {
		goto L115
	}
L16:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v233 != 0 {
		goto L70
	} else {
		goto L71
	}
L17:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v226 == int32(0) {
		goto L15
	} else {
		goto L69
	}
L18:
	;
	if v212 == int32(-1) {
		goto L17
	} else {
		goto L66
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = int32(-1)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v83&int32(64) != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4)))
	v82 = v74 + v64<<(uint(int32(5))%32)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 4)))
	v82 = v78 + v64*int32(20)
	goto L22
L26:
	;
	v212 = v199
	goto L18
L27:
	;
	v86 = int32(-1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v91 = int32(base.Ui32(v87)>>(uint(int32(20))%32)) & int32(1023)
	if v91 == int32(0) {
		v199 = v86
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	v119 = v117 & int32(1023)
	if v119 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v96 = int32(0)
	v99 = v94
	goto L31
L31:
	;
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(8))), 0, 2))))
	if v105&int32(4095) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v199 = v86
	goto L26
L33:
	;
	v113 = v96 + int32(1)
	if v91 != v113 {
		v96 = v113
		v99 = v99 + int32(12)
		goto L31
	} else {
		goto L36
	}
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v108 != v82 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v212 = v96
	goto L18
L36:
	;
	goto L32
L37:
	;
	v199 = int32(-1)
	goto L26
L38:
	;
	goto L39
L39:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v125 = int32(0)
	v127 = v122
	goto L42
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v131 == v82 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L37
L44:
	;
	if v68 == int32(0) {
		v199 = v125
		goto L26
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v139 = v125 + int32(1)
	if v119 != v139 {
		v125 = v139
		v127 = v127 + int32(12)
		goto L42
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v125
	v212 = v125
	goto L18
L48:
	;
	goto L43
L66:
	;
	v217 = l2 + v212*int32(20)
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))))
	if v218&int32(1) != 0 {
		goto L17
	} else {
		goto L67
	}
L67:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	if v221 != int32(-1) {
		goto L16
	} else {
		goto L68
	}
L68:
	;
	goto L17
L69:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 102, 1))))
	v231 = v229 | v230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v231)
	goto L15
L70:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 102, 1))))
	v238 = v234 & (v235 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v238)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	v241 = v240
	goto L72
L71:
	;
	v241 = v221
	goto L72
L72:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v212*int32(12))), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 152, 4)))
	v251 = m.T0[v250].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L6
	} else {
		goto L73
	}
L73:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v253) {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 1, 1))))
	if v498&int32(2) != 0 {
		goto L15
	} else {
		goto L114
	}
L75:
	;
	v363 = (v354 - v247) & int32(7)
	if v363 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L76:
	;
	v347 = v248
	v354 = v266
	goto L75
L77:
	;
	base.MemoryCopy(m, v340, v248, v241)
	goto L15
L78:
	;
	if v241 == int32(0) {
		goto L15
	} else {
		goto L102
	}
L79:
	;
	v257 = int32(1) << (uint(v253) % 32)
	if v257&int32(4114) == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v330 == int32(0) {
		goto L15
	} else {
		goto L101
	}
L81:
	;
	if v257&int32(16416) != 0 {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 192, 4)))
	v314 = m.T0[v313].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L6
	} else {
		goto L93
	}
L84:
	;
	if v253 != int32(6) {
		goto L78
	} else {
		goto L85
	}
L85:
	;
	v266 = v241 + v247
	if v241 == int32(0) {
		goto L74
	} else {
		goto L86
	}
L86:
	;
	if base.Ui32(v241) < base.Ui32(int32(16)) {
		goto L76
	} else {
		goto L87
	}
L87:
	;
	if base.B2i32(base.Ui32(v248) < base.Ui32(v266))&base.B2i32(base.Ui32(v247) < base.Ui32(v248+v241)) != 0 {
		goto L76
	} else {
		goto L88
	}
L88:
	;
	v278 = v241 & int32(-16)
	v284 = v248
	v286 = v266 - int32(16)
	v293 = v278
	goto L89
L89:
	;
	v299 = int32(0)
	base.Simd_p_fx196(m, v284, v286, 0x0, 0x0)
	v305 = int32(16)
	v310 = v293 - v305
	if v310 != 0 {
		v284 = v284 + v305
		v286 = v286 - v305
		v293 = v310
		goto L89
	} else {
		goto L91
	}
L90:
	;
	if v241 == v278 {
		goto L74
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	v347 = v248 + v278
	v354 = v266 - v278
	goto L75
L93:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 240, 4)))
	v318 = m.T0[v317].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L6
	} else {
		goto L94
	}
L94:
	;
	if v318 == int32(15) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 228, 4)))
	v324 = m.T0[v323].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L6
	} else {
		goto L98
	}
L96:
	;
	v329 = v247
	goto L97
L97:
	;
	if v241 != 0 {
		v340 = v329
		goto L77
	} else {
		goto L100
	}
L98:
	;
	v327 = F__Z28row_mysql_store_true_var_lenPhmm(m, v247, v241, v251-v324)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L6
	} else {
		goto L99
	}
L99:
	;
	v329 = v327
	goto L97
L100:
	;
	goto L15
L101:
	;
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 102, 1))))
	v335 = v333 | v334
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v335)
	goto L15
L102:
	;
	v340 = v247
	goto L77
L103:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v247-v354) {
		goto L74
	} else {
		goto L110
	}
L104:
	;
	v395 = v354
	v396 = v347
	goto L103
L105:
	;
	goto L106
L106:
	;
	v369 = v354
	v370 = v347
	v371 = v363
	goto L107
L107:
	;
	v384 = int32(1)
	v385 = v369 - v384
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))) = uint8(v386)
	v389 = v370 + v384
	v391 = v371 - v384
	if v391 != 0 {
		v369 = v385
		v370 = v389
		v371 = v391
		goto L107
	} else {
		goto L109
	}
L108:
	;
	v395 = v385
	v396 = v389
	goto L103
L109:
	;
	goto L108
L110:
	;
	v416 = v395
	v417 = v396
	goto L111
L111:
	;
	v431 = int32(1)
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v431)), 0, 1))) = uint8(v433)
	v435 = int32(2)
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v431)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v435)), 0, 1))) = uint8(v439)
	v441 = int32(3)
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v435)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v441)), 0, 1))) = uint8(v445)
	v447 = int32(4)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v441)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v447)), 0, 1))) = uint8(v451)
	v453 = int32(5)
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v447)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v453)), 0, 1))) = uint8(v457)
	v459 = int32(6)
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v453)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v459)), 0, 1))) = uint8(v463)
	v465 = int32(7)
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v459)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416-v465)), 0, 1))) = uint8(v469)
	v471 = int32(8)
	v472 = v416 - v471
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v465)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))) = uint8(v475)
	if v472 != v247 {
		v416 = v472
		v417 = v417 + v471
		goto L111
	} else {
		goto L113
	}
L112:
	;
	goto L74
L113:
	;
	goto L112
L114:
	;
	v502 = v266 - int32(1)
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))))
	v505 = v503 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))) = uint8(v505)
	goto L15
L115:
	;
	goto L5
}
func F__Z24make_schemata_old_formatP3THDP15st_schema_table(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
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
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v128 int64
	_ = v128
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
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
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	v8 = m.G0
	v10 = v8 - int32(176)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2320, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 368, 4)))
	if v14 != 0 {
		v282 = int32(0)
		m.G0 = v10 + int32(176)
		return v282
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v17
		v19 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v19
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(549755814016)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v19)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v30 = F_alloc_root(m, v28, int32(176))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v40 = int32(1)
			if v30 == int32(0) {
				v282 = v40
				m.G0 = v10 + int32(176)
				return v282
			} else {
				v45 = int32(16786520)
				v48 = v15 + int32(56)
				v50 = int32(0)
				v51, v51__h = 0x0, 0x0
				v52 = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v52
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 10, 1))) = uint8(v50)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 2))) = uint16(v50)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v50
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16260496)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v52
				base.Simd_p_v128_store(m, v30, int32(32), v51, v51__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 2))) = uint16(v50)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 8))) = int64(-72057594037927932)
				v75 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))) = uint8(v75)
				if v61&int32(4096) != 0 {
					v81 = int32(223)
				} else {
					v81 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v81
				v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 8))) = v84
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 8))) = v84
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v30
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2320, 4)))
				if v91 == int32(0) {
				} else {
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 560, 4)))
					v95 = int32(1)
					if base.Ui32(v95) < base.Ui32(v94-v95) {
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 512, 4))) = v99 + int32(1)
					}
				}
				v103 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v103
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16261360)
				v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))))
				v109 = v107 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 2))) = uint16(v109)
				v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 84, 8))) = v111
				v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 92, 8))) = v113
				v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 108, 4))) = v13 + int32(44)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 8))) = v115
				v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 8))) = v118
				v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 120, 8))) = v120
				v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 144, 4))) = int32(131071)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 136, 8))) = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 8))) = v122
				v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4))) = v103
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 148, 4))) = int32(16266812)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(16265924)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 8))) = v128
				base.Simd_p_v128_store(m, v30, int32(152), v51, v51__h)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 1))) = uint8(v103)
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2320, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = int32(2)
				if v141 == v103 {
				} else {
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 560, 4)))
					if v146 == int32(1) {
					} else {
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 528, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 528, 4))) = v149 + int32(1)
					}
				}
				v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))))
				v155 = v153 | int32(4)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))) = uint16(v155)
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 2320, 4)))
				v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 560, 4)))
				if v161 == int32(12) {
					v164 = v157 + int32(1608)
				} else {
					v164 = v160
				}
				v165 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v164, l0, v30)
				mBase = m.M
				v166 = m.ExcPending
				if v166 != 0 {
					v247 = int32(m.ExcTag)
					v248 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v251 == int32(1) {
						v254 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
						v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v256)
						mBase = m.M
						v258 = m.ExcPending
						if v258 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v264 = m.ExcPending
							if v264 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v247)
								m.ExcVals[0] = uint64(v248)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v247)
							m.ExcVals[0] = uint64(v248)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v165 != 0 {
						v282 = v40
						m.G0 = v10 + int32(176)
						return v282
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(0)
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4)))
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4)))
						v173 = F__ZN6String6appendEPKcm(m, v10+int32(8), v171, v172)
						mBase = m.M
						v174 = m.ExcPending
						if v174 != 0 {
							v247 = int32(m.ExcTag)
							v248 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v251 == int32(1) {
								v254 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
								v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v256)
								mBase = m.M
								v258 = m.ExcPending
								if v258 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v264 = m.ExcPending
									if v264 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v247)
										m.ExcVals[0] = uint64(v248)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v247)
									m.ExcVals[0] = uint64(v248)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2384, 4)))
							if v175 == int32(0) {
								v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v30, l0, v238, v239, v240)
								mBase = m.M
								v242 = m.ExcPending
								if v242 != 0 {
									v247 = int32(m.ExcTag)
									v248 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v251 == int32(1) {
										v254 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v256)
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v264 = m.ExcPending
											if v264 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v247)
												m.ExcVals[0] = uint64(v248)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v247)
											m.ExcVals[0] = uint64(v248)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v266 = int32(0)
									v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v267 != int32(1) {
										v282 = v266
										m.G0 = v10 + int32(176)
										return v282
									} else {
										v270 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v270)
										v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v272)
										mBase = m.M
										v274 = m.ExcPending
										if v274 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v280 = m.ExcPending
											if v280 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v282 = v266
											m.G0 = v10 + int32(176)
											return v282
										}
									}
								}
							} else {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4)))
								if v178 == int32(0) {
									v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
									v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v30, l0, v238, v239, v240)
									mBase = m.M
									v242 = m.ExcPending
									if v242 != 0 {
										v247 = int32(m.ExcTag)
										v248 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v251 == int32(1) {
											v254 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
											v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v256)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v247)
													m.ExcVals[0] = uint64(v248)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v247)
												m.ExcVals[0] = uint64(v248)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v266 = int32(0)
										v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v267 != int32(1) {
											v282 = v266
											m.G0 = v10 + int32(176)
											return v282
										} else {
											v270 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v270)
											v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v272)
											mBase = m.M
											v274 = m.ExcPending
											if v274 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v280 = m.ExcPending
												if v280 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v282 = v266
												m.G0 = v10 + int32(176)
												return v282
											}
										}
									}
								} else {
									v185 = F__ZN6String6appendEPKcm(m, v10+int32(8), int32(8897846), int32(2))
									mBase = m.M
									v186 = m.ExcPending
									if v186 != 0 {
										v247 = int32(m.ExcTag)
										v248 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v251 == int32(1) {
											v254 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
											v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v256)
											mBase = m.M
											v258 = m.ExcPending
											if v258 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v247)
													m.ExcVals[0] = uint64(v248)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v247)
												m.ExcVals[0] = uint64(v248)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2384, 4)))
										v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4)))
										if v188 == int32(0) {
											v225 = int32(41)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))) = uint8(v225)
											v232 = F__ZN6String6appendEPKcm(m, v10+int32(8), v10+int32(175), int32(1))
											mBase = m.M
											v233 = m.ExcPending
											if v233 != 0 {
												v247 = int32(m.ExcTag)
												v248 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
												if v251 == int32(1) {
													v254 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
													v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													F_my_free(m, v256)
													mBase = m.M
													v258 = m.ExcPending
													if v258 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v264 = m.ExcPending
														if v264 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v247)
															m.ExcVals[0] = uint64(v248)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v247)
														m.ExcVals[0] = uint64(v248)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
												v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v30, l0, v238, v239, v240)
												mBase = m.M
												v242 = m.ExcPending
												if v242 != 0 {
													v247 = int32(m.ExcTag)
													v248 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
													if v251 == int32(1) {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
														v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														F_my_free(m, v256)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v264 = m.ExcPending
															if v264 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v247)
																m.ExcVals[0] = uint64(v248)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v247)
															m.ExcVals[0] = uint64(v248)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													v266 = int32(0)
													v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
													if v267 != int32(1) {
														v282 = v266
														m.G0 = v10 + int32(176)
														return v282
													} else {
														v270 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v270)
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														F_my_free(m, v272)
														mBase = m.M
														v274 = m.ExcPending
														if v274 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v280 = m.ExcPending
															if v280 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v282 = v266
															m.G0 = v10 + int32(176)
															return v282
														}
													}
												}
											}
										} else {
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
											v193 = v192 + v188
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
											if base.Ui32(v194) <= base.Ui32(v193) {
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
												if base.Ui32(v196) <= base.Ui32(int32(4095)) {
													v202 = v196<<(uint(int32(1))%32) + int32(128)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v202
													v204 = v202
												} else {
													v204 = v196
												}
												v208 = F__ZN13Binary_string11realloc_rawEm(m, v10+int32(12), v193+v204)
												mBase = m.M
												v209 = m.ExcPending
												if v209 != 0 {
													v247 = int32(m.ExcTag)
													v248 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
													if v251 == int32(1) {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
														v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														F_my_free(m, v256)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v264 = m.ExcPending
															if v264 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v247)
																m.ExcVals[0] = uint64(v248)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v247)
															m.ExcVals[0] = uint64(v248)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													if v208 != 0 {
													} else {
														v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														v213 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v193)), 0, 1))) = uint8(v213)
														if v188 != 0 {
															v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
															base.MemoryCopy(m, v215+v216, v191, v188)
														} else {
														}
														v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v219 + v188
													}
													v225 = int32(41)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))) = uint8(v225)
													v232 = F__ZN6String6appendEPKcm(m, v10+int32(8), v10+int32(175), int32(1))
													mBase = m.M
													v233 = m.ExcPending
													if v233 != 0 {
														v247 = int32(m.ExcTag)
														v248 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
														if v251 == int32(1) {
															v254 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
															v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															F_my_free(m, v256)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v264 = m.ExcPending
																if v264 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v247)
																	m.ExcVals[0] = uint64(v248)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v247)
																m.ExcVals[0] = uint64(v248)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v30, l0, v238, v239, v240)
														mBase = m.M
														v242 = m.ExcPending
														if v242 != 0 {
															v247 = int32(m.ExcTag)
															v248 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
															if v251 == int32(1) {
																v254 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
																v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																F_my_free(m, v256)
																mBase = m.M
																v258 = m.ExcPending
																if v258 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v264 = m.ExcPending
																	if v264 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v247)
																		m.ExcVals[0] = uint64(v248)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v247)
																	m.ExcVals[0] = uint64(v248)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															v266 = int32(0)
															v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
															if v267 != int32(1) {
																v282 = v266
																m.G0 = v10 + int32(176)
																return v282
															} else {
																v270 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v270)
																v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																F_my_free(m, v272)
																mBase = m.M
																v274 = m.ExcPending
																if v274 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v280 = m.ExcPending
																	if v280 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v282 = v266
																	m.G0 = v10 + int32(176)
																	return v282
																}
															}
														}
													}
												}
											} else {
												v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												v213 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v193)), 0, 1))) = uint8(v213)
												if v188 != 0 {
													v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
													base.MemoryCopy(m, v215+v216, v191, v188)
												} else {
												}
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v219 + v188
												v225 = int32(41)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))) = uint8(v225)
												v232 = F__ZN6String6appendEPKcm(m, v10+int32(8), v10+int32(175), int32(1))
												mBase = m.M
												v233 = m.ExcPending
												if v233 != 0 {
													v247 = int32(m.ExcTag)
													v248 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
													if v251 == int32(1) {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
														v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														F_my_free(m, v256)
														mBase = m.M
														v258 = m.ExcPending
														if v258 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v264 = m.ExcPending
															if v264 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v247)
																m.ExcVals[0] = uint64(v248)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v247)
															m.ExcVals[0] = uint64(v248)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
													F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v30, l0, v238, v239, v240)
													mBase = m.M
													v242 = m.ExcPending
													if v242 != 0 {
														v247 = int32(m.ExcTag)
														v248 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
														if v251 == int32(1) {
															v254 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v254)
															v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															F_my_free(m, v256)
															mBase = m.M
															v258 = m.ExcPending
															if v258 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v264 = m.ExcPending
																if v264 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v247)
																	m.ExcVals[0] = uint64(v248)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v247)
																m.ExcVals[0] = uint64(v248)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v266 = int32(0)
														v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
														if v267 != int32(1) {
															v282 = v266
															m.G0 = v10 + int32(176)
															return v282
														} else {
															v270 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v270)
															v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															F_my_free(m, v272)
															mBase = m.M
															v274 = m.ExcPending
															if v274 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v280 = m.ExcPending
																if v280 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v282 = v266
																m.G0 = v10 + int32(176)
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
						}
					}
				}
			}
		}
	}
}
func F__Z24mysql_ha_cleanup_no_freeP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = l0 + int32(7204)
	v9 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if base.Ui32(v9) < base.Ui32(v13) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v9*int32(12))), 8, 4)))
	v20 = v19
	goto L9
L8:
	;
	v20 = int32(0)
	goto L9
L9:
	;
	goto L6
L10:
	;
	F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m, v20)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v25 = v9 + int32(1)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if base.Ui32(v25) < base.Ui32(v26) {
		v9 = v25
		goto L4
	} else {
		goto L15
	}
L13:
	;
	return
L14:
	;
	goto L12
L15:
	;
	goto L5
}
func F__Z24non_existing_table_errori(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	v3 = int32(1)
	if l0 <= int32(1145) {
		switch l0 - int32(29) {
		case 0, 15:
			v26 = v3
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
			v26 = int32(0)
		default:
			switch l0 - int32(138) {
			case 0, 17:
				v26 = v3
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
				v26 = int32(0)
			default:
				if l0 != int32(6) {
					v26 = int32(0)
				} else {
					v18 = m.G1
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(368))), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					if v22 == int32(44) {
						v26 = v3
					} else {
						v26 = int32(0)
					}
				}
			}
		}
	} else {
		if l0 == int32(1146) {
			v26 = v3
		} else {
			if l0 == int32(1347) {
				v26 = v3
			} else {
				if l0 != int32(1932) {
					v26 = int32(0)
				} else {
					v26 = v3
				}
			}
		}
	}
	return v26
}
func F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v565 int32
	_ = v565
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v670 int32
	_ = v670
	var v682 int32
	_ = v682
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v805 int32
	_ = v805
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v871 int32
	_ = v871
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v903 int32
	_ = v903
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v963 int32
	_ = v963
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v995 int32
	_ = v995
	var v1000 int32
	_ = v1000
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1086 int32
	_ = v1086
	var v1094 int32
	_ = v1094
	var v1103 int32
	_ = v1103
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1133 int32
	_ = v1133
	var v1134 int64
	_ = v1134
	var v1135 int64
	_ = v1135
	var v1137 int64
	_ = v1137
	var v1139 int64
	_ = v1139
	var v1142 int64
	_ = v1142
	var v1144 int64
	_ = v1144
	var v1146 int64
	_ = v1146
	var v1148 int64
	_ = v1148
	var v1170 int32
	_ = v1170
	var v1171 int64
	_ = v1171
	var v1206 int64
	_ = v1206
	var v1211 int32
	_ = v1211
	var v1216 int32
	_ = v1216
	var v1219 int32
	_ = v1219
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1267 int32
	_ = v1267
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1318 int32
	_ = v1318
	var v1321 int32
	_ = v1321
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1380 int32
	_ = v1380
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1391 int32
	_ = v1391
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1430 int32
	_ = v1430
	var v1433 int32
	_ = v1433
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1477 int32
	_ = v1477
	var v1480 int32
	_ = v1480
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1493 int32
	_ = v1493
	var v1501 int32
	_ = v1501
	var v1504 int32
	_ = v1504
	var v1513 int32
	_ = v1513
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1570 int32
	_ = v1570
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1604 int32
	_ = v1604
	var v1607 int32
	_ = v1607
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1617 int32
	_ = v1617
	var v1623 int32
	_ = v1623
	var v1631 int32
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1696 int32
	_ = v1696
	var v1699 int32
	_ = v1699
	var v1702 int32
	_ = v1702
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1722 int32
	_ = v1722
	var v1724 int32
	_ = v1724
	var v1728 int32
	_ = v1728
	var v1739 int32
	_ = v1739
	var v1742 int32
	_ = v1742
	var v1756 int32
	_ = v1756
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1776 int32
	_ = v1776
	var v1786 int32
	_ = v1786
	var v1808 int32
	_ = v1808
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1816 int32
	_ = v1816
	var v1825 int32
	_ = v1825
	var v1848 int32
	_ = v1848
	var v1850 int32
	_ = v1850
	var v1881 int32
	_ = v1881
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1921 int32
	_ = v1921
	var v1950 int32
	_ = v1950
	v7 = int32(0)
	v30 = m.G0
	v32 = v30 - int32(624)
	m.G0 = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v38 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v39 = l0 + int32(172)
	goto L3
L2:
	;
	v39 = v7
	goto L3
L3:
	;
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 604, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 600, 4))) = v40
	v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 42, 1))))
	if v40 <= v46 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v49 = int32(116)
	goto L6
L5:
	;
	v49 = int32(112)
	goto L6
L6:
	;
	v50 = v34 + v49
	v51 = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v60 = F__Z24page_dir_find_owner_slotPKh(m, v50)
	mBase = m.M
	if v60 <= v51 {
		v197 = v51
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v199 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v199)
	if v197 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L8:
	;
	goto L7
L9:
	;
	v64 = int32(0) - v59
	v65 = v64 & v50
	v70 = int32(8)
	v71 = v65 + v59 - v60<<(uint(int32(1))%32) - v70
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v77 = v72<<(uint(v70)%32) | int32(base.Ui32(v72)>>(uint(v70)%32))
	v79 = v77 & int32(65535)
	if base.Ui32(v79) < base.Ui32(int32(99)) {
		v197 = v51
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v82 = v64 & v71
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(40))), 0, 2))))
	v86 = int32(8)
	if base.Ui32((v85<<(uint(v86)%32)|int32(base.Ui32(v85)>>(uint(v86)%32)))&int32(65535)) < base.Ui32(v79) {
		v197 = v51
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v96 = v82 + v77&int32(65535)
	v97 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 42, 1))))
	if v97 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v197 = v185
	goto L8
L13:
	;
	v153 = v96
	goto L28
L14:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 64, 2))))
	if v149 != 0 {
		v185 = v105
		goto L12
	} else {
		goto L27
	}
L15:
	;
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 64, 2))))
	if v146 == int32(0) {
		v185 = v105
		goto L12
	} else {
		goto L26
	}
L16:
	;
	v105 = v96
	goto L19
L17:
	;
	goto L18
L18:
	;
	if v50 != v96 {
		goto L13
	} else {
		goto L25
	}
L19:
	;
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105-int32(2))), 0, 2))))
	if v114 == int32(0) {
		v197 = v51
		goto L8
	} else {
		goto L21
	}
L20:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105-int32(3))), 0, 1))))
	switch v141 & int32(7) {
	case 0, 4:
		goto L15
	case 1:
		goto L14
	case 2:
		v185 = v105
		goto L12
	default:
		v197 = v51
		goto L8
	}
L21:
	;
	v117 = int32(8)
	v125 = (v59 - int32(1)) & (v105 + (v114<<(uint(v117)%32)|int32(base.Ui32(v114)>>(uint(v117)%32)))&int32(65535))
	if base.Ui32(v125) < base.Ui32(int32(99)) {
		v197 = v51
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(40))), 0, 2))))
	v129 = int32(8)
	if base.Ui32((v128<<(uint(v129)%32)|int32(base.Ui32(v128)>>(uint(v129)%32)))&int32(65535)) < base.Ui32(v125) {
		v197 = v51
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v137 = v125 + v65
	if v50 != v137 {
		v105 = v137
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v185 = int32(0)
	goto L12
L26:
	;
	v197 = v51
	goto L8
L27:
	;
	v197 = v51
	goto L8
L28:
	;
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(2))), 0, 2))))
	v163 = int32(8)
	v169 = (v162<<(uint(v163)%32) | int32(base.Ui32(v162)>>(uint(v163)%32))) & int32(65535)
	if base.Ui32(v169) < base.Ui32(int32(101)) {
		v197 = v51
		goto L8
	} else {
		goto L30
	}
L29:
	;
	v185 = v153
	goto L12
L30:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(40))), 0, 2))))
	v173 = int32(8)
	if base.Ui32((v172<<(uint(v173)%32)|int32(base.Ui32(v172)>>(uint(v173)%32)))&int32(65535)) < base.Ui32(v169) {
		v197 = v51
		goto L8
	} else {
		goto L31
	}
L31:
	;
	v181 = v169 + v65
	if v50 != v181 {
		v153 = v181
		goto L28
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8705428), int32(808))
	mBase = m.M
	v1950 = m.ExcPending
	if v1950 != 0 {
		goto L68
	} else {
		goto L308
	}
L34:
	;
	m.G0 = v32 + int32(624)
	return v1921
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1889
	v1921 = v1891
	goto L34
L36:
	;
	v1889 = int32(37)
	v1891 = v7
	goto L35
L37:
	;
	goto L38
L38:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	switch (v205-int32(1))&l2&int32(65535) - int32(99) {
	case 0, 2:
		v1889 = v7
		v1891 = v197
		goto L35
	default:
		goto L39
	}
L39:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v216 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 42, 1))))
	if int32(0) <= v216 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v219 = int32(101)
	goto L42
L41:
	;
	v219 = int32(99)
	goto L42
L42:
	;
	v220 = v213 + v219
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220-int32(2))), 0, 2))))
	v224 = int32(8)
	v230 = (v223<<(uint(v224)%32) | int32(base.Ui32(v223)>>(uint(v224)%32))) & int32(65535)
	v231 = int32(0)
	v234 = v231 - v205
	v235 = v220 & v234
	v236 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 42, 1))))
	if v236 < v231 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v223 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v247 = v230
	v248 = int32(116)
	goto L45
L45:
	;
	if base.Ui32(v247) < base.Ui32(v248) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L47:
	;
	goto L48
L48:
	;
	v247 = (v205 - int32(1)) & (v230 + v220)
	v248 = int32(112)
	goto L45
L49:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L50:
	;
	goto L51
L51:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(40))), 0, 2))))
	v254 = int32(8)
	if base.Ui32((v253<<(uint(v254)%32)|int32(base.Ui32(v253)>>(uint(v254)%32)))&int32(65535)) < base.Ui32(v247) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L53:
	;
	goto L54
L54:
	;
	if v39 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v267 = v263&int32(252) | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v267)
	v273 = v263 & int32(3)
	goto L57
L56:
	;
	v273 = int32(1)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 620, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 612, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 608, 4))) = l3
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2&v234)), 64, 2))))
	if v278 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v286 = int32(base.Ui32(v281)>>(uint(int32(20))%32)) & int32(1023)
	goto L60
L59:
	;
	v286 = v7
	goto L60
L60:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 25, 1))))
	if v287&int32(16) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v286 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L62:
	;
	v299 = v247 + v235
	v302 = v32
	goto L65
L63:
	;
	goto L64
L64:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(54))), 0, 2))))
	v386 = int32(8)
	v392 = (v385<<(uint(v386)%32) | int32(base.Ui32(v385)>>(uint(v386)%32))) & int32(65535)
	v393 = int32(0)
	v396 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v393, int32(256), v393)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L68
	} else {
		goto L85
	}
L65:
	;
	if l2 == v299 {
		v1103 = v231
		v1121 = v7
		goto L61
	} else {
		goto L67
	}
L66:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L67:
	;
	v328 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v299, l3, v302, v286, int32(-1), v32+int32(604))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	return int32(0)
L69:
	;
	v332 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, v32+int32(608), v299, v328, l4)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 612, 4))) = v332
	if v332 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L72:
	;
	goto L73
L73:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299-int32(2))), 0, 2))))
	v341 = int32(8)
	v347 = (v340<<(uint(v341)%32) | int32(base.Ui32(v340)>>(uint(v341)%32))) & int32(65535)
	v349 = int32(0)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v353 = (v349 - v351) & v299
	v354 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 42, 1))))
	if v354 < v349 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	if v340 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v365 = v347
	v366 = int32(116)
	goto L76
L76:
	;
	if base.Ui32(v365) < base.Ui32(v366) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L78:
	;
	goto L79
L79:
	;
	v365 = (v351 - int32(1)) & (v299 + v347)
	v366 = int32(112)
	goto L76
L80:
	;
	v1889 = int32(37)
	v1891 = v231
	goto L35
L81:
	;
	goto L82
L82:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(40))), 0, 2))))
	v373 = int32(8)
	if base.Ui32(v365) <= base.Ui32((v372<<(uint(v373)%32)|int32(base.Ui32(v372)>>(uint(v373)%32)))&int32(65535)) {
		v299 = v365 + v353
		v302 = v328
		goto L65
	} else {
		goto L83
	}
L83:
	;
	goto L66
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 604, 4))) = v396
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(36))), 0, 4)))
	v416 = v392 * int32(12)
	v420 = (v416 + int32(4)) & int32(2097144)
	v421 = v414 + v420
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(24))), 0, 4)))
	if base.Ui32(v424) < base.Ui32(v421) {
		goto L90
	} else {
		goto L91
	}
L85:
	;
	if v396 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
	v410 = v401
	goto L84
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 4))) = v396
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4))) = v396
	v410 = v396
	goto L84
L89:
	;
	v450 = m.G0
	v452 = v450 - int32(1248)
	m.G0 = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 1244, 4))) = v443
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v456 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 64, 2))))
	if v456 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v427 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v396, v416)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L68
	} else {
		goto L93
	}
L91:
	;
	v435 = v410
	v436 = v414
	v437 = v421
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+int32(36))), 0, 4))) = v437
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 604, 4)))
	v443 = v441
	v447 = v435 + v436
	goto L89
L93:
	;
	if v427 == int32(0) {
		v443 = v396
		v447 = int32(0)
		goto L89
	} else {
		goto L94
	}
L94:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(36))), 0, 4)))
	v435 = v427
	v436 = v433
	v437 = v433 + v420
	goto L92
L95:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v464 = int32(base.Ui32(v459)>>(uint(int32(20))%32)) & int32(1023)
	goto L97
L96:
	;
	v464 = v7
	goto L97
L97:
	;
	v465 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 32, 2))) = uint16(v465)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 640, 2))) = uint16(v465)
	v471 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 42, 1))))
	if int32(0) <= v471 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v474 = int32(101)
	goto L100
L99:
	;
	v474 = int32(99)
	goto L100
L100:
	;
	v475 = v455 + v474
	v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475-int32(2))), 0, 2))))
	v479 = int32(8)
	v485 = (v478<<(uint(v479)%32) | int32(base.Ui32(v478)>>(uint(v479)%32))) & int32(65535)
	v487 = int32(0)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v490 = v487 - v489
	v491 = v475 & v490
	v492 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 42, 1))))
	if v492 < v487 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	m.G0 = v452 + int32(1248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1086
	v1094 = int32(0)
	if v1086 != 0 {
		v1921 = v1094
		goto L34
	} else {
		goto L197
	}
L102:
	;
	if v478 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	v503 = v485
	v504 = int32(116)
	goto L104
L104:
	;
	v505 = int32(37)
	if base.Ui32(v503) < base.Ui32(v504) {
		v1086 = v505
		goto L101
	} else {
		goto L108
	}
L105:
	;
	v1086 = int32(37)
	goto L101
L106:
	;
	goto L107
L107:
	;
	v503 = (v489 - int32(1)) & (v485 + v475)
	v504 = int32(112)
	goto L104
L108:
	;
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491+int32(40))), 0, 2))))
	v510 = int32(8)
	if base.Ui32((v509<<(uint(v510)%32)|int32(base.Ui32(v509)>>(uint(v510)%32)))&int32(65535)) < base.Ui32(v503) {
		v1086 = v505
		goto L101
	} else {
		goto L109
	}
L109:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v521 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 42, 1))))
	if int32(0) <= v521 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v524 = int32(101)
	goto L112
L111:
	;
	v524 = int32(99)
	goto L112
L112:
	;
	v525 = v518 + v524
	v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525-int32(2))), 0, 2))))
	v529 = int32(8)
	v535 = (v528<<(uint(v529)%32) | int32(base.Ui32(v528)>>(uint(v529)%32))) & int32(65535)
	v537 = v525 & v490
	v538 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 42, 1))))
	if v538 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	if v528 == int32(0) {
		v1086 = v505
		goto L101
	} else {
		goto L116
	}
L114:
	;
	v548 = v535
	v549 = int32(116)
	goto L115
L115:
	;
	if base.Ui32(v548) < base.Ui32(v549) {
		v1086 = v505
		goto L101
	} else {
		goto L117
	}
L116:
	;
	v548 = (v489 - int32(1)) & (v535 + v525)
	v549 = int32(112)
	goto L115
L117:
	;
	v553 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+int32(40))), 0, 2))))
	v554 = int32(8)
	if base.Ui32((v553<<(uint(v554)%32)|int32(base.Ui32(v553)>>(uint(v554)%32)))&int32(65535)) < base.Ui32(v548) {
		v1086 = v505
		goto L101
	} else {
		goto L118
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4))) = l3
	v565 = v548 + v537
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4))) = v565
	v577 = v565
	v578 = v503 + v491
	v581 = v489
	v582 = v452 + int32(640)
	v589 = v452 + int32(32)
	v592 = v7
	goto L119
L119:
	;
	if l2 != v578 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(600))), 0, 4))) = v592
	v1086 = int32(0)
	goto L101
L121:
	;
	v602 = v581 - int32(1)
	switch v602&v577&int32(65535) - int32(99) {
	case 0, 2:
		goto L125
	default:
		v645 = v577
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	goto L120
L124:
	;
	v653 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v578, l3, v582, v464, int32(-1), v452+int32(1244))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L68
	} else {
		goto L132
	}
L125:
	;
	v610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577-int32(2))), 0, 2))))
	v611 = int32(8)
	v617 = (v610<<(uint(v611)%32) | int32(base.Ui32(v610)>>(uint(v611)%32))) & int32(65535)
	v619 = int32(0)
	v621 = (v619 - v581) & v577
	v622 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 42, 1))))
	if v622 < v619 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	if v610 == int32(0) {
		v1086 = v505
		goto L101
	} else {
		goto L129
	}
L127:
	;
	v630 = v617
	v631 = int32(116)
	goto L128
L128:
	;
	if base.Ui32(v630) < base.Ui32(v631) {
		v1086 = v505
		goto L101
	} else {
		goto L130
	}
L129:
	;
	v630 = v602 & (v577 + v617)
	v631 = int32(112)
	goto L128
L130:
	;
	v635 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621+int32(40))), 0, 2))))
	v636 = int32(8)
	if base.Ui32((v635<<(uint(v636)%32)|int32(base.Ui32(v635)>>(uint(v636)%32)))&int32(65535)) < base.Ui32(v630) {
		v1086 = v505
		goto L101
	} else {
		goto L131
	}
L131:
	;
	v645 = v630 + v621
	goto L124
L132:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v645&(v656-int32(1))&int32(65531) == int32(112) {
		v805 = v589
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v1020 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578-int32(2))), 0, 2))))
	v1021 = int32(8)
	v1027 = (v1020<<(uint(v1021)%32) | int32(base.Ui32(v1020)>>(uint(v1021)%32))) & int32(65535)
	v1029 = int32(0)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1033 = (v1029 - v1031) & v578
	v1034 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 42, 1))))
	if v1034 < v1029 {
		goto L191
	} else {
		goto L192
	}
L134:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4)))
	v817 = int32(0)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v826 = F__Z24page_dir_find_owner_slotPKh(m, v816)
	mBase = m.M
	if v826 <= v817 {
		v963 = v817
		goto L161
	} else {
		goto L162
	}
L135:
	;
	v670 = v645
	v682 = v589
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 12, 4))) = int32(0)
	v698 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v670, l3, v682, v464, int32(-1), v452+int32(1244))
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L68
	} else {
		goto L138
	}
L137:
	;
	v805 = v698
	goto L134
L138:
	;
	v703 = F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m, v578, v670, v653, v698, l3, int32(0), v452+int32(12))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L68
	} else {
		goto L139
	}
L139:
	;
	if v703 < int32(0) {
		v805 = v698
		goto L134
	} else {
		goto L140
	}
L140:
	;
	if v703 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v774&(v775-int32(1))&int32(65531) != int32(112) {
		v670 = v774
		v682 = v698
		goto L136
	} else {
		goto L159
	}
L142:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4)))
	v710 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707-int32(2))), 0, 2))))
	v711 = int32(8)
	v717 = (v710<<(uint(v711)%32) | int32(base.Ui32(v710)>>(uint(v711)%32))) & int32(65535)
	v719 = int32(0)
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v723 = (v719 - v721) & v707
	v724 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 42, 1))))
	if v724 < v719 {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	goto L144
L144:
	;
	if v464 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4))) = v756
	v774 = v756
	v775 = v721
	goto L141
L146:
	;
	v727 = int32(0)
	if v710 == v727 {
		v756 = v727
		goto L145
	} else {
		goto L149
	}
L147:
	;
	v735 = v717
	v736 = int32(116)
	goto L148
L148:
	;
	if base.Ui32(v735) < base.Ui32(v736) {
		v756 = int32(0)
		goto L145
	} else {
		goto L150
	}
L149:
	;
	v735 = (v721 - int32(1)) & (v717 + v707)
	v736 = int32(112)
	goto L148
L150:
	;
	v743 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+int32(40))), 0, 2))))
	v744 = int32(8)
	if base.Ui32(v735) <= base.Ui32((v743<<(uint(v744)%32)|int32(base.Ui32(v743)>>(uint(v744)%32)))&int32(65535)) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v752 = v735 + v723
	goto L153
L152:
	;
	v752 = int32(0)
	goto L153
L153:
	;
	v756 = v752
	goto L145
L154:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v774 = v670
	v775 = v761
	goto L141
L155:
	;
	goto L156
L156:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 36, 4)))
	v769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578+v763&int32(1)-int32(6))), 0, 1))))
	if v769&int32(32) != 0 {
		v995 = v670
		v1000 = v653
		v1007 = v698
		v1010 = v592
		goto L133
	} else {
		goto L157
	}
L157:
	;
	F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m, l0, v670, l4)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L68
	} else {
		goto L158
	}
L158:
	;
	v995 = v670
	v1000 = v653
	v1007 = v698
	v1010 = v592
	goto L133
L159:
	;
	goto L137
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4))) = v963
	if v963 == int32(0) {
		v1086 = v505
		goto L101
	} else {
		goto L186
	}
L161:
	;
	goto L160
L162:
	;
	v830 = int32(0) - v825
	v831 = v830 & v816
	v836 = int32(8)
	v837 = v831 + v825 - v826<<(uint(int32(1))%32) - v836
	v838 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 2))))
	v843 = v838<<(uint(v836)%32) | int32(base.Ui32(v838)>>(uint(v836)%32))
	v845 = v843 & int32(65535)
	if base.Ui32(v845) < base.Ui32(int32(99)) {
		v963 = v817
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v848 = v830 & v837
	v851 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848+int32(40))), 0, 2))))
	v852 = int32(8)
	if base.Ui32((v851<<(uint(v852)%32)|int32(base.Ui32(v851)>>(uint(v852)%32)))&int32(65535)) < base.Ui32(v845) {
		v963 = v817
		goto L161
	} else {
		goto L164
	}
L164:
	;
	v862 = v848 + v843&int32(65535)
	v863 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 42, 1))))
	if v863 < int32(0) {
		goto L169
	} else {
		goto L170
	}
L165:
	;
	v963 = v951
	goto L161
L166:
	;
	v919 = v862
	goto L181
L167:
	;
	v915 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 64, 2))))
	if v915 != 0 {
		v951 = v871
		goto L165
	} else {
		goto L180
	}
L168:
	;
	v912 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 64, 2))))
	if v912 == int32(0) {
		v951 = v871
		goto L165
	} else {
		goto L179
	}
L169:
	;
	v871 = v862
	goto L172
L170:
	;
	goto L171
L171:
	;
	if v816 != v862 {
		goto L166
	} else {
		goto L178
	}
L172:
	;
	v880 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871-int32(2))), 0, 2))))
	if v880 == int32(0) {
		v963 = v817
		goto L161
	} else {
		goto L174
	}
L173:
	;
	v907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871-int32(3))), 0, 1))))
	switch v907 & int32(7) {
	case 0, 4:
		goto L168
	case 1:
		goto L167
	case 2:
		v951 = v871
		goto L165
	default:
		v963 = v817
		goto L161
	}
L174:
	;
	v883 = int32(8)
	v891 = (v825 - int32(1)) & (v871 + (v880<<(uint(v883)%32)|int32(base.Ui32(v880)>>(uint(v883)%32)))&int32(65535))
	if base.Ui32(v891) < base.Ui32(int32(99)) {
		v963 = v817
		goto L161
	} else {
		goto L175
	}
L175:
	;
	v894 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(40))), 0, 2))))
	v895 = int32(8)
	if base.Ui32((v894<<(uint(v895)%32)|int32(base.Ui32(v894)>>(uint(v895)%32)))&int32(65535)) < base.Ui32(v891) {
		v963 = v817
		goto L161
	} else {
		goto L176
	}
L176:
	;
	v903 = v891 + v831
	if v816 != v903 {
		v871 = v903
		goto L172
	} else {
		goto L177
	}
L177:
	;
	goto L173
L178:
	;
	v951 = int32(0)
	goto L165
L179:
	;
	v963 = v817
	goto L161
L180:
	;
	v963 = v817
	goto L161
L181:
	;
	v928 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919-int32(2))), 0, 2))))
	v929 = int32(8)
	v935 = (v928<<(uint(v929)%32) | int32(base.Ui32(v928)>>(uint(v929)%32))) & int32(65535)
	if base.Ui32(v935) < base.Ui32(int32(101)) {
		v963 = v817
		goto L161
	} else {
		goto L183
	}
L182:
	;
	v951 = v919
	goto L165
L183:
	;
	v938 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(40))), 0, 2))))
	v939 = int32(8)
	if base.Ui32((v938<<(uint(v939)%32)|int32(base.Ui32(v938)>>(uint(v939)%32)))&int32(65535)) < base.Ui32(v935) {
		v963 = v817
		goto L161
	} else {
		goto L184
	}
L184:
	;
	v947 = v935 + v831
	if v816 != v947 {
		v919 = v947
		goto L181
	} else {
		goto L185
	}
L185:
	;
	goto L182
L186:
	;
	v973 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v578, l3, v653, v464, int32(-1), v452+int32(1244))
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		goto L68
	} else {
		goto L187
	}
L187:
	;
	v975 = F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m, v452+int32(16), v578, v973, l4)
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L68
	} else {
		goto L188
	}
L188:
	;
	if v975 == int32(0) {
		v1086 = v505
		goto L101
	} else {
		goto L189
	}
L189:
	;
	if base.Ui32(v392) <= base.Ui32(v592) {
		v1086 = v505
		goto L101
	} else {
		goto L190
	}
L190:
	;
	v982 = v447 + v592*int32(12)
	v983 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 8, 1))) = uint8(v983)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 4))) = v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 4, 4))) = v975
	v995 = v963
	v1000 = v973
	v1007 = v805
	v1010 = v592 + int32(1)
	goto L133
L191:
	;
	if v1020 == int32(0) {
		v1086 = v505
		goto L101
	} else {
		goto L194
	}
L192:
	;
	v1044 = v1027
	v1045 = int32(116)
	goto L193
L193:
	;
	if base.Ui32(v1044) < base.Ui32(v1045) {
		v1086 = v505
		goto L101
	} else {
		goto L195
	}
L194:
	;
	v1044 = (v1031 - int32(1)) & (v578 + v1027)
	v1045 = int32(112)
	goto L193
L195:
	;
	v1050 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033+int32(40))), 0, 2))))
	v1051 = int32(8)
	if base.Ui32(v1044) <= base.Ui32((v1050<<(uint(v1051)%32)|int32(base.Ui32(v1050)>>(uint(v1051)%32)))&int32(65535)) {
		v577 = v995
		v578 = v1044 + v1033
		v581 = v1031
		v582 = v1000
		v589 = v1007
		v592 = v1010
		goto L119
	} else {
		goto L196
	}
L196:
	;
	v1086 = v505
	goto L101
L197:
	;
	v1103 = v1094
	v1121 = v447
	goto L61
L198:
	;
	if v39 == int32(0) {
		v1759 = v197
		goto L208
	} else {
		goto L209
	}
L199:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))))
	if v1126&int32(64) != 0 {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 37, 1))))
	if v1130&int32(64) != 0 {
		goto L198
	} else {
		goto L201
	}
L201:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v1134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 56, 8)))
	v1135 = int64(56)
	v1137 = int64(65280)
	v1139 = int64(40)
	v1142 = int64(16711680)
	v1144 = int64(24)
	v1146 = int64(4278190080)
	v1148 = int64(8)
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v1171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 56, 8)))
	v1206 = v1171<<(uint(v1135)%64) | v1171&v1137<<(uint(v1139)%64) | (v1171&v1142<<(uint(v1144)%64) | v1171&v1146<<(uint(v1148)%64)) | (int64(base.Ui64(v1171)>>(uint(v1148)%64))&v1146 | int64(base.Ui64(v1171)>>(uint(v1144)%64))&v1142 | (int64(base.Ui64(v1171)>>(uint(v1139)%64))&v1137 | int64(base.Ui64(v1171)>>(uint(v1135)%64))))
	if base.Ui64(v1206) <= base.Ui64(v1134<<(uint(v1135)%64)|v1134&v1137<<(uint(v1139)%64)|(v1134&v1142<<(uint(v1144)%64)|v1134&v1146<<(uint(v1148)%64))|(int64(base.Ui64(v1134)>>(uint(v1148)%64))&v1146|int64(base.Ui64(v1134)>>(uint(v1144)%64))&v1142|(int64(base.Ui64(v1134)>>(uint(v1139)%64))&v1137|int64(base.Ui64(v1134)>>(uint(v1135)%64))))) {
		goto L198
	} else {
		goto L202
	}
L202:
	;
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l4, l0, v1133+int32(56), v1206)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L68
	} else {
		goto L203
	}
L203:
	;
	goto L198
L204:
	;
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 604, 4)))
	if v1813 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L205:
	;
	F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_(m, l0, l1, l2, v1759)
	mBase = m.M
	v1812 = m.ExcPending
	if v1812 != 0 {
		goto L68
	} else {
		goto L299
	}
L206:
	;
	v1773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 604, 4)))
	if v1773 == int32(0) {
		v1921 = v1103
		goto L34
	} else {
		goto L293
	}
L207:
	;
	v1769 = F__Z19page_zip_decompressP14page_zip_des_tPhm(m, v39, v34, int32(0))
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		goto L68
	} else {
		goto L291
	}
L208:
	;
	v1760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 25, 1))))
	if v1760&int32(16) == int32(0) {
		goto L205
	} else {
		goto L289
	}
L209:
	;
	v1216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v1219 = v1216&int32(252) | v273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v1219)
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
	v1223 = F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m, l0, l3, v1222, l4)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L68
	} else {
		goto L210
	}
L210:
	;
	if v1223 != 0 {
		v1759 = v197
		goto L208
	} else {
		goto L211
	}
L211:
	;
	v1226 = int32(0)
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1239 = v1226 - v1238
	v1240 = v1239 & v197
	v1241 = v1240 + v1238
	v1243 = v1241 - int32(10)
	v1246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240+int32(38))), 0, 2))))
	v1247 = int32(8)
	v1256 = v1243 - (v1246<<(uint(v1247)%32)|int32(base.Ui32(v1246)>>(uint(v1247)%32)))&int32(65535)<<(uint(int32(1))%32)
	v1257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 42, 1))))
	if v1257 < v1226 {
		goto L215
	} else {
		goto L216
	}
L212:
	;
	if v1513 == int32(-1) {
		v1889 = int32(37)
		v1891 = v1103
		goto L35
	} else {
		goto L250
	}
L213:
	;
	goto L212
L214:
	;
	v1501 = int32(0)
	if v1501 < v1493 {
		goto L247
	} else {
		goto L248
	}
L215:
	;
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197-int32(5))), 0, 1))))
	if v1262&int32(15) == int32(0) {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	goto L217
L217:
	;
	v1380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197-int32(6))), 0, 1))))
	if v1380&int32(15) == int32(0) {
		goto L233
	} else {
		goto L234
	}
L218:
	;
	v1267 = int32(-1)
	v1272 = v197
	v1275 = v1226
	goto L221
L219:
	;
	v1318 = v197
	v1321 = v1226
	goto L220
L220:
	;
	v1333 = v1241 - int32(10)
	v1334 = v1321
	v1336 = v1243
	goto L227
L221:
	;
	v1285 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272-int32(2))), 0, 2))))
	if v1285 == int32(0) {
		v1513 = v1267
		goto L213
	} else {
		goto L223
	}
L222:
	;
	v1318 = v1310
	v1321 = v1309
	goto L220
L223:
	;
	v1288 = int32(8)
	v1296 = (v1238 - int32(1)) & (v1272 + (v1285<<(uint(v1288)%32)|int32(base.Ui32(v1285)>>(uint(v1288)%32)))&int32(65535))
	if base.Ui32(v1296) < base.Ui32(int32(112)) {
		v1513 = v1267
		goto L213
	} else {
		goto L224
	}
L224:
	;
	v1299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240+int32(40))), 0, 2))))
	v1300 = int32(8)
	if base.Ui32((v1299<<(uint(v1300)%32)|int32(base.Ui32(v1299)>>(uint(v1300)%32)))&int32(65535)) < base.Ui32(v1296) {
		v1513 = v1267
		goto L213
	} else {
		goto L225
	}
L225:
	;
	v1309 = v1275 - int32(1)
	v1310 = v1296 + v1240
	v1313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1310-int32(5))), 0, 1))))
	if v1313&int32(15) == int32(0) {
		v1272 = v1310
		v1275 = v1309
		goto L221
	} else {
		goto L226
	}
L226:
	;
	goto L222
L227:
	;
	v1342 = int32(-1)
	v1343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1336)), 0, 2))))
	v1344 = int32(8)
	v1350 = (v1343<<(uint(v1344)%32) | int32(base.Ui32(v1343)>>(uint(v1344)%32))) & int32(65535)
	if base.Ui32(v1350) < base.Ui32(int32(99)) {
		v1513 = v1342
		goto L213
	} else {
		goto L229
	}
L228:
	;
	v1513 = v1342
	goto L213
L229:
	;
	v1353 = v1333 & v1239
	v1356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+int32(40))), 0, 2))))
	v1357 = int32(8)
	if base.Ui32((v1356<<(uint(v1357)%32)|int32(base.Ui32(v1356)>>(uint(v1357)%32)))&int32(65535)) < base.Ui32(v1350) {
		v1513 = v1342
		goto L213
	} else {
		goto L230
	}
L230:
	;
	v1365 = v1350 + v1353
	v1368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1365-int32(5))), 0, 1))))
	v1371 = v1334 + v1368&int32(15)
	if v1318 == v1365 {
		v1493 = v1371
		goto L214
	} else {
		goto L231
	}
L231:
	;
	v1373 = int32(2)
	v1376 = v1336 - v1373
	if base.Ui32(v1256) < base.Ui32(v1376) {
		v1333 = v1333 - v1373
		v1334 = v1371
		v1336 = v1376
		goto L227
	} else {
		goto L232
	}
L232:
	;
	goto L228
L233:
	;
	v1387 = int32(-1)
	v1388 = v197
	v1391 = v1226
	goto L236
L234:
	;
	v1430 = v197
	v1433 = v1226
	goto L235
L235:
	;
	v1445 = v1241 - int32(10)
	v1446 = v1433
	v1448 = v1243
	goto L241
L236:
	;
	v1401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388-int32(2))), 0, 2))))
	v1402 = int32(8)
	v1408 = (v1401<<(uint(v1402)%32) | int32(base.Ui32(v1401)>>(uint(v1402)%32))) & int32(65535)
	if base.Ui32(v1408) < base.Ui32(int32(116)) {
		v1513 = v1387
		goto L213
	} else {
		goto L238
	}
L237:
	;
	v1430 = v1422
	v1433 = v1421
	goto L235
L238:
	;
	v1411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240+int32(40))), 0, 2))))
	v1412 = int32(8)
	if base.Ui32((v1411<<(uint(v1412)%32)|int32(base.Ui32(v1411)>>(uint(v1412)%32)))&int32(65535)) < base.Ui32(v1408) {
		v1513 = v1387
		goto L213
	} else {
		goto L239
	}
L239:
	;
	v1421 = v1391 - int32(1)
	v1422 = v1408 + v1240
	v1425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422-int32(6))), 0, 1))))
	if v1425&int32(15) == int32(0) {
		v1388 = v1422
		v1391 = v1421
		goto L236
	} else {
		goto L240
	}
L240:
	;
	goto L237
L241:
	;
	v1454 = int32(-1)
	v1455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 2))))
	v1456 = int32(8)
	v1462 = (v1455<<(uint(v1456)%32) | int32(base.Ui32(v1455)>>(uint(v1456)%32))) & int32(65535)
	if base.Ui32(v1462) < base.Ui32(int32(99)) {
		v1513 = v1454
		goto L213
	} else {
		goto L243
	}
L242:
	;
	v1513 = v1454
	goto L213
L243:
	;
	v1465 = v1445 & v1239
	v1468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465+int32(40))), 0, 2))))
	v1469 = int32(8)
	if base.Ui32((v1468<<(uint(v1469)%32)|int32(base.Ui32(v1468)>>(uint(v1469)%32)))&int32(65535)) < base.Ui32(v1462) {
		v1513 = v1454
		goto L213
	} else {
		goto L244
	}
L244:
	;
	v1477 = v1462 + v1465
	v1480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1477-int32(6))), 0, 1))))
	v1483 = v1446 + v1480&int32(15)
	if v1430 == v1477 {
		v1493 = v1483
		goto L214
	} else {
		goto L245
	}
L245:
	;
	v1485 = int32(2)
	v1488 = v1448 - v1485
	if base.Ui32(v1256) < base.Ui32(v1488) {
		v1445 = v1445 - v1485
		v1446 = v1483
		v1448 = v1488
		goto L241
	} else {
		goto L246
	}
L246:
	;
	goto L242
L247:
	;
	v1504 = v1493
	goto L249
L248:
	;
	v1504 = v1501
	goto L249
L249:
	;
	v1513 = v1504 - int32(1)
	goto L213
L250:
	;
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
	v1523 = F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m, l0, l3, v1521, l4, int32(0))
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L68
	} else {
		goto L251
	}
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1523
	if v1523 == int32(1000) {
		goto L207
	} else {
		goto L252
	}
L252:
	;
	if v1523 != 0 {
		goto L206
	} else {
		goto L253
	}
L253:
	;
	if v1513 != 0 {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	v1759 = v1756
	goto L208
L255:
	;
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1542 = v34 + v1539 - int32(10)
	v1543 = int32(0)
	v1544 = v1543 - v1539
	v1545 = v1542 & v1544
	v1546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 2))))
	v1547 = int32(8)
	v1557 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545)), 42, 1))))
	if v1557 < v1543 {
		goto L259
	} else {
		goto L260
	}
L256:
	;
	goto L257
L257:
	;
	v1739 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 42, 1))))
	if int32(0) <= v1739 {
		goto L286
	} else {
		goto L287
	}
L258:
	;
	v1756 = v1728
	goto L254
L259:
	;
	v1560 = int32(-5)
	goto L261
L260:
	;
	v1560 = int32(-6)
	goto L261
L261:
	;
	v1562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1545+(v1546<<(uint(v1547)%32)|int32(base.Ui32(v1546)>>(uint(v1547)%32)))&int32(65535)+v1560)), 0, 1))))
	v1564 = v1562 & int32(15)
	if base.Ui32(v1513) < base.Ui32(v1564) {
		v1728 = int32(0)
		goto L258
	} else {
		goto L262
	}
L262:
	;
	v1568 = v1513
	v1569 = v34
	v1570 = v34
	v1572 = int32(0)
	v1573 = v1564
	goto L263
L263:
	;
	v1581 = int32(2)
	v1582 = v1570 - v1581
	v1584 = v1569 - v1581
	v1586 = v1572 - int32(1)
	v1587 = v1568 - v1573
	v1588 = int32(12)
	v1590 = (v1570 + v1539 - v1588) & v1544
	v1593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569+v1539-v1588)), 0, 2))))
	v1594 = int32(8)
	v1604 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 42, 1))))
	if v1604 < int32(0) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	if v1586 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L265:
	;
	v1607 = int32(-5)
	goto L267
L266:
	;
	v1607 = int32(-6)
	goto L267
L267:
	;
	v1609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590+(v1593<<(uint(v1594)%32)|int32(base.Ui32(v1593)>>(uint(v1594)%32)))&int32(65535)+v1607)), 0, 1))))
	v1611 = v1609 & int32(15)
	if base.Ui32(v1611) <= base.Ui32(v1587) {
		v1568 = v1587
		v1569 = v1584
		v1570 = v1582
		v1572 = v1586
		v1573 = v1611
		goto L263
	} else {
		goto L268
	}
L268:
	;
	goto L264
L269:
	;
	v1756 = int32(0)
	goto L254
L270:
	;
	goto L271
L271:
	;
	v1617 = int32(8)
	v1623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584+v1539-v1617)), 0, 2))))
	v1631 = (v1582+v1539-v1617)&v1544 + (v1623<<(uint(v1617)%32)|int32(base.Ui32(v1623)>>(uint(v1617)%32)))&int32(65535)
	v1632 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 42, 1))))
	if int32(0) <= v1632 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	v1643 = v1631
	v1644 = v1568 ^ int32(-1) + v1573
	goto L275
L273:
	;
	goto L274
L274:
	;
	v1685 = v1568 ^ int32(-1) + v1573
	v1686 = v1631
	goto L280
L275:
	;
	v1654 = int32(0)
	v1655 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1643-int32(2))), 0, 2))))
	v1656 = int32(8)
	v1662 = (v1655<<(uint(v1656)%32) | int32(base.Ui32(v1655)>>(uint(v1656)%32))) & int32(65535)
	if base.Ui32(v1662) < base.Ui32(int32(116)) {
		v1728 = v1654
		goto L258
	} else {
		goto L277
	}
L276:
	;
	v1728 = v1674
	goto L258
L277:
	;
	v1665 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(40))), 0, 2))))
	v1666 = int32(8)
	if base.Ui32((v1665<<(uint(v1666)%32)|int32(base.Ui32(v1665)>>(uint(v1666)%32)))&int32(65535)) < base.Ui32(v1662) {
		v1728 = v1654
		goto L258
	} else {
		goto L278
	}
L278:
	;
	v1674 = v34 + v1662
	v1676 = v1644 + int32(1)
	if v1676 != 0 {
		v1643 = v1674
		v1644 = v1676
		goto L275
	} else {
		goto L279
	}
L279:
	;
	goto L276
L280:
	;
	v1696 = int32(0)
	v1699 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686-int32(2))), 0, 2))))
	if v1699 == v1696 {
		v1728 = v1696
		goto L258
	} else {
		goto L282
	}
L281:
	;
	v1728 = v1722
	goto L258
L282:
	;
	v1702 = int32(8)
	v1710 = (v1539 - int32(1)) & (v1686 + (v1699<<(uint(v1702)%32)|int32(base.Ui32(v1699)>>(uint(v1702)%32)))&int32(65535))
	if base.Ui32(v1710) < base.Ui32(int32(112)) {
		v1728 = v1696
		goto L258
	} else {
		goto L283
	}
L283:
	;
	v1713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(40))), 0, 2))))
	v1714 = int32(8)
	if base.Ui32((v1713<<(uint(v1714)%32)|int32(base.Ui32(v1713)>>(uint(v1714)%32)))&int32(65535)) < base.Ui32(v1710) {
		v1728 = v1696
		goto L258
	} else {
		goto L284
	}
L284:
	;
	v1722 = v34 + v1710
	v1724 = v1685 + int32(1)
	if v1724 != 0 {
		v1685 = v1724
		v1686 = v1722
		goto L280
	} else {
		goto L285
	}
L285:
	;
	goto L281
L286:
	;
	v1742 = int32(101)
	goto L288
L287:
	;
	v1742 = int32(99)
	goto L288
L288:
	;
	v1756 = v34 + v1742
	goto L254
L289:
	;
	v1765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 600, 4)))
	F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem(m, l0, l1, v1121, v1765)
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L68
	} else {
		goto L290
	}
L290:
	;
	goto L204
L291:
	;
	if v1769 == int32(0) {
		goto L33
	} else {
		goto L292
	}
L292:
	;
	goto L206
L293:
	;
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1773)), 8, 4)))
	if v1776 == int32(0) {
		v1921 = v1103
		goto L34
	} else {
		goto L294
	}
L294:
	;
	v1786 = v1776
	goto L295
L295:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1773, v1786)
	mBase = m.M
	v1810 = m.ExcPending
	if v1810 != 0 {
		goto L68
	} else {
		goto L297
	}
L296:
	;
	v1921 = v1103
	goto L34
L297:
	;
	if v1808 != 0 {
		v1786 = v1808
		goto L295
	} else {
		goto L298
	}
L298:
	;
	goto L296
L299:
	;
	goto L204
L300:
	;
	F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_(m, l0, l1)
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L68
	} else {
		goto L307
	}
L301:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 8, 4)))
	if v1816 == int32(0) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1825 = v1816
	goto L303
L303:
	;
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1813, v1825)
	mBase = m.M
	v1850 = m.ExcPending
	if v1850 != 0 {
		goto L68
	} else {
		goto L305
	}
L304:
	;
	goto L300
L305:
	;
	if v1848 != 0 {
		v1825 = v1848
		goto L303
	} else {
		goto L306
	}
L306:
	;
	goto L304
L307:
	;
	v1889 = int32(0)
	v1891 = v1759
	goto L35
L308:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 float64
	_ = v265
	var v267 float64
	_ = v267
	var v269 float64
	_ = v269
	var v271 float64
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(24))), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(36))), 0, 4)))
	v24 = v22 + int32(56)
	if base.Ui32(v19) < base.Ui32(v24) {
		v27 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(56))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4)))
			v36 = v33
			v37 = v27
			v38 = v33 + int32(56)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(36))), 0, 4))) = v38
			v42 = int32(0)
			v43 = v36 + v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v42
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v43 + int32(16)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 2))) = uint16(v42)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 4))) = int32(131074)
			v67 = int32(1)
			v71 = v42
			v72 = int32(16)
			for {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				v77 = v76 + v72
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v71)), 0, 4)))
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
				v85 = v81 | v82&int32(-256)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v85
				v88 = v77 - int32(4)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v89
				v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 5, 2))))
				v96 = v85&int32(-16776961) | v93<<(uint(int32(8))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v96
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
				v103 = v96&int32(-117440513) | v100&int32(117440512)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v103
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v103&int32(-939524097) | v107&int32(939524096)
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
				if v112&int32(16) == int32(0) {
				} else {
					if v81 != int32(14) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v89 | int32(2048)
					}
				}
				v127 = v67 - int32(1)
				if v127 != 0 {
					v67 = v127
					v71 = v71 + int32(12)
					v72 = v72 + int32(20)
					continue
				} else {
					break
				}
				break
			}
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(24))), 0, 4)))
			v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
			v147 = v145 + int32(8)
			if base.Ui32(v142) < base.Ui32(v147) {
				v150 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(4))
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					return int32(0)
				} else {
					if v150 == int32(0) {
						v167 = v42
					} else {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(36))), 0, 4)))
						v159 = v150
						v160 = v156 + int32(8)
						v161 = v156
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(36))), 0, 4))) = v160
						v167 = v159 + v161
					}
					v175 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(l3, v175)
					v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4))) = v167
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 28, 8))) = int64(1099511627780)
					v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))))
					v187 = v185 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))) = uint8(v187)
					v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 39, 1))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v189<<(uint(int32(24))%32) | int32(1031)
					F__Z15dtype_get_mblenmmPjS_(m, int32(7), int32(256), v14+int32(12), v14+v175)
					mBase = m.M
					v202 = m.ExcPending
					if v202 != 0 {
						return int32(0)
					} else {
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
						v212 = int32(24)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v203<<(uint(int32(27))%32)&int32(939524096) | (v208&int32(-1056964609) | v211<<(uint(v212)%32)&int32(117440512))
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 36, 4)))
						v221 = int32(1)
						v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v220&v221-int32(6))), 0, 1))))
						v230 = v226&int32(240) | v221
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v230)
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
						v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v212)), 0, 4)))
						v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(36))), 0, 4)))
						v241 = v239 + int32(32)
						if base.Ui32(v236) < base.Ui32(v241) {
							v245 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(32))
							mBase = m.M
							v246 = m.ExcPending
							if v246 != 0 {
								return int32(0)
							} else {
								if v245 == int32(0) {
									v264 = int32(0)
								} else {
									v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(36))), 0, 4)))
									v254 = v251 + int32(32)
									v255 = v245
									v256 = v251
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
									v264 = v255 + v256
								}
								v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
								v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
								v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
								v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
								v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
								v278 = v276 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
								m.G0 = v14 + int32(16)
								return v43
							}
						} else {
							v254 = v241
							v255 = v233
							v256 = v239
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
							v264 = v255 + v256
							v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
							v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
							v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
							v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
							v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
							v278 = v276 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
							m.G0 = v14 + int32(16)
							return v43
						}
					}
				}
			} else {
				v159 = v139
				v160 = v147
				v161 = v145
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(36))), 0, 4))) = v160
				v167 = v159 + v161
				v175 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(l3, v175)
				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4))) = v167
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 28, 8))) = int64(1099511627780)
				v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))))
				v187 = v185 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))) = uint8(v187)
				v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 39, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v189<<(uint(int32(24))%32) | int32(1031)
				F__Z15dtype_get_mblenmmPjS_(m, int32(7), int32(256), v14+int32(12), v14+v175)
				mBase = m.M
				v202 = m.ExcPending
				if v202 != 0 {
					return int32(0)
				} else {
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
					v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v212 = int32(24)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v203<<(uint(int32(27))%32)&int32(939524096) | (v208&int32(-1056964609) | v211<<(uint(v212)%32)&int32(117440512))
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 36, 4)))
					v221 = int32(1)
					v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v220&v221-int32(6))), 0, 1))))
					v230 = v226&int32(240) | v221
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v230)
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v212)), 0, 4)))
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(36))), 0, 4)))
					v241 = v239 + int32(32)
					if base.Ui32(v236) < base.Ui32(v241) {
						v245 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(32))
						mBase = m.M
						v246 = m.ExcPending
						if v246 != 0 {
							return int32(0)
						} else {
							if v245 == int32(0) {
								v264 = int32(0)
							} else {
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(36))), 0, 4)))
								v254 = v251 + int32(32)
								v255 = v245
								v256 = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
								v264 = v255 + v256
							}
							v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
							v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
							v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
							v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
							v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
							v278 = v276 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
							m.G0 = v14 + int32(16)
							return v43
						}
					} else {
						v254 = v241
						v255 = v233
						v256 = v239
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
						v264 = v255 + v256
						v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
						v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
						v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
						v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
						v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
						v278 = v276 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
						m.G0 = v14 + int32(16)
						return v43
					}
				}
			}
		}
	} else {
		v36 = v22
		v37 = v16
		v38 = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(36))), 0, 4))) = v38
		v42 = int32(0)
		v43 = v36 + v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4))) = v43 + int32(16)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 2))) = uint16(v42)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v42)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 4))) = int32(131074)
		v67 = int32(1)
		v71 = v42
		v72 = int32(16)
		for {
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
			v77 = v76 + v72
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v71)), 0, 4)))
			v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))))
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
			v85 = v81 | v82&int32(-256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v85
			v88 = v77 - int32(4)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v89
			v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 5, 2))))
			v96 = v85&int32(-16776961) | v93<<(uint(int32(8))%32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v96
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			v103 = v96&int32(-117440513) | v100&int32(117440512)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v103
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v103&int32(-939524097) | v107&int32(939524096)
			v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
			if v112&int32(16) == int32(0) {
			} else {
				if v81 != int32(14) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v89 | int32(2048)
				}
			}
			v127 = v67 - int32(1)
			if v127 != 0 {
				v67 = v127
				v71 = v71 + int32(12)
				v72 = v72 + int32(20)
				continue
			} else {
				break
			}
			break
		}
		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
		v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(24))), 0, 4)))
		v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(36))), 0, 4)))
		v147 = v145 + int32(8)
		if base.Ui32(v142) < base.Ui32(v147) {
			v150 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(4))
			mBase = m.M
			v151 = m.ExcPending
			if v151 != 0 {
				return int32(0)
			} else {
				if v150 == int32(0) {
					v167 = v42
				} else {
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(36))), 0, 4)))
					v159 = v150
					v160 = v156 + int32(8)
					v161 = v156
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(36))), 0, 4))) = v160
					v167 = v159 + v161
				}
				v175 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(l3, v175)
				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4))) = v167
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 28, 8))) = int64(1099511627780)
				v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))))
				v187 = v185 & int32(254)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))) = uint8(v187)
				v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 39, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v189<<(uint(int32(24))%32) | int32(1031)
				F__Z15dtype_get_mblenmmPjS_(m, int32(7), int32(256), v14+int32(12), v14+v175)
				mBase = m.M
				v202 = m.ExcPending
				if v202 != 0 {
					return int32(0)
				} else {
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
					v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
					v212 = int32(24)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v203<<(uint(int32(27))%32)&int32(939524096) | (v208&int32(-1056964609) | v211<<(uint(v212)%32)&int32(117440512))
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 36, 4)))
					v221 = int32(1)
					v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v220&v221-int32(6))), 0, 1))))
					v230 = v226&int32(240) | v221
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v230)
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
					v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v212)), 0, 4)))
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(36))), 0, 4)))
					v241 = v239 + int32(32)
					if base.Ui32(v236) < base.Ui32(v241) {
						v245 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(32))
						mBase = m.M
						v246 = m.ExcPending
						if v246 != 0 {
							return int32(0)
						} else {
							if v245 == int32(0) {
								v264 = int32(0)
							} else {
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(36))), 0, 4)))
								v254 = v251 + int32(32)
								v255 = v245
								v256 = v251
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
								v264 = v255 + v256
							}
							v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
							v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
							v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
							v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
							v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
							v278 = v276 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
							m.G0 = v14 + int32(16)
							return v43
						}
					} else {
						v254 = v241
						v255 = v233
						v256 = v239
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
						v264 = v255 + v256
						v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
						v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
						v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
						v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
						v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
						v278 = v276 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
						m.G0 = v14 + int32(16)
						return v43
					}
				}
			}
		} else {
			v159 = v139
			v160 = v147
			v161 = v145
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(36))), 0, 4))) = v160
			v167 = v159 + v161
			v175 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v175)%32)) ^ base.I32_rotr(l3, v175)
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4))) = v167
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 28, 8))) = int64(1099511627780)
			v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))))
			v187 = v185 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 1))) = uint8(v187)
			v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 39, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v189<<(uint(int32(24))%32) | int32(1031)
			F__Z15dtype_get_mblenmmPjS_(m, int32(7), int32(256), v14+int32(12), v14+v175)
			mBase = m.M
			v202 = m.ExcPending
			if v202 != 0 {
				return int32(0)
			} else {
				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v212 = int32(24)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4))) = v203<<(uint(int32(27))%32)&int32(939524096) | (v208&int32(-1056964609) | v211<<(uint(v212)%32)&int32(117440512))
				v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 36, 4)))
				v221 = int32(1)
				v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v220&v221-int32(6))), 0, 1))))
				v230 = v226&int32(240) | v221
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v230)
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v212)), 0, 4)))
				v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(36))), 0, 4)))
				v241 = v239 + int32(32)
				if base.Ui32(v236) < base.Ui32(v241) {
					v245 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, int32(32))
					mBase = m.M
					v246 = m.ExcPending
					if v246 != 0 {
						return int32(0)
					} else {
						if v245 == int32(0) {
							v264 = int32(0)
						} else {
							v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(36))), 0, 4)))
							v254 = v251 + int32(32)
							v255 = v245
							v256 = v251
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
							v264 = v255 + v256
						}
						v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
						v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
						v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
						v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
						v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
						v278 = v276 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
						m.G0 = v14 + int32(16)
						return v43
					}
				} else {
					v254 = v241
					v255 = v233
					v256 = v239
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(36))), 0, 4))) = v254
					v264 = v255 + v256
					v265 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 8))) = v265
					v267 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 8, 8))) = v267
					v269 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 8))) = v269
					v271 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 24, 8))) = v271
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v264
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4))) = int32(32)
					v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))))
					v278 = v276 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 1))) = uint8(v278)
					m.G0 = v14 + int32(16)
					return v43
				}
			}
		}
	}
}
func F__Z24trx_undo_rec_get_undo_noPKh(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v5 != int32(255) {
		if base.I32_extend8_s(v5) < int32(0) {
			if base.Ui32(v5) <= base.Ui32(int32(191)) {
				v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 2))))
				v14 = int32(8)
				return base.I64_extend_i32_u((v13<<(uint(v14)%32) | int32(base.Ui32(v13)>>(uint(v14)%32))) & int32(16383))
			} else {
				if base.Ui32(v5) <= base.Ui32(int32(223)) {
					v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(5))), 0, 1))))
					v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 2))))
					return base.I64_extend_i32_u(v27 | (v28<<(uint(int32(16))%32)|v28)&int32(2096896))
				} else {
					if base.Ui32(v5) <= base.Ui32(int32(239)) {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 4)))
						v41 = v39 & int32(-241)
						v47 = int32(8)
						return base.I64_extend_i32_u(int32(base.Ui32((v39^base.I32_rotr(v41, int32(16)))&int32(-16711936))>>(uint(v47)%32)) ^ base.I32_rotr(v41, v47))
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v60 = int32(8)
						v66 = int32(base.Ui32((v54^base.I32_rotr(v54, int32(16)))&int32(-16711936))>>(uint(v60)%32)) ^ base.I32_rotr(v54, v60)
						return base.I64_extend_i32_u(v66)
					}
				}
			}
		} else {
			v66 = v5
			return base.I64_extend_i32_u(v66)
		}
	} else {
		v70 = l0 + int32(4)
		v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if int32(0) <= v71 {
			v129 = v71 & int32(255)
			v131 = int32(1)
		} else {
			if base.Ui32(v71) <= base.Ui32(int32(-65)) {
				v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
				v80 = int32(8)
				v129 = (v79<<(uint(v80)%32) | int32(base.Ui32(v79)>>(uint(v80)%32))) & int32(16383)
				v131 = int32(2)
			} else {
				if base.Ui32(v71) <= base.Ui32(int32(-33)) {
					v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(6))), 0, 1))))
					v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
					v129 = v92 | (v93<<(uint(int32(16))%32)|v93)&int32(2096896)
					v131 = int32(3)
				} else {
					if base.Ui32(v71) <= base.Ui32(int32(-17)) {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						v105 = v103 & int32(-241)
						v111 = int32(8)
						v129 = int32(base.Ui32((v103^base.I32_rotr(v105, int32(16)))&int32(-16711936))>>(uint(v111)%32)) ^ base.I32_rotr(v105, v111)
						v131 = int32(4)
					} else {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 4)))
						v123 = int32(8)
						v129 = int32(base.Ui32((v117^base.I32_rotr(v117, int32(16)))&int32(-16711936))>>(uint(v123)%32)) ^ base.I32_rotr(v117, v123)
						v131 = int32(5)
					}
				}
			}
		}
		v135 = v131 + v70
		v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
		if int32(0) <= v136 {
			v190 = v136 & int32(255)
		} else {
			if base.Ui32(v136) <= base.Ui32(int32(-65)) {
				v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 2))))
				v144 = int32(8)
				v190 = (v143<<(uint(v144)%32) | int32(base.Ui32(v143)>>(uint(v144)%32))) & int32(16383)
			} else {
				if base.Ui32(v136) <= base.Ui32(int32(-33)) {
					v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(2))), 0, 1))))
					v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 2))))
					v190 = v155 | (v156<<(uint(int32(16))%32)|v156)&int32(2096896)
				} else {
					if base.Ui32(v136) <= base.Ui32(int32(-17)) {
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
						v167 = v165 & int32(-241)
						v173 = int32(8)
						v190 = int32(base.Ui32((v165^base.I32_rotr(v167, int32(16)))&int32(-16711936))>>(uint(v173)%32)) ^ base.I32_rotr(v167, v173)
					} else {
						v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 4)))
						v184 = int32(8)
						v190 = int32(base.Ui32((v178^base.I32_rotr(v178, int32(16)))&int32(-16711936))>>(uint(v184)%32)) ^ base.I32_rotr(v178, v184)
					}
				}
			}
		}
		return base.I64_extend_i32_u(v129)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v190)
	}
}
