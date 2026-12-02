package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SetBitString(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	v2 = l1
	v4 = int32(0)
	if l2 == v4 {
		v9 = int32(1)
		v11 = l0 + v9
		if base.Ui32(v11) < base.Ui32(int32(128)) {
			v80 = v9
		} else {
			v24 = v9
			v25 = v11
			v26 = v4
			if base.Ui32(int32(16777215)) < base.Ui32(v25) {
				v38 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v25) {
					v38 = int32(3)
				} else {
					if base.Ui32(v25) < base.Ui32(int32(256)) {
						v37 = int32(1)
					} else {
						v37 = int32(2)
					}
					v38 = v37
				}
			}
			if l2 == int32(0) {
				v80 = v38 + int32(1)
			} else {
				v42 = v38 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v42)
				v44 = v38
				v47 = v24
				for {
					v51 = int32(255)
					v57 = int32(base.Ui32(v25) >> (uint(v44&v51<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v26)), 0, 1))) = uint8(v57)
					v59 = int32(1)
					v60 = v47 + v59
					v62 = v44 - v59
					if v62&v51 != 0 {
						v44 = v62
						v47 = v60
						continue
					} else {
						break
					}
					break
				}
				v68 = v60
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v68+int32(1))), 0, 1))) = uint8(v2)
				v80 = v68
			}
		}
	} else {
		v14 = int32(3)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v14)
		v16 = int32(1)
		v18 = l2 + v16
		v20 = l0 + v16
		if base.Ui32(int32(127)) < base.Ui32(v20) {
			v24 = v16
			v25 = v20
			v26 = v18
			if base.Ui32(int32(16777215)) < base.Ui32(v25) {
				v38 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v25) {
					v38 = int32(3)
				} else {
					if base.Ui32(v25) < base.Ui32(int32(256)) {
						v37 = int32(1)
					} else {
						v37 = int32(2)
					}
					v38 = v37
				}
			}
			if l2 == int32(0) {
				v80 = v38 + int32(1)
			} else {
				v42 = v38 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v42)
				v44 = v38
				v47 = v24
				for {
					v51 = int32(255)
					v57 = int32(base.Ui32(v25) >> (uint(v44&v51<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v26)), 0, 1))) = uint8(v57)
					v59 = int32(1)
					v60 = v47 + v59
					v62 = v44 - v59
					if v62&v51 != 0 {
						v44 = v62
						v47 = v60
						continue
					} else {
						break
					}
					break
				}
				v68 = v60
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v68+int32(1))), 0, 1))) = uint8(v2)
				v80 = v68
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v20)
			v68 = v16
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v68+int32(1))), 0, 1))) = uint8(v2)
			v80 = v68
		}
	}
	return v80 + int32(2)
}
func F_SetECKeyInternal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	v2 = int32(0)
	v8 = int32(-1)
	if l0 == v2 {
		v284 = v8
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v11 == int32(0) {
			v284 = v8
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v14 == int32(0) {
				v284 = v8
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				if v17 < int32(0) {
					v273 = v8
					v274 = v2
				} else {
					if base.B2i32(base.Ui32(v17+int32(1)) < base.Ui32(int32(6))) == int32(0) {
						v273 = v8
						v274 = v2
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v27
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v29*int32(52) + int32(18535264)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v35 != 0 {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
							if v36 == int32(0) {
								v273 = v8
								v274 = v2
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
								if v39 != 0 {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
									if v40 == int32(0) {
										v179 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
										v273 = v8
										v274 = v2
									} else {
										v43 = int32(0)
										v52 = base.B2i32(v40 == v43) | base.B2i32(v36 == v43)
										if v52 != 0 {
											v53 = int32(-98)
										} else {
											v53 = v43
										}
										v55 = base.B2i32(v40 == v36)
										if v40 == v36 {
											v56 = v53
										} else {
											v56 = int32(-98)
										}
										if v40 == v36 {
											v80 = v56
										} else {
											if v52 != 0 {
												v80 = v56
											} else {
												v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
												v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 2))))
												if base.Ui32(v59) < base.Ui32(v58) {
													v80 = int32(-98)
												} else {
													if v58 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = int32(0)
													} else {
														v66 = v58 << (uint(int32(2)) % 32)
														if v66 == int32(0) {
														} else {
															v69 = int32(8)
															base.MemoryCopy(m, v36+v69, v40+v69, v66)
														}
													}
													v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))) = uint16(v75)
													v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))) = uint8(v77)
													v80 = int32(0)
												}
											}
										}
										if v80 != 0 {
											v179 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
											v273 = v8
											v274 = v2
										} else {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
											if v83 != 0 {
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
												if v84 == int32(0) {
													v179 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
													v273 = v8
													v274 = v2
												} else {
													v88 = v36 + int32(2060)
													v89 = int32(0)
													v98 = base.B2i32(v84 == v89) | base.B2i32(v88 == v89)
													if v98 != 0 {
														v99 = int32(-98)
													} else {
														v99 = v89
													}
													v101 = base.B2i32(v84 == v88)
													if v84 == v88 {
														v102 = v99
													} else {
														v102 = int32(-98)
													}
													if v84 == v88 {
														v126 = v102
													} else {
														if v98 != 0 {
															v126 = v102
														} else {
															v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
															v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))))
															if base.Ui32(v105) < base.Ui32(v104) {
																v126 = int32(-98)
															} else {
																if v104 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(0)
																} else {
																	v112 = v104 << (uint(int32(2)) % 32)
																	if v112 == int32(0) {
																	} else {
																		base.MemoryCopy(m, v36+int32(2068), v84+int32(8), v112)
																	}
																}
																v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))) = uint16(v121)
																v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 1))))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v123)
																v126 = int32(0)
															}
														}
													}
													if v126 != 0 {
														v179 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
														v273 = v8
														v274 = v2
													} else {
														v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
														if v129 == int32(0) {
															v182 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															v187 = v11 + int32(24)
															v189 = int32(-170)
															if v185 == int32(0) {
																v205 = v189
															} else {
																if v187 == int32(0) {
																	v205 = v189
																} else {
																	v194 = F_sp_copy(m, v185, v187)
																	mBase = m.M
																	if v194 != 0 {
																		v205 = v194
																	} else {
																		v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																		mBase = m.M
																		if v199 != 0 {
																			v205 = v199
																		} else {
																			v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																			mBase = m.M
																			v205 = v204
																		}
																	}
																}
															}
															if v205 != 0 {
																v273 = v8
																v274 = v2
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v210 == int32(0) {
																	v268 = int32(1)
																	v273 = v268
																	v274 = v268
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																	if v213 == int32(0) {
																		v273 = v8
																		v274 = v2
																	} else {
																		v217 = v11 + int32(6208)
																		v218 = int32(0)
																		v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																		if v227 != 0 {
																			v228 = int32(-98)
																		} else {
																			v228 = v218
																		}
																		v230 = base.B2i32(v213 == v217)
																		if v213 == v217 {
																			v231 = v228
																		} else {
																			v231 = int32(-98)
																		}
																		if v213 == v217 {
																			v255 = v231
																		} else {
																			if v227 != 0 {
																				v255 = v231
																			} else {
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																				v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																				if base.Ui32(v234) < base.Ui32(v233) {
																					v255 = int32(-98)
																				} else {
																					if v233 == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																					} else {
																						v241 = v233 << (uint(int32(2)) % 32)
																						if v241 == int32(0) {
																						} else {
																							base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																						}
																					}
																					v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																					v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																					v255 = int32(0)
																				}
																			}
																		}
																		if v255 != 0 {
																			v273 = v8
																			v274 = v2
																		} else {
																			v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																			if v257 == int32(0) {
																				v268 = int32(1)
																				v273 = v268
																				v274 = v268
																			} else {
																				if v35 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																					v268 = int32(1)
																					v273 = v268
																					v274 = v268
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																					v264 = int32(1)
																					v273 = v264
																					v274 = v264
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
															if v132 == int32(0) {
																v179 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
																v273 = v8
																v274 = v2
															} else {
																v136 = v36 + int32(4120)
																v137 = int32(0)
																v146 = base.B2i32(v132 == v137) | base.B2i32(v136 == v137)
																if v146 != 0 {
																	v147 = int32(-98)
																} else {
																	v147 = v137
																}
																v149 = base.B2i32(v132 == v136)
																if v132 == v136 {
																	v150 = v147
																} else {
																	v150 = int32(-98)
																}
																if v132 == v136 {
																	v174 = v150
																} else {
																	if v146 != 0 {
																		v174 = v150
																	} else {
																		v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																		v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
																		if base.Ui32(v153) < base.Ui32(v152) {
																			v174 = int32(-98)
																		} else {
																			if v152 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = int32(0)
																			} else {
																				v160 = v152 << (uint(int32(2)) % 32)
																				if v160 == int32(0) {
																				} else {
																					base.MemoryCopy(m, v36+int32(4128), v132+int32(8), v160)
																				}
																			}
																			v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v169)
																			v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 1))) = uint8(v171)
																			v174 = int32(0)
																		}
																	}
																}
																if v174 == int32(0) {
																	v182 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
																	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
																	v187 = v11 + int32(24)
																	v189 = int32(-170)
																	if v185 == int32(0) {
																		v205 = v189
																	} else {
																		if v187 == int32(0) {
																			v205 = v189
																		} else {
																			v194 = F_sp_copy(m, v185, v187)
																			mBase = m.M
																			if v194 != 0 {
																				v205 = v194
																			} else {
																				v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																				mBase = m.M
																				if v199 != 0 {
																					v205 = v199
																				} else {
																					v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																					mBase = m.M
																					v205 = v204
																				}
																			}
																		}
																	}
																	if v205 != 0 {
																		v273 = v8
																		v274 = v2
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
																		v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v210 == int32(0) {
																			v268 = int32(1)
																			v273 = v268
																			v274 = v268
																		} else {
																			v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																			if v213 == int32(0) {
																				v273 = v8
																				v274 = v2
																			} else {
																				v217 = v11 + int32(6208)
																				v218 = int32(0)
																				v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																				if v227 != 0 {
																					v228 = int32(-98)
																				} else {
																					v228 = v218
																				}
																				v230 = base.B2i32(v213 == v217)
																				if v213 == v217 {
																					v231 = v228
																				} else {
																					v231 = int32(-98)
																				}
																				if v213 == v217 {
																					v255 = v231
																				} else {
																					if v227 != 0 {
																						v255 = v231
																					} else {
																						v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																						v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																						if base.Ui32(v234) < base.Ui32(v233) {
																							v255 = int32(-98)
																						} else {
																							if v233 == int32(0) {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																							} else {
																								v241 = v233 << (uint(int32(2)) % 32)
																								if v241 == int32(0) {
																								} else {
																									base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																								}
																							}
																							v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																							v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																							v255 = int32(0)
																						}
																					}
																				}
																				if v255 != 0 {
																					v273 = v8
																					v274 = v2
																				} else {
																					v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																					if v257 == int32(0) {
																						v268 = int32(1)
																						v273 = v268
																						v274 = v268
																					} else {
																						if v35 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																							v268 = int32(1)
																							v273 = v268
																							v274 = v268
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																							v264 = int32(1)
																							v273 = v264
																							v274 = v264
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v179 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
																	v273 = v8
																	v274 = v2
																}
															}
														}
													}
												}
											} else {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
												if v129 == int32(0) {
													v182 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
													v187 = v11 + int32(24)
													v189 = int32(-170)
													if v185 == int32(0) {
														v205 = v189
													} else {
														if v187 == int32(0) {
															v205 = v189
														} else {
															v194 = F_sp_copy(m, v185, v187)
															mBase = m.M
															if v194 != 0 {
																v205 = v194
															} else {
																v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																mBase = m.M
																if v199 != 0 {
																	v205 = v199
																} else {
																	v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																	mBase = m.M
																	v205 = v204
																}
															}
														}
													}
													if v205 != 0 {
														v273 = v8
														v274 = v2
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
														v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v210 == int32(0) {
															v268 = int32(1)
															v273 = v268
															v274 = v268
														} else {
															v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
															if v213 == int32(0) {
																v273 = v8
																v274 = v2
															} else {
																v217 = v11 + int32(6208)
																v218 = int32(0)
																v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																if v227 != 0 {
																	v228 = int32(-98)
																} else {
																	v228 = v218
																}
																v230 = base.B2i32(v213 == v217)
																if v213 == v217 {
																	v231 = v228
																} else {
																	v231 = int32(-98)
																}
																if v213 == v217 {
																	v255 = v231
																} else {
																	if v227 != 0 {
																		v255 = v231
																	} else {
																		v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																		v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																		if base.Ui32(v234) < base.Ui32(v233) {
																			v255 = int32(-98)
																		} else {
																			if v233 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																			} else {
																				v241 = v233 << (uint(int32(2)) % 32)
																				if v241 == int32(0) {
																				} else {
																					base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																				}
																			}
																			v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																			v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																			v255 = int32(0)
																		}
																	}
																}
																if v255 != 0 {
																	v273 = v8
																	v274 = v2
																} else {
																	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																	if v257 == int32(0) {
																		v268 = int32(1)
																		v273 = v268
																		v274 = v268
																	} else {
																		if v35 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																			v268 = int32(1)
																			v273 = v268
																			v274 = v268
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																			v264 = int32(1)
																			v273 = v264
																			v274 = v264
																		}
																	}
																}
															}
														}
													}
												} else {
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													if v132 == int32(0) {
														v179 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
														v273 = v8
														v274 = v2
													} else {
														v136 = v36 + int32(4120)
														v137 = int32(0)
														v146 = base.B2i32(v132 == v137) | base.B2i32(v136 == v137)
														if v146 != 0 {
															v147 = int32(-98)
														} else {
															v147 = v137
														}
														v149 = base.B2i32(v132 == v136)
														if v132 == v136 {
															v150 = v147
														} else {
															v150 = int32(-98)
														}
														if v132 == v136 {
															v174 = v150
														} else {
															if v146 != 0 {
																v174 = v150
															} else {
																v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
																if base.Ui32(v153) < base.Ui32(v152) {
																	v174 = int32(-98)
																} else {
																	if v152 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = int32(0)
																	} else {
																		v160 = v152 << (uint(int32(2)) % 32)
																		if v160 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v36+int32(4128), v132+int32(8), v160)
																		}
																	}
																	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v169)
																	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 1))) = uint8(v171)
																	v174 = int32(0)
																}
															}
														}
														if v174 == int32(0) {
															v182 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															v187 = v11 + int32(24)
															v189 = int32(-170)
															if v185 == int32(0) {
																v205 = v189
															} else {
																if v187 == int32(0) {
																	v205 = v189
																} else {
																	v194 = F_sp_copy(m, v185, v187)
																	mBase = m.M
																	if v194 != 0 {
																		v205 = v194
																	} else {
																		v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																		mBase = m.M
																		if v199 != 0 {
																			v205 = v199
																		} else {
																			v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																			mBase = m.M
																			v205 = v204
																		}
																	}
																}
															}
															if v205 != 0 {
																v273 = v8
																v274 = v2
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v210 == int32(0) {
																	v268 = int32(1)
																	v273 = v268
																	v274 = v268
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																	if v213 == int32(0) {
																		v273 = v8
																		v274 = v2
																	} else {
																		v217 = v11 + int32(6208)
																		v218 = int32(0)
																		v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																		if v227 != 0 {
																			v228 = int32(-98)
																		} else {
																			v228 = v218
																		}
																		v230 = base.B2i32(v213 == v217)
																		if v213 == v217 {
																			v231 = v228
																		} else {
																			v231 = int32(-98)
																		}
																		if v213 == v217 {
																			v255 = v231
																		} else {
																			if v227 != 0 {
																				v255 = v231
																			} else {
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																				v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																				if base.Ui32(v234) < base.Ui32(v233) {
																					v255 = int32(-98)
																				} else {
																					if v233 == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																					} else {
																						v241 = v233 << (uint(int32(2)) % 32)
																						if v241 == int32(0) {
																						} else {
																							base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																						}
																					}
																					v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																					v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																					v255 = int32(0)
																				}
																			}
																		}
																		if v255 != 0 {
																			v273 = v8
																			v274 = v2
																		} else {
																			v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																			if v257 == int32(0) {
																				v268 = int32(1)
																				v273 = v268
																				v274 = v268
																			} else {
																				if v35 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																					v268 = int32(1)
																					v273 = v268
																					v274 = v268
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																					v264 = int32(1)
																					v273 = v264
																					v274 = v264
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v179 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
															v273 = v8
															v274 = v2
														}
													}
												}
											}
										}
									}
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
									if v83 != 0 {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
										if v84 == int32(0) {
											v179 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
											v273 = v8
											v274 = v2
										} else {
											v88 = v36 + int32(2060)
											v89 = int32(0)
											v98 = base.B2i32(v84 == v89) | base.B2i32(v88 == v89)
											if v98 != 0 {
												v99 = int32(-98)
											} else {
												v99 = v89
											}
											v101 = base.B2i32(v84 == v88)
											if v84 == v88 {
												v102 = v99
											} else {
												v102 = int32(-98)
											}
											if v84 == v88 {
												v126 = v102
											} else {
												if v98 != 0 {
													v126 = v102
												} else {
													v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
													v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2, 2))))
													if base.Ui32(v105) < base.Ui32(v104) {
														v126 = int32(-98)
													} else {
														if v104 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = int32(0)
														} else {
															v112 = v104 << (uint(int32(2)) % 32)
															if v112 == int32(0) {
															} else {
																base.MemoryCopy(m, v36+int32(2068), v84+int32(8), v112)
															}
														}
														v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))) = uint16(v121)
														v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v123)
														v126 = int32(0)
													}
												}
											}
											if v126 != 0 {
												v179 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
												v273 = v8
												v274 = v2
											} else {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
												if v129 == int32(0) {
													v182 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
													v187 = v11 + int32(24)
													v189 = int32(-170)
													if v185 == int32(0) {
														v205 = v189
													} else {
														if v187 == int32(0) {
															v205 = v189
														} else {
															v194 = F_sp_copy(m, v185, v187)
															mBase = m.M
															if v194 != 0 {
																v205 = v194
															} else {
																v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																mBase = m.M
																if v199 != 0 {
																	v205 = v199
																} else {
																	v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																	mBase = m.M
																	v205 = v204
																}
															}
														}
													}
													if v205 != 0 {
														v273 = v8
														v274 = v2
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
														v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v210 == int32(0) {
															v268 = int32(1)
															v273 = v268
															v274 = v268
														} else {
															v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
															if v213 == int32(0) {
																v273 = v8
																v274 = v2
															} else {
																v217 = v11 + int32(6208)
																v218 = int32(0)
																v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																if v227 != 0 {
																	v228 = int32(-98)
																} else {
																	v228 = v218
																}
																v230 = base.B2i32(v213 == v217)
																if v213 == v217 {
																	v231 = v228
																} else {
																	v231 = int32(-98)
																}
																if v213 == v217 {
																	v255 = v231
																} else {
																	if v227 != 0 {
																		v255 = v231
																	} else {
																		v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																		v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																		if base.Ui32(v234) < base.Ui32(v233) {
																			v255 = int32(-98)
																		} else {
																			if v233 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																			} else {
																				v241 = v233 << (uint(int32(2)) % 32)
																				if v241 == int32(0) {
																				} else {
																					base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																				}
																			}
																			v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																			v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																			v255 = int32(0)
																		}
																	}
																}
																if v255 != 0 {
																	v273 = v8
																	v274 = v2
																} else {
																	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																	if v257 == int32(0) {
																		v268 = int32(1)
																		v273 = v268
																		v274 = v268
																	} else {
																		if v35 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																			v268 = int32(1)
																			v273 = v268
																			v274 = v268
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																			v264 = int32(1)
																			v273 = v264
																			v274 = v264
																		}
																	}
																}
															}
														}
													}
												} else {
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
													if v132 == int32(0) {
														v179 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
														v273 = v8
														v274 = v2
													} else {
														v136 = v36 + int32(4120)
														v137 = int32(0)
														v146 = base.B2i32(v132 == v137) | base.B2i32(v136 == v137)
														if v146 != 0 {
															v147 = int32(-98)
														} else {
															v147 = v137
														}
														v149 = base.B2i32(v132 == v136)
														if v132 == v136 {
															v150 = v147
														} else {
															v150 = int32(-98)
														}
														if v132 == v136 {
															v174 = v150
														} else {
															if v146 != 0 {
																v174 = v150
															} else {
																v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
																if base.Ui32(v153) < base.Ui32(v152) {
																	v174 = int32(-98)
																} else {
																	if v152 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = int32(0)
																	} else {
																		v160 = v152 << (uint(int32(2)) % 32)
																		if v160 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v36+int32(4128), v132+int32(8), v160)
																		}
																	}
																	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v169)
																	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 1))) = uint8(v171)
																	v174 = int32(0)
																}
															}
														}
														if v174 == int32(0) {
															v182 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
															v187 = v11 + int32(24)
															v189 = int32(-170)
															if v185 == int32(0) {
																v205 = v189
															} else {
																if v187 == int32(0) {
																	v205 = v189
																} else {
																	v194 = F_sp_copy(m, v185, v187)
																	mBase = m.M
																	if v194 != 0 {
																		v205 = v194
																	} else {
																		v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																		mBase = m.M
																		if v199 != 0 {
																			v205 = v199
																		} else {
																			v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																			mBase = m.M
																			v205 = v204
																		}
																	}
																}
															}
															if v205 != 0 {
																v273 = v8
																v274 = v2
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v210 == int32(0) {
																	v268 = int32(1)
																	v273 = v268
																	v274 = v268
																} else {
																	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																	if v213 == int32(0) {
																		v273 = v8
																		v274 = v2
																	} else {
																		v217 = v11 + int32(6208)
																		v218 = int32(0)
																		v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																		if v227 != 0 {
																			v228 = int32(-98)
																		} else {
																			v228 = v218
																		}
																		v230 = base.B2i32(v213 == v217)
																		if v213 == v217 {
																			v231 = v228
																		} else {
																			v231 = int32(-98)
																		}
																		if v213 == v217 {
																			v255 = v231
																		} else {
																			if v227 != 0 {
																				v255 = v231
																			} else {
																				v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																				v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																				if base.Ui32(v234) < base.Ui32(v233) {
																					v255 = int32(-98)
																				} else {
																					if v233 == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																					} else {
																						v241 = v233 << (uint(int32(2)) % 32)
																						if v241 == int32(0) {
																						} else {
																							base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																						}
																					}
																					v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																					v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																					v255 = int32(0)
																				}
																			}
																		}
																		if v255 != 0 {
																			v273 = v8
																			v274 = v2
																		} else {
																			v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																			if v257 == int32(0) {
																				v268 = int32(1)
																				v273 = v268
																				v274 = v268
																			} else {
																				if v35 != 0 {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																					v268 = int32(1)
																					v273 = v268
																					v274 = v268
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																					v264 = int32(1)
																					v273 = v264
																					v274 = v264
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v179 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
															v273 = v8
															v274 = v2
														}
													}
												}
											}
										}
									} else {
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
										if v129 == int32(0) {
											v182 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
											v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
											v187 = v11 + int32(24)
											v189 = int32(-170)
											if v185 == int32(0) {
												v205 = v189
											} else {
												if v187 == int32(0) {
													v205 = v189
												} else {
													v194 = F_sp_copy(m, v185, v187)
													mBase = m.M
													if v194 != 0 {
														v205 = v194
													} else {
														v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
														mBase = m.M
														if v199 != 0 {
															v205 = v199
														} else {
															v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
															mBase = m.M
															v205 = v204
														}
													}
												}
											}
											if v205 != 0 {
												v273 = v8
												v274 = v2
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
												v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v210 == int32(0) {
													v268 = int32(1)
													v273 = v268
													v274 = v268
												} else {
													v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
													if v213 == int32(0) {
														v273 = v8
														v274 = v2
													} else {
														v217 = v11 + int32(6208)
														v218 = int32(0)
														v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
														if v227 != 0 {
															v228 = int32(-98)
														} else {
															v228 = v218
														}
														v230 = base.B2i32(v213 == v217)
														if v213 == v217 {
															v231 = v228
														} else {
															v231 = int32(-98)
														}
														if v213 == v217 {
															v255 = v231
														} else {
															if v227 != 0 {
																v255 = v231
															} else {
																v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																if base.Ui32(v234) < base.Ui32(v233) {
																	v255 = int32(-98)
																} else {
																	if v233 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																	} else {
																		v241 = v233 << (uint(int32(2)) % 32)
																		if v241 == int32(0) {
																		} else {
																			base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																		}
																	}
																	v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																	v255 = int32(0)
																}
															}
														}
														if v255 != 0 {
															v273 = v8
															v274 = v2
														} else {
															v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
															if v257 == int32(0) {
																v268 = int32(1)
																v273 = v268
																v274 = v268
															} else {
																if v35 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																	v268 = int32(1)
																	v273 = v268
																	v274 = v268
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																	v264 = int32(1)
																	v273 = v264
																	v274 = v264
																}
															}
														}
													}
												}
											}
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
											if v132 == int32(0) {
												v179 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
												v273 = v8
												v274 = v2
											} else {
												v136 = v36 + int32(4120)
												v137 = int32(0)
												v146 = base.B2i32(v132 == v137) | base.B2i32(v136 == v137)
												if v146 != 0 {
													v147 = int32(-98)
												} else {
													v147 = v137
												}
												v149 = base.B2i32(v132 == v136)
												if v132 == v136 {
													v150 = v147
												} else {
													v150 = int32(-98)
												}
												if v132 == v136 {
													v174 = v150
												} else {
													if v146 != 0 {
														v174 = v150
													} else {
														v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
														v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
														if base.Ui32(v153) < base.Ui32(v152) {
															v174 = int32(-98)
														} else {
															if v152 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = int32(0)
															} else {
																v160 = v152 << (uint(int32(2)) % 32)
																if v160 == int32(0) {
																} else {
																	base.MemoryCopy(m, v36+int32(4128), v132+int32(8), v160)
																}
															}
															v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v169)
															v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 1))) = uint8(v171)
															v174 = int32(0)
														}
													}
												}
												if v174 == int32(0) {
													v182 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v182)
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 12, 4)))
													v187 = v11 + int32(24)
													v189 = int32(-170)
													if v185 == int32(0) {
														v205 = v189
													} else {
														if v187 == int32(0) {
															v205 = v189
														} else {
															v194 = F_sp_copy(m, v185, v187)
															mBase = m.M
															if v194 != 0 {
																v205 = v194
															} else {
																v199 = F_sp_copy(m, v185+int32(2060), v11+int32(2084))
																mBase = m.M
																if v199 != 0 {
																	v205 = v199
																} else {
																	v204 = F_sp_copy(m, v185+int32(4120), v11+int32(4144))
																	mBase = m.M
																	v205 = v204
																}
															}
														}
													}
													if v205 != 0 {
														v273 = v8
														v274 = v2
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
														v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														if v210 == int32(0) {
															v268 = int32(1)
															v273 = v268
															v274 = v268
														} else {
															v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
															if v213 == int32(0) {
																v273 = v8
																v274 = v2
															} else {
																v217 = v11 + int32(6208)
																v218 = int32(0)
																v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
																if v227 != 0 {
																	v228 = int32(-98)
																} else {
																	v228 = v218
																}
																v230 = base.B2i32(v213 == v217)
																if v213 == v217 {
																	v231 = v228
																} else {
																	v231 = int32(-98)
																}
																if v213 == v217 {
																	v255 = v231
																} else {
																	if v227 != 0 {
																		v255 = v231
																	} else {
																		v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																		v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
																		if base.Ui32(v234) < base.Ui32(v233) {
																			v255 = int32(-98)
																		} else {
																			if v233 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
																			} else {
																				v241 = v233 << (uint(int32(2)) % 32)
																				if v241 == int32(0) {
																				} else {
																					base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
																				}
																			}
																			v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
																			v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
																			v255 = int32(0)
																		}
																	}
																}
																if v255 != 0 {
																	v273 = v8
																	v274 = v2
																} else {
																	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
																	if v257 == int32(0) {
																		v268 = int32(1)
																		v273 = v268
																		v274 = v268
																	} else {
																		if v35 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
																			v268 = int32(1)
																			v273 = v268
																			v274 = v268
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
																			v264 = int32(1)
																			v273 = v264
																			v274 = v264
																		}
																	}
																}
															}
														}
													}
												} else {
													v179 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))) = uint8(v179)
													v273 = v8
													v274 = v2
												}
											}
										}
									}
								}
							}
						} else {
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v210 == int32(0) {
								v268 = int32(1)
								v273 = v268
								v274 = v268
							} else {
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
								if v213 == int32(0) {
									v273 = v8
									v274 = v2
								} else {
									v217 = v11 + int32(6208)
									v218 = int32(0)
									v227 = base.B2i32(v213 == v218) | base.B2i32(v217 == v218)
									if v227 != 0 {
										v228 = int32(-98)
									} else {
										v228 = v218
									}
									v230 = base.B2i32(v213 == v217)
									if v213 == v217 {
										v231 = v228
									} else {
										v231 = int32(-98)
									}
									if v213 == v217 {
										v255 = v231
									} else {
										if v227 != 0 {
											v255 = v231
										} else {
											v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
											v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2, 2))))
											if base.Ui32(v234) < base.Ui32(v233) {
												v255 = int32(-98)
											} else {
												if v233 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4))) = int32(0)
												} else {
													v241 = v233 << (uint(int32(2)) % 32)
													if v241 == int32(0) {
													} else {
														base.MemoryCopy(m, v11+int32(6216), v213+int32(8), v241)
													}
												}
												v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))) = uint16(v250)
												v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 1))) = uint8(v252)
												v255 = int32(0)
											}
										}
									}
									if v255 != 0 {
										v273 = v8
										v274 = v2
									} else {
										v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 2))))
										if v257 == int32(0) {
											v268 = int32(1)
											v273 = v268
											v274 = v268
										} else {
											if v35 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(2)
												v268 = int32(1)
												v273 = v268
												v274 = v268
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(3)
												v264 = int32(1)
												v273 = v264
												v274 = v264
											}
										}
									}
								}
							}
						}
					}
				}
				v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
				v278 = v275&int32(254) | v274
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v278)
				v284 = v273
			}
		}
	}
	return v284
}
func F_SetSequence(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v1 = l0
	v3 = int32(0)
	if l1 == v3 {
		v8 = int32(1)
		if base.Ui32(v1) < base.Ui32(int32(128)) {
			v60 = v8
		} else {
			v19 = v8
			v20 = v3
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		}
	} else {
		v11 = int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(1)
		v15 = l1 + v13
		if base.Ui32(int32(127)) < base.Ui32(v1) {
			v19 = v13
			v20 = v15
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v1)
			v60 = v13
		}
	}
	return v60 + int32(1)
}
func F_StoreECC_DSA_Sig_Bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v12, int32(24), v9, v9__h)
	base.Simd_p_v128_store(m, v12, int32(40), v9, v9__h)
	base.Simd_p_v128_store(m, v12, int32(56), v9, v9__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = int32(0)
	if base.Ui32(l3) < base.Ui32(int32(2)) {
		v49 = l2
		v50 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(l5) < base.Ui32(int32(2)) {
		v82 = l4
		v83 = l5
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v32 = l2
	v33 = l3
	goto L3
L3:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v39 != 0 {
		v49 = v32
		v50 = v33
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v49 = l2 + l3 - int32(1)
	v50 = int32(1)
	goto L1
L5:
	;
	v40 = int32(1)
	v43 = v33 - v40
	if base.Ui32(v40) < base.Ui32(v43) {
		v32 = v32 + v40
		v33 = v43
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v49
	v97 = F_SizeASN_Items(m, int32(15940024), v12+int32(16), int32(3), v12+int32(12))
	mBase = m.M
	if v97 != 0 {
		v110 = v97
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v65 = l4
	v66 = l5
	goto L9
L9:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v70 != 0 {
		v82 = v65
		v83 = v66
		goto L7
	} else {
		goto L11
	}
L10:
	;
	v82 = l4 + l5 - int32(1)
	v83 = int32(1)
	goto L7
L11:
	;
	v71 = int32(1)
	v74 = v66 - v71
	if base.Ui32(v71) < base.Ui32(v74) {
		v65 = v65 + v71
		v66 = v74
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	m.G0 = v12 + int32(80)
	return v110
L14:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v100) < base.Ui32(v99) {
		v110 = int32(-132)
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v106 = F_SetASN_Items(m, int32(15940024), v12+int32(16), int32(3), l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v99
	v110 = int32(0)
	goto L13
}
func F_scalbnl(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	if int32(16384) <= l3 {
		F___multf3(m, v8+int32(32), l1, l2, int64(0), int64(9222809086901354496))
		mBase = m.M
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8)))
		v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8)))
		if base.Ui32(l3) < base.Ui32(int32(32767)) {
			v62 = v18
			v63 = v17
			v64 = l3 - int32(16383)
		} else {
			F___multf3(m, v8+int32(16), v18, v17, int64(0), int64(9222809086901354496))
			mBase = m.M
			v28 = int32(49149)
			if base.Ui32(v28) <= base.Ui32(l3) {
				v31 = v28
			} else {
				v31 = l3
			}
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
			v62 = v35
			v63 = v34
			v64 = v31 - int32(32766)
		}
	} else {
		if int32(-16383) < l3 {
			v62 = l1
			v63 = l2
			v64 = l3
		} else {
			F___multf3(m, v8-int32(-64), l1, l2, int64(0), int64(32088147345014784))
			mBase = m.M
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 8)))
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8)))
			if base.Ui32(int32(-32652)) < base.Ui32(l3) {
				v62 = v44
				v63 = v43
				v64 = l3 + int32(16269)
			} else {
				F___multf3(m, v8+int32(48), v44, v43, int64(0), int64(32088147345014784))
				mBase = m.M
				v54 = int32(-48920)
				if base.Ui32(l3) <= base.Ui32(v54) {
					v57 = v54
				} else {
					v57 = l3
				}
				v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8)))
				v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8)))
				v62 = v61
				v63 = v60
				v64 = v57 + int32(32538)
			}
		}
	}
	F___multf3(m, v8, v62, v63, int64(0), base.I64_extend_i32_u(v64+int32(16383))<<(uint(int64(48))%64))
	mBase = m.M
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v72
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v74
	m.G0 = v8 + int32(80)
	return
}
func F_set_fixed_header_named(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	v13 = v5 - int32(2) | v8&int32(224) | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 2))) = uint16(v16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 2))) = uint16(v19)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = v21 + int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v26 = v23 + v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v26 + v28
	return
}
func F_socket(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(255)
	if l2 != 0 {
		v25 = l2
	} else {
		v17 = l1 & int32(-24577)
		if v17 == int32(2) {
			v20 = int32(17)
		} else {
			v20 = int32(0)
		}
		if v17 == int32(1) {
			v23 = int32(6)
		} else {
			v23 = v20
		}
		v25 = v23
	}
	v26 = int32(65535)
	v30 = m.Wasix_32v1.Sock_open(m, l0&v9, l1&v9, v25&v26, v7+int32(28))
	mBase = m.M
	v32 = v30 & v26
	if v32 != 0 {
		v33 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v32
		v74 = int32(-1)
	} else {
		if l1&int32(16384) == int32(0) {
			if l1&int32(8192) == int32(0) {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				v74 = v72
			} else {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				v63 = F___wasi_fd_fdflags_set(m, v62)
				mBase = m.M
				if v63 == int32(0) {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					v74 = v72
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					v67 = F___wrap_close(m, v66)
					mBase = m.M
					v68 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v63
					v74 = int32(-1)
				}
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			v41 = F___wasi_fd_fdstat_get(m, v40, v7)
			mBase = m.M
			if v41 == int32(0) {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2, 2))))
				v48 = F___wasi_fd_fdstat_set_flags(m, v44, v45|int32(4))
				mBase = m.M
				if v48 == int32(0) {
					if l1&int32(8192) == int32(0) {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
						v74 = v72
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
						v63 = F___wasi_fd_fdflags_set(m, v62)
						mBase = m.M
						if v63 == int32(0) {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v74 = v72
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							v67 = F___wrap_close(m, v66)
							mBase = m.M
							v68 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4))) = v63
							v74 = int32(-1)
						}
					}
				} else {
					v51 = v48
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					v53 = F___wrap_close(m, v52)
					mBase = m.M
					v54 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v51
					v74 = int32(-1)
				}
			} else {
				v51 = v41
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				v53 = F___wrap_close(m, v52)
				mBase = m.M
				v54 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v51
				v74 = int32(-1)
			}
		}
	}
	m.G0 = v7 + int32(32)
	return v74
}
func F_sort_get_next_record_1(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int64
	_ = v188
	var v193 int64
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v204 int64
	_ = v204
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int64
	_ = v224
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v263 int64
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int64
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int64
	_ = v309
	var v311 int64
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v346 int32
	_ = v346
	var v349 int64
	_ = v349
	var v353 int64
	_ = v353
	var v354 int32
	_ = v354
	var v356 int64
	_ = v356
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v399 int64
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v412 int64
	_ = v412
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v432 int64
	_ = v432
	var v439 int64
	_ = v439
	var v441 int64
	_ = v441
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v466 int64
	_ = v466
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v492 int64
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int64
	_ = v498
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int64
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v549 int64
	_ = v549
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v576 int64
	_ = v576
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v611 int32
	_ = v611
	var v619 int32
	_ = v619
	var v628 int32
	_ = v628
	var v635 int64
	_ = v635
	var v636 int64
	_ = v636
	var v637 int64
	_ = v637
	var v642 int32
	_ = v642
	var v643 int64
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v661 int32
	_ = v661
	var v662 int64
	_ = v662
	var v665 int32
	_ = v665
	var v666 int64
	_ = v666
	var v668 int64
	_ = v668
	var v671 int32
	_ = v671
	var v672 int64
	_ = v672
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v707 int32
	_ = v707
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int64
	_ = v718
	var v722 int32
	_ = v722
	var v723 int64
	_ = v723
	var v724 int64
	_ = v724
	var v727 int64
	_ = v727
	var v735 int32
	_ = v735
	var v737 int64
	_ = v737
	var v739 int64
	_ = v739
	var v740 int64
	_ = v740
	var v742 int64
	_ = v742
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v751 int64
	_ = v751
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v767 int64
	_ = v767
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int64
	_ = v773
	var v774 int64
	_ = v774
	var v775 int64
	_ = v775
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v788 int32
	_ = v788
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v805 int64
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v816 int64
	_ = v816
	var v817 int64
	_ = v817
	var v821 int64
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v844 int64
	_ = v844
	var v846 int64
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int64
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v873 int64
	_ = v873
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v884 int64
	_ = v884
	var v890 int64
	_ = v890
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int64
	_ = v911
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v922 int32
	_ = v922
	var v925 int64
	_ = v925
	var v927 int32
	_ = v927
	var v931 int64
	_ = v931
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v959 int64
	_ = v959
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v984 int64
	_ = v984
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int64
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1007 int32
	_ = v1007
	var v1014 int32
	_ = v1014
	var v1021 int64
	_ = v1021
	var v1023 int64
	_ = v1023
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1069 int32
	_ = v1069
	v2 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(448)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
	v31 = F_killed_ptr(m, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v25 + int32(448)
	return v1069
L2:
	;
	return int32(0)
L3:
	;
	if v31 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = F_killed_ptr(m, v30)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 632, 4)))
	switch v47 {
	case 0:
		goto L14
	case 1:
		goto L10
	case 2:
		goto L15
	default:
		v1069 = int32(1)
		goto L1
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 304, 4))) = v35
	F_mi_check_print_error(m, v30, int32(8697854), v25+int32(304))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100864, 1))) = uint8(v43)
	v1069 = int32(1)
	goto L1
L9:
	;
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v1048 != 0 {
		goto L285
	} else {
		goto L286
	}
L10:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v392 != 0 {
		goto L94
	} else {
		goto L95
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 280, 4))) = v390
	goto L9
L12:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v343 != 0 {
		goto L89
	} else {
		goto L90
	}
L13:
	;
	goto L68
L14:
	;
	goto L44
L15:
	;
	v49 = l0 + int32(8)
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 440, 4)))
	v55 = F__mi_read_cache(m, v49, v25+int32(376), v52, v53, int32(1))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v55 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v1069 = int32(-1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v58
	v60 = int32(-1)
	v62 = l0 + int32(516)
	v66 = l0 + int32(560)
	v68 = F__mi_pack_get_block_info(m, v28, v62, v25+int32(376), v66, v60, v58)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if v68 != 0 {
		v1069 = v60
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	if v70 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	if v73 == v74+int64(7) {
		v1069 = v60
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 564, 4)))
	if base.Ui32(v70) < base.Ui32(v78) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L24
L26:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v135 = v133 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8))) = v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 440, 4)))
	v141 = F__mi_read_cache(m, v49, v25+int32(376), v135, v139, int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L2
	} else {
		goto L42
	}
L27:
	;
	v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v123 = v25 + int32(352)
	v125 = F_longlong10_to_str(m, v121, v123, int32(-10))
	mBase = m.M
	goto L40
L28:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 568, 4)))
	if base.Ui32(v80) < base.Ui32(v70) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v85 = F__mi_read_cache(m, v49, v82, v83, v70, int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L2
	} else {
		goto L30
	}
L30:
	;
	if v85 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v89 = v25 + int32(352)
	v91 = F_longlong10_to_str(m, v87, v89, int32(-10))
	mBase = m.M
	goto L34
L32:
	;
	goto L33
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v99)), 0, 1))) = uint8(v101)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v106 = F__mi_pack_rec_unpack(m, v28, v62, v103, v104, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 288, 4))) = v89
	F_mi_check_print_info(m, v30, int32(8509765), v25+int32(288))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	goto L26
L36:
	;
	if v106 == int32(0) {
		goto L12
	} else {
		goto L37
	}
L37:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v112 = v25 + int32(352)
	v114 = F_longlong10_to_str(m, v110, v112, int32(-10))
	mBase = m.M
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 272, 4))) = v112
	F_mi_check_print_info(m, v30, int32(8507536), v25+int32(272))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L26
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 260, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 256, 4))) = v70
	F_mi_check_print_info(m, v30, int32(8507634), v25+int32(256))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	goto L26
L42:
	;
	if v141 != 0 {
		v1069 = v60
		goto L1
	} else {
		goto L43
	}
L43:
	;
	goto L13
L44:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 272, 4)))
	if base.Ui32(v169+v170) <= base.Ui32(v168) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v193
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v195 != 0 {
		v205 = v193
		goto L58
	} else {
		goto L59
	}
L47:
	;
	if v170 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v177 = F__my_b_read(m, l0+int32(8), v167, v170)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L2
	} else {
		goto L53
	}
L50:
	;
	base.MemoryCopy(m, v167, v169, v170)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174 + v170
	goto L46
L53:
	;
	if v177 == int32(0) {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v181 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100808, 4))) = v182 | int32(4)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100864, 1))) = uint8(v186)
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8))) = v188 | int64(1048576)
	v1069 = int32(-1)
	goto L1
L58:
	;
	v206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 272, 4))))
	v207 = v205 + v206
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v207
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8))) = v207
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	if v211 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v193
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v197 == int32(0) {
		v205 = v193
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8))) = v200 + int64(1)
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v205 = v204
	goto L58
L61:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v212 == int32(0) {
		goto L9
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v219 != 0 {
		goto L44
	} else {
		goto L66
	}
L64:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 524, 4)))
	v217 = m.T0[v216].(func(*base.Module, int32, int32) int32)(m, v28, v210)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	v390 = v217
	goto L11
L66:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v220 == int32(0) {
		goto L44
	} else {
		goto L67
	}
L67:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 8))) = v224 + int64(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 8)))
	v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 272, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 8))) = v229 + v230
	goto L44
L68:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v255 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v1069 = v60
	goto L1
L70:
	;
	v258 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100864, 1))) = uint8(v258)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100812, 4))) = v258
	v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8))) = v263 | int64(1048576)
	v267 = m.G1
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(368))), 0, 4)))
	goto L73
L71:
	;
	goto L72
L72:
	;
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v273
	v278 = F__mi_pack_get_block_info(m, v28, v62, v25+int32(376), v66, int32(-1), v273)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L2
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(127)
	v1069 = v258
	goto L1
L74:
	;
	if v278 != 0 {
		v1069 = v60
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	if v280 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	if v283 == v284+int64(7) {
		v1069 = v60
		goto L1
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 564, 4)))
	if base.Ui32(v280) < base.Ui32(v288) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L78
L80:
	;
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v311 = v309 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8))) = v311
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 440, 4)))
	v317 = F__mi_read_cache(m, v49, v25+int32(376), v311, v315, int32(1))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L2
	} else {
		goto L87
	}
L81:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 568, 4)))
	if base.Ui32(v290) < base.Ui32(v280) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v295 = F__mi_read_cache(m, v49, v292, v293, v280, int32(1))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L2
	} else {
		goto L83
	}
L83:
	;
	if v295 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v298)), 0, 1))) = uint8(v300)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v305 = F__mi_pack_rec_unpack(m, v28, v62, v302, v303, v304)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L2
	} else {
		goto L85
	}
L85:
	;
	if v305 == int32(0) {
		goto L12
	} else {
		goto L86
	}
L86:
	;
	goto L80
L87:
	;
	if v317 == int32(0) {
		goto L68
	} else {
		goto L88
	}
L88:
	;
	goto L69
L89:
	;
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v356 = v353 + base.I64_extend_i32_u(v354)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v356
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8))) = v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 284, 4))) = v354
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v360 == int32(0) {
		goto L9
	} else {
		goto L92
	}
L90:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v344
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v346 == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8))) = v349 + int64(1)
	goto L89
L92:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 524, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32, int32) int32)(m, v28, v363)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L2
	} else {
		goto L93
	}
L93:
	;
	v390 = v366
	goto L11
L94:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 4)))
	v398 = int32(base.Ui32(v393)>>(uint(int32(9))%32)) & int32(1)
	goto L96
L95:
	;
	v398 = v2
	goto L96
L96:
	;
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8)))
	v400 = m.G1
	v402 = l0 + int32(560)
	v404 = l0 + int32(8)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v412 = v399
	v413 = v398
	v419 = v2
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 440, 4))) = int32(0)
	if v413 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v432 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8))) = v432 | int64(1048576)
	v439 = (v412 + int64(3)) & int64(4294967292)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v439
	v441 = v439
	goto L101
L100:
	;
	v441 = v412
	goto L101
L101:
	;
	v447 = int32(0)
	v448 = v441
	v449 = v413
	v454 = int32(1)
	v455 = v419
	goto L103
L102:
	;
	v1021 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v1023 = v1021 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v1023
	v412 = v1023
	v413 = int32(1)
	v419 = v1014
	goto L97
L103:
	;
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8)))
	if base.Ui64(v466) < base.Ui64(v448) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v947 = F__mi_rec_unpack(m, v28, v944, v945, v946)
	mBase = m.M
	if v947 != int32(-1) {
		goto L268
	} else {
		goto L269
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 8))) = v448
	goto L107
L106:
	;
	goto L107
L107:
	;
	if v448&int64(3) != int64(0) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2811, 1))))
	if v449 != 0 {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L110
L110:
	;
	if v447 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	v477 = v473 & int32(16)
	goto L113
L112:
	;
	v477 = int32(1)
	goto L113
L113:
	;
	if v477 == int32(0) {
		v1014 = v455
		goto L102
	} else {
		goto L114
	}
L114:
	;
	v481 = v25 + int32(352)
	v483 = F_longlong10_to_str(m, v448, v481, int32(-10))
	mBase = m.M
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 240, 4))) = v481
	F_mi_check_print_info(m, v30, int32(8507207), v25+int32(240))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L2
	} else {
		goto L116
	}
L116:
	;
	if v449 != 0 {
		v1014 = v455
		goto L102
	} else {
		goto L117
	}
L117:
	;
	goto L110
L118:
	;
	v516 = base.B2i32(v405 < int32(0)) | base.B2i32(v447 == int32(0))
	v519 = F__mi_read_cache(m, v404, v25+int32(376), v448, int32(20), v516|int32(2))
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L2
	} else {
		goto L124
	}
L119:
	;
	v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 592, 8)))
	if v448 != v492 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v495 = v25 + int32(352)
	v497 = F_longlong10_to_str(m, v448, v495, int32(-10))
	mBase = m.M
	goto L121
L121:
	;
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v500 = v25 + int32(320)
	v502 = F_longlong10_to_str(m, v498, v500, int32(-10))
	mBase = m.M
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 228, 4))) = v500
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 224, 4))) = v495
	F_mi_check_print_info(m, v30, int32(8507505), v25+int32(224))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L2
	} else {
		goto L123
	}
L123:
	;
	goto L118
L124:
	;
	if v519 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	if v447 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	goto L127
L127:
	;
	if v449 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L128:
	;
	v1069 = int32(-1)
	goto L1
L129:
	;
	goto L130
L130:
	;
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v526 = v25 + int32(352)
	v528 = F_longlong10_to_str(m, v524, v526, int32(-10))
	mBase = m.M
	goto L131
L131:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 212, 4))) = v529
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 208, 4))) = v526
	F_mi_check_print_info(m, v30, int32(8882118), v25+int32(208))
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L2
	} else {
		goto L132
	}
L132:
	;
	v1014 = v455
	goto L102
L133:
	;
	v562 = F__mi_get_block_info(m, v25+int32(376), int32(-1), v448)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L2
	} else {
		goto L141
	}
L134:
	;
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v539 != 0 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	F_mi_check_print_info(m, v30, int32(8638712), int32(0))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L2
	} else {
		goto L136
	}
L136:
	;
	v544 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100864, 1))) = uint8(v544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100812, 4))) = v544
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8))) = v549 | int64(1048576)
	v553 = m.G1
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553+int32(368))), 0, 4)))
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = int32(127)
	v1069 = v544
	goto L1
L138:
	;
	if v935 != 0 {
		v447 = v943
		v448 = v931
		v449 = v932
		v454 = v935
		v455 = v936
		goto L103
	} else {
		goto L267
	}
L139:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 404, 4)))
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v646 = v642 + base.I32_wrap_i64(v643-v448)
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 284, 4)))
	v649 = v562 & int32(4)
	if v649 != 0 {
		goto L163
	} else {
		goto L164
	}
L140:
	;
	if v449 != 0 {
		goto L147
	} else {
		goto L148
	}
L141:
	;
	if v562&int32(40) != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	if v562&int32(1) == int32(0) {
		goto L139
	} else {
		goto L143
	}
L143:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 276, 4)))
	if base.Ui32(v570) < base.Ui32(v571) {
		goto L140
	} else {
		goto L144
	}
L144:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 280, 4)))
	if base.Ui32(v570) <= base.Ui32(v573) {
		goto L139
	} else {
		goto L145
	}
L145:
	;
	goto L140
L146:
	;
	if v447 != 0 {
		v1014 = v455
		goto L102
	} else {
		goto L153
	}
L147:
	;
	v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	if v576&int64(268435456) == int64(0) {
		goto L146
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 376, 1))))
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 377, 1))))
	v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 378, 1))))
	v585 = v25 + int32(352)
	v587 = F_longlong10_to_str(m, v448, v585, int32(-10))
	mBase = m.M
	goto L151
L150:
	;
	goto L149
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 204, 4))) = v585
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 200, 4))) = v583
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 196, 4))) = v582
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 192, 4))) = v581
	F_mi_check_print_info(m, v30, int32(8681047), v25+int32(192))
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L2
	} else {
		goto L152
	}
L152:
	;
	goto L146
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 440, 4))) = int32(0)
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 380, 1))))
	if base.Ui32((v603-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v636 = int64(4)
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v637 = v636 + v448
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v637
	v931 = v637
	v932 = int32(1)
	v935 = v454
	v936 = v455
	v943 = int32(0)
	goto L138
L155:
	;
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 384, 1))))
	if base.Ui32((v611-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v636 = int64(8)
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 388, 1))))
	if base.Ui32((v619-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		v636 = int64(12)
		goto L154
	} else {
		goto L157
	}
L157:
	;
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 392, 1))))
	if base.Ui32((v628-int32(1))&int32(255)) < base.Ui32(int32(13)) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v635 = int64(16)
	goto L160
L159:
	;
	v635 = int64(20)
	goto L160
L160:
	;
	v636 = v635
	goto L154
L161:
	;
	v925 = v448 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v925
	v927 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 440, 4))) = v927
	v931 = v925
	v932 = int32(1)
	v935 = v454
	v936 = v455
	v943 = v927
	goto L138
L162:
	;
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v562&int32(20) != 0 {
		goto L194
	} else {
		goto L195
	}
L163:
	;
	if base.Ui32(v646) < base.Ui32(v647) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	if base.Ui32(v647) <= base.Ui32(v646) {
		goto L184
	} else {
		goto L185
	}
L166:
	;
	if v447 != 0 {
		v1014 = v455
		goto L102
	} else {
		goto L183
	}
L167:
	;
	if v449 != 0 {
		goto L166
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v662 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 424, 8)))
	if v662 != int64(-1) {
		goto L174
	} else {
		goto L175
	}
L170:
	;
	v652 = v25 + int32(352)
	v654 = F_longlong10_to_str(m, v448, v652, int32(-10))
	mBase = m.M
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 164, 4))) = v652
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 160, 4))) = v642
	F_mi_check_print_info(m, v30, int32(8506926), v25+int32(160))
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L2
	} else {
		goto L172
	}
L172:
	;
	goto L166
L173:
	;
	if v449 != 0 {
		goto L166
	} else {
		goto L180
	}
L174:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v666 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 40, 8)))
	if base.Ui64(v666) <= base.Ui64(v662) {
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 432, 8)))
	if v668 == int64(-1) {
		goto L162
	} else {
		goto L178
	}
L177:
	;
	goto L176
L178:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v672 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 40, 8)))
	if base.Ui64(v668) < base.Ui64(v672) {
		goto L162
	} else {
		goto L179
	}
L179:
	;
	goto L173
L180:
	;
	v676 = v25 + int32(352)
	v678 = F_longlong10_to_str(m, v448, v676, int32(-10))
	mBase = m.M
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 176, 4))) = v676
	F_mi_check_print_info(m, v30, int32(8507387), v25+int32(176))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L2
	} else {
		goto L182
	}
L182:
	;
	goto L166
L183:
	;
	goto L161
L184:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 280, 4)))
	if base.Ui32(v642) <= base.Ui32(v687+int32(48)) {
		goto L162
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	if v449 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L186
L188:
	;
	v694 = v25 + int32(352)
	v696 = F_longlong10_to_str(m, v448, v694, int32(-10))
	mBase = m.M
	goto L191
L189:
	;
	goto L190
L190:
	;
	if v447 == int32(0) {
		goto L161
	} else {
		goto L193
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4))) = v694
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v646
	F_mi_check_print_info(m, v30, int32(8681091), v25+int32(32))
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L2
	} else {
		goto L192
	}
L192:
	;
	goto L190
L193:
	;
	v1014 = v455
	goto L102
L194:
	;
	if v707&int32(255) != 0 {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L196
L196:
	;
	if v707&int32(255) != 0 {
		goto L209
	} else {
		goto L210
	}
L197:
	;
	if v447 != 0 {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	if v649 == int32(0) {
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v714 == int32(0) {
		goto L197
	} else {
		goto L200
	}
L200:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 16, 8))) = v718 + base.I64_extend_i32_u(v642)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v723 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 8, 8)))
	v724 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 8, 8))) = v723 + v724
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8))) = v727 + v724
	goto L197
L201:
	;
	F_mi_check_print_info(m, v30, int32(8580985), int32(0))
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L2
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	if v449 != 0 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	v1014 = v455
	goto L102
L205:
	;
	v743 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 440, 4))) = v743
	v931 = v742
	v932 = v449
	v935 = v454
	v936 = v455
	v943 = v743
	goto L138
L206:
	;
	v737 = v448 + int64(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v737
	v742 = v737
	goto L205
L207:
	;
	goto L208
L208:
	;
	v739 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v740 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 404, 4))))
	v742 = v739 + v740
	goto L205
L209:
	;
	if v447 != 0 {
		v799 = v454
		v800 = v455
		goto L212
	} else {
		goto L213
	}
L210:
	;
	v748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v748 == int32(0) {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v751 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 8))) = v751 + int64(1)
	goto L209
L212:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 400, 4)))
	if base.Ui32(v799) <= base.Ui32(v801-int32(1)) {
		goto L231
	} else {
		goto L232
	}
L213:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4))) = v755
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8))) = v448
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v758 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1152, 8))) = v767 + v643
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 312, 4)))
	if v770 != 0 {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v767 = base.I64_extend_i32_u(v642)
	goto L214
L216:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v448
	goto L215
L217:
	;
	goto L218
L218:
	;
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2809, 1))))
	if v763&int32(2) != 0 {
		v767 = int64(1)
		goto L214
	} else {
		goto L219
	}
L219:
	;
	goto L215
L220:
	;
	v771 = F_mi_alloc_rec_buff(m, v28, v755, v402)
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L2
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v799 = v755
	v800 = v798
	goto L212
L223:
	;
	if v771 != 0 {
		v799 = v755
		v800 = v771
		goto L212
	} else {
		goto L224
	}
L224:
	;
	v773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 8)))
	v774 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4))))
	v775 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v777 = v25 + int32(352)
	v779 = F_longlong10_to_str(m, v775, v777, int32(-10))
	mBase = m.M
	goto L225
L225:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 396, 4)))
	if base.Ui64(v774) <= base.Ui64(v773) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 148, 4))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 144, 4))) = v777
	F_mi_check_print_error(m, v30, int32(8866716), v25+int32(144))
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L2
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4))) = v780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4))) = v777
	F_mi_check_print_info(m, v30, int32(8680955), v25+int32(128))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L2
	} else {
		goto L230
	}
L229:
	;
	v1069 = int32(1)
	goto L1
L230:
	;
	v1014 = int32(0)
	goto L102
L231:
	;
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v807 = v25 + int32(352)
	v809 = F_longlong10_to_str(m, v805, v807, int32(-10))
	mBase = m.M
	goto L234
L232:
	;
	goto L233
L233:
	;
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v817 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	if base.Ui64(v816) < base.Ui64(v817+base.I64_extend_i32_u(v801)) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 112, 4))) = v807
	F_mi_check_print_info(m, v30, int32(8681145), v25+int32(112))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L2
	} else {
		goto L235
	}
L235:
	;
	v1014 = v800
	goto L102
L236:
	;
	v821 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v823 = v25 + int32(352)
	v825 = F_longlong10_to_str(m, v821, v823, int32(-10))
	mBase = m.M
	goto L239
L237:
	;
	goto L238
L238:
	;
	v834 = base.I32_wrap_i64(v817 - v448)
	v835 = int32(20) - v834
	if base.Ui32(v835) < base.Ui32(v801) {
		goto L245
	} else {
		goto L246
	}
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = v823
	F_mi_check_print_info(m, v30, int32(8507429), v25+int32(48))
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L2
	} else {
		goto L240
	}
L240:
	;
	v1014 = v800
	goto L102
L241:
	;
	v908 = v25 + int32(320)
	v910 = F_longlong10_to_str(m, v868, v908, int32(-10))
	mBase = m.M
	goto L264
L242:
	;
	v890 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v892 = v25 + int32(352)
	v894 = F_longlong10_to_str(m, v890, v892, int32(-10))
	mBase = m.M
	goto L261
L243:
	;
	v866 = v865 + v863
	v867 = v862 - v865
	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 424, 8)))
	if v868 != int64(-1) {
		goto L255
	} else {
		goto L256
	}
L244:
	;
	v858 = F__mi_read_cache(m, v404, v856, v857, v854, v516)
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L2
	} else {
		goto L253
	}
L245:
	;
	v837 = v835
	goto L247
L246:
	;
	v837 = v801
	goto L247
L247:
	;
	if v837 == int32(0) {
		v854 = v801
		v855 = v799
		v856 = v800
		v857 = v817
		goto L244
	} else {
		goto L248
	}
L248:
	;
	if v837 != 0 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	base.MemoryCopy(m, v800, v25+int32(376)+v834, v837)
	goto L251
L250:
	;
	goto L251
L251:
	;
	v844 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8)))
	v846 = v844 + base.I64_extend_i32_u(v837)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 416, 8))) = v846
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 400, 4)))
	v849 = v848 - v837
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 400, 4))) = v849
	v851 = v837 + v800
	v852 = v799 - v837
	if v849 != 0 {
		v854 = v849
		v855 = v852
		v856 = v851
		v857 = v846
		goto L244
	} else {
		goto L252
	}
L252:
	;
	v862 = v852
	v863 = v851
	v865 = int32(0)
	goto L243
L253:
	;
	if v858 != 0 {
		goto L242
	} else {
		goto L254
	}
L254:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 400, 4)))
	v862 = v855
	v863 = v856
	v865 = v860
	goto L243
L255:
	;
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.Ui64(v884) < base.Ui64(v868+int64(20)) {
		goto L241
	} else {
		goto L260
	}
L256:
	;
	if v867 == int32(0) {
		goto L255
	} else {
		goto L257
	}
L257:
	;
	v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v875 = v25 + int32(352)
	v877 = F_longlong10_to_str(m, v873, v875, int32(-10))
	mBase = m.M
	goto L258
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = v875
	F_mi_check_print_info(m, v30, int32(8507233), v25-int32(-64))
	mBase = m.M
	v883 = m.ExcPending
	if v883 != 0 {
		goto L2
	} else {
		goto L259
	}
L259:
	;
	v1014 = v866
	goto L102
L260:
	;
	v931 = v868
	v932 = v449
	v935 = v867
	v936 = v866
	v943 = v447 + int32(1)
	goto L138
L261:
	;
	v895 = m.G1
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895+int32(368))), 0, 4)))
	goto L262
L262:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 4))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4))) = v892
	F_mi_check_print_info(m, v30, int32(8681194), v25+int32(96))
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L2
	} else {
		goto L263
	}
L263:
	;
	v1014 = v856
	goto L102
L264:
	;
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v913 = v25 + int32(352)
	v915 = F_longlong10_to_str(m, v911, v913, int32(-10))
	mBase = m.M
	goto L265
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4))) = v913
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 4))) = v908
	F_mi_check_print_info(m, v30, int32(8507826), v25+int32(80))
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L2
	} else {
		goto L266
	}
L266:
	;
	v1014 = v866
	goto L102
L267:
	;
	goto L104
L268:
	;
	v950 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v950 != 0 {
		goto L271
	} else {
		goto L272
	}
L269:
	;
	goto L270
L270:
	;
	if v932 != 0 {
		v1014 = v936
		goto L102
	} else {
		goto L282
	}
L271:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 524, 4)))
	v954 = m.T0[v953].(func(*base.Module, int32, int32) int32)(m, v28, v951)
	mBase = m.M
	v955 = m.ExcPending
	if v955 != 0 {
		goto L2
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	v959 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2808, 8)))
	if base.B2i32(v932 == int32(0))&base.B2i32(v959&int64(918016) == int64(0)) != 0 {
		goto L9
	} else {
		goto L275
	}
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 280, 4))) = v954
	goto L273
L275:
	;
	v965 = int32(0)
	if v959&int64(32768) == int64(0) {
		v977 = v965
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	v981 = F__mi_rec_check(m, v28, v978, v979, v980, v977)
	mBase = m.M
	if v981 == int32(0) {
		goto L9
	} else {
		goto L279
	}
L277:
	;
	v970 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1226, 1))))
	if v970 == int32(0) {
		v977 = v965
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 520, 4)))
	v977 = base.B2i32(v974 != int32(0))
	goto L276
L279:
	;
	v984 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v986 = v25 + int32(352)
	v988 = F_longlong10_to_str(m, v984, v986, int32(-10))
	mBase = m.M
	goto L280
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v986
	F_mi_check_print_info(m, v30, int32(8507602), v25+int32(16))
	mBase = m.M
	v994 = m.ExcPending
	if v994 != 0 {
		goto L2
	} else {
		goto L281
	}
L281:
	;
	v1014 = v936
	goto L102
L282:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1176, 8)))
	v998 = v25 + int32(352)
	v1000 = F_longlong10_to_str(m, v996, v998, int32(-10))
	mBase = m.M
	goto L283
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v998
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v995 + int32(1)
	F_mi_check_print_info(m, v30, int32(8507561), v25)
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L2
	} else {
		goto L284
	}
L284:
	;
	v1014 = v936
	goto L102
L285:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 748, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 748, 4))) = v1049 + v1050
	goto L287
L286:
	;
	goto L287
L287:
	;
	v1053 = int32(0)
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 101584, 4)))
	if v1054 == v1053 {
		v1069 = v1053
		goto L1
	} else {
		goto L288
	}
L288:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v1059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2810, 1))))
	if v1059&int32(4) != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
	v1063 = v1062
	goto L291
L290:
	;
	v1063 = int32(-1)
	goto L291
L291:
	;
	v1064 = m.T0[v1054].(func(*base.Module, int32, int32, int32) int32)(m, v28, v1058, v1063)
	mBase = m.M
	v1065 = m.ExcPending
	if v1065 != 0 {
		goto L2
	} else {
		goto L292
	}
L292:
	;
	v1069 = v1053
	goto L1
}
func F_sort_write_record(m *base.Module, l0 int32) int32 {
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
	var v20 int32
	_ = v20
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
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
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
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v188 int64
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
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
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v348 int32
	_ = v348
	var v349 int64
	_ = v349
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v380 int64
	_ = v380
	var v382 int64
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	v13 = m.G0
	v15 = v13 - int32(112)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1224, 1))))
	if v20 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(112)
	return v398
L2:
	;
	v365 = int32(0)
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1225, 1))))
	if v366 == v365 {
		v398 = v365
		goto L1
	} else {
		goto L106
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 4)))
	switch v24 {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	default:
		goto L2
	}
L4:
	;
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v344 + base.I64_extend_i32_u(v343)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 80, 8))) = v349 + int64(1)
	goto L2
L5:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 272, 4)))
	v343 = v337
	goto L4
L6:
	;
	v343 = v275 + v218
	goto L4
L7:
	;
	v398 = int32(1)
	goto L1
L8:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v218
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 1))))
	v222 = v15 + int32(96)
	if base.Ui32(v218) <= base.Ui32(int32(253)) {
		goto L62
	} else {
		goto L63
	}
L9:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	if v56 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 420, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 272, 4)))
	if base.Ui32(v27+v28) <= base.Ui32(v26) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if v28 == int32(0) {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v39 = F__my_b_write(m, v19+int32(376), v25, v28)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	if v28 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	base.MemoryCopy(m, v27, v25, v28)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4))) = v34 + v28
	goto L5
L18:
	;
	return int32(0)
L19:
	;
	if v39 == int32(0) {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
	goto L21
L21:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v49
	F_mi_check_print_error(m, v18, int32(8638779), v15+int32(16))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L7
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4))) = v137
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 524, 4)))
	v146 = m.T0[v145].(func(*base.Module, int32, int32) int32)(m, v19, v144)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L18
	} else {
		goto L45
	}
L24:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v137 = v59
	v142 = v23
	goto L23
L25:
	;
	goto L26
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 272, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v62 = int32(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 312, 4)))
	if v67 == v62 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v137 = v131 + int32(24)
	v142 = v136
	goto L23
L28:
	;
	v116 = v60 + v113 + int32(92)
	v117 = base.I64_extend_i32_u(v116)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8)))
	if base.Ui64(v117) <= base.Ui64(v118) {
		goto L40
	} else {
		goto L41
	}
L29:
	;
	v113 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	v74 = v73
	v78 = v62
	v79 = v67 * int32(12)
	goto L32
L32:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v81 = v61 + v80
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 4)))
	switch v85 - int32(1) {
	case 0:
		goto L38
	case 1:
		goto L37
	case 2:
		goto L36
	case 3:
		goto L35
	default:
		v98 = int32(0)
		goto L34
	}
L33:
	;
	v113 = v104
	goto L28
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(8))), 0, 4))) = v98
	v102 = int32(12)
	v104 = v98 + v78
	v106 = v79 - v102
	if v106 != 0 {
		v74 = v74 + v102
		v78 = v104
		v79 = v106
		goto L32
	} else {
		goto L39
	}
L35:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v98 = v97
	goto L34
L36:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(2))), 0, 1))))
	v98 = v90 | v93<<(uint(int32(16))%32)
	goto L34
L37:
	;
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 2))))
	v98 = v89
	goto L34
L38:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v98 = v88
	goto L34
L39:
	;
	goto L33
L40:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v131 = v120
	goto L27
L41:
	;
	goto L42
L42:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997540, 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v125 = F_my_realloc(m, v123, v116, int32(208))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L18
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = v125
	if v125 == int32(0) {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v117
	v131 = v125
	goto L27
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 280, 4))) = v146
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	v150 = F__mi_rec_pack(m, v19, v137, v149)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4))) = v150
	v155 = v150
	goto L46
L46:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 284, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 308, 4))) = v167 | int32(256)
	v177 = v155 + base.B2i32(base.Ui32(int32(65516)) < base.Ui32(v155)) + int32(3)
	if base.Ui32(v166) < base.Ui32(v177) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L2
L48:
	;
	v179 = v177
	goto L50
L49:
	;
	v179 = v166
	goto L50
L50:
	;
	v183 = (v179 + int32(3)) & int32(-4)
	if base.Ui32(int32(16777212)) <= base.Ui32(v183) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v186 = int32(16777212)
	goto L53
L52:
	;
	v186 = v183
	goto L53
L53:
	;
	v187 = base.I64_extend_i32_u(v186)
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
	v196 = F__mi_write_part_record(m, v19, int64(0), v186, v187+v188, v15+int32(104), v15+int32(108), v15+int32(96))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L18
	} else {
		goto L54
	}
L54:
	;
	if v196 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v198 = m.G1
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(368))), 0, 4)))
	goto L58
L56:
	;
	goto L57
L57:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 8))) = v209 + v187
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 80, 8))) = v213 + int64(1)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
	if v217 != 0 {
		v155 = v217
		goto L46
	} else {
		goto L60
	}
L58:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v202
	F_mi_check_print_error(m, v18, int32(8638779), v15+int32(32))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L18
	} else {
		goto L59
	}
L59:
	;
	goto L7
L60:
	;
	goto L47
L61:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 312, 4)))
	if v246 != 0 {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v218)
	v244 = int32(1)
	goto L61
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(v218) <= base.Ui32(int32(65535)) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 1, 2))) = uint16(v218)
	v230 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v230)
	v244 = int32(3)
	goto L61
L66:
	;
	goto L67
L67:
	;
	v233 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v233)
	if v220 == int32(1) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 1, 2))) = uint16(v218)
	v239 = int32(base.Ui32(v218) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 3, 1))) = uint8(v239)
	v244 = int32(4)
	goto L61
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 1, 4))) = v218
	v244 = int32(5)
	goto L61
L71:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 1))))
	v250 = v15 + int32(96) + v244
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 288, 4)))
	if base.Ui32(v251) <= base.Ui32(int32(253)) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v275 = v244
	goto L73
L73:
	;
	v277 = v19 + int32(376)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 420, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	if base.Ui32(v279+v275) <= base.Ui32(v278) {
		goto L86
	} else {
		goto L87
	}
L74:
	;
	v275 = v273 + v244
	goto L73
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v251)
	v273 = int32(1)
	goto L74
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v251) <= base.Ui32(int32(65535)) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 2))) = uint16(v251)
	v259 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v259)
	v273 = int32(3)
	goto L74
L79:
	;
	goto L80
L80:
	;
	v262 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v262)
	if v247 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 2))) = uint16(v251)
	v268 = int32(base.Ui32(v251) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 3, 1))) = uint8(v268)
	v273 = int32(4)
	goto L74
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 4))) = v251
	v273 = int32(5)
	goto L74
L84:
	;
	v312 = m.G1
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(368))), 0, 4)))
	goto L104
L85:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 420, 4)))
	if base.Ui32(v218+v295) <= base.Ui32(v297) {
		goto L95
	} else {
		goto L96
	}
L86:
	;
	if v275 == int32(0) {
		v295 = v279
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v292 = F__my_b_write(m, v277, v15+int32(96), v275)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L18
	} else {
		goto L93
	}
L89:
	;
	if v275 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	base.MemoryCopy(m, v279, v15+int32(96), v275)
	goto L92
L91:
	;
	goto L92
L92:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	v288 = v287 + v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4))) = v288
	v295 = v288
	goto L85
L93:
	;
	if v292 != 0 {
		goto L84
	} else {
		goto L94
	}
L94:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	v295 = v294
	goto L85
L95:
	;
	if v218 == int32(0) {
		goto L6
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v306 = F__my_b_write(m, v277, v296, v218)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L18
	} else {
		goto L102
	}
L98:
	;
	if v218 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	base.MemoryCopy(m, v295, v296, v218)
	goto L101
L100:
	;
	goto L101
L101:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 416, 4))) = v303 + v218
	goto L6
L102:
	;
	if v306 == int32(0) {
		goto L6
	} else {
		goto L103
	}
L103:
	;
	goto L84
L104:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v316
	F_mi_check_print_error(m, v18, int32(8638779), v15+int32(48))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L18
	} else {
		goto L105
	}
L105:
	;
	goto L7
L106:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 8))) = v370 + int64(1)
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2811, 1))))
	if v374&int32(128) == int32(0) {
		v398 = v365
		goto L1
	} else {
		goto L107
	}
L107:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 8)))
	v382 = base.I64_rem_u_s(v380, int64(100000))
	if v382 != int64(0) {
		v398 = v365
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v386 = v15 - int32(-64)
	v388 = F_longlong10_to_str(m, v380, v386, int32(-10))
	mBase = m.M
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v386
	F_printf(m, int32(8929454), v15)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L18
	} else {
		goto L110
	}
L110:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	v395 = F_fflush(m, v394)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L18
	} else {
		goto L111
	}
L111:
	;
	v398 = v365
	goto L1
}
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l2
	if l1 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v11 = l0
		v12 = l1
		v13 = v10
		for {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v16)
			if v16 != 0 {
				v18 = int32(1)
				v11 = v11 + v18
				v12 = v12 + v18
				continue
			} else {
			}
			v23 = v13 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			if v25 != 0 {
				v12 = v25
				v13 = v23
				continue
			} else {
				break
			}
			break
		}
		v26 = v11
	} else {
		v26 = l0
	}
	v31 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v31)
	return v26
}
