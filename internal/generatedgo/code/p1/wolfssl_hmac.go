package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_HMAC(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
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
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	v8 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = v8
	if l0 == v8 {
		v224 = v8
	} else {
		if l1 == int32(0) {
			v224 = v8
		} else {
			if l5 == int32(0) {
				v224 = v8
			} else {
				v27 = F_strcmp(m, l0, int32(8812339))
				mBase = m.M
				if v27 == int32(0) {
					v59 = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
					v62 = int32(0)
				} else {
					v31 = int32(4)
					v33 = F_strcmp(m, l0, int32(8800273))
					mBase = m.M
					if v33 == int32(0) {
						v59 = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
						v62 = int32(0)
					} else {
						v37 = F_strcmp(m, l0, int32(8819077))
						mBase = m.M
						if v37 == int32(0) {
							v59 = v31
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
							v62 = int32(0)
						} else {
							v41 = F_strcmp(m, l0, int32(8814951))
							mBase = m.M
							if v41 == int32(0) {
								v59 = int32(5)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
								v62 = int32(0)
							} else {
								v46 = F_strcmp(m, l0, int32(8814540))
								mBase = m.M
								if v46 == int32(0) {
									v59 = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
									v62 = int32(0)
								} else {
									v51 = F_strcmp(m, l0, int32(8817854))
									mBase = m.M
									if v51 == int32(0) {
										v59 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
										v62 = int32(0)
									} else {
										v57 = F_strcmp(m, l0, int32(8813334))
										mBase = m.M
										if v57 != 0 {
											v62 = int32(-173)
										} else {
											v59 = int32(3)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(556))), 0, 4))) = v59
											v62 = int32(0)
										}
									}
								}
							}
						}
					}
				}
				if v62 != 0 {
					v224 = v8
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
					v67 = (v63 - int32(3)) & int32(255)
					if base.Ui32(int32(5)) < base.Ui32(v67) {
						v224 = v8
					} else {
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(15930312))), 0, 1))))
						v73 = int32(0)
						if v13 == v73 {
							v83 = int32(-173)
						} else {
							v78 = int32(0)
							base.MemoryFill(m, v13, v78, int32(552))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4))) = v73
							v83 = v78
						}
						if v83 != 0 {
							v224 = v8
						} else {
							v85 = F_wc_HmacSetKey_ex(m, v13, v63, l1, l2, int32(1))
							mBase = m.M
							if v85 != 0 {
								v210 = v8
							} else {
								v87 = int32(-173)
								if v13 == int32(0) {
									v117 = v87
									v119 = v117
								} else {
									if l4 != 0 {
										v91 = l3
									} else {
										v91 = int32(1)
									}
									if v91 == int32(0) {
										v117 = v87
										v119 = v117
									} else {
										v94 = int32(0)
										if l4 == v94 {
											v117 = v94
											v119 = v117
										} else {
											v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))))
											if v97 == int32(0) {
												v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
												v103 = F_HmacKeyHashUpdate(m, v100, v13, v13+int32(224))
												mBase = m.M
												if v103 != 0 {
													v117 = v103
													v119 = v117
												} else {
													v104 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v104)
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
													switch v108 - int32(3) {
													case 0:
														v111 = F_wc_Md5Update(m, v13, l3, l4)
														mBase = m.M
														v119 = v111
													case 1:
														v112 = F_wc_ShaUpdate(m, v13, l3, l4)
														mBase = m.M
														v119 = v112
													case 2:
														v113 = F_wc_Sha256Update(m, v13, l3, l4)
														mBase = m.M
														v119 = v113
													case 3:
														v114 = F_wc_Sha256Update(m, v13, l3, l4)
														mBase = m.M
														v119 = v114
													case 4:
														v115 = F_wc_Sha512Update(m, v13, l3, l4)
														mBase = m.M
														v119 = v115
													case 5:
														v116 = F_wc_Sha512Update(m, v13, l3, l4)
														mBase = m.M
														v117 = v116
														v119 = v117
													default:
														v117 = int32(0)
														v119 = v117
													}
												}
											} else {
												v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
												switch v108 - int32(3) {
												case 0:
													v111 = F_wc_Md5Update(m, v13, l3, l4)
													mBase = m.M
													v119 = v111
												case 1:
													v112 = F_wc_ShaUpdate(m, v13, l3, l4)
													mBase = m.M
													v119 = v112
												case 2:
													v113 = F_wc_Sha256Update(m, v13, l3, l4)
													mBase = m.M
													v119 = v113
												case 3:
													v114 = F_wc_Sha256Update(m, v13, l3, l4)
													mBase = m.M
													v119 = v114
												case 4:
													v115 = F_wc_Sha512Update(m, v13, l3, l4)
													mBase = m.M
													v119 = v115
												case 5:
													v116 = F_wc_Sha512Update(m, v13, l3, l4)
													mBase = m.M
													v117 = v116
													v119 = v117
												default:
													v117 = int32(0)
													v119 = v117
												}
											}
										}
									}
								}
								if v119 != 0 {
									v210 = v8
								} else {
									v122 = int32(-173)
									if v13 == int32(0) {
										v207 = v122
									} else {
										if l5 == int32(0) {
											v207 = v122
										} else {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))))
											if v127 == int32(0) {
												v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
												v133 = F_HmacKeyHashUpdate(m, v130, v13, v13+int32(224))
												mBase = m.M
												if v133 != 0 {
													v207 = v133
												} else {
													v134 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v134)
													v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
													switch v138 - int32(3) {
													case 0:
														v142 = v13 + int32(480)
														v143 = F_wc_Md5Final(m, v13, v142)
														mBase = m.M
														if v143 != 0 {
															v207 = v143
														} else {
															v147 = F_wc_Md5Update(m, v13, v13+int32(352), int32(64))
															mBase = m.M
															if v147 != 0 {
																v207 = v147
															} else {
																v149 = F_wc_Md5Update(m, v13, v142, int32(16))
																mBase = m.M
																if v149 != 0 {
																	v207 = v149
																} else {
																	v150 = F_wc_Md5Final(m, v13, l5)
																	mBase = m.M
																	v203 = v150
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													case 1:
														v152 = v13 + int32(480)
														v153 = F_wc_ShaFinal(m, v13, v152)
														mBase = m.M
														if v153 != 0 {
															v207 = v153
														} else {
															v157 = F_wc_ShaUpdate(m, v13, v13+int32(352), int32(64))
															mBase = m.M
															if v157 != 0 {
																v207 = v157
															} else {
																v159 = F_wc_ShaUpdate(m, v13, v152, int32(20))
																mBase = m.M
																if v159 != 0 {
																	v207 = v159
																} else {
																	v160 = F_wc_ShaFinal(m, v13, l5)
																	mBase = m.M
																	v203 = v160
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													case 2:
														v162 = v13 + int32(480)
														v163 = F_wc_Sha224Final(m, v13, v162)
														mBase = m.M
														if v163 != 0 {
															v207 = v163
														} else {
															v167 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
															mBase = m.M
															if v167 != 0 {
																v207 = v167
															} else {
																v169 = F_wc_Sha256Update(m, v13, v162, int32(28))
																mBase = m.M
																if v169 != 0 {
																	v207 = v169
																} else {
																	v170 = F_wc_Sha224Final(m, v13, l5)
																	mBase = m.M
																	v203 = v170
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													case 3:
														v172 = v13 + int32(480)
														v173 = F_wc_Sha256Final(m, v13, v172)
														mBase = m.M
														if v173 != 0 {
															v207 = v173
														} else {
															v177 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
															mBase = m.M
															if v177 != 0 {
																v207 = v177
															} else {
																v179 = F_wc_Sha256Update(m, v13, v172, int32(32))
																mBase = m.M
																if v179 != 0 {
																	v207 = v179
																} else {
																	v180 = F_wc_Sha256Final(m, v13, l5)
																	mBase = m.M
																	v203 = v180
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													case 4:
														v182 = v13 + int32(480)
														v183 = F_wc_Sha384Final(m, v13, v182)
														mBase = m.M
														if v183 != 0 {
															v207 = v183
														} else {
															v187 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
															mBase = m.M
															if v187 != 0 {
																v207 = v187
															} else {
																v189 = F_wc_Sha512Update(m, v13, v182, int32(48))
																mBase = m.M
																if v189 != 0 {
																	v207 = v189
																} else {
																	v190 = F_wc_Sha384Final(m, v13, l5)
																	mBase = m.M
																	v203 = v190
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													case 5:
														v192 = v13 + int32(480)
														v193 = F_wc_Sha512Final(m, v13, v192)
														mBase = m.M
														if v193 != 0 {
															v207 = v193
														} else {
															v197 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
															mBase = m.M
															if v197 != 0 {
																v207 = v197
															} else {
																v199 = F_wc_Sha512Update(m, v13, v192, int32(64))
																mBase = m.M
																if v199 != 0 {
																	v207 = v199
																} else {
																	v200 = F_wc_Sha512Final(m, v13, l5)
																	mBase = m.M
																	v203 = v200
																	if v203 != 0 {
																		v207 = v203
																	} else {
																		v204 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																		v207 = v204
																	}
																}
															}
														}
													default:
														v207 = int32(-173)
													}
												}
											} else {
												v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
												switch v138 - int32(3) {
												case 0:
													v142 = v13 + int32(480)
													v143 = F_wc_Md5Final(m, v13, v142)
													mBase = m.M
													if v143 != 0 {
														v207 = v143
													} else {
														v147 = F_wc_Md5Update(m, v13, v13+int32(352), int32(64))
														mBase = m.M
														if v147 != 0 {
															v207 = v147
														} else {
															v149 = F_wc_Md5Update(m, v13, v142, int32(16))
															mBase = m.M
															if v149 != 0 {
																v207 = v149
															} else {
																v150 = F_wc_Md5Final(m, v13, l5)
																mBase = m.M
																v203 = v150
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												case 1:
													v152 = v13 + int32(480)
													v153 = F_wc_ShaFinal(m, v13, v152)
													mBase = m.M
													if v153 != 0 {
														v207 = v153
													} else {
														v157 = F_wc_ShaUpdate(m, v13, v13+int32(352), int32(64))
														mBase = m.M
														if v157 != 0 {
															v207 = v157
														} else {
															v159 = F_wc_ShaUpdate(m, v13, v152, int32(20))
															mBase = m.M
															if v159 != 0 {
																v207 = v159
															} else {
																v160 = F_wc_ShaFinal(m, v13, l5)
																mBase = m.M
																v203 = v160
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												case 2:
													v162 = v13 + int32(480)
													v163 = F_wc_Sha224Final(m, v13, v162)
													mBase = m.M
													if v163 != 0 {
														v207 = v163
													} else {
														v167 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
														mBase = m.M
														if v167 != 0 {
															v207 = v167
														} else {
															v169 = F_wc_Sha256Update(m, v13, v162, int32(28))
															mBase = m.M
															if v169 != 0 {
																v207 = v169
															} else {
																v170 = F_wc_Sha224Final(m, v13, l5)
																mBase = m.M
																v203 = v170
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												case 3:
													v172 = v13 + int32(480)
													v173 = F_wc_Sha256Final(m, v13, v172)
													mBase = m.M
													if v173 != 0 {
														v207 = v173
													} else {
														v177 = F_wc_Sha256Update(m, v13, v13+int32(352), int32(64))
														mBase = m.M
														if v177 != 0 {
															v207 = v177
														} else {
															v179 = F_wc_Sha256Update(m, v13, v172, int32(32))
															mBase = m.M
															if v179 != 0 {
																v207 = v179
															} else {
																v180 = F_wc_Sha256Final(m, v13, l5)
																mBase = m.M
																v203 = v180
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												case 4:
													v182 = v13 + int32(480)
													v183 = F_wc_Sha384Final(m, v13, v182)
													mBase = m.M
													if v183 != 0 {
														v207 = v183
													} else {
														v187 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
														mBase = m.M
														if v187 != 0 {
															v207 = v187
														} else {
															v189 = F_wc_Sha512Update(m, v13, v182, int32(48))
															mBase = m.M
															if v189 != 0 {
																v207 = v189
															} else {
																v190 = F_wc_Sha384Final(m, v13, l5)
																mBase = m.M
																v203 = v190
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												case 5:
													v192 = v13 + int32(480)
													v193 = F_wc_Sha512Final(m, v13, v192)
													mBase = m.M
													if v193 != 0 {
														v207 = v193
													} else {
														v197 = F_wc_Sha512Update(m, v13, v13+int32(352), int32(128))
														mBase = m.M
														if v197 != 0 {
															v207 = v197
														} else {
															v199 = F_wc_Sha512Update(m, v13, v192, int32(64))
															mBase = m.M
															if v199 != 0 {
																v207 = v199
															} else {
																v200 = F_wc_Sha512Final(m, v13, l5)
																mBase = m.M
																v203 = v200
																if v203 != 0 {
																	v207 = v203
																} else {
																	v204 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 549, 1))) = uint8(v204)
																	v207 = v204
																}
															}
														}
													}
												default:
													v207 = int32(-173)
												}
											}
										}
									}
									if v207 != 0 {
										v210 = v8
									} else {
										if l6 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v72
										} else {
										}
										v210 = l5
									}
								}
							}
							if v13 != 0 {
								v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 1))))
								switch v211 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, v13)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, v13)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, v13)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, v13)
									mBase = m.M
								default:
								}
								v218 = base.AtomicFence(m)
								base.MemoryFill(m, v13, int32(0), int32(552))
								v222 = base.AtomicFence(m)
							} else {
							}
							v224 = v210
						}
					}
				}
			}
		}
	}
	m.G0 = v13 + int32(560)
	return v224
}
func F_wolfSSL_HMAC_CTX_cleanup(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	if l0 != 0 {
		if l0 != 0 {
			v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
			switch v2 - int32(5) {
			case 0:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
			case 1:
				F_wc_Sha224Free(m, l0)
				mBase = m.M
			case 2:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
			case 3:
				F_wc_Sha512Free(m, l0)
				mBase = m.M
			default:
			}
			v9 = base.AtomicFence(m)
			base.MemoryFill(m, l0, int32(0), int32(552))
			v13 = base.AtomicFence(m)
		} else {
		}
	} else {
	}
	return
}
