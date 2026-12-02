package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array7get_keyEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	v5 = m.G0
	v7 = v5 - int32(272)
	m.G0 = v7
	v10 = l0 + int32(148)
	if l2 != 0 {
		v15 = int32(0)
	} else {
		v15 = int32(4)
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v18 = int32(18539800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v18
	if v17 != v18 {
		v23 = v7
		v26 = v17
		for {
			v28 = v23 + int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v26
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v26)), 0, 4)))
			if v31 != int32(18539800) {
				v23 = v28
				v26 = v31
				continue
			} else {
				break
			}
			break
		}
		v35 = v28
	} else {
		v35 = v7
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(268))), 0, 4))) = v35
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v40 == int32(18539800) {
		v48 = int32(0)
	} else {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 260, 4)))
		if v44 != 0 {
			v48 = v44 + v40
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
			v48 = v46
		}
	}
	if v48 != 0 {
		F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String(m, l0, v48+int32(4), l1)
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(272)
			return base.B2i32(v48 == int32(0))
		}
	} else {
		m.G0 = v7 + int32(272)
		return base.B2i32(v48 == int32(0))
	}
}
func F__ZN17Field_date_common13store_decimalEPK10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	v5 = m.G0
	v7 = v5 - int32(560)
	m.G0 = v7
	base.MemoryFill(m, v7+int32(40), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = int32(16058544)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
		v23 = v18
	} else {
		v19 = m.G1
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
		v23 = v22
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1880, 4)))
	v32 = F__ZN8DatetimeC2EP3THDPiPK10my_decimal11date_mode_tj(m, v7, v23, v7+int32(556), l1, v26&int32(58720256)|int32(32), int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 556, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
		if v37 != int32(1) {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 192, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				v47 = v36 & int32(8)
				if v47 != 0 {
					v48 = int32(1264)
				} else {
					v48 = int32(1265)
				}
				F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v48, v7+int32(36), int32(8623518))
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					if v47 != 0 {
						v56 = int32(2)
					} else {
						v56 = int32(1)
					}
					v80 = v56
					m.G0 = v7 + int32(560)
					return v80
				}
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
			if v57 != 0 {
				v68 = v36 | int32(16)
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
				if v58 != 0 {
					v68 = v36 | int32(16)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
					if v59 == int32(0) {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
						if v66 != 0 {
							v67 = v36 | int32(16)
						} else {
							v67 = v36
						}
						v68 = v67
					} else {
						v68 = v36 | int32(16)
					}
				}
			}
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 584, 4)))
			m.T0[v70].(func(*base.Module, int32, int32))(m, l0, v32)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				v76 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v68, v7+int32(36), int32(8623518))
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					v80 = v76
					m.G0 = v7 + int32(560)
					return v80
				}
			}
		}
	}
}
func F__ZN17Field_date_common5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	base.MemoryFill(m, v8+int32(40), int32(0), int32(516))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 560, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = int32(16058324)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v20 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
		v26 = v21
	} else {
		v22 = m.G1
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
		v26 = v25
	}
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1880, 4)))
	v35 = F__ZN8DatetimeC2EP3THDPid11date_mode_tj(m, v8+int32(4), v26, v8+int32(572), l1, v29&int32(58720256)|int32(32), int32(0))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 572, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
		if v40 != int32(1) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 192, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v50 = v39 & int32(8)
				if v50 != 0 {
					v51 = int32(1264)
				} else {
					v51 = int32(1265)
				}
				F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v51, v8+int32(40), int32(8623518))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					if v50 != 0 {
						v59 = int32(2)
					} else {
						v59 = int32(1)
					}
					v83 = v59
					m.G0 = v8 + int32(576)
					return v83
				}
			}
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
			if v60 != 0 {
				v71 = v39 | int32(16)
			} else {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
				if v61 != 0 {
					v71 = v39 | int32(16)
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
					if v62 == int32(0) {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
						if v69 != 0 {
							v70 = v39 | int32(16)
						} else {
							v70 = v39
						}
						v71 = v70
					} else {
						v71 = v39 | int32(16)
					}
				}
			}
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 584, 4)))
			m.T0[v73].(func(*base.Module, int32, int32))(m, l0, v35)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return int32(0)
			} else {
				v79 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v71, v8+int32(40), int32(8623518))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					v83 = v79
					m.G0 = v8 + int32(576)
					return v83
				}
			}
		}
	}
}
func F__ZN17Field_new_decimal13save_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v4 + int32(-36)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v18 = F_bin2decimal(m, v13, v4+int32(-56), v16, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18&int32(30) != 0 {
			v26 = F__Z25decimal_operation_resultsiPKcS0_(m, v18, int32(8951523), int32(8762854))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, l1, v4+int32(-56))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					m.G0 = v6 - int32(-64)
					return v32
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, l1, v4+int32(-56))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				m.G0 = v6 - int32(-64)
				return v32
			}
		}
	}
}
func F__ZN17Field_new_decimal20get_equal_const_itemEP3THDRKN12Value_source7ContextEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v274 int32
	_ = v274
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v483 int32
	_ = v483
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v612 int32
	_ = v612
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v654 int32
	_ = v654
	var v670 int32
	_ = v670
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v722 int32
	_ = v722
	var v729, v729__h uint64
	_, _ = v729, v729__h
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v745 int64
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783, v783__h uint64
	_, _ = v783, v783__h
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v11&int32(64) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(128)
	return v816
L2:
	;
	if v10 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if v10 != int32(1) {
		v816 = l3
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v17 = l3
	goto L7
L6:
	;
	v17 = int32(0)
	goto L7
L7:
	;
	v816 = v17
	goto L1
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v28 == int32(246) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v45 = F__ZN4VDecC2EP4Item(m, v8+int32(68), l3)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L9
	} else {
		goto L18
	}
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 264, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v34, l3)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	if v38 == v40 {
		v816 = l3
		goto L1
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v47 == int32(0) {
		v816 = l3
		goto L1
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v8 + int32(32)
	v56 = v8 + int32(12)
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v58 = int32(0)
	if v58 < v57 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v687&int32(30) != 0 {
		goto L160
	} else {
		goto L161
	}
L21:
	;
	v75 = base.I32_div_u_s(v57+int32(8), int32(9))
	v82 = v75
	goto L23
L22:
	;
	v76 = int32(0)
	v80 = base.I32_div_u_s(v76-v57, int32(9))
	v82 = v76 - v80
	goto L23
L23:
	;
	v84 = int32(0)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v84 < v85 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v88 = int32(8)
	goto L26
L25:
	;
	v88 = v84
	goto L26
L26:
	;
	v91 = base.I32_div_s(v88+v85, int32(9))
	v93 = int32(0)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v93 < v94 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v97 = int32(8)
	goto L29
L28:
	;
	v97 = v93
	goto L29
L29:
	;
	v100 = base.I32_div_s(v97+v94, int32(9))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	switch v58 {
	case 0:
		goto L31
	default:
		v112 = int32(5)
		goto L30
	case 3:
		goto L33
	case 4:
		goto L32
	}
L30:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	v114 = v82 + v91
	if v101 < v114 {
		goto L40
	} else {
		goto L41
	}
L31:
	;
	v112 = int32(10)
	goto L30
L32:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))))
	if v109 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))))
	if v105 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v106 = int32(10)
	goto L36
L35:
	;
	v106 = int32(0)
	goto L36
L36:
	;
	v112 = v106
	goto L30
L37:
	;
	v110 = int32(0)
	goto L39
L38:
	;
	v110 = int32(10)
	goto L39
L39:
	;
	v112 = v110
	goto L30
L40:
	;
	v117 = v101 - v91
	v120 = v117 * int32(9)
	v121 = v117
	v122 = int32(1)
	goto L42
L41:
	;
	v120 = v57
	v121 = v82
	v122 = v58
	goto L42
L42:
	;
	if v120+v85 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v126)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = int64(1)
	v687 = v126
	goto L20
L44:
	;
	goto L45
L45:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v47 != v56 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v121 < v100 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v201 = v113
	v202 = v133
	goto L48
L48:
	;
	if v100 < v121 {
		goto L64
	} else {
		goto L65
	}
L49:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v189)
	if v91 < v101 {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v136 = v100
	goto L52
L51:
	;
	v136 = v121
	goto L52
L52:
	;
	v139 = (v91 + v136) << (uint(int32(2)) % 32)
	if v139 <= int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v179 = v113
	v180 = v113
	goto L49
L54:
	;
	goto L55
L55:
	;
	v142 = int32(2)
	v155 = v91<<(uint(v142)%32) + v136<<(uint(v142)%32) + v113 - int32(4)
	v156 = v133 + v139
	goto L56
L56:
	;
	v166 = int32(4)
	v167 = v156 - v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v168
	if base.Ui32(v133) < base.Ui32(v167) {
		v155 = v155 - v166
		v156 = v167
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	v179 = v173
	v180 = v173
	goto L49
L58:
	;
	goto L57
L59:
	;
	v192 = v91
	goto L61
L60:
	;
	v192 = v101
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v192 * int32(9)
	v201 = v179
	v202 = v180
	goto L48
L62:
	;
	v687 = v670
	goto L20
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v643
	v670 = v654
	goto L62
L64:
	;
	if v101 < v114 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v228 <= v120 {
		v643 = v120
		v654 = v122
		goto L63
	} else {
		goto L71
	}
L67:
	;
	v213 = v101
	goto L69
L68:
	;
	v213 = v114
	goto L69
L69:
	;
	v217 = (v213 - (v91 + v100)) << (uint(int32(2)) % 32)
	if v217 == int32(0) {
		v643 = v120
		v654 = v122
		goto L63
	} else {
		goto L70
	}
L70:
	;
	v220 = int32(2)
	base.MemoryFill(m, v201+v91<<(uint(v220)%32)+v100<<(uint(v220)%32), int32(0), v217)
	v643 = v120
	v654 = v122
	goto L63
L71:
	;
	v230 = v121 + v91
	v234 = v230<<(uint(int32(2))%32) - int32(4)
	v235 = v201 + v234
	v237 = v121 * int32(9)
	if v237 == v120 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	if v400 <= int32(999999999) {
		goto L103
	} else {
		goto L104
	}
L73:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v390 + int32(1)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v399 = v235
	v400 = v394
	goto L72
L74:
	;
	if int32(0) < v230 {
		goto L73
	} else {
		goto L101
	}
L75:
	;
	v239 = v234 + v202
	switch v112 {
	case 0:
		goto L82
	default:
		goto L80
	case 5:
		goto L81
	}
L76:
	;
	goto L77
L77:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v320 = int32(2)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237<<(uint(v320)%32)+(v120^int32(-1))<<(uint(v320)%32)+int32(16035024))), 0, 4)))
	v330 = base.I32_div_s(v319, v329)
	v331 = int32(10)
	v332 = base.I32_div_s(v330, v331)
	v335 = v330 - v332*v331
	if v112 < v335 {
		goto L95
	} else {
		goto L96
	}
L78:
	;
	v312 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v312
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v312)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = int64(1)
	v687 = v312
	goto L20
L79:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v399 = v235
	v400 = v311
	goto L72
L80:
	;
	if v230 == int32(0) {
		goto L78
	} else {
		goto L93
	}
L81:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
	if int32(599999999) < v265 {
		goto L74
	} else {
		goto L88
	}
L82:
	;
	v240 = v100 - v121
	if v240 <= int32(0) {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	v252 = v239 + v240<<(uint(int32(2))%32)
	goto L84
L84:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	if v261 != 0 {
		goto L74
	} else {
		goto L86
	}
L85:
	;
	goto L80
L86:
	;
	v263 = v252 - int32(4)
	if base.Ui32(v239) < base.Ui32(v263) {
		v252 = v263
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	if v265 < int32(500000000) {
		goto L80
	} else {
		goto L89
	}
L89:
	;
	goto L90
L90:
	;
	if v230 <= int32(0) {
		goto L80
	} else {
		goto L91
	}
L91:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	if v274&int32(1) == int32(0) {
		goto L79
	} else {
		goto L92
	}
L92:
	;
	goto L73
L93:
	;
	goto L79
L94:
	;
	v351 = (v349 - v335) * v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = v351
	v399 = v235
	v400 = v351
	goto L72
L95:
	;
	v349 = v330 + int32(10)
	goto L94
L96:
	;
	if v112 != int32(5) {
		v349 = v330
		goto L94
	} else {
		goto L97
	}
L97:
	;
	if v335 != int32(5) {
		v349 = v330
		goto L94
	} else {
		goto L98
	}
L98:
	;
	goto L99
L99:
	;
	if v332&int32(1) == int32(0) {
		v349 = v330
		goto L94
	} else {
		goto L100
	}
L100:
	;
	goto L95
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = int32(1000000000)
	v373 = v235 + int32(4)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v399 = v373
	v400 = v374
	goto L72
L102:
	;
	if v100 <= v580 {
		goto L144
	} else {
		goto L145
	}
L103:
	;
	v412 = int32(2)
	v418 = int32(8)
	v424 = int32(-5) - v399
	v428 = v399
	v429 = v399 + v230<<(uint(v412)%32) - v91<<(uint(v412)%32) + v418
	v430 = v399 + v418
	goto L106
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v400 - int32(1000000000)
	v483 = v399 - int32(4)
	goto L119
L106:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	if v439 != 0 {
		v575 = v120
		v577 = v428
		v580 = v121
		v581 = v91
		v586 = v122
		goto L102
	} else {
		goto L108
	}
L107:
	;
	v450 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 1))) = uint8(v450)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(1)
	if v450 < v120 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v440 = int32(4)
	v441 = v424 + v440
	v443 = v430 - v440
	v445 = v429 - v440
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	if v428 != v446 {
		v424 = v441
		v428 = v428 - v440
		v429 = v445
		v430 = v443
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v458 = v120
	goto L112
L111:
	;
	v458 = v450
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v458
	if v121 < int32(0) {
		v670 = v450
		goto L62
	} else {
		goto L113
	}
L113:
	;
	if base.Ui32(v443) < base.Ui32(v445) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v463 = v445
	goto L116
L115:
	;
	v463 = v443
	goto L116
L116:
	;
	v468 = (v463+v441)&int32(-4) + int32(4)
	if v468 == int32(0) {
		v670 = v450
		goto L62
	} else {
		goto L117
	}
L117:
	;
	v471 = int32(0)
	base.MemoryFill(m, v446, v471, v468)
	v687 = v471
	goto L20
L118:
	;
	v511 = v121 - int32(1)
	v512 = base.B2i32(v230 < v101)
	if v230 < v101 {
		goto L126
	} else {
		goto L127
	}
L119:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	if base.Ui32(v483) < base.Ui32(v494) {
		goto L118
	} else {
		goto L121
	}
L120:
	;
	v575 = v120
	v577 = v505 + int32(4)
	v580 = v121
	v581 = v91
	v586 = v122
	goto L102
L121:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v500 = base.B2i32(v498 < int32(999999999))
	if v498 < int32(999999999) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v501 = int32(1)
	goto L124
L123:
	;
	v501 = int32(-999999999)
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4))) = v501 + v498
	v505 = v483 - int32(4)
	if v500 == int32(0) {
		v483 = v505
		goto L119
	} else {
		goto L125
	}
L125:
	;
	goto L120
L126:
	;
	v513 = v121
	goto L128
L127:
	;
	v513 = v511
	goto L128
L128:
	;
	v514 = int32(0)
	if v514 < v513 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v517 = v513
	goto L131
L130:
	;
	v517 = v514
	goto L131
L131:
	;
	v518 = v91 + v517
	v521 = v494 + v518<<(uint(int32(2))%32)
	if int32(0) < v518 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v530 = v521
	goto L135
L133:
	;
	v551 = v521
	goto L134
L134:
	;
	if v230 < v101 {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	v542 = v530 - int32(4)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4))) = v543
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	if base.Ui32(v545) < base.Ui32(v542) {
		v530 = v542
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v551 = v542
	goto L134
L137:
	;
	goto L136
L138:
	;
	v562 = v120
	goto L140
L139:
	;
	v562 = v511 * int32(9)
	goto L140
L140:
	;
	if v230 < v101 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v564 = v122
	goto L143
L142:
	;
	v564 = int32(1)
	goto L143
L143:
	;
	v565 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4))) = v565
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v567 + v565
	v575 = v562
	v577 = v551
	v580 = v513
	v581 = v91 + v565
	v586 = v564
	goto L102
L144:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v624 = base.I32_rem_s(v622, int32(9))
	if v624 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L145:
	;
	if v575|v581 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v592 = v580 + v581
	goto L148
L147:
	;
	v592 = int32(1)
	goto L148
L148:
	;
	if v101 <= v592 {
		goto L144
	} else {
		goto L149
	}
L149:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	v595 = int32(2)
	v596 = v592 << (uint(v595) % 32)
	v597 = v594 + v596
	v599 = v597 + int32(4)
	v602 = v101<<(uint(v595)%32) + v594
	if base.Ui32(v602) < base.Ui32(v599) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v604 = v599
	goto L152
L151:
	;
	v604 = v602
	goto L152
L152:
	;
	v612 = (v604+(v594^int32(-1))-v596)&int32(-4) + int32(4)
	if v612 == int32(0) {
		goto L144
	} else {
		goto L153
	}
L153:
	;
	base.MemoryFill(m, v597, int32(0), v612)
	goto L144
L154:
	;
	v637 = int32(0)
	if v637 < v575 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v627 < v632 {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v622 + int32(1)
	goto L154
L157:
	;
	v640 = v575
	goto L159
L158:
	;
	v640 = v637
	goto L159
L159:
	;
	v643 = v640
	v654 = v586
	goto L63
L160:
	;
	v692 = F__Z25decimal_operation_resultsiPKcS0_(m, v687, int32(8951523), int32(8762854))
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L9
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	goto L164
L163:
	;
	goto L162
L164:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v696 = F_alloc_root(m, v694, int32(140))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	if v696 == int32(0) {
		v816 = v696
		goto L1
	} else {
		goto L169
	}
L166:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L9
	} else {
		goto L168
	}
L167:
	;
	goto L165
L168:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L169:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v708 = v8 + int32(12)
	v709 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v711 = int32(0)
	v713 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 12, 4))) = v713
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 10, 1))) = uint8(v711)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 8, 2))) = uint16(v711)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 4, 4))) = v711
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 28, 4))) = v713
	v729, v729__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v696, int32(32), v729, v729__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 48, 2))) = uint16(v711)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 68, 8))) = int64(-72057594037927932)
	v736 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 76, 1))) = uint8(v736)
	if v722&int32(4096) != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v816 = v696
	goto L1
L171:
	;
	v742 = int32(223)
	goto L173
L172:
	;
	v742 = int32(255)
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 20, 4))) = v742
	v745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 60, 8))) = v745
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 52, 8))) = v745
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 24, 4))) = v748
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v696
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 2320, 4)))
	if v752 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 92, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 80, 4))) = int32(16267440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4))) = int32(16266564)
	v775 = v696 + int32(104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 100, 4))) = v775
	v778 = v696 + int32(84)
	if v708 != v778 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 560, 4)))
	v756 = int32(1)
	if base.Ui32(v756) < base.Ui32(v755-v756) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 512, 4))) = v760 + int32(1)
	goto L174
L177:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4))) = v780
	v782 = int32(0)
	base.Simd_p_fx0(m, v708, v778)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 104, 4))) = v786
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 108, 4))) = v788
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 112, 4))) = v790
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 116, 4))) = v792
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 120, 4))) = v794
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 124, 4))) = v796
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 128, 4))) = v798
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 132, 4))) = v800
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 100, 4))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 136, 4))) = v802
	goto L179
L178:
	;
	goto L179
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 52, 4))) = v706
	if v706 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v807 = F_strlen(m, v706)
	mBase = m.M
	v809 = v807
	goto L182
L181:
	;
	v809 = int32(0)
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 56, 4))) = v809
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 4, 4))) = v710
	v813 = v709 & int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 8, 2))) = uint16(v813)
	goto L170
}
func F__ZN17Field_new_decimal7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v5 + int32(-36)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v19 = F_bin2decimal(m, v14, v5+int32(-56), v17, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int64(0)
	} else {
		if v19&int32(30) != 0 {
			v27 = F__Z25decimal_operation_resultsiPKcS0_(m, v19, int32(8951523), int32(8762854))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int64(0)
			} else {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
				v32 = F__ZNK10my_decimal11to_longlongEb(m, v5+int32(-56), v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int64(0)
				} else {
					m.G0 = v7 - int32(-64)
					return v32
				}
			}
		} else {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			v32 = F__ZNK10my_decimal11to_longlongEb(m, v5+int32(-56), v31)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int64(0)
			} else {
				m.G0 = v7 - int32(-64)
				return v32
			}
		}
	}
}
func F__ZN17Field_new_decimal8val_uintEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v4 + int32(-36)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v18 = F_bin2decimal(m, v13, v4+int32(-56), v16, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int64(0)
	} else {
		if v18&int32(30) != 0 {
			v26 = F__Z25decimal_operation_resultsiPKcS0_(m, v18, int32(8951523), int32(8762854))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int64(0)
			} else {
				v31 = F__ZNK10my_decimal11to_longlongEb(m, v4+int32(-56), int32(1))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int64(0)
				} else {
					m.G0 = v6 - int32(-64)
					return v31
				}
			}
		} else {
			v31 = F__ZNK10my_decimal11to_longlongEb(m, v4+int32(-56), int32(1))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int64(0)
			} else {
				m.G0 = v6 - int32(-64)
				return v31
			}
		}
	}
}
