package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Create_func_cos12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(128))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18522012)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16387768)
		} else {
		}
		return v7
	}
}
func F__ZN15Create_func_kdf13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int64
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int64
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int64
	_ = v353
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l3 == v5 {
		v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v204
		v206 = int32(0)
		F_my_error(m, int32(1582), v206, v14)
		mBase = m.M
		v210 = m.ExcPending
		if v210 != 0 {
			return int32(0)
		} else {
			v374 = v206
			m.G0 = v14 + int32(16)
			return v374
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v18 == int32(0) {
			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v204
			v206 = int32(0)
			F_my_error(m, int32(1582), v206, v14)
			mBase = m.M
			v210 = m.ExcPending
			if v210 != 0 {
				return int32(0)
			} else {
				v374 = v206
				m.G0 = v14 + int32(16)
				return v374
			}
		} else {
			v21 = int32(18586424)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v22 == v21 {
				v36 = v21
				v37 = v5
				v38 = int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v30 = v28 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v30
				if v30 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				} else {
				}
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v36 = v26
				v37 = v30
				v38 = v35
			}
			if v18 == int32(1) {
				v112 = v22
				v113 = v37
				v114 = v5
				v115 = v5
			} else {
				v41 = int32(18586424)
				if v36 == v41 {
					v56 = v41
					v57 = int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v45
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					v49 = v47 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v49
					if v49 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					} else {
					}
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
					v56 = v45
					v57 = v54
				}
				if v18 == int32(2) {
					v112 = v57
					v113 = v56
					v114 = v5
					v115 = v5
				} else {
					v60 = int32(18586424)
					if v56 == v60 {
						v74 = v60
						v75 = v5
						v76 = int32(0)
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v64
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						v68 = v66 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v68
						if v68 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						} else {
						}
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
						v74 = v64
						v75 = v68
						v76 = v73
					}
					if v18 == int32(3) {
						v112 = v57
						v113 = v76
						v114 = v75
						v115 = v5
					} else {
						v79 = int32(18586424)
						if v74 == v79 {
							v94 = v79
							v95 = int32(0)
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v83
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							v87 = v85 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v87
							if v87 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
							} else {
							}
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
							v94 = v83
							v95 = v92
						}
						if v18 == int32(4) {
							v112 = v57
							v113 = v76
							v114 = v95
							v115 = v94
						} else {
							if v94 == int32(18586424) {
								v112 = v57
								v113 = v76
								v114 = v95
								v115 = int32(0)
							} else {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v101
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
								v105 = v103 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v105
								if v105 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
								} else {
								}
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
								v112 = v57
								v113 = v76
								v114 = v95
								v115 = v110
							}
						}
					}
				}
			}
			switch v18 - int32(2) {
			case 0:
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v120 = F_alloc_root(m, v118, int32(136))
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v120 == int32(0) {
						v374 = int32(0)
					} else {
						v133 = F__ZN4ItemC2EP3THD(m, v120, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 96, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 80, 4))) = int32(0)
						v138 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 112, 1))) = uint8(v138)
						v140 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 104, 8))) = v140
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 92, 4))) = v112
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 88, 4))) = v38
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 120, 8))) = v140
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16362360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 84, 4))) = v133 + int32(88)
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))))
						v153 = v151 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 68, 2))) = uint16(v153)
						v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 70, 2))))
						v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
						v157 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 2))) = uint16(v157)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = int32(16536156)
						v161 = v155 | v156
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 70, 2))) = uint16(v161)
						v374 = v133
					}
					m.G0 = v14 + int32(16)
					return v374
				}
			case 1:
				v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v165 = F_alloc_root(m, v163, int32(136))
				mBase = m.M
				v166 = m.ExcPending
				if v166 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v165 == int32(0) {
						v374 = int32(0)
						m.G0 = v14 + int32(16)
						return v374
					} else {
						v176 = F__ZN4ItemC2EP3THD(m, v165, l1)
						mBase = m.M
						v177 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 96, 4))) = v177
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 80, 4))) = v177
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(16279172)
						v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 68, 2))))
						v185 = v183 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 68, 2))) = uint16(v185)
						v188 = F_thd_alloc(m, l1, int32(12))
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							v190 = int32(m.ExcTag)
							v191 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v194 = F__ZN16Item_basic_valueD2Ev(m, v176)
							mBase = m.M
							v195 = m.ExcPending
							if v195 != 0 {
							} else {
								{
									m.ExcTag = uint32(v190)
									m.ExcVals[0] = uint64(v191)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 84, 4))) = v188
							if v188 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 96, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v38
								v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 4, 4))) = v112
								v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4))) = v113
							} else {
							}
							v351 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 112, 1))) = uint8(v351)
							v353 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 104, 8))) = v353
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 120, 8))) = v353
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(16362360)
							v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))))
							v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 70, 2))))
							v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
							v362 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 2))) = uint16(v362)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(16536156)
							v366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 70, 2))))
							v369 = v366 | (v359 | (v360 | v361))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 70, 2))) = uint16(v369)
							v374 = v176
							m.G0 = v14 + int32(16)
							return v374
						}
					}
				}
			case 2:
				v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v281 = F_alloc_root(m, v279, int32(136))
				mBase = m.M
				v282 = m.ExcPending
				if v282 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v288 = m.ExcPending
					if v288 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v281 == int32(0) {
						v374 = int32(0)
						m.G0 = v14 + int32(16)
						return v374
					} else {
						v292 = F__ZN4ItemC2EP3THD(m, v281, l1)
						mBase = m.M
						v293 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 96, 4))) = v293
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 80, 4))) = v293
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = int32(16279172)
						v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 68, 2))))
						v301 = v299 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 68, 2))) = uint16(v301)
						v304 = F_thd_alloc(m, l1, int32(16))
						mBase = m.M
						v305 = m.ExcPending
						if v305 != 0 {
							v306 = int32(m.ExcTag)
							v307 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v310 = F__ZN16Item_basic_valueD2Ev(m, v292)
							mBase = m.M
							v311 = m.ExcPending
							if v311 != 0 {
							} else {
								{
									m.ExcTag = uint32(v306)
									m.ExcVals[0] = uint64(v307)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 84, 4))) = v304
							if v304 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 96, 4))) = int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = v38
								v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4))) = v112
								v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4))) = v113
								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 12, 4))) = v114
							} else {
							}
							v323 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 112, 1))) = uint8(v323)
							v325 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 104, 8))) = v325
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 120, 8))) = v325
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = int32(16362360)
							v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 70, 2))))
							v332 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))))
							v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 70, 2))))
							v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
							v335 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 2))) = uint16(v335)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = int32(16536156)
							v341 = v331 | (v332 | (v333 | v334))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 70, 2))) = uint16(v341)
							v374 = v292
							m.G0 = v14 + int32(16)
							return v374
						}
					}
				}
			case 3:
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v213 = F_alloc_root(m, v211, int32(136))
				mBase = m.M
				v214 = m.ExcPending
				if v214 != 0 {
					m.ExcPending = 0
					m.G0 = v14
					F__ZSt9terminatev(m)
					mBase = m.M
					v220 = m.ExcPending
					if v220 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v213 == int32(0) {
						v374 = int32(0)
						m.G0 = v14 + int32(16)
						return v374
					} else {
						v224 = F__ZN4ItemC2EP3THD(m, v213, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 96, 4))) = int32(5)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 80, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = int32(16279172)
						v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 2))))
						v233 = v231 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 2))) = uint16(v233)
						v236 = F_thd_alloc(m, l1, int32(20))
						mBase = m.M
						v237 = m.ExcPending
						if v237 != 0 {
							v238 = int32(m.ExcTag)
							v239 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							v242 = F__ZN16Item_basic_valueD2Ev(m, v224)
							mBase = m.M
							v243 = m.ExcPending
							if v243 != 0 {
							} else {
								{
									m.ExcTag = uint32(v238)
									m.ExcVals[0] = uint64(v239)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4))) = v236
							if v236 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 96, 4))) = int32(5)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v38
								v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v112
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 4))) = v113
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 12, 4))) = v114
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4))) = v115
							} else {
							}
							v257 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 112, 1))) = uint8(v257)
							v259 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 104, 8))) = v259
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 120, 8))) = v259
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = int32(16362360)
							v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 70, 2))))
							v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 70, 2))))
							v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))))
							v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 70, 2))))
							v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 70, 2))))
							v270 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 8, 2))) = uint16(v270)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = int32(16536156)
							v277 = v265 | (v266 | (v267 | (v268 | v269)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 70, 2))) = uint16(v277)
							v374 = v224
							m.G0 = v14 + int32(16)
							return v374
						}
					}
				}
			default:
				v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v204
				v206 = int32(0)
				F_my_error(m, int32(1582), v206, v14)
				mBase = m.M
				v210 = m.ExcPending
				if v210 != 0 {
					return int32(0)
				} else {
					v374 = v206
					m.G0 = v14 + int32(16)
					return v374
				}
			}
		}
	}
}
