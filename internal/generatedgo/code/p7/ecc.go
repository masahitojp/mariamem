package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EccMakeKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	if l2 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		if v5 != 0 {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v44 = v43
			v45 = v42
		} else {
			v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
			if v8 == int32(0) {
				v44 = v7
				v45 = int32(0)
			} else {
				if v8 <= int32(2131000839) {
					if v8 == int32(0) {
						v41 = int32(-173)
					} else {
						if v8 != int32(1229554967) {
							if v8 != int32(1246332183) {
								v41 = int32(-174)
							} else {
								v34 = int32(18535316)
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
								v41 = v39
							}
						} else {
							v34 = int32(18535368)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
							v41 = v39
						}
					}
				} else {
					switch v8 - int32(2131000840) {
					case 0:
						v34 = int32(18535472)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						v41 = v39
					case 1:
						v34 = int32(18535420)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						v41 = v39
					case 2:
						v34 = int32(18535264)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						v41 = v39
					default:
						v41 = int32(-174)
					}
				}
				v44 = v7
				v45 = v41
			}
		}
	} else {
		v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
		if v8 == int32(0) {
			v44 = v7
			v45 = int32(0)
		} else {
			if v8 <= int32(2131000839) {
				if v8 == int32(0) {
					v41 = int32(-173)
				} else {
					if v8 != int32(1229554967) {
						if v8 != int32(1246332183) {
							v41 = int32(-174)
						} else {
							v34 = int32(18535316)
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
							v41 = v39
						}
					} else {
						v34 = int32(18535368)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
						v41 = v39
					}
				}
			} else {
				switch v8 - int32(2131000840) {
				case 0:
					v34 = int32(18535472)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v41 = v39
				case 1:
					v34 = int32(18535420)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v41 = v39
				case 2:
					v34 = int32(18535264)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
					v41 = v39
				default:
					v41 = int32(-174)
				}
			}
			v44 = v7
			v45 = v41
		}
	}
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v47 = F_wc_ecc_make_key_ex(m, v46, v44, l1, v45)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		return int32(0)
	} else {
		if v47 != 0 {
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v51 == int32(0) {
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 44, 4)))
				v55 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v55)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v54
			}
		}
		return v47
	}
}
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(128)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v6
	v19 = int32(-173)
	if l1 == v6 {
		v273 = v19
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		if v22 == int32(0) {
			v273 = v19
		} else {
			if l4 != 0 {
				v31 = int32(-174)
			} else {
				v30 = F_wc_ecc_export_x963(m, l1, int32(0), v13+int32(124))
				mBase = m.M
				v31 = v30
			}
			if v31 != int32(-202) {
				v35 = v31
			} else {
				v35 = int32(0)
			}
			if l3 == int32(0) {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
				v112 = int32(0)
				v113 = base.B2i32(l0 != v112)
				v116 = v113 & base.B2i32(v35 == v112)
				if v116 == v112 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v111
					if v116 == int32(0) {
						v247 = l0
						v250 = v113
						v253 = v35
						if v253 != 0 {
							v265 = v253
						} else {
							if v250 == int32(0) {
								v265 = v253
							} else {
								if l4 != 0 {
									v264 = int32(-174)
								} else {
									v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
									mBase = m.M
									v264 = v263
								}
								v265 = v264
							}
						}
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
						if v265 != 0 {
							v267 = v265
						} else {
							v267 = v266
						}
						v273 = v267
					} else {
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v124 == int32(0) {
							v273 = v19
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
							v130 = l0
							v131 = v127
							v135 = int32(0)
							if base.Ui32(v131) < base.Ui32(int32(128)) {
								v204 = v130
								v206 = v131
								v211 = int32(2)
								v232 = v204
								v242 = v206 + v211
								v247 = v232
								v250 = int32(1)
								v253 = v242 >> (uint(int32(31)) % 32) & v242
								if v253 != 0 {
									v265 = v253
								} else {
									if v250 == int32(0) {
										v265 = v253
									} else {
										if l4 != 0 {
											v264 = int32(-174)
										} else {
											v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
											mBase = m.M
											v264 = v263
										}
										v265 = v264
									}
								}
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
								if v265 != 0 {
									v267 = v265
								} else {
									v267 = v266
								}
								v273 = v267
							} else {
								v139 = int32(0)
								v149 = v130
								v150 = v139
								v151 = v131
								v154 = v139
								v155 = v135
								v156 = int32(1)
								if base.Ui32(int32(16777215)) < base.Ui32(v151) {
									v168 = int32(4)
								} else {
									if base.Ui32(int32(65535)) < base.Ui32(v151) {
										v168 = int32(3)
									} else {
										if base.Ui32(v151) < base.Ui32(int32(256)) {
											v167 = int32(1)
										} else {
											v167 = int32(2)
										}
										v168 = v167
									}
								}
								if v156 == int32(0) {
									v172 = v168 | int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
									v180 = v168
									v181 = int32(2)
									for {
										v186 = int32(1)
										v188 = int32(255)
										v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
										v197 = v181 + v186
										v199 = v180 - v186
										if v199&v188 != 0 {
											v180 = v199
											v181 = v197
											continue
										} else {
											break
										}
										break
									}
									v215 = v149
									v218 = v151
									v221 = v197
									v223 = v154
									v224 = v155
									if base.Ui32(v224) < base.Ui32(v218) {
										v273 = int32(-132)
									} else {
										if v218 != 0 {
											v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
											base.MemoryCopy(m, v221+v223, v229, v218)
										} else {
										}
										v232 = v215
										v242 = v218 + v221
										v247 = v232
										v250 = int32(1)
										v253 = v242 >> (uint(int32(31)) % 32) & v242
										if v253 != 0 {
											v265 = v253
										} else {
											if v250 == int32(0) {
												v265 = v253
											} else {
												if l4 != 0 {
													v264 = int32(-174)
												} else {
													v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
													mBase = m.M
													v264 = v263
												}
												v265 = v264
											}
										}
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
										if v265 != 0 {
											v267 = v265
										} else {
											v267 = v266
										}
										v273 = v267
									}
								} else {
									v204 = v149
									v206 = v151
									v211 = v168 + int32(2)
									v232 = v204
									v242 = v206 + v211
									v247 = v232
									v250 = int32(1)
									v253 = v242 >> (uint(int32(31)) % 32) & v242
									if v253 != 0 {
										v265 = v253
									} else {
										if v250 == int32(0) {
											v265 = v253
										} else {
											if l4 != 0 {
												v264 = int32(-174)
											} else {
												v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
												mBase = m.M
												v264 = v263
											}
											v265 = v264
										}
									}
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
									if v265 != 0 {
										v267 = v265
									} else {
										v267 = v266
									}
									v273 = v267
								}
							}
						}
					}
				} else {
					if base.Ui32(v111) <= base.Ui32(l2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v111
						if v116 == int32(0) {
							v247 = l0
							v250 = v113
							v253 = v35
							if v253 != 0 {
								v265 = v253
							} else {
								if v250 == int32(0) {
									v265 = v253
								} else {
									if l4 != 0 {
										v264 = int32(-174)
									} else {
										v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
										mBase = m.M
										v264 = v263
									}
									v265 = v264
								}
							}
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
							if v265 != 0 {
								v267 = v265
							} else {
								v267 = v266
							}
							v273 = v267
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v124 == int32(0) {
								v273 = v19
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
								v130 = l0
								v131 = v127
								v135 = int32(0)
								if base.Ui32(v131) < base.Ui32(int32(128)) {
									v204 = v130
									v206 = v131
									v211 = int32(2)
									v232 = v204
									v242 = v206 + v211
									v247 = v232
									v250 = int32(1)
									v253 = v242 >> (uint(int32(31)) % 32) & v242
									if v253 != 0 {
										v265 = v253
									} else {
										if v250 == int32(0) {
											v265 = v253
										} else {
											if l4 != 0 {
												v264 = int32(-174)
											} else {
												v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
												mBase = m.M
												v264 = v263
											}
											v265 = v264
										}
									}
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
									if v265 != 0 {
										v267 = v265
									} else {
										v267 = v266
									}
									v273 = v267
								} else {
									v139 = int32(0)
									v149 = v130
									v150 = v139
									v151 = v131
									v154 = v139
									v155 = v135
									v156 = int32(1)
									if base.Ui32(int32(16777215)) < base.Ui32(v151) {
										v168 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v151) {
											v168 = int32(3)
										} else {
											if base.Ui32(v151) < base.Ui32(int32(256)) {
												v167 = int32(1)
											} else {
												v167 = int32(2)
											}
											v168 = v167
										}
									}
									if v156 == int32(0) {
										v172 = v168 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
										v180 = v168
										v181 = int32(2)
										for {
											v186 = int32(1)
											v188 = int32(255)
											v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
											v197 = v181 + v186
											v199 = v180 - v186
											if v199&v188 != 0 {
												v180 = v199
												v181 = v197
												continue
											} else {
												break
											}
											break
										}
										v215 = v149
										v218 = v151
										v221 = v197
										v223 = v154
										v224 = v155
										if base.Ui32(v224) < base.Ui32(v218) {
											v273 = int32(-132)
										} else {
											if v218 != 0 {
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
												base.MemoryCopy(m, v221+v223, v229, v218)
											} else {
											}
											v232 = v215
											v242 = v218 + v221
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									} else {
										v204 = v149
										v206 = v151
										v211 = v168 + int32(2)
										v232 = v204
										v242 = v206 + v211
										v247 = v232
										v250 = int32(1)
										v253 = v242 >> (uint(int32(31)) % 32) & v242
										if v253 != 0 {
											v265 = v253
										} else {
											if v250 == int32(0) {
												v265 = v253
											} else {
												if l4 != 0 {
													v264 = int32(-174)
												} else {
													v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
													mBase = m.M
													v264 = v263
												}
												v265 = v264
											}
										}
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
										if v265 != 0 {
											v267 = v265
										} else {
											v267 = v266
										}
										v273 = v267
									}
								}
							}
						}
					} else {
						v273 = int32(-132)
					}
				}
			} else {
				if v35 != 0 {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
					v112 = int32(0)
					v113 = base.B2i32(l0 != v112)
					v116 = v113 & base.B2i32(v35 == v112)
					if v116 == v112 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v111
						if v116 == int32(0) {
							v247 = l0
							v250 = v113
							v253 = v35
							if v253 != 0 {
								v265 = v253
							} else {
								if v250 == int32(0) {
									v265 = v253
								} else {
									if l4 != 0 {
										v264 = int32(-174)
									} else {
										v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
										mBase = m.M
										v264 = v263
									}
									v265 = v264
								}
							}
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
							if v265 != 0 {
								v267 = v265
							} else {
								v267 = v266
							}
							v273 = v267
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v124 == int32(0) {
								v273 = v19
							} else {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
								v130 = l0
								v131 = v127
								v135 = int32(0)
								if base.Ui32(v131) < base.Ui32(int32(128)) {
									v204 = v130
									v206 = v131
									v211 = int32(2)
									v232 = v204
									v242 = v206 + v211
									v247 = v232
									v250 = int32(1)
									v253 = v242 >> (uint(int32(31)) % 32) & v242
									if v253 != 0 {
										v265 = v253
									} else {
										if v250 == int32(0) {
											v265 = v253
										} else {
											if l4 != 0 {
												v264 = int32(-174)
											} else {
												v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
												mBase = m.M
												v264 = v263
											}
											v265 = v264
										}
									}
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
									if v265 != 0 {
										v267 = v265
									} else {
										v267 = v266
									}
									v273 = v267
								} else {
									v139 = int32(0)
									v149 = v130
									v150 = v139
									v151 = v131
									v154 = v139
									v155 = v135
									v156 = int32(1)
									if base.Ui32(int32(16777215)) < base.Ui32(v151) {
										v168 = int32(4)
									} else {
										if base.Ui32(int32(65535)) < base.Ui32(v151) {
											v168 = int32(3)
										} else {
											if base.Ui32(v151) < base.Ui32(int32(256)) {
												v167 = int32(1)
											} else {
												v167 = int32(2)
											}
											v168 = v167
										}
									}
									if v156 == int32(0) {
										v172 = v168 | int32(128)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
										v180 = v168
										v181 = int32(2)
										for {
											v186 = int32(1)
											v188 = int32(255)
											v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
											v197 = v181 + v186
											v199 = v180 - v186
											if v199&v188 != 0 {
												v180 = v199
												v181 = v197
												continue
											} else {
												break
											}
											break
										}
										v215 = v149
										v218 = v151
										v221 = v197
										v223 = v154
										v224 = v155
										if base.Ui32(v224) < base.Ui32(v218) {
											v273 = int32(-132)
										} else {
											if v218 != 0 {
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
												base.MemoryCopy(m, v221+v223, v229, v218)
											} else {
											}
											v232 = v215
											v242 = v218 + v221
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									} else {
										v204 = v149
										v206 = v151
										v211 = v168 + int32(2)
										v232 = v204
										v242 = v206 + v211
										v247 = v232
										v250 = int32(1)
										v253 = v242 >> (uint(int32(31)) % 32) & v242
										if v253 != 0 {
											v265 = v253
										} else {
											if v250 == int32(0) {
												v265 = v253
											} else {
												if l4 != 0 {
													v264 = int32(-174)
												} else {
													v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
													mBase = m.M
													v264 = v263
												}
												v265 = v264
											}
										}
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
										if v265 != 0 {
											v267 = v265
										} else {
											v267 = v266
										}
										v273 = v267
									}
								}
							}
						}
					} else {
						if base.Ui32(v111) <= base.Ui32(l2) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v111
							if v116 == int32(0) {
								v247 = l0
								v250 = v113
								v253 = v35
								if v253 != 0 {
									v265 = v253
								} else {
									if v250 == int32(0) {
										v265 = v253
									} else {
										if l4 != 0 {
											v264 = int32(-174)
										} else {
											v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
											mBase = m.M
											v264 = v263
										}
										v265 = v264
									}
								}
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
								if v265 != 0 {
									v267 = v265
								} else {
									v267 = v266
								}
								v273 = v267
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								if v124 == int32(0) {
									v273 = v19
								} else {
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 40, 4)))
									v130 = l0
									v131 = v127
									v135 = int32(0)
									if base.Ui32(v131) < base.Ui32(int32(128)) {
										v204 = v130
										v206 = v131
										v211 = int32(2)
										v232 = v204
										v242 = v206 + v211
										v247 = v232
										v250 = int32(1)
										v253 = v242 >> (uint(int32(31)) % 32) & v242
										if v253 != 0 {
											v265 = v253
										} else {
											if v250 == int32(0) {
												v265 = v253
											} else {
												if l4 != 0 {
													v264 = int32(-174)
												} else {
													v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
													mBase = m.M
													v264 = v263
												}
												v265 = v264
											}
										}
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
										if v265 != 0 {
											v267 = v265
										} else {
											v267 = v266
										}
										v273 = v267
									} else {
										v139 = int32(0)
										v149 = v130
										v150 = v139
										v151 = v131
										v154 = v139
										v155 = v135
										v156 = int32(1)
										if base.Ui32(int32(16777215)) < base.Ui32(v151) {
											v168 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v151) {
												v168 = int32(3)
											} else {
												if base.Ui32(v151) < base.Ui32(int32(256)) {
													v167 = int32(1)
												} else {
													v167 = int32(2)
												}
												v168 = v167
											}
										}
										if v156 == int32(0) {
											v172 = v168 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
											v180 = v168
											v181 = int32(2)
											for {
												v186 = int32(1)
												v188 = int32(255)
												v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
												v197 = v181 + v186
												v199 = v180 - v186
												if v199&v188 != 0 {
													v180 = v199
													v181 = v197
													continue
												} else {
													break
												}
												break
											}
											v215 = v149
											v218 = v151
											v221 = v197
											v223 = v154
											v224 = v155
											if base.Ui32(v224) < base.Ui32(v218) {
												v273 = int32(-132)
											} else {
												if v218 != 0 {
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
													base.MemoryCopy(m, v221+v223, v229, v218)
												} else {
												}
												v232 = v215
												v242 = v218 + v221
												v247 = v232
												v250 = int32(1)
												v253 = v242 >> (uint(int32(31)) % 32) & v242
												if v253 != 0 {
													v265 = v253
												} else {
													if v250 == int32(0) {
														v265 = v253
													} else {
														if l4 != 0 {
															v264 = int32(-174)
														} else {
															v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
															mBase = m.M
															v264 = v263
														}
														v265 = v264
													}
												}
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
												if v265 != 0 {
													v267 = v265
												} else {
													v267 = v266
												}
												v273 = v267
											}
										} else {
											v204 = v149
											v206 = v151
											v211 = v168 + int32(2)
											v232 = v204
											v242 = v206 + v211
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									}
								}
							}
						} else {
							v273 = int32(-132)
						}
					}
				} else {
					v38 = int32(0)
					base.MemoryFill(m, v13, v38, int32(120))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v41 == v38 {
						v44 = int32(-173)
						v84 = int32(0)
						v85 = v44
						v87 = v44
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
						if base.Ui32(v48) < base.Ui32(int32(128)) {
							v62 = int32(2)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v48) {
								v62 = int32(6)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v48) {
									v62 = int32(5)
								} else {
									if base.Ui32(v48) < base.Ui32(int32(256)) {
										v61 = int32(3)
									} else {
										v61 = int32(4)
									}
									v62 = v61
								}
							}
						}
						v63 = int32(0)
						v64 = v48 + v62
						if v64 < v63 {
							v84 = v63
							v85 = v64
							v87 = v64
						} else {
							v67 = int32(7)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))) = uint8(v67)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v67
							v71 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 97, 1))) = uint8(v71)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v64
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v74
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = int32(15937998)
							v82 = F_SizeASN_Items(m, int32(15940080), v13, int32(6), v13+int32(120))
							mBase = m.M
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
							v84 = v83
							v85 = v82
							v87 = v64
						}
					}
					if base.Ui32(l2) < base.Ui32(v84) {
						v91 = int32(-132)
					} else {
						v91 = int32(0)
					}
					if v85 != 0 {
						v92 = v85
					} else {
						v92 = v91
					}
					if l0 != 0 {
						v93 = v92
					} else {
						v93 = v85
					}
					if l0 == int32(0) {
						v103 = l0
						v104 = v6
					} else {
						if v93 != 0 {
							v103 = l0
							v104 = v6
						} else {
							v98 = F_SetASN_Items(m, int32(15940080), v13, int32(6), l0)
							mBase = m.M
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
							v103 = l0 + (v84 - v99)
							v104 = v102
						}
					}
					v106 = base.B2i32(v103 != int32(0))
					if v93 != 0 {
						v247 = v103
						v250 = v106
						v253 = v93
						if v253 != 0 {
							v265 = v253
						} else {
							if v250 == int32(0) {
								v265 = v253
							} else {
								if l4 != 0 {
									v264 = int32(-174)
								} else {
									v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
									mBase = m.M
									v264 = v263
								}
								v265 = v264
							}
						}
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
						if v265 != 0 {
							v267 = v265
						} else {
							v267 = v266
						}
						v273 = v267
					} else {
						if v103 == int32(0) {
							v247 = v103
							v250 = v106
							v253 = v93
							if v253 != 0 {
								v265 = v253
							} else {
								if v250 == int32(0) {
									v265 = v253
								} else {
									if l4 != 0 {
										v264 = int32(-174)
									} else {
										v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
										mBase = m.M
										v264 = v263
									}
									v265 = v264
								}
							}
							v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
							if v265 != 0 {
								v267 = v265
							} else {
								v267 = v266
							}
							v273 = v267
						} else {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v109 != 0 {
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 40, 4)))
								if v104 != 0 {
									v142 = int32(6)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v142)
									v145 = v104 + int32(1)
									if base.Ui32(v129) <= base.Ui32(int32(127)) {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))) = uint8(v129)
										v215 = v103
										v218 = v129
										v221 = int32(2)
										v223 = v104
										v224 = v87
										if base.Ui32(v224) < base.Ui32(v218) {
											v273 = int32(-132)
										} else {
											if v218 != 0 {
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
												base.MemoryCopy(m, v221+v223, v229, v218)
											} else {
											}
											v232 = v215
											v242 = v218 + v221
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									} else {
										v149 = v103
										v150 = v145
										v151 = v129
										v154 = v104
										v155 = v87
										v156 = int32(0)
										if base.Ui32(int32(16777215)) < base.Ui32(v151) {
											v168 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v151) {
												v168 = int32(3)
											} else {
												if base.Ui32(v151) < base.Ui32(int32(256)) {
													v167 = int32(1)
												} else {
													v167 = int32(2)
												}
												v168 = v167
											}
										}
										if v156 == int32(0) {
											v172 = v168 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
											v180 = v168
											v181 = int32(2)
											for {
												v186 = int32(1)
												v188 = int32(255)
												v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
												v197 = v181 + v186
												v199 = v180 - v186
												if v199&v188 != 0 {
													v180 = v199
													v181 = v197
													continue
												} else {
													break
												}
												break
											}
											v215 = v149
											v218 = v151
											v221 = v197
											v223 = v154
											v224 = v155
											if base.Ui32(v224) < base.Ui32(v218) {
												v273 = int32(-132)
											} else {
												if v218 != 0 {
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
													base.MemoryCopy(m, v221+v223, v229, v218)
												} else {
												}
												v232 = v215
												v242 = v218 + v221
												v247 = v232
												v250 = int32(1)
												v253 = v242 >> (uint(int32(31)) % 32) & v242
												if v253 != 0 {
													v265 = v253
												} else {
													if v250 == int32(0) {
														v265 = v253
													} else {
														if l4 != 0 {
															v264 = int32(-174)
														} else {
															v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
															mBase = m.M
															v264 = v263
														}
														v265 = v264
													}
												}
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
												if v265 != 0 {
													v267 = v265
												} else {
													v267 = v266
												}
												v273 = v267
											}
										} else {
											v204 = v149
											v206 = v151
											v211 = v168 + int32(2)
											v232 = v204
											v242 = v206 + v211
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									}
								} else {
									v130 = v103
									v131 = v129
									v135 = v87
									if base.Ui32(v131) < base.Ui32(int32(128)) {
										v204 = v130
										v206 = v131
										v211 = int32(2)
										v232 = v204
										v242 = v206 + v211
										v247 = v232
										v250 = int32(1)
										v253 = v242 >> (uint(int32(31)) % 32) & v242
										if v253 != 0 {
											v265 = v253
										} else {
											if v250 == int32(0) {
												v265 = v253
											} else {
												if l4 != 0 {
													v264 = int32(-174)
												} else {
													v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
													mBase = m.M
													v264 = v263
												}
												v265 = v264
											}
										}
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
										if v265 != 0 {
											v267 = v265
										} else {
											v267 = v266
										}
										v273 = v267
									} else {
										v139 = int32(0)
										v149 = v130
										v150 = v139
										v151 = v131
										v154 = v139
										v155 = v135
										v156 = int32(1)
										if base.Ui32(int32(16777215)) < base.Ui32(v151) {
											v168 = int32(4)
										} else {
											if base.Ui32(int32(65535)) < base.Ui32(v151) {
												v168 = int32(3)
											} else {
												if base.Ui32(v151) < base.Ui32(int32(256)) {
													v167 = int32(1)
												} else {
													v167 = int32(2)
												}
												v168 = v167
											}
										}
										if v156 == int32(0) {
											v172 = v168 | int32(128)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v172)
											v180 = v168
											v181 = int32(2)
											for {
												v186 = int32(1)
												v188 = int32(255)
												v194 = int32(base.Ui32(v151) >> (uint(v180&v188<<(uint(int32(3))%32)-int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v181-v186)), 0, 1))) = uint8(v194)
												v197 = v181 + v186
												v199 = v180 - v186
												if v199&v188 != 0 {
													v180 = v199
													v181 = v197
													continue
												} else {
													break
												}
												break
											}
											v215 = v149
											v218 = v151
											v221 = v197
											v223 = v154
											v224 = v155
											if base.Ui32(v224) < base.Ui32(v218) {
												v273 = int32(-132)
											} else {
												if v218 != 0 {
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
													v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
													base.MemoryCopy(m, v221+v223, v229, v218)
												} else {
												}
												v232 = v215
												v242 = v218 + v221
												v247 = v232
												v250 = int32(1)
												v253 = v242 >> (uint(int32(31)) % 32) & v242
												if v253 != 0 {
													v265 = v253
												} else {
													if v250 == int32(0) {
														v265 = v253
													} else {
														if l4 != 0 {
															v264 = int32(-174)
														} else {
															v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
															mBase = m.M
															v264 = v263
														}
														v265 = v264
													}
												}
												v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
												if v265 != 0 {
													v267 = v265
												} else {
													v267 = v266
												}
												v273 = v267
											}
										} else {
											v204 = v149
											v206 = v151
											v211 = v168 + int32(2)
											v232 = v204
											v242 = v206 + v211
											v247 = v232
											v250 = int32(1)
											v253 = v242 >> (uint(int32(31)) % 32) & v242
											if v253 != 0 {
												v265 = v253
											} else {
												if v250 == int32(0) {
													v265 = v253
												} else {
													if l4 != 0 {
														v264 = int32(-174)
													} else {
														v263 = F_wc_ecc_export_x963(m, l1, v247, v13+int32(124))
														mBase = m.M
														v264 = v263
													}
													v265 = v264
												}
											}
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4)))
											if v265 != 0 {
												v267 = v265
											} else {
												v267 = v266
											}
											v273 = v267
										}
									}
								}
							} else {
								v273 = int32(-173)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v13 + int32(128)
	return v273
}
func F_ecc_map_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v515 int32
	_ = v515
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v535 int32
	_ = v535
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	v12 = m.G0
	v13 = int32(-170)
	if l0 == int32(0) {
		v547 = v13
		m.G0 = v12
		return v547
	} else {
		if l1 == int32(0) {
			v547 = v13
			m.G0 = v12
			return v547
		} else {
			v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			v19 = int32(3)
			v21 = int32(27)
			v23 = int32(1048560)
			v25 = v12 - (v18<<(uint(v19)%32)+v21)&v23
			m.G0 = v25
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			v34 = v25 - (v27<<(uint(v19)%32)+v21)&v23
			m.G0 = v34
			v37 = l0 + int32(4120)
			v38 = int32(0)
			v40 = int32(-1)
			if v37 == v38 {
				v63 = v40
				v66 = v63
			} else {
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
				if v43 == int32(1) {
					v63 = v40
					v66 = v63
				} else {
					v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
					if base.Ui32(int32(1)) < base.Ui32(v46) {
						v66 = int32(1)
					} else {
						if v46 == int32(0) {
							v66 = int32(0)
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
							if base.Ui32(v38) < base.Ui32(v56) {
								v63 = int32(1)
							} else {
								if base.Ui32(v56) < base.Ui32(v38) {
									v61 = int32(-1)
								} else {
									v61 = int32(0)
								}
								v63 = v61
							}
							v66 = v63
						}
					}
				}
			}
			if v66 == int32(0) {
				v69 = int32(0)
				if l0 == v69 {
					v80 = int32(-98)
				} else {
					v73 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v73)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v69
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(int32(0))
					v80 = v73
				}
				if v80 != 0 {
					v543 = v80
				} else {
					v82 = l0 + int32(2060)
					v83 = int32(0)
					if v82 == v83 {
						v94 = int32(-98)
					} else {
						v87 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v87)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v83
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(int32(0))
						v94 = v87
					}
					if v94 != 0 {
						v543 = v94
					} else {
						if v37 == int32(0) {
							v106 = int32(-98)
						} else {
							v99 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))) = uint8(v99)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(int32(1))
							v106 = v99
						}
						v543 = v106
					}
				}
				v547 = v543
				m.G0 = v12
				return v547
			} else {
				v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
				v111 = v107<<(uint(int32(3))%32) + int32(12)
				v112 = int32(0)
				v113 = base.B2i32(v111 == v112)
				if v113 == v112 {
					base.MemoryFill(m, v25, int32(0), v111)
				} else {
				}
				if v113 == int32(0) {
					base.MemoryFill(m, v34, int32(0), v111)
				} else {
				}
				v122 = int32(-125)
				v123 = int32(1)
				v126 = v107<<(uint(v123)%32) | v123
				v128 = int32(-98)
				if v25 == int32(0) {
					v143 = v128
				} else {
					if base.Ui32(int32(512)) < base.Ui32(v126-int32(1)) {
						v143 = v128
					} else {
						v135 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v135)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v135
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v135)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))) = uint16(v126)
						v143 = v135
					}
				}
				if v143 != 0 {
					v543 = v122
					v547 = v543
					m.G0 = v12
					return v547
				} else {
					v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
					v145 = int32(1)
					v148 = v144<<(uint(v145)%32) | v145
					v150 = int32(-98)
					if v34 == int32(0) {
						v165 = v150
					} else {
						if base.Ui32(int32(512)) < base.Ui32(v148-int32(1)) {
							v165 = v150
						} else {
							v157 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v157)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v157
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v157)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 2))) = uint16(v148)
							v165 = v157
						}
					}
					if v165 != 0 {
						v543 = v122
						v547 = v543
						m.G0 = v12
						return v547
					} else {
						if l3 != 0 {
							v166 = F_sp_invmod_mont_ct(m, v37, l1, v25, l2)
							mBase = m.M
							v169 = m.ExcPending
							if v169 != 0 {
								return int32(0)
							} else {
								if v166 != 0 {
									v501 = v166
								} else {
									v170 = int32(0)
									v173 = int32(-98)
									if v25 == v170 {
										v193 = v173
									} else {
										if l1 == int32(0) {
											v193 = v173
										} else {
											v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
											if v178 == int32(0) {
												v193 = v173
											} else {
												v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
												if v181 == int32(1) {
													v193 = v173
												} else {
													v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
													if v184 == int32(1) {
														v193 = v173
													} else {
														v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))))
														if base.Ui32(v187) <= base.Ui32(v178<<(uint(int32(1))%32)) {
															v193 = v173
														} else {
															F__sp_mont_red(m, v25, l1, l2, v170)
															mBase = m.M
															v193 = int32(0)
														}
													}
												}
											}
										}
									}
									v222 = v193
									if v222 != 0 {
										v501 = v222
									} else {
										v225 = int32(-98)
										if v25 == int32(0) {
											v247 = v225
										} else {
											if v34 == int32(0) {
												v247 = v225
											} else {
												v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 2))))
												v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
												if base.Ui32(v230) < base.Ui32(v231<<(uint(int32(1))%32)) {
													v247 = v225
												} else {
													if v231 == int32(0) {
														v237 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v237)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v237
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v237)
													} else {
														F__sp_sqr(m, v25, v34)
														mBase = m.M
													}
													v244 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v244)
													v247 = v244
												}
											}
										}
										if v247 != 0 {
											v501 = v247
										} else {
											v251 = int32(-98)
											if v34 == int32(0) {
												v276 = v251
												v280 = v276
											} else {
												if l1 == int32(0) {
													v276 = v251
													v280 = v276
												} else {
													if v34 == int32(0) {
														v276 = v251
														v280 = v276
													} else {
														v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
														if l1 == v34 {
															if base.Ui32(int32(512)) < base.Ui32(v258) {
																v276 = v251
															} else {
																v275 = F__sp_mod(m, v34, l1, v34)
																mBase = m.M
																v276 = v275
															}
															v280 = v276
														} else {
															if base.Ui32(int32(512)) < base.Ui32(v258) {
																if base.Ui32(int32(512)) < base.Ui32(v258) {
																	v276 = v251
																} else {
																	v275 = F__sp_mod(m, v34, l1, v34)
																	mBase = m.M
																	v276 = v275
																}
																v280 = v276
															} else {
																v263 = F_sp_div_2(m, v34, l1, int32(0), v34)
																mBase = m.M
																if v263 != 0 {
																	v276 = v263
																	v280 = v276
																} else {
																	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
																	if v264 == int32(0) {
																		v280 = int32(0)
																	} else {
																		v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																		v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																		if v269 == v270 {
																			v276 = int32(0)
																			v280 = v276
																		} else {
																			v272 = F_sp_add(m, v34, l1, v34)
																			mBase = m.M
																			v280 = v272
																		}
																	}
																}
															}
														}
													}
												}
											}
											if v280 != 0 {
												v501 = v280
											} else {
												v284 = int32(-98)
												if v25 == int32(0) {
													v319 = v284
												} else {
													if v34 == int32(0) {
														v319 = v284
													} else {
														if v25 == int32(0) {
															v319 = v284
														} else {
															v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))))
															v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
															v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
															if base.Ui32(v291) < base.Ui32(v292+v293) {
																v319 = v284
															} else {
																if v292 != 0 {
																	v297 = v293
																} else {
																	v297 = int32(0)
																}
																if v297 == int32(0) {
																	v300 = int32(0)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v300)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v300
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v300)
																	v316 = v300
																} else {
																	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																	F__sp_mul(m, v25, v34, v25)
																	mBase = m.M
																	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																	if v312 != 0 {
																		v313 = v307 ^ v308
																	} else {
																		v313 = int32(0)
																	}
																	v316 = v313
																}
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v316)
																v319 = int32(0)
															}
														}
													}
												}
												if v319 != 0 {
													v501 = v319
												} else {
													v324 = int32(-98)
													if v25 == int32(0) {
														v349 = v324
														v353 = v349
													} else {
														if l1 == int32(0) {
															v349 = v324
															v353 = v349
														} else {
															if v25 == int32(0) {
																v349 = v324
																v353 = v349
															} else {
																v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																if l1 == v25 {
																	if base.Ui32(int32(512)) < base.Ui32(v331) {
																		v349 = v324
																	} else {
																		v348 = F__sp_mod(m, v25, l1, v25)
																		mBase = m.M
																		v349 = v348
																	}
																	v353 = v349
																} else {
																	if base.Ui32(int32(512)) < base.Ui32(v331) {
																		if base.Ui32(int32(512)) < base.Ui32(v331) {
																			v349 = v324
																		} else {
																			v348 = F__sp_mod(m, v25, l1, v25)
																			mBase = m.M
																			v349 = v348
																		}
																		v353 = v349
																	} else {
																		v336 = F_sp_div_2(m, v25, l1, int32(0), v25)
																		mBase = m.M
																		if v336 != 0 {
																			v349 = v336
																			v353 = v349
																		} else {
																			v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																			if v337 == int32(0) {
																				v353 = int32(0)
																			} else {
																				v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																				v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																				if v342 == v343 {
																					v349 = int32(0)
																					v353 = v349
																				} else {
																					v345 = F_sp_add(m, v25, l1, v25)
																					mBase = m.M
																					v353 = v345
																				}
																			}
																		}
																	}
																}
															}
														}
													}
													if v353 != 0 {
														v501 = v353
													} else {
														v357 = int32(-98)
														if l0 == int32(0) {
															v392 = v357
														} else {
															if v34 == int32(0) {
																v392 = v357
															} else {
																if l0 == int32(0) {
																	v392 = v357
																} else {
																	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
																	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
																	v366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
																	if base.Ui32(v364) < base.Ui32(v365+v366) {
																		v392 = v357
																	} else {
																		if v365 != 0 {
																			v370 = v366
																		} else {
																			v370 = int32(0)
																		}
																		if v370 == int32(0) {
																			v373 = int32(0)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v373)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v373
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v373)
																			v389 = v373
																		} else {
																			v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
																			v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																			F__sp_mul(m, l0, v34, l0)
																			mBase = m.M
																			v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
																			if v385 != 0 {
																				v386 = v380 ^ v381
																			} else {
																				v386 = int32(0)
																			}
																			v389 = v386
																		}
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v389)
																		v392 = int32(0)
																	}
																}
															}
														}
														if v392 != 0 {
															v501 = v392
														} else {
															v395 = int32(0)
															v398 = int32(-98)
															if l0 == v395 {
																v418 = v398
															} else {
																if l1 == int32(0) {
																	v418 = v398
																} else {
																	v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
																	if v403 == int32(0) {
																		v418 = v398
																	} else {
																		v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
																		if v406 == int32(1) {
																			v418 = v398
																		} else {
																			v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																			if v409 == int32(1) {
																				v418 = v398
																			} else {
																				v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
																				if base.Ui32(v412) <= base.Ui32(v403<<(uint(int32(1))%32)) {
																					v418 = v398
																				} else {
																					F__sp_mont_red(m, l0, l1, l2, v395)
																					mBase = m.M
																					v418 = int32(0)
																				}
																			}
																		}
																	}
																}
															}
															if v418 != 0 {
																v501 = v418
															} else {
																v421 = l0 + int32(2060)
																v425 = int32(-98)
																if v421 == int32(0) {
																	v460 = v425
																} else {
																	if v25 == int32(0) {
																		v460 = v425
																	} else {
																		if v421 == int32(0) {
																			v460 = v425
																		} else {
																			v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 2, 2))))
																			v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																			v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
																			if base.Ui32(v432) < base.Ui32(v433+v434) {
																				v460 = v425
																			} else {
																				if v433 != 0 {
																					v438 = v434
																				} else {
																					v438 = int32(0)
																				}
																				if v438 == int32(0) {
																					v441 = int32(0)
																					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))) = uint16(v441)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = v441
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))) = uint8(v441)
																					v457 = v441
																				} else {
																					v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))))
																					v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																					F__sp_mul(m, v421, v25, v421)
																					mBase = m.M
																					v453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
																					if v453 != 0 {
																						v454 = v448 ^ v449
																					} else {
																						v454 = int32(0)
																					}
																					v457 = v454
																				}
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))) = uint8(v457)
																				v460 = int32(0)
																			}
																		}
																	}
																}
																if v460 != 0 {
																	v501 = v460
																} else {
																	v463 = int32(0)
																	v466 = int32(-98)
																	if v421 == v463 {
																		v486 = v466
																	} else {
																		if l1 == int32(0) {
																			v486 = v466
																		} else {
																			v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
																			if v471 == int32(0) {
																				v486 = v466
																			} else {
																				v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))))
																				if v474 == int32(1) {
																					v486 = v466
																				} else {
																					v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																					if v477 == int32(1) {
																						v486 = v466
																					} else {
																						v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 2, 2))))
																						if base.Ui32(v480) <= base.Ui32(v471<<(uint(int32(1))%32)) {
																							v486 = v466
																						} else {
																							F__sp_mont_red(m, v421, l1, l2, v463)
																							mBase = m.M
																							v486 = int32(0)
																						}
																					}
																				}
																			}
																		}
																	}
																	if v486 != 0 {
																		v501 = v486
																	} else {
																		if v37 == int32(0) {
																			v499 = int32(-98)
																		} else {
																			v492 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))) = uint8(v492)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = int32(1)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(int32(1))
																			v499 = v492
																		}
																		v501 = v499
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
								if v25 != 0 {
									v503 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
									if v503 == int32(0) {
									} else {
										v507 = v503 << (uint(int32(2)) % 32)
										if v507 == int32(0) {
										} else {
											base.MemoryFill(m, v25+int32(8), int32(0), v507)
										}
									}
									v515 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v515)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v515
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v515)
								} else {
								}
								if v34 != 0 {
									v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
									if v523 == int32(0) {
									} else {
										v527 = v523 << (uint(int32(2)) % 32)
										if v527 == int32(0) {
										} else {
											base.MemoryFill(m, v34+int32(8), int32(0), v527)
										}
									}
									v535 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v535)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v535
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v535)
								} else {
								}
								v543 = v501
								v547 = v543
								m.G0 = v12
								return v547
							}
						} else {
							v195 = int32(0)
							v198 = int32(-98)
							if v37 == v195 {
								v218 = v198
							} else {
								if l1 == int32(0) {
									v218 = v198
								} else {
									v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
									if v203 == int32(0) {
										v218 = v198
									} else {
										v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
										if v206 == int32(1) {
											v218 = v198
										} else {
											v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
											if v209 == int32(1) {
												v218 = v198
											} else {
												v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 2))))
												if base.Ui32(v212) <= base.Ui32(v203<<(uint(int32(1))%32)) {
													v218 = v198
												} else {
													F__sp_mont_red(m, v37, l1, l2, v195)
													mBase = m.M
													v218 = int32(0)
												}
											}
										}
									}
								}
							}
							if v218 != 0 {
								v501 = v218
							} else {
								v220 = F_sp_invmod(m, v37, l1, v25)
								mBase = m.M
								v222 = v220
								if v222 != 0 {
									v501 = v222
								} else {
									v225 = int32(-98)
									if v25 == int32(0) {
										v247 = v225
									} else {
										if v34 == int32(0) {
											v247 = v225
										} else {
											v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2, 2))))
											v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
											if base.Ui32(v230) < base.Ui32(v231<<(uint(int32(1))%32)) {
												v247 = v225
											} else {
												if v231 == int32(0) {
													v237 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v237)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v237
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v237)
												} else {
													F__sp_sqr(m, v25, v34)
													mBase = m.M
												}
												v244 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v244)
												v247 = v244
											}
										}
									}
									if v247 != 0 {
										v501 = v247
									} else {
										v251 = int32(-98)
										if v34 == int32(0) {
											v276 = v251
											v280 = v276
										} else {
											if l1 == int32(0) {
												v276 = v251
												v280 = v276
											} else {
												if v34 == int32(0) {
													v276 = v251
													v280 = v276
												} else {
													v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
													if l1 == v34 {
														if base.Ui32(int32(512)) < base.Ui32(v258) {
															v276 = v251
														} else {
															v275 = F__sp_mod(m, v34, l1, v34)
															mBase = m.M
															v276 = v275
														}
														v280 = v276
													} else {
														if base.Ui32(int32(512)) < base.Ui32(v258) {
															if base.Ui32(int32(512)) < base.Ui32(v258) {
																v276 = v251
															} else {
																v275 = F__sp_mod(m, v34, l1, v34)
																mBase = m.M
																v276 = v275
															}
															v280 = v276
														} else {
															v263 = F_sp_div_2(m, v34, l1, int32(0), v34)
															mBase = m.M
															if v263 != 0 {
																v276 = v263
																v280 = v276
															} else {
																v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
																if v264 == int32(0) {
																	v280 = int32(0)
																} else {
																	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																	if v269 == v270 {
																		v276 = int32(0)
																		v280 = v276
																	} else {
																		v272 = F_sp_add(m, v34, l1, v34)
																		mBase = m.M
																		v280 = v272
																	}
																}
															}
														}
													}
												}
											}
										}
										if v280 != 0 {
											v501 = v280
										} else {
											v284 = int32(-98)
											if v25 == int32(0) {
												v319 = v284
											} else {
												if v34 == int32(0) {
													v319 = v284
												} else {
													if v25 == int32(0) {
														v319 = v284
													} else {
														v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2, 2))))
														v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
														v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
														if base.Ui32(v291) < base.Ui32(v292+v293) {
															v319 = v284
														} else {
															if v292 != 0 {
																v297 = v293
															} else {
																v297 = int32(0)
															}
															if v297 == int32(0) {
																v300 = int32(0)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v300)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v300
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v300)
																v316 = v300
															} else {
																v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																F__sp_mul(m, v25, v34, v25)
																mBase = m.M
																v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																if v312 != 0 {
																	v313 = v307 ^ v308
																} else {
																	v313 = int32(0)
																}
																v316 = v313
															}
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v316)
															v319 = int32(0)
														}
													}
												}
											}
											if v319 != 0 {
												v501 = v319
											} else {
												v324 = int32(-98)
												if v25 == int32(0) {
													v349 = v324
													v353 = v349
												} else {
													if l1 == int32(0) {
														v349 = v324
														v353 = v349
													} else {
														if v25 == int32(0) {
															v349 = v324
															v353 = v349
														} else {
															v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
															if l1 == v25 {
																if base.Ui32(int32(512)) < base.Ui32(v331) {
																	v349 = v324
																} else {
																	v348 = F__sp_mod(m, v25, l1, v25)
																	mBase = m.M
																	v349 = v348
																}
																v353 = v349
															} else {
																if base.Ui32(int32(512)) < base.Ui32(v331) {
																	if base.Ui32(int32(512)) < base.Ui32(v331) {
																		v349 = v324
																	} else {
																		v348 = F__sp_mod(m, v25, l1, v25)
																		mBase = m.M
																		v349 = v348
																	}
																	v353 = v349
																} else {
																	v336 = F_sp_div_2(m, v25, l1, int32(0), v25)
																	mBase = m.M
																	if v336 != 0 {
																		v349 = v336
																		v353 = v349
																	} else {
																		v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																		if v337 == int32(0) {
																			v353 = int32(0)
																		} else {
																			v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																			v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																			if v342 == v343 {
																				v349 = int32(0)
																				v353 = v349
																			} else {
																				v345 = F_sp_add(m, v25, l1, v25)
																				mBase = m.M
																				v353 = v345
																			}
																		}
																	}
																}
															}
														}
													}
												}
												if v353 != 0 {
													v501 = v353
												} else {
													v357 = int32(-98)
													if l0 == int32(0) {
														v392 = v357
													} else {
														if v34 == int32(0) {
															v392 = v357
														} else {
															if l0 == int32(0) {
																v392 = v357
															} else {
																v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
																v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
																v366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
																if base.Ui32(v364) < base.Ui32(v365+v366) {
																	v392 = v357
																} else {
																	if v365 != 0 {
																		v370 = v366
																	} else {
																		v370 = int32(0)
																	}
																	if v370 == int32(0) {
																		v373 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v373)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v373
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v373)
																		v389 = v373
																	} else {
																		v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
																		v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))))
																		F__sp_mul(m, l0, v34, l0)
																		mBase = m.M
																		v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
																		if v385 != 0 {
																			v386 = v380 ^ v381
																		} else {
																			v386 = int32(0)
																		}
																		v389 = v386
																	}
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v389)
																	v392 = int32(0)
																}
															}
														}
													}
													if v392 != 0 {
														v501 = v392
													} else {
														v395 = int32(0)
														v398 = int32(-98)
														if l0 == v395 {
															v418 = v398
														} else {
															if l1 == int32(0) {
																v418 = v398
															} else {
																v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
																if v403 == int32(0) {
																	v418 = v398
																} else {
																	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
																	if v406 == int32(1) {
																		v418 = v398
																	} else {
																		v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																		if v409 == int32(1) {
																			v418 = v398
																		} else {
																			v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
																			if base.Ui32(v412) <= base.Ui32(v403<<(uint(int32(1))%32)) {
																				v418 = v398
																			} else {
																				F__sp_mont_red(m, l0, l1, l2, v395)
																				mBase = m.M
																				v418 = int32(0)
																			}
																		}
																	}
																}
															}
														}
														if v418 != 0 {
															v501 = v418
														} else {
															v421 = l0 + int32(2060)
															v425 = int32(-98)
															if v421 == int32(0) {
																v460 = v425
															} else {
																if v25 == int32(0) {
																	v460 = v425
																} else {
																	if v421 == int32(0) {
																		v460 = v425
																	} else {
																		v432 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 2, 2))))
																		v433 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
																		v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
																		if base.Ui32(v432) < base.Ui32(v433+v434) {
																			v460 = v425
																		} else {
																			if v433 != 0 {
																				v438 = v434
																			} else {
																				v438 = int32(0)
																			}
																			if v438 == int32(0) {
																				v441 = int32(0)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))) = uint16(v441)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = v441
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))) = uint8(v441)
																				v457 = v441
																			} else {
																				v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))))
																				v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))))
																				F__sp_mul(m, v421, v25, v421)
																				mBase = m.M
																				v453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 2))))
																				if v453 != 0 {
																					v454 = v448 ^ v449
																				} else {
																					v454 = int32(0)
																				}
																				v457 = v454
																			}
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))) = uint8(v457)
																			v460 = int32(0)
																		}
																	}
																}
															}
															if v460 != 0 {
																v501 = v460
															} else {
																v463 = int32(0)
																v466 = int32(-98)
																if v421 == v463 {
																	v486 = v466
																} else {
																	if l1 == int32(0) {
																		v486 = v466
																	} else {
																		v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
																		if v471 == int32(0) {
																			v486 = v466
																		} else {
																			v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 1))))
																			if v474 == int32(1) {
																				v486 = v466
																			} else {
																				v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
																				if v477 == int32(1) {
																					v486 = v466
																				} else {
																					v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 2, 2))))
																					if base.Ui32(v480) <= base.Ui32(v471<<(uint(int32(1))%32)) {
																						v486 = v466
																					} else {
																						F__sp_mont_red(m, v421, l1, l2, v463)
																						mBase = m.M
																						v486 = int32(0)
																					}
																				}
																			}
																		}
																	}
																}
																if v486 != 0 {
																	v501 = v486
																} else {
																	if v37 == int32(0) {
																		v499 = int32(-98)
																	} else {
																		v492 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))) = uint8(v492)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = int32(1)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(int32(1))
																		v499 = v492
																	}
																	v501 = v499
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
							if v25 != 0 {
								v503 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
								if v503 == int32(0) {
								} else {
									v507 = v503 << (uint(int32(2)) % 32)
									if v507 == int32(0) {
									} else {
										base.MemoryFill(m, v25+int32(8), int32(0), v507)
									}
								}
								v515 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v515)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v515
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v515)
							} else {
							}
							if v34 != 0 {
								v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
								if v523 == int32(0) {
								} else {
									v527 = v523 << (uint(int32(2)) % 32)
									if v527 == int32(0) {
									} else {
										base.MemoryFill(m, v34+int32(8), int32(0), v527)
									}
								}
								v535 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))) = uint16(v535)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v535
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 1))) = uint8(v535)
							} else {
							}
							v543 = v501
							v547 = v543
							m.G0 = v12
							return v547
						}
					}
				}
			}
		}
	}
}
