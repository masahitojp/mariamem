package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_del_point_h(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	if l0 == int32(0) {
		return
	} else {
		if l0 != 0 {
			v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
			if v6 == int32(0) {
			} else {
				v10 = v6 << (uint(int32(2)) % 32)
				if v10 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(8), int32(0), v10)
				}
			}
			v18 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v18)
		} else {
		}
		v26 = l0 + int32(2060)
		if v26 != 0 {
			v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
			if v28 == int32(0) {
			} else {
				v32 = v28 << (uint(int32(2)) % 32)
				if v32 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(2068), int32(0), v32)
				}
			}
			v40 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v40
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v40)
		} else {
		}
		v48 = l0 + int32(4120)
		if v48 != 0 {
			v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 2))))
			if v50 == int32(0) {
			} else {
				v54 = v50 << (uint(int32(2)) % 32)
				if v54 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(4128), int32(0), v54)
				}
			}
			v62 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 2))) = uint16(v62)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v62
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 1))) = uint8(v62)
		} else {
		}
		v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6180, 1))))
		if v69&int32(1) == int32(0) {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_wc_ecc_export_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	v6 = int32(-173)
	if l0 == int32(0) {
		v75 = v6
	} else {
		if l1 == int32(0) {
			v75 = v6
		} else {
			if l2 == int32(0) {
				v75 = v6
			} else {
				v13 = int32(-170)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if base.Ui32(v14-int32(5)) < base.Ui32(int32(-6)) {
					v75 = v13
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v19 == int32(0) {
						v75 = v13
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v23&int32(-2) != int32(2) {
							v75 = int32(-173)
						} else {
							v29 = l0 + int32(6208)
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
							v34 = m.G0
							v36 = v34 - int32(16)
							m.G0 = v36
							v38 = int32(-173)
							if v29 == int32(0) {
								v71 = v38
							} else {
								if l1 == int32(0) {
									v71 = v38
								} else {
									if l2 == int32(0) {
										v71 = v38
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v30
										if base.Ui32(v59) < base.Ui32(v30) {
											v71 = int32(-132)
										} else {
											if v30 != 0 {
												base.MemoryFill(m, l1, int32(0), v30)
											} else {
											}
											v65 = F_sp_unsigned_bin_size(m, v29)
											mBase = m.M
											v68 = F_sp_to_unsigned_bin(m, v29, l1+(v30-v65))
											mBase = m.M
											v71 = v68
										}
									}
								}
							}
							m.G0 = v36 + int32(16)
							v75 = v71
						}
					}
				}
			}
		}
	}
	return v75
}
func F_wc_ecc_export_public_raw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 == int32(0) {
			return int32(-173)
		} else {
			if l2 == int32(0) {
				return int32(-173)
			} else {
				if l3 == int32(0) {
					return int32(-173)
				} else {
					if l4 == int32(0) {
						return int32(-173)
					} else {
						v28 = int32(-170)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v29-int32(5)) < base.Ui32(int32(-6)) {
							v139 = v28
							return v139
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v34 == int32(0) {
								v139 = v28
								return v139
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v37 == int32(3) {
									return int32(-173)
								} else {
									v43 = l0 + int32(24)
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
									v48 = m.G0
									v50 = v48 - int32(16)
									m.G0 = v50
									v52 = int32(-173)
									if v43 == int32(0) {
										v85 = v52
									} else {
										if l1 == int32(0) {
											v85 = v52
										} else {
											if l2 == int32(0) {
												v85 = v52
											} else {
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v44
												if base.Ui32(v73) < base.Ui32(v44) {
													v85 = int32(-132)
												} else {
													if v44 != 0 {
														base.MemoryFill(m, l1, int32(0), v44)
													} else {
													}
													v79 = F_sp_unsigned_bin_size(m, v43)
													mBase = m.M
													v82 = F_sp_to_unsigned_bin(m, v43, l1+(v44-v79))
													mBase = m.M
													v85 = v82
												}
											}
										}
									}
									m.G0 = v50 + int32(16)
									if v85 != 0 {
										v139 = v85
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v90 == int32(3) {
											v139 = int32(-173)
										} else {
											v94 = l0 + int32(2084)
											v98 = m.G0
											v100 = v98 - int32(16)
											m.G0 = v100
											v102 = int32(-173)
											if v94 == int32(0) {
												v135 = v102
											} else {
												if l3 == int32(0) {
													v135 = v102
												} else {
													if l4 == int32(0) {
														v135 = v102
													} else {
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v44
														if base.Ui32(v123) < base.Ui32(v44) {
															v135 = int32(-132)
														} else {
															if v44 != 0 {
																base.MemoryFill(m, l3, int32(0), v44)
															} else {
															}
															v129 = F_sp_unsigned_bin_size(m, v94)
															mBase = m.M
															v132 = F_sp_to_unsigned_bin(m, v94, l3+(v44-v129))
															mBase = m.M
															v135 = v132
														}
													}
												}
											}
											m.G0 = v100 + int32(16)
											v139 = v135
										}
									}
									return v139
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_ecc_gen_k(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v11 = int32(-173)
	if l0 == int32(0) {
		v360 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(80)
	return v360
L2:
	;
	if l1 < int32(0) {
		v360 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(int32(66)) < base.Ui32(l1) {
		v360 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 == int32(0) {
		v360 = v11
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l3 == int32(0) {
		v360 = v11
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v23 = l1 + int32(8)
	v24 = F_wc_RNG_GenerateBlock(m, l0, v9, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v354 = base.AtomicFence(m)
	base.MemoryFill(m, v9, int32(0), int32(74))
	v358 = base.AtomicFence(m)
	v360 = v353
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v24 != 0 {
		v353 = v24
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v34 = m.G0
	v36 = v34 - int32(16)
	v37 = int32(-98)
	if l2 == int32(0) {
		v220 = v37
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v220 != 0 {
		v353 = v220
		goto L7
	} else {
		goto L40
	}
L12:
	;
	goto L11
L13:
	;
	if v23 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v41 = v9
	goto L16
L15:
	;
	v41 = int32(1)
	goto L16
L16:
	;
	if v41 == int32(0) {
		v220 = v37
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v44<<(uint(int32(2))%32)) < base.Ui32(v23) {
		v220 = v37
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v49 = l1 + int32(11)
	v51 = int32(base.Ui32(v49) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v51)
	v54 = v23 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v23) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v62 = v49
	v66 = l2 + int32(8)
	goto L22
L20:
	;
	v96 = v54
	goto L21
L21:
	;
	v100 = int32(0)
	if v100 <= v96 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v62-int32(7))), 0, 4)))
	v77 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(base.Ui32((v71^base.I32_rotr(v71, int32(16)))&int32(-16711936))>>(uint(v77)%32)) ^ base.I32_rotr(v71, v77)
	v83 = int32(4)
	v86 = v62 - v83
	if base.Ui32(int32(6)) < base.Ui32(v86) {
		v62 = v86
		v66 = v66 + v83
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v96 = v86 - int32(4)
	goto L21
L24:
	;
	goto L23
L25:
	;
	v104 = l2 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v51<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v96 - int32(1) {
	case 0:
		goto L29
	case 1:
		goto L30
	default:
		goto L28
	}
L26:
	;
	v129 = v51
	goto L27
L27:
	;
	v130 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v130)
	v133 = v129 & v130
	if v133 == int32(0) {
		v213 = v100
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v54)), 0, 1))) = uint8(v125)
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v129 = v127
	goto L27
L29:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v104-int32(2))), 0, 1))) = uint8(v122)
	goto L28
L30:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v104-int32(3))), 0, 1))) = uint8(v117)
	goto L29
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v213)
	v220 = int32(0)
	goto L12
L32:
	;
	if v129&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v142 = v133 - int32(1)
	v146 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8)+v142<<(uint(int32(2))%32))), 0, 4))))
	v152 = v138 & base.I32_wrap_i64(int64(base.Ui64(v146-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v152)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v156 = v142
	v157 = v154 + v129
	goto L35
L34:
	;
	v156 = v133
	v157 = v129
	goto L35
L35:
	;
	if v129&int32(65535) == int32(1) {
		v213 = v157
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v162 = int32(2)
	v170 = l2 + v156<<(uint(v162)%32)
	v172 = v156 + v162
	v174 = v157
	goto L37
L37:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(4))), 0, 4))))
	v180 = int64(1)
	v182 = int64(32)
	v185 = v176 & base.I32_wrap_i64(int64(base.Ui64(v179-v180)>>(uint(v182)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v185)
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))))
	v195 = v188 & base.I32_wrap_i64(int64(base.Ui64(v189-v180)>>(uint(v182)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v195)
	v199 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	v201 = v199 + (v187 + v174)
	v202 = int32(2)
	v203 = v172 - v202
	if v202 < v203 {
		v170 = v170 - int32(8)
		v172 = v203
		v174 = v201
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v213 = v201
	goto L31
L39:
	;
	goto L38
L40:
	;
	if l2 == l3 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v313 != int32(-1) {
		goto L67
	} else {
		goto L68
	}
L42:
	;
	v313 = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v233 = int32(-1)
	if l2 == int32(0) {
		v302 = v233
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v313 = v302
	goto L41
L46:
	;
	if l3 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v313 = int32(1)
	goto L41
L48:
	;
	goto L49
L49:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v240) < base.Ui32(v239) {
		v302 = v233
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v242 = int32(1)
	if base.Ui32(v239) < base.Ui32(v240) {
		v302 = v242
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v245) < base.Ui32(v244) {
		v290 = v242
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if v239 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L53:
	;
	if base.Ui32(v244) < base.Ui32(v245) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v290 = int32(-1)
	goto L52
L55:
	;
	v248 = int32(0)
	if v244 == v248 {
		v290 = v248
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v256 = v244<<(uint(int32(2))%32) + int32(4)
	v259 = l2 + v256
	v260 = l3 + v256
	v265 = v244 + int32(1)
	goto L57
L57:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if base.Ui32(v267) < base.Ui32(v266) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v290 = v248
	goto L52
L59:
	;
	v290 = int32(1)
	goto L52
L60:
	;
	goto L61
L61:
	;
	if base.Ui32(v266) < base.Ui32(v267) {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	v271 = int32(4)
	v276 = v265 - int32(1)
	if int32(2) <= v276 {
		v259 = v259 - v271
		v260 = v260 - v271
		v265 = v276
		goto L57
	} else {
		goto L63
	}
L63:
	;
	goto L58
L64:
	;
	v298 = int32(0) - v290
	goto L66
L65:
	;
	v298 = v290
	goto L66
L66:
	;
	v302 = v298
	goto L45
L67:
	;
	v318 = int32(-98)
	if l2 == int32(0) {
		v343 = v318
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v351 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v351 != 0 {
		goto L85
	} else {
		goto L86
	}
L70:
	;
	if v347 != 0 {
		v353 = v347
		goto L7
	} else {
		goto L84
	}
L71:
	;
	v347 = v343
	goto L70
L72:
	;
	if l3 == int32(0) {
		v343 = v318
		goto L71
	} else {
		goto L73
	}
L73:
	;
	if l2 == int32(0) {
		v343 = v318
		goto L71
	} else {
		goto L74
	}
L74:
	;
	v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if l3 == l2 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	if base.Ui32(int32(512)) < base.Ui32(v325) {
		v343 = v318
		goto L71
	} else {
		goto L83
	}
L76:
	;
	if base.Ui32(int32(512)) < base.Ui32(v325) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v330 = F_sp_div_2(m, l2, l3, int32(0), l2)
	mBase = m.M
	if v330 != 0 {
		v343 = v330
		goto L71
	} else {
		goto L78
	}
L78:
	;
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v331 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v347 = int32(0)
	goto L70
L80:
	;
	goto L81
L81:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v336 == v337 {
		v343 = int32(0)
		goto L71
	} else {
		goto L82
	}
L82:
	;
	v339 = F_sp_add(m, l2, l3, l2)
	mBase = m.M
	v347 = v339
	goto L70
L83:
	;
	v342 = F__sp_mod(m, l2, l3, l2)
	mBase = m.M
	v343 = v342
	goto L71
L84:
	;
	goto L69
L85:
	;
	v352 = int32(0)
	goto L87
L86:
	;
	v352 = int32(-121)
	goto L87
L87:
	;
	v353 = v352
	goto L7
}
func F_wc_ecc_get_curve_idx_from_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v7 = int32(0)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817288, 0, 1))))
	if v10 == v7 {
		v33 = l0
		v35 = v7
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v37-v39 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v37 = F_tolower(m, v35)
	mBase = m.M
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	v39 = F_tolower(m, v38)
	mBase = m.M
	goto L4
L6:
	;
	v15 = int32(8817289)
	v16 = l0
	v17 = v10
	goto L7
L7:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v20 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v33 = v28
	v35 = v7
	goto L5
L9:
	;
	v33 = v16
	v35 = v17
	goto L5
L10:
	;
	goto L11
L11:
	;
	if v17 == v20 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v27 = int32(1)
	v28 = v16 + v27
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v29 != 0 {
		v15 = v15 + v27
		v16 = v28
		v17 = v29
		goto L7
	} else {
		goto L15
	}
L13:
	;
	v24 = F_tolower(m, v17)
	mBase = m.M
	v25 = F_tolower(m, v20)
	mBase = m.M
	if v24 == v25 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v33 = v16
	v35 = v17
	goto L5
L15:
	;
	goto L8
L16:
	;
	return int32(0)
L17:
	;
	goto L18
L18:
	;
	v46 = int32(0)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817247, 0, 1))))
	if v49 == v46 {
		v72 = l0
		v74 = v46
		goto L20
	} else {
		goto L21
	}
L19:
	;
	if v76-v78 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L20:
	;
	v76 = F_tolower(m, v74)
	mBase = m.M
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	v78 = F_tolower(m, v77)
	mBase = m.M
	goto L19
L21:
	;
	v54 = int32(8817248)
	v55 = l0
	v56 = v49
	goto L22
L22:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v59 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v72 = v67
	v74 = v46
	goto L20
L24:
	;
	v72 = v55
	v74 = v56
	goto L20
L25:
	;
	goto L26
L26:
	;
	if v56 == v59 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v66 = int32(1)
	v67 = v55 + v66
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v68 != 0 {
		v54 = v54 + v66
		v55 = v67
		v56 = v68
		goto L22
	} else {
		goto L30
	}
L28:
	;
	v63 = F_tolower(m, v56)
	mBase = m.M
	v64 = F_tolower(m, v59)
	mBase = m.M
	if v63 == v64 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v72 = v55
	v74 = v56
	goto L20
L30:
	;
	goto L23
L31:
	;
	return int32(1)
L32:
	;
	goto L33
L33:
	;
	v85 = int32(0)
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817268, 0, 1))))
	if v88 == v85 {
		v111 = l0
		v113 = v85
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v115-v117 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L35:
	;
	v115 = F_tolower(m, v113)
	mBase = m.M
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	v117 = F_tolower(m, v116)
	mBase = m.M
	goto L34
L36:
	;
	v93 = int32(8817269)
	v94 = l0
	v95 = v88
	goto L37
L37:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v98 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v111 = v106
	v113 = v85
	goto L35
L39:
	;
	v111 = v94
	v113 = v95
	goto L35
L40:
	;
	goto L41
L41:
	;
	if v95 == v98 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v105 = int32(1)
	v106 = v94 + v105
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v107 != 0 {
		v93 = v93 + v105
		v94 = v106
		v95 = v107
		goto L37
	} else {
		goto L45
	}
L43:
	;
	v102 = F_tolower(m, v95)
	mBase = m.M
	v103 = F_tolower(m, v98)
	mBase = m.M
	if v102 == v103 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v111 = v94
	v113 = v95
	goto L35
L45:
	;
	goto L38
L46:
	;
	return int32(2)
L47:
	;
	goto L48
L48:
	;
	v124 = int32(0)
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817278, 0, 1))))
	if v127 == v124 {
		v150 = l0
		v152 = v124
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v154-v156 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L50:
	;
	v154 = F_tolower(m, v152)
	mBase = m.M
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v156 = F_tolower(m, v155)
	mBase = m.M
	goto L49
L51:
	;
	v132 = int32(8817279)
	v133 = l0
	v134 = v127
	goto L52
L52:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v137 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v150 = v145
	v152 = v124
	goto L50
L54:
	;
	v150 = v133
	v152 = v134
	goto L50
L55:
	;
	goto L56
L56:
	;
	if v134 == v137 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v144 = int32(1)
	v145 = v133 + v144
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v146 != 0 {
		v132 = v132 + v144
		v133 = v145
		v134 = v146
		goto L52
	} else {
		goto L60
	}
L58:
	;
	v141 = F_tolower(m, v134)
	mBase = m.M
	v142 = F_tolower(m, v137)
	mBase = m.M
	if v141 == v142 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v150 = v133
	v152 = v134
	goto L50
L60:
	;
	goto L53
L61:
	;
	return int32(3)
L62:
	;
	goto L63
L63:
	;
	v165 = int32(0)
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817298, 0, 1))))
	if v168 == v165 {
		v191 = l0
		v193 = v165
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v195-v197 != 0 {
		goto L76
	} else {
		goto L77
	}
L65:
	;
	v195 = F_tolower(m, v193)
	mBase = m.M
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v197 = F_tolower(m, v196)
	mBase = m.M
	goto L64
L66:
	;
	v173 = int32(8817299)
	v174 = l0
	v175 = v168
	goto L67
L67:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v178 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	v191 = v186
	v193 = v165
	goto L65
L69:
	;
	v191 = v174
	v193 = v175
	goto L65
L70:
	;
	goto L71
L71:
	;
	if v175 == v178 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v185 = int32(1)
	v186 = v174 + v185
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v187 != 0 {
		v173 = v173 + v185
		v174 = v186
		v175 = v187
		goto L67
	} else {
		goto L75
	}
L73:
	;
	v182 = F_tolower(m, v175)
	mBase = m.M
	v183 = F_tolower(m, v178)
	mBase = m.M
	if v182 == v183 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v191 = v174
	v193 = v175
	goto L65
L75:
	;
	goto L68
L76:
	;
	v199 = int32(-1)
	goto L78
L77:
	;
	v199 = int32(4)
	goto L78
L78:
	;
	return v199
}
func F_wc_ecc_import_point_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	v7 = int32(-170)
	if l2 < int32(0) {
		v75 = v7
		v83 = v75
	} else {
		if l0 == int32(0) {
			v75 = v7
			v83 = v75
		} else {
			if l3 == int32(0) {
				v75 = v7
				v83 = v75
			} else {
				if base.Ui32(int32(4)) < base.Ui32(l2) {
					v75 = v7
					v83 = v75
				} else {
					if l1&int32(1) == int32(0) {
						v75 = v7
						v83 = v75
					} else {
						F_sp_clear(m, l3)
						mBase = m.M
						v22 = l3 + int32(2060)
						F_sp_clear(m, v22)
						mBase = m.M
						v25 = l3 + int32(4120)
						F_sp_clear(m, v25)
						mBase = m.M
						v27 = int32(0)
						v30 = F_sp_init_multi(m, l3, v22, v25, v27, v27, v27)
						mBase = m.M
						if v30 != 0 {
							v83 = int32(-125)
						} else {
							v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							if base.Ui32((v35-int32(5))&int32(255)) < base.Ui32(int32(253)) {
								v42 = int32(-140)
							} else {
								v42 = int32(0)
							}
							if v35&int32(254) == int32(2) {
								v47 = int32(-174)
							} else {
								v47 = v42
							}
							if v47 != 0 {
								v69 = v47
								F_sp_clear(m, l3)
								mBase = m.M
								F_sp_clear(m, v22)
								mBase = m.M
								F_sp_clear(m, v25)
								mBase = m.M
								v75 = v69
								v83 = v75
							} else {
								v49 = int32(1)
								v52 = int32(base.Ui32(l1-v49) >> (uint(v49) % 32))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2*int32(52)+int32(18535264))), 0, 4)))
								if v52 != v57 {
									v69 = int32(-170)
									F_sp_clear(m, l3)
									mBase = m.M
									F_sp_clear(m, v22)
									mBase = m.M
									F_sp_clear(m, v25)
									mBase = m.M
									v75 = v69
									v83 = v75
								} else {
									v60 = l0 + int32(1)
									v61 = F_sp_read_unsigned_bin(m, l3, v60, v52)
									mBase = m.M
									if v61 != 0 {
										v69 = v61
										F_sp_clear(m, l3)
										mBase = m.M
										F_sp_clear(m, v22)
										mBase = m.M
										F_sp_clear(m, v25)
										mBase = m.M
										v75 = v69
										v83 = v75
									} else {
										v63 = F_sp_read_unsigned_bin(m, v22, v52+v60, v52)
										mBase = m.M
										if v63 != 0 {
											v69 = v63
											F_sp_clear(m, l3)
											mBase = m.M
											F_sp_clear(m, v22)
											mBase = m.M
											F_sp_clear(m, v25)
											mBase = m.M
											v75 = v69
											v83 = v75
										} else {
											v65 = F_sp_set(m, v25, int32(1))
											mBase = m.M
											if v65 != 0 {
												v69 = v65
												F_sp_clear(m, l3)
												mBase = m.M
												F_sp_clear(m, v22)
												mBase = m.M
												F_sp_clear(m, v25)
												mBase = m.M
												v75 = v69
												v83 = v75
											} else {
												v83 = int32(0)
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
	return v83
}
func F_wc_ecc_import_raw_private(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v236 int64
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int64
	_ = v279
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v508 int64
	_ = v508
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int64
	_ = v541
	var v542 int64
	_ = v542
	var v544 int64
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int64
	_ = v551
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v675 int32
	_ = v675
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v802 int64
	_ = v802
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v835 int64
	_ = v835
	var v836 int64
	_ = v836
	var v838 int64
	_ = v838
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int64
	_ = v845
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v869 int32
	_ = v869
	var v876 int32
	_ = v876
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v918 int32
	_ = v918
	var v926 int32
	_ = v926
	var v930 int32
	_ = v930
	var v938 int32
	_ = v938
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v958 int32
	_ = v958
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	v11 = int32(-173)
	if l0 == int32(0) {
		v898 = v11
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v52 != 0 {
		goto L203
	} else {
		goto L204
	}
L2:
	;
	return v898
L3:
	;
	if l1 == int32(0) {
		v898 = v11
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l2 == int32(0) {
		v898 = v11
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
	if l4 < v18 {
		v898 = v11
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v22 != int32(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
	v29 = int32(-172)
	if base.Ui32(int32(16)) < base.Ui32(l4) {
		v898 = v29
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v50 = l0 + int32(6208)
	v52 = l0 + int32(24)
	v54 = l0 + int32(2084)
	v56 = l0 + int32(4144)
	if v50 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if int32(base.Ui32(int32(114833))>>(uint(l4)%32))&int32(1) == int32(0) {
		v898 = v29
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32)+int32(18535628))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v42
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(15954448))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
	goto L9
L12:
	;
	goto L32
L13:
	;
	v59 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))) = uint16(v59)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v59)
	v65 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 2))) = uint16(v65)
	goto L15
L14:
	;
	goto L15
L15:
	;
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v67 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v67
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 1))) = uint8(v67)
	v73 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2, 2))) = uint16(v73)
	goto L18
L17:
	;
	goto L18
L18:
	;
	if v54 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v75 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v75)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v75
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 1))) = uint8(v75)
	v81 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 2))) = uint16(v81)
	goto L21
L20:
	;
	goto L21
L21:
	;
	if v56 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v83 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v83
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v83)
	v89 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 2))) = uint16(v89)
	goto L24
L23:
	;
	goto L24
L24:
	;
	goto L26
L26:
	;
	goto L27
L27:
	;
	goto L29
L29:
	;
	goto L30
L30:
	;
	goto L12
L32:
	;
	goto L33
L33:
	;
	v110 = int32(-173)
	if l5 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v317 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L35:
	;
	v115 = F_sp_read_radix(m, v52, l1, int32(16))
	mBase = m.M
	v316 = v115
	goto L34
L36:
	;
	goto L37
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v124 = m.G0
	v126 = v124 - int32(16)
	v127 = int32(-98)
	if v52 == int32(0) {
		v310 = v127
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v316 = v310
	goto L34
L39:
	;
	goto L38
L40:
	;
	if v117 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v131 = l1
	goto L43
L42:
	;
	v131 = int32(1)
	goto L43
L43:
	;
	if v131 == int32(0) {
		v310 = v127
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 2, 2))))
	if base.Ui32(v134<<(uint(int32(2))%32)) < base.Ui32(v117) {
		v310 = v127
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v139 = v117 + int32(3)
	v141 = int32(base.Ui32(v139) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v141)
	v144 = v117 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v117) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v152 = v139
	v156 = l0 + int32(32)
	goto L49
L47:
	;
	v186 = v144
	goto L48
L48:
	;
	v190 = int32(0)
	if v190 <= v186 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v152-int32(7))), 0, 4)))
	v167 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(base.Ui32((v161^base.I32_rotr(v161, int32(16)))&int32(-16711936))>>(uint(v167)%32)) ^ base.I32_rotr(v161, v167)
	v173 = int32(4)
	v176 = v152 - v173
	if base.Ui32(int32(6)) < base.Ui32(v176) {
		v152 = v176
		v156 = v156 + v173
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v186 = v176 - int32(4)
	goto L48
L51:
	;
	goto L50
L52:
	;
	v194 = l0 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v141<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v186 - int32(1) {
	case 0:
		goto L56
	case 1:
		goto L57
	default:
		goto L55
	}
L53:
	;
	v219 = v141
	goto L54
L54:
	;
	v220 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))) = uint16(v220)
	v223 = v219 & v220
	if v223 == int32(0) {
		v303 = v190
		goto L58
	} else {
		goto L59
	}
L55:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194+v144)), 0, 1))) = uint8(v215)
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	v219 = v217
	goto L54
L56:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v194-int32(2))), 0, 1))) = uint8(v212)
	goto L55
L57:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v194-int32(3))), 0, 1))) = uint8(v207)
	goto L56
L58:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v303)
	v310 = int32(0)
	goto L39
L59:
	;
	if v219&int32(1) != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v232 = v223 - int32(1)
	v236 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32)+v232<<(uint(int32(2))%32))), 0, 4))))
	v242 = v228 & base.I32_wrap_i64(int64(base.Ui64(v236-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))) = uint16(v242)
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v246 = v232
	v247 = v244 + v219
	goto L62
L61:
	;
	v246 = v223
	v247 = v219
	goto L62
L62:
	;
	if v219&int32(65535) == int32(1) {
		v303 = v247
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v252 = int32(2)
	v260 = v52 + v246<<(uint(v252)%32)
	v262 = v246 + v252
	v264 = v247
	goto L64
L64:
	;
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v269 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(4))), 0, 4))))
	v270 = int64(1)
	v272 = int64(32)
	v275 = v266 & base.I32_wrap_i64(int64(base.Ui64(v269-v270)>>(uint(v272)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))) = uint16(v275)
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v279 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))))
	v285 = v278 & base.I32_wrap_i64(int64(base.Ui64(v279-v270)>>(uint(v272)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))) = uint16(v285)
	v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 14, 2))))
	v291 = v289 + (v277 + v264)
	v292 = int32(2)
	v293 = v262 - v292
	if v292 < v293 {
		v260 = v260 - int32(8)
		v262 = v293
		v264 = v291
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v303 = v291
	goto L58
L66:
	;
	goto L65
L67:
	;
	v320 = v110
	goto L69
L68:
	;
	v320 = v316
	goto L69
L69:
	;
	v321 = int32(0)
	if v52 == v321 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v383 < v381 {
		goto L90
	} else {
		goto L91
	}
L71:
	;
	v381 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v327 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v381 = (v371 + int32(7)) >> (uint(int32(3)) % 32)
	goto L70
L75:
	;
	v371 = v321
	goto L74
L76:
	;
	goto L77
L77:
	;
	v339 = v327<<(uint(int32(2))%32) + v52 + int32(4)
	v341 = v327 << (uint(int32(5)) % 32)
	v342 = v327 + int32(1)
	goto L79
L78:
	;
	if base.Ui32(v343) <= base.Ui32(int32(65535)) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v343 != 0 {
		goto L78
	} else {
		goto L81
	}
L80:
	;
	v371 = int32(0)
	goto L74
L81:
	;
	v349 = v342 - int32(1)
	if int32(2) <= v349 {
		v339 = v339 - int32(4)
		v341 = v341 - int32(32)
		v342 = v349
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v371 = v341 - base.I32_clz(v343)
	goto L74
L84:
	;
	goto L85
L85:
	;
	if v343 < int32(0) {
		v371 = v341
		goto L74
	} else {
		goto L86
	}
L86:
	;
	v360 = v343
	v361 = v341
	goto L87
L87:
	;
	v363 = int32(1)
	v364 = v361 - v363
	v366 = v360 << (uint(v363) % 32)
	if int32(0) <= v366 {
		v360 = v366
		v361 = v364
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v371 = v364
	goto L74
L89:
	;
	goto L88
L90:
	;
	v385 = v110
	goto L92
L91:
	;
	v385 = v320
	goto L92
L92:
	;
	if v385 != 0 {
		v903 = v385
		goto L1
	} else {
		goto L93
	}
L93:
	;
	if l5 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v589 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
	v590 = int32(0)
	if v54 == v590 {
		goto L128
	} else {
		goto L129
	}
L95:
	;
	v389 = F_sp_read_radix(m, v54, l2, int32(16))
	mBase = m.M
	v588 = v389
	goto L94
L96:
	;
	goto L97
L97:
	;
	v396 = m.G0
	v398 = v396 - int32(16)
	v399 = int32(-98)
	if v54 == int32(0) {
		v582 = v399
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v588 = v582
	goto L94
L99:
	;
	goto L98
L100:
	;
	if v383 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v403 = l2
	goto L103
L102:
	;
	v403 = int32(1)
	goto L103
L103:
	;
	if v403 == int32(0) {
		v582 = v399
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 2))))
	if base.Ui32(v406<<(uint(int32(2))%32)) < base.Ui32(v383) {
		v582 = v399
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v411 = v383 + int32(3)
	v413 = int32(base.Ui32(v411) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v413)
	v416 = v383 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v383) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v424 = v411
	v428 = l0 + int32(2092)
	goto L109
L107:
	;
	v458 = v416
	goto L108
L108:
	;
	v462 = int32(0)
	if v462 <= v458 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v424-int32(7))), 0, 4)))
	v439 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4))) = int32(base.Ui32((v433^base.I32_rotr(v433, int32(16)))&int32(-16711936))>>(uint(v439)%32)) ^ base.I32_rotr(v433, v439)
	v445 = int32(4)
	v448 = v424 - v445
	if base.Ui32(int32(6)) < base.Ui32(v448) {
		v424 = v448
		v428 = v428 + v445
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v458 = v448 - int32(4)
	goto L108
L111:
	;
	goto L110
L112:
	;
	v466 = l0 + int32(2092)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+v413<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v458 - int32(1) {
	case 0:
		goto L116
	case 1:
		goto L117
	default:
		goto L115
	}
L113:
	;
	v491 = v413
	goto L114
L114:
	;
	v492 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))) = uint16(v492)
	v495 = v491 & v492
	if v495 == int32(0) {
		v575 = v462
		goto L118
	} else {
		goto L119
	}
L115:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+v416)), 0, 1))) = uint8(v487)
	v489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v491 = v489
	goto L114
L116:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v466-int32(2))), 0, 1))) = uint8(v484)
	goto L115
L117:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v466-int32(3))), 0, 1))) = uint8(v479)
	goto L116
L118:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v575)
	v582 = int32(0)
	goto L99
L119:
	;
	if v491&int32(1) != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v504 = v495 - int32(1)
	v508 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(2092)+v504<<(uint(int32(2))%32))), 0, 4))))
	v514 = v500 & base.I32_wrap_i64(int64(base.Ui64(v508-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))) = uint16(v514)
	v516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v518 = v504
	v519 = v516 + v491
	goto L122
L121:
	;
	v518 = v495
	v519 = v491
	goto L122
L122:
	;
	if v491&int32(65535) == int32(1) {
		v575 = v519
		goto L118
	} else {
		goto L123
	}
L123:
	;
	v524 = int32(2)
	v532 = v54 + v518<<(uint(v524)%32)
	v534 = v518 + v524
	v536 = v519
	goto L124
L124:
	;
	v538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v541 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+int32(4))), 0, 4))))
	v542 = int64(1)
	v544 = int64(32)
	v547 = v538 & base.I32_wrap_i64(int64(base.Ui64(v541-v542)>>(uint(v544)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))) = uint16(v547)
	v549 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v551 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))))
	v557 = v550 & base.I32_wrap_i64(int64(base.Ui64(v551-v542)>>(uint(v544)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))) = uint16(v557)
	v561 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 14, 2))))
	v563 = v561 + (v549 + v536)
	v564 = int32(2)
	v565 = v534 - v564
	if v564 < v565 {
		v532 = v532 - int32(8)
		v534 = v565
		v536 = v563
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v575 = v563
	goto L118
L126:
	;
	goto L125
L127:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	if v652 < v650 {
		goto L147
	} else {
		goto L148
	}
L128:
	;
	v650 = int32(0)
	goto L127
L129:
	;
	goto L130
L130:
	;
	v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	if v596 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v650 = (v640 + int32(7)) >> (uint(int32(3)) % 32)
	goto L127
L132:
	;
	v640 = v590
	goto L131
L133:
	;
	goto L134
L134:
	;
	v608 = v596<<(uint(int32(2))%32) + v54 + int32(4)
	v610 = v596 << (uint(int32(5)) % 32)
	v611 = v596 + int32(1)
	goto L136
L135:
	;
	if base.Ui32(v612) <= base.Ui32(int32(65535)) {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	if v612 != 0 {
		goto L135
	} else {
		goto L138
	}
L137:
	;
	v640 = int32(0)
	goto L131
L138:
	;
	v618 = v611 - int32(1)
	if int32(2) <= v618 {
		v608 = v608 - int32(4)
		v610 = v610 - int32(32)
		v611 = v618
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	v640 = v610 - base.I32_clz(v612)
	goto L131
L141:
	;
	goto L142
L142:
	;
	if v612 < int32(0) {
		v640 = v610
		goto L131
	} else {
		goto L143
	}
L143:
	;
	v629 = v612
	v630 = v610
	goto L144
L144:
	;
	v632 = int32(1)
	v633 = v630 - v632
	v635 = v629 << (uint(v632) % 32)
	if int32(0) <= v635 {
		v629 = v635
		v630 = v633
		goto L144
	} else {
		goto L146
	}
L145:
	;
	v640 = v633
	goto L131
L146:
	;
	goto L145
L147:
	;
	v903 = int32(-173)
	goto L1
L148:
	;
	goto L149
L149:
	;
	if v589&int32(255) == int32(1) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v660 = int32(-173)
	goto L152
L151:
	;
	v660 = v588
	goto L152
L152:
	;
	if v660 != 0 {
		v903 = v660
		goto L1
	} else {
		goto L153
	}
L153:
	;
	v661 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v661 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	if v56 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	v662 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	if v662 != 0 {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v903 = int32(-215)
	goto L1
L157:
	;
	if v675 != 0 {
		v903 = v675
		goto L1
	} else {
		goto L161
	}
L158:
	;
	v675 = int32(-98)
	goto L157
L159:
	;
	goto L160
L160:
	;
	v668 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(int32(1))
	v675 = v668
	goto L157
L161:
	;
	if l3 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v898 = int32(0)
	goto L2
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
	if l5 == int32(1) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	goto L162
L166:
	;
	v883 = int32(-173)
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	if v884 == int32(0) {
		v903 = v883
		goto L1
	} else {
		goto L199
	}
L167:
	;
	v681 = F_sp_read_radix(m, v50, l3, int32(16))
	mBase = m.M
	v882 = v681
	goto L166
L168:
	;
	goto L169
L169:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 0, 4)))
	v690 = m.G0
	v692 = v690 - int32(16)
	v693 = int32(-98)
	if v50 == int32(0) {
		v876 = v693
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v882 = v876
	goto L166
L171:
	;
	goto L170
L172:
	;
	if v683 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v697 = l3
	goto L175
L174:
	;
	v697 = int32(1)
	goto L175
L175:
	;
	if v697 == int32(0) {
		v876 = v693
		goto L171
	} else {
		goto L176
	}
L176:
	;
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 2))))
	if base.Ui32(v700<<(uint(int32(2))%32)) < base.Ui32(v683) {
		v876 = v693
		goto L171
	} else {
		goto L177
	}
L177:
	;
	v705 = v683 + int32(3)
	v707 = int32(base.Ui32(v705) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))) = uint16(v707)
	v710 = v683 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v683) {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v718 = v705
	v722 = l0 + int32(6216)
	goto L181
L179:
	;
	v752 = v710
	goto L180
L180:
	;
	v756 = int32(0)
	if v756 <= v752 {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v718-int32(7))), 0, 4)))
	v733 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = int32(base.Ui32((v727^base.I32_rotr(v727, int32(16)))&int32(-16711936))>>(uint(v733)%32)) ^ base.I32_rotr(v727, v733)
	v739 = int32(4)
	v742 = v718 - v739
	if base.Ui32(int32(6)) < base.Ui32(v742) {
		v718 = v742
		v722 = v722 + v739
		goto L181
	} else {
		goto L183
	}
L182:
	;
	v752 = v742 - int32(4)
	goto L180
L183:
	;
	goto L182
L184:
	;
	v760 = l0 + int32(6216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760+v707<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v752 - int32(1) {
	case 0:
		goto L188
	case 1:
		goto L189
	default:
		goto L187
	}
L185:
	;
	v785 = v707
	goto L186
L186:
	;
	v786 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))) = uint16(v786)
	v789 = v785 & v786
	if v789 == int32(0) {
		v869 = v756
		goto L190
	} else {
		goto L191
	}
L187:
	;
	v781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760+v710)), 0, 1))) = uint8(v781)
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v785 = v783
	goto L186
L188:
	;
	v778 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683+v760-int32(2))), 0, 1))) = uint8(v778)
	goto L187
L189:
	;
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683+v760-int32(3))), 0, 1))) = uint8(v773)
	goto L188
L190:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))) = uint16(v869)
	v876 = int32(0)
	goto L171
L191:
	;
	if v785&int32(1) != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v794 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v798 = v789 - int32(1)
	v802 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(6216)+v798<<(uint(int32(2))%32))), 0, 4))))
	v808 = v794 & base.I32_wrap_i64(int64(base.Ui64(v802-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))) = uint16(v808)
	v810 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v812 = v798
	v813 = v810 + v785
	goto L194
L193:
	;
	v812 = v789
	v813 = v785
	goto L194
L194:
	;
	if v785&int32(65535) == int32(1) {
		v869 = v813
		goto L190
	} else {
		goto L195
	}
L195:
	;
	v818 = int32(2)
	v826 = v50 + v812<<(uint(v818)%32)
	v828 = v812 + v818
	v830 = v813
	goto L196
L196:
	;
	v832 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v835 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826+int32(4))), 0, 4))))
	v836 = int64(1)
	v838 = int64(32)
	v841 = v832 & base.I32_wrap_i64(int64(base.Ui64(v835-v836)>>(uint(v838)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))) = uint16(v841)
	v843 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v844 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v845 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 4))))
	v851 = v844 & base.I32_wrap_i64(int64(base.Ui64(v845-v836)>>(uint(v838)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))) = uint16(v851)
	v855 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 14, 2))))
	v857 = v855 + (v843 + v830)
	v858 = int32(2)
	v859 = v828 - v858
	if v858 < v859 {
		v826 = v826 - int32(8)
		v828 = v859
		v830 = v857
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v869 = v857
	goto L190
L198:
	;
	goto L197
L199:
	;
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
	if v887 == int32(1) {
		v903 = v883
		goto L1
	} else {
		goto L200
	}
L200:
	;
	if v882 != 0 {
		v903 = v882
		goto L1
	} else {
		goto L201
	}
L201:
	;
	goto L162
L202:
	;
	if v54 != 0 {
		goto L210
	} else {
		goto L211
	}
L203:
	;
	v906 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
	if v906 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	goto L202
L206:
	;
	v918 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v918)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v918
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 1))) = uint8(v918)
	goto L205
L207:
	;
	v910 = v906 << (uint(int32(2)) % 32)
	if v910 == int32(0) {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	base.MemoryFill(m, l0+int32(32), int32(0), v910)
	goto L206
L209:
	;
	if v56 != 0 {
		goto L217
	} else {
		goto L218
	}
L210:
	;
	v926 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	if v926 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	goto L212
L212:
	;
	goto L209
L213:
	;
	v938 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))) = uint16(v938)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v938
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 1))) = uint8(v938)
	goto L212
L214:
	;
	v930 = v926 << (uint(int32(2)) % 32)
	if v930 == int32(0) {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	base.MemoryFill(m, l0+int32(2092), int32(0), v930)
	goto L213
L216:
	;
	if v50 != 0 {
		goto L224
	} else {
		goto L225
	}
L217:
	;
	v946 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if v946 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	goto L219
L219:
	;
	goto L216
L220:
	;
	v958 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v958)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v958
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 1))) = uint8(v958)
	goto L219
L221:
	;
	v950 = v946 << (uint(int32(2)) % 32)
	if v950 == int32(0) {
		goto L220
	} else {
		goto L222
	}
L222:
	;
	base.MemoryFill(m, l0+int32(4152), int32(0), v950)
	goto L220
L223:
	;
	return v903
L224:
	;
	v968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 2))))
	v970 = v968 << (uint(int32(2)) % 32)
	v971 = base.AtomicFence(m)
	v973 = l0 + int32(6216)
	if v973&int32(3) == int32(0) {
		v1016 = v970
		v1017 = v973
		goto L228
	} else {
		goto L229
	}
L225:
	;
	goto L226
L226:
	;
	goto L223
L227:
	;
	v1040 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))) = uint16(v1040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v1040
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v1040)
	goto L226
L228:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1016) {
		goto L240
	} else {
		goto L241
	}
L229:
	;
	if v968 == int32(0) {
		goto L227
	} else {
		goto L230
	}
L230:
	;
	v980 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 1))) = uint8(v980)
	v983 = l0 + int32(6217)
	if v983&int32(3) == v980 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1016 = v970 - int32(1)
	v1017 = v983
	goto L228
L232:
	;
	goto L233
L233:
	;
	v990 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 9, 1))) = uint8(v990)
	v993 = l0 + int32(6218)
	if v993&int32(3) == v990 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v1016 = v970 - int32(2)
	v1017 = v993
	goto L228
L235:
	;
	goto L236
L236:
	;
	v1000 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 10, 1))) = uint8(v1000)
	v1003 = l0 + int32(6219)
	if v1003&int32(3) == v1000 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v1016 = v970 - int32(3)
	v1017 = v1003
	goto L228
L238:
	;
	goto L239
L239:
	;
	v1010 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 11, 1))) = uint8(v1010)
	v1016 = v970 - int32(4)
	v1017 = l0 + int32(6220)
	goto L228
L240:
	;
	v1021 = v1016 & int32(-4)
	if v1021 != 0 {
		goto L243
	} else {
		goto L244
	}
L241:
	;
	v1027 = v1016
	v1028 = v1017
	goto L242
L242:
	;
	if v1027 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L243:
	;
	base.MemoryFill(m, v1017, int32(0), v1021)
	goto L245
L244:
	;
	goto L245
L245:
	;
	v1027 = v1016 & int32(3)
	v1028 = v1017 + v1021
	goto L242
L246:
	;
	v1036 = base.AtomicFence(m)
	goto L227
L247:
	;
	if v1027 == int32(0) {
		goto L246
	} else {
		goto L248
	}
L248:
	;
	base.MemoryFill(m, v1028, int32(0), v1027)
	goto L246
}
func F_wc_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	v4 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(944)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v9, int32(16), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v4
	base.Simd_p_v128_store(m, v9, v4, v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(48)
	if l0 == v4 {
		v109 = int32(-173)
		m.G0 = v9 + int32(944)
		return v109
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v30 = F_wc_ecc_curve_load(m, v28, v9, int32(63))
		mBase = m.M
		if v30 == int32(0) {
			v33 = F_ecc_make_pub_ex(m, l0, v9, l1, l2)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = v33
				if v9 != 0 {
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
					if v40&int32(1) != 0 {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						if v43 != 0 {
							F_sp_clear(m, v43)
							mBase = m.M
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
							v46 = v45
						} else {
							v46 = v40
						}
						v48 = v46 & int32(254)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v48)
						v50 = v48
					} else {
						v50 = v40
					}
					if v50&int32(2) != 0 {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						if v54 != 0 {
							F_sp_clear(m, v54)
							mBase = m.M
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
							v57 = v56
						} else {
							v57 = v50
						}
						v59 = v57 & int32(253)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v59)
						v61 = v59
					} else {
						v61 = v50
					}
					if v61&int32(4) != 0 {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if v65 != 0 {
							F_sp_clear(m, v65)
							mBase = m.M
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
							v68 = v67
						} else {
							v68 = v61
						}
						v70 = v68 & int32(251)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v70)
						v72 = v70
					} else {
						v72 = v61
					}
					if v72&int32(8) != 0 {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						if v76 != 0 {
							F_sp_clear(m, v76)
							mBase = m.M
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
							v79 = v78
						} else {
							v79 = v72
						}
						v81 = v79 & int32(247)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v81)
						v83 = v81
					} else {
						v83 = v72
					}
					if v83&int32(16) != 0 {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
						if v87 != 0 {
							F_sp_clear(m, v87)
							mBase = m.M
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
							v90 = v89
						} else {
							v90 = v83
						}
						v92 = v90 & int32(239)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v92)
						v94 = v92
					} else {
						v94 = v83
					}
					if v94&int32(32) == int32(0) {
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						if v100 == int32(0) {
						} else {
							F_sp_clear(m, v100)
							mBase = m.M
						}
					}
					v105 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v105)
				} else {
				}
				v109 = v37
				m.G0 = v9 + int32(944)
				return v109
			}
		} else {
			v37 = v30
			if v9 != 0 {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
				if v40&int32(1) != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					if v43 != 0 {
						F_sp_clear(m, v43)
						mBase = m.M
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
						v46 = v45
					} else {
						v46 = v40
					}
					v48 = v46 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v48)
					v50 = v48
				} else {
					v50 = v40
				}
				if v50&int32(2) != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					if v54 != 0 {
						F_sp_clear(m, v54)
						mBase = m.M
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
						v57 = v56
					} else {
						v57 = v50
					}
					v59 = v57 & int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v59)
					v61 = v59
				} else {
					v61 = v50
				}
				if v61&int32(4) != 0 {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v65 != 0 {
						F_sp_clear(m, v65)
						mBase = m.M
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
						v68 = v67
					} else {
						v68 = v61
					}
					v70 = v68 & int32(251)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v70)
					v72 = v70
				} else {
					v72 = v61
				}
				if v72&int32(8) != 0 {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					if v76 != 0 {
						F_sp_clear(m, v76)
						mBase = m.M
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
						v79 = v78
					} else {
						v79 = v72
					}
					v81 = v79 & int32(247)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v81)
					v83 = v81
				} else {
					v83 = v72
				}
				if v83&int32(16) != 0 {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
					if v87 != 0 {
						F_sp_clear(m, v87)
						mBase = m.M
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))))
						v90 = v89
					} else {
						v90 = v83
					}
					v92 = v90 & int32(239)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v92)
					v94 = v92
				} else {
					v94 = v83
				}
				if v94&int32(32) == int32(0) {
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
					if v100 == int32(0) {
					} else {
						F_sp_clear(m, v100)
						mBase = m.M
					}
				}
				v105 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 1))) = uint8(v105)
			} else {
			}
			v109 = v37
			m.G0 = v9 + int32(944)
			return v109
		}
	}
}
func F_wc_ecc_rs_raw_to_sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	v8 = int32(-170)
	if l0 == int32(0) {
		v124 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v124
L2:
	;
	if l2 == int32(0) {
		v124 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l4 == int32(0) {
		v124 = v8
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l5 == int32(0) {
		v124 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19, v19__h = 0x0, 0x0
	v20 = m.G0
	v22 = v20 - int32(80)
	m.G0 = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v22, int32(24), v19, v19__h)
	base.Simd_p_v128_store(m, v22, int32(40), v19, v19__h)
	base.Simd_p_v128_store(m, v22, int32(56), v19, v19__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4))) = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(2)) {
		v59 = l0
		v60 = l1
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v124 = v120
	goto L1
L7:
	;
	if base.Ui32(l3) < base.Ui32(int32(2)) {
		v92 = l2
		v93 = l3
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v42 = l0
	v43 = l1
	goto L9
L9:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v49 != 0 {
		v59 = v42
		v60 = v43
		goto L7
	} else {
		goto L11
	}
L10:
	;
	v59 = l0 + l1 - int32(1)
	v60 = int32(1)
	goto L7
L11:
	;
	v50 = int32(1)
	v53 = v43 - v50
	if base.Ui32(v50) < base.Ui32(v53) {
		v42 = v42 + v50
		v43 = v53
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = v59
	v107 = F_SizeASN_Items(m, int32(15940024), v22+int32(16), int32(3), v22+int32(12))
	mBase = m.M
	if v107 != 0 {
		v120 = v107
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v75 = l2
	v76 = l3
	goto L15
L15:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v80 != 0 {
		v92 = v75
		v93 = v76
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v92 = l2 + l3 - int32(1)
	v93 = int32(1)
	goto L13
L17:
	;
	v81 = int32(1)
	v84 = v76 - v81
	if base.Ui32(v81) < base.Ui32(v84) {
		v75 = v75 + v81
		v76 = v84
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	m.G0 = v22 + int32(80)
	goto L6
L20:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if base.Ui32(v110) < base.Ui32(v109) {
		v120 = int32(-132)
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v116 = F_SetASN_Items(m, int32(15940024), v22+int32(16), int32(3), l4)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v109
	v120 = int32(0)
	goto L19
}
func F_wc_ecc_set_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7 | l1
		return int32(0)
	}
}
