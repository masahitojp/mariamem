package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z20buf_refresh_io_statsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v48 int32
	_ = v48
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
	v14 = int64(1000000000)
	v17 = F___wasi_clock_time_get(m, int32(0), v14, v9+int32(8))
	mBase = m.M
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	v20 = base.I64_div_u_s(v18, v14)
	m.G0 = v9 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742320, 0, 8))) = v20
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742052, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18742096, 0, 8))) = v32
	v36 = int32(0)
	base.Simd_p_fx681(m)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742092, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742136, 0, 4))) = v48
	return
}
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	v7 = m.G0
	v9 = v7 - int32(1072)
	m.G0 = v9
	v11 = int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v12 != 0 {
		v28 = v11
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v13 != 0 {
			v28 = v11
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v14 != 0 {
				v28 = v11
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if v16 != int32(1) {
					v28 = int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v19 != 0 {
						v28 = int32(1)
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v21 != 0 {
							v28 = int32(1)
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							if v24 != 0 {
								v28 = int32(1)
							} else {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
								v28 = base.B2i32(v25 != int32(0))
							}
						}
					}
				}
			}
		}
	}
	v31 = base.I64_extend_i32_u(l2 & int32(58720256))
	v33 = v9 + int32(556)
	v34 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v37 == int32(2) {
		v99 = v34
	} else {
		if v28 != 0 {
			if v31&int64(8388608) != int64(0) {
				v44 = int32(2)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v45 == int32(0) {
					v91 = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
					v99 = int32(1)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v48 == int32(0) {
						v91 = v44
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
						v99 = int32(1)
					} else {
						v52 = int32(2)
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
						if v53 != 0 {
							v91 = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
							v99 = int32(1)
						} else {
							if v31&int64(33554432) != int64(0) {
								v99 = v34
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								if v58 == int32(0) {
									v99 = v34
								} else {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(18550527))), 0, 1))))
									if base.Ui32(v61) <= base.Ui32(v64) {
										v99 = v34
									} else {
										if v58 != int32(2) {
											v91 = v52
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
											v99 = int32(1)
										} else {
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v68&int32(3) != 0 {
												v91 = v52
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
												v99 = int32(1)
											} else {
												v72 = base.I32_rem_u_s(v68, int32(100))
												if v72 == int32(0) {
													v76 = base.I32_rem_u_s(v68, int32(400))
													if v61 != int32(29) {
														v91 = v52
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
														v99 = int32(1)
													} else {
														if v68 == int32(0) {
															v91 = v52
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
															v99 = int32(1)
														} else {
															if v76 != 0 {
																v91 = v52
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
																v99 = int32(1)
															} else {
																v99 = v34
															}
														}
													}
												} else {
													if v61 != int32(29) {
														v91 = v52
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
														v99 = int32(1)
													} else {
														v99 = v34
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
			} else {
				v52 = int32(2)
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
				if v53 != 0 {
					v91 = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
					v99 = int32(1)
				} else {
					if v31&int64(33554432) != int64(0) {
						v99 = v34
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v58 == int32(0) {
							v99 = v34
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(18550527))), 0, 1))))
							if base.Ui32(v61) <= base.Ui32(v64) {
								v99 = v34
							} else {
								if v58 != int32(2) {
									v91 = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
									v99 = int32(1)
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v68&int32(3) != 0 {
										v91 = v52
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
										v99 = int32(1)
									} else {
										v72 = base.I32_rem_u_s(v68, int32(100))
										if v72 == int32(0) {
											v76 = base.I32_rem_u_s(v68, int32(400))
											if v61 != int32(29) {
												v91 = v52
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
												v99 = int32(1)
											} else {
												if v68 == int32(0) {
													v91 = v52
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
													v99 = int32(1)
												} else {
													if v76 != 0 {
														v91 = v52
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
														v99 = int32(1)
													} else {
														v99 = v34
													}
												}
											}
										} else {
											if v61 != int32(29) {
												v91 = v52
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
												v99 = int32(1)
											} else {
												v99 = v34
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			if v31&int64(16777216) == int64(0) {
				v99 = v34
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v91 = v87 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v91
				v99 = int32(1)
			}
		}
	}
	if v99 != 0 {
		v102 = v9 + int32(40)
		base.MemoryFill(m, v102, int32(0), int32(512))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(16060500)
		v109 = int32(39)
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		switch v111 + int32(2) {
		case 0, 1:
			v151 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v151)
		case 2:
			v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
			v116 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v116)
			v118 = int32(100)
			v119 = base.I32_div_u_s(v115, v118)
			v122 = int32(1)
			v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119&int32(255)<<(uint(v122)%32))), 16019760, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v124)
			v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v115-v119*v118)&int32(65535)<<(uint(v122)%32))), 16019760, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))) = uint16(v133)
			v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 7, 1))) = uint8(v116)
			v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(v122)%32))), 16019760, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 5, 2))) = uint16(v140)
			v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
			v143 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 10, 1))) = uint8(v143)
			v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142<<(uint(v122)%32))), 16019760, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 2))) = uint16(v147)
		case 3:
			v114 = F_my_datetime_to_str(m, l1, v102, v109)
			mBase = m.M
		case 4:
			v150 = F_my_time_to_str(m, l1, v102, v109)
			mBase = m.M
		default:
		}
		v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 40, 4)))
		v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2100, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8634795)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v102
		v170 = m.T0[v159].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v9+int32(560), int32(512), v162, v9)
		mBase = m.M
		v173 = m.ExcPending
		if v173 != 0 {
			return int32(0)
		} else {
			F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v9+int32(560))
			mBase = m.M
			v179 = m.ExcPending
			if v179 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(1072)
				return base.B2i32(v99 != int32(0))
			}
		}
	} else {
		m.G0 = v9 + int32(1072)
		return base.B2i32(v99 != int32(0))
	}
}
func F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v147 int64
	_ = v147
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v221 int64
	_ = v221
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int64
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(4))), 0, 2))))
	v30 = (int32(base.Ui32(v23)>>(uint(int32(9))%32)) | v23<<(uint(int32(7))%32)) & int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v30
	if base.Ui32(v30-int32(11)) <= base.Ui32(int32(-3)) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v14 + int32(16)
	return v367
L4:
	;
	v358 = int32(0)
	F__Z15sql_print_errorPKcz(m, int32(8661528), v358)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L1
	} else {
		goto L57
	}
L5:
	;
	if v23&int32(256) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v61 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v16, int32(6), v14+int32(12))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(7))), 0, 1))))
	if v40 != int32(8) {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(8))), 0, 2))))
	if v50 != int32(2048) {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(8))), 0, 1))))
	if v45 != int32(16) {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16-int32(10))), 0, 2))))
	if v55 != int32(4096) {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L6
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v63 != int32(4) {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v61)), 0, 4)))
	v71 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v16, int32(8), v14+int32(12))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v73 != int32(4) {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v71)), 0, 4)))
	v81 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v16, int32(7), v14+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v83 != int32(4) {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v86 = v16 + v81
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v93 = int32(8)
	v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
	if v67&int32(16777216) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v104 = int32(0)
	if v77 == int32(-1) {
		v367 = v104
		goto L3
	} else {
		goto L23
	}
L21:
	;
	if v87 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v367 = v97
	goto L3
L23:
	;
	v107 = F__ZN11fil_space_t3getEj(m, v97)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v107 == int32(0) {
		v367 = v104
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v116 = int32(8)
	v120 = int32(base.Ui32((v77^base.I32_rotr(v77, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v77, v116)
	v121 = F__ZN11fil_space_t8get_sizeEv(m, v107)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v120) < base.Ui32(v121) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 168, 4)))
	v127 = int32(4)
	F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m, l1, v124, v86-v125+v127, v127, int32(255))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v354 = base.AtomicRmwSub32(m, v107, int32(92), int32(1))
	v367 = v104
	goto L3
L30:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	v134 = int64(56)
	v136 = int64(65280)
	v138 = int64(40)
	v141 = int64(16711680)
	v143 = int64(24)
	v145 = int64(4278190080)
	v147 = int64(8)
	v169 = m.G0
	v170 = int32(16)
	v171 = v169 - v170
	m.G0 = v171
	v174 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4))))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 192, 4)))
	if v178&v170 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	goto L33
L32:
	;
	goto L34
L33:
	;
	v193 = int32(0)
	v196 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v120)|v174<<(uint(int64(32))%64), int32(2), v193, int32(16), l1, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L38
	}
L34:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	m.G0 = v171 + int32(16)
	goto L29
L38:
	;
	if v196 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v196, int32(-1))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 24, 2))))
	v205 = int32(8)
	v211 = (v204<<(uint(v205)%32) | int32(base.Ui32(v204)>>(uint(v205)%32))) & int32(65535)
	if base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v211-int32(17854)))&base.B2i32(v211 != int32(18)) != 0 {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(66))), 0, 8)))
	v222 = int64(56)
	v224 = int64(65280)
	v226 = int64(40)
	v229 = int64(16711680)
	v231 = int64(24)
	v233 = int64(4278190080)
	v235 = int64(8)
	if v133<<(uint(v134)%64)|v133&v136<<(uint(v138)%64)|(v133&v141<<(uint(v143)%64)|v133&v145<<(uint(v147)%64))|(int64(base.Ui64(v133)>>(uint(v147)%64))&v145|int64(base.Ui64(v133)>>(uint(v143)%64))&v141|(int64(base.Ui64(v133)>>(uint(v138)%64))&v136|int64(base.Ui64(v133)>>(uint(v134)%64)))) != v221<<(uint(v222)%64)|v221&v224<<(uint(v226)%64)|(v221&v229<<(uint(v231)%64)|v221&v233<<(uint(v235)%64))|(int64(base.Ui64(v221)>>(uint(v235)%64))&v233|int64(base.Ui64(v221)>>(uint(v231)%64))&v229|(int64(base.Ui64(v221)>>(uint(v226)%64))&v224|int64(base.Ui64(v221)>>(uint(v222)%64)))) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb(m, v196, l1, int32(0))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
	if v261 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v107
	goto L46
L45:
	;
	goto L46
L46:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v196, int32(0))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(92))), 0, 2))))
	v270 = int32(8)
	v276 = (v269<<(uint(v270)%32) | int32(base.Ui32(v269)>>(uint(v270)%32))) & int32(65535)
	if base.Ui32(v276) < base.Ui32(int32(38)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 8)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 52, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v319
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = uint32(v317)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v171)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L1
	} else {
		goto L56
	}
L49:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v280-int32(8)) < base.Ui32(v276) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(84))), 0, 4)))
	v293 = int32(8)
	if v284 != int32(base.Ui32((v287^base.I32_rotr(v287, int32(16)))&int32(-16711936))>>(uint(v293)%32))^base.I32_rotr(v287, v293) {
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L52
L52:
	;
	v312 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, v196, int32(84), l1, int32(0))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L54
	}
L53:
	;
	goto L37
L54:
	;
	if v312 == int32(0) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	goto L37
L57:
	;
	v367 = v358
	goto L3
}
func F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int64
	_ = v265
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int64
	_ = v288
	var v304 int32
	_ = v304
	var v320 int64
	_ = v320
	var v322 int64
	_ = v322
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v447 int32
	_ = v447
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v489 int32
	_ = v489
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int64
	_ = v558
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v577 int64
	_ = v577
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v593 int32
	_ = v593
	var v609 int64
	_ = v609
	var v611 int64
	_ = v611
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v626, v626__h uint64
	_, _ = v626, v626__h
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v685 int32
	_ = v685
	var v694 int32
	_ = v694
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v719 int32
	_ = v719
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v842 int32
	_ = v842
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v887 int64
	_ = v887
	var v892 int64
	_ = v892
	var v897 int32
	_ = v897
	var v899 int64
	_ = v899
	var v901 int32
	_ = v901
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v950 int32
	_ = v950
	v5 = int32(0)
	v20, v20__h = 0x0, 0x0
	v27 = m.G0
	v29 = v27 - int32(32)
	m.G0 = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v29
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 284, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v29 + int32(32)
	return v950
L2:
	;
	v50 = int32(1)
	v52 = l3 + int32(132)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 1))))
	if v53 != v50 {
		v60 = v52
		goto L9
	} else {
		goto L10
	}
L3:
	;
	return int32(0)
L4:
	;
	if v38 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 172, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v46 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461220, 0, 4)))
	v950 = v49
	goto L1
L8:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v96 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L9:
	;
	v64 = F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m, l3, int32(1), int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	if v57 == int32(0) {
		v60 = v56
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v89 = v50
	v90 = v56
	v91 = v5
	v92 = v57
	v93 = v5
	v94 = v57
	goto L8
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 396, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	v85 = int32(0)
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v84 = int32(0)
	goto L13
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 152, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 144, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 604, 4)))
	if v74 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 108, 4)))
	if v77 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 1))))
	if v80 != 0 {
		v84 = v74
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	v87 = v64
	goto L21
L20:
	;
	v87 = v85
	goto L21
L21:
	;
	v89 = v85
	v90 = v66
	v91 = v84
	v92 = int32(0)
	v93 = v87
	v94 = v64
	goto L8
L22:
	;
	v792 = int32(0)
	switch v773 {
	case 0:
		goto L159
	case 1:
		goto L158
	default:
		v802 = v792
		goto L157
	}
L23:
	;
	if v712 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L24:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v771 = int32(0)
	v773 = v747
	goto L22
L25:
	;
	v99 = int32(16362360)
	v100 = int32(16363304)
	v101 = int32(16230468)
	v110 = int32(0)
	v113 = v96
	v114 = v91
	v119 = v93
	v126 = v95
	goto L26
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 816, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32) int32)(m, v113, l2)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L3
	} else {
		goto L28
	}
L27:
	;
	if v685 == int32(0) {
		goto L24
	} else {
		goto L148
	}
L28:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 396, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L3
	} else {
		goto L31
	}
L29:
	;
	if v152 != 0 {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v152 = int32(0)
	goto L29
L31:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 152, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 144, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 604, 4)))
	if v142 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 108, 4)))
	if v145 == int32(0) {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 1))))
	if v148 != 0 {
		v152 = v142
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v154 = v114
	goto L37
L36:
	;
	v154 = int32(0)
	goto L37
L37:
	;
	if v152 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v156 = v119
	goto L40
L39:
	;
	v156 = int32(0)
	goto L40
L40:
	;
	if v133 != 0 {
		goto L47
	} else {
		goto L48
	}
L41:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 4, 4)))
	if v707 != 0 {
		v110 = v685
		v113 = v707
		v114 = v152
		v119 = v694
		v126 = v706
		goto L26
	} else {
		goto L147
	}
L42:
	;
	if v110 != 0 {
		goto L110
	} else {
		goto L111
	}
L43:
	;
	if v447 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L44:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 396, 4)))
	v418 = m.T0[v417].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L3
	} else {
		goto L100
	}
L45:
	;
	v258 = F__ZN4ItemC2EP3THD(m, v186, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 96, 4))) = int32(2)
	v261 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 80, 4))) = v261
	v263 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 112, 1))) = uint8(v263)
	v265 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 104, 8))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 92, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 88, 4))) = v92
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 120, 8))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v99
	v273 = v258 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 84, 4))) = v273
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 68, 2))))
	v277 = v275 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 68, 2))) = uint16(v277)
	v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 70, 2))))
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v100
	v286 = v279 | v280
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 70, 2))) = uint16(v286)
	v288 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 200, 8))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 192, 4))) = v258 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 184, 8))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 168, 4))) = v261
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 164, 1))) = uint8(v263)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 148, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 144, 4))) = int32(18769668)
	v304 = v258 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 140, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 136, 4))) = v273
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 208, 2))) = uint16(v261)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 300, 8))) = v288
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 309, 1))) = uint8(v261)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 292, 4))) = v258 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 196, 4))) = v261
	v320 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v322 = v320 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v322)>>(uint(int64(32))%64))) != 0 {
		goto L83
	} else {
		goto L84
	}
L46:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 1))))
	if v197 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L47:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 156, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 396, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v157)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L3
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	if v92 != 0 {
		v489 = v156
		goto L42
	} else {
		goto L63
	}
L50:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 144, 1))))
	if v176 != int32(1) {
		goto L46
	} else {
		goto L56
	}
L51:
	;
	v175 = int32(0)
	goto L50
L52:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 152, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 12, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 144, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 604, 4)))
	if v165 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 108, 4)))
	if v168 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 48, 1))))
	if v171 != 0 {
		v175 = v165
		goto L50
	} else {
		goto L55
	}
L55:
	;
	goto L51
L56:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 132, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	if v89^int32(1)|base.B2i32(v180 == int32(0)) != 0 {
		goto L46
	} else {
		goto L57
	}
L57:
	;
	goto L58
L58:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v186 = F_alloc_root(m, v184, int32(448))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L3
	} else {
		goto L62
	}
L61:
	;
	goto L45
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L63:
	;
	if v152 == v154 {
		v489 = v156
		goto L42
	} else {
		goto L64
	}
L64:
	;
	v447 = int32(1)
	goto L43
L65:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v201 = v200
	goto L67
L66:
	;
	v201 = v52
	goto L67
L67:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	if v113 == v203 {
		v394 = v113
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v209 = v203
	v215 = v202
	goto L69
L69:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 396, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32) int32)(m, v209)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L3
	} else {
		goto L73
	}
L70:
	;
	v394 = v113
	goto L44
L71:
	;
	if v247 == v152 {
		goto L77
	} else {
		goto L78
	}
L72:
	;
	v247 = int32(0)
	goto L71
L73:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 152, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 12, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 144, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 604, 4)))
	if v238 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 108, 4)))
	if v241 == int32(0) {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 48, 1))))
	if v244 != 0 {
		v247 = v238
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 816, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32) int32)(m, v209, l2)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L3
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	if v256 != v113 {
		v209 = v256
		v215 = v255
		goto L69
	} else {
		goto L82
	}
L80:
	;
	if v252 == v133 {
		v394 = v209
		goto L44
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	goto L70
L83:
	;
	v327 = int32(-1)
	goto L85
L84:
	;
	v327 = base.I32_wrap_i64(v322)
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v327
	v329 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 308, 1))) = uint8(v329)
	v331 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 392, 4))) = v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 296, 4))) = v329
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 412, 2))) = uint16(v329)
	v337, v337__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v258, int32(396), v337, v337__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 416, 4))) = v331
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 436, 2))) = uint16(v329)
	base.Simd_p_v128_store(m, v258, int32(420), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 128, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = int32(16229556)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v92
	v354 = v29 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4))) = int32(18769848)
	goto L86
L86:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 860, 4)))
	m.T0[v360].(func(*base.Module, int32, int32))(m, v29+int32(12), v258)
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L3
	} else {
		goto L87
	}
L87:
	;
	v369 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m, v354, v29+int32(12), v29+int32(24), int32(2), int32(0))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L3
	} else {
		goto L88
	}
L88:
	;
	if v369 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v373 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 164, 1))) = uint8(v373)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v378 = F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m, v258+int32(136), l0, v258, v377, v273, v304)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L3
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 60, 4)))
	m.T0[v381].(func(*base.Module, int32))(m, v258)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L3
	} else {
		goto L93
	}
L92:
	;
	goto L91
L93:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 172, 4)))
	v387 = m.T0[v386].(func(*base.Module, int32) int32)(m, v258)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L3
	} else {
		goto L94
	}
L94:
	;
	if v387 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v389 = int32(0)
	goto L97
L96:
	;
	v389 = v113
	goto L97
L97:
	;
	v394 = v389
	goto L44
L98:
	;
	v436 = base.B2i32(v432 == v175) & base.B2i32(v394 == v113)
	if base.B2i32(v92 == int32(0))&base.B2i32(v152 != v154) != 0 {
		v447 = v436
		goto L43
	} else {
		goto L104
	}
L99:
	;
	v432 = int32(0)
	goto L98
L100:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 152, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 12, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 144, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 604, 4)))
	if v423 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 108, 4)))
	if v426 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 48, 1))))
	if v429 != 0 {
		v432 = v423
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L99
L104:
	;
	if v436 == int32(0) {
		v685 = v110
		v694 = v156
		goto L41
	} else {
		goto L105
	}
L105:
	;
	v489 = v156
	goto L42
L106:
	;
	v685 = v110
	v694 = v113
	goto L41
L107:
	;
	goto L108
L108:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 108, 4)))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 50, 1))))
	if v472&int32(1) != 0 {
		v489 = v113
		goto L42
	} else {
		goto L109
	}
L109:
	;
	v685 = v110
	v694 = v113
	goto L41
L110:
	;
	goto L113
L111:
	;
	goto L112
L112:
	;
	goto L121
L113:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v503 = F_alloc_root(m, v501, int32(8))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v503 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L3
	} else {
		goto L117
	}
L116:
	;
	goto L114
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	v513 = int32(0)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4))) = v513
	v950 = v513
	goto L1
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4))) = int32(18586424)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = v503
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v523
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v525 + int32(1)
	goto L112
L121:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v532 = F_alloc_root(m, v530, int32(448))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v540 = int32(0)
	if v532 == v540 {
		v950 = v540
		goto L1
	} else {
		goto L126
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L3
	} else {
		goto L125
	}
L124:
	;
	goto L122
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	v543 = F__ZN4ItemC2EP3THD(m, v532, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 80, 4))) = int32(0)
	v548 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 112, 1))) = uint8(v548)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 104, 8))) = int64(0)
	if v92 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v552 = v94
	goto L129
L128:
	;
	v552 = v489
	goto L129
L129:
	;
	if v113 != v489 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v554 = v552
	goto L132
L131:
	;
	v554 = v94
	goto L132
L132:
	;
	if v154 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v555 = v554
	goto L135
L134:
	;
	v555 = v94
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 92, 4))) = v555
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 88, 4))) = v113
	v558 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 120, 8))) = v558
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = v99
	v562 = v543 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 84, 4))) = v562
	v564 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 68, 2))))
	v566 = v564 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 68, 2))) = uint16(v566)
	v568 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 70, 2))))
	v569 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = v100
	v575 = v568 | v569
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 70, 2))) = uint16(v575)
	v577 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 200, 8))) = v577
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 192, 4))) = v543 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 184, 8))) = v558
	v584 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 168, 4))) = v584
	v586 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 164, 1))) = uint8(v586)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 148, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 144, 4))) = int32(18769668)
	v593 = v543 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 140, 4))) = v593
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 136, 4))) = v562
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 208, 2))) = uint16(v584)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 300, 8))) = v577
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 309, 1))) = uint8(v584)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 292, 4))) = v543 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 196, 4))) = v584
	v609 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v611 = v609 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v611)>>(uint(int64(32))%64))) != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v616 = int32(-1)
	goto L138
L137:
	;
	v616 = base.I32_wrap_i64(v611)
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 4))) = v616
	v618 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 308, 1))) = uint8(v618)
	v620 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 392, 4))) = v620
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 296, 4))) = v618
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 412, 2))) = uint16(v618)
	v626, v626__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v543, int32(396), v626, v626__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 416, 4))) = v620
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 436, 2))) = uint16(v618)
	base.Simd_p_v128_store(m, v543, int32(420), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 128, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(16229556)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = v555
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v113
	v643 = v29 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4))) = int32(18769848)
	goto L139
L139:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 860, 4)))
	m.T0[v649].(func(*base.Module, int32, int32))(m, v29+int32(12), v543)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L3
	} else {
		goto L140
	}
L140:
	;
	v658 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m, v643, v29+int32(12), v29+int32(24), int32(2), int32(0))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L3
	} else {
		goto L141
	}
L141:
	;
	if v658 != 0 {
		v950 = v540
		goto L1
	} else {
		goto L142
	}
L142:
	;
	v660 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 164, 1))) = uint8(v660)
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4)))
	v665 = F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m, v543+int32(136), l0, v543, v664, v562, v593)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L3
	} else {
		goto L143
	}
L143:
	;
	if v665 != 0 {
		v950 = v540
		goto L1
	} else {
		goto L144
	}
L144:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 532, 4)))
	v670 = m.T0[v669].(func(*base.Module, int32, int32) int32)(m, v543, int32(0))
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L3
	} else {
		goto L145
	}
L145:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 60, 4)))
	m.T0[v673].(func(*base.Module, int32))(m, v543)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L3
	} else {
		goto L146
	}
L146:
	;
	v676 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 68, 2))))
	v678 = v676 | int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 68, 2))) = uint16(v678)
	v685 = v543
	v694 = v489
	goto L41
L147:
	;
	goto L27
L148:
	;
	goto L149
L149:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v712 = F_alloc_root(m, v710, int32(8))
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v719 = m.ExcPending
	if v719 != 0 {
		goto L3
	} else {
		goto L153
	}
L152:
	;
	goto L23
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L154:
	;
	v750 = int32(0)
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = v750
	v950 = v750
	goto L1
L155:
	;
	goto L156
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 4, 4))) = v685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4))) = int32(18586424)
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4))) = v712
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v760
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v764 = v762 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v764
	v771 = v685
	v773 = v764
	goto L22
L157:
	;
	if l1 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L158:
	;
	if l1 != 0 {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461224, 0, 4)))
	if l1 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v795 = l1
	goto L162
L161:
	;
	v795 = v794
	goto L162
L162:
	;
	v802 = v795
	goto L157
L163:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 364, 4)))
	v798 = m.T0[v797].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L3
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v802 = v771
	goto L157
L166:
	;
	if v798 == int32(0) {
		v802 = v792
		goto L157
	} else {
		goto L167
	}
L167:
	;
	goto L165
L168:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933)), 60, 4)))
	m.T0[v934].(func(*base.Module, int32))(m, v929)
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L3
	} else {
		goto L212
	}
L169:
	;
	goto L198
L170:
	;
	if v802 != 0 {
		v929 = v802
		goto L168
	} else {
		goto L197
	}
L171:
	;
	if v802 != 0 {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 112, 4)))
	v807 = m.T0[v806].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L3
	} else {
		goto L173
	}
L173:
	;
	if v807 == int32(11) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v811 == int32(18586424) {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	goto L186
L177:
	;
	v929 = l1
	goto L168
L178:
	;
	goto L179
L179:
	;
	v815 = l1 + int32(132)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 4)))
	if v816 == int32(18586424) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v819
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = v811
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v819 != 0 {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	goto L182
L182:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4))) = v811
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v827
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v829 + v830
	v929 = l1
	goto L168
L183:
	;
	v823 = v822
	goto L185
L184:
	;
	v823 = v815
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4))) = v823
	v929 = l1
	goto L168
L186:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v835 = F_alloc_root(m, v833, int32(8))
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	if v835 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L188:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L3
	} else {
		goto L190
	}
L189:
	;
	goto L187
L190:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L191:
	;
	v950 = int32(0)
	goto L1
L192:
	;
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 4, 4))) = l1
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 4))) = v847
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v29 == v849 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v835
	goto L196
L195:
	;
	goto L196
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v835
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v853 + int32(1)
	goto L169
L197:
	;
	goto L169
L198:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v860 = F_alloc_root(m, v858, int32(176))
	mBase = m.M
	v861 = m.ExcPending
	if v861 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v860 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v867 = m.ExcPending
	if v867 != 0 {
		goto L3
	} else {
		goto L202
	}
L201:
	;
	goto L199
L202:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L203:
	;
	v950 = int32(0)
	goto L1
L204:
	;
	goto L205
L205:
	;
	v871 = F__ZN4ItemC2EP3THD(m, v860, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 80, 8))) = int64(0)
	v874 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 70, 2))) = uint16(v874)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4))) = int32(16363304)
	v882 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 68, 2))))
	v884 = v882 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 68, 2))) = uint16(v884)
	v887 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4))) = int32(16216200)
	v892 = v887 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v892)>>(uint(int64(32))%64))) != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v897 = int32(-1)
	goto L208
L207:
	;
	v897 = base.I32_wrap_i64(v892)
	goto L208
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 4, 4))) = v897
	v899 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 120, 8))) = v899
	v901 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 112, 1))) = uint8(v901)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 104, 8))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 96, 4))) = int32(0)
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 140, 4))) = v907
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 132, 4))) = v909
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v907 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v914 = v911
	goto L211
L210:
	;
	v914 = v871 + int32(132)
	goto L211
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 136, 4))) = v914
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4))) = int32(16251608)
	v918 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 168, 4))) = v918
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 164, 4))) = v871 + int32(160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 156, 4))) = v918
	v929 = v871
	goto L168
L212:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 300, 4)))
	m.T0[v938].(func(*base.Module, int32))(m, v929)
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L3
	} else {
		goto L213
	}
L213:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929)), 0, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 532, 4)))
	v944 = m.T0[v943].(func(*base.Module, int32, int32) int32)(m, v929, int32(0))
	mBase = m.M
	v945 = m.ExcPending
	if v945 != 0 {
		goto L3
	} else {
		goto L214
	}
L214:
	;
	v950 = v929
	goto L1
}
func F__Z20fill_schema_schemataP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v241 int32
	_ = v241
	var v242 int64
	_ = v242
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(736)
	m.G0 = v13
	v16 = int32(16)
	v23 = F_init_dynamic_array2(m, v4, v13+v16, int32(4), v4, v16, v16, v4)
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
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	goto L5
L3:
	;
	goto L58
L4:
	;
	v263 = base.B2i32(base.Ui32(v85) < base.Ui32(v94))
	goto L3
L5:
	;
	v31 = F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m, l0, l2, int32(1), l1, v13+int32(44))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L9
	}
L7:
	;
	v241 = int32(m.ExcTag)
	v242 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	goto L53
L8:
	;
	v263 = int32(0)
	goto L3
L9:
	;
	if v31 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v37 = F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values(m, l0, v13+int32(16), v13+int32(44))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	if v37 != 0 {
		v263 = int32(1)
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v85 = int32(0)
	goto L23
L14:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 1))))
	if v43&int32(1) != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if v46 == int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 == int32(18632616) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v53 == int32(0) {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	v59 = int32(8953159)
	v62 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v13+int32(208), int32(527), v40, v59, v59, int32(0))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	if v62 == int32(0) {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v13+int32(207))), 0, 1))) = uint8(v66)
	v77 = F_my_stat(m, v13+int32(208), v13-int32(-64), v66)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	if v77 == int32(0) {
		v263 = v66
		goto L3
	} else {
		goto L22
	}
L22:
	;
	goto L13
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if base.Ui32(v94) <= base.Ui32(v85) {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v85<<(uint(int32(2))%32))), 0, 4)))
	if v100 == int32(18632616) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v85 = v85 + int32(1)
	goto L23
L27:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406108, 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 424, 4)))
	if v106 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v159 = F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st(m, l0, v156, v13+int32(8))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L7
	} else {
		goto L39
	}
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 288, 4)))
	base.MemoryCopy(m, v107, v108, v106)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 48, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32, int32, int32, int32) int32)(m, v111, int32(8609852), int32(3), v115)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632620, 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32, int32, int32) int32)(m, v121, v123, v125, v127)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 48, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32, int32, int32) int32)(m, v133, v134, v135, v137)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 24, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 28, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 48, 4)))
	v150 = m.T0[v149].(func(*base.Module, int32, int32, int32, int32) int32)(m, v143, v144, v145, v147)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L36
	}
L36:
	;
	v152 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v27)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L7
	} else {
		goto L37
	}
L37:
	;
	if v152 == int32(0) {
		goto L26
	} else {
		goto L38
	}
L38:
	;
	goto L4
L39:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 424, 4)))
	if v164 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 288, 4)))
	base.MemoryCopy(m, v165, v166, v164)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32) int32)(m, v169, int32(8609852), int32(3), v173)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L7
	} else {
		goto L43
	}
L43:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 48, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32) int32)(m, v179, v180, v181, v183)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 20, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 48, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32, int32, int32, int32) int32)(m, v189, v190, v191, v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L7
	} else {
		goto L45
	}
L45:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 24, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 28, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 48, 4)))
	v206 = m.T0[v205].(func(*base.Module, int32, int32, int32, int32) int32)(m, v199, v200, v201, v203)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L7
	} else {
		goto L46
	}
L46:
	;
	if v162 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 20, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 48, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int32, int32, int32) int32)(m, v209, v210, v211, v213)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L7
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v219 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v27)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L7
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	if v219 != 0 {
		goto L4
	} else {
		goto L52
	}
L52:
	;
	goto L26
L53:
	;
	F_delete_dynamic(m, v13+int32(16))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	{
		m.ExcTag = uint32(v241)
		m.ExcVals[0] = uint64(v242)
		m.ExcPending = 1
	}
	goto L1
L55:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L1
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	F_delete_dynamic(m, v13+int32(16))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	m.G0 = v13 + int32(736)
	return v263
L60:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L1
	} else {
		goto L62
	}
L61:
	;
	goto L59
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20lock_table_has_locksP12dict_table_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v81 int32
	_ = v81
	v7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(348), 4)))))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v81 = int32(1)
	goto L3
L2:
	;
	goto L4
L3:
	;
	return v81
L4:
	;
	v10 = l0 + int32(280)
	goto L10
L5:
	;
	if v31 != 0 {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	goto L5
L8:
	;
	v31 = v29
	goto L7
L9:
	;
	v29 = int32(10)
	goto L8
L10:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	switch v17&int32(2147483647) - int32(2147483646) {
	case 0:
		v29 = int32(6)
		goto L8
	case 1:
		goto L9
	default:
		goto L12
	}
L11:
	;
	v31 = int32(0)
	goto L7
L12:
	;
	v25 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v17, v17+int32(1))
	if v25 != v17 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v10)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	goto L19
L17:
	;
	return int32(0)
L18:
	;
	goto L16
L19:
	;
	goto L23
L20:
	;
	v81 = base.B2i32(v39 != int32(0))
	goto L3
L22:
	;
	goto L20
L23:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v51 = int32(1)
	v55 = v50 & int32(2147483647)
	if v55 != v51 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v62 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v58 = v50 - v51
	goto L27
L26:
	;
	v58 = int32(0)
	goto L27
L27:
	;
	if v55 != int32(2147483647) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v62 = v58
	goto L30
L29:
	;
	v62 = int32(0)
	goto L30
L30:
	;
	v64 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v50, v62)
	if v64 != v50 {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	goto L22
L33:
	;
	v66 = int32(0)
	if base.B2i32(v49 == v66)&base.B2i32(v66 <= v50) != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	F___wasilibc_futex_wake_wasix(m, v10, v55)
	mBase = m.M
	goto L32
}
func F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v301 int32
	_ = v301
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int64
	_ = v378
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v672 int32
	_ = v672
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int64
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v743 int32
	_ = v743
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int64
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v796 int32
	_ = v796
	var v814 int32
	_ = v814
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v862 int32
	_ = v862
	v23 = m.G0
	v25 = v23 - int32(96)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 8))) = int64(0)
	v32 = int32(1)
	v34 = F__Z20mysql_handle_derivedP3LEXj(m, v28, v32)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v25 + int32(96)
	return v862
L2:
	;
	return int32(0)
L3:
	;
	if v34 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v40 = F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m, l1, v38, int32(16))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v40 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v53 = l1
	goto L7
L7:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 481, 1))))
	if v65 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if l6 == int32(2) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v67 = F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m, v53, v42, int32(2))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L2
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v69 != 0 {
		v53 = v69
		goto L7
	} else {
		goto L14
	}
L12:
	;
	if v67 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L8
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v73 = F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root(m, l1, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 332, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32) int32)(m, v76, int32(8724927))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L2
	} else {
		goto L20
	}
L18:
	;
	if v73 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	if v80 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v862 = int32(-1)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 1))))
	if v84 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	if v104 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	v104 = v102
	goto L24
L26:
	;
	v87 = l1
	goto L29
L27:
	;
	goto L28
L28:
	;
	v102 = int32(0)
	goto L25
L29:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 244, 4)))
	if v88 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v104 = int32(1)
	goto L24
L32:
	;
	goto L33
L33:
	;
	v92 = int32(1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 132, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 320, 4)))
	if v94 != v92 {
		v102 = v92
		goto L25
	} else {
		goto L34
	}
L34:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 324, 4)))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 576, 1))))
	if v98 != 0 {
		v87 = v97
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L30
L36:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4))) = int32(8724927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v107
	F_my_error(m, int32(1471), int32(0), v25+int32(32))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 132, 4)))
	v126 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l0, v118+int32(44), v118+int32(232), l1, v118+int32(280), l8, int32(1))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L2
	} else {
		goto L40
	}
L39:
	;
	v862 = v32
	goto L1
L40:
	;
	if v126 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L41
	}
L41:
	;
	if v83 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if l3 != 0 {
		goto L84
	} else {
		goto L85
	}
L43:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v319 = F__ZN5TABLE25check_sequence_privilegesEP3THD(m, v318, l0)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L2
	} else {
		goto L81
	}
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v130 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4058, 4))) = v132 | int32(32768)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 132, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 280, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 148, 4)))
	if v140 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v156 = int32(0)
	v157 = m.G0
	v159 = v157 - int32(16)
	m.G0 = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 4)))
	if v161 == v156 {
		v301 = v156
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	if v141&int32(16) == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4))) = v146
	F_my_error(m, int32(1394), int32(0), v25+int32(16))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L2
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v862 = v32
	goto L1
L52:
	;
	m.G0 = v159 + int32(16)
	if v301 == int32(0) {
		goto L42
	} else {
		goto L80
	}
L53:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 252, 4)))
	if base.Ui32(v164) <= base.Ui32(v161) {
		v301 = v156
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v184 = v161
	goto L55
L55:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 712, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32) int32)(m, v188)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L2
	} else {
		goto L59
	}
L56:
	;
	v301 = int32(0)
	goto L52
L57:
	;
	v288 = v184 + int32(12)
	if base.Ui32(v288) < base.Ui32(v164) {
		v184 = v288
		goto L55
	} else {
		goto L79
	}
L58:
	;
	if v251 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L59:
	;
	if v191 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 108, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 148, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 776, 4)))
	if v197 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = int32(8724927)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v259
	F_my_error(m, int32(1471), int32(0), v159)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L2
	} else {
		goto L75
	}
L63:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 128, 8)))
	v201 = int64(32)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 252, 4)))
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 780, 2))))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v205<<(uint(int32(2))%32))), 0, 4)))
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 8)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	v219 = m.T0[v218].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v199), base.I32_wrap_i64(int64(base.Ui64(v199)>>(uint(v201)%64))), base.I32_wrap_i64(v210), base.I32_wrap_i64(int64(base.Ui64(v210)>>(uint(v201)%64))), int32(0))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L2
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L70
L66:
	;
	if v219 == int32(0) {
		goto L57
	} else {
		goto L67
	}
L67:
	;
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 128, 8)))
	v226 = int64(32)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 252, 4)))
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 782, 2))))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v230<<(uint(int32(2))%32))), 0, 4)))
	v235 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 24, 8)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	v244 = m.T0[v243].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v224), base.I32_wrap_i64(int64(base.Ui64(v224)>>(uint(v226)%64))), base.I32_wrap_i64(v235), base.I32_wrap_i64(int64(base.Ui64(v235)>>(uint(v226)%64))), int32(0))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	if v244 == int32(0) {
		goto L57
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v251 = F_alloc_root(m, v249, int32(8))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	m.ExcPending = 0
	m.G0 = v159
	F__ZSt9terminatev(m)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L2
	} else {
		goto L74
	}
L73:
	;
	goto L58
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	v301 = int32(1)
	goto L52
L76:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = int32(0)
	goto L57
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = int32(18586424)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = v251
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v279
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v281 + int32(1)
	goto L57
L79:
	;
	goto L56
L80:
	;
	v862 = v32
	goto L1
L81:
	;
	if v319 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L82
	}
L82:
	;
	goto L42
L83:
	;
	v458 = F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates(m, v75, l6)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L2
	} else {
		goto L109
	}
L84:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	v347 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))) = uint8(v347)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4))) = l1
	v354 = int32(1)
	v355 = F__Z22setup_returning_fieldsP3THDP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L2
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 64, 4))) = int32(1)
	goto L83
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v343
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))) = uint8(v344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4))) = v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = v346
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 64, 4))) = int32(1)
	if v435 == int32(0) {
		goto L83
	} else {
		goto L108
	}
L88:
	;
	if v355 != 0 {
		v435 = v354
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v357 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8))) = v357
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 8))) = v357
	v364 = int32(0)
	v368 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, l0, v25+int32(8), l3, int32(2), v364, v364, v364, int32(12))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L2
	} else {
		goto L90
	}
L90:
	;
	if v368 != 0 {
		v435 = v354
		goto L87
	} else {
		goto L91
	}
L91:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	v371 = int32(0)
	v376 = F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy(m, l0, v370, l2, l3, base.B2i32(v27 == v371), v371, v25+int32(88))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L2
	} else {
		goto L92
	}
L92:
	;
	if v376 != 0 {
		v435 = v354
		goto L87
	} else {
		goto L93
	}
L93:
	;
	v378 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = v378
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 8))) = v378
	v383 = int32(0)
	v387 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, l0, v25, l5, int32(2), v383, v383, v383, int32(7))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L2
	} else {
		goto L94
	}
L94:
	;
	if l6 != int32(2) {
		v435 = v387
		goto L87
	} else {
		goto L95
	}
L95:
	;
	if v387 != 0 {
		v435 = v387
		goto L87
	} else {
		goto L96
	}
L96:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 496, 4))) = v391 | int32(131072)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	v400 = F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy(m, l0, v396, l4, l5, int32(0), v25+int32(88))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	if v400 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 4))) = v404
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4))) = v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4))) = v408
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4))) = v410
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v404 != 0 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v429 = int32(1)
	goto L100
L100:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 496, 4))) = v430 & int32(-131073)
	v435 = v429
	goto L87
L101:
	;
	v415 = v412
	goto L103
L102:
	;
	v415 = v25 + int32(60)
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 4))) = v415
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v408 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v420 = v417
	goto L106
L105:
	;
	v420 = v25 + int32(48)
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 52, 4))) = v420
	v426 = F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m, v25+int32(60), v25+int32(48), l7)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L2
	} else {
		goto L107
	}
L107:
	;
	v429 = v426
	goto L100
L108:
	;
	v862 = v32
	goto L1
L109:
	;
	if v458 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L110
	}
L110:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 776, 4)))
	if v461 != int32(1) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if l8 != 0 {
		goto L131
	} else {
		goto L132
	}
L112:
	;
	if l6 == int32(1) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v467 = F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root(m, l1, v466)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L2
	} else {
		goto L116
	}
L114:
	;
	v470 = v460
	goto L115
L115:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v471 != 0 {
		goto L111
	} else {
		goto L118
	}
L116:
	;
	if v467 != 0 {
		v862 = v32
		goto L1
	} else {
		goto L117
	}
L117:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v470 = v469
	goto L115
L118:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 116, 4)))
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 780, 2))))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v473<<(uint(int32(2))%32))), 0, 4)))
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 89, 1))))
	if v478 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 782, 2))))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v479<<(uint(int32(2))%32))), 0, 4)))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 89, 1))))
	if v484 != 0 {
		goto L111
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 99, 1))))
	if v485&int32(24) == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	goto L121
L123:
	;
	goto L111
L124:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 776, 4)))
	if v492 != int32(1) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v495&int32(64) == int32(0) {
		goto L123
	} else {
		goto L126
	}
L126:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4080, 4)))
	if v501 != 0 {
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 4)))
	if base.Ui32(int32(30)) < base.Ui32(v502) {
		goto L123
	} else {
		goto L128
	}
L128:
	;
	if int32(1)<<(uint(v502)%32)&int32(1073741920) == int32(0) {
		goto L123
	} else {
		goto L129
	}
L129:
	;
	v511 = F__Z26is_set_timestamp_forbiddenP3THD(m, l0)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L2
	} else {
		goto L130
	}
L130:
	;
	goto L123
L131:
	;
	v838 = int32(0)
	v839 = int32(1)
	if base.Ui32(v839) < base.Ui32(l6-v839) {
		v862 = v838
		goto L1
	} else {
		goto L194
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 44, 4))) = int32(0)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v521 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l0, l1, v519, int32(1))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L2
	} else {
		goto L133
	}
L133:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 1))) = uint8(base.B2i32(v521 != int32(0)))
	v527 = v25 + int32(44)
	F__ZN13st_select_lex23fix_prepare_informationEP3THDPP4ItemS4_(m, v29, l0, v527, v527)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L2
	} else {
		goto L134
	}
L134:
	;
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 1))))
	if v532 != int32(1) {
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4644, 1))))
	if v536 != int32(1) {
		goto L131
	} else {
		goto L136
	}
L136:
	;
	v541 = int32(0)
	v542 = m.G0
	v544 = v542 - int32(48)
	m.G0 = v544
	v546 = l1
	goto L137
L137:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 481, 1))))
	if v568&int32(16) != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 148, 4)))
	if v596 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L139:
	;
	goto L138
L140:
	;
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 576, 1))))
	if v571 == int32(1) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	if v591 == int32(0) {
		goto L139
	} else {
		goto L153
	}
L142:
	;
	v591 = v589
	goto L141
L143:
	;
	v574 = v546
	goto L146
L144:
	;
	goto L145
L145:
	;
	v589 = int32(0)
	goto L142
L146:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 244, 4)))
	if v575 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	goto L145
L148:
	;
	v591 = int32(1)
	goto L141
L149:
	;
	goto L150
L150:
	;
	v579 = int32(1)
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 132, 4)))
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 320, 4)))
	if v581 != v579 {
		v589 = v579
		goto L142
	} else {
		goto L151
	}
L151:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 324, 4)))
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 576, 1))))
	if v585 != 0 {
		v574 = v584
		goto L146
	} else {
		goto L152
	}
L152:
	;
	goto L147
L153:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 260, 4)))
	if v594 != 0 {
		v546 = v594
		goto L137
	} else {
		goto L154
	}
L154:
	;
	goto L139
L155:
	;
	m.G0 = v544 + int32(48)
	switch v796 {
	case 0:
		goto L131
	case 1:
		goto L191
	default:
		goto L192
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 40, 4))) = v546
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 36, 4))) = l0
	v743 = v535 + int32(1968)
	goto L183
L157:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 22, 1))))
	if v600&int32(32) == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4)))
	if v605 == int32(0) {
		v796 = v541
		goto L155
	} else {
		goto L159
	}
L159:
	;
	v614 = v605
	v619 = v541
	goto L160
L160:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 148, 4)))
	if v632 != 0 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v796 = v735
	goto L155
L162:
	;
	v735 = int32(0)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 4, 4)))
	if v736 != 0 {
		v614 = v736
		v619 = v735
		goto L160
	} else {
		goto L182
	}
L163:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 4, 4)))
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 22, 1))))
	if v634&int32(32) != 0 {
		goto L162
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v637 = v614
	goto L167
L166:
	;
	goto L165
L167:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 304, 4)))
	if v659 != v546 {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	if v659 == int32(0) {
		v796 = v619
		goto L155
	} else {
		goto L173
	}
L169:
	;
	v662 = v659
	goto L171
L170:
	;
	v662 = int32(0)
	goto L171
L171:
	;
	if v662 != 0 {
		v637 = v659
		goto L167
	} else {
		goto L172
	}
L172:
	;
	goto L168
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 40, 4))) = v614
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 36, 4))) = l0
	v672 = v535 + int32(1968)
	goto L174
L174:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 4, 4)))
	if v692 == int32(0) {
		goto L162
	} else {
		goto L176
	}
L175:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 44, 4)))
	if v710 != 0 {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	v695 = int64(4294967872)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 28, 8))) = v695
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 16, 8))) = v695
	v706 = m.T0[v698].(func(*base.Module, int32, int32, int32, int32) int32)(m, v692, v544+int32(16), v544+int32(36), int32(0))
	mBase = m.M
	v707 = m.ExcPending
	if v707 != 0 {
		goto L2
	} else {
		goto L177
	}
L177:
	;
	if v706 == int32(0) {
		v672 = v691
		goto L174
	} else {
		goto L178
	}
L178:
	;
	goto L175
L179:
	;
	v712 = v710
	goto L181
L180:
	;
	v712 = int32(1)
	goto L181
L181:
	;
	v796 = v712
	goto L155
L182:
	;
	goto L161
L183:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 0, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 4, 4)))
	if v766 == int32(0) {
		v796 = v541
		goto L155
	} else {
		goto L185
	}
L184:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 44, 4)))
	if v784 != 0 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v769 = int64(4294967872)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 28, 8))) = v769
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 0, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 8, 8))) = v769
	v780 = m.T0[v772].(func(*base.Module, int32, int32, int32, int32) int32)(m, v766, v544+int32(8), v544+int32(36), int32(0))
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L2
	} else {
		goto L186
	}
L186:
	;
	if v780 == int32(0) {
		v743 = v765
		goto L183
	} else {
		goto L187
	}
L187:
	;
	goto L184
L188:
	;
	v786 = v784
	goto L190
L189:
	;
	v786 = int32(1)
	goto L190
L190:
	;
	v796 = v786
	goto L155
L191:
	;
	v862 = int32(1)
	goto L1
L192:
	;
	F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_(m, l1, int32(8724927), v521)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L2
	} else {
		goto L193
	}
L193:
	;
	goto L191
L194:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 552, 4)))
	if v843 == int32(9) {
		v862 = v838
		goto L1
	} else {
		goto L195
	}
L195:
	;
	F__ZN5TABLE20prepare_for_positionEv(m, v75)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L2
	} else {
		goto L196
	}
L196:
	;
	v862 = v838
	goto L1
}
func F__Z20normalize_table_namePcmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	goto L1
L1:
	;
	v14 = F_strlen(m, l2)
	mBase = m.M
	goto L4
L2:
	;
	m.G0 = v12 + int32(32)
	return v114
L3:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L24
	} else {
		goto L25
	}
L4:
	;
	v24 = v14 + l2 - int32(1)
	goto L6
L5:
	;
	v73 = int32(0)
	if base.Ui32(v65) < base.Ui32(l2) {
		v97 = v65
		v98 = v73
		goto L16
	} else {
		goto L17
	}
L6:
	;
	if base.Ui32(v24) < base.Ui32(l2) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v43 = F_strlen(m, v32+int32(2))
	mBase = m.M
	v47 = v32 + int32(1)
	goto L12
L8:
	;
	v30 = F_strlen(m, v24+int32(1))
	mBase = m.M
	v65 = v24
	v69 = v30
	goto L5
L9:
	;
	goto L10
L10:
	;
	v32 = v24 - int32(1)
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if base.B2i32(v33 != int32(92))&base.B2i32(v33 != int32(47)) != 0 {
		v24 = v32
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if base.B2i32(v53 != int32(92))&base.B2i32(v53 != int32(47)) != 0 {
		v65 = v47
		v69 = v43
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v65 = v60
	v69 = v43
	goto L5
L14:
	;
	v60 = v47 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v60) {
		v47 = v60
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(16))), 0, 4))) = v24 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v97 + int32(1)
	v114 = F_my_snprintf(m, l0, l1, int32(8505069), v12)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L3
	} else {
		goto L23
	}
L17:
	;
	v78 = v65
	v79 = v73
	goto L18
L18:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	if v84 == int32(47) {
		v97 = v78
		v98 = v79
		goto L16
	} else {
		goto L20
	}
L19:
	;
	v97 = v92
	v98 = v90
	goto L16
L20:
	;
	if v84 == int32(92) {
		v97 = v78
		v98 = v79
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v89 = int32(1)
	v90 = v79 + v89
	v92 = v78 - v89
	if base.Ui32(l2) <= base.Ui32(v92) {
		v78 = v92
		v79 = v90
		goto L18
	} else {
		goto L22
	}
L22:
	;
	goto L19
L23:
	;
	goto L2
L24:
	;
	return int32(0)
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20rec_get_n_extern_newPKhPK12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	if l2 == int32(-1) {
		v18 = v13 & int32(1023)
	} else {
		v18 = l2
	}
	if base.Ui32(v18) <= base.Ui32(int32(1)) {
		v21 = int32(1)
	} else {
		v21 = v18
	}
	v23 = l0 - int32(6)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v35 = v23 - int32(base.Ui32(int32(base.Ui32(v13)>>(uint(int32(10))%32))&int32(1023)+int32(7))>>(uint(int32(3))%32))
	v37 = v33
	v38 = int32(1)
	v39 = v23
	v40 = int32(0)
	v42 = v21
	for {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
		v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
		if v45&int32(1) != 0 {
			v62 = v38
			v63 = v39
			v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(9))), 0, 2))))
			if v66&int32(16368) != 0 {
				v88 = v35
				v89 = v62
				v90 = v63
				v91 = v40
			} else {
				v70 = v35 - int32(1)
				v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
				if int32(0) <= v71 {
					v88 = v70
					v89 = v62
					v90 = v63
					v91 = v40
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					if v74&int32(16711680) != 0 {
						v88 = v35 - int32(2)
						v89 = v62
						v90 = v63
						v91 = v40 + int32(base.Ui32(v71)>>(uint(int32(6))%32))&int32(1)
					} else {
						switch v74&int32(255) - int32(5) {
						case 0, 9:
							v88 = v35 - int32(2)
							v89 = v62
							v90 = v63
							v91 = v40 + int32(base.Ui32(v71)>>(uint(int32(6))%32))&int32(1)
						default:
							v88 = v70
							v89 = v62
							v90 = v63
							v91 = v40
						}
					}
				}
			}
		} else {
			if v38&int32(255) != 0 {
				v53 = v39
				v54 = v38
			} else {
				v50 = int32(1)
				v53 = v39 - v50
				v54 = v50
			}
			v56 = v54 << (uint(int32(1)) % 32)
			v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
			if v54&v57 == int32(0) {
				v62 = v56
				v63 = v53
				v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(9))), 0, 2))))
				if v66&int32(16368) != 0 {
					v88 = v35
					v89 = v62
					v90 = v63
					v91 = v40
				} else {
					v70 = v35 - int32(1)
					v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					if int32(0) <= v71 {
						v88 = v70
						v89 = v62
						v90 = v63
						v91 = v40
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
						if v74&int32(16711680) != 0 {
							v88 = v35 - int32(2)
							v89 = v62
							v90 = v63
							v91 = v40 + int32(base.Ui32(v71)>>(uint(int32(6))%32))&int32(1)
						} else {
							switch v74&int32(255) - int32(5) {
							case 0, 9:
								v88 = v35 - int32(2)
								v89 = v62
								v90 = v63
								v91 = v40 + int32(base.Ui32(v71)>>(uint(int32(6))%32))&int32(1)
							default:
								v88 = v70
								v89 = v62
								v90 = v63
								v91 = v40
							}
						}
					}
				}
			} else {
				v88 = v35
				v89 = v56
				v90 = v53
				v91 = v40
			}
		}
		v97 = v42 - int32(1)
		if v97 != 0 {
			v35 = v88
			v37 = v37 + int32(12)
			v38 = v89
			v39 = v90
			v40 = v91
			v42 = v97
			continue
		} else {
			break
		}
		break
	}
	return v91
}
func F__Z20row_insert_for_mysqlPKhP14row_prebuilt_t10ins_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int64
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v364 int64
	_ = v364
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	var v371 int64
	_ = v371
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int64
	_ = v431
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int64
	_ = v502
	var v503 int64
	_ = v503
	var v505 int64
	_ = v505
	var v507 int64
	_ = v507
	var v510 int64
	_ = v510
	var v512 int64
	_ = v512
	var v514 int64
	_ = v514
	var v516 int64
	_ = v516
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v563 int32
	_ = v563
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v778 int64
	_ = v778
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v795 int64
	_ = v795
	var v798 int32
	_ = v798
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v922 int64
	_ = v922
	var v923 int64
	_ = v923
	var v925 int64
	_ = v925
	var v927 int64
	_ = v927
	var v930 int64
	_ = v930
	var v932 int64
	_ = v932
	var v934 int64
	_ = v934
	var v936 int64
	_ = v936
	var v957 int64
	_ = v957
	var v962 int32
	_ = v962
	var v967 int32
	_ = v967
	var v972 int32
	_ = v972
	var v976 int32
	_ = v976
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int64
	_ = v993
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int64
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037 int32
	_ = v1037
	var v1038 int64
	_ = v1038
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1082 int32
	_ = v1082
	var v1085 int32
	_ = v1085
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1148 int32
	_ = v1148
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1196, v1196__h uint64
	_, _ = v1196, v1196__h
	var v1202 int32
	_ = v1202
	var v1205 int32
	_ = v1205
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1233 int32
	_ = v1233
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1260 int32
	_ = v1260
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1279 int32
	_ = v1279
	var v1283 int32
	_ = v1283
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1302 int32
	_ = v1302
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1347 int32
	_ = v1347
	var v1354 int32
	_ = v1354
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1369 int32
	_ = v1369
	var v1395 int32
	_ = v1395
	var v1397 int32
	_ = v1397
	var v1401 int32
	_ = v1401
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1411 int64
	_ = v1411
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1431 int32
	_ = v1431
	var v1433 int64
	_ = v1433
	var v1442 int32
	_ = v1442
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1465 int32
	_ = v1465
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1500 int32
	_ = v1500
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1506 int32
	_ = v1506
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1542 int64
	_ = v1542
	var v1548 int32
	_ = v1548
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1559 int32
	_ = v1559
	var v1586 int32
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1599 int32
	_ = v1599
	var v1610 int32
	_ = v1610
	var v1619 int32
	_ = v1619
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1655 int32
	_ = v1655
	var v1658 int32
	_ = v1658
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1687 int32
	_ = v1687
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1709 int32
	_ = v1709
	var v1712 int32
	_ = v1712
	var v1716 int32
	_ = v1716
	var v1718 int32
	_ = v1718
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1814 int32
	_ = v1814
	var v1815 int64
	_ = v1815
	var v1819 int32
	_ = v1819
	var v1822 int32
	_ = v1822
	var v1825 int32
	_ = v1825
	var v1852 int64
	_ = v1852
	var v1854 int64
	_ = v1854
	var v1858 int32
	_ = v1858
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1866 int32
	_ = v1866
	var v1871 int32
	_ = v1871
	var v1875 int32
	_ = v1875
	var v1900 int32
	_ = v1900
	var v1902 int32
	_ = v1902
	var v1904 int32
	_ = v1904
	var v1906 int32
	_ = v1906
	var v1910 int32
	_ = v1910
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1937 int32
	_ = v1937
	var v1938 int32
	_ = v1938
	var v1945 int32
	_ = v1945
	var v1949 int32
	_ = v1949
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v2003 int32
	_ = v2003
	var v2008 int32
	_ = v2008
	var v2013 int32
	_ = v2013
	var v2018 int32
	_ = v2018
	var v2023 int32
	_ = v2023
	var v2025 int32
	_ = v2025
	var v2030 int32
	_ = v2030
	v4 = int32(0)
	v27 = m.G0
	v29 = v27 - int32(176)
	m.G0 = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v31 == int32(78540783) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v29 + int32(176)
	return v2030
L2:
	;
	F__ZN2ib5errorD2Ev(m, v48)
	mBase = m.M
	v2025 = m.ExcPending
	if v2025 != 0 {
		goto L12
	} else {
		goto L370
	}
L3:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4)))
	if v34 == int32(78540783) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790712), int32(8704083), int32(1243))
	mBase = m.M
	v2023 = m.ExcPending
	if v2023 != 0 {
		goto L12
	} else {
		goto L369
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	if v38 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790756), int32(8704083), int32(1244))
	mBase = m.M
	v2018 = m.ExcPending
	if v2018 != 0 {
		goto L12
	} else {
		goto L368
	}
L9:
	;
	v42 = v29 + int32(24)
	base.MemoryFill(m, v42, int32(0), int32(140))
	v48 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v42)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 38, 1))))
	if v77&int32(128) != 0 {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	return int32(0)
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = int32(8925039)
	goto L14
L14:
	;
	v56 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v48, v29+int32(16))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v69 = int32(m.ExcTag)
	v70 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v48)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L12
	} else {
		goto L20
	}
L17:
	;
	v60 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v56, v37+int32(12))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = int32(8856012)
	v66 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v60, v29+int32(16))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L2
L20:
	;
	{
		m.ExcTag = uint32(v69)
		m.ExcVals[0] = uint64(v70)
		m.ExcPending = 1
	}
	goto L12
L21:
	;
	v80 = F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t(m, v76, v37)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v84 != 0 {
		v2030 = int32(54)
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v2030 = v80
	goto L1
L25:
	;
	v85 = int32(102)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 49, 1))))
	if v86&int32(8) != 0 {
		v2030 = v85
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 37, 1))))
	if v90&int32(8) != 0 {
		v2030 = v85
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 25, 1))))
	if v93&int32(4) != 0 {
		v2030 = v85
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 49, 1))))
	if v97&int32(8) != 0 {
		v2030 = v85
		goto L1
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1428, 4))) = int32(8601158)
	F__ZL25row_mysql_delay_if_neededv(m)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L12
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
	v105 = int32(12288)
	if v104&v105 != v105 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v76, int32(1))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L12
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t(m, l1)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L12
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v116&int32(130944) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v126 = int32(68)
	v132 = v4
	v133 = v4
	v135 = v4
	v136 = v4
	goto L42
L40:
	;
	v307 = v4
	goto L41
L41:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 340, 4)))
	if v319 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L42:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v147 = v146 + v126
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v148 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v307 = v277
	goto L41
L44:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(32))), 0, 4)))
	if v166 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v161 = v149 + v132*int32(20)
	v162 = v132 + int32(1)
	v163 = v136
	goto L44
L46:
	;
	goto L47
L47:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v161 = v155 + v136*int32(20)
	v162 = v132
	v163 = v136 + int32(1)
	goto L44
L48:
	;
	v285 = v133 + int32(1)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v285) < base.Ui32(int32(base.Ui32(v286)>>(uint(int32(7))%32))&int32(1023)) {
		v126 = v126 + int32(72)
		v132 = v162
		v133 = v285
		v135 = v277
		v136 = v163
		goto L42
	} else {
		goto L74
	}
L49:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(44))), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v190 = int32(1)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(40))), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 36, 4)))
	v199 = F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m, v161, v187+v188, v190, l0+v187, v194, v196&v190)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L12
	} else {
		goto L52
	}
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147-int32(36))), 0, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v171)), 0, 1))))
	if v166&v173 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4))) = int32(-1)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 1))))
	v183 = v181 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 1))) = uint8(v183)
	v277 = v135
	goto L48
L52:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v201 == int32(0) {
		v277 = v135
		goto L48
	} else {
		goto L53
	}
L53:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 1))))
	switch v204 - int32(5) {
	case 0, 9:
		goto L54
	default:
		v277 = v135
		goto L48
	}
L54:
	;
	if v135 != 0 {
		v226 = v135
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	if v227 == int32(-1) {
		v277 = v226
		goto L48
	} else {
		goto L62
	}
L56:
	;
	v207 = int32(0)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	if v209 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v211 = v209
	goto L59
L58:
	;
	v211 = int32(64)
	goto L59
L59:
	;
	v213 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v207, v211, int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L12
	} else {
		goto L60
	}
L60:
	;
	if v213 == int32(0) {
		v226 = v207
		goto L55
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4))) = v213
	v226 = v213
	goto L55
L62:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v230 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v270
	v277 = v226
	goto L48
L64:
	;
	v270 = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(24))), 0, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(36))), 0, 4)))
	v244 = (v227 + int32(7)) & int32(-8)
	v245 = v240 + v244
	if base.Ui32(v237) < base.Ui32(v245) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v227 == int32(0) {
		v270 = v266
		goto L63
	} else {
		goto L73
	}
L68:
	;
	v248 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v226, v227)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L12
	} else {
		goto L71
	}
L69:
	;
	v256 = v234
	v257 = v240
	v258 = v245
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+int32(36))), 0, 4))) = v258
	v266 = v256 + v257
	goto L67
L71:
	;
	if v248 == int32(0) {
		v266 = int32(0)
		goto L67
	} else {
		goto L72
	}
L72:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(36))), 0, 4)))
	v256 = v248
	v257 = v254
	v258 = v254 + v244
	goto L70
L73:
	;
	base.MemoryCopy(m, v266, v230, v227)
	v270 = v266
	goto L63
L74:
	;
	goto L43
L75:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8793102), int32(8704083), int32(596))
	mBase = m.M
	v2013 = m.ExcPending
	if v2013 != 0 {
		goto L12
	} else {
		goto L367
	}
L76:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8787893), int32(8704083), int32(612))
	mBase = m.M
	v2008 = m.ExcPending
	if v2008 != 0 {
		goto L12
	} else {
		goto L366
	}
L77:
	;
	if l2 != 0 {
		goto L90
	} else {
		goto L91
	}
L78:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 12, 4)))
	if v322 == int32(-1) {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 37, 1))))
	if v325&int32(128) == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4)))
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 160, 8)))
	if v331 != int64(0) {
		goto L77
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v341 = v338 + v322*int32(20)
	v344 = F__Z19fts_get_next_doc_idPK12dict_table_tPy(m, v318, v29+int32(24))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L12
	} else {
		goto L85
	}
L83:
	;
	v336 = F__Z19fts_get_next_doc_idPK12dict_table_tPy(m, v318, v29+int32(24))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L12
	} else {
		goto L84
	}
L84:
	;
	goto L77
L85:
	;
	if v344 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	if v348 == int64(0) {
		goto L76
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4))) = int32(-1)
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 1))))
	v404 = v402 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 1))) = uint8(v404)
	goto L77
L89:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4))) = int32(8)
	v355 = v351 + v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = v355
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 1))))
	v359 = v357 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 1))) = uint8(v359)
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	v362 = int64(56)
	v364 = int64(65280)
	v366 = int64(40)
	v369 = int64(16711680)
	v371 = int64(24)
	v373 = int64(4278190080)
	v375 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 8))) = v361<<(uint(v362)%64) | v361&v364<<(uint(v366)%64) | (v361&v369<<(uint(v371)%64) | v361&v373<<(uint(v375)%64)) | (int64(base.Ui64(v361)>>(uint(v375)%64))&v373 | int64(base.Ui64(v361)>>(uint(v371)%64))&v369 | (int64(base.Ui64(v361)>>(uint(v366)%64))&v364 | int64(base.Ui64(v361)>>(uint(v362)%64))))
	goto L77
L90:
	;
	v411 = m.G0
	v412 = int32(16)
	v413 = v411 - v412
	m.G0 = v413
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 44, 4)))
	v416 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 76, 2))))
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(78))), 0, 1))))
	v426 = int32(base.Ui32(v416|v419<<(uint(v412)%32))>>(uint(int32(10))%32)) & int32(1023)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if l2 == int32(2) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	goto L92
L92:
	;
	v778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8))) = v778
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780+int32(56))), 0, 4)))
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v784&int32(1) != 0 {
		goto L129
	} else {
		goto L130
	}
L93:
	;
	v503 = int64(56)
	v505 = int64(65280)
	v507 = int64(40)
	v510 = int64(16711680)
	v512 = int64(24)
	v514 = int64(4278190080)
	v516 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 8))) = v502<<(uint(v503)%64) | v502&v505<<(uint(v507)%64) | (v502&v510<<(uint(v512)%64) | v502&v514<<(uint(v516)%64)) | (int64(base.Ui64(v502)>>(uint(v516)%64))&v514 | int64(base.Ui64(v502)>>(uint(v512)%64))&v510 | (int64(base.Ui64(v502)>>(uint(v507)%64))&v505 | int64(base.Ui64(v502)>>(uint(v503)%64))))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 252, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 44, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 92, 4)))
	v542 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4))) = v542
	v546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(46))), 0, 2))))
	if v546&int32(16368) == v542 {
		goto L107
	} else {
		goto L108
	}
L94:
	;
	v431 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 72, 8)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(8))), 0, 4)))
	v437 = v434 + v426*int32(20)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 4)))
	if v438 != int32(-1) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(8))), 0, 4)))
	v456 = v453 + v426*int32(20)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4)))
	if v457 != int32(-1) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v501 = v441
	v502 = v431
	goto L93
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 8, 4))) = int32(8)
	v445 = v114 + int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = v445
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 1))))
	v449 = v447 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 1))) = uint8(v449)
	v501 = v445
	v502 = v431
	goto L93
L100:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8))) = int64(-1)
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 72, 8)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v475 = int32(8)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+v475)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 44, 4)))
	v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 76, 2))))
	v484 = v477 + v479&int32(1023)*int32(20)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v475)), 0, 4)))
	if v487 != int32(-1) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	v470 = v460
	goto L100
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4))) = int32(8)
	v464 = v114 + int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v464
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 1))))
	v468 = v466 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 1))) = uint8(v468)
	v470 = v464
	goto L100
L104:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	v501 = v490
	v502 = v473
	goto L93
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 8, 4))) = int32(8)
	v494 = v114 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4))) = v494
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 1))))
	v498 = v496 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 1))) = uint8(v498)
	v501 = v494
	v502 = v473
	goto L93
L107:
	;
	m.G0 = v413 + int32(16)
	goto L92
L108:
	;
	v554 = v540
	v563 = int32(0)
	goto L109
L109:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 56, 4)))
	v580 = v577 + v563<<(uint(int32(5))%32)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 24, 4)))
	if v581&int32(1023) != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4)))
	if v688 == int32(0) {
		goto L107
	} else {
		goto L122
	}
L111:
	;
	v584 = int32(0)
	v589 = v584
	v590 = v584
	v592 = v581
	goto L114
L112:
	;
	v655 = v554
	goto L113
L113:
	;
	v679 = v563 + int32(1)
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+int32(44))), 0, 4)))
	if base.Ui32(v679) < base.Ui32(int32(base.Ui32(v682)>>(uint(int32(20))%32))&int32(1023)) {
		v554 = v655
		v563 = v679
		goto L109
	} else {
		goto L121
	}
L114:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 20, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+v589)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 8, 4)))
	v616 = int32(1023)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 44, 4)))
	v619 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 76, 2))))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618+int32(78))), 0, 1))))
	if v615&v616 == int32(base.Ui32(v619|v622<<(uint(int32(16))%32))>>(uint(int32(10))%32))&v616 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 44, 4)))
	v655 = v651
	goto L113
L116:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 20, 4)))
	v635 = int32(0)
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 36, 4)))
	v640 = F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m, v631, v580, v541, v413+int32(12), v634, v635, v539, v636, v635, v635, v635)
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L12
	} else {
		goto L119
	}
L117:
	;
	v643 = v592
	goto L118
L118:
	;
	v647 = v590 + int32(1)
	if base.Ui32(v647) < base.Ui32(v643&int32(1023)) {
		v589 = v589 + int32(4)
		v590 = v647
		v592 = v643
		goto L114
	} else {
		goto L120
	}
L119:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 24, 4)))
	v643 = v642
	goto L118
L120:
	;
	goto L115
L121:
	;
	goto L110
L122:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4)))
	if v691 == int32(0) {
		goto L107
	} else {
		goto L123
	}
L123:
	;
	v696 = v691
	goto L124
L124:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v688, v696)
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L12
	} else {
		goto L126
	}
L125:
	;
	goto L107
L126:
	;
	if v720 != 0 {
		v696 = v720
		goto L124
	} else {
		goto L127
	}
L127:
	;
	goto L125
L128:
	;
	v798 = v37 + int32(12)
	goto L133
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 56, 4))) = int32(1)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v789 & int32(-2)
	goto L128
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 56, 4))) = int32(2)
	v795 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 104, 8))) = v795
	goto L128
L132:
	;
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4)))
	v2030 = v2003
	goto L1
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 52, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 48, 4))) = v114
	v829 = F__Z12row_ins_stepP9que_thr_t(m, v783)
	mBase = m.M
	v830 = m.ExcPending
	if v830 != 0 {
		goto L12
	} else {
		goto L135
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1428, 4))) = int32(8953159)
	if v307 == int32(0) {
		goto L132
	} else {
		goto L360
	}
L135:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v831
	if v831 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 38, 1))))
	if v835&int32(1) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L137:
	;
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 60, 4))) = int32(1)
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
	v1925 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1432, 1))))
	if (int32(base.Ui32(v1922)>>(uint(int32(21))%32))|int32(base.Ui32(v1925)>>(uint(int32(5))%32)))&int32(2) != 0 {
		goto L355
	} else {
		goto L356
	}
L139:
	;
	v1910 = int32(55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1496, 4))) = v1910
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v1910
	goto L138
L140:
	;
	F__ZN2ib5errorD2Ev(m, v982)
	mBase = m.M
	v1906 = m.ExcPending
	if v1906 != 0 {
		goto L12
	} else {
		goto L354
	}
L141:
	;
	F__ZN2ib5errorD2Ev(m, v1013)
	mBase = m.M
	v1904 = m.ExcPending
	if v1904 != 0 {
		goto L12
	} else {
		goto L353
	}
L142:
	;
	v1852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 232, 8)))
	v1854 = v1852 + int64(1)
	if v1854 != int64(0) {
		goto L340
	} else {
		goto L341
	}
L143:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v841 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 2))))
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(78))), 0, 1))))
	v845 = v841 | v842<<(uint(int32(16))%32)
	if v845&int32(1048575) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 340, 4)))
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v907)), 12, 4)))
	if v908 != int32(-1) {
		goto L164
	} else {
		goto L165
	}
L145:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 8, 4)))
	v857 = v850 + int32(base.Ui32(v845)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 16, 1))))
	if v859 == int32(3) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v862 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 1, 1))))
	if v862 != int32(255) {
		goto L142
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	v878 = int32(0)
	if v877 == v878 {
		v902 = v878
		goto L152
	} else {
		goto L153
	}
L149:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877331, 0, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858+int32(3))), 0, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877334, 0, 4)))
	if v865^v867|(v871^v873) != 0 {
		goto L142
	} else {
		goto L150
	}
L150:
	;
	goto L144
L151:
	;
	if v902 != 0 {
		goto L142
	} else {
		goto L160
	}
L152:
	;
	goto L151
L153:
	;
	v883 = v858
	v884 = int32(16877323)
	v885 = v877
	goto L154
L154:
	;
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 1))))
	v890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 1))))
	if v889 == v890 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v902 = v889 - v890
	goto L152
L156:
	;
	v892 = int32(1)
	v897 = v885 - v892
	if v897 != 0 {
		v883 = v883 + v892
		v884 = v884 + v892
		v885 = v897
		goto L154
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	v902 = v878
	goto L152
L160:
	;
	goto L144
L161:
	;
	if v957 == int64(0) {
		goto L172
	} else {
		goto L173
	}
L162:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725624), int32(8702712), int32(4745))
	mBase = m.M
	v972 = m.ExcPending
	if v972 != 0 {
		goto L12
	} else {
		goto L171
	}
L163:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8881044), int32(8702712), int32(4744))
	mBase = m.M
	v967 = m.ExcPending
	if v967 != 0 {
		goto L12
	} else {
		goto L170
	}
L164:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 8, 4)))
	v914 = v911 + v908*int32(20)
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 8, 4)))
	if v915 != int32(8) {
		goto L163
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8793112), int32(8702712), int32(4740))
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L12
	} else {
		goto L169
	}
L167:
	;
	v918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 16, 1))))
	if v918 != int32(6) {
		goto L162
	} else {
		goto L168
	}
L168:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	v922 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 8)))
	v923 = int64(56)
	v925 = int64(65280)
	v927 = int64(40)
	v930 = int64(16711680)
	v932 = int64(24)
	v934 = int64(4278190080)
	v936 = int64(8)
	v957 = v922<<(uint(v923)%64) | v922&v925<<(uint(v927)%64) | (v922&v930<<(uint(v932)%64) | v922&v934<<(uint(v936)%64)) | (int64(base.Ui64(v922)>>(uint(v936)%64))&v934 | int64(base.Ui64(v922)>>(uint(v932)%64))&v930 | (int64(base.Ui64(v922)>>(uint(v927)%64))&v925 | int64(base.Ui64(v922)>>(uint(v923)%64))))
	goto L161
L169:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L172:
	;
	v976 = v29 + int32(24)
	base.MemoryFill(m, v976, int32(0), int32(140))
	v982 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v976)
	mBase = m.M
	v983 = m.ExcPending
	if v983 != 0 {
		goto L12
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
	if v999&int32(32768) != 0 {
		goto L182
	} else {
		goto L183
	}
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = int32(8924202)
	goto L176
L176:
	;
	v988 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v982, v29+int32(8))
	mBase = m.M
	v989 = m.ExcPending
	if v989 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v992 = int32(m.ExcTag)
	v993 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v982)
	mBase = m.M
	v997 = m.ExcPending
	if v997 != 0 {
		goto L12
	} else {
		goto L181
	}
L179:
	;
	v990 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v988, v798)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	goto L140
L181:
	;
	{
		m.ExcTag = uint32(v992)
		m.ExcVals[0] = uint64(v993)
		m.ExcPending = 1
	}
	goto L12
L182:
	;
	if v999&int32(6291456) != 0 {
		goto L194
	} else {
		goto L195
	}
L183:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 340, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 8, 4)))
	v1004 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 144, 8)))
	if base.Ui64(v1004) <= base.Ui64(v957) {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v1007 = v29 + int32(24)
	base.MemoryFill(m, v1007, int32(0), int32(140))
	v1013 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1007)
	mBase = m.M
	v1014 = m.ExcPending
	if v1014 != 0 {
		goto L12
	} else {
		goto L185
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = int32(8921920)
	goto L186
L186:
	;
	v1019 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1013, v29+int32(8))
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v1037 = int32(m.ExcTag)
	v1038 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	F__ZN2ib5errorD2Ev(m, v1013)
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L12
	} else {
		goto L193
	}
L189:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8))) = v1004 - int64(1)
	v1026 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v1019, v29+int32(8))
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = int32(8924234)
	v1032 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1026, v29+int32(172))
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v1034 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v1032, v798)
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L188
	} else {
		goto L192
	}
L192:
	;
	goto L141
L193:
	;
	{
		m.ExcTag = uint32(v1037)
		m.ExcVals[0] = uint64(v1038)
		m.ExcPending = 1
	}
	goto L12
L194:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1596, 4)))
	if v1047 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L196
L196:
	;
	F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state(m, v76, v37, v957, int32(0))
	mBase = m.M
	v1825 = m.ExcPending
	if v1825 != 0 {
		goto L12
	} else {
		goto L339
	}
L197:
	;
	v1050 = F__Z14fts_trx_createP5trx_t(m, v76)
	mBase = m.M
	v1051 = m.ExcPending
	if v1051 != 0 {
		goto L12
	} else {
		goto L200
	}
L198:
	;
	v1053 = v1047
	goto L199
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = v1053
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v37
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 4)))
	v1057 = int32(0)
	v1058 = m.G0
	v1060 = v1058 - int32(1152)
	m.G0 = v1060
	v1063 = v1060 + int32(72)
	v1065 = v29 + int32(24)
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 4, 4)))
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 688, 4))) = v1057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 160, 4))) = v1057
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 12, 4))) = v1067
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 20, 4))) = v1060 + int32(104)
	v1082 = v1060 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 176, 4))) = v1082
	v1085 = v1060 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 168, 4))) = v1085
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 164, 4))) = v1085
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 172, 4))) = v1082
	goto L201
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1596, 4))) = v1050
	v1053 = v1050
	goto L199
L201:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 0, 4)))
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 340, 4)))
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 8, 4)))
	goto L204
L202:
	;
	goto L142
L203:
	;
	F__ZN2ib5fatalD2Ev(m, v1308)
	mBase = m.M
	v1822 = m.ExcPending
	if v1822 != 0 {
		goto L12
	} else {
		goto L338
	}
L204:
	;
	v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 1))))
	if v1092&int32(1) == int32(0) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v1814 = int32(m.ExcTag)
	v1815 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1060
	F__ZN5mtr_tD2Ev(m, v1063)
	mBase = m.M
	v1819 = m.ExcPending
	if v1819 != 0 {
		goto L12
	} else {
		goto L337
	}
L207:
	;
	F__Z14fts_init_indexP12dict_table_tb(m, v1089, int32(0))
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		goto L206
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v1100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 688, 4))) = v1100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 160, 4))) = v1100
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 4, 2))) = uint16(v1100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 4))) = v1100
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 16, 4))) = v1100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 712, 4))) = v1100
	v1117 = v1060 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 176, 4))) = v1117
	v1120 = v1060 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 168, 4))) = v1120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 164, 4))) = v1120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 172, 4))) = v1117
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 6, 1))))
	v1126 = v1124 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 6, 1))) = uint8(v1126)
	goto L211
L210:
	;
	goto L209
L211:
	;
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 120, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128+int32(8))), 0, 4)))
	v1148 = v1057
	goto L212
L212:
	;
	if base.Ui32(v1131) <= base.Ui32(v1148) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	F__ZN5mtr_t6commitEv(m, v1063)
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L206
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 120, 4)))
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 8, 4)))
	if base.Ui32(v1167) <= base.Ui32(v1148) {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	F__ZN5mtr_tD2Ev(m, v1063)
	mBase = m.M
	v1162 = m.ExcPending
	if v1162 != 0 {
		goto L206
	} else {
		goto L218
	}
L218:
	;
	m.G0 = v1060 + int32(1152)
	goto L202
L219:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8676013), int32(8574850), int32(130))
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L206
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 4, 4)))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 16, 4)))
	v1177 = v1174 + v1175*v1148
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 4)))
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 16, 4)))
	v1181 = int32(0)
	v1184 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1181, int32(32), v1181)
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L206
	} else {
		goto L223
	}
L222:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L223:
	;
	if v1184 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 8, 4))) = v1184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 4, 4))) = v1184
	goto L226
L225:
	;
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 64, 4))) = int32(0)
	v1196, v1196__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1060, int32(48), v1196, v1196__h)
	base.Simd_p_v128_store(m, v1060, int32(32), v1196, v1196__h)
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 8, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202+int32(24))), 0, 4)))
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202+int32(36))), 0, 4)))
	v1210 = v1208 + int32(16)
	if base.Ui32(v1205) < base.Ui32(v1210) {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 4, 4))) = int32(12399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 12, 4))) = v1184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 8, 4))) = int32(12400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 0, 4))) = int32(12401)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 52, 4))) = v1233
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 4)))
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243+int32(32))), 0, 4)))
	v1248 = v1246 & int32(1023)
	if v1248 != 0 {
		goto L233
	} else {
		goto L234
	}
L228:
	;
	v1214 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v1184, int32(16))
	mBase = m.M
	v1215 = m.ExcPending
	if v1215 != 0 {
		goto L206
	} else {
		goto L231
	}
L229:
	;
	v1223 = v1202
	v1224 = v1208
	v1225 = v1210
	goto L230
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+int32(36))), 0, 4))) = v1225
	v1233 = v1223 + v1224
	goto L227
L231:
	;
	if v1214 == int32(0) {
		v1233 = int32(0)
		goto L227
	} else {
		goto L232
	}
L232:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214+int32(36))), 0, 4)))
	v1223 = v1214
	v1224 = v1220
	v1225 = v1220 + int32(16)
	goto L230
L233:
	;
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 44, 4)))
	v1250 = int32(0)
	v1260 = v1250
	v1271 = v1250
	v1272 = v1250
	goto L236
L234:
	;
	goto L235
L235:
	;
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 44, 4)))
	if v1647 != 0 {
		goto L310
	} else {
		goto L311
	}
L236:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 40, 4)))
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1279+v1272*int32(12))), 0, 4)))
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283+int32(8))), 0, 4)))
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 8, 4)))
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 20, 4)))
	if v1289 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	goto L235
L238:
	;
	v1292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 2, 2))))
	v1294 = v1292 & int32(32767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 796, 4))) = v1294
	v1297 = F_get_charset(m, v1294, int32(16))
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L206
	} else {
		goto L241
	}
L239:
	;
	goto L240
L240:
	;
	v1333 = v1287 + v1286&int32(1023)*int32(20)
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 32, 4))) = v1334
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 8, 4)))
	v1337 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 44, 4))) = v1337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 36, 4))) = v1336
	v1340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1340)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 56, 4))) = v1341
	if base.Ui32(v1336-v1337) <= base.Ui32(int32(-3)) {
		goto L252
	} else {
		goto L253
	}
L241:
	;
	if v1297 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1302 = v1060 + int32(800)
	base.MemoryFill(m, v1302, int32(0), int32(140))
	v1308 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1302)
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L206
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326)), 20, 4))) = v1297
	goto L240
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 4))) = int32(8921081)
	goto L246
L246:
	;
	v1314 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1308, v1060+int32(1140))
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	m.ExcPending = 0
	m.G0 = v1060
	F__ZN2ib5fatalD2Ev(m, v1308)
	mBase = m.M
	v1325 = m.ExcPending
	if v1325 != 0 {
		goto L206
	} else {
		goto L251
	}
L249:
	;
	v1318 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v1314, v1060+int32(796))
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	goto L203
L251:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L252:
	;
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 48, 4)))
	if v1271 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L253:
	;
	v1599 = v1260
	v1610 = v1271
	goto L254
L254:
	;
	v1619 = v1272 + int32(1)
	if v1619 != v1248 {
		v1260 = v1599
		v1271 = v1610
		v1272 = v1619
		goto L236
	} else {
		goto L309
	}
L255:
	;
	v1586 = int32(1)
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 36, 4)))
	v1599 = v1260 + v1588 + v1586
	v1610 = v1271 + v1586
	goto L254
L256:
	;
	if v1347 != 0 {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L258
L258:
	;
	if v1347 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L259:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477617), int32(8702712), int32(4432))
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L206
	} else {
		goto L262
	}
L260:
	;
	goto L261
L261:
	;
	if v1341 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L262:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L263:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8453057), int32(8702712), int32(4433))
	mBase = m.M
	v1361 = m.ExcPending
	if v1361 != 0 {
		goto L206
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	v1363 = F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m, int32(16), v1341)
	mBase = m.M
	v1364 = m.ExcPending
	if v1364 != 0 {
		goto L206
	} else {
		goto L267
	}
L266:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 48, 4))) = v1363
	if v1249 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1369 = int32(0)
	goto L271
L269:
	;
	goto L270
L270:
	;
	v1424 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1144, 4))) = v1424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 4))) = v1060 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 832, 4))) = v1424
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 816, 4))) = v1431
	v1433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 820, 8))) = v1433
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 804, 4))) = int32(12406)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 800, 4))) = int32(12407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 812, 4))) = v1060 + int32(1140)
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 8, 4)))
	if v1442 != 0 {
		goto L278
	} else {
		goto L279
	}
L271:
	;
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 36, 4)))
	if base.Ui32(v1395) <= base.Ui32(v1369) {
		goto L255
	} else {
		goto L273
	}
L272:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824650), int32(8702712), int32(4450))
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		goto L206
	} else {
		goto L277
	}
L273:
	;
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 4))) = v1060 + int32(800)
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 56, 4)))
	v1406 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v1401, v1369+v1397, v1397+v1395, v1060+int32(1140))
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L206
	} else {
		goto L274
	}
L274:
	;
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1144, 4)))
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 8, 4))) = v1409
	v1411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 8))) = v1411
	v1415 = v1369 + v1406
	F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m, v1060+int32(32), v1060, v1415-v1408)
	mBase = m.M
	v1418 = m.ExcPending
	if v1418 != 0 {
		goto L206
	} else {
		goto L275
	}
L275:
	;
	if v1406 != 0 {
		v1369 = v1415
		goto L271
	} else {
		goto L276
	}
L276:
	;
	goto L272
L277:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L278:
	;
	v1445 = m.T0[v1442].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1446 = m.ExcPending
	if v1446 != 0 {
		goto L206
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v1449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 4, 4)))
	v1450 = m.T0[v1449].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1451 = m.ExcPending
	if v1451 != 0 {
		goto L206
	} else {
		goto L282
	}
L281:
	;
	goto L280
L282:
	;
	v1452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 12, 4)))
	if v1452 == int32(0) {
		goto L255
	} else {
		goto L283
	}
L283:
	;
	v1457 = m.T0[v1452].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		goto L206
	} else {
		goto L284
	}
L284:
	;
	goto L255
L285:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477618), int32(8702712), int32(4468))
	mBase = m.M
	v1465 = m.ExcPending
	if v1465 != 0 {
		goto L206
	} else {
		goto L288
	}
L286:
	;
	goto L287
L287:
	;
	if v1249 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L288:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L289:
	;
	v1502 = int32(0)
	v1506 = v1336
	goto L300
L290:
	;
	goto L289
L291:
	;
	goto L292
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1144, 4))) = v1260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 4))) = v1060 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 832, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 824, 4))) = v1336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 820, 4))) = v1334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 816, 4))) = v1341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 804, 4))) = int32(12406)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 800, 4))) = int32(12407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 812, 4))) = v1060 + int32(1140)
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 8, 4)))
	if v1485 != 0 {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1488 = m.T0[v1485].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L206
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 4, 4)))
	v1493 = m.T0[v1492].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1494 = m.ExcPending
	if v1494 != 0 {
		goto L206
	} else {
		goto L297
	}
L296:
	;
	goto L295
L297:
	;
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 12, 4)))
	if v1495 == int32(0) {
		goto L255
	} else {
		goto L298
	}
L298:
	;
	v1500 = m.T0[v1495].(func(*base.Module, int32) int32)(m, v1060+int32(800))
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L206
	} else {
		goto L299
	}
L299:
	;
	goto L255
L300:
	;
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 4))) = v1060 + int32(800)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 56, 4)))
	v1537 = F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m, v1532, v1502+v1528, v1528+v1506, v1060+int32(1140))
	mBase = m.M
	v1538 = m.ExcPending
	if v1538 != 0 {
		goto L206
	} else {
		goto L302
	}
L301:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824650), int32(8702712), int32(4482))
	mBase = m.M
	v1559 = m.ExcPending
	if v1559 != 0 {
		goto L206
	} else {
		goto L308
	}
L302:
	;
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1144, 4)))
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 24, 4))) = v1540
	v1542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 1140, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 16, 8))) = v1542
	v1548 = v1502 + v1537
	F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m, v1060+int32(32), v1060+int32(16), v1548+v1260-v1539)
	mBase = m.M
	v1552 = m.ExcPending
	if v1552 != 0 {
		goto L206
	} else {
		goto L303
	}
L303:
	;
	if v1537 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 36, 4)))
	if base.Ui32(v1553) <= base.Ui32(v1548) {
		goto L255
	} else {
		goto L307
	}
L305:
	;
	goto L306
L306:
	;
	goto L301
L307:
	;
	v1502 = v1548
	v1506 = v1553
	goto L300
L308:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L309:
	;
	goto L237
L310:
	;
	F__ZN5mtr_t6commitEv(m, v1063)
	mBase = m.M
	v1649 = m.ExcPending
	if v1649 != 0 {
		goto L206
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 52, 4)))
	v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 12, 4)))
	v1723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 48, 4)))
	if v1723 != 0 {
		goto L326
	} else {
		goto L327
	}
L313:
	;
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 340, 4)))
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1650)), 8, 4)))
	v1652 = F___pthread_mutex_lock(m, v1651)
	mBase = m.M
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 340, 4)))
	v1654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1653)), 8, 4)))
	v1655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1654)), 176, 1))))
	if v1655&int32(1) != 0 {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v1658 = int32(0)
	v1660 = int32(1)
	v1662 = F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m, v1180, v1658, v1658, v1660, v1660)
	mBase = m.M
	v1663 = m.ExcPending
	if v1663 != 0 {
		goto L206
	} else {
		goto L317
	}
L315:
	;
	v1666 = v1654
	goto L316
L316:
	;
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 0, 4)))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 48, 4)))
	F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m, v1666, v1667, v957, v1668)
	mBase = m.M
	v1670 = m.ExcPending
	if v1670 != 0 {
		goto L206
	} else {
		goto L318
	}
L317:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 340, 4)))
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1664)), 8, 4)))
	v1666 = v1665
	goto L316
L318:
	;
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 340, 4)))
	v1672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 8, 4)))
	v1673 = F___pthread_mutex_unlock(m, v1672)
	mBase = m.M
	v1674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 124, 4)))
	v1677 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27570312), int32(0), 4)))))
	v1679 = base.I32_div_u_s(v1677, int32(5))
	if base.Ui32(v1674) <= base.Ui32(v1679) {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1692 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 688, 4))) = v1692
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 160, 4))) = v1692
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 4, 2))) = uint16(v1692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 0, 4))) = v1692
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 16, 4))) = v1692
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 712, 4))) = v1692
	v1709 = v1060 + int32(236)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 176, 4))) = v1709
	v1712 = v1060 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 168, 4))) = v1712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 164, 4))) = v1712
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 172, 4))) = v1709
	v1716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 6, 1))))
	v1718 = v1716 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 6, 1))) = uint8(v1718)
	goto L325
L320:
	;
	v1682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570316, 0, 1))))
	if v1682&int32(1) == int32(0) {
		goto L319
	} else {
		goto L323
	}
L321:
	;
	goto L322
L322:
	;
	v1687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1091)), 132, 4)))
	v1690 = F__ZL8fts_syncP10fts_sync_tbb(m, v1687, int32(1), int32(0))
	mBase = m.M
	v1691 = m.ExcPending
	if v1691 != 0 {
		goto L206
	} else {
		goto L324
	}
L323:
	;
	goto L322
L324:
	;
	goto L319
L325:
	;
	goto L312
L326:
	;
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1723)), 4, 4)))
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1723)), 0, 4)))
	F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m, v1724, v1725)
	mBase = m.M
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1723)), 0, 4)))
	F___wrap_free(m, v1727)
	mBase = m.M
	F___wrap_free(m, v1723)
	mBase = m.M
	goto L329
L327:
	;
	goto L328
L328:
	;
	v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 8, 4)))
	if v1730 != 0 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	goto L328
L330:
	;
	v1731 = v1730
	goto L333
L331:
	;
	goto L332
L332:
	;
	v1148 = v1148 + int32(1)
	goto L212
L333:
	;
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1731)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1722, v1731)
	mBase = m.M
	v1759 = m.ExcPending
	if v1759 != 0 {
		goto L206
	} else {
		goto L335
	}
L334:
	;
	goto L332
L335:
	;
	if v1757 != 0 {
		v1731 = v1757
		goto L333
	} else {
		goto L336
	}
L336:
	;
	goto L334
L337:
	;
	{
		m.ExcTag = uint32(v1814)
		m.ExcVals[0] = uint64(v1815)
		m.ExcPending = 1
	}
	goto L12
L338:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L339:
	;
	goto L142
L340:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 232, 8))) = v1854
	goto L342
L341:
	;
	goto L342
L342:
	;
	v1858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v1858&int32(2) != 0 {
		goto L343
	} else {
		goto L344
	}
L343:
	;
	v1861 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 84, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 2))) = uint16(v1861)
	v1863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v1863
	goto L345
L344:
	;
	goto L345
L345:
	;
	F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m, v37, v76)
	mBase = m.M
	v1866 = m.ExcPending
	if v1866 != 0 {
		goto L12
	} else {
		goto L346
	}
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1428, 4))) = int32(8953159)
	if v307 == int32(0) {
		goto L132
	} else {
		goto L347
	}
L347:
	;
	v1871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 4)))
	if v1871 == int32(0) {
		goto L132
	} else {
		goto L348
	}
L348:
	;
	v1875 = v1871
	goto L349
L349:
	;
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1875)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v307, v1875)
	mBase = m.M
	v1902 = m.ExcPending
	if v1902 != 0 {
		goto L12
	} else {
		goto L351
	}
L350:
	;
	goto L132
L351:
	;
	if v1900 != 0 {
		v1875 = v1900
		goto L349
	} else {
		goto L352
	}
L352:
	;
	goto L350
L353:
	;
	goto L139
L354:
	;
	goto L139
L355:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 8))) = int64(0)
	goto L357
L356:
	;
	goto L357
L357:
	;
	v1937 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v29+int32(168), v76, v783, v29+int32(16))
	mBase = m.M
	v1938 = m.ExcPending
	if v1938 != 0 {
		goto L12
	} else {
		goto L358
	}
L358:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 60, 4))) = int32(0)
	if v1937 != 0 {
		goto L133
	} else {
		goto L359
	}
L359:
	;
	goto L134
L360:
	;
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 4)))
	if v1945 == int32(0) {
		goto L132
	} else {
		goto L361
	}
L361:
	;
	v1949 = v1945
	goto L362
L362:
	;
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1949)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v307, v1949)
	mBase = m.M
	v1976 = m.ExcPending
	if v1976 != 0 {
		goto L12
	} else {
		goto L364
	}
L363:
	;
	goto L132
L364:
	;
	if v1974 != 0 {
		v1949 = v1974
		goto L362
	} else {
		goto L365
	}
L365:
	;
	goto L363
L366:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L367:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L368:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L369:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L370:
	;
	v2030 = int32(40)
	goto L1
}
func F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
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
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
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
	var v298 int32
	_ = v298
	var v302 int64
	_ = v302
	var v307 int32
	_ = v307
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
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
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
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v489 int64
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v700 int64
	_ = v700
	var v702 int64
	_ = v702
	var v705 int64
	_ = v705
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v798 int64
	_ = v798
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v954 int32
	_ = v954
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1177 int32
	_ = v1177
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int64
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1280 int32
	_ = v1280
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1338 int32
	_ = v1338
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1411 int32
	_ = v1411
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1433 int32
	_ = v1433
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1483 int32
	_ = v1483
	var v1489 int32
	_ = v1489
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1497 int32
	_ = v1497
	var v1498 int32
	_ = v1498
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1508 int32
	_ = v1508
	var v1510 int32
	_ = v1510
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1523 int32
	_ = v1523
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1538 int64
	_ = v1538
	var v1541 int32
	_ = v1541
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1569 int32
	_ = v1569
	var v1572 int32
	_ = v1572
	var v1602 int32
	_ = v1602
	var v1603 int64
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1627 int32
	_ = v1627
	var v1629 int32
	_ = v1629
	var v1635 int32
	_ = v1635
	v6 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(2400)
	m.G0 = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2384, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2392, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2388, 4))) = v28 + int32(2384)
	v37 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 824, 4))) = v37
	v39, v39__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v28, int32(828), v39, v39__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 800, 4))) = v37
	base.Simd_p_v128_store(m, v28, int32(804), v39, v39__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 2))) = uint16(v6)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 660, 4)))
	if v54 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 424, 4)))
	if v62 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v60 = v54 + int32(312)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v60 = v57 + int32(112)
	goto L1
L5:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 36, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4)))
	base.MemoryCopy(m, v63, v64, v62)
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L8
L8:
	;
	v68 = F__ZN6String6appendEPKcm(m, l2, int32(8927713), int32(7))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v1602 = int32(m.ExcTag)
	v1603 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v1606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))))
	if v1606 == int32(1) {
		goto L496
	} else {
		goto L497
	}
L11:
	;
	if l3 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 552, 4)))
	if v84 != 0 {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 328, 4)))
	if v72&int32(48) != int32(16) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 204, 1))))
	if v77 != int32(1) {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v82 = F__ZN6String6appendEPKcm(m, l2, int32(8927900), int32(11))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L10
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	goto L12
L19:
	;
	v87 = F__ZN6String6appendEPKcm(m, l2, int32(8926793), int32(10))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v91 = F__ZN6String6appendEPKcm(m, l2, int32(8927862), int32(6))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L10
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if l3 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 328, 1))))
	if v95&int32(2) == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v102 = F__ZN6String6appendEPKcm(m, l2, int32(8927036), int32(14))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if l4 != int32(1) {
		goto L49
	} else {
		goto L50
	}
L29:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v146 = v107
	v148 = v104 + int32(4)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v109 == int32(2) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 168, 4)))
	if v112 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 352, 4)))
	v146 = v145
	v148 = v52 + int32(356)
	goto L28
L35:
	;
	v146 = v138
	v148 = v51 + int32(172)
	goto L28
L36:
	;
	v138 = int32(8953159)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 172, 4)))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 184, 1))))
	if v117 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v116)), 0, 1))))
	if v121 == int32(0) {
		v138 = v112
		goto L35
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v125 = v51 + int32(168)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 176, 4)))
	if base.Ui32(v126) <= base.Ui32(v116) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L41
L43:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v138 = v137
	goto L35
L44:
	;
	v130 = F__ZN13Binary_string11realloc_rawEm(m, v125, v116+int32(1))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L10
	} else {
		goto L47
	}
L45:
	;
	v133 = v112
	goto L46
L46:
	;
	v135 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v116)), 0, 1))) = uint8(v135)
	goto L43
L47:
	;
	if v130 != 0 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v133 = v132
	goto L46
L49:
	;
	v210 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v146, v149)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L10
	} else {
		goto L70
	}
L50:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v153 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v159 = v156 + int32(344)
	goto L53
L52:
	;
	v159 = int32(18632616)
	goto L53
L53:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(4))), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v163 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v201 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v200, v162)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L10
	} else {
		goto L68
	}
L55:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v162 != v166 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	if v162 == int32(0) {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v171 = int32(0)
	if v162 == v171 {
		v195 = v171
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v195 == int32(0) {
		goto L49
	} else {
		goto L67
	}
L59:
	;
	goto L58
L60:
	;
	v176 = v170
	v177 = v163
	v178 = v162
	goto L61
L61:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v182 == v183 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v195 = v182 - v183
	goto L59
L63:
	;
	v185 = int32(1)
	v190 = v178 - v185
	if v190 != 0 {
		v176 = v176 + v185
		v177 = v177 + v185
		v178 = v190
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	goto L62
L66:
	;
	v195 = v171
	goto L59
L67:
	;
	goto L54
L68:
	;
	v205 = F__ZN6String6appendEPKcm(m, l2, int32(8863664), int32(1))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L10
	} else {
		goto L69
	}
L69:
	;
	goto L49
L70:
	;
	v214 = F__ZN6String6appendEPKcm(m, l2, int32(8951708), int32(3))
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L10
	} else {
		goto L71
	}
L71:
	;
	v217 = v53 & int64(286464)
	v219 = v53 & int64(229376)
	v220 = int32(0)
	v226 = base.B2i32(l3 == v220) & base.B2i32(v53&int64(16) == int64(0))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v228 + int32(312)
	v235 = l2 + int32(4)
	v239 = v28 + int32(34)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 4)))
	v249 = v220
	v251 = v240
	goto L72
L72:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	if v267 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	v249 = v1572
	v251 = v251 + int32(4)
	goto L72
L75:
	;
	if v53&int64(302848) != int64(0) {
		goto L445
	} else {
		goto L446
	}
L76:
	;
	v1420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v1420 != int32(1) {
		goto L75
	} else {
		goto L439
	}
L77:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 96, 4)))
	if v1280&int32(134217728) != 0 {
		goto L385
	} else {
		goto L386
	}
L78:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 89, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v268) {
		v1572 = v249
		goto L74
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	if v507 != 0 {
		goto L156
	} else {
		goto L157
	}
L81:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 96, 4)))
	if v249&int32(1) != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v276 = F__ZN6String6appendEPKcm(m, l2, int32(8950477), int32(2))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L10
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v280 = F__ZN6String6appendEPKcm(m, l2, int32(8930977), int32(2))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L10
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 24, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(28))), 0, 4)))
	v286 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v282, v285)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L10
	} else {
		goto L87
	}
L87:
	;
	v288 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 1))) = uint8(v288)
	v293 = F__ZN6String6appendEPKcm(m, l2, v28+int32(12), int32(1))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L10
	} else {
		goto L88
	}
L88:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 236, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L10
	} else {
		goto L89
	}
L89:
	;
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	if v302&int64(4096) == int64(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int32, int32) int32)(m, v313, l0, v297)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L10
	} else {
		goto L97
	}
L91:
	;
	v307 = int32(18769632)
	goto L93
L92:
	;
	v307 = int32(18769656)
	goto L93
L93:
	;
	if v302&int64(512) == int64(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v313 = v307
	goto L96
L95:
	;
	v313 = int32(18769644)
	goto L96
L96:
	;
	goto L90
L97:
	;
	if v316 != v297 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	v321 = m.T0[v320].(func(*base.Module, int32) int32)(m, v297)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L10
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))))
	if v338 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 8, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v327 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v323, v324, v326)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L10
	} else {
		goto L102
	}
L102:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v333 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, int32(8863664), int32(1), v332)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L10
	} else {
		goto L103
	}
L103:
	;
	goto L100
L104:
	;
	v341 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))) = uint8(v341)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 828, 4)))
	F_my_free(m, v343)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L10
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 832, 8))) = int64(3289944949502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 824, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 828, 4))) = v28 + int32(1616)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 320, 4)))
	m.T0[v355].(func(*base.Module, int32, int32))(m, v267, v28+int32(824))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L10
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 828, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 832, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v362 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v358, v359, v361)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L10
	} else {
		goto L109
	}
L109:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 464, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L10
	} else {
		goto L111
	}
L110:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 124, 4)))
	if v410 == int32(0) {
		goto L77
	} else {
		goto L123
	}
L111:
	;
	if v366&base.B2i32(v53&int64(196608) == int64(0)) == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 444, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L10
	} else {
		goto L113
	}
L113:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 300, 4)))
	if v375 == v377 {
		goto L110
	} else {
		goto L114
	}
L114:
	;
	v381 = F__ZN6String6appendEPKcm(m, l2, int32(8927001), int32(15))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L10
	} else {
		goto L115
	}
L115:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 444, 4)))
	v385 = m.T0[v384].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L10
	} else {
		goto L116
	}
L116:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 16, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 20, 4)))
	v389 = F__ZN6String6appendEPKcm(m, l2, v387, v388)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L10
	} else {
		goto L117
	}
L117:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 444, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L10
	} else {
		goto L118
	}
L118:
	;
	if v393 == int32(18521900) {
		goto L110
	} else {
		goto L119
	}
L119:
	;
	v399 = F__ZN6String6appendEPKcm(m, l2, int32(8927692), int32(9))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L10
	} else {
		goto L120
	}
L120:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 444, 4)))
	v403 = m.T0[v402].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L10
	} else {
		goto L121
	}
L121:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 24, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 28, 4)))
	v407 = F__ZN6String6appendEPKcm(m, l2, v405, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L10
	} else {
		goto L122
	}
L122:
	;
	goto L110
L123:
	;
	v413 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v413
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 8))) = int64(3289944948736)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 2))) = uint16(v413)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(18486656)
	goto L124
L124:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v422, v28+int32(12), int32(41625), int32(0))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v488 = int32(m.ExcTag)
	v489 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v492 == int32(1) {
		goto L148
	} else {
		goto L149
	}
L127:
	;
	v431 = F__ZN6String6appendEPKcm(m, l2, int32(8897779), int32(22))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v433 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v470 = F__ZN6String6appendEPKcm(m, l2, int32(8897159), int32(1))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L126
	} else {
		goto L142
	}
L130:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v438 = v437 + v433
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v439) <= base.Ui32(v438) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v441) <= base.Ui32(int32(4095)) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v438)), 0, 1))) = uint8(v456)
	if v433 != 0 {
		goto L139
	} else {
		goto L140
	}
L134:
	;
	v447 = v441<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v447
	v449 = v447
	goto L136
L135:
	;
	v449 = v441
	goto L136
L136:
	;
	v451 = F__ZN13Binary_string11realloc_rawEm(m, v235, v438+v449)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L126
	} else {
		goto L137
	}
L137:
	;
	if v451 != 0 {
		goto L129
	} else {
		goto L138
	}
L138:
	;
	goto L133
L139:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v458+v459, v436, v433)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v462 + v433
	goto L129
L142:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 124, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	if v473 == int32(1) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v478 = F__ZN6String6appendEPKcm(m, l2, int32(8791603), int32(7))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L126
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v482 = F__ZN6String6appendEPKcm(m, l2, int32(8762799), int32(8))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L126
	} else {
		goto L147
	}
L146:
	;
	goto L76
L147:
	;
	goto L76
L148:
	;
	v495 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v495)
	goto L151
L149:
	;
	goto L150
L150:
	;
	{
		m.ExcTag = uint32(v488)
		m.ExcVals[0] = uint64(v489)
		m.ExcPending = 1
	}
	goto L10
L151:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	goto L150
L153:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L10
	} else {
		goto L155
	}
L154:
	;
	goto L152
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L156:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 252, 4)))
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 806, 2))))
	v510 = int32(2)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v509<<(uint(v510)%32))), 0, 4)))
	v514 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 804, 2))))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v514<<(uint(v510)%32))), 0, 4)))
	v521 = F__ZN6String6appendEPKcm(m, l2, int32(8927231), int32(15))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L10
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 684, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 260, 4)))
	v565 = v553
	v569 = int32(0)
	goto L166
L159:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 812, 4)))
	v525 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v523, v524)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L10
	} else {
		goto L160
	}
L160:
	;
	v529 = F__ZN6String6appendEPKcm(m, l2, int32(8897846), int32(2))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L10
	} else {
		goto L161
	}
L161:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 24, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 28, 4)))
	v533 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v531, v532)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L10
	} else {
		goto L162
	}
L162:
	;
	v537 = F__ZN6String6appendEPKcm(m, l2, int32(8930938), int32(2))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L10
	} else {
		goto L163
	}
L163:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 24, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 28, 4)))
	v541 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v539, v540)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L10
	} else {
		goto L164
	}
L164:
	;
	v545 = F__ZN6String6appendEPKcm(m, l2, int32(8897159), int32(1))
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L10
	} else {
		goto L165
	}
L165:
	;
	goto L158
L166:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 648, 4)))
	if base.Ui32(v582) <= base.Ui32(v569) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 776, 4)))
	if v585 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L169:
	;
	goto L170
L170:
	;
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 2, 1))))
	if v959&int32(8) != 0 {
		goto L285
	} else {
		goto L286
	}
L171:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 408, 4)))
	v635 = m.T0[v634].(func(*base.Module, int32) int32)(m, v632)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L10
	} else {
		goto L181
	}
L172:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 4)))
	v589 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 780, 2))))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+v589<<(uint(int32(2))%32))), 0, 4)))
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 89, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v594) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 782, 2))))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+v597<<(uint(int32(2))%32))), 0, 4)))
	v604 = F__ZN6String6appendEPKcm(m, l2, int32(8927231), int32(15))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L10
	} else {
		goto L174
	}
L174:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 784, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 788, 4)))
	v608 = F__ZN6String6appendEPKcm(m, l2, v606, v607)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L10
	} else {
		goto L175
	}
L175:
	;
	v612 = F__ZN6String6appendEPKcm(m, l2, int32(8897846), int32(2))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L10
	} else {
		goto L176
	}
L176:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 24, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 28, 4)))
	v616 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v614, v615)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L10
	} else {
		goto L177
	}
L177:
	;
	v620 = F__ZN6String6appendEPKcm(m, l2, int32(8930938), int32(2))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L10
	} else {
		goto L178
	}
L178:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 24, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 28, 4)))
	v624 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v622, v623)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L10
	} else {
		goto L179
	}
L179:
	;
	v628 = F__ZN6String6appendEPKcm(m, l2, int32(8897159), int32(1))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L10
	} else {
		goto L180
	}
L180:
	;
	goto L171
L181:
	;
	if v635 != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v637 = F_strlen(m, v635)
	mBase = m.M
	v638 = F__ZN6String6appendEPKcm(m, l2, v635, v637)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L10
	} else {
		goto L185
	}
L183:
	;
	goto L184
L184:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 628, 4)))
	if v646 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 436, 4)))
	m.T0[v642].(func(*base.Module, int32, int32))(m, v640, v635)
	mBase = m.M
	v644 = m.ExcPending
	if v644 != 0 {
		goto L10
	} else {
		goto L186
	}
L186:
	;
	goto L184
L187:
	;
	v868 = F__ZN6String6appendEPKcm(m, l2, int32(8897158), int32(2))
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L10
	} else {
		goto L246
	}
L188:
	;
	v649 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v649
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(18486656)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 2))) = uint16(v649)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 8))) = int64(3289944948736)
	v658 = v28 + int32(34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v658
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 632, 4)))
	if base.Ui32(v646) <= base.Ui32(v660) {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	v668 = v660
	v673 = v660 << (uint(int32(2)) % 32)
	goto L190
L190:
	;
	goto L193
L191:
	;
	v827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v827 != int32(1) {
		goto L187
	} else {
		goto L240
	}
L192:
	;
	v824 = v668 + int32(1)
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 628, 4)))
	if base.Ui32(v824) < base.Ui32(v825) {
		v668 = v824
		v673 = v673 + int32(4)
		goto L190
	} else {
		goto L239
	}
L193:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 820, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 136, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691+v673)), 0, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 20, 4)))
	if v694 != 0 {
		goto L197
	} else {
		goto L198
	}
L194:
	;
	goto L192
L195:
	;
	v797 = int32(m.ExcTag)
	v798 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v801 == int32(1) {
		goto L231
	} else {
		goto L232
	}
L196:
	;
	v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v719 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L197:
	;
	v695 = v689
	goto L199
L198:
	;
	v695 = int32(0)
	goto L199
L199:
	;
	if v695 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	if v694 != v689 {
		goto L196
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v700 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 816, 8)))
	v702 = int64(32)
	v705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 16, 8)))
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 4, 4)))
	v714 = m.T0[v713].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v700), base.I32_wrap_i64(int64(base.Ui64(v700)>>(uint(v702)%64))), base.I32_wrap_i64(v705), base.I32_wrap_i64(int64(base.Ui64(v705)>>(uint(v702)%64))), int32(0))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L195
	} else {
		goto L204
	}
L203:
	;
	goto L192
L204:
	;
	if v714 == int32(0) {
		goto L192
	} else {
		goto L205
	}
L205:
	;
	goto L196
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = int32(766)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v658
	goto L208
L207:
	;
	goto L208
L208:
	;
	v725 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(18486656)
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 12, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v729, v28+int32(12), int32(41625), v725)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L195
	} else {
		goto L209
	}
L209:
	;
	v738 = F__ZN6String6appendEPKcm(m, l2, int32(8930975), int32(4))
	mBase = m.M
	v739 = m.ExcPending
	if v739 != 0 {
		goto L195
	} else {
		goto L210
	}
L210:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 16, 4)))
	if v740 != 0 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v743 = F__ZN6String6appendEPKcm(m, l2, int32(8926919), int32(11))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L195
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	v751 = F__ZN6String6appendEPKcm(m, l2, int32(8897815), int32(8))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L195
	} else {
		goto L216
	}
L214:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 16, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 20, 4)))
	v747 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v745, v746)
	mBase = m.M
	v748 = m.ExcPending
	if v748 != 0 {
		goto L195
	} else {
		goto L215
	}
L215:
	;
	goto L213
L216:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v753 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v790 = F__ZN6String6appendEPKcm(m, l2, int32(8897159), int32(1))
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L195
	} else {
		goto L230
	}
L218:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v758 = v757 + v753
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v759) <= base.Ui32(v758) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v761) <= base.Ui32(int32(4095)) {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v776 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+v758)), 0, 1))) = uint8(v776)
	if v753 != 0 {
		goto L227
	} else {
		goto L228
	}
L222:
	;
	v767 = v761<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v767
	v769 = v767
	goto L224
L223:
	;
	v769 = v761
	goto L224
L224:
	;
	v771 = F__ZN13Binary_string11realloc_rawEm(m, v235, v758+v769)
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L195
	} else {
		goto L225
	}
L225:
	;
	if v771 != 0 {
		goto L217
	} else {
		goto L226
	}
L226:
	;
	goto L221
L227:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v778+v779, v756, v753)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v782 + v753
	goto L217
L230:
	;
	goto L194
L231:
	;
	v804 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v804)
	goto L234
L232:
	;
	goto L233
L233:
	;
	{
		m.ExcTag = uint32(v797)
		m.ExcVals[0] = uint64(v798)
		m.ExcPending = 1
	}
	goto L10
L234:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v806)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L233
L236:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L10
	} else {
		goto L238
	}
L237:
	;
	goto L235
L238:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L239:
	;
	goto L191
L240:
	;
	v830 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v830)
	goto L241
L241:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v832)
	mBase = m.M
	v834 = m.ExcPending
	if v834 != 0 {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	goto L187
L243:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L10
	} else {
		goto L245
	}
L244:
	;
	goto L242
L245:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L246:
	;
	if v217 == int64(0) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v873 = int32(0)
	F__ZL17add_table_optionsP3THDP5TABLEP22Table_specification_stbbP6String(m, l0, v51, l3, base.B2i32(v872 != v873), v873, l2)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L10
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v878)), 776, 4)))
	if v879 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	goto L249
L251:
	;
	v882 = F__ZN6String6appendEPKcm(m, l2, int32(8768163), int32(23))
	mBase = m.M
	v883 = m.ExcPending
	if v883 != 0 {
		goto L10
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	v884 = int32(0)
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 660, 4)))
	if v885 == v884 {
		v923 = v884
		goto L255
	} else {
		goto L256
	}
L254:
	;
	goto L253
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 336, 4))) = v227
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))))
	if v927 == int32(1) {
		goto L269
	} else {
		goto L270
	}
L256:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 727, 1))))
	if v889 != 0 {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v895 = int32(1)
	goto L259
L258:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 432, 4)))
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891+int32(36))), 0, 4)))
	v895 = v894
	goto L259
L259:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 136, 4)))
	v897 = m.T0[v896].(func(*base.Module) int32)(m)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L10
	} else {
		goto L260
	}
L260:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 660, 4)))
	if v897&int32(8) != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 382, 1))))
	if v902 != 0 {
		v923 = v884
		goto L255
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v907 = int32(0)
	v909 = F__Z25generate_partition_syntaxP3THDP14partition_infoPjbP14HA_CREATE_INFOP10Alter_info(m, l0, v899, v28+int32(12), base.B2i32(v217 == int64(0)), v907, v907)
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L10
	} else {
		goto L265
	}
L264:
	;
	goto L263
L265:
	;
	if v909 == int32(0) {
		v923 = v884
		goto L255
	} else {
		goto L266
	}
L266:
	;
	v913 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2399, 1))) = uint8(v913)
	v918 = F__ZN6String6appendEPKcm(m, l2, v28+int32(2399), int32(1))
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L10
	} else {
		goto L267
	}
L267:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v921 = F__ZN6String6appendEPKcm(m, l2, v909, v920)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L10
	} else {
		goto L268
	}
L268:
	;
	v923 = v921
	goto L255
L269:
	;
	v930 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))) = uint8(v930)
	goto L272
L270:
	;
	goto L271
L271:
	;
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))))
	if v941 == int32(1) {
		goto L277
	} else {
		goto L278
	}
L272:
	;
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4)))
	F_my_free(m, v932)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L274
	} else {
		goto L275
	}
L273:
	;
	goto L271
L274:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L10
	} else {
		goto L276
	}
L275:
	;
	goto L273
L276:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L277:
	;
	v944 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))) = uint8(v944)
	goto L280
L278:
	;
	goto L279
L279:
	;
	m.G0 = v28 + int32(2400)
	return v923
L280:
	;
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 828, 4)))
	F_my_free(m, v946)
	mBase = m.M
	v948 = m.ExcPending
	if v948 != 0 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	goto L279
L282:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L10
	} else {
		goto L284
	}
L283:
	;
	goto L281
L284:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L285:
	;
	v565 = v565 + int32(120)
	v569 = v569 + int32(1)
	goto L166
L286:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 72, 4)))
	v965 = F__ZN6String6appendEPKcm(m, l2, int32(8930975), int32(4))
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L10
	} else {
		goto L287
	}
L287:
	;
	if v569 != v551 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	v1038 = F__ZN6String6appendEPKcm(m, l2, int32(8897846), int32(2))
	mBase = m.M
	v1039 = m.ExcPending
	if v1039 != 0 {
		goto L10
	} else {
		goto L315
	}
L289:
	;
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 1))))
	if v1004&int32(1) != 0 {
		goto L302
	} else {
		goto L303
	}
L290:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 56, 4)))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16839392, 0, 4)))
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 1))))
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 0, 1))))
	if v974 == int32(0) {
		v997 = v973
		v998 = v974
		goto L292
	} else {
		goto L293
	}
L291:
	;
	if v998-v997 != 0 {
		goto L289
	} else {
		goto L299
	}
L292:
	;
	goto L291
L293:
	;
	if v973 != v974 {
		v997 = v973
		v998 = v974
		goto L292
	} else {
		goto L294
	}
L294:
	;
	v978 = int32(1)
	v982 = v968 + v978
	v983 = v970 + v978
	goto L295
L295:
	;
	v986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983)), 0, 1))))
	v987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 1))))
	if v987 == int32(0) {
		v997 = v986
		v998 = v987
		goto L292
	} else {
		goto L297
	}
L296:
	;
	v997 = v986
	v998 = v987
	goto L292
L297:
	;
	v990 = int32(1)
	if v986 == v987 {
		v982 = v982 + v990
		v983 = v983 + v990
		goto L295
	} else {
		goto L298
	}
L298:
	;
	goto L296
L299:
	;
	v1002 = F__ZN6String6appendEPKcm(m, l2, int32(8719354), int32(11))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L10
	} else {
		goto L300
	}
L300:
	;
	goto L288
L301:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 56, 4)))
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+int32(60))), 0, 4)))
	v1034 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v1030, v1033)
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		goto L10
	} else {
		goto L314
	}
L302:
	;
	v1009 = F__ZN6String6appendEPKcm(m, l2, int32(8926843), int32(11))
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L10
	} else {
		goto L305
	}
L303:
	;
	goto L304
L304:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 64, 4)))
	switch v1011 - int32(2) {
	case 0:
		goto L308
	default:
		goto L306
	case 2:
		goto L309
	case 5:
		goto L307
	}
L305:
	;
	goto L301
L306:
	;
	v1028 = F__ZN6String6appendEPKcm(m, l2, int32(8926850), int32(4))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L10
	} else {
		goto L313
	}
L307:
	;
	v1024 = F__ZN6String6appendEPKcm(m, l2, int32(8926818), int32(11))
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L10
	} else {
		goto L312
	}
L308:
	;
	v1020 = F__ZN6String6appendEPKcm(m, l2, int32(8926830), int32(12))
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L10
	} else {
		goto L311
	}
L309:
	;
	v1016 = F__ZN6String6appendEPKcm(m, l2, int32(8926804), int32(13))
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L10
	} else {
		goto L310
	}
L310:
	;
	goto L301
L311:
	;
	goto L301
L312:
	;
	goto L301
L313:
	;
	goto L301
L314:
	;
	goto L288
L315:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 16, 4)))
	v1043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 33, 1))))
	if v1043 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1044 = v1040 - int32(2)
	goto L318
L317:
	;
	v1044 = v1040
	goto L318
L318:
	;
	v1052 = v962
	v1055 = int32(0)
	goto L320
L319:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	if v1196&int32(32768) == int32(0) {
		v1212 = v1196
		goto L361
	} else {
		goto L362
	}
L320:
	;
	if base.Ui32(v1044) <= base.Ui32(v1055) {
		goto L323
	} else {
		goto L324
	}
L321:
	;
	v1194 = F__ZN6String6appendEPKcm(m, l2, int32(8765732), int32(11))
	mBase = m.M
	v1195 = m.ExcPending
	if v1195 != 0 {
		goto L10
	} else {
		goto L360
	}
L322:
	;
	goto L321
L323:
	;
	v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 33, 1))))
	if v1072 != 0 {
		goto L326
	} else {
		goto L327
	}
L324:
	;
	goto L325
L325:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4)))
	v1109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 89, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v1109) {
		goto L338
	} else {
		goto L339
	}
L326:
	;
	v1073 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 1))) = uint8(v1073)
	v1078 = F__ZN6String6appendEPKcm(m, l2, v28+int32(12), int32(1))
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L10
	} else {
		goto L329
	}
L327:
	;
	goto L328
L328:
	;
	v1088 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 1))) = uint8(v1088)
	v1093 = F__ZN6String6appendEPKcm(m, l2, v28+int32(12), int32(1))
	mBase = m.M
	v1094 = m.ExcPending
	if v1094 != 0 {
		goto L10
	} else {
		goto L332
	}
L329:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 808, 4)))
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(812))), 0, 4)))
	v1082 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v1080, v1081)
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L10
	} else {
		goto L330
	}
L330:
	;
	v1086 = F__ZN6String6appendEPKcm(m, l2, int32(8734087), int32(17))
	mBase = m.M
	v1087 = m.ExcPending
	if v1087 != 0 {
		goto L10
	} else {
		goto L331
	}
L331:
	;
	goto L328
L332:
	;
	if v53&int64(474880) != int64(0) {
		goto L285
	} else {
		goto L333
	}
L333:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 64, 4)))
	if v1097 == int32(1) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1102 = F__ZN6String6appendEPKcm(m, l2, int32(8783854), int32(12))
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L10
	} else {
		goto L337
	}
L335:
	;
	v1105 = v1097
	goto L336
L336:
	;
	switch v1105 - int32(3) {
	case 0, 2:
		goto L322
	default:
		goto L319
	}
L337:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 64, 4)))
	v1105 = v1104
	goto L336
L338:
	;
	v1052 = v1052 + int32(28)
	v1055 = v1055 + int32(1)
	goto L320
L339:
	;
	if v1055 != 0 {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 0, 4)))
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 468, 4)))
	v1171 = m.T0[v1170].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1167, v569, v1055, int32(0))
	mBase = m.M
	v1172 = m.ExcPending
	if v1172 != 0 {
		goto L10
	} else {
		goto L356
	}
L341:
	;
	v1112 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 1))) = uint8(v1112)
	v1117 = F__ZN6String6appendEPKcm(m, l2, v28+int32(12), int32(1))
	mBase = m.M
	v1118 = m.ExcPending
	if v1118 != 0 {
		goto L10
	} else {
		goto L344
	}
L342:
	;
	v1122 = v1108
	goto L343
L343:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 24, 4)))
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122+int32(28))), 0, 4)))
	v1127 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v1123, v1126)
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L10
	} else {
		goto L346
	}
L344:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4)))
	if v1119 == int32(0) {
		goto L340
	} else {
		goto L345
	}
L345:
	;
	v1122 = v1119
	goto L343
L346:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4)))
	if v1129 == int32(0) {
		goto L340
	} else {
		goto L347
	}
L347:
	;
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 12, 4)))
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 116, 4)))
	v1134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 22, 2))))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1134<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 4)))
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1141)), 228, 4)))
	v1143 = m.T0[v1142].(func(*base.Module, int32) int32)(m, v1140)
	mBase = m.M
	v1144 = m.ExcPending
	if v1144 != 0 {
		goto L10
	} else {
		goto L348
	}
L348:
	;
	if v1143 == v1132 {
		goto L340
	} else {
		goto L349
	}
L349:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 64, 4)))
	if int32(1)<<(uint(v1146)%32)&int32(148) != 0 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1154 = base.B2i32(base.Ui32(v1146) <= base.Ui32(int32(7)))
	goto L352
L351:
	;
	v1154 = int32(0)
	goto L352
L352:
	;
	if v1154 != 0 {
		goto L340
	} else {
		goto L353
	}
L353:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 12, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 4)))
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 0, 4)))
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 444, 4)))
	v1159 = m.T0[v1158].(func(*base.Module, int32) int32)(m, v1156)
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L10
	} else {
		goto L354
	}
L354:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 88, 4)))
	v1162 = base.I32_div_u_s(v1155, v1161)
	F__ZN6String20append_parenthesizedEli(m, l2, v1162)
	mBase = m.M
	v1164 = m.ExcPending
	if v1164 != 0 {
		goto L10
	} else {
		goto L355
	}
L355:
	;
	goto L340
L356:
	;
	if v1171&int32(4) == int32(0) {
		goto L338
	} else {
		goto L357
	}
L357:
	;
	v1177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 24, 1))))
	if v1177&int32(128) == int32(0) {
		goto L338
	} else {
		goto L358
	}
L358:
	;
	v1184 = F__ZN6String6appendEPKcm(m, l2, int32(8795444), int32(5))
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L10
	} else {
		goto L359
	}
L359:
	;
	goto L338
L360:
	;
	goto L319
L361:
	;
	if v1212&int32(4096) != 0 {
		goto L366
	} else {
		goto L367
	}
L362:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 564, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 28, 4)))
	if v1201 == v1202 {
		v1212 = v1196
		goto L361
	} else {
		goto L363
	}
L363:
	;
	v1206 = F__ZN6String6appendEPKcm(m, l2, int32(8802541), int32(16))
	mBase = m.M
	v1207 = m.ExcPending
	if v1207 != 0 {
		goto L10
	} else {
		goto L364
	}
L364:
	;
	v1208 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 28, 4))))
	v1209 = F__ZN13Binary_string16append_ulonglongEy(m, v235, v1208)
	mBase = m.M
	v1210 = m.ExcPending
	if v1210 != 0 {
		goto L10
	} else {
		goto L365
	}
L365:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4)))
	v1212 = v1211
	goto L361
L366:
	;
	v1217 = F__ZN6String6appendEPKcm(m, l2, int32(8926934), int32(9))
	mBase = m.M
	v1218 = m.ExcPending
	if v1218 != 0 {
		goto L10
	} else {
		goto L369
	}
L367:
	;
	goto L368
L368:
	;
	v1224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 34, 1))))
	if v1224 == int32(1) {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	v1219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 100, 4)))
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 104, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l2, v1219, v1220, int32(0))
	mBase = m.M
	v1223 = m.ExcPending
	if v1223 != 0 {
		goto L10
	} else {
		goto L370
	}
L370:
	;
	goto L368
L371:
	;
	v1229 = F__ZN6String6appendEPKcm(m, l2, int32(8792199), int32(8))
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L10
	} else {
		goto L374
	}
L372:
	;
	goto L373
L373:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 68, 4)))
	if v1231 != 0 {
		goto L375
	} else {
		goto L376
	}
L374:
	;
	goto L373
L375:
	;
	v1234 = F__ZN6String6appendEPKcm(m, l2, int32(8927269), int32(13))
	mBase = m.M
	v1235 = m.ExcPending
	if v1235 != 0 {
		goto L10
	} else {
		goto L378
	}
L376:
	;
	goto L377
L377:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 108, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 64, 4)))
	if v1243 != int32(7) {
		goto L380
	} else {
		goto L381
	}
L378:
	;
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 4)))
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231+int32(4))), 0, 4)))
	v1240 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l2, v1236, v1239)
	mBase = m.M
	v1241 = m.ExcPending
	if v1241 != 0 {
		goto L10
	} else {
		goto L379
	}
L379:
	;
	goto L377
L380:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 96, 4)))
	v1248 = v1246
	goto L382
L381:
	;
	v1248 = int32(18634272)
	goto L382
L382:
	;
	F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option(m, l0, l2, v1242, v226, v1248)
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L10
	} else {
		goto L383
	}
L383:
	;
	goto L285
L384:
	;
	v1309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))))
	if v1309 == int32(1) {
		goto L400
	} else {
		goto L401
	}
L385:
	;
	v1285 = F__ZN6String6appendEPKcm(m, l2, int32(8725108), int32(30))
	mBase = m.M
	v1286 = m.ExcPending
	if v1286 != 0 {
		goto L10
	} else {
		goto L388
	}
L386:
	;
	goto L387
L387:
	;
	if v1280&int32(268435456) != 0 {
		goto L389
	} else {
		goto L390
	}
L388:
	;
	goto L384
L389:
	;
	v1291 = F__ZN6String6appendEPKcm(m, l2, int32(8786659), int32(28))
	mBase = m.M
	v1292 = m.ExcPending
	if v1292 != 0 {
		goto L10
	} else {
		goto L392
	}
L390:
	;
	goto L391
L391:
	;
	if v271&int32(1) != 0 {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	goto L384
L393:
	;
	v1297 = F__ZN6String6appendEPKcm(m, l2, int32(8759810), int32(9))
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L10
	} else {
		goto L396
	}
L394:
	;
	goto L395
L395:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 240, 4)))
	v1301 = m.T0[v1300].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v1302 = m.ExcPending
	if v1302 != 0 {
		goto L10
	} else {
		goto L397
	}
L396:
	;
	goto L384
L397:
	;
	if v1301 != int32(7) {
		goto L384
	} else {
		goto L398
	}
L398:
	;
	v1307 = F__ZN6String6appendEPKcm(m, l2, int32(8761103), int32(5))
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L10
	} else {
		goto L399
	}
L399:
	;
	goto L384
L400:
	;
	v1312 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))) = uint8(v1312)
	v1314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4)))
	F_my_free(m, v1314)
	mBase = m.M
	v1316 = m.ExcPending
	if v1316 != 0 {
		goto L10
	} else {
		goto L403
	}
L401:
	;
	goto L402
L402:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 808, 8))) = int64(3289944949502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 800, 4))) = int32(18486656)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4))) = v28 + int32(848)
	v1327 = F__ZL23get_field_default_valueP3THDP5FieldP6Stringb(m, v267, v28+int32(800), int32(1))
	mBase = m.M
	v1328 = m.ExcPending
	if v1328 != 0 {
		goto L10
	} else {
		goto L404
	}
L403:
	;
	goto L402
L404:
	;
	if v1327 != 0 {
		goto L405
	} else {
		goto L406
	}
L405:
	;
	v1331 = F__ZN6String6appendEPKcm(m, l2, int32(8926944), int32(9))
	mBase = m.M
	v1332 = m.ExcPending
	if v1332 != 0 {
		goto L10
	} else {
		goto L408
	}
L406:
	;
	goto L407
L407:
	;
	v1338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 99, 1))))
	if v1338&int32(32) != 0 {
		goto L410
	} else {
		goto L411
	}
L408:
	;
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4)))
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 808, 4)))
	v1336 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l2, v1333, v1334, int32(18486656))
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L10
	} else {
		goto L409
	}
L409:
	;
	goto L407
L410:
	;
	v1343 = F__ZN6String6appendEPKcm(m, l2, int32(8768113), int32(26))
	mBase = m.M
	v1344 = m.ExcPending
	if v1344 != 0 {
		goto L10
	} else {
		goto L413
	}
L411:
	;
	goto L412
L412:
	;
	if v219 != int64(0) {
		goto L75
	} else {
		goto L414
	}
L413:
	;
	goto L412
L414:
	;
	v1347 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 808, 4))) = v1347
	v1349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 97, 1))))
	if v1349&int32(32) == v1347 {
		goto L75
	} else {
		goto L415
	}
L415:
	;
	v1358 = F__ZN6String6appendEPKcm(m, v28+int32(800), int32(8927721), int32(10))
	mBase = m.M
	v1359 = m.ExcPending
	if v1359 != 0 {
		goto L10
	} else {
		goto L416
	}
L416:
	;
	v1364 = F__ZN6String6appendEPKcm(m, v28+int32(800), int32(8539477), int32(17))
	mBase = m.M
	v1365 = m.ExcPending
	if v1365 != 0 {
		goto L10
	} else {
		goto L417
	}
L417:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 304, 4)))
	v1368 = m.T0[v1367].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v1369 = m.ExcPending
	if v1369 != 0 {
		goto L10
	} else {
		goto L419
	}
L418:
	;
	v1386 = F__ZN6String6appendEPKcm(m, l2, int32(8931046), int32(1))
	mBase = m.M
	v1387 = m.ExcPending
	if v1387 != 0 {
		goto L10
	} else {
		goto L426
	}
L419:
	;
	if v1368 != 0 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1372)), 304, 4)))
	v1374 = m.T0[v1373].(func(*base.Module, int32) int32)(m, v267)
	mBase = m.M
	v1375 = m.ExcPending
	if v1375 != 0 {
		goto L10
	} else {
		goto L423
	}
L421:
	;
	goto L422
L422:
	;
	v1382 = F__ZN6String6appendEPKcm(m, v28+int32(800), int32(8896016), int32(2))
	mBase = m.M
	v1383 = m.ExcPending
	if v1383 != 0 {
		goto L10
	} else {
		goto L425
	}
L423:
	;
	F__ZN6String20append_parenthesizedEli(m, v28+int32(800), v1374)
	mBase = m.M
	v1377 = m.ExcPending
	if v1377 != 0 {
		goto L10
	} else {
		goto L424
	}
L424:
	;
	goto L418
L425:
	;
	goto L418
L426:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 808, 4)))
	if v1388 == int32(0) {
		goto L75
	} else {
		goto L427
	}
L427:
	;
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4)))
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1393 = v1392 + v1388
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v1394) <= base.Ui32(v1393) {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v1396) <= base.Ui32(int32(4095)) {
		goto L431
	} else {
		goto L432
	}
L429:
	;
	goto L430
L430:
	;
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1411 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1409+v1393)), 0, 1))) = uint8(v1411)
	if v1388 != 0 {
		goto L436
	} else {
		goto L437
	}
L431:
	;
	v1402 = v1396<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v1402
	v1404 = v1402
	goto L433
L432:
	;
	v1404 = v1396
	goto L433
L433:
	;
	v1406 = F__ZN13Binary_string11realloc_rawEm(m, v235, v1393+v1404)
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L10
	} else {
		goto L434
	}
L434:
	;
	if v1406 != 0 {
		goto L75
	} else {
		goto L435
	}
L435:
	;
	goto L430
L436:
	;
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v1413+v1414, v1391, v1388)
	goto L438
L437:
	;
	goto L438
L438:
	;
	v1417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v1417 + v1388
	goto L75
L439:
	;
	v1423 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v1423)
	goto L440
L440:
	;
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v1425)
	mBase = m.M
	v1427 = m.ExcPending
	if v1427 != 0 {
		goto L442
	} else {
		goto L443
	}
L441:
	;
	goto L75
L442:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v1433 = m.ExcPending
	if v1433 != 0 {
		goto L10
	} else {
		goto L444
	}
L443:
	;
	goto L441
L444:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L445:
	;
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 36, 4)))
	if v1460 != 0 {
		goto L457
	} else {
		goto L458
	}
L446:
	;
	v1440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 88, 1))))
	if v1440 == int32(15) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v1445 = F__ZN6String6appendEPKcm(m, l2, int32(8727787), int32(15))
	mBase = m.M
	v1446 = m.ExcPending
	if v1446 != 0 {
		goto L10
	} else {
		goto L450
	}
L448:
	;
	goto L449
L449:
	;
	if v219 != int64(0) {
		goto L445
	} else {
		goto L451
	}
L450:
	;
	goto L449
L451:
	;
	v1449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 89, 1))))
	if v1449 == int32(1) {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	v1454 = F__ZN6String6appendEPKcm(m, l2, int32(8780421), int32(10))
	mBase = m.M
	v1455 = m.ExcPending
	if v1455 != 0 {
		goto L10
	} else {
		goto L455
	}
L453:
	;
	goto L454
L454:
	;
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 40, 4)))
	v1457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
	F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option(m, l0, l2, v1456, v226, v1457)
	mBase = m.M
	v1459 = m.ExcPending
	if v1459 != 0 {
		goto L10
	} else {
		goto L456
	}
L455:
	;
	goto L454
L456:
	;
	goto L445
L457:
	;
	v1463 = F__ZN6String6appendEPKcm(m, l2, int32(8926934), int32(9))
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L10
	} else {
		goto L460
	}
L458:
	;
	goto L459
L459:
	;
	v1470 = int32(1)
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 128, 4)))
	if v1471 == int32(0) {
		v1572 = v1470
		goto L74
	} else {
		goto L462
	}
L460:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 32, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 36, 4)))
	F__Z16append_unescapedP6StringPKcmb(m, l2, v1465, v1466, int32(0))
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L10
	} else {
		goto L461
	}
L461:
	;
	goto L459
L462:
	;
	v1474 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v1474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 8))) = int64(3289944948736)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 2))) = uint16(v1474)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(18486656)
	goto L463
L463:
	;
	v1483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 12, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v1483, v28+int32(12), int32(41625), int32(0))
	mBase = m.M
	v1489 = m.ExcPending
	if v1489 != 0 {
		goto L465
	} else {
		goto L466
	}
L464:
	;
	v1556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v1556 != int32(1) {
		v1572 = v1470
		goto L74
	} else {
		goto L490
	}
L465:
	;
	v1537 = int32(m.ExcTag)
	v1538 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v1541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))))
	if v1541 == int32(1) {
		goto L482
	} else {
		goto L483
	}
L466:
	;
	v1492 = F__ZN6String6appendEPKcm(m, l2, int32(8897815), int32(8))
	mBase = m.M
	v1493 = m.ExcPending
	if v1493 != 0 {
		goto L465
	} else {
		goto L467
	}
L467:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	if v1494 == int32(0) {
		goto L468
	} else {
		goto L469
	}
L468:
	;
	v1531 = F__ZN6String6appendEPKcm(m, l2, int32(8897159), int32(1))
	mBase = m.M
	v1532 = m.ExcPending
	if v1532 != 0 {
		goto L465
	} else {
		goto L481
	}
L469:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1499 = v1498 + v1494
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v1500) <= base.Ui32(v1499) {
		goto L470
	} else {
		goto L471
	}
L470:
	;
	v1502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v1502) <= base.Ui32(int32(4095)) {
		goto L473
	} else {
		goto L474
	}
L471:
	;
	goto L472
L472:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1517 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1515+v1499)), 0, 1))) = uint8(v1517)
	if v1494 != 0 {
		goto L478
	} else {
		goto L479
	}
L473:
	;
	v1508 = v1502<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v1508
	v1510 = v1508
	goto L475
L474:
	;
	v1510 = v1502
	goto L475
L475:
	;
	v1512 = F__ZN13Binary_string11realloc_rawEm(m, v235, v1499+v1510)
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L465
	} else {
		goto L476
	}
L476:
	;
	if v1512 != 0 {
		goto L468
	} else {
		goto L477
	}
L477:
	;
	goto L472
L478:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	base.MemoryCopy(m, v1519+v1520, v1497, v1494)
	goto L480
L479:
	;
	goto L480
L480:
	;
	v1523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v1523 + v1494
	goto L468
L481:
	;
	goto L464
L482:
	;
	v1544 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v1544)
	goto L485
L483:
	;
	goto L484
L484:
	;
	{
		m.ExcTag = uint32(v1537)
		m.ExcVals[0] = uint64(v1538)
		m.ExcPending = 1
	}
	goto L10
L485:
	;
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v1546)
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L487
	} else {
		goto L488
	}
L486:
	;
	goto L484
L487:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v1554 = m.ExcPending
	if v1554 != 0 {
		goto L10
	} else {
		goto L489
	}
L488:
	;
	goto L486
L489:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L490:
	;
	v1559 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 1))) = uint8(v1559)
	goto L491
L491:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	F_my_free(m, v1561)
	mBase = m.M
	v1563 = m.ExcPending
	if v1563 != 0 {
		goto L493
	} else {
		goto L494
	}
L492:
	;
	v1572 = v1470
	goto L74
L493:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v1569 = m.ExcPending
	if v1569 != 0 {
		goto L10
	} else {
		goto L495
	}
L494:
	;
	goto L492
L495:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L496:
	;
	v1609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 820, 1))) = uint8(v1609)
	goto L499
L497:
	;
	goto L498
L498:
	;
	v1622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))))
	if v1622 == int32(1) {
		goto L505
	} else {
		goto L506
	}
L499:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 804, 4)))
	F_my_free(m, v1611)
	mBase = m.M
	v1613 = m.ExcPending
	if v1613 != 0 {
		goto L501
	} else {
		goto L502
	}
L500:
	;
	goto L498
L501:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v1621 = m.ExcPending
	if v1621 != 0 {
		goto L503
	} else {
		goto L504
	}
L502:
	;
	goto L500
L503:
	;
	return int32(0)
L504:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L505:
	;
	v1625 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 844, 1))) = uint8(v1625)
	goto L508
L506:
	;
	goto L507
L507:
	;
	{
		m.ExcTag = uint32(v1602)
		m.ExcVals[0] = uint64(v1603)
		m.ExcPending = 1
	}
	goto L503
L508:
	;
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 828, 4)))
	F_my_free(m, v1627)
	mBase = m.M
	v1629 = m.ExcPending
	if v1629 != 0 {
		goto L510
	} else {
		goto L511
	}
L509:
	;
	goto L507
L510:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v1635 = m.ExcPending
	if v1635 != 0 {
		goto L503
	} else {
		goto L512
	}
L511:
	;
	goto L509
L512:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z20throw_bounds_warningP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v13 = v11 & int64(4194304)
	if v13 != int64(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
		F_my_error(m, int32(1231), int32(0), v9)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(32)
			return base.B2i32(v13 != int64(0))
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 1168, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l1
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1292), v26, v9+int32(16))
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(32)
			return base.B2i32(v13 != int64(0))
		}
	}
}
func F__Z20unique_write_to_filePvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
	if base.Ui32(v6+v7) <= base.Ui32(v5) {
		v10 = int32(0)
		if v7 == v10 {
			v27 = v10
			return v27
		} else {
			if v7 != 0 {
				base.MemoryCopy(m, v6, l0, v7)
			} else {
			}
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v14 + v7
			return int32(0)
		}
	} else {
		v21 = F__my_b_write(m, l2+int32(40), l0, v7)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v27 = base.B2i32(v21 != int32(0))
			return v27
		}
	}
}
func F__Z20ut_sprintf_timestampPcm(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	v3 = m.G0
	v5 = v3 - int32(80)
	m.G0 = v5
	v8 = v5 + int32(72)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(0)
	v18 = int64(1000000000)
	v21 = F___wasi_clock_time_get(m, int32(0), v18, v13+int32(8))
	mBase = m.M
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	v24 = base.I64_div_u_s(v22, v18)
	if v8 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v24
	} else {
	}
	m.G0 = v13 + int32(16)
	v32 = v5 + int32(24)
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(72))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v34-int64(67908586878892801)) {
		v43 = int32(0)
		F___secs_to_zone(m, v5+int32(56), v5+int32(60), v43, v5+int32(64))
		mBase = m.M
		v47 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))))
		v49 = F___secs_to_tm(m, v34+v47, v32)
		mBase = m.M
		if v43 <= v49 {
		} else {
			v52 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(61)
		}
	} else {
		v52 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(61)
	}
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 8)))
	v58 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(16))), 0, 8))) = base.I64_rotl(v57, v58)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 44, 4)))
	v63 = base.I32_rem_s(v61, int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v65 + int32(1)
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = base.I64_rotl(v69, v58)
	v75 = F_snprintf(m, l0, int32(32), int32(8695754), v5)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		return
	} else {
		m.G0 = v5 + int32(80)
		return
	}
}
