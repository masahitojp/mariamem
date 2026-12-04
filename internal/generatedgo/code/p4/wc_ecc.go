package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	v4 = int32(0)
	if l0 == v4 {
		return int32(-173)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if l0 == v12 {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
			v15 = v14
		} else {
			v15 = v4
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
		v17 = l2 | v15
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v17)
		v21 = l2 & (v15 ^ int32(-1))
		if v21&int32(1) == int32(0) {
			v65 = v4
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v28) <= base.Ui32(v27) {
				v65 = int32(-170)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v27 + int32(1)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v37 = v34 + v27*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v37
				v39 = int32(35)
				if v37 == int32(0) {
					v56 = int32(-98)
				} else {
					v48 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v48
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))) = uint8(v48)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 2))) = uint16(v39)
					v56 = v48
				}
				if v56 != 0 {
					v65 = v56
				} else {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v59 = v57 | int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v59)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v63 = F_sp_read_radix(m, v61, v30, int32(16))
					mBase = m.M
					v65 = v63
				}
			}
		}
		if v21&int32(2) != 0 {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v71) <= base.Ui32(v70) {
				v107 = int32(-170)
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v70 + int32(1)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v80 = v77 + v70*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v80
				v82 = int32(35)
				if v80 == int32(0) {
					v99 = int32(-98)
				} else {
					v91 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v91)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v91
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))) = uint8(v91)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 2))) = uint16(v82)
					v99 = v91
				}
				if v99 != 0 {
					v107 = v99
				} else {
					v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v102 = v100 | int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v102)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v106 = F_sp_read_radix(m, v104, v73, int32(16))
					mBase = m.M
					v107 = v106
				}
			}
			v111 = v107 + v65
		} else {
			v111 = v65
		}
		if v21&int32(4) != 0 {
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v118) <= base.Ui32(v117) {
				v154 = int32(-170)
			} else {
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v117 + int32(1)
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v127 = v124 + v117*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v127
				v129 = int32(35)
				if v127 == int32(0) {
					v146 = int32(-98)
				} else {
					v138 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v138)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4))) = v138
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 1))) = uint8(v138)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 2))) = uint16(v129)
					v146 = v138
				}
				if v146 != 0 {
					v154 = v146
				} else {
					v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v149 = v147 | int32(4)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v149)
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v153 = F_sp_read_radix(m, v151, v120, int32(16))
					mBase = m.M
					v154 = v153
				}
			}
			v158 = v154 + v111
		} else {
			v158 = v111
		}
		if v21&int32(8) != 0 {
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v165) <= base.Ui32(v164) {
				v201 = int32(-170)
			} else {
				v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v164 + int32(1)
				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v174 = v171 + v164*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v174
				v176 = int32(35)
				if v174 == int32(0) {
					v193 = int32(-98)
				} else {
					v185 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))) = uint16(v185)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4))) = v185
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 1))) = uint8(v185)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 2, 2))) = uint16(v176)
					v193 = v185
				}
				if v193 != 0 {
					v201 = v193
				} else {
					v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v196 = v194 | int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v196)
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v200 = F_sp_read_radix(m, v198, v167, int32(16))
					mBase = m.M
					v201 = v200
				}
			}
			v205 = v201 + v158
		} else {
			v205 = v158
		}
		if v21&int32(16) != 0 {
			v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v212) <= base.Ui32(v211) {
				v248 = int32(-170)
			} else {
				v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v211 + int32(1)
				v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v221 = v218 + v211*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v221
				v223 = int32(35)
				if v221 == int32(0) {
					v240 = int32(-98)
				} else {
					v232 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 2))) = uint16(v232)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4))) = v232
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 1))) = uint8(v232)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 2, 2))) = uint16(v223)
					v240 = v232
				}
				if v240 != 0 {
					v248 = v240
				} else {
					v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v242 = int32(16)
					v243 = v241 | v242
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v243)
					v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v247 = F_sp_read_radix(m, v245, v214, v242)
					mBase = m.M
					v248 = v247
				}
			}
			v252 = v248 + v205
		} else {
			v252 = v205
		}
		if base.Ui32(int32(32)) <= base.Ui32(v21) {
			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(v259) <= base.Ui32(v258) {
				v296 = int32(-170)
			} else {
				v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v258 + int32(1)
				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v268 = v265 + v258*int32(148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v268
				v270 = int32(35)
				if v268 == int32(0) {
					v287 = int32(-98)
				} else {
					v279 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 2))) = uint16(v279)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 4))) = v279
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 1))) = uint8(v279)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 2, 2))) = uint16(v270)
					v287 = v279
				}
				if v287 != 0 {
					v296 = v287
				} else {
					v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
					v290 = v288 | int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v290)
					v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					v294 = F_sp_read_radix(m, v292, v261, int32(16))
					mBase = m.M
					v296 = v294
				}
			}
			v303 = v296 + v252
		} else {
			v303 = v252
		}
		if v303 == int32(0) {
			return int32(0)
		} else {
			if l1 != 0 {
				v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
				if v310&int32(1) != 0 {
					v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v313 != 0 {
						F_sp_clear(m, v313)
						mBase = m.M
						v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v316 = v315
					} else {
						v316 = v310
					}
					v318 = v316 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v318)
					v320 = v318
				} else {
					v320 = v310
				}
				if v320&int32(2) != 0 {
					v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v324 != 0 {
						F_sp_clear(m, v324)
						mBase = m.M
						v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v327 = v326
					} else {
						v327 = v320
					}
					v329 = v327 & int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v329)
					v331 = v329
				} else {
					v331 = v320
				}
				if v331&int32(4) != 0 {
					v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if v335 != 0 {
						F_sp_clear(m, v335)
						mBase = m.M
						v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v338 = v337
					} else {
						v338 = v331
					}
					v340 = v338 & int32(251)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v340)
					v342 = v340
				} else {
					v342 = v331
				}
				if v342&int32(8) != 0 {
					v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					if v346 != 0 {
						F_sp_clear(m, v346)
						mBase = m.M
						v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v349 = v348
					} else {
						v349 = v342
					}
					v351 = v349 & int32(247)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v351)
					v353 = v351
				} else {
					v353 = v342
				}
				if v353&int32(16) != 0 {
					v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v357 != 0 {
						F_sp_clear(m, v357)
						mBase = m.M
						v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
						v360 = v359
					} else {
						v360 = v353
					}
					v362 = v360 & int32(239)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v362)
					v364 = v362
				} else {
					v364 = v353
				}
				if v364&int32(32) == int32(0) {
				} else {
					v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
					if v370 == int32(0) {
					} else {
						F_sp_clear(m, v370)
						mBase = m.M
					}
				}
				v375 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))) = uint8(v375)
			} else {
			}
			return int32(-111)
		}
	}
}
func F_wc_ecc_export_x963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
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
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v421 int32
	_ = v421
	var v432 int32
	_ = v432
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v508 int32
	_ = v508
	var v514 int32
	_ = v514
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v563 int32
	_ = v563
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v697 int32
	_ = v697
	var v708 int32
	_ = v708
	var v730 int32
	_ = v730
	var v739 int32
	_ = v739
	v11 = m.G0
	v13 = v11 - int32(272)
	m.G0 = v13
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(272)
	return v739
L2:
	;
	v29 = int32(-170)
	if l1 == int32(0) {
		v739 = v29
		goto L1
	} else {
		goto L9
	}
L3:
	;
	if l0 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l2 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = int32(1)
	v26 = v20<<(uint(v21)%32) | v21
	goto L8
L7:
	;
	v26 = int32(133)
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v26
	v739 = int32(-202)
	goto L1
L9:
	;
	if l0 == int32(0) {
		v739 = v29
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if l2 == int32(0) {
		v739 = v29
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v37 {
	case 0:
		goto L13
	default:
		goto L14
	case 3:
		v739 = int32(-246)
		goto L1
	}
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = int32(1)
	v48 = v46 << (uint(v47) % 32)
	v50 = v48 | v47
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v51) <= base.Ui32(v48) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v739 = int32(-170)
	goto L1
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v38-int32(5)) < base.Ui32(int32(-6)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v43 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v50
	v739 = int32(-132)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v56 = l0 + int32(24)
	v57 = int32(0)
	if v56 == v57 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v118 = int32(-132)
	v120 = l0 + int32(2084)
	v121 = int32(0)
	if v120 == v121 {
		goto L41
	} else {
		goto L42
	}
L21:
	;
	v117 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if v63 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v117 = (v107 + int32(7)) >> (uint(int32(3)) % 32)
	goto L20
L25:
	;
	v107 = v57
	goto L24
L26:
	;
	goto L27
L27:
	;
	v75 = v63<<(uint(int32(2))%32) + v56 + int32(4)
	v77 = v63 << (uint(int32(5)) % 32)
	v78 = v63 + int32(1)
	goto L29
L28:
	;
	if base.Ui32(v79) <= base.Ui32(int32(65535)) {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v79 != 0 {
		goto L28
	} else {
		goto L31
	}
L30:
	;
	v107 = int32(0)
	goto L24
L31:
	;
	v85 = v78 - int32(1)
	if int32(2) <= v85 {
		v75 = v75 - int32(4)
		v77 = v77 - int32(32)
		v78 = v85
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v107 = v77 - base.I32_clz(v79)
	goto L24
L34:
	;
	goto L35
L35:
	;
	if v79 < int32(0) {
		v107 = v77
		goto L24
	} else {
		goto L36
	}
L36:
	;
	v96 = v79
	v97 = v77
	goto L37
L37:
	;
	v99 = int32(1)
	v100 = v97 - v99
	v102 = v96 << (uint(v99) % 32)
	if int32(0) <= v102 {
		v96 = v102
		v97 = v100
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v107 = v100
	goto L24
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(v46) < base.Ui32(v117) {
		v739 = v118
		goto L1
	} else {
		goto L60
	}
L41:
	;
	v181 = int32(0)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v127 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v181 = (v171 + int32(7)) >> (uint(int32(3)) % 32)
	goto L40
L45:
	;
	v171 = v121
	goto L44
L46:
	;
	goto L47
L47:
	;
	v139 = v127<<(uint(int32(2))%32) + v120 + int32(4)
	v141 = v127 << (uint(int32(5)) % 32)
	v142 = v127 + int32(1)
	goto L49
L48:
	;
	if base.Ui32(v143) <= base.Ui32(int32(65535)) {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if v143 != 0 {
		goto L48
	} else {
		goto L51
	}
L50:
	;
	v171 = int32(0)
	goto L44
L51:
	;
	v149 = v142 - int32(1)
	if int32(2) <= v149 {
		v139 = v139 - int32(4)
		v141 = v141 - int32(32)
		v142 = v149
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v171 = v141 - base.I32_clz(v143)
	goto L44
L54:
	;
	goto L55
L55:
	;
	if v143 < int32(0) {
		v171 = v141
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v160 = v143
	v161 = v141
	goto L57
L57:
	;
	v163 = int32(1)
	v164 = v161 - v163
	v166 = v160 << (uint(v163) % 32)
	if int32(0) <= v166 {
		v160 = v166
		v161 = v164
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v171 = v164
	goto L44
L59:
	;
	goto L58
L60:
	;
	if base.Ui32(v46) < base.Ui32(v181) {
		v739 = v118
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v184 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v184)
	v186 = int32(0)
	base.MemoryFill(m, v13, v186, int32(257))
	v190 = v13 + (v46 - v117)
	v203 = int32(-98)
	if v56 == v186 {
		v432 = v203
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v454 != 0 {
		v739 = v454
		goto L1
	} else {
		goto L110
	}
L63:
	;
	v454 = v432
	goto L62
L64:
	;
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if v206 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v190 == int32(0) {
		v432 = v203
		goto L63
	} else {
		goto L81
	}
L66:
	;
	v270 = v186
	goto L65
L67:
	;
	goto L68
L68:
	;
	v220 = v206 << (uint(int32(5)) % 32)
	v221 = v206 + int32(1)
	v222 = v206<<(uint(int32(2))%32) + v56 + int32(4)
	goto L70
L69:
	;
	if base.Ui32(v232) <= base.Ui32(int32(65535)) {
		goto L74
	} else {
		goto L75
	}
L70:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v232 != 0 {
		goto L69
	} else {
		goto L72
	}
L71:
	;
	v270 = int32(0)
	goto L65
L72:
	;
	v238 = v221 - int32(1)
	if int32(2) <= v238 {
		v220 = v220 - int32(32)
		v221 = v238
		v222 = v222 - int32(4)
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v270 = v220 - base.I32_clz(v232)
	goto L65
L75:
	;
	goto L76
L76:
	;
	if v232 < int32(0) {
		v270 = v220
		goto L65
	} else {
		goto L77
	}
L77:
	;
	v250 = v220
	v253 = v232
	goto L78
L78:
	;
	v262 = int32(1)
	v263 = v250 - v262
	v265 = v253 << (uint(v262) % 32)
	if int32(0) <= v265 {
		v250 = v263
		v253 = v265
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v270 = v263
	goto L65
L80:
	;
	goto L79
L81:
	;
	v287 = (v270 + int32(7)) >> (uint(int32(3)) % 32)
	if v287 < int32(0) {
		v432 = v203
		goto L63
	} else {
		goto L82
	}
L82:
	;
	if v287 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v421 = int32(0)
	if v410 == v421 {
		v432 = v421
		goto L63
	} else {
		goto L109
	}
L84:
	;
	if v287 != 0 {
		v410 = v287
		goto L83
	} else {
		goto L108
	}
L85:
	;
	if v206 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v287-int32(1))), 0, 1))) = uint8(v298)
	v301 = int32(base.Ui32(v298) >> (uint(int32(8)) % 32))
	v302 = int32(2)
	v305 = int32(base.Ui32(v287+v302) >> (uint(v302) % 32))
	if v305 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v397 = int32(-98)
	if v387 != 0 {
		goto L102
	} else {
		goto L103
	}
L88:
	;
	v314 = int32(0)
	v318 = v314
	v320 = v301
	v321 = v298
	v322 = v314
	v324 = int32(-1)
	v325 = v190 - int32(5)
	goto L91
L89:
	;
	v373 = v301
	goto L90
L90:
	;
	v387 = v373
	v389 = v305
	goto L87
L91:
	;
	v330 = v287 + v325
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+int32(3))), 0, 1))) = uint8(v320)
	v335 = int32(base.Ui32(v321) >> (uint(int32(16)) % 32))
	if v318 == v287-int32(2) {
		v387 = v335
		v389 = v322
		goto L87
	} else {
		goto L93
	}
L92:
	;
	v373 = v367
	goto L90
L93:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+int32(2))), 0, 1))) = uint8(v335)
	v341 = int32(base.Ui32(v321) >> (uint(int32(24)) % 32))
	if base.Ui32(v287+v324) < base.Ui32(int32(3)) {
		v387 = v341
		v389 = v322
		goto L87
	} else {
		goto L94
	}
L94:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+int32(1))), 0, 1))) = uint8(v341)
	if v318 == v287-int32(4) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v387 = int32(0)
	v389 = v322
	goto L87
L96:
	;
	goto L97
L97:
	;
	v351 = v322 + int32(1)
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if base.Ui32(v352) <= base.Ui32(v351) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v410 = v287 - v318 - int32(4)
	goto L83
L99:
	;
	goto L100
L100:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+(l0+int32(36)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))) = uint8(v358)
	v360 = int32(4)
	v367 = int32(base.Ui32(v358) >> (uint(int32(8)) % 32))
	if v351 != v305 {
		v318 = v318 + v360
		v320 = v367
		v321 = v358
		v322 = v351
		v324 = v324 - v360
		v325 = v325 - v360
		goto L91
	} else {
		goto L101
	}
L101:
	;
	goto L92
L102:
	;
	v400 = v397
	goto L104
L103:
	;
	v400 = int32(0)
	goto L104
L104:
	;
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if base.Ui32(v389) < base.Ui32(v401-int32(1)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v405 = v397
	goto L107
L106:
	;
	v405 = v400
	goto L107
L107:
	;
	v454 = v405
	goto L62
L108:
	;
	v454 = int32(0)
	goto L62
L109:
	;
	base.MemoryFill(m, v190, int32(0), v410)
	v432 = v421
	goto L63
L110:
	;
	v456 = l1 + int32(1)
	v457 = int32(0)
	v458 = base.B2i32(v46 == v457)
	if v458 == v457 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	base.MemoryCopy(m, v456, v13, v46)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v462 = int32(0)
	base.MemoryFill(m, v13, v462, int32(257))
	v466 = v13 + (v46 - v181)
	v479 = int32(-98)
	if v120 == v462 {
		v708 = v479
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v730 != 0 {
		v739 = v730
		goto L1
	} else {
		goto L162
	}
L115:
	;
	v730 = v708
	goto L114
L116:
	;
	v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v482 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v466 == int32(0) {
		v708 = v479
		goto L115
	} else {
		goto L133
	}
L118:
	;
	v546 = v462
	goto L117
L119:
	;
	goto L120
L120:
	;
	v496 = v482 << (uint(int32(5)) % 32)
	v497 = v482 + int32(1)
	v498 = v482<<(uint(int32(2))%32) + v120 + int32(4)
	goto L122
L121:
	;
	if base.Ui32(v508) <= base.Ui32(int32(65535)) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	if v508 != 0 {
		goto L121
	} else {
		goto L124
	}
L123:
	;
	v546 = int32(0)
	goto L117
L124:
	;
	v514 = v497 - int32(1)
	if int32(2) <= v514 {
		v496 = v496 - int32(32)
		v497 = v514
		v498 = v498 - int32(4)
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v546 = v496 - base.I32_clz(v508)
	goto L117
L127:
	;
	goto L128
L128:
	;
	if v508 < int32(0) {
		v546 = v496
		goto L117
	} else {
		goto L129
	}
L129:
	;
	v526 = v496
	v529 = v508
	goto L130
L130:
	;
	v538 = int32(1)
	v539 = v526 - v538
	v541 = v529 << (uint(v538) % 32)
	if int32(0) <= v541 {
		v526 = v539
		v529 = v541
		goto L130
	} else {
		goto L132
	}
L131:
	;
	v546 = v539
	goto L117
L132:
	;
	goto L131
L133:
	;
	v563 = (v546 + int32(7)) >> (uint(int32(3)) % 32)
	if v563 < int32(0) {
		v708 = v479
		goto L115
	} else {
		goto L134
	}
L134:
	;
	if v563 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v697 = int32(0)
	if v686 == v697 {
		v708 = v697
		goto L115
	} else {
		goto L161
	}
L136:
	;
	if v563 != 0 {
		v686 = v563
		goto L135
	} else {
		goto L160
	}
L137:
	;
	if v482 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+v563-int32(1))), 0, 1))) = uint8(v574)
	v577 = int32(base.Ui32(v574) >> (uint(int32(8)) % 32))
	v578 = int32(2)
	v581 = int32(base.Ui32(v563+v578) >> (uint(v578) % 32))
	if v581 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v673 = int32(-98)
	if v663 != 0 {
		goto L154
	} else {
		goto L155
	}
L140:
	;
	v590 = int32(0)
	v594 = v590
	v596 = v577
	v597 = v574
	v598 = v590
	v600 = int32(-1)
	v601 = v466 - int32(5)
	goto L143
L141:
	;
	v649 = v577
	goto L142
L142:
	;
	v663 = v649
	v665 = v581
	goto L139
L143:
	;
	v606 = v563 + v601
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606+int32(3))), 0, 1))) = uint8(v596)
	v611 = int32(base.Ui32(v597) >> (uint(int32(16)) % 32))
	if v594 == v563-int32(2) {
		v663 = v611
		v665 = v598
		goto L139
	} else {
		goto L145
	}
L144:
	;
	v649 = v643
	goto L142
L145:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606+int32(2))), 0, 1))) = uint8(v611)
	v617 = int32(base.Ui32(v597) >> (uint(int32(24)) % 32))
	if base.Ui32(v563+v600) < base.Ui32(int32(3)) {
		v663 = v617
		v665 = v598
		goto L139
	} else {
		goto L146
	}
L146:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606+int32(1))), 0, 1))) = uint8(v617)
	if v594 == v563-int32(4) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v663 = int32(0)
	v665 = v598
	goto L139
L148:
	;
	goto L149
L149:
	;
	v627 = v598 + int32(1)
	v628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if base.Ui32(v628) <= base.Ui32(v627) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v686 = v563 - v594 - int32(4)
	goto L135
L151:
	;
	goto L152
L152:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594+(l0+int32(2096)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 1))) = uint8(v634)
	v636 = int32(4)
	v643 = int32(base.Ui32(v634) >> (uint(int32(8)) % 32))
	if v627 != v581 {
		v594 = v594 + v636
		v596 = v643
		v597 = v634
		v598 = v627
		v600 = v600 - v636
		v601 = v601 - v636
		goto L143
	} else {
		goto L153
	}
L153:
	;
	goto L144
L154:
	;
	v676 = v673
	goto L156
L155:
	;
	v676 = int32(0)
	goto L156
L156:
	;
	v677 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if base.Ui32(v665) < base.Ui32(v677-int32(1)) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v681 = v673
	goto L159
L158:
	;
	v681 = v676
	goto L159
L159:
	;
	v730 = v681
	goto L114
L160:
	;
	v730 = int32(0)
	goto L114
L161:
	;
	base.MemoryFill(m, v466, int32(0), v686)
	v708 = v697
	goto L115
L162:
	;
	if v458 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	base.MemoryCopy(m, v456+v46, v13, v46)
	goto L165
L164:
	;
	goto L165
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v50
	v739 = int32(0)
	goto L1
}
func F_wc_ecc_forcezero_point(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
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
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	if l0 != 0 {
		if l0 != 0 {
			v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
			v7 = v5 << (uint(int32(2)) % 32)
			v8 = base.AtomicFence(m)
			v10 = l0 + int32(8)
			if v10&int32(3) == int32(0) {
				v53 = v7
				v54 = v10
				if base.Ui32(int32(4)) <= base.Ui32(v53) {
					v58 = v53 & int32(-4)
					if v58 != 0 {
						base.MemoryFill(m, v54, int32(0), v58)
					} else {
					}
					v64 = v53 & int32(3)
					v65 = v54 + v58
				} else {
					v64 = v53
					v65 = v54
				}
				if v64 == int32(0) {
				} else {
					if v64 == int32(0) {
					} else {
						base.MemoryFill(m, v65, int32(0), v64)
					}
				}
				v73 = base.AtomicFence(m)
			} else {
				if v5 == int32(0) {
				} else {
					v17 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v17)
					v20 = l0 + int32(9)
					if v20&int32(3) == v17 {
						v53 = v7 - int32(1)
						v54 = v20
					} else {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v27)
						v30 = l0 + int32(10)
						if v30&int32(3) == v27 {
							v53 = v7 - int32(2)
							v54 = v30
						} else {
							v37 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v37)
							v40 = l0 + int32(11)
							if v40&int32(3) == v37 {
								v53 = v7 - int32(3)
								v54 = v40
							} else {
								v47 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v47)
								v53 = v7 - int32(4)
								v54 = l0 + int32(12)
							}
						}
					}
					if base.Ui32(int32(4)) <= base.Ui32(v53) {
						v58 = v53 & int32(-4)
						if v58 != 0 {
							base.MemoryFill(m, v54, int32(0), v58)
						} else {
						}
						v64 = v53 & int32(3)
						v65 = v54 + v58
					} else {
						v64 = v53
						v65 = v54
					}
					if v64 == int32(0) {
					} else {
						if v64 == int32(0) {
						} else {
							base.MemoryFill(m, v65, int32(0), v64)
						}
					}
					v73 = base.AtomicFence(m)
				}
			}
			v77 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v77)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v77
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v77)
		} else {
		}
		v87 = l0 + int32(2060)
		if v87 != 0 {
			v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 2, 2))))
			v93 = v91 << (uint(int32(2)) % 32)
			v94 = base.AtomicFence(m)
			v96 = l0 + int32(2068)
			if v96&int32(3) == int32(0) {
				v139 = v93
				v140 = v96
				if base.Ui32(int32(4)) <= base.Ui32(v139) {
					v144 = v139 & int32(-4)
					if v144 != 0 {
						base.MemoryFill(m, v140, int32(0), v144)
					} else {
					}
					v150 = v139 & int32(3)
					v151 = v140 + v144
				} else {
					v150 = v139
					v151 = v140
				}
				if v150 == int32(0) {
				} else {
					if v150 == int32(0) {
					} else {
						base.MemoryFill(m, v151, int32(0), v150)
					}
				}
				v159 = base.AtomicFence(m)
			} else {
				if v91 == int32(0) {
				} else {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 1))) = uint8(v103)
					v106 = l0 + int32(2069)
					if v106&int32(3) == v103 {
						v139 = v93 - int32(1)
						v140 = v106
					} else {
						v113 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 9, 1))) = uint8(v113)
						v116 = l0 + int32(2070)
						if v116&int32(3) == v113 {
							v139 = v93 - int32(2)
							v140 = v116
						} else {
							v123 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 10, 1))) = uint8(v123)
							v126 = l0 + int32(2071)
							if v126&int32(3) == v123 {
								v139 = v93 - int32(3)
								v140 = v126
							} else {
								v133 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 11, 1))) = uint8(v133)
								v139 = v93 - int32(4)
								v140 = l0 + int32(2072)
							}
						}
					}
					if base.Ui32(int32(4)) <= base.Ui32(v139) {
						v144 = v139 & int32(-4)
						if v144 != 0 {
							base.MemoryFill(m, v140, int32(0), v144)
						} else {
						}
						v150 = v139 & int32(3)
						v151 = v140 + v144
					} else {
						v150 = v139
						v151 = v140
					}
					if v150 == int32(0) {
					} else {
						if v150 == int32(0) {
						} else {
							base.MemoryFill(m, v151, int32(0), v150)
						}
					}
					v159 = base.AtomicFence(m)
				}
			}
			v163 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))) = uint16(v163)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4))) = v163
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 1))) = uint8(v163)
		} else {
		}
		v173 = l0 + int32(4120)
		if v173 != 0 {
			v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 2, 2))))
			v179 = v177 << (uint(int32(2)) % 32)
			v180 = base.AtomicFence(m)
			v182 = l0 + int32(4128)
			if v182&int32(3) == int32(0) {
				v225 = v179
				v226 = v182
				if base.Ui32(int32(4)) <= base.Ui32(v225) {
					v230 = v225 & int32(-4)
					if v230 != 0 {
						base.MemoryFill(m, v226, int32(0), v230)
					} else {
					}
					v236 = v225 & int32(3)
					v237 = v226 + v230
				} else {
					v236 = v225
					v237 = v226
				}
				if v236 == int32(0) {
				} else {
					if v236 == int32(0) {
					} else {
						base.MemoryFill(m, v237, int32(0), v236)
					}
				}
				v245 = base.AtomicFence(m)
			} else {
				if v177 == int32(0) {
				} else {
					v189 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 1))) = uint8(v189)
					v192 = l0 + int32(4129)
					if v192&int32(3) == v189 {
						v225 = v179 - int32(1)
						v226 = v192
					} else {
						v199 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 9, 1))) = uint8(v199)
						v202 = l0 + int32(4130)
						if v202&int32(3) == v199 {
							v225 = v179 - int32(2)
							v226 = v202
						} else {
							v209 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 10, 1))) = uint8(v209)
							v212 = l0 + int32(4131)
							if v212&int32(3) == v209 {
								v225 = v179 - int32(3)
								v226 = v212
							} else {
								v219 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 11, 1))) = uint8(v219)
								v225 = v179 - int32(4)
								v226 = l0 + int32(4132)
							}
						}
					}
					if base.Ui32(int32(4)) <= base.Ui32(v225) {
						v230 = v225 & int32(-4)
						if v230 != 0 {
							base.MemoryFill(m, v226, int32(0), v230)
						} else {
						}
						v236 = v225 & int32(3)
						v237 = v226 + v230
					} else {
						v236 = v225
						v237 = v226
					}
					if v236 == int32(0) {
					} else {
						if v236 == int32(0) {
						} else {
							base.MemoryFill(m, v237, int32(0), v236)
						}
					}
					v245 = base.AtomicFence(m)
				}
			}
			v249 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 2))) = uint16(v249)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = v249
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 1))) = uint8(v249)
		} else {
		}
	} else {
	}
	return
}
func F_wc_ecc_get_curve_params(m *base.Module, l0 int32) int32 {
	var v9 int32
	_ = v9
	if base.Ui32(l0) < base.Ui32(int32(6)) {
		v9 = l0*int32(52) + int32(18537440)
	} else {
		v9 = int32(0)
	}
	return v9
}
func F_wc_ecc_import_unsigned(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	v11 = int32(-173)
	if l0 == int32(0) {
		v128 = v11
		v145 = v128
	} else {
		if l1 == int32(0) {
			v128 = v11
			v145 = v128
		} else {
			if l2 == int32(0) {
				v128 = v11
				v145 = v128
			} else {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
				if l4 < v18 {
					v128 = v11
					v145 = v128
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v22 != int32(-1) {
						v25 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v25
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
						v29 = int32(-172)
						if base.Ui32(int32(16)) < base.Ui32(l4) {
							v128 = v29
							v145 = v128
						} else {
							if int32(base.Ui32(int32(114833))>>(uint(l4)%32))&int32(1) == int32(0) {
								v128 = v29
								v145 = v128
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32)+int32(18537804))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v42
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(15956576))), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v46
								v50 = l0 + int32(6208)
								v52 = l0 + int32(24)
								v54 = l0 + int32(2084)
								v56 = l0 + int32(4144)
								v57 = int32(0)
								v59 = F_sp_init_multi(m, v50, v52, v54, v56, v57, v57)
								mBase = m.M
								if v59 != 0 {
									v145 = int32(-125)
								} else {
									v61 = int32(-173)
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v69 = F_sp_read_unsigned_bin(m, v52, l1, v68)
									mBase = m.M
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
									if v71 == int32(1) {
										v74 = v61
									} else {
										v74 = v69
									}
									v75 = F_sp_unsigned_bin_size(m, v52)
									mBase = m.M
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
									if v77 < v75 {
										v79 = v61
									} else {
										v79 = v74
									}
									if v79 != 0 {
										v132 = v79
										F_sp_clear(m, v52)
										mBase = m.M
										F_sp_clear(m, v54)
										mBase = m.M
										F_sp_clear(m, v56)
										mBase = m.M
										F_sp_forcezero(m, v50)
										mBase = m.M
										v145 = v132
									} else {
										v84 = F_sp_read_unsigned_bin(m, v54, l2, v77)
										mBase = m.M
										v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
										v87 = F_sp_unsigned_bin_size(m, v54)
										mBase = m.M
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
										if v89 < v87 {
											v132 = int32(-173)
											F_sp_clear(m, v52)
											mBase = m.M
											F_sp_clear(m, v54)
											mBase = m.M
											F_sp_clear(m, v56)
											mBase = m.M
											F_sp_forcezero(m, v50)
											mBase = m.M
											v145 = v132
										} else {
											if v86&int32(255) == int32(1) {
												v97 = int32(-173)
											} else {
												v97 = v84
											}
											if v97 != 0 {
												v132 = v97
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
											} else {
												v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
												if v98 != 0 {
													v102 = F_sp_set(m, v56, int32(1))
													mBase = m.M
													if v102 != 0 {
														v132 = v102
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													} else {
														if l3 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
															v111 = F_sp_read_unsigned_bin(m, v50, l3, v110)
															mBase = m.M
															v113 = int32(-173)
															v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
															if v114 == int32(0) {
																v132 = v113
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
																if v117 == int32(1) {
																	v132 = v113
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	if v111 != 0 {
																		v132 = v111
																		F_sp_clear(m, v52)
																		mBase = m.M
																		F_sp_clear(m, v54)
																		mBase = m.M
																		F_sp_clear(m, v56)
																		mBase = m.M
																		F_sp_forcezero(m, v50)
																		mBase = m.M
																		v145 = v132
																	} else {
																		v128 = int32(0)
																		v145 = v128
																	}
																}
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
															v128 = int32(0)
															v145 = v128
														}
													}
												} else {
													v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
													if v99 != 0 {
														v102 = F_sp_set(m, v56, int32(1))
														mBase = m.M
														if v102 != 0 {
															v132 = v102
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															if l3 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
																v111 = F_sp_read_unsigned_bin(m, v50, l3, v110)
																mBase = m.M
																v113 = int32(-173)
																v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
																if v114 == int32(0) {
																	v132 = v113
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
																	if v117 == int32(1) {
																		v132 = v113
																		F_sp_clear(m, v52)
																		mBase = m.M
																		F_sp_clear(m, v54)
																		mBase = m.M
																		F_sp_clear(m, v56)
																		mBase = m.M
																		F_sp_forcezero(m, v50)
																		mBase = m.M
																		v145 = v132
																	} else {
																		if v111 != 0 {
																			v132 = v111
																			F_sp_clear(m, v52)
																			mBase = m.M
																			F_sp_clear(m, v54)
																			mBase = m.M
																			F_sp_clear(m, v56)
																			mBase = m.M
																			F_sp_forcezero(m, v50)
																			mBase = m.M
																			v145 = v132
																		} else {
																			v128 = int32(0)
																			v145 = v128
																		}
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
																v128 = int32(0)
																v145 = v128
															}
														}
													} else {
														v132 = int32(-215)
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v50 = l0 + int32(6208)
						v52 = l0 + int32(24)
						v54 = l0 + int32(2084)
						v56 = l0 + int32(4144)
						v57 = int32(0)
						v59 = F_sp_init_multi(m, v50, v52, v54, v56, v57, v57)
						mBase = m.M
						if v59 != 0 {
							v145 = int32(-125)
						} else {
							v61 = int32(-173)
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v69 = F_sp_read_unsigned_bin(m, v52, l1, v68)
							mBase = m.M
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
							if v71 == int32(1) {
								v74 = v61
							} else {
								v74 = v69
							}
							v75 = F_sp_unsigned_bin_size(m, v52)
							mBase = m.M
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							if v77 < v75 {
								v79 = v61
							} else {
								v79 = v74
							}
							if v79 != 0 {
								v132 = v79
								F_sp_clear(m, v52)
								mBase = m.M
								F_sp_clear(m, v54)
								mBase = m.M
								F_sp_clear(m, v56)
								mBase = m.M
								F_sp_forcezero(m, v50)
								mBase = m.M
								v145 = v132
							} else {
								v84 = F_sp_read_unsigned_bin(m, v54, l2, v77)
								mBase = m.M
								v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
								v87 = F_sp_unsigned_bin_size(m, v54)
								mBase = m.M
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
								if v89 < v87 {
									v132 = int32(-173)
									F_sp_clear(m, v52)
									mBase = m.M
									F_sp_clear(m, v54)
									mBase = m.M
									F_sp_clear(m, v56)
									mBase = m.M
									F_sp_forcezero(m, v50)
									mBase = m.M
									v145 = v132
								} else {
									if v86&int32(255) == int32(1) {
										v97 = int32(-173)
									} else {
										v97 = v84
									}
									if v97 != 0 {
										v132 = v97
										F_sp_clear(m, v52)
										mBase = m.M
										F_sp_clear(m, v54)
										mBase = m.M
										F_sp_clear(m, v56)
										mBase = m.M
										F_sp_forcezero(m, v50)
										mBase = m.M
										v145 = v132
									} else {
										v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))))
										if v98 != 0 {
											v102 = F_sp_set(m, v56, int32(1))
											mBase = m.M
											if v102 != 0 {
												v132 = v102
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
											} else {
												if l3 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
													v111 = F_sp_read_unsigned_bin(m, v50, l3, v110)
													mBase = m.M
													v113 = int32(-173)
													v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
													if v114 == int32(0) {
														v132 = v113
														F_sp_clear(m, v52)
														mBase = m.M
														F_sp_clear(m, v54)
														mBase = m.M
														F_sp_clear(m, v56)
														mBase = m.M
														F_sp_forcezero(m, v50)
														mBase = m.M
														v145 = v132
													} else {
														v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
														if v117 == int32(1) {
															v132 = v113
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															if v111 != 0 {
																v132 = v111
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																v128 = int32(0)
																v145 = v128
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
													v128 = int32(0)
													v145 = v128
												}
											}
										} else {
											v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
											if v99 != 0 {
												v102 = F_sp_set(m, v56, int32(1))
												mBase = m.M
												if v102 != 0 {
													v132 = v102
													F_sp_clear(m, v52)
													mBase = m.M
													F_sp_clear(m, v54)
													mBase = m.M
													F_sp_clear(m, v56)
													mBase = m.M
													F_sp_forcezero(m, v50)
													mBase = m.M
													v145 = v132
												} else {
													if l3 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
														v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
														v111 = F_sp_read_unsigned_bin(m, v50, l3, v110)
														mBase = m.M
														v113 = int32(-173)
														v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
														if v114 == int32(0) {
															v132 = v113
															F_sp_clear(m, v52)
															mBase = m.M
															F_sp_clear(m, v54)
															mBase = m.M
															F_sp_clear(m, v56)
															mBase = m.M
															F_sp_forcezero(m, v50)
															mBase = m.M
															v145 = v132
														} else {
															v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
															if v117 == int32(1) {
																v132 = v113
																F_sp_clear(m, v52)
																mBase = m.M
																F_sp_clear(m, v54)
																mBase = m.M
																F_sp_clear(m, v56)
																mBase = m.M
																F_sp_forcezero(m, v50)
																mBase = m.M
																v145 = v132
															} else {
																if v111 != 0 {
																	v132 = v111
																	F_sp_clear(m, v52)
																	mBase = m.M
																	F_sp_clear(m, v54)
																	mBase = m.M
																	F_sp_clear(m, v56)
																	mBase = m.M
																	F_sp_forcezero(m, v50)
																	mBase = m.M
																	v145 = v132
																} else {
																	v128 = int32(0)
																	v145 = v128
																}
															}
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
														v128 = int32(0)
														v145 = v128
													}
												}
											} else {
												v132 = int32(-215)
												F_sp_clear(m, v52)
												mBase = m.M
												F_sp_clear(m, v54)
												mBase = m.M
												F_sp_clear(m, v56)
												mBase = m.M
												F_sp_forcezero(m, v50)
												mBase = m.M
												v145 = v132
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
	return v145
}
