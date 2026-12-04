package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217moneypunct_bynameIcLb0EED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16509856)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	if v21 < int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v25 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v29 == int32(0) {
			} else {
				v33 = F_malloc_usable_size(m, v25)
				mBase = m.M
				v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
			}
		}
		F_dlfree(m, v25)
		mBase = m.M
	} else {
	}
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
	if v38 < int32(0) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v42 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v42)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v42)
		mBase = m.M
	} else {
	}
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v55 < int32(0) {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v59 == int32(0) {
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v63 == int32(0) {
			} else {
				v67 = F_malloc_usable_size(m, v59)
				mBase = m.M
				v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
			}
		}
		F_dlfree(m, v59)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__217moneypunct_bynameIcLb1EE4initEPKc(m *base.Module, l0 int32, l1 int32) {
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v208 int64
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int64
	_ = v259
	var v264 int32
	_ = v264
	var v265 int64
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int64
	_ = v288
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = F___newlocale(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v10
		if v10 == int32(0) {
			v17 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v8+int32(4), l1)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				v264 = int32(m.ExcTag)
				v265 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
				mBase = m.M
				v271 = m.ExcPending
				if v271 != 0 {
				} else {
					{
						m.ExcTag = uint32(v264)
						m.ExcVals[0] = uint64(v265)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v8+int32(16), int32(8919831), v17)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					v55 = int32(m.ExcTag)
					v56 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))))
					if v59 < int32(0) {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						if v63 == int32(0) {
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v67 == int32(0) {
							} else {
								v71 = F_malloc_usable_size(m, v63)
								mBase = m.M
								v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
							}
						}
						F_dlfree(m, v63)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v55)
						m.ExcVals[0] = uint64(v56)
						m.ExcPending = 1
					}
					v264 = int32(m.ExcTag)
					v265 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
					} else {
						{
							m.ExcTag = uint32(v264)
							m.ExcVals[0] = uint64(v265)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
					if v27 < int32(0) {
						v30 = v24
					} else {
						v30 = v8 + int32(16)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v30)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						v33 = int32(m.ExcTag)
						v34 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
						if v37 < int32(0) {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
							if v41 == int32(0) {
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v45 == int32(0) {
								} else {
									v49 = F_malloc_usable_size(m, v41)
									mBase = m.M
									v52 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v49))
								}
							}
							F_dlfree(m, v41)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v33)
							m.ExcVals[0] = uint64(v34)
							m.ExcPending = 1
						}
						v55 = int32(m.ExcTag)
						v56 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 11, 1))))
						if v59 < int32(0) {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							if v63 == int32(0) {
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v67 == int32(0) {
								} else {
									v71 = F_malloc_usable_size(m, v63)
									mBase = m.M
									v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
								}
							}
							F_dlfree(m, v63)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
						v264 = int32(m.ExcTag)
						v265 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
						mBase = m.M
						v271 = m.ExcPending
						if v271 != 0 {
						} else {
							{
								m.ExcTag = uint32(v264)
								m.ExcVals[0] = uint64(v265)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
			if v10 != 0 {
				if v10 == int32(-1) {
					v84 = int32(18772168)
				} else {
					v84 = v10
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v84
			} else {
			}
			v86 = int32(-1)
			if v79 != 0 {
				v88 = v79
			} else {
				v88 = v86
			}
			if v88 == int32(18772168) {
				v91 = v86
			} else {
				v91 = v88
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v91
			if v91 != 0 {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
				if v91 != 0 {
					if v91 == int32(-1) {
						v100 = int32(18772168)
					} else {
						v100 = v91
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v100
				} else {
				}
			} else {
			}
			v112 = l0 + int32(8)
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501796, 0, 4)))
			v115 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, v112, v114, v10)
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
				v264 = int32(m.ExcTag)
				v265 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
				mBase = m.M
				v271 = m.ExcPending
				if v271 != 0 {
				} else {
					{
						m.ExcTag = uint32(v264)
						m.ExcVals[0] = uint64(v265)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v115 == int32(0) {
					v119 = int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v119)
				} else {
				}
				v122 = l0 + int32(9)
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501800, 0, 4)))
				v125 = F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m, v122, v124, v10)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					v264 = int32(m.ExcTag)
					v265 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
					mBase = m.M
					v271 = m.ExcPending
					if v271 != 0 {
					} else {
						{
							m.ExcTag = uint32(v264)
							m.ExcVals[0] = uint64(v265)
							m.ExcPending = 1
						}
					}
					return
				} else {
					if v125 == int32(0) {
						v129 = int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v129)
					} else {
					}
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501804, 0, 4)))
					v135 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(12), v134)
					mBase = m.M
					v136 = m.ExcPending
					if v136 != 0 {
						v264 = int32(m.ExcTag)
						v265 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
						mBase = m.M
						v271 = m.ExcPending
						if v271 != 0 {
						} else {
							{
								m.ExcTag = uint32(v264)
								m.ExcVals[0] = uint64(v265)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v138 = l0 + int32(24)
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501788, 0, 4)))
						v141 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v138, v140)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							v264 = int32(m.ExcTag)
							v265 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
							mBase = m.M
							v271 = m.ExcPending
							if v271 != 0 {
							} else {
								{
									m.ExcTag = uint32(v264)
									m.ExcVals[0] = uint64(v265)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16501816, 0, 1))))
							if v144 != int32(127) {
								v148 = v144
							} else {
								v148 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = base.I32_extend8_s(v148)
							v152 = l0 + int32(36)
							v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
							if v154 == int32(0) {
								v157 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
								if v157 < int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(2)
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v165 = v162
								} else {
									v163 = int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))) = uint8(v163)
									v165 = v152
								}
								v166 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2, 1))) = uint8(v166)
								v168 = int32(10536)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 2))) = uint16(v168)
								v176 = l0 + int32(48)
								v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
								if v178 == int32(0) {
									v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
									if v181 < int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(2)
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v189 = v186
									} else {
										v187 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))) = uint8(v187)
										v189 = v176
									}
									v190 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 2, 1))) = uint8(v190)
									v192 = int32(10536)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 2))) = uint16(v192)
									v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
									if int32(0) <= v199 {
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v206
										v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v208
										v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
										v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
										v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
										F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
										mBase = m.M
										v228 = m.ExcPending
										if v228 != 0 {
											v240 = int32(m.ExcTag)
											v241 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
											if v244 < int32(0) {
												v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
												v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
												if v248 == int32(0) {
												} else {
													v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v252 == int32(0) {
													} else {
														v256 = F_malloc_usable_size(m, v248)
														mBase = m.M
														v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
													}
												}
												F_dlfree(m, v248)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v240)
												m.ExcVals[0] = uint64(v241)
												m.ExcPending = 1
											}
											v264 = int32(m.ExcTag)
											v265 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
											} else {
												{
													m.ExcTag = uint32(v264)
													m.ExcVals[0] = uint64(v265)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
											v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
											v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
											F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
											mBase = m.M
											v239 = m.ExcPending
											if v239 != 0 {
												v240 = int32(m.ExcTag)
												v241 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
												if v244 < int32(0) {
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
													if v248 == int32(0) {
													} else {
														v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v252 == int32(0) {
														} else {
															v256 = F_malloc_usable_size(m, v248)
															mBase = m.M
															v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
														}
													}
													F_dlfree(m, v248)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v240)
													m.ExcVals[0] = uint64(v241)
													m.ExcPending = 1
												}
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
												if v273 < int32(0) {
													v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
													v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
													if v277 == int32(0) {
													} else {
														v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v281 == int32(0) {
														} else {
															v285 = F_malloc_usable_size(m, v277)
															mBase = m.M
															v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
														}
													}
													F_dlfree(m, v277)
													mBase = m.M
												} else {
												}
												if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
													F_dlfree(m, v10)
													mBase = m.M
												} else {
												}
												m.G0 = v8 + int32(32)
												return
											}
										}
									} else {
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v8+int32(16), v212, v213)
										mBase = m.M
										v215 = m.ExcPending
										if v215 != 0 {
											v264 = int32(m.ExcTag)
											v265 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
											} else {
												{
													m.ExcTag = uint32(v264)
													m.ExcVals[0] = uint64(v265)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
											v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
											v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
											F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
											mBase = m.M
											v228 = m.ExcPending
											if v228 != 0 {
												v240 = int32(m.ExcTag)
												v241 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
												if v244 < int32(0) {
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
													if v248 == int32(0) {
													} else {
														v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v252 == int32(0) {
														} else {
															v256 = F_malloc_usable_size(m, v248)
															mBase = m.M
															v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
														}
													}
													F_dlfree(m, v248)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v240)
													m.ExcVals[0] = uint64(v241)
													m.ExcPending = 1
												}
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
												v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
												v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v273 < int32(0) {
														v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v277 == int32(0) {
														} else {
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v281 == int32(0) {
															} else {
																v285 = F_malloc_usable_size(m, v277)
																mBase = m.M
																v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
															}
														}
														F_dlfree(m, v277)
														mBase = m.M
													} else {
													}
													if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
														F_dlfree(m, v10)
														mBase = m.M
													} else {
													}
													m.G0 = v8 + int32(32)
													return
												}
											}
										}
									}
								} else {
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501812, 0, 4)))
									v196 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v176, v195)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										v264 = int32(m.ExcTag)
										v265 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
										mBase = m.M
										v271 = m.ExcPending
										if v271 != 0 {
										} else {
											{
												m.ExcTag = uint32(v264)
												m.ExcVals[0] = uint64(v265)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
										if int32(0) <= v199 {
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v206
											v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v208
											v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
											v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
											v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
											F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
											mBase = m.M
											v228 = m.ExcPending
											if v228 != 0 {
												v240 = int32(m.ExcTag)
												v241 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
												if v244 < int32(0) {
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
													if v248 == int32(0) {
													} else {
														v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v252 == int32(0) {
														} else {
															v256 = F_malloc_usable_size(m, v248)
															mBase = m.M
															v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
														}
													}
													F_dlfree(m, v248)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v240)
													m.ExcVals[0] = uint64(v241)
													m.ExcPending = 1
												}
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
												v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
												v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v273 < int32(0) {
														v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v277 == int32(0) {
														} else {
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v281 == int32(0) {
															} else {
																v285 = F_malloc_usable_size(m, v277)
																mBase = m.M
																v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
															}
														}
														F_dlfree(m, v277)
														mBase = m.M
													} else {
													}
													if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
														F_dlfree(m, v10)
														mBase = m.M
													} else {
													}
													m.G0 = v8 + int32(32)
													return
												}
											}
										} else {
											v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v8+int32(16), v212, v213)
											mBase = m.M
											v215 = m.ExcPending
											if v215 != 0 {
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
												v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
												v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
												mBase = m.M
												v228 = m.ExcPending
												if v228 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
													v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
													v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
													F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														v240 = int32(m.ExcTag)
														v241 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v244 < int32(0) {
															v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v248 == int32(0) {
															} else {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v252 == int32(0) {
																} else {
																	v256 = F_malloc_usable_size(m, v248)
																	mBase = m.M
																	v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
																}
															}
															F_dlfree(m, v248)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v240)
															m.ExcVals[0] = uint64(v241)
															m.ExcPending = 1
														}
														v264 = int32(m.ExcTag)
														v265 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
														mBase = m.M
														v271 = m.ExcPending
														if v271 != 0 {
														} else {
															{
																m.ExcTag = uint32(v264)
																m.ExcVals[0] = uint64(v265)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v273 < int32(0) {
															v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v277 == int32(0) {
															} else {
																v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v281 == int32(0) {
																} else {
																	v285 = F_malloc_usable_size(m, v277)
																	mBase = m.M
																	v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
																}
															}
															F_dlfree(m, v277)
															mBase = m.M
														} else {
														}
														if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
															F_dlfree(m, v10)
															mBase = m.M
														} else {
														}
														m.G0 = v8 + int32(32)
														return
													}
												}
											}
										}
									}
								}
							} else {
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501808, 0, 4)))
								v172 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v152, v171)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
									v264 = int32(m.ExcTag)
									v265 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
									mBase = m.M
									v271 = m.ExcPending
									if v271 != 0 {
									} else {
										{
											m.ExcTag = uint32(v264)
											m.ExcVals[0] = uint64(v265)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v176 = l0 + int32(48)
									v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
									if v178 == int32(0) {
										v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
										if v181 < int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(2)
											v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
											v189 = v186
										} else {
											v187 = int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))) = uint8(v187)
											v189 = v176
										}
										v190 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 2, 1))) = uint8(v190)
										v192 = int32(10536)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 2))) = uint16(v192)
										v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
										if int32(0) <= v199 {
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v206
											v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v208
											v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
											v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
											v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
											F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
											mBase = m.M
											v228 = m.ExcPending
											if v228 != 0 {
												v240 = int32(m.ExcTag)
												v241 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
												if v244 < int32(0) {
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
													v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
													if v248 == int32(0) {
													} else {
														v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v252 == int32(0) {
														} else {
															v256 = F_malloc_usable_size(m, v248)
															mBase = m.M
															v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
														}
													}
													F_dlfree(m, v248)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v240)
													m.ExcVals[0] = uint64(v241)
													m.ExcPending = 1
												}
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
												v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
												v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
												mBase = m.M
												v239 = m.ExcPending
												if v239 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v273 < int32(0) {
														v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v277 == int32(0) {
														} else {
															v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v281 == int32(0) {
															} else {
																v285 = F_malloc_usable_size(m, v277)
																mBase = m.M
																v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
															}
														}
														F_dlfree(m, v277)
														mBase = m.M
													} else {
													}
													if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
														F_dlfree(m, v10)
														mBase = m.M
													} else {
													}
													m.G0 = v8 + int32(32)
													return
												}
											}
										} else {
											v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
											F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v8+int32(16), v212, v213)
											mBase = m.M
											v215 = m.ExcPending
											if v215 != 0 {
												v264 = int32(m.ExcTag)
												v265 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v8
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
												mBase = m.M
												v271 = m.ExcPending
												if v271 != 0 {
												} else {
													{
														m.ExcTag = uint32(v264)
														m.ExcVals[0] = uint64(v265)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
												v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
												v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
												mBase = m.M
												v228 = m.ExcPending
												if v228 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
													v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
													v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
													F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														v240 = int32(m.ExcTag)
														v241 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v244 < int32(0) {
															v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v248 == int32(0) {
															} else {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v252 == int32(0) {
																} else {
																	v256 = F_malloc_usable_size(m, v248)
																	mBase = m.M
																	v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
																}
															}
															F_dlfree(m, v248)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v240)
															m.ExcVals[0] = uint64(v241)
															m.ExcPending = 1
														}
														v264 = int32(m.ExcTag)
														v265 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
														mBase = m.M
														v271 = m.ExcPending
														if v271 != 0 {
														} else {
															{
																m.ExcTag = uint32(v264)
																m.ExcVals[0] = uint64(v265)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v273 < int32(0) {
															v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v277 == int32(0) {
															} else {
																v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v281 == int32(0) {
																} else {
																	v285 = F_malloc_usable_size(m, v277)
																	mBase = m.M
																	v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
																}
															}
															F_dlfree(m, v277)
															mBase = m.M
														} else {
														}
														if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
															F_dlfree(m, v10)
															mBase = m.M
														} else {
														}
														m.G0 = v8 + int32(32)
														return
													}
												}
											}
										}
									} else {
										v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16501812, 0, 4)))
										v196 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, v176, v195)
										mBase = m.M
										v197 = m.ExcPending
										if v197 != 0 {
											v264 = int32(m.ExcTag)
											v265 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
											mBase = m.M
											v271 = m.ExcPending
											if v271 != 0 {
											} else {
												{
													m.ExcTag = uint32(v264)
													m.ExcVals[0] = uint64(v265)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
											if int32(0) <= v199 {
												v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v206
												v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v208
												v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
												v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
												v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
												F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
												mBase = m.M
												v228 = m.ExcPending
												if v228 != 0 {
													v240 = int32(m.ExcTag)
													v241 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
													if v244 < int32(0) {
														v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
														v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
														if v248 == int32(0) {
														} else {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v252 == int32(0) {
															} else {
																v256 = F_malloc_usable_size(m, v248)
																mBase = m.M
																v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
															}
														}
														F_dlfree(m, v248)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v240)
														m.ExcVals[0] = uint64(v241)
														m.ExcPending = 1
													}
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
													v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
													v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
													F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
													mBase = m.M
													v239 = m.ExcPending
													if v239 != 0 {
														v240 = int32(m.ExcTag)
														v241 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v244 < int32(0) {
															v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v248 == int32(0) {
															} else {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v252 == int32(0) {
																} else {
																	v256 = F_malloc_usable_size(m, v248)
																	mBase = m.M
																	v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
																}
															}
															F_dlfree(m, v248)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v240)
															m.ExcVals[0] = uint64(v241)
															m.ExcPending = 1
														}
														v264 = int32(m.ExcTag)
														v265 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
														mBase = m.M
														v271 = m.ExcPending
														if v271 != 0 {
														} else {
															{
																m.ExcTag = uint32(v264)
																m.ExcVals[0] = uint64(v265)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v273 < int32(0) {
															v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v277 == int32(0) {
															} else {
																v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v281 == int32(0) {
																} else {
																	v285 = F_malloc_usable_size(m, v277)
																	mBase = m.M
																	v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
																}
															}
															F_dlfree(m, v277)
															mBase = m.M
														} else {
														}
														if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
															F_dlfree(m, v10)
															mBase = m.M
														} else {
														}
														m.G0 = v8 + int32(32)
														return
													}
												}
											} else {
												v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
												F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v8+int32(16), v212, v213)
												mBase = m.M
												v215 = m.ExcPending
												if v215 != 0 {
													v264 = int32(m.ExcTag)
													v265 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v8
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
													mBase = m.M
													v271 = m.ExcPending
													if v271 != 0 {
													} else {
														{
															m.ExcTag = uint32(v264)
															m.ExcVals[0] = uint64(v265)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v222 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501824, 0, 1))))
													v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501825, 0, 1))))
													v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501828, 0, 1))))
													F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0-int32(-64), v8+int32(16), int32(1), v222, v224, v226)
													mBase = m.M
													v228 = m.ExcPending
													if v228 != 0 {
														v240 = int32(m.ExcTag)
														v241 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
														if v244 < int32(0) {
															v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
															v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
															if v248 == int32(0) {
															} else {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v252 == int32(0) {
																} else {
																	v256 = F_malloc_usable_size(m, v248)
																	mBase = m.M
																	v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
																}
															}
															F_dlfree(m, v248)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v240)
															m.ExcVals[0] = uint64(v241)
															m.ExcPending = 1
														}
														v264 = int32(m.ExcTag)
														v265 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v8
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
														mBase = m.M
														v271 = m.ExcPending
														if v271 != 0 {
														} else {
															{
																m.ExcTag = uint32(v264)
																m.ExcVals[0] = uint64(v265)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501826, 0, 1))))
														v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501827, 0, 1))))
														v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16501829, 0, 1))))
														F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v138, int32(1), v233, v235, v237)
														mBase = m.M
														v239 = m.ExcPending
														if v239 != 0 {
															v240 = int32(m.ExcTag)
															v241 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v8
															v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
															if v244 < int32(0) {
																v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
																v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
																if v248 == int32(0) {
																} else {
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																	if v252 == int32(0) {
																	} else {
																		v256 = F_malloc_usable_size(m, v248)
																		mBase = m.M
																		v259 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v256))
																	}
																}
																F_dlfree(m, v248)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v240)
																m.ExcVals[0] = uint64(v241)
																m.ExcPending = 1
															}
															v264 = int32(m.ExcTag)
															v265 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v8
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v8+int32(28))
															mBase = m.M
															v271 = m.ExcPending
															if v271 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v264)
																	m.ExcVals[0] = uint64(v265)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 27, 1))))
															if v273 < int32(0) {
																v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
																v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
																if v277 == int32(0) {
																} else {
																	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																	if v281 == int32(0) {
																	} else {
																		v285 = F_malloc_usable_size(m, v277)
																		mBase = m.M
																		v288 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v285))
																	}
																}
																F_dlfree(m, v277)
																mBase = m.M
															} else {
															}
															if base.B2i32(v10 != int32(0))&base.B2i32(v10 != int32(8962632))&base.B2i32(v10 != int32(8962656))&base.B2i32(v10 != int32(27464304))&base.B2i32(v10 != int32(27464328)) != 0 {
																F_dlfree(m, v10)
																mBase = m.M
															} else {
															}
															m.G0 = v8 + int32(32)
															return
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
			}
		}
	}
}
func F__ZNSt3__217moneypunct_bynameIwLb0EED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16510064)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 63, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))))
	if v21 < int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if v25 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v29 == int32(0) {
			} else {
				v33 = F_malloc_usable_size(m, v25)
				mBase = m.M
				v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
			}
		}
		F_dlfree(m, v25)
		mBase = m.M
	} else {
	}
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v38 < int32(0) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v42 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v42)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v42)
		mBase = m.M
	} else {
	}
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v55 < int32(0) {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v59 == int32(0) {
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v63 == int32(0) {
			} else {
				v67 = F_malloc_usable_size(m, v59)
				mBase = m.M
				v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
			}
		}
		F_dlfree(m, v59)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZNSt3__217moneypunct_bynameIwLb1EED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16510168)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 63, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))))
	if v21 < int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if v25 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v29 == int32(0) {
			} else {
				v33 = F_malloc_usable_size(m, v25)
				mBase = m.M
				v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
			}
		}
		F_dlfree(m, v25)
		mBase = m.M
	} else {
	}
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v38 < int32(0) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v42 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v42)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v42)
		mBase = m.M
	} else {
	}
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v55 < int32(0) {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v59 == int32(0) {
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v63 == int32(0) {
			} else {
				v67 = F_malloc_usable_size(m, v59)
				mBase = m.M
				v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
			}
		}
		F_dlfree(m, v59)
		mBase = m.M
	} else {
	}
	return l0
}
