package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27500977, 0, 1))))
	if v14 == v3 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(8668128)
		F_my_error(m, int32(1815), int32(0), v9+int32(16))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v317 = int32(1)
			m.G0 = v9 + int32(32)
			return v317
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(2)
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v39)
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))) = uint8(v41)
		v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))) = uint8(v43)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v45
		v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v47)
		v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 8))) = v49
		v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 18, 8))) = v51
		v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 26, 8))) = v53
		v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 34, 8))) = v55
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500968, 0, 4)))
		v60 = v58 - int32(42)
		if v60 != 0 {
			base.MemoryFill(m, v38+int32(42), int32(0), v60)
		} else {
		}
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
		v67 = v38 + v66
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v70 = v68 + int32(1)
		if base.Ui32(v58+v70+int32(2)) <= base.Ui32(v66) {
			v75 = v38 + v58
			v77 = v75 + int32(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v68)
			if v68 == int32(0) {
			} else {
				if v68 == int32(0) {
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					base.MemoryCopy(m, v77, v83, v68)
				}
			}
			v88 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v68+int32(2))), 0, 1))) = uint8(v88)
			v92 = v77 + v70
		} else {
			v92 = v67
		}
		v94 = v92 + int32(2)
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v98 = v94 + v95 + int32(1)
		if base.Ui32(v98) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))) = uint16(v95)
			if v95 == int32(0) {
			} else {
				if v95 == int32(0) {
				} else {
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					base.MemoryCopy(m, v94, v105, v95)
				}
			}
			v110 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v92+int32(2))), 0, 1))) = uint8(v110)
			v112 = v98
		} else {
			v112 = v67
		}
		v114 = v112 + int32(2)
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v118 = v114 + v115 + int32(1)
		if base.Ui32(v118) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v115)
			if v115 == int32(0) {
			} else {
				if v115 == int32(0) {
				} else {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					base.MemoryCopy(m, v114, v125, v115)
				}
			}
			v130 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v112+int32(2))), 0, 1))) = uint8(v130)
			v132 = v118
		} else {
			v132 = v67
		}
		v134 = v132 + int32(2)
		v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v138 = v134 + v135 + int32(1)
		if base.Ui32(v138) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 2))) = uint16(v135)
			if v135 == int32(0) {
			} else {
				if v135 == int32(0) {
				} else {
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					base.MemoryCopy(m, v134, v145, v135)
				}
			}
			v150 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v132+int32(2))), 0, 1))) = uint8(v150)
			v152 = v138
		} else {
			v152 = v67
		}
		v154 = v152 + int32(2)
		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v158 = v154 + v155 + int32(1)
		if base.Ui32(v158) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))) = uint16(v155)
			if v155 == int32(0) {
			} else {
				if v155 == int32(0) {
				} else {
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					base.MemoryCopy(m, v154, v165, v155)
				}
			}
			v170 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v152+int32(2))), 0, 1))) = uint8(v170)
			v172 = v158
		} else {
			v172 = v67
		}
		v174 = v172 + int32(2)
		v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v178 = v174 + v175 + int32(1)
		if base.Ui32(v178) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))) = uint16(v175)
			if v175 == int32(0) {
			} else {
				if v175 == int32(0) {
				} else {
					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					base.MemoryCopy(m, v174, v185, v175)
				}
			}
			v190 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v172+int32(2))), 0, 1))) = uint8(v190)
			v192 = v178
		} else {
			v192 = v67
		}
		v194 = v192 + int32(2)
		v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v198 = v194 + v195 + int32(1)
		if base.Ui32(v198) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))) = uint16(v195)
			if v195 == int32(0) {
			} else {
				if v195 == int32(0) {
				} else {
					v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					base.MemoryCopy(m, v194, v205, v195)
				}
			}
			v210 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v192+int32(2))), 0, 1))) = uint8(v210)
			v212 = v198
		} else {
			v212 = v67
		}
		v214 = v212 + int32(2)
		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v218 = v214 + v215 + int32(1)
		if base.Ui32(v218) <= base.Ui32(v67) {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 2))) = uint16(v215)
			if v215 == int32(0) {
			} else {
				if v215 == int32(0) {
				} else {
					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					base.MemoryCopy(m, v214, v225, v215)
				}
			}
			v230 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v212+int32(2))), 0, 1))) = uint8(v230)
			v232 = v218
		} else {
			v232 = v67
		}
		v233 = v67 - v232
		if v233 != 0 {
			base.MemoryFill(m, v232, int32(0), v233)
		} else {
		}
		v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4)))
		v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
		if v239 == int32(0) {
			v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414676, 0, 4)))
			v244 = int32(16)
			v246 = F_my_malloc(m, v244, v244)
			mBase = m.M
			v247 = m.ExcPending
			if v247 != 0 {
				return int32(0)
			} else {
				if v246 == int32(0) {
					F__Z15sql_print_errorPKcz(m, int32(8437761), int32(0))
					mBase = m.M
					v311 = m.ExcPending
					if v311 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						v317 = int32(1)
						m.G0 = v9 + int32(32)
						return v317
					}
				} else {
					v250 = int32(27500964)
					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500964, 0, 4)))
					v254 = v252 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500964, 0, 4))) = v254
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4))) = v254
					v260 = v246
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v237
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v260
					if v237 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = v260
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v260
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
					v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
					v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
					v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
					v281 = F_my_pwrite(m, v272, v274, v276, base.I64_extend_i32_u(v276*v277), int32(20))
					mBase = m.M
					v282 = m.ExcPending
					if v282 != 0 {
						return int32(0)
					} else {
						if v281 == int32(0) {
							v317 = int32(0)
							m.G0 = v9 + int32(32)
							return v317
						} else {
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v286
							F__Z15sql_print_errorPKcz(m, int32(8429393), v9)
							mBase = m.M
							v290 = m.ExcPending
							if v290 != 0 {
								return int32(0)
							} else {
								v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
								v293 = int32(27500952)
								v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v294
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v291
								v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
								if v298 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4))) = v292
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v292
								}
								if v292 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = v298
								} else {
								}
								v303 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v303
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								v317 = v303
								m.G0 = v9 + int32(32)
								return v317
							}
						}
					}
				}
			}
		} else {
			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v258
			v260 = v239
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v237
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v260
			if v237 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = v260
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v260
			v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
			v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500948, 0, 4)))
			v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
			v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
			v281 = F_my_pwrite(m, v272, v274, v276, base.I64_extend_i32_u(v276*v277), int32(20))
			mBase = m.M
			v282 = m.ExcPending
			if v282 != 0 {
				return int32(0)
			} else {
				if v281 == int32(0) {
					v317 = int32(0)
					m.G0 = v9 + int32(32)
					return v317
				} else {
					v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v286
					F__Z15sql_print_errorPKcz(m, int32(8429393), v9)
					mBase = m.M
					v290 = m.ExcPending
					if v290 != 0 {
						return int32(0)
					} else {
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
						v293 = int32(27500952)
						v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v294
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v291
						v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4)))
						if v298 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 4, 4))) = v292
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v292
						}
						if v292 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = v298
						} else {
						}
						v303 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v303
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
						v317 = v303
						m.G0 = v9 + int32(32)
						return v317
					}
				}
			}
		}
	}
}
func F__Z19dict_stats_shutdownv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569628, 0, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569628, 0, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569628, 0, 4))) = int32(0)
		return
	}
}
func F__Z19fil_space_get_by_idj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741608, 0, 4)))
	v7 = base.I32_rem_u_s(l0, v6)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v7<<(uint(int32(2))%32))), 0, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v11
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(32))), 0, 4)))
	if l0 == v16 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v13
L7:
	;
	goto L8
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	if v19 != 0 {
		v13 = v19
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v96 int64
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v148 int64
	_ = v148
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 588, 4)))
	if base.Ui32(v16) <= base.Ui32(v14) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v212
L2:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 100, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))) = uint16(v124)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if int32(2) <= v126 {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v47 = F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string(m, l1, l2)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L9
	}
L5:
	;
	v20 = v14 << (uint(int32(2)) % 32)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21)), 0, 4)))
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8)))
	v26 = int64(32)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v24), base.I32_wrap_i64(int64(base.Ui64(v24)>>(uint(v26)%64))), base.I32_wrap_i64(v29), base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(v26)%64))), int32(0))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v38 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v20)), 0, 4)))
	v51 = v44
	goto L3
L9:
	;
	v51 = v47
	goto L3
L10:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 89, 1))))
	if v52 == int32(3) {
		v212 = v6
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if l3 == int32(0) {
		v212 = v6
		goto L1
	} else {
		goto L25
	}
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	switch v55 {
	case 0, 2:
		v122 = v51
		goto L2
	default:
		goto L14
	}
L14:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 99, 1))))
	if v56&int32(24) == int32(0) {
		v87 = v52
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v87&int32(255) != int32(2) {
		v122 = v51
		goto L2
	} else {
		goto L24
	}
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 776, 4)))
	if v63 != int32(1) {
		v87 = v52
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v66&int32(64) == int32(0) {
		v87 = v52
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4080, 4)))
	if v72 != 0 {
		v87 = v52
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if base.Ui32(int32(30)) < base.Ui32(v73) {
		v87 = v52
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if int32(1)<<(uint(v73)%32)&int32(1073741920) == int32(0) {
		v87 = v52
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v82 = F__Z26is_set_timestamp_forbiddenP3THD(m, l0)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v82 == int32(0) {
		v122 = v51
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 89, 1))))
	v87 = v86
	goto L15
L24:
	;
	v212 = v6
	goto L1
L25:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v96), base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(int64(32))%64))), int32(8665679), int32(6), int32(0))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	if v107 != 0 {
		v212 = v6
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 680, 4)))
	if v110 == int32(0) {
		v212 = v6
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v110<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v122 = v119
	goto L2
L29:
	;
	v212 = v122
	goto L1
L30:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v129 & v130
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 100, 2))))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v134 == int32(2) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 526, 1))))
	if v200 != int32(1) {
		goto L29
	} else {
		goto L43
	}
L33:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 464, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 464, 4))) = v194 + int32(1)
	goto L32
L34:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v145 = v140 + int32(base.Ui32(v133)>>(uint(int32(3))%32))&int32(536870904)
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	v148 = base.I64_extend_i32_u(v133)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v146 | int64(1)<<(uint(v148)%64)
	goto L37
L35:
	;
	goto L36
L36:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v178 = v173 + int32(base.Ui32(v133)>>(uint(int32(3))%32))&int32(536870904)
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8)))
	v181 = base.I64_extend_i32_u(v133)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v179 | int64(1)<<(uint(v181)%64)
	goto L41
L37:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v146)>>(uint(v148)%64)))&int32(1) != 0 {
		goto L29
	} else {
		goto L38
	}
L38:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 124, 4)))
	if v156 == int32(0) {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4)))
	v160 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v160
	v168 = m.T0[v163].(func(*base.Module, int32, int32, int32, int32) int32)(m, v159, v12, int32(0), int32(1))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	goto L33
L41:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v179)>>(uint(v181)%64)))&int32(1) == int32(0) {
		goto L33
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9948, 4))) = v122
	goto L29
L43:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 96, 4))) = v203 | int32(262144)
	goto L29
}
func F__Z19mysql_rename_tablesP3THDP10TABLE_LISTbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262, v262__h uint64
	_, _ = v262, v262__h
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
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
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int64
	_ = v545
	var v547 int64
	_ = v547
	var v549 int64
	_ = v549
	var v551 int64
	_ = v551
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v575 int64
	_ = v575
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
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
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int64
	_ = v685
	var v686 int32
	_ = v686
	var v693 int64
	_ = v693
	var v707 int64
	_ = v707
	var v711 int32
	_ = v711
	var v715 int64
	_ = v715
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v741 int32
	_ = v741
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v887 int32
	_ = v887
	var v888 int64
	_ = v888
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v904 int32
	_ = v904
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v923 int32
	_ = v923
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int64
	_ = v967
	var v971 int32
	_ = v971
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int64
	_ = v976
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v1001 int32
	_ = v1001
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1038 int32
	_ = v1038
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1151 int32
	_ = v1151
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1167 int32
	_ = v1167
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(960)
	m.G0 = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 8))) = int64(0)
	v28, v28__h = 0x100caa8, 0x0
	base.Simd_p_v128_store(m, v24, int32(144), v28, v28__h)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v33 == v5 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v24 + int32(960)
	return v1167
L2:
	;
	F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L7
	} else {
		goto L9
	}
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v36&int32(1) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 768, 4)))
	F_my_message(m, int32(1192), v44, int32(0))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v1167 = int32(1)
	goto L1
L9:
	;
	v54 = int32(0)
	switch int32(1) {
	case 0:
		goto L14
	case 1:
		goto L13
	default:
		v85 = v54
		goto L12
	}
L10:
	;
	v253 = int32(1)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v257 = int32(0)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v260 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, l0, v254+int32(3528), l1, v257, v258, v257)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L7
	} else {
		goto L55
	}
L11:
	;
	if v87 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v87 = v85
	goto L11
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
	if v72 == int32(0) {
		v85 = v54
		goto L12
	} else {
		goto L17
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
	if v58 == int32(0) {
		v85 = v54
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v62 == int32(0) {
		v85 = v54
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
	v87 = int32(base.Ui32(v66&int32(4)) >> (uint(int32(2)) % 32))
	goto L11
L17:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397812, 0, 1))))
	if v76 == int32(0) {
		v85 = v54
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
	v85 = int32(base.Ui32(v80&int32(4)) >> (uint(int32(2)) % 32))
	goto L12
L19:
	;
	v91 = int32(0)
	switch v91 {
	case 0:
		goto L25
	case 1:
		goto L24
	default:
		v122 = v91
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if l1 != 0 {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	if v124 == int32(0) {
		goto L10
	} else {
		goto L30
	}
L23:
	;
	v124 = v122
	goto L22
L24:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
	if v109 == int32(0) {
		v122 = v91
		goto L23
	} else {
		goto L28
	}
L25:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
	if v95 == int32(0) {
		v122 = v91
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v99 == int32(0) {
		v122 = v91
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
	v124 = int32(base.Ui32(v103&int32(4)) >> (uint(int32(2)) % 32))
	goto L22
L28:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397812, 0, 1))))
	if v113 == int32(0) {
		v122 = v91
		goto L23
	} else {
		goto L29
	}
L29:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
	v122 = int32(base.Ui32(v117&int32(4)) >> (uint(int32(2)) % 32))
	goto L23
L30:
	;
	goto L21
L31:
	;
	v132 = l1
	v136 = v5
	goto L34
L32:
	;
	v200 = v5
	v212 = int32(0)
	goto L33
L33:
	;
	if v212|v200 == int32(0) {
		goto L10
	} else {
		goto L49
	}
L34:
	;
	v150 = F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m, v132, int32(1), int32(0))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L7
	} else {
		goto L36
	}
L35:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 196, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	v200 = v188
	v212 = v189
	goto L33
L36:
	;
	if v150 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v156 = v150<<(uint(int32(2))%32) + v24 + int32(188)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v157 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v187 != 0 {
		v132 = v187
		v136 = v136 ^ int32(1)
		goto L34
	} else {
		goto L48
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v181
	goto L39
L41:
	;
	if v136 != 0 {
		v181 = int32(0)
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4)))
	if v136 == int32(0) {
		v181 = v169
		goto L40
	} else {
		goto L46
	}
L44:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4))) = v159
	F_my_error(m, int32(1581), int32(0), v24+int32(128))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L7
	} else {
		goto L45
	}
L45:
	;
	v1167 = int32(1)
	goto L1
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v169
	F_my_error(m, int32(1581), int32(0), v24+int32(112))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	v1167 = int32(1)
	goto L1
L48:
	;
	goto L35
L49:
	;
	if v212 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v212
	F_my_error(m, int32(1581), int32(0), v24)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v200
	F_my_error(m, int32(1581), int32(0), v24+int32(16))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L7
	} else {
		goto L54
	}
L53:
	;
	v1167 = int32(1)
	goto L1
L54:
	;
	v1167 = int32(1)
	goto L1
L55:
	;
	if v260 != 0 {
		v1167 = v253
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v262, v262__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(176), v262, v262__h)
	v266 = v24 + int32(144)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v268 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 228, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4))) = v24 + int32(228)
	if l1 != 0 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4))) = v268
	goto L60
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v266
	goto L57
L61:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1120)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1121
	goto L283
L62:
	;
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 228, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 4, 4)))
	if v1047 == int32(0) {
		goto L61
	} else {
		goto L269
	}
L63:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v1029
	goto L266
L64:
	;
	v715 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = v715
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v24+int32(176), v715)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L7
	} else {
		goto L197
	}
L65:
	;
	if l3 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	if l2 != 0 {
		goto L63
	} else {
		goto L196
	}
L68:
	;
	v280 = int32(1024)
	goto L70
L69:
	;
	v280 = int32(0)
	goto L70
L70:
	;
	v284 = v24 + int32(216)
	v286 = v24 + int32(208)
	v292 = l1
	v302 = v5
	v304 = v5
	goto L71
L71:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 244, 4)))
	if v309 != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	if l2 != 0 {
		goto L63
	} else {
		goto L193
	}
L73:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	if v684 != 0 {
		v292 = v684
		v302 = v682
		v304 = v683
		goto L71
	} else {
		goto L192
	}
L74:
	;
	if v328 == int32(0) {
		goto L62
	} else {
		goto L178
	}
L75:
	;
	v337, v337__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v24, int32(200), v337, v337__h)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v343 == int32(2) {
		goto L88
	} else {
		goto L89
	}
L76:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 224, 4)))
	if v310 != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 148, 4)))
	if v311 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	if v314 == int32(0) {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 552, 4)))
	if v317 == int32(0) {
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v322 = F_alloc_root(m, v320, int32(8))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L7
	} else {
		goto L81
	}
L81:
	;
	if v322 == int32(0) {
		goto L62
	} else {
		goto L82
	}
L82:
	;
	goto L83
L83:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v328 = F_alloc_root(m, v326, int32(8))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L7
	} else {
		goto L87
	}
L86:
	;
	goto L74
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	v346 = int32(44)
	goto L90
L89:
	;
	v346 = int32(28)
	goto L90
L90:
	;
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+v346)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8))) = v348
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+v308)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 8))) = v351
	v354 = v292 + int32(20)
	v358 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, v354, v24+int32(200), v284, v24+int32(224), int32(0))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L7
	} else {
		goto L94
	}
L91:
	;
	goto L164
L92:
	;
	v600 = int32(1)
	v604 = v302
	goto L91
L93:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v584
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v586
	F_my_error(m, int32(1146), v280, v24+int32(80))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L7
	} else {
		goto L162
	}
L94:
	;
	if v358 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 224, 4)))
	switch v362 {
	case 0:
		goto L93
	case 1:
		goto L96
	default:
		goto L97
	}
L96:
	;
	v380 = v308 + int32(20)
	v381 = int32(0)
	v384 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, v380, v286, v381, v381, v381)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L7
	} else {
		goto L102
	}
L97:
	;
	v364 = F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m, l0, v362, int32(8779250))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L7
	} else {
		goto L98
	}
L98:
	;
	if v364 == int32(0) {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 20, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 28, 4)))
	F__Z16tdc_remove_tableP3THDPKcS2_(m, l0, v368, v369)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L7
	} else {
		goto L100
	}
L100:
	;
	v372 = int32(0)
	F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m, l0, v372, v354, v24+int32(200), int32(4), v372)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L7
	} else {
		goto L101
	}
L101:
	;
	v682 = v302
	v683 = v304
	goto L73
L102:
	;
	if v384 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = v386
	F_my_error(m, int32(1050), int32(0), v24+int32(48))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L7
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	base.MemoryFill(m, v24+int32(240), int32(0), int32(714))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 224, 4)))
	goto L107
L106:
	;
	goto L62
L107:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	if v401 != int32(126) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v574 = int32(m.ExcTag)
	v575 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN20TRIGGER_RENAME_PARAMD2Ev(m, v24+int32(240))
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L7
	} else {
		goto L161
	}
L110:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 4)))
	v406 = F__Z23error_if_mysql50_prefixPKcj(m, v404, int32(1103))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 20, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 28, 4)))
	F__Z16tdc_remove_tableP3THDPKcS2_(m, l0, v408, v409)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L109
	} else {
		goto L115
	}
L113:
	;
	if v406 != 0 {
		goto L92
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	v413 = v292 + int32(28)
	if v399 != int32(1) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4)))
	v419 = F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m, l0, v24+int32(240), v354, v413, v380)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L109
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	if v473 == int32(126) {
		goto L134
	} else {
		goto L135
	}
L119:
	;
	v425 = int32(base.Ui32(v416&int32(32768))>>(uint(int32(15))%32)) | v302
	v426 = int32(1)
	if v419 != 0 {
		v600 = v426
		v604 = v425
		goto L91
	} else {
		goto L120
	}
L120:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8))) = int64(0)
	v433 = F__Z20ddl_log_rename_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_S5_(m, v24+int32(176), v399, v354, v24+int32(200), v380, v286)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L109
	} else {
		goto L121
	}
L121:
	;
	if v433 != 0 {
		v600 = v426
		v604 = v425
		goto L91
	} else {
		goto L122
	}
L122:
	;
	v438 = F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m, v399, v354, v24+int32(200), v380, v286, v284, int32(20))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L109
	} else {
		goto L124
	}
L123:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7475, 1))))
	v600 = v465
	v604 = int32(base.Ui32(v466&int32(16))>>(uint(int32(4))%32)) | v425
	goto L91
L124:
	;
	if v438 != 0 {
		v465 = v426
		goto L123
	} else {
		goto L125
	}
L125:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, v24+int32(176), int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L109
	} else {
		goto L126
	}
L126:
	;
	v449 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, v24+int32(240), v354, v24+int32(200), v380, v286)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L109
	} else {
		goto L127
	}
L127:
	;
	if v449 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v354, v413, v380, v286)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L109
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v459 = F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m, v399, v380, v286, v354, v24+int32(200), v284, int32(84))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L109
	} else {
		goto L132
	}
L131:
	;
	v465 = int32(0)
	goto L123
L132:
	;
	F__Z21ddl_log_disable_entryP16st_ddl_log_state(m, v24+int32(176))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L109
	} else {
		goto L133
	}
L133:
	;
	v465 = v426
	goto L123
L134:
	;
	v527 = m.G0
	v529 = v527 - int32(128)
	m.G0 = v529
	base.MemoryFill(m, v529+int32(24), int32(0), int32(104))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 120, 4))) = int32(6)
	v539 = v24 + int32(176)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	if v540 != 0 {
		goto L152
	} else {
		goto L153
	}
L135:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 24, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 24, 4)))
	if v476 != v477 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4))) = v515
	F_my_error(m, int32(1450), int32(0), v24-int32(-64))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L109
	} else {
		goto L151
	}
L137:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v514 = v479
	v515 = v480
	goto L136
L138:
	;
	goto L139
L139:
	;
	if v476 == int32(0) {
		goto L134
	} else {
		goto L140
	}
L140:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v485 = int32(0)
	if v476 == v485 {
		v509 = v485
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v509 == int32(0) {
		goto L134
	} else {
		goto L150
	}
L142:
	;
	goto L141
L143:
	;
	v490 = v483
	v491 = v484
	v492 = v476
	goto L144
L144:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))))
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 1))))
	if v496 == v497 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v509 = v496 - v497
	goto L142
L146:
	;
	v499 = int32(1)
	v504 = v492 - v499
	if v504 != 0 {
		v490 = v490 + v499
		v491 = v491 + v499
		v492 = v504
		goto L144
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L145
L149:
	;
	v509 = v485
	goto L142
L150:
	;
	v514 = v484
	v515 = v483
	goto L136
L151:
	;
	goto L92
L152:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	v543 = v541
	goto L154
L153:
	;
	v543 = int32(0)
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 104, 4))) = v543
	v545 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 32, 8))) = v545
	v547 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 8, 8))) = v547
	v549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 40, 8))) = v549
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 16, 8))) = v551
	v555 = F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m, v539, v529+int32(8))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L109
	} else {
		goto L155
	}
L155:
	;
	m.G0 = v529 + int32(128)
	v560 = F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v380, v286, v354, v413)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L109
	} else {
		goto L156
	}
L156:
	;
	if v560 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v600 = int32(0)
	v604 = v302
	goto L91
L158:
	;
	goto L159
L159:
	;
	F__Z21ddl_log_disable_entryP16st_ddl_log_state(m, v24+int32(176))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L109
	} else {
		goto L160
	}
L160:
	;
	goto L92
L161:
	;
	{
		m.ExcTag = uint32(v574)
		m.ExcVals[0] = uint64(v575)
		m.ExcPending = 1
	}
	goto L7
L162:
	;
	if l3 == int32(0) {
		goto L62
	} else {
		goto L163
	}
L163:
	;
	v682 = v302
	v683 = v304
	goto L73
L164:
	;
	F__ZN20TRIGGER_RENAME_PARAM5resetEv(m, v24+int32(240))
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 424, 1))))
	if v615 == int32(1) {
		goto L169
	} else {
		goto L170
	}
L166:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L7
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
	v618 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 424, 1))) = uint8(v618)
	goto L172
L170:
	;
	goto L171
L171:
	;
	if v600 != 0 {
		goto L62
	} else {
		goto L177
	}
L172:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 408, 4)))
	F_my_free(m, v620)
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	goto L171
L174:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L7
	} else {
		goto L176
	}
L175:
	;
	goto L173
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	v682 = v604
	v683 = v304
	goto L73
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4))) = v322
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4))) = v632
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4)))
	if v634 == v24+int32(228) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 232, 4))) = v328
	goto L181
L180:
	;
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 228, 4))) = v328
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4))) = v640 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4))) = v308
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v649 == int32(2) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v652 = int32(44)
	goto L184
L183:
	;
	v652 = int32(28)
	goto L184
L184:
	;
	v653 = v308 + v652
	v655 = F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m, l0, v308, int32(2))
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L7
	} else {
		goto L185
	}
L185:
	;
	if v655 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v657
	F_my_error(m, int32(1050), int32(0), v24+int32(96))
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L7
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 148, 4)))
	v668 = F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_(m, l0, v665, v308+int32(20), v653)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L7
	} else {
		goto L190
	}
L189:
	;
	goto L62
L190:
	;
	if v668 != 0 {
		goto L62
	} else {
		goto L191
	}
L191:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 148, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 636, 4)))
	v682 = v302
	v683 = base.B2i32(v672 == int32(0)) | v304
	goto L73
L192:
	;
	goto L72
L193:
	;
	v685 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if l3 != 0 {
		v707 = v685
		v711 = v683
		goto L64
	} else {
		goto L194
	}
L194:
	;
	v686 = int32(1)
	if (v682^v686)&v686 != 0 {
		v707 = v685
		v711 = v683
		goto L64
	} else {
		goto L195
	}
L195:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v685 | int64(268435456)
	v707 = v685
	v711 = v683
	goto L64
L196:
	;
	v693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v707 = v693
	v711 = v5
	goto L64
L197:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v722 == int32(1) {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v965 != 0 {
		goto L250
	} else {
		goto L251
	}
L199:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	goto L198
L200:
	;
	goto L201
L201:
	;
	if v711&int32(1) != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v730 = m.G0
	v732 = v730 - int32(560)
	m.G0 = v732
	v734 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 24, 4))) = v734
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 16, 8))) = int64(2199023256064)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 28, 2))) = uint16(v734)
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 8, 4))) = v741
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 12, 4))) = v732 + int32(32)
	goto L206
L203:
	;
	goto L204
L204:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v936 = F__Z13write_bin_logP3THDbPKcmb(m, l0, int32(1), v933, v934, int32(0))
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L7
	} else {
		goto L248
	}
L205:
	;
	v910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 28, 1))))
	if v910 == int32(1) {
		goto L239
	} else {
		goto L240
	}
L206:
	;
	v750 = F__ZN13Binary_string4copyEPKcm(m, v732+int32(12), int32(17026864), int32(13))
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	v909 = base.B2i32(v864 != int32(0))
	goto L205
L208:
	;
	v887 = int32(m.ExcTag)
	v888 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v732
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 28, 1))))
	if v891 == int32(1) {
		goto L231
	} else {
		goto L232
	}
L209:
	;
	v754 = l1
	goto L210
L210:
	;
	if v754 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 16, 4)))
	if base.Ui32(v846) < base.Ui32(int32(15)) {
		v909 = int32(0)
		goto L205
	} else {
		goto L228
	}
L212:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 148, 4)))
	if v774 != 0 {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	goto L214
L214:
	;
	goto L211
L215:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4)))
	v754 = v844
	goto L210
L216:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4)))
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 636, 4)))
	if v776 == int32(0) {
		goto L215
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 20, 4)))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754+int32(24))), 0, 4)))
	v785 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v732+int32(8), v781, v784)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L208
	} else {
		goto L220
	}
L219:
	;
	goto L218
L220:
	;
	v787 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 559, 1))) = uint8(v787)
	v794 = F__ZN6String6appendEPKcm(m, v732+int32(8), v732+int32(559), int32(1))
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L208
	} else {
		goto L221
	}
L221:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 28, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754+int32(32))), 0, 4)))
	v802 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v732+int32(8), v798, v801)
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L208
	} else {
		goto L222
	}
L222:
	;
	v808 = F__ZN6String6appendEPKcm(m, v732+int32(8), int32(8927392), int32(4))
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L208
	} else {
		goto L223
	}
L223:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 20, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773+int32(24))), 0, 4)))
	v816 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v732+int32(8), v812, v815)
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L208
	} else {
		goto L224
	}
L224:
	;
	v818 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 559, 1))) = uint8(v818)
	v825 = F__ZN6String6appendEPKcm(m, v732+int32(8), v732+int32(559), int32(1))
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L208
	} else {
		goto L225
	}
L225:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 28, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773+int32(32))), 0, 4)))
	v833 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, v732+int32(8), v829, v832)
	mBase = m.M
	v834 = m.ExcPending
	if v834 != 0 {
		goto L208
	} else {
		goto L226
	}
L226:
	;
	v835 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 559, 1))) = uint8(v835)
	v842 = F__ZN6String6appendEPKcm(m, v732+int32(8), v732+int32(559), int32(1))
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L208
	} else {
		goto L227
	}
L227:
	;
	goto L215
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 16, 4))) = v846 - int32(1)
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631156, 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18631160, 0, 4)))
	v858 = F__ZN6String6appendEPKcm(m, v732+int32(8), v855, v857)
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L208
	} else {
		goto L229
	}
L229:
	;
	v860 = int32(0)
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 12, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 16, 4)))
	v864 = F__Z13write_bin_logP3THDbPKcmb(m, l0, v860, v861, v862, v860)
	mBase = m.M
	v865 = m.ExcPending
	if v865 != 0 {
		goto L208
	} else {
		goto L230
	}
L230:
	;
	goto L207
L231:
	;
	v894 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 28, 1))) = uint8(v894)
	goto L234
L232:
	;
	goto L233
L233:
	;
	{
		m.ExcTag = uint32(v887)
		m.ExcVals[0] = uint64(v888)
		m.ExcPending = 1
	}
	goto L7
L234:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 12, 4)))
	F_my_free(m, v896)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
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
	m.G0 = v732
	F__ZSt9terminatev(m)
	mBase = m.M
	v904 = m.ExcPending
	if v904 != 0 {
		goto L7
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
	v913 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 28, 1))) = uint8(v913)
	goto L242
L240:
	;
	goto L241
L241:
	;
	m.G0 = v732 + int32(560)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	if v909 == int32(0) {
		goto L198
	} else {
		goto L247
	}
L242:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 12, 4)))
	F_my_free(m, v915)
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	goto L241
L244:
	;
	m.ExcPending = 0
	m.G0 = v732
	F__ZSt9terminatev(m)
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		goto L7
	} else {
		goto L246
	}
L245:
	;
	goto L243
L246:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L247:
	;
	goto L61
L248:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v707
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9608, 8))) = int64(0)
	if v936 != 0 {
		goto L61
	} else {
		goto L249
	}
L249:
	;
	goto L198
L250:
	;
	v966 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 564, 1))))
	if v966 != 0 {
		goto L63
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v967 = int64(0)
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 556, 4)))
	switch v971 - int32(3) {
	case 0:
		goto L258
	default:
		goto L257
	case 2, 3:
		goto L255
	}
L253:
	;
	goto L252
L254:
	;
	goto L63
L255:
	;
	goto L254
L256:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 544, 8))) = v967
	goto L264
L257:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 688, 4)))
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 552, 4))) = v983
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 536, 8))) = v967
	v988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 564, 1))))
	if v988 != 0 {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 688, 4)))
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 60, 4)))
	v976 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 536, 8))) = v976 + v967
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 552, 4))) = v975 + v979
	goto L256
L259:
	;
	v989 = int32(3)
	goto L261
L260:
	;
	v989 = int32(1)
	goto L261
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 556, 4))) = v989
	if v988 == int32(0) {
		goto L256
	} else {
		goto L262
	}
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 560, 4))) = int32(3)
	goto L256
L264:
	;
	goto L265
L265:
	;
	v1001 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964+int32(18))), 0, 1))) = uint8(v1001)
	goto L255
L266:
	;
	v1031 = int32(0)
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l0, l1, v1031)
	mBase = m.M
	v1034 = m.ExcPending
	if v1034 != 0 {
		goto L7
	} else {
		goto L267
	}
L267:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v24+int32(176))
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		goto L7
	} else {
		goto L268
	}
L268:
	;
	v1167 = v1031
	goto L1
L269:
	;
	v1055 = v1047
	v1056 = v1046
	goto L270
L270:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 0, 4)))
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v1075 == int32(2) {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L61
L272:
	;
	v1078 = int32(44)
	goto L274
L273:
	;
	v1078 = int32(28)
	goto L274
L274:
	;
	v1079 = v1071 + v1078
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 4, 4)))
	v1082 = F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m, l0, v1071, int32(2))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L7
	} else {
		goto L276
	}
L275:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 4, 4)))
	if v1098 != 0 {
		v1055 = v1098
		v1056 = v1097
		goto L270
	} else {
		goto L282
	}
L276:
	;
	if v1082 != 0 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v1084
	F_my_error(m, int32(1050), int32(0), v24+int32(32))
	mBase = m.M
	v1091 = m.ExcPending
	if v1091 != 0 {
		goto L7
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 148, 4)))
	v1095 = F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_(m, l0, v1092, v1071+int32(20), v1079)
	mBase = m.M
	v1096 = m.ExcPending
	if v1096 != 0 {
		goto L7
	} else {
		goto L281
	}
L280:
	;
	goto L275
L281:
	;
	goto L275
L282:
	;
	goto L271
L283:
	;
	v1125 = F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m, l0, v24+int32(176))
	mBase = m.M
	v1126 = m.ExcPending
	if v1126 != 0 {
		goto L7
	} else {
		goto L284
	}
L284:
	;
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	if v1127 == int32(0) {
		v1167 = v253
		goto L1
	} else {
		goto L285
	}
L285:
	;
	v1130 = v1127
	goto L286
L286:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 0, 4)))
	F_my_message_sql(m, v1151, v1130+int32(4), int32(0))
	mBase = m.M
	v1156 = m.ExcPending
	if v1156 != 0 {
		goto L7
	} else {
		goto L288
	}
L287:
	;
	v1167 = v253
	goto L1
L288:
	;
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 516, 4)))
	if v1157 != 0 {
		v1130 = v1157
		goto L286
	} else {
		goto L289
	}
L289:
	;
	goto L287
}
func F__Z19row_fts_start_psortP11fts_psort_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v9 = l0
	v10 = v2
	v11 = v2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
	goto L6
L5:
	;
	goto L3
L6:
	;
	goto L9
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(128))), 0, 4))) = v16
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	m.T0[v53].(func(*base.Module, int32, int32))(m, v51, v16)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v30 = int32(m.ExcTag)
	v31 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	if v10 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v16 = F__Znwm(m, int32(100))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = int32(12412)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16858200)
	base.MemoryFill(m, v16+int32(16), v19, int32(84))
	goto L13
L11:
	;
	goto L8
L12:
	;
	goto L10
L13:
	;
	goto L7
L14:
	;
	{
		m.ExcTag = uint32(v30)
		m.ExcVals[0] = uint64(v31)
		m.ExcPending = 1
	}
	goto L18
L15:
	;
	F_dlfree(m, v10)
	mBase = m.M
	goto L14
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v37 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v41 = F_malloc_usable_size(m, v10)
	mBase = m.M
	v44 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v41))
	goto L15
L18:
	;
	return
L19:
	;
	v59 = v11 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639624, 0, 4)))
	if base.Ui32(v59) < base.Ui32(v61) {
		v9 = v9 + int32(168)
		v10 = v51
		v11 = v59
		goto L4
	} else {
		goto L20
	}
L20:
	;
	goto L5
}
