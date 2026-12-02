package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_w_search_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v111 int64
	_ = v111
	var v120 int64
	_ = v120
	var v128 int64
	_ = v128
	var v134 int64
	_ = v134
	var v140 int64
	_ = v140
	var v150 int64
	_ = v150
	var v161 int64
	_ = v161
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v196 int64
	_ = v196
	var v200 int64
	_ = v200
	var v204 int64
	_ = v204
	var v205 int64
	_ = v205
	var v209 int64
	_ = v209
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v219 int64
	_ = v219
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int64
	_ = v300
	var v301 int32
	_ = v301
	var v302 int64
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int64
	_ = v361
	var v368 int64
	_ = v368
	var v376 int64
	_ = v376
	var v382 int64
	_ = v382
	var v390 int64
	_ = v390
	var v400 int64
	_ = v400
	var v411 int64
	_ = v411
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v441 int64
	_ = v441
	var v445 int64
	_ = v445
	var v448 int64
	_ = v448
	var v452 int64
	_ = v452
	var v456 int64
	_ = v456
	var v460 int64
	_ = v460
	var v463 int64
	_ = v463
	var v467 int64
	_ = v467
	var v471 int64
	_ = v471
	var v474 int64
	_ = v474
	var v478 int64
	_ = v478
	var v481 int64
	_ = v481
	var v484 int64
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v511 int32
	_ = v511
	v11 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(1232)
	m.G0 = v19
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	v26 = v19 - (v21+int32(2431))&int32(131056)
	m.G0 = v26
	v29 = F__mi_fetch_keypage(m, l0, l1, l5, v26, v11)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return int32(0)
	} else {
		if v29 == int32(0) {
			v511 = int32(-1)
			m.G0 = v19 + int32(1232)
			return v511
		} else {
			if l2&int32(1) != 0 {
				v38 = l4
			} else {
				v38 = int32(2416)
			}
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v26, l3, v38, l2, v19+int32(1228), v19+int32(16), v19+int32(15))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
				if v48 < int32(0) {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 300, 4)))
					v53 = v52
				} else {
					v53 = v11
				}
				if v46 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v61 = m.T0[v60].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v53, v19+int32(1228), v19+int32(16))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						if v61 != 0 {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 576, 4)))
							v72 = v19 + int32(16) + v61 - (int32(0) + v70)
							switch v70 - int32(2) {
							case 0:
								v213 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 1))))
								v214 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v219 = v213 | v214<<(uint(int64(8))%64)
							case 1:
								v204 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 1))))
								v205 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 1))))
								v209 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v219 = v204 | v205<<(uint(int64(8))%64) | v209<<(uint(int64(16))%64)
							case 2:
								v191 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 3, 1))))
								v192 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 1))))
								v196 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 1, 1))))
								v200 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v219 = v191 | v192<<(uint(int64(8))%64) | v196<<(uint(int64(16))%64) | v200<<(uint(int64(24))%64)
							case 3:
								v173 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(1))), 0, 4)))
								v184 = int32(8)
								v219 = v173<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v178^base.I32_rotr(v178, int32(16)))&int32(-16711936))>>(uint(v184)%32))^base.I32_rotr(v178, v184))
							case 4:
								v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))))
								v150 = int64(8)
								v161 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(4))), 0, 2))))
								v219 = v140<<(uint(int64(40))%64)&int64(280375465082880) | v140<<(uint(int64(24))%64)&int64(1095216660480) | (v140<<(uint(v150)%64)&int64(4278190080) | int64(base.Ui64(v140)>>(uint(v150)%64))&int64(16711680) | (v161<<(uint(v150)%64)&int64(65280) | int64(base.Ui64(v161<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
							case 5:
								v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))))
								v120 = int64(16)
								v128 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 2))))
								v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 6, 1))))
								v219 = v111<<(uint(int64(48))%64)&int64(71776119061217280) | (v111<<(uint(int64(32))%64)&int64(280375465082880) | v111<<(uint(v120)%64)&int64(1095216660480)) | (v111&int64(4278190080) | v128<<(uint(v120)%64)&int64(16711680) | (v134 | v128&int64(65280)))
							case 6:
								v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
								v76 = int64(56)
								v78 = int64(65280)
								v80 = int64(40)
								v83 = int64(16711680)
								v85 = int64(24)
								v87 = int64(4278190080)
								v89 = int64(8)
								v219 = v75<<(uint(v76)%64) | v75&v78<<(uint(v80)%64) | (v75&v83<<(uint(v85)%64) | v75&v87<<(uint(v89)%64)) | (int64(base.Ui64(v75)>>(uint(v89)%64))&v87 | int64(base.Ui64(v75)>>(uint(v85)%64))&v83 | (int64(base.Ui64(v75)>>(uint(v80)%64))&v78 | int64(base.Ui64(v75)>>(uint(v76)%64))))
							default:
								v219 = int64(0)
							}
							v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 560, 1))))
							if v220&int32(5) != 0 {
								v225 = v219
							} else {
								v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 272, 4))))
								v225 = v219 * v223
							}
							v227 = v225
						} else {
							v227 = int64(-1)
						}
						v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
						if v228 == int32(4) {
							v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))))
							if v231 != int32(255) {
								v243 = v231 + int32(1)
							} else {
								v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 18, 1))))
								v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 17, 1))))
								v243 = v236 | v237<<(uint(int32(8))%32) + int32(3)
							}
							v246 = v243 + (v19 + int32(16))
							v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
							v249 = v247 << (uint(int32(24)) % 32)
							if int32(0) <= v249 {
								v333 = int32(4)
								v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
								v343 = m.T0[v342].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v26, l3, int32(2416), v333, v19+int32(1228), v19+int32(16), v19+int32(15))
								mBase = m.M
								v344 = m.ExcPending
								if v344 != 0 {
									return int32(0)
								} else {
									v345 = v333
									v347 = v343
									if v347 == int32(2147483647) {
										v511 = int32(-1)
										m.G0 = v19 + int32(1232)
										return v511
									} else {
										v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 15, 1))))
										if v353 != 0 {
											v354 = l9
										} else {
											v354 = int32(0)
										}
										v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
										v357 = v355 - v53
										switch v53 - int32(1) {
										case 0:
											v478 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
											v481 = v478 << (uint(int64(10)) % 64)
											v484 = v481
										case 1:
											v471 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
											v474 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
											v484 = v471<<(uint(int64(18))%64) | v474<<(uint(int64(10))%64)
										case 2:
											v460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
											v463 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2, 1))))
											v467 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
											v484 = v460<<(uint(int64(18))%64) | v463<<(uint(int64(10))%64) | v467<<(uint(int64(26))%64)
										case 3:
											v445 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2, 1))))
											v448 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 3, 1))))
											v452 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
											v456 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
											v484 = v445<<(uint(int64(18))%64) | v448<<(uint(int64(10))%64) | v452<<(uint(int64(26))%64) | v456<<(uint(int64(34))%64)
										case 4:
											v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(1))), 0, 4)))
											v433 = int32(8)
											v441 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
											v484 = base.I64_extend_i32_u(int32(base.Ui32((v427^base.I32_rotr(v427, int32(16)))&int32(-16711936))>>(uint(v433)%32))^base.I32_rotr(v427, v433))<<(uint(int64(10))%64) | v441<<(uint(int64(42))%64)
										case 5:
											v390 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))))
											v400 = int64(8)
											v411 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(4))), 0, 2))))
											v484 = (v390<<(uint(int64(40))%64)&int64(280375465082880) | v390<<(uint(int64(24))%64)&int64(1095216660480) | (v390<<(uint(v400)%64)&int64(4278190080) | int64(base.Ui64(v390)>>(uint(v400)%64))&int64(16711680) | (v411<<(uint(v400)%64)&int64(65280) | int64(base.Ui64(v411<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
										case 6:
											v361 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))))
											v368 = int64(16)
											v376 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 2))))
											v382 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 6, 1))))
											v484 = (v361<<(uint(int64(48))%64) | (v361<<(uint(int64(32))%64)&int64(280375465082880) | v361<<(uint(v368)%64)&int64(1095216660480)) | (v361&int64(4278190080) | v376<<(uint(v368)%64)&int64(16711680) | (v382 | v376&int64(65280)))) << (uint(int64(10)) % 64)
										default:
											v481 = int64(-1)
											v484 = v481
										}
										if v484 != int64(-1) {
											v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v488 = F_w_search_1(m, l0, l1, v345, l3, l4, v484, v26, v487, l5, v354)
											mBase = m.M
											v489 = m.ExcPending
											if v489 != 0 {
												return int32(0)
											} else {
												if v488 <= int32(0) {
													v511 = v488
													m.G0 = v19 + int32(1232)
													return v511
												} else {
													v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
													v496 = F__mi_insert(m, l0, l1, l3, v26, v493, v19+int32(16), l6, l7, l8, v354)
													mBase = m.M
													v497 = m.ExcPending
													if v497 != 0 {
														return int32(0)
													} else {
														v498 = F__mi_write_keypage(m, l0, l1, l5, v26)
														mBase = m.M
														v499 = m.ExcPending
														if v499 != 0 {
															return int32(0)
														} else {
															if v498 == int32(0) {
																v511 = v496
															} else {
																v511 = int32(-1)
															}
															m.G0 = v19 + int32(1232)
															return v511
														}
													}
												}
											}
										} else {
											v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v496 = F__mi_insert(m, l0, l1, l3, v26, v493, v19+int32(16), l6, l7, l8, v354)
											mBase = m.M
											v497 = m.ExcPending
											if v497 != 0 {
												return int32(0)
											} else {
												v498 = F__mi_write_keypage(m, l0, l1, l5, v26)
												mBase = m.M
												v499 = m.ExcPending
												if v499 != 0 {
													return int32(0)
												} else {
													if v498 == int32(0) {
														v511 = v496
													} else {
														v511 = int32(-1)
													}
													m.G0 = v19 + int32(1232)
													return v511
												}
											}
										}
									}
								}
							} else {
								v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 3, 1))))
								v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 2, 1))))
								v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 1, 1))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v227
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
								if v263 != int32(255) {
									v275 = v263 + int32(1)
								} else {
									v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
									v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
									v275 = v268 | v269<<(uint(int32(8))%32) + int32(3)
								}
								v278 = v262 + int32(352)
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
								v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 366, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4))) = v279 - (v53 + v280)
								v284 = l3 + v275
								if v227 != int64(-1) {
									v288 = int32(0)
									v293 = F_w_search_1(m, l0, v278, int32(4), v284, v288, v227, v288, v288, int64(0), int32(1))
									mBase = m.M
									v294 = m.ExcPending
									if v294 != 0 {
										return int32(0)
									} else {
										if v293 <= int32(0) {
											v301 = v293
											v302 = v227
											v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											F__mi_dpointer(m, l0, v303+int32(4), v302)
											mBase = m.M
											v307 = m.ExcPending
											if v307 != 0 {
												return int32(0)
											} else {
												v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
												v310 = v249 | (v252 | v253<<(uint(int32(8))%32) | v257<<(uint(int32(16))%32)) - int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 3, 1))) = uint8(v310)
												v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
												v314 = int32(base.Ui32(v310) >> (uint(int32(8)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 2, 1))) = uint8(v314)
												v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
												v318 = int32(base.Ui32(v310) >> (uint(int32(16)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 1, 1))) = uint8(v318)
												v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
												v322 = int32(base.Ui32(v310) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v322)
												if v301 != 0 {
													v511 = v301
													m.G0 = v19 + int32(1232)
													return v511
												} else {
													v324 = F__mi_write_keypage(m, l0, v278, l5, v26)
													mBase = m.M
													v325 = m.ExcPending
													if v325 != 0 {
														return int32(0)
													} else {
														v511 = v324
														m.G0 = v19 + int32(1232)
														return v511
													}
												}
											}
										} else {
											v298 = F__mi_enlarge_root(m, l0, v278, v284, v19)
											mBase = m.M
											v299 = m.ExcPending
											if v299 != 0 {
												return int32(0)
											} else {
												v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
												v301 = v298
												v302 = v300
												v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
												F__mi_dpointer(m, l0, v303+int32(4), v302)
												mBase = m.M
												v307 = m.ExcPending
												if v307 != 0 {
													return int32(0)
												} else {
													v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
													v310 = v249 | (v252 | v253<<(uint(int32(8))%32) | v257<<(uint(int32(16))%32)) - int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 3, 1))) = uint8(v310)
													v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
													v314 = int32(base.Ui32(v310) >> (uint(int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 2, 1))) = uint8(v314)
													v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
													v318 = int32(base.Ui32(v310) >> (uint(int32(16)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 1, 1))) = uint8(v318)
													v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
													v322 = int32(base.Ui32(v310) >> (uint(int32(24)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v322)
													if v301 != 0 {
														v511 = v301
														m.G0 = v19 + int32(1232)
														return v511
													} else {
														v324 = F__mi_write_keypage(m, l0, v278, l5, v26)
														mBase = m.M
														v325 = m.ExcPending
														if v325 != 0 {
															return int32(0)
														} else {
															v511 = v324
															m.G0 = v19 + int32(1232)
															return v511
														}
													}
												}
											}
										}
									}
								} else {
									v298 = F__mi_enlarge_root(m, l0, v278, v284, v19)
									mBase = m.M
									v299 = m.ExcPending
									if v299 != 0 {
										return int32(0)
									} else {
										v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
										v301 = v298
										v302 = v300
										v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
										F__mi_dpointer(m, l0, v303+int32(4), v302)
										mBase = m.M
										v307 = m.ExcPending
										if v307 != 0 {
											return int32(0)
										} else {
											v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v310 = v249 | (v252 | v253<<(uint(int32(8))%32) | v257<<(uint(int32(16))%32)) - int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 3, 1))) = uint8(v310)
											v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v314 = int32(base.Ui32(v310) >> (uint(int32(8)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 2, 1))) = uint8(v314)
											v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v318 = int32(base.Ui32(v310) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 1, 1))) = uint8(v318)
											v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
											v322 = int32(base.Ui32(v310) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v322)
											if v301 != 0 {
												v511 = v301
												m.G0 = v19 + int32(1232)
												return v511
											} else {
												v324 = F__mi_write_keypage(m, l0, v278, l5, v26)
												mBase = m.M
												v325 = m.ExcPending
												if v325 != 0 {
													return int32(0)
												} else {
													v511 = v324
													m.G0 = v19 + int32(1232)
													return v511
												}
											}
										}
									}
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8))) = v227
							v327 = m.G1
							v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4))) = int32(121)
							v511 = int32(-1)
							m.G0 = v19 + int32(1232)
							return v511
						}
					}
				} else {
					v345 = l2
					v347 = v46
					if v347 == int32(2147483647) {
						v511 = int32(-1)
						m.G0 = v19 + int32(1232)
						return v511
					} else {
						v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 15, 1))))
						if v353 != 0 {
							v354 = l9
						} else {
							v354 = int32(0)
						}
						v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
						v357 = v355 - v53
						switch v53 - int32(1) {
						case 0:
							v478 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
							v481 = v478 << (uint(int64(10)) % 64)
							v484 = v481
						case 1:
							v471 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
							v474 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
							v484 = v471<<(uint(int64(18))%64) | v474<<(uint(int64(10))%64)
						case 2:
							v460 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
							v463 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2, 1))))
							v467 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
							v484 = v460<<(uint(int64(18))%64) | v463<<(uint(int64(10))%64) | v467<<(uint(int64(26))%64)
						case 3:
							v445 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 2, 1))))
							v448 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 3, 1))))
							v452 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
							v456 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
							v484 = v445<<(uint(int64(18))%64) | v448<<(uint(int64(10))%64) | v452<<(uint(int64(26))%64) | v456<<(uint(int64(34))%64)
						case 4:
							v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(1))), 0, 4)))
							v433 = int32(8)
							v441 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
							v484 = base.I64_extend_i32_u(int32(base.Ui32((v427^base.I32_rotr(v427, int32(16)))&int32(-16711936))>>(uint(v433)%32))^base.I32_rotr(v427, v433))<<(uint(int64(10))%64) | v441<<(uint(int64(42))%64)
						case 5:
							v390 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))))
							v400 = int64(8)
							v411 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(4))), 0, 2))))
							v484 = (v390<<(uint(int64(40))%64)&int64(280375465082880) | v390<<(uint(int64(24))%64)&int64(1095216660480) | (v390<<(uint(v400)%64)&int64(4278190080) | int64(base.Ui64(v390)>>(uint(v400)%64))&int64(16711680) | (v411<<(uint(v400)%64)&int64(65280) | int64(base.Ui64(v411<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
						case 6:
							v361 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))))
							v368 = int64(16)
							v376 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 2))))
							v382 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 6, 1))))
							v484 = (v361<<(uint(int64(48))%64) | (v361<<(uint(int64(32))%64)&int64(280375465082880) | v361<<(uint(v368)%64)&int64(1095216660480)) | (v361&int64(4278190080) | v376<<(uint(v368)%64)&int64(16711680) | (v382 | v376&int64(65280)))) << (uint(int64(10)) % 64)
						default:
							v481 = int64(-1)
							v484 = v481
						}
						if v484 != int64(-1) {
							v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
							v488 = F_w_search_1(m, l0, l1, v345, l3, l4, v484, v26, v487, l5, v354)
							mBase = m.M
							v489 = m.ExcPending
							if v489 != 0 {
								return int32(0)
							} else {
								if v488 <= int32(0) {
									v511 = v488
									m.G0 = v19 + int32(1232)
									return v511
								} else {
									v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
									v496 = F__mi_insert(m, l0, l1, l3, v26, v493, v19+int32(16), l6, l7, l8, v354)
									mBase = m.M
									v497 = m.ExcPending
									if v497 != 0 {
										return int32(0)
									} else {
										v498 = F__mi_write_keypage(m, l0, l1, l5, v26)
										mBase = m.M
										v499 = m.ExcPending
										if v499 != 0 {
											return int32(0)
										} else {
											if v498 == int32(0) {
												v511 = v496
											} else {
												v511 = int32(-1)
											}
											m.G0 = v19 + int32(1232)
											return v511
										}
									}
								}
							}
						} else {
							v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
							v496 = F__mi_insert(m, l0, l1, l3, v26, v493, v19+int32(16), l6, l7, l8, v354)
							mBase = m.M
							v497 = m.ExcPending
							if v497 != 0 {
								return int32(0)
							} else {
								v498 = F__mi_write_keypage(m, l0, l1, l5, v26)
								mBase = m.M
								v499 = m.ExcPending
								if v499 != 0 {
									return int32(0)
								} else {
									if v498 == int32(0) {
										v511 = v496
									} else {
										v511 = int32(-1)
									}
									m.G0 = v19 + int32(1232)
									return v511
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_warn_deprecated(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v177 int32
	_ = v177
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = v10
	v21 = m.G0
	v23 = v21 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v8 + int32(48)
	goto L2
L1:
	;
	v49 = v8 + int32(144)
	v50 = F_strlen(m, v49)
	mBase = m.M
	v53 = v50 + v49
	v58 = v49
	goto L11
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v26 = v8 + int32(144)
	v27 = int32(8862705)
	v28 = v25
	goto L5
L4:
	;
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v46)
	goto L1
L5:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v31)
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v33 = int32(1)
	v26 = v26 + v33
	v27 = v27 + v33
	goto L5
L8:
	;
	goto L9
L9:
	;
	v38 = v28 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v40 != 0 {
		v27 = v40
		v28 = v38
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v61 != int32(45) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v90 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	goto L12
L14:
	;
	v71 = base.I32_extend8_s(v61)
	goto L20
L15:
	;
	if v61 != int32(95) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v69 = v58 + int32(1)
	if base.Ui32(v69) <= base.Ui32(v53) {
		v58 = v69
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v66 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v66)
	goto L17
L19:
	;
	goto L13
L20:
	;
	if base.B2i32(base.Ui32(v71-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v71|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0) {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v86 = v58 + int32(1)
	if base.Ui32(v86) <= base.Ui32(v53) {
		v58 = v86
		goto L11
	} else {
		goto L22
	}
L22:
	;
	goto L13
L23:
	;
	m.G0 = v8 + int32(224)
	return
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(144)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v99].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8626244), v8)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = int32(0)
	v112 = m.G0
	v114 = v112 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4))) = v8 + int32(32)
	goto L30
L27:
	;
	return
L28:
	;
	goto L23
L29:
	;
	v140 = v8 - int32(-64)
	v141 = F_strlen(m, v140)
	mBase = m.M
	v144 = v141 + v140
	v149 = v140
	goto L39
L30:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	v117 = v8 - int32(-64)
	v118 = int32(8862705)
	v119 = v116
	goto L33
L32:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v137)
	goto L29
L33:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v122)
	if v122 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	v124 = int32(1)
	v117 = v117 + v124
	v118 = v118 + v124
	goto L33
L36:
	;
	goto L37
L37:
	;
	v129 = v119 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v131 != 0 {
		v118 = v131
		v119 = v129
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v152 != int32(45) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v8 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 - int32(-64)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v191].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8854780), v8+int32(16))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L27
	} else {
		goto L51
	}
L41:
	;
	goto L40
L42:
	;
	v162 = base.I32_extend8_s(v152)
	goto L48
L43:
	;
	if v152 != int32(95) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v160 = v149 + int32(1)
	if base.Ui32(v160) <= base.Ui32(v144) {
		v149 = v160
		goto L39
	} else {
		goto L47
	}
L46:
	;
	v157 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v157)
	goto L45
L47:
	;
	goto L41
L48:
	;
	if base.B2i32(base.Ui32(v162-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v162|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0) {
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v177 = v149 + int32(1)
	if base.Ui32(v177) <= base.Ui32(v144) {
		v149 = v177
		goto L39
	} else {
		goto L50
	}
L50:
	;
	goto L41
L51:
	;
	goto L23
}
func F_wcrtomb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	v2 = l1
	if l0 != 0 {
		if base.Ui32(v2) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
			return int32(1)
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
			if v9 == int32(0) {
				if v2&int32(-128) != int32(57216) {
					v16 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(25)
					v99 = int32(-1)
					return v99
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
					return int32(1)
				}
			} else {
				if base.Ui32(v2) <= base.Ui32(int32(2047)) {
					v27 = v2&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v27)
					v32 = int32(base.Ui32(v2)>>(uint(int32(6))%32)) | int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v32)
					return int32(2)
				} else {
					if base.B2i32(v2&int32(-8192) != int32(57344))&base.B2i32(base.Ui32(int32(55296)) <= base.Ui32(v2)) == int32(0) {
						v45 = int32(63)
						v47 = int32(128)
						v48 = v2&v45 | v47
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v48)
						v53 = int32(base.Ui32(v2)>>(uint(int32(12))%32)) | int32(224)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v53)
						v60 = int32(base.Ui32(v2)>>(uint(int32(6))%32))&v45 | v47
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v60)
						return int32(3)
					} else {
						if base.Ui32(v2-int32(65536)) <= base.Ui32(int32(1048575)) {
							v68 = int32(63)
							v70 = int32(128)
							v71 = v2&v68 | v70
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v71)
							v76 = int32(base.Ui32(v2)>>(uint(int32(18))%32)) | int32(240)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v76)
							v83 = int32(base.Ui32(v2)>>(uint(int32(6))%32))&v68 | v70
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v83)
							v90 = int32(base.Ui32(v2)>>(uint(int32(12))%32))&v68 | v70
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v90)
							return int32(4)
						} else {
							v94 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(25)
							v99 = int32(-1)
							return v99
						}
					}
				}
			}
		}
	} else {
		v99 = int32(1)
		return v99
	}
}
func F_wolfSSLeay(m *base.Module) int32 {
	return int32(9470223)
}
func F_wolfSSLv23_client_method(m *base.Module) int32 {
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
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v14 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(14))), 0, 2))) = uint16(v14)
			v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v16)
			v20 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v20)
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v22)
			v24 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 1))) = uint8(v24)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLS_client_method_ex(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wolfTLS_server_method(m *base.Module) int32 {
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
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(256)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_writeAeadAuthData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	v2 = l1
	if l5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = l3
	} else {
	}
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v11&int32(64) != 0 {
		v34 = int32(0)
		v36 = int32(0)
	} else {
		if l6 != 0 {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
			v16 = v14 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v16
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
			if v16 != 0 {
				v34 = v14
				v36 = v18
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v18 + int32(1)
				v32 = v18
				v34 = int32(-1)
				v36 = v32
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
			v24 = v22 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			if v24 != 0 {
				v34 = v22
				v36 = v26
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v26 + int32(1)
				v32 = v26
				v34 = int32(-1)
				v36 = v32
			}
		}
	}
	v37 = int32(16)
	v40 = int32(-16711936)
	v42 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(base.Ui32((v34^base.I32_rotr(v34, v37))&v40)>>(uint(v42)%32)) ^ base.I32_rotr(v34, v42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(base.Ui32((v36^base.I32_rotr(v36, v37))&v40)>>(uint(v42)%32)) ^ base.I32_rotr(v36, v42)
	if l4 == int32(0) {
		v66 = l2
		v67 = int32(494)
		v68 = int32(495)
	} else {
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 485, 1))))
		v66 = v63
		v67 = int32(486)
		v68 = int32(487)
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))) = uint8(v66)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v67)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))) = uint8(v71)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v2)
	v77 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 11, 1))) = uint8(v77)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))) = uint8(v74)
	return int32(13)
}
