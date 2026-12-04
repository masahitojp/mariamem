package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_UNDO_LOGREC_UNDO_KEY_INSERT(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v275 int64
	_ = v275
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
		v23 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
		v26 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v30 = v20 | (v23<<(uint(int64(48))%64) | v26<<(uint(int64(32))%64))
		if v16 != 0 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 336, 4)))
			if v32&int32(2) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 336, 4))) = v32 | int32(393)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
				if base.Ui32(v60) < base.Ui32(v58) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v58
					v64 = int32(27396528)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v68 = F_my_realloc(m, v66, v58, int32(80))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v68
						v73 = v68
						if v73 != 0 {
							v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v77 = l0 + int32(16)
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v79 = F_translog_read_record(m, v74, int32(0), v78, v73)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								if v79 == v81 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = l1
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
									v94 = int32(9)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
									v99 = m.G0
									v101 = v99 - int32(2592)
									m.G0 = v101
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 4))) = v104 | int32(433)
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94)), 0, 1))))
									v110 = v96 - v94 - int32(1)
									if v110 != 0 {
										base.MemoryCopy(m, v101-int32(-64), v93+int32(10), v110)
									} else {
									}
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
									v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108<<(uint(int32(3))%32))), 0, 8)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 60, 4))) = int32(524288)
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1372, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = v123
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 52, 4))) = v110 - v123
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8))) = v120
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1120, 4)))
									v131 = v128 + v108*int32(116)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 48, 4))) = v131
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4))) = v101 - int32(-64)
									v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 44, 1))))
									if v136 == int32(2) {
										v143 = F_maria_rtree_real_delete(m, v16, v101+int32(44), v101+int32(32))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											return int32(0)
										} else {
											v151 = v143
											if v151 != 0 {
												F__ma_mark_file_crashed(m, v103)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
													v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
													v160 = v157 + v108<<(uint(int32(3))%32)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
													v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
													if v154 == v164 {
														v166 = int32(21)
													} else {
														v166 = int32(22)
													}
													v167 = int32(0)
													v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
														switch v173 {
														case 0:
														case 1:
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v176 = v174 + int32(1700)
															v177 = F___pthread_mutex_lock(m, v176)
															mBase = m.M
															v178 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
															v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
															v182 = F___pthread_mutex_unlock(m, v176)
															mBase = m.M
															v184 = v174 + int32(1728)
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
															if v186 == v178 {
																v190 = F___private_cond_signal(m, v184, int32(1))
																mBase = m.M
															} else {
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
																if v191 != 0 {
																	v193 = v174 + int32(1736)
																	for {
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																		v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																		if v196 != v200 {
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																	mBase = m.M
																} else {
																}
															}
															v212 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
														default:
															v212 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
														}
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
														if v216 != 0 {
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
															v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
															v224 = v216 << (uint(int32(4)) % 32)
															for {
																v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
																v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
																v234 = v224 + v217
																v235 = int32(16)
																v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
																v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
																v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
																v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
																F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
																mBase = m.M
																v249 = v224 - v235
																if v249 != 0 {
																	v224 = v249
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
														m.G0 = v101 + int32(2592)
														if v171 != 0 {
															v272 = int32(1)
														} else {
															v272 = v151
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
														v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
														v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
														v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
														F_tprint(m, v281, int32(8950806), v14)
														mBase = m.M
														v284 = m.ExcPending
														if v284 != 0 {
															return int32(0)
														} else {
															v285 = v272
															m.G0 = v14 + int32(16)
															return v285
														}
													}
												}
											} else {
												v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
												v160 = v157 + v108<<(uint(int32(3))%32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
												v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
												if v154 == v164 {
													v166 = int32(21)
												} else {
													v166 = int32(22)
												}
												v167 = int32(0)
												v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
													switch v173 {
													case 0:
													case 1:
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v176 = v174 + int32(1700)
														v177 = F___pthread_mutex_lock(m, v176)
														mBase = m.M
														v178 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
														v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
														v182 = F___pthread_mutex_unlock(m, v176)
														mBase = m.M
														v184 = v174 + int32(1728)
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
														if v186 == v178 {
															v190 = F___private_cond_signal(m, v184, int32(1))
															mBase = m.M
														} else {
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															if v191 != 0 {
																v193 = v174 + int32(1736)
																for {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																	v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																	if v196 != v200 {
																		continue
																	} else {
																		break
																	}
																	break
																}
																F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																mBase = m.M
															} else {
															}
														}
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													default:
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v216 != 0 {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
														v224 = v216 << (uint(int32(4)) % 32)
														for {
															v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
															v234 = v224 + v217
															v235 = int32(16)
															v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
															v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
															mBase = m.M
															v249 = v224 - v235
															if v249 != 0 {
																v224 = v249
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
													m.G0 = v101 + int32(2592)
													if v171 != 0 {
														v272 = int32(1)
													} else {
														v272 = v151
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
													v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
													v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
													F_tprint(m, v281, int32(8950806), v14)
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														v285 = v272
														m.G0 = v14 + int32(16)
														return v285
													}
												}
											}
										}
									} else {
										v149 = F__ma_ck_real_delete(m, v16, v101+int32(44), v101+int32(32))
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return int32(0)
										} else {
											v151 = v149
											if v151 != 0 {
												F__ma_mark_file_crashed(m, v103)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
													v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
													v160 = v157 + v108<<(uint(int32(3))%32)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
													v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
													if v154 == v164 {
														v166 = int32(21)
													} else {
														v166 = int32(22)
													}
													v167 = int32(0)
													v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
														switch v173 {
														case 0:
														case 1:
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v176 = v174 + int32(1700)
															v177 = F___pthread_mutex_lock(m, v176)
															mBase = m.M
															v178 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
															v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
															v182 = F___pthread_mutex_unlock(m, v176)
															mBase = m.M
															v184 = v174 + int32(1728)
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
															if v186 == v178 {
																v190 = F___private_cond_signal(m, v184, int32(1))
																mBase = m.M
															} else {
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
																if v191 != 0 {
																	v193 = v174 + int32(1736)
																	for {
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																		v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																		if v196 != v200 {
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																	mBase = m.M
																} else {
																}
															}
															v212 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
														default:
															v212 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
														}
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
														if v216 != 0 {
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
															v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
															v224 = v216 << (uint(int32(4)) % 32)
															for {
																v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
																v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
																v234 = v224 + v217
																v235 = int32(16)
																v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
																v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
																v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
																v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
																F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
																mBase = m.M
																v249 = v224 - v235
																if v249 != 0 {
																	v224 = v249
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
														v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
														m.G0 = v101 + int32(2592)
														if v171 != 0 {
															v272 = int32(1)
														} else {
															v272 = v151
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
														v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
														v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
														v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
														F_tprint(m, v281, int32(8950806), v14)
														mBase = m.M
														v284 = m.ExcPending
														if v284 != 0 {
															return int32(0)
														} else {
															v285 = v272
															m.G0 = v14 + int32(16)
															return v285
														}
													}
												}
											} else {
												v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
												v160 = v157 + v108<<(uint(int32(3))%32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
												v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
												if v154 == v164 {
													v166 = int32(21)
												} else {
													v166 = int32(22)
												}
												v167 = int32(0)
												v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
													switch v173 {
													case 0:
													case 1:
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v176 = v174 + int32(1700)
														v177 = F___pthread_mutex_lock(m, v176)
														mBase = m.M
														v178 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
														v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
														v182 = F___pthread_mutex_unlock(m, v176)
														mBase = m.M
														v184 = v174 + int32(1728)
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
														if v186 == v178 {
															v190 = F___private_cond_signal(m, v184, int32(1))
															mBase = m.M
														} else {
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															if v191 != 0 {
																v193 = v174 + int32(1736)
																for {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																	v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																	if v196 != v200 {
																		continue
																	} else {
																		break
																	}
																	break
																}
																F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																mBase = m.M
															} else {
															}
														}
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													default:
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v216 != 0 {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
														v224 = v216 << (uint(int32(4)) % 32)
														for {
															v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
															v234 = v224 + v217
															v235 = int32(16)
															v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
															v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
															mBase = m.M
															v249 = v224 - v235
															if v249 != 0 {
																v224 = v249
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
													m.G0 = v101 + int32(2592)
													if v171 != 0 {
														v272 = int32(1)
													} else {
														v272 = v151
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
													v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
													v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
													F_tprint(m, v281, int32(8950806), v14)
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														v285 = v272
														m.G0 = v14 + int32(16)
														return v285
													}
												}
											}
										}
									}
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
									F_eprint(m, v85, int32(8661303), int32(0))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										v285 = int32(1)
										m.G0 = v14 + int32(16)
										return v285
									}
								}
							}
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
							F_eprint(m, v85, int32(8661303), int32(0))
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								v285 = int32(1)
								m.G0 = v14 + int32(16)
								return v285
							}
						}
					}
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
					v73 = v72
					if v73 != 0 {
						v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v77 = l0 + int32(16)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
						v79 = F_translog_read_record(m, v74, int32(0), v78, v73)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							if v79 == v81 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = l1
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
								v94 = int32(9)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v99 = m.G0
								v101 = v99 - int32(2592)
								m.G0 = v101
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 336, 4))) = v104 | int32(433)
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v94)), 0, 1))))
								v110 = v96 - v94 - int32(1)
								if v110 != 0 {
									base.MemoryCopy(m, v101-int32(-64), v93+int32(10), v110)
								} else {
								}
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
								v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116+v108<<(uint(int32(3))%32))), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 60, 4))) = int32(524288)
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1372, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 4))) = v123
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 52, 4))) = v110 - v123
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8))) = v120
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 1120, 4)))
								v131 = v128 + v108*int32(116)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 48, 4))) = v131
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4))) = v101 - int32(-64)
								v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 44, 1))))
								if v136 == int32(2) {
									v143 = F_maria_rtree_real_delete(m, v16, v101+int32(44), v101+int32(32))
									mBase = m.M
									v144 = m.ExcPending
									if v144 != 0 {
										return int32(0)
									} else {
										v151 = v143
										if v151 != 0 {
											F__ma_mark_file_crashed(m, v103)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
												v160 = v157 + v108<<(uint(int32(3))%32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
												v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
												if v154 == v164 {
													v166 = int32(21)
												} else {
													v166 = int32(22)
												}
												v167 = int32(0)
												v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
													switch v173 {
													case 0:
													case 1:
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v176 = v174 + int32(1700)
														v177 = F___pthread_mutex_lock(m, v176)
														mBase = m.M
														v178 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
														v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
														v182 = F___pthread_mutex_unlock(m, v176)
														mBase = m.M
														v184 = v174 + int32(1728)
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
														if v186 == v178 {
															v190 = F___private_cond_signal(m, v184, int32(1))
															mBase = m.M
														} else {
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															if v191 != 0 {
																v193 = v174 + int32(1736)
																for {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																	v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																	if v196 != v200 {
																		continue
																	} else {
																		break
																	}
																	break
																}
																F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																mBase = m.M
															} else {
															}
														}
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													default:
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v216 != 0 {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
														v224 = v216 << (uint(int32(4)) % 32)
														for {
															v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
															v234 = v224 + v217
															v235 = int32(16)
															v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
															v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
															mBase = m.M
															v249 = v224 - v235
															if v249 != 0 {
																v224 = v249
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
													m.G0 = v101 + int32(2592)
													if v171 != 0 {
														v272 = int32(1)
													} else {
														v272 = v151
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
													v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
													v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
													F_tprint(m, v281, int32(8950806), v14)
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														v285 = v272
														m.G0 = v14 + int32(16)
														return v285
													}
												}
											}
										} else {
											v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
											v160 = v157 + v108<<(uint(int32(3))%32)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
											v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
											if v154 == v164 {
												v166 = int32(21)
											} else {
												v166 = int32(22)
											}
											v167 = int32(0)
											v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return int32(0)
											} else {
												v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
												switch v173 {
												case 0:
												case 1:
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
													v176 = v174 + int32(1700)
													v177 = F___pthread_mutex_lock(m, v176)
													mBase = m.M
													v178 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
													v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
													v182 = F___pthread_mutex_unlock(m, v176)
													mBase = m.M
													v184 = v174 + int32(1728)
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
													if v186 == v178 {
														v190 = F___private_cond_signal(m, v184, int32(1))
														mBase = m.M
													} else {
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
														if v191 != 0 {
															v193 = v174 + int32(1736)
															for {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																if v196 != v200 {
																	continue
																} else {
																	break
																}
																break
															}
															F___wasilibc_futex_wake_wasix(m, v193, int32(1))
															mBase = m.M
														} else {
														}
													}
													v212 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
												default:
													v212 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
												}
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v216 != 0 {
													v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
													v224 = v216 << (uint(int32(4)) % 32)
													for {
														v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
														v234 = v224 + v217
														v235 = int32(16)
														v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
														v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
														mBase = m.M
														v249 = v224 - v235
														if v249 != 0 {
															v224 = v249
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
												m.G0 = v101 + int32(2592)
												if v171 != 0 {
													v272 = int32(1)
												} else {
													v272 = v151
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
												v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
												v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
												v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
												F_tprint(m, v281, int32(8950806), v14)
												mBase = m.M
												v284 = m.ExcPending
												if v284 != 0 {
													return int32(0)
												} else {
													v285 = v272
													m.G0 = v14 + int32(16)
													return v285
												}
											}
										}
									}
								} else {
									v149 = F__ma_ck_real_delete(m, v16, v101+int32(44), v101+int32(32))
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										v151 = v149
										if v151 != 0 {
											F__ma_mark_file_crashed(m, v103)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
												v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
												v160 = v157 + v108<<(uint(int32(3))%32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
												v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
												if v154 == v164 {
													v166 = int32(21)
												} else {
													v166 = int32(22)
												}
												v167 = int32(0)
												v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
													switch v173 {
													case 0:
													case 1:
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v176 = v174 + int32(1700)
														v177 = F___pthread_mutex_lock(m, v176)
														mBase = m.M
														v178 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
														v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
														v182 = F___pthread_mutex_unlock(m, v176)
														mBase = m.M
														v184 = v174 + int32(1728)
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
														if v186 == v178 {
															v190 = F___private_cond_signal(m, v184, int32(1))
															mBase = m.M
														} else {
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															if v191 != 0 {
																v193 = v174 + int32(1736)
																for {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																	v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																	if v196 != v200 {
																		continue
																	} else {
																		break
																	}
																	break
																}
																F___wasilibc_futex_wake_wasix(m, v193, int32(1))
																mBase = m.M
															} else {
															}
														}
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													default:
														v212 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
													if v216 != 0 {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
														v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
														v224 = v216 << (uint(int32(4)) % 32)
														for {
															v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
															v234 = v224 + v217
															v235 = int32(16)
															v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
															v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
															v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
															F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
															mBase = m.M
															v249 = v224 - v235
															if v249 != 0 {
																v224 = v249
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
													m.G0 = v101 + int32(2592)
													if v171 != 0 {
														v272 = int32(1)
													} else {
														v272 = v151
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
													v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
													v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
													v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
													F_tprint(m, v281, int32(8950806), v14)
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														v285 = v272
														m.G0 = v14 + int32(16)
														return v285
													}
												}
											}
										} else {
											v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8))) = v154
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 4))) = v108
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 260, 4)))
											v160 = v157 + v108<<(uint(int32(3))%32)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v160
											v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
											if v154 == v164 {
												v166 = int32(21)
											} else {
												v166 = int32(22)
											}
											v167 = int32(0)
											v171 = F__ma_write_clr(m, v16, v30, v166, v167, v167, v101+int32(2584), v101)
											mBase = m.M
											v172 = m.ExcPending
											if v172 != 0 {
												return int32(0)
											} else {
												v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))))
												switch v173 {
												case 0:
												case 1:
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
													v176 = v174 + int32(1700)
													v177 = F___pthread_mutex_lock(m, v176)
													mBase = m.M
													v178 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1545, 1))) = uint8(v178)
													v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1336, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 264, 8))) = v180
													v182 = F___pthread_mutex_unlock(m, v176)
													mBase = m.M
													v184 = v174 + int32(1728)
													v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
													if v186 == v178 {
														v190 = F___private_cond_signal(m, v184, int32(1))
														mBase = m.M
													} else {
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
														if v191 != 0 {
															v193 = v174 + int32(1736)
															for {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
																v200 = base.AtomicRmwCmpxchg32(m, v193, int32(0), v196, v196+int32(1))
																if v196 != v200 {
																	continue
																} else {
																	break
																}
																break
															}
															F___wasilibc_futex_wake_wasix(m, v193, int32(1))
															mBase = m.M
														} else {
														}
													}
													v212 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
												default:
													v212 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1110, 1))) = uint8(v212)
												}
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4)))
												if v216 != 0 {
													v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 512, 4)))
													v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 2584, 8)))
													v224 = v216 << (uint(int32(4)) % 32)
													for {
														v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
														v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 1196, 4)))
														v234 = v224 + v217
														v235 = int32(16)
														v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v235)), 0, 4)))
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(12))), 0, 4)))
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
														v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 80, 8)))
														v246 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(4))), 0, 1))))
														F_pagecache_unlock_by_link(m, v233, v237, v240, int32(3), v243, v218, v246)
														mBase = m.M
														v249 = v224 - v235
														if v249 != 0 {
															v224 = v249
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 516, 4))) = int32(0)
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(0)
												m.G0 = v101 + int32(2592)
												if v171 != 0 {
													v272 = int32(1)
												} else {
													v272 = v151
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(0)
												v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = uint32(v275)
												v278 = int64(base.Ui64(v275) >> (uint(int64(32)) % 64))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v278)
												v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
												F_tprint(m, v281, int32(8950806), v14)
												mBase = m.M
												v284 = m.ExcPending
												if v284 != 0 {
													return int32(0)
												} else {
													v285 = v272
													m.G0 = v14 + int32(16)
													return v285
												}
											}
										}
									}
								}
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
								F_eprint(m, v85, int32(8661303), int32(0))
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									return int32(0)
								} else {
									v285 = int32(1)
									m.G0 = v14 + int32(16)
									return v285
								}
							}
						}
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
						F_eprint(m, v85, int32(8661303), int32(0))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v285 = int32(1)
							m.G0 = v14 + int32(16)
							return v285
						}
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v30
				if v30 == int64(0) {
					v42 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v42 << (uint(int64(56)) % 64)
				} else {
				}
				v47 = int32(27396504)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v49 + int32(1)
				v285 = int32(0)
				m.G0 = v14 + int32(16)
				return v285
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v30
			if v30 == int64(0) {
				v42 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v42 << (uint(int64(56)) % 64)
			} else {
			}
			v47 = int32(27396504)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v49 + int32(1)
			v285 = int32(0)
			m.G0 = v14 + int32(16)
			return v285
		}
	}
}
func F_exec_UNDO_LOGREC_UNDO_ROW_INSERT(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int64
	_ = v118
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int64
	_ = v230
	var v233 int64
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v339 int32
	_ = v339
	var v347 int64
	_ = v347
	var v351 int64
	_ = v351
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int64
	_ = v489
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v506 int64
	_ = v506
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int64
	_ = v524
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v593 int32
	_ = v593
	var v599 int32
	_ = v599
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v652 int64
	_ = v652
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v718 int64
	_ = v718
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int64
	_ = v742
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v758 int32
	_ = v758
	var v766 int32
	_ = v766
	var v767 int64
	_ = v767
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v776 int64
	_ = v776
	var v779 int64
	_ = v779
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
	v30 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
	v33 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
	v37 = v27 | (v30<<(uint(int64(48))%64) | v33<<(uint(int64(32))%64))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v21 + int32(32)
	return v786
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 336, 4))) = v39 | int32(457)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1288, 4)))
	if v63 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 336, 4)))
	if v39&int32(2) == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v37
	if v37 == int64(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v49 << (uint(int64(56)) % 64)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v54 = int32(27396504)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396504, 0, 4))) = v56 + int32(1)
	v786 = int32(0)
	goto L3
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4)))
	if base.Ui32(v68) < base.Ui32(v66) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v105 = l0 + int32(20)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = l1
	v107 = m.G0
	v109 = v107 - int32(80)
	m.G0 = v109
	v112 = v105 + int32(9)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 5, 1))))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1196, 4)))
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))))
	v121 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(13))), 0, 1))))
	v124 = v118 | v121<<(uint(int64(32))%64)
	v125 = int32(0)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1484, 4)))
	v131 = F_pagecache_read(m, v115, v23+int32(768), v124, v125, v125, v127, int32(4), v109+int32(8))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L27
	}
L15:
	;
	if v81 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396532, 0, 4))) = v66
	v72 = int32(27396528)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
	v76 = F_my_realloc(m, v74, v66, int32(80))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
	v81 = v80
	goto L15
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4))) = v76
	v81 = v76
	goto L15
L20:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396528, 0, 4)))
	v105 = v100
	goto L14
L21:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v85 = l0 + int32(16)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v87 = F_translog_read_record(m, v82, int32(0), v86, v81)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_eprint(m, v93, int32(8661303), int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v87 == v89 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v786 = int32(1)
	goto L3
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4))) = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 1))) = uint8(base.B2i32(v131 != int32(0)))
	v142 = F_insert_dynamic(m, v23+int32(512), v109+int32(8))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if v131 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1056, 4)))
	if v615 != 0 {
		goto L123
	} else {
		goto L124
	}
L30:
	;
	F__ma_mark_file_crashed(m, v114)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L1
	} else {
		goto L122
	}
L31:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 1))))
	if base.Ui32(v146) <= base.Ui32(v113) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1464, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2128, 4)))
	if base.Ui32(int32(base.Ui32(v149-v150-int32(16))>>(uint(int32(2))%32))) < base.Ui32(v113) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v162 = v131 + v149 - v113<<(uint(int32(2))%32)
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162-int32(8))), 0, 2))))
	if base.Ui32(v165) < base.Ui32(v150+int32(12)) {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162-int32(6))), 0, 2))))
	if base.Ui32(v149-v146<<(uint(int32(2))%32)-int32(4)) < base.Ui32(v169+v165) {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v177 = v131 + v165
	v178 = v177 + v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 4))) = v178
	v180 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180&int32(15)+int32(19001472))), 0, 1))))
	v186 = v177 + v185
	v187 = int32(0)
	if v187 <= v180 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 208, 4))) = v256
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 872, 4)))
	if v262 == int32(0) {
		v272 = v255
		goto L51
	} else {
		goto L52
	}
L37:
	;
	v255 = v186
	v256 = int32(0)
	v258 = v187
	goto L36
L38:
	;
	goto L39
L39:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	if v191 != int32(255) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v203 = v191
	v204 = v186 + int32(1)
	goto L42
L41:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2, 1))))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	v203 = v196 | v197<<(uint(int32(8))%32)
	v204 = v186 + int32(3)
	goto L42
L42:
	;
	v206 = v203 * int32(7)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 192, 4)))
	if base.Ui32(v207) < base.Ui32(v206) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1376, 4)))
	v216 = F__ma_alloc_buffer(m, v23+int32(108), v23+int32(192), v206, v213|int32(16))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L1
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 3, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 3, 4))) = v219
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 64, 4))) = v203
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 4))) = v224
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 5, 2))))
	v228 = v226 & int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 4))) = v228
	v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))))
	v233 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(4))), 0, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 48, 8))) = v230 | v233<<(uint(int64(32))%64)
	v239 = v226 & int32(49151)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4)))
	if v228 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	if v216 != 0 {
		goto L30
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 72, 4))) = v239 & int32(16383)
	v245 = int32(1)
	goto L50
L49:
	;
	v245 = v239
	goto L50
L50:
	;
	v248 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 76, 1))) = uint8(v248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 56, 4))) = v245
	v255 = v204 + int32(7)
	v256 = v203
	v258 = v206
	goto L36
L51:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1288, 4)))
	if v273 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	if v265 != int32(255) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v272 = v255 + int32(1)
	goto L51
L54:
	;
	goto L55
L55:
	;
	v272 = v255 + int32(3)
	goto L51
L56:
	;
	if base.Ui32(v256) < base.Ui32(int32(2)) {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v281 = v272
	goto L56
L58:
	;
	goto L59
L59:
	;
	v277 = v272 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4))) = v277
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4))) = v279
	v281 = v277
	goto L56
L60:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4)))
	if v258 != 0 {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 60, 4))) = int32(2)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 904, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 912, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 916, 4)))
	v293 = v286 + (v281 + v287) + v290<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 28, 4))) = v293
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4)))
	v296 = int32(7)
	v297 = v295 + v296
	v299 = v258 - v296
	if base.Ui32(v299) <= base.Ui32(v178-v293) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if v299 == int32(0) {
		goto L60
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v311 = F_read_long_data2(m, v23, v297, v299, v109+int32(32), v109+int32(28), v109+int32(24))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L1
	} else {
		goto L66
	}
L65:
	;
	base.MemoryCopy(m, v297, v293, v299)
	goto L60
L66:
	;
	if v311 != 0 {
		goto L30
	} else {
		goto L67
	}
L67:
	;
	goto L60
L68:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 108, 4)))
	v321 = v317
	v324 = v316
	goto L71
L69:
	;
	v367 = v316
	goto L70
L70:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 8))) = int64(0)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1543, 1))))
	if v388 != 0 {
		goto L78
	} else {
		goto L79
	}
L71:
	;
	v339 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(5))), 0, 2))))
	if v339 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v367 = v358
	goto L70
L73:
	;
	v347 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(4))), 0, 1))))
	v351 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = base.I64_extend_i32_u(v339)&int64(16383) | v347<<(uint(int64(40))%64) | v351<<(uint(int64(8))%64)
	v358 = v324 + int32(8)
	goto L75
L74:
	;
	v358 = v324
	goto L75
L75:
	;
	v360 = v321 + int32(7)
	if base.Ui32(v360) < base.Ui32(v317+v258) {
		v321 = v360
		v324 = v358
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v484 = int32(1)
	v486 = F_delete_head_or_tail(m, v23, v124, v113, v484, v484)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L1
	} else {
		goto L99
	}
L78:
	;
	v390 = v387 + int32(1920)
	v391 = F___pthread_mutex_lock(m, v390)
	mBase = m.M
	goto L83
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v476 = F___pthread_mutex_unlock(m, v390)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1056, 4))) = v439
	goto L80
L83:
	;
	goto L84
L84:
	;
	v439 = int32(1)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1868, 4))) = v440 + v439
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1864, 4)))
	if v444 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	goto L96
L94:
	;
	v464 = v440
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1868, 4))) = v464
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1872, 4))) = v466 + int32(1)
	goto L81
L96:
	;
	v453 = F_pthread_cond_wait(m, v387+int32(1948), v390)
	mBase = m.M
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1864, 4)))
	if v454 != 0 {
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 1868, 4)))
	v464 = v455 - int32(1)
	goto L95
L98:
	;
	goto L97
L99:
	;
	if v486 != 0 {
		goto L30
	} else {
		goto L100
	}
L100:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 128, 4)))
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 8)))
	if v489 != int64(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v497 = v488 + int32(8)
	v502 = int32(0)
	v506 = v489
	goto L104
L102:
	;
	goto L103
L103:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 208, 4)))
	if v549 != 0 {
		goto L112
	} else {
		goto L113
	}
L104:
	;
	v513 = int32(1)
	v521 = F_delete_head_or_tail(m, v23, int64(base.Ui64(v506)>>(uint(int64(8))%64)), base.I32_wrap_i64(v506)&int32(255), int32(0), v513)
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L1
	} else {
		goto L106
	}
L105:
	;
	if v523&int32(255) != 0 {
		goto L30
	} else {
		goto L111
	}
L106:
	;
	if v521 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v523 = v513
	goto L109
L108:
	;
	v523 = v502
	goto L109
L109:
	;
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 8)))
	if v524 != int64(0) {
		v497 = v497 + int32(8)
		v502 = v523
		v506 = v524
		goto L104
	} else {
		goto L110
	}
L110:
	;
	goto L105
L111:
	;
	goto L103
L112:
	;
	v552 = F_free_full_pages(m, v23, v23+int32(96))
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L1
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v554 = int32(0)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
	if v556 != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	if v552 != 0 {
		goto L30
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 6, 4)))
	v560 = int32(0) - v558
	goto L119
L118:
	;
	v560 = v554
	goto L119
L119:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 664, 8))) = int64(-1)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1288, 4)))
	v565 = int32(0)
	v570 = F__ma_write_clr(m, v23, v37, int32(18), base.B2i32(v564 != v565), v560, v109+int32(32), v565)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L1
	} else {
		goto L120
	}
L120:
	;
	if v570 == int32(0) {
		v599 = v554
		goto L29
	} else {
		goto L121
	}
L121:
	;
	goto L30
L122:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 8))) = int64(0)
	v599 = int32(1)
	goto L29
L123:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1543, 1))))
	if v622 != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	goto L125
L125:
	;
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 32, 8)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 516, 4)))
	if v722 != 0 {
		goto L149
	} else {
		goto L150
	}
L126:
	;
	goto L125
L127:
	;
	v624 = v621 + int32(1920)
	v625 = F___pthread_mutex_lock(m, v624)
	mBase = m.M
	goto L131
L128:
	;
	goto L129
L129:
	;
	goto L126
L130:
	;
	v710 = F___pthread_mutex_unlock(m, v624)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1056, 4))) = v705
	goto L129
L131:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1872, 4)))
	v630 = v628 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1872, 4))) = v630
	if v630 != 0 {
		v705 = int32(0)
		goto L130
	} else {
		goto L134
	}
L134:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 2056, 4)))
	if v633 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 2052, 4)))
	v638 = v633 << (uint(int32(4)) % 32)
	goto L138
L136:
	;
	goto L137
L137:
	;
	v664 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 2056, 4))) = v664
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1876, 4)))
	if v667 == v664 {
		v705 = v664
		goto L130
	} else {
		goto L141
	}
L138:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 1196, 4)))
	v644 = v638 + v634
	v645 = int32(16)
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644-v645)), 0, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644-int32(12))), 0, 4)))
	v652 = int64(0)
	F_pagecache_unlock_by_link(m, v643, v647, v650, int32(3), v652, v652, int32(0))
	mBase = m.M
	v657 = v638 - v645
	if v657 != 0 {
		v638 = v657
		goto L138
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	goto L139
L141:
	;
	v672 = F_pthread_cond_broadcast(m, v621+int32(1948))
	mBase = m.M
	v705 = v664
	goto L130
L148:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 80, 8))) = int64(0)
	m.G0 = v109 + int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = int32(0)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v767 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 24, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = uint32(v767)
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v770, int32(8932617), v21+int32(16))
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		goto L1
	} else {
		goto L155
	}
L149:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 512, 4)))
	v728 = v722 << (uint(int32(4)) % 32)
	goto L152
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 516, 4))) = int32(0)
	goto L148
L152:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 1196, 4)))
	v733 = v728 + v723
	v734 = int32(16)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733-v734)), 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733-int32(12))), 0, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741)), 80, 8)))
	v745 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v732, v736, v739, int32(3), v742, v718, v745)
	mBase = m.M
	v748 = v728 - v734
	if v748 != 0 {
		v728 = v748
		goto L152
	} else {
		goto L154
	}
L153:
	;
	goto L151
L154:
	;
	goto L153
L155:
	;
	v776 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = uint32(v776)
	v779 = int64(base.Ui64(v776) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = uint32(v779)
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001460, 0, 4)))
	F_tprint(m, v782, int32(8950806), v21)
	mBase = m.M
	v785 = m.ExcPending
	if v785 != 0 {
		goto L1
	} else {
		goto L156
	}
L156:
	;
	v786 = v599
	goto L3
}
