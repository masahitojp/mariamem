package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9)
	v13 = l0 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1 + l2
	v19 = F_internal_str2dec(m, l1, l0, v8+int32(12))
	mBase = m.M
	if v19&int32(31) != 0 {
		v24 = F__Z25decimal_operation_resultsiPKcS0_(m, v19, int32(8951523), int32(8762854))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			if v19&int32(2) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v13
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
				v30 = int32(65)
				v31 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v31)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v30
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v46 = int32(9)
				v47 = base.I32_div_u_s(v30, v46)
				v50 = v30 - v47*v46
				if v50&int32(65535) != 0 {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
					v63 = v41 + int32(4)
				} else {
					v63 = v41
				}
				v69 = v47 - int32(1)
				if base.Ui32(v69) < base.Ui32(int32(3)) {
					v98 = v63
					v102 = v47
					v106 = v98
					v110 = v102
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
						v119 = v110 - int32(1)
						if v119&int32(65535) != 0 {
							v106 = v106 + int32(4)
							v110 = v119
							continue
						} else {
							break
						}
						break
					}
				} else {
					v75 = v69&int32(65535) + int32(1)
					v77 = v75 & int32(131068)
					v85 = v63
					v87 = v77
					for {
						v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
						base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
						v96 = v87 - int32(4)
						if v96 != 0 {
							v85 = v85 + int32(16)
							v87 = v96
							continue
						} else {
							break
						}
						break
					}
					if v77 == v75 {
					} else {
						v98 = v63 + v77<<(uint(int32(2))%32)
						v102 = v47 - v77
						v106 = v98
						v110 = v102
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
							v119 = v110 - int32(1)
							if v119&int32(65535) != 0 {
								v106 = v106 + int32(4)
								v110 = v119
								continue
							} else {
								break
							}
							break
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
			} else {
			}
			m.G0 = v8 + int32(16)
			return
		}
	} else {
		if v19&int32(2) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v13
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
			v30 = int32(65)
			v31 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v30
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v46 = int32(9)
			v47 = base.I32_div_u_s(v30, v46)
			v50 = v30 - v47*v46
			if v50&int32(65535) != 0 {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
				v63 = v41 + int32(4)
			} else {
				v63 = v41
			}
			v69 = v47 - int32(1)
			if base.Ui32(v69) < base.Ui32(int32(3)) {
				v98 = v63
				v102 = v47
				v106 = v98
				v110 = v102
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
					v119 = v110 - int32(1)
					if v119&int32(65535) != 0 {
						v106 = v106 + int32(4)
						v110 = v119
						continue
					} else {
						break
					}
					break
				}
			} else {
				v75 = v69&int32(65535) + int32(1)
				v77 = v75 & int32(131068)
				v85 = v63
				v87 = v77
				for {
					v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
					base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
					v96 = v87 - int32(4)
					if v96 != 0 {
						v85 = v85 + int32(16)
						v87 = v96
						continue
					} else {
						break
					}
					break
				}
				if v77 == v75 {
				} else {
					v98 = v63 + v77<<(uint(int32(2))%32)
					v102 = v47 - v77
					v106 = v98
					v110 = v102
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
						v119 = v110 - int32(1)
						if v119&int32(65535) != 0 {
							v106 = v106 + int32(4)
							v110 = v119
							continue
						} else {
							break
						}
						break
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
		} else {
		}
		m.G0 = v8 + int32(16)
		return
	}
}
func F__ZZN18Rows_event_factory3getI32Update_rows_compressed_log_eventEES_vENUlP3THDP5TABLEybE_8__invokeES3_S5_yb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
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
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int64
	_ = v162
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	v9 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470960, 0, 4)))
	v14 = F_my_malloc(m, int32(200), int32(24))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v191 = int32(0)
		v194 = int32(m.ExcTag)
		v195 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F_my_free(m, v191)
		mBase = m.M
		v199 = m.ExcPending
		if v199 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v207 = m.ExcPending
			if v207 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			{
				m.ExcTag = uint32(v194)
				m.ExcVals[0] = uint64(v195)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v16 = m.G0
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
		v19 = F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m, v14, l0, l1, l2, v17, l3, int32(24))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			v191 = v14
			v194 = int32(m.ExcTag)
			v195 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F_my_free(m, v191)
			mBase = m.M
			v199 = m.ExcPending
			if v199 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v207 = m.ExcPending
				if v207 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v194)
					m.ExcVals[0] = uint64(v195)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16750884)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
			v25 = v19 + int32(104)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
			if base.Ui32(v29) < base.Ui32(int32(129)) {
				v32 = v19 + int32(144)
			} else {
				v32 = int32(0)
			}
			v33 = F_my_bitmap_init(m, v25, v32, v29)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v177 = int32(m.ExcTag)
				v178 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v16
				v181 = F__ZN14Rows_log_eventD2Ev(m, v19)
				mBase = m.M
				v182 = m.ExcPending
				if v182 != 0 {
					v191 = v14
				} else {
					{
						m.ExcTag = uint32(v177)
						m.ExcVals[0] = uint64(v178)
						m.ExcPending = 1
					}
					v191 = v14
				}
				v194 = int32(m.ExcTag)
				v195 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F_my_free(m, v191)
				mBase = m.M
				v199 = m.ExcPending
				if v199 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v207 = m.ExcPending
					if v207 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v194)
						m.ExcVals[0] = uint64(v195)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v23 == int32(0) {
				} else {
					if v33 != 0 {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
						v51 = int32(63)
						v53 = int32(6)
						v54 = int32(base.Ui32(v50+v51) >> (uint(v53) % 32))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
						v59 = int32(base.Ui32(v55+v51) >> (uint(v53) % 32))
						v61 = v59 - int32(1)
						if base.Ui32(v54) < base.Ui32(v61) {
							v63 = v54
						} else {
							v63 = v61
						}
						if v63 == int32(0) {
							v150 = v48
							v153 = v49
						} else {
							v70 = v48 + v63<<(uint(int32(3))%32)
							v72 = v48 + int32(8)
							if base.Ui32(v72) < base.Ui32(v70) {
								v74 = v70
							} else {
								v74 = v72
							}
							v75 = v48 ^ int32(-1) + v74
							if base.Ui32(v75) < base.Ui32(int32(40)) {
								v117 = v48
								v120 = v49
								v130 = v117
								v133 = v120
								for {
									v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
									v143 = int32(8)
									v144 = v133 + v143
									v146 = v130 + v143
									if base.Ui32(v146) < base.Ui32(v70) {
										v130 = v146
										v133 = v144
										continue
									} else {
										break
									}
									break
								}
								v150 = v146
								v153 = v144
							} else {
								if base.Ui32(int32(-16)) < base.Ui32(v49-v48) {
									v117 = v48
									v120 = v49
									v130 = v117
									v133 = v120
									for {
										v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
										v143 = int32(8)
										v144 = v133 + v143
										v146 = v130 + v143
										if base.Ui32(v146) < base.Ui32(v70) {
											v130 = v146
											v133 = v144
											continue
										} else {
											break
										}
										break
									}
									v150 = v146
									v153 = v144
								} else {
									v81 = int32(3)
									v84 = int32(base.Ui32(v75)>>(uint(v81)%32)) + int32(1)
									v86 = v84 & int32(1073741822)
									v88 = v86 << (uint(v81) % 32)
									v89 = v49 + v88
									v90 = v88 + v48
									v94 = v48
									v95 = v49
									v100 = v86
									for {
										v104 = int32(0)
										base.Simd_p_fx0(m, v95, v94)
										v108 = int32(16)
										v113 = v100 - int32(2)
										if v113 != 0 {
											v94 = v94 + v108
											v95 = v95 + v108
											v100 = v113
											continue
										} else {
											break
										}
										break
									}
									if v86 == v84 {
										v150 = v90
										v153 = v89
									} else {
										v117 = v90
										v120 = v89
										v130 = v117
										v133 = v120
										for {
											v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
											v143 = int32(8)
											v144 = v133 + v143
											v146 = v130 + v143
											if base.Ui32(v146) < base.Ui32(v70) {
												v130 = v146
												v133 = v144
												continue
											} else {
												break
											}
											break
										}
										v150 = v146
										v153 = v144
									}
								}
							}
						}
						if base.Ui32(v59) <= base.Ui32(v54) {
							v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
							v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
							v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = v162&(v163^v164) ^ v163
						} else {
						}
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v171 & (v172 ^ int64(-1))
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 184, 4))) = int32(167)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16752792)
				return v19
			}
		}
	}
}
