package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_ASN1_INTEGER(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v223 int32
	_ = v223
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v265, v265__h uint64
	_, _ = v265, v265__h
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v319 int32
	_ = v319
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(-1)
	if l0 == v3 {
		v357 = v15
		m.G0 = v13 + int32(16)
		return v357
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v18 == int32(0) {
			v357 = v15
			m.G0 = v13 + int32(16)
			return v357
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v21 <= int32(0) {
				v357 = v15
				m.G0 = v13 + int32(16)
				return v357
			} else {
				if l1 == int32(0) {
					v357 = v21
					m.G0 = v13 + int32(16)
					return v357
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v26 == int32(0) {
						v29 = F_wolfSSL_Malloc(m, v21)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v29 == int32(0) {
								v357 = v15
								m.G0 = v13 + int32(16)
								return v357
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								v37 = v36
								v38 = v29
								v39 = v35
								if v37 != 0 {
									base.MemoryCopy(m, v38, v39, v37)
								} else {
								}
								v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
								if v41 != 0 {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v43 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v43
									v46 = v13 + int32(12)
									v48 = v13 + int32(8)
									v49 = int32(0)
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v49
									v60 = int32(-132)
									v62 = v57 + v43
									if base.Ui32(v42) < base.Ui32(v62) {
										v223 = v60
										v241 = v223
									} else {
										v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v57)), 0, 1))))
										v66 = base.I32_extend8_s(v65)
										if int32(0) <= v66 {
											v201 = v65
											v204 = v62
											if base.Ui32(v42) < base.Ui32(v201+v204) {
												v223 = int32(-132)
												v241 = v223
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
												if v201 == int32(0) {
													v241 = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
													v223 = v201
													v241 = v223
												}
											}
										} else {
											v70 = v65 & int32(127)
											if v66 != int32(-128) {
												if v70 == int32(1) {
													v90 = v57 + int32(2)
													if base.Ui32(v42) < base.Ui32(v90) {
														v223 = v60
														v241 = v223
													} else {
														v92 = int32(128)
														v93 = v90
														v94 = int32(3)
														v95 = v65 & v94
														if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
															v102 = v65 & int32(124)
															v105 = v57 + v102 + int32(1)
															v110 = v102
															for {
																v119 = v110 - int32(4)
																if v119 != 0 {
																	v110 = v119
																	continue
																} else {
																	break
																}
																break
															}
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
															v129 = int32(8)
															v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
															if v95 == int32(0) {
																v173 = v133
															} else {
																v140 = v133
																v143 = v105
																v153 = v140
																v154 = v38 + v143
																v155 = v95
																for {
																	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																	v164 = v161 | v153<<(uint(int32(8))%32)
																	v165 = int32(1)
																	v168 = v155 - v165
																	if v168 != 0 {
																		v153 = v164
																		v154 = v154 + v165
																		v155 = v168
																		continue
																	} else {
																		break
																	}
																	break
																}
																v173 = v164
															}
														} else {
															v140 = int32(0)
															v143 = v62
															v153 = v140
															v154 = v38 + v143
															v155 = v95
															for {
																v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																v164 = v161 | v153<<(uint(int32(8))%32)
																v165 = int32(1)
																v168 = v155 - v165
																if v168 != 0 {
																	v153 = v164
																	v154 = v154 + v165
																	v155 = v168
																	continue
																} else {
																	break
																}
																break
															}
															v173 = v164
														}
														v185 = v173
														v188 = v93
														v191 = v92
														v193 = int32(-140)
														if v185 < int32(0) {
															v223 = v193
															v241 = v223
														} else {
															if base.Ui32(v185) < base.Ui32(v191) {
																v223 = v193
																v241 = v223
															} else {
																v201 = v185
																v204 = v188
																if base.Ui32(v42) < base.Ui32(v201+v204) {
																	v223 = int32(-132)
																	v241 = v223
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
																	if v201 == int32(0) {
																		v241 = int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
																		v223 = v201
																		v241 = v223
																	}
																}
															}
														}
													}
												} else {
													if base.Ui32(int32(4)) < base.Ui32(v70) {
														v241 = int32(-140)
													} else {
														v84 = int32(1) << (uint(v70<<(uint(int32(3))%32)-int32(8)) % 32)
														v85 = v62 + v70
														if base.Ui32(v42) < base.Ui32(v85) {
															v223 = v60
															v241 = v223
														} else {
															if v70 != 0 {
																v92 = v84
																v93 = v85
																v94 = int32(3)
																v95 = v65 & v94
																if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
																	v102 = v65 & int32(124)
																	v105 = v57 + v102 + int32(1)
																	v110 = v102
																	for {
																		v119 = v110 - int32(4)
																		if v119 != 0 {
																			v110 = v119
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
																	v129 = int32(8)
																	v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
																	if v95 == int32(0) {
																		v173 = v133
																	} else {
																		v140 = v133
																		v143 = v105
																		v153 = v140
																		v154 = v38 + v143
																		v155 = v95
																		for {
																			v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																			v164 = v161 | v153<<(uint(int32(8))%32)
																			v165 = int32(1)
																			v168 = v155 - v165
																			if v168 != 0 {
																				v153 = v164
																				v154 = v154 + v165
																				v155 = v168
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v173 = v164
																	}
																} else {
																	v140 = int32(0)
																	v143 = v62
																	v153 = v140
																	v154 = v38 + v143
																	v155 = v95
																	for {
																		v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																		v164 = v161 | v153<<(uint(int32(8))%32)
																		v165 = int32(1)
																		v168 = v155 - v165
																		if v168 != 0 {
																			v153 = v164
																			v154 = v154 + v165
																			v155 = v168
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v173 = v164
																}
																v185 = v173
																v188 = v93
																v191 = v92
															} else {
																v185 = int32(0)
																v188 = v62
																v191 = v84
															}
															v193 = int32(-140)
															if v185 < int32(0) {
																v223 = v193
																v241 = v223
															} else {
																if base.Ui32(v185) < base.Ui32(v191) {
																	v223 = v193
																	v241 = v223
																} else {
																	v201 = v185
																	v204 = v188
																	if base.Ui32(v42) < base.Ui32(v201+v204) {
																		v223 = int32(-132)
																		v241 = v223
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
																		if v201 == int32(0) {
																			v241 = int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
																			v223 = v201
																			v241 = v223
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v84 = v49
												v85 = v62 + v70
												if base.Ui32(v42) < base.Ui32(v85) {
													v223 = v60
													v241 = v223
												} else {
													if v70 != 0 {
														v92 = v84
														v93 = v85
														v94 = int32(3)
														v95 = v65 & v94
														if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
															v102 = v65 & int32(124)
															v105 = v57 + v102 + int32(1)
															v110 = v102
															for {
																v119 = v110 - int32(4)
																if v119 != 0 {
																	v110 = v119
																	continue
																} else {
																	break
																}
																break
															}
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
															v129 = int32(8)
															v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
															if v95 == int32(0) {
																v173 = v133
															} else {
																v140 = v133
																v143 = v105
																v153 = v140
																v154 = v38 + v143
																v155 = v95
																for {
																	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																	v164 = v161 | v153<<(uint(int32(8))%32)
																	v165 = int32(1)
																	v168 = v155 - v165
																	if v168 != 0 {
																		v153 = v164
																		v154 = v154 + v165
																		v155 = v168
																		continue
																	} else {
																		break
																	}
																	break
																}
																v173 = v164
															}
														} else {
															v140 = int32(0)
															v143 = v62
															v153 = v140
															v154 = v38 + v143
															v155 = v95
															for {
																v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																v164 = v161 | v153<<(uint(int32(8))%32)
																v165 = int32(1)
																v168 = v155 - v165
																if v168 != 0 {
																	v153 = v164
																	v154 = v154 + v165
																	v155 = v168
																	continue
																} else {
																	break
																}
																break
															}
															v173 = v164
														}
														v185 = v173
														v188 = v93
														v191 = v92
													} else {
														v185 = int32(0)
														v188 = v62
														v191 = v84
													}
													v193 = int32(-140)
													if v185 < int32(0) {
														v223 = v193
														v241 = v223
													} else {
														if base.Ui32(v185) < base.Ui32(v191) {
															v223 = v193
															v241 = v223
														} else {
															v201 = v185
															v204 = v188
															if base.Ui32(v42) < base.Ui32(v201+v204) {
																v223 = int32(-132)
																v241 = v223
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
																if v201 == int32(0) {
																	v241 = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
																	v223 = v201
																	v241 = v223
																}
															}
														}
													}
												}
											}
										}
									}
									if v241 < int32(0) {
										v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v352 != 0 {
											v357 = v15
											m.G0 = v13 + int32(16)
											return v357
										} else {
											F_wolfSSL_Free(m, v38)
											mBase = m.M
											v354 = m.ExcPending
											if v354 != 0 {
												return int32(0)
											} else {
												v357 = v15
												m.G0 = v13 + int32(16)
												return v357
											}
										}
									} else {
										v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
										v245 = v42 - v244
										if v245 <= int32(0) {
										} else {
											if base.Ui32(int32(16)) <= base.Ui32(v245) {
												v252 = v245 & int32(2147483632)
												v255 = v38 + v244
												v256 = v252
												for {
													v263 = int32(0)
													v264, v264__h, v265, v265__h = base.Simd_p_fx207(m, v255, v263)
													v268 = int32(16)
													v271 = v256 - v268
													if v271 != 0 {
														v255 = v255 + v268
														v256 = v271
														continue
													} else {
														break
													}
													break
												}
												if v245 == v252 {
												} else {
													v281 = v252
													v283 = v281 + v244
													v288 = v38 + v283
													v289 = v283 - v42
													for {
														v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
														v298 = v296 ^ int32(-1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v298)
														v300 = int32(1)
														v303 = v289 + v300
														if v303 != 0 {
															v288 = v288 + v300
															v289 = v303
															continue
														} else {
															break
														}
														break
													}
												}
											} else {
												v281 = v3
												v283 = v281 + v244
												v288 = v38 + v283
												v289 = v283 - v42
												for {
													v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
													v298 = v296 ^ int32(-1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v298)
													v300 = int32(1)
													v303 = v289 + v300
													if v303 != 0 {
														v288 = v288 + v300
														v289 = v303
														continue
													} else {
														break
													}
													break
												}
											}
										}
										v319 = v38 + v42 - int32(1)
										for {
											v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
											v328 = int32(1)
											v329 = v327 + v328
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v329)
											if v329&int32(255) != v329 {
												v319 = v319 - v328
												continue
											} else {
												break
											}
											break
										}
										v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v346 != 0 {
											v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
											v349 = v346 + v347
										} else {
											v349 = v38
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v349
										v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
										v357 = v351
										m.G0 = v13 + int32(16)
										return v357
									}
								} else {
									v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v346 != 0 {
										v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
										v349 = v346 + v347
									} else {
										v349 = v38
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v349
									v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v357 = v351
									m.G0 = v13 + int32(16)
									return v357
								}
							}
						}
					} else {
						v37 = v21
						v38 = v26
						v39 = v18
						if v37 != 0 {
							base.MemoryCopy(m, v38, v39, v37)
						} else {
						}
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
						if v41 != 0 {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v43 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v43
							v46 = v13 + int32(12)
							v48 = v13 + int32(8)
							v49 = int32(0)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v49
							v60 = int32(-132)
							v62 = v57 + v43
							if base.Ui32(v42) < base.Ui32(v62) {
								v223 = v60
								v241 = v223
							} else {
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v57)), 0, 1))))
								v66 = base.I32_extend8_s(v65)
								if int32(0) <= v66 {
									v201 = v65
									v204 = v62
									if base.Ui32(v42) < base.Ui32(v201+v204) {
										v223 = int32(-132)
										v241 = v223
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
										if v201 == int32(0) {
											v241 = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
											v223 = v201
											v241 = v223
										}
									}
								} else {
									v70 = v65 & int32(127)
									if v66 != int32(-128) {
										if v70 == int32(1) {
											v90 = v57 + int32(2)
											if base.Ui32(v42) < base.Ui32(v90) {
												v223 = v60
												v241 = v223
											} else {
												v92 = int32(128)
												v93 = v90
												v94 = int32(3)
												v95 = v65 & v94
												if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
													v102 = v65 & int32(124)
													v105 = v57 + v102 + int32(1)
													v110 = v102
													for {
														v119 = v110 - int32(4)
														if v119 != 0 {
															v110 = v119
															continue
														} else {
															break
														}
														break
													}
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
													v129 = int32(8)
													v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
													if v95 == int32(0) {
														v173 = v133
													} else {
														v140 = v133
														v143 = v105
														v153 = v140
														v154 = v38 + v143
														v155 = v95
														for {
															v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
															v164 = v161 | v153<<(uint(int32(8))%32)
															v165 = int32(1)
															v168 = v155 - v165
															if v168 != 0 {
																v153 = v164
																v154 = v154 + v165
																v155 = v168
																continue
															} else {
																break
															}
															break
														}
														v173 = v164
													}
												} else {
													v140 = int32(0)
													v143 = v62
													v153 = v140
													v154 = v38 + v143
													v155 = v95
													for {
														v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
														v164 = v161 | v153<<(uint(int32(8))%32)
														v165 = int32(1)
														v168 = v155 - v165
														if v168 != 0 {
															v153 = v164
															v154 = v154 + v165
															v155 = v168
															continue
														} else {
															break
														}
														break
													}
													v173 = v164
												}
												v185 = v173
												v188 = v93
												v191 = v92
												v193 = int32(-140)
												if v185 < int32(0) {
													v223 = v193
													v241 = v223
												} else {
													if base.Ui32(v185) < base.Ui32(v191) {
														v223 = v193
														v241 = v223
													} else {
														v201 = v185
														v204 = v188
														if base.Ui32(v42) < base.Ui32(v201+v204) {
															v223 = int32(-132)
															v241 = v223
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
															if v201 == int32(0) {
																v241 = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
																v223 = v201
																v241 = v223
															}
														}
													}
												}
											}
										} else {
											if base.Ui32(int32(4)) < base.Ui32(v70) {
												v241 = int32(-140)
											} else {
												v84 = int32(1) << (uint(v70<<(uint(int32(3))%32)-int32(8)) % 32)
												v85 = v62 + v70
												if base.Ui32(v42) < base.Ui32(v85) {
													v223 = v60
													v241 = v223
												} else {
													if v70 != 0 {
														v92 = v84
														v93 = v85
														v94 = int32(3)
														v95 = v65 & v94
														if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
															v102 = v65 & int32(124)
															v105 = v57 + v102 + int32(1)
															v110 = v102
															for {
																v119 = v110 - int32(4)
																if v119 != 0 {
																	v110 = v119
																	continue
																} else {
																	break
																}
																break
															}
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
															v129 = int32(8)
															v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
															if v95 == int32(0) {
																v173 = v133
															} else {
																v140 = v133
																v143 = v105
																v153 = v140
																v154 = v38 + v143
																v155 = v95
																for {
																	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																	v164 = v161 | v153<<(uint(int32(8))%32)
																	v165 = int32(1)
																	v168 = v155 - v165
																	if v168 != 0 {
																		v153 = v164
																		v154 = v154 + v165
																		v155 = v168
																		continue
																	} else {
																		break
																	}
																	break
																}
																v173 = v164
															}
														} else {
															v140 = int32(0)
															v143 = v62
															v153 = v140
															v154 = v38 + v143
															v155 = v95
															for {
																v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
																v164 = v161 | v153<<(uint(int32(8))%32)
																v165 = int32(1)
																v168 = v155 - v165
																if v168 != 0 {
																	v153 = v164
																	v154 = v154 + v165
																	v155 = v168
																	continue
																} else {
																	break
																}
																break
															}
															v173 = v164
														}
														v185 = v173
														v188 = v93
														v191 = v92
													} else {
														v185 = int32(0)
														v188 = v62
														v191 = v84
													}
													v193 = int32(-140)
													if v185 < int32(0) {
														v223 = v193
														v241 = v223
													} else {
														if base.Ui32(v185) < base.Ui32(v191) {
															v223 = v193
															v241 = v223
														} else {
															v201 = v185
															v204 = v188
															if base.Ui32(v42) < base.Ui32(v201+v204) {
																v223 = int32(-132)
																v241 = v223
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
																if v201 == int32(0) {
																	v241 = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
																	v223 = v201
																	v241 = v223
																}
															}
														}
													}
												}
											}
										}
									} else {
										v84 = v49
										v85 = v62 + v70
										if base.Ui32(v42) < base.Ui32(v85) {
											v223 = v60
											v241 = v223
										} else {
											if v70 != 0 {
												v92 = v84
												v93 = v85
												v94 = int32(3)
												v95 = v65 & v94
												if base.Ui32(v94) <= base.Ui32(v70-int32(1)) {
													v102 = v65 & int32(124)
													v105 = v57 + v102 + int32(1)
													v110 = v102
													for {
														v119 = v110 - int32(4)
														if v119 != 0 {
															v110 = v119
															continue
														} else {
															break
														}
														break
													}
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v105-int32(4))), 0, 4)))
													v129 = int32(8)
													v133 = int32(base.Ui32((v123^base.I32_rotr(v123, int32(16)))&int32(-16711936))>>(uint(v129)%32)) ^ base.I32_rotr(v123, v129)
													if v95 == int32(0) {
														v173 = v133
													} else {
														v140 = v133
														v143 = v105
														v153 = v140
														v154 = v38 + v143
														v155 = v95
														for {
															v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
															v164 = v161 | v153<<(uint(int32(8))%32)
															v165 = int32(1)
															v168 = v155 - v165
															if v168 != 0 {
																v153 = v164
																v154 = v154 + v165
																v155 = v168
																continue
															} else {
																break
															}
															break
														}
														v173 = v164
													}
												} else {
													v140 = int32(0)
													v143 = v62
													v153 = v140
													v154 = v38 + v143
													v155 = v95
													for {
														v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
														v164 = v161 | v153<<(uint(int32(8))%32)
														v165 = int32(1)
														v168 = v155 - v165
														if v168 != 0 {
															v153 = v164
															v154 = v154 + v165
															v155 = v168
															continue
														} else {
															break
														}
														break
													}
													v173 = v164
												}
												v185 = v173
												v188 = v93
												v191 = v92
											} else {
												v185 = int32(0)
												v188 = v62
												v191 = v84
											}
											v193 = int32(-140)
											if v185 < int32(0) {
												v223 = v193
												v241 = v223
											} else {
												if base.Ui32(v185) < base.Ui32(v191) {
													v223 = v193
													v241 = v223
												} else {
													v201 = v185
													v204 = v188
													if base.Ui32(v42) < base.Ui32(v201+v204) {
														v223 = int32(-132)
														v241 = v223
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v204
														if v201 == int32(0) {
															v241 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v201
															v223 = v201
															v241 = v223
														}
													}
												}
											}
										}
									}
								}
							}
							if v241 < int32(0) {
								v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v352 != 0 {
									v357 = v15
									m.G0 = v13 + int32(16)
									return v357
								} else {
									F_wolfSSL_Free(m, v38)
									mBase = m.M
									v354 = m.ExcPending
									if v354 != 0 {
										return int32(0)
									} else {
										v357 = v15
										m.G0 = v13 + int32(16)
										return v357
									}
								}
							} else {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								v245 = v42 - v244
								if v245 <= int32(0) {
								} else {
									if base.Ui32(int32(16)) <= base.Ui32(v245) {
										v252 = v245 & int32(2147483632)
										v255 = v38 + v244
										v256 = v252
										for {
											v263 = int32(0)
											v264, v264__h, v265, v265__h = base.Simd_p_fx207(m, v255, v263)
											v268 = int32(16)
											v271 = v256 - v268
											if v271 != 0 {
												v255 = v255 + v268
												v256 = v271
												continue
											} else {
												break
											}
											break
										}
										if v245 == v252 {
										} else {
											v281 = v252
											v283 = v281 + v244
											v288 = v38 + v283
											v289 = v283 - v42
											for {
												v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
												v298 = v296 ^ int32(-1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v298)
												v300 = int32(1)
												v303 = v289 + v300
												if v303 != 0 {
													v288 = v288 + v300
													v289 = v303
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v281 = v3
										v283 = v281 + v244
										v288 = v38 + v283
										v289 = v283 - v42
										for {
											v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
											v298 = v296 ^ int32(-1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v298)
											v300 = int32(1)
											v303 = v289 + v300
											if v303 != 0 {
												v288 = v288 + v300
												v289 = v303
												continue
											} else {
												break
											}
											break
										}
									}
								}
								v319 = v38 + v42 - int32(1)
								for {
									v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
									v328 = int32(1)
									v329 = v327 + v328
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v329)
									if v329&int32(255) != v329 {
										v319 = v319 - v328
										continue
									} else {
										break
									}
									break
								}
								v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v346 != 0 {
									v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v349 = v346 + v347
								} else {
									v349 = v38
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v349
								v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								v357 = v351
								m.G0 = v13 + int32(16)
								return v357
							}
						} else {
							v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v346 != 0 {
								v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								v349 = v346 + v347
							} else {
								v349 = v38
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v349
							v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
							v357 = v351
							m.G0 = v13 + int32(16)
							return v357
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_PKCS12_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v3 {
		v39 = v3
		m.G0 = v8 + int32(16)
		return v39
	} else {
		if l1 == int32(0) {
			v39 = v3
			m.G0 = v8 + int32(16)
			return v39
		} else {
			v14 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v14
			v19 = F_wc_i2d_PKCS12(m, l1, v8+int32(12), v14)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				if v19 == int32(0) {
					v32 = v23
					v33 = v3
					if v32 == int32(0) {
						v39 = v33
						m.G0 = v8 + int32(16)
						return v39
					} else {
						F_wolfSSL_Free(m, v32)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v39 = v33
							m.G0 = v8 + int32(16)
							return v39
						}
					}
				} else {
					if v23 == int32(0) {
						v32 = v23
						v33 = v3
						if v32 == int32(0) {
							v39 = v33
							m.G0 = v8 + int32(16)
							return v39
						} else {
							F_wolfSSL_Free(m, v32)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								v39 = v33
								m.G0 = v8 + int32(16)
								return v39
							}
						}
					} else {
						v28 = F_wolfSSL_BIO_write(m, l0, v23, v19)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v32 = v31
							v33 = base.B2i32(v28 == v19)
							if v32 == int32(0) {
								v39 = v33
								m.G0 = v8 + int32(16)
								return v39
							} else {
								F_wolfSSL_Free(m, v32)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v39 = v33
									m.G0 = v8 + int32(16)
									return v39
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_RSAPublicKey(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	if l0 != 0 {
		v4 = F_wolfSSL_RSA_To_Der_ex(m, l0, l1, int32(1))
		v7 = m.ExcPending
		if v7 != 0 {
			return int32(0)
		} else {
			if int32(0) <= v4 {
				v14 = v4
			} else {
				v13 = int32(0)
				v14 = v13
			}
			return v14
		}
	} else {
		v13 = int32(-173)
		v14 = v13
		return v14
	}
}
func F_wolfSSL_i2d_X509(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(-125)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		if v11 == int32(0) {
			v40 = v10
			return v40
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			if v14 == int32(0) {
				v40 = v10
				return v40
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				if l1 == int32(0) {
					v40 = v17
					return v40
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v20 == int32(0) {
						v23 = F_wolfSSL_Malloc(m, v17)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
							if v23 == int32(0) {
								v40 = v10
							} else {
								if v17 == int32(0) {
								} else {
									base.MemoryCopy(m, v23, v14, v17)
								}
								v40 = v17
							}
							return v40
						}
					} else {
						if v17 != 0 {
							base.MemoryCopy(m, v20, v14, v17)
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34 + v17
						v40 = v17
						return v40
					}
				}
			}
		}
	}
}
func F_wolfSSL_i2d_X509_ALGOR(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v3
	v15 = int32(-1)
	if l0 == v3 {
		v92 = v15
		m.G0 = v9 + int32(16)
		return v92
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v18 == int32(0) {
			v92 = v15
			m.G0 = v9 + int32(16)
			return v92
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4)))
			v28 = int32(0)
			v29 = m.G0
			v31 = v29 - int32(32)
			m.G0 = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4))) = v28
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v31, v28, v37, v37__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4))) = v26
			v44 = F_GetASN_Items(m, int32(15938354), v31, int32(1), v28, v21, v9+int32(8), v27)
			mBase = m.M
			if v44 == v28 {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v47
			} else {
			}
			m.G0 = v31 + int32(32)
			if v44 < int32(0) {
				v92 = v15
				m.G0 = v9 + int32(16)
				return v92
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v55 = int32(0)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 4)))
				v60 = F_SetAlgoIDImpl(m, v54, v55, v57, v55, v55)
				mBase = m.M
				if v60 == int32(0) {
					v92 = v15
					m.G0 = v9 + int32(16)
					return v92
				} else {
					if l1 == int32(0) {
						v92 = v60
						m.G0 = v9 + int32(16)
						return v92
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v65 == int32(0) {
							v68 = F_wolfSSL_Malloc(m, v60)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								if v68 == int32(0) {
									v92 = v15
									m.G0 = v9 + int32(16)
									return v92
								} else {
									v74 = v68
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4)))
									v78 = int32(0)
									v80 = F_SetAlgoIDImpl(m, v75, v74, v77, v78, v78)
									mBase = m.M
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v80 == int32(0) {
										if v81 != 0 {
											v92 = v15
											m.G0 = v9 + int32(16)
											return v92
										} else {
											F_wolfSSL_Free(m, v74)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												v92 = v15
												m.G0 = v9 + int32(16)
												return v92
											}
										}
									} else {
										if v81 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v80 + v81
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v74
										}
										v92 = v80
										m.G0 = v9 + int32(16)
										return v92
									}
								}
							}
						} else {
							v74 = v65
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4)))
							v78 = int32(0)
							v80 = F_SetAlgoIDImpl(m, v75, v74, v77, v78, v78)
							mBase = m.M
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v80 == int32(0) {
								if v81 != 0 {
									v92 = v15
									m.G0 = v9 + int32(16)
									return v92
								} else {
									F_wolfSSL_Free(m, v74)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										v92 = v15
										m.G0 = v9 + int32(16)
										return v92
									}
								}
							} else {
								if v81 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v80 + v81
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v74
								}
								v92 = v80
								m.G0 = v9 + int32(16)
								return v92
							}
						}
					}
				}
			}
		}
	}
}
