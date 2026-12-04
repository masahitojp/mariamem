package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_GROUP_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	v2 = int32(0)
	if l0 == v2 {
		v80 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v80
L2:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v8 == int32(0) {
		v80 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = int64(0)
	v22 = v6 - int32(1)
	if base.Ui32(v22) <= base.Ui32(int32(26)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v80 = v8
	goto L1
L7:
	;
	goto L6
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18537440, 0, 4)))
	if v41 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(-1)
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(1))%32)+int32(15930360))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v31
	v39 = v6
	goto L8
L10:
	;
	goto L11
L11:
	;
	v33 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v6
	v36 = F_NIDToEccEnum(m, v6)
	mBase = m.M
	if v36 == v33 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v39 = v36
	goto L8
L13:
	;
	v47 = int32(44)
	v48 = int32(0)
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18537400))), 0, 4)))
	if v39 == v53 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L7
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v48
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18537440))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v58
	goto L6
L17:
	;
	goto L18
L18:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18537448))), 0, 4)))
	if v68 != 0 {
		v47 = v47 + int32(52)
		v48 = v48 + int32(1)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
}
func F_wolfSSL_EC_KEY_get_conv_form(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		return v6
	}
}
func F_wolfSSL_EC_METHOD_get_field_type(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(406)
	} else {
		v4 = int32(0)
	}
	return v4
}
func F_wolfSSL_EC_POINT_clear_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	if l0 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v4 != 0 {
			if v4 != 0 {
				F_sp_forcezero(m, v4)
				mBase = m.M
				F_sp_forcezero(m, v4+int32(2060))
				mBase = m.M
				F_sp_forcezero(m, v4+int32(4120))
				mBase = m.M
			} else {
			}
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			F_wc_ecc_del_point(m, v12)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v17 != 0 {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
					if v18 == int32(0) {
					} else {
						if v18 != 0 {
							v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
							v26 = v24 << (uint(int32(2)) % 32)
							v27 = base.AtomicFence(m)
							v29 = v18 + int32(8)
							if v29&int32(3) == int32(0) {
								v72 = v26
								v73 = v29
								if base.Ui32(int32(4)) <= base.Ui32(v72) {
									v77 = v72 & int32(-4)
									if v77 != 0 {
										base.MemoryFill(m, v73, int32(0), v77)
									} else {
									}
									v83 = v72 & int32(3)
									v84 = v73 + v77
								} else {
									v83 = v72
									v84 = v73
								}
								if v83 == int32(0) {
								} else {
									if v83 == int32(0) {
									} else {
										base.MemoryFill(m, v84, int32(0), v83)
									}
								}
								v92 = base.AtomicFence(m)
							} else {
								if v24 == int32(0) {
								} else {
									v36 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 1))) = uint8(v36)
									v39 = v18 + int32(9)
									if v39&int32(3) == v36 {
										v72 = v26 - int32(1)
										v73 = v39
									} else {
										v46 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9, 1))) = uint8(v46)
										v49 = v18 + int32(10)
										if v49&int32(3) == v46 {
											v72 = v26 - int32(2)
											v73 = v49
										} else {
											v56 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10, 1))) = uint8(v56)
											v59 = v18 + int32(11)
											if v59&int32(3) == v56 {
												v72 = v26 - int32(3)
												v73 = v59
											} else {
												v66 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 11, 1))) = uint8(v66)
												v72 = v26 - int32(4)
												v73 = v18 + int32(12)
											}
										}
									}
									if base.Ui32(int32(4)) <= base.Ui32(v72) {
										v77 = v72 & int32(-4)
										if v77 != 0 {
											base.MemoryFill(m, v73, int32(0), v77)
										} else {
										}
										v83 = v72 & int32(3)
										v84 = v73 + v77
									} else {
										v83 = v72
										v84 = v73
									}
									if v83 == int32(0) {
									} else {
										if v83 == int32(0) {
										} else {
											base.MemoryFill(m, v84, int32(0), v83)
										}
									}
									v92 = base.AtomicFence(m)
								}
							}
							v96 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v96)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v96
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v96)
						} else {
						}
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
					}
					F_wolfSSL_Free(m, v17)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v111 != 0 {
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
							if v112 == int32(0) {
							} else {
								if v112 != 0 {
									v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))))
									v120 = v118 << (uint(int32(2)) % 32)
									v121 = base.AtomicFence(m)
									v123 = v112 + int32(8)
									if v123&int32(3) == int32(0) {
										v166 = v120
										v167 = v123
										if base.Ui32(int32(4)) <= base.Ui32(v166) {
											v171 = v166 & int32(-4)
											if v171 != 0 {
												base.MemoryFill(m, v167, int32(0), v171)
											} else {
											}
											v177 = v166 & int32(3)
											v178 = v167 + v171
										} else {
											v177 = v166
											v178 = v167
										}
										if v177 == int32(0) {
										} else {
											if v177 == int32(0) {
											} else {
												base.MemoryFill(m, v178, int32(0), v177)
											}
										}
										v186 = base.AtomicFence(m)
									} else {
										if v118 == int32(0) {
										} else {
											v130 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 1))) = uint8(v130)
											v133 = v112 + int32(9)
											if v133&int32(3) == v130 {
												v166 = v120 - int32(1)
												v167 = v133
											} else {
												v140 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 9, 1))) = uint8(v140)
												v143 = v112 + int32(10)
												if v143&int32(3) == v140 {
													v166 = v120 - int32(2)
													v167 = v143
												} else {
													v150 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 10, 1))) = uint8(v150)
													v153 = v112 + int32(11)
													if v153&int32(3) == v150 {
														v166 = v120 - int32(3)
														v167 = v153
													} else {
														v160 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 11, 1))) = uint8(v160)
														v166 = v120 - int32(4)
														v167 = v112 + int32(12)
													}
												}
											}
											if base.Ui32(int32(4)) <= base.Ui32(v166) {
												v171 = v166 & int32(-4)
												if v171 != 0 {
													base.MemoryFill(m, v167, int32(0), v171)
												} else {
												}
												v177 = v166 & int32(3)
												v178 = v167 + v171
											} else {
												v177 = v166
												v178 = v167
											}
											if v177 == int32(0) {
											} else {
												if v177 == int32(0) {
												} else {
													base.MemoryFill(m, v178, int32(0), v177)
												}
											}
											v186 = base.AtomicFence(m)
										}
									}
									v190 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v190)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v190
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))) = uint8(v190)
								} else {
								}
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
							}
							F_wolfSSL_Free(m, v111)
							mBase = m.M
							v203 = m.ExcPending
							if v203 != 0 {
								return
							} else {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v205 != 0 {
									v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
									if v206 == int32(0) {
									} else {
										if v206 != 0 {
											v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
											v214 = v212 << (uint(int32(2)) % 32)
											v215 = base.AtomicFence(m)
											v217 = v206 + int32(8)
											if v217&int32(3) == int32(0) {
												v260 = v214
												v261 = v217
												if base.Ui32(int32(4)) <= base.Ui32(v260) {
													v265 = v260 & int32(-4)
													if v265 != 0 {
														base.MemoryFill(m, v261, int32(0), v265)
													} else {
													}
													v271 = v260 & int32(3)
													v272 = v261 + v265
												} else {
													v271 = v260
													v272 = v261
												}
												if v271 == int32(0) {
												} else {
													if v271 == int32(0) {
													} else {
														base.MemoryFill(m, v272, int32(0), v271)
													}
												}
												v280 = base.AtomicFence(m)
											} else {
												if v212 == int32(0) {
												} else {
													v224 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
													v227 = v206 + int32(9)
													if v227&int32(3) == v224 {
														v260 = v214 - int32(1)
														v261 = v227
													} else {
														v234 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
														v237 = v206 + int32(10)
														if v237&int32(3) == v234 {
															v260 = v214 - int32(2)
															v261 = v237
														} else {
															v244 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
															v247 = v206 + int32(11)
															if v247&int32(3) == v244 {
																v260 = v214 - int32(3)
																v261 = v247
															} else {
																v254 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
																v260 = v214 - int32(4)
																v261 = v206 + int32(12)
															}
														}
													}
													if base.Ui32(int32(4)) <= base.Ui32(v260) {
														v265 = v260 & int32(-4)
														if v265 != 0 {
															base.MemoryFill(m, v261, int32(0), v265)
														} else {
														}
														v271 = v260 & int32(3)
														v272 = v261 + v265
													} else {
														v271 = v260
														v272 = v261
													}
													if v271 == int32(0) {
													} else {
														if v271 == int32(0) {
														} else {
															base.MemoryFill(m, v272, int32(0), v271)
														}
													}
													v280 = base.AtomicFence(m)
												}
											}
											v284 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
										} else {
										}
										v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
									}
									F_wolfSSL_Free(m, v205)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
										return
									} else {
										v299 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
										F_wolfSSL_Free(m, l0)
										mBase = m.M
										v306 = m.ExcPending
										if v306 != 0 {
											return
										} else {
											return
										}
									}
								} else {
									v299 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v306 = m.ExcPending
									if v306 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v205 != 0 {
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								if v206 == int32(0) {
								} else {
									if v206 != 0 {
										v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
										v214 = v212 << (uint(int32(2)) % 32)
										v215 = base.AtomicFence(m)
										v217 = v206 + int32(8)
										if v217&int32(3) == int32(0) {
											v260 = v214
											v261 = v217
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										} else {
											if v212 == int32(0) {
											} else {
												v224 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
												v227 = v206 + int32(9)
												if v227&int32(3) == v224 {
													v260 = v214 - int32(1)
													v261 = v227
												} else {
													v234 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
													v237 = v206 + int32(10)
													if v237&int32(3) == v234 {
														v260 = v214 - int32(2)
														v261 = v237
													} else {
														v244 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
														v247 = v206 + int32(11)
														if v247&int32(3) == v244 {
															v260 = v214 - int32(3)
															v261 = v247
														} else {
															v254 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
															v260 = v214 - int32(4)
															v261 = v206 + int32(12)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v260) {
													v265 = v260 & int32(-4)
													if v265 != 0 {
														base.MemoryFill(m, v261, int32(0), v265)
													} else {
													}
													v271 = v260 & int32(3)
													v272 = v261 + v265
												} else {
													v271 = v260
													v272 = v261
												}
												if v271 == int32(0) {
												} else {
													if v271 == int32(0) {
													} else {
														base.MemoryFill(m, v272, int32(0), v271)
													}
												}
												v280 = base.AtomicFence(m)
											}
										}
										v284 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
									} else {
									}
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								}
								F_wolfSSL_Free(m, v205)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return
								} else {
									v299 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v306 = m.ExcPending
									if v306 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				} else {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v111 != 0 {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
						if v112 == int32(0) {
						} else {
							if v112 != 0 {
								v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))))
								v120 = v118 << (uint(int32(2)) % 32)
								v121 = base.AtomicFence(m)
								v123 = v112 + int32(8)
								if v123&int32(3) == int32(0) {
									v166 = v120
									v167 = v123
									if base.Ui32(int32(4)) <= base.Ui32(v166) {
										v171 = v166 & int32(-4)
										if v171 != 0 {
											base.MemoryFill(m, v167, int32(0), v171)
										} else {
										}
										v177 = v166 & int32(3)
										v178 = v167 + v171
									} else {
										v177 = v166
										v178 = v167
									}
									if v177 == int32(0) {
									} else {
										if v177 == int32(0) {
										} else {
											base.MemoryFill(m, v178, int32(0), v177)
										}
									}
									v186 = base.AtomicFence(m)
								} else {
									if v118 == int32(0) {
									} else {
										v130 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 1))) = uint8(v130)
										v133 = v112 + int32(9)
										if v133&int32(3) == v130 {
											v166 = v120 - int32(1)
											v167 = v133
										} else {
											v140 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 9, 1))) = uint8(v140)
											v143 = v112 + int32(10)
											if v143&int32(3) == v140 {
												v166 = v120 - int32(2)
												v167 = v143
											} else {
												v150 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 10, 1))) = uint8(v150)
												v153 = v112 + int32(11)
												if v153&int32(3) == v150 {
													v166 = v120 - int32(3)
													v167 = v153
												} else {
													v160 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 11, 1))) = uint8(v160)
													v166 = v120 - int32(4)
													v167 = v112 + int32(12)
												}
											}
										}
										if base.Ui32(int32(4)) <= base.Ui32(v166) {
											v171 = v166 & int32(-4)
											if v171 != 0 {
												base.MemoryFill(m, v167, int32(0), v171)
											} else {
											}
											v177 = v166 & int32(3)
											v178 = v167 + v171
										} else {
											v177 = v166
											v178 = v167
										}
										if v177 == int32(0) {
										} else {
											if v177 == int32(0) {
											} else {
												base.MemoryFill(m, v178, int32(0), v177)
											}
										}
										v186 = base.AtomicFence(m)
									}
								}
								v190 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v190)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v190
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))) = uint8(v190)
							} else {
							}
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
						}
						F_wolfSSL_Free(m, v111)
						mBase = m.M
						v203 = m.ExcPending
						if v203 != 0 {
							return
						} else {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v205 != 0 {
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								if v206 == int32(0) {
								} else {
									if v206 != 0 {
										v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
										v214 = v212 << (uint(int32(2)) % 32)
										v215 = base.AtomicFence(m)
										v217 = v206 + int32(8)
										if v217&int32(3) == int32(0) {
											v260 = v214
											v261 = v217
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										} else {
											if v212 == int32(0) {
											} else {
												v224 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
												v227 = v206 + int32(9)
												if v227&int32(3) == v224 {
													v260 = v214 - int32(1)
													v261 = v227
												} else {
													v234 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
													v237 = v206 + int32(10)
													if v237&int32(3) == v234 {
														v260 = v214 - int32(2)
														v261 = v237
													} else {
														v244 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
														v247 = v206 + int32(11)
														if v247&int32(3) == v244 {
															v260 = v214 - int32(3)
															v261 = v247
														} else {
															v254 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
															v260 = v214 - int32(4)
															v261 = v206 + int32(12)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v260) {
													v265 = v260 & int32(-4)
													if v265 != 0 {
														base.MemoryFill(m, v261, int32(0), v265)
													} else {
													}
													v271 = v260 & int32(3)
													v272 = v261 + v265
												} else {
													v271 = v260
													v272 = v261
												}
												if v271 == int32(0) {
												} else {
													if v271 == int32(0) {
													} else {
														base.MemoryFill(m, v272, int32(0), v271)
													}
												}
												v280 = base.AtomicFence(m)
											}
										}
										v284 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
									} else {
									}
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								}
								F_wolfSSL_Free(m, v205)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return
								} else {
									v299 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v306 = m.ExcPending
									if v306 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v205 != 0 {
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							if v206 == int32(0) {
							} else {
								if v206 != 0 {
									v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
									v214 = v212 << (uint(int32(2)) % 32)
									v215 = base.AtomicFence(m)
									v217 = v206 + int32(8)
									if v217&int32(3) == int32(0) {
										v260 = v214
										v261 = v217
										if base.Ui32(int32(4)) <= base.Ui32(v260) {
											v265 = v260 & int32(-4)
											if v265 != 0 {
												base.MemoryFill(m, v261, int32(0), v265)
											} else {
											}
											v271 = v260 & int32(3)
											v272 = v261 + v265
										} else {
											v271 = v260
											v272 = v261
										}
										if v271 == int32(0) {
										} else {
											if v271 == int32(0) {
											} else {
												base.MemoryFill(m, v272, int32(0), v271)
											}
										}
										v280 = base.AtomicFence(m)
									} else {
										if v212 == int32(0) {
										} else {
											v224 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
											v227 = v206 + int32(9)
											if v227&int32(3) == v224 {
												v260 = v214 - int32(1)
												v261 = v227
											} else {
												v234 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
												v237 = v206 + int32(10)
												if v237&int32(3) == v234 {
													v260 = v214 - int32(2)
													v261 = v237
												} else {
													v244 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
													v247 = v206 + int32(11)
													if v247&int32(3) == v244 {
														v260 = v214 - int32(3)
														v261 = v247
													} else {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
														v260 = v214 - int32(4)
														v261 = v206 + int32(12)
													}
												}
											}
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										}
									}
									v284 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
								} else {
								}
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							}
							F_wolfSSL_Free(m, v205)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
								return
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v299 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v306 = m.ExcPending
							if v306 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				if v18 == int32(0) {
				} else {
					if v18 != 0 {
						v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 2))))
						v26 = v24 << (uint(int32(2)) % 32)
						v27 = base.AtomicFence(m)
						v29 = v18 + int32(8)
						if v29&int32(3) == int32(0) {
							v72 = v26
							v73 = v29
							if base.Ui32(int32(4)) <= base.Ui32(v72) {
								v77 = v72 & int32(-4)
								if v77 != 0 {
									base.MemoryFill(m, v73, int32(0), v77)
								} else {
								}
								v83 = v72 & int32(3)
								v84 = v73 + v77
							} else {
								v83 = v72
								v84 = v73
							}
							if v83 == int32(0) {
							} else {
								if v83 == int32(0) {
								} else {
									base.MemoryFill(m, v84, int32(0), v83)
								}
							}
							v92 = base.AtomicFence(m)
						} else {
							if v24 == int32(0) {
							} else {
								v36 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 1))) = uint8(v36)
								v39 = v18 + int32(9)
								if v39&int32(3) == v36 {
									v72 = v26 - int32(1)
									v73 = v39
								} else {
									v46 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9, 1))) = uint8(v46)
									v49 = v18 + int32(10)
									if v49&int32(3) == v46 {
										v72 = v26 - int32(2)
										v73 = v49
									} else {
										v56 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 10, 1))) = uint8(v56)
										v59 = v18 + int32(11)
										if v59&int32(3) == v56 {
											v72 = v26 - int32(3)
											v73 = v59
										} else {
											v66 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 11, 1))) = uint8(v66)
											v72 = v26 - int32(4)
											v73 = v18 + int32(12)
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v72) {
									v77 = v72 & int32(-4)
									if v77 != 0 {
										base.MemoryFill(m, v73, int32(0), v77)
									} else {
									}
									v83 = v72 & int32(3)
									v84 = v73 + v77
								} else {
									v83 = v72
									v84 = v73
								}
								if v83 == int32(0) {
								} else {
									if v83 == int32(0) {
									} else {
										base.MemoryFill(m, v84, int32(0), v83)
									}
								}
								v92 = base.AtomicFence(m)
							}
						}
						v96 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 2))) = uint16(v96)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v96
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 1))) = uint8(v96)
					} else {
					}
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				}
				F_wolfSSL_Free(m, v17)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return
				} else {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v111 != 0 {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
						if v112 == int32(0) {
						} else {
							if v112 != 0 {
								v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))))
								v120 = v118 << (uint(int32(2)) % 32)
								v121 = base.AtomicFence(m)
								v123 = v112 + int32(8)
								if v123&int32(3) == int32(0) {
									v166 = v120
									v167 = v123
									if base.Ui32(int32(4)) <= base.Ui32(v166) {
										v171 = v166 & int32(-4)
										if v171 != 0 {
											base.MemoryFill(m, v167, int32(0), v171)
										} else {
										}
										v177 = v166 & int32(3)
										v178 = v167 + v171
									} else {
										v177 = v166
										v178 = v167
									}
									if v177 == int32(0) {
									} else {
										if v177 == int32(0) {
										} else {
											base.MemoryFill(m, v178, int32(0), v177)
										}
									}
									v186 = base.AtomicFence(m)
								} else {
									if v118 == int32(0) {
									} else {
										v130 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 1))) = uint8(v130)
										v133 = v112 + int32(9)
										if v133&int32(3) == v130 {
											v166 = v120 - int32(1)
											v167 = v133
										} else {
											v140 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 9, 1))) = uint8(v140)
											v143 = v112 + int32(10)
											if v143&int32(3) == v140 {
												v166 = v120 - int32(2)
												v167 = v143
											} else {
												v150 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 10, 1))) = uint8(v150)
												v153 = v112 + int32(11)
												if v153&int32(3) == v150 {
													v166 = v120 - int32(3)
													v167 = v153
												} else {
													v160 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 11, 1))) = uint8(v160)
													v166 = v120 - int32(4)
													v167 = v112 + int32(12)
												}
											}
										}
										if base.Ui32(int32(4)) <= base.Ui32(v166) {
											v171 = v166 & int32(-4)
											if v171 != 0 {
												base.MemoryFill(m, v167, int32(0), v171)
											} else {
											}
											v177 = v166 & int32(3)
											v178 = v167 + v171
										} else {
											v177 = v166
											v178 = v167
										}
										if v177 == int32(0) {
										} else {
											if v177 == int32(0) {
											} else {
												base.MemoryFill(m, v178, int32(0), v177)
											}
										}
										v186 = base.AtomicFence(m)
									}
								}
								v190 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v190)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v190
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))) = uint8(v190)
							} else {
							}
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
						}
						F_wolfSSL_Free(m, v111)
						mBase = m.M
						v203 = m.ExcPending
						if v203 != 0 {
							return
						} else {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v205 != 0 {
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								if v206 == int32(0) {
								} else {
									if v206 != 0 {
										v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
										v214 = v212 << (uint(int32(2)) % 32)
										v215 = base.AtomicFence(m)
										v217 = v206 + int32(8)
										if v217&int32(3) == int32(0) {
											v260 = v214
											v261 = v217
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										} else {
											if v212 == int32(0) {
											} else {
												v224 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
												v227 = v206 + int32(9)
												if v227&int32(3) == v224 {
													v260 = v214 - int32(1)
													v261 = v227
												} else {
													v234 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
													v237 = v206 + int32(10)
													if v237&int32(3) == v234 {
														v260 = v214 - int32(2)
														v261 = v237
													} else {
														v244 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
														v247 = v206 + int32(11)
														if v247&int32(3) == v244 {
															v260 = v214 - int32(3)
															v261 = v247
														} else {
															v254 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
															v260 = v214 - int32(4)
															v261 = v206 + int32(12)
														}
													}
												}
												if base.Ui32(int32(4)) <= base.Ui32(v260) {
													v265 = v260 & int32(-4)
													if v265 != 0 {
														base.MemoryFill(m, v261, int32(0), v265)
													} else {
													}
													v271 = v260 & int32(3)
													v272 = v261 + v265
												} else {
													v271 = v260
													v272 = v261
												}
												if v271 == int32(0) {
												} else {
													if v271 == int32(0) {
													} else {
														base.MemoryFill(m, v272, int32(0), v271)
													}
												}
												v280 = base.AtomicFence(m)
											}
										}
										v284 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
									} else {
									}
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
								}
								F_wolfSSL_Free(m, v205)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return
								} else {
									v299 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
									F_wolfSSL_Free(m, l0)
									mBase = m.M
									v306 = m.ExcPending
									if v306 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v205 != 0 {
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							if v206 == int32(0) {
							} else {
								if v206 != 0 {
									v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
									v214 = v212 << (uint(int32(2)) % 32)
									v215 = base.AtomicFence(m)
									v217 = v206 + int32(8)
									if v217&int32(3) == int32(0) {
										v260 = v214
										v261 = v217
										if base.Ui32(int32(4)) <= base.Ui32(v260) {
											v265 = v260 & int32(-4)
											if v265 != 0 {
												base.MemoryFill(m, v261, int32(0), v265)
											} else {
											}
											v271 = v260 & int32(3)
											v272 = v261 + v265
										} else {
											v271 = v260
											v272 = v261
										}
										if v271 == int32(0) {
										} else {
											if v271 == int32(0) {
											} else {
												base.MemoryFill(m, v272, int32(0), v271)
											}
										}
										v280 = base.AtomicFence(m)
									} else {
										if v212 == int32(0) {
										} else {
											v224 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
											v227 = v206 + int32(9)
											if v227&int32(3) == v224 {
												v260 = v214 - int32(1)
												v261 = v227
											} else {
												v234 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
												v237 = v206 + int32(10)
												if v237&int32(3) == v234 {
													v260 = v214 - int32(2)
													v261 = v237
												} else {
													v244 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
													v247 = v206 + int32(11)
													if v247&int32(3) == v244 {
														v260 = v214 - int32(3)
														v261 = v247
													} else {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
														v260 = v214 - int32(4)
														v261 = v206 + int32(12)
													}
												}
											}
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										}
									}
									v284 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
								} else {
								}
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							}
							F_wolfSSL_Free(m, v205)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
								return
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v299 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v306 = m.ExcPending
							if v306 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v111 != 0 {
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
					if v112 == int32(0) {
					} else {
						if v112 != 0 {
							v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 2))))
							v120 = v118 << (uint(int32(2)) % 32)
							v121 = base.AtomicFence(m)
							v123 = v112 + int32(8)
							if v123&int32(3) == int32(0) {
								v166 = v120
								v167 = v123
								if base.Ui32(int32(4)) <= base.Ui32(v166) {
									v171 = v166 & int32(-4)
									if v171 != 0 {
										base.MemoryFill(m, v167, int32(0), v171)
									} else {
									}
									v177 = v166 & int32(3)
									v178 = v167 + v171
								} else {
									v177 = v166
									v178 = v167
								}
								if v177 == int32(0) {
								} else {
									if v177 == int32(0) {
									} else {
										base.MemoryFill(m, v178, int32(0), v177)
									}
								}
								v186 = base.AtomicFence(m)
							} else {
								if v118 == int32(0) {
								} else {
									v130 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 1))) = uint8(v130)
									v133 = v112 + int32(9)
									if v133&int32(3) == v130 {
										v166 = v120 - int32(1)
										v167 = v133
									} else {
										v140 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 9, 1))) = uint8(v140)
										v143 = v112 + int32(10)
										if v143&int32(3) == v140 {
											v166 = v120 - int32(2)
											v167 = v143
										} else {
											v150 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 10, 1))) = uint8(v150)
											v153 = v112 + int32(11)
											if v153&int32(3) == v150 {
												v166 = v120 - int32(3)
												v167 = v153
											} else {
												v160 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 11, 1))) = uint8(v160)
												v166 = v120 - int32(4)
												v167 = v112 + int32(12)
											}
										}
									}
									if base.Ui32(int32(4)) <= base.Ui32(v166) {
										v171 = v166 & int32(-4)
										if v171 != 0 {
											base.MemoryFill(m, v167, int32(0), v171)
										} else {
										}
										v177 = v166 & int32(3)
										v178 = v167 + v171
									} else {
										v177 = v166
										v178 = v167
									}
									if v177 == int32(0) {
									} else {
										if v177 == int32(0) {
										} else {
											base.MemoryFill(m, v178, int32(0), v177)
										}
									}
									v186 = base.AtomicFence(m)
								}
							}
							v190 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v190)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4))) = v190
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 1))) = uint8(v190)
						} else {
						}
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
					}
					F_wolfSSL_Free(m, v111)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return
					} else {
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v205 != 0 {
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							if v206 == int32(0) {
							} else {
								if v206 != 0 {
									v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
									v214 = v212 << (uint(int32(2)) % 32)
									v215 = base.AtomicFence(m)
									v217 = v206 + int32(8)
									if v217&int32(3) == int32(0) {
										v260 = v214
										v261 = v217
										if base.Ui32(int32(4)) <= base.Ui32(v260) {
											v265 = v260 & int32(-4)
											if v265 != 0 {
												base.MemoryFill(m, v261, int32(0), v265)
											} else {
											}
											v271 = v260 & int32(3)
											v272 = v261 + v265
										} else {
											v271 = v260
											v272 = v261
										}
										if v271 == int32(0) {
										} else {
											if v271 == int32(0) {
											} else {
												base.MemoryFill(m, v272, int32(0), v271)
											}
										}
										v280 = base.AtomicFence(m)
									} else {
										if v212 == int32(0) {
										} else {
											v224 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
											v227 = v206 + int32(9)
											if v227&int32(3) == v224 {
												v260 = v214 - int32(1)
												v261 = v227
											} else {
												v234 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
												v237 = v206 + int32(10)
												if v237&int32(3) == v234 {
													v260 = v214 - int32(2)
													v261 = v237
												} else {
													v244 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
													v247 = v206 + int32(11)
													if v247&int32(3) == v244 {
														v260 = v214 - int32(3)
														v261 = v247
													} else {
														v254 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
														v260 = v214 - int32(4)
														v261 = v206 + int32(12)
													}
												}
											}
											if base.Ui32(int32(4)) <= base.Ui32(v260) {
												v265 = v260 & int32(-4)
												if v265 != 0 {
													base.MemoryFill(m, v261, int32(0), v265)
												} else {
												}
												v271 = v260 & int32(3)
												v272 = v261 + v265
											} else {
												v271 = v260
												v272 = v261
											}
											if v271 == int32(0) {
											} else {
												if v271 == int32(0) {
												} else {
													base.MemoryFill(m, v272, int32(0), v271)
												}
											}
											v280 = base.AtomicFence(m)
										}
									}
									v284 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
								} else {
								}
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
							}
							F_wolfSSL_Free(m, v205)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
								return
							} else {
								v299 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
								F_wolfSSL_Free(m, l0)
								mBase = m.M
								v306 = m.ExcPending
								if v306 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							v299 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v306 = m.ExcPending
							if v306 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v205 != 0 {
						v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
						if v206 == int32(0) {
						} else {
							if v206 != 0 {
								v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 2, 2))))
								v214 = v212 << (uint(int32(2)) % 32)
								v215 = base.AtomicFence(m)
								v217 = v206 + int32(8)
								if v217&int32(3) == int32(0) {
									v260 = v214
									v261 = v217
									if base.Ui32(int32(4)) <= base.Ui32(v260) {
										v265 = v260 & int32(-4)
										if v265 != 0 {
											base.MemoryFill(m, v261, int32(0), v265)
										} else {
										}
										v271 = v260 & int32(3)
										v272 = v261 + v265
									} else {
										v271 = v260
										v272 = v261
									}
									if v271 == int32(0) {
									} else {
										if v271 == int32(0) {
										} else {
											base.MemoryFill(m, v272, int32(0), v271)
										}
									}
									v280 = base.AtomicFence(m)
								} else {
									if v212 == int32(0) {
									} else {
										v224 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 1))) = uint8(v224)
										v227 = v206 + int32(9)
										if v227&int32(3) == v224 {
											v260 = v214 - int32(1)
											v261 = v227
										} else {
											v234 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 9, 1))) = uint8(v234)
											v237 = v206 + int32(10)
											if v237&int32(3) == v234 {
												v260 = v214 - int32(2)
												v261 = v237
											} else {
												v244 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 10, 1))) = uint8(v244)
												v247 = v206 + int32(11)
												if v247&int32(3) == v244 {
													v260 = v214 - int32(3)
													v261 = v247
												} else {
													v254 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))) = uint8(v254)
													v260 = v214 - int32(4)
													v261 = v206 + int32(12)
												}
											}
										}
										if base.Ui32(int32(4)) <= base.Ui32(v260) {
											v265 = v260 & int32(-4)
											if v265 != 0 {
												base.MemoryFill(m, v261, int32(0), v265)
											} else {
											}
											v271 = v260 & int32(3)
											v272 = v261 + v265
										} else {
											v271 = v260
											v272 = v261
										}
										if v271 == int32(0) {
										} else {
											if v271 == int32(0) {
											} else {
												base.MemoryFill(m, v272, int32(0), v271)
											}
										}
										v280 = base.AtomicFence(m)
									}
								}
								v284 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 2))) = uint16(v284)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 8, 4))) = v284
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 1))) = uint8(v284)
							} else {
							}
							v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
						}
						F_wolfSSL_Free(m, v205)
						mBase = m.M
						v297 = m.ExcPending
						if v297 != 0 {
							return
						} else {
							v299 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							F_wolfSSL_Free(m, l0)
							mBase = m.M
							v306 = m.ExcPending
							if v306 != 0 {
								return
							} else {
								return
							}
						}
					} else {
						v299 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v299)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v299
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						F_wolfSSL_Free(m, l0)
						mBase = m.M
						v306 = m.ExcPending
						if v306 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_EC_POINT_dup(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17, v17__h uint64
	_, _ = v17, v17__h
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
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v3 = int32(0)
	if l0 == v3 {
		v36 = v3
		return v36
	} else {
		if l1 == int32(0) {
			v36 = v3
			return v36
		} else {
			v9 = F_wolfSSL_Malloc(m, int32(20))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				if v9 == int32(0) {
					v36 = v3
					return v36
				} else {
					v15 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v15
					v17, v17__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v9, v15, v17, v17__h)
					v20 = F_wc_ecc_new_point(m)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v20
						if v20 == int32(0) {
							F_wolfSSL_Free(m, v9)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v29 = F_wolfSSL_EC_POINT_copy(m, v9, l0)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								if v29 != 0 {
									return v9
								} else {
									F_wolfSSL_EC_POINT_free(m, v9)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										v36 = int32(0)
										return v36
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
func F_wolfSSL_EC_POINT_point2bn(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = int32(0)
	if l0 == v6 {
		v35 = v6
		return v35
	} else {
		if l1 == int32(0) {
			v35 = v6
			return v35
		} else {
			v13 = int32(0)
			v16 = F_wolfSSL_EC_POINT_point2oct(m, l0, l1, l2, v13, v13, v13)
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v16 == int32(0) {
					v35 = v6
					return v35
				} else {
					v22 = F_wolfSSL_Malloc(m, v16)
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 == int32(0) {
							v35 = v6
							return v35
						} else {
							v27 = F_wolfSSL_EC_POINT_point2oct(m, l0, l1, l2, v22, v16, int32(0))
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								if v27 == v16 {
									v30 = F_wolfSSL_BN_bin2bn(m, v22, v16, l3)
									v31 = m.ExcPending
									if v31 != 0 {
										return int32(0)
									} else {
										v32 = v30
										F_wolfSSL_Free(m, v22)
										v34 = m.ExcPending
										if v34 != 0 {
											return int32(0)
										} else {
											v35 = v32
											return v35
										}
									}
								} else {
									v32 = v6
									F_wolfSSL_Free(m, v22)
									v34 = m.ExcPending
									if v34 != 0 {
										return int32(0)
									} else {
										v35 = v32
										return v35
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
func F_wolfSSL_EC_curve_nid2nist(m *base.Module, l0 int32) int32 {
	var v37 int32
	_ = v37
	switch l0 - int32(708) {
	case 0:
		return int32(8821810)
	case 1:
		v37 = int32(8821804)
		return v37
	case 2:
		return int32(8818223)
	case 3:
		return int32(8817521)
	case 4:
		return int32(8814964)
	case 5:
		return int32(8814958)
	case 6:
		return int32(8812359)
	case 7:
		return int32(8814547)
	case 8:
		return int32(8819772)
	default:
		switch l0 - int32(927) {
		case 0:
			return int32(8812365)
		case 1, 2, 3, 5:
			return int32(0)
		case 4:
			return int32(8814553)
		case 6:
			v37 = int32(8817869)
			return v37
		default:
			switch l0 - int32(409) {
			case 0:
				return int32(8817515)
			default:
				return int32(0)
			case 6:
				return int32(8812353)
			}
		}
	}
}
