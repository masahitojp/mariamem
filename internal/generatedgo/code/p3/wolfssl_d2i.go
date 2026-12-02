package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l1 == v4 {
		v306 = v4
		m.G0 = v9 + int32(16)
		return v306
	} else {
		if l0 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v13 != 0 {
				v21 = v13
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
				v31 = int32(0)
				v33 = m.G0
				v35 = v33 - int32(112)
				m.G0 = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v31
				v40 = v35 + int32(16)
				base.MemoryFill(m, v40, v31, int32(84))
				v44 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = v28
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4))) = v30
				v57 = F_GetASN_Items(m, int32(15940024), v40, int32(3), v31, v26, v35+int32(12), l2)
				mBase = m.M
				if v57 == v31 {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
					if v60 == l2 {
						v65 = v31
					} else {
						F_sp_clear(m, v28)
						mBase = m.M
						F_sp_clear(m, v30)
						mBase = m.M
						v65 = int32(-171)
					}
				} else {
					F_sp_clear(m, v28)
					mBase = m.M
					F_sp_clear(m, v30)
					mBase = m.M
					v65 = int32(-171)
				}
				m.G0 = v35 + int32(112)
				if v65 == int32(0) {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v72 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v72
					v77 = v9 + int32(8)
					v90 = int32(-140)
					if v71 == v72 {
						v277 = v90
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
						v95 = v93 + int32(1)
						if base.Ui32(l2) < base.Ui32(v95) {
							v277 = v90
						} else {
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v93)), 0, 1))))
							if v98 != int32(48) {
								v277 = v90
							} else {
								v102 = v93 + int32(2)
								if base.Ui32(l2) < base.Ui32(v102) {
									v277 = v90
								} else {
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v95)), 0, 1))))
									v106 = base.I32_extend8_s(v105)
									if int32(0) <= v106 {
										v250 = v105
										v252 = v102
										if base.Ui32(l2) < base.Ui32(v250+v252) {
											v262 = v72
										} else {
											v262 = int32(0)
										}
										if v262 != 0 {
											v277 = v90
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
											v277 = v250
										}
									} else {
										v110 = v105 & int32(127)
										if v106 != int32(-128) {
											if v110 == int32(1) {
												v129 = v93 + int32(3)
												if base.Ui32(l2) < base.Ui32(v129) {
													v277 = v90
												} else {
													v131 = int32(128)
													v132 = v129
													v133 = int32(3)
													v134 = v105 & v133
													if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
														v141 = v105 & int32(124)
														v144 = v93 + v141 + int32(2)
														v150 = v141
														for {
															v160 = v150 - int32(4)
															if v160 != 0 {
																v150 = v160
																continue
															} else {
																break
															}
															break
														}
														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
														v170 = int32(8)
														v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
														if v134 == int32(0) {
															v219 = v174
														} else {
															v182 = v174
															v184 = v144
															v192 = v71 + v184
															v197 = v182
															v203 = v134
															for {
																v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																v209 = v206 | v197<<(uint(int32(8))%32)
																v210 = int32(1)
																v213 = v203 - v210
																if v213 != 0 {
																	v192 = v192 + v210
																	v197 = v209
																	v203 = v213
																	continue
																} else {
																	break
																}
																break
															}
															v219 = v209
														}
													} else {
														v182 = int32(0)
														v184 = v102
														v192 = v71 + v184
														v197 = v182
														v203 = v134
														for {
															v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
															v209 = v206 | v197<<(uint(int32(8))%32)
															v210 = int32(1)
															v213 = v203 - v210
															if v213 != 0 {
																v192 = v192 + v210
																v197 = v209
																v203 = v213
																continue
															} else {
																break
															}
															break
														}
														v219 = v209
													}
													v233 = v219
													v235 = v132
													v238 = v131
													if v233 < int32(0) {
														v277 = v90
													} else {
														if base.Ui32(v233) < base.Ui32(v238) {
															v277 = v90
														} else {
															v250 = v233
															v252 = v235
															if base.Ui32(l2) < base.Ui32(v250+v252) {
																v262 = v72
															} else {
																v262 = int32(0)
															}
															if v262 != 0 {
																v277 = v90
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																v277 = v250
															}
														}
													}
												}
											} else {
												if base.Ui32(int32(4)) < base.Ui32(v110) {
													v277 = v90
												} else {
													v123 = int32(1) << (uint(v110<<(uint(int32(3))%32)-int32(8)) % 32)
													v124 = v102 + v110
													if base.Ui32(l2) < base.Ui32(v124) {
														v277 = v90
													} else {
														if v110 != 0 {
															v131 = v123
															v132 = v124
															v133 = int32(3)
															v134 = v105 & v133
															if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
																v141 = v105 & int32(124)
																v144 = v93 + v141 + int32(2)
																v150 = v141
																for {
																	v160 = v150 - int32(4)
																	if v160 != 0 {
																		v150 = v160
																		continue
																	} else {
																		break
																	}
																	break
																}
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
																v170 = int32(8)
																v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
																if v134 == int32(0) {
																	v219 = v174
																} else {
																	v182 = v174
																	v184 = v144
																	v192 = v71 + v184
																	v197 = v182
																	v203 = v134
																	for {
																		v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																		v209 = v206 | v197<<(uint(int32(8))%32)
																		v210 = int32(1)
																		v213 = v203 - v210
																		if v213 != 0 {
																			v192 = v192 + v210
																			v197 = v209
																			v203 = v213
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v219 = v209
																}
															} else {
																v182 = int32(0)
																v184 = v102
																v192 = v71 + v184
																v197 = v182
																v203 = v134
																for {
																	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																	v209 = v206 | v197<<(uint(int32(8))%32)
																	v210 = int32(1)
																	v213 = v203 - v210
																	if v213 != 0 {
																		v192 = v192 + v210
																		v197 = v209
																		v203 = v213
																		continue
																	} else {
																		break
																	}
																	break
																}
																v219 = v209
															}
															v233 = v219
															v235 = v132
															v238 = v131
														} else {
															v233 = int32(0)
															v235 = v102
															v238 = v123
														}
														if v233 < int32(0) {
															v277 = v90
														} else {
															if base.Ui32(v233) < base.Ui32(v238) {
																v277 = v90
															} else {
																v250 = v233
																v252 = v235
																if base.Ui32(l2) < base.Ui32(v250+v252) {
																	v262 = v72
																} else {
																	v262 = int32(0)
																}
																if v262 != 0 {
																	v277 = v90
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																	v277 = v250
																}
															}
														}
													}
												}
											}
										} else {
											v123 = v72
											v124 = v102 + v110
											if base.Ui32(l2) < base.Ui32(v124) {
												v277 = v90
											} else {
												if v110 != 0 {
													v131 = v123
													v132 = v124
													v133 = int32(3)
													v134 = v105 & v133
													if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
														v141 = v105 & int32(124)
														v144 = v93 + v141 + int32(2)
														v150 = v141
														for {
															v160 = v150 - int32(4)
															if v160 != 0 {
																v150 = v160
																continue
															} else {
																break
															}
															break
														}
														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
														v170 = int32(8)
														v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
														if v134 == int32(0) {
															v219 = v174
														} else {
															v182 = v174
															v184 = v144
															v192 = v71 + v184
															v197 = v182
															v203 = v134
															for {
																v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																v209 = v206 | v197<<(uint(int32(8))%32)
																v210 = int32(1)
																v213 = v203 - v210
																if v213 != 0 {
																	v192 = v192 + v210
																	v197 = v209
																	v203 = v213
																	continue
																} else {
																	break
																}
																break
															}
															v219 = v209
														}
													} else {
														v182 = int32(0)
														v184 = v102
														v192 = v71 + v184
														v197 = v182
														v203 = v134
														for {
															v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
															v209 = v206 | v197<<(uint(int32(8))%32)
															v210 = int32(1)
															v213 = v203 - v210
															if v213 != 0 {
																v192 = v192 + v210
																v197 = v209
																v203 = v213
																continue
															} else {
																break
															}
															break
														}
														v219 = v209
													}
													v233 = v219
													v235 = v132
													v238 = v131
												} else {
													v233 = int32(0)
													v235 = v102
													v238 = v123
												}
												if v233 < int32(0) {
													v277 = v90
												} else {
													if base.Ui32(v233) < base.Ui32(v238) {
														v277 = v90
													} else {
														v250 = v233
														v252 = v235
														if base.Ui32(l2) < base.Ui32(v250+v252) {
															v262 = v72
														} else {
															v262 = int32(0)
														}
														if v262 != 0 {
															v277 = v90
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
															v277 = v250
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
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					v283 = int32(0)
					if v283 <= v277 {
						v286 = v282
					} else {
						v286 = v283
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v279 + v280 + v286
					if l0 == int32(0) {
						v306 = v21
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
						v306 = v21
					}
					m.G0 = v9 + int32(16)
					return v306
				} else {
					if l0 != 0 {
						v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v292 == v21 {
							v306 = v4
							m.G0 = v9 + int32(16)
							return v306
						} else {
							v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							if v294 != 0 {
								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
								F_wolfSSL_Free(m, v294)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return int32(0)
								} else {
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
									if v298 != 0 {
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
										F_wolfSSL_Free(m, v298)
										mBase = m.M
										v301 = m.ExcPending
										if v301 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								}
							} else {
								v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								if v298 != 0 {
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
									F_wolfSSL_Free(m, v298)
									mBase = m.M
									v301 = m.ExcPending
									if v301 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								} else {
									F_wolfSSL_Free(m, v21)
									mBase = m.M
									v303 = m.ExcPending
									if v303 != 0 {
										return int32(0)
									} else {
										v306 = v4
										m.G0 = v9 + int32(16)
										return v306
									}
								}
							}
						}
					} else {
						v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						if v294 != 0 {
							v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
							F_wolfSSL_Free(m, v294)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
								return int32(0)
							} else {
								v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								if v298 != 0 {
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
									F_wolfSSL_Free(m, v298)
									mBase = m.M
									v301 = m.ExcPending
									if v301 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								} else {
									F_wolfSSL_Free(m, v21)
									mBase = m.M
									v303 = m.ExcPending
									if v303 != 0 {
										return int32(0)
									} else {
										v306 = v4
										m.G0 = v9 + int32(16)
										return v306
									}
								}
							}
						} else {
							v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
							if v298 != 0 {
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
								F_wolfSSL_Free(m, v298)
								mBase = m.M
								v301 = m.ExcPending
								if v301 != 0 {
									return int32(0)
								} else {
									F_wolfSSL_Free(m, v21)
									mBase = m.M
									v303 = m.ExcPending
									if v303 != 0 {
										return int32(0)
									} else {
										v306 = v4
										m.G0 = v9 + int32(16)
										return v306
									}
								}
							} else {
								F_wolfSSL_Free(m, v21)
								mBase = m.M
								v303 = m.ExcPending
								if v303 != 0 {
									return int32(0)
								} else {
									v306 = v4
									m.G0 = v9 + int32(16)
									return v306
								}
							}
						}
					}
				}
			} else {
				v15 = F_wolfSSL_ECDSA_SIG_new(m)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					if v15 == int32(0) {
						v306 = v4
						m.G0 = v9 + int32(16)
						return v306
					} else {
						v21 = v15
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
						v31 = int32(0)
						v33 = m.G0
						v35 = v33 - int32(112)
						m.G0 = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v31
						v40 = v35 + int32(16)
						base.MemoryFill(m, v40, v31, int32(84))
						v44 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = v28
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 1))) = uint8(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4))) = v30
						v57 = F_GetASN_Items(m, int32(15940024), v40, int32(3), v31, v26, v35+int32(12), l2)
						mBase = m.M
						if v57 == v31 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
							if v60 == l2 {
								v65 = v31
							} else {
								F_sp_clear(m, v28)
								mBase = m.M
								F_sp_clear(m, v30)
								mBase = m.M
								v65 = int32(-171)
							}
						} else {
							F_sp_clear(m, v28)
							mBase = m.M
							F_sp_clear(m, v30)
							mBase = m.M
							v65 = int32(-171)
						}
						m.G0 = v35 + int32(112)
						if v65 == int32(0) {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v72 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v72
							v77 = v9 + int32(8)
							v90 = int32(-140)
							if v71 == v72 {
								v277 = v90
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v95 = v93 + int32(1)
								if base.Ui32(l2) < base.Ui32(v95) {
									v277 = v90
								} else {
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v93)), 0, 1))))
									if v98 != int32(48) {
										v277 = v90
									} else {
										v102 = v93 + int32(2)
										if base.Ui32(l2) < base.Ui32(v102) {
											v277 = v90
										} else {
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v95)), 0, 1))))
											v106 = base.I32_extend8_s(v105)
											if int32(0) <= v106 {
												v250 = v105
												v252 = v102
												if base.Ui32(l2) < base.Ui32(v250+v252) {
													v262 = v72
												} else {
													v262 = int32(0)
												}
												if v262 != 0 {
													v277 = v90
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
													v277 = v250
												}
											} else {
												v110 = v105 & int32(127)
												if v106 != int32(-128) {
													if v110 == int32(1) {
														v129 = v93 + int32(3)
														if base.Ui32(l2) < base.Ui32(v129) {
															v277 = v90
														} else {
															v131 = int32(128)
															v132 = v129
															v133 = int32(3)
															v134 = v105 & v133
															if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
																v141 = v105 & int32(124)
																v144 = v93 + v141 + int32(2)
																v150 = v141
																for {
																	v160 = v150 - int32(4)
																	if v160 != 0 {
																		v150 = v160
																		continue
																	} else {
																		break
																	}
																	break
																}
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
																v170 = int32(8)
																v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
																if v134 == int32(0) {
																	v219 = v174
																} else {
																	v182 = v174
																	v184 = v144
																	v192 = v71 + v184
																	v197 = v182
																	v203 = v134
																	for {
																		v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																		v209 = v206 | v197<<(uint(int32(8))%32)
																		v210 = int32(1)
																		v213 = v203 - v210
																		if v213 != 0 {
																			v192 = v192 + v210
																			v197 = v209
																			v203 = v213
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v219 = v209
																}
															} else {
																v182 = int32(0)
																v184 = v102
																v192 = v71 + v184
																v197 = v182
																v203 = v134
																for {
																	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																	v209 = v206 | v197<<(uint(int32(8))%32)
																	v210 = int32(1)
																	v213 = v203 - v210
																	if v213 != 0 {
																		v192 = v192 + v210
																		v197 = v209
																		v203 = v213
																		continue
																	} else {
																		break
																	}
																	break
																}
																v219 = v209
															}
															v233 = v219
															v235 = v132
															v238 = v131
															if v233 < int32(0) {
																v277 = v90
															} else {
																if base.Ui32(v233) < base.Ui32(v238) {
																	v277 = v90
																} else {
																	v250 = v233
																	v252 = v235
																	if base.Ui32(l2) < base.Ui32(v250+v252) {
																		v262 = v72
																	} else {
																		v262 = int32(0)
																	}
																	if v262 != 0 {
																		v277 = v90
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																		v277 = v250
																	}
																}
															}
														}
													} else {
														if base.Ui32(int32(4)) < base.Ui32(v110) {
															v277 = v90
														} else {
															v123 = int32(1) << (uint(v110<<(uint(int32(3))%32)-int32(8)) % 32)
															v124 = v102 + v110
															if base.Ui32(l2) < base.Ui32(v124) {
																v277 = v90
															} else {
																if v110 != 0 {
																	v131 = v123
																	v132 = v124
																	v133 = int32(3)
																	v134 = v105 & v133
																	if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
																		v141 = v105 & int32(124)
																		v144 = v93 + v141 + int32(2)
																		v150 = v141
																		for {
																			v160 = v150 - int32(4)
																			if v160 != 0 {
																				v150 = v160
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
																		v170 = int32(8)
																		v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
																		if v134 == int32(0) {
																			v219 = v174
																		} else {
																			v182 = v174
																			v184 = v144
																			v192 = v71 + v184
																			v197 = v182
																			v203 = v134
																			for {
																				v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																				v209 = v206 | v197<<(uint(int32(8))%32)
																				v210 = int32(1)
																				v213 = v203 - v210
																				if v213 != 0 {
																					v192 = v192 + v210
																					v197 = v209
																					v203 = v213
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v219 = v209
																		}
																	} else {
																		v182 = int32(0)
																		v184 = v102
																		v192 = v71 + v184
																		v197 = v182
																		v203 = v134
																		for {
																			v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																			v209 = v206 | v197<<(uint(int32(8))%32)
																			v210 = int32(1)
																			v213 = v203 - v210
																			if v213 != 0 {
																				v192 = v192 + v210
																				v197 = v209
																				v203 = v213
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v219 = v209
																	}
																	v233 = v219
																	v235 = v132
																	v238 = v131
																} else {
																	v233 = int32(0)
																	v235 = v102
																	v238 = v123
																}
																if v233 < int32(0) {
																	v277 = v90
																} else {
																	if base.Ui32(v233) < base.Ui32(v238) {
																		v277 = v90
																	} else {
																		v250 = v233
																		v252 = v235
																		if base.Ui32(l2) < base.Ui32(v250+v252) {
																			v262 = v72
																		} else {
																			v262 = int32(0)
																		}
																		if v262 != 0 {
																			v277 = v90
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																			v277 = v250
																		}
																	}
																}
															}
														}
													}
												} else {
													v123 = v72
													v124 = v102 + v110
													if base.Ui32(l2) < base.Ui32(v124) {
														v277 = v90
													} else {
														if v110 != 0 {
															v131 = v123
															v132 = v124
															v133 = int32(3)
															v134 = v105 & v133
															if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
																v141 = v105 & int32(124)
																v144 = v93 + v141 + int32(2)
																v150 = v141
																for {
																	v160 = v150 - int32(4)
																	if v160 != 0 {
																		v150 = v160
																		continue
																	} else {
																		break
																	}
																	break
																}
																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
																v170 = int32(8)
																v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
																if v134 == int32(0) {
																	v219 = v174
																} else {
																	v182 = v174
																	v184 = v144
																	v192 = v71 + v184
																	v197 = v182
																	v203 = v134
																	for {
																		v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																		v209 = v206 | v197<<(uint(int32(8))%32)
																		v210 = int32(1)
																		v213 = v203 - v210
																		if v213 != 0 {
																			v192 = v192 + v210
																			v197 = v209
																			v203 = v213
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v219 = v209
																}
															} else {
																v182 = int32(0)
																v184 = v102
																v192 = v71 + v184
																v197 = v182
																v203 = v134
																for {
																	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																	v209 = v206 | v197<<(uint(int32(8))%32)
																	v210 = int32(1)
																	v213 = v203 - v210
																	if v213 != 0 {
																		v192 = v192 + v210
																		v197 = v209
																		v203 = v213
																		continue
																	} else {
																		break
																	}
																	break
																}
																v219 = v209
															}
															v233 = v219
															v235 = v132
															v238 = v131
														} else {
															v233 = int32(0)
															v235 = v102
															v238 = v123
														}
														if v233 < int32(0) {
															v277 = v90
														} else {
															if base.Ui32(v233) < base.Ui32(v238) {
																v277 = v90
															} else {
																v250 = v233
																v252 = v235
																if base.Ui32(l2) < base.Ui32(v250+v252) {
																	v262 = v72
																} else {
																	v262 = int32(0)
																}
																if v262 != 0 {
																	v277 = v90
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																	v277 = v250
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
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v283 = int32(0)
							if v283 <= v277 {
								v286 = v282
							} else {
								v286 = v283
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v279 + v280 + v286
							if l0 == int32(0) {
								v306 = v21
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
								v306 = v21
							}
							m.G0 = v9 + int32(16)
							return v306
						} else {
							if l0 != 0 {
								v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v292 == v21 {
									v306 = v4
									m.G0 = v9 + int32(16)
									return v306
								} else {
									v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
									if v294 != 0 {
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
										F_wolfSSL_Free(m, v294)
										mBase = m.M
										v297 = m.ExcPending
										if v297 != 0 {
											return int32(0)
										} else {
											v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
											if v298 != 0 {
												v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
												F_wolfSSL_Free(m, v298)
												mBase = m.M
												v301 = m.ExcPending
												if v301 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v21)
													mBase = m.M
													v303 = m.ExcPending
													if v303 != 0 {
														return int32(0)
													} else {
														v306 = v4
														m.G0 = v9 + int32(16)
														return v306
													}
												}
											} else {
												F_wolfSSL_Free(m, v21)
												mBase = m.M
												v303 = m.ExcPending
												if v303 != 0 {
													return int32(0)
												} else {
													v306 = v4
													m.G0 = v9 + int32(16)
													return v306
												}
											}
										}
									} else {
										v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
										if v298 != 0 {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
											F_wolfSSL_Free(m, v298)
											mBase = m.M
											v301 = m.ExcPending
											if v301 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v21)
												mBase = m.M
												v303 = m.ExcPending
												if v303 != 0 {
													return int32(0)
												} else {
													v306 = v4
													m.G0 = v9 + int32(16)
													return v306
												}
											}
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									}
								}
							} else {
								v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								if v294 != 0 {
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
									F_wolfSSL_Free(m, v294)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
										return int32(0)
									} else {
										v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
										if v298 != 0 {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
											F_wolfSSL_Free(m, v298)
											mBase = m.M
											v301 = m.ExcPending
											if v301 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v21)
												mBase = m.M
												v303 = m.ExcPending
												if v303 != 0 {
													return int32(0)
												} else {
													v306 = v4
													m.G0 = v9 + int32(16)
													return v306
												}
											}
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									}
								} else {
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
									if v298 != 0 {
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
										F_wolfSSL_Free(m, v298)
										mBase = m.M
										v301 = m.ExcPending
										if v301 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v15 = F_wolfSSL_ECDSA_SIG_new(m)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					v306 = v4
					m.G0 = v9 + int32(16)
					return v306
				} else {
					v21 = v15
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
					v31 = int32(0)
					v33 = m.G0
					v35 = v33 - int32(112)
					m.G0 = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v31
					v40 = v35 + int32(16)
					base.MemoryFill(m, v40, v31, int32(84))
					v44 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 1))) = uint8(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4))) = v28
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 1))) = uint8(v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4))) = v30
					v57 = F_GetASN_Items(m, int32(15940024), v40, int32(3), v31, v26, v35+int32(12), l2)
					mBase = m.M
					if v57 == v31 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
						if v60 == l2 {
							v65 = v31
						} else {
							F_sp_clear(m, v28)
							mBase = m.M
							F_sp_clear(m, v30)
							mBase = m.M
							v65 = int32(-171)
						}
					} else {
						F_sp_clear(m, v28)
						mBase = m.M
						F_sp_clear(m, v30)
						mBase = m.M
						v65 = int32(-171)
					}
					m.G0 = v35 + int32(112)
					if v65 == int32(0) {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v72 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v72
						v77 = v9 + int32(8)
						v90 = int32(-140)
						if v71 == v72 {
							v277 = v90
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							v95 = v93 + int32(1)
							if base.Ui32(l2) < base.Ui32(v95) {
								v277 = v90
							} else {
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v93)), 0, 1))))
								if v98 != int32(48) {
									v277 = v90
								} else {
									v102 = v93 + int32(2)
									if base.Ui32(l2) < base.Ui32(v102) {
										v277 = v90
									} else {
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v95)), 0, 1))))
										v106 = base.I32_extend8_s(v105)
										if int32(0) <= v106 {
											v250 = v105
											v252 = v102
											if base.Ui32(l2) < base.Ui32(v250+v252) {
												v262 = v72
											} else {
												v262 = int32(0)
											}
											if v262 != 0 {
												v277 = v90
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
												v277 = v250
											}
										} else {
											v110 = v105 & int32(127)
											if v106 != int32(-128) {
												if v110 == int32(1) {
													v129 = v93 + int32(3)
													if base.Ui32(l2) < base.Ui32(v129) {
														v277 = v90
													} else {
														v131 = int32(128)
														v132 = v129
														v133 = int32(3)
														v134 = v105 & v133
														if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
															v141 = v105 & int32(124)
															v144 = v93 + v141 + int32(2)
															v150 = v141
															for {
																v160 = v150 - int32(4)
																if v160 != 0 {
																	v150 = v160
																	continue
																} else {
																	break
																}
																break
															}
															v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
															v170 = int32(8)
															v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
															if v134 == int32(0) {
																v219 = v174
															} else {
																v182 = v174
																v184 = v144
																v192 = v71 + v184
																v197 = v182
																v203 = v134
																for {
																	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																	v209 = v206 | v197<<(uint(int32(8))%32)
																	v210 = int32(1)
																	v213 = v203 - v210
																	if v213 != 0 {
																		v192 = v192 + v210
																		v197 = v209
																		v203 = v213
																		continue
																	} else {
																		break
																	}
																	break
																}
																v219 = v209
															}
														} else {
															v182 = int32(0)
															v184 = v102
															v192 = v71 + v184
															v197 = v182
															v203 = v134
															for {
																v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																v209 = v206 | v197<<(uint(int32(8))%32)
																v210 = int32(1)
																v213 = v203 - v210
																if v213 != 0 {
																	v192 = v192 + v210
																	v197 = v209
																	v203 = v213
																	continue
																} else {
																	break
																}
																break
															}
															v219 = v209
														}
														v233 = v219
														v235 = v132
														v238 = v131
														if v233 < int32(0) {
															v277 = v90
														} else {
															if base.Ui32(v233) < base.Ui32(v238) {
																v277 = v90
															} else {
																v250 = v233
																v252 = v235
																if base.Ui32(l2) < base.Ui32(v250+v252) {
																	v262 = v72
																} else {
																	v262 = int32(0)
																}
																if v262 != 0 {
																	v277 = v90
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																	v277 = v250
																}
															}
														}
													}
												} else {
													if base.Ui32(int32(4)) < base.Ui32(v110) {
														v277 = v90
													} else {
														v123 = int32(1) << (uint(v110<<(uint(int32(3))%32)-int32(8)) % 32)
														v124 = v102 + v110
														if base.Ui32(l2) < base.Ui32(v124) {
															v277 = v90
														} else {
															if v110 != 0 {
																v131 = v123
																v132 = v124
																v133 = int32(3)
																v134 = v105 & v133
																if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
																	v141 = v105 & int32(124)
																	v144 = v93 + v141 + int32(2)
																	v150 = v141
																	for {
																		v160 = v150 - int32(4)
																		if v160 != 0 {
																			v150 = v160
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
																	v170 = int32(8)
																	v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
																	if v134 == int32(0) {
																		v219 = v174
																	} else {
																		v182 = v174
																		v184 = v144
																		v192 = v71 + v184
																		v197 = v182
																		v203 = v134
																		for {
																			v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																			v209 = v206 | v197<<(uint(int32(8))%32)
																			v210 = int32(1)
																			v213 = v203 - v210
																			if v213 != 0 {
																				v192 = v192 + v210
																				v197 = v209
																				v203 = v213
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v219 = v209
																	}
																} else {
																	v182 = int32(0)
																	v184 = v102
																	v192 = v71 + v184
																	v197 = v182
																	v203 = v134
																	for {
																		v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																		v209 = v206 | v197<<(uint(int32(8))%32)
																		v210 = int32(1)
																		v213 = v203 - v210
																		if v213 != 0 {
																			v192 = v192 + v210
																			v197 = v209
																			v203 = v213
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v219 = v209
																}
																v233 = v219
																v235 = v132
																v238 = v131
															} else {
																v233 = int32(0)
																v235 = v102
																v238 = v123
															}
															if v233 < int32(0) {
																v277 = v90
															} else {
																if base.Ui32(v233) < base.Ui32(v238) {
																	v277 = v90
																} else {
																	v250 = v233
																	v252 = v235
																	if base.Ui32(l2) < base.Ui32(v250+v252) {
																		v262 = v72
																	} else {
																		v262 = int32(0)
																	}
																	if v262 != 0 {
																		v277 = v90
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																		v277 = v250
																	}
																}
															}
														}
													}
												}
											} else {
												v123 = v72
												v124 = v102 + v110
												if base.Ui32(l2) < base.Ui32(v124) {
													v277 = v90
												} else {
													if v110 != 0 {
														v131 = v123
														v132 = v124
														v133 = int32(3)
														v134 = v105 & v133
														if base.Ui32(v133) <= base.Ui32(v110-int32(1)) {
															v141 = v105 & int32(124)
															v144 = v93 + v141 + int32(2)
															v150 = v141
															for {
																v160 = v150 - int32(4)
																if v160 != 0 {
																	v150 = v160
																	continue
																} else {
																	break
																}
																break
															}
															v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v144-int32(4))), 0, 4)))
															v170 = int32(8)
															v174 = int32(base.Ui32((v164^base.I32_rotr(v164, int32(16)))&int32(-16711936))>>(uint(v170)%32)) ^ base.I32_rotr(v164, v170)
															if v134 == int32(0) {
																v219 = v174
															} else {
																v182 = v174
																v184 = v144
																v192 = v71 + v184
																v197 = v182
																v203 = v134
																for {
																	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																	v209 = v206 | v197<<(uint(int32(8))%32)
																	v210 = int32(1)
																	v213 = v203 - v210
																	if v213 != 0 {
																		v192 = v192 + v210
																		v197 = v209
																		v203 = v213
																		continue
																	} else {
																		break
																	}
																	break
																}
																v219 = v209
															}
														} else {
															v182 = int32(0)
															v184 = v102
															v192 = v71 + v184
															v197 = v182
															v203 = v134
															for {
																v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
																v209 = v206 | v197<<(uint(int32(8))%32)
																v210 = int32(1)
																v213 = v203 - v210
																if v213 != 0 {
																	v192 = v192 + v210
																	v197 = v209
																	v203 = v213
																	continue
																} else {
																	break
																}
																break
															}
															v219 = v209
														}
														v233 = v219
														v235 = v132
														v238 = v131
													} else {
														v233 = int32(0)
														v235 = v102
														v238 = v123
													}
													if v233 < int32(0) {
														v277 = v90
													} else {
														if base.Ui32(v233) < base.Ui32(v238) {
															v277 = v90
														} else {
															v250 = v233
															v252 = v235
															if base.Ui32(l2) < base.Ui32(v250+v252) {
																v262 = v72
															} else {
																v262 = int32(0)
															}
															if v262 != 0 {
																v277 = v90
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v250
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v252
																v277 = v250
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
						v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v283 = int32(0)
						if v283 <= v277 {
							v286 = v282
						} else {
							v286 = v283
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v279 + v280 + v286
						if l0 == int32(0) {
							v306 = v21
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
							v306 = v21
						}
						m.G0 = v9 + int32(16)
						return v306
					} else {
						if l0 != 0 {
							v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v292 == v21 {
								v306 = v4
								m.G0 = v9 + int32(16)
								return v306
							} else {
								v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								if v294 != 0 {
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
									F_wolfSSL_Free(m, v294)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
										return int32(0)
									} else {
										v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
										if v298 != 0 {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
											F_wolfSSL_Free(m, v298)
											mBase = m.M
											v301 = m.ExcPending
											if v301 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v21)
												mBase = m.M
												v303 = m.ExcPending
												if v303 != 0 {
													return int32(0)
												} else {
													v306 = v4
													m.G0 = v9 + int32(16)
													return v306
												}
											}
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									}
								} else {
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
									if v298 != 0 {
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
										F_wolfSSL_Free(m, v298)
										mBase = m.M
										v301 = m.ExcPending
										if v301 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								}
							}
						} else {
							v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
							if v294 != 0 {
								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4)))
								F_wolfSSL_Free(m, v294)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return int32(0)
								} else {
									v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
									if v298 != 0 {
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
										F_wolfSSL_Free(m, v298)
										mBase = m.M
										v301 = m.ExcPending
										if v301 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v21)
											mBase = m.M
											v303 = m.ExcPending
											if v303 != 0 {
												return int32(0)
											} else {
												v306 = v4
												m.G0 = v9 + int32(16)
												return v306
											}
										}
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								}
							} else {
								v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
								if v298 != 0 {
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4)))
									F_wolfSSL_Free(m, v298)
									mBase = m.M
									v301 = m.ExcPending
									if v301 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v21)
										mBase = m.M
										v303 = m.ExcPending
										if v303 != 0 {
											return int32(0)
										} else {
											v306 = v4
											m.G0 = v9 + int32(16)
											return v306
										}
									}
								} else {
									F_wolfSSL_Free(m, v21)
									mBase = m.M
									v303 = m.ExcPending
									if v303 != 0 {
										return int32(0)
									} else {
										v306 = v4
										m.G0 = v9 + int32(16)
										return v306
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
func F_wolfSSL_d2i_PKCS12_fp(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_d2i_X509_fp_ex(m, l0, l1, int32(21))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F_wolfSSL_d2i_RSA_PUBKEY_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v3
	if l0 == v3 {
		v86 = v3
		m.G0 = v9 + int32(16)
		return v86
	} else {
		v25 = F_wolfssl_read_bio(m, l0, v9+int32(12), v9+int32(8), v9+int32(4))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				if v29 != 0 {
					v77 = v3
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v80 == int32(0) {
						v86 = v77
						m.G0 = v9 + int32(16)
						return v86
					} else {
						F_wolfSSL_Free(m, v80)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							v86 = v77
							m.G0 = v9 + int32(16)
							return v86
						}
					}
				} else {
					v86 = v3
					m.G0 = v9 + int32(16)
					return v86
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				if l1 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v32 != 0 {
						v47 = F_wolfSSL_RSA_LoadDer_ex(m, v32, v31, v30, int32(2))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if v47 != int32(1) {
								v53 = v32
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v53 != v55 {
									v58 = v53
									F_wolfSSL_RSA_free(m, v58)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v63 = int32(0)
										if l1 == int32(0) {
											v71 = v63
										} else {
											v67 = v63
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v69 != 0 {
												v71 = v67
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
												v71 = v67
											}
										}
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
										if v73 == int32(0) {
											v86 = v71
											m.G0 = v9 + int32(16)
											return v86
										} else {
											v77 = v71
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											if v80 == int32(0) {
												v86 = v77
												m.G0 = v9 + int32(16)
												return v86
											} else {
												F_wolfSSL_Free(m, v80)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return int32(0)
												} else {
													v86 = v77
													m.G0 = v9 + int32(16)
													return v86
												}
											}
										}
									}
								} else {
									v71 = int32(0)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									if v73 == int32(0) {
										v86 = v71
										m.G0 = v9 + int32(16)
										return v86
									} else {
										v77 = v71
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										if v80 == int32(0) {
											v86 = v77
											m.G0 = v9 + int32(16)
											return v86
										} else {
											F_wolfSSL_Free(m, v80)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												v86 = v77
												m.G0 = v9 + int32(16)
												return v86
											}
										}
									}
								}
							} else {
								v67 = v32
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v69 != 0 {
									v71 = v67
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
									v71 = v67
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								if v73 == int32(0) {
									v86 = v71
									m.G0 = v9 + int32(16)
									return v86
								} else {
									v77 = v71
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									if v80 == int32(0) {
										v86 = v77
										m.G0 = v9 + int32(16)
										return v86
									} else {
										F_wolfSSL_Free(m, v80)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											v86 = v77
											m.G0 = v9 + int32(16)
											return v86
										}
									}
								}
							}
						}
					} else {
						v34 = int32(0)
						v37 = F_wolfSSL_RSA_new_ex(m, v34, int32(-2))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 == int32(0) {
								v63 = v34
								if l1 == int32(0) {
									v71 = v63
								} else {
									v67 = v63
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v69 != 0 {
										v71 = v67
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
										v71 = v67
									}
								}
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								if v73 == int32(0) {
									v86 = v71
									m.G0 = v9 + int32(16)
									return v86
								} else {
									v77 = v71
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									if v80 == int32(0) {
										v86 = v77
										m.G0 = v9 + int32(16)
										return v86
									} else {
										F_wolfSSL_Free(m, v80)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											v86 = v77
											m.G0 = v9 + int32(16)
											return v86
										}
									}
								}
							} else {
								v42 = F_wolfSSL_RSA_LoadDer_ex(m, v37, v31, v30, int32(2))
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return int32(0)
								} else {
									if v42 != int32(1) {
										if l1 == int32(0) {
											v58 = v37
											F_wolfSSL_RSA_free(m, v58)
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												return int32(0)
											} else {
												v63 = int32(0)
												if l1 == int32(0) {
													v71 = v63
												} else {
													v67 = v63
													v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v69 != 0 {
														v71 = v67
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
														v71 = v67
													}
												}
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
												if v73 == int32(0) {
													v86 = v71
													m.G0 = v9 + int32(16)
													return v86
												} else {
													v77 = v71
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if v80 == int32(0) {
														v86 = v77
														m.G0 = v9 + int32(16)
														return v86
													} else {
														F_wolfSSL_Free(m, v80)
														mBase = m.M
														v84 = m.ExcPending
														if v84 != 0 {
															return int32(0)
														} else {
															v86 = v77
															m.G0 = v9 + int32(16)
															return v86
														}
													}
												}
											}
										} else {
											v53 = v37
											v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v53 != v55 {
												v58 = v53
												F_wolfSSL_RSA_free(m, v58)
												mBase = m.M
												v61 = m.ExcPending
												if v61 != 0 {
													return int32(0)
												} else {
													v63 = int32(0)
													if l1 == int32(0) {
														v71 = v63
													} else {
														v67 = v63
														v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														if v69 != 0 {
															v71 = v67
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
															v71 = v67
														}
													}
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
													if v73 == int32(0) {
														v86 = v71
														m.G0 = v9 + int32(16)
														return v86
													} else {
														v77 = v71
														v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if v80 == int32(0) {
															v86 = v77
															m.G0 = v9 + int32(16)
															return v86
														} else {
															F_wolfSSL_Free(m, v80)
															mBase = m.M
															v84 = m.ExcPending
															if v84 != 0 {
																return int32(0)
															} else {
																v86 = v77
																m.G0 = v9 + int32(16)
																return v86
															}
														}
													}
												}
											} else {
												v71 = int32(0)
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
												if v73 == int32(0) {
													v86 = v71
													m.G0 = v9 + int32(16)
													return v86
												} else {
													v77 = v71
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if v80 == int32(0) {
														v86 = v77
														m.G0 = v9 + int32(16)
														return v86
													} else {
														F_wolfSSL_Free(m, v80)
														mBase = m.M
														v84 = m.ExcPending
														if v84 != 0 {
															return int32(0)
														} else {
															v86 = v77
															m.G0 = v9 + int32(16)
															return v86
														}
													}
												}
											}
										}
									} else {
										v63 = v37
										if l1 == int32(0) {
											v71 = v63
										} else {
											v67 = v63
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v69 != 0 {
												v71 = v67
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
												v71 = v67
											}
										}
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
										if v73 == int32(0) {
											v86 = v71
											m.G0 = v9 + int32(16)
											return v86
										} else {
											v77 = v71
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											if v80 == int32(0) {
												v86 = v77
												m.G0 = v9 + int32(16)
												return v86
											} else {
												F_wolfSSL_Free(m, v80)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return int32(0)
												} else {
													v86 = v77
													m.G0 = v9 + int32(16)
													return v86
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v34 = int32(0)
					v37 = F_wolfSSL_RSA_new_ex(m, v34, int32(-2))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							v63 = v34
							if l1 == int32(0) {
								v71 = v63
							} else {
								v67 = v63
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v69 != 0 {
									v71 = v67
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
									v71 = v67
								}
							}
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							if v73 == int32(0) {
								v86 = v71
								m.G0 = v9 + int32(16)
								return v86
							} else {
								v77 = v71
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v80 == int32(0) {
									v86 = v77
									m.G0 = v9 + int32(16)
									return v86
								} else {
									F_wolfSSL_Free(m, v80)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v86 = v77
										m.G0 = v9 + int32(16)
										return v86
									}
								}
							}
						} else {
							v42 = F_wolfSSL_RSA_LoadDer_ex(m, v37, v31, v30, int32(2))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								if v42 != int32(1) {
									if l1 == int32(0) {
										v58 = v37
										F_wolfSSL_RSA_free(m, v58)
										mBase = m.M
										v61 = m.ExcPending
										if v61 != 0 {
											return int32(0)
										} else {
											v63 = int32(0)
											if l1 == int32(0) {
												v71 = v63
											} else {
												v67 = v63
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if v69 != 0 {
													v71 = v67
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
													v71 = v67
												}
											}
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
											if v73 == int32(0) {
												v86 = v71
												m.G0 = v9 + int32(16)
												return v86
											} else {
												v77 = v71
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												if v80 == int32(0) {
													v86 = v77
													m.G0 = v9 + int32(16)
													return v86
												} else {
													F_wolfSSL_Free(m, v80)
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														return int32(0)
													} else {
														v86 = v77
														m.G0 = v9 + int32(16)
														return v86
													}
												}
											}
										}
									} else {
										v53 = v37
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v53 != v55 {
											v58 = v53
											F_wolfSSL_RSA_free(m, v58)
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												return int32(0)
											} else {
												v63 = int32(0)
												if l1 == int32(0) {
													v71 = v63
												} else {
													v67 = v63
													v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if v69 != 0 {
														v71 = v67
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
														v71 = v67
													}
												}
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
												if v73 == int32(0) {
													v86 = v71
													m.G0 = v9 + int32(16)
													return v86
												} else {
													v77 = v71
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if v80 == int32(0) {
														v86 = v77
														m.G0 = v9 + int32(16)
														return v86
													} else {
														F_wolfSSL_Free(m, v80)
														mBase = m.M
														v84 = m.ExcPending
														if v84 != 0 {
															return int32(0)
														} else {
															v86 = v77
															m.G0 = v9 + int32(16)
															return v86
														}
													}
												}
											}
										} else {
											v71 = int32(0)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
											if v73 == int32(0) {
												v86 = v71
												m.G0 = v9 + int32(16)
												return v86
											} else {
												v77 = v71
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												if v80 == int32(0) {
													v86 = v77
													m.G0 = v9 + int32(16)
													return v86
												} else {
													F_wolfSSL_Free(m, v80)
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														return int32(0)
													} else {
														v86 = v77
														m.G0 = v9 + int32(16)
														return v86
													}
												}
											}
										}
									}
								} else {
									v63 = v37
									if l1 == int32(0) {
										v71 = v63
									} else {
										v67 = v63
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if v69 != 0 {
											v71 = v67
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
											v71 = v67
										}
									}
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									if v73 == int32(0) {
										v86 = v71
										m.G0 = v9 + int32(16)
										return v86
									} else {
										v77 = v71
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										if v80 == int32(0) {
											v86 = v77
											m.G0 = v9 + int32(16)
											return v86
										} else {
											F_wolfSSL_Free(m, v80)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												v86 = v77
												m.G0 = v9 + int32(16)
												return v86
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
func F_wolfSSL_d2i_X509_ALGOR(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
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
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v343 int32
	_ = v343
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v4
	if l1 == v4 {
		v429 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v429
L2:
	;
	if l2 == int32(0) {
		v429 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v19 == int32(0) {
		v429 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(96)
	m.G0 = v30
	base.MemoryFill(m, v30, v27, int32(84))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = int32(21)
	v39 = F_GetASN_Items(m, int32(15940256), v30, int32(3), v27, v19, v9+int32(12), l2)
	mBase = m.M
	if v39 == v27 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v39 != 0 {
		v429 = v4
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 4))) = v42
	goto L8
L7:
	;
	goto L8
L8:
	;
	m.G0 = v30 + int32(96)
	goto L5
L9:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v52 = F_OidFromId(m, v48, v47, v9+int32(4))
	mBase = m.M
	if v52 != 0 {
		v175 = v47
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v177 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L32
	} else {
		goto L33
	}
L11:
	;
	v53 = int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v58 = F_OidFromId(m, v54, v53, v9+int32(4))
	mBase = m.M
	if v58 != 0 {
		v175 = v53
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v59 = int32(2)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v64 = F_OidFromId(m, v60, v59, v9+int32(4))
	mBase = m.M
	if v64 != 0 {
		v175 = v59
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v65 = int32(3)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v70 = F_OidFromId(m, v66, v65, v9+int32(4))
	mBase = m.M
	if v70 != 0 {
		v175 = v65
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v71 = int32(4)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v76 = F_OidFromId(m, v72, v71, v9+v71)
	mBase = m.M
	if v76 != 0 {
		v175 = v71
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v77 = int32(5)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v82 = F_OidFromId(m, v78, v77, v9+int32(4))
	mBase = m.M
	if v82 != 0 {
		v175 = v77
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v83 = int32(6)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v88 = F_OidFromId(m, v84, v83, v9+int32(4))
	mBase = m.M
	if v88 != 0 {
		v175 = v83
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v89 = int32(7)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v94 = F_OidFromId(m, v90, v89, v9+int32(4))
	mBase = m.M
	if v94 != 0 {
		v175 = v89
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v95 = int32(8)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v100 = F_OidFromId(m, v96, v95, v9+int32(4))
	mBase = m.M
	if v100 != 0 {
		v175 = v95
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v101 = int32(9)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v106 = F_OidFromId(m, v102, v101, v9+int32(4))
	mBase = m.M
	if v106 != 0 {
		v175 = v101
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v107 = int32(10)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v112 = F_OidFromId(m, v108, v107, v9+int32(4))
	mBase = m.M
	if v112 != 0 {
		v175 = v107
		goto L10
	} else {
		goto L21
	}
L21:
	;
	v113 = int32(11)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v118 = F_OidFromId(m, v114, v113, v9+int32(4))
	mBase = m.M
	if v118 != 0 {
		v175 = v113
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v119 = int32(12)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v124 = F_OidFromId(m, v120, v119, v9+int32(4))
	mBase = m.M
	if v124 != 0 {
		v175 = v119
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v125 = int32(13)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v130 = F_OidFromId(m, v126, v125, v9+int32(4))
	mBase = m.M
	if v130 != 0 {
		v175 = v125
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v131 = int32(14)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v136 = F_OidFromId(m, v132, v131, v9+int32(4))
	mBase = m.M
	if v136 != 0 {
		v175 = v131
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v137 = int32(15)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v142 = F_OidFromId(m, v138, v137, v9+int32(4))
	mBase = m.M
	if v142 != 0 {
		v175 = v137
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v143 = int32(16)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v148 = F_OidFromId(m, v144, v143, v9+int32(4))
	mBase = m.M
	if v148 != 0 {
		v175 = v143
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v149 = int32(17)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v154 = F_OidFromId(m, v150, v149, v9+int32(4))
	mBase = m.M
	if v154 != 0 {
		v175 = v149
		goto L10
	} else {
		goto L28
	}
L28:
	;
	v155 = int32(18)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v160 = F_OidFromId(m, v156, v155, v9+int32(4))
	mBase = m.M
	if v160 != 0 {
		v175 = v155
		goto L10
	} else {
		goto L29
	}
L29:
	;
	v161 = int32(19)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v166 = F_OidFromId(m, v162, v161, v9+int32(4))
	mBase = m.M
	if v166 != 0 {
		v175 = v161
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v167 = int32(20)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v172 = F_OidFromId(m, v168, v167, v9+int32(4))
	mBase = m.M
	if v172 == int32(0) {
		v429 = v4
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v175 = v167
	goto L10
L32:
	;
	return int32(0)
L33:
	;
	if v177 == int32(0) {
		v429 = v4
		goto L1
	} else {
		goto L34
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 8))) = int64(0)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	switch v175 {
	case 0:
		goto L54
	case 1:
		goto L53
	case 2:
		goto L52
	case 3:
		goto L50
	case 4:
		goto L49
	default:
		goto L38
	case 6:
		goto L48
	case 7:
		goto L47
	case 8:
		goto L46
	case 9:
		goto L45
	case 10:
		goto L44
	case 11:
		goto L43
	case 12:
		goto L41
	case 13:
		goto L40
	case 14:
		goto L42
	}
L35:
	;
	v410 = F_wolfSSL_OBJ_nid2obj_ex(m, v408, int32(0))
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L32
	} else {
		goto L216
	}
L36:
	;
	v408 = int32(18)
	goto L35
L37:
	;
	v408 = v404
	goto L35
L38:
	;
	v371 = int32(0)
	goto L205
L39:
	;
	if v185 == int32(826901527) {
		goto L36
	} else {
		goto L200
	}
L40:
	;
	if v185 <= int32(33260063) {
		goto L186
	} else {
		goto L187
	}
L41:
	;
	switch v185 - int32(2142468823) {
	case 0, 12:
		v404 = v185
		goto L37
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L38
	default:
		goto L184
	}
L42:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v185-int32(1)) {
		goto L38
	} else {
		goto L183
	}
L43:
	;
	v343 = int32(2092332078)
	if v185 != v343 {
		goto L38
	} else {
		goto L182
	}
L44:
	;
	if v185 <= int32(117571885) {
		goto L171
	} else {
		goto L172
	}
L45:
	;
	if v185 != int32(17367342) {
		goto L38
	} else {
		goto L170
	}
L46:
	;
	if v185 != int32(14622122) {
		goto L38
	} else {
		goto L169
	}
L47:
	;
	if v185 == int32(70320430) {
		goto L165
	} else {
		goto L166
	}
L48:
	;
	if v185 <= int32(2145394089) {
		goto L131
	} else {
		goto L132
	}
L49:
	;
	if v185 <= int32(2142468843) {
		goto L125
	} else {
		goto L126
	}
L50:
	;
	if v185 <= int32(2131000839) {
		goto L106
	} else {
		goto L107
	}
L51:
	;
	v408 = int32(912)
	goto L35
L52:
	;
	switch v185 - int32(2025223203) {
	case 0:
		v404 = int32(16)
		goto L37
	case 1, 2, 3, 4:
		goto L38
	case 5:
		goto L51
	default:
		goto L39
	}
L53:
	;
	if v185 <= int32(1296794134) {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	switch v185 - int32(2092137208) {
	case 0:
		goto L56
	case 1:
		goto L55
	case 2, 4, 5:
		goto L38
	case 3:
		goto L57
	case 6:
		goto L58
	default:
		goto L59
	}
L55:
	;
	v408 = int32(674)
	goto L35
L56:
	;
	v408 = int32(673)
	goto L35
L57:
	;
	v408 = int32(672)
	goto L35
L58:
	;
	v408 = int32(675)
	goto L35
L59:
	;
	if v185 == int32(55217117) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v408 = int32(40)
	goto L35
L61:
	;
	goto L62
L62:
	;
	if v185 != int32(2097410353) {
		goto L38
	} else {
		goto L63
	}
L63:
	;
	v408 = int32(64)
	goto L35
L64:
	;
	v408 = int32(796)
	goto L35
L65:
	;
	v408 = int32(795)
	goto L35
L66:
	;
	v408 = int32(416)
	goto L35
L67:
	;
	if v185 == int32(826901015) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	switch v185 - int32(2025223200) {
	case 0:
		v404 = int32(9)
		goto L37
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L38
	case 6:
		goto L78
	case 7:
		goto L77
	case 8:
		goto L51
	case 9:
		goto L75
	case 12:
		goto L76
	case 14:
		goto L74
	case 15:
		goto L73
	default:
		goto L79
	}
L70:
	;
	if v185 == int32(1246462487) {
		goto L64
	} else {
		goto L71
	}
L71:
	;
	if v185 != int32(1280016919) {
		goto L38
	} else {
		goto L72
	}
L72:
	;
	v408 = int32(794)
	goto L35
L73:
	;
	v408 = int32(670)
	goto L35
L74:
	;
	v408 = int32(669)
	goto L35
L75:
	;
	v408 = int32(668)
	goto L35
L76:
	;
	v408 = int32(671)
	goto L35
L77:
	;
	v408 = int32(65)
	goto L35
L78:
	;
	v408 = int32(99)
	goto L35
L79:
	;
	if v185 == int32(1296794135) {
		goto L65
	} else {
		goto L80
	}
L80:
	;
	if v185 != int32(1330348567) {
		goto L38
	} else {
		goto L81
	}
L81:
	;
	v408 = int32(793)
	goto L35
L82:
	;
	v408 = int32(933)
	goto L35
L83:
	;
	v408 = int32(931)
	goto L35
L84:
	;
	v408 = int32(929)
	goto L35
L85:
	;
	v408 = int32(927)
	goto L35
L86:
	;
	v408 = int32(925)
	goto L35
L87:
	;
	v408 = int32(923)
	goto L35
L88:
	;
	v408 = int32(921)
	goto L35
L89:
	;
	v408 = int32(714)
	goto L35
L90:
	;
	v408 = int32(712)
	goto L35
L91:
	;
	v408 = int32(711)
	goto L35
L92:
	;
	v408 = int32(708)
	goto L35
L93:
	;
	v408 = int32(716)
	goto L35
L94:
	;
	v408 = int32(715)
	goto L35
L95:
	;
	v408 = int32(713)
	goto L35
L96:
	;
	v408 = int32(710)
	goto L35
L97:
	;
	v408 = int32(709)
	goto L35
L98:
	;
	v408 = int32(707)
	goto L35
L99:
	;
	v408 = int32(706)
	goto L35
L100:
	;
	v408 = int32(705)
	goto L35
L101:
	;
	v408 = int32(704)
	goto L35
L102:
	;
	v408 = int32(418)
	goto L35
L103:
	;
	v408 = int32(413)
	goto L35
L104:
	;
	v408 = int32(412)
	goto L35
L105:
	;
	v408 = int32(411)
	goto L35
L106:
	;
	if v185 <= int32(1296663830) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	switch v185 - int32(2131000840) {
	case 0:
		goto L93
	case 1:
		goto L94
	case 2:
		goto L95
	case 3:
		goto L90
	default:
		goto L38
	case 25:
		goto L89
	case 26:
		goto L92
	case 27:
		goto L97
	case 36:
		goto L100
	case 37:
		goto L101
	case 44:
		goto L91
	case 45:
		goto L96
	case 46:
		goto L98
	case 47:
		goto L99
	}
L109:
	;
	if v185 <= int32(1246332182) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	switch v185 - int32(2113786833) {
	case 0:
		goto L85
	case 1, 3, 5, 7, 8, 9, 11, 13:
		goto L38
	case 2:
		goto L86
	case 4:
		goto L87
	case 6:
		goto L88
	case 10:
		goto L82
	case 12:
		goto L83
	case 14:
		goto L84
	default:
		goto L120
	}
L112:
	;
	if v185 == int32(1212777751) {
		goto L102
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	if v185 == int32(1246332183) {
		goto L104
	} else {
		goto L117
	}
L115:
	;
	if v185 != int32(1229554967) {
		goto L38
	} else {
		goto L116
	}
L116:
	;
	v408 = int32(415)
	goto L35
L117:
	;
	if v185 == int32(1263109399) {
		goto L103
	} else {
		goto L118
	}
L118:
	;
	if v185 != int32(1279886615) {
		goto L38
	} else {
		goto L119
	}
L119:
	;
	v408 = int32(410)
	goto L35
L120:
	;
	if v185 == int32(1296663831) {
		goto L105
	} else {
		goto L121
	}
L121:
	;
	if v185 != int32(1330218263) {
		goto L38
	} else {
		goto L122
	}
L122:
	;
	v408 = int32(409)
	goto L35
L123:
	;
	v408 = int32(67)
	goto L35
L124:
	;
	v408 = int32(66)
	goto L35
L125:
	;
	if v185 == int32(21728221) {
		goto L123
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	switch v185 - int32(2142468844) {
	case 0, 12:
		v404 = v185
		goto L37
	default:
		goto L38
	}
L128:
	;
	if v185 == int32(2097410348) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	if v185 != int32(2142468816) {
		goto L38
	} else {
		goto L130
	}
L130:
	;
	v408 = v185
	goto L35
L131:
	;
	if v185 <= int32(2145000873) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	if v185 <= int32(2146311593) {
		goto L148
	} else {
		goto L149
	}
L134:
	;
	if v185 == int32(67109166) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	if v185 == int32(2145000874) {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	v408 = v185
	goto L35
L138:
	;
	goto L139
L139:
	;
	if v185 != int32(2143886762) {
		goto L38
	} else {
		goto L140
	}
L140:
	;
	v408 = v185
	goto L35
L141:
	;
	v408 = v185
	goto L35
L142:
	;
	goto L143
L143:
	;
	if v185 == int32(2145131946) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v408 = v185
	goto L35
L145:
	;
	goto L146
L146:
	;
	if v185 != int32(2145328554) {
		goto L38
	} else {
		goto L147
	}
L147:
	;
	v408 = v185
	goto L35
L148:
	;
	if v185 == int32(2145394090) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	if v185 == int32(2146311594) {
		goto L158
	} else {
		goto L159
	}
L151:
	;
	v408 = v185
	goto L35
L152:
	;
	goto L153
L153:
	;
	if v185 == int32(2145459626) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v408 = v185
	goto L35
L155:
	;
	goto L156
L156:
	;
	if v185 != int32(2146180522) {
		goto L38
	} else {
		goto L157
	}
L157:
	;
	v408 = v185
	goto L35
L158:
	;
	v408 = v185
	goto L35
L159:
	;
	goto L160
L160:
	;
	if v185 == int32(2146442666) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v408 = v185
	goto L35
L162:
	;
	goto L163
L163:
	;
	if v185 != int32(2146508202) {
		goto L38
	} else {
		goto L164
	}
L164:
	;
	v408 = v185
	goto L35
L165:
	;
	v408 = int32(178)
	goto L35
L166:
	;
	goto L167
L167:
	;
	if v185 != int32(120652078) {
		goto L38
	} else {
		goto L168
	}
L168:
	;
	v408 = int32(179)
	goto L35
L169:
	;
	v408 = int32(75)
	goto L35
L170:
	;
	v408 = int32(73)
	goto L35
L171:
	;
	if v185 == int32(14294442) {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L173
L173:
	;
	if v185 == int32(201457966) {
		goto L178
	} else {
		goto L179
	}
L174:
	;
	v408 = int32(76)
	goto L35
L175:
	;
	goto L176
L176:
	;
	if v185 != int32(67240238) {
		goto L38
	} else {
		goto L177
	}
L177:
	;
	v408 = v185
	goto L35
L178:
	;
	v408 = v185
	goto L35
L179:
	;
	goto L180
L180:
	;
	if v185 != int32(117571886) {
		goto L38
	} else {
		goto L181
	}
L181:
	;
	v408 = v185
	goto L35
L182:
	;
	v404 = v343
	goto L37
L183:
	;
	v408 = v185
	goto L35
L184:
	;
	if v185 != int32(2142468863) {
		goto L38
	} else {
		goto L185
	}
L185:
	;
	v408 = v185
	goto L35
L186:
	;
	if v185 == int32(33259552) {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	goto L188
L188:
	;
	if v185 == int32(33260064) {
		goto L193
	} else {
		goto L194
	}
L189:
	;
	v408 = v185
	goto L35
L190:
	;
	goto L191
L191:
	;
	if v185 != int32(33259808) {
		goto L38
	} else {
		goto L192
	}
L192:
	;
	v408 = v185
	goto L35
L193:
	;
	v408 = v185
	goto L35
L194:
	;
	goto L195
L195:
	;
	if v185 == int32(33260320) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v408 = v185
	goto L35
L197:
	;
	goto L198
L198:
	;
	if v185 != int32(1875195472) {
		goto L38
	} else {
		goto L199
	}
L199:
	;
	v408 = v185
	goto L35
L200:
	;
	goto L38
L201:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
	v404 = v402
	goto L37
L202:
	;
	v401 = v371 + int32(18527236)
	goto L201
L203:
	;
	v401 = v371 + int32(18527256)
	goto L201
L204:
	;
	v401 = v371 + int32(18527276)
	goto L201
L205:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(18527220))), 0, 4)))
	if v185 != v374 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v401 = v371 + int32(18527216)
	goto L201
L207:
	;
	if v371 == int32(2160) {
		goto L210
	} else {
		goto L211
	}
L208:
	;
	goto L209
L209:
	;
	goto L206
L210:
	;
	v408 = int32(-1)
	goto L35
L211:
	;
	goto L212
L212:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(18527240))), 0, 4)))
	if v381 == v185 {
		goto L202
	} else {
		goto L213
	}
L213:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(18527260))), 0, 4)))
	if v385 == v185 {
		goto L203
	} else {
		goto L214
	}
L214:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+int32(18527280))), 0, 4)))
	if v389 == v185 {
		goto L204
	} else {
		goto L215
	}
L215:
	;
	v371 = v371 + int32(80)
	goto L205
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v410
	if v410 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	F_wolfSSL_X509_ALGOR_free(m, v177)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L32
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v417 + v418
	if l0 != 0 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v429 = v4
	goto L1
L221:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v421 != 0 {
		goto L224
	} else {
		goto L225
	}
L222:
	;
	goto L223
L223:
	;
	v429 = v177
	goto L1
L224:
	;
	F_wolfSSL_X509_ALGOR_free(m, v421)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L32
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v177
	goto L223
L227:
	;
	goto L226
}
func F_wolfSSL_d2i_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	v4 = int32(0)
	if l1 == v4 {
		return v4
	} else {
		v9 = F_wolfSSL_Malloc(m, int32(44))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return v4
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = int64(0)
				v27 = F_wc_InitMutex(m, v9+int32(12))
				mBase = m.M
				if v27 != 0 {
					v31 = int32(-106)
				} else {
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v28
					v31 = v28
				}
				if v31 < int32(0) {
					F_FreeCRL(m, v9, int32(1))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						return v4
					}
				} else {
					v36 = F_BufferLoadCRL(m, v9, l1, l2, int32(2), int32(0))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if l0 == int32(0) {
							if v36 != int32(1) {
								F_FreeCRL(m, v9, int32(1))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									return v4
								}
							} else {
								return v9
							}
						} else {
							if v36 != int32(1) {
								if v36 != int32(1) {
									F_FreeCRL(m, v9, int32(1))
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										return v4
									}
								} else {
									return v9
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
								return v9
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_d2i_X509_CRL_bio(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	v3 = int32(0)
	if l0 == v3 {
		v67 = v3
		return v67
	} else {
		v8 = F_wolfSSL_BIO_get_len(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 <= int32(0) {
				v67 = v3
				return v67
			} else {
				v14 = F_wolfSSL_Malloc(m, v8)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v14 == int32(0) {
						v67 = v3
						return v67
					} else {
						v18 = F_wolfSSL_BIO_read(m, l0, v14, v8)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return int32(0)
						} else {
							if v18 != v8 {
								v62 = v3
								F_wolfSSL_Free(m, v14)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v67 = v62
									return v67
								}
							} else {
								v22 = F_wolfSSL_Malloc(m, int32(44))
								mBase = m.M
								v23 = m.ExcPending
								if v23 != 0 {
									return int32(0)
								} else {
									if v22 == int32(0) {
										v62 = v3
										F_wolfSSL_Free(m, v14)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											v67 = v62
											return v67
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 8))) = int64(0)
										v38 = F_wc_InitMutex(m, v22+int32(12))
										mBase = m.M
										if v38 != 0 {
											v42 = int32(-106)
										} else {
											v39 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v39
											v42 = v39
										}
										if v42 < int32(0) {
											F_FreeCRL(m, v22, int32(1))
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												return int32(0)
											} else {
												v62 = v3
												F_wolfSSL_Free(m, v14)
												mBase = m.M
												v64 = m.ExcPending
												if v64 != 0 {
													return int32(0)
												} else {
													v67 = v62
													return v67
												}
											}
										} else {
											v47 = F_BufferLoadCRL(m, v22, v14, v8, int32(2), int32(0))
											mBase = m.M
											v48 = m.ExcPending
											if v48 != 0 {
												return int32(0)
											} else {
												if l1 == int32(0) {
													if v47 != int32(1) {
														F_FreeCRL(m, v22, int32(1))
														mBase = m.M
														v59 = m.ExcPending
														if v59 != 0 {
															return int32(0)
														} else {
															v62 = v3
															F_wolfSSL_Free(m, v14)
															mBase = m.M
															v64 = m.ExcPending
															if v64 != 0 {
																return int32(0)
															} else {
																v67 = v62
																return v67
															}
														}
													} else {
														v62 = v22
														F_wolfSSL_Free(m, v14)
														mBase = m.M
														v64 = m.ExcPending
														if v64 != 0 {
															return int32(0)
														} else {
															v67 = v62
															return v67
														}
													}
												} else {
													if v47 != int32(1) {
														if v47 != int32(1) {
															F_FreeCRL(m, v22, int32(1))
															mBase = m.M
															v59 = m.ExcPending
															if v59 != 0 {
																return int32(0)
															} else {
																v62 = v3
																F_wolfSSL_Free(m, v14)
																mBase = m.M
																v64 = m.ExcPending
																if v64 != 0 {
																	return int32(0)
																} else {
																	v67 = v62
																	return v67
																}
															}
														} else {
															v62 = v22
															F_wolfSSL_Free(m, v14)
															mBase = m.M
															v64 = m.ExcPending
															if v64 != 0 {
																return int32(0)
															} else {
																v67 = v62
																return v67
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v22
														v62 = v22
														F_wolfSSL_Free(m, v14)
														mBase = m.M
														v64 = m.ExcPending
														if v64 != 0 {
															return int32(0)
														} else {
															v67 = v62
															return v67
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
func F_wolfSSL_d2i_X509_CRL_fp(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wolfSSL_d2i_X509_fp_ex(m, l0, l1, int32(5))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
