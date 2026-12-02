package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9FT_SELECTD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16762636)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v20 = F__ZN18QUICK_RANGE_SELECTD2Ev(m, l0)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) float64 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v57 float64
	_ = v57
	var v58 float64
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 float64
	_ = v68
	var v69 float64
	_ = v69
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 float64
	_ = v82
	var v85 float64
	_ = v85
	var v89 float64
	_ = v89
	var v90 float64
	_ = v90
	var v93 float64
	_ = v93
	var v104 float64
	_ = v104
	var v108 float64
	_ = v108
	var v112 float64
	_ = v112
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v140 float64
	_ = v140
	var v144 int32
	_ = v144
	var v145 float64
	_ = v145
	var v146 float64
	_ = v146
	var v151 float64
	_ = v151
	var v153 float64
	_ = v153
	var v155 float64
	_ = v155
	var v158 float64
	_ = v158
	var v162 float64
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v185 float64
	_ = v185
	var v189 int32
	_ = v189
	var v190 float64
	_ = v190
	var v191 float64
	_ = v191
	var v196 float64
	_ = v196
	var v198 float64
	_ = v198
	var v200 float64
	_ = v200
	var v203 float64
	_ = v203
	var v207 float64
	_ = v207
	var v214 float64
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v234 float64
	_ = v234
	var v238 int32
	_ = v238
	var v239 float64
	_ = v239
	var v240 float64
	_ = v240
	var v246 float64
	_ = v246
	var v247 float64
	_ = v247
	var v249 float64
	_ = v249
	var v251 float64
	_ = v251
	var v253 float64
	_ = v253
	var v263 float64
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v283 float64
	_ = v283
	var v287 int32
	_ = v287
	var v288 float64
	_ = v288
	var v289 float64
	_ = v289
	var v295 float64
	_ = v295
	var v296 float64
	_ = v296
	var v298 float64
	_ = v298
	var v300 float64
	_ = v300
	var v302 float64
	_ = v302
	var v310 float64
	_ = v310
	var v316 int64
	_ = v316
	var v321 int32
	_ = v321
	var v343 float64
	_ = v343
	var v377 float64
	_ = v377
	var v381 float64
	_ = v381
	var v412 float64
	_ = v412
	var v413 float64
	_ = v413
	var v418 float64
	_ = v418
	var v423 float64
	_ = v423
	var v427 float64
	_ = v427
	var v436 float64
	_ = v436
	var v445 float64
	_ = v445
	var v449 float64
	_ = v449
	var v450 float64
	_ = v450
	var v458 float64
	_ = v458
	var v470 float64
	_ = v470
	v11 = m.G0
	v13 = v11 - int32(48)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return float64(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
		if v21 == int32(4) {
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v24)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 5, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 21, 4))) = v27
			base.Simd_p_fx572(m, v26, v13)
			if base.Ui32(v27-int32(8)) < base.Ui32(int32(-7)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
				v470 = float64(-1)
				m.G0 = v13 + int32(48)
				return v470
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27<<(uint(int32(2))%32))), 18559024, 4)))
				if v39 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
					v470 = float64(-1)
					m.G0 = v13 + int32(48)
					return v470
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v13+int32(4))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return float64(0)
					} else {
						if v45 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
							v470 = float64(-1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v13 + int32(41)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v13 + int32(16) | int32(9)
							v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 25, 8)))
							v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 33, 8)))
							v72 = v57
							v73 = v58
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if base.Ui32(v74) < base.Ui32(v75+int32(16)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
								v470 = float64(-1)
							} else {
								v82 = float64(3.141592653589793)
								v85 = base.F64_div(base.F64_mul(v72, v82), float64(180))
								if base.F64_le(base.F64_abs(v85), v82) != 0 {
									v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
									v90 = float64(3.141592653589793)
									v93 = base.F64_div(base.F64_mul(v89, v90), float64(180))
									if base.F64_le(base.F64_abs(v93), v90) != 0 {
										v104 = base.F64_div(base.F64_mul(v73, float64(3.141592653589793)), float64(180))
										if base.F64_le(base.F64_abs(v104), float64(1.5707963267948966)) != 0 {
											v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
											v112 = base.F64_div(base.F64_mul(v108, float64(3.141592653589793)), float64(180))
											if base.F64_le(base.F64_abs(v112), float64(1.5707963267948966)) != 0 {
												v124 = m.G0
												v126 = v124 - int32(16)
												m.G0 = v126
												v133 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v112))>>(uint(int64(32))%64))) & int32(2147483647)
												if base.Ui32(v133) <= base.Ui32(int32(1072243195)) {
													if base.Ui32(v133) < base.Ui32(int32(1044816030)) {
														v162 = float64(1)
													} else {
														v140 = F___cos(m, v112, float64(0))
														mBase = m.M
														v162 = v140
													}
												} else {
													if base.Ui32(int32(2146435072)) <= base.Ui32(v133) {
														v162 = base.F64_sub(v112, v112)
													} else {
														v144 = F___rem_pio2(m, v112, v126)
														mBase = m.M
														v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
														v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
														switch v144&int32(3) - int32(1) {
														case 0:
															v153 = F___sin(m, v146, v145, int32(1))
															mBase = m.M
															v162 = base.F64_neg(v153)
														case 1:
															v155 = F___cos(m, v146, v145)
															mBase = m.M
															v162 = base.F64_neg(v155)
														case 2:
															v158 = F___sin(m, v146, v145, int32(1))
															mBase = m.M
															v162 = v158
														default:
															v151 = F___cos(m, v146, v145)
															mBase = m.M
															v162 = v151
														}
													}
												}
												m.G0 = v126 + int32(16)
												v169 = m.G0
												v171 = v169 - int32(16)
												m.G0 = v171
												v178 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v104))>>(uint(int64(32))%64))) & int32(2147483647)
												if base.Ui32(v178) <= base.Ui32(int32(1072243195)) {
													if base.Ui32(v178) < base.Ui32(int32(1044816030)) {
														v207 = float64(1)
													} else {
														v185 = F___cos(m, v104, float64(0))
														mBase = m.M
														v207 = v185
													}
												} else {
													if base.Ui32(int32(2146435072)) <= base.Ui32(v178) {
														v207 = base.F64_sub(v104, v104)
													} else {
														v189 = F___rem_pio2(m, v104, v171)
														mBase = m.M
														v190 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 8)))
														v191 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
														switch v189&int32(3) - int32(1) {
														case 0:
															v198 = F___sin(m, v191, v190, int32(1))
															mBase = m.M
															v207 = base.F64_neg(v198)
														case 1:
															v200 = F___cos(m, v191, v190)
															mBase = m.M
															v207 = base.F64_neg(v200)
														case 2:
															v203 = F___sin(m, v191, v190, int32(1))
															mBase = m.M
															v207 = v203
														default:
															v196 = F___cos(m, v191, v190)
															mBase = m.M
															v207 = v196
														}
													}
												}
												m.G0 = v171 + int32(16)
												v214 = base.F64_mul(base.F64_sub(v85, v93), float64(0.5))
												v218 = m.G0
												v220 = v218 - int32(16)
												m.G0 = v220
												v227 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v214))>>(uint(int64(32))%64))) & int32(2147483647)
												if base.Ui32(v227) <= base.Ui32(int32(1072243195)) {
													if base.Ui32(v227) < base.Ui32(int32(1045430272)) {
														v253 = v214
													} else {
														v234 = F___sin(m, v214, float64(0), int32(0))
														mBase = m.M
														v253 = v234
													}
												} else {
													if base.Ui32(int32(2146435072)) <= base.Ui32(v227) {
														v253 = base.F64_sub(v214, v214)
													} else {
														v238 = F___rem_pio2(m, v214, v220)
														mBase = m.M
														v239 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8)))
														v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
														switch v238&int32(3) - int32(1) {
														case 0:
															v247 = F___cos(m, v240, v239)
															mBase = m.M
															v253 = v247
														case 1:
															v249 = F___sin(m, v240, v239, int32(1))
															mBase = m.M
															v253 = base.F64_neg(v249)
														case 2:
															v251 = F___cos(m, v240, v239)
															mBase = m.M
															v253 = base.F64_neg(v251)
														default:
															v246 = F___sin(m, v240, v239, int32(1))
															mBase = m.M
															v253 = v246
														}
													}
												}
												m.G0 = v220 + int32(16)
												v263 = base.F64_mul(base.F64_sub(v104, v112), float64(0.5))
												v267 = m.G0
												v269 = v267 - int32(16)
												m.G0 = v269
												v276 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v263))>>(uint(int64(32))%64))) & int32(2147483647)
												if base.Ui32(v276) <= base.Ui32(int32(1072243195)) {
													if base.Ui32(v276) < base.Ui32(int32(1045430272)) {
														v302 = v263
													} else {
														v283 = F___sin(m, v263, float64(0), int32(0))
														mBase = m.M
														v302 = v283
													}
												} else {
													if base.Ui32(int32(2146435072)) <= base.Ui32(v276) {
														v302 = base.F64_sub(v263, v263)
													} else {
														v287 = F___rem_pio2(m, v263, v269)
														mBase = m.M
														v288 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 8)))
														v289 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8)))
														switch v287&int32(3) - int32(1) {
														case 0:
															v296 = F___cos(m, v289, v288)
															mBase = m.M
															v302 = v296
														case 1:
															v298 = F___sin(m, v289, v288, int32(1))
															mBase = m.M
															v302 = base.F64_neg(v298)
														case 2:
															v300 = F___cos(m, v289, v288)
															mBase = m.M
															v302 = base.F64_neg(v300)
														default:
															v295 = F___sin(m, v289, v288, int32(1))
															mBase = m.M
															v302 = v295
														}
													}
												}
												m.G0 = v269 + int32(16)
												v310 = base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(v162, v207), base.F64_mul(v253, v253)), base.F64_mul(v302, v302)))
												v316 = base.I64_reinterpret_f64(v310)
												v321 = base.I32_wrap_i64(int64(base.Ui64(v316)>>(uint(int64(32))%64))) & int32(2147483647)
												if base.Ui32(int32(1072693248)) <= base.Ui32(v321) {
													if base.I32_wrap_i64(v316)|(v321-int32(1072693248)) == int32(0) {
														v458 = base.F64_add(base.F64_mul(v310, float64(1.5707963267948966)), float64(7.52316384526264e-37))
													} else {
														v458 = base.F64_div(float64(0), base.F64_sub(v310, v310))
													}
												} else {
													if base.Ui32(v321) <= base.Ui32(int32(1071644671)) {
														if base.Ui32(v321+int32(-1048576)) < base.Ui32(int32(1044381696)) {
															v450 = v310
															v458 = v450
														} else {
															v343 = base.F64_mul(v310, v310)
															v458 = base.F64_add(base.F64_mul(v310, base.F64_div(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), v310)
														}
													} else {
														v377 = float64(1)
														v381 = base.F64_mul(base.F64_sub(v377, base.F64_abs(v310)), float64(0.5))
														v412 = base.F64_div(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v377))
														v413 = base.F64_sqrt(v381)
														if base.Ui32(int32(1072640819)) <= base.Ui32(v321) {
															v418 = base.F64_add(base.F64_mul(v413, v412), v413)
															v445 = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(v418, v418), float64(-6.123233995736766e-17)))
														} else {
															v423 = float64(0.7853981633974483)
															v427 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v413) & int64(-4294967296))
															v436 = base.F64_div(base.F64_sub(v381, base.F64_mul(v427, v427)), base.F64_add(v413, v427))
															v445 = base.F64_add(base.F64_sub(base.F64_sub(v423, base.F64_add(v427, v427)), base.F64_sub(base.F64_mul(base.F64_add(v413, v413), v412), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(v436, v436)))), v423)
														}
														if v316 < int64(0) {
															v449 = base.F64_neg(v445)
														} else {
															v449 = v445
														}
														v450 = v449
														v458 = v450
													}
												}
												v470 = base.F64_mul(base.F64_add(l2, l2), v458)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
												v470 = float64(-1)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
											v470 = float64(-1)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
										v470 = float64(-1)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
									v470 = float64(-1)
								}
							}
						}
						m.G0 = v13 + int32(48)
						return v470
					}
				}
			}
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v63) < base.Ui32(v64+int32(16)) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
				v470 = float64(-1)
			} else {
				v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
				v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8)))
				v72 = v68
				v73 = v69
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if base.Ui32(v74) < base.Ui32(v75+int32(16)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(2)
					v470 = float64(-1)
				} else {
					v82 = float64(3.141592653589793)
					v85 = base.F64_div(base.F64_mul(v72, v82), float64(180))
					if base.F64_le(base.F64_abs(v85), v82) != 0 {
						v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
						v90 = float64(3.141592653589793)
						v93 = base.F64_div(base.F64_mul(v89, v90), float64(180))
						if base.F64_le(base.F64_abs(v93), v90) != 0 {
							v104 = base.F64_div(base.F64_mul(v73, float64(3.141592653589793)), float64(180))
							if base.F64_le(base.F64_abs(v104), float64(1.5707963267948966)) != 0 {
								v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 8)))
								v112 = base.F64_div(base.F64_mul(v108, float64(3.141592653589793)), float64(180))
								if base.F64_le(base.F64_abs(v112), float64(1.5707963267948966)) != 0 {
									v124 = m.G0
									v126 = v124 - int32(16)
									m.G0 = v126
									v133 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v112))>>(uint(int64(32))%64))) & int32(2147483647)
									if base.Ui32(v133) <= base.Ui32(int32(1072243195)) {
										if base.Ui32(v133) < base.Ui32(int32(1044816030)) {
											v162 = float64(1)
										} else {
											v140 = F___cos(m, v112, float64(0))
											mBase = m.M
											v162 = v140
										}
									} else {
										if base.Ui32(int32(2146435072)) <= base.Ui32(v133) {
											v162 = base.F64_sub(v112, v112)
										} else {
											v144 = F___rem_pio2(m, v112, v126)
											mBase = m.M
											v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8)))
											v146 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8)))
											switch v144&int32(3) - int32(1) {
											case 0:
												v153 = F___sin(m, v146, v145, int32(1))
												mBase = m.M
												v162 = base.F64_neg(v153)
											case 1:
												v155 = F___cos(m, v146, v145)
												mBase = m.M
												v162 = base.F64_neg(v155)
											case 2:
												v158 = F___sin(m, v146, v145, int32(1))
												mBase = m.M
												v162 = v158
											default:
												v151 = F___cos(m, v146, v145)
												mBase = m.M
												v162 = v151
											}
										}
									}
									m.G0 = v126 + int32(16)
									v169 = m.G0
									v171 = v169 - int32(16)
									m.G0 = v171
									v178 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v104))>>(uint(int64(32))%64))) & int32(2147483647)
									if base.Ui32(v178) <= base.Ui32(int32(1072243195)) {
										if base.Ui32(v178) < base.Ui32(int32(1044816030)) {
											v207 = float64(1)
										} else {
											v185 = F___cos(m, v104, float64(0))
											mBase = m.M
											v207 = v185
										}
									} else {
										if base.Ui32(int32(2146435072)) <= base.Ui32(v178) {
											v207 = base.F64_sub(v104, v104)
										} else {
											v189 = F___rem_pio2(m, v104, v171)
											mBase = m.M
											v190 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 8)))
											v191 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
											switch v189&int32(3) - int32(1) {
											case 0:
												v198 = F___sin(m, v191, v190, int32(1))
												mBase = m.M
												v207 = base.F64_neg(v198)
											case 1:
												v200 = F___cos(m, v191, v190)
												mBase = m.M
												v207 = base.F64_neg(v200)
											case 2:
												v203 = F___sin(m, v191, v190, int32(1))
												mBase = m.M
												v207 = v203
											default:
												v196 = F___cos(m, v191, v190)
												mBase = m.M
												v207 = v196
											}
										}
									}
									m.G0 = v171 + int32(16)
									v214 = base.F64_mul(base.F64_sub(v85, v93), float64(0.5))
									v218 = m.G0
									v220 = v218 - int32(16)
									m.G0 = v220
									v227 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v214))>>(uint(int64(32))%64))) & int32(2147483647)
									if base.Ui32(v227) <= base.Ui32(int32(1072243195)) {
										if base.Ui32(v227) < base.Ui32(int32(1045430272)) {
											v253 = v214
										} else {
											v234 = F___sin(m, v214, float64(0), int32(0))
											mBase = m.M
											v253 = v234
										}
									} else {
										if base.Ui32(int32(2146435072)) <= base.Ui32(v227) {
											v253 = base.F64_sub(v214, v214)
										} else {
											v238 = F___rem_pio2(m, v214, v220)
											mBase = m.M
											v239 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 8)))
											v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8)))
											switch v238&int32(3) - int32(1) {
											case 0:
												v247 = F___cos(m, v240, v239)
												mBase = m.M
												v253 = v247
											case 1:
												v249 = F___sin(m, v240, v239, int32(1))
												mBase = m.M
												v253 = base.F64_neg(v249)
											case 2:
												v251 = F___cos(m, v240, v239)
												mBase = m.M
												v253 = base.F64_neg(v251)
											default:
												v246 = F___sin(m, v240, v239, int32(1))
												mBase = m.M
												v253 = v246
											}
										}
									}
									m.G0 = v220 + int32(16)
									v263 = base.F64_mul(base.F64_sub(v104, v112), float64(0.5))
									v267 = m.G0
									v269 = v267 - int32(16)
									m.G0 = v269
									v276 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v263))>>(uint(int64(32))%64))) & int32(2147483647)
									if base.Ui32(v276) <= base.Ui32(int32(1072243195)) {
										if base.Ui32(v276) < base.Ui32(int32(1045430272)) {
											v302 = v263
										} else {
											v283 = F___sin(m, v263, float64(0), int32(0))
											mBase = m.M
											v302 = v283
										}
									} else {
										if base.Ui32(int32(2146435072)) <= base.Ui32(v276) {
											v302 = base.F64_sub(v263, v263)
										} else {
											v287 = F___rem_pio2(m, v263, v269)
											mBase = m.M
											v288 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 8, 8)))
											v289 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8)))
											switch v287&int32(3) - int32(1) {
											case 0:
												v296 = F___cos(m, v289, v288)
												mBase = m.M
												v302 = v296
											case 1:
												v298 = F___sin(m, v289, v288, int32(1))
												mBase = m.M
												v302 = base.F64_neg(v298)
											case 2:
												v300 = F___cos(m, v289, v288)
												mBase = m.M
												v302 = base.F64_neg(v300)
											default:
												v295 = F___sin(m, v289, v288, int32(1))
												mBase = m.M
												v302 = v295
											}
										}
									}
									m.G0 = v269 + int32(16)
									v310 = base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(v162, v207), base.F64_mul(v253, v253)), base.F64_mul(v302, v302)))
									v316 = base.I64_reinterpret_f64(v310)
									v321 = base.I32_wrap_i64(int64(base.Ui64(v316)>>(uint(int64(32))%64))) & int32(2147483647)
									if base.Ui32(int32(1072693248)) <= base.Ui32(v321) {
										if base.I32_wrap_i64(v316)|(v321-int32(1072693248)) == int32(0) {
											v458 = base.F64_add(base.F64_mul(v310, float64(1.5707963267948966)), float64(7.52316384526264e-37))
										} else {
											v458 = base.F64_div(float64(0), base.F64_sub(v310, v310))
										}
									} else {
										if base.Ui32(v321) <= base.Ui32(int32(1071644671)) {
											if base.Ui32(v321+int32(-1048576)) < base.Ui32(int32(1044381696)) {
												v450 = v310
												v458 = v450
											} else {
												v343 = base.F64_mul(v310, v310)
												v458 = base.F64_add(base.F64_mul(v310, base.F64_div(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, base.F64_add(base.F64_mul(v343, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), v310)
											}
										} else {
											v377 = float64(1)
											v381 = base.F64_mul(base.F64_sub(v377, base.F64_abs(v310)), float64(0.5))
											v412 = base.F64_div(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, base.F64_add(base.F64_mul(v381, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v377))
											v413 = base.F64_sqrt(v381)
											if base.Ui32(int32(1072640819)) <= base.Ui32(v321) {
												v418 = base.F64_add(base.F64_mul(v413, v412), v413)
												v445 = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(v418, v418), float64(-6.123233995736766e-17)))
											} else {
												v423 = float64(0.7853981633974483)
												v427 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v413) & int64(-4294967296))
												v436 = base.F64_div(base.F64_sub(v381, base.F64_mul(v427, v427)), base.F64_add(v413, v427))
												v445 = base.F64_add(base.F64_sub(base.F64_sub(v423, base.F64_add(v427, v427)), base.F64_sub(base.F64_mul(base.F64_add(v413, v413), v412), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(v436, v436)))), v423)
											}
											if v316 < int64(0) {
												v449 = base.F64_neg(v445)
											} else {
												v449 = v445
											}
											v450 = v449
											v458 = v450
										}
									}
									v470 = base.F64_mul(base.F64_add(l2, l2), v458)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
									v470 = float64(-1)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
								v470 = float64(-1)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
							v470 = float64(-1)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
						v470 = float64(-1)
					}
				}
			}
			m.G0 = v13 + int32(48)
			return v470
		}
	}
}
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v10 = int32(0)
	v11 = base.AtomicRmwSub32(m, v4&int32(-64), v10, int32(-2147483648))
	v12 = int32(27585464)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v14 == v10 {
		v18 = F___private_cond_signal(m, v12, int32(1))
		mBase = m.M
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
		if v19 != 0 {
			v21 = int32(27585472)
			for {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
				v28 = base.AtomicRmwCmpxchg32(m, v21, int32(0), v24, v24+int32(1))
				if v24 != v28 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v21, int32(1))
			mBase = m.M
		} else {
		}
	}
	v39 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	v43 = int32(27585408)
	for {
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
		v55 = int32(1)
		v59 = v54 & int32(2147483647)
		if v59 != v55 {
			v62 = v54 - v55
		} else {
			v62 = int32(0)
		}
		if v59 != int32(2147483647) {
			v66 = v62
		} else {
			v66 = int32(0)
		}
		v68 = base.AtomicRmwCmpxchg32(m, v43, int32(0), v54, v66)
		if v68 != v54 {
			continue
		} else {
			break
		}
		break
	}
	if v66 != 0 {
	} else {
		v70 = int32(0)
		if base.B2i32(v53 == v70)&base.B2i32(v70 <= v54) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, v43, v59)
			mBase = m.M
		}
	}
	return
}
func F__ZN9StatementD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = m.G0
	v4 = F__ZN9StatementD2Ev(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_my_free(m, v4)
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN9Timestamp16round_or_set_maxEjPi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	if l1 == int32(6) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 16949776, 4)))
		v15 = base.I32_div_u_s(v11+int32(500), int32(1000))
		v16 = v8 + v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v16
		if base.Ui32(v16) < base.Ui32(int32(1000000)) {
		} else {
			v21 = base.I32_rem_u_s(v16, int32(1000000))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v23 + int64(1)
			if v23 < int64(2147483647) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(999999)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(2147483647)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33 | int32(2)
			}
		}
	}
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l1)<<(uint(int32(3))%32))), 18548192, 4)))
	v45 = base.I32_rem_s(v39, v44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 - v45
	return
}
func F__ZN9srw_lock_ILb1EE7rd_waitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742772, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742776, 0, 4)))
	v15 = v13 * int32(50)
	v19 = v15 & int32(6)
	v26 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	goto L31
L5:
	;
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	goto L19
L8:
	;
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = v19
	goto L12
L10:
	;
	v43 = v15
	goto L11
L11:
	;
	if base.Ui32(v15) < base.Ui32(int32(8)) {
		goto L7
	} else {
		goto L15
	}
L12:
	;
	v41 = v33 - int32(1)
	if v41 != 0 {
		v33 = v41
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v43 = v15 & int32(-7)
	goto L11
L14:
	;
	goto L13
L15:
	;
	v51 = v43
	goto L16
L16:
	;
	v59 = v51 - int32(8)
	if v59 != 0 {
		v51 = v59
		goto L16
	} else {
		goto L18
	}
L17:
	;
	goto L7
L18:
	;
	goto L17
L19:
	;
	goto L25
L20:
	;
	if v88 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L22:
	;
	goto L20
L23:
	;
	v88 = v86
	goto L22
L24:
	;
	v86 = int32(10)
	goto L23
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v74&int32(2147483647) - int32(2147483646) {
	case 0:
		v86 = int32(6)
		goto L23
	case 1:
		goto L24
	default:
		goto L27
	}
L26:
	;
	v88 = int32(0)
	goto L22
L27:
	;
	v82 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v74, v74+int32(1))
	if v82 != v74 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v95 = v26 - int32(1)
	if v95 != 0 {
		v26 = v95
		goto L5
	} else {
		goto L30
	}
L30:
	;
	goto L6
L31:
	;
	v106 = F___pthread_rwlock_tryrdlock(m, l0)
	mBase = m.M
	if v106 != int32(10) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	goto L1
L34:
	;
	goto L32
L35:
	;
	goto L34
L36:
	;
	v111 = int32(-100)
	goto L37
L37:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v113 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v126 = F___pthread_rwlock_tryrdlock(m, l0)
	mBase = m.M
	if v126 != int32(10) {
		goto L35
	} else {
		goto L45
	}
L39:
	;
	goto L38
L40:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v116 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v117 = base.AtomicFence(m)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v118 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v121 != 0 {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v122 = base.AtomicFence(m)
	v124 = v111 + int32(2)
	if v124 != 0 {
		v111 = v124
		goto L37
	} else {
		goto L44
	}
L44:
	;
	goto L39
L45:
	;
	goto L46
L46:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v133 = int32(2147483647)
	if v132&v133 != v133 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L35
L48:
	;
	v168 = F___pthread_rwlock_tryrdlock(m, l0)
	mBase = m.M
	if v168 == int32(10) {
		goto L46
	} else {
		goto L58
	}
L49:
	;
	goto L50
L50:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v144 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v140, v140+int32(1))
	if v140 != v144 {
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v146 = int32(-1)
	v148 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v132, v146)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v151 = F___timedwait(m, l0, v146)
	mBase = m.M
	goto L53
L52:
	;
	goto L51
L53:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v159 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v155, v155-int32(1))
	if v155 != v159 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	if v151 == int32(0) {
		goto L48
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	if v151 != int32(27) {
		goto L35
	} else {
		goto L57
	}
L57:
	;
	goto L48
L58:
	;
	goto L47
}
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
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
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	v3 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v3
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v3)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26&int64(-58720257) | int64(33554432)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8))) = int64(1095216660481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v3
	v39 = v14 + int32(8)
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v40 == int32(1) {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(2)
		v46 = int32(27457776)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v46
		v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457776, 13, 1))))
		if v50&int32(16) != 0 {
			v53 = int32(223)
		} else {
			v53 = int32(255)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v43
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v53
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 452, 4)))
		v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v43)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			v85 = int32(m.ExcTag)
			v86 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
			{
				m.ExcTag = uint32(v85)
				m.ExcVals[0] = uint64(v86)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))) = v60
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v62
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 448, 4)))
			m.T0[v67].(func(*base.Module, int32, int32))(m, v43, v14+int32(20))
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				v85 = int32(m.ExcTag)
				v86 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
				{
					m.ExcTag = uint32(v85)
					m.ExcVals[0] = uint64(v86)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v70 = v43
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
				v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					v85 = int32(m.ExcTag)
					v86 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					if v70 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v16
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
						m.G0 = v14 + int32(32)
						return v74
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 448, 4)))
						m.T0[v79].(func(*base.Module, int32, int32))(m, v70, v39)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v85 = int32(m.ExcTag)
							v86 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v14
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
							{
								m.ExcTag = uint32(v85)
								m.ExcVals[0] = uint64(v86)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
							m.G0 = v14 + int32(32)
							return v74
						}
					}
				}
			}
		}
	} else {
		v70 = v3
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
		v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			v85 = int32(m.ExcTag)
			v86 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
			{
				m.ExcTag = uint32(v85)
				m.ExcVals[0] = uint64(v86)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			if v70 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
				m.G0 = v14 + int32(32)
				return v74
			} else {
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 448, 4)))
				m.T0[v79].(func(*base.Module, int32, int32))(m, v70, v39)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					v85 = int32(m.ExcTag)
					v86 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v14
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
					{
						m.ExcTag = uint32(v85)
						m.ExcVals[0] = uint64(v86)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10364, 4))) = v16
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10364, 4))) = v20
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10460, 1))) = uint8(v23)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1880, 8))) = v26
					m.G0 = v14 + int32(32)
					return v74
				}
			}
		}
	}
}
