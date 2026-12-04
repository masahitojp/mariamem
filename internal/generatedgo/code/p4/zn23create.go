package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN23Create_func_aes_encrypt13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int64
	_ = v119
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
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int64
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int64
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294, v294__h uint64
	_, _ = v294, v294__h
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l3 == v5 {
		v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v191
		v193 = int32(0)
		F_my_error(m, int32(1582), v193, v13)
		mBase = m.M
		v197 = m.ExcPending
		if v197 != 0 {
			return int32(0)
		} else {
			v311 = v193
			m.G0 = v13 + int32(16)
			return v311
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v17 == int32(0) {
			v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v191
			v193 = int32(0)
			F_my_error(m, int32(1582), v193, v13)
			mBase = m.M
			v197 = m.ExcPending
			if v197 != 0 {
				return int32(0)
			} else {
				v311 = v193
				m.G0 = v13 + int32(16)
				return v311
			}
		} else {
			v20 = int32(18586424)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v21 == v20 {
				v35 = v20
				v36 = v5
				v37 = int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v25
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v29 = v27 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v29
				if v29 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				} else {
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
				v35 = v25
				v36 = v29
				v37 = v34
			}
			if v17 == int32(1) {
				v92 = v21
				v93 = v36
				v94 = v5
			} else {
				v40 = int32(18586424)
				if v35 == v40 {
					v55 = v40
					v56 = int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v44
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
					v48 = v46 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v48
					if v48 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					} else {
					}
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
					v55 = v44
					v56 = v53
				}
				if v17 == int32(2) {
					v92 = v56
					v93 = v55
					v94 = v5
				} else {
					v59 = int32(18586424)
					if v55 == v59 {
						v73 = v59
						v74 = v5
						v75 = int32(0)
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v63
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						v67 = v65 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v67
						if v67 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						} else {
						}
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
						v73 = v63
						v74 = v67
						v75 = v72
					}
					if v17 == int32(3) {
						v92 = v56
						v93 = v75
						v94 = v74
					} else {
						if v73 == int32(18586424) {
							v92 = v56
							v93 = v75
							v94 = int32(0)
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v81
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							v85 = v83 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v85
							if v85 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
							} else {
							}
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
							v92 = v56
							v93 = v75
							v94 = v90
						}
					}
				}
			}
			switch v17 - int32(2) {
			case 0:
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v99 = F_alloc_root(m, v97, int32(168))
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v99 == int32(0) {
						v311 = int32(0)
					} else {
						v112 = F__ZN4ItemC2EP3THD(m, v99, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 96, 4))) = int32(2)
						v115 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 80, 4))) = v115
						v117 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 112, 1))) = uint8(v117)
						v119 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 104, 8))) = v119
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 92, 4))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 88, 4))) = v37
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 8))) = v119
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(16362360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 84, 4))) = v112 + int32(88)
						v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 2))))
						v132 = v130 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 68, 2))) = uint16(v132)
						v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 70, 2))))
						v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 128, 4))) = int32(18521900)
						v138 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 2))) = uint16(v138)
						v140, v140__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v112, int32(132), v140, v140__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 148, 2))) = uint16(v115)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 152, 4))) = v117
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = int32(16534300)
						v149 = v134 | v135
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 70, 2))) = uint16(v149)
						v311 = v112
					}
					m.G0 = v13 + int32(16)
					return v311
				}
			case 1:
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v153 = F_alloc_root(m, v151, int32(168))
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v153 == int32(0) {
						v311 = int32(0)
						m.G0 = v13 + int32(16)
						return v311
					} else {
						v164 = F__ZN4ItemC2EP3THD(m, v153, l1)
						mBase = m.M
						v165 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 96, 4))) = v165
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 80, 4))) = v165
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16279172)
						v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 68, 2))))
						v173 = v171 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 68, 2))) = uint16(v173)
						v176 = F_thd_alloc(m, l1, int32(12))
						mBase = m.M
						v177 = m.ExcPending
						if v177 != 0 {
							v178 = int32(m.ExcTag)
							v179 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v182 = F__ZN16Item_basic_valueD2Ev(m, v164)
							mBase = m.M
							v183 = m.ExcPending
							if v183 != 0 {
							} else {
								{
									m.ExcTag = uint32(v178)
									m.ExcVals[0] = uint64(v179)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 84, 4))) = v176
							if v176 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 96, 4))) = int32(3)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v37
								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4))) = v92
								v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4))) = v93
							} else {
							}
							v279 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 112, 1))) = uint8(v279)
							v281 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 104, 8))) = v281
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 120, 8))) = v281
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16362360)
							v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 70, 2))))
							v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 70, 2))))
							v289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 128, 4))) = int32(18521900)
							v292 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v292)
							v294, v294__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v164, int32(132), v294, v294__h)
							v297 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 148, 2))) = uint16(v297)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 152, 4))) = v279
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16534300)
							v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 70, 2))))
							v306 = v303 | (v287 | (v289 | v288))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 70, 2))) = uint16(v306)
							v311 = v164
							m.G0 = v13 + int32(16)
							return v311
						}
					}
				}
			case 2:
				v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v200 = F_alloc_root(m, v198, int32(168))
				mBase = m.M
				v201 = m.ExcPending
				if v201 != 0 {
					m.ExcPending = 0
					m.G0 = v13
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
					if v200 == int32(0) {
						v311 = int32(0)
						m.G0 = v13 + int32(16)
						return v311
					} else {
						v211 = F__ZN4ItemC2EP3THD(m, v200, l1)
						mBase = m.M
						v212 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 96, 4))) = v212
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 80, 4))) = v212
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = int32(16279172)
						v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 68, 2))))
						v220 = v218 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 68, 2))) = uint16(v220)
						v223 = F_thd_alloc(m, l1, int32(16))
						mBase = m.M
						v224 = m.ExcPending
						if v224 != 0 {
							v225 = int32(m.ExcTag)
							v226 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							v229 = F__ZN16Item_basic_valueD2Ev(m, v211)
							mBase = m.M
							v230 = m.ExcPending
							if v230 != 0 {
							} else {
								{
									m.ExcTag = uint32(v225)
									m.ExcVals[0] = uint64(v226)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 84, 4))) = v223
							if v223 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 96, 4))) = int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v37
								v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4))) = v92
								v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 4))) = v93
								v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4))) = v94
							} else {
							}
							v242 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 112, 1))) = uint8(v242)
							v244 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 104, 8))) = v244
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 120, 8))) = v244
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = int32(16362360)
							v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 70, 2))))
							v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 70, 2))))
							v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 70, 2))))
							v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 128, 4))) = int32(18521900)
							v256 = int32(39)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 2))) = uint16(v256)
							v258, v258__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v211, int32(132), v258, v258__h)
							v261 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 148, 2))) = uint16(v261)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 152, 4))) = v242
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = int32(16534300)
							v269 = v250 | (v251 | (v252 | v253))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 70, 2))) = uint16(v269)
							v311 = v211
							m.G0 = v13 + int32(16)
							return v311
						}
					}
				}
			default:
				v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v191
				v193 = int32(0)
				F_my_error(m, int32(1582), v193, v13)
				mBase = m.M
				v197 = m.ExcPending
				if v197 != 0 {
					return int32(0)
				} else {
					v311 = v193
					m.G0 = v13 + int32(16)
					return v311
				}
			}
		}
	}
}
func F__ZN23Create_func_date_format13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int64
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int64
	_ = v171
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l3 == int32(0) {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v50
		v52 = int32(0)
		F_my_error(m, int32(1582), v52, v10)
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			v208 = v52
			m.G0 = v10 + int32(16)
			return v208
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		switch v14 - int32(2) {
		case 0:
			v17 = int32(0)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v18 == int32(18586424) {
				v35 = v17
				v37 = int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v22
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
				if v22 == int32(18586424) {
					v35 = v17
					v37 = v26
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v29
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v35 = v34
					v37 = v26
				}
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v40 = F_alloc_root(m, v38, int32(168))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v40 == int32(0) {
					v208 = int32(0)
				} else {
					v164 = F__ZN4ItemC2EP3THD(m, v40, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 96, 4))) = int32(2)
					v167 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 80, 4))) = v167
					v169 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 112, 1))) = uint8(v169)
					v171 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 104, 8))) = v171
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 92, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 88, 4))) = v37
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 120, 8))) = v171
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 84, 4))) = v164 + int32(88)
					v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 68, 2))))
					v184 = v182 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 68, 2))) = uint16(v184)
					v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 70, 2))))
					v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))))
					v188 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 2))) = uint16(v188)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 136, 4))) = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 128, 4))) = v167
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = int32(16666340)
					v196, v196__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v164, int32(140), v196, v196__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 156, 2))) = uint16(v167)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 160, 1))) = uint8(v167)
					v203 = v186 | v187
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 70, 2))) = uint16(v203)
					v208 = v164
				}
				m.G0 = v10 + int32(16)
				return v208
			}
		case 1:
			v57 = int32(0)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v58 == int32(18586424) {
				v61 = int32(0)
				v84 = v57
				v85 = v61
				v86 = v61
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v63
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
				if v63 == int32(18586424) {
					v84 = v57
					v85 = int32(0)
					v86 = v67
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v71
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
					if v71 == int32(18586424) {
						v84 = v57
						v85 = v75
						v86 = v67
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v78
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
						v84 = v83
						v85 = v75
						v86 = v67
					}
				}
			}
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v90 = F_alloc_root(m, v88, int32(168))
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v90 == int32(0) {
					v208 = int32(0)
					m.G0 = v10 + int32(16)
					return v208
				} else {
					v101 = F__ZN4ItemC2EP3THD(m, v90, l1)
					mBase = m.M
					v102 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 96, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 80, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16279172)
					v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))))
					v110 = v108 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))) = uint16(v110)
					v113 = F_thd_alloc(m, l1, int32(12))
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						v115 = int32(m.ExcTag)
						v116 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v119 = F__ZN16Item_basic_valueD2Ev(m, v101)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
						} else {
							{
								m.ExcTag = uint32(v115)
								m.ExcVals[0] = uint64(v116)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 84, 4))) = v113
						if v113 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 96, 4))) = int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v86
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v85
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v84
						} else {
						}
						v130 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 112, 1))) = uint8(v130)
						v132 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 104, 8))) = v132
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 120, 8))) = v132
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16362360)
						v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 70, 2))))
						v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 70, 2))))
						v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 70, 2))))
						v141 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 2))) = uint16(v141)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 136, 4))) = int32(18521900)
						v145 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 128, 4))) = v145
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16666340)
						v149, v149__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v101, int32(140), v149, v149__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 156, 2))) = uint16(v145)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 160, 1))) = uint8(v145)
						v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 70, 2))))
						v159 = v156 | (v138 | (v140 | v139))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 70, 2))) = uint16(v159)
						v208 = v101
						m.G0 = v10 + int32(16)
						return v208
					}
				}
			}
		default:
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v50
			v52 = int32(0)
			F_my_error(m, int32(1582), v52, v10)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v208 = v52
				m.G0 = v10 + int32(16)
				return v208
			}
		}
	}
}
func F__ZN23Create_func_json_object13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l3 != 0 {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
		if v9&int32(1) != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
			v14 = int32(0)
			F_my_error(m, int32(1582), v14, v7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v91 = v14
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v92 + int32(1)
				m.G0 = v7 + int32(16)
				return v91
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = F_alloc_root(m, v21, int32(264))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v23 == int32(0) {
					v91 = int32(0)
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v92 + int32(1)
					m.G0 = v7 + int32(16)
					return v91
				} else {
					v34 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v23, l1, l3)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 4))) = int32(18521900)
						v38 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 2))) = uint16(v38)
						v40, v40__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v34, int32(132), v40, v40__h)
						v43 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 2))) = uint16(v43)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(16727804)
						v91 = v34
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v92 + int32(1)
						m.G0 = v7 + int32(16)
						return v91
					}
				}
			}
		}
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v49 = F_alloc_root(m, v47, int32(264))
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v49 == int32(0) {
				v91 = int32(0)
			} else {
				v60 = F__ZN4ItemC2EP3THD(m, v49, l1)
				mBase = m.M
				v61 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 8))) = v61
				v63 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 1))) = uint8(v63)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 8))) = v61
				v67 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = v67
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 8))) = v61
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))) = uint16(v67)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 4))) = int32(18521900)
				v75 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))) = uint16(v75)
				v77, v77__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v60, int32(132), v77, v77__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 2))) = uint16(v67)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 152, 4))) = v67
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16727804)
				v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
				v88 = v86 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v88)
				v91 = v60
			}
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v92 + int32(1)
			m.G0 = v7 + int32(16)
			return v91
		}
	}
}
