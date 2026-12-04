package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Datetime4zeroEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v43 int64
	_ = v43
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v13 = base.AtomicLoad32_8u(m, int32(27460216), int32(0))
	if v13&int32(1) != 0 {
		v30 = int32(-2)
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
		v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
		if base.B2i32(v32&int32(1) == int32(0))&base.B2i32(v38 < int64(0)) != 0 {
			v58 = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
		} else {
			v43 = v38 >> (uint(int64(63)) % 64)
			if v32&int32(1) != 0 {
				v48 = v38
			} else {
				v48 = v38 ^ v43 - v43
			}
			v53 = F_number_to_datetime_or_date(m, v48, int32(0), l0, int64(0), v9+int32(12))
			mBase = m.M
			if v53 == int64(-1) {
				v58 = v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v57 != 0 {
				} else {
					v58 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
				}
			}
		}
		m.G0 = v9 + int32(16)
		return
	} else {
		v17 = F___cxa_guard_acquire(m, int32(27460216))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			if v17 == int32(0) {
				v30 = int32(-2)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
				if base.B2i32(v32&int32(1) == int32(0))&base.B2i32(v38 < int64(0)) != 0 {
					v58 = v30
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
				} else {
					v43 = v38 >> (uint(int64(63)) % 64)
					if v32&int32(1) != 0 {
						v48 = v38
					} else {
						v48 = v38 ^ v43 - v43
					}
					v53 = F_number_to_datetime_or_date(m, v48, int32(0), l0, int64(0), v9+int32(12))
					mBase = m.M
					if v53 == int64(-1) {
						v58 = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v57 != 0 {
						} else {
							v58 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
						}
					}
				}
				m.G0 = v9 + int32(16)
				return
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8))) = int64(0)
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))) = uint8(v25)
				F___cxa_guard_release(m, int32(27460216))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v30 = int32(-2)
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27460208, 0, 1))))
					v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27460200, 0, 8)))
					if base.B2i32(v32&int32(1) == int32(0))&base.B2i32(v38 < int64(0)) != 0 {
						v58 = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
					} else {
						v43 = v38 >> (uint(int64(63)) % 64)
						if v32&int32(1) != 0 {
							v48 = v38
						} else {
							v48 = v38 ^ v43 - v43
						}
						v53 = F_number_to_datetime_or_date(m, v48, int32(0), l0, int64(0), v9+int32(12))
						mBase = m.M
						if v53 == int64(-1) {
							v58 = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v57 != 0 {
							} else {
								v58 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v58
							}
						}
					}
					m.G0 = v9 + int32(16)
					return
				}
			}
		}
	}
}
func F__ZN8DeadlockL5printEPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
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
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v3 = m.G0
	v5 = v3 - int32(144)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 140, 4))) = l0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587788, 0, 4)))
	v10 = F_fputs(m, l0, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744908, 0, 1))))
		if v13 != 0 {
			base.MemoryFill(m, v5, int32(0), int32(140))
			v17 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v5)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				v23 = l0
				v24 = int32(m.ExcTag)
				v25 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				F__ZN2ib4infoD2Ev(m, v23)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
				} else {
					{
						m.ExcTag = uint32(v24)
						m.ExcVals[0] = uint64(v25)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v21 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v17, v5+int32(140))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					v23 = v17
					v24 = int32(m.ExcTag)
					v25 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v5
					F__ZN2ib4infoD2Ev(m, v23)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
					} else {
						{
							m.ExcTag = uint32(v24)
							m.ExcVals[0] = uint64(v25)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN2ib4infoD2Ev(m, v17)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						m.G0 = v5 + int32(144)
						return
					}
				}
			}
		} else {
			m.G0 = v5 + int32(144)
			return
		}
	}
}
func F__ZN8PageBulk6commitEb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 51, 1))))
	if v6 != 0 {
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(42))), 0, 2))))
		v10 = int32(8)
		v14 = v9<<(uint(v10)%32) | int32(base.Ui32(v9)>>(uint(v10)%32))
		v16 = v14 & int32(65535)
		if base.I32_extend16_s(v14) < int32(0) {
			v21 = v16 & int32(32767)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
			v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(4))), 0, 2))))
			v26 = int32(8)
			v34 = int32(base.Ui32((v25<<(uint(v26)%32)|int32(base.Ui32(v25)>>(uint(v26)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
			if v34 != 0 {
				v61 = v34
				v62 = v21
				if v62-int32(1) == v61 {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
					if v68 != 0 {
						v69 = int32(0)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						v79 = v76 + v78
						v80 = int32(-10)
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 97, 2))))
						v82 = int32(8)
						v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32)) + int32(99)
						if v88&int32(65535) == int32(112) {
							v186 = v69
							v187 = v80
							v195 = v187 + v79 - int32(2)
							v197 = v186
						} else {
							v95 = v88
							v96 = v69
							v97 = v80
							v99 = v76
							v100 = v78
							for {
								v102 = v95 & int32(65535)
								v104 = v96 + int32(1)
								if v104 == int32(4) {
									v108 = v97 - int32(2)
									v110 = int32(8)
									v116 = v95<<(uint(v110)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v110)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v108)), 0, 2))) = uint16(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v121 = v118 + v102 - int32(5)
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
									v126 = v122&int32(240) | int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v133 = int32(0)
									v134 = v108
									v135 = v130
									v136 = v129
								} else {
									v133 = v104
									v134 = v97
									v135 = v99
									v136 = v100
								}
								v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v135-int32(2))), 0, 2))))
								v141 = int32(8)
								v146 = int32(65535)
								v151 = ((v140<<(uint(v141)%32)|int32(base.Ui32(v140)>>(uint(v141)%32)))&v146 + v102) & (v136 + v146)
								if v151&v146 != int32(112) {
									v95 = v151
									v96 = v133
									v97 = v134
									v99 = v135
									v100 = v136
									continue
								} else {
									break
								}
								break
							}
							if v134 == int32(-10) {
								v186 = v133
								v187 = v134
								v195 = v187 + v79 - int32(2)
								v197 = v186
							} else {
								if base.Ui32(int32(8)) < base.Ui32(v133+int32(5)) {
									v186 = v133
									v187 = v134
									v195 = v187 + v79 - int32(2)
									v197 = v186
								} else {
									v162 = v134 + v79
									v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
									v167 = int32(8)
									v176 = v162&(int32(0)-v136) + (v166<<(uint(v167)%32)|int32(base.Ui32(v166)>>(uint(v167)%32)))&int32(65535) - int32(5)
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
									v179 = v177 & int32(240)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v179)
									v195 = v162
									v197 = v133 + int32(4)
								}
							}
						}
						v202 = int32(28672)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v202)
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))))
						v210 = v197 + int32(1) | v207&int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))) = uint8(v210)
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
						if v212 != 0 {
							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v217 = int32(2)
							v218 = base.I32_div_s(v79-int32(10)-v195, v217)
							v220 = v218 + int32(1)
							v221 = int32(8)
							v223 = int32(65280)
							v227 = v220<<(uint(v221)%32) | int32(base.Ui32(v220&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 38, 2))) = uint16(v227)
							v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
							v231 = v230 - v229
							v238 = v231<<(uint(v221)%32) | int32(base.Ui32(v231&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 2))) = uint16(v238)
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
							v243 = v241 + v217
							v252 = v243<<(uint(v221)%32) | int32(base.Ui32((v243|int32(32768))&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 42, 2))) = uint16(v252)
							v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
							v260 = v255<<(uint(v221)%32) | int32(base.Ui32(v255)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 54, 2))) = uint16(v260)
						} else {
						}
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v273 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
						F__ZN5mtr_t6commitEv(m, l0+int32(8))
						mBase = m.M
						v278 = m.ExcPending
						if v278 != 0 {
							return
						} else {
							return
						}
					} else {
						v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
						if v263 == int32(1) {
							F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l0)
							mBase = m.M
							v267 = m.ExcPending
							if v267 != 0 {
								return
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v273 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
								F__ZN5mtr_t6commitEv(m, l0+int32(8))
								mBase = m.M
								v278 = m.ExcPending
								if v278 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l0)
							mBase = m.M
							v269 = m.ExcPending
							if v269 != 0 {
								return
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v273 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
								F__ZN5mtr_t6commitEv(m, l0+int32(8))
								mBase = m.M
								v278 = m.ExcPending
								if v278 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(40))), 0, 2))))
				if v37 != int32(30720) {
					v59 = v21
					v61 = int32(0)
					v62 = v59
					if v62-int32(1) == v61 {
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v273 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
						F__ZN5mtr_t6commitEv(m, l0+int32(8))
						mBase = m.M
						v278 = m.ExcPending
						if v278 != 0 {
							return
						} else {
							return
						}
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
						if v68 != 0 {
							v69 = int32(0)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							v79 = v76 + v78
							v80 = int32(-10)
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 97, 2))))
							v82 = int32(8)
							v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32)) + int32(99)
							if v88&int32(65535) == int32(112) {
								v186 = v69
								v187 = v80
								v195 = v187 + v79 - int32(2)
								v197 = v186
							} else {
								v95 = v88
								v96 = v69
								v97 = v80
								v99 = v76
								v100 = v78
								for {
									v102 = v95 & int32(65535)
									v104 = v96 + int32(1)
									if v104 == int32(4) {
										v108 = v97 - int32(2)
										v110 = int32(8)
										v116 = v95<<(uint(v110)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v110)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v108)), 0, 2))) = uint16(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
										v121 = v118 + v102 - int32(5)
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
										v126 = v122&int32(240) | int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
										v133 = int32(0)
										v134 = v108
										v135 = v130
										v136 = v129
									} else {
										v133 = v104
										v134 = v97
										v135 = v99
										v136 = v100
									}
									v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v135-int32(2))), 0, 2))))
									v141 = int32(8)
									v146 = int32(65535)
									v151 = ((v140<<(uint(v141)%32)|int32(base.Ui32(v140)>>(uint(v141)%32)))&v146 + v102) & (v136 + v146)
									if v151&v146 != int32(112) {
										v95 = v151
										v96 = v133
										v97 = v134
										v99 = v135
										v100 = v136
										continue
									} else {
										break
									}
									break
								}
								if v134 == int32(-10) {
									v186 = v133
									v187 = v134
									v195 = v187 + v79 - int32(2)
									v197 = v186
								} else {
									if base.Ui32(int32(8)) < base.Ui32(v133+int32(5)) {
										v186 = v133
										v187 = v134
										v195 = v187 + v79 - int32(2)
										v197 = v186
									} else {
										v162 = v134 + v79
										v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
										v167 = int32(8)
										v176 = v162&(int32(0)-v136) + (v166<<(uint(v167)%32)|int32(base.Ui32(v166)>>(uint(v167)%32)))&int32(65535) - int32(5)
										v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
										v179 = v177 & int32(240)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v179)
										v195 = v162
										v197 = v133 + int32(4)
									}
								}
							}
							v202 = int32(28672)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v202)
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))))
							v210 = v197 + int32(1) | v207&int32(240)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))) = uint8(v210)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
							if v212 != 0 {
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v217 = int32(2)
								v218 = base.I32_div_s(v79-int32(10)-v195, v217)
								v220 = v218 + int32(1)
								v221 = int32(8)
								v223 = int32(65280)
								v227 = v220<<(uint(v221)%32) | int32(base.Ui32(v220&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 38, 2))) = uint16(v227)
								v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
								v231 = v230 - v229
								v238 = v231<<(uint(v221)%32) | int32(base.Ui32(v231&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 2))) = uint16(v238)
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
								v243 = v241 + v217
								v252 = v243<<(uint(v221)%32) | int32(base.Ui32((v243|int32(32768))&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 42, 2))) = uint16(v252)
								v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
								v260 = v255<<(uint(v221)%32) | int32(base.Ui32(v255)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 54, 2))) = uint16(v260)
							} else {
							}
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v273 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
							F__ZN5mtr_t6commitEv(m, l0+int32(8))
							mBase = m.M
							v278 = m.ExcPending
							if v278 != 0 {
								return
							} else {
								return
							}
						} else {
							v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
							if v263 == int32(1) {
								F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l0)
								mBase = m.M
								v267 = m.ExcPending
								if v267 != 0 {
									return
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v273 = int32(5)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
									F__ZN5mtr_t6commitEv(m, l0+int32(8))
									mBase = m.M
									v278 = m.ExcPending
									if v278 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l0)
								mBase = m.M
								v269 = m.ExcPending
								if v269 != 0 {
									return
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v273 = int32(5)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
									F__ZN5mtr_t6commitEv(m, l0+int32(8))
									mBase = m.M
									v278 = m.ExcPending
									if v278 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40-int32(5))), 0, 2))))
			v44 = int32(8)
			v52 = int32(base.Ui32((v43<<(uint(v44)%32)|int32(base.Ui32(v43)>>(uint(v44)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
			if v52 != 0 {
				v61 = v52
				v62 = v16
				if v62-int32(1) == v61 {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
					if v68 != 0 {
						v69 = int32(0)
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						v79 = v76 + v78
						v80 = int32(-10)
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 97, 2))))
						v82 = int32(8)
						v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32)) + int32(99)
						if v88&int32(65535) == int32(112) {
							v186 = v69
							v187 = v80
							v195 = v187 + v79 - int32(2)
							v197 = v186
						} else {
							v95 = v88
							v96 = v69
							v97 = v80
							v99 = v76
							v100 = v78
							for {
								v102 = v95 & int32(65535)
								v104 = v96 + int32(1)
								if v104 == int32(4) {
									v108 = v97 - int32(2)
									v110 = int32(8)
									v116 = v95<<(uint(v110)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v110)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v108)), 0, 2))) = uint16(v116)
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v121 = v118 + v102 - int32(5)
									v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
									v126 = v122&int32(240) | int32(4)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v133 = int32(0)
									v134 = v108
									v135 = v130
									v136 = v129
								} else {
									v133 = v104
									v134 = v97
									v135 = v99
									v136 = v100
								}
								v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v135-int32(2))), 0, 2))))
								v141 = int32(8)
								v146 = int32(65535)
								v151 = ((v140<<(uint(v141)%32)|int32(base.Ui32(v140)>>(uint(v141)%32)))&v146 + v102) & (v136 + v146)
								if v151&v146 != int32(112) {
									v95 = v151
									v96 = v133
									v97 = v134
									v99 = v135
									v100 = v136
									continue
								} else {
									break
								}
								break
							}
							if v134 == int32(-10) {
								v186 = v133
								v187 = v134
								v195 = v187 + v79 - int32(2)
								v197 = v186
							} else {
								if base.Ui32(int32(8)) < base.Ui32(v133+int32(5)) {
									v186 = v133
									v187 = v134
									v195 = v187 + v79 - int32(2)
									v197 = v186
								} else {
									v162 = v134 + v79
									v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
									v167 = int32(8)
									v176 = v162&(int32(0)-v136) + (v166<<(uint(v167)%32)|int32(base.Ui32(v166)>>(uint(v167)%32)))&int32(65535) - int32(5)
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
									v179 = v177 & int32(240)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v179)
									v195 = v162
									v197 = v133 + int32(4)
								}
							}
						}
						v202 = int32(28672)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v202)
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))))
						v210 = v197 + int32(1) | v207&int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))) = uint8(v210)
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
						if v212 != 0 {
							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v217 = int32(2)
							v218 = base.I32_div_s(v79-int32(10)-v195, v217)
							v220 = v218 + int32(1)
							v221 = int32(8)
							v223 = int32(65280)
							v227 = v220<<(uint(v221)%32) | int32(base.Ui32(v220&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 38, 2))) = uint16(v227)
							v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
							v231 = v230 - v229
							v238 = v231<<(uint(v221)%32) | int32(base.Ui32(v231&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 2))) = uint16(v238)
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
							v243 = v241 + v217
							v252 = v243<<(uint(v221)%32) | int32(base.Ui32((v243|int32(32768))&v223)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 42, 2))) = uint16(v252)
							v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
							v260 = v255<<(uint(v221)%32) | int32(base.Ui32(v255)>>(uint(v221)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 54, 2))) = uint16(v260)
						} else {
						}
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v273 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
						F__ZN5mtr_t6commitEv(m, l0+int32(8))
						mBase = m.M
						v278 = m.ExcPending
						if v278 != 0 {
							return
						} else {
							return
						}
					} else {
						v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
						if v263 == int32(1) {
							F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l0)
							mBase = m.M
							v267 = m.ExcPending
							if v267 != 0 {
								return
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v273 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
								F__ZN5mtr_t6commitEv(m, l0+int32(8))
								mBase = m.M
								v278 = m.ExcPending
								if v278 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l0)
							mBase = m.M
							v269 = m.ExcPending
							if v269 != 0 {
								return
							} else {
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v273 = int32(5)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
								F__ZN5mtr_t6commitEv(m, l0+int32(8))
								mBase = m.M
								v278 = m.ExcPending
								if v278 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(40))), 0, 2))))
				if v55 == int32(32000) {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				} else {
					v59 = v16
					v61 = int32(0)
					v62 = v59
					if v62-int32(1) == v61 {
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v273 = int32(5)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
						F__ZN5mtr_t6commitEv(m, l0+int32(8))
						mBase = m.M
						v278 = m.ExcPending
						if v278 != 0 {
							return
						} else {
							return
						}
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
						if v68 != 0 {
							v69 = int32(0)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							v79 = v76 + v78
							v80 = int32(-10)
							v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 97, 2))))
							v82 = int32(8)
							v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32)) + int32(99)
							if v88&int32(65535) == int32(112) {
								v186 = v69
								v187 = v80
								v195 = v187 + v79 - int32(2)
								v197 = v186
							} else {
								v95 = v88
								v96 = v69
								v97 = v80
								v99 = v76
								v100 = v78
								for {
									v102 = v95 & int32(65535)
									v104 = v96 + int32(1)
									if v104 == int32(4) {
										v108 = v97 - int32(2)
										v110 = int32(8)
										v116 = v95<<(uint(v110)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v110)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v108)), 0, 2))) = uint16(v116)
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
										v121 = v118 + v102 - int32(5)
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
										v126 = v122&int32(240) | int32(4)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
										v133 = int32(0)
										v134 = v108
										v135 = v130
										v136 = v129
									} else {
										v133 = v104
										v134 = v97
										v135 = v99
										v136 = v100
									}
									v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v135-int32(2))), 0, 2))))
									v141 = int32(8)
									v146 = int32(65535)
									v151 = ((v140<<(uint(v141)%32)|int32(base.Ui32(v140)>>(uint(v141)%32)))&v146 + v102) & (v136 + v146)
									if v151&v146 != int32(112) {
										v95 = v151
										v96 = v133
										v97 = v134
										v99 = v135
										v100 = v136
										continue
									} else {
										break
									}
									break
								}
								if v134 == int32(-10) {
									v186 = v133
									v187 = v134
									v195 = v187 + v79 - int32(2)
									v197 = v186
								} else {
									if base.Ui32(int32(8)) < base.Ui32(v133+int32(5)) {
										v186 = v133
										v187 = v134
										v195 = v187 + v79 - int32(2)
										v197 = v186
									} else {
										v162 = v134 + v79
										v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
										v167 = int32(8)
										v176 = v162&(int32(0)-v136) + (v166<<(uint(v167)%32)|int32(base.Ui32(v166)>>(uint(v167)%32)))&int32(65535) - int32(5)
										v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
										v179 = v177 & int32(240)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v179)
										v195 = v162
										v197 = v133 + int32(4)
									}
								}
							}
							v202 = int32(28672)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v202)
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))))
							v210 = v197 + int32(1) | v207&int32(240)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))) = uint8(v210)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
							if v212 != 0 {
								v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v217 = int32(2)
								v218 = base.I32_div_s(v79-int32(10)-v195, v217)
								v220 = v218 + int32(1)
								v221 = int32(8)
								v223 = int32(65280)
								v227 = v220<<(uint(v221)%32) | int32(base.Ui32(v220&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 38, 2))) = uint16(v227)
								v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
								v231 = v230 - v229
								v238 = v231<<(uint(v221)%32) | int32(base.Ui32(v231&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 2))) = uint16(v238)
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
								v243 = v241 + v217
								v252 = v243<<(uint(v221)%32) | int32(base.Ui32((v243|int32(32768))&v223)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 42, 2))) = uint16(v252)
								v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
								v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
								v260 = v255<<(uint(v221)%32) | int32(base.Ui32(v255)>>(uint(v221)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 54, 2))) = uint16(v260)
							} else {
							}
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
							v273 = int32(5)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
							F__ZN5mtr_t6commitEv(m, l0+int32(8))
							mBase = m.M
							v278 = m.ExcPending
							if v278 != 0 {
								return
							} else {
								return
							}
						} else {
							v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
							if v263 == int32(1) {
								F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l0)
								mBase = m.M
								v267 = m.ExcPending
								if v267 != 0 {
									return
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v273 = int32(5)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
									F__ZN5mtr_t6commitEv(m, l0+int32(8))
									mBase = m.M
									v278 = m.ExcPending
									if v278 != 0 {
										return
									} else {
										return
									}
								}
							} else {
								F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l0)
								mBase = m.M
								v269 = m.ExcPending
								if v269 != 0 {
									return
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
									v273 = int32(5)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
									F__ZN5mtr_t6commitEv(m, l0+int32(8))
									mBase = m.M
									v278 = m.ExcPending
									if v278 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4)))
		if v68 != 0 {
			v69 = int32(0)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
			v79 = v76 + v78
			v80 = int32(-10)
			v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 97, 2))))
			v82 = int32(8)
			v88 = v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32)) + int32(99)
			if v88&int32(65535) == int32(112) {
				v186 = v69
				v187 = v80
				v195 = v187 + v79 - int32(2)
				v197 = v186
			} else {
				v95 = v88
				v96 = v69
				v97 = v80
				v99 = v76
				v100 = v78
				for {
					v102 = v95 & int32(65535)
					v104 = v96 + int32(1)
					if v104 == int32(4) {
						v108 = v97 - int32(2)
						v110 = int32(8)
						v116 = v95<<(uint(v110)%32) | int32(base.Ui32(v95&int32(65280))>>(uint(v110)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v108)), 0, 2))) = uint16(v116)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v121 = v118 + v102 - int32(5)
						v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
						v126 = v122&int32(240) | int32(4)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v126)
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
						v133 = int32(0)
						v134 = v108
						v135 = v130
						v136 = v129
					} else {
						v133 = v104
						v134 = v97
						v135 = v99
						v136 = v100
					}
					v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v135-int32(2))), 0, 2))))
					v141 = int32(8)
					v146 = int32(65535)
					v151 = ((v140<<(uint(v141)%32)|int32(base.Ui32(v140)>>(uint(v141)%32)))&v146 + v102) & (v136 + v146)
					if v151&v146 != int32(112) {
						v95 = v151
						v96 = v133
						v97 = v134
						v99 = v135
						v100 = v136
						continue
					} else {
						break
					}
					break
				}
				if v134 == int32(-10) {
					v186 = v133
					v187 = v134
					v195 = v187 + v79 - int32(2)
					v197 = v186
				} else {
					if base.Ui32(int32(8)) < base.Ui32(v133+int32(5)) {
						v186 = v133
						v187 = v134
						v195 = v187 + v79 - int32(2)
						v197 = v186
					} else {
						v162 = v134 + v79
						v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
						v167 = int32(8)
						v176 = v162&(int32(0)-v136) + (v166<<(uint(v167)%32)|int32(base.Ui32(v166)>>(uint(v167)%32)))&int32(65535) - int32(5)
						v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
						v179 = v177 & int32(240)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v179)
						v195 = v162
						v197 = v133 + int32(4)
					}
				}
			}
			v202 = int32(28672)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 2))) = uint16(v202)
			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
			v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))))
			v210 = v197 + int32(1) | v207&int32(240)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 107, 1))) = uint8(v210)
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
			if v212 != 0 {
				v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v217 = int32(2)
				v218 = base.I32_div_s(v79-int32(10)-v195, v217)
				v220 = v218 + int32(1)
				v221 = int32(8)
				v223 = int32(65280)
				v227 = v220<<(uint(v221)%32) | int32(base.Ui32(v220&v223)>>(uint(v221)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 38, 2))) = uint16(v227)
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
				v231 = v230 - v229
				v238 = v231<<(uint(v221)%32) | int32(base.Ui32(v231&v223)>>(uint(v221)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 40, 2))) = uint16(v238)
				v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
				v243 = v241 + v217
				v252 = v243<<(uint(v221)%32) | int32(base.Ui32((v243|int32(32768))&v223)>>(uint(v221)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 42, 2))) = uint16(v252)
				v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
				v260 = v255<<(uint(v221)%32) | int32(base.Ui32(v255)>>(uint(v221)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 54, 2))) = uint16(v260)
			} else {
			}
			v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
			v273 = int32(5)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
			F__ZN5mtr_t6commitEv(m, l0+int32(8))
			mBase = m.M
			v278 = m.ExcPending
			if v278 != 0 {
				return
			} else {
				return
			}
		} else {
			v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 1))))
			if v263 == int32(1) {
				F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, l0)
				mBase = m.M
				v267 = m.ExcPending
				if v267 != 0 {
					return
				} else {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, l0)
				mBase = m.M
				v269 = m.ExcPending
				if v269 != 0 {
					return
				} else {
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
					v273 = int32(5)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 51, 1))) = uint8(v273)
					F__ZN5mtr_t6commitEv(m, l0+int32(8))
					mBase = m.M
					v278 = m.ExcPending
					if v278 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
