package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_TIME_set_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	if l1 == int32(0) {
		return int32(0)
	} else {
		v10 = F_strlen(m, l1)
		mBase = m.M
		v12 = base.B2i32(v10 < int32(32))
		if l0 == int32(0) {
			v28 = v12
		} else {
			if int32(31) < v10 {
				v28 = v12
			} else {
				v17 = int32(1)
				v19 = v10 + v17
				if v19 != 0 {
					base.MemoryCopy(m, l0, l1, v19)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v10
				if v19 == int32(14) {
					v26 = int32(23)
				} else {
					v26 = int32(24)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v26
				v28 = v17
			}
		}
		return v28
	}
}
func F_wolfSSL_ASN1_get_object(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v246 int32
	_ = v246
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 1))) = uint8(v6)
	v19 = int32(128)
	if l0 == v6 {
		v291 = v19
	} else {
		if l4 <= int32(0) {
			v291 = v19
		} else {
			if l3 == int32(0) {
				v291 = v19
			} else {
				if l2 == int32(0) {
					v291 = v19
				} else {
					if l1 == int32(0) {
						v291 = v19
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v30 == int32(0) {
							v291 = v19
						} else {
							v34 = v11 + int32(12)
							v36 = v11 + int32(7)
							v39 = int32(-173)
							if v30 == int32(0) {
								v57 = v39
							} else {
								if v34 == int32(0) {
									v57 = v39
								} else {
									if v36 == int32(0) {
										v57 = v39
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
										v49 = v47 + int32(1)
										if base.Ui32(l4) < base.Ui32(v49) {
											v57 = int32(-132)
										} else {
											v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v47)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v52)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v49
											v57 = int32(0)
										}
									}
								}
							}
							if v57 != 0 {
								v291 = v19
							} else {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v61 = v11 + int32(12)
								v63 = v11 + int32(8)
								v64 = int32(0)
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v64
								v76 = int32(-132)
								v78 = v73 + int32(1)
								if base.Ui32(l4) < base.Ui32(v78) {
									v246 = v76
									v265 = v246
								} else {
									v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v73)), 0, 1))))
									v82 = base.I32_extend8_s(v81)
									if int32(0) <= v82 {
										v222 = v81
										v225 = v78
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v225
										if v222 == int32(0) {
											v265 = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v222
											v246 = v222
											v265 = v246
										}
									} else {
										v86 = v81 & int32(127)
										if v82 != int32(-128) {
											if v86 == int32(1) {
												v105 = v78 + v86
												if base.Ui32(l4) < base.Ui32(v105) {
													v246 = v76
													v265 = v246
												} else {
													v107 = int32(128)
													v108 = v105
													v109 = int32(3)
													v110 = v81 & v109
													if base.Ui32(v109) <= base.Ui32(v86-int32(1)) {
														v117 = v81 & int32(124)
														v120 = v73 + v117 + int32(1)
														v126 = v117
														for {
															v135 = v126 - int32(4)
															if v135 != 0 {
																v126 = v135
																continue
															} else {
																break
															}
															break
														}
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v120-int32(4))), 0, 4)))
														v145 = int32(8)
														v149 = int32(base.Ui32((v139^base.I32_rotr(v139, int32(16)))&int32(-16711936))>>(uint(v145)%32)) ^ base.I32_rotr(v139, v145)
														if v110 == int32(0) {
															v192 = v149
														} else {
															v157 = v149
															v160 = v120
															v171 = v157
															v172 = v59 + v160
															v173 = v110
															for {
																v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
																v182 = v179 | v171<<(uint(int32(8))%32)
																v183 = int32(1)
																v186 = v173 - v183
																if v186 != 0 {
																	v171 = v182
																	v172 = v172 + v183
																	v173 = v186
																	continue
																} else {
																	break
																}
																break
															}
															v192 = v182
														}
													} else {
														v157 = int32(0)
														v160 = v78
														v171 = v157
														v172 = v59 + v160
														v173 = v110
														for {
															v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
															v182 = v179 | v171<<(uint(int32(8))%32)
															v183 = int32(1)
															v186 = v173 - v183
															if v186 != 0 {
																v171 = v182
																v172 = v172 + v183
																v173 = v186
																continue
															} else {
																break
															}
															break
														}
														v192 = v182
													}
													v205 = v192
													v208 = v108
													v211 = v107
													v213 = int32(-140)
													if v205 < int32(0) {
														v246 = v213
														v265 = v246
													} else {
														if base.Ui32(v205) < base.Ui32(v211) {
															v246 = v213
															v265 = v246
														} else {
															v222 = v205
															v225 = v208
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v225
															if v222 == int32(0) {
																v265 = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v222
																v246 = v222
																v265 = v246
															}
														}
													}
												}
											} else {
												if base.Ui32(int32(4)) < base.Ui32(v86) {
													v265 = int32(-140)
												} else {
													v100 = int32(1) << (uint(v86<<(uint(int32(3))%32)-int32(8)) % 32)
													v101 = v78 + v86
													if base.Ui32(l4) < base.Ui32(v101) {
														v246 = v76
														v265 = v246
													} else {
														if v86 != 0 {
															v107 = v100
															v108 = v101
															v109 = int32(3)
															v110 = v81 & v109
															if base.Ui32(v109) <= base.Ui32(v86-int32(1)) {
																v117 = v81 & int32(124)
																v120 = v73 + v117 + int32(1)
																v126 = v117
																for {
																	v135 = v126 - int32(4)
																	if v135 != 0 {
																		v126 = v135
																		continue
																	} else {
																		break
																	}
																	break
																}
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v120-int32(4))), 0, 4)))
																v145 = int32(8)
																v149 = int32(base.Ui32((v139^base.I32_rotr(v139, int32(16)))&int32(-16711936))>>(uint(v145)%32)) ^ base.I32_rotr(v139, v145)
																if v110 == int32(0) {
																	v192 = v149
																} else {
																	v157 = v149
																	v160 = v120
																	v171 = v157
																	v172 = v59 + v160
																	v173 = v110
																	for {
																		v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
																		v182 = v179 | v171<<(uint(int32(8))%32)
																		v183 = int32(1)
																		v186 = v173 - v183
																		if v186 != 0 {
																			v171 = v182
																			v172 = v172 + v183
																			v173 = v186
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v192 = v182
																}
															} else {
																v157 = int32(0)
																v160 = v78
																v171 = v157
																v172 = v59 + v160
																v173 = v110
																for {
																	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
																	v182 = v179 | v171<<(uint(int32(8))%32)
																	v183 = int32(1)
																	v186 = v173 - v183
																	if v186 != 0 {
																		v171 = v182
																		v172 = v172 + v183
																		v173 = v186
																		continue
																	} else {
																		break
																	}
																	break
																}
																v192 = v182
															}
															v205 = v192
															v208 = v108
															v211 = v107
														} else {
															v205 = int32(0)
															v208 = v78
															v211 = v100
														}
														v213 = int32(-140)
														if v205 < int32(0) {
															v246 = v213
															v265 = v246
														} else {
															if base.Ui32(v205) < base.Ui32(v211) {
																v246 = v213
																v265 = v246
															} else {
																v222 = v205
																v225 = v208
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v225
																if v222 == int32(0) {
																	v265 = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v222
																	v246 = v222
																	v265 = v246
																}
															}
														}
													}
												}
											}
										} else {
											v100 = v64
											v101 = v78 + v86
											if base.Ui32(l4) < base.Ui32(v101) {
												v246 = v76
												v265 = v246
											} else {
												if v86 != 0 {
													v107 = v100
													v108 = v101
													v109 = int32(3)
													v110 = v81 & v109
													if base.Ui32(v109) <= base.Ui32(v86-int32(1)) {
														v117 = v81 & int32(124)
														v120 = v73 + v117 + int32(1)
														v126 = v117
														for {
															v135 = v126 - int32(4)
															if v135 != 0 {
																v126 = v135
																continue
															} else {
																break
															}
															break
														}
														v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v120-int32(4))), 0, 4)))
														v145 = int32(8)
														v149 = int32(base.Ui32((v139^base.I32_rotr(v139, int32(16)))&int32(-16711936))>>(uint(v145)%32)) ^ base.I32_rotr(v139, v145)
														if v110 == int32(0) {
															v192 = v149
														} else {
															v157 = v149
															v160 = v120
															v171 = v157
															v172 = v59 + v160
															v173 = v110
															for {
																v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
																v182 = v179 | v171<<(uint(int32(8))%32)
																v183 = int32(1)
																v186 = v173 - v183
																if v186 != 0 {
																	v171 = v182
																	v172 = v172 + v183
																	v173 = v186
																	continue
																} else {
																	break
																}
																break
															}
															v192 = v182
														}
													} else {
														v157 = int32(0)
														v160 = v78
														v171 = v157
														v172 = v59 + v160
														v173 = v110
														for {
															v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
															v182 = v179 | v171<<(uint(int32(8))%32)
															v183 = int32(1)
															v186 = v173 - v183
															if v186 != 0 {
																v171 = v182
																v172 = v172 + v183
																v173 = v186
																continue
															} else {
																break
															}
															break
														}
														v192 = v182
													}
													v205 = v192
													v208 = v108
													v211 = v107
												} else {
													v205 = int32(0)
													v208 = v78
													v211 = v100
												}
												v213 = int32(-140)
												if v205 < int32(0) {
													v246 = v213
													v265 = v246
												} else {
													if base.Ui32(v205) < base.Ui32(v211) {
														v246 = v213
														v265 = v246
													} else {
														v222 = v205
														v225 = v208
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v225
														if v222 == int32(0) {
															v265 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v222
															v246 = v222
															v265 = v246
														}
													}
												}
											}
										}
									}
								}
								if v265 < int32(0) {
									v291 = v19
								} else {
									v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v268 & int32(31)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v268 & int32(192)
									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v275
									v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v277 + v278
									v282 = v268 & int32(32)
									if l4-v277 < v275 {
										v287 = v282 | int32(128)
									} else {
										v287 = v282
									}
									v291 = v287
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v291
}
func F_wolfssl_asn1_obj_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	v3 = l2
	v5 = int32(0)
	if l0 == v5 {
		v172 = v5
		return v172
	} else {
		if l1 == int32(0) {
			v172 = v5
			return v172
		} else {
			if v3 == int32(0) {
				v172 = v5
				return v172
			} else {
				if l3 != 0 {
					if base.Ui32(v3) < base.Ui32(int32(128)) {
						v71 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v3) {
							v45 = int32(4)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v3) {
								v45 = int32(3)
							} else {
								if base.Ui32(v3) < base.Ui32(int32(256)) {
									v44 = int32(1)
								} else {
									v44 = int32(2)
								}
								v45 = v44
							}
						}
						v71 = v45 + int32(1)
					}
					v79 = v71 + int32(1)
				} else {
					v79 = int32(0)
				}
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v80 != 0 {
					F_wolfSSL_Free(m, v80)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
						v89 = v87 & int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v89)
						v91 = v3 + v79
						v92 = F_wolfSSL_Malloc(m, v91)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92
							if v92 == int32(0) {
								return int32(0)
							} else {
								if l3 != 0 {
									v99 = int32(6)
									v100 = int32(0)
									if v92 == v100 {
										if base.Ui32(v3) < base.Ui32(int32(128)) {
										} else {
											v116 = int32(1)
											v117 = v100
											if base.Ui32(int32(16777215)) < base.Ui32(v3) {
												v129 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v3) {
													v129 = int32(3)
												} else {
													if base.Ui32(v3) < base.Ui32(int32(256)) {
														v128 = int32(1)
													} else {
														v128 = int32(2)
													}
													v129 = v128
												}
											}
											if v92 != 0 {
												v131 = v129 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v131)
												v133 = v116
												v136 = v129
												for {
													v139 = int32(255)
													v145 = int32(base.Ui32(v3) >> (uint(v136&v139<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v117)), 0, 1))) = uint8(v145)
													v147 = int32(1)
													v150 = v136 - v147
													if v150&v139 != 0 {
														v133 = v133 + v147
														v136 = v150
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v99)
										v108 = int32(1)
										v110 = v92 + v108
										if base.Ui32(int32(127)) < base.Ui32(v3) {
											v116 = v108
											v117 = v110
											if base.Ui32(int32(16777215)) < base.Ui32(v3) {
												v129 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v3) {
													v129 = int32(3)
												} else {
													if base.Ui32(v3) < base.Ui32(int32(256)) {
														v128 = int32(1)
													} else {
														v128 = int32(2)
													}
													v129 = v128
												}
											}
											if v92 != 0 {
												v131 = v129 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v131)
												v133 = v116
												v136 = v129
												for {
													v139 = int32(255)
													v145 = int32(base.Ui32(v3) >> (uint(v136&v139<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v117)), 0, 1))) = uint8(v145)
													v147 = int32(1)
													v150 = v136 - v147
													if v150&v139 != 0 {
														v133 = v133 + v147
														v136 = v150
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v3)
										}
									}
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v163 = v162
								} else {
									v163 = v92
								}
								if v3 != 0 {
									base.MemoryCopy(m, v163+v79, l1, v3)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v91
								v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
								v169 = v167 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v169)
								v172 = int32(1)
								return v172
							}
						}
					}
				} else {
					v91 = v3 + v79
					v92 = F_wolfSSL_Malloc(m, v91)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92
						if v92 == int32(0) {
							return int32(0)
						} else {
							if l3 != 0 {
								v99 = int32(6)
								v100 = int32(0)
								if v92 == v100 {
									if base.Ui32(v3) < base.Ui32(int32(128)) {
									} else {
										v116 = int32(1)
										v117 = v100
										if base.Ui32(int32(16777215)) < base.Ui32(v3) {
											v129 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v3) {
												v129 = int32(3)
											} else {
												if base.Ui32(v3) < base.Ui32(int32(256)) {
													v128 = int32(1)
												} else {
													v128 = int32(2)
												}
												v129 = v128
											}
										}
										if v92 != 0 {
											v131 = v129 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v131)
											v133 = v116
											v136 = v129
											for {
												v139 = int32(255)
												v145 = int32(base.Ui32(v3) >> (uint(v136&v139<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v117)), 0, 1))) = uint8(v145)
												v147 = int32(1)
												v150 = v136 - v147
												if v150&v139 != 0 {
													v133 = v133 + v147
													v136 = v150
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
									}
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v99)
									v108 = int32(1)
									v110 = v92 + v108
									if base.Ui32(int32(127)) < base.Ui32(v3) {
										v116 = v108
										v117 = v110
										if base.Ui32(int32(16777215)) < base.Ui32(v3) {
											v129 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v3) {
												v129 = int32(3)
											} else {
												if base.Ui32(v3) < base.Ui32(int32(256)) {
													v128 = int32(1)
												} else {
													v128 = int32(2)
												}
												v129 = v128
											}
										}
										if v92 != 0 {
											v131 = v129 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v131)
											v133 = v116
											v136 = v129
											for {
												v139 = int32(255)
												v145 = int32(base.Ui32(v3) >> (uint(v136&v139<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v117)), 0, 1))) = uint8(v145)
												v147 = int32(1)
												v150 = v136 - v147
												if v150&v139 != 0 {
													v133 = v133 + v147
													v136 = v150
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
									} else {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v3)
									}
								}
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v163 = v162
							} else {
								v163 = v92
							}
							if v3 != 0 {
								base.MemoryCopy(m, v163+v79, l1, v3)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v91
							v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
							v169 = v167 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v169)
							v172 = int32(1)
							return v172
						}
					}
				}
			}
		}
	}
}
